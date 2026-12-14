import { describe, it, expect, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import ElementPlus from 'element-plus'
import Drawer from './createCronJobsDrawer.vue'
import type { I_cronJobs_info } from '@/dataType/cronJobs.dataType'
import AutoAppendFields from './autoAppendFields.vue'
import { appendConfig, appendPeriods, appendReport } from './autoAppend'

const mocks = vi.hoisted(() => ({ config: vi.fn(), children: vi.fn(), save: vi.fn(), alert: vi.fn() }))
vi.mock('@/assets/debounce', () => ({ debounceNow: (fn: unknown) => fn }))
vi.mock('@/common/messageBox', () => ({ messageBoxAlert: mocks.alert }))
vi.mock('@/server/cronJobs.server', () => ({ cronJobsServer: { create: mocks.save, update: mocks.save } }))
vi.mock('@/components/com/dialog/drawer-common.vue', () => ({ default: {
  name: 'DrawerCommon', methods: { open: vi.fn(), close: vi.fn() },
  template: '<div><slot/><button id="submit" @click="$emit(\'submit\')">保存</button></div>',
} }))
vi.mock('@/components/com/form/selectFilesBases.vue', () => ({ default: {
  template: '<button id="library" @click="$emit(\'update:modelValue\', \'library\'); $emit(\'change\')">选择</button>',
} }))
vi.mock('@/server/filesBases.server', () => ({ filesBasesServer: { getConfigById: mocks.config } }))
vi.mock('@/assets/request', () => ({ default: mocks.children }))

const roots = (path: string) => ({ status: true, data: JSON.stringify({ scanDiskPaths: [path] }) })
function fields() {
  return mount(AutoAppendFields, {
    props: { library: 'library', modelValue: appendConfig(), period: appendPeriods[0][0], hasImport: true },
    global: { plugins: [ElementPlus] },
  })
}

describe('自动追加任务', () => {
  beforeEach(() => {
    vi.resetAllMocks()
    mocks.config.mockResolvedValue(roots('/media'))
  })
  it('默认不勾选目录，损坏配置不会扩大扫描范围', () => {
    expect(appendConfig()).toEqual({ paths: [], stableSeconds: 60, maxItems: 100, paused: false })
    expect(appendConfig('{').paused).toBe(true)
    expect(appendConfig('{"paths":"all"}').paths).toEqual([])
    expect(appendReport('invalid')).toBeUndefined()
    expect(appendPeriods[0][0]).toBe('0 */30 * * * *')
  })
  it('按需展开子目录并只选择该目录', async () => {
    mocks.children.mockResolvedValue({ status: true, data: [
      { path: '/media/incoming', name: 'incoming', is_dir: true },
      { path: '/media/demo.mp4', name: 'demo.mp4', is_dir: false },
    ] })
    const wrapper = fields()
    await flushPromises()
    expect(wrapper.text()).toContain('已有普通导入任务')
    expect(wrapper.text()).toContain('/media')
    expect(mocks.children).not.toHaveBeenCalled()
    await wrapper.get('.el-tree-node__expand-icon').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('incoming')
    expect(wrapper.text()).not.toContain('demo.mp4')
    const checks = wrapper.findAll('.el-tree input[type="checkbox"]')
    expect(checks).toHaveLength(2)
    await checks[1].setValue(true)
    expect(wrapper.props('modelValue').paths).toEqual(['/media/incoming'])
    await checks[1].setValue(false)
    expect(wrapper.props('modelValue').paths).toEqual([])
    wrapper.unmount()
  })
  it('切库后迟到的结果不会显示旧目录', async () => {
    let finish!: (result: ReturnType<typeof roots>) => void
    mocks.config.mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
    const wrapper = fields()
    await wrapper.setProps({ library: 'second' })
    finish(roots('/old'))
    await flushPromises()
    expect(wrapper.text()).not.toContain('/old')
    expect(wrapper.text()).toContain('/media')
    wrapper.unmount()
  })
})

it('创建自动追加任务时必须选择目录，编辑后能暂停并保留周期', async () => {
  mocks.save.mockResolvedValue({ status: true })
  mocks.config.mockResolvedValue(roots('/media'))
  const wrapper = mount(Drawer, { global: { plugins: [ElementPlus] } })
  await wrapper.vm.open()
  await wrapper.get('#library').trigger('click')
  await wrapper.get('input[value="autoAppend"]').setValue()
  await flushPromises()
  await wrapper.get('#submit').trigger('click')
  expect(mocks.save).not.toHaveBeenCalled()
  await wrapper.get('.el-tree input[type="checkbox"]').setValue(true)
  await wrapper.get('#submit').trigger('click')
  await flushPromises()
  expect(mocks.save).toHaveBeenCalledTimes(1)
  const created = JSON.parse(JSON.stringify(mocks.save.mock.calls[0][0])) as I_cronJobs_info
  expect(created.jobs_type).toBe('autoAppend')
  expect(created.filesBasesIds).toEqual(['library'])
  expect(created.cron_expression).toBe('0 */30 * * * *')
  expect(appendConfig(created.configJsonData).paths).toEqual(['/media'])
  await wrapper.vm.open('edit', { ...created, id: 'job', cron_expression: '0 */5 * * * *' })
  await flushPromises()
  await wrapper.get('.el-switch').trigger('click')
  await wrapper.get('#submit').trigger('click')
  await flushPromises()
  expect(mocks.save).toHaveBeenCalledTimes(2)
  const edited = mocks.save.mock.calls[1][0]
  expect(edited.cron_expression).toBe('0 */5 * * * *')
  expect(appendConfig(edited.configJsonData).paused).toBe(true)
  expect(appendConfig(edited.configJsonData).paths).toEqual(['/media'])
  wrapper.unmount()
})
