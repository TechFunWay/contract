import { defineStore } from 'pinia'
import { ref } from 'vue'
import { getVersion } from '../api/config'
import { checkUpdate, donateSupport, type UpdateInfo } from '../api/system'

// 赞赏支持与新版本提示的全局状态。
//
// 赞赏提示：
// - 未支持过的用户，每次升级后首次打开自动弹一次；同一版本只弹一次；
// - 暂不支持、关闭或手动打开后关闭，只记当前版本已提示，升级后仍会再弹；
// - 只有点击过【已支持】的用户才永久不再自动弹；
// - 已支持状态按版本号记忆，用于控制横幅展示。
//
// 新版本提示条：管理员可见，每个最新版本号只提示一次（localStorage 按版本记录）。
//
// 赞赏完全自愿：不赞赏不影响任何功能。

// 键名带应用前缀：网关域下多个 smallgo 系应用共享同一 localStorage，
// 裸键会互相覆盖（如兄弟应用的更新提示开关顶掉本应用的）。
const KEY_SUPPORTED_VERSION = 'contract.donate_supported_version'
const KEY_DISMISSED_START = 'contract.donate_dismissed_start'
const KEY_DISMISSED_VERSION = 'contract.donate_dismissed_version'
const KEY_LEGACY_PROMPT_DISMISSED = 'contract.donate_prompt_dismissed'
const KEY_PERMANENT_SUPPRESSED = 'contract.donate_permanent_suppressed'
const KEY_AUTO_PROMPT_VERSION = 'contract.donate_auto_prompt_version'
const KEY_BANNER_DISMISSED_VERSION = 'contract.donate_banner_dismissed_version'
const KEY_LEGACY_BANNER_SEEN_VERSION = 'contract.donate_banner_seen_version'
const KEY_LEGACY_BANNER_DISMISSED = 'contract.donate_banner_dismissed'
const KEY_UPDATE_DISMISSED = 'contract.update_banner_dismissed'

function lsGet(key: string): string | null {
  try {
    return localStorage.getItem(key)
  } catch {
    return null
  }
}

function lsSet(key: string, value: string) {
  try {
    localStorage.setItem(key, value)
  } catch {
    /* 隐私模式下不可用，忽略 */
  }
}

function lsRemove(key: string) {
  try {
    localStorage.removeItem(key)
  } catch {
    /* 隐私模式下不可用，忽略 */
  }
}

/** 当前版本是否已支持过（支持记录按版本号记忆）。 */
function isSupportedFor(appVersion: string, storedVersion: string | null): boolean {
  if (!storedVersion || !appVersion) return false
  return storedVersion === appVersion
}

