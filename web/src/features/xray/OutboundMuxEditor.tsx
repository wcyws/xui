import { useEffect, useMemo, useState } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { readProxyOutbounds, type ProxyOutbound } from './outboundProxyFields';
import { muxFields, muxProtocols, readMuxObject, submitOutboundMuxFields, type MuxAction } from './outboundMuxFields';
import { fieldEdits, fieldError, originalValue } from './xhttpFields';

function MuxFields({ source, onCancel, onSubmit }: {
  source: ProxyOutbound; onCancel: () => void; onSubmit: (action: MuxAction, edits: ReturnType<typeof fieldEdits>) => void;
}) {
  const original = readMuxObject(source);
  const [action, setAction] = useState<MuxAction>('keep');
  const [edits, setEdits] = useState(() => fieldEdits(original, muxFields));
  const invalid = action === 'use' && muxFields.some((field) => fieldError(field, edits[field.name]));
  return <div role="dialog" aria-label="编辑出站 Mux 设置">
    <dl className="kv">{['id', 'tag', 'protocol', 'send_through', 'dependency_outbound_id'].map((name) => <div key={name}><dt>{name} （只读）</dt><dd><code>{originalValue(source, name)}</code></dd></div>)}</dl>
    <label>mux<select aria-label="Mux 操作" value={action} onChange={(event) => setAction(event.target.value as MuxAction)}>
      <option value="keep">保留原值</option><option value="use">使用并编辑对象</option><option value="unset">取消设置</option>
    </select></label>
    <p className="muted">原 Mux： <code>{originalValue(source, 'mux')}</code></p>
    {action === 'use' ? <details className="xhttp-group" open>
      <summary>Mux / XUDP 字段</summary>
      <div className="xhttp-fields">{muxFields.map((definition) => <XHTTPField key={definition.name} definition={definition}
        original={original} edit={edits[definition.name]} onChange={(edit) => setEdits((current) => ({ ...current, [definition.name]: edit }))} />)}</div>
    </details> : null}
    <div className="draft-actions"><button type="button" disabled={!!invalid} onClick={() => onSubmit(action, edits)}>提交 Mux 到本地草稿</button>
      <button type="button" onClick={onCancel}>取消编辑 Mux</button></div>
  </div>;
}

export function OutboundMuxEditor({ outboundsText, disabled, onSubmit }: {
  outboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readProxyOutbounds(outboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [outboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [outboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) => muxProtocols.includes(row.protocol));
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readMuxObject(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === outboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="出站Mux编辑器">
    <h3>出站Mux / XUDP设置</h3>
    <p className="muted">选择本地草稿中已有的 P0 出站。实际效果取决于内核、协议和上游。提交后保存到中心，编译仅预览；需手动下发才能应用。</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">无法编辑Mux设置： {inputs.error || shapeError} 已保留原始 JSON。</p> : null}
    {!inputs.error && available.length === 0 ? <p>本地草稿中没有P0 出站。</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>已有本地Mux 出站
        <select aria-label="已有本地Mux 出站" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">选择已有P0 出站</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>编辑出站 Mux 设置</button>
    </> : null}
    {current ? <MuxFields source={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(action, edits) => { onSubmit(submitOutboundMuxFields(outboundsText, opened.index, action, edits)); setOpened(null); }} /> : null}
  </section>;
}
