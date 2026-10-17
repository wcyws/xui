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
  return <section className="inbound-xhttp" aria-label="Outbound VLESS REALITY editor">
    <h3>Outbound VLESS REALITY fields</h3>
    <p className="muted">Select an existing ordinary VLESS XHTTP or gRPC REALITY outbound in this local Draft. Submit locally, then Save Draft centrally and use explicit Push to apply.</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">Cannot edit VLESS REALITY fields: {inputs.error || shapeError} Original JSON is kept.</p> : null}
    {!inputs.error && available.length === 0 ? <p>No existing VLESS outbounds in the local Draft.</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>Existing local VLESS REALITY outbound
        <select aria-label="Existing local VLESS REALITY outbound" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">Select an existing ordinary VLESS REALITY outbound</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>Edit outbound VLESS REALITY fields</button>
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
  return <div role="dialog" aria-label="Edit outbound VLESS REALITY fields" className="inbound-xhttp-form">
    <dl className="kv">{['id', 'tag', 'protocol', 'send_through', 'dependency_outbound_id'].map((name) =>
      <Fragment key={name}><dt>{name} (read-only)</dt><dd className="mono">{originalValue(outbound, name)}</dd></Fragment>)}
      <dt>transport.Kind (read-only)</dt><dd className="mono">{originalValue(transport, 'Kind')}</dd>
      <dt>security.Kind (read-only)</dt><dd className="mono">{originalValue(security, 'Kind')}</dd>
    </dl>
    <p className="muted">Keep original writes nothing; Set value writes exactly your string; Unset removes only that field. Core checks REALITY runtime values. Client ShortID is one string.</p>
    <h4>Client REALITY</h4>
    <div className="xhttp-fields">{vlessRealityFields.map((definition) =>
      <XHTTPField key={definition.name} definition={definition} original={reality} edit={edits[definition.name]}
        onChange={(edit) => change(definition.name, edit)} />)}</div>
    <div className="draft-actions">
      <button type="button" disabled={invalid} onClick={() => onSubmit(edits)}>Submit VLESS REALITY to local Draft</button>
      <button type="button" onClick={onCancel}>Cancel VLESS REALITY edit</button>
    </div>
  </div>;
}
