import { useEffect, useMemo, useState } from 'react';
import { originalValue } from './xhttpFields';
import { finalMaskEdit, finalMaskInvalid, readFinalMaskInbounds, readFinalMaskObjects, submitFinalMaskFields, type Row, type FinalMaskEdit } from './finalMaskFields';
import { FinalMaskPresence, InboundFinalMaskLists } from './InboundFinalMaskLists';
import { InboundFinalMaskQUICFields } from './InboundFinalMaskQUICFields';

export function InboundFinalMaskEditor({ inboundsText, disabled, onSubmit }: {
  inboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readFinalMaskInbounds(inboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [inboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [inboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) => ['vless', 'hysteria2'].includes(row.protocol));
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readFinalMaskObjects(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === inboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="入站FinalMask编辑器">
    <h3>入站FinalMask设置</h3>
    <p className="muted">选择已有VLESS/Hysteria2 入站，提交到本地草稿后保存到中心。编译可预览已保存值。</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">无法编辑FinalMask设置： {inputs.error || shapeError} 已保留原始 JSON。</p> : null}
    {!inputs.error && available.length === 0 ? <p>本地草稿中没有VLESS/Hysteria2 入站。</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>已有本地FinalMask 入站<select aria-label="已有本地FinalMask 入站" value={selected} disabled={disabled || !!inputs.error}
        onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
        <option value="">选择已有VLESS/Hysteria2 入站</option>
        {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
      </select></label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''} onClick={() => setOpened({ index: Number(selected), text: inboundsText })}>编辑入站 FinalMask 设置</button>
    </> : null}
    {current ? <FinalMaskForm inbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(edit) => { onSubmit(submitFinalMaskFields(inboundsText, opened.index, edit)); setOpened(null); }} /> : null}
  </section>;
}
function FinalMaskForm({ inbound, onCancel, onSubmit }: { inbound: Row; onCancel: () => void; onSubmit: (edit: FinalMaskEdit) => void }) {
  const originals = readFinalMaskObjects(inbound);
  const [edit, setEdit] = useState(() => finalMaskEdit(inbound));
  return <div role="dialog" aria-label="编辑入站 FinalMask 设置" className="inbound-xhttp-form">
    <dl className="kv">{['id', 'tag', 'protocol'].map((name) => <div key={name}><dt>{name} （只读）</dt><dd>{String(inbound[name])}</dd></div>)}
      <dt>传输方式（只读）</dt><dd><code>{inbound.transport ? originalValue(inbound.transport as Row, 'Kind') : 'absent'}</code></dd>
      <dt>安全方式（只读）</dt><dd><code>{inbound.security ? originalValue(inbound.security as Row, 'Kind') : 'absent'}</code></dd></dl>
    <p className="muted">保留不会写入；使用将沿用原对象或列表，缺失或 null 时创建空值。取消设置仅移除所选键。切换操作或折叠分组会保留输入。</p>
    <FinalMaskPresence name="final_mask" original={inbound} action={edit.action} onChange={(action) => setEdit((current) => ({ ...current, action }))} />
    {edit.action === 'use' ? <>
      {(['tcp', 'udp'] as const).map((name) => <InboundFinalMaskLists key={name} name={name} original={originals.mask} edit={edit[name]} onChange={(value) => setEdit((current) => ({ ...current, [name]: value }))} />)}
      <InboundFinalMaskQUICFields originals={originals} edit={edit.quic} onChange={(quic) => setEdit((current) => ({ ...current, quic }))} />
    </> : null}
    <div className="draft-actions">
      <button type="button" disabled={finalMaskInvalid(edit)} onClick={() => onSubmit(edit)}>提交 FinalMask 到本地草稿</button>
      <button type="button" onClick={onCancel}>取消编辑 FinalMask</button>
    </div>
  </div>;
}
