<template>
  <div class="page-container">
    <PageHeader title="产品库" description="常用产品存一次，录表格时选一下就自动带入名称、规格、厂家、单位、单价">
      <template #actions>
        <button class="btn-brand !px-3 !py-2 sm:!px-4 sm:!py-2.5 text-[13px] sm:text-sm" @click="openCreate">
          ＋ 新增产品
        </button>
      </template>
    </PageHeader>

    <div class="surface rounded-2xl p-3 sm:p-5 space-y-3">
      <form class="flex gap-2" @submit.prevent="search">
        <input
          v-model="keyword"
          class="input-field !px-3 !py-1.5 sm:!py-2.5 text-base leading-tight sm:text-sm sm:leading-normal min-w-0"
          placeholder="搜索产品名称、规格型号或生产厂家…"
        />
        <button type="submit" class="btn-ghost !px-3 !py-2 text-xs sm:!px-5 sm:!py-2.5 sm:text-sm whitespace-nowrap">
          搜索
        </button>
      </form>

      <p v-if="noticeMsg" class="text-xs text-green-600 dark:text-green-400">{{ noticeMsg }}</p>
      <p v-if="errorMsg" class="text-xs text-red-500">{{ errorMsg }}</p>

      <div v-if="loading" class="text-sm text-muted-foreground py-8 text-center">加载中…</div>
      <div v-else-if="products.length === 0" class="text-sm text-muted-foreground py-8 text-center">
        还没有产品，点右上角「新增产品」录入第一条
      </div>

      <template v-else>
        <!-- 桌面端：表格 -->
        <div class="hidden md:block overflow-x-auto">
          <table class="w-full text-sm border-collapse">
            <thead>
              <tr class="text-left text-xs text-muted-foreground border-b border-border">
                <th class="py-2 pr-3 font-semibold">名称</th>
                <th class="py-2 pr-3 font-semibold">规格型号</th>
                <th class="py-2 pr-3 font-semibold">生产厂家</th>
                <th class="py-2 pr-3 font-semibold">单位</th>
                <th class="py-2 pr-3 font-semibold text-right">单价</th>
                <th class="py-2 pr-3 font-semibold">备注</th>
                <th class="py-2 font-semibold text-right w-28">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="product in products" :key="product.id" class="border-b border-border/60">
                <td class="py-2 pr-3 text-foreground font-medium">{{ product.name }}</td>
                <td class="py-2 pr-3 text-muted-foreground">{{ product.spec || '—' }}</td>
                <td class="py-2 pr-3 text-muted-foreground">{{ product.manufacturer || '—' }}</td>
                <td class="py-2 pr-3 text-muted-foreground">{{ product.unit || '—' }}</td>
                <td class="py-2 pr-3 text-right text-foreground">{{ product.price || '—' }}</td>
                <td class="py-2 pr-3 text-muted-foreground truncate max-w-[16rem]">{{ product.remark || '—' }}</td>
                <td class="py-2 text-right whitespace-nowrap">
                  <button class="btn-ghost !px-2 !py-1 text-xs" @click="openEdit(product)">编辑</button>
                  <button class="ml-1 text-xs text-red-500 hover:underline" @click="openDelete(product)">删除</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- 手机端：卡片，次要信息压成一行 -->
        <div class="md:hidden space-y-2">
          <div
            v-for="product in products"
            :key="product.id"
            class="rounded-xl border border-border p-2.5 space-y-1.5 bg-surface/60"
          >
            <div class="flex items-start justify-between gap-2">
              <div class="min-w-0">
                <div class="text-sm font-semibold text-foreground truncate">{{ product.name }}</div>
                <div class="text-[11px] text-muted-foreground truncate">
                  <span v-if="product.spec">{{ product.spec }}</span>
                  <span v-if="product.manufacturer"> · {{ product.manufacturer }}</span>
                  <span v-if="product.unit"> · {{ product.unit }}</span>
                </div>
              </div>
              <div class="text-sm font-semibold text-foreground shrink-0">{{ product.price || '—' }}</div>
            </div>
            <div class="flex items-center gap-2">
              <button class="btn-ghost !px-2 !py-1 text-xs" @click="openEdit(product)">编辑</button>
              <button class="text-xs text-red-500 hover:underline" @click="openDelete(product)">删除</button>
              <span v-if="product.remark" class="text-[11px] text-muted-foreground truncate ml-auto">{{ product.remark }}</span>
            </div>
          </div>
        </div>
      </template>

      <p v-if="products.length > 0" class="text-[11px] text-muted-foreground">共 {{ total }} 条产品</p>
    </div>

    <!-- 新增 / 编辑 -->
    <Modal v-model="formVisible" :title="editing ? '编辑产品' : '新增产品'" :closable="true">
      <form class="space-y-2.5" @submit.prevent="save">
        <div>
          <label class="block text-xs text-muted-foreground mb-1">产品名称 <span class="text-red-500">*</span></label>
          <input v-model="form.name" class="input-field !px-3 !py-1.5 sm:!py-2.5 text-base leading-tight sm:text-sm sm:leading-normal" placeholder="如：智能网关" />
        </div>
        <div>
          <label class="block text-xs text-muted-foreground mb-1">规格型号</label>
          <input v-model="form.spec" class="input-field !px-3 !py-1.5 sm:!py-2.5 text-base leading-tight sm:text-sm sm:leading-normal" placeholder="如：TG-2000" />
        </div>
        <div>
          <label class="block text-xs text-muted-foreground mb-1">生产厂家</label>
          <input v-model="form.manufacturer" class="input-field !px-3 !py-1.5 sm:!py-2.5 text-base leading-tight sm:text-sm sm:leading-normal" placeholder="如：某某科技有限公司" />
        </div>
        <div class="grid grid-cols-2 gap-2.5">
          <div>
            <label class="block text-xs text-muted-foreground mb-1">单位</label>
            <input v-model="form.unit" class="input-field !px-3 !py-1.5 sm:!py-2.5 text-base leading-tight sm:text-sm sm:leading-normal" placeholder="如：台" />
          </div>
          <div>
            <label class="block text-xs text-muted-foreground mb-1">单价（元）</label>
            <input v-model="form.price" class="input-field !px-3 !py-1.5 sm:!py-2.5 text-base leading-tight sm:text-sm sm:leading-normal" placeholder="如：1200" />
          </div>
        </div>
        <div>
          <label class="block text-xs text-muted-foreground mb-1">备注 / 配置</label>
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
      title="删除产品"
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
  createProduct,
  deleteProduct,
  getProducts,
  updateProduct,
  type Product,
  type ProductPayload,
} from '../api/contract'