export const useSupportStore = defineStore('support', () => {
  // ---- 赞赏弹窗 ----
  const show = ref(false)
  const sending = ref(false)
  const errorText = ref('')

  // ---- 服务端版本 ----
  const appVersion = ref('')

  // 记忆的版本号：最近一次点击「已支持」时的应用版本
  const supportedVersion = ref(lsGet(KEY_SUPPORTED_VERSION) || '')
  // 当前版本是否已支持
  const donateSupported = ref(false)

  // ---- 赞赏横幅（按版本展示，关闭只记录当前版本）----
  const bannerVisible = ref(false)
  const bannerDismissedVersion = ref(lsGet(KEY_BANNER_DISMISSED_VERSION) || '')
  const permanentSuppressed = ref(lsGet(KEY_PERMANENT_SUPPRESSED) === '1')
  const autoPromptVersion = ref(lsGet(KEY_AUTO_PROMPT_VERSION) || '')

  /** 只有已支持意图才写永久标记；旧 supported_version 的迁移也走这里。 */
  function markPermanentSuppressed() {
    lsSet(KEY_PERMANENT_SUPPRESSED, '1')
    permanentSuppressed.value = true
  }

  /** 当前版本已提示过；升级后版本变化会允许再次自动提示。 */
  function markVersionPrompted() {
    if (!appVersion.value) return
    autoPromptVersion.value = appVersion.value
    lsSet(KEY_AUTO_PROMPT_VERSION, appVersion.value)
  }

  function markBannerDismissed() {
    if (!appVersion.value) return
    bannerDismissedVersion.value = appVersion.value
    lsSet(KEY_BANNER_DISMISSED_VERSION, appVersion.value)
  }

  // ---- 新版本提示条 ----
  const updateInfo = ref<UpdateInfo | null>(null)
  const updateBannerVisible = ref(false)

  /** 登录后调用：拉取版本信息并调度提示（仅管理员）。 */
  async function init(isAdmin: boolean) {
    if (!isAdmin) return
    try {
      const res = await getVersion()
      if (res.data?.code === 0 && res.data.data) {
        appVersion.value = res.data.data.version || ''
      }
    } catch {
      /* 版本接口失败不影响使用 */
    }

    migrateLegacyPromptState()
    refreshSupported()

    maybeShowBanner()
    // 未支持过的用户按版本自动弹；版本接口失败时不自动弹。
    if (appVersion.value && !permanentSuppressed.value && !donateSupported.value) {
      setTimeout(scheduleModal, 1500)
    }
    maybeCheckUpdate()
  }

  /** 版本或支持记录变化后重新计算「当前版本是否已支持」。 */
  function refreshSupported() {
    donateSupported.value = isSupportedFor(appVersion.value, supportedVersion.value || null)
  }

  /** 每个版本最多自动弹一次；自动弹只写版本标记，绝不写永久标记。 */
  function scheduleModal() {
    if (!appVersion.value || permanentSuppressed.value || donateSupported.value) return
    if (autoPromptVersion.value === appVersion.value) return
    markVersionPrompted()
    show.value = true
  }

  /** 旧 supported_version 视为已支持；旧 dismissed 记录与含糊永久键不再永久抑制。 */
  function migrateLegacyPromptState() {
    if (supportedVersion.value === 'unknown' && appVersion.value) {
      supportedVersion.value = appVersion.value
      lsSet(KEY_SUPPORTED_VERSION, appVersion.value)
    }
    if (supportedVersion.value) markPermanentSuppressed()
    if (!autoPromptVersion.value) {
      const legacyDismissedVersion = lsGet(KEY_DISMISSED_VERSION)
      if (legacyDismissedVersion) {
        autoPromptVersion.value = legacyDismissedVersion
        lsSet(KEY_AUTO_PROMPT_VERSION, legacyDismissedVersion)
      }
    }
    if (!bannerDismissedVersion.value) {
      const legacyBannerDismissedVersion = lsGet(KEY_LEGACY_BANNER_SEEN_VERSION)
        || lsGet(KEY_LEGACY_BANNER_DISMISSED)
      if (legacyBannerDismissedVersion) {
        bannerDismissedVersion.value = legacyBannerDismissedVersion
        lsSet(KEY_BANNER_DISMISSED_VERSION, legacyBannerDismissedVersion)
      }
    }
    lsRemove(KEY_LEGACY_PROMPT_DISMISSED)
    lsRemove(KEY_DISMISSED_START)
    lsRemove(KEY_DISMISSED_VERSION)
    lsRemove(KEY_LEGACY_BANNER_SEEN_VERSION)
    lsRemove(KEY_LEGACY_BANNER_DISMISSED)
    lsRemove('contract.donate_prompt_seen')
    lsRemove('contract.donate_support_seen')
    permanentSuppressed.value = lsGet(KEY_PERMANENT_SUPPRESSED) === '1' || !!supportedVersion.value
  }

  function maybeShowBanner() {
    bannerVisible.value = !!appVersion.value
      && !donateSupported.value
      && bannerDismissedVersion.value !== appVersion.value
  }

  /** 关闭横幅：只记当前版本已提示，升级后仍会再弹。 */
  function dismissBanner() {
    bannerVisible.value = false
    markVersionPrompted()
    markBannerDismissed()
  }

  async function maybeCheckUpdate() {
    try {
      const res = await checkUpdate()
      if (res.data?.code === 0 && res.data.data?.has_update) {
        updateInfo.value = res.data.data
        if (lsGet(KEY_UPDATE_DISMISSED) !== res.data.data.latest) {
          updateBannerVisible.value = true
        }
      }
    } catch {
      /* 检查失败静默忽略 */
    }
  }

  function dismissUpdateBanner() {
    updateBannerVisible.value = false
    if (updateInfo.value?.latest) lsSet(KEY_UPDATE_DISMISSED, updateInfo.value.latest)
  }

  /** 点击【已支持】的意图即永久抑制，并隐藏当前版本横幅；金额上报失败也不回滚。 */
  function supportedIntent() {
    markPermanentSuppressed()
    supportedVersion.value = appVersion.value || 'unknown'
    lsSet(KEY_SUPPORTED_VERSION, supportedVersion.value)
    refreshSupported()
    bannerVisible.value = false
    errorText.value = ''
  }

  /** 【暂不支持】/ 关闭弹窗：只记当前版本已提示，升级后仍会再弹。 */
  function dismiss() {
    show.value = false
    errorText.value = ''
    markVersionPrompted()
  }

  /** 【已支持】上报匿名支持计数（携带金额）。 */
  async function confirmSupported(amount?: number): Promise<boolean> {
    sending.value = true
    errorText.value = ''
    let ok = false
    try {
      const res = await donateSupport(amount)
      ok = res.status === 200 && res.data?.code === 0 && res.data?.data?.ok === true
    } catch (e) {
      ok = false
      // 服务端把统计服务的真实原因放在 message 里（服务端已退避重试过，仍失败
      // 才回非 2xx）。透出来，用户和作者都能一眼看出是统计服务的问题——例如
      // 门户站数据库异常返回 500——而不是「我的操作有问题」。
      const msg = (e as { response?: { data?: { message?: string } } })?.response?.data?.message
      if (msg) {
        errorText.value = `发送失败：${msg.slice(0, 60)}（不影响你的支持 ❤）`
      }
    }
    sending.value = false
    if (ok) {
      show.value = false
      bannerVisible.value = false
    } else if (!errorText.value) {
      errorText.value = '发送失败，请稍后重试（不影响你的支持 ❤）'
    }
    return ok
  }

  /** 横幅/设置页入口：手动打开只记当前版本已提示，不永久抑制。 */
  function open() {
    markVersionPrompted()
    markBannerDismissed()
    bannerVisible.value = false
    errorText.value = ''
    show.value = true
  }

  return {
    show,
    sending,
    errorText,
    donateSupported,
    appVersion,
    supportedVersion,
    bannerVisible,
    permanentSuppressed,
    autoPromptVersion,
    supportedIntent,
    updateInfo,
    updateBannerVisible,
    init,
    dismiss,
    dismissBanner,
    dismissUpdateBanner,
    confirmSupported,
    open,
  }
})
