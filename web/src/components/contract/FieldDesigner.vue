<template>
  <div class="space-y-3">
    <div class="flex items-center justify-between">
      <h3 class="text-sm font-bold text-foreground">字段设计</h3>
      <button type="button" class="btn-ghost !px-3 !py-1.5 text-xs" @click="addField">＋ 新增字段</button>
    </div>

    <p class="text-xs text-muted-foreground">点「插入正文」把字段写到光标处；生成合同时占位符会被填写值替换。</p>

    <div v-if="fields.length === 0" class="text-xs text-muted-foreground text-center py-6 border border-dashed border-border rounded-xl">
      还没有字段，点上方「新增字段」创建
    </div>

    <div v-for="(field, index) in fields" :key="index" class="border border-border rounded-xl p-3 space-y-2 bg-surface/60">
      <div class="flex items-center gap-1.5">
        <input
          :value="field.label"
          class="input-field !px-2.5 !py-1.5 text-sm flex-1"
          placeholder="字段名称，如：甲方名称"
          @input="update(index, { label: ($event.target as HTMLInputElement).value })"
        />
        <button type="button" class="editor-btn" title="上移" :disabled="index === 0" @click="move(index, -1)">
          <svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 15l7-7 7 7"/></svg>
        </button>
        <button type="button" class="editor-btn" title="下移" :disabled="index === fields.length - 1" @click="move(index, 1)">
          <svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"/></svg>
        </button>
        <button type="button" class="editor-btn !text-red-500" title="删除字段" @click="remove(index)">
          <svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"/></svg>
        </button>
      </div>

      <div class="grid grid-cols-2 gap-2">
        <select
          :value="field.type"
          class="input-field !px-2.5 !py-1.5 text-sm"
          @change="changeFieldType(index, ($event.target as HTMLSelectElement).value as FieldType)"
        >
          <option v-for="(label, type) in FIELD_TYPE_LABELS" :key="type" :value="type">{{ label }}</option>
        </select>
        <select
          :value="field.width || 'full'"
          class="input-field !px-2.5 !py-1.5 text-sm"
          @change="update(index, { width: ($event.target as HTMLSelectElement).value as 'full' | 'half' })"
        >
          <option value="full">整行</option>
          <option value="half">半行</option>
        </select>
      </div>

      <div v-if="field.type === 'select'">
        <!-- 选项输入走独立组件：它自己维护输入中的原始文本，不再用 join 后的
             值回填输入框（旧行为会把刚敲的逗号/空格吃掉，粉丝反馈的根因）。 -->
        <FieldOptionsInput :options="field.options" @update:options="update(index, { options: $event })" />
      </div>
      <div v-else-if="field.type === 'table'" class="space-y-2">
        <!-- 列定义：可增删、可上下移，列 key 自动生成 c1、c2… -->
        <div class="rounded-xl border border-border p-2 space-y-2 bg-surface/50">
          <div class="flex items-center justify-between">
            <span class="text-xs font-bold text-foreground">列定义（{{ columnsOf(field).length }} 列）</span>
            <button type="button" class="text-xs font-semibold text-brand-600 dark:text-brand-300 hover:underline" @click="addColumn(index)">
              ＋ 添加列
            </button>
          </div>

          <p v-if="columnsOf(field).length === 0" class="text-[11px] text-muted-foreground">
            还没有列，点「添加列」开始配列（序号、名称、数量、单价等）。
          </p>

          <div
            v-for="(col, colIndex) in columnsOf(field)"
            :key="col.key"
            class="rounded-lg border border-border p-2 space-y-1.5 bg-surface/70"
          >
            <div class="flex items-center gap-1.5">
              <span class="w-7 shrink-0 text-[10px] text-muted-foreground">{{ col.key }}</span>
              <input
                :value="col.label"
                class="input-field !px-2 !py-1 text-sm flex-1 min-w-0"
                placeholder="列标题，如：产品名称"
                @input="updateColumn(index, colIndex, { label: ($event.target as HTMLInputElement).value })"
              />
              <button type="button" class="editor-btn" title="上移" :disabled="colIndex === 0" @click="moveColumn(index, colIndex, -1)">
                <svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 15l7-7 7 7"/></svg>
              </button>
              <button type="button" class="editor-btn" title="下移" :disabled="colIndex === columnsOf(field).length - 1" @click="moveColumn(index, colIndex, 1)">
                <svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"/></svg>
              </button>
              <button type="button" class="editor-btn !text-red-500" title="删除列" @click="removeColumn(index, colIndex)">
                <svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"/></svg>
              </button>
            </div>

            <div class="grid grid-cols-2 gap-1.5">
              <select
                :value="col.type"
                class="input-field !px-2 !py-1 text-sm"
                @change="changeColumnType(index, colIndex, ($event.target as HTMLSelectElement).value as TableColumnType)"
              >
                <option value="text">列类型：文本</option>
                <option value="number">列类型：数字</option>
                <option value="index">列类型：序号</option>
                <option value="select">列类型：下拉</option>
              </select>
              <input
                :value="col.width || ''"
                class="input-field !px-2 !py-1 text-sm"
                placeholder="列宽，如 12%"
                @input="updateColumn(index, colIndex, { width: ($event.target as HTMLInputElement).value })"
              />
            </div>
            <!-- 来源与计算式单独占一整行：挤在两列格里文字会被截断，看不清选项 -->
            <div class="grid grid-cols-1 gap-1.5">
              <select
                :value="col.source || ''"
                class="input-field !px-2 !py-1 text-sm"
                @change="updateColumn(index, colIndex, { source: (($event.target as HTMLSelectElement).value || undefined) as ProductSource | undefined })"
              >
                <option value="">来源：不自动带入</option>
                <option value="name">来源：产品名称</option>
                <option value="spec">来源：规格型号</option>
                <option value="manufacturer">来源：生产厂家</option>
                <option value="unit">来源：单位</option>
                <option value="price">来源：单价</option>
                <option value="remark">来源：备注</option>
              </select>
              <input
                :value="col.formula || ''"
                class="input-field !px-2 !py-1 text-sm"
                placeholder="计算式，如 c6*c7"
                @change="changeFormula(index, colIndex, ($event.target as HTMLInputElement).value)"
              />
            </div>

            <FieldOptionsInput
              v-if="col.type === 'select'"
              :options="col.options"
              @update:options="updateColumn(index, colIndex, { options: $event })"
            />

            <p v-if="invalidRefs(col, columnsOf(field)).length" class="text-[11px] text-red-500">
              计算式引用了不存在的列：{{ invalidRefs(col, columnsOf(field)).join('、') }}
            </p>
          </div>
        </div>

        <!-- 表格外观与合计行 -->
        <div class="rounded-xl border border-border p-2 space-y-2 bg-surface/50">
          <span class="text-xs font-bold text-foreground">表格外观</span>

          <div class="grid grid-cols-2 gap-1.5">
            <div>
              <span class="block text-[11px] text-muted-foreground mb-1">表头底色</span>
              <div class="flex items-center gap-1.5">
                <input
                  type="color"
                  class="w-8 h-8 shrink-0 rounded-lg border border-border bg-surface p-0.5 cursor-pointer"
                  :value="colorInputValue(field.table?.header_bg)"
                  @input="updateTable(index, { header_bg: ($event.target as HTMLInputElement).value })"
                />
                <input
                  :value="field.table?.header_bg || ''"
                  class="input-field !px-2 !py-1 text-xs min-w-0"
                  placeholder="留空=不设底色"
                  @input="updateTable(index, { header_bg: ($event.target as HTMLInputElement).value })"
                />
              </div>
            </div>
            <div>
              <span class="block text-[11px] text-muted-foreground mb-1">边框颜色</span>
              <div class="flex items-center gap-1.5">
                <input
                  type="color"
                  class="w-8 h-8 shrink-0 rounded-lg border border-border bg-surface p-0.5 cursor-pointer"
                  :value="colorInputValue(field.table?.border_color)"
                  @input="updateTable(index, { border_color: ($event.target as HTMLInputElement).value })"
                />
                <input
                  :value="field.table?.border_color || ''"
                  class="input-field !px-2 !py-1 text-xs min-w-0"
                  placeholder="留空=默认色"
                  @input="updateTable(index, { border_color: ($event.target as HTMLInputElement).value })"
                />
              </div>
            </div>
            <div>
              <span class="block text-[11px] text-muted-foreground mb-1">合计列</span>
              <select
                :value="field.table?.total_column || ''"
                class="input-field !px-2 !py-1 text-sm"
                @change="updateTable(index, { total_column: ($event.target as HTMLSelectElement).value })"
              >
                <option value="">不合计</option>
                <option v-for="col in columnsOf(field)" :key="col.key" :value="col.key">
                  {{ col.label }}（{{ col.key }}）
                </option>
              </select>
            </div>
            <div>
              <span class="block text-[11px] text-muted-foreground mb-1">合计行首格文字</span>
              <input
                :value="field.table?.total_label ?? ''"
                class="input-field !px-2 !py-1 text-sm"
                placeholder="合计"
                @input="updateTable(index, { total_label: ($event.target as HTMLInputElement).value })"
              />
            </div>
          </div>

          <div class="flex items-center gap-4 flex-wrap">
            <label class="flex items-center gap-1.5 text-xs text-muted-foreground cursor-pointer">
              <input
                type="checkbox"
                :checked="!!field.table?.show_total"
                class="accent-brand-500"
                @change="updateTable(index, { show_total: ($event.target as HTMLInputElement).checked })"
              />
              显示合计行
            </label>
            <label class="flex items-center gap-1.5 text-xs text-muted-foreground cursor-pointer">
              <input
                type="checkbox"
                :checked="!!field.table?.amount_upper"
                class="accent-brand-500"
                @change="updateTable(index, { amount_upper: ($event.target as HTMLInputElement).checked })"
              />
              合计金额带大写
            </label>
          </div>
        </div>
      </div>
      <div v-else class="space-y-1.5">
        <input
          :value="field.placeholder"
          class="input-field !px-2.5 !py-1.5 text-sm"
          placeholder="填写提示（可留空）"
          @input="update(index, { placeholder: ($event.target as HTMLInputElement).value })"
        />
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-1.5">
          <label class="block">
            <span class="block text-[11px] text-muted-foreground mb-1">默认文本（生成合同时带入，可改）</span>
            <input
              :value="field.default_value"
              class="input-field !px-2.5 !py-1.5 text-sm"
              placeholder="留空 = 无默认值"
              @input="update(index, { default_value: ($event.target as HTMLInputElement).value })"
            />
          </label>
          <label v-if="field.type === 'text' || field.type === 'textarea'" class="block">
            <span class="block text-[11px] text-muted-foreground mb-1">客户档案带入（填写页出「选客户」）</span>
            <select
              :value="field.customer || ''"
              class="input-field !px-2.5 !py-1.5 text-sm"
              @change="update(index, { customer: ($event.target as HTMLSelectElement).value })"
            >
              <option value="">不带入</option>
              <option value="name">公司名称</option>
              <option value="address">地址</option>
              <option value="legal_person">法人名称</option>
              <option value="contact">联系人</option>
              <option value="phone">联系方式</option>
              <option value="tax_no">机构代码（税号）</option>
              <option value="bank_account">对公账户</option>
              <option value="bank">开户行</option>
            </select>
          </label>
        </div>
      </div>

      <div class="flex items-center justify-between">
        <label class="flex items-center gap-2 text-xs text-muted-foreground cursor-pointer">
          <input type="checkbox" :checked="field.required" class="accent-brand-500" @change="update(index, { required: ($event.target as HTMLInputElement).checked })" />
          必填
        </label>
        <!-- mousedown.prevent：点按钮不抢编辑器焦点，否则表格单元格里的光标会丢（issue#1） -->
        <button type="button" class="text-xs font-semibold text-brand-600 dark:text-brand-300 hover:underline" @mousedown.prevent @click="$emit('insert', field)">
          插入正文
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import {
  FIELD_TYPE_LABELS,
  type FieldType,
  type ProductSource,
  type TableColumn,
  type TableColumnType,
  type TableOptions,
  type TemplateField,
} from '../../api/contract'
import FieldOptionsInput from './FieldOptionsInput.vue'

