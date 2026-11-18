import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { accountState } from '../accounts'
import { initializeTheme, loginTheme, setLoginTheme, useTheme, chooseLoginTheme, loginThemeChoice, completeLoginTheme } from '../theme'
import { appStoreData } from '@/storeData/app.storeData'

describe('个人主题', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    localStorage.clear()
    sessionStorage.clear()
    Object.assign(accountState, { enabled:true, theme:'', defaultTheme:'default', identity:{userId:'alice', authenticated:true, guest:false} })
    vi.stubGlobal('fetch',vi.fn().mockResolvedValue({ok:true,json:async()=>({status:true,data:'bright'})}))
  })
  it('只将登录页手动选择带入本次登录，成功后清除，避免覆盖后续账号', () => {
    setLoginTheme('bright');expect(loginThemeChoice()).toBeUndefined()
    chooseLoginTheme('default');expect(loginThemeChoice()).toBe('default')
    // A failed login does not consume the selection.
    expect(loginThemeChoice()).toBe('default')
    completeLoginTheme();expect(loginThemeChoice()).toBeUndefined()
  })
  it('访客进入时采用登录页本次选择，覆盖旧访客主题', async () => {
    accountState.identity.userId='';accountState.identity.guest=true
    initializeTheme();await useTheme().setTheme('bright')
    chooseLoginTheme('default');completeLoginTheme(true);initializeTheme()
    expect(appStoreData().appConfig.theme).toBe('default')
    expect(fetch).not.toHaveBeenCalled()
  })
  it('新账号采用系统默认，不继承前一个账号或登录页选择', () => {
    setLoginTheme('bright')
    initializeTheme()
    expect(appStoreData().appConfig.theme).toBe('default')
    accountState.theme='bright';initializeTheme()
    expect(appStoreData().appConfig.theme).toBe('bright')
    accountState.identity.userId='bob';accountState.theme='';initializeTheme()
    expect(appStoreData().appConfig.theme).toBe('default')
  })
  it('个人切换只调用个人接口，并更新登录页浏览器偏好', async () => {
    initializeTheme()
    expect(await useTheme().setTheme('bright')).toBe(true)
    expect(fetch).toHaveBeenCalledWith('/api/auth/theme',expect.objectContaining({method:'PUT',body:JSON.stringify({theme:'bright'})}))
    expect(accountState.theme).toBe('bright')
    expect(accountState.defaultTheme).toBe('default')
    expect(loginTheme()).toBe('bright')
  })
  it('访客偏好仅本地保存，不被随后登录的用户覆盖', async () => {
    accountState.identity.userId='';accountState.identity.guest=true
    initializeTheme();await useTheme().setTheme('bright')
    expect(fetch).not.toHaveBeenCalled()
    accountState.identity.userId='alice';accountState.identity.guest=false;initializeTheme()
    expect(appStoreData().appConfig.theme).toBe('default')
    accountState.identity.userId='';accountState.identity.guest=true;initializeTheme()
    expect(appStoreData().appConfig.theme).toBe('bright')
  })
  it('关闭用户系统后仍读取和保存初始管理员的个人主题', async () => {
    accountState.enabled=false;accountState.identity.userId='admin';accountState.theme='bright'
    initializeTheme();expect(appStoreData().appConfig.theme).toBe('bright')
    await useTheme().setTheme('default')
    expect(accountState.theme).toBe('default');expect(fetch).toHaveBeenCalledOnce()
  })
  it('保存失败恢复显示，不污染浏览器偏好', async () => {
    initializeTheme();vi.mocked(fetch).mockRejectedValueOnce(new Error('offline'))
    expect(await useTheme().setTheme('bright')).toBe(false)
    expect(appStoreData().appConfig.theme).toBe('default');expect(loginTheme()).toBe('default')
  })
})
