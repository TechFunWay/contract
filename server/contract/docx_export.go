package contract

// 合同导出 docx：把服务端渲染好的合同正文（rendered 快照 HTML）转成 Word 文档。
//
// 这是 docx.go 的反向路径：docx.go 把 Word 的 WordprocessingML 解析成可编辑 HTML，
// 这里把最终定稿的 HTML 重新写出 WordprocessingML，打进一个最小可打开的 .docx 包
// （[Content_Types].xml + _rels/.rels + word/document.xml + word/styles.xml +
// word/numbering.xml + docProps/*）。
//
// 版式一律按打印页（web/src/views/ContractPrintView.vue）对齐：A4 纸、上下 20mm /
// 左右 18mm 内边距、正文 12pt / 1.9 倍行距、标题 18/15/13pt、表格边框 1px #999 +
// 内边距 6px 10px、表格字段（table.ct-table）10.5pt。粉丝要求「导出 docx 与打印版
// 一致」（GitHub issue#1），所以打印页的版式值在这里是唯一真源的另一半：改打印页
// CSS 的版式必须同步这里的常量。

import (
	"archive/zip"
	"bytes"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html"
)

// ---- 版式常量（对应打印页 .paper / .contract-body 的 CSS）----
const (
	docxPageWidthTwips  = 11906 // A4 宽 210mm
	docxPageHeightTwips = 16838 // A4 高 297mm
	docxMarginTopTwips  = 1134  // 上下留白 20mm
	docxMarginSideTwips = 1020  // 左右留白 18mm
	// 版心宽度：表格 100% 宽就是这一段的宽度。
	docxBodyWidthTwips = docxPageWidthTwips - 2*docxMarginSideTwips

	docxBodyFontPt       = 12.0 // .contract-body font-size 12pt
	docxBodyLineTwips    = 456  // line-height 1.9（w:line 以 240 为单倍）
	docxBodySpacingTwips = 120  // 段落 0.5em 段前段后（12pt 的一半）
	docxTableFontPt      = 10.5 // table.ct-table font-size 10.5pt

	docxTableBorderSz    = 6        // 1px ≈ 0.75pt，w:sz 单位 1/8 pt
	docxTableBorderColor = "999999" // td/th border 1px solid #999
	docxCellPadTwips     = 90       // 单元格内边距 6px ≈ 4.5pt
	docxCellPadSideTwips = 150      // 单元格内边距 10px ≈ 7.5pt

	docxListMaxLevel = 4 // numbering.xml 里定义的列表层级数

	docxBulletNumID  = 1 // numbering.xml 的无序列表 numId
	docxDecimalNumID = 2 // numbering.xml 的有序列表 numId
)

// docxBlankCharCount 打印页的填空位是一条 8em 长的下划线（.ct-blank min-width: 8em），
// Word 里用 8 个全角空格加单下划线近似——全角字符宽度正好 1em。
const docxBlankCharCount = 8

// blankSpanClass 填空位 span 的 class（与 render.go / 打印页 CSS 一致）。
const blankSpanClass = "ct-blank"

// ExportDocx 把渲染好的合同正文生成 .docx 字节流。
//
// renderedHTML 是合同快照里的 rendered（已过白名单清洗、占位符已替换）；
// title 写进文档属性，供 Word 的标题栏与「另存为」默认文件名使用。
func ExportDocx(renderedHTML, title string) ([]byte, error) {
	nodes, err := parseFragment(renderedHTML)
	if err != nil {
		return nil, fmt.Errorf("解析合同正文：%w", err)
	}

	body := renderDocxBlocks(nodes, blockContext{fontPt: docxBodyFontPt})
	documentXML := docxDocumentHeader + "<w:body>" + body + docxSectionProps + "</w:body></w:document>"
	return packDocx(documentXML, title)
}

// ---- 段落与块级排版 ----

// blockContext 块级渲染上下文：列表层级、继承字号、单元格内的对齐与加粗。
type blockContext struct {
	listKind  string  // "" / "ul" / "ol"
	listLevel int     // 1 起，0 表示不在列表里
	fontPt    float64 // 继承字号（表格单元格会换成表格字号）
	inCell    bool
	align     string // 单元格 text-align（空表示不强制）
	bold      bool   // 单元格 font-weight: bold / th
}

// paraStyle 一个段落的最终排版值：打印页 CSS 默认值 + 元素行内 style 覆盖。
type paraStyle struct {
	fontPt       float64
	bold         bool
	align        string // both / center / right / left，空表示不写 w:jc
	beforeTwips  int
	afterTwips   int
	lineTwips    int
	lineRule     string
	indentLeft   int
	indentFirst  int
	styleName    string // Heading1~6，供 Word 大纲与本应用回导识别
	numID        int
	numLevel     int
	borderBottom bool // <hr> 用段落下边框表达
}

// docxRunStyle 一段连续文字（run）的字符格式。
type docxRunStyle struct {
	bold      bool
	italic    bool
	underline bool
	strike    bool
	sup       bool
	sub       bool
	color     string  // #rrggbb，空表示跟随默认
	fill      string  // 底色 #rrggbb
	fontPt    float64 // 0 表示跟随文档默认
}

// docxBlockTags 参与块级排版的标签（sanitize.go 白名单的子集）。
var docxBlockTags = map[string]bool{
	"p": true, "div": true, "h1": true, "h2": true, "h3": true, "h4": true,
	"h5": true, "h6": true, "blockquote": true, "li": true, "ul": true,
	"ol": true, "table": true, "hr": true,
}

