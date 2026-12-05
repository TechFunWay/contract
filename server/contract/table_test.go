package contract

import (
	"strings"
	"testing"

	"golang.org/x/net/html"
)

func TestAmountToCnyUppercase(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"100", "壹佰元整"},
		{"100.5", "壹佰元伍角整"},
		{"100.05", "壹佰元零伍分"},
		{"0", "零元整"},
		{"2400", "贰仟肆佰元整"},
		{"2400.5", "贰仟肆佰元伍角整"},
		{"1", "壹元整"},
		{"10", "壹拾元整"},
		{"1000", "壹仟元整"},
		{"10000", "壹万元整"},
		{"100000000", "壹亿元整"},
		{"1234.56", "壹仟贰佰叁拾肆元伍角陆分"},
		{"￥1,200.00", "壹仟贰佰元整"},
		{"1200元", "壹仟贰佰元整"},
		{"abc", ""},
		{"-100", ""},
		{"", ""},
	}
	for _, c := range cases {
		if got := AmountToCnyUppercase(c.in); got != c.want {
			t.Errorf("AmountToCnyUppercase(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestNormalizeTableColumns(t *testing.T) {
	fields, err := normalizeFields([]Field{
		{
			Key:   "products",
			Label: "产品清单",
			Type:  "table",
			Columns: []Column{
				{Key: "", Label: "序号", Type: "index"},
				{Key: "c2", Label: "产品名称", Type: "text", Source: "name"},
				{Key: "c3", Label: "总金额", Type: "number", Formula: "c2*c1"},
			},
			Table: &TableOptions{
				HeaderBg:    "#E8EEF7",
				BorderColor: "red",
				ShowTotal:   true,
				TotalColumn: "c3",
				TotalLabel:  "  ",
			},
		},
	})
	if err != nil {
		t.Fatalf("normalizeFields: %v", err)
	}
	f := fields[0]
	if f.Type != "table" {
		t.Fatalf("type = %q, want table", f.Type)
	}
	if len(f.Columns) != 3 {
		t.Fatalf("columns = %d, want 3", len(f.Columns))
	}
	if f.Columns[0].Key != "c1" {
		t.Errorf("auto column key = %q, want c1", f.Columns[0].Key)
	}
	if f.Table == nil {
		t.Fatal("table options should be normalized")
	}
	if f.Table.HeaderBg != "#e8eef7" {
		t.Errorf("header_bg = %q, want #e8eef7", f.Table.HeaderBg)
	}
	if f.Table.BorderColor != "" {
		t.Errorf("illegal border_color should be dropped, got %q", f.Table.BorderColor)
	}
	if f.Table.TotalLabel != "合计" {
		t.Errorf("total_label = %q, want 合计", f.Table.TotalLabel)
	}
}

func TestNormalizeTableRejectsBadFormula(t *testing.T) {
	_, err := normalizeFields([]Field{
		{
			Key:   "t",
			Label: "表格",
			Type:  "table",
			Columns: []Column{
				{Key: "c1", Label: "金额", Type: "number", Formula: "c1*c2"},
			},
		},
	})
	if err == nil {
		t.Fatal("formula referencing unknown column should be rejected")
	}
}

func TestNormalizeTableRequiresColumns(t *testing.T) {
	_, err := normalizeFields([]Field{
		{Key: "t", Label: "表格", Type: "table"},
	})
	if err == nil {
		t.Fatal("table field without columns should be rejected")
	}
}

func TestRenderTableHTML(t *testing.T) {
	f := Field{
		Key:   "products",
		Label: "产品清单",
		Type:  "table",
		Columns: []Column{
			{Key: "c1", Label: "序号", Type: "index"},
			{Key: "c2", Label: "产品名称", Type: "text"},
			{Key: "c3", Label: "数量", Type: "number"},
			{Key: "c4", Label: "单价", Type: "number"},
			{Key: "c5", Label: "总金额", Type: "number", Formula: "c3*c4"},
		},
		Table: &TableOptions{
			HeaderBg:    "#e8eef7",
			BorderColor: "#94a3b8",
			ShowTotal:   true,
			TotalColumn: "c5",
			TotalLabel:  "合计",
			AmountUpper: true,
		},
	}
	value := "[{\"c2\":\"产品A\",\"c3\":\"2\",\"c4\":\"1200\"},{\"c2\":\"产品B\",\"c3\":\"1\",\"c4\":\"800\"}]"

	out := renderNodeHTML(renderTable(f, value))
	for _, want := range []string{
		"<thead>", "<tbody>", "<tfoot>",
		"产品名称", "总金额",
		"background-color:#e8eef7",
		"3,200.00", // 2*1200 + 1*800
		"叁仟贰佰元整",   // 金额大写
		"合计",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("rendered table missing %q:\n%s", want, out)
		}
	}
	// 序号列按行序生成 1、2
	if !strings.Contains(out, ">1<") || !strings.Contains(out, ">2<") {
		t.Errorf("index column should render row numbers:\n%s", out)
	}
	// 计算列：2*1200=2400，1*800=800
	if !strings.Contains(out, "2,400") || !strings.Contains(out, "800") {
		t.Errorf("formula column should render computed values:\n%s", out)
	}
}

func TestRenderTableEscapesHTML(t *testing.T) {
	f := Field{
		Type:    "table",
		Columns: []Column{{Key: "c1", Label: "名称", Type: "text"}},
	}
	out := renderNodeHTML(renderTable(f, "[{\"c1\":\"<script>alert(1)</script>\"}]"))
	if strings.Contains(out, "<script>") {
		t.Errorf("cell text must be escaped:\n%s", out)
	}
}

func TestRenderContentReplacesTablePlaceholder(t *testing.T) {
	fields := []Field{
		{
			Key:   "products",
			Label: "产品清单",
			Type:  "table",
			Columns: []Column{
				{Key: "c1", Label: "产品名称", Type: "text"},
			},
		},
	}
	content := "<p>清单：</p><div class=\"ct-table\" data-field=\"products\" contenteditable=\"false\">【产品清单】</div>"
	out := RenderContent(content, fields, map[string]string{
		"products": "[{\"c1\":\"产品A\"}]",
	})
	if !strings.Contains(out, "<table") {
		t.Errorf("table placeholder should be replaced:\n%s", out)
	}
	if strings.Contains(out, "ct-table\" data-field") {
		t.Errorf("placeholder div should be gone:\n%s", out)
	}
	if !strings.Contains(out, "产品A") {
		t.Errorf("table row value missing:\n%s", out)
	}
}

func TestSanitizeKeepsTablePlaceholder(t *testing.T) {
	clean, err := SanitizeHTML("<div class=\"ct-table\" data-field=\"products\" contenteditable=\"false\">【产品清单】</div>")
	if err != nil {
		t.Fatalf("sanitize: %v", err)
	}
	if !strings.Contains(clean, `class="ct-table"`) || !strings.Contains(clean, `data-field="products"`) {
		t.Errorf("table placeholder should survive sanitize: %s", clean)
	}
}

func TestSanitizeDropsForeignDivClass(t *testing.T) {
	clean, err := SanitizeHTML("<div class=\"evil\" data-field=\"products\">x</div>")
	if err != nil {
		t.Fatalf("sanitize: %v", err)
	}
	if strings.Contains(clean, "evil") {
		t.Errorf("unknown class should be dropped: %s", clean)
	}
}

func TestFormatMoney(t *testing.T) {
	cases := []struct {
		in   float64
		want string
	}{
		{0, "0.00"},
		{1600, "1,600.00"},
		{1234567.891, "1,234,567.89"},
		{-1500, "-1,500.00"},
		{999, "999.00"},
	}
	for _, c := range cases {
		if got := formatMoney(c.in); got != c.want {
			t.Errorf("formatMoney(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}

// renderNodeHTML 把节点渲染成 HTML 字符串（测试里比对用）。
func renderNodeHTML(node *html.Node) string {
	var sb strings.Builder
	if err := html.Render(&sb, node); err != nil {
		return ""
	}
	return sb.String()
}

func TestTableFooterSpans(t *testing.T) {
	cols := []Column{
		{Key: "c1", Label: "序号", Type: "index"},
		{Key: "c2", Label: "产品名称", Type: "text"},
		{Key: "c3", Label: "数量", Type: "number"},
		{Key: "c4", Label: "单价", Type: "number"},
		{Key: "c5", Label: "总金额", Type: "number"},
	}
	// 合计列 c5（索引 4）：标签跨 4 列，金额跨 1 列
	label, value := footerSpans(cols, "c5")
	if label != 4 || value != 1 {
		t.Errorf("footerSpans(c5) = (%d, %d), want (4, 1)", label, value)
	}
	// 合计列不存在：标签 1 列，金额占满其余
	label, value = footerSpans(cols, "nope")
	if label != 1 || value != 4 {
		t.Errorf("footerSpans(missing) = (%d, %d), want (1, 4)", label, value)
	}
}
