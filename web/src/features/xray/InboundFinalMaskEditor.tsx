import { useEffect, useMemo, useState } from 'react';
import { originalValue } from './xhttpFields';
import { finalMaskEdit, finalMaskInvalid, readFinalMaskInbounds, readFinalMaskObjects, submitFinalMaskFields, type Row, type FinalMaskEdit } from './finalMaskFields';
import { FinalMaskPresence, InboundFinalMaskLists } from './InboundFinalMaskLists';
import { InboundFinalMaskQUICFields } from './InboundFinalMaskQUICFields';

export function InboundFinalMaskEditor({ inboundsText, disabled, onSubmit }: {
  inboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readFinalMaskInbounds(inboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [inboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [inboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) => ['vless', 'hysteria2'].includes(row.protocol));
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readFinalMaskObjects(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === inboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="Inbound FinalMask editor">
    <h3>Inbound FinalMask fields</h3>
    <p className="muted">Select an existing VLESS/Hysteria2 inbound in this local Draft. Submit locally, then Save Draft centrally. Compile previews saved values.</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">Cannot edit FinalMask fields: {inputs.error || shapeError} Original JSON is kept.</p> : null}
    {!inputs.error && available.length === 0 ? <p>No existing VLESS/Hysteria2 inbounds in the local Draft.</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>Existing local FinalMask inbound<select aria-label="Existing local FinalMask inbound" value={selected} disabled={disabled || !!inputs.error}
        onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
        <option value="">Select an existing VLESS/Hysteria2 inbound</option>
        {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
      </select></label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''} onClick={() => setOpened({ index: Number(selected), text: inboundsText })}>Edit inbound FinalMask fields</button>
    </> : null}
    {current ? <FinalMaskForm inbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(edit) => { onSubmit(submitFinalMaskFields(inboundsText, opened.index, edit)); setOpened(null); }} /> : null}
  </section>;
}
function FinalMaskForm({ inbound, onCancel, onSubmit }: { inbound: Row; onCancel: () => void; onSubmit: (edit: FinalMaskEdit) => void }) {
  const originals = readFinalMaskObjects(inbound);
  const [edit, setEdit] = useState(() => finalMaskEdit(inbound));
  return <div role="dialog" aria-label="Edit inbound FinalMask fields" className="inbound-xhttp-form">
    <dl className="kv">{['id', 'tag', 'protocol'].map((name) => <div key={name}><dt>{name} (read-only)</dt><dd>{String(inbound[name])}</dd></div>)}
      <dt>transport (read-only)</dt><dd><code>{inbound.transport ? originalValue(inbound.transport as Row, 'Kind') : 'absent'}</code></dd>
      <dt>security (read-only)</dt><dd><code>{inbound.security ? originalValue(inbound.security as Row, 'Kind') : 'absent'}</code></dd></dl>
    <p className="muted">Keep writes nothing. Use retains the original object/list or creates an empty one for absent/null. Unset removes only the selected key. Actions and collapsed groups retain your input.</p>
    <FinalMaskPresence name="final_mask" original={inbound} action={edit.action} onChange={(action) => setEdit((current) => ({ ...current, action }))} />
    {edit.action === 'use' ? <>
      {(['tcp', 'udp'] as const).map((name) => <InboundFinalMaskLists key={name} name={name} original={originals.mask} edit={edit[name]} onChange={(value) => setEdit((current) => ({ ...current, [name]: value }))} />)}
      <InboundFinalMaskQUICFields originals={originals} edit={edit.quic} onChange={(quic) => setEdit((current) => ({ ...current, quic }))} />
    </> : null}
    <div className="draft-actions">
      <button type="button" disabled={finalMaskInvalid(edit)} onClick={() => onSubmit(edit)}>Submit FinalMask to local Draft</button>
      <button type="button" onClick={onCancel}>Cancel FinalMask edit</button>
    </div>
  </div>;
}
