package contract

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"strings"
	"testing"
)

// unzipParts 解开发出的 docx，返回「部件路径 → 内容」。
func unzipParts(t *testing.T, data []byte) map[string]string {
	t.Helper()
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("导出结果不是合法 zip：%v", err)
	}
	parts := make(map[string]string, len(reader.File))
	for _, f := range reader.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("打开 %s：%v", f.Name, err)
		}
		content, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatalf("读取 %s：%v", f.Name, err)
		}
		parts[f.Name] = string(content)
	}
	return parts
}

// assertWellFormed 校验一段 XML 能被流式解析（Word 对残缺 XML 会直接报文档损坏）。
func assertWellFormed(t *testing.T, part, content string) {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(content))
	for {
		_, err := dec.Token()
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatalf("%s 不是合法 XML：%v", part, err)
		}
	}
}

func exportTestParts(t *testing.T, html string) map[string]string {
	t.Helper()
	data, err := ExportDocx(html, "测试合同")
	if err != nil {
		t.Fatalf("ExportDocx: %v", err)
	}
	return unzipParts(t, data)
}

// docx 包必须齐全，且每个部件都是合法 XML——缺 Content_Types 或关系文件，
// Word/WPS 会判定文件损坏、打不开。
func TestExportDocxPackageParts(t *testing.T) {
	parts := exportTestParts(t, "<p>正文</p>")

	required := []string{
		"[Content_Types].xml",
		"_rels/.rels",
		"word/document.xml",
		"word/styles.xml",
		"word/numbering.xml",
		"word/_rels/document.xml.rels",
		"docProps/core.xml",
		"docProps/app.xml",
	}
	for _, name := range required {
		if _, ok := parts[name]; !ok {
			t.Errorf("缺少部件 %s", name)
		}
	}
	for name, content := range parts {
		assertWellFormed(t, name, content)
	}
	if !strings.Contains(parts["[Content_Types].xml"], "wordprocessingml.document.main+xml") {
		t.Error("Content_Types 缺少 document 主部件声明")
	}
	if !strings.Contains(parts["docProps/core.xml"], "测试合同") {
		t.Error("文档属性里没有合同标题")
	}
}

// 页面必须是 A4 且留白与打印页一致，否则导出的页数与打印版对不上。
func TestExportDocxSectionProps(t *testing.T) {
	doc := exportTestParts(t, "<p>正文</p>")["word/document.xml"]
	for _, want := range []string{
		`<w:pgSz w:w="11906" w:h="16838"/>`,
		`w:top="1134"`, `w:right="1020" w:bottom="1134" w:left="1020"`,
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("分节属性缺少 %q", want)
		}
	}
}

// 标题与正文的默认版式必须来自打印页 CSS：h1 18pt 居中加粗、正文 12pt / 1.9 倍行距。
func TestExportDocxParagraphStyles(t *testing.T) {
	doc := exportTestParts(t,
		"<h1>产品销售合同</h1>"+
			"<h2>第一条 产品</h2>"+
			"<p>卖方与买方经协商一致。</p>",
	)["word/document.xml"]

	// h1：Heading1 样式、18pt（w:sz 36 半点）、加粗、居中、段后 360 twips
	for _, want := range []string{
		`<w:pStyle w:val="Heading1"/>`,
		`<w:sz w:val="36"/><w:szCs w:val="36"/>`,
		`<w:b/><w:bCs/>`,
		`<w:jc w:val="center"/>`,
		`w:after="360"`,
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("h1 段落缺少 %q", want)
		}
	}
	// h2：15pt（30 半点），段前 1em = 300 twips
	if !strings.Contains(doc, `<w:sz w:val="30"/>`) || !strings.Contains(doc, `w:before="300"`) {
		t.Error("h2 字号或段前间距不对")
	}
	// 正文：12pt（24 半点）、两端对齐、1.9 倍行距（456）
	for _, want := range []string{
		`<w:sz w:val="24"/><w:szCs w:val="24"/>`,
		`<w:jc w:val="both"/>`,
		`w:line="456" w:lineRule="auto"`,
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("正文段落缺少 %q", want)
		}
	}
}

