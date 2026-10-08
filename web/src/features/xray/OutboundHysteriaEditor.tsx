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
  return <section className="inbound-xhttp" aria-label="Outbound Hysteria2 editor">
    <h3>Outbound Hysteria2 fields</h3>
    <p className="muted">Select an existing Hysteria2 outbound in this local Draft. Submit locally, then use Save Draft to save centrally and explicit Push to apply.</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">Cannot edit Hysteria2 fields: {inputs.error || shapeError} Original JSON is kept.</p> : null}
    {!inputs.error && available.length === 0 ? <p>No existing Hysteria2 outbounds in the local Draft.</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>Existing local Hysteria2 outbound
        <select aria-label="Existing local Hysteria2 outbound" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">Select an existing Hysteria2 outbound</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>Edit outbound Hysteria2 fields</button>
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
  return <div role="dialog" aria-label="Edit outbound Hysteria2 fields" className="inbound-xhttp-form">
    <dl className="kv">{['id', 'tag', 'protocol', 'send_through', 'dependency_outbound_id'].map((name) =>
      <Fragment key={name}><dt>{name} (read-only)</dt><dd className="mono">{originalValue(outbound, name)}</dd></Fragment>)}
      <dt>hysteria2.version (read-only)</dt><dd className="mono">{originalValue(endpoint, 'version')}</dd>
      <dt>transport.Hysteria.Version (read-only)</dt><dd className="mono">{originalValue(hysteria, 'Version')}</dd>
      <dt>security.Kind (read-only)</dt><dd className="mono">{originalValue(endpoint.security && typeof endpoint.security === 'object' && !Array.isArray(endpoint.security) ? endpoint.security as Record<string, unknown> : {}, 'Kind')}</dd>
    </dl>
    <p className="muted">Keep original writes nothing. Set value writes exactly your value; Unset removes only that field. Backend checks endpoint and transport values.</p>
    <h4>Upstream address and port</h4>
    {group(hysteriaUpstreamFields, endpoint, endpointEdits, (name, edit) => setEndpointEdits((current) => ({ ...current, [name]: edit })))}
    <h4>Hysteria transport</h4>
    <p className="muted">Auth is the credential for this upstream. Inbound client identities remain separate.</p>
    {group(hysteriaTransportFields, hysteria, transportEdits, (name, edit) => setTransportEdits((current) => ({ ...current, [name]: edit })))}
    <div className="draft-actions">
      <button type="button" disabled={invalid} onClick={() => onSubmit(endpointEdits, transportEdits)}>Submit Hysteria2 to local Draft</button>
      <button type="button" onClick={onCancel}>Cancel Hysteria2 edit</button>
    </div>
  </div>;
}
