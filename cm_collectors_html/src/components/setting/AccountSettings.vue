<template>
  <section class="accounts-settings" v-loading="loading">
    <el-alert v-if="error" :title="error" type="error" :closable="false" />
    <div class="page-heading"><div><h2>用户与访问权限</h2><p>管理登录方式、访客访问与用户授权。</p></div><el-button :icon="Refresh" @click="load">刷新</el-button></div>
    <template v-if="data">
      <section class="access-card">
        <div class="section-heading"><div><h3>访问设置</h3><p>按需启用账号登录，统一控制访客可见内容。</p></div><el-tag :type="data.settings.enabled ? 'success' : 'info'" effect="plain">{{ data.settings.enabled ? '用户系统已启用' : '原有访问模式' }}</el-tag></div>
        <div class="access-grid">
          <div class="access-column">
            <div class="switch-line"><div><h4>用户系统</h4><p>开启后，通过账号登录或访客入口进入。</p></div><el-switch v-model="settings.enabled" aria-label="启用用户系统" /></div>
            <el-form v-if="settings.enabled && !data.settings.initialAdminId" label-position="top" class="initial-admin">
              <el-form-item label="初始管理员账号"><el-input v-model="settings.username" maxlength="16" placeholder="4–16 个字符" /></el-form-item>
              <el-form-item label="初始管理员密码"><el-input v-model="settings.password" type="password" show-password placeholder="4–16 个字符" /></el-form-item>
            </el-form>
            <div class="access-note"><el-icon><InfoFilled /></el-icon><span>关闭后继续使用初始管理员的历史、进度和收藏，已有账号、授权及公共设置均保留。</span></div>
          </div>
          <div class="access-column">
            <div class="switch-line"><div><h4>访客访问</h4><p>无需账号，仅可浏览你开放的文件库。</p></div><el-switch v-model="settings.guestEnabled" aria-label="允许访客进入" :disabled="!settings.enabled" /></div>
            <el-form label-position="top" class="guest-form"><el-form-item label="访客可访问库"><el-select v-model="settings.guestLibraries" aria-label="访客可访问库" multiple collapse-tags collapse-tags-tooltip :max-collapse-tags="3" placeholder="选择允许访客访问的文件库" :disabled="!settings.enabled || !settings.guestEnabled"><el-option v-for="lib in libraries" :key="lib.id" :value="lib.id" :label="lib.name" /></el-select></el-form-item></el-form>
          </div>
        </div>
        <div class="access-footer"><span>修改访问设置后需保存生效</span><el-button type="primary" :loading="busy" @click="saveSettings">保存访问设置</el-button></div>
      </section>
      <section class="management-section">
        <div class="section-heading"><div><h3>角色 <span class="count">{{ data.roles.length }}</span></h3><p>按角色分配文件库，统一调整用户的访问范围。</p></div><el-button :icon="Plus" @click="editRole()">新增角色</el-button></div>
        <el-table :data="data.roles" class="management-table" empty-text="暂无角色，点击右上角新增">
          <el-table-column prop="name" label="角色名称" min-width="180" show-overflow-tooltip />
          <el-table-column label="可访问库" min-width="320"><template #default="{ row }"><div class="library-tags"><el-tag v-for="id in row.libraries" :key="id" effect="plain" type="info">{{ libraries.find(lib => lib.id === id)?.name || '已删除的库' }}</el-tag><span v-if="!row.libraries.length" class="muted">未授权文件库</span></div></template></el-table-column>
          <el-table-column label="操作" width="180" align="right"><template #default="{ row }"><el-button link type="primary" @click="editRole(row)">编辑</el-button><el-button link type="danger" @click="remove('roles', row.id)">删除</el-button></template></el-table-column>
        </el-table>
      </section>
      <section class="management-section">
        <div class="section-heading"><div><h3>用户 <span class="count">{{ data.users.length }}</span></h3><p>普通用户仅可浏览和使用个人收藏、观看记录；公共内容由管理员维护。</p></div><el-button type="primary" :icon="Plus" :disabled="!data.settings.initialAdminId" @click="editUser()">新增用户</el-button></div>
        <el-table :data="data.users" class="management-table" empty-text="启用用户系统后可创建用户">
          <el-table-column label="账号" min-width="200"><template #default="{ row }"><div class="user-name"><el-icon><UserFilled /></el-icon><span>{{ row.username }}</span><el-tag v-if="row.id === data.settings.initialAdminId" size="small" effect="plain" type="info">初始管理员</el-tag></div></template></el-table-column>
          <el-table-column label="角色" min-width="140"><template #default="{ row }">{{ row.admin ? '管理员' : data?.roles.find(r => r.id === row.roleId)?.name || '未分配角色' }}</template></el-table-column>
          <el-table-column label="状态" min-width="160"><template #default="{ row }"><el-tag :type="row.disabled ? 'info' : row.mustChangePassword ? 'warning' : 'success'" effect="light">{{ row.disabled ? '已禁用' : row.mustChangePassword ? '待修改密码' : '正常' }}</el-tag></template></el-table-column>
          <el-table-column label="操作" width="220" align="right"><template #default="{ row }"><el-button link type="primary" @click="editUser(row)">编辑 / 重置密码</el-button><el-button link type="danger" :disabled="row.id === data.settings.initialAdminId" @click="remove('users', row.id)">删除</el-button></template></el-table-column>
        </el-table>
      </section>
    </template>
    <el-dialog v-model="dialog" :title="kind === 'users' ? '用户账号' : '角色授权'" width="min(520px, 94vw)" append-to-body destroy-on-close>
      <el-form label-position="top">
        <el-form-item :label="kind === 'users' ? '账号' : '名称'"><el-input v-if="kind === 'users'" v-model="form.username" maxlength="16" placeholder="4–16 个字符" /><el-input v-else v-model="form.name" maxlength="80" /></el-form-item>
        <template v-if="kind === 'users'">
          <el-form-item label="管理员"><el-switch v-model="form.admin" :disabled="form.id === data?.settings.initialAdminId" /></el-form-item>
          <el-form-item v-if="!form.admin" label="角色"><el-select v-model="form.roleId"><el-option v-for="r in data?.roles" :key="r.id" :label="r.name" :value="r.id" /></el-select></el-form-item>
          <el-form-item :label="form.id ? '重置密码（不修改请留空）' : '临时密码'"><el-input v-model="form.password" type="password" show-password autocomplete="new-password" placeholder="4–16 个字符；用户下次登录必须修改" /></el-form-item>
        </template>
        <el-form-item v-else label="可访问文件库"><el-select v-model="form.libraries" multiple><el-option v-for="lib in libraries" :key="lib.id" :label="lib.name" :value="lib.id" /></el-select></el-form-item>
        <el-form-item v-if="kind !== 'roles'" label="停用"><el-switch v-model="form.disabled" :disabled="kind === 'users' && form.id === data?.settings.initialAdminId" /></el-form-item>
      </el-form>
      <p v-if="dialogError" role="alert">{{ dialogError }}</p>
      <template #footer><el-button @click="dialog = false">取消</el-button><el-button type="primary" :loading="busy" @click="saveEntry">保存</el-button></template>
    </el-dialog>
  </section>
