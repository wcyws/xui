import { Fragment, useEffect, useMemo, useState } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { fieldEdits, fieldError, originalValue, type FieldEdit, type FieldEdits } from './xhttpFields';
import { proxyAuthFields, proxyUpstreamFields, readProxyObject, readProxyOutbounds, submitProxyFields, type ProxyOutbound } from './outboundProxyFields';

export function OutboundProxyEditor({ outboundsText, disabled, onSubmit }: {
  outboundsText: string;
  disabled: boolean;
  onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readProxyOutbounds(outboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [outboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [outboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) => row.protocol === 'socks' || row.protocol === 'http');
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readProxyObject(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === outboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="Outbound SOCKS5 and HTTP editor">
    <h3>Outbound SOCKS5 / HTTP fields</h3>
    <p className="muted">Select an existing SOCKS5 or HTTP outbound in this local Draft. Submit locally, then use Save Draft to save centrally and explicit Push to apply.</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">Cannot edit proxy fields: {inputs.error || shapeError} Original JSON is kept.</p> : null}
    {!inputs.error && available.length === 0 ? <p>No existing SOCKS5 or HTTP outbounds in the local Draft.</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>Existing local SOCKS5 or HTTP outbound
        <select aria-label="Existing local SOCKS5 or HTTP outbound" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">Select an existing SOCKS5 or HTTP outbound</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>Edit outbound proxy fields</button>
    </> : null}
    {current ? <ProxyForm outbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(edits) => { onSubmit(submitProxyFields(outboundsText, opened.index, edits)); setOpened(null); }} /> : null}
  </section>;
}

function ProxyForm({ outbound, onCancel, onSubmit }: {
  outbound: ProxyOutbound;
  onCancel: () => void;
  onSubmit: (edits: FieldEdits) => void;
}) {
  const value = readProxyObject(outbound);
  const [edits, setEdits] = useState(() => fieldEdits(value, [...proxyUpstreamFields, ...proxyAuthFields]));
  const invalid = [...proxyUpstreamFields, ...proxyAuthFields].some((definition) => fieldError(definition, edits[definition.name]));
  const change = (name: string, edit: FieldEdit) => setEdits((current) => ({ ...current, [name]: edit }));
  const group = (definitions: typeof proxyUpstreamFields) => <div className="xhttp-fields">{definitions.map((definition) =>
    <XHTTPField key={definition.name} definition={definition} original={value} edit={edits[definition.name]}
      onChange={(edit) => change(definition.name, edit)} />)}</div>;
  return <div role="dialog" aria-label="Edit outbound proxy fields" className="inbound-xhttp-form">
    <dl className="kv">{['id', 'tag', 'protocol', 'send_through', 'dependency_outbound_id'].map((name) =>
      <Fragment key={name}><dt>{name} (read-only)</dt><dd className="mono">{originalValue(outbound, name)}</dd></Fragment>)}</dl>
    <p className="muted">Keep original writes nothing. Set value writes exactly your value; Unset removes only that field. Backend checks address and paired authentication.</p>
    <h4>Upstream address and port</h4>
    {group(proxyUpstreamFields)}
    <details className="xhttp-group"><summary>Optional upstream authentication and user level</summary>
      <p className="muted">Username and password belong to this upstream proxy. HTTP supports TCP only.</p>
      {group(proxyAuthFields)}
    </details>
    <div className="draft-actions">
      <button type="button" disabled={invalid} onClick={() => onSubmit(edits)}>Submit proxy to local Draft</button>
      <button type="button" onClick={onCancel}>Cancel proxy edit</button>
    </div>
  </div>;
}
