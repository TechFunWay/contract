<template>
  <AuthShell :title="pageTitle" :subtitle="pageSubtitle">
    <!-- register disabled -->
    <div v-if="disabled" class="flex flex-col items-center text-center gap-2 sm:gap-3 rounded-xl sm:rounded-2xl border border-white/10 bg-white/[0.03] px-4 py-6 sm:px-6 sm:py-10">
      <span class="w-9 h-9 sm:w-12 sm:h-12 rounded-full bg-amber-400/15 text-amber-300 flex items-center justify-center">
        <svg class="w-4 h-4 sm:w-6 sm:h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z"/></svg>
      </span>
      <p class="text-xs sm:text-sm text-white/70">注册功能已关闭，请联系管理员</p>
    </div>

    <form v-else @submit.prevent="handleRegister" class="space-y-3 sm:space-y-5">
      <div v-if="isFnOSBinding && !authStore.setupRequired" class="rounded-xl sm:rounded-2xl border border-brand-400/30 bg-brand-400/10 px-3 py-2.5 sm:px-5 sm:py-4 text-xs sm:text-sm leading-relaxed text-white/85">
        当前飞牛 NAS 用户 <span class="font-semibold text-brand-200">{{ fnosUsername || '已登录用户' }}</span> 尚未绑定应用账号。
        <template v-if="fnosMode === 'bind'">请输入当前使用的应用账号密码；绑定后会继续使用该账号中的数据与设置。</template>
        <template v-else>创建后将成为一个数据独立的新账号；如果已有应用数据，请改为绑定已有账号。</template>
      </div>
      <div v-if="authStore.setupRequired" class="flex flex-col gap-1.5">
        <button type="button" @click="showFirstUseTip = !showFirstUseTip"
          class="inline-flex items-center gap-1 self-start text-[11px] sm:text-xs font-medium text-brand-300/80 hover:text-brand-200 transition-colors">
          <svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"/></svg>
          <span>首次使用说明</span>
          <svg class="w-3 h-3 transition-transform" :class="showFirstUseTip ? 'rotate-180' : ''" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"/></svg>
        </button>
        <div v-show="showFirstUseTip" class="flex flex-col gap-1.5 rounded-xl sm:rounded-2xl border border-brand-400/30 bg-brand-400/10 px-3 py-2.5 sm:px-5 sm:py-4 text-xs sm:text-sm">

        <div class="flex items-center gap-1.5 font-semibold text-brand-300">
          <svg class="w-4 h-4 sm:w-5 sm:h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"/></svg>
          首次使用：使用飞牛 NAS 创建管理员
        </div>
        <p class="text-white/80 leading-relaxed">当前还没有任何用户。创建后该账号将自动成为管理员，并立即绑定当前飞牛 NAS 用户，之后可直接一键登录。</p>
              </div>
      </div>

      <AuthField v-model="username" label="用户名" autocomplete="username" required placeholder="请输入用户名" autofocus>
        <template #icon>
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z"/></svg>
        </template>
      </AuthField>

      <AuthField v-model="password" label="密码" type="password" autocomplete="new-password" required placeholder="请输入密码">
        <template #icon>
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><rect x="5" y="11" width="14" height="9" rx="2" stroke-width="2"/><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 11V8a4 4 0 118 0v3"/></svg>
        </template>
      </AuthField>

      <AuthField v-if="!isFnOSBinding || fnosMode === 'register'" v-model="confirmPassword" label="确认密码" type="password" autocomplete="new-password" required placeholder="请再次输入密码">
        <template #icon>
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z"/></svg>
        </template>
      </AuthField>

      <transition enter-active-class="transition duration-200" enter-from-class="opacity-0 -translate-y-1" leave-active-class="transition duration-150" leave-to-class="opacity-0">
        <div v-if="errorMsg" class="flex items-center gap-1.5 text-xs sm:text-sm text-red-300 bg-red-500/10 border border-red-500/25 rounded-lg sm:rounded-xl px-2.5 py-2 sm:px-3.5 sm:py-2.5">
          <svg class="w-3.5 h-3.5 sm:w-4 sm:h-4 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01M5.07 19h13.86a2 2 0 001.74-3L13.74 4a2 2 0 00-3.48 0L3.34 16a2 2 0 001.73 3z"/></svg>
          {{ errorMsg }}
        </div>
      </transition>
      <transition enter-active-class="transition duration-200" enter-from-class="opacity-0 -translate-y-1" leave-active-class="transition duration-150" leave-to-class="opacity-0">
        <div v-if="successMsg" class="flex items-center gap-2 text-sm text-emerald-300 bg-emerald-500/10 border border-emerald-500/25 rounded-xl px-3.5 py-2.5">
          <svg class="w-4 h-4 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z"/></svg>
          {{ successMsg }}
        </div>
      </transition>

      <button type="submit" :disabled="loading" class="btn-premium">
        <svg v-if="loading" class="w-5 h-5 animate-spin" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"/><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"/></svg>
        {{ loading ? '处理中...' : submitLabel }}
      </button>

      <button v-if="isFnOSBinding && !authStore.setupRequired" type="button" :disabled="loading" @click="fnosMode = fnosMode === 'register' ? 'bind' : 'register'" class="w-full text-sm font-medium text-brand-300 hover:text-brand-200 transition-colors">
        {{ fnosMode === 'register' ? '已有应用账号？验证并绑定' : '没有应用账号？创建并绑定' }}
      </button>

      <button v-else-if="fnosEnabled" type="button" :disabled="loading" @click="handleFnOSAuthorize" class="w-full min-h-9 sm:min-h-10 inline-flex items-center justify-center rounded-lg sm:rounded-xl border border-white/15 bg-transparent px-3 py-2 sm:px-4 sm:py-3 text-[13px] sm:text-sm font-semibold text-white transition-colors hover:bg-white/[0.08] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-300/70 disabled:cursor-not-allowed disabled:opacity-60">
        使用飞牛 NAS 授权登录
      </button>
    </form>

    <template #footer v-if="!authStore.setupRequired">
      已有账号？
      <router-link to="/login" class="font-semibold text-brand-300 hover:text-brand-200 transition-colors">立即登录</router-link>
    </template>
  </AuthShell>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