const props = defineProps<{ fields: TemplateField[] }>()

const emit = defineEmits<{
  'update:fields': [value: TemplateField[]]
  insert: [field: TemplateField]
}>()

let seq = 0

// 表格字段的默认列：与产品销售合同模板一致（序号/名称/规格/厂家/单位/数量/单价/总金额/备注）。
// 切到「表格」类型时自动铺一份，省得用户从零配列。
const DEFAULT_TABLE_COLUMNS: TableColumn[] = [
  { key: 'c1', label: '序号', type: 'index', width: '8%' },
  { key: 'c2', label: '产品名称', type: 'text', source: 'name', width: '16%' },
  { key: 'c3', label: '规格型号', type: 'text', source: 'spec', width: '14%' },
  { key: 'c4', label: '生产厂家', type: 'text', source: 'manufacturer', width: '14%' },
  { key: 'c5', label: '单位', type: 'text', source: 'unit', width: '7%' },
  { key: 'c6', label: '数量', type: 'number', width: '8%' },
  { key: 'c7', label: '单价（元）', type: 'number', source: 'price', width: '11%' },
  { key: 'c8', label: '总金额（元）', type: 'number', formula: 'c6*c7', width: '13%' },
  { key: 'c9', label: '备注/配置', type: 'text', source: 'remark', width: '11%' },
]

