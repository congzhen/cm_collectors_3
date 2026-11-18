import fs from 'node:fs';
import path from 'node:path';
import assert from 'node:assert/strict';
import {browser,base} from './browser.mjs';
const out=path.join(base,'.local/accounts-live-test'),origin='http://127.0.0.1:18346';
const phase=process.argv[2];assert.ok(['before','after'].includes(phase));
const b=await browser();const results=[];
const check=(name,ok)=>{assert.ok(ok,name);results.push(name);console.log('PASS '+name)};
async function api(c,route,method='GET',data){const r=await c.request.fetch(origin+'/api'+route,{method,data});const j=await r.json().catch(()=>({}));assert.ok(r.ok()&&j.status!==false,route+': '+JSON.stringify(j));return j.data}
try{
 if(phase==='before'){
  const c=await b.newContext();await api(c,'/auth/login','POST',{username:'acceptance-admin',password:'Demo-Account26!'});await c.storageState({path:path.join(out,'old-admin-session.json')});check('保存重置前真实管理员会话',true);
 }else{
  const old=await b.newContext({storageState:path.join(out,'old-admin-session.json')});check('本机重置使旧管理员会话失效',(await old.request.get(origin+'/api/app/data')).status()===401);
  const c=await b.newContext({viewport:{width:1440,height:1000}});const p=await c.newPage();
  await api(c,'/auth/login','POST',{username:'acceptance-admin',password:'Demo-Recover26!'});
  check('本机恢复后必须更换临时密码',(await api(c,'/auth/status')).identity.mustChangePassword);
  await p.goto(origin);await p.getByRole('heading',{name:'修改密码'}).waitFor();await p.locator('input').nth(0).fill('Demo-Recover26!');await p.locator('input').nth(1).fill('Demo-Recovered26!');await p.getByRole('button',{name:'保存并重新登录'}).click();await p.getByRole('heading',{name:'欢迎回来'}).waitFor();
  await p.locator('input').nth(0).fill('acceptance-admin');await p.locator('input').nth(1).fill('Demo-Recovered26!');await p.getByRole('button',{name:'登录',exact:true}).click();await p.waitForURL(u=>!u.pathname.startsWith('/login'));check('恢复管理员可以从界面重新登录',(await api(c,'/auth/status')).identity.admin);
  const prior=JSON.parse(fs.readFileSync(path.join(out,'report.json'),'utf8'));const resource=await api(c,'/resource/info/'+prior.data.resource),lib=resource.filesBases_id;
  await api(c,'/resource/batchSetStars','PUT',{resourceIds:[resource.id],stars:2});check('管理员能真实修改评星',(await api(c,'/resource/info/'+resource.id)).stars===2);
  const moments=await api(c,'/videoMoments/library?filesBasesId='+lib);const moment=moments.items[0];assert.ok(moment);
  await api(c,'/videoMoments/'+moment.id,'PUT',{...moment,title:'真实账号验收片段'});check('管理员能真实编辑片段',(await api(c,'/videoMoments?resourceId='+moment.resourceId)).some(x=>x.id===moment.id&&x.title==='真实账号验收片段'));
  const user=await b.newContext();await api(user,'/auth/login','POST',{username:'accept-reader',password:'Demo-Final-2026!'});check('普通用户可看管理员片段设置',(await api(user,'/videoMoments?resourceId='+moment.resourceId)).some(x=>x.id===moment.id));check('普通用户不能删除管理员片段',(await user.request.delete(origin+'/api/videoMoments/'+moment.id)).status()===403);
  const state=await api(c,'/accounts');const role=state.roles.find(x=>x.name==='实测只读角色');const rejected=await c.request.delete(origin+'/api/accounts/roles/'+role.id);check('仍被用户使用的角色不能删除',(await rejected.json()).status===false);
  const spare=await api(c,'/accounts/roles','POST',{name:'可删除测试角色',libraries:[]});await api(c,'/accounts/roles/'+spare.id,'DELETE');check('空角色可以删除',!(await api(c,'/accounts')).roles.some(x=>x.id===spare.id));
  for(const sub of state.subscriptions)await api(c,'/accounts/subscriptions/'+sub.id,'DELETE');check('订阅可以删除',(await api(c,'/accounts')).subscriptions.length===0);
  await api(c,'/accounts/settings','PUT',{enabled:false,guestEnabled:false,guestLibraries:[]});check('关闭系统保留管理员新评星',(await api(c,'/resource/info/'+resource.id)).stars===2);check('关闭系统保留管理员新片段',(await api(c,'/videoMoments?resourceId='+moment.resourceId)).some(x=>x.title==='真实账号验收片段'));
  fs.writeFileSync(path.join(out,'recovery.json'),JSON.stringify({results,completed:true},null,2));
 }
}finally{await b.close()}
