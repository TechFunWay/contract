<template>
  <Modal :model-value="modelValue" title="选择产品" @update:model-value="close">
    <div class="space-y-3">
      <form class="flex gap-2" @submit.prevent="load">
        <input
          v-model="keyword"
          class="input-field !px-3 !py-2 text-base sm:text-sm min-w-0"
          placeholder="搜索产品名称、规格型号或生产厂家…"
        />
        <button type="submit" class="btn-ghost !px-3 !py-2 text-xs whitespace-nowrap">搜索</button>
      </form>

      <p class="text-[11px] text-muted-foreground">
        选中后，表格里带「来源」的列会自动带入对应内容{{ attrs.length ? `（${attrs.slice(1).map((a) => a.label).join('、') || attrs[0].label}）` : '' }}。
      </p>

      <div class="max-h-80 overflow-y-auto divide-y divide-border rounded-xl border border-border">
        <div v-if="loading" class="text-sm text-muted-foreground py-6 text-center">加载中…</div>
        <div v-else-if="errorMsg" class="text-sm text-red-500 py-6 px-3 text-center">{{ errorMsg }}</div>
        <div v-else-if="products.length === 0" class="text-sm text-muted-foreground py-6 px-3 text-center">
          产品库里还没有产品
        </div>
        <template v-else>
          <button
            v-for="product in products"
            :key="product.id"
            type="button"
            class="w-full text-left px-3 py-2.5 hover:bg-muted transition-colors"
            @click="choose(product)"
          >
            <div class="text-sm font-semibold text-foreground truncate">
              {{ product.name || '（未命名产品）' }}
            </div>
            <div class="text-[11px] text-muted-foreground mt-0.5 truncate">
              <span v-for="attr in attrs.slice(1)" :key="attr.key" class="mr-1.5">
                {{ attr.label }}：{{ attr.get(product) || '—' }}
              </span>
            </div>
          </button>
        </template>
      </div>

      <p class="text-[11px] text-muted-foreground">
        产品库还没有？到
        <RouterLink to="/admin/contract-products" class="text-brand-600 dark:text-brand-300 hover:underline">「产品库」页面</RouterLink>
        维护。
      </p>
    </div>
  </Modal>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import Modal from '../Modal.vue'
import { getProducts, type Product, type ProductSource, type TableColumn } from '../../api/contract'

// 产品属性 → 产品库字段的映射（source 与产品库字段同名）
const PRODUCT_ATTRS: { key: ProductSource; label: string; get: (p: Product) => string }[] = [
  { key: 'name', label: '产品名称', get: (p) => p.name },
  { key: 'spec', label: '规格型号', get: (p) => p.spec },
  { key: 'manufacturer', label: '生产厂家', get: (p) => p.manufacturer },
  { key: 'unit', label: '单位', get: (p) => p.unit },
  { key: 'price', label: '单价（元）', get: (p) => p.price },
  { key: 'remark', label: '备注', get: (p) => p.remark },
]

// 默认展示：名称、规格型号、生产厂家、单位、单价
const DEFAULT_ATTR_KEYS: ProductSource[] = ['name', 'spec', 'manufacturer', 'unit', 'price']

const props = withDefaults(
  defineProps<{
    modelValue: boolean
    // 可选：只显示这些列用到的产品属性（按列的 source 推导）
    visibleColumns?: TableColumn[]
  }>(),
  { visibleColumns: () => [] },
)

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  'select': [product: Product]
}>()

const products = ref<Product[]>([])
const keyword = ref('')
const loading = ref(false)
const errorMsg = ref('')

// 要展示的产品属性：给了列定义就按列的 source 取，没给就用默认那几项。
const attrs = computed(() => {
  const sources = [
    ...new Set((props.visibleColumns || []).map((c) => c.source).filter(Boolean) as ProductSource[]),
  ]
  const keys = sources.length ? sources : DEFAULT_ATTR_KEYS
  return keys
    .map((key) => PRODUCT_ATTRS.find((a) => a.key === key))
    .filter((a): a is (typeof PRODUCT_ATTRS)[number] => !!a)
})

async function load() {
  loading.value = true
  errorMsg.value = ''
  try {
    const res = await getProducts({ pageSize: 100, keyword: keyword.value.trim() || undefined })
    if (res.data?.code === 0) {
      products.value = res.data.data?.items || []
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

function close(value: boolean) {
  emit('update:modelValue', value)
}

function choose(product: Product) {
  emit('select', product)
  emit('update:modelValue', false)
}

// 每次打开弹窗都拉一次最新产品
watch(
  () => props.modelValue,
  (open) => {
    if (open) {
      keyword.value = ''
      load()
    }
  },
  { immediate: true },
)
</script>
