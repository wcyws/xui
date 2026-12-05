// SPDX-License-Identifier: GPL-3.0-only
// Single-row confirmation adapted from 1Panel SSH certification/index
// at 283ce138. Copyright 1Panel contributors, see ../../LICENSE.1panel.
import { useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import { useApiClient } from '../../api';
import type { ApiError, CredentialView } from '../../api';
import { ErrorBlock } from '../../components';
import { credentialTypeLabel } from './CredentialEdit';
import { NodeFormModal } from './NodeFormModal';

type CredentialReference = { node_id: string; alias: string; host: string; ssh_port: number; removed: boolean };

function credentialReferences(error: ApiError | null) {
  const details = error?.details as { reason?: unknown; nodes?: unknown } | undefined;
  if (error?.code !== 'CONFLICT' || details?.reason !== 'credential_in_use' || !Array.isArray(details.nodes)) return null;
  return details.nodes.filter((node): node is CredentialReference =>
    node && typeof node.node_id === 'string' && typeof node.alias === 'string' && typeof node.host === 'string' &&
    Number.isInteger(node.ssh_port) && typeof node.removed === 'boolean');
}

export function CredentialDelete({ credential, identity, connectionUrl, onOpenConnection, onDeleted, onUnchecked, onCancel, onPendingChange }: {
  identity?: string; connectionUrl?: (id: string) => string; onOpenConnection?: () => void;
  credential: CredentialView; onDeleted: (id: string, visible: boolean) => void; onUnchecked: () => void;
  onCancel: () => void; onPendingChange: (id: string, pending: boolean) => void;
}) {
  const client = useApiClient();
  const request = useRef(0);
  const inFlight = useRef(false);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  useEffect(() => {
    setError(null);
    return () => { request.current++; };
  }, [client, credential]);
  const unknown = error && error.cause !== 'backend_error';
  const references = credentialReferences(error);
  async function remove() {
    if (inFlight.current || unknown) return;
    inFlight.current = true;
    const token = ++request.current;
    setPending(true); setError(null); onPendingChange(credential.id, true);
    const result = await client.deleteCredential(credential.id);
    inFlight.current = false;
    const unchecked = !result.ok && result.error.cause !== 'backend_error' || result.ok && result.value.id !== credential.id;
    // Settlement callbacks retain the source's real lock after local Cancel.
    if (result.ok && !unchecked) onDeleted(credential.id, token === request.current);
    else if (unchecked) onUnchecked();
    onPendingChange(credential.id, false);
    if (token !== request.current) return;
    setPending(false);
    if (!result.ok) setError(result.error);
    else if (unchecked) setError({ phase: 'fetch', cause: 'invalid_response', message: '凭据删除目标不匹配' });
  }
  function cancel() { request.current++; onCancel(); }
  return <NodeFormModal open headingId="credential-delete-title" title={`确认删除凭据 · ${identity ?? credential.name}`}
    submitting={pending} cancelLabel="取消凭据删除" onCancel={cancel}
    save={<button type="button" className="button-danger" disabled={pending || !!unknown} onClick={remove}>确认删除此凭据</button>}>
    <section className="node-onboarding" aria-label="确认删除凭据">
      {!identity && <p>{credentialTypeLabel[credential.type]}</p>}
      <p>删除前需解除所有节点引用。确认后将移除中心保存的这条凭据。</p>
      {error && !references ? <div><ErrorBlock error={error} title={unknown ? '删除结果未知' : '凭据删除失败'} />
        <p>错误码：{error.code ?? '—'} · 请求 ID：{error.requestId ?? '—'}</p></div> : null}
      {error && references ? <div role="alert">
        <strong>凭据仍在使用</strong>
        {references.length === 0 && <p>暂无法读取引用清单。请核对节点连接所用的凭据，再重新确认删除。</p>}
        {references.length > 0 && <ul className="credential-references">{references.map(node => <li key={node.node_id}>
          <strong>{node.alias}</strong> <span>{node.host}:{node.ssh_port}</span>
          {node.removed ? <span className="muted">已移除的登记</span> : connectionUrl ?
            <Link to={connectionUrl(node.node_id)} onClick={onOpenConnection}>打开节点连接</Link> : null}
        </li>)}</ul>}
        {references.some(node => !node.removed) && <p>打开引用节点，选择「编辑此节点」，换用另一条 SSH 凭据并保存，再返回这里删除。</p>}
        {references.some(node => node.removed) && <p>已移除的登记保留原记录。可从「接入节点」使用同一地址和端口、改用另一套凭据重新登记，再回来删除。</p>}
        <details><summary>查看诊断信息</summary><p>错误码：{error.code} · 请求 ID：{error.requestId ?? '—'}</p></details>
      </div> : null}
      {unknown ? <p>可能已删除，请显式重读凭据列表核清结果。本确认不会重试。</p> : null}
      {pending ? <div><p role="status">正在删除凭据。返回清单后，服务端删除仍待结果。</p><button type="button" onClick={cancel}>返回凭据清单</button></div> : null}
    </section>
  </NodeFormModal>;
}