// docxContainerBlockTags 会打断段落、但自身按块级再展开的标签（div / li 内嵌块）。
var docxContainerBlockTags = map[string]bool{
	"p": true, "div": true, "h1": true, "h2": true, "h3": true, "h4": true,
	"h5": true, "h6": true, "blockquote": true, "table": true, "ul": true,
	"ol": true, "hr": true,
}

// renderDocxBlocks 把一串块级/行内节点渲染成 WordprocessingML 片段。
// 连续的行内节点会被攒成一个段落（与浏览器把裸文本包进匿名块的行为一致）。
func renderDocxBlocks(nodes []*html.Node, ctx blockContext) string {
	var sb strings.Builder
	pending := make([]*html.Node, 0, 4)

	flush := func() {
		if len(pending) == 0 {
			return
		}
		sb.WriteString(renderDocxParagraph(nil, pending, ctx))
		pending = pending[:0]
	}

	for _, node := range nodes {
		if node.Type == html.TextNode {
			if strings.TrimSpace(node.Data) != "" {
				pending = append(pending, node)
			}
			continue
		}
		if node.Type != html.ElementNode {
			continue
		}

		tag := strings.ToLower(node.Data)
		// div 只有含块级子元素时才当容器展开，否则与 p 等价（打印页里两者都是块）。
		if !docxBlockTags[tag] || (tag == "div" && !hasBlockChild(node)) {
			pending = append(pending, node)
			continue
		}

		flush()
		switch tag {
		case "ul", "ol":
			sb.WriteString(renderDocxList(node, ctx, tag))
		case "table":
			sb.WriteString(renderDocxHTMLTable(node, ctx))
		case "hr":
			sb.WriteString(renderDocxRule(ctx))
		default:
			sb.WriteString(renderDocxParagraph(node, directChildren(node), ctx))
		}
	}
	flush()
	return sb.String()
}

// hasBlockChild 判断元素是否含块级子元素（决定 div 当容器还是当段落）。
func hasBlockChild(node *html.Node) bool {
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if child.Type != html.ElementNode {
			continue
		}
		if docxContainerBlockTags[strings.ToLower(child.Data)] {
			return true
		}
	}
	return false
}

// renderDocxList 渲染 ul/ol，列表项文字与嵌套子列表分别输出段落。
func renderDocxList(list *html.Node, ctx blockContext, kind string) string {
	inner := ctx
	inner.listKind = kind
	inner.listLevel = ctx.listLevel + 1

	var sb strings.Builder
	for _, child := range directChildren(list) {
		switch strings.ToLower(child.Data) {
		case "li":
			sb.WriteString(renderDocxListItem(child, inner))
		case "ul", "ol":
			sb.WriteString(renderDocxList(child, inner, strings.ToLower(child.Data)))
		}
	}
	return sb.String()
}

// renderDocxListItem 渲染列表项：本项文字成一段，嵌在项内的子列表接在后面。
func renderDocxListItem(li *html.Node, ctx blockContext) string {
	var sb strings.Builder
	inline := make([]*html.Node, 0, 4)

	for _, child := range directChildren(li) {
		tag := strings.ToLower(child.Data)
		switch tag {
		case "ul", "ol":
			sb.WriteString(renderDocxParagraph(li, inline, ctx))
			inline = inline[:0]
			sb.WriteString(renderDocxList(child, ctx, tag))
		case "p", "div":
			sb.WriteString(renderDocxParagraph(child, directChildren(child), ctx))
		default:
			inline = append(inline, child)
		}
	}
	sb.WriteString(renderDocxParagraph(li, inline, ctx))
	return sb.String()
}

// renderDocxParagraph 渲染一个段落（elem 为 nil 表示没有元素包裹的裸行内串）。
func renderDocxParagraph(elem *html.Node, content []*html.Node, ctx blockContext) string {
	st := defaultParaStyle(elem, ctx)
	runs := renderDocxInline(content, docxRunStyle{fontPt: st.fontPt, bold: st.bold})
	return "<w:p>" + st.pPr() + runs + "</w:p>"
}

// defaultParaStyle 按标签给出打印页 CSS 的默认段落样式，再叠加元素行内 style。
func defaultParaStyle(elem *html.Node, ctx blockContext) paraStyle {
	fontPt := ctx.fontPt
	if fontPt <= 0 {
		fontPt = docxBodyFontPt
	}
	st := paraStyle{
		fontPt:      fontPt,
		bold:        ctx.bold,
		align:       "both", // .contract-body p { text-align: justify }
		beforeTwips: docxBodySpacingTwips,
		afterTwips:  docxBodySpacingTwips,
		lineTwips:   docxBodyLineTwips,
		lineRule:    "auto",
	}
	// 表格单元格里不强制两端对齐，对齐交给 td 的 text-align。
	if ctx.inCell {
		st.align = ""
	}
	if ctx.align != "" {
		st.align = ctx.align
	}

	tag := ""
	if elem != nil {
		tag = strings.ToLower(elem.Data)
	}
	switch tag {
	case "h1":
		st.fontPt, st.bold, st.align = 18, true, "center"
		st.beforeTwips, st.afterTwips = 0, 360 // margin: 0 0 1em（18pt）
		st.styleName = "Heading1"
	case "h2":
		st.fontPt, st.bold, st.align = 15, true, "left"
		st.beforeTwips, st.afterTwips = 300, 150 // margin: 1em 0 0.5em
		st.styleName = "Heading2"
	case "h3":
		st.fontPt, st.bold, st.align = 13, true, "left"
		st.beforeTwips, st.afterTwips = 260, 104 // margin: 1em 0 0.4em
		st.styleName = "Heading3"
	case "h4":
		st.fontPt, st.bold, st.align = 12, true, "left"
		st.styleName = "Heading4"
	case "h5":
		st.fontPt, st.bold, st.align = 10, true, "left"
		st.styleName = "Heading5"
	case "h6":
		st.fontPt, st.bold, st.align = 8, true, "left"
		st.styleName = "Heading6"
	case "blockquote":
		st.indentLeft = 720
	case "li":
		st.beforeTwips, st.afterTwips = 0, 0
		if numID := listNumID(ctx.listKind); numID > 0 {
			st.numID = numID
			st.numLevel = clampListLevel(ctx.listLevel)
		}
	}

	if elem != nil {
		applyParaStyleAttr(&st, elem)
	}
	return st
}

