<template>
  <div class="layout-short-video">
    <div class="shortVideoList">
      <div class="shortVideoListWaterfall">
        <el-scrollbar ref="scrollbarRef">
          <Waterfall ref="waterfallRef" :list="dataList_C" :gutter="10" :breakpoints="waterfallBreakpoints_C"
            :img-selector="'src'" class="waterfall-list">
            <template #default="{ item, index }">
              <contentRightClickMenu v-slot="{ displayTitle }" :resource="props.dataList[index]">
                <div class="waterfall-item"
                  :class="{ active: index === currentPlayIndex, ['waterfall-item-' + index]: true, 'duration-adaptive-container': isMobile() }"
                  @click.stop="clickResourceHandle(index)">

                  <ResourceGroupCover :resource="props.dataList[index]" :src="item.src" :title="displayTitle" :fit="fit_C" @load="onImageLoad" />
                  <ResourceQuickStarsPopover :resource="props.dataList[index]" offset-bottom="8px" />
                  <contentVideoDurationBadge :resource="props.dataList[index]" offset-bottom="8px" offset-right="4px"
                    :compact-text="isMobile()" :adaptive-mobile="isMobile()">
                  </contentVideoDurationBadge>

                  <div v-if="!isMobile()" class="play-icon" @click.stop="selectResourcesHandle(item)">
                    <el-icon>
                      <Setting />
                    </el-icon>
                  </div>
                </div>
              </contentRightClickMenu>
            </template>
          </Waterfall>
          <el-backtop class="custom-backtop" target=".shortVideoListWaterfall .el-scrollbar__wrap" :right="20"
            :bottom="20" />
        </el-scrollbar>
      </div>
      <div class="tool" v-if="!isMobile()">
        <el-slider v-model="waterfallColumn" :min="2" :max="8" style="width: 200px;" />
      </div>
    </div>
    <div class="shortVideoPlay" :class="{ 'mobile-layout': isMobile() }">
      <div ref="shortVideoPlayContainerRef" class="shortVideoPlayContainer">
        <videoPlay v-if="!selection?.active.value" ref="videoPlayRef" />
        <div v-if="selection?.active.value" class="management-player-placeholder">正在管理资源，请在资源列表中勾选</div>
      </div>
      <div class="tool">
        <el-button-group v-if="!selection?.active.value" :size="isMobile() ? 'small' : 'default'">
          <el-button icon="ArrowLeft" :disabled="currentPlayIndex == 0" @click="prevHandle()">上一个</el-button>
          <el-button @click="nextHandle()" :disabled="currentPlayIndex >= (dataListWrapper.length - 1)">
            下一个
            <el-icon class="el-icon--right">
              <ArrowRight />
            </el-icon>
          </el-button>
        </el-button-group>
      </div>
    </div>
  </div>
</template>
<script setup lang="ts">
import ResourceQuickStarsPopover from './ResourceQuickStarsPopover.vue';
import { ElMessage } from 'element-plus';
import { Waterfall } from 'vue-waterfall-plugin-next'
import { isMobile } from '@/assets/mobile';
import { getResourceCoverPoster } from '@/common/photo';
import type { I_resource } from '@/dataType/resource.dataType';
import { computed, nextTick, ref, inject, provide, type PropType, onMounted, watch, onBeforeUnmount } from 'vue';
import type { ElScrollbar } from 'element-plus';
import { debounce } from '@/assets/debounce';
import videoPlay from '@/components/play/videoPlay.vue';
import { getPlayVideoURLAndType } from '@/common/play';
import ResourceGroupCover from './ResourceGroupCover.vue';
import contentRightClickMenu from './contentRightClickMenu.vue';
import contentVideoDurationBadge from './contentVideoDurationBadge.vue';
import { appStoreData } from '@/storeData/app.storeData';

import { resourceSelectionKey } from './resourceSelection';
import { resourceGroupKeepOpenKey, resourceGroupPlaybackList, resourceGroupSelectKey } from './resourceGroups';
provide(resourceGroupKeepOpenKey, true);
const selectedGroupResource = ref<I_resource | null>(null);
const selectedFromGroup = ref(false);
provide(resourceGroupSelectKey, resource => selectGroupResource(resource));
const selection = inject(resourceSelectionKey, undefined);
const store = {
  appStoreData: appStoreData(),
}

const localStorage_WaterfallColumn_key = 'layout-short-video-waterfall-column-' + store.appStoreData.currentFilesBases.id;

const props = defineProps({
  dataList: {
    type: Array as PropType<I_resource[]>,
    default: () => [],
  },
})
const emits = defineEmits(['selectResources']);

