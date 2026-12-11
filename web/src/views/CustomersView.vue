<template>
  <div class="page-container">
    <PageHeader title="客户档案" description="买卖双方公司信息存一次，填写合同时模糊查询一键带入，不再重复录入">
      <template #actions>
        <button class="btn-brand !px-3 !py-2 sm:!px-4 sm:!py-2.5 text-[13px] sm:text-sm" @click="openCreate">
          ＋ 新增客户
        </button>
      </template>
    </PageHeader>

    <div class="surface rounded-2xl p-3 sm:p-5 space-y-3">
      <form class="flex gap-2" @submit.prevent="search">
        <input
          v-model="keyword"
          class="input-field !px-3 !py-1.5 sm:!py-2.5 text-base leading-tight sm:text-sm sm:leading-normal min-w-0"
          placeholder="搜索公司名称、联系人、联系方式或地址…"
        />
        <button type="submit" class="btn-ghost !px-3 !py-2 text-xs sm:!px-5 sm:!py-2.5 sm:text-sm whitespace-nowrap">
          搜索
        </button>
      </form>

      <p v-if="noticeMsg" class="text-xs text-green-600 dark:text-green-400">{{ noticeMsg }}</p>
      <p v-if="errorMsg" class="text-xs text-red-500">{{ errorMsg }}</p>

      <div v-if="loading" class="text-sm text-muted-foreground py-8 text-center">加载中…</div>
      <div v-else-if="customers.length === 0" class="text-sm text-muted-foreground py-8 text-center">
        还没有客户，点右上角「新增客户」录入第一条
      </div>

      <template v-else>
        <!-- 桌面端：表格 -->
        <div class="hidden md:block overflow-x-auto">
          <table class="w-full text-sm border-collapse">
            <thead>
              <tr class="text-left text-xs text-muted-foreground border-b border-border">
                <th class="py-2 pr-3 font-semibold">公司名称</th>
                <th class="py-2 pr-3 font-semibold">联系人</th>
                <th class="py-2 pr-3 font-semibold">联系方式</th>
                <th class="py-2 pr-3 font-semibold">法人</th>
                <th class="py-2 pr-3 font-semibold">地址</th>
                <th class="py-2 font-semibold text-right w-28">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="customer in customers" :key="customer.id" class="border-b border-border/60">
                <td class="py-2 pr-3 text-foreground font-medium">{{ customer.name }}</td>
                <td class="py-2 pr-3 text-muted-foreground">{{ customer.contact || '—' }}</td>
                <td class="py-2 pr-3 text-muted-foreground">{{ customer.phone || '—' }}</td>
                <td class="py-2 pr-3 text-muted-foreground">{{ customer.legal_person || '—' }}</td>
                <td class="py-2 pr-3 text-muted-foreground truncate max-w-[16rem]">{{ customer.address || '—' }}</td>
                <td class="py-2 text-right whitespace-nowrap">
                  <button class="btn-ghost !px-2 !py-1 text-xs" @click="openEdit(customer)">编辑</button>
                  <button class="ml-1 text-xs text-red-500 hover:underline" @click="openDelete(customer)">删除</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- 手机端：卡片，次要信息压成一行 -->
        <div class="md:hidden space-y-2">
          <div
            v-for="customer in customers"
            :key="customer.id"
            class="rounded-xl border border-border p-2.5 space-y-1.5 bg-surface/60"
          >
            <div class="min-w-0">
              <div class="text-sm font-semibold text-foreground truncate">{{ customer.name }}</div>
              <div class="text-[11px] text-muted-foreground truncate">
                <span v-if="customer.contact">{{ customer.contact }}</span>
                <span v-if="customer.phone"> · {{ customer.phone }}</span>
                <span v-if="customer.address"> · {{ customer.address }}</span>
              </div>
            </div>
            <div class="flex items-center gap-2">
              <button class="btn-ghost !px-2 !py-1 text-xs" @click="openEdit(customer)">编辑</button>
              <button class="text-xs text-red-500 hover:underline" @click="openDelete(customer)">删除</button>
            </div>
          </div>
        </div>
      </template>

      <p v-if="customers.length > 0" class="text-[11px] text-muted-foreground">共 {{ total }} 条客户</p>
    </div>

    <!-- 新增 / 编辑 -->
    <Modal v-model="formVisible" :title="editing ? '编辑客户' : '新增客户'" :closable="true">
      <form class="space-y-2.5" @submit.prevent="save">
        <div>
          <label class="block text-xs text-muted-foreground mb-1">公司名称 <span class="text-red-500">*</span></label>
          <input v-model="form.name" class="input-field !px-3 !py-1.5 sm:!py-2.5 text-base leading-tight sm:text-sm sm:leading-normal" placeholder="如：某某科技有限公司" />
        </div>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
          <div>
            <label class="block text-xs text-muted-foreground mb-1">联系人</label>
            <input v-model="form.contact" class="input-field !px-3 !py-1.5 sm:!py-2.5 text-base leading-tight sm:text-sm sm:leading-normal" placeholder="如：张三" />
          </div>
          <div>
            <label class="block text-xs text-muted-foreground mb-1">联系方式</label>
            <input v-model="form.phone" class="input-field !px-3 !py-1.5 sm:!py-2.5 text-base leading-tight sm:text-sm sm:leading-normal" placeholder="如：13800000000" />
          </div>
          <div>
            <label class="block text-xs text-muted-foreground mb-1">法人名称</label>
            <input v-model="form.legal_person" class="input-field !px-3 !py-1.5 sm:!py-2.5 text-base leading-tight sm:text-sm sm:leading-normal" placeholder="选填" />
          </div>
          <div>
            <label class="block text-xs text-muted-foreground mb-1">机构代码（税号）</label>
            <input v-model="form.tax_no" class="input-field !px-3 !py-1.5 sm:!py-2.5 text-base leading-tight sm:text-sm sm:leading-normal" placeholder="选填" />
          </div>
          <div>
            <label class="block text-xs text-muted-foreground mb-1">对公账户</label>
            <input v-model="form.bank_account" class="input-field !px-3 !py-1.5 sm:!py-2.5 text-base leading-tight sm:text-sm sm:leading-normal" placeholder="选填" />
          </div>
          <div>
            <label class="block text-xs text-muted-foreground mb-1">开户行</label>
            <input v-model="form.bank" class="input-field !px-3 !py-1.5 sm:!py-2.5 text-base leading-tight sm:text-sm sm:leading-normal" placeholder="选填" />
          </div>
        </div>
        <div>
          <label class="block text-xs text-muted-foreground mb-1">地址</label>
          <input v-model="form.address" class="input-field !px-3 !py-1.5 sm:!py-2.5 text-base leading-tight sm:text-sm sm:leading-normal" placeholder="选填" />
        </div>
        <div>
          <label class="block text-xs text-muted-foreground mb-1">备注</label>
          <textarea v-model="form.remark" class="input-field !px-3 !py-1.5 sm:!py-2.5 text-base leading-tight sm:text-sm sm:leading-normal min-h-[60px]" placeholder="选填"></textarea>
        </div>

        <p v-if="formError" class="text-xs text-red-500">{{ formError }}</p>

        <div class="flex gap-2 pt-1">
          <button type="submit" class="btn-brand flex-1 !py-2 text-[13px] sm:text-sm" :disabled="saving">
            {{ saving ? '保存中…' : '保存' }}
          </button>
          <button type="button" class="btn-ghost !px-4 !py-2 text-[13px] sm:text-sm" @click="formVisible = false">
            取消
          </button>
        </div>
      </form>
    </Modal>

    <!-- 删除 -->
    <ConfirmDialog
      v-model="deleteVisible"
      title="删除客户"
      :message="deleteMsg"
      confirm-text="删除"
      confirm-type="danger"
      @confirm="confirmDelete"
    />
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import PageHeader from '../components/PageHeader.vue'
import Modal from '../components/Modal.vue'
import ConfirmDialog from '../components/ConfirmDialog.vue'
import {
  createCustomer,
  deleteCustomer,
  getCustomers,
  updateCustomer,
  type Customer,
  type CustomerPayload,
} from '../api/contract'

