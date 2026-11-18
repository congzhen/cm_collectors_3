<template>
  <div class="mobile-view" :class="{ 'mobile-view--bright': isBrightTheme }" v-loading="loading">
    <header class="mobile-toolbar">
      <div class="mobile-toolbar-row mobile-database-row">
        <el-select v-model="selectedDataBaseId" class="mobile-database-select" aria-label="选择资源库"
          @change="changeDataBase">
          <template #prefix><el-icon><Collection /></el-icon></template>
          <el-option v-for="filesBase in store.filesBasesStoreData.filesBasesStatus" :key="filesBase.id"
            :label="filesBase.name" :value="filesBase.id" />
        </el-select>
        <el-button class="mobile-desktop-button" @click="switchToDesktop">
          <el-icon><Monitor /></el-icon>
          <span>桌面版</span>
        </el-button>
        <el-dropdown v-if="shellSettingsAvailable" trigger="click" @command="openShellSettings">
          <el-button class="mobile-more-button" aria-label="更多" title="更多"><el-icon><More /></el-icon></el-button>
          <template #dropdown><el-dropdown-menu>
            <el-dropdown-item command="server">服务器</el-dropdown-item>
          </el-dropdown-menu></template>
        </el-dropdown>
        <button class="mobile-theme-button" type="button" :aria-label="themeToggleTitle" :title="themeToggleTitle" :disabled="isThemeSwitching" @click="toggleTheme"><el-icon><Moon v-if="isBrightTheme" /><Sunny v-else /></el-icon></button>
        <AccountMenu compact />
      </div>

      <div class="mobile-toolbar-row mobile-search-row">
        <el-input v-model="searchText" class="mobile-search-input" clearable placeholder="搜索资源、标签、演员…"
          aria-label="搜索资源" @keyup.enter="applySearch" @clear="applySearch">
          <template #prefix><el-icon><Search /></el-icon></template>
        </el-input>
        <el-button class="mobile-moments-button" @click="router.push('/moments')"><el-icon><VideoPlay /></el-icon><span>片段</span></el-button>
        <el-button class="mobile-filter-button" :class="{ active: activeFilterCount > 0 }"
          aria-label="筛选" title="筛选" :aria-expanded="filterDrawerVisible"
          @click="filterDrawerVisible = true">
          <el-icon><Filter /></el-icon>
          <span v-if="activeFilterCount > 0" class="mobile-filter-count">{{ activeFilterCount }}</span>
        </el-button>
      </div>
    </header>

    <main ref="contentScrollerRef" class="mobile-content" @scroll.passive="scheduleSaveList"
      :class="{ 'mobile-content--short-video': isShortVideoMode }">
      <MobileResourceLayout :data-list="dataList" :mode="resourceShowMode"
        @select-resource="selectResourceHandle" />
    </main>

    <footer class="mobile-pagination" aria-label="资源分页">
      <el-button class="mobile-page-button" circle :disabled="currentPage <= 1" aria-label="上一页"
        @click="prevPage">
        <el-icon><ArrowLeft /></el-icon>
      </el-button>
      <div class="mobile-page-status">
        <strong>{{ currentPage }}</strong>
        <span>/ {{ totalPages }}</span>
      </div>
      <el-button class="mobile-page-button" circle :disabled="currentPage >= totalPages" aria-label="下一页"
        @click="nextPage">
        <el-icon><ArrowRight /></el-icon>
      </el-button>
      <span class="mobile-total-count">共 {{ dataCount }} 项</span>
    </footer>

    <el-drawer v-model="filterDrawerVisible" title="筛选" direction="rtl" size="88%" append-to-body
      class="mobile-filter-drawer">
      <TagView :show-modern-header="false" />
      <template #footer>
        <div class="mobile-filter-actions">
          <el-button @click="clearFilters">清除筛选</el-button>
          <el-button type="primary" @click="filterDrawerVisible = false">查看结果</el-button>
        </div>
      </template>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, onActivated, onDeactivated, nextTick, ref, watch } from 'vue'
