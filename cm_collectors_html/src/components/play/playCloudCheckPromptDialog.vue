<template>
  <dialogCommon ref="dialogCommonRef" title="云播提示" @submit="handleConfirm" @close="cancelPending" width="500px" :footer="true"
    btnSubmitTitle="确定" btnCloseTitle="取消">
    <div class="play-cloud-check-content">
      <p>即将进行云播，请确保已安装云播插件。</p>
      <p>云播插件下载地址：<a @click="handleDownloadClick">{{ playCloudPluginDownloadUrl }}</a></p>

      <p>新版插件可为 PotPlayer、mpv 和 VLC 自动加载同名或中文外挂字幕。未找到字幕时照常播放。</p>
      <div class="play-cloud-mode">
        <label>云播方式：</label>
        <el-radio-group v-model="playCloudMode" size="small" @change="setPlayCloudMode">
          <el-radio-button label="原始流" value="mp4" />
          <el-radio-button label="m3u8" value="m3u8" />
        </el-radio-group>
      </div>
      <!--
      <div class="play-cloud-check-checkbox">
        <el-checkbox v-model="noPromptChecked" label="不再提示" />
        <el-text type="warning">恢复提示请清理缓存</el-text>
      </div>
      -->
    </div>
  </dialogCommon>
</template>

<script lang="ts" setup>
import { onBeforeUnmount, ref } from 'vue';
import dialogCommon from '../com/dialog/dialog-common.vue';
import { setPlayCloudCheckComplete } from '../../common/play';
import type { T_VideoPlayMode } from '@/dataType/app.dataType';
import { playCloud, playCloudPluginDownload, playCloudPluginDownloadUrl } from './playCloud';
import { appStoreData } from '@/storeData/app.storeData';
import { ElMessage } from 'element-plus';
const store = {
  appStoreData: appStoreData(),
}
// 定义本地存储的键名
const CLOUD_PLAYER_MODE_KEY = 'cloud-player-mode';

const dialogCommonRef = ref<InstanceType<typeof dialogCommon>>();
const noPromptChecked = ref(false);

const dramaSeriesId = ref('');
const callbackFunction = ref<((mode: T_VideoPlayMode) => void) | null>(null);

const playCloudMode = ref<T_VideoPlayMode>('m3u8')

const init = (_dramaSeriesId: string) => {
  dramaSeriesId.value = _dramaSeriesId;
  playCloudMode.value = getPlayCloudMode()
};

let launch = new AbortController();
const cancelPending = () => {
  launch.abort();
  launch = new AbortController();
};
onBeforeUnmount(cancelPending);

const setPlayCloudMode = (mode: T_VideoPlayMode) => {
  cancelPending();
  localStorage.setItem(CLOUD_PLAYER_MODE_KEY, mode)

}
const getPlayCloudMode = (): T_VideoPlayMode => {
  const mode = localStorage.getItem(CLOUD_PLAYER_MODE_KEY)
  if (mode) {
    return mode as T_VideoPlayMode
  }
  return 'm3u8'
}

const handleConfirm = async () => {
  if (noPromptChecked.value) {
    setPlayCloudCheckComplete();
  }
  const id = dramaSeriesId.value;
  const mode = playCloudMode.value;
  const { signal } = launch;
  if (!await playCloud(id, mode, signal) || signal.aborted) return;
  if (callbackFunction.value) {
    callbackFunction.value(mode);
  }
  dialogCommonRef.value?.close();
};

const handleDownloadClick = async (event: Event) => {
  // 阻止默认行为，我们自己处理下载
  event.preventDefault();
  playCloudPluginDownload();
};

const open = (_dramaSeriesId: string, fn?: (mode: T_VideoPlayMode) => void) => {
  if (store.appStoreData.appConfig.closePlayCloud) {
    ElMessage.warning('云播功能未启用');
    return;
  }
  const config = store.appStoreData.appConfig;
  // 跳过弹窗时复用同一播放请求，让 playCloud 合并重复点击。
  if (!config.closePlayCloudDialog || dramaSeriesId.value !== _dramaSeriesId || playCloudMode.value !== config.playCloudMode) {
    cancelPending();
  }
  init(_dramaSeriesId);
  callbackFunction.value = fn ?? null;
  if (config.closePlayCloudDialog) {
    playCloudMode.value = config.playCloudMode
    handleConfirm();
  } else {
    dialogCommonRef.value?.open();
  }


  /*
  if (!playCloudCheck()) {
    dialogCommonRef.value?.open();
  } else {
    if (callbackFunction.value) {
      callbackFunction.value(playCloudMode.value);
    }
  }
  */
};

defineExpose({
  open,
});
</script>

<style scoped>
.play-cloud-check-content {
  line-height: 1.6;
}

.play-cloud-check-content p {
  margin-bottom: 15px;
}

.play-cloud-check-content a {
  color: #409eff;
  text-decoration: underline;
  cursor: pointer;
}

.play-cloud-check-checkbox {
  display: flex;
  gap: 20px;

  .el-checkbox {
    display: block;
    margin-top: 9px;
  }
}

.play-cloud-mode {
  display: flex;
  align-items: center;
  gap: 10px;
}
</style>
