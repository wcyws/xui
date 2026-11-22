import type { ReactNode } from 'react';
import type { HistoryResource, SavedSystem, SavedXray, SavedXrayOnline } from '../../api/types';

function Field({label, value, unavailable}: {label:string; value:ReactNode; unavailable?:string}) {
 return <div><dt>{label}</dt><dd>{unavailable || value === null || value === undefined ? '未取得（不可用）' : value}</dd></div>;
}
export function ResourceDetails({resource, value}: {resource:HistoryResource; value:SavedSystem | SavedXray | SavedXrayOnline | null}) {
 if (value === null) return <p>未取得（不可用）</p>;
 if (resource === 'xray_online') {
  const online = value as SavedXrayOnline;
  return <dl className="kv">
   <Field label="节点 ID" value={online.node_id}/>
   <Field label="在线客户端身份数" value={online.client_ids.length}/>
   <Field label="全部原 ClientID" value={online.client_ids.length === 0 ? '可信成功空集合（0 个身份）' : <ul>{online.client_ids.map(id=><li key={id}>{id}</li>)}</ul>}/>
   <Field label="来源" value={online.source}/>
   <Field label="修订 ID" value={online.revision_id}/>
   <Field label="内核类型 / 版本" value={`${online.core_type} / ${online.core_version}`}/>
   <Field label="节点 observed_at（原观察时刻）" value={online.observed_at}/>
  </dl>;
 }
 if (resource === 'system') {
  const s = value as SavedSystem;
  return <dl className="kv">
   <Field label="CPU 使用率（%）· 本次采样间隔（毫秒）" unavailable={s.unavailable?.cpu} value={s.cpu ? `${s.cpu.usage_percent} % · ${s.cpu.sample_interval_ms} ms` : null}/>
   <Field label="Load 1 / 5 / 15 分钟" unavailable={s.unavailable?.load} value={s.load ? `${s.load.load1} / ${s.load.load5} / ${s.load.load15}` : null}/>
   <Field label="内存总量 / 可用 / 已用（B）" unavailable={s.unavailable?.memory} value={s.memory ? `${s.memory.total_bytes} / ${s.memory.available_bytes} / ${s.memory.used_bytes} B` : null}/>
   <Field label="交换空间总量 / 空闲 / 已用（B）" unavailable={s.unavailable?.swap} value={s.swap ? `${s.swap.total_bytes} / ${s.swap.free_bytes} / ${s.swap.used_bytes} B` : null}/>
   <Field label="磁盘路径 · 总量 / 空闲 / 已用（B）" unavailable={s.unavailable?.disk} value={s.disk ? `${s.disk.path} · ${s.disk.total_bytes} / ${s.disk.free_bytes} / ${s.disk.used_bytes} B` : null}/>
   <Field label="逐网卡累计 RX / TX (B)" unavailable={s.unavailable?.network} value={s.network === null ? null : s.network.length === 0 ? '成功空集合' : <ul>{s.network.map((n,i) => <li key={i}>{n.name} · 接收 {n.received_bytes} B · 发送 {n.sent_bytes} B</li>)}</ul>}/>
   <Field label="运行时长（秒）" unavailable={s.unavailable?.uptime} value={s.uptime?.seconds}/>
   <Field label="内核版本" unavailable={s.unavailable?.kernel} value={s.kernel?.release}/>
   {Object.keys(s.unavailable ?? {}).length > 0 && <Field label="不可用字段" value={Object.keys(s.unavailable!).join(', ')}/>}
  </dl>;
 }
 const x = value as SavedXray;
 return <dl className="kv">
  <Field label="进程 ID / 常驻内存（B）" unavailable={x.unavailable?.runtime} value={x.runtime ? `${x.runtime.pid} / ${x.runtime.rss_bytes} B` : null}/>
  <Field label="Runtime started_at（非观察时刻）" unavailable={x.unavailable?.runtime} value={x.runtime?.started_at}/>
  <Field label="进程退出状态" unavailable={x.unavailable?.runtime} value={x.runtime?.exit_status}/>
  <Field label="版本" unavailable={x.unavailable?.version} value={x.version}/>
  <Field label="自动重启次数（systemd NRestarts，可清零，非总重启）" unavailable={x.unavailable?.automatic_restart_count} value={x.automatic_restart_count}/>
  <Field label="Listeners protocol / address / port（监听 socket，非活跃连接或用户数）" unavailable={x.unavailable?.listeners} value={x.listeners === null ? null : x.listeners.length === 0 ? '成功空集合' : <ul>{x.listeners.map((l,i) => <li key={i}>{l.protocol} / {l.address} / {l.port}</li>)}</ul>}/>
  {Object.keys(x.unavailable ?? {}).length > 0 && <Field label="不可用字段" value={Object.keys(x.unavailable!).join(', ')}/>}
 </dl>;
}