const showFirstUseTip = ref(false)
import { useRouter, useRoute } from 'vue-router'
import { register, bindFnOSAccount } from '../api/auth'
import { getPublicConfigs } from '../api/config'
import { useAuthStore } from '../stores/auth'
import {
  startFnOSAuthorize,
  startFnOSFullPageAuthorize,
  tryIssueFnOSTicket,
  resolveFnOSGatewayEntry,
} from '../utils/fnos-auth'
import { SK } from '../utils/storage-keys'
import AuthShell from '../components/auth/AuthShell.vue'
import AuthField from '../components/auth/AuthField.vue'
import { passwordValidationError } from '../utils/password'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()

const username = ref(typeof route.query.fnos_username === 'string' ? route.query.fnos_username : '')
const password = ref('')
const confirmPassword = ref('')
const loading = ref(false)
const errorMsg = ref('')
const successMsg = ref('')
const disabled = ref(false)
const fnosMode = ref<'register' | 'bind'>(route.query.fnos_mode === 'bind' ? 'bind' : 'register')
const isFnOSBinding = computed(() => import.meta.env.VITE_FNOS_APP === 'true' && route.query.fnos === 'bind')
const fnosEnabled = computed(() => authStore.fnosApp)
const fnosUsername = computed(() => typeof route.query.fnos_username === 'string' ? route.query.fnos_username : '')
const pageTitle = computed(() => authStore.setupRequired
  ? (isFnOSBinding.value ? '使用飞牛 NAS 创建管理员' : '创建管理员账号')
  : (isFnOSBinding.value ? '绑定飞牛 NAS 账号' : '创建账号'))
const pageSubtitle = computed(() => authStore.setupRequired
  ? (isFnOSBinding.value ? '创建首个管理员账号，并绑定当前飞牛 NAS 用户' : '首次使用，请先完成管理员初始化')
  : (isFnOSBinding.value ? '创建或绑定应用账号，之后即可使用飞牛 NAS 一键登录' : '注册一个新账号以访问控制台'))
const submitLabel = computed(() => {
  if (authStore.setupRequired && isFnOSBinding.value) return '创建管理员并绑定飞牛 NAS'
  if (isFnOSBinding.value) return fnosMode.value === 'register' ? '创建并绑定' : '验证并绑定'
  return '注册'
})

