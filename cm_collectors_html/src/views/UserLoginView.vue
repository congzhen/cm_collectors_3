<template>
  <main class="account-login" :class="{ 'login-dark': dark }">
    <aside class="login-showcase" aria-label="私人媒体文件库">
      <img class="showcase-art" :src="showcase" alt="" />
      <div class="brand"><img src="/icon32.png" alt="" /><span>CM File Collectors</span></div>
      <div class="showcase-copy"><span class="eyebrow">YOUR PERSONAL COLLECTION</span><h2>收藏热爱，<br />随时重温。</h2><p>让每一份收藏，都有自己的位置。</p></div>
      <span class="showcase-footer">属于你的私人文件库</span>
    </aside>
    <section class="login-panel" aria-label="账号登录">
      <div class="mobile-brand brand"><img src="/icon32.png" alt="" /><span>CM File Collectors</span></div>
      <button class="theme-toggle" type="button" :aria-label="dark ? '切换为明亮主题' : '切换为暗黑主题'" :title="dark ? '切换为明亮主题' : '切换为暗黑主题'" @click="dark = !dark"><el-icon><Sunny v-if="dark" /><Moon v-else /></el-icon></button>
      <div class="login-content">
        <span class="form-eyebrow">{{ changing ? 'ACCOUNT SECURITY' : 'WELCOME BACK' }}</span>
        <h1>{{ changing ? '修改密码' : '欢迎回来' }}</h1>
        <p class="subtitle">{{ changing ? '设置新的密码，继续探索你的收藏。' : '登录你的私人文件库' }}</p>
        <p v-if="route.query.reason === 'account-changed'" class="notice" role="status">其他页面已切换账号，请重新登录。</p>
        <p v-if="accountState.identity.mustChangePassword" class="notice" role="status">请先修改管理员提供的临时密码。</p>
        <el-form @submit.prevent="submit" label-position="top" size="large">
          <el-form-item v-if="!changing" label="账号"><el-input v-model="username" aria-label="账号" :prefix-icon="User" autocomplete="username" maxlength="80" placeholder="请输入账号" /></el-form-item>
          <el-form-item :label="changing ? '当前密码' : '密码'"><el-input v-model="password" :aria-label="changing ? '当前密码' : '密码'" :prefix-icon="Lock" type="password" show-password autocomplete="current-password" :placeholder="changing ? '请输入当前密码' : '请输入密码'" /></el-form-item>
          <el-form-item v-if="changing" label="新密码"><el-input v-model="newPassword" aria-label="新密码" :prefix-icon="Lock" type="password" show-password autocomplete="new-password" placeholder="请输入 4–16 个字符" /></el-form-item>
          <p v-if="error" role="alert" class="error">{{ error }}</p>
          <el-button class="login-primary" type="primary" native-type="submit" :loading="busy">{{ changing ? '保存并重新登录' : '登录' }}<el-icon v-if="!busy" class="button-arrow"><Right /></el-icon></el-button>
          <el-button class="login-secondary" v-if="!changing && accountState.guestEnabled" :disabled="busy" @click="guest">访客进入</el-button>
          <el-button class="login-secondary" v-if="changing" :disabled="busy" @click="logoutAccount">退出登录</el-button>
        </el-form>
        <p v-if="!changing && accountState.guestEnabled" class="guest-hint">也可以访客身份浏览已开放的文件库</p>
      </div>
      <span class="panel-footer">CM File Collectors · 私人收藏空间</span>
    </section>
  </main>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue'
