package contract

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// docx 模板导入：把用户现有的 Word 销售合同（.docx）解析成可编辑的正文 HTML。
//
// docx 就是 zip，正文在 word/document.xml 里，标记语言是 WordprocessingML
// （w: 前缀）。这里只取渲染合同正文需要的那部分：段落、标题层级、列表、
// 加粗/斜体/下划线、文字颜色与底色、以及表格（含合并单元格与底色）。
//
// 输出严格限制在本应用富文本白名单允许的标签与 style 属性内——清洗器
// （sanitize.go）只放行 p/div/h1~h6/ul/ol/li/table/thead/tbody/tr/th/td/
// strong/b/em/i/u/span/br，style 只允许 text-align/color/background-color/
// font-weight，所以解析时就不产出白名单外的标签，免得被降级丢结构。

// docxMaxBytes docx 上传大小上限（10MB）。
const docxMaxBytes = 10 << 20

// docxDocumentXML docx 里的正文部件路径。
const docxDocumentXML = "word/document.xml"

// ParseDocx 解析 docx 字节流，返回转换后的正文 HTML。
func ParseDocx(data []byte) (string, error) {
	if len(data) == 0 {
		return "", fmt.Errorf("文件为空")
	}
	if len(data) > docxMaxBytes {
		return "", fmt.Errorf("文件过大（上限 10MB）")
	}

	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("文件不是有效的 docx")
	}

	var documentXML []byte
	for _, f := range reader.File {
		if f.Name == docxDocumentXML {
			rc, openErr := f.Open()
			if openErr != nil {
				return "", fmt.Errorf("读取 docx 正文失败")
			}
			documentXML, err = io.ReadAll(rc)
			rc.Close()
			if err != nil {
				return "", fmt.Errorf("读取 docx 正文失败")
			}
			break
		}
	}
	if len(documentXML) == 0 {
		return "", fmt.Errorf("文件不是有效的 docx（缺少正文）")
	}

	html, err := parseWordprocessingML(documentXML)
	if err != nil {
		return "", fmt.Errorf("解析 docx 失败：%v", err)
	}
	return html, nil
}

// ---- WordprocessingML 结构（只声明需要的字段）----

// wDocument docx 正文根元素。
type wDocument struct {
	XMLName xml.Name `xml:"document"`
	Body    wBody    `xml:"body"`
}

type wBody struct {
	Blocks []wBlock `xml:",any"`
}

// wBlock 正文里的块级元素：段落或表格。
type wBlock struct {
	Paragraph *wParagraph `xml:"p"`
	Table     *wTable     `xml:"tbl"`
}

type wParagraph struct {
	Props *wPPr  `xml:"pPr"`
	Runs  []wRun `xml:"r"`
}

// wPPr 段落属性。
type wPPr struct {
	Style     *wVal   `xml:"pStyle"`
	Justify   *wVal   `xml:"jc"`
	Numbering *wNumPr `xml:"numPr"`
}

// wNumPr 编号属性（存在即表示该段是列表项）。
type wNumPr struct{}

// wVal 带 w:val 属性的元素。
type wVal struct {
	Val string `xml:"val,attr"`
}

type wRun struct {
	Props  *wRPr   `xml:"rPr"`
	Text   []wText `xml:"t"`
	Tabs   []wTab  `xml:"tab"`
	Breaks []wBr   `xml:"br"`
}

type wText struct {
	Value string `xml:",chardata"`
}

type wTab struct{}

type wBr struct{}

// wRPr 字符属性。
type wRPr struct {
	Bold      *wToggle `xml:"b"`
	Italic    *wToggle `xml:"i"`
	Underline *wVal    `xml:"u"`
	Color     *wVal    `xml:"color"`
	Highlight *wVal    `xml:"highlight"`
}

// wToggle 开关属性（w:val 省略即视为开）。
type wToggle struct {
	Val string `xml:"val,attr"`
}

type wTable struct {
	Rows []wRow `xml:"tr"`
}

type wRow struct {
	Cells []wCell `xml:"tc"`
}

type wCell struct {
	Props  *wTcPr   `xml:"tcPr"`
	Blocks []wBlock `xml:",any"`
}

// wTcPr 单元格属性。
type wTcPr struct {
	GridSpan *wVal    `xml:"gridSpan"`
	VMerge   *wVMerge `xml:"vMerge"`
	Shading  *wShd    `xml:"shd"`
	Valign   *wVal    `xml:"vAlign"`
}

// wVMerge 垂直合并：val=continue 表示续接上一行的合并格。
type wVMerge struct {
	Val string `xml:"val,attr"`
}

// wShd 底纹（fill 是底色）。
type wShd struct {
	Fill string `xml:"fill,attr"`
}

