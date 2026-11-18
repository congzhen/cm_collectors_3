import fs from 'node:fs';
import path from 'node:path';
import assert from 'node:assert/strict';
import {browser,base} from './browser.mjs';
const origin='http://127.0.0.1:18346',out=path.join(base,'.local/accounts-session-test');fs.mkdirSync(out,{recursive:true});
const report={checks:[],failures:[],requests:[]};
const check=(name,ok)=>{(ok?report.checks:report.failures).push(name);console.log((ok?'PASS ':'FAIL ')+name)};
const b=await browser(),contexts=[];async function client(){const c=await b.newContext();contexts.push(c);return c}
async function api(c,route,method='GET',data){const r=await c.request.fetch(origin+'/api'+route,{method,data});const j=await r.json().catch(()=>({}));assert.ok(r.ok()&&j.status!==false,route+': '+r.status()+' '+j.msg);return j.data}
const pwd='Session-Test26!',changed='Session-New26!';
try{
 const admin=await client(),a=await client(),secondDevice=await client();
 const initial=await api(admin,'/auth/status');assert.ok(!initial.enabled&&!initial.initialized,'restore demo before rerun');
 const app=await api(admin,'/app/data'),lib=app.filesBases.find(x=>x.name==='山海影像'),other=app.filesBases.find(x=>x.id!==lib.id);
 const list=await api(admin,'/resource/dataList','POST',{filesBasesId:lib.id,page:1,limit:10,fetchCount:true,searchData:{}}),resource=list.dataList.find(x=>x.mode==='movies'&&x.dramaSeries.length),episode=resource.dramaSeries[0].id;
 await api(admin,'/accounts/settings','PUT',{enabled:true,username:'session-admin',password:pwd,guestEnabled:true,guestLibraries:[lib.id]});await api(admin,'/auth/login','POST',{username:'session-admin',password:pwd});
 const role=await api(admin,'/accounts/roles','POST',{name:'会话测试角色',libraries:[lib.id]});const users=[];
 for(const username of ['session-a','session-b']){
  users.push(await api(admin,'/accounts/users','POST',{username,password:pwd,roleId:role.id}));
  await api(a,'/auth/login','POST',{username,password:pwd});await api(a,'/auth/password','POST',{current:pwd,password:changed});
 }
 await api(a,'/auth/login','POST',{username:'session-a',password:changed});await api(secondDevice,'/auth/login','POST',{username:'session-a',password:changed});
 const ticket1=await api(a,'/auth/media/'+episode,'POST',{}),ticket2=await api(secondDevice,'/auth/media/'+episode,'POST',{});
 await api(secondDevice,'/auth/logout','POST');check('退出一个设备不影响另一设备',(await api(a,'/auth/status')).identity.authenticated);
 check('退出设备的外部播放授权失效',(await secondDevice.request.get(origin+'/api/video/mp4/'+episode+'/v.mp4?mediaKey='+ticket2)).status()===403);
 const p=await a.newPage();await p.goto(origin+'/play/moviesMobile/'+resource.id+'/'+episode,{waitUntil:'domcontentloaded'});await p.locator('video').waitFor({state:'attached'});await p.waitForFunction(()=>document.querySelector('video')?.readyState>=2);
 await p.locator('video').evaluate(async el=>{el.muted=true;await el.play()});
 await p.waitForFunction(()=>document.querySelector('video')?.currentTime>1);
 // The second tab changes the shared cookie while the first tab keeps A's player mounted.
 const tab2=await a.newPage();await tab2.goto(origin+'/login');await api(a,'/auth/login','POST',{username:'session-b',password:changed});
 const before=await api(a,'/auth/progress/'+episode);check('B初始进度为空',!before);
 p.on('response',r=>{if(r.url().includes('/auth/progress/'))report.requests.push({status:r.status(),method:r.request().method()})});
 await p.waitForTimeout(6500);
 const after=await api(a,'/auth/progress/'+episode);check('同浏览器切换账号后旧标签页不会把A的播放进度写入B',!after);
 await p.close();await tab2.close();
 await api(admin,'/accounts/users','POST',{...users[0],password:'Session-Reset26!'});
 check('管理员重置密码撤销旧外部播放授权',(await secondDevice.request.get(origin+'/api/video/mp4/'+episode+'/v.mp4?mediaKey='+ticket1)).status()===403);
 const guest=await client();await api(guest,'/auth/login','POST',{guest:true});
 await api(admin,'/accounts/settings','PUT',{enabled:true,guestEnabled:true,guestLibraries:[other.id]});
 check('访客授权变更立即生效',(await guest.request.get(origin+'/api/resource/info/'+resource.id)).status()===403);
 check('访客首页只返回新的库',(await api(guest,'/app/data')).filesBases.every(x=>x.id===other.id));
 const config=await api(admin,'/app/getConfig');await api(admin,'/app/setConfig','PUT',{...config,tvBoxEnabled:true});const sub=await api(admin,'/accounts/subscriptions','POST',{name:'会话隔离TV',libraries:[other.id]});
 check('管理员Cookie不会扩大TV密钥权限',(await admin.request.get(origin+'/api/video/mp4/'+episode+'/v.mp4?tvKey='+sub.token)).status()===403);
 await api(admin,'/app/setConfig','PUT',{...config,tvBoxEnabled:false});check('TVBox总开关立即撤销订阅访问',(await guest.request.get(origin+'/api/tvbox/home?tvKey='+sub.token)).status()===403);
 const page=await a.newPage();await page.goto(origin,{waitUntil:'networkidle'});await api(admin,'/accounts/roles','POST',{...role,libraries:[]});await page.reload({waitUntil:'networkidle'});check('角色撤权后页面显示无授权库',(await page.locator('body').innerText()).includes('暂无可访问文件库'));
 report.finished=true;
}finally{fs.writeFileSync(path.join(out,'report.json'),JSON.stringify(report,null,2));await b.close()}
assert.equal(report.failures.length,0,report.failures.join('; '));
