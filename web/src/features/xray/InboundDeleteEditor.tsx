import { useEffect, useMemo, useState } from 'react';
import type { DraftView } from '../../api';
import { readXHTTPInbounds, type XHTTPInbound } from './xhttpFields';
import { checkInboundDeletion, isInboundDeleteCandidate } from './inboundDeleteFields';

export function InboundDeleteEditor({ nodeId, inboundsText, nodeClients, disabled, onSubmit }: {
  nodeId: string; inboundsText: string; nodeClients: DraftView['node_clients']; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [opened, setOpened] = useState<{ nodeId: string; text: string } | null>(null);
  const result = useMemo(() => {
    try { return { rows: readXHTTPInbounds(inboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [inboundsText]);
  useEffect(() => { setOpened(null); }, [nodeId, inboundsText, disabled]);
  const current = opened && opened.nodeId === nodeId && opened.text === inboundsText && !disabled;
  return <section className="inbound-xhttp" aria-label="删除入站">
    <h3>删除入站</h3>
    <p className="muted">从本节点的本地草稿中移除一个 VLESS 或 Hysteria2 入站。保存草稿或编译不会关闭正在运行的监听器，需手动下发才能应用。</p>
    {result.error ? <p role="alert" className="draft-edit-error">无法删除入站： {result.error} 已保留原始 JSON。</p> : null}
    <button type="button" disabled={disabled || !result.rows.some(isInboundDeleteCandidate)}
      onClick={() => setOpened({ nodeId, text: inboundsText })}>删除入站</button>
    {current && !result.error ? <DeleteForm nodeId={nodeId} rows={result.rows} nodeClients={nodeClients}
      onCancel={() => setOpened(null)} onSubmit={(text) => { onSubmit(text); setOpened(null); }} /> : null}
  </section>;
}

function DeleteForm({ nodeId, rows, nodeClients, onCancel, onSubmit }: {
  nodeId: string; rows: XHTTPInbound[]; nodeClients: DraftView['node_clients']; onCancel: () => void; onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [confirming, setConfirming] = useState(false);
  const check = useMemo(() => selected === '' ? null : checkInboundDeletion(rows, Number(selected)), [rows, selected]);
  const related = check ? nodeClients.filter((client) => client.Binding.InboundIDs?.includes(check.target.id)) : [];
  return <div role="dialog" aria-label="删除入站" className="inbound-xhttp-form">
    <p>节点： <code>{nodeId}</code></p>
    <label>已有本地入站
      <select aria-label="要删除的本地入站" value={selected}
        onChange={(event) => { setSelected(event.target.value); setConfirming(false); }}>
        <option value="">请选择一个已有入站</option>
        {rows.map((row, index) => isInboundDeleteCandidate(row)
          ? <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option> : null)}
      </select>
    </label>
    {check ? <section aria-label="相关的已保存绑定">
      <h4>相关绑定 · <code>{check.target.id}</code></h4>
      <p className="muted">以下为先前读取的中心记录。删除时状态可能已变化，未找到匹配项仍需留意其他引用。</p>
      {related.length ? <ul>{related.map((client, index) => <li key={index}>
        客户端 <code>{client.ClientID}</code> · 启用： {String(client.Binding.Enabled)} · 引用此入站 ID。
      </li>)}</ul> : <p>已读取的记录中没有匹配绑定。</p>}
      <p>删除配置会保留身份和全部绑定，包括已停用的绑定。复用同一入站 ID 将再次匹配这些关联。</p>
      <p>在客户端页选择此客户端与节点，取消勾选该入站 ID，保留其余 ID 和原启用状态后保存绑定。移除最后一项可以保存空选择，绑定仍保留。解除整个节点绑定需另行操作。</p>
      <p>可以先更新绑定再保存草稿，也可先保存草稿再到客户端页移除不可用的入站。已启用的缺失引用会导致编译失败；编译成功也会保留已停用的引用。</p>
    </section> : null}
    {check?.issues.length ? <div role="alert" className="draft-edit-error">无法删除入站，已保留原始 JSON。
      <ul>{check.issues.map((issue) => <li key={issue}>{issue}</li>)}</ul>
    </div> : null}
    {confirming && check && !check.issues.length ? <div role="group" aria-label="确认删除入站">
      <p>节点： <code>{nodeId}</code>。仅删除 <code>{check.target.id}</code> · <code>{check.target.tag}</code> · {check.target.protocol} 这个本地草稿入站？绑定保留，需另外保存和下发。</p>
      <button type="button" onClick={() => onSubmit(check.remove())}>确认从本地草稿删除入站</button>
    </div> : <button type="button" disabled={!check || !!check.issues.length}
      onClick={() => setConfirming(true)}>核对要删除的入站</button>}
    <button type="button" onClick={onCancel}>取消删除入站</button>
  </div>;
}