// parseWordprocessingML 把 word/document.xml 转成正文 HTML。
func parseWordprocessingML(data []byte) (string, error) {
	var doc wDocument
	if err := xml.Unmarshal(data, &doc); err != nil {
		return "", err
	}
	return renderBlocks(doc.Body.Blocks), nil
}

// renderBlocks 把块级元素序列拼成 HTML。
func renderBlocks(blocks []wBlock) string {
	var sb strings.Builder
	for _, b := range blocks {
		switch {
		case b.Paragraph != nil:
			sb.WriteString(renderParagraph(b.Paragraph))
		case b.Table != nil:
			sb.WriteString(renderDocxTable(b.Table))
		}
	}
	return sb.String()
}

// renderParagraph 渲染一个段落：标题 / 列表项 / 普通段落。
func renderParagraph(p *wParagraph) string {
	inner := renderRuns(p.Runs)
	if strings.TrimSpace(stripTags(inner)) == "" && inner == "" {
		return ""
	}

	tag := "p"
	style := ""

	if p.Props != nil {
		if p.Props.Style != nil {
			if h, ok := headingTag(p.Props.Style.Val); ok {
				tag = h
			}
		}
		if p.Props.Justify != nil {
			if s, ok := alignStyle(p.Props.Justify.Val); ok {
				style = s
			}
		}
		if p.Props.Numbering != nil {
			// 列表项：用 ul/li 表达（层级信息丢失，但正文可读性保住了）
			return "<ul><li>" + inner + "</li></ul>"
		}
	}

	open := "<" + tag
	if style != "" {
		open += " style=\"" + style + "\""
	}
	open += ">"
	return open + inner + "</" + tag + ">"
}

// headingTag 把段落样式名映射成标题标签。
func headingTag(style string) (string, bool) {
	s := strings.TrimSpace(style)
	if s == "" {
		return "", false
	}
	if s == "Title" {
		return "h1", true
	}
	lower := strings.ToLower(s)
	if !strings.HasPrefix(lower, "heading") {
		return "", false
	}
	digits := lower[len("heading"):]
	if len(digits) == 0 {
		return "", false
	}
	for _, r := range digits {
		if r < '1' || r > '6' {
			return "", false
		}
	}
	return "h" + digits, true
}

// alignStyle 把 w:jc 值映射成 text-align 样式。
func alignStyle(val string) (string, bool) {
	switch strings.TrimSpace(val) {
	case "center":
		return "text-align:center", true
	case "right", "end":
		return "text-align:right", true
	case "both", "distribute":
		return "text-align:justify", true
	default:
		return "", false
	}
}

// renderRuns 渲染一个段落的全部 run。
func renderRuns(runs []wRun) string {
	var sb strings.Builder
	for _, r := range runs {
		sb.WriteString(renderRun(r))
	}
	return sb.String()
}

// renderRun 渲染一个 run（文本 + 字符属性）。
func renderRun(r wRun) string {
	var text strings.Builder
	for _, t := range r.Text {
		text.WriteString(t.Value)
	}
	for range r.Tabs {
		text.WriteString(" ")
	}
	for range r.Breaks {
		text.WriteString("\n")
	}
	value := text.String()
	if value == "" {
		return ""
	}

	tag := ""
	switch {
	case r.Props != nil && toggleOn(r.Props.Bold):
		tag = "strong"
	case r.Props != nil && toggleOn(r.Props.Italic):
		tag = "em"
	case r.Props != nil && r.Props.Underline != nil && r.Props.Underline.Val != "none":
		tag = "u"
	}

	escaped := escapeHTML(value)
	if tag != "" {
		escaped = "<" + tag + ">" + escaped + "</" + tag + ">"
	}

	if style := runStyle(r.Props); style != "" {
		return "<span style=\"" + style + "\">" + escaped + "</span>"
	}
	return escaped
}

// toggleOn 判断开关属性是否打开（w:val 省略、true、1 都算开）。
func toggleOn(t *wToggle) bool {
	if t == nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(t.Val)) {
	case "", "true", "1", "on":
		return true
	default:
		return false
	}
}

// runStyle 把字符属性里的颜色/底色转成 style。
func runStyle(p *wRPr) string {
	if p == nil {
		return ""
	}
	var styles []string
	if p.Color != nil {
		if c := wordColor(p.Color.Val); c != "" {
			styles = append(styles, "color:"+c)
		}
	}
	if p.Highlight != nil {
		if c, ok := highlightColor(p.Highlight.Val); ok {
			styles = append(styles, "background-color:"+c)
		}
	}
	return strings.Join(styles, ";")
}

