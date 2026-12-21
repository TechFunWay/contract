<template>
  <Modal
    :model-value="modelValue"
    :title="archive ? '编辑合同档案' : '录入合同档案'"
    :closable="true"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <form class="space-y-2.5" @submit.prevent="submit">
      <div>
        <label class="block text-xs text-muted-foreground mb-1">合同名称 <span class="text-red-500">*</span></label>
        <input v-model="form.title" class="input-field" placeholder="如：办公楼租赁合同" />
      </div>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
        <div>
          <label class="block text-xs text-muted-foreground mb-1">合同编号</label>
          <input v-model="form.number" class="input-field" placeholder="选填，如 HT-2026-001" />
        </div>
        <div>
          <label class="block text-xs text-muted-foreground mb-1">合同类型</label>
          <input v-model="form.category" class="input-field" placeholder="选填，如 租赁合同" />
        </div>
        <div>
          <label class="block text-xs text-muted-foreground mb-1">相对方</label>
          <input v-model="form.counterparty" class="input-field" placeholder="选填，如 某某科技有限公司" />
        </div>
        <div>
          <label class="block text-xs text-muted-foreground mb-1">合同金额（元）</label>
          <input v-model="form.amount" class="input-field" inputmode="decimal" placeholder="选填，如 12000.00" />
        </div>
        <div>
          <label class="block text-xs text-muted-foreground mb-1">签订日期</label>
          <input v-model="form.sign_date" type="date" class="input-field" />
        </div>
        <div>
          <label class="block text-xs text-muted-foreground mb-1">到期日期</label>
          <input v-model="form.expire_date" type="date" class="input-field" />
        </div>
      </div>
      <div>
        <label class="block text-xs text-muted-foreground mb-1">履约状态</label>
        <select v-model="form.status" class="input-field">
          <option v-for="opt in statusOptions" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
        </select>
      </div>
      <div>
        <label class="block text-xs text-muted-foreground mb-1">备注</label>
        <textarea
          v-model="form.remark"
          class="input-field min-h-[60px]"
          placeholder="选填，付款节点、履约提醒等"
        ></textarea>
      </div>
      <p v-if="sourceContractId" class="text-[11px] text-muted-foreground">
        由已生成合同 #{{ sourceContractId }} 转入
      </p>

      <p v-if="formError" class="text-xs text-red-500">{{ formError }}</p>

      <div class="flex gap-2 pt-1">
        <button type="submit" class="btn-brand flex-1 !py-2 text-[13px] sm:text-sm" :disabled="saving">
          {{ saving ? '保存中…' : '保存' }}
        </button>
        <button type="button" class="btn-ghost !px-4 !py-2 text-[13px] sm:text-sm" @click="emit('update:modelValue', false)">
          取消
        </button>
      </div>
    </form>
  </Modal>
</template>

<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import Modal from '../Modal.vue'
import {
  ARCHIVE_STATUS_LABELS,
  createArchive,
  updateArchive,
  type ArchiveDetail,
  type ArchivePayload,
  type ArchiveStatus,
  type ArchiveSummary,
} from '../../api/contract'

const props = defineProps<{
  modelValue: boolean
  archive?: ArchiveSummary | null
  prefill?: Partial<ArchivePayload> | null
}>()

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  saved: [detail: ArchiveDetail]
}>()

const statusOptions = (Object.keys(ARCHIVE_STATUS_LABELS) as ArchiveStatus[]).map((value) => ({
  value,
  label: ARCHIVE_STATUS_LABELS[value],
}))

const form = reactive({
  title: '',
  number: '',
  category: '',
  counterparty: '',
  amount: '',
  sign_date: '',
  expire_date: '',
  status: 'active' as ArchiveStatus,
  remark: '',
})

const sourceContractId = ref<number | null>(null)
const saving = ref(false)
const formError = ref('')

function centsToAmount(cents: number | null | undefined): string {
  if (cents === null || cents === undefined) return ''
  return (cents / 100).toFixed(2)
}

function resetForm() {
  formError.value = ''
  const a = props.archive
  if (a) {
    form.title = a.title || ''
    form.number = a.number || ''
    form.category = a.category || ''
    form.counterparty = a.counterparty || ''
    form.amount = centsToAmount(a.amount_cents)
    form.sign_date = a.sign_date ? a.sign_date.slice(0, 10) : ''
    form.expire_date = a.expire_date ? a.expire_date.slice(0, 10) : ''
    form.status = a.status || 'active'
    form.remark = a.remark || ''
    sourceContractId.value = a.source_contract_id ?? null
    return
  }
  const p = props.prefill || {}
  form.title = p.title || ''
  form.number = p.number || ''
  form.category = p.category || ''
  form.counterparty = p.counterparty || ''
  form.amount = centsToAmount(p.amount_cents)
  form.sign_date = p.sign_date ? String(p.sign_date).slice(0, 10) : ''
  form.expire_date = p.expire_date ? String(p.expire_date).slice(0, 10) : ''
  form.status = p.status || 'active'
  form.remark = p.remark || ''
  sourceContractId.value = p.source_contract_id ?? null
}

watch(
  () => props.modelValue,
  (visible) => {
    if (visible) resetForm()
  },
  { immediate: true },
)

function parseAmountCents(raw: string): { value: number | null; error?: string } {
  const text = raw.trim().replace(/[,，¥￥\s]/g, '')
  if (!text) return { value: null }
  if (!/^\d+(\.\d{1,2})?$/.test(text)) {
    return { value: null, error: '合同金额格式不正确：请输入非负数字，最多两位小数' }
  }
  const [intPart, fracPart = ''] = text.split('.')
  const cents = Number(intPart) * 100 + Number((fracPart + '00').slice(0, 2))
  if (!Number.isSafeInteger(cents)) {
    return { value: null, error: '合同金额过大，请核对后再填' }
  }
  return { value: cents }
}

function dateFormatOk(value: string): boolean {
  return !value || /^\d{4}-\d{2}-\d{2}$/.test(value)
}

async function submit() {
  if (saving.value) return
  const title = form.title.trim()
  if (!title) {
    formError.value = '合同名称不能为空'
    return
  }
  const amount = parseAmountCents(form.amount)
  if (amount.error) {
    formError.value = amount.error
    return
  }
  const signDate = form.sign_date || ''
  const expireDate = form.expire_date || ''
  if (!dateFormatOk(signDate) || !dateFormatOk(expireDate)) {
    formError.value = '日期格式应为 YYYY-MM-DD'
    return
  }
  if (signDate && expireDate && expireDate < signDate) {
    formError.value = '到期日期不能早于签订日期'
    return
  }
  const payload: ArchivePayload = {
    title,
    number: form.number.trim(),
    category: form.category.trim(),
    counterparty: form.counterparty.trim(),
    amount_cents: amount.value,
    sign_date: signDate || null,
    expire_date: expireDate || null,
    status: form.status,
    remark: form.remark.trim(),
    source_contract_id: sourceContractId.value,
  }
  saving.value = true
  formError.value = ''
  try {
    const res = props.archive
      ? await updateArchive(props.archive.id, payload)
      : await createArchive(payload)
    if (res.data?.code === 0 && res.data.data) {
      emit('saved', res.data.data as ArchiveDetail)
      emit('update:modelValue', false)
    } else {
      formError.value = res.data?.message || '保存失败'
    }
  } catch (err: any) {
    formError.value = err.response?.data?.message || '保存失败'
  } finally {
    saving.value = false
  }
}
</script>