const DEFAULT_TABLE_OPTIONS: TableOptions = {
  header_bg: '#e8eef7',
  border_color: '#94a3b8',
  show_total: true,
  total_column: 'c8',
  total_label: '合计',
  amount_upper: true,
}

function addField() {
  seq = 0
  for (const f of props.fields) {
    const m = /^field_(\d+)$/.exec(f.key)
    if (m) seq = Math.max(seq, Number(m[1]))
  }
  seq += 1
  const field: TemplateField = { key: `field_${seq}`, label: '', type: 'text', required: false, width: 'full' }
  emit('update:fields', [...props.fields, field])
}

function update(index: number, patch: Partial<TemplateField>) {
  const fields = props.fields.map((f, i) => (i === index ? { ...f, ...patch } : f))
  emit('update:fields', fields)
}

function remove(index: number) {
  emit(
    'update:fields',
    props.fields.filter((_, i) => i !== index),
  )
}

function move(index: number, delta: number) {
  const target = index + delta
  if (target < 0 || target >= props.fields.length) return
  const fields = [...props.fields]
  ;[fields[index], fields[target]] = [fields[target], fields[index]]
  emit('update:fields', fields)
}

// ---- 表格字段 ----

function columnsOf(field: TemplateField): TableColumn[] {
  return field.columns || []
}