// highlightColor 把 Word 的高亮色名映射成十六进制。
func highlightColor(val string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(val)) {
	case "yellow":
		return "#ffff00", true
	case "green":
		return "#00ff00", true
	case "cyan":
		return "#00ffff", true
	case "magenta":
		return "#ff00ff", true
	case "blue":
		return "#0000ff", true
	case "red":
		return "#ff0000", true
	case "darkBlue":
		return "#000080", true
	case "darkGreen":
		return "#008000", true
	case "darkCyan":
		return "#008080", true
	case "darkMagenta":
		return "#800080", true
	case "darkRed":
		return "#800000", true
	case "darkYellow":
		return "#808000", true
	case "darkGray":
		return "#808080", true
	case "lightGray":
		return "#c0c0c0", true
	case "black":
		return "#000000", true
	case "white":
		return "#ffffff", true
	default:
		return "", false
	}
}

// renderDocxTable 渲染表格（含合并单元格与底色）。
func renderDocxTable(t *wTable) string {
	if len(t.Rows) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("<table><tbody>")
	for _, row := range t.Rows {
		sb.WriteString("<tr>")
		for _, cell := range row.Cells {
			sb.WriteString(renderCell(cell))
		}
		sb.WriteString("</tr>")
	}
	sb.WriteString("</tbody></table>")
	return sb.String()
}

// renderCell 渲染一个单元格。
func renderCell(c wCell) string {
	content := renderBlocks(c.Blocks)
	if strings.TrimSpace(content) == "" {
		content = "<p></p>"
	}

	attrs := ""
	if c.Props != nil {
		if c.Props.GridSpan != nil {
			if n, err := strconv.Atoi(strings.TrimSpace(c.Props.GridSpan.Val)); err == nil && n > 1 {
				attrs += " colspan=\"" + strconv.Itoa(n) + "\""
			}
		}
		var styles []string
		if c.Props.Shading != nil {
			if color := wordColor(c.Props.Shading.Fill); color != "" {
				styles = append(styles, "background-color:"+color)
			}
		}
		if c.Props.Valign != nil {
			switch strings.ToLower(strings.TrimSpace(c.Props.Valign.Val)) {
			case "center":
				styles = append(styles, "text-align:center")
			case "bottom":
				styles = append(styles, "vertical-align:bottom")
			case "top":
				styles = append(styles, "vertical-align:top")
			}
		}
		if len(styles) > 0 {
			attrs += " style=\"" + strings.Join(styles, ";") + "\""
		}
	}
	return "<td" + attrs + ">" + content + "</td>"
}

// escapeHTML 转义文本内容（与前端 contract-render.ts 的转义规则一致）。
func escapeHTML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	return s
}

// stripTags 去掉 HTML 标签，只留文本（用于判断段落是否为空）。
func stripTags(s string) string {
	var b strings.Builder
	depth := 0
	for _, r := range s {
		switch {
		case r == '<':
			depth++
		case r == '>':
			if depth > 0 {
				depth--
			}
		case depth == 0:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// UnmarshalXML 按元素名分派：正文里的块级元素只有段落（w:p）与表格（w:tbl）。
//
// 不能靠 struct tag 的 ",any" 自动分派——Go 的 encoding/xml 在 ",any" 捕获到
// 元素后，是按**子元素名**去匹配目标 struct 的字段的；而 wBlock 的字段名恰好
// 就是 "p"/"tbl"（元素本身不是它们的子元素），于是两个指针都为 nil、整段丢失。
// 这里自己按 start.Name.Local 分派，行为才与预期一致。
func (b *wBlock) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	switch start.Name.Local {
	case "p":
		var p wParagraph
		if err := d.DecodeElement(&p, &start); err != nil {
			return err
		}
		b.Paragraph = &p
		return nil
	case "tbl":
		var t wTable
		if err := d.DecodeElement(&t, &start); err != nil {
			return err
		}
		b.Table = &t
		return nil
	default:
		// 其余块级元素（分节符等）直接跳过。
		return d.Skip()
	}
}

// wordColor 把 Word 的颜色值（RRGGBB，无 # 前缀）转成 #rrggbb。
//
// Word 的 w:color/w:shd 用的是不带 # 的十六进制，且 auto 表示「自动」（跟随主题），
// 这类值一律忽略——交给默认样式决定颜色。
func wordColor(val string) string {
	v := strings.TrimSpace(val)
	if v == "" || strings.EqualFold(v, "auto") {
		return ""
	}
	v = strings.TrimPrefix(v, "#")
	if len(v) == 3 {
		// 少数文档写三位缩写，展开成六位。
		v = string([]byte{v[0], v[0], v[1], v[1], v[2], v[2]})
	}
	if len(v) != 6 {
		return ""
	}
	for _, r := range v {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return ""
		}
	}
	return "#" + strings.ToLower(v)
}
