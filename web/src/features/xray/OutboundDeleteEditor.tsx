import { useEffect, useMemo, useState } from 'react';
import { checkOutboundDeletion, isDeleteProtocol, readDeleteInputs } from './outboundDeleteFields';

export function OutboundDeleteEditor({ nodeId, inboundsText, outboundsText, disabled, onSubmit }: {
  nodeId: string; inboundsText: string; outboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [opened, setOpened] = useState<{ nodeId: string; inboundsText: string; outboundsText: string } | null>(null);
  const result = useMemo(() => {
    try { return { inputs: readDeleteInputs(inboundsText, outboundsText), error: null }; }
    catch (cause) { return { inputs: null, error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [inboundsText, outboundsText]);
  useEffect(() => { setOpened(null); }, [nodeId, inboundsText, outboundsText, disabled]);
  const current = opened && opened.nodeId === nodeId && opened.inboundsText === inboundsText && opened.outboundsText === outboundsText && !disabled;
  return <section className="inbound-xhttp" aria-label="删除出站">
    <h3>删除出站</h3>
    <p className="muted">从本地草稿移除一个普通出站。请另行保存并手动下发。规范化会按标签和 ID 排序，Xray 采用首个出站，因此隐含默认出站可能变化。可在入站基础设置指定保留的出站，请自行核对原始扩展中的引用。</p>
    {result.error ? <p role="alert" className="draft-edit-error">无法删除出站： {result.error} 已保留原始 JSON。</p> : null}
    <button type="button" disabled={disabled || !result.inputs?.outbounds.some(isDeleteProtocol)}
      onClick={() => setOpened({ nodeId, inboundsText, outboundsText })}>删除出站</button>
    {current && result.inputs ? <DeleteForm nodeId={nodeId} inputs={result.inputs} onCancel={() => setOpened(null)}
      onSubmit={(text) => { onSubmit(text); setOpened(null); }} /> : null}
  </section>;
}

function DeleteForm({ nodeId, inputs, onCancel, onSubmit }: {
  nodeId: string; inputs: ReturnType<typeof readDeleteInputs>; onCancel: () => void; onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [confirming, setConfirming] = useState(false);
  const check = useMemo(() => selected === '' ? null : checkOutboundDeletion(inputs, Number(selected)), [inputs, selected]);
  return <div role="dialog" aria-label="删除出站" className="inbound-xhttp-form">
    <label>已有本地出站
      <select aria-label="要删除的本地出站" value={selected}
        onChange={(event) => { setSelected(event.target.value); setConfirming(false); }}>
        <option value="">请选择一个已有出站</option>
        {inputs.outbounds.map((row, index) => isDeleteProtocol(row)
          ? <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option> : null)}
      </select>
    </label>
    {check?.issues.length ? <div role="alert" className="draft-edit-error">
      无法删除出站，已保留原始 JSON。
      <ul>{check.issues.map((issue) => <li key={issue}>{issue}</li>)}</ul>
    </div> : null}
    {confirming && check && !check.issues.length ? <div role="group" aria-label="确认删除出站">
      <p>节点： <code>{nodeId}</code>。仅删除 <code>{check.target.id}</code> · <code>{check.target.tag}</code> · {check.target.protocol} 这个本地草稿出站？请另行保存并手动下发。</p>
      <button type="button" onClick={() => onSubmit(check.remove())}>确认从本地草稿删除</button>
    </div> : <button type="button" disabled={!check || !!check.issues.length}
      onClick={() => setConfirming(true)}>核对要删除的出站</button>}
    <button type="button" onClick={onCancel}>取消删除出站</button>
  </div>;
}
