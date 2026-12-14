export interface AppendConfig {
  paths: string[]
  stableSeconds: number
  maxItems: number
  paused: boolean
}

export const appendPeriods = [
  ['0 */30 * * * *', '每 30 分钟'],
  ['0 */5 * * * *', '每 5 分钟'],
  ['0 */10 * * * *', '每 10 分钟'],
  ['0 0 * * * *', '每小时'],
  ['0 0 */6 * * *', '每 6 小时'],
  ['0 0 2 * * *', '每天凌晨 2 点'],
]

export function appendConfig(raw?: string): AppendConfig {
  const defaults = { paths: [], stableSeconds: 60, maxItems: 100, paused: false }
  if (!raw) return defaults
  try {
    const cfg = JSON.parse(raw)
    if (Array.isArray(cfg.paths) && cfg.paths.every((p: unknown) => typeof p === 'string')) {
      return { ...defaults, ...cfg }
    }
  } catch { /* 损坏的配置不能自动扩大扫描范围 */ }
  return { ...defaults, paused: true }
}

export interface AppendReport {
  state: string
  scanned: number
  existing: number
  created: number
  episodes: number
  waiting: number
  deferred: number
  failed: number
  warnings: number
  issues?: string[]
}
export function appendReport(raw?: string): AppendReport | undefined {
  if (!raw) return
  try { return JSON.parse(raw) } catch { return }
}