</template>
<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { Plus, Refresh, UserFilled, InfoFilled } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { accountRequest } from '@/common/accounts'
import { filesBasesStoreData } from '@/storeData/filesBases.storeData'
interface Role { id: string; name: string; libraries: string[] }
interface User { id: string; username: string; admin: boolean; roleId: string; disabled: boolean; mustChangePassword: boolean }
interface Settings { enabled: boolean; guestEnabled: boolean; guestLibraries: string[]; initialAdminId: string }
interface Management { settings: Settings; users: User[]; roles: Role[] }
const data = ref<Management>(), loading = ref(false), busy = ref(false), error = ref(''), dialogError = ref(''), dialog = ref(false)
const settings = reactive({ enabled: false, guestEnabled: false, guestLibraries: [] as string[], username: '', password: '' })
const libraries = computed(() => filesBasesStoreData().filesBases)
const kind = ref<'users' | 'roles'>('users')
const form = reactive({ id: '', name: '', username: '', admin: false, roleId: '', password: '', disabled: false, libraries: [] as string[] })
async function load() { loading.value = true; error.value = ''; try { data.value = await accountRequest<Management>('/accounts'); Object.assign(settings, data.value.settings, { password: '' }) } catch (e) { error.value = (e as Error).message } finally { loading.value = false } }
async function saveSettings() {
  if (!data.value) return
  const changed = settings.enabled !== data.value.settings.enabled
  if (changed) { try { await ElMessageBox.confirm(settings.enabled ? '开启后需要账号登录或选择访客进入，不影响 TVBox 订阅。继续？' : '关闭后文件库恢复原有访问规则，个人记录使用初始管理员的数据。确认旧模式管理员密码可用后继续。', '切换访问模式') } catch { return } }
  busy.value = true; error.value = ''
  try { await accountRequest('/accounts/settings', 'PUT', { enabled: settings.enabled, guestEnabled: settings.guestEnabled, guestLibraries: settings.guestLibraries, username: settings.username, password: settings.password }); if (changed) { sessionStorage.removeItem('adminToken'); location.assign(settings.enabled ? '/login' : '/'); return }; await load(); ElMessage.success('已保存') }
  catch (e) { error.value = (e as Error).message } finally { busy.value = false }
}
function open(type: typeof kind.value, row?: Partial<typeof form>) { kind.value = type; Object.assign(form, { id:'',name:'',username:'',admin:false,roleId:'',password:'',disabled:false,libraries:[] }, row, { password:'' }); form.libraries = [...(row?.libraries || [])]; dialogError.value = ''; dialog.value = true }
const editRole = (row?: Role) => open('roles', row)
const editUser = (row?: User) => open('users', row)
async function saveEntry() {
  busy.value = true; dialogError.value = ''
  try { await accountRequest(`/accounts/${kind.value}`, 'POST', form); dialog.value = false; await load() }
  catch (e) { dialogError.value = (e as Error).message } finally { busy.value = false }
}
async function remove(type: typeof kind.value, id: string) { try { await ElMessageBox.confirm(type === 'users' ? '删除账号及其历史、进度、个人收藏，不可恢复。公共资源和片段收藏保留。' : '确认删除？', '删除确认'); await accountRequest(`/accounts/${type}/${id}`, 'DELETE'); await load() } catch (e) { if (e instanceof Error) ElMessage.error(e.message) } }
onMounted(load)
</script>
<style scoped>
.accounts-settings { padding:20px; min-width:0; box-sizing:border-box; }
.page-heading,.section-heading { display:flex; align-items:center; justify-content:space-between; gap:20px; }
.page-heading { margin-bottom:20px; }
h2 { margin:0; font-size:20px; font-weight:600; }
h3 { margin:0; font-size:16px; font-weight:600; display:flex; align-items:center; gap:8px; }
h4 { margin:0; font-size:14px; font-weight:550; }
p { margin:6px 0 0; color:var(--el-text-color-secondary); font-size:13px; line-height:1.6; }
.page-heading > .el-button,.section-heading > .el-button { flex-shrink:0; }
.access-card { border:1px solid var(--el-border-color-lighter); border-radius:12px; background:var(--el-bg-color); overflow:hidden; }
.access-card > .section-heading { padding:18px 22px; border-bottom:1px solid var(--el-border-color-extra-light); }
.access-grid { display:grid; grid-template-columns:minmax(0,1fr) minmax(0,1fr); }
.access-column { padding:22px; min-width:0; }
.access-column + .access-column { border-left:1px solid var(--el-border-color-extra-light); }
.switch-line { display:flex; align-items:center; justify-content:space-between; gap:20px; }
.switch-line .el-switch { flex-shrink:0; }
.access-note { display:flex; gap:8px; margin-top:22px; padding:12px; border-radius:8px; background:var(--el-fill-color-light); color:var(--el-text-color-secondary); font-size:12px; line-height:1.7; }
.access-note .el-icon { flex-shrink:0; margin-top:3px; }
.guest-form,.initial-admin { margin-top:20px; }
.guest-form :deep(.el-form-item),.initial-admin :deep(.el-form-item:last-child) { margin-bottom:0; }
.access-footer { display:flex; align-items:center; justify-content:space-between; gap:12px; padding:12px 22px; border-top:1px solid var(--el-border-color-extra-light); background:var(--el-fill-color-lighter); }
.access-footer > span,.muted { color:var(--el-text-color-secondary); font-size:12px; }
.management-section { margin-top:26px; }
.management-section .section-heading { margin-bottom:14px; }
.count { padding:1px 7px; border-radius:5px; background:var(--el-fill-color); color:var(--el-text-color-secondary); font-size:12px; }
.management-table { border:1px solid var(--el-border-color-lighter); border-radius:10px; }
.management-table :deep(th.el-table__cell) { background:var(--el-fill-color-light); height:42px; font-weight:500; }
.management-table :deep(td.el-table__cell) { padding:12px 0; vertical-align:middle; }
.library-tags,.user-name { display:flex; align-items:center; flex-wrap:wrap; gap:7px; }
.user-name > .el-icon { color:var(--el-text-color-placeholder); }
.user-name > span { overflow-wrap:anywhere; }
.el-select,.el-input { width:100%; }
@media(max-width:800px) { .accounts-settings { padding:12px; } .access-grid { grid-template-columns:minmax(0,1fr); } .access-column + .access-column { border-left:0; border-top:1px solid var(--el-border-color-extra-light); } .access-column { padding:16px; } .access-card > .section-heading,.access-footer { padding:14px 16px; } }
@media(max-width:500px) { .section-heading { align-items:flex-start; gap:12px; } .management-section .section-heading { flex-wrap:wrap; } .access-footer { align-items:flex-start; flex-direction:column; } .access-card > .section-heading { flex-wrap:wrap; } }
</style>
