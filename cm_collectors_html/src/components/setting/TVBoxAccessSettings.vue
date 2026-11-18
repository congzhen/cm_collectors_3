<template>
  <div class="tvbox-access" :class="{ embedded }" v-loading="loading">
    <div class="tvbox-switch">
      <div v-if="!embedded"><h3>TVBox</h3><p>管理电视端访问，修改后立即生效。</p></div>
      <el-switch :model-value="enabled" aria-label="启用 TVBox" active-text="启用 TVBox" :disabled="loading || !!error" :loading="saving" @change="saveEnabled" />
    </div>
    <el-alert v-if="error" :title="error" type="error" :closable="false"><el-button link @click="load">重试</el-button></el-alert>
    <el-alert v-else-if="!loading && !enabled" title="TVBox 已关闭，订阅地址暂不可访问；仍可编辑订阅和推荐。" type="info" :closable="false" />
    <div v-if="management" class="tvbox-addresses">
      <div class="default-heading"><h4>默认地址</h4><el-switch :model-value="management.defaultTVEnabled" aria-label="启用默认地址" active-text="启用默认地址" :loading="savingDefault" :disabled="loading" @change="saveDefault" /></div>
      <p>公开访问全部文件库，关闭后不影响独立订阅。</p>

      <el-input :model-value="defaultURL" aria-label="TVBox 默认地址" readonly><template #append><el-button @click="copy(defaultURL)">复制</el-button></template></el-input>
      <el-text v-if="localAddressHint" class="local-address-hint" type="warning" size="small">{{ localAddressHint }}</el-text>
      <p v-if="!management.defaultTVEnabled">默认地址已停用，可启用此地址或使用带密钥的订阅地址。</p>
      <template v-if="showAddresses"><h4>订阅地址</h4>
      <p v-if="!management.subscriptions.length">暂无订阅，可在 TVBox → 订阅管理中新增。</p>
      <div v-for="item in management.subscriptions" :key="item.id" class="subscription-address">
        <div>{{ item.name }} <el-tag v-if="item.disabled" type="info" size="small">已停用</el-tag></div>
        <el-input v-if="item.token" :model-value="subscriptionURL(item.token)" :aria-label="item.name + '订阅地址'" readonly><template #append><el-button @click="copy(subscriptionURL(item.token))">复制</el-button></template></el-input>
        <p v-else>旧订阅未保存完整密钥，请到订阅管理重置地址后查看。重置会使旧地址失效。</p>
      </div>
      <el-button link type="primary" @click="load">刷新地址</el-button></template>
    </div>
  </div>
</template>
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { appDataServer } from '@/server/app.server'
import { tvboxBaseURL, tvboxSubscriptionURL, tvboxLocalAddressHint } from '@/common/tvbox'
import { accountRequest } from '@/common/accounts'
defineProps<{showAddresses?:boolean;embedded?:boolean}>()
const emit=defineEmits<{changed:[boolean]}>()
const enabled=ref(false),loading=ref(true),saving=ref(false),error=ref('')
const savingDefault=ref(false)
const management=ref<{defaultTVEnabled:boolean;serverPort?:number;settings:{tvManaged:boolean};subscriptions:{id:string;name:string;disabled:boolean;token?:string}[]}>()
const defaultURL=computed(()=>tvboxBaseURL(management.value?.serverPort))
const localAddressHint=tvboxLocalAddressHint()
const subscriptionURL=(token:string)=>tvboxSubscriptionURL(token,management.value?.serverPort)
async function copy(value:string) { try { await navigator.clipboard.writeText(value); ElMessage.success('已复制') } catch { ElMessage.info('请选中地址手动复制') } }
async function load() {
  loading.value=true; error.value=''
  try {
    const r=await appDataServer.getAppConfig(); if(!r.status) throw new Error(r.msg)
    enabled.value=r.data.tvBoxEnabled; emit('changed',enabled.value)
    management.value=await accountRequest('/accounts')
  } catch(e) { error.value=e instanceof Error ? e.message : '读取 TVBox 设置失败' }
  finally { loading.value=false }
}
async function saveEnabled(value:string|number|boolean) {
  if(saving.value) return
  saving.value=true
  try {
    const current=await appDataServer.getAppConfig(); if(!current.status) throw new Error(current.msg)
    const next=value===true
    const result=await appDataServer.setAppConfig({...current.data,tvBoxEnabled:next}); if(!result.status) throw new Error(result.msg)
    enabled.value=next; emit('changed',next)
    ElMessage.success(next ? 'TVBox 已启用' : 'TVBox 已关闭')
  } catch(e) { ElMessage.error(e instanceof Error ? e.message : '保存失败') }
  finally { saving.value=false }
}
async function saveDefault(value:string|number|boolean) {
  if(savingDefault.value || !management.value) return
  savingDefault.value=true
  try { await accountRequest('/accounts/tvbox','PUT',{enabled:value===true}); management.value.defaultTVEnabled=value===true; ElMessage.success('默认地址设置已保存') }
  catch(e) { ElMessage.error(e instanceof Error ? e.message : '保存失败') }
  finally { savingDefault.value=false }
}
onMounted(load)
</script>
<style scoped>
.tvbox-access:not(.embedded) { border:1px solid var(--el-border-color-lighter); border-radius:10px; background:var(--el-bg-color); }
.tvbox-access:not(.embedded) .tvbox-switch { border:0; border-bottom:1px solid var(--el-border-color-extra-light); border-radius:0; }
.tvbox-addresses :deep(.el-input) { max-width:920px; }
.local-address-hint { display:block; max-width:920px; margin-top:6px; line-height:1.6; }
.default-heading { display:flex; flex-wrap:wrap; align-items:center; gap:16px; }
.tvbox-access { flex-shrink:0; min-width:0; width:100%; box-sizing:border-box; }
.tvbox-switch > .el-switch { flex-shrink:0; }
.embedded .tvbox-switch { border:0; border-radius:0; padding:12px 0; justify-content:flex-start; }
.embedded .tvbox-addresses { padding:0 0 16px; }
.tvbox-addresses { min-width:0; overflow-wrap:anywhere; }
.tvbox-switch { display:flex; align-items:center; justify-content:space-between; gap:20px; padding:16px 20px; border:1px solid var(--el-border-color-lighter); border-radius:10px; background:var(--el-bg-color); }
h3 { margin:0 0 6px; font-size:18px; } h4 { margin:16px 0 8px; } p { margin:6px 0; color:var(--el-text-color-secondary); font-size:13px; line-height:1.6; }
.tvbox-addresses { padding:0 20px 16px; } .subscription-address { margin-bottom:14px; } .subscription-address > div:first-child { margin-bottom:6px; }
@media(max-width:600px) { .tvbox-switch { align-items:flex-start; flex-direction:column; gap:12px; } .tvbox-addresses { padding:0 0 12px; } }
</style>
