<template>
  <section class="tvbox-settings">
    <TVBoxAccessSettings />
    <el-tabs v-model="active" class="tvbox-tabs">
      <el-tab-pane label="订阅管理" name="subscriptions"><TVBoxSubscriptions /></el-tab-pane>
      <el-tab-pane label="推荐管理" name="recommend"><RecommendSettings v-if="active === 'recommend'" /></el-tab-pane>
    </el-tabs>
  </section>
</template>
<script setup lang="ts">
import { ref } from 'vue'
import TVBoxAccessSettings from './TVBoxAccessSettings.vue'
import TVBoxSubscriptions from './TVBoxSubscriptions.vue'
import RecommendSettings from './tvboxRecommendSetting/tvboxRecommendSetting.vue'
const active=ref('subscriptions')
</script>
<style scoped>
.tvbox-settings { overflow:auto; height:100%; min-height:0; display:flex; flex-direction:column; gap:12px; padding:12px; box-sizing:border-box; }
.tvbox-switch { display:flex; align-items:center; justify-content:space-between; gap:20px; flex-shrink:0; padding:16px 20px; border:1px solid var(--el-border-color-lighter); border-radius:10px; background:var(--el-bg-color); }
h2 { margin:0 0 6px; font-size:18px; } p { margin:0; color:var(--el-text-color-secondary); font-size:13px; }
.tvbox-tabs { flex:1 0 280px; min-height:280px; display:flex; flex-direction:column; }
.tvbox-tabs :deep(> .el-tabs__header) { flex-shrink:0; margin:0; }
.tvbox-tabs :deep(> .el-tabs__content) { flex:1; min-height:0; overflow:hidden; }
.tvbox-tabs :deep(> .el-tabs__content > .el-tab-pane) { height:100%; overflow-y:auto; }
@media(max-width:600px) { .tvbox-switch { align-items:flex-start; flex-direction:column; gap:12px; } }
</style>