const scrollbarRef = ref<InstanceType<typeof ElScrollbar>>();
const waterfallRef = ref<InstanceType<typeof Waterfall>>();

// 从本地存储获取保存的值，如果没有则使用默认值3
const waterfallColumn = ref(parseInt(localStorage.getItem(localStorage_WaterfallColumn_key) || '3', 10));


const shortVideoPlayContainerRef = ref<HTMLDivElement>();
const videoPlayRef = ref<InstanceType<typeof videoPlay>>();

const currentPlayIndex = ref(-1);
const currentPlayingDramaSeriesId = ref('');
let sourceRequestVersion = 0;
let resetScrollAfterFilesBaseChange = false;
const dataListWrapper = computed(() => resourceGroupPlaybackList(props.dataList, selectedFromGroup.value ? selectedGroupResource.value : null, store.appStoreData.currentFilesBases.id));

watch(dataListWrapper, () => {
  syncCurrentPlayIndex()
  if (resetScrollAfterFilesBaseChange && dataListWrapper.value.length > 0) {
    resetScrollAfterFilesBaseChange = false;
    resetResourceScroll();
  }
}, { deep: true })

watch(() => store.appStoreData.currentFilesBases.id, () => {
  resetPlaybackForFilesBaseChange();
}, { flush: 'sync' })


watch(currentPlayIndex, (newVal) => {
  if (newVal < 0) return;
  if (!selectedFromGroup.value || dataListWrapper.value[newVal]?.id !== selectedGroupResource.value?.id) scrollToCurrentItem();
  const dramaSeriesId = currentPlayDramaSeriesId_C.value;
  if (dramaSeriesId === currentPlayingDramaSeriesId.value) return;
  setVideoSource(dramaSeriesId);
})

// 监听waterfallColumn变化，保存到本地存储
watch(waterfallColumn, (newVal) => {
  localStorage.setItem(localStorage_WaterfallColumn_key, newVal.toString());
})

const dataList_C = computed(() => {
  return props.dataList.map((item: I_resource) => {
    const src = getResourceCoverPoster(item);
    return {
      ...item,
      src,
    }
  })
});
const fit_C = computed(() => {
  if (store.appStoreData.currentConfigApp.coverImageFit) {
    return store.appStoreData.currentConfigApp.coverImageFit
  }
  return 'cover'
})
const currentPlayDramaSeriesId_C = computed(() => {
  return getResourceDramaSeriesId(currentPlayIndex.value);
});

// 计算动态 breakpoints
const waterfallBreakpoints_C = computed(() => {
  if (isMobile()) {
    return {
      1200: { rowPerView: 3 },
      800: { rowPerView: 2 },
      500: { rowPerView: 1 }
    }
  } else {
    // 可以根据当前列数设置不同的断点
    return {
      9999: { rowPerView: waterfallColumn.value },
    }
  }
});

const syncCurrentPlayIndex = () => {
  if (selection?.active.value) {
    currentPlayIndex.value = -1;
    return;
  }
  if (dataListWrapper.value.length === 0) {
    currentPlayIndex.value = -1;
    return;
  }

  if (currentPlayingDramaSeriesId.value === '') {
    // No active video can mean a deliberately selected member without videos.
    // Keep that selection when durations or page resources refresh.
    currentPlayIndex.value = Math.max(0, dataListWrapper.value.findIndex(resource =>
      resource.id === selectedGroupResource.value?.id));
    return;
  }

  // 翻页仅更新左侧列表。当前视频不在新页面时取消列表高亮，但保持右侧继续播放。
  currentPlayIndex.value = dataListWrapper.value.findIndex(resource =>
    resource.dramaSeries.some(dramaSeries => dramaSeries.id === currentPlayingDramaSeriesId.value)
  );
}

const resetPlaybackForFilesBaseChange = () => {
  // 同库翻页保留播放状态；切库时必须立即隔离旧库的播放器和异步请求。
  sourceRequestVersion++;
  currentPlayingDramaSeriesId.value = '';
  selectedGroupResource.value = null;
  selectedFromGroup.value = false;
  currentPlayIndex.value = -1;
  videoPlayRef.value?.pause();
  resetScrollAfterFilesBaseChange = true;
  resetResourceScroll();
}

const resetResourceScroll = () => {
  nextTick(() => {
    waterfallRef.value?.renderer();
    window.requestAnimationFrame(() => {
      scrollbarRef.value?.setScrollTop(0);
      if (scrollbarRef.value?.wrapRef) scrollbarRef.value.wrapRef.scrollTop = 0;
    });
  });
}

const selectResourcesHandle = (item: I_resource) => {
  emits('selectResources', item)
}

