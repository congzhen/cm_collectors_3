import { beforeEach, describe, expect, it, vi } from 'vitest'
import { accountState, canManage, canSavePersonal, personalStorageKey, accountIdentityHeaders } from '../accounts'
import { readMobilePlayback, saveMobilePlayback } from '../mobileSession'
import { createPinia, setActivePinia } from 'pinia'
import { appStoreData } from '@/storeData/app.storeData'
import { playList, playListAdd, playListClear } from '../playList'
import { loadAccountProgress, saveAccountProgress, cachedProgress } from '../accountProgress'
describe('用户权限与个人记录', () => {
  beforeEach(() => {
    setActivePinia(createPinia()); localStorage.clear()
    Object.assign(accountState, { loaded:false,enabled:false,initialAdminId:'',identity:{enabled:false,authenticated:false,admin:false,guest:false,userId:'',username:'',mustChangePassword:false} })
    vi.stubGlobal('fetch',vi.fn().mockResolvedValue({ok:true,json:async()=>({status:true,data:true})}))
  })
  it('默认关闭时保留原有管理行为，开启后忽略旧管理员登录状态', () => {
    const store=appStoreData();expect(canManage()).toBe(true);expect(store.displayAdminFn).toBe(true)
    accountState.enabled=true;store.adminLoginStatus=true
    expect(store.displayAdminFn).toBe(false);expect(canManage()).toBe(false)
    accountState.identity.admin=true;expect(store.displayAdminFn).toBe(true)
  })
  it('访客不保存个人进度，也不能收藏', () => {
    accountState.enabled=true;accountState.identity.guest=true
    saveMobilePlayback('resource/episode',{time:10,duration:100,rate:1,playing:false})
    expect(canSavePersonal()).toBe(false);expect(readMobilePlayback('resource/episode')).toBeUndefined();expect(fetch).not.toHaveBeenCalled()
  })
  it('普通用户的浏览器记录互相隔离，关闭系统后仍沿用初始管理员命名空间', () => {
    accountState.enabled=true;accountState.initialAdminId='admin';accountState.identity.userId='admin'
    saveMobilePlayback('resource/episode',{time:40,duration:100,rate:1,playing:false})
    accountState.identity.userId='user';expect(readMobilePlayback('resource/episode')).toBeUndefined()
    expect(personalStorageKey('x')).toBe('x:user')
    accountState.enabled=false;accountState.identity.userId='admin';expect(readMobilePlayback('resource/episode')?.time).toBe(40)
  })
  it('旧浏览器进度仅由初始管理员迁移', () => {
    localStorage.setItem('cm-phone-playback-v1',JSON.stringify({'old/episode2':{time:15,duration:100,rate:1,playing:false,updatedAt:1}}))
    accountState.enabled=true;accountState.initialAdminId='admin';accountState.identity.userId='user'
    expect(readMobilePlayback('old/episode2')).toBeUndefined()
    accountState.identity.userId='admin';expect(readMobilePlayback('old/episode2')?.time).toBe(15)
  })
  it('播放列表隔离用户和访客，清空不会影响其他账号', () => {
    accountState.enabled=true;accountState.initialAdminId='admin';accountState.identity.userId='admin'
    playListAdd('admin-video')
    accountState.identity.userId='user';expect(playList()).toEqual([]);playListAdd('user-video')
    accountState.identity.userId='';accountState.identity.guest=true;expect(playList()).toEqual([]);playListClear()
    accountState.identity.userId='user';expect(playList()).toEqual(['user-video'])
    accountState.enabled=false;accountState.identity.userId='admin';expect(playList()).toEqual(['admin-video'])
  })
  it('较慢的进度读取不会覆盖刚保存的新进度', async () => {
    accountState.enabled=true;accountState.identity.userId='progress-race'
    let complete!: (value: unknown) => void
    vi.stubGlobal('fetch',vi.fn().mockImplementationOnce(()=>new Promise(resolve=>{complete=resolve})).mockResolvedValue({ok:true}))
    const loading=loadAccountProgress('episode-race')
    saveAccountProgress('episode-race',{time:50,duration:100,rate:1,playing:false,updatedAt:200})
    complete({ok:true,json:async()=>({status:true,data:JSON.stringify({time:10,duration:100,rate:1,playing:false,updatedAt:100})})})
    expect((await loading)?.time).toBe(50)
    expect(cachedProgress('episode-race')?.time).toBe(50)
  })
  it('进度写入携带页面账号，不因浏览器Cookie改变而隐式换归属', () => {
    accountState.enabled=true;accountState.identity.userId='tab-a'
    saveAccountProgress('episode-tab',{time:5,duration:30,rate:1,playing:true,updatedAt:100})
    expect(fetch).toHaveBeenCalledWith('/api/auth/progress/episode-tab',expect.objectContaining({headers:expect.objectContaining({'X-CM-Identity':'true:tab-a'})}))
    accountState.enabled=false
    expect(accountIdentityHeaders()['X-CM-Identity']).toBe('false:tab-a')
  })
})