// changeFieldType 切换字段类型：切到表格时铺默认列与默认外观（整行显示）。
function changeFieldType(index: number, type: FieldType) {
  const field = props.fields[index]
  if (type !== 'table') {
    update(index, { type })
    return
  }
  const patch: Partial<TemplateField> = { type, width: 'full' }
  if (columnsOf(field).length === 0) {
    patch.columns = DEFAULT_TABLE_COLUMNS.map((c) => ({ ...c }))
  }
  if (!field.table) {
    // 合计列必须是本表真实存在的列（后端会校验），默认取 c8，没有就取第一个数字列
    const cols = patch.columns || columnsOf(field)
    const totalColumn = cols.some((c) => c.key === 'c8')
      ? 'c8'
      : (cols.find((c) => c.type === 'number')?.key ?? '')
    patch.table = { ...DEFAULT_TABLE_OPTIONS, total_column: totalColumn }
  }
  update(index, patch)
}

function updateTable(index: number, patch: Partial<TableOptions>) {
  const field = props.fields[index]
  update(index, { table: { ...(field.table || {}), ...patch } })
}

function updateColumn(index: number, colIndex: number, patch: Partial<TableColumn>) {
  const field = props.fields[index]
  const columns = columnsOf(field).map((c, i) => (i === colIndex ? { ...c, ...patch } : c))
  update(index, { columns })
}