const selectGroupResource = async (resource: I_resource, keepOffPage = true) => {
  const previousRequestVersion = sourceRequestVersion;
  selectedFromGroup.value = keepOffPage;
  selectedGroupResource.value = resource;
  // 等列表同步当前播放索引后，再切换到组内成员；支持连续选择两个页外成员。
  await nextTick();
  if (selectedGroupResource.value?.id !== resource.id || store.appStoreData.currentFilesBases.id !== resource.filesBases_id) return;
  currentPlayIndex.value = dataListWrapper.value.findIndex(item => item.id === resource.id);
  await nextTick();
  if (selectedGroupResource.value?.id !== resource.id || store.appStoreData.currentFilesBases.id !== resource.filesBases_id) return;
  const dramaSeriesId = resource.dramaSeries[0]?.id || '';
  if (!dramaSeriesId) {
    sourceRequestVersion++;
    currentPlayingDramaSeriesId.value = '';
    videoPlayRef.value?.pause();
    return;
  }
  if (previousRequestVersion === sourceRequestVersion && dramaSeriesId !== currentPlayingDramaSeriesId.value) void setVideoSource(dramaSeriesId);
};
const clickResourceHandle = (index: number) => {
  const resource = props.dataList[index];
  if (resource) void selectGroupResource(resource, false);
}

// 图片加载完成事件处理
const onImageLoad = debounce(() => {
  nextTick(() => {
    waterfallRef.value?.renderer();
  });
}, 100);

const setVideoSource = async (dramaSeriesId: string) => {
  if (selection?.active.value) return;
  const vp = videoPlayRef.value;
  if (!vp || dramaSeriesId == '') return;
  currentPlayingDramaSeriesId.value = dramaSeriesId;
  const requestVersion = ++sourceRequestVersion;
  const isPlaying = vp.isPlaying() || false;
  // 异步获取新播放地址期间先停止旧音轨，防止切换后旧声音残留。
  vp.pause();
  const playData = await getPlayVideoURLAndType(dramaSeriesId).catch(() => null);
  if (requestVersion !== sourceRequestVersion) return;
  if (!playData?.playUrl) {
    currentPlayingDramaSeriesId.value = '';
    if (!playData) ElMessage.error('播放地址加载失败，请重试');
    return;
  }
  const { playUrl, playType } = playData;
  const resource = dataListWrapper.value.find((item) =>
    item.dramaSeries.some((dramaSeries) => dramaSeries.id === dramaSeriesId)
  )
  const dramaSeries = resource?.dramaSeries.find((item) => item.id === dramaSeriesId)
  vp.setVideoSource(playUrl, playType, () => {
    if (requestVersion !== sourceRequestVersion) return;
    vp.addTextTrack(
      `/api/video/subtitle/${dramaSeriesId}`,
      '默认字幕',
      'zh',
      true // 设为默认字幕
    )
    if (isPlaying) {
      vp.play();
    }
  }, dramaSeries?.src || resource?.title || '');
}



const setVideoPlaySize = () => {
  const width = shortVideoPlayContainerRef.value?.clientWidth;
  const height = shortVideoPlayContainerRef.value?.clientHeight;
  const controllerHeight = videoPlayRef.value?.getControllerHeight() || 0;
  if (width && height) {
    videoPlayRef.value?.setAspectRatio(width + ':' + (height - controllerHeight));
  }
}

const getResourceDramaSeriesId = (index: number) => {
  if (dataListWrapper.value[index] && dataListWrapper.value[index].dramaSeries.length > 0) {
    return dataListWrapper.value[index].dramaSeries[0].id;
  }
  return '';
}

const selectPlaybackIndex = (index: number) => {
  const resource = dataListWrapper.value[index];
  if (resource) void selectGroupResource(resource, !props.dataList.some(item => item.id === resource.id));
};

const prevHandle = () => {
  if (currentPlayIndex.value <= 0) return;
  selectPlaybackIndex(currentPlayIndex.value - 1);
}
const nextHandle = () => {
  if (currentPlayIndex.value >= (dataListWrapper.value.length - 1)) return;
  selectPlaybackIndex(currentPlayIndex.value + 1);
}

