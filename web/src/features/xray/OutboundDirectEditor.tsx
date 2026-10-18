import { OutboundFreedomFinalRulesFields } from './OutboundFreedomFinalRulesFields';
import { Fragment, useEffect, useMemo, useState } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { originalValue, type FieldDefinition, type FieldEdit, type FieldEdits } from './xhttpFields';
import type { PresenceAction, Row } from './finalMaskFields';
import { directEdit, directInvalid, fragmentRanges, freedomFields, newDirectNoise, noiseFields, packetsFields, rangeFields,
  readDirectObjects, readDirectOutbounds, responseTypeError, submitDirectFields, type DirectEdit, type DirectOutbound, type DirectRangeEdit } from './outboundDirectFields';

export function OutboundDirectEditor({ outboundsText, disabled, onSubmit }: {
  outboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readDirectOutbounds(outboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [outboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [outboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) => ['freedom', 'blackhole'].includes(row.protocol));
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readDirectObjects(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === outboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="Outbound Freedom and Blackhole editor">
    <h3>Outbound Freedom / Blackhole fields</h3>
    <p className="muted">Select an existing Freedom or Blackhole outbound in this local Draft. Submit locally, then Save Draft centrally. Compile previews saved values.</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">Cannot edit direct fields: {inputs.error || shapeError} Original JSON is kept.</p> : null}
    {!inputs.error && available.length === 0 ? <p>No existing Freedom or Blackhole outbounds in the local Draft.</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>Existing local Freedom or Blackhole outbound
        <select aria-label="Existing local Freedom or Blackhole outbound" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">Select an existing Freedom or Blackhole outbound</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>Edit outbound direct fields</button>
    </> : null}
    {current ? <DirectForm outbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(edit) => { onSubmit(submitDirectFields(outboundsText, opened.index, edit)); setOpened(null); }} /> : null}
  </section>;
}

function DirectPresence({ name, original, member, action, onChange }: {
  name: string; original: Row; member: string; action: PresenceAction; onChange: (action: PresenceAction) => void;
}) {
  return <div className="xhttp-field"><label>{member}
    <select aria-label={`${name} action`} value={action} onChange={(event) => onChange(event.target.value as PresenceAction)}>
      <option value="keep">Keep original</option><option value="use">Use object / list</option><option value="unset">Unset</option>
    </select>
  </label><span className="muted xhttp-original">Original: <code>{originalValue(original, member)}</code></span></div>;
}
function DirectFields({ definitions, original, edits, onChange }: {
  definitions: FieldDefinition[]; original: Row; edits: FieldEdits; onChange: (name: string, edit: FieldEdit) => void;
}) {
  return <div className="xhttp-fields">{definitions.map((definition) => <XHTTPField key={definition.name}
    definition={definition} original={original} edit={edits[definition.name]} onChange={(edit) => onChange(definition.name, edit)} />)}</div>;
}
function DirectRange({ name, original, member, edit, onChange }: {
  name: string; original: Row; member: string; edit: DirectRangeEdit; onChange: (edit: DirectRangeEdit) => void;
}) {
  return <fieldset aria-label={name} className="outbound-direct-range"><legend>{member}</legend>
    <DirectPresence name={name} original={original} member={member} action={edit.action} onChange={(action) => onChange({ ...edit, action })} />
    {edit.action === 'use' ? <DirectFields definitions={rangeFields} original={(original[member] ?? {}) as Row} edits={edit.fields}
      onChange={(field, value) => onChange({ ...edit, fields: { ...edit.fields, [field]: value } })} /> : null}
  </fieldset>;
}
function DirectForm({ outbound, onCancel, onSubmit }: { outbound: DirectOutbound; onCancel: () => void; onSubmit: (edit: DirectEdit) => void }) {
  const { value, fragment = {}, response = {} } = readDirectObjects(outbound);
  const [edit, setEdit] = useState(() => directEdit(outbound));
  return <div role="dialog" aria-label="Edit outbound direct fields" className="inbound-xhttp-form">
    <dl className="kv">{['id', 'tag', 'protocol', 'send_through', 'dependency_outbound_id'].map((name) =>
      <Fragment key={name}><dt>{name} (read-only)</dt><dd className="mono">{originalValue(outbound, name)}</dd></Fragment>)}</dl>
    <p className="muted">Keep writes nothing. Use keeps the original object/list or creates an empty one for absent/null. Set writes your value; Unset removes only that key. Switching actions and collapsing groups keeps your input.</p>
    {outbound.protocol === 'freedom' ? <>
      <h4>Freedom common fields</h4>
      <DirectFields definitions={freedomFields} original={value} edits={edit.fields}
        onChange={(name, field) => setEdit((current) => ({ ...current, fields: { ...current.fields, [name]: field } }))} />
      <details className="xhttp-group"><summary>Freedom fragment</summary>
        <DirectPresence name="fragment" original={value} member="fragment" action={edit.fragment.action}
          onChange={(action) => setEdit((current) => ({ ...current, fragment: { ...current.fragment, action } }))} />
        {edit.fragment.action === 'use' ? <>
          <DirectFields definitions={packetsFields} original={fragment} edits={edit.fragment.fields}
            onChange={(name, field) => setEdit((current) => ({ ...current, fragment: { ...current.fragment, fields: { ...current.fragment.fields, [name]: field } } }))} />
          {fragmentRanges.map((name) => <DirectRange key={name} name={`fragment.${name}`} original={fragment} member={name} edit={edit.fragment.ranges[name]}
            onChange={(range) => setEdit((current) => ({ ...current, fragment: { ...current.fragment, ranges: { ...current.fragment.ranges, [name]: range } } }))} />)}
        </> : null}
      </details>
      <details className="xhttp-group"><summary>Freedom noises</summary>
        <DirectPresence name="noises" original={value} member="noises" action={edit.noises.action}
          onChange={(action) => setEdit((current) => ({ ...current, noises: { ...current.noises, action } }))} />
        {edit.noises.action === 'use' ? <>
          {edit.noises.rows.map((row, index) => <fieldset key={row.key} aria-label={`Noise ${index + 1}`} className="outbound-direct-noise"><legend>Noise {index + 1}</legend>
            <button type="button" aria-label={`Remove noise ${index + 1}`} onClick={() => setEdit((current) => ({ ...current, noises: {
              ...current.noises, rows: current.noises.rows.filter((entry) => entry.key !== row.key),
            } }))}>Remove noise</button>
            <DirectFields definitions={noiseFields} original={row.original} edits={row.fields}
              onChange={(name, field) => setEdit((current) => ({ ...current, noises: { ...current.noises, rows: current.noises.rows.map((entry) =>
                entry.key === row.key ? { ...entry, fields: { ...entry.fields, [name]: field } } : entry) } }))} />
            <DirectRange name={`noise ${index + 1}.delay`} original={row.original} member="delay" edit={row.delay}
              onChange={(delay) => setEdit((current) => ({ ...current, noises: { ...current.noises, rows: current.noises.rows.map((entry) =>
                entry.key === row.key ? { ...entry, delay } : entry) } }))} />
          </fieldset>)}
          <button type="button" onClick={() => setEdit((current) => ({ ...current, noises: { ...current.noises,
            rows: [...current.noises.rows, newDirectNoise(current.noises.nextKey)], nextKey: current.noises.nextKey + 1,
          } }))}>Add noise</button>
        </> : null}
      </details>
      <OutboundFreedomFinalRulesFields original={value} edit={edit.finalRules}
        onChange={(finalRules) => setEdit((current) => ({ ...current, finalRules }))} />
    </> : <>
      <h4>Blackhole response</h4>
      <DirectPresence name="response" original={value} member="response" action={edit.response.action}
        onChange={(action) => setEdit((current) => ({ ...current, response: { ...current.response, action } }))} />
      {edit.response.action === 'use' ? <div className="xhttp-field">
        <label>type<select aria-label="response.type action" value={edit.response.type.action}
          onChange={(event) => setEdit((current) => ({ ...current, response: { ...current.response, type: { ...current.response.type, action: event.target.value as FieldEdit['action'] } } }))}>
          <option value="keep">Keep original</option><option value="set">Set value</option><option value="unset">Unset</option>
        </select></label>
        <span className="muted xhttp-original">Original: <code>{originalValue(response, 'type')}</code></span>
        {edit.response.type.action === 'set' ? <label>Value<select aria-label="response.type value" value={edit.response.type.text}
          onChange={(event) => setEdit((current) => ({ ...current, response: { ...current.response, type: { ...current.response.type, text: event.target.value } } }))}>
          <option value="" disabled>Select none or http</option><option value="none">none</option><option value="http">http</option>
          {!['', 'none', 'http'].includes(edit.response.type.text) ? <option value={edit.response.type.text} disabled>{edit.response.type.text} (original unsupported value)</option> : null}
        </select></label> : null}
        {responseTypeError(edit.response.type) ? <p role="alert" className="draft-edit-error">{responseTypeError(edit.response.type)}</p> : null}
      </div> : null}
      <p className="muted">Choose none or http explicitly. Empty or unknown response types fail the original Compile; no default is supplied.</p>
    </>}
    <div className="draft-actions">
      <button type="button" disabled={directInvalid(outbound.protocol, edit)} onClick={() => onSubmit(edit)}>Submit direct to local Draft</button>
      <button type="button" onClick={onCancel}>Cancel direct edit</button>
    </div>
  </div>;
}
