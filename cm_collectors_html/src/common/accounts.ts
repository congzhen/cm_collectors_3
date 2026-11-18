import { reactive } from 'vue'

export interface Identity { enabled: boolean; authenticated: boolean; admin: boolean; guest: boolean; userId: string; username: string; mustChangePassword: boolean }
export const accountState = reactive({ loaded: false, enabled: false, guestEnabled: false, initialized: false, initialAdminId: '', theme: '', defaultTheme: 'default', identity: {} as Identity })
export const identityKey = (enabled = accountState.enabled, identity = accountState.identity) => `${enabled}:${identity.userId || (identity.guest ? 'guest' : 'anonymous')}`
export function accountIdentityHeaders(): Record<string, string> { return accountState.loaded || accountState.identity.userId || accountState.identity.guest ? { 'X-CM-Identity': identityKey() } : {} }
export function accountChanged() { window.location.assign('/login?reason=account-changed') }
export async function accountRequest<T = unknown>(path: string, method = 'GET', data?: unknown): Promise<T> {
  const res = await fetch(`/api${path}`, { method, credentials: 'same-origin', headers: { 'Content-Type': 'application/json', adminToken: sessionStorage.getItem('adminToken') || '', ...accountIdentityHeaders() }, body: data === undefined ? undefined : JSON.stringify(data) })
  const result = await res.json().catch(() => ({}))
  if (res.status === 409 && result.code === 'identity_changed') accountChanged()
  if (res.status === 401 && path !== '/auth/login' && accountState.enabled) window.location.assign('/login')
  if (!res.ok || result.status === false) throw new Error(result.msg || `请求失败 (${res.status})`)
  return result.data as T
}
let pending: Promise<void> | undefined
export function loadAccountStatus() {
  if (!pending) pending = accountRequest<Omit<typeof accountState, 'loaded'>>('/auth/status').then(value => {
    if (accountState.loaded && identityKey(value.enabled, value.identity) !== identityKey()) {
      accountChanged()
      throw new Error('账号已切换，请重新登录')
    }
    Object.assign(accountState, value, { loaded: true })
  }).finally(() => { pending = undefined })
  return pending
}
export const canManage = () => !accountState.enabled || accountState.identity.admin === true
export const canSavePersonal = () => !accountState.enabled || !!accountState.identity.userId
export const personalStorageKey = (key: string) => accountState.identity.userId ? `${key}:${accountState.identity.userId}` : accountState.enabled ? `${key}:guest` : key
export async function logoutAccount() {
  await accountRequest('/auth/logout', 'POST')
  sessionStorage.removeItem('adminToken')
  window.location.assign('/login')
}