// docx 导入带回的字号、行距、段距必须原样写回去，否则导出会撑成另一份排版。
func TestExportDocxKeepsImportedInlineStyle(t *testing.T) {
	doc := exportTestParts(t,
		`<p style="font-size: 9pt; line-height: normal; margin: 0">一行九号字条款</p>`,
	)["word/document.xml"]

	for _, want := range []string{
		`<w:sz w:val="18"/>`,             // 9pt
		`w:line="240" w:lineRule="auto"`, // 单倍行距
		`w:before="0" w:after="0"`,       // 段前后 0
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("行内样式未写回：缺少 %q", want)
		}
	}
}

// 行内格式：加粗、斜体、下划线、字号与颜色。
func TestExportDocxInlineRuns(t *testing.T) {
	doc := exportTestParts(t,
		`<p>卖方：<strong>某某公司</strong>，`+
			`<em>备注</em>，<u>下划线</u>，`+
			`<span style="font-size: 10.5pt; color: #ff0000">红字</span></p>`,
	)["word/document.xml"]

	for _, want := range []string{
		"<w:b/><w:bCs/>",
		"<w:i/><w:iCs/>",
		`<w:u w:val="single"/>`,
		`<w:sz w:val="21"/>`, // 10.5pt
		`<w:color w:val="ff0000"/>`,
		"某某公司",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("行内格式缺少 %q", want)
		}
	}
}

// 填空位（.ct-blank）在打印页是 8em 下划线，导出成 8 个全角空格加下划线。
func TestExportDocxBlankPlaceholder(t *testing.T) {
	doc := exportTestParts(t, `<p>签约地点：<span class="ct-blank"></span></p>`)["word/document.xml"]

	blank := strings.Repeat("\u3000", docxBlankCharCount)
	if !strings.Contains(doc, blank) {
		t.Error("填空位没有输出全角空格下划线")
	}
	if !strings.Contains(doc, `<w:u w:val="single"/>`) {
		t.Error("填空位没有下划线格式")
	}
}

// 表格：框线、列网格、跨列合并、底色、对齐与表头加粗都要在。
func TestExportDocxTable(t *testing.T) {
	doc := exportTestParts(t,
		`<table class="ct-table" style="width:100%;border-collapse:collapse;margin:8px 0;">`+
			`<thead><tr>`+
			`<th style="text-align:center;background-color:#f2f2f2">名称</th>`+
			`<th>数量</th>`+
			`</tr></thead>`+
			`<tbody>`+
			`<tr><td>A 型</td><td style="text-align:right">2</td></tr>`+
			`<tr><td colspan="2">合计：2</td></tr>`+
			`</tbody></table>`,
	)["word/document.xml"]

	for _, want := range []string{
		"<w:tbl>",
		`<w:tblW w:w="5000" w:type="pct"/>`,
		`w:color="999999"`,        // 框线颜色与打印页一致
		`<w:gridSpan w:val="2"/>`, // 合计行跨两列
		`<w:shd w:val="clear" w:color="auto" w:fill="f2f2f2"/>`, // 表头底色
		`<w:jc w:val="right"/>`,                                 // 数字列右对齐
		`<w:sz w:val="21"/>`,                                    // ct-table 10.5pt
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("表格缺少 %q", want)
		}
	}
	// 三段 tr：表头 1 行 + 数据 2 行
	if got := strings.Count(doc, "<w:tr>"); got != 3 {
		t.Errorf("表格行数 = %d，期望 3", got)
	}
}

// rowspan 的续行要补上 vMerge 占位格，否则 Word 里合并格会把整行挤乱。
func TestExportDocxTableRowspan(t *testing.T) {
	doc := exportTestParts(t,
		`<table><tbody>`+
			`<tr><td rowspan="2">合并</td><td>A</td></tr>`+
			`<tr><td>B</td></tr>`+
			`</tbody></table>`,
	)["word/document.xml"]

	if !strings.Contains(doc, `<w:vMerge w:val="restart"/>`) {
		t.Error("缺少 vMerge restart")
	}
	if !strings.Contains(doc, `<w:vMerge/>`) {
		t.Error("缺少续行 vMerge 占位")
	}
	if got := strings.Count(doc, "<w:tc>"); got != 4 {
		t.Errorf("单元格数 = %d，期望 4（首行 2 + 次行合并续格 1 + B 1）", got)
	}
}

