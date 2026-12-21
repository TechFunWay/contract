<template>
  <div class="page-container">
    <PageHeader title="合同档案" description="录入已签合同，上传签署扫描件，跟踪履约与到期">
      <template #actions>
        <button
          class="btn-brand !px-3 !py-2 sm:!px-4 sm:!py-2.5 text-[13px] sm:text-sm"
          @click="openCreate"
        >
          ＋ 录入合同
        </button>
      </template>
    </PageHeader>

    <div class="surface rounded-2xl p-2.5 sm:p-5 space-y-3">
      <div class="flex flex-wrap gap-1.5 sm:gap-2">
        <button
          v-for="tab in statusTabs"
          :key="tab.value"
          class="px-3 py-1 rounded-full text-xs sm:px-4 sm:py-1.5 sm:text-sm font-medium transition-colors"
          :class="status === tab.value ? 'bg-brand-500 text-white' : 'bg-muted text-muted-foreground hover:text-foreground'"
          @click="switchStatus(tab.value)"
        >
          {{ tab.label }}
        </button>
      </div>

      <form class="flex gap-2" @submit.prevent="search">
        <input
          v-model="keyword"
          class="input-field flex-1 min-w-0"
          placeholder="搜索合同名称、编号、类型、相对方或备注…"
        />
        <button type="submit" class="btn-ghost !px-3 !py-2 text-xs sm:!px-5 sm:!py-2.5 sm:text-sm whitespace-nowrap">
          搜索
        </button>
      </form>

      <p v-if="noticeMsg" class="text-xs text-green-600 dark:text-green-400">{{ noticeMsg }}</p>
      <p v-if="errorMsg" class="text-xs text-red-500">{{ errorMsg }}</p>

      <div v-if="loading" class="text-sm text-muted-foreground py-8 text-center">加载中…</div>
      <div v-else-if="loadError" class="text-sm text-red-500 py-8 text-center">{{ loadError }}</div>
      <div v-else-if="archives.length === 0" class="text-sm text-muted-foreground py-8 text-center">
        {{ hasFilter ? '没有符合条件的合同档案' : '还没有合同档案，点右上角「录入合同」录入第一份已签合同' }}
      </div>

      <template v-else>
        <!-- 桌面端：表格 -->
        <div class="hidden md:block overflow-x-auto">
          <table class="w-full text-sm border-collapse">
            <thead>
              <tr class="text-left text-xs text-muted-foreground border-b border-border">
                <th class="py-2 pr-3 font-semibold">合同</th>
                <th class="py-2 pr-3 font-semibold">编号 / 相对方</th>
                <th class="py-2 pr-3 font-semibold text-right">金额</th>
                <th class="py-2 pr-3 font-semibold whitespace-nowrap">签订日</th>
                <th class="py-2 pr-3 font-semibold whitespace-nowrap">到期日</th>
                <th class="py-2 pr-3 font-semibold text-right">附件数</th>
                <th class="py-2 font-semibold text-right">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="archive in archives" :key="archive.id" class="border-b border-border/60">
                <td class="py-2 pr-3 max-w-[18rem]">
                  <div class="flex items-center gap-2 flex-wrap">
                    <button
                      class="font-medium text-foreground hover:text-brand-600 dark:hover:text-brand-300 text-left"
                      @click="viewArchive(archive)"
                    >
                      {{ archive.title }}
                    </button>
                    <span class="badge" :class="statusBadge[archive.status]">{{ ARCHIVE_STATUS_LABELS[archive.status] }}</span>
                  </div>
                  <div v-if="archive.category" class="text-[11px] text-muted-foreground mt-0.5">{{ archive.category }}</div>
                </td>
                <td class="py-2 pr-3 text-muted-foreground">
                  <div class="truncate max-w-[10rem]">{{ archive.number || '—' }}</div>
                  <div class="text-[11px] truncate max-w-[10rem]">{{ archive.counterparty || '—' }}</div>
                </td>
                <td class="py-2 pr-3 text-right tabular-nums whitespace-nowrap">{{ formatAmount(archive.amount_cents) }}</td>
                <td class="py-2 pr-3 text-muted-foreground whitespace-nowrap">{{ shortDate(archive.sign_date) }}</td>
                <td class="py-2 pr-3 text-muted-foreground whitespace-nowrap">{{ shortDate(archive.expire_date) }}</td>
                <td class="py-2 pr-3 text-muted-foreground text-right tabular-nums">{{ archive.file_count }}</td>
                <td class="py-2 text-right whitespace-nowrap">
                  <button class="btn-ghost !px-2 !py-1 text-xs" @click="viewArchive(archive)">查看</button>
                  <button class="btn-ghost ml-1 !px-2 !py-1 text-xs" @click="openEdit(archive)">编辑</button>
                  <button class="ml-1 text-xs text-red-500 hover:underline px-1" @click="askDelete(archive)">删除</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- 手机端：卡片，信息压紧 -->
        <div class="md:hidden space-y-2">
          <div
            v-for="archive in archives"
            :key="archive.id"
            class="rounded-xl border border-border p-2.5 space-y-1.5 bg-surface/60"
          >
            <div class="flex items-start justify-between gap-2 min-w-0">
              <button
                class="text-sm font-semibold text-foreground truncate text-left min-w-0"
                @click="viewArchive(archive)"
              >
                {{ archive.title }}
              </button>
              <span class="badge shrink-0" :class="statusBadge[archive.status]">{{ ARCHIVE_STATUS_LABELS[archive.status] }}</span>
            </div>
            <div class="text-[11px] text-muted-foreground truncate">
              {{ archive.number || '未编号' }}<template v-if="archive.category"> · {{ archive.category }}</template> · {{ archive.counterparty || '未填相对方' }}
            </div>
            <div class="text-[11px] text-muted-foreground truncate">
              <span class="tabular-nums">{{ formatAmount(archive.amount_cents) }}</span> · 签 {{ shortDate(archive.sign_date) }} · 到期 {{ shortDate(archive.expire_date) }} · {{ archive.file_count }} 附件
            </div>
            <div class="flex items-center gap-1.5 flex-wrap">
              <button class="btn-ghost !px-2 !py-1 text-xs" @click="viewArchive(archive)">查看</button>
              <button class="btn-ghost !px-2 !py-1 text-xs" @click="openEdit(archive)">编辑</button>
              <button class="text-xs text-red-500 hover:underline px-1" @click="askDelete(archive)">删除</button>
            </div>
          </div>
        </div>
      </template>

      <template v-if="!loading && !loadError && total > 0">
        <div
          v-if="total > pageSize"
          class="flex items-center justify-between gap-2 text-[11px] sm:text-sm text-muted-foreground"
        >
          <span>共 {{ total }} 份 · 第 {{ page }} / {{ totalPages }} 页</span>
          <div class="flex gap-1.5 sm:gap-2 items-center">
            <button class="btn-ghost !px-2.5 !py-1 text-xs sm:!px-3" :disabled="page <= 1" @click="prevPage">上一页</button>
            <button class="btn-ghost !px-2.5 !py-1 text-xs sm:!px-3" :disabled="page * pageSize >= total" @click="nextPage">下一页</button>
          </div>
        </div>
        <p v-else class="text-[11px] text-muted-foreground">共 {{ total }} 份合同档案</p>
      </template>
    </div>

    <ArchiveFormModal v-model="formVisible" :archive="editing" :prefill="prefill" @saved="onSaved" />

    <ConfirmDialog
      v-model="deleteVisible"
      title="删除合同档案"
      :message="deleteMsg"
      confirm-text="删除"
      confirm-type="danger"
      @confirm="confirmDelete"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import PageHeader from '../components/PageHeader.vue'
