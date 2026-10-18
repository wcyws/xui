import { useEffect, useMemo, useState } from 'react';
import { originalValue } from './xhttpFields';
import { finalMaskValueEdit, finalMaskInvalid, type FinalMaskEdit } from './finalMaskFields';
import { readFinalMaskOutbounds, readOutboundFinalMaskObjects, submitOutboundFinalMaskFields } from './outboundHysteriaFinalMaskFields';
import { outboundHysteriaTLSReadOnly } from './outboundHysteriaTLSFields';
import { type HysteriaOutbound } from './outboundHysteriaFields';
import { FinalMaskPresence, InboundFinalMaskLists } from './InboundFinalMaskLists';
import { InboundFinalMaskQUICFields } from './InboundFinalMaskQUICFields';

export function OutboundHysteriaFinalMaskEditor({ outboundsText, disabled, onSubmit }: {
  outboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readFinalMaskOutbounds(outboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [outboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [outboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) => ['vless', 'hysteria2'].includes(row.protocol));
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readOutboundFinalMaskObjects(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === outboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="Outbound FinalMask editor">
    <h3>Outbound FinalMask fields</h3>
    <p className="muted">Select an existing ordinary VLESS RAW/XHTTP/WebSocket/gRPC, internal VLESS RAW+REALITY or Hysteria2 outbound in this local Draft. Submit locally, then Save Draft centrally. Compile previews saved values.</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">Cannot edit FinalMask fields: {inputs.error || shapeError} Original JSON is kept.</p> : null}
    {!inputs.error && available.length === 0 ? <p>No existing VLESS or Hysteria2 outbounds in the local Draft.</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>Existing local FinalMask outbound<select aria-label="Existing local FinalMask outbound" value={selected} disabled={disabled || !!inputs.error}
        onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
        <option value="">Select an existing VLESS or Hysteria2 outbound</option>
        {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
      </select></label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''} onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>Edit outbound FinalMask fields</button>
    </> : null}
    {current ? <FinalMaskForm outbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(edit) => { onSubmit(submitOutboundFinalMaskFields(outboundsText, opened.index, edit)); setOpened(null); }} /> : null}
  </section>;
}
function FinalMaskForm({ outbound, onCancel, onSubmit }: { outbound: HysteriaOutbound; onCancel: () => void; onSubmit: (edit: FinalMaskEdit) => void }) {
  const protocol = outbound.protocol === 'vless' ? 'VLESS' : 'Hysteria2';
  const originals = readOutboundFinalMaskObjects(outbound);
  const [edit, setEdit] = useState(() => finalMaskValueEdit(originals.endpoint.final_mask));
  return <div role="dialog" aria-label={`Edit outbound ${protocol} FinalMask fields`} className="inbound-xhttp-form">
    <dl className="kv">{['id', 'tag', 'protocol', 'send_through', 'dependency_outbound_id'].map((name) => <div key={name}><dt>{name} (read-only)</dt><dd>{originalValue(outbound, name)}</dd></div>)}
      {outbound.protocol === 'hysteria2' ? <><dt>version (read-only)</dt><dd><code>{originalValue(originals.endpoint, 'version')}</code></dd></> : null}
      <dt>transport (read-only)</dt><dd><code>{outboundHysteriaTLSReadOnly(originals.endpoint, ['transport', 'Kind'])}</code></dd>
      {outbound.protocol === 'hysteria2' ? <><dt>transport.Hysteria.Version (read-only)</dt><dd><code>{outboundHysteriaTLSReadOnly(originals.endpoint, ['transport', 'Hysteria', 'Version'])}</code></dd></> : null}
      <dt>security (read-only)</dt><dd><code>{outboundHysteriaTLSReadOnly(originals.endpoint, ['security', 'Kind'])}</code></dd></dl>
    <p className="muted">Keep writes nothing. Use retains the original object/list or creates an empty one for absent/null. Unset removes only the selected key. Actions and collapsed groups retain your input.</p>
    <FinalMaskPresence name="final_mask" original={originals.endpoint} action={edit.action} onChange={(action) => setEdit((current) => ({ ...current, action }))} />
    {edit.action === 'use' ? <>
      {(['tcp', 'udp'] as const).map((name) => <InboundFinalMaskLists key={name} name={name} original={originals.mask} edit={edit[name]} onChange={(value) => setEdit((current) => ({ ...current, [name]: value }))} />)}
      <InboundFinalMaskQUICFields originals={originals} edit={edit.quic} onChange={(quic) => setEdit((current) => ({ ...current, quic }))} />
    </> : null}
    <div className="draft-actions">
      <button type="button" disabled={finalMaskInvalid(edit)} onClick={() => onSubmit(edit)}>{`Submit ${protocol} FinalMask to local Draft`}</button>
      <button type="button" onClick={onCancel}>{`Cancel ${protocol} FinalMask edit`}</button>
    </div>
  </div>;
}
