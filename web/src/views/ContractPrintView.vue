<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { exportContractDocx, getContract, type ContractDetail } from '../api/contract'
import { docxFileName, blobErrorMessage, saveBlob } from '../utils/download'

// 独立打印页：A4 版式只呈现合同正文（服务端渲染快照 rendered），打印或
// "另存为 PDF" 由浏览器打印完成（@media print 隐藏界面元素）。
const route = useRoute()

const contract = ref<ContractDetail | null>(null)
const errorMsg = ref('')
const loading = ref(true)

onMounted(async () => {
  try {
    const res = await getContract(route.params.id as string)
    if (res.data?.code === 0) {
      contract.value = res.data.data
    } else {
      errorMsg.value = res.data?.message || '合同不存在'
    }
  } catch (err: any) {
    errorMsg.value = err.response?.data?.message || '合同不存在'
  } finally {
    loading.value = false
  }
})

// 部分内置浏览器（飞牛 App WebView、iOS WKWebView、Android WebView）根本没实现
// window.print，点了「打印 / 导出 PDF」会静默什么都不做——2026-10-30 粉丝反馈
// 「合同管家没法打印」就是这一类。这里先探测，不支持时给出可操作的提示，
// 别让用户以为按钮坏了。
const canPrint = typeof window.print === 'function'
const notice = ref('')

function print() {
  if (!canPrint) {
    notice.value =
      '当前浏览器不支持直接调起打印：可用浏览器自带菜单里的「打印 / 分享 → 打印」生成 PDF，或复制本页链接到电脑浏览器打开后再打印。'
    return
  }
  try {
    window.print()
  } catch {
    notice.value = '调起打印失败，请改用浏览器菜单里的「打印」，或复制本页链接到电脑浏览器打开。'
  }
}

// 返回应用：打印页通常从新标签打开，能关就关。
function goBack() {
  if (window.history.length > 1) {
    window.history.back()
  } else {
    window.close()
  }
}

// 导出 Word：与这一页看到的正文、版式一致（服务端按打印页 CSS 写成 docx）。
const exporting = ref(false)

async function exportWord() {
  if (!contract.value || exporting.value) {
    return
  }
  exporting.value = true
  notice.value = ''
  try {
    const res = await exportContractDocx(contract.value.id)
    saveBlob(res.data as Blob, docxFileName(contract.value.title))
  } catch (err: any) {
    notice.value = await blobErrorMessage(err, '导出 Word 失败，请稍后重试')
  } finally {
    exporting.value = false
  }
}
</script>

<template>
  <div class="print-page min-h-screen bg-muted/40 dark:bg-black/40">
    <div class="print-toolbar no-print sticky top-0 z-10 bg-surface/95 dark:bg-surface/80 backdrop-blur border-b border-border px-4 py-2.5 flex items-center gap-3">
      <button class="btn-ghost !px-3 !py-1.5 text-sm" @click="goBack">返回</button>
      <span class="text-sm text-muted-foreground truncate flex-1 text-center">{{ contract?.title }}</span>
      <button class="btn-ghost !px-3 !py-1.5 text-sm whitespace-nowrap" :disabled="exporting || !contract" @click="exportWord">
        {{ exporting ? '导出中…' : '导出 Word' }}
      </button>
      <button class="btn-brand !px-4 !py-1.5 text-sm whitespace-nowrap" @click="print">打印 / 导出 PDF</button>
    </div>

    <div
      v-if="!canPrint || notice"
      class="no-print bg-amber-500/10 border-b border-amber-500/30 px-4 py-2 text-xs leading-relaxed text-amber-700 dark:text-amber-300"
    >
      {{
        notice ||
        '当前内置浏览器不支持直接调起打印：可用浏览器自带菜单里的「打印 / 分享 → 打印」生成 PDF，或复制本页链接到电脑浏览器打开后再打印。'
      }}
    </div>

    <div v-if="loading" class="py-20 text-center text-sm text-muted-foreground">加载中…</div>
    <div v-else-if="errorMsg" class="py-20 text-center text-sm text-red-500">{{ errorMsg }}</div>

    <div v-else-if="contract" class="paper mx-auto my-6">
      <div class="contract-body" v-html="contract.rendered"></div>
    </div>
  </div>
</template>

<style scoped>
.paper {
  width: 210mm;
  max-width: calc(100vw - 32px);
  padding: 20mm 18mm;
  background: #ffffff;
  color: #1a1a1a;
  box-shadow: 0 4px 24px rgba(0, 0, 0, 0.12);
  border-radius: 4px;
  box-sizing: border-box;
}

/* 手机上收缩纸面留白，且不强制 A4 高度（避免大片空白） */
@media (max-width: 640px) {
  .paper {
    padding: 20px 16px;
  }
}

@media (min-width: 768px) {
  .paper {
    min-height: 297mm;
  }
}

.contract-body {
  font-size: 12pt;
  line-height: 1.9;
  color: #1a1a1a;
  word-break: break-word;
}
.contract-body :deep(h1) {
  font-size: 18pt;
  font-weight: 700;
  text-align: center;
  margin: 0 0 1em;
}
.contract-body :deep(h2) {
  font-size: 15pt;
  font-weight: 700;
  margin: 1em 0 0.5em;
}
.contract-body :deep(h3) {
  font-size: 13pt;
  font-weight: 700;
  margin: 1em 0 0.4em;
}
.contract-body :deep(p) {
  margin: 0.5em 0;
  text-align: justify;
}
.contract-body :deep(table) {
  width: 100%;
  border-collapse: collapse;
  margin: 1em 0;
}
.contract-body :deep(td),
.contract-body :deep(th) {
  border: 1px solid #999;
  padding: 6px 10px;
}
/* 表格字段（产品清单一类）：表头底色/边框色由渲染写在行内 style 上，
   这里保证表头跨页重复、单元格不跨页断开，长文表格也能读。 */
.contract-body :deep(table.ct-table) {
  font-size: 10.5pt;
  page-break-inside: auto;
  table-layout: fixed;
}
.contract-body :deep(table.ct-table thead) {
  display: table-header-group;
}
.contract-body :deep(table.ct-table tr) {
  page-break-inside: avoid;
}
.contract-body :deep(table.ct-table th) {
  font-weight: 700;
}
.contract-body :deep(table.ct-table tfoot td) {
  font-weight: 700;
}
.contract-body :deep(a) {
  color: inherit;
}
/* 值与空位 */
.contract-body :deep(.ct-value) {
  color: #1a1a1a;
}
.contract-body :deep(.ct-blank) {
  display: inline-block;
  min-width: 8em;
  border-bottom: 1px solid #333;
  height: 1em;
  /* 比基线再低一截，横线落到行的底部，横线上方留出手写空间 */
  vertical-align: -0.3em;
}

@page {
  size: A4;
  margin: 0;
}

@media print {
  .no-print {
    display: none !important;
  }
  .print-page {
    background: #fff !important;
  }
  .paper {
    box-shadow: none;
    border-radius: 0;
    margin: 0;
    max-width: none;
    width: auto;
  }
  body {
    background: #fff !important;
  }
}
</style>
