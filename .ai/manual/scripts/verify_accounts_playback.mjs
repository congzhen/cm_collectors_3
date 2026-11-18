import fs from 'node:fs';
import path from 'node:path';
import assert from 'node:assert/strict';
import {browser,base} from './browser.mjs';
const out=path.join(base,'.local/accounts-live-test'),origin='http://127.0.0.1:18346';
const prior=JSON.parse(fs.readFileSync(path.join(out,'report.json'),'utf8'));
const b=await browser(),context=await b.newContext({viewport:{width:1440,height:1000}}),p=await context.newPage();
const errors=[];p.on('response',async r=>{if(r.status()>=400)errors.push({url:r.url().replace(/(tvKey|mediaKey)=[^&]+/g,'$1=[redacted]'),status:r.status(),post:r.request().postData(),body:(await r.text().catch(()=>'' )).slice(0,700)})});p.on('pageerror',e=>errors.push({error:e.message}));
async function api(route,data){const r=await context.request.post(origin+'/api'+route,{data});const j=await r.json();assert.ok(r.ok()&&j.status!==false,j.msg);return j.data}
try{
 try {
  await api('/auth/login',{username:'accept-reader',password:'Demo-Reset-2026!'});
  await api('/auth/password',{current:'Demo-Reset-2026!',password:'Demo-Final-2026!'});
 } catch { /* A rerun after changing the disposable test password uses the final password. */ }
 await api('/auth/login',{username:'accept-reader',password:'Demo-Final-2026!'});
 await p.goto(origin,{waitUntil:'networkidle'});await p.waitForTimeout(1500);
 await p.screenshot({path:path.join(out,'reader-loaded.jpg'),type:'jpeg',quality:85});
 console.log('HOME', (await p.locator('body').innerText()).slice(-1800));console.log('ERRORS',JSON.stringify(errors));
 await p.goto(origin+'/play/moviesMobile/'+prior.data.resource+'/'+prior.data.episode,{waitUntil:'domcontentloaded'});
 const video=p.locator('video').first();await video.waitFor({state:'attached'});
 await video.evaluate(async el=>{el.muted=true;await el.play()});
 await p.waitForFunction(()=>{const v=document.querySelector('video');return v&&v.currentTime>1},{},{timeout:30000});
 console.log('VIDEO',await video.evaluate(el=>({time:el.currentTime,duration:el.duration,ready:el.readyState})));
 await p.screenshot({path:path.join(out,'reader-playback.jpg'),type:'jpeg',quality:85});
 fs.writeFileSync(path.join(out,'playback.json'),JSON.stringify({errors,played:true},null,2));
}finally{fs.writeFileSync(path.join(out,'playback-errors.json'),JSON.stringify(errors,null,2));await b.close()}
