import { Fragment, useEffect, useMemo, useState } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { readVLESSUpstreamOutbounds } from './outboundVLESSUpstreamFields';
import type { ProxyOutbound } from './outboundProxyFields';
import { outboundVLESSTLSFields, outboundVLESSTLSGroups, readOutboundVLESSTLSObjects, submitOutboundVLESSTLSFields } from './outboundVLESSTLSFields';
import { fieldEdits, fieldError, originalValue, type FieldEdit, type FieldEdits } from './xhttpFields';

export function OutboundVLESSTLSEditor({ outboundsText, disabled, onSubmit }: {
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
    try { readOutboundVLESSTLSObjects(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === outboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="Outbound VLESS TLS editor">
    <h3>Outbound VLESS TLS fields</h3>
    <p className="muted">Select an existing ordinary VLESS TLS outbound in this local Draft. Submit locally, then Save Draft centrally and use explicit Push to apply.</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">Cannot edit VLESS TLS fields: {inputs.error || shapeError} Original JSON is kept.</p> : null}
    {!inputs.error && available.length === 0 ? <p>No existing VLESS outbounds in the local Draft.</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>Existing local VLESS TLS outbound
        <select aria-label="Existing local VLESS TLS outbound" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">Select an existing ordinary VLESS TLS outbound</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>Edit outbound VLESS TLS fields</button>
    </> : null}
    {current ? <TLSForm outbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(edits) => { onSubmit(submitOutboundVLESSTLSFields(outboundsText, opened.index, edits)); setOpened(null); }} /> : null}
  </section>;
}

function TLSForm({ outbound, onCancel, onSubmit }: {
  outbound: ProxyOutbound; onCancel: () => void; onSubmit: (edits: FieldEdits) => void;
}) {
  const { transport, security, tls } = readOutboundVLESSTLSObjects(outbound);
  const [edits, setEdits] = useState(() => fieldEdits(tls, outboundVLESSTLSFields));
  const invalid = outboundVLESSTLSFields.some((definition) => fieldError(definition, edits[definition.name]));
  const change = (name: string, edit: FieldEdit) => setEdits((current) => ({ ...current, [name]: edit }));
  const fields = (group: typeof outboundVLESSTLSGroups[number]) => <div className="xhttp-fields">{group.fields.map((definition) =>
    <XHTTPField key={definition.name} definition={definition} original={tls} edit={edits[definition.name]}
      onChange={(edit) => change(definition.name, edit)} />)}</div>;
  return <div role="dialog" aria-label="Edit outbound VLESS TLS fields" className="inbound-xhttp-form">
    <dl className="kv">{['id', 'tag', 'protocol', 'send_through', 'dependency_outbound_id'].map((name) =>
      <Fragment key={name}><dt>{name} (read-only)</dt><dd className="mono">{originalValue(outbound, name)}</dd></Fragment>)}
      <dt>transport.Kind (read-only)</dt><dd className="mono">{originalValue(transport, 'Kind')}</dd>
      <dt>security.Kind (read-only)</dt><dd className="mono">{originalValue(security, 'Kind')}</dd>
    </dl>
    <p className="muted">Keep original writes nothing; Set value writes your value; Unset removes only that field. Backend checks combinations. Collapsing groups keeps your edits.</p>
    <h4>{outboundVLESSTLSGroups[0].title}</h4>{fields(outboundVLESSTLSGroups[0])}
    {outboundVLESSTLSGroups.slice(1).map((group) => <details className="xhttp-group" key={group.title}>
      <summary>{group.title}</summary>{fields(group)}</details>)}
    <div className="draft-actions">
      <button type="button" disabled={invalid} onClick={() => onSubmit(edits)}>Submit VLESS TLS to local Draft</button>
      <button type="button" onClick={onCancel}>Cancel VLESS TLS edit</button>
    </div>
  </div>;
}
