<template>
  <div class="min-h-screen flex">
    <!-- Ambient theme-aware background -->
    <div class="app-bg" aria-hidden="true">
      <div class="glow glow-1"></div>
      <div class="glow glow-2"></div>
      <div class="glow glow-3"></div>
      <div class="app-grid"></div>
    </div>

    <!-- Sidebar -->
    <aside
      :class="[
        'fixed inset-y-0 left-0 z-40 w-72 transform transition-transform duration-300 ease-out lg:translate-x-0',
        sidebarOpen ? 'translate-x-0' : '-translate-x-full'
      ]"
    >
      <div class="h-full m-3 mr-0 lg:mr-3 rounded-2xl surface flex flex-col overflow-hidden">
        <!-- Brand -->
        <div class="flex items-center gap-3 h-20 px-6 border-b border-border">
          <div class="w-11 h-11 rounded-xl bg-brand-gradient flex items-center justify-center shadow-glow shrink-0">
            <span class="text-white font-display font-extrabold text-lg">{{ siteInitial }}</span>
          </div>
          <div class="min-w-0">
            <h1 class="text-base font-display font-bold text-foreground truncate">{{ authStore.siteTitle }}</h1>
            <p class="mt-0.5 flex items-center gap-1.5 text-xs text-muted-foreground">
              管理控制台
              <span v-if="versionLabel" class="inline-flex items-center rounded-full border border-border/60 bg-muted px-1.5 py-px text-[10px] font-medium leading-4">{{ versionLabel }}</span>
            </p>
          </div>
        </div>

        <!-- Nav -->
        <nav class="flex-1 overflow-y-auto px-4 py-5 space-y-1">
          <RouterLink
            v-for="item in mainNav"
            :key="item.to"
            :to="item.to"
            class="nav-link group"
            :class="isActive(item.to) ? 'nav-link-active' : 'nav-link-idle'"
            @click="sidebarOpen = false"
          >
            <span
              class="nav-icon"