// applyParaStyleAttr 用元素行内 style 覆盖段落默认值。
// 行内 style 来自 docx 导入保真（字号、行距、段距），是打印页版式的真实来源。
func applyParaStyleAttr(st *paraStyle, elem *html.Node) {
	decls := parseStyleDecls(elem)
	if v, ok := decls["text-align"]; ok {
		st.align = cssAlign(v)
	}
	if v, ok := decls["font-size"]; ok {
		if pt, ok := cssLengthPt(v, st.fontPt); ok {
			st.fontPt = pt
		}
	}
	if v, ok := decls["font-weight"]; ok {
		st.bold = cssBold(v)
	}
	if v, ok := decls["line-height"]; ok {
		applyLineHeight(st, v)
	}
	if v, ok := decls["margin"]; ok {
		applyMarginShorthand(st, v, st.fontPt)
	}
	if v, ok := decls["margin-top"]; ok {
		if n, ok := cssLengthTwips(v, st.fontPt); ok {
			st.beforeTwips = n
		}
	}
	if v, ok := decls["margin-bottom"]; ok {
		if n, ok := cssLengthTwips(v, st.fontPt); ok {
			st.afterTwips = n
		}
	}
	if v, ok := decls["text-indent"]; ok {
		if n, ok := cssLengthTwips(v, st.fontPt); ok {
			st.indentFirst = n
		}
	}
}

// applyLineHeight 把 CSS line-height 转成 Word 的行距：带单位的是固定值（exact），
// 纯数字是倍数（auto，240 为单倍），normal 为单倍。
func applyLineHeight(st *paraStyle, value string) {
	v := strings.TrimSpace(strings.ToLower(value))
	if v == "" {
		return
	}
	if v == "normal" {
		st.lineTwips, st.lineRule = 240, "auto"
		return
	}
	if strings.HasSuffix(v, "pt") || strings.HasSuffix(v, "px") || strings.HasSuffix(v, "em") {
		if pt, ok := cssLengthPt(v, docxBodyFontPt); ok && pt > 0 {
			st.lineTwips, st.lineRule = int(math.Round(pt*20)), "exact"
			return
		}
	}
	if f, err := strconv.ParseFloat(v, 64); err == nil && f > 0 {
		st.lineTwips, st.lineRule = int(math.Round(f*240)), "auto"
	}
}

// applyMarginShorthand 解析 margin 简写（1~4 个值），只取上下两个方向。
func applyMarginShorthand(st *paraStyle, value string, basePt float64) {
	parts := strings.Fields(value)
	if len(parts) == 0 {
		return
	}
	// margin 简写：1 值=四周、2 值=上下/左右、3 值=上/左右/下、4 值=上/右/下/左。
	top := parts[0]
	bottom := parts[0]
	if len(parts) >= 3 {
		bottom = parts[2]
	}
	if n, ok := cssLengthTwips(top, basePt); ok {
		st.beforeTwips = n
	}
	if n, ok := cssLengthTwips(bottom, basePt); ok {
		st.afterTwips = n
	}
}

// pPr 输出段落属性。before/after 总是写出（含 0），才能盖掉 Word Normal 样式的默认段距。
func (st paraStyle) pPr() string {
	var sb strings.Builder
	sb.WriteString("<w:pPr>")
	if st.styleName != "" {
		sb.WriteString(`<w:pStyle w:val="` + st.styleName + `"/>`)
	}
	if st.borderBottom {
		sb.WriteString(`<w:pBdr><w:bottom w:val="single" w:sz="6" w:space="1" w:color="999999"/></w:pBdr>`)
	}
	if st.numID > 0 {
		sb.WriteString(fmt.Sprintf(`<w:numPr><w:ilvl w:val="%d"/><w:numId w:val="%d"/></w:numPr>`, st.numLevel, st.numID))
	}
	sb.WriteString(fmt.Sprintf(`<w:spacing w:before="%d" w:after="%d" w:line="%d" w:lineRule="%s"/>`,
		st.beforeTwips, st.afterTwips, st.lineTwips, st.lineRule))
	if st.indentLeft > 0 || st.indentFirst > 0 {
		attrs := ""
		if st.indentLeft > 0 {
			attrs += fmt.Sprintf(` w:left="%d"`, st.indentLeft)
		}
		if st.indentFirst > 0 {
			attrs += fmt.Sprintf(` w:firstLine="%d"`, st.indentFirst)
		}
		sb.WriteString("<w:ind" + attrs + "/>")
	}
	if st.align != "" {
		sb.WriteString(`<w:jc w:val="` + st.align + `"/>`)
	}
	sb.WriteString("</w:pPr>")
	return sb.String()
}

// ---- 行内内容 ----