const products = ref<Product[]>([])
const total = ref(0)
const keyword = ref('')
const loading = ref(false)
const errorMsg = ref('')
const noticeMsg = ref('')

const formVisible = ref(false)
const editing = ref<Product | null>(null)
const saving = ref(false)
const formError = ref('')
const form = ref<ProductPayload>({ name: '', spec: '', manufacturer: '', unit: '', price: '', remark: '' })

const deleteVisible = ref(false)
const deleteTarget = ref<Product | null>(null)
const deleting = ref(false)
const deleteMsg = ref('')

async function load() {
  loading.value = true
  errorMsg.value = ''
  try {
    const res = await getProducts({ pageSize: 100, keyword: keyword.value.trim() || undefined })
    if (res.data?.code === 0) {
      products.value = res.data.data?.items || []
      total.value = res.data.data?.total || 0
    } else {
      products.value = []
      errorMsg.value = res.data?.message || '加载产品失败'
    }
  } catch (err: any) {
    products.value = []
    errorMsg.value = err.response?.data?.message || '加载产品失败'
  } finally {
    loading.value = false
  }
}

function search() {
  load()
}

function openCreate() {
  editing.value = null
  form.value = { name: '', spec: '', manufacturer: '', unit: '', price: '', remark: '' }
  formError.value = ''
  formVisible.value = true
}

function openEdit(product: Product) {
  editing.value = product
  form.value = {
    name: product.name || '',
    spec: product.spec || '',
    manufacturer: product.manufacturer || '',
    unit: product.unit || '',
    price: product.price || '',
    remark: product.remark || '',
  }
  formError.value = ''
  formVisible.value = true
}

async function save() {
  const name = (form.value.name || '').trim()
  if (!name) {
    formError.value = '产品名称不能为空'
    return
  }
  saving.value = true
  formError.value = ''
  const payload: ProductPayload = {
    name,
    spec: (form.value.spec || '').trim(),
    manufacturer: (form.value.manufacturer || '').trim(),
    unit: (form.value.unit || '').trim(),
    price: (form.value.price || '').trim(),
    remark: (form.value.remark || '').trim(),
  }
  try {
    const res = editing.value
      ? await updateProduct(editing.value.id, payload)
      : await createProduct(payload)
    if (res.data?.code === 0) {
      formVisible.value = false
      noticeMsg.value = editing.value ? '已更新产品' : '已新增产品'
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

function openDelete(product: Product) {
  deleteTarget.value = product
  deleteMsg.value = `确认删除产品「${product.name}」？删除后不影响已生成的合同。`
  deleteVisible.value = true
}

async function confirmDelete() {
  const target = deleteTarget.value
  if (!target) return
  deleting.value = true
  try {
    const res = await deleteProduct(target.id)
    if (res.data?.code === 0) {
      noticeMsg.value = '已删除产品'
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