:class="isActive(item.to) ? 'bg-white/20 text-white' : 'bg-muted text-muted-foreground group-hover:text-brand-600 dark:group-hover:text-brand-300'"
              >
                <span v-html="item.icon" class="w-5 h-5 block"></span>
              </span>
              {{ item.label }}
            </RouterLink>

            <div class="px-3 pt-6 pb-2">
              <span class="text-[11px] font-bold text-muted-foreground uppercase tracking-widest">合同管理</span>
            </div>
            <RouterLink
              v-for="item in businessNav"
              :key="item.to"
              :to="item.to"
              class="nav-link group"
              :class="isActive(item.to) ? 'nav-link-active' : 'nav-link-idle'"
              @click="sidebarOpen = false"
            >
              <span
                class="nav-icon"
                :class="isActive(item.to) ? 'bg-white/20 text-white' : 'bg-muted text-muted-foreground group-hover:text-brand-600 dark:group-hover:text-brand-300'"
              >
                <span v-html="item.icon" class="w-5 h-5 block"></span>
              </span>
              {{ item.label }}
            </RouterLink>

            <template v-if="authStore.isAdmin">
              <div class="px-3 pt-6 pb-2">
                <span class="text-[11px] font-bold text-muted-foreground uppercase tracking-widest">系统管理</span>
              </div>
              <RouterLink
                v-for="item in adminNav"
                :key="item.to"
                :to="item.to"
                class="nav-link group"
                :class="isActive(item.to) ? 'nav-link-active' : 'nav-link-idle'"
                @click="sidebarOpen = false"
              >
                <span
                  class="nav-icon"
                  :class="isActive(item.to) ? 'bg-white/20 text-white' : 'bg-muted text-muted-foreground group-hover:text-brand-600 dark:group-hover:text-brand-300'"
              >
                <span v-html="item.icon" class="w-5 h-5 block"></span>
              </span>
              {{ item.label }}
            </RouterLink>
          </template>
        </nav>

      </div>
    </aside>

    <!-- Mobile overlay -->
    <transition enter-active-class="transition-opacity duration-200" enter-from-class="opacity-0" leave-active-class="transition-opacity duration-200" leave-to-class="opacity-0">
      <div v-if="sidebarOpen" class="fixed inset-0 z-30 bg-foreground/40 backdrop-blur-sm lg:hidden" @click="sidebarOpen = false"></div>
    </transition>

    <!-- Main column -->
    <!-- min-w-0：flex 项默认 min-width:auto 会被表格等宽内容撑开整页（移动端
         溢出裁切的根因），显式压回 0，让内部 overflow-x/overflow-auto 自己滚 -->
    <div class="flex-1 flex flex-col min-h-screen min-w-0 lg:pl-72">
      <header class="sticky top-0 z-20 px-4 lg:px-8 pt-3">
        <div class="h-16 flex items-center justify-between px-4 lg:px-6 rounded-2xl surface">
          <div class="flex items-center gap-3 min-w-0">
            <button class="lg:hidden p-2 -ml-1 rounded-lg text-foreground hover:bg-muted" @click="sidebarOpen = !sidebarOpen">
              <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6h16M4 12h16M4 18h16" /></svg>
            </button>
            <div class="min-w-0 flex-1">
              <!-- breadcrumb -->
              <div class="hidden sm:flex items-center gap-2 text-sm">
                <RouterLink to="/admin" class="text-muted-foreground hover:text-foreground transition-colors truncate">{{ authStore.siteTitle }}</RouterLink>
                <svg class="w-4 h-4 text-muted-foreground shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7"/></svg>
                <span class="text-foreground font-semibold truncate">{{ currentTitle }}</span>
              </div>
            </div>
          </div>
          <div class="flex items-center gap-2 sm:gap-3">
            <UiThemeToggle />

            <!-- user dropdown -->
            <div class="relative" ref="menuRef">
              <button
                @click="menuOpen = !menuOpen"
                class="flex items-center gap-2.5 pl-1 pr-2 py-1 rounded-xl hover:bg-muted transition-colors"
              >
                <div class="w-9 h-9 rounded-full bg-brand-gradient flex items-center justify-center text-white font-bold text-sm">{{ userInitial }}</div>
                <span class="hidden sm:block text-sm font-medium text-foreground">{{ authStore.user?.username }}</span>
                <svg class="hidden sm:block w-4 h-4 text-muted-foreground transition-transform" :class="menuOpen ? 'rotate-180' : ''" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"/></svg>
              </button>
              <transition enter-active-class="transition duration-150 ease-out" enter-from-class="opacity-0 scale-95 -translate-y-1" leave-active-class="transition duration-100" leave-to-class="opacity-0 scale-95 -translate-y-1">
                <div v-if="menuOpen" class="absolute right-0 mt-2 w-56 rounded-2xl surface shadow-card p-2 origin-top-right">
                  <div class="px-3 py-2.5 mb-1 border-b border-border">
                    <div class="text-sm font-semibold text-foreground truncate">{{ authStore.user?.username }}</div>
                    <div class="text-xs text-muted-foreground">{{ authStore.isAdmin ? '管理员' : '普通用户' }}</div>
                  </div>
                  <RouterLink to="/admin/profile" @click="menuOpen = false" class="menu-item">
                    <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z"/></svg>
                    个人资料
                  </RouterLink>
                  <button @click="handleLogout" class="menu-item w-full text-destructive hover:bg-destructive/10">
                    <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1"/></svg>
                    退出登录
                  </button>
                </div>
              </transition>
            </div>
          </div>
        </div>
      </header>

      <main class="flex-1 p-3 sm:p-6 xl:p-8 overflow-auto min-w-0">
        <!-- 新版本提示条（管理员，每个最新版本一次） -->
        <div v-if="supportStore.updateBannerVisible" class="mb-2 sm:mb-3 flex items-center gap-2 rounded-lg sm:rounded-xl border border-brand-500/30 bg-brand-500/10 px-2.5 py-1.5 sm:px-3 sm:py-2">
          <span class="min-w-0 flex-1 truncate text-[11px] sm:text-[13px] text-foreground">
            🎉 发现新版本 <strong>{{ supportStore.updateInfo?.latest }}</strong>
            <a :href="supportStore.updateInfo?.download_url" target="_blank" rel="noopener" class="ml-1.5 font-semibold text-brand-600 dark:text-brand-300 hover:underline">前往下载</a>
          </span>
          <button class="shrink-0 text-muted-foreground hover:text-foreground text-base leading-none px-0.5" title="关闭" @click="supportStore.dismissUpdateBanner()">×</button>
        </div>

        <!-- 赞赏横幅只在首页显示（超级管理员，每个版本一次）：文案压成一行，手机端也不换行；已支持当前版本或关闭后隐藏，升级后重新出现 -->
        <div v-if="isHome && authStore.isSuperAdmin && supportStore.bannerVisible" class="mb-2 sm:mb-3 flex items-center gap-2 rounded-lg sm:rounded-xl border border-amber-400/40 bg-amber-400/10 px-2.5 py-1.5 sm:px-3 sm:py-2">
          <span class="min-w-0 flex-1 text-[11px] sm:text-[13px] text-foreground">
            ❤ <button class="font-semibold text-brand-600 dark:text-brand-300 hover:underline" @click="supportStore.open()">支持作者</button>（不支持也不影响使用）。
          </span>
          <button class="shrink-0 text-muted-foreground hover:text-foreground text-lg leading-none px-1" title="关闭" @click="supportStore.dismissBanner()">×</button>
        </div>

        <RouterView v-slot="{ Component }">
          <transition mode="out-in" enter-active-class="transition-[opacity,transform] duration-150 ease-out" enter-from-class="opacity-0 translate-y-1.5" leave-active-class="transition-opacity duration-75" leave-to-class="opacity-0">
            <component :is="Component" />
          </transition>
        </RouterView>
      </main>
    </div>

    <!-- 未支持时始终保留手动入口：首页横幅显示以外（其他页面、关闭或打开弹窗后）显示固定支持按钮，不占文档流高度 -->
    <button
      v-if="authStore.isSuperAdmin && !supportStore.donateSupported && !(isHome && supportStore.bannerVisible)"
      type="button"
      class="fixed right-4 bottom-20 lg:bottom-6 z-40 inline-flex items-center gap-1.5 rounded-full border border-amber-400/40 bg-surface/95 px-3 py-1.5 text-xs font-semibold text-foreground shadow-lg backdrop-blur transition hover:bg-surface"
      title="支持作者"
      aria-label="支持作者"
      @click="supportStore.open()"
    >
      <span aria-hidden="true">❤</span>支持作者
    </button>

    <!-- 赞赏支持弹窗（安全问题引导优先，让位不渲染） -->
    <SupportModal v-if="!showSecurityModal && authStore.isSuperAdmin" />

    <!-- Security question prompt -->
    <Modal v-model="showSecurityModal" title="设置安全问题" :closable="false">
      <div class="flex flex-col items-center text-center gap-4 py-2">
        <div class="w-14 h-14 rounded-2xl bg-amber-400/15 text-amber-400 flex items-center justify-center">
          <svg class="w-7 h-7" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-2.5L13.732 4c-.77-.833-1.964-.833-2.732 0L4.082 16.5c-.77.833.192 2.5 1.732 2.5z"/></svg>
        </div>
        <p class="text-sm text-muted-foreground leading-relaxed">
          你尚未设置安全问题。设置后可在忘记密码时通过安全问题找回账号。
        </p>
        <div class="flex items-center gap-3 w-full pt-2">
          <button @click="dismissSecurityPrompt" class="flex-1 px-4 py-2.5 rounded-xl text-sm font-semibold text-muted-foreground hover:bg-muted transition-colors">
            稍后再说
          </button>
          <button @click="goToSecurityQuestions" class="flex-1 px-4 py-2.5 rounded-xl text-sm font-semibold bg-brand-500 text-white hover:bg-brand-600 transition-colors">
            去设置
          </button>
        </div>
      </div>
    </Modal>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onBeforeUnmount } from 'vue'
