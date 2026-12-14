<template>
  <el-form-item label="扫描目录（含子目录）" v-loading="loading">
    <el-text v-if="!library" type="info">请先选择文件库</el-text>
    <el-alert v-else-if="error" type="warning" :closable="false" :title="error" />
    <el-tree v-else-if="roots.length" :key="library" class="directory-tree" :data="roots"
      lazy :load="loadChildren" :expand-on-click-node="false" node-key="path">
      <template #default="{ data }">
        <el-checkbox :model-value="config.paths.includes(data.path)" @change="toggle(data.path, $event === true)" :title="data.path" @click.stop>{{ data.label }}</el-checkbox>
      </template>
    </el-tree>
    <div class="selection" v-if="config.paths.length">
      <el-tag v-for="path in config.paths" :key="path" closable @close="config.paths = config.paths.filter(p => p !== path)">{{ path }}</el-tag>
    </div>
  </el-form-item>
  <el-form-item label="执行周期">
    <el-select v-model="period">
      <el-option v-for="[value, label] in appendPeriods" :key="value" :value="value" :label="label" />
    </el-select>
  </el-form-item>
  <el-form-item label="暂停任务">
    <el-switch v-model="config.paused" />
  </el-form-item>
  <el-collapse>
    <el-collapse-item title="高级设置">
      <el-form-item label="文件稳定观察时间（秒）">
        <el-input-number v-model="config.stableSeconds" :min="10" :max="600" :precision="0" />
      </el-form-item>
      <el-form-item label="每轮最多尝试导入的文件数">
        <el-input-number v-model="config.maxItems" :min="1" :max="10000" :precision="0" />
      </el-form-item>
      <el-text>沿用文件库的剧集合并设置，新分集追加到末尾。多个资源都能匹配时跳过并记录原因。</el-text>
    </el-collapse-item>
  </el-collapse>
  <el-alert v-if="hasImport" class="notice" type="warning" :closable="false"
    title="此库已有普通导入任务。请检查其覆盖设置，避免重复扫描。" />
  <el-alert class="notice" type="info" :closable="false" show-icon
    title="首次执行会导入所选目录内所有未入库视频。仅删除库中记录、保留原文件时会再次导入。移动或改名可能产生重复记录。"/>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { ElMessage, type LoadFunction } from 'element-plus'
import { filesBasesServer } from '@/server/filesBases.server'
import { E_config_type } from '@/dataType/config.dataType'
import request from '@/assets/request'
import type { I_sfm_FileEntry } from '@/components/serverFileManagement/com/dataType'
import { appendPeriods, type AppendConfig } from './autoAppend'

const props = defineProps<{ library: string; hasImport: boolean }>()
const config = defineModel<AppendConfig>({ required: true })
const period = defineModel<string>('period', { required: true })
function toggle(path: string, selected: boolean) {
  const paths = config.value.paths.filter(p => p !== path)
  if (selected) paths.push(path)
  config.value.paths = paths
}
const roots = ref<{ path: string; label: string }[]>([])
const loading = ref(false)
const error = ref('')
watch(() => props.library, async (id, _, onCleanup) => {
  let active = true
  onCleanup(() => { active = false })
  roots.value = []
  error.value = ''
  loading.value = !!id
  if (!id) return
  try {
    const result = await filesBasesServer.getConfigById(id, E_config_type.importScanDisk)
    if (!active) return
    if (!result.status) throw new Error(result.msg)
    const paths: string[] = JSON.parse(result.data || '{}').scanDiskPaths || []
    roots.value = [...new Set(paths)].map(path => ({ path, label: path }))
    if (!paths.length) error.value = '请先在本库的磁盘扫描导入中保存扫描目录'
  } catch (e) {
    if (active) error.value = String(e)
  } finally {
    if (active) loading.value = false
  }
}, { immediate: true })

const loadChildren: LoadFunction = async (node, resolve, reject) => {
  if (!node.level) return resolve(roots.value)
  try {
    const result = await request<I_sfm_FileEntry[]>({ url: '/sfm/pathDir', method: 'post', data: { path: node.data.path }, timeout: 10000 })
    if (!result.status) throw new Error(result.msg)
    resolve((result.data || []).filter(f => f.is_dir && !f.name.startsWith('.')).map(f => ({ label: f.name, path: f.path })))
  } catch (e) {
    reject()
    ElMessage.error(String(e))
  }
}
</script>

<style scoped>
.directory-tree { width: 100%; max-height: 220px; overflow: auto; }
.selection { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 8px; max-width: 100%; }
.selection .el-tag { white-space: normal; overflow-wrap: anywhere; height: auto; padding-block: 5px; }
.notice { margin-top: 12px; }
</style>
