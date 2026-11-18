// Real HTTP/UI acceptance against the documentation dataset only. No mocked routes.
// Back up .local/runtime/db/manual.db and config.yaml before running; restore after stopping the host.
import fs from 'node:fs';
import path from 'node:path';
import assert from 'node:assert/strict';
import { browser, base } from './browser.mjs';
const origin='http://127.0.0.1:18346';
const out=path.join(base,'.local/accounts-live-test');
const report={origin,started:new Date().toISOString(),checks:[],errors:[]};
const save=()=>fs.writeFileSync(path.join(out,'report.json'),JSON.stringify(report,null,2));
function check(name,condition){name=name.replace(/(tvKey|mediaKey)=[a-f0-9]+/g,'$1=[redacted]');assert.ok(condition,name);report.checks.push(name);save();console.log('PASS '+name)}
const b=await browser();
const contexts=[];
async function client(){const c=await b.newContext({viewport:{width:1440,height:1000}});contexts.push(c);return c}
async function raw(c,route,method='GET',data){return c.request.fetch(origin+'/api'+route,{method,data,timeout:60000})}
async function api(c,route,method='GET',data){const r=await raw(c,route,method,data);const j=await r.json().catch(()=>({}));assert.ok(r.ok()&&j.status!==false,`${method} ${route}: ${r.status()} ${j.msg||''}`);return j.data}
async function denied(c,route,method='GET',data){const r=await raw(c,route,method,data);check('拒绝 '+method+' '+route,[401,403].includes(r.status()))}
async function login(c,username,password){await api(c,'/auth/login','POST',{username,password})}
async function uiLogin(c,username,password,name){const p=await c.newPage();p.on('pageerror',e=>report.errors.push({page:name,message:e.message}));await p.goto(origin);await p.getByRole('heading',{name:'欢迎回来'}).waitFor();const inputs=p.locator('input');await inputs.nth(0).fill(username);await inputs.nth(1).fill(password);await p.getByRole('button',{name:'登录',exact:true}).click();await p.waitForURL(url=>!url.pathname.startsWith('/login'));return p}
async function shot(p,name){await p.waitForLoadState('networkidle');await p.screenshot({path:path.join(out,name+'.jpg'),type:'jpeg',quality:85,fullPage:true})}
const password='Demo-Account26!',nextPassword='Demo-Changed26!';
try{
 const admin=await client(),anon=await client();
 const initial=await api(admin,'/auth/status');check('演示数据初始用户系统关闭',!initial.enabled&&!initial.initialized);
 const app=await api(admin,'/app/data');const libraries=app.filesBases;check('加载真实演示文件库',libraries.length>=2);
 const lib=libraries.find(x=>x.name==='山海影像')||libraries[0], other=libraries.find(x=>x.id!==lib.id);
 const list=await api(admin,'/resource/dataList','POST',{filesBasesId:lib.id,page:1,limit:24,fetchCount:true,searchData:{}});
 const movie=list.dataList.find(x=>x.mode==='movies'&&x.dramaSeries?.length);assert.ok(movie,'demo video required');const episode=movie.dramaSeries[0].id;
 const privateList=await api(admin,'/resource/dataList','POST',{filesBasesId:other.id,page:1,limit:10,fetchCount:true,searchData:{}});const privateResource=privateList.dataList[0];assert.ok(privateResource);
 report.data={libraries:libraries.map(x=>({id:x.id,name:x.name})),resource:movie.id,episode,otherResource:privateResource.id};save();
 await api(admin,'/accounts/settings','PUT',{enabled:true,username:'acceptance-admin',password,guestEnabled:true,guestLibraries:[lib.id]});
 await denied(anon,'/app/data');
 const adminPage=await uiLogin(admin,'acceptance-admin',password,'admin');
 await adminPage.goto(origin+'/setting?tab=accounts');await adminPage.getByRole('button',{name:'新增角色',exact:true}).waitFor();await shot(adminPage,'admin-management');
 await adminPage.getByRole('button',{name:'新增角色',exact:true}).click();
 const dialog=adminPage.getByRole('dialog');await dialog.locator('input').first().fill('实测只读角色');
 await dialog.locator('.el-select').click();await adminPage.getByRole('option',{name:lib.name,exact:true}).click();await adminPage.keyboard.press('Escape');await dialog.getByRole('button',{name:'保存',exact:true}).click();await dialog.waitFor({state:'hidden'});
 let management=await api(admin,'/accounts');const role=management.roles.find(x=>x.name==='实测只读角色');check('界面创建角色并保存库授权',role?.libraries.includes(lib.id));
 const user=await api(admin,'/accounts/users','POST',{username:'accept-reader',password,roleId:role.id});
 const user2=await api(admin,'/accounts/users','POST',{username:'accept-reader2',password,roleId:role.id});
 const reader=await client();await login(reader,'accept-reader',password);
 check('新用户必须修改临时密码',(await api(reader,'/auth/status')).identity.mustChangePassword);await denied(reader,'/app/data');
 const userPage=await reader.newPage();userPage.on('pageerror',e=>report.errors.push({page:'reader',message:e.message}));await userPage.goto(origin);await userPage.getByRole('heading',{name:'修改密码'}).waitFor();
 await userPage.locator('input').nth(0).fill(password);await userPage.locator('input').nth(1).fill(nextPassword);await userPage.getByRole('button',{name:'保存并重新登录'}).click();await userPage.getByRole('heading',{name:'欢迎回来'}).waitFor();
 await userPage.locator('input').nth(0).fill('accept-reader');await userPage.locator('input').nth(1).fill(nextPassword);await userPage.getByRole('button',{name:'登录',exact:true}).click();await userPage.waitForURL(url=>!url.pathname.startsWith('/login'));
 await userPage.getByRole('tab',{name:lib.name,exact:true}).waitFor();await shot(userPage,'reader-home');
 const visible=await api(reader,'/app/data');check('普通用户只看到角色授权库',visible.filesBases.length===1&&visible.filesBases[0].id===lib.id);
 await userPage.goto(origin+'/setting?tab=accounts');await userPage.waitForURL(url=>url.pathname!='/setting');check('普通用户不能进入设置页面',!await userPage.getByRole('button',{name:'新增用户',exact:true}).count());
 await denied(reader,'/resource/info/'+privateResource.id);await denied(reader,'/resource/dataList','POST',{FilesBasesId:other.id,page:1,limit:10,searchData:{}});
 for(const [method,route,data] of [['PUT','/resource/batchSetStars',{resourceIds:[movie.id],stars:1}],['POST','/videoMoments',{dramaSeriesId:episode,start:1}],['POST','/sfm/pathDir',{path:'.'}],['GET','/app/getConfig'],['GET','/accounts'],['GET','/app/shutdown'],['POST','/accounts/users',{username:'intruder',password,admin:true}]])await denied(reader,route,method,data);
 const before=await api(admin,'/resource/info/'+movie.id);check('越权评星没有修改资源',before.stars===movie.stars);
 const progress={time:5,duration:30,rate:1,playing:false,updatedAt:Date.now()};await api(reader,'/auth/progress/'+episode,'PUT',{data:JSON.stringify(progress),userId:'forged-admin'});check('真实进度保存读取',JSON.parse(await api(reader,'/auth/progress/'+episode)).time===5);check('管理员进度与用户隔离',await api(admin,'/auth/progress/'+episode)!==JSON.stringify(progress));
 await api(reader,'/play/update/'+movie.id+'?dramaSeriesId='+episode);const history=await api(reader,'/resource/dataListHistory/'+lib.id+'/10');check('真实个人历史记录',history.some(x=>x.id===movie.id));
 const favorite=await api(reader,'/searchFavorites','POST',{filesBasesId:lib.id,searchData:{searchTextSlc:['真实权限验收']}});check('真实收藏保存',(await api(reader,'/searchFavorites/'+lib.id)).some(x=>x.id===favorite.id));check('管理员不读到用户收藏',!(await api(admin,'/searchFavorites/'+lib.id)).some(x=>x.id===favorite.id));
 const second=await client();await login(second,'accept-reader2',password);await api(second,'/auth/password','POST',{current:password,password:nextPassword});await login(second,'accept-reader2',nextPassword);
 await api(second,'/searchFavorites/'+favorite.id,'DELETE');check('其他用户不能删除该收藏',(await api(reader,'/searchFavorites/'+lib.id)).some(x=>x.id===favorite.id));
 const guest=await client(),guestPage=await guest.newPage();await guestPage.goto(origin);await guestPage.getByRole('button',{name:'访客进入'}).click();await guestPage.waitForURL(url=>!url.pathname.startsWith('/login'));await guestPage.getByRole('tab',{name:lib.name,exact:true}).waitFor();await shot(guestPage,'guest-home');check('访客真实进入且只见授权库',(await api(guest,'/app/data')).filesBases.length===1);
 await denied(guest,'/accounts');await denied(guest,'/searchFavorites','POST',{filesBasesId:lib.id,searchData:{searchTextSlc:['visitor']}});await denied(guest,'/videoMoments','POST',{dramaSeriesId:episode,start:1});await api(guest,'/auth/progress/'+episode,'PUT',{data:JSON.stringify(progress)});check('访客不持久保存进度',await api(guest,'/auth/progress/'+episode)===null);
 const ticket=await api(reader,'/auth/media/'+episode,'POST',{});const stream=await anon.request.get(origin+'/api/video/mp4/'+episode+'/v.mp4?mediaKey='+ticket,{headers:{Range:'bytes=0-1023'},timeout:60000});check('无Cookie外部播放器临时授权可读取视频',stream.ok()&&(await stream.body()).length>0);
 await denied(anon,'/resource/info/'+movie.id+'?mediaKey='+ticket);
 const config=await api(admin,'/app/getConfig');await api(admin,'/app/setConfig','PUT',{...config,tvBoxEnabled:true});
 const sub1=await api(admin,'/accounts/subscriptions','POST',{name:'实测电视A',libraries:[lib.id]}),sub2=await api(admin,'/accounts/subscriptions','POST',{name:'实测电视B',libraries:[other.id]});
 const home=await (await raw(anon,'/tvbox/home?tvKey='+sub1.token)).json();check('TVBox订阅生成带密钥API',home.sites[0].api.includes(sub1.token));
 const tvA=await (await raw(anon,'/tvbox/sites/videos?tvKey='+sub1.token+'&t='+lib.id)).json();const tvB=await (await raw(anon,'/tvbox/sites/videos?tvKey='+sub2.token+'&t='+other.id)).json();check('两条真实TVBox订阅库隔离',tvA.class.length===1&&tvA.class[0].type_id===lib.id&&tvB.class.length===1&&tvB.class[0].type_id===other.id);
 const hidden=await (await raw(anon,'/tvbox/sites/videos?tvKey='+sub1.token+'&wd='+encodeURIComponent(privateResource.title))).json();check('TVBox跨库搜索无泄漏',!hidden.list.some(x=>x.vod_id===privateResource.id));
 const hls=await raw(anon,'/video/m3u8/'+episode+'/v.m3u8?tvKey='+sub1.token);const playlist=await hls.text();check('TVBox真实HLS播放列表携带分片授权',hls.ok()&&playlist.includes('tvKey='+sub1.token));
 const resetSub=await api(admin,'/accounts/subscriptions','POST',{...sub1.subscription,reset:true});await denied(anon,'/tvbox/home?tvKey='+sub1.token);check('重置后新TVBox地址有效',(await raw(anon,'/tvbox/home?tvKey='+resetSub.token)).ok());
 await api(admin,'/accounts/subscriptions','POST',{...resetSub.subscription,disabled:true});await denied(anon,'/tvbox/home?tvKey='+resetSub.token);
 await api(admin,'/accounts/settings','PUT',{enabled:true,guestEnabled:false,guestLibraries:[lib.id]});await denied(guest,'/app/data');await api(admin,'/accounts/settings','PUT',{enabled:true,guestEnabled:true,guestLibraries:[lib.id]});await denied(guest,'/app/data');
 await api(admin,'/accounts/roles','POST',{...role,libraries:[]});check('角色清空后文件库立即不可见',(await api(reader,'/app/data')).filesBases.length===0);await denied(reader,'/resource/info/'+movie.id);await denied(anon,'/video/mp4/'+episode+'/v.mp4?mediaKey='+ticket);await api(admin,'/accounts/roles','POST',role);
 await api(admin,'/accounts/users','POST',{...user,password:'Demo-Reset-2026!'});await denied(reader,'/app/data');await denied(anon,'/video/mp4/'+episode+'/v.mp4?mediaKey='+ticket);
 await api(admin,'/accounts/users','POST',{...user2,disabled:true});await denied(second,'/app/data');await api(admin,'/accounts/users/'+user2.id,'DELETE');check('用户删除成功',!(await api(admin,'/accounts')).users.some(x=>x.id===user2.id));
 const owner=(await api(admin,'/auth/status')).initialAdminId;const rejectDelete=await raw(admin,'/accounts/users/'+owner,'DELETE');check('初始管理员不能删除',(await rejectDelete.json()).status===false);
 await api(admin,'/auth/progress/'+episode,'PUT',{data:JSON.stringify({...progress,time:9})});
 await api(admin,'/accounts/settings','PUT',{enabled:false,guestEnabled:false,guestLibraries:[lib.id]});check('关闭系统恢复直接访问',(await api(anon,'/app/data')).filesBases.length===libraries.length);check('关闭系统使用初始管理员进度',JSON.parse(await api(anon,'/auth/progress/'+episode)).time===9);check('关闭后用户账号保留',(await api(anon,'/accounts')).users.some(x=>x.id===user.id));check('关闭后共享评星保留',(await api(anon,'/resource/info/'+movie.id)).stars===movie.stars);
 await denied(anon,'/tvbox/home');await api(anon,'/accounts/settings','PUT',{enabled:true,guestEnabled:false,guestLibraries:[lib.id]});await denied(anon,'/app/data');
 check('页面没有未处理JavaScript异常',report.errors.length===0);report.completed=true;save();
}catch(e){report.failure=e.stack;save();throw e}finally{await b.close()}
