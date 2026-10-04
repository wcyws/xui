import { useEffect, useMemo, useState } from 'react';
import { InboundXMUXFields, XHTTPField } from './InboundXMUXFields';
import { fieldEdits, fieldError, readXHTTPInbounds, readXHTTPObjects, submitXHTTPFields, xhttpGroups, xmuxFields,
  type FieldEdit, type XHTTPInbound } from './xhttpFields';

export function InboundXHTTPEditor({ inboundsText, disabled, onSubmit }: {
  inboundsText: string;
  disabled: boolean;
  onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readXHTTPInbounds(inboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [inboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [inboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) =>
    row.protocol === 'vless' && row.transport?.Kind === 'xhttp');
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readXHTTPObjects(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === inboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="Inbound XHTTP editor">
    <h3>Inbound XHTTP fields</h3>
    <p className="muted">Select an existing VLESS/XHTTP inbound in this local Draft. Submit locally, then use Save Draft to save centrally and explicit Push to apply.</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">Cannot edit XHTTP fields: {inputs.error || shapeError} Original JSON is kept.</p> : null}
    {!inputs.error && available.length === 0 ? <p>No existing VLESS/XHTTP inbounds in the local Draft.</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>Existing local XHTTP inbound
        <select aria-label="Existing local XHTTP inbound" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">Select an existing VLESS/XHTTP inbound</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol} · xhttp</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: inboundsText })}>Edit inbound XHTTP fields</button>
    </> : null}
    {current ? <XHTTPForm inbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(xhttp, xmux) => {
        onSubmit(submitXHTTPFields(inboundsText, opened.index, xhttp, xmux));
        setOpened(null);
      }} /> : null}
  </section>;
}

function XHTTPForm({ inbound, onCancel, onSubmit }: {
  inbound: XHTTPInbound;
  onCancel: () => void;
  onSubmit: (xhttp: ReturnType<typeof fieldEdits>, xmux: ReturnType<typeof fieldEdits>) => void;
}) {
  const { xhttp, xmux } = readXHTTPObjects(inbound);
  const [edits, setEdits] = useState(() => fieldEdits(xhttp, xhttpGroups.flatMap((group) => group.fields)));
  const [xmuxEdits, setXMUXEdits] = useState(() => fieldEdits(xmux, xmuxFields));
  const invalid = xhttpGroups.flatMap((group) => group.fields).some((definition) => fieldError(definition, edits[definition.name])) ||
    xmuxFields.some((definition) => fieldError(definition, xmuxEdits[definition.name]));
  const change = (name: string, edit: FieldEdit) => setEdits((current) => ({ ...current, [name]: edit }));
  const fields = (group: typeof xhttpGroups[number]) => <div className="xhttp-fields">{group.fields.map((definition) =>
    <XHTTPField key={definition.name} definition={definition} original={xhttp} edit={edits[definition.name]}
      onChange={(edit) => change(definition.name, edit)} />)}</div>;
  return <div role="dialog" aria-label="Edit inbound XHTTP fields" className="inbound-xhttp-form">
    <dl className="kv"><dt>id (read-only)</dt><dd className="mono">{inbound.id}</dd>
      <dt>tag (read-only)</dt><dd>{inbound.tag}</dd><dt>protocol (read-only)</dt><dd>{inbound.protocol}</dd>
      <dt>transport (read-only)</dt><dd>{String(inbound.transport.Kind)}</dd></dl>
    <p className="muted">Keep original writes nothing. Set value writes exactly your value; Unset removes only that field. Backend checks combinations. Collapsing a group or changing Mode/obfs keeps all other values.</p>
    {fields(xhttpGroups[0])}
    <details className="xhttp-group"><summary>Advanced XHTTP fields</summary>
      {xhttpGroups.slice(1).map((group) => <details className="xhttp-group" key={group.title}>
        <summary>{group.title}</summary>{fields(group)}
      </details>)}
      <InboundXMUXFields original={xmux} edits={xmuxEdits}
        onChange={(name, edit) => setXMUXEdits((current) => ({ ...current, [name]: edit }))} />
    </details>
    <div className="draft-actions">
      <button type="button" disabled={invalid} onClick={() => onSubmit(edits, xmuxEdits)}>Submit XHTTP to local Draft</button>
      <button type="button" onClick={onCancel}>Cancel XHTTP edit</button>
    </div>
  </div>;
}
