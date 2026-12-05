<template>
  <div class="space-y-2">
    <div v-if="columns.length === 0" class="text-xs text-muted-foreground border border-dashed border-border rounded-xl px-3 py-4 text-center">
      这个表格字段还没有列定义，去「模板设计 → 字段设计」里添加列。
    </div>

    <template v-else>
      <!-- 手机端不撑破页面：表格自身横向滚动，容器外层不留溢出 -->
      <div class="ct-scroll overflow-x-auto rounded-xl border border-border">
        <table class="ct-table text-sm" :style="tableStyle">
          <thead>
            <tr>
              <th class="px-2 py-2 text-left text-xs font-semibold text-muted-foreground whitespace-nowrap">产品</th>
              <th
                v-for="col in columns"
                :key="col.key"
                class="px-2 py-2 text-xs font-semibold text-foreground whitespace-nowrap"
                :style="headStyle(col)"
              >
                {{ col.label }}
              </th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(row, rowIndex) in rows" :key="rowIndex">
              <td class="px-1.5 py-1.5 whitespace-nowrap">
                <div class="flex items-center gap-1">
                  <button
                    type="button"
                    class="px-2 py-1 text-xs rounded-lg border border-border text-foreground hover:bg-muted transition-colors whitespace-nowrap"
                    @click="openPicker(rowIndex)"
                  >
                    选产品
                  </button>
                  <button
                    type="button"
                    title="删除这一行"
                    class="w-6 h-6 shrink-0 inline-flex items-center justify-center rounded-lg text-muted-foreground hover:text-red-500 hover:bg-muted transition-colors"
                    @click="removeRow(rowIndex)"
                  >
                    <svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"/></svg>
                  </button>
                </div>
              </td>
              <td
                v-for="col in columns"
                :key="col.key"
                class="px-1.5 py-1.5 align-middle"
                :class="alignClass(col.type)"
              >
                <!-- 序号列：只显示行号，不写进数据 -->
                <span v-if="col.type === 'index'" class="text-xs text-muted-foreground">{{ rowIndex + 1 }}</span>
                <!-- 计算列：按公式实时算，只读 -->
                <span v-else-if="col.formula" class="text-xs text-foreground">{{ cellText(col, row, rowIndex) }}</span>
                <!-- 下拉列 -->
                <select
                  v-else-if="col.type === 'select'"
                  :value="row[col.key] || ''"
                  class="ct-cell-input"
                  @change="setCell(rowIndex, col, ($event.target as HTMLSelectElement).value)"
                >
                  <option value="">请选择</option>
                  <option v-for="opt in col.options || []" :key="opt" :value="opt">{{ opt }}</option>
                </select>
                <!-- 数字列 -->
                <input
                  v-else-if="col.type === 'number'"
                  :value="row[col.key] || ''"
                  type="number"
                  inputmode="decimal"
                  class="ct-cell-input text-right"
                  @input="setCell(rowIndex, col, ($event.target as HTMLInputElement).value)"
                />
                <!-- 文本列 -->
                <input
                  v-else
                  :value="row[col.key] || ''"
                  type="text"
                  class="ct-cell-input"
                  @input="setCell(rowIndex, col, ($event.target as HTMLInputElement).value)"
                />
              </td>
            </tr>
            <tr v-if="rows.length === 0">
              <td :colspan="columns.length + 1" class="px-3 py-5 text-center text-xs text-muted-foreground">
                还没有产品，点下方「添加一行」开始录入
              </td>
            </tr>
          </tbody>
          <tfoot v-if="showTotal">
            <tr>
              <td :colspan="labelSpan" class="px-2 py-2 text-xs font-bold text-foreground whitespace-nowrap">{{ totalLabel }}</td>
              <td :colspan="valueSpan" class="px-2 py-2 text-xs font-bold text-right text-foreground">{{ totalText }}</td>
            </tr>
          </tfoot>
        </table>
      </div>

      <div class="flex items-center gap-2 flex-wrap">
        <button type="button" class="btn-ghost !px-3 !py-1.5 text-xs" @click="addRow">＋ 添加一行</button>
        <button
          type="button"
          title="删除最后一行"
          class="btn-ghost !px-3 !py-1.5 text-xs"
          :disabled="rows.length === 0"
          @click="removeLastRow"
        >
          删除行
        </button>
        <span class="text-[11px] text-muted-foreground">共 {{ rows.length }} 行</span>
      </div>
    </template>

    <ProductPickerModal v-model="pickerVisible" :visible-columns="sourceColumns" @select="applyProduct" />
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { Product, ProductSource, TableColumn, TemplateField } from '../../api/contract'
import ProductPickerModal from './ProductPickerModal.vue'
import { amountToCnyUppercase } from '../../utils/cny-money'
import { formatMoney, parseTableRows, resolveCellValue, sumColumn } from '../../utils/contract-render'

const props = defineProps<{
  field: TemplateField
  // 表格字段的值是一段 JSON 字符串（行数组）
  modelValue: string
}>()

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const columns = computed<TableColumn[]>(() => props.field.columns || [])
// 带来源的列：产品弹窗只展示这些列用到的产品属性
const sourceColumns = computed(() => columns.value.filter((c) => !!c.source))
const tableOptions = computed(() => props.field.table || {})

const rows = ref<Record<string, string>[]>([])

// 外部值变化（载入合同、撤销等）时重新解析；自己改的值经 emit 回传后内容一致。
watch(
  () => props.modelValue,
  (value) => {
    rows.value = parseTableRows(value)
  },
  { immediate: true },
)

