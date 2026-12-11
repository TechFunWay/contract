package contract

import (
	"encoding/json"
	"regexp"
	"strings"
)

// Field 是模板字段定义（也随合同快照存储）。key 是正文占位符的稳定标识，
// 生成后不可改（正文里的 data-field 靠它对应）；label 是展示名。
type Field struct {
	Key         string   `json:"key"`
	Label       string   `json:"label"`
	Type        string   `json:"type"`
	Required    bool     `json:"required"`
	Placeholder string   `json:"placeholder,omitempty"`
	// DefaultValue 默认文本：生成合同时自动带入（可再手改）。
	DefaultValue string  `json:"default_value,omitempty"`
	Options     []string `json:"options,omitempty"`
	Width       string   `json:"width,omitempty"`

	// Columns / Table 仅 type=table 时有意义：
	// Columns 定义表格的列（列标题、录入控件、来源映射、计算式），
	// Table 定义表格外观（表头底色、边框色）与合计行。
	Columns []Column      `json:"columns,omitempty"`
	Table   *TableOptions `json:"table,omitempty"`
	// Customer 客户档案带入映射：填写页该字段旁出「选客户」按钮，
	// 选中客户后按此属性（name/address/...）一键带入值。
	Customer string `json:"customer,omitempty"`
}

// Column 表格的一列定义。
type Column struct {
	Key     string   `json:"key"`
	Label   string   `json:"label"`
	Type    string   `json:"type"`
	Width   string   `json:"width,omitempty"`
	Source  string   `json:"source,omitempty"`
	Formula string   `json:"formula,omitempty"`
	Options []string `json:"options,omitempty"`
}

// TableOptions 表格外观与合计行配置。
type TableOptions struct {
	HeaderBg    string `json:"header_bg,omitempty"`
	BorderColor string `json:"border_color,omitempty"`
	ShowTotal   bool   `json:"show_total,omitempty"`
	TotalColumn string `json:"total_column,omitempty"`
	TotalLabel  string `json:"total_label,omitempty"`
	AmountUpper bool   `json:"amount_upper,omitempty"`
}

// 字段类型与填写宽度枚举。
var fieldTypes = map[string]bool{
	"text": true, "textarea": true, "number": true, "date": true, "select": true,
	"table": true,
}

// 表格列的录入控件类型。
var columnTypes = map[string]bool{
	"text": true, "number": true, "index": true, "select": true,
}

// 表格列可从产品库自动带入的属性。
var columnSources = map[string]bool{
	"name": true, "spec": true, "manufacturer": true, "unit": true,
	"price": true, "remark": true,
}

var fieldKeyRe = regexp.MustCompile(`[^A-Za-z0-9_-]+`)

// colorRe 只认 #rgb / #rrggbb：颜色最终会进 style 属性，必须防 CSS 注入。
var colorRe = regexp.MustCompile(`^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`)