onMounted(async () => {
  try {
    const res = await getPublicConfigs()
    if (res.data?.code === 0) {
      disabled.value = res.data.data?.allow_register === 'false' && !authStore.setupRequired && !isFnOSBinding.value
    }
  } catch {}
  // 非绑定模式下带着跳板票据进来，统一交给登录页完成飞牛一键登录；
  // 绑定流程（fnos=bind）由登录页/路由引导进来，需要保留票据给绑定请求。
  if (fnosEnabled.value && !isFnOSBinding.value && sessionStorage.getItem(SK.fnosTicket) && !authStore.isAuthenticated) {
    router.replace({ name: 'Login' })
  }
})

// 普通注册页上的飞牛入口：三档授权（见 utils/fnos-auth.ts）。桌面端弹窗打开
// 网关授权页取一次性票据；手机端 / 弹窗被拦时网关域就地签票；直连端口整页跳
// 授权页。取到票据后回到登录页（登录页 onMounted 会弹确认授权框）。
async function handleFnOSAuthorize() {
  errorMsg.value = ''
  const gatewayURL = await resolveFnOSGatewayEntry({
    servicePort: authStore.servicePort,
    entry: authStore.fnosGatewayEntry,
  })
  if (!gatewayURL) {
    errorMsg.value = '请先从飞牛桌面打开本应用，再使用飞牛授权登录'
    return
  }
  startFnOSAuthorize(gatewayURL, {
    onTicket: (ticket, username) => {
      sessionStorage.setItem(SK.fnosTicket, ticket)
      if (username) sessionStorage.setItem(SK.fnosTicketUsername, username)
      else sessionStorage.removeItem(SK.fnosTicketUsername)
      sessionStorage.removeItem(SK.fnosEntryError)
      router.replace({ name: 'Login' })
    },
    onUnavailable: () => fallbackFnOSAuthorize(gatewayURL),
  })
}

async function fallbackFnOSAuthorize(gatewayURL: string) {
  loading.value = true
  const issued = await tryIssueFnOSTicket()
  if (issued) {
    loading.value = false
    sessionStorage.setItem(SK.fnosTicket, issued.ticket)
    if (issued.username) sessionStorage.setItem(SK.fnosTicketUsername, issued.username)
    else sessionStorage.removeItem(SK.fnosTicketUsername)
    sessionStorage.removeItem(SK.fnosEntryError)
    router.replace({ name: 'Login' })
    return
  }
  // 网关域也签不到票（直连端口）：整页跳授权页，确认后带 hash 回本页，
  // 由 main.ts 接住票据交给登录页。
  const opened = await startFnOSFullPageAuthorize(gatewayURL)
  loading.value = false
  if (!opened) {
    errorMsg.value = '当前网络无法打开飞牛授权页，请检查网络后重试'
  }
}

async function handleRegister() {
  if (!isFnOSBinding.value || fnosMode.value === 'register') {
    const validationError = passwordValidationError(password.value)
    if (validationError) {
      errorMsg.value = validationError
      return
    }
  }
  if ((!isFnOSBinding.value || fnosMode.value === 'register') && password.value !== confirmPassword.value) {
    errorMsg.value = '两次密码不一致'
    return
  }
  loading.value = true
  errorMsg.value = ''
  successMsg.value = ''
  try {
    if (isFnOSBinding.value) {
      const res = await bindFnOSAccount(fnosMode.value, username.value, password.value)
      if (res.data?.code === 0) {
        // 一次性票据已被后端消费，清掉本地副本。
        sessionStorage.removeItem(SK.fnosTicket)
        sessionStorage.removeItem(SK.fnosTicketUsername)
        authStore.setToken(res.data.data.token)
        authStore.setUser(res.data.data.user)
        authStore.resetInit()
        router.push('/admin')
      } else {
        errorMsg.value = res.data?.message || '绑定失败'
      }
      return
    }
    const res = await register(username.value, password.value)
    if (res.data?.code === 0) {
      if (authStore.setupRequired) {
        successMsg.value = '注册成功，正在进入控制台'
        const token = res.data.data?.token
        const user = res.data.data?.user
        if (token && user) {
          authStore.setToken(token)
          authStore.setUser(user)
          authStore.resetInit()
          setTimeout(() => router.push('/admin'), 800)
        } else {
          successMsg.value = ''
          errorMsg.value = '注册成功但无法自动登录，请手动登录'
        }
      } else {
        successMsg.value = '注册成功，即将跳转登录页'
        setTimeout(() => router.push('/login'), 1500)
      }
    } else {
      errorMsg.value = res.data?.message || '注册失败'
    }
  } catch (err: any) {
    errorMsg.value = err.response?.data?.message || '网络错误'
  } finally {
    loading.value = false
  }
}
</script>
