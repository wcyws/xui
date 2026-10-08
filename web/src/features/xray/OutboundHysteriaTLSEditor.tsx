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
  return <section className="inbound-xhttp" aria-label="Outbound Hysteria2 TLS editor">
    <h3>Outbound Hysteria2 TLS fields</h3>
    <p className="muted">Select an existing Hysteria2 TLS outbound in this local Draft. Submit locally, then Save Draft centrally and use explicit Push to apply.</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">Cannot edit Hysteria2 TLS fields: {inputs.error || shapeError} Original JSON is kept.</p> : null}
    {!inputs.error && available.length === 0 ? <p>No existing Hysteria2 outbounds in the local Draft.</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>Existing local Hysteria2 TLS outbound
        <select aria-label="Existing local Hysteria2 TLS outbound" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">Select an existing Hysteria2 TLS outbound</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>Edit outbound Hysteria2 TLS fields</button>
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
  return <div role="dialog" aria-label="Edit outbound Hysteria2 TLS fields" className="inbound-xhttp-form">
    <dl className="kv">{['id', 'tag', 'protocol', 'send_through', 'dependency_outbound_id'].map((name) =>
      <Fragment key={name}><dt>{name} (read-only)</dt><dd className="mono">{originalValue(outbound, name)}</dd></Fragment>)}
      <dt>hysteria2.version (read-only)</dt><dd className="mono">{originalValue(endpoint, 'version')}</dd>
      <dt>transport.Kind (read-only)</dt><dd className="mono">{outboundHysteriaTLSReadOnly(endpoint, ['transport', 'Kind'])}</dd>
      <dt>transport.Hysteria.Version (read-only)</dt><dd className="mono">{outboundHysteriaTLSReadOnly(endpoint, ['transport', 'Hysteria', 'Version'])}</dd>
      <dt>security.Kind (read-only)</dt><dd className="mono">{originalValue(security, 'Kind')}</dd>
    </dl>
    <p className="muted">Keep original writes nothing; Set value writes your value; Unset removes only that field. Backend checks combinations. Collapsing groups keeps your edits.</p>
    <h4>{outboundHysteriaTLSGroups[0].title}</h4>{fields(outboundHysteriaTLSGroups[0])}
    {outboundHysteriaTLSGroups.slice(1).map((group) => <details className="xhttp-group" key={group.title}>
      <summary>{group.title}</summary>{fields(group)}</details>)}
    <div className="draft-actions">
      <button type="button" disabled={invalid} onClick={() => onSubmit(edits)}>Submit Hysteria2 TLS to local Draft</button>
      <button type="button" onClick={onCancel}>Cancel Hysteria2 TLS edit</button>
    </div>
  </div>;
}