// renderDocxInline 渲染一串行内节点。
func renderDocxInline(nodes []*html.Node, rs docxRunStyle) string {
	var sb strings.Builder
	for _, node := range nodes {
		sb.WriteString(renderDocxInlineNode(node, rs))
	}
	return sb.String()
}

// renderDocxInlineNode 渲染单个行内节点，字符格式沿父级向下继承。
func renderDocxInlineNode(node *html.Node, rs docxRunStyle) string {
	switch node.Type {
	case html.TextNode:
		return rs.run(node.Data)
	case html.ElementNode:
	default:
		return ""
	}

	tag := strings.ToLower(node.Data)
	switch tag {
	case "br":
		return "<w:r><w:br/></w:r>"
	case "span":
		if hasClass(node, blankSpanClass) {
			return rs.blankRun()
		}
		return renderDocxInline(directChildren(node), applyRunStyleAttr(rs, node))
	case "strong", "b":
		next := applyRunStyleAttr(rs, node)
		next.bold = true
		return renderDocxInline(directChildren(node), next)
	case "em", "i":
		next := applyRunStyleAttr(rs, node)
		next.italic = true
		return renderDocxInline(directChildren(node), next)
	case "u":
		next := applyRunStyleAttr(rs, node)
		next.underline = true
		return renderDocxInline(directChildren(node), next)
	case "s":
		next := applyRunStyleAttr(rs, node)
		next.strike = true
		return renderDocxInline(directChildren(node), next)
	case "sup":
		next := applyRunStyleAttr(rs, node)
		next.sup = true
		return renderDocxInline(directChildren(node), next)
	case "sub":
		next := applyRunStyleAttr(rs, node)
		next.sub = true
		return renderDocxInline(directChildren(node), next)
	default:
		// a 等其余白名单行内标签：保留文字，不保留超链接目标
		// （合同正文里的链接极少，导出成静态文字比丢内容安全）。
		return renderDocxInline(directChildren(node), applyRunStyleAttr(rs, node))
	}
}

// applyRunStyleAttr 用元素行内 style 覆盖字符格式（位置在白名单里只可能是
// font-size / color / background-color / font-weight / font-style / text-decoration）。
func applyRunStyleAttr(rs docxRunStyle, elem *html.Node) docxRunStyle {
	decls := parseStyleDecls(elem)
	if v, ok := decls["font-size"]; ok {
		base := rs.fontPt
		if base <= 0 {
			base = docxBodyFontPt
		}
		if pt, ok := cssLengthPt(v, base); ok {
			rs.fontPt = pt
		}
	}
	if v, ok := decls["color"]; ok {
		if c := cssColor(v); c != "" {
			rs.color = c
		}
	}
	if v, ok := decls["background-color"]; ok {
		if c := cssColor(v); c != "" {
			rs.fill = c
		}
	}
	if v, ok := decls["font-weight"]; ok {
		rs.bold = cssBold(v)
	}
	if v, ok := decls["font-style"]; ok {
		rs.italic = strings.HasPrefix(strings.ToLower(strings.TrimSpace(v)), "italic")
	}
	if v, ok := decls["text-decoration"]; ok {
		lower := strings.ToLower(v)
		rs.underline = strings.Contains(lower, "underline")
		rs.strike = strings.Contains(lower, "line-through")
	}
	return rs
}

// run 输出一个文字 run；文本里的换行转成 w:br（导入时 w:br 就是还原成 \n 的）。
func (rs docxRunStyle) run(text string) string {
	if text == "" {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("<w:r>")
	sb.WriteString(rs.rPr())
	for i, segment := range strings.Split(text, "\n") {
		if i > 0 {
			sb.WriteString("<w:br/>")
		}
		if segment == "" {
			continue
		}
		sb.WriteString(`<w:t xml:space="preserve">` + xmlText(segment) + "</w:t>")
	}
	sb.WriteString("</w:r>")
	return sb.String()
}

// blankRun 输出填空位：8 个全角空格加下划线（打印页是一条 8em 长的下划线）。
func (rs docxRunStyle) blankRun() string {
	next := rs
	next.underline = true
	return next.run(strings.Repeat("\u3000", docxBlankCharCount))
}

// rPr 输出字符格式属性。
func (rs docxRunStyle) rPr() string {
	var sb strings.Builder
	sb.WriteString("<w:rPr>")
	if rs.bold {
		sb.WriteString("<w:b/><w:bCs/>")
	}
	if rs.italic {
		sb.WriteString("<w:i/><w:iCs/>")
	}
	if rs.strike {
		sb.WriteString("<w:strike/>")
	}
	if rs.underline {
		sb.WriteString(`<w:u w:val="single"/>`)
	}
	if rs.sup {
		sb.WriteString(`<w:vertAlign w:val="superscript"/>`)
	} else if rs.sub {
		sb.WriteString(`<w:vertAlign w:val="subscript"/>`)
	}
	if rs.color != "" {
		sb.WriteString(`<w:color w:val="` + hexNoHash(rs.color) + `"/>`)
	}
	if rs.fill != "" {
		sb.WriteString(`<w:shd w:val="clear" w:color="auto" w:fill="` + hexNoHash(rs.fill) + `"/>`)
	}
	if rs.fontPt > 0 {
		half := int(math.Round(rs.fontPt * 2)) // w:sz 单位是半点
		sb.WriteString(fmt.Sprintf(`<w:sz w:val="%d"/><w:szCs w:val="%d"/>`, half, half))
	}
	sb.WriteString("</w:rPr>")
	return sb.String()
}

// ---- 表格 ----

// docxTableCell 表格里一个单元格的排版结果；node 为 nil 表示该格由上方单元格
// 垂直合并而来（续格，只输出 vMerge 标记）。
type docxTableCell struct {
	node    *html.Node
	start   int
	span    int
	rowspan int
}

// docxTableRow 一行单元格（已按起始列排好序）。
type docxTableRow struct {
	cells []docxTableCell
}

// renderDocxHTMLTable 把 HTML 表格转成 w:tbl。
func renderDocxHTMLTable(table *html.Node, ctx blockContext) string {
	rows := collectTableRows(table)
	if len(rows) == 0 {
		return ""
	}

	fontPt := ctx.fontPt
	if fontPt <= 0 {
		fontPt = docxBodyFontPt
	}
	if hasClass(table, tablePlaceholderClass) {
		fontPt = docxTableFontPt // table.ct-table 的字号
	}

	laidOut, colCount := layoutTable(rows)
	colWidth := docxBodyWidthTwips / colCount

	var sb strings.Builder
	sb.WriteString("<w:tbl>")
	sb.WriteString(docxTableProps())
	sb.WriteString(docxTableGrid(colCount, colWidth))
	for _, row := range laidOut {
		sb.WriteString("<w:tr>")
		for _, cell := range row.cells {
			sb.WriteString(renderDocxHTMLTableCell(cell, colWidth, fontPt))
		}
		sb.WriteString("</w:tr>")
	}
	sb.WriteString("</w:tbl>")
	return sb.String()
}

// collectTableRows 收集表格里所有 tr（thead/tbody/tfoot 都算）。
func collectTableRows(table *html.Node) [][]*html.Node {
	var rows [][]*html.Node
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		for _, child := range directChildren(n) {
			switch strings.ToLower(child.Data) {
			case "tr":
				rows = append(rows, rowCells(child))
			case "thead", "tbody", "tfoot":
				walk(child)
			}
		}
	}
	walk(table)
	return rows
}

