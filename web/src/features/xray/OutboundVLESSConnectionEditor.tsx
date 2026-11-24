import { Fragment, useEffect, useMemo, useState } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { fieldEdits, fieldError, originalValue, type FieldEdit, type FieldEdits } from './xhttpFields';
import { vlessConnectionFields, vlessRealityFields, readVLESSObjects, readVLESSOutbounds, submitVLESSFields } from './outboundVLESSConnectionFields';
import type { ProxyOutbound } from './outboundProxyFields';

export function OutboundVLESSConnectionEditor({ outboundsText, disabled, onSubmit }: {
  outboundsText: string;
  disabled: boolean;
  onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readVLESSOutbounds(outboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [outboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [outboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) => row.protocol === 'vless');
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readVLESSObjects(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === outboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="出站VLESS 连接编辑器">
    <h3>出站VLESS 连接设置</h3>
    <p className="muted">选择已有VLESS 连接 出站，提交到本地草稿后保存到中心。手动下发后应用。</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">无法编辑VLESS 连接设置： {inputs.error || shapeError} 已保留原始 JSON。</p> : null}
    {!inputs.error && available.length === 0 ? <p>本地草稿中没有VLESS 连接 出站。</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>已有本地VLESS 连接 出站
        <select aria-label="已有本地VLESS 连接 出站" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">选择已有VLESS 连接 出站</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>编辑出站 VLESS 连接 设置</button>
    </> : null}
    {current ? <VLESSForm outbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(endpoint, reality) => { onSubmit(submitVLESSFields(outboundsText, opened.index, endpoint, reality)); setOpened(null); }} /> : null}
  </section>;
}

function VLESSForm({ outbound, onCancel, onSubmit }: {
  outbound: ProxyOutbound;
  onCancel: () => void;
  onSubmit: (endpoint: FieldEdits, reality: FieldEdits) => void;
}) {
  const { endpoint, transport, security, reality } = readVLESSObjects(outbound);
  const [endpointEdits, setEndpointEdits] = useState(() => fieldEdits(endpoint, vlessConnectionFields));
  const [realityEdits, setRealityEdits] = useState(() => fieldEdits(reality, vlessRealityFields));
  const invalid = vlessConnectionFields.some((definition) => fieldError(definition, endpointEdits[definition.name])) ||
    vlessRealityFields.some((definition) => fieldError(definition, realityEdits[definition.name]));
  const group = (definitions: typeof vlessConnectionFields, original: Record<string, unknown>, edits: FieldEdits, change: (name: string, edit: FieldEdit) => void) =>
    <div className="xhttp-fields">{definitions.map((definition) => <XHTTPField key={definition.name} definition={definition}
      original={original} edit={edits[definition.name]} onChange={(edit) => change(definition.name, edit)} />)}</div>;
  return <div role="dialog" aria-label="编辑出站 VLESS 连接 设置" className="inbound-xhttp-form">
    <dl className="kv">{['id', 'tag', 'protocol', 'send_through', 'dependency_outbound_id'].map((name) =>
      <Fragment key={name}><dt>{name} （只读）</dt><dd className="mono">{originalValue(outbound, name)}</dd></Fragment>)}
      <dt>传输类型（只读）</dt><dd className="mono">{originalValue(transport, 'Kind')}</dd>
      <dt>安全类型（只读）</dt><dd className="mono">{originalValue(security, 'Kind')}</dd>
    </dl>
    <p className="muted">保留不会写入，设置会写入输入值，取消设置仅移除此字段。后端校验连接值，内核检查 REALITY 运行参数，保留系统内部凭据。</p>
    <h4>连接与协议</h4>
    {group(vlessConnectionFields, endpoint, endpointEdits, (name, edit) => setEndpointEdits((current) => ({ ...current, [name]: edit })))}
    <h4>客户端 REALITY</h4>
    <p className="muted">客户端短 ID 为单个字符串，服务端 REALITY 字段保留。</p>
    {group(vlessRealityFields, reality, realityEdits, (name, edit) => setRealityEdits((current) => ({ ...current, [name]: edit })))}
    <div className="draft-actions">
      <button type="button" disabled={invalid} onClick={() => onSubmit(endpointEdits, realityEdits)}>提交 VLESS 连接 到本地草稿</button>
      <button type="button" onClick={onCancel}>取消编辑 VLESS 连接</button>
    </div>
  </div>;
}
