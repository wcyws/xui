import { Fragment, useEffect, useMemo, useState } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { readVLESSUpstreamOutbounds } from './outboundVLESSUpstreamFields';
import type { ProxyOutbound } from './outboundProxyFields';
import { vlessRealityFields, readOutboundVLESSRealityObjects, submitOutboundVLESSRealityFields } from './outboundVLESSRealityFields';
import { fieldEdits, fieldError, originalValue, type FieldEdit, type FieldEdits } from './xhttpFields';

export function OutboundVLESSRealityEditor({ outboundsText, disabled, onSubmit }: {
  outboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readVLESSUpstreamOutbounds(outboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [outboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [outboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) => row.protocol === 'vless');
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readOutboundVLESSRealityObjects(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === outboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="出站VLESS REALITY编辑器">
    <h3>出站VLESS REALITY设置</h3>
    <p className="muted">选择已有普通 VLESS XHTTP 或 gRPC REALITY 出站，提交到本地草稿后保存到中心。手动下发后应用。</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">无法编辑VLESS REALITY设置： {inputs.error || shapeError} 已保留原始 JSON。</p> : null}
    {!inputs.error && available.length === 0 ? <p>本地草稿中没有VLESS 出站。</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>已有本地VLESS REALITY 出站
        <select aria-label="已有本地VLESS REALITY 出站" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">选择已有普通 VLESS REALITY 出站</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>编辑出站 VLESS REALITY 设置</button>
    </> : null}
    {current ? <RealityForm outbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(edits) => { onSubmit(submitOutboundVLESSRealityFields(outboundsText, opened.index, edits)); setOpened(null); }} /> : null}
  </section>;
}

function RealityForm({ outbound, onCancel, onSubmit }: {
  outbound: ProxyOutbound; onCancel: () => void; onSubmit: (edits: FieldEdits) => void;
}) {
  const { transport, security, reality } = readOutboundVLESSRealityObjects(outbound);
  const [edits, setEdits] = useState(() => fieldEdits(reality, vlessRealityFields));
  const invalid = vlessRealityFields.some((definition) => fieldError(definition, edits[definition.name]));
  const change = (name: string, edit: FieldEdit) => setEdits((current) => ({ ...current, [name]: edit }));
  return <div role="dialog" aria-label="编辑出站 VLESS REALITY 设置" className="inbound-xhttp-form">
    <dl className="kv">{['id', 'tag', 'protocol', 'send_through', 'dependency_outbound_id'].map((name) =>
      <Fragment key={name}><dt>{name} （只读）</dt><dd className="mono">{originalValue(outbound, name)}</dd></Fragment>)}
      <dt>传输类型（只读）</dt><dd className="mono">{originalValue(transport, 'Kind')}</dd>
      <dt>安全类型（只读）</dt><dd className="mono">{originalValue(security, 'Kind')}</dd>
    </dl>
    <p className="muted">保留不会写入，设置会按原字符串写入，取消设置仅移除此字段。内核检查 REALITY 运行值，客户端短 ID 为单个字符串。</p>
    <h4>客户端 REALITY</h4>
    <div className="xhttp-fields">{vlessRealityFields.map((definition) =>
      <XHTTPField key={definition.name} definition={definition} original={reality} edit={edits[definition.name]}
        onChange={(edit) => change(definition.name, edit)} />)}</div>
    <div className="draft-actions">
      <button type="button" disabled={invalid} onClick={() => onSubmit(edits)}>提交 VLESS REALITY 到本地草稿</button>
      <button type="button" onClick={onCancel}>取消编辑 VLESS REALITY</button>
    </div>
  </div>;
}