import { useRouter, useRoute, RouterLink, RouterView } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { useThemeStore } from '../stores/theme'
import { getVersion } from '../api/config'
import { useSupportStore } from '../stores/support'
import UiThemeToggle from '../components/ui/ThemeToggle.vue'
import Modal from '../components/Modal.vue'
import SupportModal from '../components/SupportModal.vue'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const themeStore = useThemeStore()
const supportStore = useSupportStore()
const isHome = computed(() => route.path === '/admin')
const sidebarOpen = ref(false)
const menuOpen = ref(false)
const menuRef = ref<HTMLElement | null>(null)
const versionLabel = ref('')

onMounted(async () => {
  try {
    const res = await getVersion()
    if (res.data?.code === 0) {
      const d = res.data.data
      versionLabel.value = d.version
    }
  } catch {}
  // 赞赏提示与新版本检查：仅管理员可见（store 内部只对管理员生效）
  await authStore.init()
  supportStore.init(authStore.isSuperAdmin)

  fnosSessionTimer = window.setInterval(checkFnOSSession, FNOS_SESSION_POLL_MS)
})

onBeforeUnmount(() => {
  if (fnosSessionTimer) window.clearInterval(fnosSessionTimer)
})

const mainNav = [
  { to: '/admin', label: '首页', icon: '<svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-6 0a1 1 0 001-1v-4a1 1 0 011-1h2a1 1 0 011 1v4a1 1 0 001 1m-6 0h6"/></svg>' },
  { to: '/admin/profile', label: '个人资料', icon: '<svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z"/></svg>' },
  { to: '/admin/settings', label: '偏好设置', icon: '<svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10.5 6h9.75M10.5 6a1.5 1.5 0 11-3 0m3 0a1.5 1.5 0 10-3 0M3.75 6H7.5m3 12h9.75m-9.75 0a1.5 1.5 0 01-3 0m3 0a1.5 1.5 0 00-3 0m-3.75 0H7.5m9-6h3.75m-3.75 0a1.5 1.5 0 01-3 0m3 0a1.5 1.5 0 00-3 0m-9.75 0h9.75"/></svg>' },
]

