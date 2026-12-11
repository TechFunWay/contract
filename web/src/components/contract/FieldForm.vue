<template>
  <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
    <div
      v-for="field in fields"
      :key="field.key"
      class="min-w-0"
      :class="field.width === 'half' ? '' : 'sm:col-span-2'"
    >
      <label class="flex items-center justify-between gap-2 text-sm font-medium text-foreground mb-1.5">
        <span class="min-w-0 truncate">
          {{ field.label }}
          <span v-if="field.required" class="text-seal">*</span>
        </span>
        <!-- 配了客户档案映射的字段出「选客户」：模糊查询一键带入，免重复录入 -->
        <button
          v-if="field.customer && field.type !== 'table'"
          type="button"
          class="shrink-0 inline-flex items-center gap-1 text-xs font-semibold text-brand-600 dark:text-brand-300 hover:underline"
          @click="openCustomerPicker(field)"
        >
          选客户
        </button>
      </label>

      <textarea
        v-if="field.type === 'textarea'"
        :value="modelValue[field.key] || ''"
        class="input-field min-h-[72px]"
        :placeholder="field.placeholder || `请输入${field.label}`"
        @input="set(field.key, ($event.target as HTMLTextAreaElement).value)"
      ></textarea>

      <select
        v-else-if="field.type === 'select'"
        :value="modelValue[field.key] || ''"
        class="input-field"
        @change="set(field.key, ($event.target as HTMLSelectElement).value)"
      >
        <option value="" disabled>请选择{{ field.label }}</option>
        <option v-for="opt in field.options || []" :key="opt" :value="opt">{{ opt }}</option>
      </select>

      <!-- 表格字段：值是一段 JSON 字符串，仍走 values[field.key]，整体类型不变 -->
      <div v-else-if="field.type === 'table'" class="min-w-0">
        <TableFieldInput
          :field="field"
          :model-value="modelValue[field.key] || ''"
          @update:model-value="set(field.key, $event)"
        />
      </div>

      <input
        v-else
        :type="inputType(field.type)"
        :value="modelValue[field.key] || ''"
        class="input-field"
        :placeholder="field.placeholder || `请输入${field.label}`"
        @input="set(field.key, ($event.target as HTMLInputElement).value)"
      />
    </div>
  </div>

  <!-- 客户档案选择：按字段映射的属性带入当前字段 -->
  <Modal v-model="pickerVisible" title="从客户档案带入" :closable="true">
    <div class="space-y-2.5">
      <p v-if="pickerField" class="text-xs text-muted-foreground">
        选中客户后，将其「{{ attrLabel(pickerField.customer) }}」填入字段「{{ pickerField.label }}」
      </p>
      <input
        v-model="pickerKeyword"
        class="input-field !px-3 !py-1.5 sm:!py-2.5 text-base leading-tight sm:text-sm sm:leading-normal"
        placeholder="搜索公司名称、联系人、联系方式或地址…"
        @input="searchCustomers"
      />
      <div v-if="pickerLoading" class="text-sm text-muted-foreground py-4 text-center">加载中…</div>
      <div v-else-if="pickerList.length === 0" class="text-sm text-muted-foreground py-4 text-center">
        没有匹配的客户，先到「客户档案」新增后再回来带入
      </div>
      <div v-else class="max-h-[320px] overflow-y-auto space-y-1.5 pr-1">
        <button
          v-for="customer in pickerList"
          :key="customer.id"
          type="button"
          class="w-full text-left rounded-lg border border-border px-3 py-2 hover:border-brand-500 hover:bg-brand-500/5 transition-colors"
          @click="pickCustomer(customer)"
        >
          <div class="text-sm font-semibold text-foreground truncate">{{ customer.name }}</div>
          <div class="text-[11px] text-muted-foreground truncate">
            <span v-if="customer.contact">{{ customer.contact }}</span>
            <span v-if="customer.phone"> · {{ customer.phone }}</span>
            <span v-if="pickerField?.customer && attrOf(customer, pickerField.customer)"> · {{ attrOf(customer, pickerField.customer) }}</span>
          </div>
        </button>
      </div>
    </div>
  </Modal>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import Modal from '../Modal.vue'
import { getCustomers, type Customer, type TemplateField } from '../../api/contract'
import TableFieldInput from './TableFieldInput.vue'

const props = defineProps<{
  fields: TemplateField[]
  modelValue: Record<string, string>
}>()

const emit = defineEmits<{
  'update:modelValue': [value: Record<string, string>]
}>()

function set(key: string, value: string) {
  emit('update:modelValue', { ...props.modelValue, [key]: value })
}

function inputType(type: TemplateField['type']): string {
  if (type === 'number') return 'number'
  if (type === 'date') return 'date'
  return 'text'
}

// ---- 客户档案带入 ----
const pickerVisible = ref(false)
const pickerKeyword = ref('')
const pickerLoading = ref(false)
const pickerList = ref<Customer[]>([])
const pickerField = ref<TemplateField | null>(null)

const CUSTOMER_ATTR_LABELS: Record<string, string> = {
  name: '公司名称',
  address: '地址',
  legal_person: '法人名称',
  contact: '联系人',
  phone: '联系方式',
  tax_no: '机构代码（税号）',
  bank_account: '对公账户',
  bank: '开户行',
}

function attrLabel(attr?: string): string {
  return (attr && CUSTOMER_ATTR_LABELS[attr]) || '公司名称'
}

function attrOf(customer: Customer, attr?: string): string {
  if (!attr) return ''
  const value = (customer as unknown as Record<string, string>)[attr]
  return typeof value === 'string' ? value : ''
}

async function openCustomerPicker(field: TemplateField) {
  if (field.type === 'table' || !field.customer) return
  pickerField.value = field
  pickerKeyword.value = ''
  pickerVisible.value = true
  await searchCustomers()
}

async function searchCustomers() {
  pickerLoading.value = true
  try {
    const res = await getCustomers({ pageSize: 50, keyword: pickerKeyword.value.trim() || undefined })
    pickerList.value = res.data?.code === 0 ? res.data.data?.items || [] : []
  } catch {
    pickerList.value = []
  } finally {
    pickerLoading.value = false
  }
}

function pickCustomer(customer: Customer) {
  const field = pickerField.value
  if (!field || !field.customer || field.type === 'table') return
  set(field.key, attrOf(customer, field.customer))
  pickerVisible.value = false
}
</script>
