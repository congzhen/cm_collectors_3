<template>
  <section class="subscriptions" v-loading="loading">
    <el-alert v-if="error" :title="error" type="error" :closable="false" />
    <div class="subscription-toolbar">
      <div><h2>订阅管理 <span v-if="data" class="count">{{ data.subscriptions.length }}</span></h2><p>为不同设备分配文件库，复制地址即可使用。</p></div>
      <div class="toolbar-actions"><el-button :icon="Refresh" @click="load">刷新</el-button><el-button type="primary" :icon="Plus" @click="editSubscription()">新增订阅</el-button></div>
    </div>
    <el-table v-if="data" :data="data.subscriptions" class="subscription-table" empty-text="暂无订阅，点击右上角新增" row-key="id">
      <el-table-column prop="name" label="订阅名称" min-width="150" show-overflow-tooltip />
      <el-table-column label="订阅地址" min-width="440"><template #default="{ row }">
        <div v-if="row.token" class="address-row"><el-input :model-value="address(row.token)" :aria-label="row.name + '订阅地址'" readonly /><el-button :icon="CopyDocument" text @click="copyURL(row.token)">复制</el-button></div>
        <span v-else class="old-address">旧地址未保存，请重置后查看</span>
      </template></el-table-column>
      <el-table-column label="可访问库" min-width="200"><template #default="{ row }"><div class="library-tags"><el-tag v-for="id in row.libraries" :key="id" type="info" effect="plain">{{ libraries.find(lib => lib.id === id)?.name || '已删除的库' }}</el-tag><span v-if="!row.libraries.length" class="old-address">未授权文件库</span></div></template></el-table-column>
      <el-table-column label="状态" width="90"><template #default="{ row }"><el-tag :type="row.disabled ? 'info' : 'success'" effect="light">{{ row.disabled ? '停用' : '启用' }}</el-tag></template></el-table-column>
      <el-table-column label="操作" width="220" align="right"><template #default="{ row }"><el-button link type="primary" @click="editSubscription(row)">编辑</el-button><el-button link @click="resetSubscription(row)">重置地址</el-button><el-button link type="danger" @click="remove('subscriptions', row.id)">删除</el-button></template></el-table-column>
    </el-table>
    <el-text v-if="localAddressHint" class="local-address-hint" type="warning" size="small">{{ localAddressHint }}</el-text>
    <el-dialog v-model="dialog" title="TVBox 订阅" width="min(520px, 94vw)" append-to-body destroy-on-close>
      <el-form label-position="top">
        <el-form-item label="名称"><el-input v-model="form.name" maxlength="80" /></el-form-item>
        <el-form-item label="可访问文件库"><el-select v-model="form.libraries" multiple><el-option v-for="lib in libraries" :key="lib.id" :label="lib.name" :value="lib.id" /></el-select></el-form-item>
        <el-form-item label="停用"><el-switch v-model="form.disabled" /></el-form-item>
      </el-form>
      <p v-if="dialogError" role="alert">{{ dialogError }}</p>
      <template #footer><el-button @click="dialog = false">取消</el-button><el-button type="primary" :loading="busy" @click="saveEntry">保存</el-button></template>
    </el-dialog>
  </section>
</template>
<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Refresh, CopyDocument } from '@element-plus/icons-vue'
import { tvboxSubscriptionURL, tvboxLocalAddressHint } from '@/common/tvbox'
import { accountRequest } from '@/common/accounts'
import { filesBasesStoreData } from '@/storeData/filesBases.storeData'
interface Subscription { id:string; name:string; libraries:string[]; disabled:boolean; token?:string }
const data = ref<{subscriptions:Subscription[];serverPort?:number}>(), loading=ref(false), busy=ref(false), error=ref(''), dialogError=ref(''), dialog=ref(false)
const libraries = computed(() => filesBasesStoreData().filesBases)
const form = reactive<Subscription>({id:'',name:'',libraries:[],disabled:false})
async function load() { loading.value=true; error.value=''; try { data.value=await accountRequest('/accounts') } catch(e) { error.value=(e as Error).message } finally { loading.value=false } }
function editSubscription(row?:Subscription) { Object.assign(form,{id:'',name:'',libraries:[],disabled:false},row); form.libraries=[...(row?.libraries || [])]; dialogError.value=''; dialog.value=true }
async function saveEntry() { busy.value=true; dialogError.value=''; try { const r=await accountRequest<{token?:string}>('/accounts/subscriptions','POST',form); ElMessage.success('订阅地址已更新'); dialog.value=false; await load() } catch(e) { dialogError.value=(e as Error).message } finally { busy.value=false } }
async function resetSubscription(row: Subscription) { try { await ElMessageBox.confirm('重置后旧地址立即失效，使用此地址的设备都需要更新。', '重置订阅地址'); const r = await accountRequest<{token: string}>('/accounts/subscriptions', 'POST', { ...row, reset:true }); ElMessage.success('订阅地址已更新'); await load() } catch (e) { if (e instanceof Error) ElMessage.error(e.message) } }
const address=(token:string)=>tvboxSubscriptionURL(token,data.value?.serverPort)
const localAddressHint=tvboxLocalAddressHint()
async function copyURL(token:string) { try { await navigator.clipboard.writeText(address(token)); ElMessage.success('已复制') } catch { ElMessage.info('请选中地址手动复制') } }
async function remove(_type:string,id:string) { try { await ElMessageBox.confirm('删除后该订阅地址立即失效，确认删除？','删除订阅'); await accountRequest(`/accounts/subscriptions/${id}`,'DELETE');  await load() } catch(e) { if(e instanceof Error) ElMessage.error(e.message) } }
onMounted(load)
</script>
<style scoped>
.subscriptions { padding:20px 0; min-width:0; }
.local-address-hint { display:block; margin-top:6px; line-height:1.6; }
.subscription-toolbar { display:flex; align-items:center; justify-content:space-between; gap:16px; margin-bottom:18px; }
h2 { margin:0; font-size:17px; font-weight:600; display:flex; align-items:center; gap:8px; }
.count { padding:1px 7px; border-radius:5px; background:var(--el-fill-color); color:var(--el-text-color-secondary); font-size:12px; }
p { margin:6px 0 0; color:var(--el-text-color-secondary); font-size:13px; line-height:1.6; }
.toolbar-actions { display:flex; flex-shrink:0; }
.subscription-table { border:1px solid var(--el-border-color-lighter); border-radius:10px; }
.subscription-table :deep(th.el-table__cell) { background:var(--el-fill-color-light); height:42px; font-weight:500; }
.subscription-table :deep(td.el-table__cell) { padding:12px 0; vertical-align:middle; }
.address-row { display:flex; align-items:center; gap:6px; }
.address-row :deep(.el-input__inner) { font-family:Consolas,monospace; font-size:12px; }
.address-row .el-button { flex-shrink:0; }
.library-tags { display:flex; flex-wrap:wrap; gap:6px; }
.old-address { font-size:12px; color:var(--el-text-color-secondary); }
.el-select { width:100%; }
@media(max-width:700px) { .subscription-toolbar { align-items:flex-start; flex-direction:column; } }
</style>
