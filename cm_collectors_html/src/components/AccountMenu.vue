<template>
  <div v-if="accountState.enabled && accountState.identity.authenticated" class="account-menu" :class="{ 'account-menu--compact': compact }">
    <button v-if="!compact && !accountState.identity.guest" class="account-action" type="button" title="修改密码" :disabled="busy" @click="openPasswordDialog"><el-icon><Lock /></el-icon><span>修改密码</span></button>
    <button class="account-action" type="button" title="退出登录" :disabled="busy" @click="exit"><el-icon><SwitchButton /></el-icon><span>{{ busy ? '退出中' : '退出' }}</span></button>
    <el-dialog v-model="passwordDialog" title="修改密码" width="min(440px, 92vw)" append-to-body destroy-on-close :close-on-click-modal="!saving" :close-on-press-escape="!saving" :show-close="!saving" @closed="clearPasswords">
      <el-form label-position="top" @submit.prevent="savePassword">
        <el-form-item label="当前密码"><el-input v-model="currentPassword" aria-label="当前密码" type="password" show-password autocomplete="current-password" :disabled="saving" /></el-form-item>
        <el-form-item label="新密码"><el-input v-model="newPassword" aria-label="新密码" type="password" show-password autocomplete="new-password" placeholder="4–16 个字符" :disabled="saving" /></el-form-item>
        <el-form-item label="确认新密码"><el-input v-model="confirmPassword" aria-label="确认新密码" type="password" show-password autocomplete="new-password" placeholder="再次输入新密码" :disabled="saving" /></el-form-item>
        <p v-if="passwordError" class="password-error" role="alert">{{ passwordError }}</p>
        <p class="password-hint">修改成功后需重新登录，其他设备的登录也会失效。</p>
        <div class="password-actions"><el-button :disabled="saving" @click="passwordDialog = false">取消</el-button><el-button type="primary" native-type="submit" :loading="saving">保存密码</el-button></div>
      </el-form>
    </el-dialog>
  </div>
</template>
<script setup lang="ts">
import { ref } from 'vue'
import { SwitchButton, Lock } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { accountRequest, accountState, logoutAccount } from '@/common/accounts'
defineProps<{ compact?: boolean }>()
const busy = ref(false)
const passwordDialog = ref(false), saving = ref(false)
const currentPassword = ref(''), newPassword = ref(''), confirmPassword = ref(''), passwordError = ref('')
function clearPasswords() { currentPassword.value = ''; newPassword.value = ''; confirmPassword.value = ''; passwordError.value = '' }
function openPasswordDialog() { clearPasswords(); passwordDialog.value = true }
async function savePassword() {
  if (saving.value) return
  passwordError.value = ''
  if (!currentPassword.value) { passwordError.value = '请输入当前密码'; return }
  const length = Array.from(newPassword.value).length
  if (length < 4 || length > 16) { passwordError.value = '新密码需为 4–16 个字符'; return }
  if (newPassword.value !== confirmPassword.value) { passwordError.value = '两次输入的新密码不一致'; return }
  saving.value = true
  try {
    await accountRequest('/auth/password', 'POST', { current: currentPassword.value, password: newPassword.value })
    clearPasswords()
    ElMessage.success('密码已修改，请重新登录')
    window.location.assign('/login')
  } catch (error) { passwordError.value = error instanceof Error ? error.message : '修改失败，请重试' }
  finally { saving.value = false }
}
async function exit() {
  if (busy.value) return
  busy.value = true
  try { await logoutAccount() }
  catch (error) { ElMessage.error(error instanceof Error ? error.message : '退出失败，请重试') }
  finally { busy.value = false }
}
</script>
<style scoped>
.password-error { color:var(--el-color-danger); font-size:13px; }
.password-hint { color:var(--el-text-color-secondary); font-size:13px; line-height:1.6; }
.password-actions { display:flex; justify-content:flex-end; gap:12px; margin-top:24px; }
.password-actions :deep(.el-button + .el-button) { margin-left:0; }
.account-menu { display:flex; align-items:center; gap:2px; flex-shrink:0; }
.account-action { min-width:54px; height:42px; padding:3px 6px; display:flex; flex-direction:column; align-items:center; justify-content:center; gap:2px; border:0; border-radius:5px; color:var(--header-muted, var(--el-text-color-regular)); background:transparent; font:inherit; cursor:pointer; transition:color .16s ease, background-color .16s ease; }
.account-action > .el-icon { font-size:17px; }
.account-action > span { font-size:10px; line-height:13px; white-space:nowrap; }
.account-action:hover, .account-action:focus-visible { color:var(--header-text, var(--el-color-primary)); background:var(--header-panel-hover, var(--el-fill-color-light)); outline:none; }
.account-action:disabled { opacity:.5; cursor:wait; }
.account-menu--compact .account-action { flex-direction:row; gap:5px; min-width:60px; height:40px; padding:0 8px; border-radius:12px; color:var(--mobile-muted, var(--el-text-color-regular)); }
.account-menu--compact .account-action > span { font-size:13px; line-height:20px; }
.account-menu--compact .account-action > .el-icon { font-size:16px; }
</style>