// rowCells 取一行里的 td/th。
func rowCells(tr *html.Node) []*html.Node {
	cells := make([]*html.Node, 0, 4)
	for _, child := range directChildren(tr) {
		switch strings.ToLower(child.Data) {
		case "td", "th":
			cells = append(cells, child)
		}
	}
	return cells
}

// layoutTable 把 colspan/rowspan 展开成网格：每行按起始列排好序，垂直合并的
// 续行补上占位格（node 为 nil），返回行数据与最大列数。
func layoutTable(rows [][]*html.Node) ([]docxTableRow, int) {
	// carry 记一个跨行单元格还要在后续几行里输出续格。
	type carry struct {
		span      int
		remaining int
	}
	pending := map[int]*carry{}

	out := make([]docxTableRow, 0, len(rows))
	colCount := 0

	for _, cells := range rows {
		placed := make([]docxTableCell, 0, len(cells)+len(pending))
		// 上一行留下的跨行单元格先占位，续格必须排在本行前面。
		for start, c := range pending {
			placed = append(placed, docxTableCell{start: start, span: c.span, rowspan: 1})
		}

		next := map[int]*carry{}
		col := 0
		for _, cell := range cells {
			for pending[col] != nil {
				col++
			}
			span := attrInt(cell, "colspan", 1)
			rowspan := attrInt(cell, "rowspan", 1)
			placed = append(placed, docxTableCell{node: cell, start: col, span: span, rowspan: rowspan})
			if rowspan > 1 {
				next[col] = &carry{span: span, remaining: rowspan - 1}
			}
			col += span
		}

		// 本行输出过的续格递减，还没并完的带到下一行。
		for start, c := range pending {
			c.remaining--
			if c.remaining > 0 {
				next[start] = c
			}
		}
		pending = next

		if len(placed) == 0 {
			out = append(out, docxTableRow{})
			continue
		}
		sort.Slice(placed, func(i, j int) bool { return placed[i].start < placed[j].start })
		if last := placed[len(placed)-1]; last.start+last.span > colCount {
			colCount = last.start + last.span
		}
		out = append(out, docxTableRow{cells: placed})
	}

	if colCount < 1 {
		colCount = 1
	}
	return out, colCount
}

// docxTableProps 表格整体属性：100% 宽、1px #999 全框线、与打印页一致的内边距。
func docxTableProps() string {
	var sb strings.Builder
	sb.WriteString("<w:tblPr>")
	sb.WriteString(`<w:tblW w:w="5000" w:type="pct"/>`)
	sb.WriteString("<w:tblBorders>")
	for _, side := range []string{"top", "left", "bottom", "right", "insideH", "insideV"} {
		sb.WriteString("<w:" + side + ` w:val="single" w:sz="` + strconv.Itoa(docxTableBorderSz) +
			`" w:space="0" w:color="` + docxTableBorderColor + `"/>`)
	}
	sb.WriteString("</w:tblBorders>")
	sb.WriteString("<w:tblCellMar>" +
		fmt.Sprintf(`<w:top w:w="%d" w:type="dxa"/>`, docxCellPadTwips) +
		fmt.Sprintf(`<w:left w:w="%d" w:type="dxa"/>`, docxCellPadSideTwips) +
		fmt.Sprintf(`<w:bottom w:w="%d" w:type="dxa"/>`, docxCellPadTwips) +
		fmt.Sprintf(`<w:right w:w="%d" w:type="dxa"/>`, docxCellPadSideTwips) +
		"</w:tblCellMar>")
	sb.WriteString("</w:tblPr>")
	return sb.String()
}

