import { useEffect, useRef, useState } from 'react';
import { useApiClient } from '../../api';
import type { ApiError, NodeSummary } from '../../api';
import { ErrorBlock } from '../../components';

export function NodeDelete({ node, blocked, refreshKey = 0, onDeleted, onUnchecked, onCancel, onReread, onPendingChange }: {
  refreshKey?: number;
  node: NodeSummary; blocked: boolean; onDeleted: (id: string) => void; onUnchecked: () => void;
  onCancel: () => void; onReread: () => void; onPendingChange: (id: string, pending: boolean) => void;
}) {
  const client = useApiClient();
  const request = useRef(0);
  const inFlight = useRef(false);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  useEffect(() => { request.current++; setPending(false); return () => { request.current++; }; }, [client, node, refreshKey]);
  const unknown = !!error && error.cause !== 'backend_error';
  async function remove() {
    if (blocked || inFlight.current || unknown) return;
    const token = ++request.current;
    inFlight.current = true; setPending(true); setError(null); onPendingChange(node.id, true);
    const result = await client.deleteNode(node.id);
    inFlight.current = false;
    if (result.ok && result.value.id === node.id) onDeleted(node.id);
    else if (result.ok || result.error.cause !== 'backend_error') onUnchecked();
    // The page releases the exact source/Node lock only after real settlement,
    // even when this confirmation has since closed or unmounted.
    onPendingChange(node.id, false);
    if (token !== request.current) return;
    setPending(false);
    if (!result.ok) setError(result.error);
    else if (result.value.id !== node.id) setError({ phase: 'fetch', cause: 'invalid_response', message: 'Node 删除目标不匹配' });
  }
  return <section aria-label="确认删除 Node">
    <h3>确认删除此 Node</h3>
    <dl><dt>ID</dt><dd>{node.id}</dd><dt>名称</dt><dd>{node.alias}</dd><dt>SSH 地址</dt><dd>{node.host}</dd><dt>SSH 端口</dt><dd>{node.sshPort}</dd></dl>
    <p>仅删除未投入使用的中心 Node 记录。已有配置、成员、信任、快照、策略、流量历史或 Task 的 Node 会拒绝删除。</p>
    {error ? <><ErrorBlock error={error} title={unknown ? 'Node 删除结果未知' : 'Node 删除失败'} /><p>code: {error.code ?? '—'}</p><p>request_id: {error.requestId ?? '—'}</p></> : null}
    {unknown ? <p>可能已删除。请显式重读 Node 列表核清结果，本确认不会重试。</p> : null}
    {pending ? <p role="status">正在删除 Node…</p> : null}
    <button disabled={blocked || pending || unknown} onClick={remove}>确认删除此 Node</button>
    <button onClick={() => { request.current++; onCancel(); }}>取消 Node 删除</button>
    {unknown ? <button onClick={onReread}>重读 Node 列表核清结果</button> : null}
    {pending ? <p>取消只关闭本地确认，服务端删除仍待结果。</p> : null}
  </section>;
}