// 列表要引用 numbering.xml 的编号定义，否则 Word 里会退化成普通缩进段落。
func TestExportDocxLists(t *testing.T) {
	parts := exportTestParts(t,
		"<ul><li>一到货验收</li><li>二付款</li></ul>"+
			"<ol><li>第一步</li></ol>",
	)
	doc := parts["word/document.xml"]

	if !strings.Contains(doc, `<w:numPr><w:ilvl w:val="0"/><w:numId w:val="1"/></w:numPr>`) {
		t.Error("无序列表没有引用 bullet 编号")
	}
	if !strings.Contains(doc, `<w:numPr><w:ilvl w:val="0"/><w:numId w:val="2"/></w:numPr>`) {
		t.Error("有序列表没有引用 decimal 编号")
	}
	numbering := parts["word/numbering.xml"]
	for _, want := range []string{`w:abstractNumId="0"`, `w:abstractNumId="1"`, `w:numFmt w:val="decimal"`} {
		if !strings.Contains(numbering, want) {
			t.Errorf("numbering.xml 缺少 %q", want)
		}
	}
}

// 导出的 docx 必须能被本应用自己的导入解析回来（Word 标准包 + 标题层级保留），
// 这是「产物能被 Word 打开」在没有 Word 的机器上最接近的自动验证。
func TestExportDocxRoundTripImport(t *testing.T) {
	data, err := ExportDocx(
		"<h1>产品销售合同</h1><p>卖方：<strong>某某公司</strong></p><table><tbody>"+
			"<tr><td>A 型</td><td>2</td></tr></tbody></table>", "产品销售合同")
	if err != nil {
		t.Fatalf("ExportDocx: %v", err)
	}

	html, err := ParseDocx(data)
	if err != nil {
		t.Fatalf("本应用无法解析导出的 docx：%v", err)
	}
	// 导入侧会把 run 级加粗还原成 <strong> 包在标题里，所以这里校验「文本不丢、
	// 标题层级保留、加粗保留」，不比对逐字节结构。
	for _, want := range []string{
		"<h1",
		"产品销售合同",
		"<strong>某某公司</strong>",
		"A 型",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("回导结果缺少 %q：\n%s", want, html)
		}
	}
}

// 空正文、纯空白、异常字符都不能让导出失败或产出坏包。
func TestExportDocxEdgeCases(t *testing.T) {
	for name, input := range map[string]string{
		"空串":   "",
		"纯空白":  "   \n\t ",
		"控制字符": "<p>正常\u0001文本</p>",
	} {
		data, err := ExportDocx(input, "")
		if err != nil {
			t.Errorf("%s：ExportDocx 报错 %v", name, err)
			continue
		}
		parts := unzipParts(t, data)
		assertWellFormed(t, name+" document.xml", parts["word/document.xml"])
		if !strings.Contains(parts["word/document.xml"], "</w:body>") {
			t.Errorf("%s：document.xml 结构不完整", name)
		}
	}
}

func TestSafeDocxFileName(t *testing.T) {
	cases := map[string]string{
		"产品销售合同":             "产品销售合同",
		"a/b:c*d?e\"f<g>h|i": "abcdefghi",
		"   ":                "合同",
		"":                   "合同",
	}
	for input, want := range cases {
		if got := safeDocxFileName(input); got != want {
			t.Errorf("safeDocxFileName(%q) = %q，期望 %q", input, got, want)
		}
	}
	if got := safeDocxFileName(strings.Repeat("长", 100)); len([]rune(got)) != 60 {
		t.Errorf("超长标题未截断：%d 字符", len([]rune(got)))
	}
}