// serialize 按协议序列化：行是对象、键是列 key；序号列与计算列不写、空值不写。
function serialize(): string {
  const out = rows.value.map((row) => {
    const obj: Record<string, string> = {}
    for (const col of columns.value) {
      if (col.type === 'index' || col.formula) continue
      const v = (row[col.key] || '').trim()
      if (v !== '') obj[col.key] = v
    }
    return obj
  })
  return JSON.stringify(out)
}

function commit() {
  emit('update:modelValue', serialize())
}

function setCell(rowIndex: number, col: TableColumn, value: string) {
  rows.value = rows.value.map((row, i) => (i === rowIndex ? { ...row, [col.key]: value } : row))
  commit()
}

function addRow() {
  rows.value = [...rows.value, {}]
  commit()
}

function removeRow(rowIndex: number) {
  rows.value = rows.value.filter((_, i) => i !== rowIndex)
  commit()
}

function removeLastRow() {
  if (rows.value.length === 0) return
  removeRow(rows.value.length - 1)
}

// ---- 选产品：按列的 source 自动回填该行 ----

const pickerVisible = ref(false)
const pickerRow = ref(-1)

function openPicker(rowIndex: number) {
  pickerRow.value = rowIndex
  pickerVisible.value = true
}

const PRODUCT_SOURCE_FIELD: Record<ProductSource, keyof Product> = {
  name: 'name',
  spec: 'spec',
  manufacturer: 'manufacturer',
  unit: 'unit',
  price: 'price',
  remark: 'remark',
}

function applyProduct(product: Product) {
  const index = pickerRow.value
  if (index < 0 || index >= rows.value.length) return
  const row: Record<string, string> = { ...(rows.value[index] || {}) }
  for (const col of columns.value) {
    const src = col.source
    if (!src) continue
    row[col.key] = String(product[PRODUCT_SOURCE_FIELD[src]] ?? '')
  }
  rows.value = rows.value.map((r, i) => (i === index ? row : r))
  commit()
}

// ---- 合计行 ----

const showTotal = computed(() => {
  const key = tableOptions.value.total_column || ''
  return !!tableOptions.value.show_total && !!key && columns.value.some((c) => c.key === key)
})

const totalLabel = computed(() => tableOptions.value.total_label || '合计')

// 合计行两格的列跨度：「合计」标签横跨合计列之前的列，金额从合计列向右铺
// （与服务端渲染、预览渲染一致，标签不会挤在窄列里折行）。
// 注意：本表最左侧还有一列「产品」操作列（不进数据、不进渲染结果），
// 所以标签格要多横跨这一列。
const footerSpans = computed<[number, number]>(() => {
  const cols = columns.value
  const key = tableOptions.value.total_column || ''
  const idx = cols.findIndex((c) => c.key === key)
  if (idx < 0) return [1, Math.max(1, cols.length)]
  return [Math.max(1, idx + 1), Math.max(1, cols.length - idx)]
})

const labelSpan = computed(() => footerSpans.value[0])
const valueSpan = computed(() => footerSpans.value[1])

const totalText = computed(() => {
  const total = sumColumn(props.field, tableOptions.value.total_column || '', rows.value)
  let text = formatMoney(total)
  if (tableOptions.value.amount_upper) {
    const upper = amountToCnyUppercase(total.toFixed(2))
    if (upper) text += `（大写：${upper}）`
  }
  return text
})

// ---- 样式：底色/边框色跟着字段配置走 ----

const colorRe = /^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/

function safeColor(value: string | undefined): string {
  const v = (value || '').trim()
  return colorRe.test(v) ? v : ''
}

const tableStyle = computed(() => {
  const border = safeColor(tableOptions.value.border_color) || '#94a3b8'
  const headerBg = safeColor(tableOptions.value.header_bg)
  const style: Record<string, string> = {
    '--ct-border': border,
    minWidth: `${Math.max(520, columns.value.length * 92)}px`,
  }
  if (headerBg) style['--ct-header-bg'] = headerBg
  return style
})

function headStyle(col: TableColumn): Record<string, string> {
  const style: Record<string, string> = { textAlign: alignOf(col.type) }
  const bg = safeColor(tableOptions.value.header_bg)
  if (bg) style.backgroundColor = bg
  return style
}

function alignOf(type: string): string {
  if (type === 'index') return 'center'
  if (type === 'number') return 'right'
  return 'left'
}

function alignClass(type: string): string {
  if (type === 'index') return 'text-center'
  if (type === 'number') return 'text-right'
  return 'text-left'
}

function cellText(col: TableColumn, row: Record<string, string>, index: number): string {
  return resolveCellValue(props.field, col, row, index)
}
</script>

<style scoped>
.ct-table {
  border-collapse: collapse;
  width: 100%;
}
.ct-table th,
.ct-table td {
  border: 1px solid var(--ct-border, #94a3b8);
}
.ct-table thead th {
  background-color: var(--ct-header-bg, transparent);
}
.ct-cell-input {
  @apply w-full px-2 py-1.5 rounded-lg border border-input bg-surface/80 dark:bg-surface/5 text-foreground placeholder-muted-foreground focus:ring-4 focus:ring-brand-500/15 focus:border-brand-500 outline-none transition-[background-color,border-color,box-shadow] duration-150;
  /* 手机端字号不小于 16px（iOS 聚焦会放大整页），桌面端回落到 14px */
  @apply text-base sm:text-sm;
}
</style>
