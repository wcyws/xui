import { useState } from 'react';
import type { ApiClient, Result } from '../../api';
import type { CoreServiceLogs, NodeSummary, VersionedCore } from '../../api/types';
import { ErrorBlock } from '../../components';

export function CoreServiceLogsPanel({ node, client }: { node: NodeSummary; client: ApiClient }) {
  const [core, setCore] = useState<VersionedCore | ''>('');
  const [pending, setPending] = useState(false);
  const [reply, setReply] = useState<Result<CoreServiceLogs> | null>(null);

  const read = async () => {
    if (!core || pending) return;
    setPending(true);
    setReply(null);
    const result = await client.getCoreServiceLogs(node.id, core);
    setReply(result);
    setPending(false);
  };

  return <section className="panel" aria-label="代理内核服务日志">
    <h2>代理内核服务日志</h2>
    <p>{node.alias} · {node.id}</p>
    <label htmlFor="core-service-logs-core">内核类型</label>
    <select id="core-service-logs-core" value={core} disabled={pending} onChange={event => {
      setCore(event.target.value as VersionedCore | '');
      setReply(null);
    }}>
      <option value="">请选择内核</option>
      <option value="xray">Xray</option>
      <option value="sing-box">sing-box</option>
    </select>
    <p>通过所选节点的管理连接读取 systemd 服务最近 50 条日志，保留节点日志时间（UTC）。这不是任务执行日志。</p>
    <button type="button" disabled={!core || pending} onClick={() => void read()}>{pending ? '正在读取…' : '读取服务日志'}</button>
    {reply && !reply.ok ? <ErrorBlock title="内核服务日志读取失败" error={reply.error} /> : null}
    {reply?.ok ? <div>
      <p>来源：{reply.value.unit} · 节点 {reply.value.node_id}</p>
      <p>中心读取时间（UTC）：<time>{reply.value.read_at}</time></p>
      <pre aria-label="原生服务日志" style={{ whiteSpace: 'pre-wrap', overflowWrap: 'anywhere' }}>{reply.value.content || '该查询没有日志。'}</pre>
    </div> : null}
  </section>;
}
