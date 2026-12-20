import { ElMessage } from 'element-plus'
import { hasNativeImageDialog, sendToHostParentAsync } from '@/common/runtimeBridge'

// 在 el-upload 激活 WebView 文件输入框前接管点击，拖放仍交给 el-upload。
export function nativeImagePicker(onSelected: (image: string) => void) {
  let pending = false
  return async (event: MouseEvent | KeyboardEvent) => {
    if (!hasNativeImageDialog()) return
    if ('key' in event && event.key !== 'Enter' && event.key !== ' ') return
    event.preventDefault()
    event.stopPropagation()
    if (pending) return
    pending = true
    try {
      const image = await sendToHostParentAsync('wails.dialog.openImage', {}, 600000)
      if (typeof image === 'string' && image) onSelected(image)
    } catch (error) {
      ElMessage.error(error instanceof Error ? error.message : '选择图片失败')
    } finally {
      pending = false
    }
  }
}
