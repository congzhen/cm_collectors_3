import { accountRequest, accountState, personalStorageKey, accountIdentityHeaders, accountChanged } from './accounts'
export interface PlaybackProgress { time: number; duration: number; rate: number; playing: boolean; updatedAt: number }
const cache = new Map<string, PlaybackProgress>()
function valid(p: PlaybackProgress) { return p && Number.isFinite(p.time) && p.time >= 0 && Number.isFinite(p.duration) && Number.isFinite(p.rate) && p.rate > 0 }
export function cachedProgress(id: string) { return cache.get(personalStorageKey(id)) }
export async function loadAccountProgress(id: string) {
  if (!accountState.identity.userId || !id) return
  const key = personalStorageKey(id)
  try {
    const raw = await accountRequest<string>(`/auth/progress/${encodeURIComponent(id)}`)
    if (key !== personalStorageKey(id)) return
    if (raw) {
      const value = JSON.parse(raw) as PlaybackProgress
      const current = cache.get(key)
      if (valid(value) && (!current || value.updatedAt > current.updatedAt)) cache.set(key, value)
    }
  } catch { /* A failed progress read must not prevent media playback. */ }
  return key === personalStorageKey(id) ? cache.get(key) : undefined
}
export function saveAccountProgress(id: string, progress: PlaybackProgress) {
  if (!id || !valid(progress) || !accountState.identity.userId) return
  cache.set(personalStorageKey(id), progress)
  void fetch(`/api/auth/progress/${encodeURIComponent(id)}`, { method:'PUT', credentials:'same-origin', keepalive:true, headers:{'Content-Type':'application/json',...accountIdentityHeaders()}, body:JSON.stringify({data:JSON.stringify(progress)}) }).then(async response => {
    if (response.status === 409 && (await response.json()).code === 'identity_changed') accountChanged()
  }).catch(() => undefined)
}
