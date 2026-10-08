import { useEffect, useMemo, useState } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { readProxyOutbounds, type ProxyOutbound } from './outboundProxyFields';
import { basicProtocols, outboundBasicFields, readBasicOutbound, submitOutboundBasicFields } from './outboundBasicFields';
import { fieldEdits, originalValue } from './xhttpFields';

function BasicFields({ source, onCancel, onSubmit }: {
  source: ProxyOutbound; onCancel: () => void; onSubmit: (edits: ReturnType<typeof fieldEdits>) => void;
}) {
  const [edits, setEdits] = useState(() => fieldEdits(source, outboundBasicFields));
  return <div role="dialog" aria-label="Edit outbound basic fields">
    <dl className="kv">{['id', 'protocol', 'dependency_outbound_id'].map((name) => <div key={name}><dt>{name} (read-only)</dt><dd><code>{originalValue(source, name)}</code></dd></div>)}</dl>
    <div className="xhttp-fields">{outboundBasicFields.map((definition) => <XHTTPField key={definition.name} definition={definition}
      original={source} edit={edits[definition.name]} allowUnset={definition.name !== 'tag'}
      onChange={(edit) => setEdits((current) => ({ ...current, [definition.name]: edit }))} />)}</div>
    <div className="draft-actions"><button type="button" onClick={() => onSubmit(edits)}>Submit outbound basic to local Draft</button>
      <button type="button" onClick={onCancel}>Cancel outbound basic edit</button></div>
  </div>;
}

export function OutboundBasicEditor({ outboundsText, disabled, onSubmit }: {
  outboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readProxyOutbounds(outboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [outboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [outboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) => basicProtocols.includes(row.protocol));
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readBasicOutbound(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === outboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="Outbound basic editor">
    <h3>Outbound basic fields</h3>
    <p className="muted">Select an existing P0 outbound in this local Draft. Submit locally, then Save Draft centrally. Default inbound routes use the stable outbound ID; keep any tags you wrote in raw patch or opaque settings consistent yourself. dependency_outbound_id only describes the dependency graph. Use explicit Push to apply saved changes.</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">Cannot edit outbound basic fields: {inputs.error || shapeError} Original JSON is kept.</p> : null}
    {!inputs.error && available.length === 0 ? <p>No existing P0 outbounds in the local Draft.</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>Existing local basic outbound
        <select aria-label="Existing local basic outbound" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">Select an existing P0 outbound</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>Edit outbound basic fields</button>
    </> : null}
    {current ? <BasicFields source={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(edits) => { onSubmit(submitOutboundBasicFields(outboundsText, opened.index, edits)); setOpened(null); }} /> : null}
  </section>;
}