const businessNav = [
  { to: '/admin/contract-templates', label: '合同模板', icon: '<svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"/></svg>' },
  { to: '/admin/contract-products', label: '产品库', icon: '<svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20 7l-8-4-8 4m16 0l-8 4m8-4v10l-8 4m0-10L4 7m8 4v10M4 7v10l8 4"/></svg>' },
  { to: '/admin/contract-customers', label: '客户档案', icon: '<svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 20h5v-2a4 4 0 00-3-3.87M9 20H4v-2a4 4 0 013-3.87m6-3.13a4 4 0 100-8 4 4 0 000 8zm6-4a2.5 2.5 0 110-5"/></svg>' },
  { to: '/admin/contract-contracts', label: '我的合同', icon: '<svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z"/></svg>' },
  { to: '/admin/contract-archives', label: '合同档案', icon: '<svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20 13V7a2 2 0 00-2-2H6a2 2 0 00-2 2v6m16 0v4a2 2 0 01-2 2H6a2 2 0 01-2-2v-4m16 0h-2.586a1 1 0 00-.707.293l-2.414 2.414a1 1 0 01-.707.293h-3.172a1 1 0 01-.707-.293L6.586 15.414A1 1 0 005.586 13H4"/></svg>' },
]

const adminNav = [
  { to: '/admin/users', label: '用户管理', icon: '<svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4.354a4 4 0 110 5.292M15 21H3v-1a6 6 0 0112 0v1zm0 0h6v-1a6 6 0 00-9-5.197M13 7a4 4 0 11-8 0 4 4 0 018 0z"/></svg>' },
  { to: '/admin/configs', label: '系统配置', icon: '<svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.066 2.573c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.573 1.066c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.066-2.573c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z"/><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"/></svg>' },
  { to: '/admin/backups', label: '备份管理', icon: '<svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 8h14M5 8a2 2 0 110-4h14a2 2 0 110 4M5 8v10a2 2 0 002 2h10a2 2 0 002-2V8m-9 4h4"/></svg>' },
  { to: '/admin/audit', label: '操作日志', icon: '<svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2m-3 7h3m-3 4h3m-6-4h.01M9 16h.01"/></svg>' },
]

const titleMap: Record<string, string> = {
  '/admin': '首页',
  '/admin/profile': '个人资料',
  '/admin/settings': '偏好设置',
  '/admin/contract-templates': '合同模板',
  '/admin/contract-products': '产品库',
  '/admin/contract-customers': '客户档案',
  '/admin/contract-contracts': '我的合同',
  '/admin/contract-archives': '合同档案',
  '/admin/users': '用户管理',
  '/admin/configs': '系统配置',
  '/admin/backups': '备份管理',
  '/admin/audit': '操作日志',
}