import { ArrowLeft, ArrowRight, Collection, Filter, Monitor, More, Search, VideoPlay, Moon, Sunny } from '@element-plus/icons-vue'
import { useTheme } from '@/common/theme'
import { onBeforeRouteLeave, useRouter } from 'vue-router'
import { useMobileShellSettings } from '@/common/mobileShell'
import MobileResourceLayout from '@/components/mobile/MobileResourceLayout.vue'
import AccountMenu from '@/components/AccountMenu.vue'
import TagView from './TagView.vue'
import { appStoreData } from '@/storeData/app.storeData'
import { filesBasesStoreData } from '@/storeData/filesBases.storeData'
import { searchStoreData } from '@/storeData/search.storeData'
import type { I_resource } from '@/dataType/resource.dataType'
import type { T_resourcesShowMode } from '@/dataType/app.dataType'
import { resourceServer } from '@/server/resource.server'
import { debounce } from '@/assets/debounce'
import { ElMessage } from 'element-plus'
import { playResource } from '@/common/play'
import { goToMobileOrPC, setMobileShow } from '@/assets/mobile'
import { E_searchSort } from '@/dataType/search.dataType'
import { readMobileSession, saveMobileSession } from '@/common/mobileSession'

const router = useRouter()
const store = {
  appStoreData: appStoreData(),
  searchStoreData: searchStoreData(),
  filesBasesStoreData: filesBasesStoreData(),
}

let fetchCount = true
const { available: shellSettingsAvailable, openSettings: openShellSettings } = useMobileShellSettings()
let durationRefreshTimer: number | undefined
let dataListRequestVersion = 0
let randomSeed = ''

const loading = ref(false)
const dataList = ref<I_resource[]>([])
const dataCount = ref(0)
const currentPage = ref(1)
const normalizedPageSize = () => Math.max(1, Number(store.appStoreData.currentConfigApp.pageLimit) || 20)
const pageSize = ref(normalizedPageSize())
const selectedDataBaseId = ref(store.appStoreData.currentFilesBases.id)
const searchText = ref(store.searchStoreData.searchData.searchTextSlc.join(' '))
const filterDrawerVisible = ref(false)
const contentScrollerRef = ref<HTMLElement>()
let saveListTimer: number | undefined
let listActive = true
const searchKey = () => JSON.stringify(store.searchStoreData.searchData)
const restoredList = readMobileSession().list
let pendingScroll: number | null = null
if (restoredList?.filesBasesId === selectedDataBaseId.value && restoredList.searchKey === searchKey()
  && restoredList.pageSize === pageSize.value) {
  currentPage.value = Math.max(1, Math.floor(restoredList.page) || 1)
  randomSeed = restoredList.randomSeed || ''
  searchText.value = restoredList.searchText || searchText.value
  pendingScroll = Math.max(0, restoredList.scrollTop || 0)
}
const saveList = () => {
  window.clearTimeout(saveListTimer)
  if (!listActive) return
  saveMobileSession({ list: {
    filesBasesId: selectedDataBaseId.value, searchKey: searchKey(), page: currentPage.value,
    pageSize: pageSize.value, scrollTop: pendingScroll ?? contentScrollerRef.value?.scrollTop ?? 0,
    randomSeed, searchText: searchText.value,
  } })
}
const scheduleSaveList = () => {
  window.clearTimeout(saveListTimer)
  saveListTimer = window.setTimeout(saveList, 200)
}
watch([currentPage, searchText], scheduleSaveList)

const { isBrightTheme, themeToggleTitle, isThemeSwitching, toggleTheme } = useTheme()
const resourceShowMode = computed<T_resourcesShowMode>(() =>
  store.appStoreData.currentConfigApp.resourcesShowMode || 'coverPoster'
)
const isShortVideoMode = computed(() => [
  'coverPosterMosaicShortVideo',
  'shortVideo',
  'shortVideoTopBottom',
].includes(resourceShowMode.value))
const totalPages = computed(() => Math.max(1, Math.ceil(dataCount.value / pageSize.value)))
const activeFilterCount = computed(() => {
  const searchData = store.searchStoreData.searchData
  const fixedGroups = [
    searchData.country,
    searchData.definition,
    searchData.videoCodec,
    searchData.year,
    searchData.star,
    searchData.performer,
    searchData.cup,
  ]
  const fixedCount = fixedGroups.reduce((total, group) => total + group.options.length, 0)
  const tagCount = Object.values(searchData.tag)
    .reduce((total, group) => total + group.options.length, 0)
  return fixedCount + tagCount
})

watch(
  () => store.appStoreData.currentFilesBases.id,
  (id) => {
    selectedDataBaseId.value = id
    dataListRequestVersion++
    randomSeed = ''
    window.clearTimeout(durationRefreshTimer)
    dataList.value = []
    dataCount.value = 0
  },
  { flush: 'sync' },
)

