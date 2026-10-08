import { useEffect, useMemo, useState } from 'react';
import { basicFields, basicKind, inboundCombination, readBasicInputs, submitBasicFields, transportArms, vlessFields, vlessProtocolConfig, type BasicFields, type BasicInbound, type BasicOutbound, type InboundCombination } from './inboundBasicFields';
import { XHTTPField } from './InboundXMUXFields';
import { fieldEdits, type FieldEdits } from './xhttpFields';

export function InboundBasicEditor({ inboundsText, outboundsText, disabled, onSubmit }: {
  inboundsText: string;
  outboundsText: string;
  disabled: boolean;
  onSubmit: (inboundsText: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; inbounds: string; outbounds: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { ...readBasicInputs(inboundsText, outboundsText), error: null }; }
    catch (cause) { return { inbounds: [], outbounds: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [inboundsText, outboundsText]);
  useEffect(() => {
    setOpened(null);
    setSelected('');
  }, [inboundsText, outboundsText, disabled]);
  const current = opened && !disabled && opened.inbounds === inboundsText && opened.outbounds === outboundsText;
  const available = inputs.inbounds.map((row, index) => ({ row, index }))
    .filter(({ row }) => row.protocol === 'vless' || row.protocol === 'hysteria2');
  return <section className="inbound-basic" aria-label="Inbound basic editor">
    <h3>Inbound basic fields</h3>
    <p className="muted">Edit an existing VLESS or Hysteria2 inbound in the local Draft. Submit here, then use Save Draft to save centrally. Explicit Push applies saved changes.</p>
    {inputs.error ? <p role="alert" className="draft-edit-error">Cannot edit basic fields: {inputs.error} Original JSON is kept.</p> : null}
    {!inputs.error && available.length === 0 ? <p>No existing VLESS or Hysteria2 inbounds in the local Draft.</p> : null}
    {available.length > 0 || inputs.error ? <>
    <label>Existing local inbound
      <select aria-label="Existing local inbound" value={selected} disabled={disabled || !!inputs.error}
        onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
        <option value="">Select an existing inbound</option>
        {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
      </select>
    </label>
    <button type="button" disabled={disabled || !!inputs.error || selected === ''}
      onClick={() => setOpened({ index: Number(selected), inbounds: inboundsText, outbounds: outboundsText })}>Edit inbound basic fields</button>
    </> : null}
    {current ? <BasicForm inbound={inputs.inbounds[opened.index]} outbounds={inputs.outbounds}
      onCancel={() => setOpened(null)} onSubmit={(original, fields, protocolEdits, combination) => {
        onSubmit(submitBasicFields(inboundsText, opened.index, original, fields, protocolEdits, combination));
        setOpened(null);
      }} /> : null}
  </section>;
}

function BasicForm({ inbound, outbounds, onCancel, onSubmit }: {
  inbound: BasicInbound;
  outbounds: BasicOutbound[];
  onCancel: () => void;
  onSubmit: (original: BasicFields, fields: BasicFields, protocolEdits: FieldEdits | null, combination: InboundCombination | null) => void;
}) {
  const [original] = useState(() => basicFields(inbound));
  const [fields, setFields] = useState(original);
  const protocol = vlessProtocolConfig(inbound);
  const [protocolEdits, setProtocolEdits] = useState(() => protocol ? fieldEdits(protocol, vlessFields) : null);
  const [originalCombination] = useState(() => inboundCombination(inbound));
  const [combination, setCombination] = useState(originalCombination);
  const transportChanged = combination?.transport !== originalCombination?.transport;
  const securityChanged = combination?.security !== originalCombination?.security;
  const incompatible = (transportChanged || securityChanged) && combination?.transport === 'ws' && combination.security === 'reality';
  const portChanged = fields.port !== original.port;
  const portValid = !portChanged || (/^\d+$/.test(fields.port) && Number(fields.port) >= 1 && Number(fields.port) <= 65535);
  const outboundIndex = outbounds.findIndex((row) => row.id === fields.default_outbound_id);
  const missing = fields.default_outbound_id !== '' && outboundIndex < 0;
  const edit = (field: keyof BasicFields, value: string) => setFields((current) => ({ ...current, [field]: value }));
  return <div role="dialog" aria-label="Edit inbound basic fields" className="inbound-basic-form">
    <dl className="kv"><dt>id (read-only)</dt><dd className="mono">{inbound.id}</dd>
      <dt>protocol (read-only)</dt><dd>{inbound.protocol}</dd>
      <dt>transport.Kind (read-only)</dt><dd>{basicKind(inbound, 'transport')}</dd>
      <dt>security.Kind (read-only)</dt><dd>{basicKind(inbound, 'security')}</dd></dl>
    <div className="inbound-basic-fields">
      <label>tag<input aria-label="Inbound tag" value={fields.tag} onChange={(event) => edit('tag', event.target.value)} /></label>
      <label>listen<input aria-label="Inbound listen" value={fields.listen} onChange={(event) => edit('listen', event.target.value)} /></label>
      <label>port<input aria-label="Inbound port" inputMode="numeric" value={fields.port} onChange={(event) => edit('port', event.target.value)} /></label>
      <label>default_outbound_id
        <select aria-label="Inbound default outbound" value={missing ? 'missing' : fields.default_outbound_id === '' ? '' : String(outboundIndex)}
          onChange={(event) => edit('default_outbound_id', event.target.value === '' ? '' : outbounds[Number(event.target.value)].id)}>
          <option value="">No explicit default mapping</option>
          {missing ? <option value="missing" disabled>{fields.default_outbound_id} · missing from local outbounds (kept)</option> : null}
          {outbounds.map((row, index) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
        </select>
      </label>
    </div>
    {missing ? <p className="muted">Current default reference is missing; it stays unchanged unless you select another mapping. Backend validation/compilation reports unresolved references.</p> : null}
    {!portValid ? <p role="alert" className="draft-edit-error">Edited port must be an integer from 1 to 65535.</p> : null}
    <p className="muted">Unedited optional fields keep their original absent/null/empty values. Clearing listen or the default mapping submits an explicit empty string when changed.</p>
    {inbound.protocol === 'vless' ? <section aria-label="VLESS protocol parameters">
      <h4>VLESS protocol parameters</h4>
      {protocol && protocolEdits ? <div className="xhttp-fields">{vlessFields.map((definition) => <XHTTPField key={definition.name}
        definition={definition} original={protocol} edit={protocolEdits[definition.name]}
        onChange={(edit) => setProtocolEdits((current) => ({ ...current!, [definition.name]: edit }))} />)}</div>
        : <p className="muted">Protocol parameters are not editable: protocol_config must be an object. Original JSON is kept; basic fields remain editable.</p>}
    </section> : null}
    {inbound.protocol === 'vless' ? <section aria-label="VLESS transport and security">
      <h4>VLESS transport and security</h4>
      {combination && originalCombination ? <>
        <div className="inbound-basic-fields">
          <label>transport.Kind<select aria-label="Inbound transport" value={combination.transport}
            onChange={(event) => setCombination({ ...combination, transport: event.target.value as InboundCombination['transport'] })}>
            {Object.keys(transportArms).map((kind) => <option key={kind} value={kind}>{kind}</option>)}
          </select></label>
          <label>security.Kind<select aria-label="Inbound security" value={combination.security}
            onChange={(event) => setCombination({ ...combination, security: event.target.value as InboundCombination['security'] })}>
            {['none', 'tls', 'reality'].map((kind) => <option key={kind} value={kind}>{kind}</option>)}
          </select></label>
        </div>
        {transportChanged || securityChanged ? <p role="status">
          {transportChanged ? `Transport: ${originalCombination.transport} → ${combination.transport}. ` : ''}
          {securityChanged ? `Security: ${originalCombination.security} → ${combination.security}. ` : ''}
          Submitting will clear the changed categories' original parameters. Complete them in the existing matching forms; changes are not saved.
        </p> : null}
        {incompatible ? <p role="alert" className="draft-edit-error">REALITY 不兼容 WebSocket. Explicitly choose a compatible transport or security before submitting.</p> : null}
      </> : <p className="muted">Combination is not editable: transport and security must be objects with supported VLESS Kind values. Original JSON is kept; basic and protocol fields remain editable.</p>}
    </section> : null}
    <div className="draft-actions">
      <button type="button" disabled={!portValid || incompatible} onClick={() => onSubmit(original, fields, protocolEdits, combination)}>Submit to local Draft</button>
      <button type="button" onClick={onCancel}>Cancel basic edit</button>
    </div>
  </div>;
}
