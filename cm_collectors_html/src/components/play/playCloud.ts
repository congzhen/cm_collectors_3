import { getFileNameFromPath } from "@/assets/path";
import { getPlayVideoURL } from "@/common/play";
import type { T_VideoPlayMode } from "@/dataType/app.dataType";
import { resourcesDramaSeriesServer } from "@/server/resource.server";
import { accountRequest, accountState, identityKey } from '@/common/accounts';
import { ElMessage } from 'element-plus';

export const playCloudPluginDownloadUrl = window.location.origin + '/video_caller.zip';

let pending: { key: string; signal?: AbortSignal } | undefined;
let lastLaunch = '';
let lastLaunchTime = 0;

export const playCloud = async (dramaSeriesId: string, mode: T_VideoPlayMode, signal?: AbortSignal) => {
  const identity = identityKey();
  const key = JSON.stringify([identity, dramaSeriesId, mode]);
  if (signal?.aborted || (pending?.key === key && !pending.signal?.aborted)) return false;
  // 即使这次点击被去重，也不能让其他分集的旧请求随后启动。
  pending = undefined;
  if (lastLaunch === key && Date.now() - lastLaunchTime < 800) return false;
  const request = { key, signal };
  pending = request;
  const current = () => pending === request && !signal?.aborted && identity === identityKey();
  try {
    const result = await resourcesDramaSeriesServer.infoById(dramaSeriesId);
    if (!current()) return false;
    const src = result?.status && result.data?.src;
    const fileName = src ? getFileNameFromPath(src, false) : 'v';
    const id = encodeURIComponent(dramaSeriesId);
    const path = getPlayVideoURL(id, mode, encodeURIComponent(fileName || 'v'));
    const query = new URLSearchParams({ playCloud: 'true' });
    if (accountState.enabled) {
      try {
        const ticket = await accountRequest<string>(`/auth/media/${id}`, 'POST', {});
        if (!current()) return false;
        if (!ticket?.trim()) throw new Error('未取得云播授权，请重试');
        query.set('mediaKey', ticket);
      } catch (e) {
        if (current()) ElMessage.error((e as Error).message);
        return false;
      }
    }
    const target = window.top || window;
    target.location.href = `cmcollectorsvideoplay://${window.location.origin}${path}?${query}`;
    lastLaunch = key;
    lastLaunchTime = Date.now();
    return true;
  } catch {
    if (current()) ElMessage.error('无法打开云播放器，请确认已安装云播插件');
    return false;
  } finally {
    if (pending === request) pending = undefined;
  }
};

export const playCloudPluginDownload = async () => {
  try {
    // 检查是否有访问父窗口的权限（即是否在 iframe 中）
    let hasParentAccess = false;
    try {
      hasParentAccess = !!(window.top && window.top !== window.self);
    } catch {
      // 如果访问被拒绝（安全错误），则认为在 iframe 中但无访问权限
      hasParentAccess = false;
    }

    if (hasParentAccess) {
      // 在 iframe 中且可以访问父窗口，通过父窗口打开下载
      if (window.top) {
        window.top.location.href = playCloudPluginDownloadUrl;
      } else {
        window.location.href = playCloudPluginDownloadUrl;
      }
    } else {
      // 不在 iframe 中或无法访问父窗口，直接打开下载
      window.location.href = playCloudPluginDownloadUrl;
    }
  } catch (error) {
    console.error('下载插件失败:', error);
    alert('无法下载插件，请检查网络连接或手动下载。');
  }
}
