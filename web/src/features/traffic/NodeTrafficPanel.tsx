import { useEffect, useRef, useState } from 'react';
import { useApiClient, type ApiError, type NodeTraffic, type DirectionalTraffic } from '../../api';
import type { DraftNumber } from '../../api/types';
import { EmptyState, ErrorBlock, Spinner } from '../../components';

function Bytes({ value }: { value: DraftNumber }) {
  const bytes = BigInt(String(value));
  const units = ['B', 'KiB', 'MiB', 'GiB', 'TiB', 'PiB', 'EiB'];
  let unit = 0, scale = 1n;
  while (unit < units.length - 1 && bytes >= scale * 1024n) { scale *= 1024n; unit++; }
  const hundredths = (bytes * 100n + scale / 2n) / scale;
  const fraction = (hundredths % 100n).toString().padStart(2, '0').replace(/0+$/, '');
  return <span className="mono">{bytes.toString()} bytes · {(hundredths / 100n).toString()}{fraction ? `.${fraction}` : ''} {units[unit]}</span>;
}
function Directions({ title, rows }: { title: string; rows: DirectionalTraffic[] }) {
  return <>
    <h3>{title}</h3>
    {rows.length === 0 ? <EmptyState>尚无{title}记录</EmptyState> : <table className="node-table">
      <thead><tr><th>Scope ID</th><th>历史上传</th><th>历史下载</th><th>本地持久周期</th><th>行写入时间</th></tr></thead>
      <tbody>{rows.map((r) => <tr key={r.scope_id}><td className="mono">{r.scope_id}</td>
        <td><Bytes value={r.uplink_total} /></td><td><Bytes value={r.downlink_total} /></td>
        <td><Bytes value={r.cycle_usage} /></td><td className="mono">{r.updated_at}</td></tr>)}</tbody>
    </table>}
  </>;
}
export function NodeTrafficPanel({ nodeId, blocked = false, onPendingChange }: { nodeId: string; blocked?: boolean; onPendingChange?: (id: string, pending: boolean) => void }) {
  const api = useApiClient();
  const [observation, setObservation] = useState<NodeTraffic | null>(null);
  const [loading, setLoading] = useState(true);
  const [current, setCurrent] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const request = useRef(0);
  const inFlight = useRef<{ api: typeof api; nodeId: string; token: number }[]>([]);
  const busy = inFlight.current.some(r => r.api === api && r.nodeId === nodeId);
  async function reload() {
    if (blocked || inFlight.current.some(r => r.api === api && r.nodeId === nodeId)) return;
    const token = ++request.current;
    setLoading(true); setCurrent(false); setError(null);
    inFlight.current.push({ api, nodeId, token }); onPendingChange?.(nodeId, true);
    const response = await api.getNodeTraffic(nodeId);
    inFlight.current = inFlight.current.filter(r => r.token !== token); onPendingChange?.(nodeId, false);
    if (token !== request.current) return;
    if (response.ok) { setObservation(response.value); setCurrent(true); }
    else setError(response.error);
    setLoading(false);
  }
  useEffect(() => { setObservation(null); void reload(); return () => { request.current++; }; }, [api, nodeId]);
  useEffect(() => { if (blocked) { request.current++; setLoading(false); setCurrent(false); } }, [blocked]);
  return <section className="panel" aria-label="Node 持久用量">
    <div className="draft-actions"><h2>Node 持久用量 · {nodeId}</h2>
      <button type="button" disabled={blocked || loading || busy} onClick={reload}>{observation ? '刷新用量' : '读取节点用量'}</button></div>
    <p>已持久记录；采集完整性和新鲜度未证明</p>
    <p className="muted">精确 bytes 为权威，易读值按 1024 换算。A 本周期按节点当时有效模式提交，不按中心当前模式重算。</p>
    {loading ? <Spinner label="正在读取节点用量…" /> : null}
    {error ? <ErrorBlock error={error} title="本次节点用量 unavailable" /> : null}
    {observation && observation.node_id === nodeId ? <>
      <p>{current ? '本次已读观察' : '旧观察，仅供核对；不代表本次可用值'} · Controller 读取时间：<span className="mono">{observation.read_at}</span></p>
      <h3>Node A</h3>
      {observation.node ? <dl className="kv">
        <dt>历史入站合计</dt><dd><Bytes value={observation.node.inbound_total} /></dd>
        <dt>历史出站合计</dt><dd><Bytes value={observation.node.outbound_total} /></dd>
        <dt>A 本周期</dt><dd><Bytes value={observation.node.cycle_usage} /></dd>
        <dt>行写入时间</dt><dd className="mono">{observation.node.updated_at}</dd>
      </dl> : <EmptyState>准确 Node 计数缺失；A 用量不可用</EmptyState>}
      <p className="muted">下列周期是节点本地持久计数；Client 跨节点 B 账本仍在 Clients 页面。</p>
      <Directions title="Client" rows={observation.clients} />
      <Directions title="Inbound" rows={observation.inbounds} />
      <Directions title="Outbound" rows={observation.outbounds} />
    </> : null}
  </section>;
}
