package contract

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// 表格字段的渲染。
//
// 正文里的占位符是块级元素（表格不能塞在 p 里）：
//
//	<div class="ct-table" data-field="products" contenteditable="false">【产品清单】</div>
//
// 渲染时整个 div 被替换成 <table class="ct-table">：表头 + 数据行 + 可选合计行。
// 填写值是一段 JSON（行数组），见 table-spec.md。

// defaultBorderColor 表格默认边框色。
const defaultBorderColor = "#94a3b8"

// tablePlaceholderClass 表格占位符的 class（清洗白名单与前端编辑器共用）。
const tablePlaceholderClass = "ct-table"

// tableRows 表格填写值的解析结果：每行是「列 key → 单元格文本」。
type tableRows []map[string]string

// parseTableRows 解析表格字段的 JSON 填写值；空串或非法 JSON 视为空表。
func parseTableRows(raw string) tableRows {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var rows []map[string]string
	if err := json.Unmarshal([]byte(raw), &rows); err != nil {
		return nil
	}
	out := make(tableRows, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		cleaned := make(map[string]string, len(row))
		for k, v := range row {
			cleaned[k] = strings.TrimSpace(v)
		}
		out = append(out, cleaned)
	}
	return out
}

// renderTable 渲染表格字段，返回 <table> 节点。
//
// 列的取值顺序：index 列取行号；formula 列按计算式重算；其余取填写值。
func renderTable(f Field, raw string) *html.Node {
	opts := f.Table
	if opts == nil {
		opts = &TableOptions{}
	}
	borderColor := opts.BorderColor
	if borderColor == "" {
		borderColor = defaultBorderColor
	}
	headerBg := opts.HeaderBg

	table := &html.Node{
		Type:     html.ElementNode,
		Data:     "table",
		DataAtom: atom.Table,
		Attr: []html.Attribute{
			{Key: "class", Val: tablePlaceholderClass},
			{Key: "style", Val: "width:100%;border-collapse:collapse;margin:8px 0;"},
		},
	}

	// 表头
	thead := &html.Node{Type: html.ElementNode, Data: "thead", DataAtom: atom.Thead}
	headRow := &html.Node{Type: html.ElementNode, Data: "tr", DataAtom: atom.Tr}
	for _, col := range f.Columns {
		style := "border:1px solid " + borderColor + ";"
		if headerBg != "" {
			style += "background-color:" + headerBg + ";"
		}
		style += "padding:4px 8px;text-align:" + columnAlign(col.Type) + ";"
		if col.Width != "" {
			style += "width:" + col.Width + ";"
		}
		headRow.AppendChild(newCell("th", style, col.Label))
	}
	thead.AppendChild(headRow)
	table.AppendChild(thead)

	// 数据行
	rows := parseTableRows(raw)
	if len(rows) > 0 {
		tbody := &html.Node{Type: html.ElementNode, Data: "tbody", DataAtom: atom.Tbody}
		for i, row := range rows {
			tr := &html.Node{Type: html.ElementNode, Data: "tr", DataAtom: atom.Tr}
			for _, col := range f.Columns {
				value := resolveCellValue(f, col, row, i)
				style := "border:1px solid " + borderColor + ";padding:4px 8px;text-align:" + columnAlign(col.Type) + ";"
				if col.Width != "" {
					style += "width:" + col.Width + ";"
				}
				tr.AppendChild(newCell("td", style, value))
			}
			tbody.AppendChild(tr)
		}
		table.AppendChild(tbody)
	}

	// 合计行
	if opts.ShowTotal && opts.TotalColumn != "" {
		total := sumColumn(f, opts.TotalColumn, rows)
		text := formatMoney(total)
		if opts.AmountUpper {
			if upper := AmountToCnyUppercase(strconv.FormatFloat(total, 'f', 2, 64)); upper != "" {
				text += "（大写：" + upper + "）"
			}
		}
		tfoot := &html.Node{Type: html.ElementNode, Data: "tfoot", DataAtom: atom.Tfoot}
		footRow := &html.Node{Type: html.ElementNode, Data: "tr", DataAtom: atom.Tr}
		// 「合计」标签横跨合计列之前的各列，金额从合计列开始向右铺——
		// 这样标签不会挤在窄列里折行，金额也正好落在它所合计的那一列上。
		labelSpan, valueSpan := footerSpans(f.Columns, opts.TotalColumn)
		labelCell := newCell("td", "border:1px solid "+borderColor+";padding:4px 8px;font-weight:bold;", opts.TotalLabel)
		labelCell.Attr = append(labelCell.Attr, html.Attribute{Key: "colspan", Val: strconv.Itoa(labelSpan)})
		footRow.AppendChild(labelCell)
		valueCell := newCell("td", "border:1px solid "+borderColor+";padding:4px 8px;text-align:right;font-weight:bold;", text)
		valueCell.Attr = append(valueCell.Attr, html.Attribute{Key: "colspan", Val: strconv.Itoa(valueSpan)})
		footRow.AppendChild(valueCell)
		tfoot.AppendChild(footRow)
		table.AppendChild(tfoot)
	}

	return table
}

