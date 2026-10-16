import type { NodeResourceHistory, NodeResourceHistoryItem, SavedSystem, SavedXray, SavedXrayOnline } from '../../api/types';
export type ResourceMetric = { id:string; label:string; unit:string; value:(i:NodeResourceHistoryItem) => string | null };
export function resourceMetrics(data:NodeResourceHistory):ResourceMetric[] {
 const metrics:ResourceMetric[] = [];
 if (data.resource === 'xray_online') {
  metrics.push({id:'online',label:'在线 Client 身份数',unit:'身份',value:i=> i.section && i.section.error === null && i.section.value !== null ? String((i.section.value as SavedXrayOnline).client_ids.length) : null});
 } else if (data.resource === 'system') {
  const field = (id:string, label:string, unit:string, section:keyof SavedSystem, get:(s:SavedSystem) => string | number | null | undefined) => metrics.push({id,label,unit,value:i => {
   const s=i.section?.value as SavedSystem;
   if (!i.section || i.section.error !== null || s.unavailable?.[section]) return null;
   const v=get(s);return v === null || v === undefined ? null : String(v);
  }});
  field('cpu','CPU busy','%', 'cpu',s=>s.cpu?.usage_percent);
  for(const k of ['load1','load5','load15'] as const) field(k,k,'', 'load',s=>s.load?.[k]);
  for(const group of ['memory','swap','disk'] as const) {
   const keys=group==='memory' ? ['total_bytes','available_bytes','used_bytes'] as const : ['total_bytes','free_bytes','used_bytes'] as const;
   for(const key of keys) field(`${group}.${key}`,`${group} ${key}`,'B',group,s=>(s[group] as Record<string,string> | null)?.[key]);
  }
  field('uptime','Uptime','s','uptime',s=>s.uptime?.seconds);
  const names=new Set(data.items.filter(i=>i.section?.error===null).flatMap(i=>(i.section!.value as SavedSystem).network?.map(n=>n.name) ?? []));
  for(const name of names) for(const [direction,key] of [['RX','received_bytes'],['TX','sent_bytes']] as const) field(`${direction}:${name}`,`${name} 累计 ${direction}`,'B','network',s=>s.network?.find(n=>n.name===name)?.[key]);
 } else {
  for(const [id,label,unit] of [['rss','Xray RSS','B'],['restart','自动重启计数','次']] as const) metrics.push({id,label,unit,value:i=>{
   const x=i.section?.value as SavedXray;
   if(!i.section || i.section.error!==null || x.unavailable?.[id==='rss'?'runtime':'automatic_restart_count'])return null;
   return id==='rss' ? x.runtime?.rss_bytes ?? null : x.automatic_restart_count;
  }});
 }
 return metrics;
}
function nanos(at:string):bigint {
 const [seconds,fraction='']=at.slice(0,-1).split('.');
 return BigInt(Date.parse(seconds+'Z'))*1000000n+BigInt(fraction.padEnd(9,'0'));
}
export function ResourceHistoryChart({data,metric}: {data:NodeResourceHistory;metric:ResourceMetric}) {
 const points=data.items.flatMap(item=>{const value=metric.value(item);return value===null?[]:[{item,value}];});
 const values=points.map(p=>Number(p.value)),min=Math.min(0,...values),max=Math.max(0,...values);
 const from=nanos(data.from),to=nanos(data.to);
 return <figure><figcaption>{metric.label} ({metric.unit || '原值'}) · received_at 离散点，坐标近似</figcaption>
  {points.length===0 && <p>此指标没有可绘制点：段失败或字段未取得；未补零。</p>}
  <svg role="img" aria-label="资源接收时间点图" viewBox="0 0 720 190">
   <line x1="42" y1="18" x2="42" y2="150" stroke="currentColor"/><line x1="42" y1="150" x2="700" y2="150" stroke="currentColor"/>
   <text x="44" y="13">{max}</text><text x="2" y="150">{min}</text>
   {points.map(({item,value})=><circle key={item.sample_id} data-sample-id={item.sample_id} cx={42+Number(nanos(item.received_at)-from)/Number(to-from)*658} cy={150-(max===min?0:(Number(value)-min)/(max-min))*126} r="4" fill="#4cb6ed"><title>{`sample ${item.sample_id} · ${item.received_at} · ${metric.label}: ${value} ${metric.unit}`}</title></circle>)}
   <text x="42" y="174" fontSize="10">{data.from}</text><text x="700" y="188" textAnchor="end" fontSize="10">{data.to} (不含)</text>
  </svg>
 </figure>;
}