watch(
  () => store.searchStoreData.searchData,
  () => {
    randomSeed = store.searchStoreData.searchData.sort === E_searchSort.Random ? createRandomSeed() : ''
    fetchCount = true
    currentPage.value = 1
    pendingScroll = null
    getDataList(scrollContentToTop)
  },
  { deep: true },
)

const createRandomSeed = () => `${Date.now().toString(36)}-${Math.random().toString(36).slice(2)}`

const currentRandomSeed = () => {
  if (store.searchStoreData.searchData.sort !== E_searchSort.Random) return ''
  if (!randomSeed) randomSeed = createRandomSeed()
  return randomSeed
}

const executeGetDataList = debounce(async (requestVersion: number, callback: () => void) => {
  const filesBasesId = store.appStoreData.currentFilesBases.id
  const shouldFetchCount = fetchCount
  try {
    loading.value = true
    const result = await resourceServer.dataList(
      filesBasesId,
      shouldFetchCount,
      currentPage.value,
      pageSize.value,
      store.searchStoreData.searchData,
      currentRandomSeed(),
    )
    if (requestVersion !== dataListRequestVersion || filesBasesId !== store.appStoreData.currentFilesBases.id) return
    if (result && result.status) {
      dataList.value = result.data.dataList
      if (shouldFetchCount) {
        dataCount.value = result.data.total
        fetchCount = false
      }
      scheduleDurationRefresh()
      if (currentPage.value > totalPages.value) {
        currentPage.value = totalPages.value
        getDataList(scrollContentToTop)
        return
      }
      callback()
      await restoreListScroll()
      scheduleSaveList()
    } else {
      ElMessage.error(result?.msg || '资源加载失败')
    }
  } catch (error) {
    console.error(error)
    ElMessage.error('资源加载失败')
  } finally {
    if (requestVersion === dataListRequestVersion) loading.value = false
  }
}, 200)

const getDataList = (callback: () => void = () => undefined) => {
  const requestVersion = ++dataListRequestVersion
  executeGetDataList(requestVersion, callback)
}

const scheduleDurationRefresh = () => {
  if (!store.appStoreData.currentConfigApp.showVideoDuration) return
  window.clearTimeout(durationRefreshTimer)
  const requestVersion = dataListRequestVersion
  const filesBasesId = store.appStoreData.currentFilesBases.id
  durationRefreshTimer = window.setTimeout(async () => {
    if (requestVersion !== dataListRequestVersion || filesBasesId !== store.appStoreData.currentFilesBases.id) return
    const result = await resourceServer.dataList(
      filesBasesId,
      false,
      currentPage.value,
      pageSize.value,
      store.searchStoreData.searchData,
      currentRandomSeed(),
    )
    if (requestVersion === dataListRequestVersion
      && filesBasesId === store.appStoreData.currentFilesBases.id
      && result?.status) {
      dataList.value = result.data.dataList
    }
  }, 2500)
}

const restoreListScroll = async () => {
  await nextTick()
  if (!listActive || pendingScroll === null || !dataList.value.length || !contentScrollerRef.value) return
  contentScrollerRef.value.scrollTop = pendingScroll
  pendingScroll = null
}
const scrollContentToTop = () => {
  pendingScroll = null
  contentScrollerRef.value?.scrollTo({ top: 0, behavior: 'smooth' })
}

const prevPage = () => {
  if (currentPage.value <= 1) return
  currentPage.value--
  getDataList(scrollContentToTop)
}

const nextPage = () => {
  if (currentPage.value >= totalPages.value) return
  currentPage.value++
  getDataList(scrollContentToTop)
}

const selectResourceHandle = (resource: I_resource) => {
  saveList()
  return playResource(resource)
}

let filesBaseSelectionSerial = 0
const changeDataBase = async (selectedId: string) => {
  if (!selectedId) return
  const serial = ++filesBaseSelectionSerial
  loading.value = true
  try {
    const result = await store.appStoreData.initCurrentFilesBases(selectedId)
    if (serial !== filesBaseSelectionSerial || result?.stale) return
    if (result && !result.status) {
      selectedDataBaseId.value = store.appStoreData.currentFilesBases.id
      ElMessage.error(result.message)
      return
    }
    store.searchStoreData.init()
    searchText.value = ''
    fetchCount = true
    currentPage.value = 1
    pageSize.value = normalizedPageSize()
    getDataList(scrollContentToTop)
  } finally {
    if (serial === filesBaseSelectionSerial) loading.value = false
  }
}

