import { useEffect, useMemo, useState } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { fieldEdits, fieldError, type FieldEdit, type FieldEdits } from './xhttpFields';
import { readVLESSTransportOutbounds, readVLESSTransportObject, submitVLESSTransportFields } from './outboundVLESSTransportFields';
import { isObject, type ProxyOutbound } from './outboundProxyFields';

export function OutboundVLESSTransportEditor({ outboundsText, disabled, onSubmit }: {
  outboundsText: string;
  disabled: boolean;
  onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readVLESSTransportOutbounds(outboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [outboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [outboundsText, disabled]);
  const available = inputs.rows.flatMap((row, index) =>
    row.protocol === 'vless' && isObject(row.vless) && isObject(row.vless.transport) &&
    (row.vless.transport.Kind === 'ws' || row.vless.transport.Kind === 'grpc')
      ? [{ row, index, kind: row.vless.transport.Kind }] : []);
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readVLESSTransportObject(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === outboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="Outbound VLESS WebSocket and gRPC editor">
    <h3>Outbound VLESS WebSocket / gRPC fields</h3>
    <p className="muted">Select an existing ordinary VLESS WebSocket or gRPC outbound in this local Draft. Submit locally, then use Save Draft to save centrally and explicit Push to apply.</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">Cannot edit VLESS transport fields: {inputs.error || shapeError} Original JSON is kept.</p> : null}
    {!inputs.error && available.length === 0 ? <p>No existing ordinary VLESS WebSocket or gRPC outbounds in the local Draft.</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>Existing local VLESS WebSocket or gRPC outbound
        <select aria-label="Existing local VLESS WebSocket or gRPC outbound" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">Select an existing ordinary VLESS WebSocket or gRPC outbound</option>
          {available.map(({ row, index, kind }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol} · {kind}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>Edit outbound VLESS transport fields</button>
    </> : null}
    {current ? <TransportForm outbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(edits) => {
        onSubmit(submitVLESSTransportFields(outboundsText, opened.index, edits));
        setOpened(null);
      }} /> : null}
  </section>;
}

function TransportForm({ outbound, onCancel, onSubmit }: {
  outbound: ProxyOutbound;
  onCancel: () => void;
  onSubmit: (edits: FieldEdits) => void;
}) {
  const { kind, value, fields, security } = readVLESSTransportObject(outbound);
  const [edits, setEdits] = useState(() => fieldEdits(value, [...fields.common, ...fields.advanced]));
  const invalid = [...fields.common, ...fields.advanced].some((definition) => fieldError(definition, edits[definition.name]));
  const change = (name: string, edit: FieldEdit) => setEdits((current) => ({ ...current, [name]: edit }));
  const group = (definitions: typeof fields.common) => <div className="xhttp-fields">{definitions.map((definition) =>
    <XHTTPField key={definition.name} definition={definition} original={value} edit={edits[definition.name]}
      onChange={(edit) => change(definition.name, edit)} />)}</div>;
  return <div role="dialog" aria-label="Edit outbound VLESS transport fields" className="inbound-xhttp-form">
    <dl className="kv"><dt>id (read-only)</dt><dd className="mono">{outbound.id}</dd>
      <dt>tag (read-only)</dt><dd>{outbound.tag}</dd><dt>protocol (read-only)</dt><dd>{outbound.protocol}</dd>
      <dt>transport.Kind (read-only)</dt><dd>{kind}</dd>
      <dt>security.Kind (read-only)</dt><dd>{String(security.Kind)}</dd></dl>
    <p className="muted">Keep original writes nothing. Set value writes exactly your value; Unset removes only that field. Backend checks combinations. Collapsing advanced fields keeps their values.</p>
    {group(fields.common)}
    <details className="xhttp-group"><summary>Advanced {kind === 'ws' ? 'WebSocket' : 'gRPC'} fields</summary>
      {group(fields.advanced)}
    </details>
    <div className="draft-actions">
      <button type="button" disabled={invalid} onClick={() => onSubmit(edits)}>Submit VLESS transport to local Draft</button>
      <button type="button" onClick={onCancel}>Cancel VLESS transport edit</button>
    </div>
  </div>;
}
