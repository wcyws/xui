import { useEffect, useRef, useState } from 'react';
import { useApiClient } from '../../api';
import type { ApiError, NodeSummary } from '../../api';
import { NodeFormModal } from './NodeFormModal';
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
    else if (result.value.id !== node.id) setError({ phase: 'fetch', cause: 'invalid_response', message: '节点删除目标不匹配' });
  }
  return <NodeFormModal open headingId="remove-node-title" title={`移除 ${node.alias} · ${node.host}:${node.sshPort}`}
    submitting={pending} onCancel={() => { request.current++; onCancel(); }}
    save={<button className="danger" disabled={blocked || pending || unknown} onClick={remove}>确认移除</button>}>
    <p>从清单移除此登记。首次认证失败的接入历史和主机信任会保留。已有业务引用时，中心会说明原因。</p>
    <details><summary>诊断信息</summary>节点 ID：{node.id}</details>
    {error && <ErrorBlock error={error} title={unknown ? '移除结果未知' : '无法移除节点'} />}
    {unknown && <button onClick={onReread}>重读节点列表核清结果</button>}
    {pending && <p role="status">正在移除登记…</p>}
  </NodeFormModal>;
}