import ConfirmDialog from '../components/ConfirmDialog.vue'
import ArchiveFormModal from '../components/contract/ArchiveFormModal.vue'
import {
  ARCHIVE_STATUS_LABELS,
  deleteArchive,
  getArchives,
  getContract,
  type ArchivePayload,
  type ArchiveStatus,
  type ArchiveSummary,
} from '../api/contract'

const route = useRoute()
const router = useRouter()

const archives = ref<ArchiveSummary[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 20
const keyword = ref('')
const status = ref<ArchiveStatus | ''>('')
const loading = ref(false)
const loadError = ref('')
const errorMsg = ref('')
const noticeMsg = ref('')

const statusTabs: { value: ArchiveStatus | ''; label: string }[] = [
  { value: '', label: '全部' },
  { value: 'active', label: '履行中' },
  { value: 'completed', label: '已完成' },
  { value: 'terminated', label: '已终止' },
]

const statusBadge: Record<ArchiveStatus, string> = {
  active: 'bg-brand-500/10 text-brand-700 dark:text-brand-300',
  completed: 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400',
  terminated: 'bg-muted text-muted-foreground',
}

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))
const hasFilter = computed(() => !!keyword.value.trim() || !!status.value)

let noticeTimer: number | undefined
function flashNotice(message: string) {
  noticeMsg.value = message
  if (noticeTimer) window.clearTimeout(noticeTimer)
  noticeTimer = window.setTimeout(() => {
    noticeMsg.value = ''
  }, 2200)
}

