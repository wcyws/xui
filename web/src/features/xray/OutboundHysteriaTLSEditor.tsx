import { Fragment, useEffect, useMemo, useState } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { readHysteriaOutbounds, type HysteriaOutbound } from './outboundHysteriaFields';
import { outboundHysteriaTLSFields, outboundHysteriaTLSGroups, outboundHysteriaTLSReadOnly, readOutboundHysteriaTLSObjects, submitOutboundHysteriaTLSFields } from './outboundHysteriaTLSFields';
import { fieldEdits, fieldError, originalValue, type FieldEdit, type FieldEdits } from './xhttpFields';

export function OutboundHysteriaTLSEditor({ outboundsText, disabled, onSubmit }: {
  outboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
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
    try { readOutboundHysteriaTLSObjects(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === outboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="出站Hysteria2 TLS编辑器">
    <h3>出站Hysteria2 TLS设置</h3>
    <p className="muted">选择已有Hysteria2 TLS 出站，提交到本地草稿后保存到中心。手动下发后应用。</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">无法编辑Hysteria2 TLS设置： {inputs.error || shapeError} 已保留原始 JSON。</p> : null}
    {!inputs.error && available.length === 0 ? <p>本地草稿中没有Hysteria2 出站。</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>已有本地Hysteria2 TLS 出站
        <select aria-label="已有本地Hysteria2 TLS 出站" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">选择已有Hysteria2 TLS 出站</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>编辑出站 Hysteria2 TLS 设置</button>
    </> : null}
    {current ? <TLSForm outbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(edits) => { onSubmit(submitOutboundHysteriaTLSFields(outboundsText, opened.index, edits)); setOpened(null); }} /> : null}
  </section>;
}

function TLSForm({ outbound, onCancel, onSubmit }: {
  outbound: HysteriaOutbound; onCancel: () => void; onSubmit: (edits: FieldEdits) => void;
}) {
  const { endpoint, security, tls } = readOutboundHysteriaTLSObjects(outbound);
  const [edits, setEdits] = useState(() => fieldEdits(tls, outboundHysteriaTLSFields));
  const invalid = outboundHysteriaTLSFields.some((definition) => fieldError(definition, edits[definition.name]));
  const change = (name: string, edit: FieldEdit) => setEdits((current) => ({ ...current, [name]: edit }));
  const fields = (group: typeof outboundHysteriaTLSGroups[number]) => <div className="xhttp-fields">{group.fields.map((definition) =>
    <XHTTPField key={definition.name} definition={definition} original={tls} edit={edits[definition.name]}
      onChange={(edit) => change(definition.name, edit)} />)}</div>;
  return <div role="dialog" aria-label="编辑出站 Hysteria2 TLS 设置" className="inbound-xhttp-form">
    <dl className="kv">{['id', 'tag', 'protocol', 'send_through', 'dependency_outbound_id'].map((name) =>
      <Fragment key={name}><dt>{name} （只读）</dt><dd className="mono">{originalValue(outbound, name)}</dd></Fragment>)}
      <dt>hysteria2.version（只读）</dt><dd className="mono">{originalValue(endpoint, 'version')}</dd>
      <dt>传输类型（只读）</dt><dd className="mono">{outboundHysteriaTLSReadOnly(endpoint, ['transport', 'Kind'])}</dd>
      <dt>transport.Hysteria.Version（只读）</dt><dd className="mono">{outboundHysteriaTLSReadOnly(endpoint, ['transport', 'Hysteria', 'Version'])}</dd>
      <dt>安全类型（只读）</dt><dd className="mono">{originalValue(security, 'Kind')}</dd>
    </dl>
    <p className="muted">保留原值不会写入，设置会写入输入值，取消设置仅移除此字段。后端校验组合，折叠分组会保留编辑内容。</p>
    <h4>{outboundHysteriaTLSGroups[0].title}</h4>{fields(outboundHysteriaTLSGroups[0])}
    {outboundHysteriaTLSGroups.slice(1).map((group) => <details className="xhttp-group" key={group.title}>
      <summary>{group.title}</summary>{fields(group)}</details>)}
    <div className="draft-actions">
      <button type="button" disabled={invalid} onClick={() => onSubmit(edits)}>提交 Hysteria2 TLS 到本地草稿</button>
      <button type="button" onClick={onCancel}>取消编辑 Hysteria2 TLS</button>
    </div>
  </div>;
}