const currentTitle = computed(() => {
  if (titleMap[route.path]) return titleMap[route.path]
  const matched = Object.keys(titleMap)
    .filter((key) => key !== '/admin' && route.path.startsWith(key + '/'))
    .sort((a, b) => b.length - a.length)[0]
  return matched ? titleMap[matched] : authStore.siteTitle
})
const siteInitial = computed(() => (authStore.siteTitle || 'S').charAt(0).toUpperCase())
const userInitial = computed(() => (authStore.user?.username || 'U').charAt(0).toUpperCase())

function isActive(to: string) {
  return to === '/admin' ? route.path === '/admin' : route.path.startsWith(to)
}

async function handleLogout() {
  menuOpen.value = false
  // 必须先让服务端落「已主动登出」标记再清本地：网关域上服务端每个请求都能
  // 从网关注入的 NAS 身份认出应用账号，只清前端的话下一个请求就把登录态认
  // 回来了（用户看到的是「退不出去」）。
  await authStore.endSession()
  router.push('/login')
}

// NAS 侧退出登录后把应用一并登出（见 stores/auth.ts 的 dropIfFnOSSessionGone）。
// 服务端拒绝一切请求是兜底，但用户停在已登录界面上会一直看着报错，所以主动
// 定期核一次；只在会话确实归属 NAS 时才会真正发请求。
const FNOS_SESSION_POLL_MS = 45000
let fnosSessionTimer: number | undefined

async function checkFnOSSession() {
  if (await authStore.dropIfFnOSSessionGone()) {
    router.push('/login')
  }
}

const showSecurityModal = ref(false)

watch(
  () => authStore.isAuthenticated && !authStore.hasSecurityQuestions && !authStore.securityPromptDismissed,
  (shouldShow) => {
    if (shouldShow) {
      showSecurityModal.value = true
    }
  },
  { immediate: true }
)

function goToSecurityQuestions() {
  showSecurityModal.value = false
  authStore.dismissSecurityPrompt()
  router.push('/admin/profile')
}

function dismissSecurityPrompt() {
  showSecurityModal.value = false
  authStore.dismissSecurityPrompt()
}

function onClickOutside(e: MouseEvent) {
  if (menuRef.value && !menuRef.value.contains(e.target as Node)) menuOpen.value = false
}
onMounted(() => document.addEventListener('click', onClickOutside))
onBeforeUnmount(() => document.removeEventListener('click', onClickOutside))
</script>

<style scoped>
.nav-link {
  @apply flex items-center gap-3 px-3 py-2.5 rounded-xl text-sm font-semibold transition-[background-color,color] duration-200;
}
.nav-link-active {
  @apply bg-brand-gradient text-white shadow-glow;
}
.nav-link-idle {
  @apply text-foreground hover:bg-muted;
}
.nav-icon {
  @apply w-9 h-9 rounded-lg flex items-center justify-center transition-colors shrink-0;
}
.menu-item {
  @apply flex items-center gap-2.5 px-3 py-2.5 rounded-xl text-sm font-medium text-foreground hover:bg-muted transition-colors;
}

/* Ambient background */
.app-bg {
  position: fixed;
  inset: 0;
  z-index: -10;
  overflow: hidden;
  pointer-events: none;
}
.glow {
  position: absolute;
  border-radius: 9999px;
  filter: blur(110px);
}
.glow-1 {
  width: 40rem;
  height: 40rem;
  top: -14rem;
  left: -10rem;
  background: rgba(99, 102, 241, 0.18);
}
.glow-2 {
  width: 36rem;
  height: 36rem;
  top: -8rem;
  right: -12rem;
  background: rgba(168, 85, 247, 0.14);
}
.glow-3 {
  width: 34rem;
  height: 34rem;
  bottom: -16rem;
  left: 30%;
  background: rgba(34, 211, 238, 0.1);
}
.app-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(99, 102, 241, 0.04) 1px, transparent 1px),
    linear-gradient(90deg, rgba(99, 102, 241, 0.04) 1px, transparent 1px);
  background-size: 60px 60px;
  -webkit-mask: radial-gradient(circle at 50% 0%, #000 0%, transparent 70%);
  mask: radial-gradient(circle at 50% 0%, #000 0%, transparent 70%);
}
.dark .glow-1 { background: rgba(99, 102, 241, 0.3); }
.dark .glow-2 { background: rgba(168, 85, 247, 0.24); }
.dark .glow-3 { background: rgba(34, 211, 238, 0.16); }
</style>
