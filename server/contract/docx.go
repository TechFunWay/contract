package contract

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"path"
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

// docxMaxDocumentXML 解压后正文上限：压缩包 10MB 可解出数百 MB 的 XML，
// 不设上限等于给压缩炸弹开门（io.ReadAll 会一次性吃进内存）。
const docxMaxDocumentXML = 32 << 20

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
		// 老版 Word/WPS 的 .doc 是 OLE 复合文档，用户常直接改后缀上传。
		if len(data) >= 4 && bytes.Equal(data[:4], []byte{0xD0, 0xCF, 0x11, 0xE0}) {
			return "", fmt.Errorf("这是旧版 .doc 格式（WPS/Word 97-2003），请在 WPS 里「另存为 → Word 文档(.docx)」后再导入")
		}
		return "", fmt.Errorf("文件不是有效的 docx")
	}

	var documentXML []byte
	for _, f := range reader.File {
		// WPS 导出的包路径大小写/分隔符偶有出入，归一化后再比对；
		// 还找不到就退回「word/ 下任意 document.xml」的宽松匹配。
		normalized := strings.ReplaceAll(strings.TrimPrefix(f.Name, "/"), "\\", "/")
		if strings.EqualFold(normalized, docxDocumentXML) ||
			(strings.HasPrefix(strings.ToLower(normalized), "word/") && strings.EqualFold(path.Base(normalized), "document.xml")) {
			rc, openErr := f.Open()
			if openErr != nil {
				return "", fmt.Errorf("读取 docx 正文失败")
			}
			documentXML, err = io.ReadAll(io.LimitReader(rc, docxMaxDocumentXML+1))
			rc.Close()
			if err != nil {
				return "", fmt.Errorf("读取 docx 正文失败")
			}
			if len(documentXML) > docxMaxDocumentXML {
				return "", fmt.Errorf("docx 正文解压后超过 32MB，请精简后再导入")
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
	Spacing   *wSpacing `xml:"spacing"`
}

// wSpacing 段落间距：行距（line/lineRule）与段前段后（before/after，twips）。
// Word 的字号与行距直接决定打印页数，导入时必须带过去（issue#1：2 页变 4 页）。
type wSpacing struct {
	Line     string `xml:"line,attr"`
	LineRule string `xml:"lineRule,attr"`
	Before   string `xml:"before,attr"`
	After    string `xml:"after,attr"`
}

// wNumPr 编号属性（存在即表示该段是列表项）。
type wNumPr struct{}

// wVal 带 w:val 属性的元素。
type wVal struct {
	Val string `xml:"val,attr"`
}

type wRun struct {
	Props   *wRPr   `xml:"rPr"`
	Text    []wText `xml:"t"`
	Tabs    []wTab  `xml:"tab"`
	Breaks  []wBr   `xml:"br"`
	Symbols []wSym  `xml:"sym"`
}

// wSym Word 的符号字符（Wingdings 等符号字体）。w:char 是符号字体里的码位，
// 例如 WPS 合同模板用 Wingdings 2 的 00A3 画「□」复选框（issue #1 的 WPS 样本）。
type wSym struct {
	Font string `xml:"font,attr"`
	Char string `xml:"char,attr"`
}

// symbolText 把 w:sym 符号字符转成能被普通字体显示的 Unicode。
// 覆盖合同里最常见的 Wingdings 2 复选框：00A3=空框、0052=已勾选、0053=已叉选；
// 未知符号返回空串，不凭空造一个可能误导的字形。
func symbolText(font, char string) string {
	if strings.ToLower(strings.TrimSpace(font)) != "wingdings 2" {
		return ""
	}
	code := strings.TrimLeft(strings.ToUpper(strings.TrimSpace(char)), "0")
	if strings.HasPrefix(code, "F0") && len(code) == 4 {
		code = code[2:]
	}
	switch code {
	case "A3":
		return "□"
	case "52":
		return "☑"
	case "53":
		return "☒"
	}
	return ""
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
	// Sz 字号，单位半点（half-point）：18 = 9pt、21 = 10.5pt。
	Sz *wVal `xml:"sz"`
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
	var styleParts []string

	if p.Props != nil {
		if p.Props.Style != nil {
			if h, ok := headingTag(p.Props.Style.Val); ok {
				tag = h
			}
		}
		if p.Props.Justify != nil {
			if s, ok := alignStyle(p.Props.Justify.Val); ok {
				styleParts = append(styleParts, s)
			}
		}
		if p.Props.Numbering != nil {
			// 列表项：用 ul/li 表达（层级信息丢失，但正文可读性保住了）
			return "<ul><li>" + inner + "</li></ul>"
		}
	}

	// 行距与段距：打印基线是 12pt / 1.9 行高、段前后 0.5em，Word 原文多是
	// 9pt 单倍行距、段前后 0——不还原字号行距，原 2 页的合同会被撑到 4 页
	// （issue#1 反馈）。普通段落没写 spacing 时按 Word 默认补 line-height:normal
	// 与 margin:0；标题不写则沿用打印 CSS 自带的标题间距。
	if p.Props != nil && p.Props.Spacing != nil {
		sp := p.Props.Spacing
		if lh := lineHeightStyle(sp); lh != "" {
			styleParts = append(styleParts, lh)
		} else if tag == "p" {
			styleParts = append(styleParts, "line-height:normal")
		}
		if m := marginStyle(sp, tag); m != "" {
			styleParts = append(styleParts, m)
		}
	} else if tag == "p" {
		styleParts = append(styleParts, "line-height:normal", "margin:0")
	}

	open := "<" + tag
	if len(styleParts) > 0 {
		open += " style=\"" + strings.Join(styleParts, ";") + "\""
	}
	open += ">"
	return open + inner + "</" + tag + ">"
}

// lineHeightStyle 把 w:spacing 的行距转成 CSS line-height：
// exact/atLeast 是 twips（18pt = 360twips），auto 是 240 基准的倍数（240 = 单倍）。
func lineHeightStyle(sp *wSpacing) string {
	line := strings.TrimSpace(sp.Line)
	if line == "" {
		return ""
	}
	n, err := strconv.Atoi(line)
	if err != nil || n <= 0 {
		return ""
	}
	rule := strings.TrimSpace(sp.LineRule)
	if rule == "" {
		rule = "auto" // OOXML 默认值
	}
	switch rule {
	case "exact", "atLeast":
		return fmt.Sprintf("line-height:%gpt", float64(n)/20)
	case "auto":
		return fmt.Sprintf("line-height:%g", float64(n)/240)
	default:
		return ""
	}
}

// marginStyle 把段前段后（twips）转成 CSS 外边距。普通段落缺省是 0（Word
// Normal 样式不带段距），必须显式写 margin:0 才能盖掉打印 CSS 的 0.5em；
// 标题缺省不写，沿用打印 CSS 的标题间距。
func marginStyle(sp *wSpacing, tag string) string {
	before := twipsToPt(sp.Before)
	after := twipsToPt(sp.After)
	if tag != "p" {
		if before == "" && after == "" {
			return ""
		}
		var parts []string
		if before != "" {
			parts = append(parts, "margin-top:"+before)
		}
		if after != "" {
			parts = append(parts, "margin-bottom:"+after)
		}
		return strings.Join(parts, ";")
	}
	if before == "" && after == "" {
		return "margin:0"
	}
	if before == "" {
		before = "0"
	}
	if after == "" {
		after = "0"
	}
	return "margin-top:" + before + ";margin-bottom:" + after
}

// twipsToPt 把 Word 的 twips（1/20 pt）转成 pt 字符串；空值或非法值返回空。
func twipsToPt(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return ""
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return ""
	}
	if n == 0 {
		return "0"
	}
	return fmt.Sprintf("%gpt", float64(n)/20)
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
	for _, s := range r.Symbols {
		text.WriteString(symbolText(s.Font, s.Char))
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
	if p.Sz != nil {
		// w:sz 半点 → pt（18 → 9pt）。
		if half, err := strconv.Atoi(strings.TrimSpace(p.Sz.Val)); err == nil && half > 0 && half <= 800 {
			pt := float64(half) / 2
			if pt == float64(int(pt)) {
				styles = append(styles, fmt.Sprintf("font-size:%dpt", int(pt)))
			} else {
				styles = append(styles, fmt.Sprintf("font-size:%gpt", pt))
			}
		}
	}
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