// changeColumnType 换列类型：下拉列必须带选项（后端会校验），先给两个默认项。
function changeColumnType(index: number, colIndex: number, type: TableColumnType) {
  const field = props.fields[index]
  const col = columnsOf(field)[colIndex]
  if (!col) return
  const patch: Partial<TableColumn> = { type }
  if (type === 'select') {
    if (!col.options || col.options.length === 0) patch.options = ['选项一', '选项二']
  } else {
    patch.options = undefined
  }
  updateColumn(index, colIndex, patch)
}

// addColumn 新增列：列 key 用 c{列数+1}，与已有 key 冲突则顺延。
function addColumn(index: number) {
  const field = props.fields[index]
  const columns = columnsOf(field)
  const used = new Set(columns.map((c) => c.key))
  let n = columns.length + 1
  while (used.has(`c${n}`)) n += 1
  const column: TableColumn = { key: `c${n}`, label: `第 ${n} 列`, type: 'text' }
  update(index, { columns: [...columns, column] })
}

// removeColumn 删列：同时清掉指向它的计算式与合计列（后端会校验引用存在性）。
function removeColumn(index: number, colIndex: number) {
  const field = props.fields[index]
  const columns = columnsOf(field)
  const removed = columns[colIndex]
  if (!removed) return
  const rest = columns.filter((_, i) => i !== colIndex)
  const keys = new Set(rest.map((c) => c.key))
  const next = rest.map((c) => {
    if (!c.formula) return c
    const valid = splitFormula(c.formula).filter((ref) => ref !== removed.key && keys.has(ref))
    return { ...c, formula: valid.join('*') }
  })
  const table: TableOptions = { ...(field.table || {}) }
  if (table.total_column === removed.key) table.total_column = ''
  update(index, { columns: next, table })
}

function moveColumn(index: number, colIndex: number, delta: number) {
  const field = props.fields[index]
  const columns = [...columnsOf(field)]
  const target = colIndex + delta
  if (target < 0 || target >= columns.length) return
  ;[columns[colIndex], columns[target]] = [columns[target], columns[colIndex]]
  update(index, { columns })
}

// changeFormula 提交计算式：只保留指向本表已有列（且不是自己）的引用，
// 后端对无效引用会直接判非法字段。
function changeFormula(index: number, colIndex: number, formula: string) {
  const field = props.fields[index]
  const columns = columnsOf(field)
  const col = columns[colIndex]
  if (!col) return
  const keys = new Set(columns.map((c) => c.key))
  const valid = splitFormula(formula).filter((ref) => ref !== col.key && keys.has(ref))
  updateColumn(index, colIndex, { formula: valid.join('*') })
}

// invalidRefs 计算式里指向不存在列的引用（用于提示）。
function invalidRefs(col: TableColumn, columns: TableColumn[]): string[] {
  if (!col.formula) return []
  const keys = new Set(columns.map((c) => c.key))
  return splitFormula(col.formula).filter((ref) => ref === col.key || !keys.has(ref))
}

function splitFormula(formula: string): string[] {
  return (formula || '')
    .split('*')
    .map((p) => p.trim())
    .filter(Boolean)
}

// colorInputValue 给 <input type=color> 一个合法值（空值时用白色占位）。
function colorInputValue(value: string | undefined): string {
  const v = (value || '').trim()
  return /^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/.test(v) ? v : '#ffffff'
}
</script>

<style scoped>
.editor-btn {
  @apply w-8 h-8 shrink-0 inline-flex items-center justify-center rounded-lg text-muted-foreground hover:text-brand-600 dark:hover:text-brand-300 hover:bg-muted transition-colors disabled:opacity-30 disabled:pointer-events-none;
}
.editor-btn svg {
  @apply w-4 h-4;
}
</style>
