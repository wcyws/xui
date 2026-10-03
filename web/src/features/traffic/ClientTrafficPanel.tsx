import { useEffect, useRef, useState } from 'react';
import { useApiClient, type ApiError, type ClientTraffic } from '../../api';
import type { DraftNumber } from '../../api/types';
import { EmptyState, ErrorBlock, Spinner } from '../../components';

function Bytes({ value }: { value: DraftNumber }) {
  const bytes = BigInt(String(value));
  const units = ['B', 'KiB', 'MiB', 'GiB', 'TiB', 'PiB', 'EiB'];
  let unit = 0;
  let scale = 1n;
  while (unit < units.length - 1 && bytes >= scale * 1024n) { scale *= 1024n; unit++; }
  const hundredths = (bytes * 100n + scale / 2n) / scale;
  const fraction = (hundredths % 100n).toString().padStart(2, '0').replace(/0+$/, '');
  const readable = `${hundredths / 100n}${fraction ? `.${fraction}` : ''} ${units[unit]}`;
  return <span className="mono">{bytes.toString()} bytes · {readable}</span>;
}

export function ClientTrafficPanel({ clientId }: { clientId: string }) {
  const api = useApiClient();
  const [ledger, setLedger] = useState<ClientTraffic | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<ApiError | null>(null);
  const request = useRef(0);

  async function reload() {
    const token = ++request.current;
    setLoading(true);
    setError(null);
    setLedger(null);
    const result = await api.getClientTraffic(clientId);
    if (token !== request.current) return;
    if (result.ok) setLedger(result.value);
    else setError(result.error);
    setLoading(false);
  }
  useEffect(() => { void reload(); return () => { request.current++; }; }, [api, clientId]);

  return <section className="panel" aria-label="Client B 账本">
    <div className="draft-actions">
      <h2>Client B 账本 · {clientId}</h2>
      <button type="button" disabled={loading} onClick={reload}>刷新账本</button>
    </div>
    <p className="muted">中心持久账本；精确 bytes 为权威，易读值按 1024 换算。</p>
    <p>本次账本读取无法确认节点当前同步与执行状态</p>
    {loading ? <Spinner label="正在读取账本…" /> : null}
    {error ? <>
      <ErrorBlock error={error} title="账本读取失败" />
      <pre className="draft-json">{JSON.stringify({ code: error.code, request_id: error.requestId, details: error.details }, null, 2)}</pre>
    </> : null}
    {ledger ? <>
      <h3>全局 B 用量</h3>
      {ledger.usage ? <dl className="kv">
        <dt>本周期上传</dt><dd><Bytes value={ledger.usage.cycle_uplink} /></dd>
        <dt>本周期下载</dt><dd><Bytes value={ledger.usage.cycle_downlink} /></dd>
        <dt>历史累计上传</dt><dd><Bytes value={ledger.usage.lifetime_uplink} /></dd>
        <dt>历史累计下载</dt><dd><Bytes value={ledger.usage.lifetime_downlink} /></dd>
        <dt>中心最后入账时间</dt><dd className="mono">{ledger.usage.received_at}</dd>
      </dl> : <EmptyState>尚无全局 B 用量记录</EmptyState>}
      <h3>全部节点已入账历史贡献</h3>
      <p className="muted">每节点已入账 lifetime 贡献，包含历史解绑节点；不是每节点 B 周期或实时流量。</p>
      {ledger.watermarks.length === 0 ? <EmptyState>尚无节点贡献记录</EmptyState> : <table className="node-table">
        <thead><tr><th>Node ID</th><th>已入账 lifetime 上传</th><th>已入账 lifetime 下载</th><th>来源</th><th>源记录更新时间</th><th>中心接收时间</th></tr></thead>
        <tbody>{ledger.watermarks.map((w) => <tr key={w.node_id}>
          <td className="mono">{w.node_id}</td>
          <td><Bytes value={w.uplink_high_watermark} /></td><td><Bytes value={w.downlink_high_watermark} /></td>
          <td className="mono">{w.source}</td><td className="mono">{w.source_updated_at}</td><td className="mono">{w.received_at}</td>
        </tr>)}</tbody>
      </table>}
    </> : null}
  </section>;
}
