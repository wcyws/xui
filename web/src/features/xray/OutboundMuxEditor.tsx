import { useEffect, useMemo, useState } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { readProxyOutbounds, type ProxyOutbound } from './outboundProxyFields';
import { muxFields, muxProtocols, readMuxObject, submitOutboundMuxFields, type MuxAction } from './outboundMuxFields';
import { fieldEdits, fieldError, originalValue } from './xhttpFields';

function MuxFields({ source, onCancel, onSubmit }: {
  source: ProxyOutbound; onCancel: () => void; onSubmit: (action: MuxAction, edits: ReturnType<typeof fieldEdits>) => void;
}) {
  const original = readMuxObject(source);
  const [action, setAction] = useState<MuxAction>('keep');
  const [edits, setEdits] = useState(() => fieldEdits(original, muxFields));
  const invalid = action === 'use' && muxFields.some((field) => fieldError(field, edits[field.name]));
  return <div role="dialog" aria-label="Edit outbound Mux fields">
    <dl className="kv">{['id', 'tag', 'protocol', 'send_through', 'dependency_outbound_id'].map((name) => <div key={name}><dt>{name} (read-only)</dt><dd><code>{originalValue(source, name)}</code></dd></div>)}</dl>
    <label>mux<select aria-label="mux action" value={action} onChange={(event) => setAction(event.target.value as MuxAction)}>
      <option value="keep">Keep original</option><option value="use">Use / edit object</option><option value="unset">Unset</option>
    </select></label>
    <p className="muted">Original mux: <code>{originalValue(source, 'mux')}</code></p>
    {action === 'use' ? <details className="xhttp-group" open>
      <summary>Mux / XUDP fields</summary>
      <div className="xhttp-fields">{muxFields.map((definition) => <XHTTPField key={definition.name} definition={definition}
        original={original} edit={edits[definition.name]} onChange={(edit) => setEdits((current) => ({ ...current, [definition.name]: edit }))} />)}</div>
    </details> : null}
    <div className="draft-actions"><button type="button" disabled={!!invalid} onClick={() => onSubmit(action, edits)}>Submit Mux to local Draft</button>
      <button type="button" onClick={onCancel}>Cancel Mux edit</button></div>
  </div>;
}

export function OutboundMuxEditor({ outboundsText, disabled, onSubmit }: {
  outboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readProxyOutbounds(outboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [outboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [outboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) => muxProtocols.includes(row.protocol));
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readMuxObject(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === outboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="Outbound Mux editor">
    <h3>Outbound Mux / XUDP fields</h3>
    <p className="muted">Select an existing P0 outbound in this local Draft. Actual use depends on the target Core, protocol and upstream. Submit locally, then Save Draft centrally; Save and Compile do not apply changes. Use explicit Push to apply.</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">Cannot edit Mux fields: {inputs.error || shapeError} Original JSON is kept.</p> : null}
    {!inputs.error && available.length === 0 ? <p>No existing P0 outbounds in the local Draft.</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>Existing local Mux outbound
        <select aria-label="Existing local Mux outbound" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">Select an existing P0 outbound</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>Edit outbound Mux fields</button>
    </> : null}
    {current ? <MuxFields source={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(action, edits) => { onSubmit(submitOutboundMuxFields(outboundsText, opened.index, action, edits)); setOpened(null); }} /> : null}
  </section>;
}
