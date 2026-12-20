import { expect, it, vi } from 'vitest'
import { nativeImagePicker } from '../imagePicker'
import { hasNativeImageDialog, sendToHostParentAsync } from '@/common/runtimeBridge'

vi.mock('@/common/runtimeBridge', () => ({
  hasNativeImageDialog: vi.fn(),
  sendToHostParentAsync: vi.fn(),
}))
vi.mock('element-plus', () => ({ ElMessage: { error: vi.fn() } }))

const click = () => new MouseEvent('click', { cancelable: true })

it('浏览器和旧客户端保留默认上传行为', async () => {
  vi.mocked(hasNativeImageDialog).mockReturnValue(false)
  const event = click()
  await nativeImagePicker(vi.fn())(event)
  expect(event.defaultPrevented).toBe(false)
  expect(sendToHostParentAsync).not.toHaveBeenCalled()
})

it('桌面端拦截默认选图，取消后可重选且只提交一次', async () => {
  vi.mocked(hasNativeImageDialog).mockReturnValue(true)
  const image = 'data:image/png;base64,AAAA'
  vi.mocked(sendToHostParentAsync).mockResolvedValueOnce('').mockResolvedValueOnce(image)
  const selected = vi.fn()
  const pick = nativeImagePicker(selected)
  const event = click()
  await Promise.all([pick(event), pick(click())])
  expect(event.defaultPrevented).toBe(true)
  expect(sendToHostParentAsync).toHaveBeenCalledTimes(1)
  expect(selected).not.toHaveBeenCalled()
  await pick(new KeyboardEvent('keydown', { key: 'Enter' }))
  expect(selected).toHaveBeenCalledExactlyOnceWith(image)
})
