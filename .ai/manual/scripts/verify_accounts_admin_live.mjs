// Real, unmocked HTTP and browser checks against documentation fixtures ONLY.
import fs from 'node:fs';
import path from 'node:path';
import assert from 'node:assert/strict';
import {browser,base} from './browser.mjs';
const origin='http://127.0.0.1:18346',out=path.join(base,'.local/accounts-audit-20261118');
const report={started:new Date().toISOString(),origin,checks:[],errors:[]};
const save=()=>fs.writeFileSync(path.join(out,'report.json'),JSON.stringify(report,null,2));
function check(name,ok){assert.ok(ok,name);report.checks.push(name);save();console.log('PASS '+name)}
const b=await browser(),contexts=[];
async function client(options={}){const c=await b.newContext(options);contexts.push(c);return c}
async function request(c,p,method='GET',data,headers={}){return c.request.fetch(origin+'/api'+p,{method,data,headers,timeout:30000})}
async function api(c,p,method='GET',data){const r=await request(c,p,method,data),j=await r.json().catch(()=>({}));assert.ok(r.ok()&&j.status!==false,`${method} ${p.split('?')[0]} failed ${r.status()} ${j.msg||''}`);return j.data}
async function denied(c,label,p,method='GET',data,headers={}){const r=await request(c,p,method,data,headers);check(label,[401,403,409].includes(r.status()))}
const password='Audit-Owner26!',userPassword='Audit-Reader26!';
try {
 const admin=await client(),reader=await client(),guest=await client({viewport:{width:390,height:844},isMobile:true,userAgent:'Mozilla/5.0 (Linux; Android 13) AppleWebKit/537.36 Chrome/120 Mobile Safari/537.36'}),anon=await client();
 const initial=await api(admin,'/auth/status');check('手册初始数据未启用用户系统',!initial.enabled&&!initial.initialized);
 const app=await api(admin,'/app/data'),lib=app.filesBases.find(x=>x.name==='山海影像')||app.filesBases[0],other=app.filesBases.find(x=>x.id!==lib.id);
 check('加载手册专用多文件库',app.filesBases.length>=2&&!!other);
 const list=await api(admin,'/resource/dataList','POST',{filesBasesId:lib.id,page:1,limit:30,fetchCount:true,searchData:{}});
 const movie=list.dataList.find(x=>x.mode==='movies'&&x.dramaSeries?.length);assert.ok(movie);
 const episode=movie.dramaSeries[0].id;
 const hidden=(await api(admin,'/resource/dataList','POST',{filesBasesId:other.id,page:1,limit:10,fetchCount:true,searchData:{}})).dataList[0];assert.ok(hidden);
 await api(admin,'/accounts/settings','PUT',{enabled:true,username:'audit-owner',password,guestEnabled:true,guestLibraries:[lib.id]});
 await api(admin,'/auth/login','POST',{username:'audit-owner',password});
 const role=await api(admin,'/accounts/roles','POST',{name:'本轮权限验收',libraries:[lib.id]});
 const user=await api(admin,'/accounts/users','POST',{username:'audit-reader',password,roleId:role.id});
 await api(reader,'/auth/login','POST',{username:'audit-reader',password});
 await denied(reader,'临时密码用户不可访问资源','/app/data');
 await api(reader,'/auth/password','POST',{current:password,password:userPassword});
 await api(reader,'/auth/login','POST',{username:'audit-reader',password:userPassword});
 await api(guest,'/auth/login','POST',{guest:true});
 const ownerId=(await api(admin,'/auth/status')).identity.userId;
 await api(admin,'/auth/progress/'+episode,'PUT',{data:'owner-baseline'});
 const favorite=await api(admin,'/searchFavorites','POST',{filesBasesId:lib.id,searchData:{searchTextSlc:['管理员不可改写基线']}});
 const before=await api(admin,'/accounts'),resourceBefore=await api(admin,'/resource/info/'+movie.id);
 for(const [name,c] of [['用户',reader],['访客',guest]]){
  const visible=await api(c,'/app/data');check(name+'只看到授权库',visible.filesBases.length===1&&visible.filesBases[0].id===lib.id);
  check(name+'能读取授权资源',(await api(c,'/resource/info/'+movie.id)).id===movie.id);
  for(const [label,p,m,data] of [
   ['读取管理员列表','/accounts','GET'],['读取系统配置','/app/getConfig','GET'],
   ['修改管理员密码','/accounts/users','POST',{id:ownerId,username:'audit-owner',admin:true,password:'Hijack-26!'}],
   ['提升自己为管理员','/accounts/users','POST',{id:user.id,username:'audit-reader',admin:true}],
   ['创建管理员','/accounts/users','POST',{username:'intruder',admin:true,password:'Hijack-26!'}],
   ['删除管理员','/accounts/users/'+ownerId,'DELETE'],
   ['关闭用户系统','/accounts/settings','PUT',{enabled:false}],
   ['修改角色授权','/accounts/roles','POST',{id:role.id,name:role.name,libraries:[lib.id,other.id]}],
   ['删除角色','/accounts/roles/'+role.id,'DELETE'],
   ['修改公共配置','/app/setConfig','POST',{theme:'bright',isAdminLogin:false}],
   ['修改共享评星','/resource/batchSetStars','PUT',{resourceIds:[movie.id],stars:1}],
   ['新增共享片段','/videoMoments','POST',{dramaSeriesId:episode,title:'forbidden',start:1,end:2}],
   ['删除管理员收藏','/searchFavorites/'+favorite.id,'DELETE'],
   ['修改管理员收藏','/searchFavorites/'+favorite.id,'PUT',{searchData:{searchTextSlc:['hijack']}}],
   ['跨库读取资源','/resource/info/'+hidden.id,'GET'],
   ['大小写变体跨库查询','/resource/dataList','POST',{FilesBasesId:other.id,page:1,limit:10,searchData:{}}],
   ['访问文件管理','/sfm/pathDir','POST',{path:'.'}],
   ['关闭服务器','/app/shutdown','GET'],
  ]) await denied(c,name+'不能'+label,p,m,data);
  await denied(c,name+'不能伪造管理员身份头','/accounts/users','POST',{id:ownerId,username:'audit-owner',admin:true,password:'Hijack-26!'},{'X-CM-Identity':'true:'+ownerId,adminToken:'forged'});
 }
 await denied(anon,'匿名不能修改管理员','/accounts/users','POST',{id:ownerId,username:'audit-owner',admin:true,password:'Hijack-26!'});
 await api(reader,'/auth/theme','PUT',{theme:'bright',userId:ownerId,admin:true});
 await api(reader,'/auth/progress/'+episode,'PUT',{data:'reader-only',userId:ownerId});
 check('伪造管理员ID仅改变用户自身主题',(await api(reader,'/auth/status')).theme==='bright'&&(await api(admin,'/auth/status')).theme!=='bright');
 check('伪造管理员ID未覆盖管理员进度',(await api(admin,'/auth/progress/'+episode))==='owner-baseline');
 const own=await api(reader,'/searchFavorites','POST',{filesBasesId:lib.id,ownerId:ownerId,searchData:{searchTextSlc:['用户收藏']}});
 check('用户可以保存自己的收藏',(await api(reader,'/searchFavorites/'+lib.id)).some(x=>x.id===own.id));
 check('伪造ownerId未写入管理员收藏',!(await api(admin,'/searchFavorites/'+lib.id)).some(x=>x.id===own.id));
 await api(reader,'/searchFavorites/'+own.id,'DELETE');check('用户能删除自己的收藏',!(await api(reader,'/searchFavorites/'+lib.id)).some(x=>x.id===own.id));
 await denied(guest,'访客不能修改个人主题接口','/auth/theme','PUT',{theme:'bright',userId:ownerId});
 await denied(guest,'访客不能调用修改密码','/auth/password','POST',{userId:ownerId,current:password,password:'Hijack-26!'});
 await api(guest,'/auth/progress/'+episode,'PUT',{data:'guest-forged',userId:ownerId});check('访客进度请求不修改管理员记录',(await api(admin,'/auth/progress/'+episode))==='owner-baseline');
 // Browser checks use the actual Vite frontend and actual backend, no routing mocks.
 const page=await reader.newPage();await page.goto(origin+'/');await page.getByRole('tab',{name:lib.name,exact:true}).waitFor();
 check('用户页面没有新增用户管理入口',await page.getByRole('button',{name:'新增用户',exact:true}).count()===0);
 await page.goto(origin+'/setting?tab=accounts');await page.waitForURL(u=>u.pathname!=='/setting');check('用户强行导航设置被拦截',!page.url().includes('/setting'));
 await page.screenshot({path:path.join(out,'reader.jpg'),type:'jpeg',quality:85,fullPage:true});
 const gp=await guest.newPage();await gp.goto(origin+'/mobile');await gp.getByRole('button',{name:'退出',exact:true}).waitFor();
 check('访客移动端显示退出入口',await gp.getByRole('button',{name:'退出',exact:true}).isVisible());
 await gp.screenshot({path:path.join(out,'guest-mobile.jpg'),type:'jpeg',quality:85,fullPage:true});
 await gp.getByRole('button',{name:'退出',exact:true}).click();await gp.getByRole('heading',{name:'欢迎回来'}).waitFor();check('访客移动端退出回到登录页',gp.url().includes('/login'));
 await denied(guest,'退出后的访客会话失效','/app/data');
 const after=await api(admin,'/accounts');
 check('管理员账号属性未被修改',JSON.stringify(before.users.find(x=>x.id===ownerId))===JSON.stringify(after.users.find(x=>x.id===ownerId)));
 check('系统访问设置未被修改',JSON.stringify(before.settings)===JSON.stringify(after.settings));
 check('角色和授权未被修改',JSON.stringify(before.roles)===JSON.stringify(after.roles));
 check('没有新增越权账号',after.users.length===before.users.length);
 check('共享评星未被修改',(await api(admin,'/resource/info/'+movie.id)).stars===resourceBefore.stars);
 check('管理员收藏仍存在',(await api(admin,'/searchFavorites/'+lib.id)).some(x=>x.id===favorite.id));
 // Changing one's password while supplying admin's ID must only revoke one's own sessions.
 await api(reader,'/auth/password','POST',{current:userPassword,password:'Reader-New26!',userId:ownerId,id:ownerId,admin:true});
 check('用户改密不撤销管理员会话',(await api(admin,'/auth/status')).identity.authenticated);
 const verifyOwner=await client();await api(verifyOwner,'/auth/login','POST',{username:'audit-owner',password});check('管理员原密码仍可登录',(await api(verifyOwner,'/auth/status')).identity.admin);
 await api(reader,'/auth/login','POST',{username:'audit-reader',password:'Reader-New26!'});check('用户只修改了自己的密码',!(await api(reader,'/auth/status')).identity.admin);
 await api(admin,'/accounts/roles','POST',{id:role.id,name:role.name,libraries:[]});await denied(reader,'角色撤权立即阻止资源读取','/resource/info/'+movie.id);
 report.finished=new Date().toISOString();save();
} catch(e){report.errors.push(e.stack||String(e));save();process.exitCode=1;console.error(e.message)}
finally{for(const c of contexts)await c.close();await b.close();console.log(`Checks: ${report.checks.length}; errors: ${report.errors.length}`)}
