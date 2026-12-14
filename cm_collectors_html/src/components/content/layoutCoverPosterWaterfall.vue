<template>
  <div class="layout-cover-poster-waterfall">
    <div class="main">
      <el-scrollbar ref="scrollbarRef">
        <Waterfall ref="waterfallRef" :list="dataList_C" :gutter="10" :breakpoints="waterfallBreakpoints"
          :img-selector="'src'" class="waterfall-list">
          <template #default="{ item, index }">
            <contentRightClickMenu v-slot="{ displayTitle }" :resource="props.dataList[index]">
              <div class="waterfall-item" @click="selectResourcesHandle(item)">
                <ResourceGroupCover :resource="props.dataList[index]" :src="item.src" :title="displayTitle" :fit="fit_C" @load="onImageLoad" />
                <ResourceQuickStarsPopover :resource="props.dataList[index]" offset-bottom="8px" />
                <contentVideoDurationBadge :resource="props.dataList[index]" offset-bottom="8px" offset-right="4px">
                </contentVideoDurationBadge>
                <div class="play-icon" @click.stop="playResource(item)">
                  <el-icon>
                    <VideoPlay />
                  </el-icon>
                </div>
              </div>
            </contentRightClickMenu>
          </template>
        </Waterfall>
        <el-backtop class="custom-backtop" target=".layout-cover-poster-waterfall .el-scrollbar__wrap" :right="20"
          :bottom="20" />
      </el-scrollbar>
    </div>
    <div class="tool" v-if="!isMobile()">
      <el-slider v-model="waterfallColumn" :min="1" :max="20" style="width: 200px;" />
    </div>
  </div>
</template>
<script lang="ts" setup>
import ResourceQuickStarsPopover from './ResourceQuickStarsPopover.vue';
import { Waterfall } from 'vue-waterfall-plugin-next'
import 'vue-waterfall-plugin-next/dist/style.css'
import type { I_resource } from '@/dataType/resource.dataType';
import { computed, nextTick, ref, watch, type PropType } from 'vue';
import { getResourceCoverPoster } from '@/common/photo';
import { playResource } from '@/common/play';
import { appStoreData } from '@/storeData/app.storeData';
import { debounce } from '@/assets/debounce';
import type { ElScrollbar } from 'element-plus';
import { isMobile } from '@/assets/mobile';
import contentRightClickMenu from './contentRightClickMenu.vue';
import ResourceGroupCover from './ResourceGroupCover.vue';
import contentVideoDurationBadge from './contentVideoDurationBadge.vue';
const store = {
  appStoreData: appStoreData(),
}
const localStorage_WaterfallColumn_key = 'layout-cover-poster-waterfall-column-' + store.appStoreData.currentFilesBases.id;

const props = defineProps({
  dataList: {
    type: Array as PropType<I_resource[]>,
    default: () => [],
  },
})
const emits = defineEmits(['selectResources']);

const scrollbarRef = ref<InstanceType<typeof ElScrollbar>>();

const waterfallRef = ref<InstanceType<typeof Waterfall>>();
const waterfallColumn = ref(parseInt(localStorage.getItem(localStorage_WaterfallColumn_key) || '8', 10));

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

// 计算动态 breakpoints
const waterfallBreakpoints = computed(() => {
  if (isMobile()) {
    return {
      1200: { rowPerView: 4 },
      800: { rowPerView: 3 },
      500: { rowPerView: 2 }
    }
  } else {
    // 可以根据当前列数设置不同的断点
    return {
      9999: { rowPerView: waterfallColumn.value },
    }
  }

});
const fit_C = computed(() => {
  if (store.appStoreData.currentConfigApp.coverImageFit) {
    return store.appStoreData.currentConfigApp.coverImageFit
  }
  return 'cover'
})
const selectResourcesHandle = (item: I_resource) => {
  emits('selectResources', item)
}

// 图片加载完成事件处理
const onImageLoad = debounce(() => {
  nextTick(() => {
    waterfallRef.value?.renderer();
  });
}, 100);

const change = () => {
  scrollbarRef.value?.setScrollTop(0);
};

defineExpose({ change, });

</script>
<style lang="scss" scoped>
.layout-cover-poster-waterfall {
  width: 100%;
  height: 100%;
  overflow: hidden;
  display: flex;
  flex-direction: column;

  .main {
    flex: 1;
    overflow: hidden;

    .waterfall-list {
      background-color: unset;
    }

    .waterfall-item {
      position: relative;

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

  .tool {
    flex-shrink: 0;
    height: 32px;
    display: flex;
    justify-content: center;
    align-items: center;
  }
}
</style>
