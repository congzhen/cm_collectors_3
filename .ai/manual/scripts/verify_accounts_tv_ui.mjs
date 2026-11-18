import fs from 'node:fs';
import path from 'node:path';
import assert from 'node:assert/strict';
import {browser,base} from './browser.mjs';
const origin='http://127.0.0.1:18346',out=path.join(base,'.local/accounts-live-test');
const prior=JSON.parse(fs.readFileSync(path.join(out,'report.json'),'utf8'));
const b=await browser();
try{
 const c=await b.newContext({viewport:{width:1440,height:1000}}),p=await c.newPage();
 await p.goto(origin+'/setting?tab=tvbox');await p.getByRole('button',{name:'新增订阅',exact:true}).click();
 const d=p.getByRole('dialog');await d.locator('input').first().fill('分片实际播放测试');await d.locator('.el-select').click();await p.getByRole('option',{name:'山海影像',exact:true}).click();await p.keyboard.press('Escape');await d.getByRole('button',{name:'保存',exact:true}).click();await d.waitFor({state:'hidden'});
 const address=await p.locator('.el-alert input').inputValue();assert.ok(address.includes('tvKey='));
 const key=new URL(address).searchParams.get('tvKey');
 const playlist=await c.request.get(origin+'/api/video/m3u8/'+prior.data.episode+'/v.m3u8?tvKey='+key);assert.ok(playlist.ok());
 const segment=(await playlist.text()).split('\n').find(x=>x.trim()&&!x.startsWith('#'));assert.ok(segment);
 const url=new URL(segment,playlist.url());assert.equal(url.origin,origin);
 const response=await c.request.get(url.href,{timeout:60000});const bytes=await response.body();assert.ok(response.ok()&&bytes.length>188,'real HLS segment required');
 // Keep credentials out of screenshots and the persistent report.
 await p.locator('.el-alert input').evaluate(el=>{el.value=el.value.replace(/tvKey=.*/,'tvKey=[已隐藏]')});
 await p.screenshot({path:path.join(out,'tvbox-ui.jpg'),type:'jpeg',quality:85,fullPage:true});
 fs.writeFileSync(path.join(out,'tvbox.json'),JSON.stringify({uiCreated:true,playlist:true,segmentStatus:response.status(),segmentBytes:bytes.length,physicalDeviceTested:false},null,2));
 console.log('PASS 界面创建真实TVBox订阅、读取HLS列表与真实视频分片',response.status(),bytes.length);
}finally{await b.close()}
