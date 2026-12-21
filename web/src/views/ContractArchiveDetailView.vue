<template>
  <div class="page-container">
    <template v-if="loading">
      <div class="surface rounded-2xl p-8 text-center text-sm text-muted-foreground">加载中…</div>
    </template>

    <template v-else-if="archive">
      <PageHeader :title="archive.title" description="合同档案详情：合同信息、履约状态与签署扫描件">
        <template #actions>
          <button class="btn-ghost !px-3 !py-2 text-xs sm:text-sm" @click="goBack">返回列表</button>
          <button class="btn-ghost !px-3 !py-2 text-xs sm:text-sm" @click="editVisible = true">编辑资料</button>
          <button class="btn-ghost !px-3 !py-2 text-xs sm:text-sm text-red-500" @click="deleteVisible = true">删除档案</button>
        </template>
      </PageHeader>

      <p v-if="noticeMsg" class="text-xs text-green-600 dark:text-green-400 sm:text-sm">{{ noticeMsg }}</p>
      <p v-if="errorMsg" class="text-xs text-red-500 sm:text-sm">{{ errorMsg }}</p>

      <div class="surface rounded-2xl p-3 sm:p-6 space-y-3 sm:space-y-4">
        <div class="flex flex-wrap items-center gap-2">
          <span class="badge" :class="statusBadge[archive.status]">{{ ARCHIVE_STATUS_LABELS[archive.status] }}</span>
          <span class="text-[11px] sm:text-xs text-muted-foreground">合同档案 #{{ archive.id }}</span>
        </div>

        <dl class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-x-6 gap-y-2 sm:gap-y-3">
          <div v-for="item in infoFields" :key="item.label" class="min-w-0">
            <dt class="text-[11px] sm:text-xs text-muted-foreground">{{ item.label }}</dt>
            <dd class="text-sm text-foreground mt-0.5 break-words" :class="item.mono ? 'tabular-nums' : ''">{{ item.value }}</dd>
          </div>
        </dl>

        <div v-if="archive.remark" class="border-t border-border/60 pt-3">
          <div class="text-[11px] sm:text-xs text-muted-foreground">备注</div>
          <p class="text-sm text-foreground mt-0.5 whitespace-pre-wrap break-words">{{ archive.remark }}</p>
        </div>

        <div class="border-t border-border/60 pt-3 flex flex-wrap items-center justify-between gap-2">
          <span class="text-[11px] sm:text-xs text-muted-foreground">来源合同</span>
          <RouterLink
            v-if="archive.source_contract_id"
            :to="`/admin/contract-contracts/${archive.source_contract_id}`"
            class="text-xs sm:text-sm font-medium text-brand-600 dark:text-brand-300 hover:underline"
          >
            查看来源合同 →
          </RouterLink>
          <span v-else class="text-xs sm:text-sm text-muted-foreground">—</span>
        </div>
      </div>

      <div class="surface rounded-2xl p-3 sm:p-6 space-y-3">
        <div class="flex flex-wrap items-start justify-between gap-2">
          <div class="min-w-0">
            <h3 class="text-sm sm:text-base font-bold text-foreground">
              签署文件
              <span class="text-muted-foreground font-normal">（{{ archive.files.length }} / 20）</span>
            </h3>
            <p class="text-[11px] sm:text-xs text-muted-foreground mt-0.5">支持 PDF / JPG / PNG / WebP，单个 ≤20MB，最多 20 个</p>
          </div>
          <div class="shrink-0">
            <input
              ref="uploadInput"
              type="file"
              class="hidden"
              multiple
              accept=".pdf,.png,.jpg,.jpeg,.webp"
              @change="onFilesPicked"
            />
            <button class="btn-brand !px-3 !py-2 text-xs sm:text-sm" :disabled="uploading" @click="pickFiles">
              {{ uploading ? '上传中…' : '上传文件' }}
            </button>
          </div>
        </div>

        <p v-if="fileErrorMsg" class="text-xs text-red-500">{{ fileErrorMsg }}</p>

        <div
          v-if="archive.files.length === 0"
          class="text-sm text-muted-foreground py-6 text-center border border-dashed border-border rounded-xl"
        >
          还没有签署文件，点「上传文件」上传已签合同扫描件
        </div>
        <div v-else class="space-y-2">
          <div
            v-for="file in archive.files"
            :key="file.id"
            class="rounded-xl border border-border p-2.5 sm:p-3 flex flex-col sm:flex-row sm:items-center gap-2"
          >
            <div class="min-w-0 flex-1">
              <div class="text-sm font-medium text-foreground break-all">{{ file.name }}</div>
              <div class="text-[11px] sm:text-xs text-muted-foreground mt-0.5 flex flex-wrap items-center gap-x-2 gap-y-0.5">
                <span class="tabular-nums">{{ formatBytes(file.size) }}</span>
                <span>{{ formatTime(file.created_at) }}</span>
                <span class="badge bg-muted text-muted-foreground">{{ fileKindLabel(file) }}</span>
              </div>
            </div>
            <div class="flex items-center gap-1.5 shrink-0 flex-wrap">
              <button class="btn-ghost !px-2 !py-1 text-xs" @click="openPreview(file)">预览</button>
              <button class="btn-ghost !px-2 !py-1 text-xs" @click="downloadFile(file)">下载</button>
              <button class="text-xs text-red-500 hover:underline px-1" @click="askDeleteFile(file)">删除</button>
            </div>
          </div>
        </div>
      </div>

      <ArchiveFormModal v-model="editVisible" :archive="archive" @saved="onSaved" />

      <ConfirmDialog
        v-model="deleteVisible"
        title="删除合同档案"
        :message="`确认删除合同档案「${archive?.title ?? ''}」？档案下的全部签署文件也会一并删除，且不可恢复。`"
        confirm-text="删除"
        confirm-type="danger"
        @confirm="confirmDeleteArchive"
      />

      <ConfirmDialog
        v-model="fileDeleteVisible"
        title="删除签署文件"
        :message="`确认删除签署文件「${fileDeleteTarget?.name ?? ''}」？删除后不可恢复。`"
        confirm-text="删除"
        confirm-type="danger"
        @confirm="confirmDeleteFile"
      />

      <Modal v-model="previewVisible" title="签署文件预览" wide :closable="true">
        <div class="space-y-2">
          <div v-if="previewFile" class="text-xs text-muted-foreground break-all">{{ previewFile.name }}</div>
          <div v-if="previewLoading" class="py-16 text-center text-sm text-muted-foreground">加载预览中…</div>
          <p v-else-if="previewError" class="py-16 text-center text-sm text-red-500">{{ previewError }}</p>
          <template v-else-if="previewUrl && previewFile">
            <img
              v-if="isImageFile(previewFile)"
              :src="previewUrl"
              :alt="previewFile.name"
              class="max-w-full max-h-[70vh] sm:max-h-[75vh] mx-auto object-contain rounded-lg"
            />
            <iframe
              v-else-if="isPdfFile(previewFile)"
              :src="previewUrl"
              :title="previewFile.name"
              class="w-full h-[65vh] sm:h-[75vh] rounded-lg border border-border bg-white"
            ></iframe>
            <div v-else class="py-16 text-center text-sm text-muted-foreground">该文件类型不支持在线预览，请下载后查看</div>
          </template>
        </div>
        <div class="flex justify-end gap-2 pt-3">
          <button
            class="btn-ghost !px-3 !py-1.5 text-xs sm:text-sm"
            :disabled="!previewFile"
            @click="previewFile && downloadFile(previewFile)"
          >
            下载文件
          </button>
          <button class="btn-ghost !px-3 !py-1.5 text-xs sm:text-sm" @click="previewVisible = false">关闭</button>
        </div>
      </Modal>
    </template>

    <template v-else>
      <div class="surface rounded-2xl p-6 sm:p-8 text-center space-y-3">
        <p class="text-sm text-red-500">{{ errorMsg || '合同档案不存在' }}</p>
        <button class="btn-ghost !px-4 !py-2 text-xs sm:text-sm" @click="goBack">返回列表</button>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import PageHeader from '../components/PageHeader.vue'
