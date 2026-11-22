import { useEffect, useMemo, useState } from 'react';
import { originalValue } from './xhttpFields';
import { finalMaskValueEdit, finalMaskInvalid, type FinalMaskEdit } from './finalMaskFields';
import { readFinalMaskOutbounds, readOutboundFinalMaskObjects, submitOutboundFinalMaskFields } from './outboundHysteriaFinalMaskFields';
import { outboundHysteriaTLSReadOnly } from './outboundHysteriaTLSFields';
import { type HysteriaOutbound } from './outboundHysteriaFields';
import { FinalMaskPresence, InboundFinalMaskLists } from './InboundFinalMaskLists';
import { InboundFinalMaskQUICFields } from './InboundFinalMaskQUICFields';

export function OutboundHysteriaFinalMaskEditor({ outboundsText, disabled, onSubmit }: {
  outboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readFinalMaskOutbounds(outboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [outboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [outboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) => ['vless', 'hysteria2'].includes(row.protocol));
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readOutboundFinalMaskObjects(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === outboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="出站FinalMask编辑器">
    <h3>出站FinalMask设置</h3>
    <p className="muted">在本地草稿中选择普通 VLESS RAW/XHTTP/WebSocket/gRPC、内部 VLESS RAW+REALITY 或 Hysteria2 出站。提交并保存后，可编译预览。</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">无法编辑FinalMask设置： {inputs.error || shapeError} 已保留原始 JSON。</p> : null}
    {!inputs.error && available.length === 0 ? <p>本地草稿中没有VLESS 或 Hysteria2 出站。</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>已有本地FinalMask 出站<select aria-label="已有本地FinalMask 出站" value={selected} disabled={disabled || !!inputs.error}
        onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
        <option value="">选择已有VLESS 或 Hysteria2 出站</option>
        {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
      </select></label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''} onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>编辑出站 FinalMask 设置</button>
    </> : null}
    {current ? <FinalMaskForm outbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(edit) => { onSubmit(submitOutboundFinalMaskFields(outboundsText, opened.index, edit)); setOpened(null); }} /> : null}
  </section>;
}
function FinalMaskForm({ outbound, onCancel, onSubmit }: { outbound: HysteriaOutbound; onCancel: () => void; onSubmit: (edit: FinalMaskEdit) => void }) {
  const protocol = outbound.protocol === 'vless' ? 'VLESS' : 'Hysteria2';
  const originals = readOutboundFinalMaskObjects(outbound);
  const [edit, setEdit] = useState(() => finalMaskValueEdit(originals.endpoint.final_mask));
  return <div role="dialog" aria-label={`编辑出站 ${protocol} FinalMask 字段`} className="inbound-xhttp-form">
    <dl className="kv">{['id', 'tag', 'protocol', 'send_through', 'dependency_outbound_id'].map((name) => <div key={name}><dt>{name} （只读）</dt><dd>{originalValue(outbound, name)}</dd></div>)}
      {outbound.protocol === 'hysteria2' ? <><dt>版本（只读）</dt><dd><code>{originalValue(originals.endpoint, 'version')}</code></dd></> : null}
      <dt>传输方式（只读）</dt><dd><code>{outboundHysteriaTLSReadOnly(originals.endpoint, ['transport', 'Kind'])}</code></dd>
      {outbound.protocol === 'hysteria2' ? <><dt>transport.Hysteria.Version（只读）</dt><dd><code>{outboundHysteriaTLSReadOnly(originals.endpoint, ['transport', 'Hysteria', 'Version'])}</code></dd></> : null}
      <dt>安全方式（只读）</dt><dd><code>{outboundHysteriaTLSReadOnly(originals.endpoint, ['security', 'Kind'])}</code></dd></dl>
    <p className="muted">保留不会写入；使用将沿用原对象或列表，缺失或 null 时创建空值。取消设置仅移除所选键。切换操作或折叠分组会保留输入。</p>
    <FinalMaskPresence name="final_mask" original={originals.endpoint} action={edit.action} onChange={(action) => setEdit((current) => ({ ...current, action }))} />
    {edit.action === 'use' ? <>
      {(['tcp', 'udp'] as const).map((name) => <InboundFinalMaskLists key={name} name={name} original={originals.mask} edit={edit[name]} onChange={(value) => setEdit((current) => ({ ...current, [name]: value }))} />)}
      <InboundFinalMaskQUICFields originals={originals} edit={edit.quic} onChange={(quic) => setEdit((current) => ({ ...current, quic }))} />
    </> : null}
    <div className="draft-actions">
      <button type="button" disabled={finalMaskInvalid(edit)} onClick={() => onSubmit(edit)}>{`提交 ${protocol} FinalMask 到本地草稿`}</button>
      <button type="button" onClick={onCancel}>{`取消 ${protocol} FinalMask 编辑`}</button>
    </div>
  </div>;
}
