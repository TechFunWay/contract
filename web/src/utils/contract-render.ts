// 合同正文的占位符与渲染工具。占位符结构是与后端（server/contract/render.go、
// sanitize.go）约定的协议，改一处必须三处同步：
//
//   <span class="ct-field" data-field="key" contenteditable="false">【标签】</span>
//   <div class="ct-table" data-field="key" contenteditable="false">【标签】</div>
//
// 渲染规则与后端一致：值非空替换为 ct-value 文本；留空或未知字段渲染为
// ct-blank 空位（打印样式显示下划线，供手工补填）。表格字段渲染成真表格。
import type { TemplateField, TableColumn } from '../api/contract'
import { amountToCnyUppercase } from './cny-money'

export function fieldPlaceholderHTML(field: { key: string; label: string; type?: string }): string {
  // 表格字段的占位符必须是块级元素：表格不能塞在 <p> 里，渲染时要整块替换。
  if (field.type === 'table') {
    return `<div class="ct-table" data-field="${escapeAttr(field.key)}" contenteditable="false">【${escapeHTML(field.label)}】</div>`
  }
  return `<span class="ct-field" data-field="${escapeAttr(field.key)}" contenteditable="false">【${escapeHTML(field.label)}】</span>`
}

// renderContent 本地近似渲染（预览用）；保存后以服务端渲染的快照为准。
export function renderContent(content: string, fields: TemplateField[], values: Record<string, string>): string {
  if (!content) return ''
  const wrapper = document.createElement('div')
  wrapper.innerHTML = content
  const known = new Map(fields.map((f) => [f.key, f]))

  // 先收集占位符节点，再逐个替换（替换会改动 DOM，必须先收集完再动）。
  const walker = document.createTreeWalker(wrapper, NodeFilter.SHOW_ELEMENT)
  const placeholders: HTMLElement[] = []
  while (walker.nextNode()) {
    const node = walker.currentNode as HTMLElement
    if ((node.tagName === 'SPAN' || node.tagName === 'DIV') && node.dataset.field) {
      placeholders.push(node)
    }
  }
  for (const span of placeholders) {
    const key = span.dataset.field || ''
    const field = known.get(key)
    const value = (values[key] || '').trim()
    if (field?.type === 'table') {
      span.replaceWith(buildTable(field, value))
      continue
    }
    const out = document.createElement('span')
    if (field && value) {
      out.className = 'ct-value'
      out.textContent = value
    } else {
      out.className = 'ct-blank'
    }
    span.replaceWith(out)
  }
  return wrapper.innerHTML
}

// buildTable 按字段的列定义渲染表格（预览用）。
// 产出的 HTML 结构与后端 server/contract/table.go 的 renderTable 一致。
export function buildTable(field: TemplateField, rawValue: string): HTMLTableElement {
  const cols = field.columns || []
  const opts = field.table || {}
  const border = opts.border_color || '#94a3b8'
  const rows = parseTableRows(rawValue)

  const table = document.createElement('table')
  table.className = 'ct-table'
  table.setAttribute('style', 'width:100%;border-collapse:collapse;margin:8px 0;')

  // 表头
  const thead = document.createElement('thead')
  const headRow = document.createElement('tr')
  for (const col of cols) {
    let style = `border:1px solid ${border};`
    if (opts.header_bg) style += `background-color:${opts.header_bg};`
    style += `padding:4px 8px;text-align:${columnAlign(col.type)};`
    if (col.width) style += `width:${col.width};`
    const th = document.createElement('th')
    th.setAttribute('style', style)
    th.textContent = col.label
    headRow.appendChild(th)
  }
  thead.appendChild(headRow)
  table.appendChild(thead)

  // 数据行
  if (rows.length > 0) {
    const tbody = document.createElement('tbody')
    rows.forEach((row, index) => {
      const tr = document.createElement('tr')
      for (const col of cols) {
        let style = `border:1px solid ${border};padding:4px 8px;text-align:${columnAlign(col.type)};`
        if (col.width) style += `width:${col.width};`
        const td = document.createElement('td')
        td.setAttribute('style', style)
        td.textContent = resolveCellValue(field, col, row, index)
        tr.appendChild(td)
      }
      tbody.appendChild(tr)
    })
    table.appendChild(tbody)
  }

  // 合计行
  if (opts.show_total && opts.total_column) {
    const total = sumColumn(field, opts.total_column, rows)
    let text = formatMoney(total)
    if (opts.amount_upper) {
      const upper = amountToCnyUppercase(total.toFixed(2))
      if (upper) text += `（大写：${upper}）`
    }
    const tfoot = document.createElement('tfoot')
    const footRow = document.createElement('tr')
    // 「合计」标签横跨合计列之前的各列，金额从合计列开始向右铺——
    // 这样标签不会挤在窄列里折行，金额也正好落在它所合计的那一列上。
    const [labelSpan, valueSpan] = footerSpans(cols, opts.total_column || '')
    const label = document.createElement('td')
    label.setAttribute('style', `border:1px solid ${border};padding:4px 8px;font-weight:bold;`)
    label.textContent = opts.total_label || '合计'
    label.setAttribute('colspan', String(labelSpan))
    footRow.appendChild(label)
    const value = document.createElement('td')
    value.setAttribute('style', `border:1px solid ${border};padding:4px 8px;text-align:right;font-weight:bold;`)
    value.textContent = text
    value.setAttribute('colspan', String(valueSpan))
    footRow.appendChild(value)
    tfoot.appendChild(footRow)
    table.appendChild(tfoot)
  }

  return table
}

