package contract

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
)

// makeDocx 造一个最小 docx（zip 里只有 word/document.xml）用于测试。
func makeDocx(t *testing.T, documentXML string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	f, err := zw.Create("word/document.xml")
	if err != nil {
		t.Fatalf("create zip entry: %v", err)
	}
	if _, err := f.Write([]byte(documentXML)); err != nil {
		t.Fatalf("write document.xml: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}
	return buf.Bytes()
}

func TestParseDocxParagraphsAndRuns(t *testing.T) {
	xml := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">` +
		`<w:body>` +
		`<w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>产品销售合同</w:t></w:r></w:p>` +
		`<w:p><w:r><w:rPr><w:b/></w:rPr><w:t>卖方</w:t></w:r><w:r><w:t>：</w:t></w:r>` +
		`<w:r><w:rPr><w:i/><w:color w:val="FF0000"/></w:rPr><w:t>某某公司</w:t></w:r></w:p>` +
		`<w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:t>居中段落</w:t></w:r></w:p>` +
		`</w:body></w:document>`

	out, err := ParseDocx(makeDocx(t, xml))
	if err != nil {
		t.Fatalf("ParseDocx: %v", err)
	}
	for _, want := range []string{
		"<h1>产品销售合同</h1>",
		"<strong>卖方</strong>",
		"<em",
		"color:#ff0000",
		"text-align:center",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("docx html missing %q:\n%s", want, out)
		}
	}
}

// 字号与行距必须原样带过去：打印基线是 12pt/1.9 行高，Word 原文多是 9pt
// 单倍行距，丢了字号行距原 2 页的合同会被撑到 4 页（issue#1 反馈）。
func TestParseDocxFontSizeAndSpacing(t *testing.T) {
	xml := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">` +
		`<w:body>` +
		// 9pt（sz=18 半点）+ 精确行距 360twips=18pt + 段前 120twips=6pt
		`<w:p><w:pPr><w:spacing w:before="120" w:line="360" w:lineRule="exact" /></w:pPr>` +
		`<w:r><w:rPr><w:sz w:val="18" /></w:rPr><w:t>九磅正文</w:t></w:r></w:p>` +
		// 无 spacing 的普通段落：按 Word 默认补单倍行距与零段距
		`<w:p><w:r><w:rPr><w:sz w:val="21" /></w:rPr><w:t>默认段落</w:t></w:r></w:p>` +
		`</w:body></w:document>`

	out, err := ParseDocx(makeDocx(t, xml))
	if err != nil {
		t.Fatalf("ParseDocx: %v", err)
	}
	for _, want := range []string{
		"font-size:9pt",      // sz=18 半点 → 9pt
		"line-height:18pt",   // 360twips 精确行距 → 18pt
		"margin-top:6pt",     // 120twips 段前 → 6pt
		"font-size:10.5pt",   // sz=21 半点 → 10.5pt
		"line-height:normal", // 无 spacing → 单倍行距
		"margin:0",           // 无 spacing → 段前后 0
	} {
		if !strings.Contains(out, want) {
			t.Errorf("docx html missing %q:\n%s", want, out)
		}
	}
}

func TestParseDocxTable(t *testing.T) {
	xml := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">` +
		`<w:body>` +
		`<w:tbl><w:tr>` +
		`<w:tc><w:tcPr><w:shd w:fill="E8EEF7"/></w:tcPr><w:p><w:r><w:t>卖方</w:t></w:r></w:p></w:tc>` +
		`<w:tc><w:tcPr><w:gridSpan w:val="2"/></w:tcPr><w:p><w:r><w:t>买方</w:t></w:r></w:p></w:tc>` +
		`</w:tr></w:tbl>` +
		`</w:body></w:document>`

	out, err := ParseDocx(makeDocx(t, xml))
	if err != nil {
		t.Fatalf("ParseDocx: %v", err)
	}
	for _, want := range []string{
		"<table>",
		"<td",
		"background-color:#e8eef7",
		`colspan="2"`,
		"卖方",
		"买方",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("docx table html missing %q:\n%s", want, out)
		}
	}
}

func TestParseDocxRejectsNonDocx(t *testing.T) {
	if _, err := ParseDocx([]byte("not a zip")); err == nil {
		t.Fatal("non-docx input should be rejected")
	}
	if _, err := ParseDocx(nil); err == nil {
		t.Fatal("empty input should be rejected")
	}
}

// 导入结果必须能过应用自己的清洗白名单（结构不被降级）。
func TestParseDocxOutputSurvivesSanitize(t *testing.T) {
	xml := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">` +
		`<w:body>` +
		`<w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>标题</w:t></w:r></w:p>` +
		`<w:tbl><w:tr><w:tc><w:tcPr><w:shd w:fill="E8EEF7"/></w:tcPr><w:p><w:r><w:t>单元格</w:t></w:r></w:p></w:tc></w:tr></w:tbl>` +
		`</w:body></w:document>`

	out, err := ParseDocx(makeDocx(t, xml))
	if err != nil {
		t.Fatalf("ParseDocx: %v", err)
	}
	clean, err := SanitizeHTML(out)
	if err != nil {
		t.Fatalf("sanitize: %v", err)
	}
	if !strings.Contains(clean, "<h1>") {
		t.Errorf("heading should survive sanitize: %s", clean)
	}
	if !strings.Contains(clean, "<table>") {
		t.Errorf("table should survive sanitize: %s", clean)
	}
}

