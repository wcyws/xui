import { useEffect, useMemo, useState } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { fieldEdits, fieldError, type FieldEdit, type FieldEdits } from './xhttpFields';
import { readTransportInbounds, readTransportObject, submitTransportFields, type TransportInbound } from './inboundTransportFields';

export function InboundTransportEditor({ inboundsText, disabled, onSubmit }: {
  inboundsText: string;
  disabled: boolean;
  onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readTransportInbounds(inboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [inboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [inboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) =>
    row.protocol === 'vless' && (row.transport?.Kind === 'ws' || row.transport?.Kind === 'grpc'));
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readTransportObject(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === inboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="Inbound WebSocket and gRPC editor">
    <h3>Inbound WebSocket / gRPC fields</h3>
    <p className="muted">Select an existing VLESS WebSocket or gRPC inbound in this local Draft. Submit locally, then use Save Draft to save centrally and explicit Push to apply.</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">Cannot edit transport fields: {inputs.error || shapeError} Original JSON is kept.</p> : null}
    {!inputs.error && available.length === 0 ? <p>No existing VLESS WebSocket or gRPC inbounds in the local Draft.</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>Existing local WebSocket or gRPC inbound
        <select aria-label="Existing local WebSocket or gRPC inbound" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">Select an existing VLESS WebSocket or gRPC inbound</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol} · {String(row.transport.Kind)}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: inboundsText })}>Edit inbound transport fields</button>
    </> : null}
    {current ? <TransportForm inbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(edits) => {
        onSubmit(submitTransportFields(inboundsText, opened.index, edits));
        setOpened(null);
      }} /> : null}
  </section>;
}

function TransportForm({ inbound, onCancel, onSubmit }: {
  inbound: TransportInbound;
  onCancel: () => void;
  onSubmit: (edits: FieldEdits) => void;
}) {
  const { kind, value, fields } = readTransportObject(inbound);
  const [edits, setEdits] = useState(() => fieldEdits(value, [...fields.common, ...fields.advanced]));
  const invalid = [...fields.common, ...fields.advanced].some((definition) => fieldError(definition, edits[definition.name]));
  const change = (name: string, edit: FieldEdit) => setEdits((current) => ({ ...current, [name]: edit }));
  const group = (definitions: typeof fields.common) => <div className="xhttp-fields">{definitions.map((definition) =>
    <XHTTPField key={definition.name} definition={definition} original={value} edit={edits[definition.name]}
      onChange={(edit) => change(definition.name, edit)} />)}</div>;
  return <div role="dialog" aria-label="Edit inbound transport fields" className="inbound-xhttp-form">
    <dl className="kv"><dt>id (read-only)</dt><dd className="mono">{inbound.id}</dd>
      <dt>tag (read-only)</dt><dd>{inbound.tag}</dd><dt>protocol (read-only)</dt><dd>{inbound.protocol}</dd>
      <dt>transport (read-only)</dt><dd>{kind}</dd></dl>
    <p className="muted">Keep original writes nothing. Set value writes exactly your value; Unset removes only that field. Backend checks combinations. Collapsing advanced fields keeps their values.</p>
    {group(fields.common)}
    <details className="xhttp-group"><summary>Advanced {kind === 'ws' ? 'WebSocket' : 'gRPC'} fields</summary>
      {group(fields.advanced)}
    </details>
    <div className="draft-actions">
      <button type="button" disabled={invalid} onClick={() => onSubmit(edits)}>Submit transport to local Draft</button>
      <button type="button" onClick={onCancel}>Cancel transport edit</button>
    </div>
  </div>;
}
