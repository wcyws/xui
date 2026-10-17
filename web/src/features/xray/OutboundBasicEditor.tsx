import { useEffect, useMemo, useState } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { readProxyOutbounds, type ProxyOutbound } from './outboundProxyFields';
import { basicProtocols, outboundBasicFields, outboundCombination, outboundTransportArms, readBasicOutbound, submitOutboundBasicFields, type OutboundCombination } from './outboundBasicFields';
import { fieldEdits, originalValue } from './xhttpFields';

function BasicFields({ source, onCancel, onSubmit }: {
  source: ProxyOutbound; onCancel: () => void; onSubmit: (edits: ReturnType<typeof fieldEdits>, combination: OutboundCombination | null) => void;
}) {
  const [edits, setEdits] = useState(() => fieldEdits(source, outboundBasicFields));
  const [originalCombination] = useState(() => outboundCombination(source));
  const [combination, setCombination] = useState(originalCombination);
  const transportChanged = combination?.transport !== originalCombination?.transport;
  const securityChanged = combination?.security !== originalCombination?.security;
  const incompatible = (transportChanged || securityChanged) && combination?.transport === 'ws' && combination.security === 'reality';
  return <div role="dialog" aria-label="Edit outbound basic fields">
    <dl className="kv">{['id', 'protocol', 'dependency_outbound_id'].map((name) => <div key={name}><dt>{name} (read-only)</dt><dd><code>{originalValue(source, name)}</code></dd></div>)}</dl>
    <div className="xhttp-fields">{outboundBasicFields.map((definition) => <XHTTPField key={definition.name} definition={definition}
      original={source} edit={edits[definition.name]} allowUnset={definition.name !== 'tag'}
      onChange={(edit) => setEdits((current) => ({ ...current, [definition.name]: edit }))} />)}</div>
    {source.protocol === 'vless' ? <section aria-label="Outbound VLESS transport and security">
      <h4>VLESS transport and security</h4>
      {combination && originalCombination ? <>
        <div className="inbound-basic-fields">
          <label>transport.Kind<select aria-label="Outbound transport" value={combination.transport}
            onChange={(event) => setCombination({ ...combination, transport: event.target.value as OutboundCombination['transport'] })}>
            {Object.keys(outboundTransportArms).map((kind) => <option key={kind} value={kind}>{kind}</option>)}
          </select></label>
          <label>security.Kind<select aria-label="Outbound security" value={combination.security}
            onChange={(event) => setCombination({ ...combination, security: event.target.value as OutboundCombination['security'] })}>
            {['none', 'tls', 'reality'].map((kind) => <option key={kind} value={kind}>{kind}</option>)}
          </select></label>
        </div>
        {transportChanged || securityChanged ? <p role="status">
          {transportChanged ? `Transport: ${originalCombination.transport} → ${combination.transport}. ` : ''}
          {securityChanged ? `Security: ${originalCombination.security} → ${combination.security}. ` : ''}
          Submitting will clear the changed categories' original parameters. Complete them in the existing matching forms; changes are not saved.
        </p> : null}
        {incompatible ? <p role="alert" className="draft-edit-error">REALITY 不兼容 WebSocket. Explicitly choose a compatible transport or security before submitting.</p> : null}
        <p className="muted">DownloadSettings is kept when switching. An existing download requires parent XHTTP with a mode other than stream-one. To remove it, return to XHTTP, complete the matching XHTTP form and explicitly Unset DownloadSettings there before switching again, or explicitly edit the original JSON. Save retains the configuration; Compile reports incompatible preserved configuration.</p>
      </> : <p className="muted">Combination is not editable: an ordinary VLESS object and transport/security objects with supported Kind values are required. Original JSON is kept; basic fields remain editable.</p>}
    </section> : null}
    <div className="draft-actions"><button type="button" disabled={incompatible} onClick={() => onSubmit(edits, combination)}>Submit outbound basic to local Draft</button>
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
      onSubmit={(edits, combination) => { onSubmit(submitOutboundBasicFields(outboundsText, opened.index, edits, combination)); setOpened(null); }} /> : null}
  </section>;
}