// 滚动到当前选中的项目
const scrollToCurrentItem = () => {
  if (currentPlayIndex.value < 0 || !waterfallRef.value || !scrollbarRef.value) return;

  nextTick(() => {
    const container = scrollbarRef.value?.wrapRef;
    if (!container) return;

    // 通过 Waterfall 组件的 $el 获取所有 item 元素
    //const items = waterfallRef.value?.$el.querySelectorAll('.waterfall-item');

    const items = waterfallRef.value?.$el.getElementsByClassName('waterfall-item-' + currentPlayIndex.value);
    if (!items || items.length === 0) return;
    // 获取第一个匹配的元素（应该只有一个）
    const targetElement = items[0];
    // 获取容器和目标元素的位置信息
    const containerRect = container.getBoundingClientRect();
    const targetRect = targetElement.getBoundingClientRect();
    // 计算目标元素相对于容器的位置
    const containerScrollTop = container.scrollTop;
    const relativeTop = targetRect.top - containerRect.top;

    // 计算需要滚动到的位置，使目标元素居中
    const scrollToPosition = containerScrollTop + relativeTop - (containerRect.height / 2) + (targetRect.height / 2);

    // 平滑滚动到目标位置
    container.scrollTo({
      top: Math.max(0, scrollToPosition),
      behavior: 'smooth'
    });
  });
}

// 键盘事件处理函数
const isInteractiveTarget = (target: EventTarget | null) => {
  if (!(target instanceof Element)) return false;
  return Boolean(
    target.closest(
      [
        'input',
        'textarea',
        'select',
        'button',
        'a',
        'video',
        'audio',
        '[contenteditable="true"]',
        '[role="slider"]',
        '[role="dialog"]',
        '[role="menu"]',
        '.el-dialog',
        '.el-drawer',
        '.el-popper',
      ].join(','),
    ),
  );
};

const hasOpenFloatingLayer = () => {
  return Array.from(
    document.querySelectorAll<HTMLElement>(
      '.el-overlay, .el-popper, .el-message-box',
    ),
  ).some(
    (layer) =>
      layer.getClientRects().length > 0 &&
      getComputedStyle(layer).visibility !== 'hidden',
  );
};

const handleKeyDown = (event: KeyboardEvent) => {
  if (
    selection?.active.value || event.defaultPrevented ||
    event.altKey ||
    event.ctrlKey ||
    event.metaKey ||
    event.shiftKey ||
    isInteractiveTarget(event.target) ||
    hasOpenFloatingLayer()
  ) {
    return;
  }
  if (event.key === 'ArrowUp' || event.key === 'ArrowLeft') {
    event.preventDefault();
    prevHandle();
  } else if (event.key === 'ArrowDown' || event.key === 'ArrowRight') {
    event.preventDefault();
    nextHandle();
  }
};

onMounted(() => {
  syncCurrentPlayIndex();
  nextTick(() => {
    setVideoPlaySize();
  });
  // 添加键盘事件监听
  window.addEventListener('keydown', handleKeyDown);
})
onBeforeUnmount(() => {
  sourceRequestVersion++;
  videoPlayRef.value?.pause();
  // 移除键盘事件监听
  window.removeEventListener('keydown', handleKeyDown);
})

const change = () => {
  nextTick(() => {
    scrollbarRef.value?.setScrollTop(0);
  });

};


defineExpose({ change, });
</script>
<style lang="scss" scoped>
.management-player-placeholder { display: grid; place-items: center; height: 100%; min-height: 120px; color: var(--el-text-color-secondary); font-size: 13px; }
.layout-short-video {
  width: 100%;
  height: 100%;
  overflow: hidden;
  display: flex;

  .shortVideoList {
    flex: 1;
    display: flex;
    flex-direction: column;

    .shortVideoListWaterfall {
      flex: 1;
      overflow: hidden;
    }

    .tool {
      flex-shrink: 0;
      display: flex;
      justify-content: center;
    }

    .waterfall-list {
      background-color: unset;
    }

    .waterfall-item {
      position: relative;
      cursor: pointer;
      border: 2px solid transparent;
      border-radius: 4px;
      transition: border-color 0.3s ease;

      &.duration-adaptive-container {
        container-type: inline-size;
      }

      &.active {
        border-color: #409eff;
        box-shadow: 0 0 8px rgba(64, 158, 255, 0.5);
      }

      &:hover {
        .play-icon {
          display: block;
        }
      }

      .el-image:hover {
        transform: scale(1.01);
      }

      .play-icon {
        position: absolute;
        z-index: 10;
        margin-left: 0.05em;
        margin-top: -1.5em;
        font-size: 3.8em;
        color: #f3f3f3;
        opacity: 0.75;
        display: none;
        cursor: pointer;
      }
    }
  }

  .shortVideoPlay {
    width: 50%;
    padding: 10px;
    flex-shrink: 0;
    display: flex;
    flex-direction: column;

    &.mobile-layout {
      width: 70%;
    }

    .shortVideoPlayContainer {
      flex: 1;
    }

    .tool {
      flex-shrink: 0;
      padding-top: 10px;
      display: flex;
      justify-content: center;
    }
  }
}
</style>