const customers = ref<Customer[]>([])
const total = ref(0)
const keyword = ref('')
const loading = ref(false)
const errorMsg = ref('')
const noticeMsg = ref('')

const formVisible = ref(false)
const editing = ref<Customer | null>(null)
const saving = ref(false)
const formError = ref('')
const form = ref<CustomerPayload>({
  name: '',
  address: '',
  legal_person: '',
  contact: '',
  phone: '',
  tax_no: '',
  bank_account: '',
  bank: '',
  remark: '',
})

const deleteVisible = ref(false)
const deleteTarget = ref<Customer | null>(null)
const deleting = ref(false)
const deleteMsg = ref('')

async function load() {
  loading.value = true
  errorMsg.value = ''
  try {
    const res = await getCustomers({ pageSize: 100, keyword: keyword.value.trim() || undefined })
    if (res.data?.code === 0) {
      customers.value = res.data.data?.items || []
      total.value = res.data.data?.total || 0
    } else {
      customers.value = []
      errorMsg.value = res.data?.message || '加载客户失败'
    }
  } catch (err: any) {
    customers.value = []
    errorMsg.value = err.response?.data?.message || '加载客户失败'
  } finally {
    loading.value = false
  }
}

function search() {
  load()
}

function emptyForm(): CustomerPayload {
  return {
    name: '',
    address: '',
    legal_person: '',
    contact: '',
    phone: '',
    tax_no: '',
    bank_account: '',
    bank: '',
    remark: '',
  }
}