import { Sunny, Moon, User, Lock, Right } from '@element-plus/icons-vue'
import showcase from '@/assets/login-showcase.png'
import { useRoute } from 'vue-router'
import { accountRequest, accountState, logoutAccount } from '@/common/accounts'
import { loginTheme, setLoginTheme, chooseLoginTheme, loginThemeChoice, completeLoginTheme } from '@/common/theme'
const route = useRoute()
// Login appearance is local: anonymous visitors must never update global settings.
const localTheme = ref(loginTheme())
const dark = computed({ get: () => localTheme.value !== 'bright', set: (value: boolean) => { localTheme.value = value ? 'default' : 'bright'; chooseLoginTheme(localTheme.value) } })
setLoginTheme(localTheme.value)
const username = ref(''), password = ref(''), newPassword = ref(''), error = ref(''), busy = ref(false)
const changing = computed(() => accountState.identity.mustChangePassword || route.query.password === '1')
function destination() { const p = String(route.query.redirect || '/'); return p.startsWith('/') && !p.startsWith('//') && !p.startsWith('/login') ? p : '/' }
async function submit() {
  busy.value = true; error.value = ''
  try {
    if (changing.value) { await accountRequest('/auth/password', 'POST', { current: password.value, password: newPassword.value }); window.location.assign('/login'); return }
    await accountRequest('/auth/login', 'POST', { username: username.value, password: password.value, theme: loginThemeChoice() })
    completeLoginTheme()
    sessionStorage.removeItem('adminToken'); window.location.assign(destination())
  } catch (e) { error.value = (e as Error).message } finally { busy.value = false }
}
async function guest() {
  busy.value = true; error.value = ''
  try { await accountRequest('/auth/login', 'POST', { guest: true }); completeLoginTheme(true); window.location.assign(destination()) }
  catch (e) { error.value = (e as Error).message } finally { busy.value = false }
}
</script>
<style scoped>
.account-login { position:fixed; inset:0; overflow:auto; font-family:Inter,"Segoe UI","Microsoft YaHei",sans-serif; --login-bg:#fafbf9; --login-text:#182f32; --login-muted:#748387; --login-border:#dce4e3; --login-input:#fff; --login-accent:#008577; --el-color-primary:var(--login-accent); color:var(--login-text); background:var(--login-bg); min-height:100dvh; display:grid; grid-template-columns:55% 45%; }
.account-login.login-dark { --login-bg:#122326; --login-text:#edf5f2; --login-muted:#9bb0b1; --login-border:#365052; --login-input:#1b3033; --login-accent:#28b6a2; }
.login-showcase { position:relative; overflow:hidden; min-height:740px; background:#063b3d; color:#fff; }
.showcase-art { position:absolute; z-index:0; width:100%; height:100%; object-fit:cover; object-position:center 64%; }
.brand { position:relative; z-index:1; display:flex; align-items:center; gap:12px; font-size:22px; font-weight:650; letter-spacing:-.5px; }
.brand img { width:34px; height:34px; }
.login-showcase .brand { margin:40px 48px; }
.showcase-copy { position:relative; z-index:1; margin:40px 11% 0; }
.eyebrow,.form-eyebrow { font-size:11px; font-weight:600; letter-spacing:2.5px; }
.eyebrow { color:#a1d8ce; }
.showcase-copy h2 { font-size:clamp(38px,3.8vw,64px); line-height:1.3; letter-spacing:2px; margin:18px 0; font-weight:650; }
.showcase-copy p { color:#c3ded9; font-size:15px; letter-spacing:1px; }
.showcase-footer { position:absolute; z-index:1; bottom:28px; left:48px; font-size:12px; color:#bfdbd5; letter-spacing:2px; }
.login-panel { position:relative; display:flex; align-items:center; justify-content:center; padding:100px 48px; box-sizing:border-box; }
.login-content { width:100%; max-width:400px; }
.form-eyebrow { color:var(--login-accent); }
h1 { font-size:40px; letter-spacing:1px; line-height:1.3; margin:14px 0 12px; font-weight:650; }
.subtitle { color:var(--login-muted); font-size:16px; margin:0 0 40px; }
.theme-toggle { position:absolute; right:32px; top:30px; width:42px; height:42px; display:grid; place-items:center; border:1px solid var(--login-border); border-radius:50%; color:var(--login-muted); background:transparent; cursor:pointer; font-size:20px; }
.theme-toggle:hover { color:var(--login-accent); border-color:var(--login-accent); }
.theme-toggle:focus-visible { outline:2px solid var(--login-accent); outline-offset:4px; }
:deep(.el-form-item) { margin-bottom:24px; }
:deep(.el-form-item__label) { color:var(--login-text); font-size:14px; font-weight:550; padding-bottom:9px; line-height:22px; }
:deep(.el-input__wrapper) { min-height:50px; box-sizing:border-box; border-radius:9px; padding:0 15px; background:var(--login-input); box-shadow:0 0 0 1px var(--login-border) inset; }
:deep(.el-input__wrapper.is-focus) { box-shadow:0 0 0 2px var(--login-accent) inset; }
:deep(.el-input__inner) { color:var(--login-text); font-size:14px; --el-input-placeholder-color:var(--login-muted); }
:deep(.el-input__prefix),:deep(.el-input__suffix) { color:var(--login-muted); }
:deep(.el-button) { width:100%; height:50px; border-radius:9px; margin-left:0; font-size:15px; font-weight:600; }
:deep(.login-primary) { margin-top:10px; background:var(--login-accent); border-color:var(--login-accent); color:#fff; }
:deep(.login-primary:hover) { filter:brightness(1.08); }
.login-dark :deep(.login-primary) { color:#082d29; }
.button-arrow { margin-left:12px; }
:deep(.login-secondary) { margin-top:14px; background:transparent; border-color:var(--login-border); color:var(--login-text); }
:deep(.login-secondary:hover) { border-color:var(--login-accent); color:var(--login-accent); }
.guest-hint { color:var(--login-muted); font-size:12px; text-align:center; margin:22px 0 0; line-height:1.7; }
.notice,.error { padding:12px 14px; border-radius:8px; font-size:13px; line-height:1.6; margin:0 0 20px; overflow-wrap:anywhere; }
.notice { background:var(--login-input); border:1px solid var(--login-border); color:var(--login-muted); }
.error { color:#c44141; background:#fff0ef; }
.login-dark .error { color:#ffb5ad; background:#482e2e; }
.panel-footer { position:absolute; bottom:28px; color:var(--login-muted); font-size:11px; letter-spacing:1px; }
.mobile-brand { display:none; }
@media (min-width:1600px) { .login-content { max-width:440px; } }
@media (max-width:900px) { .account-login { grid-template-columns:46% 54%; } .login-showcase .brand { margin:32px 24px; font-size:18px; } .showcase-copy { margin:80px 24px 0; } .showcase-copy h2 { font-size:38px; } .showcase-copy p { font-size:12px; } .login-panel { padding:100px 32px; } }
@media (max-width:700px) { .account-login { display:block; } .login-showcase { display:none; } .login-panel { min-height:100dvh; padding:128px 28px 88px; } .mobile-brand { display:flex; position:absolute; top:30px; left:28px; font-size:17px; gap:8px; } .mobile-brand img { width:28px; height:28px; } .theme-toggle { right:24px; top:26px; width:36px; height:36px; } h1 { font-size:34px; } .subtitle { margin-bottom:32px; font-size:15px; } }
@media (max-width:360px) { .login-panel { padding-left:20px; padding-right:20px; } .mobile-brand { left:20px; font-size:15px; } .theme-toggle { right:20px; } }
</style>
