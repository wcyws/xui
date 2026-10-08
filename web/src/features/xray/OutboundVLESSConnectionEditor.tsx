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
  return <section className="inbound-xhttp" aria-label="Outbound VLESS connection editor">
    <h3>Outbound VLESS connection fields</h3>
    <p className="muted">Select an existing VLESS connection outbound in this local Draft. Submit locally, then use Save Draft to save centrally and explicit Push to apply.</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">Cannot edit VLESS connection fields: {inputs.error || shapeError} Original JSON is kept.</p> : null}
    {!inputs.error && available.length === 0 ? <p>No existing VLESS connection outbounds in the local Draft.</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>Existing local VLESS connection outbound
        <select aria-label="Existing local VLESS connection outbound" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">Select an existing VLESS connection outbound</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>Edit outbound VLESS connection fields</button>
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
  return <div role="dialog" aria-label="Edit outbound VLESS connection fields" className="inbound-xhttp-form">
    <dl className="kv">{['id', 'tag', 'protocol', 'send_through', 'dependency_outbound_id'].map((name) =>
      <Fragment key={name}><dt>{name} (read-only)</dt><dd className="mono">{originalValue(outbound, name)}</dd></Fragment>)}
      <dt>transport.Kind (read-only)</dt><dd className="mono">{originalValue(transport, 'Kind')}</dd>
      <dt>security.Kind (read-only)</dt><dd className="mono">{originalValue(security, 'Kind')}</dd>
    </dl>
    <p className="muted">Keep original writes nothing. Set value writes exactly your value; Unset removes only that field. Backend checks connection values; Core checks REALITY runtime values. System internal credentials are kept.</p>
    <h4>Connection and protocol</h4>
    {group(vlessConnectionFields, endpoint, endpointEdits, (name, edit) => setEndpointEdits((current) => ({ ...current, [name]: edit })))}
    <h4>Client REALITY</h4>
    <p className="muted">Client ShortID is one string. Server REALITY fields are kept.</p>
    {group(vlessRealityFields, reality, realityEdits, (name, edit) => setRealityEdits((current) => ({ ...current, [name]: edit })))}
    <div className="draft-actions">
      <button type="button" disabled={invalid} onClick={() => onSubmit(endpointEdits, realityEdits)}>Submit VLESS connection to local Draft</button>
      <button type="button" onClick={onCancel}>Cancel VLESS connection edit</button>
    </div>
  </div>;
}
