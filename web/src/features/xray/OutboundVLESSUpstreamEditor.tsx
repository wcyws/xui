import { Fragment, useEffect, useMemo, useState } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { fieldEdits, fieldError, originalValue, type FieldEdits } from './xhttpFields';
import { vlessUpstreamFields, readVLESSUpstreamObjects, readVLESSUpstreamOutbounds, submitVLESSUpstreamFields } from './outboundVLESSUpstreamFields';
import type { ProxyOutbound } from './outboundProxyFields';

export function OutboundVLESSUpstreamEditor({ outboundsText, disabled, onSubmit }: {
  outboundsText: string;
  disabled: boolean;
  onSubmit: (text: string) => void;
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
    try { readVLESSUpstreamObjects(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === outboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="Outbound VLESS upstream editor">
    <h3>Outbound VLESS upstream fields</h3>
    <p className="muted">Select an existing ordinary VLESS upstream in this local Draft. Submit locally, then use Save Draft to save centrally and explicit Push to apply.</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">Cannot edit VLESS upstream fields: {inputs.error || shapeError} Original JSON is kept.</p> : null}
    {!inputs.error && available.length === 0 ? <p>No existing VLESS outbounds in the local Draft.</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>Existing local VLESS upstream outbound
        <select aria-label="Existing local VLESS upstream outbound" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">Select an existing VLESS upstream outbound</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>Edit outbound VLESS upstream fields</button>
    </> : null}
    {current ? <VLESSUpstreamForm outbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(edits) => { onSubmit(submitVLESSUpstreamFields(outboundsText, opened.index, edits)); setOpened(null); }} /> : null}
  </section>;
}

function VLESSUpstreamForm({ outbound, onCancel, onSubmit }: {
  outbound: ProxyOutbound;
  onCancel: () => void;
  onSubmit: (edits: FieldEdits) => void;
}) {
  const { endpoint, transport, security } = readVLESSUpstreamObjects(outbound);
  const [edits, setEdits] = useState(() => fieldEdits(endpoint, vlessUpstreamFields));
  const invalid = vlessUpstreamFields.some((definition) => fieldError(definition, edits[definition.name]));
  return <div role="dialog" aria-label="Edit outbound VLESS upstream fields" className="inbound-xhttp-form">
    <dl className="kv">{['id', 'tag', 'protocol', 'send_through', 'dependency_outbound_id'].map((name) =>
      <Fragment key={name}><dt>{name} (read-only)</dt><dd className="mono">{originalValue(outbound, name)}</dd></Fragment>)}
      <dt>transport.Kind (read-only)</dt><dd className="mono">{originalValue(transport, 'Kind')}</dd>
      <dt>security.Kind (read-only)</dt><dd className="mono">{originalValue(security, 'Kind')}</dd>
    </dl>
    <p className="muted">Keep original writes nothing. Set value writes exactly your value; Unset removes only that field. Backend checks connection values. Upstream authentication is separate from inbound client identities.</p>
    <h4>Upstream connection and protocol</h4>
    <div className="xhttp-fields">{vlessUpstreamFields.map((definition) => <XHTTPField key={definition.name} definition={definition}
      original={endpoint} edit={edits[definition.name]} onChange={(edit) => setEdits((current) => ({ ...current, [definition.name]: edit }))} />)}</div>
    <div className="draft-actions">
      <button type="button" disabled={invalid} onClick={() => onSubmit(edits)}>Submit VLESS upstream to local Draft</button>
      <button type="button" onClick={onCancel}>Cancel VLESS upstream edit</button>
    </div>
  </div>;
}
