import { Fragment, useEffect, useMemo, useState } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { fieldEdits, fieldError, originalValue, type FieldEdit, type FieldEdits } from './xhttpFields';
import { hysteriaUpstreamFields, hysteriaTransportFields, readHysteriaObjects, readHysteriaOutbounds, submitHysteriaFields, type HysteriaOutbound } from './outboundHysteriaFields';

export function OutboundHysteriaEditor({ outboundsText, disabled, onSubmit }: {
  outboundsText: string;
  disabled: boolean;
  onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readHysteriaOutbounds(outboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [outboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [outboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) => row.protocol === 'hysteria2');
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readHysteriaObjects(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === outboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="出站Hysteria2编辑器">
    <h3>出站Hysteria2设置</h3>
    <p className="muted">选择已有Hysteria2 出站，提交到本地草稿后保存到中心。手动下发后应用。</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">无法编辑Hysteria2设置： {inputs.error || shapeError} 已保留原始 JSON。</p> : null}
    {!inputs.error && available.length === 0 ? <p>本地草稿中没有Hysteria2 出站。</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>已有本地Hysteria2 出站
        <select aria-label="已有本地Hysteria2 出站" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">选择已有Hysteria2 出站</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>编辑出站 Hysteria2 设置</button>
    </> : null}
    {current ? <HysteriaForm outbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(endpoint, transport) => { onSubmit(submitHysteriaFields(outboundsText, opened.index, endpoint, transport)); setOpened(null); }} /> : null}
  </section>;
}

function HysteriaForm({ outbound, onCancel, onSubmit }: {
  outbound: HysteriaOutbound;
  onCancel: () => void;
  onSubmit: (endpoint: FieldEdits, transport: FieldEdits) => void;
}) {
  const { endpoint, hysteria } = readHysteriaObjects(outbound);
  const [endpointEdits, setEndpointEdits] = useState(() => fieldEdits(endpoint, hysteriaUpstreamFields));
  const [transportEdits, setTransportEdits] = useState(() => fieldEdits(hysteria, hysteriaTransportFields));
  const invalid = hysteriaUpstreamFields.some((definition) => fieldError(definition, endpointEdits[definition.name])) ||
    hysteriaTransportFields.some((definition) => fieldError(definition, transportEdits[definition.name]));
  const group = (definitions: typeof hysteriaUpstreamFields, original: Record<string, unknown>, edits: FieldEdits, change: (name: string, edit: FieldEdit) => void) =>
    <div className="xhttp-fields">{definitions.map((definition) => <XHTTPField key={definition.name} definition={definition}
      original={original} edit={edits[definition.name]} onChange={(edit) => change(definition.name, edit)} />)}</div>;
  return <div role="dialog" aria-label="编辑出站 Hysteria2 设置" className="inbound-xhttp-form">
    <dl className="kv">{['id', 'tag', 'protocol', 'send_through', 'dependency_outbound_id'].map((name) =>
      <Fragment key={name}><dt>{name} （只读）</dt><dd className="mono">{originalValue(outbound, name)}</dd></Fragment>)}
      <dt>hysteria2.version（只读）</dt><dd className="mono">{originalValue(endpoint, 'version')}</dd>
      <dt>transport.Hysteria.Version（只读）</dt><dd className="mono">{originalValue(hysteria, 'Version')}</dd>
      <dt>安全类型（只读）</dt><dd className="mono">{originalValue(endpoint.security && typeof endpoint.security === 'object' && !Array.isArray(endpoint.security) ? endpoint.security as Record<string, unknown> : {}, 'Kind')}</dd>
    </dl>
    <p className="muted">保留不会写入，设置会写入输入值，取消设置仅移除此字段。后端校验端点和传输参数。</p>
    <h4>上游地址与端口</h4>
    {group(hysteriaUpstreamFields, endpoint, endpointEdits, (name, edit) => setEndpointEdits((current) => ({ ...current, [name]: edit })))}
    <h4>Hysteria 传输</h4>
    <p className="muted">认证信息供此上游使用，入站客户端身份独立配置。</p>
    {group(hysteriaTransportFields, hysteria, transportEdits, (name, edit) => setTransportEdits((current) => ({ ...current, [name]: edit })))}
    <div className="draft-actions">
      <button type="button" disabled={invalid} onClick={() => onSubmit(endpointEdits, transportEdits)}>提交 Hysteria2 到本地草稿</button>
      <button type="button" onClick={onCancel}>取消编辑 Hysteria2</button>
    </div>
  </div>;
}