import Modal from '../components/Modal.vue'
import ConfirmDialog from '../components/ConfirmDialog.vue'
import ArchiveFormModal from '../components/contract/ArchiveFormModal.vue'
import {
  ARCHIVE_STATUS_LABELS,
  deleteArchive,
  deleteArchiveFile,
  fetchArchiveFile,
  getArchive,
  uploadArchiveFile,
  type ArchiveDetail,
  type ArchiveFile,
  type ArchiveStatus,
} from '../api/contract'

const route = useRoute()
const router = useRouter()

const archive = ref<ArchiveDetail | null>(null)
const loading = ref(true)
const errorMsg = ref('')
const noticeMsg = ref('')
const fileErrorMsg = ref('')
const uploading = ref(false)
const uploadInput = ref<HTMLInputElement | null>(null)

const editVisible = ref(false)
const deleteVisible = ref(false)
const deleting = ref(false)

const fileDeleteVisible = ref(false)
const fileDeleteTarget = ref<ArchiveFile | null>(null)
const fileDeleting = ref(false)

const previewVisible = ref(false)
const previewFile = ref<ArchiveFile | null>(null)
const previewUrl = ref('')
const previewLoading = ref(false)
const previewError = ref('')

const MAX_FILE_COUNT = 20
const MAX_FILE_SIZE = 20 * 1024 * 1024
const ALLOWED_MIME = new Set(['application/pdf', 'image/jpeg', 'image/png', 'image/webp'])
const ALLOWED_EXT = ['.pdf', '.jpg', '.jpeg', '.png', '.webp']