const applySearch = () => {
  const text = searchText.value.trim()
  const nextValue = text ? [text] : []
  if (JSON.stringify(nextValue) === JSON.stringify(store.searchStoreData.searchData.searchTextSlc)) return
  store.searchStoreData.searchData.searchTextSlc = nextValue
}

const clearFilters = () => {
  store.searchStoreData.clear()
  searchText.value = ''
}

const switchToDesktop = () => {
  setMobileShow(true)
  goToMobileOrPC()
}

const onListHidden = () => { if (document.hidden) saveList() }
onBeforeRouteLeave(() => {
  // DOM 移出 KeepAlive 前保存；移出后读取 scrollTop 可能已变为 0。
  pendingScroll = pendingScroll ?? contentScrollerRef.value?.scrollTop ?? 0
  saveList()
  listActive = false
  window.clearTimeout(saveListTimer)
})
onMounted(() => getDataList())
onActivated(() => {
  listActive = true
  void restoreListScroll()
  document.addEventListener('visibilitychange', onListHidden)
  window.addEventListener('pagehide', saveList)
})
onDeactivated(() => {
  listActive = false
  document.removeEventListener('visibilitychange', onListHidden)
  window.removeEventListener('pagehide', saveList)
})

onBeforeUnmount(() => {
  saveList()
  document.removeEventListener('visibilitychange', onListHidden)
  window.removeEventListener('pagehide', saveList)
  dataListRequestVersion++
  window.clearTimeout(durationRefreshTimer)
})
</script>

<style scoped lang="scss">
.mobile-view {
  --mobile-bg: #121619;
  --mobile-surface: #1b2024;
  --mobile-surface-raised: #242a2f;
  --mobile-border: rgba(255, 255, 255, 0.11);
  --mobile-text: #edf1f3;
  --mobile-muted: #9ba5ab;
  --mobile-accent: #27bfc1;
  width: calc(100% + 10px);
  height: calc(100% + 10px);
  margin: -5px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  color: var(--mobile-text);
  background: var(--mobile-bg);
}

.mobile-view--bright {
  --mobile-bg: #f5f7f8;
  --mobile-surface: #ffffff;
  --mobile-surface-raised: #f3f6f7;
  --mobile-border: #dce3e7;
  --mobile-text: #23323b;
  --mobile-muted: #75838c;
  --mobile-accent: #159fa3;
}

.mobile-toolbar {
  z-index: 2;
  flex: 0 0 auto;
  display: grid;
  gap: 10px;
  padding: calc(8px + env(safe-area-inset-top)) 12px 12px;
  background: var(--mobile-bg);
  border-bottom: 1px solid var(--mobile-border);
}

