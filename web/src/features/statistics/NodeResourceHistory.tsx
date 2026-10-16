import {useEffect,useRef,useState,type FormEvent} from 'react';
import {useApiClient} from '../../api/context';
import type {HistoryResource,NodeResourceHistory as History,NodeResourceHistoryQuery} from '../../api';
import type {ApiError} from '../../api/errors';
import {ResourceDetails} from './NodeResourceHistoryDetails';
import {resourceMetrics,ResourceHistoryChart} from './NodeResourceHistoryChart';

type Query=NodeResourceHistoryQuery & {nodeId:string};
type State={generation:number;query:Query;data:History|null;error:ApiError|null;loading:boolean};
export function NodeResourceHistory({nodeId}:{nodeId:string|null}) {
 const api=useApiClient();
 const [resource,setResource]=useState<HistoryResource>('system');
 const [from,setFrom]=useState(''),[to,setTo]=useState(''),[limit,setLimit]=useState('200');
 const [metricId,setMetricId]=useState('cpu');
 const generation=useRef(0);
 const identity=useRef({api,nodeId,resource,from,to,limit});
 if(identity.current.api!==api || identity.current.nodeId!==nodeId || identity.current.resource!==resource || identity.current.from!==from || identity.current.to!==to || identity.current.limit!==limit){generation.current++;identity.current={api,nodeId,resource,from,to,limit};}
 const [state,setState]=useState<State|null>(null);
 useEffect(()=>()=>{generation.current++;},[]);
 const current=state?.generation===generation.current ? state : null;
 function invalidate(){generation.current++;setState(null);}
 async function load(query:Query,cursor?:string) {
  const token=++generation.current;
  const previous=cursor ? current?.data ?? null : null;
  setState({generation:token,query,data:previous,error:null,loading:true});
  const result=await api.getNodeResourceHistory(query.nodeId,{resource:query.resource,from:query.from,to:query.to,limit:query.limit,...(cursor?{cursor}:{})});
  if(token!==generation.current)return;
  if(!result.ok){setState({generation:token,query,data:previous,error:result.error,loading:false});return;}
  setState({generation:token,query,data:previous?{...result.value,items:[...previous.items,...result.value.items]}:result.value,error:null,loading:false});
 }
 function submit(e:FormEvent){e.preventDefault();if(nodeId)void load({nodeId,resource,from,to,limit:Number(limit)});}
 const data=current?.data;
 const metrics=data?resourceMetrics(data):[];
 const metric=metrics.find(m=>m.id===metricId) ?? metrics[0];
 return <section aria-label="Node 资源接收观察历史" className="panel resource-history">
  <h2>系统 / Xray / 在线 Client 身份历史</h2>
  <p>独立查询当前所选 Node。UTC [from,to) 右端不含；中心 received_at 不是统一 Node 采样时钟，read_at 仅本次页读取完成，duration_ns 为耗时。</p>
  <p>CPU busy 为本次 100ms（以原 interval 为准）；load 为 1/5/15 分钟。逐网卡含 loopback/virtual，RX/TX 是独立累计 B，非速率或代理 A/B 流量。自动 restart 为可清零的 systemd NRestarts，非总重启；listeners 是监听 socket，非活跃连接或用户数。近邻非原子历史点不推当前 ready、代理、已应用或施限。</p>
  <p>在线 Client 身份按每点原列表计数，仅成功空集合表示 0；缺段或失败不可用。UTC 范围按中心接收时间筛选，每点 observed_at 是原 Node 观察，received_at 是原接收，read_at 是本次读页。历史身份观察不代表现在在线、自然人数、IP 或连接数；不由两点推连续在线、上线/下线时刻或时长。</p>
  <form onSubmit={submit} className="statistics-query" aria-label="资源历史查询">
   <label>资源<select aria-label="资源" value={resource} onChange={e=>{invalidate();setResource(e.target.value as HistoryResource);setMetricId(e.target.value==='system'?'cpu':e.target.value==='xray'?'rss':'online');}}><option value="system">system</option><option value="xray">Xray</option><option value="xray_online">在线 Client 身份</option></select></label>
   <label>资源 from (UTC RFC3339)<input aria-label="资源 from" required value={from} onChange={e=>{invalidate();setFrom(e.target.value);}} placeholder="2026-10-16T00:00:00Z"/></label>
   <label>资源 to (UTC RFC3339，右端不含)<input aria-label="资源 to" required value={to} onChange={e=>{invalidate();setTo(e.target.value);}} placeholder="2026-10-17T00:00:00Z"/></label>
   <label>资源每批点数<input aria-label="资源每批点数" type="number" min="1" max="500" required value={limit} onChange={e=>{invalidate();setLimit(e.target.value);}}/></label>
   <button type="submit" disabled={!nodeId}>查询资源历史</button>
  </form>
  {!current ? <p>选择 Node 和独立资源范围后显式查询；初始不读取资源。</p> : <>
   <p>所查资源 {current.query.resource}；Node {current.query.nodeId}；完整范围 [{data?.from??current.query.from}, {data?.to??current.query.to})；每批 {current.query.limit} 点。</p>
   <button onClick={()=>void load(current.query)}>重读资源当前范围</button>
   {current.loading && <p role="status">正在读取资源历史…</p>}
   {current.error && <><p>{data?'资源续读失败；已加载事实保留，本次快照尚未读完。':'资源历史读取失败。'}</p><p role="alert">{current.error.code??current.error.cause}：{current.error.message} {current.error.requestId?`request_id=${current.error.requestId}`:''}</p></>}
   {data && <>
    <p>本次页读取完成 read_at：{data.read_at}</p>
    <p>已加载 {data.items.length} 点；首个接收时间：{data.items[0]?.received_at??'—'}；最后接收时间：{data.items.at(-1)?.received_at??'—'}；{data.next_cursor?'还有记录':'已读完本次快照'}。</p>
    {data.items.length===0?<p>此范围没有资源接收记录（含尚未采集 Node）；未补零。</p>:<>
     <label>资源指标<select aria-label="资源指标" value={metric?.id} onChange={e=>setMetricId(e.target.value)}>{metrics.map(m=><option key={m.id} value={m.id}>{m.label} ({m.unit||'原值'})</option>)}</select></label>
     {metric && <ResourceHistoryChart data={data} metric={metric}/>}
     <div className="statistics-table"><table><caption>精确资源原值与接收时间</caption><thead><tr>{['sample_id','received_at (UTC)','duration_ns','段状态',metric?`${metric.label} (${metric.unit||'原值'})`:'指标','完整资源'].map(h=><th key={h}>{h}</th>)}</tr></thead><tbody>
      {data.items.map(i=><tr key={i.sample_id}><td>{i.sample_id}</td><td>{i.received_at}</td><td>{i.section ? `${i.section.duration_ns} ns` : '未取得'}</td><td>{i.section === null ? '旧记录缺在线段（未取得）' : i.section.error ?? '成功'}</td><td>{i.section === null ? '未取得（缺段）' : i.section.error !== null ? '段失败' : metric?.value(i) ?? '未取得（unavailable）'}</td><td>{i.section === null ? <p>原记录未采集在线身份；不补零或回填。</p> : i.section.error !== null ? <p>段采集失败，value 不作为成功显示。</p> : <details><summary>展开 sample {i.sample_id} 资源</summary><ResourceDetails resource={data.resource} value={i.section.value}/></details>}</td></tr>)}
     </tbody></table></div>
    </>}
    {data.next_cursor && <button disabled={current.loading} onClick={()=>void load(current.query,data.next_cursor!)}>{current.error?'重试资源继续加载':'继续加载资源'}</button>}
   </>}
  </>}
 </section>;
}