// docxTableGrid 列网格：正文宽度等分。
func docxTableGrid(colCount, colWidth int) string {
	var sb strings.Builder
	sb.WriteString("<w:tblGrid>")
	for i := 0; i < colCount; i++ {
		sb.WriteString(fmt.Sprintf(`<w:gridCol w:w="%d"/>`, colWidth))
	}
	sb.WriteString("</w:tblGrid>")
	return sb.String()
}

// renderDocxHTMLTableCell 渲染一个单元格：宽度、跨列/跨行、底色、对齐与加粗。
func renderDocxHTMLTableCell(cell docxTableCell, colWidth int, fontPt float64) string {
	var sb strings.Builder
	sb.WriteString("<w:tc><w:tcPr>")
	sb.WriteString(fmt.Sprintf(`<w:tcW w:w="%d" w:type="dxa"/>`, colWidth*cell.span))
	if cell.span > 1 {
		sb.WriteString(fmt.Sprintf(`<w:gridSpan w:val="%d"/>`, cell.span))
	}
	if cell.node == nil {
		sb.WriteString("<w:vMerge/>")
	} else if cell.rowspan > 1 {
		sb.WriteString(`<w:vMerge w:val="restart"/>`)
	}

	ctx := blockContext{fontPt: fontPt, inCell: true}
	if cell.node != nil {
		decls := parseStyleDecls(cell.node)
		if fill := cssColor(decls["background-color"]); fill != "" {
			sb.WriteString(`<w:shd w:val="clear" w:color="auto" w:fill="` + hexNoHash(fill) + `"/>`)
		}
		ctx.align = cssAlign(decls["text-align"])
		// 表头按打印页 CSS（th font-weight: 700）与浏览器默认加粗。
		if strings.EqualFold(cell.node.Data, "th") || cssBold(decls["font-weight"]) {
			ctx.bold = true
		}
	}
	sb.WriteString("</w:tcPr>")

	body := ""
	if cell.node != nil {
		body = renderDocxBlocks(directChildren(cell.node), ctx)
	}
	if strings.TrimSpace(body) == "" {
		body = "<w:p/>"
	}
	sb.WriteString(body)
	sb.WriteString("</w:tc>")
	return sb.String()
}

// renderDocxRule 把 <hr> 渲染成一个带下边框的空段落。
func renderDocxRule(ctx blockContext) string {
	st := defaultParaStyle(nil, ctx)
	st.borderBottom = true
	st.beforeTwips, st.afterTwips = 60, 60
	return "<w:p>" + st.pPr() + "</w:p>"
}

// ---- HTML 解析与 CSS 值转换的小工具 ----

// directChildren 取元素的直接子节点（只保留元素与文本节点）。
func directChildren(node *html.Node) []*html.Node {
	out := make([]*html.Node, 0, 4)
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == html.TextNode || child.Type == html.ElementNode {
			out = append(out, child)
		}
	}
	return out
}

// parseStyleDecls 取元素行内 style 的声明表（键为小写属性名）。
func parseStyleDecls(node *html.Node) map[string]string {
	for _, attr := range node.Attr {
		if !strings.EqualFold(attr.Key, "style") {
			continue
		}
		decls := make(map[string]string, 4)
		for _, decl := range strings.Split(attr.Val, ";") {
			parts := strings.SplitN(decl, ":", 2)
			if len(parts) != 2 {
				continue
			}
			key := strings.ToLower(strings.TrimSpace(parts[0]))
			value := strings.TrimSpace(parts[1])
			if key == "" || value == "" {
				continue
			}
			decls[key] = value
		}
		return decls
	}
	return nil
}

// cssAlign 把 CSS 的 text-align 值映射成 w:jc。
func cssAlign(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "center":
		return "center"
	case "right", "end":
		return "right"
	case "justify":
		return "both"
	case "left", "start":
		return "left"
	default:
		return ""
	}
}

// cssBold 判断 font-weight 是否表达加粗。
func cssBold(value string) bool {
	v := strings.ToLower(strings.TrimSpace(value))
	if v == "" {
		return false
	}
	if v == "bold" || v == "bolder" {
		return true
	}
	weight, err := strconv.Atoi(v)
	return err == nil && weight >= 600
}

// cssColor 把 CSS 颜色值转成 #rrggbb；认不出返回空（交给默认色）。
func cssColor(value string) string {
	v := strings.TrimSpace(strings.ToLower(value))
	if v == "" {
		return ""
	}
	if strings.HasPrefix(v, "#") {
		return wordColor(v)
	}
	if strings.HasPrefix(v, "rgb(") && strings.HasSuffix(v, ")") {
		parts := strings.Split(strings.TrimSuffix(strings.TrimPrefix(v, "rgb("), ")"), ",")
		if len(parts) != 3 {
			return ""
		}
		hex := make([]byte, 0, 6)
		for _, part := range parts {
			n, err := strconv.Atoi(strings.TrimSpace(part))
			if err != nil || n < 0 || n > 255 {
				return ""
			}
			hex = append(hex, fmt.Sprintf("%02x", n)...)
		}
		return "#" + string(hex)
	}
	return ""
}