function openCreate() {
  editing.value = null
  form.value = emptyForm()
  formError.value = ''
  formVisible.value = true
}

function openEdit(customer: Customer) {
  editing.value = customer
  form.value = {
    name: customer.name || '',
    address: customer.address || '',
    legal_person: customer.legal_person || '',
    contact: customer.contact || '',
    phone: customer.phone || '',
    tax_no: customer.tax_no || '',
    bank_account: customer.bank_account || '',
    bank: customer.bank || '',
    remark: customer.remark || '',
  }
  formError.value = ''
  formVisible.value = true
}

async function save() {
  const name = (form.value.name || '').trim()
  if (!name) {
    formError.value = '公司名称不能为空'
    return
  }
  saving.value = true
  formError.value = ''
  const payload: CustomerPayload = {
    name,
    address: (form.value.address || '').trim(),
    legal_person: (form.value.legal_person || '').trim(),
    contact: (form.value.contact || '').trim(),
    phone: (form.value.phone || '').trim(),
    tax_no: (form.value.tax_no || '').trim(),
    bank_account: (form.value.bank_account || '').trim(),
    bank: (form.value.bank || '').trim(),
    remark: (form.value.remark || '').trim(),
  }
  try {
    const res = editing.value
      ? await updateCustomer(editing.value.id, payload)
      : await createCustomer(payload)
    if (res.data?.code === 0) {
      formVisible.value = false
      noticeMsg.value = editing.value ? '已更新客户' : '已新增客户'
      setTimeout(() => {
        noticeMsg.value = ''
      }, 2000)
      await load()
    } else {
      formError.value = res.data?.message || '保存失败'
    }
  } catch (err: any) {
    formError.value = err.response?.data?.message || '保存失败'
  } finally {
    saving.value = false
  }
}

function openDelete(customer: Customer) {
  deleteTarget.value = customer
  deleteMsg.value = '确认删除客户「' + customer.name + '」？删除后不影响已生成的合同。'
  deleteVisible.value = true
}

async function confirmDelete() {
  const target = deleteTarget.value
  if (!target) return
  deleting.value = true
  try {
    const res = await deleteCustomer(target.id)
    if (res.data?.code === 0) {
      noticeMsg.value = '已删除客户'
      setTimeout(() => {
        noticeMsg.value = ''
      }, 2000)
      await load()
    } else {
      errorMsg.value = res.data?.message || '删除失败'
    }
  } catch (err: any) {
    errorMsg.value = err.response?.data?.message || '删除失败'
  } finally {
    deleting.value = false
    deleteTarget.value = null
  }
}

onMounted(load)
</script>