// TestParseDocxRealSample 用一份「像真的一样」的 Word 销售合同样本验证解析：
// 标题、居中段落、加粗、斜体红字、两张带底色的表格都要保留。
//
// 样本在测试里现造（不读 tmp/ 下的文件）：tmp/ 不入库，
// 依赖外部文件会让这个用例在全新检出上直接跳过，等于没有覆盖。
func TestParseDocxRealSample(t *testing.T) {
	documentXML := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">` +
		`<w:body>` +
		`<w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>产品销售合同</w:t></w:r></w:p>` +
		`<w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:t>合同编号：HT-2026-001</w:t></w:r></w:p>` +
		`<w:p><w:r><w:rPr><w:b/></w:rPr><w:t>卖方（供方）：</w:t></w:r><w:r><w:t>某某科技有限公司</w:t></w:r></w:p>` +
		`<w:p><w:r><w:rPr><w:i/><w:color w:val="FF0000"/></w:rPr><w:t>付款方式：签订后 3 个工作日内付清全款</w:t></w:r></w:p>` +
		`<w:tbl>` +
		`<w:tr>` +
		`<w:tc><w:tcPr><w:shd w:fill="E8EEF7"/></w:tcPr><w:p><w:r><w:t>卖方（供方）</w:t></w:r></w:p></w:tc>` +
		`<w:tc><w:tcPr><w:shd w:fill="E8EEF7"/></w:tcPr><w:p><w:r><w:t>买方（需方）</w:t></w:r></w:p></w:tc>` +
		`</w:tr></w:tbl>` +
		`<w:tbl>` +
		`<w:tr>` +
		`<w:tc><w:tcPr><w:shd w:fill="DCE6F1"/></w:tcPr><w:p><w:r><w:rPr><w:b/></w:rPr><w:t>产品名称</w:t></w:r></w:p></w:tc>` +
		`<w:tc><w:tcPr><w:shd w:fill="DCE6F1"/></w:tcPr><w:p><w:r><w:rPr><w:b/></w:rPr><w:t>数量</w:t></w:r></w:p></w:tc>` +
		`</w:tr>` +
		`<w:tr>` +
		`<w:tc><w:p><w:r><w:t>工业交换机</w:t></w:r></w:p></w:tc>` +
		`<w:tc><w:p><w:r><w:t>2</w:t></w:r></w:p></w:tc>` +
		`</w:tr></w:tbl>` +
		`</w:body></w:document>`

	out, err := ParseDocx(makeDocx(t, documentXML))
	if err != nil {
		t.Fatalf("ParseDocx: %v", err)
	}

	for _, want := range []string{
		"<h1>产品销售合同</h1>",
		"合同编号：HT-2026-001",
		"<strong>卖方（供方）：</strong>",
		"<em>",
		"color:#ff0000",
		"<table>",
		"卖方（供方）",
		"买方（需方）",
		"工业交换机",
		"background-color:#e8eef7",
		"background-color:#dce6f1",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("parsed docx missing %q:\n%s", want, out)
		}
	}

	// 解析结果必须能过清洗白名单，结构不被降级。
	clean, err := SanitizeHTML(out)
	if err != nil {
		t.Fatalf("sanitize: %v", err)
	}
	if strings.Count(clean, "<table>") != strings.Count(out, "<table>") {
		t.Errorf("tables should survive sanitize:\n%s", clean)
	}
}

// issue #1 的 WPS 样本：发票类型用 Wingdings 2 的 w:sym 画复选框（00A3 → □）。
// 不解析 w:sym 时，导入后「普票 / 增票」前的勾选框会整个消失。
func TestParseDocxWpsWingdingsCheckboxSymbol(t *testing.T) {
	documentXML := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">` +
		`<w:body><w:p>` +
		`<w:r><w:t>发票类型</w:t></w:r>` +
		`<w:r><w:sym w:font="Wingdings 2" w:char="00A3"/></w:r>` +
		`<w:r><w:t>普票</w:t></w:r>` +
		`<w:r><w:sym w:font="Wingdings 2" w:char="00A3"/></w:r>` +
		`<w:r><w:t>增票</w:t></w:r>` +
		`<w:r><w:sym w:font="Wingdings 2" w:char="0052"/></w:r>` +
		`<w:r><w:sym w:font="Wingdings 2" w:char="0053"/></w:r>` +
		`<w:r><w:sym w:font="Wingdings 2" w:char="00FF"/></w:r>` +
		`</w:p></w:body></w:document>`
	out, err := ParseDocx(makeDocx(t, documentXML))
	if err != nil {
		t.Fatalf("ParseDocx: %v", err)
	}
	for _, want := range []string{"发票类型", "□", "普票", "增票", "☑", "☒"} {
		if !strings.Contains(out, want) {
			t.Errorf("parsed docx missing %q: %s", want, out)
		}
	}
	// 未知符号不凭空造字形。
	if strings.Contains(out, "\uFFFD") {
		t.Errorf("unknown symbol should be skipped: %s", out)
	}
	clean, err := SanitizeHTML(out)
	if err != nil || !strings.Contains(clean, "□") {
		t.Errorf("checkbox should survive sanitize: %v %s", err, clean)
	}
}

