import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import {spawnSync} from 'node:child_process';
import {pathToFileURL} from 'node:url';

const [out,base,label,modulePath,chrome,db,python]=process.argv.slice(2);
const f=JSON.parse(await fs.readFile(out+'/browser-input.json'));
const {chromium}=await import(pathToFileURL(modulePath));
const browser=await chromium.launch({executablePath:chrome,headless:true,args:['--no-sandbox','--disable-dev-shm-usage']});
const requests=[],responses=[],checks=[];
let faulted=false;
let originalStoredTime;
function timestampFault(restore) {
  if(!restore) {
    const r=spawnSync(python,['-c',"import sqlite3,sys;c=sqlite3.connect(sys.argv[1]);print(c.execute('SELECT received_at FROM node_observations WHERE node_id=?',(sys.argv[2],)).fetchone()[0])",db,f.nodes[0].node_id],{encoding:'utf8'});
    assert.equal(r.status,0,r.stderr);originalStoredTime=r.stdout.trim();
  }
  const r=spawnSync(python,['-c',"import sqlite3,sys;c=sqlite3.connect(sys.argv[1]);c.execute('UPDATE node_observations SET received_at=? WHERE node_id=?',(sys.argv[2],sys.argv[3]));c.commit()",db,restore?originalStoredTime:'invalid-read-time',f.nodes[0].node_id],{encoding:'utf8'});
  assert.equal(r.status,0,r.stderr);faulted=!restore;
}
try {
  const page=await browser.newPage({viewport:{width:1600,height:1100}});
  page.on('request',r=>{if(r.url().includes('/api/v1/'))requests.push({method:r.method(),path:new URL(r.url()).pathname,at:Date.now()});});
  page.on('response',r=>{if(f.nodes.some(n=>new URL(r.url()).pathname===`/api/v1/nodes/${n.node_id}`))responses.push(r);});
  await page.goto(base+'/');
  const overview=page.getByRole('region',{name:'跨 Node 最近已保存在线身份总览',exact:true});
  const resource=index=>page.getByRole('article',{name:'Node '+f.nodes[index].alias,exact:true}).getByRole('region',{name:'最近已保存资源',exact:true});
  const capture=async suffix=>{
    await fs.writeFile(out+'/'+label+'-'+suffix+'.txt',await page.locator('main').innerText());
    await page.screenshot({path:out+'/'+label+'-'+suffix+'.png',fullPage:true});
  };
  async function verify() {
    await overview.getByText(/成功覆盖：\d+ \/ \d+/).waitFor();
    await page.waitForFunction(()=>!document.querySelector('[aria-label="每 Node 在线观察覆盖"]')?.textContent.includes('正在读取详情'));
    const details=[];
    for(const n of f.nodes) {
      const response=responses.filter(r=>new URL(r.url()).pathname===`/api/v1/nodes/${n.node_id}`).at(-1);
      assert.equal(response.status(),200);
      const envelope=await response.json(),d=envelope.data;
      assert.equal(d.node.id,n.node_id);details.push(d);
      const expected=f.expected.find(e=>e.node.id===n.node_id);
      assert.deepEqual(d.observation,expected.observation,'saved raw/HTTP source and timestamps must persist');
      if(d.observation?.xray_online?.error===null&&d.observation.xray_online.value) {
        const section=resource(f.nodes.indexOf(n)).getByRole('region',{name:'最近采集在线 Client 身份',exact:true});
        const v=d.observation.xray_online.value;
        await section.getByText('身份数：'+v.client_ids.length,{exact:true}).waitFor();
        assert.deepEqual(await section.locator('ul li').allTextContents(),v.client_ids);
        const text=await section.innerText();for(const at of [v.observed_at,d.observation.received_at,d.read_at])assert.ok(text.includes(at),at);
      }
    }
    const available=details.filter(d=>d.observation?.xray_online?.error===null&&d.observation.xray_online.value);
    const complete=available.length===f.nodes.length;
    const ids=[...new Set(available.flatMap(d=>d.observation.xray_online.value.client_ids))].sort();
    const text=await overview.innerText();
    assert.ok(text.includes(`成功覆盖：${available.length} / ${f.nodes.length}`));
    if(!available.length)assert.ok(text.includes('没有成功来源'));
    else if(!complete&&!ids.length)assert.ok(text.includes('无法确定跨 Node 去重总数'));
    else assert.ok(text.includes(`${complete?'去重身份总数':'已取得来源去重身份数'}：${ids.length}`));
    const list=overview.getByRole('list',{name:'跨 Node 原 ClientID',exact:true});
    if(ids.length) {
      assert.deepEqual(await list.locator(':scope > li > strong').allTextContents(),ids);
      for(const id of ids) {
        const table=list.getByRole('table',{name:`ClientID ${id} 的全部来源`,exact:true});
        const actual=await table.locator('tbody tr').evaluateAll(rows=>rows.map(r=>Array.from(r.querySelectorAll('td'),n=>n.textContent)));
        const expected=available.filter(d=>d.observation.xray_online.value.client_ids.includes(id)).map(d=>{
          const v=d.observation.xray_online.value,n=f.nodes.find(n=>n.node_id===v.node_id);
          return [n.alias+' / '+v.node_id,v.source,v.revision_id,v.core_type+' / '+v.core_version,v.observed_at,d.observation.received_at,d.read_at];
        });
        const byNode=(a,b)=>a[0]<b[0]?-1:a[0]>b[0]?1:0;
        assert.deepEqual(actual.sort(byNode),expected.sort(byNode),'all actual Node/source/revision/Core/three times for '+id);
      }
    } else assert.equal(await list.count(),0);
    checks.push({details,client_ids:ids,successful_nodes:available.length,configured_nodes:f.nodes.length});
    return details;
  }
  const first=await verify();await capture('initial');
  if(f.mode==='failure-recovery') {
    timestampFault(false);
    const failed=page.waitForResponse(r=>new URL(r.url()).pathname===`/api/v1/nodes/${f.nodes[0].node_id}`&&r.status()===500);
    await resource(0).getByRole('button',{name:'重读已保存资源',exact:true}).click();
    const response=await failed,body=await response.json();assert.equal(body.ok,false);assert.equal(body.error.code,'INTERNAL_ERROR');assert.ok(body.request_id);assert.equal(body.data,undefined);
    await overview.getByText(/INTERNAL_ERROR/).waitFor();
    assert.ok(!(await overview.innerText()).includes('去重身份总数：'));
    assert.ok(!(await resource(0).innerText()).includes(first[0].read_at));
    await fs.writeFile(out+'/'+label+'-safe500.json',JSON.stringify(body,null,2));await capture('real-read-error');
    timestampFault(true);
    await resource(0).getByRole('button',{name:'重读已保存资源',exact:true}).click();
    await overview.getByText('去重身份总数：3',{exact:true}).waitFor();await verify();await capture('same-page-restored');
  }
  if(f.mode==='static'||f.mode==='reopened'||f.mode==='live') {
    // The page's existing 30-second timer must read each detail exactly once.
    const initialCounts=f.nodes.map(n=>requests.filter(r=>r.path===`/api/v1/nodes/${n.node_id}`).length);
    await page.waitForResponse(r=>new URL(r.url()).pathname===`/api/v1/nodes/${f.nodes[0].node_id}`&&r.status()===200,{timeout:40000});
    await overview.getByText('去重身份总数：3',{exact:true}).waitFor();
    const periodic=await verify();
    for(let i=0;i<f.nodes.length;i++) {
      assert.notEqual(periodic[i].read_at,first[i].read_at);
      assert.equal(requests.filter(r=>r.path===`/api/v1/nodes/${f.nodes[i].node_id}`).length,initialCounts[i]+1);
    }
    for(const [i,name] of [[0,'重读已保存资源'],[1,'重读已保存流量']]) {
      const count=responses.length;
      await resource(i).getByRole('button',{name,exact:true}).click();
      await overview.getByText('去重身份总数：3',{exact:true}).waitFor();await verify();assert.equal(responses.length,count+1);
    }
    const count=responses.length;
    await resource(0).getByRole('button',{name:'重读中心 A 设置',exact:true}).click();
    await resource(0).getByText('中心 A quota_bytes (B)，0 为 0，非无限',{exact:true}).waitFor();assert.equal(responses.length,count);
    checks.push({existing_refresh_seconds:30,no_duplicate_details:true,manual_resource_and_traffic:true,independent_A:true});await capture('refreshed');
  }
  assert.ok(requests.length>0&&requests.every(r=>r.method==='GET'));
  const http=[];for(const r of responses)http.push({path:new URL(r.url()).pathname,status:r.status(),body:await r.json()});
  await fs.writeFile(out+'/'+label+'-requests.json',JSON.stringify(requests,null,2));
  await fs.writeFile(out+'/'+label+'-http.json',JSON.stringify(http,null,2));
  await fs.writeFile(out+'/'+label+'-checks.json',JSON.stringify(checks,null,2));
  console.log(label+': exact union, all sources/three times, shared detail DOM and GET-only verified');
} finally {
  if(faulted)timestampFault(true);
  await browser.close();
}