// footerSpans 算合计行两格的 colspan：「合计」标签横跨合计列之前的列，
// 金额格从合计列一直铺到最后一列。合计列不存在或不在列里时退回「标签 1 格 +
// 金额占满其余」。
func footerSpans(columns []Column, totalKey string) (int, int) {
	idx := -1
	for i, c := range columns {
		if c.Key == totalKey {
			idx = i
			break
		}
	}
	if idx < 0 {
		span := len(columns) - 1
		if span < 1 {
			span = 1
		}
		return 1, span
	}
	labelSpan := idx
	if labelSpan < 1 {
		labelSpan = 1
	}
	valueSpan := len(columns) - idx
	if valueSpan < 1 {
		valueSpan = 1
	}
	return labelSpan, valueSpan
}

// resolveCellValue 取某行某列的显示值：序号列取行号，计算列按公式重算。
func resolveCellValue(f Field, col Column, row map[string]string, index int) string {
	switch {
	case col.Type == "index":
		return strconv.Itoa(index + 1)
	case col.Formula != "":
		return formatNumber(evaluateFormula(f, col, row, map[string]bool{}))
	default:
		return row[col.Key]
	}
}

// evaluateFormula 计算列的值 = 引用列数值之积；非数字按 0，循环引用按 0。
func evaluateFormula(f Field, col Column, row map[string]string, visiting map[string]bool) float64 {
	if visiting[col.Key] {
		return 0
	}
	visiting[col.Key] = true
	defer delete(visiting, col.Key)

	result := 1.0
	for _, ref := range splitFormula(col.Formula) {
		var refCol *Column
		for i := range f.Columns {
			if f.Columns[i].Key == ref {
				refCol = &f.Columns[i]
				break
			}
		}
		if refCol == nil {
			continue
		}
		var value float64
		if refCol.Formula != "" {
			value = evaluateFormula(f, *refCol, row, visiting)
		} else {
			value = parseNumber(row[ref])
		}
		result *= value
	}
	return result
}

// sumColumn 合计列的求和（按解析后的值，含计算列）。
func sumColumn(f Field, totalKey string, rows tableRows) float64 {
	total := 0.0
	for i, row := range rows {
		for _, col := range f.Columns {
			if col.Key != totalKey {
				continue
			}
			if col.Type == "index" {
				continue
			}
			if col.Formula != "" {
				total += evaluateFormula(f, col, row, map[string]bool{})
			} else {
				total += parseNumber(row[col.Key])
			}
			_ = i
			break
		}
	}
	return total
}

// columnAlign 列的横向对齐：序号居中、数值右对齐、其余左对齐。
func columnAlign(typ string) string {
	switch typ {
	case "index":
		return "center"
	case "number":
		return "right"
	default:
		return "left"
	}
}

// newCell 建一个单元格（th/td），文本做 HTML 转义。
func newCell(tag string, style string, text string) *html.Node {
	cell := &html.Node{
		Type:     html.ElementNode,
		Data:     tag,
		DataAtom: atom.Lookup([]byte(tag)),
		Attr:     []html.Attribute{{Key: "style", Val: style}},
	}
	if text != "" {
		cell.AppendChild(&html.Node{Type: html.TextNode, Data: text})
	}
	return cell
}

// parseNumber 解析数字；非法值按 0。
func parseNumber(s string) float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return v
}

// formatNumber 数字格式：千分位，最多两位小数（去掉多余的零）。
func formatNumber(v float64) string {
	s := strconv.FormatFloat(v, 'f', 2, 64)
	s = strings.TrimRight(s, "0")
	s = strings.TrimSuffix(s, ".")
	if s == "" || s == "-" {
		s = "0"
	}
	return addThousands(s)
}

// formatMoney 金额格式：千分位 + 固定两位小数。
func formatMoney(v float64) string {
	return addThousands(strconv.FormatFloat(v, 'f', 2, 64))
}

// addThousands 给数字加千分位分隔符（保留可能存在的小数部分与负号）。
func addThousands(s string) string {
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	intPart := s
	frac := ""
	if i := strings.IndexByte(s, '.'); i >= 0 {
		intPart = s[:i]
		frac = s[i:]
	}
	if len(intPart) <= 3 {
		if neg {
			return "-" + intPart + frac
		}
		return intPart + frac
	}
	var b strings.Builder
	lead := len(intPart) % 3
	if lead > 0 {
		b.WriteString(intPart[:lead])
	}
	for i := lead; i < len(intPart); i += 3 {
		if b.Len() > 0 {
			b.WriteByte(',')
		}
		b.WriteString(intPart[i : i+3])
	}
	out := b.String() + frac
	if neg {
		return "-" + out
	}
	return out
}

// tableValuePlaceholderHTML 生成表格占位符 HTML（前端插入正文时用同一结构）。
func tableValuePlaceholderHTML(key string, label string) string {
	return fmt.Sprintf(`<div class="%s" data-field="%s" contenteditable="false">【%s】</div>`,
		tablePlaceholderClass, key, label)
}