// widthRe 只认「数字 + %/px」，避免任意字符串进 style。
var widthRe = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)?(?:%|px)$`)

// parseFields 反序列化字段定义 JSON；空串视为无字段。
func parseFields(raw string) ([]Field, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	var fields []Field
	if err := json.Unmarshal([]byte(raw), &fields); err != nil {
		return nil, err
	}
	return fields, nil
}

// marshalFields 序列化字段定义；nil 存空串。
func marshalFields(fields []Field) (string, error) {
	if len(fields) == 0 {
		return "", nil
	}
	data, err := json.Marshal(fields)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// normalizeFields 校验并规范化字段定义：
//   - key 缺省自动补 field_N，非法字符替换为下划线，模板内必须唯一；
//   - label 必填；type 必须在枚举内；select 至少一个选项；width 只认 full/half；
//   - type=table 时列定义必须非空，列 key 模板内唯一，formula 引用的列必须存在。
func normalizeFields(fields []Field) ([]Field, error) {
	normalized := make([]Field, 0, len(fields))
	used := map[string]bool{}
	next := 1
	for _, f := range fields {
		label := strings.TrimSpace(f.Label)
		if label == "" {
			return nil, errInvalidFields
		}
		typ := strings.TrimSpace(f.Type)
		if typ == "" {
			typ = "text"
		}
		if !fieldTypes[typ] {
			return nil, errInvalidFields
		}

		key := fieldKeyRe.ReplaceAllString(strings.TrimSpace(f.Key), "_")
		for key == "" || used[key] {
			key = "field_" + itoa(next)
			next++
		}
		used[key] = true

		var options []string
		if typ == "select" {
			for _, opt := range f.Options {
				if opt = strings.TrimSpace(opt); opt != "" {
					options = append(options, opt)
				}
			}
			if len(options) == 0 {
				return nil, errInvalidFields
			}
		}

		width := strings.TrimSpace(f.Width)
		if width != "half" {
			width = "full"
		}

		field := Field{
			Key:          key,
			Label:        label,
			Type:         typ,
			Required:     f.Required,
			Placeholder:  strings.TrimSpace(f.Placeholder),
			DefaultValue: strings.TrimSpace(f.DefaultValue),
			Customer:     customerAttr(f.Customer),
			Options:      options,
			Width:        width,
		}

		if typ == "table" {
			cols, table, err := normalizeTable(f.Columns, f.Table)
			if err != nil {
				return nil, err
			}
			field.Columns = cols
			field.Table = table
		}

		normalized = append(normalized, field)
	}
	return normalized, nil
}

// customerAttr 校验客户档案带入映射：只认已知属性，脏值直接丢弃。
func customerAttr(v string) string {
	v = strings.TrimSpace(v)
	switch v {
	case "", "name", "address", "legal_person", "contact", "phone", "tax_no", "bank_account", "bank":
		return v
	default:
		return ""
	}
}

// normalizeTable 规范化表格列定义与表格外观。
// 列 key 缺省自动补 c1、c2…；列标题必填；列 type 必须在枚举内；
// formula 只能引用本表已存在的列；颜色只认 #rgb/#rrggbb。
func normalizeTable(columns []Column, table *TableOptions) ([]Column, *TableOptions, error) {
	if len(columns) == 0 {
		return nil, nil, errInvalidFields
	}

	used := map[string]bool{}
	cols := make([]Column, 0, len(columns))
	for _, c := range columns {
		label := strings.TrimSpace(c.Label)
		if label == "" {
			return nil, nil, errInvalidFields
		}
		typ := strings.TrimSpace(c.Type)
		if typ == "" {
			typ = "text"
		}
		if !columnTypes[typ] {
			return nil, nil, errInvalidFields
		}

		key := fieldKeyRe.ReplaceAllString(strings.TrimSpace(c.Key), "_")
		for key == "" || used[key] {
			key = "c" + itoa(len(cols)+1)
		}
		used[key] = true

		var options []string
		if typ == "select" {
			for _, opt := range c.Options {
				if opt = strings.TrimSpace(opt); opt != "" {
					options = append(options, opt)
				}
			}
			if len(options) == 0 {
				return nil, nil, errInvalidFields
			}
		}

		source := strings.TrimSpace(c.Source)
		if source != "" && !columnSources[source] {
			source = ""
		}

		width := strings.TrimSpace(c.Width)
		if width != "" && !widthRe.MatchString(width) {
			width = ""
		}

		cols = append(cols, Column{
			Key:     key,
			Label:   label,
			Type:    typ,
			Width:   width,
			Source:  source,
			Formula: strings.TrimSpace(c.Formula),
			Options: options,
		})
	}

	// 计算列引用的列必须存在，且不能自引用。
	for _, c := range cols {
		if c.Formula == "" {
			continue
		}
		for _, ref := range splitFormula(c.Formula) {
			if ref == c.Key || !used[ref] {
				return nil, nil, errInvalidFields
			}
		}
	}

	opts := &TableOptions{}
	if table != nil {
		opts = table
	}
	normalized := &TableOptions{
		HeaderBg:    normalizeColor(opts.HeaderBg),
		BorderColor: normalizeColor(opts.BorderColor),
		ShowTotal:   opts.ShowTotal,
		TotalColumn: strings.TrimSpace(opts.TotalColumn),
		TotalLabel:  strings.TrimSpace(opts.TotalLabel),
		AmountUpper: opts.AmountUpper,
	}
	if normalized.TotalLabel == "" {
		normalized.TotalLabel = "合计"
	}
	if normalized.TotalColumn != "" && !used[normalized.TotalColumn] {
		normalized.TotalColumn = ""
	}

	return cols, normalized, nil
}

// normalizeColor 只放行 #rgb / #rrggbb，其余回落空串（渲染时用默认色）。
func normalizeColor(v string) string {
	v = strings.TrimSpace(v)
	if v == "" || !colorRe.MatchString(v) {
		return ""
	}
	return strings.ToLower(v)
}

// splitFormula 把计算式拆成引用的列 key（以 * 连接）。
func splitFormula(formula string) []string {
	parts := strings.Split(formula, "*")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
