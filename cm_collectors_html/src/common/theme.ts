import { computed, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { appStoreData } from '@/storeData/app.storeData'
import { accountRequest, accountState, identityKey } from './accounts'

export type T_theme = 'default' | 'bright'

export const applyTheme = (theme: string) => {
  const htmlElement = document.documentElement
  const isBright = theme === 'bright'
  htmlElement.classList.toggle('bright', isBright)
  htmlElement.classList.toggle('dark', !isBright)
}

const validTheme = (value: unknown): value is T_theme => value === 'bright' || value === 'default'
const normalize = (value: unknown): T_theme => value === 'bright' ? 'bright' : 'default'
const browserKey = 'cm-theme-browser', guestKey = 'cm-theme-guest'
function read(key: string): T_theme | undefined {
  try { const value = localStorage.getItem(key); return validTheme(value) ? value : undefined } catch { return undefined }
}
function remember(key: string, theme: T_theme) { try { localStorage.setItem(key, theme) } catch { /* Browser storage may be unavailable. */ } }
export const loginTheme = () => read(browserKey) ?? normalize(accountState.defaultTheme)
export function setLoginTheme(theme: T_theme) { remember(browserKey, theme); applyTheme(theme) }
const loginChoiceKey = 'cm-theme-login-choice'
export function loginThemeChoice(): T_theme | undefined {
  try { const value = sessionStorage.getItem(loginChoiceKey); return validTheme(value) ? value : undefined } catch { return undefined }
}
export function chooseLoginTheme(theme: T_theme) {
  setLoginTheme(theme)
  try { sessionStorage.setItem(loginChoiceKey, theme) } catch { /* Storage may be unavailable. */ }
}
export function completeLoginTheme(guest = false) {
  const theme = loginThemeChoice()
  if (guest && theme) remember(guestKey, theme)
  try { sessionStorage.removeItem(loginChoiceKey) } catch { /* Storage may be unavailable. */ }
}
export function initializeTheme() {
  const fallback = normalize(accountState.defaultTheme)
  const theme = accountState.identity.userId
    ? (validTheme(accountState.theme) ? accountState.theme : fallback)
    : accountState.identity.guest ? (read(guestKey) ?? read(browserKey) ?? fallback) : (read(browserKey) ?? fallback)
  appStoreData().appConfig.theme = theme
  applyTheme(theme)
  remember(browserKey, theme)
}
const isThemeSwitching = ref(false)
export const useTheme = () => {
  const store = appStoreData()
  const currentTheme = computed<T_theme>(() => normalize(store.appConfig?.theme))
  const isBrightTheme = computed(() => currentTheme.value === 'bright')
  const themeToggleTitle = computed(() => isBrightTheme.value ? '切换为暗黑主题' : '切换为明亮主题')
  const setTheme = async (theme: T_theme) => {
    if (isThemeSwitching.value || theme === currentTheme.value) return true
    const previousTheme = currentTheme.value
    const owner = identityKey()
    store.appConfig.theme = theme
    applyTheme(theme)
    isThemeSwitching.value = true
    try {
      if (accountState.identity.userId) {
        await accountRequest('/auth/theme', 'PUT', { theme })
        if (owner !== identityKey()) return false
        accountState.theme = theme
      } else if (accountState.identity.guest) remember(guestKey, theme)
      remember(browserKey, theme)
      return true
    } catch {
      if (owner === identityKey()) { store.appConfig.theme = previousTheme; applyTheme(previousTheme) }
      ElMessage.error('主题设置保存失败，已恢复原主题')
      return false
    } finally { isThemeSwitching.value = false }
  }
  const toggleTheme = () => setTheme(isBrightTheme.value ? 'default' : 'bright')
  return { currentTheme, isBrightTheme, isThemeSwitching, themeToggleTitle, setTheme, toggleTheme }
}