// cssLengthPt 把 CSS 长度转成 pt；em/% 按传入的字号基准换算。
func cssLengthPt(value string, basePt float64) (float64, bool) {
	v := strings.TrimSpace(strings.ToLower(value))
	if v == "" {
		return 0, false
	}

	number := ""
	unit := ""
	for i := len(v); i > 0; i-- {
		c := v[i-1]
		if (c >= '0' && c <= '9') || c == '.' || c == '-' {
			number = v[:i]
			unit = v[i:]
			break
		}
	}
	f, err := strconv.ParseFloat(number, 64)
	if err != nil || f < 0 {
		return 0, false
	}
	switch unit {
	case "pt":
		return f, true
	case "px":
		return f * 0.75, true // 96dpi：1px = 0.75pt
	case "em":
		return f * basePt, true
	case "%":
		return f * basePt / 100, true
	case "":
		return f, true
	default:
		return 0, false
	}
}

// cssLengthTwips 把 CSS 长度转成 twips（1pt = 20 twips）。
func cssLengthTwips(value string, basePt float64) (int, bool) {
	pt, ok := cssLengthPt(value, basePt)
	if !ok {
		return 0, false
	}
	return int(math.Round(pt * 20)), true
}

// attrInt 读取整数属性（colspan/rowspan），缺省或非法时用默认值。
func attrInt(node *html.Node, key string, fallback int) int {
	for _, attr := range node.Attr {
		if !strings.EqualFold(attr.Key, key) {
			continue
		}
		n, err := strconv.Atoi(strings.TrimSpace(attr.Val))
		if err != nil || n < 1 {
			return fallback
		}
		if n > 1000 {
			return fallback // 异常大的跨度按缺省处理，别把网格撑爆
		}
		return n
	}
	return fallback
}

// listNumID 列表种类对应的 numbering numId（0 表示不在列表里）。
func listNumID(kind string) int {
	switch kind {
	case "ol":
		return docxDecimalNumID
	case "ul":
		return docxBulletNumID
	default:
		return 0
	}
}

// clampListLevel 把列表层级换算成 Word 的 ilvl（0 起，最多 docxListMaxLevel 级）。
func clampListLevel(level int) int {
	if level < 1 {
		return 0
	}
	if level > docxListMaxLevel {
		return docxListMaxLevel - 1
	}
	return level - 1
}

// hexNoHash 去掉颜色值的 #，Word 的 w:color/w:shd 不带前缀。
func hexNoHash(color string) string {
	return strings.TrimPrefix(strings.TrimSpace(color), "#")
}

