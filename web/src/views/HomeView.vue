<template>
  <div class="page-container animate-fade-in">
    <!-- Hero：手机端紧凑，桌面端再放大 -->
    <div class="relative overflow-hidden rounded-xl sm:rounded-2xl bg-brand-gradient px-4 py-4 sm:px-7 sm:py-6 shadow-glow">
      <div class="absolute -top-16 -right-16 w-56 h-56 rounded-full bg-white/10 blur-2xl"></div>
      <div class="absolute -bottom-20 -left-10 w-48 h-48 rounded-full bg-black/10 blur-2xl"></div>
      <div class="relative">
        <p class="text-white/80 text-[11px] sm:text-sm font-medium">{{ greeting }}，欢迎回来 👋</p>
        <h1 class="text-lg sm:text-2xl font-extrabold text-white mt-1">{{ authStore.user?.username || '用户' }}</h1>
        <p class="text-white/80 text-[12px] sm:text-base mt-1.5 sm:mt-2 max-w-xl leading-relaxed">{{ authStore.siteTitle }} —— 把常用合同沉淀为模板，填表即得，一键打印、导出 PDF 或 Word；已签合同录入合同档案，扫描件上传、履约与到期一目了然。</p>
        <div class="flex flex-wrap gap-2 sm:gap-3 mt-3 sm:mt-5">
          <RouterLink to="/admin/contract-templates" class="inline-flex items-center gap-1.5 px-3 py-1.5 sm:px-4 sm:py-2.5 rounded-lg sm:rounded-xl bg-white text-brand-700 text-[13px] sm:text-sm font-semibold hover:bg-white/90 active:scale-[0.98] transition-all">
            管理模板
          </RouterLink>
          <RouterLink to="/admin/contract-contracts/new" class="inline-flex items-center gap-1.5 px-3 py-1.5 sm:px-4 sm:py-2.5 rounded-lg sm:rounded-xl bg-white/15 text-white text-[13px] sm:text-sm font-semibold backdrop-blur hover:bg-white/25 active:scale-[0.98] transition-all">
            生成合同
          </RouterLink>
        </div>
      </div>
    </div>

    <!-- 功能卡：手机端一行信息压紧，桌面端恢复正常留白 -->
    <div class="grid grid-cols-2 xl:grid-cols-4 gap-2 sm:gap-4">
      <div v-for="t in features" :key="t.name" class="surface rounded-xl sm:rounded-2xl p-2.5 sm:p-5 hover:-translate-y-0.5 transition-transform cursor-pointer" @click="t.to && router.push(t.to)">
        <div class="w-8 h-8 sm:w-10 sm:h-10 rounded-lg sm:rounded-xl flex items-center justify-center mb-2 sm:mb-3" :class="t.bg">
          <span v-html="t.icon" class="w-4 h-4 sm:w-5 sm:h-5 block" :class="t.fg"></span>
        </div>
        <div class="text-[13px] sm:text-base font-bold text-foreground">{{ t.name }}</div>
        <div class="text-[11px] sm:text-sm text-muted-foreground mt-0.5 sm:mt-1 leading-snug line-clamp-2">{{ t.desc }}</div>
      </div>
    </div>

    <!-- 使用流程：手机端两列紧凑，桌面端四列 -->
    <div class="surface rounded-xl sm:rounded-2xl p-3 sm:p-6">
      <h3 class="text-[13px] sm:text-base font-bold text-foreground mb-2 sm:mb-4">使用流程</h3>
      <div class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-x-6 gap-y-1.5 sm:gap-y-3">
        <div v-for="(step, i) in steps" :key="step" class="flex items-center gap-2 text-[11px] sm:text-sm text-foreground/80">
          <span class="w-5 h-5 sm:w-6 sm:h-6 rounded-full bg-brand-gradient text-white text-[10px] sm:text-xs font-bold flex items-center justify-center shrink-0">{{ i + 1 }}</span>
          {{ step }}
        </div>
      </div>
    </div>
  </div>
</template>
<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const authStore = useAuthStore()
const router = useRouter()

const greeting = computed(() => {
  const h = new Date().getHours()
  if (h < 6) return '凌晨好'
  if (h < 12) return '早上好'
  if (h < 14) return '中午好'
  if (h < 18) return '下午好'
  return '晚上好'
})

const features = [
  {
    name: '合同模板',
    desc: '富文本正文 + 字段占位符，保存为模板反复使用',
    to: '/admin/contract-templates',
    bg: 'bg-brand-50 dark:bg-brand-500/15',
    fg: 'text-brand-600 dark:text-brand-300',
    icon: '<svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"/></svg>',
  },
  {
    name: '自定义字段',
    desc: '文本、数字、日期、下拉，必填与布局随心配',
    to: '/admin/contract-templates',
    bg: 'bg-emerald-50 dark:bg-emerald-500/15',
    fg: 'text-emerald-600 dark:text-emerald-300',
    icon: '<svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z"/></svg>',
  },
  {
    name: '生成合同',
    desc: '按模板填表即得，留空字段自动变成手写空位',
    to: '/admin/contract-contracts',
    bg: 'bg-amber-50 dark:bg-amber-500/15',
    fg: 'text-amber-600 dark:text-amber-300',
    icon: '<svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2"/></svg>',
  },
  {
    name: '合同档案',
    desc: '已签合同录入、扫描件上传，履约与到期状态跟踪',
    to: '/admin/contract-archives',
    bg: 'bg-seal/10',
    fg: 'text-seal',
    icon: '<svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20 13V7a2 2 0 00-2-2H6a2 2 0 00-2 2v6m16 0v4a2 2 0 01-2 2H6a2 2 0 01-2-2v-4m16 0h-2.586a1 1 0 00-.707.293l-2.414 2.414a1 1 0 01-.707.293h-3.172a1 1 0 01-.707-.293L6.586 15.414A1 1 0 005.586 13H4"/></svg>',
  },
]

const steps = [
  '设计正文并插入字段占位符',
  '保存为合同模板',
  '从模板生成合同并填写',
  '打印或导出 PDF / Word，已签合同录入合同档案归档',
]
</script>