const statusBadge: Record<ArchiveStatus, string> = {
  active: 'bg-brand-500/10 text-brand-700 dark:text-brand-300',
  completed: 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400',
  terminated: 'bg-muted text-muted-foreground',
}

const infoFields = computed<{ label: string; value: string; mono?: boolean }[]>(() => {
  const a = archive.value
  if (!a) return []
  return [
    { label: '合同名称', value: a.title || '—' },
    { label: '合同编号', value: a.number || '—' },
    { label: '合同类型', value: a.category || '—' },
    { label: '相对方', value: a.counterparty || '—' },
    { label: '合同金额', value: formatAmount(a.amount_cents), mono: true },
    { label: '履约状态', value: ARCHIVE_STATUS_LABELS[a.status] || a.status },
    { label: '签订日期', value: shortDate(a.sign_date) },
    { label: '到期日期', value: shortDate(a.expire_date) },
    { label: '附件数', value: String(a.file_count), mono: true },
    { label: '录入时间', value: formatTime(a.created_at) },
    { label: '最近更新', value: formatTime(a.updated_at) },
  ]
})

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

function formatBytes(size: number): string {
  if (size < 1024) return `${size} B`
  if (size < 1024 * 1024) return `${(size / 1024).toFixed(1)} KB`
  return `${(size / 1024 / 1024).toFixed(2)} MB`
}

function formatTime(value: string | null | undefined): string {
  if (!value) return '—'
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return value
  return d.toLocaleString('zh-CN', { hour12: false })
}

function isImageFile(file: ArchiveFile): boolean {
  return (file.mime_type || '').startsWith('image/') || /\.(jpe?g|png|webp)$/i.test(file.name || '')
}

function isPdfFile(file: ArchiveFile): boolean {
  return file.mime_type === 'application/pdf' || /\.pdf$/i.test(file.name || '')
}

function fileKindLabel(file: ArchiveFile): string {
  if (isImageFile(file)) return '图片'
  if (isPdfFile(file)) return 'PDF'
  return '文件'
}

function isAllowedFile(file: File): boolean {
  if (file.type && ALLOWED_MIME.has(file.type)) return true
  const lower = file.name.toLowerCase()
  return ALLOWED_EXT.some((ext) => lower.endsWith(ext))
}

async function extractError(err: any, fallback: string): Promise<string> {
  const data = err?.response?.data
  if (data instanceof Blob) {
    try {
      const parsed = JSON.parse(await data.text())
      if (parsed && typeof parsed.message === 'string' && parsed.message) return parsed.message
    } catch {}
  } else if (data && typeof data === 'object' && typeof data.message === 'string' && data.message) {
    return data.message
  }
  return fallback
}

async function load(silent = false) {
  if (!silent) {
    loading.value = true
    errorMsg.value = ''
  }
  try {
    const res = await getArchive(route.params.id as string)
    if (res.data?.code === 0 && res.data.data) {
      archive.value = res.data.data
    } else if (silent) {
      fileErrorMsg.value = res.data?.message || '刷新档案失败'
    } else {
      archive.value = null
      errorMsg.value = res.data?.message || '加载合同档案失败'
    }
  } catch (err: any) {
    if (silent) {
      fileErrorMsg.value = err.response?.data?.message || '刷新档案失败'
    } else {
      archive.value = null
      errorMsg.value = err.response?.data?.message || '加载合同档案失败'
    }
  } finally {
    if (!silent) loading.value = false
  }
}

function goBack() {
  router.push('/admin/contract-archives')
}

function onSaved(detail: ArchiveDetail) {
  archive.value = detail
  flashNotice('已更新合同档案')
}

function pickFiles() {
  if (uploading.value) return
  uploadInput.value?.click()
}

async function onFilesPicked(e: Event) {
  const input = e.target as HTMLInputElement
  const picked = Array.from(input.files || [])
  input.value = ''
  if (picked.length) await uploadFiles(picked)
}