// footerSpans 算合计行两格的 colspan：「合计」标签横跨合计列之前的列，
// 金额格从合计列一直铺到最后一列。合计列不在列里时退回「标签 1 格 + 金额占满其余」。
export function footerSpans(cols: TableColumn[], totalKey: string): [number, number] {
  const idx = cols.findIndex((c) => c.key === totalKey)
  if (idx < 0) {
    return [1, Math.max(1, cols.length - 1)]
  }
  return [Math.max(1, idx), Math.max(1, cols.length - idx)]
}

// parseTableRows 解析表格字段的 JSON 值；非法输入视为空表。
export function parseTableRows(raw: string): Record<string, string>[] {
  const text = (raw || '').trim()
  if (!text) return []
  try {
    const parsed = JSON.parse(text)
    if (!Array.isArray(parsed)) return []
    return parsed
      .filter((row) => row && typeof row === 'object')
      .map((row) => {
        const out: Record<string, string> = {}
        for (const [k, v] of Object.entries(row as Record<string, unknown>)) {
          out[k] = v === null || v === undefined ? '' : String(v).trim()
        }
        return out
      })
  } catch {
    return []
  }
}

// resolveCellValue 取某行某列的显示值：序号列取行号，计算列按公式重算。
export function resolveCellValue(
  field: TemplateField,
  col: TableColumn,
  row: Record<string, string>,
  index: number,
): string {
  if (col.type === 'index') return String(index + 1)
  if (col.formula) return formatNumber(evaluateFormula(field, col, row, new Set()))
  return row[col.key] || ''
}

// evaluateFormula 计算列的值 = 引用列数值之积；非数字按 0，循环引用按 0。
export function evaluateFormula(
  field: TemplateField,
  col: TableColumn,
  row: Record<string, string>,
  visiting: Set<string>,
): number {
  if (visiting.has(col.key)) return 0
  visiting.add(col.key)
  const cols = field.columns || []
  let result = 1
  for (const ref of splitFormula(col.formula || '')) {
    const refCol = cols.find((c) => c.key === ref)
    if (!refCol) continue
    const value = refCol.formula
      ? evaluateFormula(field, refCol, row, visiting)
      : parseNumber(row[ref])
    result *= value
  }
  visiting.delete(col.key)
  return result
}

// sumColumn 合计列的求和（按解析后的值，含计算列）。
export function sumColumn(
  field: TemplateField,
  totalKey: string,
  rows: Record<string, string>[],
): number {
  const cols = field.columns || []
  const col = cols.find((c) => c.key === totalKey)
  if (!col || col.type === 'index') return 0
  let total = 0
  for (const row of rows) {
    total += col.formula ? evaluateFormula(field, col, row, new Set()) : parseNumber(row[totalKey])
  }
  return total
}

// columnAlign 列的横向对齐：序号居中、数值右对齐、其余左对齐。
export function columnAlign(type: string): string {
  if (type === 'index') return 'center'
  if (type === 'number') return 'right'
  return 'left'
}

// splitFormula 把计算式拆成引用的列 key（以 * 连接）。
export function splitFormula(formula: string): string[] {
  return formula
    .split('*')
    .map((p) => p.trim())
    .filter(Boolean)
}

// parseNumber 解析数字；非法值按 0。
export function parseNumber(s: string | undefined): number {
  const text = (s || '').trim()
  if (!text) return 0
  const n = Number(text)
  return Number.isFinite(n) ? n : 0
}

// formatNumber 数字格式：千分位，最多两位小数（去掉多余的零）。
export function formatNumber(v: number): string {
  let s = v.toFixed(2)
  s = s.replace(/\.?0+$/, '')
  if (s === '' || s === '-') s = '0'
  return addThousands(s)
}

// formatMoney 金额格式：千分位 + 固定两位小数。
export function formatMoney(v: number): string {
  return addThousands(v.toFixed(2))
}

// addThousands 给数字加千分位分隔符。
export function addThousands(s: string): string {
  const neg = s.startsWith('-')
  const body = neg ? s.slice(1) : s
  const dot = body.indexOf('.')
  const intPart = dot >= 0 ? body.slice(0, dot) : body
  const frac = dot >= 0 ? body.slice(dot) : ''
  if (intPart.length <= 3) return (neg ? '-' : '') + intPart + frac
  const grouped = intPart.replace(/\B(?=(\d{3})+(?!\d))/g, ',')
  return (neg ? '-' : '') + grouped + frac
}

function escapeHTML(s: string): string {
  return s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
}

function escapeAttr(s: string): string {
  return escapeHTML(s).replace(/"/g, '&quot;')
}
