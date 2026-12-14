import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import CloudDialog from '../playCloudCheckPromptDialog.vue'
import { playCloud } from '../playCloud'

const mocks = vi.hoisted(() => ({
  account: { enabled: true, identity: { userId: 'reader' } },
  info: vi.fn(), ticket: vi.fn(), error: vi.fn(),
}))
vi.mock('@/common/accounts', () => ({ accountState: mocks.account, identityKey: () => JSON.stringify(mocks.account), accountRequest: mocks.ticket }))
vi.mock('@/server/resource.server', () => ({ resourcesDramaSeriesServer: { infoById: mocks.info } }))
vi.mock('@/storeData/app.storeData', () => ({
  appStoreData: () => ({ appConfig: { closePlayCloudDialog: true, playCloudMode: 'm3u8' } }),
}))
vi.mock('@/server/app.server', () => ({ appDataServer: {} }))
vi.mock('@/common/accountProgress', () => ({ loadAccountProgress: vi.fn() }))
vi.mock('@/router', () => ({ default: {} }))
vi.mock('@/main', () => ({ eventBus: {} }))
vi.mock('@/language/app.lang', () => ({ AppLang: () => ({ btn: vi.fn() }) }))
vi.mock('element-plus', () => ({ ElMessage: { error: mocks.error } }))

const location = { origin: 'https://example.test:8443', href: '' }
beforeEach(() => {
  vi.clearAllMocks()
  location.href = ''
  vi.stubGlobal('window', { location, top: { location } })
  mocks.account.identity.userId = 'reader'
  mocks.account.enabled = true
  mocks.ticket.mockResolvedValue('a+b/c')
  mocks.info.mockResolvedValue({status:true,data:{src:'/films/电影 #1?100%.mkv'}})
})
afterEach(() => vi.unstubAllGlobals())

it.each(['mp4','m3u8'] as const)('保留 %s 的文件名边界与授权参数', async mode => {
  expect(await playCloud('ep',mode)).toBe(true)
  const url = new URL(location.href.replace('cmcollectorsvideoplay://',''))
  expect(decodeURIComponent(url.pathname)).toBe(`/api/video/${mode}/ep/电影 #1?100%.${mode}`)
  expect(url.searchParams.get('mediaKey')).toBe('a+b/c')
  expect(url.searchParams.get('playCloud')).toBe('true')
  expect(url.hash).toBe('')
})

it('免账号模式不取票，重复点击只发起一次调用',async()=>{
  mocks.account.enabled=false
  await Promise.all([playCloud('anon','mp4'),playCloud('anon','mp4')])
  expect(mocks.info).toHaveBeenCalledTimes(1)
  expect(mocks.ticket).not.toHaveBeenCalled()
  expect(location.href).toMatch(/\?playCloud=true$/)
})
it('切集后丢弃迟到的旧请求',async()=>{
  let done!: (result:unknown)=>void
  mocks.info.mockImplementationOnce(()=>new Promise(resolve=>{done=resolve}))
  const old=playCloud('old','mp4')
  await playCloud('new','mp4')
  done({status:false})
  expect(await old).toBe(false)
  expect(location.href).toContain('/new/')
  expect(mocks.ticket).toHaveBeenCalledTimes(1)
})
it('授权失败不启动外部播放器',async()=>{
  mocks.ticket.mockRejectedValueOnce(new Error('权限已撤销'))
  expect(await playCloud('expired','mp4')).toBe(false)
  expect(location.href).toBe('')
})

it('切回刚播放的分集时取消中间请求', async () => {
  await playCloud('first', 'mp4')
  let finish!: () => void
  mocks.info.mockImplementationOnce(() => new Promise(resolve => { finish = () => resolve({status:false}) }))
  const second = playCloud('second', 'mp4')
  await playCloud('first', 'mp4')
  finish()
  expect(await second).toBe(false)
  expect(location.href).toContain('/first/')
})

it.each(['取消', '换账号'])('%s 后丢弃迟到的授权', async action => {
  const controller = new AbortController()
  let finish!: (key: string) => void
  mocks.ticket.mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
  const pending = playCloud('delayed-' + action, 'mp4', controller.signal)
  await Promise.resolve()
  if (action === '取消') controller.abort()
  else mocks.account.identity.userId = 'other'
  finish('old-ticket')
  expect(await pending).toBe(false)
  expect(location.href).toBe('')
  expect(await playCloud('delayed-' + action, 'mp4')).toBe(true)
})

it('取票成功但票据为空时不启动播放器', async () => {
  mocks.ticket.mockResolvedValueOnce('')
  expect(await playCloud('empty', 'mp4')).toBe(false)
  expect(location.href).toBe('')
})

it('跳过云播提示时双击只查询一次，浏览器序列化后保留分集和票据', async () => {
  const wrapper = mount(CloudDialog, {
    global: { stubs: { ElRadioButton: true, ElRadioGroup: true, dialogCommon: { template: '<div />', methods: { close: vi.fn() } } } },
  })
  try {
    wrapper.vm.open('double')
    wrapper.vm.open('double')
    await flushPromises()
    expect(mocks.info).toHaveBeenCalledTimes(1)
    expect(mocks.ticket).toHaveBeenCalledTimes(1)
    const target = new URL(location.href)
    expect(target.protocol).toBe('cmcollectorsvideoplay:')
    expect(target.href).toContain('https//example.test:8443/api/video/m3u8/double/')
    expect(target.searchParams.get('mediaKey')).toBe('a+b/c')
  } finally {
    wrapper.unmount()
  }
})