// xmlText 转义 XML 文本内容，并丢掉 XML 不允许的控制字符（0x00-0x1F 里除
// 制表/换行/回车外的部分），否则 Word 会拒绝打开这个包。
func xmlText(s string) string {
	var sb strings.Builder
	for _, r := range s {
		switch {
		case r == '&':
			sb.WriteString("&amp;")
		case r == '<':
			sb.WriteString("&lt;")
		case r == '>':
			sb.WriteString("&gt;")
		case r < 0x20 && r != '\t' && r != '\n' && r != '\r':
			// 丢弃
		default:
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

// ---- docx 打包 ----

// packDocx 把各部分打进 zip 包。[Content_Types].xml 必须是第一个条目。
func packDocx(documentXML, title string) ([]byte, error) {
	entries := []struct {
		name    string
		content string
	}{
		{"[Content_Types].xml", docxContentTypesXML},
		{"_rels/.rels", docxRootRelsXML},
		{"docProps/core.xml", docxCoreXML(title)},
		{"docProps/app.xml", docxAppXML},
		{"word/_rels/document.xml.rels", docxDocumentRelsXML},
		{"word/document.xml", documentXML},
		{"word/styles.xml", docxStylesXML},
		{"word/numbering.xml", docxNumberingXML()},
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, entry := range entries {
		w, err := zw.Create(entry.name)
		if err != nil {
			return nil, fmt.Errorf("打包 %s：%w", entry.name, err)
		}
		if _, err := w.Write([]byte(entry.content)); err != nil {
			return nil, fmt.Errorf("写入 %s：%w", entry.name, err)
		}
	}
	if err := zw.Close(); err != nil {
		return nil, fmt.Errorf("关闭 docx 包：%w", err)
	}
	return buf.Bytes(), nil
}

const docxDocumentHeader = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
	`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" ` +
	`xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">`

// docxSectionProps A4 纸 + 打印页留白（上下 20mm / 左右 18mm）。
var docxSectionProps = fmt.Sprintf(
	`<w:sectPr><w:pgSz w:w="%d" w:h="%d"/>`+
		`<w:pgMar w:top="%d" w:right="%d" w:bottom="%d" w:left="%d" w:header="851" w:footer="992" w:gutter="0"/>`+
		`<w:cols w:space="425"/></w:sectPr>`,
	docxPageWidthTwips, docxPageHeightTwips,
	docxMarginTopTwips, docxMarginSideTwips, docxMarginTopTwips, docxMarginSideTwips)

const docxContentTypesXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
	`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
	`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
	`<Default Extension="xml" ContentType="application/xml"/>` +
	`<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>` +
	`<Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/>` +
	`<Override PartName="/word/numbering.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.numbering+xml"/>` +
	`<Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/>` +
	`<Override PartName="/docProps/app.xml" ContentType="application/vnd.openxmlformats-officedocument.extended-properties+xml"/>` +
	`</Types>`

const docxRootRelsXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
	`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
	`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>` +
	`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="docProps/core.xml"/>` +
	`<Relationship Id="rId3" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/extended-properties" Target="docProps/app.xml"/>` +
	`</Relationships>`

const docxDocumentRelsXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
	`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
	`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>` +
	`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/numbering" Target="numbering.xml"/>` +
	`</Relationships>`

const docxAppXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
	`<Properties xmlns="http://schemas.openxmlformats.org/officeDocument/2006/extended-properties" ` +
	`xmlns:vt="http://schemas.openxmlformats.org/officeDocument/2006/docPropsVTypes">` +
	`<Application>合同管家</Application></Properties>`

// docxStylesXML 文档默认样式 + Heading1~6 大纲样式。
// 字体统一宋体/Times New Roman：模板原 docx 的字体没随正文保存（导入只留白名单的
// style），导出取中文合同最常用的搭配，版式仍以字号、行距、段距为准。
const docxStylesXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
	`<w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">` +
	`<w:docDefaults>` +
	`<w:rPrDefault><w:rPr>` +
	`<w:rFonts w:ascii="Times New Roman" w:hAnsi="Times New Roman" w:eastAsia="宋体" w:cs="Times New Roman"/>` +
	`<w:sz w:val="24"/><w:szCs w:val="24"/>` +
	`<w:lang w:val="en-US" w:eastAsia="zh-CN"/>` +
	`</w:rPr></w:rPrDefault>` +
	`<w:pPrDefault><w:pPr><w:spacing w:line="456" w:lineRule="auto"/><w:jc w:val="both"/></w:pPr></w:pPrDefault>` +
	`</w:docDefaults>` +
	`<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/><w:qFormat/></w:style>` +
	`<w:style w:type="paragraph" w:styleId="Heading1"><w:name w:val="heading 1"/><w:basedOn w:val="Normal"/>` +
	`<w:next w:val="Normal"/><w:qFormat/><w:pPr><w:outlineLvl w:val="0"/></w:pPr></w:style>` +
	`<w:style w:type="paragraph" w:styleId="Heading2"><w:name w:val="heading 2"/><w:basedOn w:val="Normal"/>` +
	`<w:next w:val="Normal"/><w:qFormat/><w:pPr><w:outlineLvl w:val="1"/></w:pPr></w:style>` +
	`<w:style w:type="paragraph" w:styleId="Heading3"><w:name w:val="heading 3"/><w:basedOn w:val="Normal"/>` +
	`<w:next w:val="Normal"/><w:qFormat/><w:pPr><w:outlineLvl w:val="2"/></w:pPr></w:style>` +
	`<w:style w:type="paragraph" w:styleId="Heading4"><w:name w:val="heading 4"/><w:basedOn w:val="Normal"/>` +
	`<w:next w:val="Normal"/><w:qFormat/><w:pPr><w:outlineLvl w:val="3"/></w:pPr></w:style>` +
	`<w:style w:type="paragraph" w:styleId="Heading5"><w:name w:val="heading 5"/><w:basedOn w:val="Normal"/>` +
	`<w:next w:val="Normal"/><w:qFormat/><w:pPr><w:outlineLvl w:val="4"/></w:pPr></w:style>` +
	`<w:style w:type="paragraph" w:styleId="Heading6"><w:name w:val="heading 6"/><w:basedOn w:val="Normal"/>` +
	`<w:next w:val="Normal"/><w:qFormat/><w:pPr><w:outlineLvl w:val="5"/></w:pPr></w:style>` +
	`</w:styles>`

// docxNumberingXML 生成无序（bullet）与有序（decimal）两套编号定义，各 4 级。
func docxNumberingXML() string {
	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	sb.WriteString(`<w:numbering xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">`)
	sb.WriteString(docxAbstractNum(0, "bullet", "•"))
	sb.WriteString(docxAbstractNum(1, "decimal", ""))
	sb.WriteString(`<w:num w:numId="` + strconv.Itoa(docxBulletNumID) + `"><w:abstractNumId w:val="0"/></w:num>`)
	sb.WriteString(`<w:num w:numId="` + strconv.Itoa(docxDecimalNumID) + `"><w:abstractNumId w:val="1"/></w:num>`)
	sb.WriteString(`</w:numbering>`)
	return sb.String()
}

// docxAbstractNum 生成一套多级编号；bullet 用固定符号，decimal 用 %N. 的序号文本。
func docxAbstractNum(id int, format, bullet string) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf(`<w:abstractNum w:abstractNumId="%d">`, id))
	for level := 0; level < docxListMaxLevel; level++ {
		lvlText := bullet
		if format == "decimal" {
			lvlText = fmt.Sprintf("%%%d.", level+1)
		}
		indent := 420 * (level + 1)
		sb.WriteString(fmt.Sprintf(
			`<w:lvl w:ilvl="%d"><w:start w:val="1"/><w:numFmt w:val="%s"/>`+
				`<w:lvlText w:val="%s"/><w:lvlJc w:val="left"/>`+
				`<w:pPr><w:ind w:left="%d" w:hanging="420"/></w:pPr></w:lvl>`,
			level, format, lvlText, indent))
	}
	sb.WriteString(`</w:abstractNum>`)
	return sb.String()
}

// docxCoreXML 文档属性：标题进 Word 的标题栏。
func docxCoreXML(title string) string {
	if strings.TrimSpace(title) == "" {
		title = "合同"
	}
	now := time.Now().UTC().Format("2006-01-02T15:04:05Z")
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" ` +
		`xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:dcterms="http://purl.org/dc/terms/" ` +
		`xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">` +
		`<dc:title>` + xmlText(title) + `</dc:title>` +
		`<dc:creator>合同管家</dc:creator>` +
		`<cp:lastModifiedBy>合同管家</cp:lastModifiedBy>` +
		`<dcterms:created xsi:type="dcterms:W3CDTF">` + now + `</dcterms:created>` +
		`<dcterms:modified xsi:type="dcterms:W3CDTF">` + now + `</dcterms:modified>` +
		`</cp:coreProperties>`
}