function formatAmount(cents: number | null): string {
  if (cents === null || cents === undefined) return '—'
  return '¥' + (cents / 100).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

function shortDate(value: string | null): string {
  return value ? value.slice(0, 10) : '—'
}

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const res = await getArchives({
      page: page.value,
      pageSize,
      keyword: keyword.value.trim() || undefined,
      status: status.value || undefined,
    })
    if (res.data?.code === 0) {
      archives.value = res.data.data?.items || []
      total.value = res.data.data?.total || 0
    } else {
      archives.value = []
      total.value = 0
      loadError.value = res.data?.message || '加载合同档案失败'
    }
  } catch (err: any) {
    archives.value = []
    total.value = 0
    loadError.value = err.response?.data?.message || '加载合同档案失败'
  } finally {
    loading.value = false
  }
}

function search() {
  page.value = 1
  load()
}

function switchStatus(value: ArchiveStatus | '') {
  if (status.value === value) return
  status.value = value
  page.value = 1
  load()
}

function prevPage() {
  if (page.value > 1) {
    page.value--
    load()
  }
}

function nextPage() {
  if (page.value * pageSize < total.value) {
    page.value++
    load()
  }
}

const formVisible = ref(false)
const editing = ref<ArchiveSummary | null>(null)
const prefill = ref<Partial<ArchivePayload> | null>(null)

function openCreate() {
  editing.value = null
  prefill.value = null
  formVisible.value = true
}

function openEdit(archive: ArchiveSummary) {
  editing.value = archive
  prefill.value = null
  formVisible.value = true
}

function viewArchive(archive: ArchiveSummary) {
  router.push(`/admin/contract-archives/${archive.id}`)
}

async function onSaved() {
  const wasEditing = !!editing.value
  if (!wasEditing) page.value = 1
  flashNotice(wasEditing ? '已更新合同档案' : '已录入合同档案')
  await load()
}

const deleteVisible = ref(false)
const deleteTarget = ref<ArchiveSummary | null>(null)
const deleteMsg = ref('')

function askDelete(archive: ArchiveSummary) {
  deleteTarget.value = archive
  deleteMsg.value = `确认删除合同档案「${archive.title}」？档案下的全部签署文件也会一并删除，且不可恢复。`
  deleteVisible.value = true
}

async function confirmDelete() {
  const target = deleteTarget.value
  if (!target) return
  try {
    const res = await deleteArchive(target.id)
    if (res.data?.code === 0) {
      flashNotice('已删除合同档案')
      if (archives.value.length === 1 && page.value > 1) page.value--
      await load()
    } else {
      errorMsg.value = res.data?.message || '删除失败'
    }
  } catch (err: any) {
    errorMsg.value = err.response?.data?.message || '删除失败'
  } finally {
    deleteTarget.value = null
  }
}

async function consumeFromContract() {
  const raw = route.query.from_contract
  if (!raw) return
  const id = Number(Array.isArray(raw) ? raw[0] : raw)
  // 用后清掉 query，防止刷新页面重复弹出来源合同
  await router.replace({ path: '/admin/contract-archives' })
  if (!Number.isFinite(id) || id <= 0) return
  try {
    const res = await getContract(id)
    if (res.data?.code === 0 && res.data.data) {
      const contract = res.data.data
      editing.value = null
      prefill.value = {
        title: contract.title || '',
        sign_date: contract.sign_date ? String(contract.sign_date).slice(0, 10) : null,
        remark: contract.remark || '',
        source_contract_id: id,
      }
      formVisible.value = true
    } else {
      errorMsg.value = res.data?.message || '来源合同不存在或已被删除'
    }
  } catch (err: any) {
    errorMsg.value = err.response?.data?.message || '来源合同不存在或已被删除'
  }
}

onMounted(async () => {
  await load()
  await consumeFromContract()
})
</script>