async function uploadFiles(picked: File[]) {
  const current = archive.value
  if (!current) return
  fileErrorMsg.value = ''
  noticeMsg.value = ''
  const existing = current.files?.length || 0
  const remain = MAX_FILE_COUNT - existing
  if (remain <= 0) {
    fileErrorMsg.value = `每个档案最多 ${MAX_FILE_COUNT} 个附件，已满`
    return
  }
  const issues: string[] = []
  if (picked.length > remain) {
    issues.push(`每个档案最多 ${MAX_FILE_COUNT} 个附件，本次只上传前 ${remain} 个`)
  }
  const candidates = picked.slice(0, remain)
  const valid: File[] = []
  for (const f of candidates) {
    if (f.size > MAX_FILE_SIZE) {
      issues.push(`「${f.name}」超过 20MB，已跳过`)
      continue
    }
    if (!isAllowedFile(f)) {
      issues.push(`「${f.name}」格式不支持，已跳过`)
      continue
    }
    valid.push(f)
  }
  if (valid.length === 0) {
    fileErrorMsg.value = issues.join('；')
    return
  }
  uploading.value = true
  let okCount = 0
  try {
    for (const f of valid) {
      try {
        const res = await uploadArchiveFile(current.id, f)
        if (res.data?.code === 0 && res.data.data) {
          if (!current.files) current.files = []
          current.files.push(res.data.data as ArchiveFile)
          current.file_count = current.files.length
          okCount++
        } else {
          issues.push(res.data?.message || `「${f.name}」上传失败`)
        }
      } catch (err: any) {
        issues.push(err.response?.data?.message || `「${f.name}」上传失败`)
      }
    }
  } finally {
    uploading.value = false
  }
  if (issues.length) fileErrorMsg.value = issues.join('；')
  if (okCount > 0) {
    noticeMsg.value = `已上传 ${okCount} 个签署文件`
    if (noticeTimer) window.clearTimeout(noticeTimer)
    noticeTimer = window.setTimeout(() => {
      noticeMsg.value = ''
    }, 2500)
  }
}

let previewObjectUrl = ''
let previewToken = 0

function revokePreviewUrl() {
  if (previewObjectUrl) {
    URL.revokeObjectURL(previewObjectUrl)
    previewObjectUrl = ''
  }
  previewUrl.value = ''
}

watch(previewVisible, (visible) => {
  if (!visible) {
    previewToken++
    revokePreviewUrl()
    previewFile.value = null
    previewError.value = ''
    previewLoading.value = false
  }
})

async function openPreview(file: ArchiveFile) {
  if (!archive.value) return
  const token = ++previewToken
  previewFile.value = file
  previewError.value = ''
  previewVisible.value = true
  previewLoading.value = true
  revokePreviewUrl()
  try {
    const res = await fetchArchiveFile(archive.value.id, file.id)
    if (token !== previewToken) return
    const blob = res.data as Blob
    const url = URL.createObjectURL(blob)
    if (token !== previewToken) {
      URL.revokeObjectURL(url)
      return
    }
    previewObjectUrl = url
    previewUrl.value = url
  } catch (err: any) {
    if (token === previewToken) previewError.value = await extractError(err, '加载预览失败')
  } finally {
    if (token === previewToken) previewLoading.value = false
  }
}

async function downloadFile(file: ArchiveFile) {
  if (!archive.value) return
  fileErrorMsg.value = ''
  try {
    const res = await fetchArchiveFile(archive.value.id, file.id, true)
    const blob = res.data as Blob
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = file.name || `archive-file-${file.id}`
    document.body.appendChild(a)
    a.click()
    a.remove()
    window.setTimeout(() => URL.revokeObjectURL(url), 1000)
  } catch (err: any) {
    fileErrorMsg.value = await extractError(err, '下载失败')
  }
}

function askDeleteFile(file: ArchiveFile) {
  fileDeleteTarget.value = file
  fileDeleteVisible.value = true
}

async function confirmDeleteFile() {
  const target = fileDeleteTarget.value
  if (!target || !archive.value) return
  fileDeleting.value = true
  try {
    const res = await deleteArchiveFile(archive.value.id, target.id)
    if (res.data?.code === 0) {
      if (previewFile.value?.id === target.id) previewVisible.value = false
      flashNotice('已删除签署文件')
      await load(true)
    } else {
      fileErrorMsg.value = res.data?.message || '删除文件失败'
    }
  } catch (err: any) {
    fileErrorMsg.value = err.response?.data?.message || '删除文件失败'
  } finally {
    fileDeleting.value = false
    fileDeleteTarget.value = null
  }
}

async function confirmDeleteArchive() {
  if (!archive.value) return
  deleting.value = true
  try {
    const res = await deleteArchive(archive.value.id)
    if (res.data?.code === 0) {
      await router.push('/admin/contract-archives')
    } else {
      errorMsg.value = res.data?.message || '删除档案失败'
    }
  } catch (err: any) {
    errorMsg.value = err.response?.data?.message || '删除档案失败'
  } finally {
    deleting.value = false
  }
}

watch(
  () => route.params.id,
  () => {
    if (route.name === 'ContractArchiveDetail') load()
  },
)

onMounted(() => load())

onBeforeUnmount(() => {
  if (noticeTimer) window.clearTimeout(noticeTimer)
  previewToken++
  revokePreviewUrl()
})
</script>
