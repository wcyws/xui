import { ExportRowSummary } from './ExportRowSummary';
import { stringify } from 'lossless-json';
import { useEffect, useRef, useState } from 'react';
import { useApiClient, type ApiError } from '../../api';
import type { AllClientsExportResult, StaticExportRequest } from '../../api/types';
import { ErrorBlock, Spinner } from '../../components';

export function AllClientsExportDialog({ clients, version, onRemove, onClear }: {
  clients: StaticExportRequest[]; version: number; onRemove: (id: string) => void; onClear: () => void;
}) {
  const api = useApiClient();
  const [open, setOpen] = useState(false);
  const [result, setResult] = useState<AllClientsExportResult | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [pending, setPending] = useState(false);
  const request = useRef(0);
  useEffect(() => {
    request.current++; setResult(null); setError(null); setPending(false);
    return () => { request.current++; };
  }, [api, clients, version]);
  async function preview() {
    const token = ++request.current;
    setPending(true); setResult(null); setError(null);
    const response = await api.exportAllClients({ clients });
    if (token !== request.current) return;
    if (response.ok) setResult(response.value); else setError(response.error);
    setPending(false);
  }
  function download() {
    if (!result?.artifact) return;
    const artifact = result.artifact;
    const bytes = Uint8Array.from(atob(artifact.content), c => c.charCodeAt(0));
    const url = URL.createObjectURL(new Blob([bytes], { type: artifact.media_type }));
    const a = document.createElement('a'); a.href = url; a.download = artifact.filename; a.click(); URL.revokeObjectURL(url);
  }
  return <section className="panel" aria-label="客户端 ZIP 导出清单">
    <h2>客户端 ZIP（{clients.length}）</h2>
    <p>在“导出静态链接”中添加已保存客户端的连接。再次添加同一客户端会替换清单中的原请求。</p>
    {clients.map(client => <article key={client.client_id}>
      <p>{client.client_id} · {client.source ?? 'applied'} · {client.format}</p>
      <p>{client.selection.map(s => `${s.node_id} / ${s.inbound_id} → ${s.endpoint_source === 'hostname_binding' ? `主机名绑定（${client.source ?? 'applied'}）· 对外端口 ${s.advertised.port}` : `${s.advertised.host}:${s.advertised.port}`}`).join('; ')}</p>
      <button type="button" onClick={() => onRemove(client.client_id)}>移除 {client.client_id} 的 ZIP 条目</button>
    </article>)}
    <button type="button" disabled={clients.length === 0} onClick={() => setOpen(true)}>打开客户端 ZIP</button>
    <button type="button" disabled={clients.length === 0} onClick={onClear}>清空 ZIP 清单</button>
    {open ? <section role="dialog" aria-label="批量导出客户端 ZIP">
      <button type="button" disabled={clients.length === 0 || pending} onClick={preview}>预览客户端 ZIP</button>
      <button type="button" disabled={!result?.artifact || pending} onClick={download}>下载 xui-all-clients.zip</button>
      <button type="button" onClick={() => { request.current++; setPending(false); setResult(null); setError(null); setOpen(false); }}>关闭客户端 ZIP</button>
      {pending ? <Spinner label="正在读取 ZIP 数据来源…" /> : null}
      {error ? <ErrorBlock error={error} title="客户端 ZIP 导出失败" /> : null}
      {result && !result.artifact ? <p role="status">无法生成 ZIP。请逐项核对，所选连接必须全部可以导出。</p> : null}
      {result?.clients.map(client => <article key={client.client_id} aria-label={`ZIP 结果 ${client.client_id}`}>
        <h3>{client.client_id} · {client.entry_name ?? '暂无可下载文件'}</h3>
        {client.result.rows.map(row => <article key={row.inbound_id}>
          <ExportRowSummary row={row} />
          <details><summary>来源与观测记录</summary><pre>{stringify({ source: row.source, endpoint: row.endpoint, identity: row.identity, binding: row.binding, center_b: row.center_b, center_a: row.center_a, runtime: row.runtime }, null, 2)}</pre></details>
          {row.reasons.map((reason, i) => <p key={i}>{reason.code}{reason.path ? ` · ${reason.path}` : ''}: {reason.message}</p>)}
          {row.uri ? <pre aria-label={`ZIP 中的 URI ${client.client_id} ${row.inbound_id}`}>{row.uri}</pre> : null}
        </article>)}
        {client.result.artifact ? <pre aria-label={`ZIP 文件预览 ${client.client_id}`}>{client.result.artifact.content}</pre> : null}
      </article>)}
    </section> : null}
  </section>;
}