.mobile-toolbar-row {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.mobile-database-select,
.mobile-search-input {
  min-width: 0;
  flex: 1;
}

.mobile-desktop-button,
.mobile-moments-button,
.mobile-more-button,
.mobile-filter-button {
  flex: 0 0 auto;
  height: 40px;
  margin: 0;
  padding: 0 12px;
  border-radius: 12px;
  font-size: 13px;
  color: var(--mobile-text);
  background: var(--mobile-surface);
  border-color: transparent;
  :deep(> span) { gap: 5px; }
  .el-icon { font-size: 16px; }
}

.mobile-desktop-button { color: var(--mobile-muted); background: transparent; }
.mobile-theme-button { flex:0 0 36px; height:40px; display:grid; place-items:center; border:0; border-radius:12px; color:var(--mobile-muted); background:transparent; font-size:17px; cursor:pointer; }
.mobile-theme-button:focus-visible { outline:2px solid var(--mobile-accent); }
.mobile-more-button { width: 40px; padding: 0; color: var(--mobile-muted); background: transparent; }
.mobile-moments-button { color: var(--mobile-accent); background: color-mix(in srgb, var(--mobile-accent) 9%, var(--mobile-bg)); }
.mobile-filter-button { position: relative; width: 40px; padding: 0; }
.mobile-toolbar .el-button:focus-visible { outline: 2px solid var(--mobile-accent); outline-offset: 2px; }

.mobile-filter-button.active {
  color: var(--mobile-accent);
  border-color: color-mix(in srgb, var(--mobile-accent) 65%, transparent);
  background: color-mix(in srgb, var(--mobile-accent) 12%, var(--mobile-surface));
}

.mobile-filter-count {
  position: absolute;
  top: -4px;
  right: -4px;
  display: inline-grid;
  min-width: 18px;
  height: 18px;
  place-items: center;
  padding: 0 5px;
  margin-left: 1px;
  color: #07383a;
  font-size: 11px;
  font-weight: 700;
  line-height: 18px;
  background: var(--mobile-accent);
  border-radius: 9px;
}

.mobile-content {
  min-height: 0;
  flex: 1;
  overflow: auto;
  padding: 12px;
  overscroll-behavior: contain;
  scrollbar-width: none;
  -webkit-overflow-scrolling: touch;
}

.mobile-content::-webkit-scrollbar {
  display: none;
}

.mobile-content--short-video {
  overflow: hidden;
  padding: 8px 10px;

  :deep(.mobile-resource-layout) {
    height: 100%;
    min-height: 0;
  }
}

.mobile-pagination {
  flex: 0 0 auto;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  min-height: 48px;
  padding: 6px 12px calc(6px + env(safe-area-inset-bottom));
  background: var(--mobile-surface);
  border-top: 1px solid var(--mobile-border);
}

.mobile-page-button {
  color: var(--mobile-text);
  background: var(--mobile-surface-raised);
  border-color: var(--mobile-border);
}

.mobile-page-status {
  display: flex;
  align-items: baseline;
  gap: 4px;
  min-width: 58px;
  justify-content: center;

  strong {
    color: var(--mobile-accent);
    font-size: 16px;
  }

  span {
    color: var(--mobile-muted);
    font-size: 12px;
  }
}

.mobile-total-count {
  position: absolute;
  right: 12px;
  color: var(--mobile-muted);
  font-size: 11px;
}

:deep(.mobile-database-select .el-select__wrapper),
:deep(.mobile-search-input .el-input__wrapper) {
  min-height: 40px;
  border-radius: 12px;
  color: var(--mobile-text);
  background: var(--mobile-surface);
  box-shadow: none;
}

:deep(.mobile-database-select .el-select__wrapper) { padding-inline: 0 8px; background: transparent; }
:deep(.mobile-database-select .el-select__prefix) { color: var(--mobile-accent); font-size: 18px; }
:deep(.mobile-database-select .el-select__selected-item) { font-size: 17px; font-weight: 600; }
:deep(.mobile-search-input .el-input__wrapper.is-focus) { box-shadow: 0 0 0 1px var(--mobile-accent) inset; }

:deep(.mobile-database-select .el-select__selected-item),
:deep(.mobile-search-input .el-input__inner) {
  color: var(--mobile-text);
}

:deep(.mobile-search-input .el-input__inner::placeholder) {
  color: var(--mobile-muted);
}

:global(.mobile-filter-drawer) {
  --el-drawer-bg-color: #1b2024;
  --el-text-color-primary: #edf1f3;
  --el-border-color-lighter: rgba(255, 255, 255, 0.11);
}

:global(.bright .mobile-filter-drawer) {
  --el-drawer-bg-color: #ffffff;
  --el-text-color-primary: #23323b;
  --el-border-color-lighter: #dce3e7;
}

:global(.mobile-filter-drawer .el-drawer__header) {
  padding: calc(15px + env(safe-area-inset-top)) 16px 12px;
  margin: 0;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

:global(.mobile-filter-drawer .el-drawer__body) {
  padding: 0;
  overflow: hidden;
}

:global(.mobile-filter-drawer .el-drawer__footer) {
  padding: 10px 12px calc(10px + env(safe-area-inset-bottom));
  border-top: 1px solid var(--el-border-color-lighter);
}

:global(.mobile-filter-drawer .tag-container) {
  position: relative !important;
  left: auto !important;
  width: 100% !important;
  height: 100% !important;
  margin: 0 !important;
  border: 0 !important;
  border-radius: 0 !important;
  box-shadow: none !important;
}

:global(.mobile-filter-drawer .tag-container .arrow) {
  display: none !important;
}

.mobile-filter-actions {
  display: grid;
  grid-template-columns: 1fr 1.4fr;
  gap: 8px;

  .el-button {
    width: 100%;
    margin: 0;
  }
}

@media (max-width: 360px) {
  .mobile-total-count {
    display: none;
  }

  .mobile-desktop-button { padding-inline: 8px; }
  .mobile-moments-button { padding-inline: 9px; }
}
</style>
