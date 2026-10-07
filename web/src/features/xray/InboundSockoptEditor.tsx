import { useEffect, useMemo, useState } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { fieldEdits, fieldError, originalValue, type FieldEdit, type FieldEdits } from './xhttpFields';
import { customSockoptEdits, customSockoptFields, fastOpenEdit, fastOpenError, happyEyeballsFields, readSockoptInbounds, readSockoptObject,
  sockoptGroups, sockoptScalars, submitSockoptFields, xffField, type FastOpenEdit, type ObjectAction, type SockoptInbound } from './sockoptFields';

export function InboundSockoptEditor({ inboundsText, disabled, onSubmit }: {
  inboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readSockoptInbounds(inboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [inboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [inboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) => ['vless', 'hysteria2'].includes(row.protocol));
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readSockoptObject(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === inboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="Inbound Sockopt editor">
    <h3>Inbound Sockopt fields</h3>
    <p className="muted">Select an existing VLESS/Hysteria2 inbound in this local Draft. Submit locally, then Save Draft centrally and use explicit Push to apply.</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">Cannot edit Sockopt fields: {inputs.error || shapeError} Original JSON is kept.</p> : null}
    {!inputs.error && available.length === 0 ? <p>No existing VLESS/Hysteria2 inbounds in the local Draft.</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>Existing local Sockopt inbound
        <select aria-label="Existing local Sockopt inbound" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">Select an existing VLESS/Hysteria2 inbound</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: inboundsText })}>Edit inbound Sockopt fields</button>
    </> : null}
    {current ? <SockoptForm inbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(...edits) => { onSubmit(submitSockoptFields(inboundsText, opened.index, ...edits)); setOpened(null); }} /> : null}
  </section>;
}
function ObjectControl({ name, action, onChange, original }: {
  name: string; action: ObjectAction; onChange: (action: ObjectAction) => void; original: Record<string, unknown>;
}) {
  return <>
    <label>{name}<select aria-label={`${name} action`} value={action} onChange={(event) => onChange(event.target.value as ObjectAction)}>
      <option value="keep">Keep original</option><option value="use">Use / edit {name === 'customSockopt' ? 'list' : 'object'}</option><option value="unset">Unset</option>
    </select></label>
    <p className="muted">Original {name}: <code>{originalValue(original, name)}</code></p>
  </>;
}
function FastOpenField({ original, edit, onChange }: { original: Record<string, unknown>; edit: FastOpenEdit; onChange: (edit: FastOpenEdit) => void }) {
  const error = fastOpenError(edit);
  return <div className="xhttp-field">
    <label>tcpFastOpen<select aria-label="tcpFastOpen action" value={edit.action} onChange={(event) => onChange({ ...edit, action: event.target.value as FastOpenEdit['action'] })}>
      <option value="keep">Keep original</option><option value="set">Set value</option><option value="unset">Unset</option>
    </select></label>
    <span className="muted xhttp-original">Original: <code>{originalValue(original, 'tcpFastOpen')}</code></span>
    {edit.action === 'set' ? <>
      <label>Value type<select aria-label="tcpFastOpen type" value={edit.type} onChange={(event) => onChange({ ...edit, type: event.target.value as FastOpenEdit['type'] })}>
        <option value="boolean">Boolean</option><option value="number">JSON number</option>
      </select></label>
      <label>Value{edit.type === 'boolean' ? <select aria-label="tcpFastOpen value" value={edit.booleanText} onChange={(event) => onChange({ ...edit, booleanText: event.target.value })}>
        <option value="" disabled>Select true or false</option><option value="true">true</option><option value="false">false</option>
      </select> : <input aria-label="tcpFastOpen value" spellCheck={false} value={edit.numberText} onChange={(event) => onChange({ ...edit, numberText: event.target.value })} />}</label>
    </> : null}
    <p className="muted">Boolean or finite JSON number, including negative, decimal and exponent values. Backend checks the value.</p>
    {error ? <p role="alert" className="draft-edit-error">tcpFastOpen: {error}</p> : null}
  </div>;
}
function SockoptForm({ inbound, onCancel, onSubmit }: {
  inbound: SockoptInbound; onCancel: () => void; onSubmit: (...edits: Parameters<typeof submitSockoptFields> extends [string, number, ...infer Edits] ? Edits : never) => void;
}) {
  const sockopt = readSockoptObject(inbound), he = (sockopt.happyEyeballs ?? {}) as Record<string, unknown>;
  const [action, setAction] = useState<ObjectAction>('keep');
  const [edits, setEdits] = useState(() => fieldEdits(sockopt, [...sockoptScalars, xffField]));
  const [fastOpen, setFastOpen] = useState(() => fastOpenEdit(sockopt));
  const [heAction, setHeAction] = useState<ObjectAction>('keep');
  const [heEdits, setHeEdits] = useState(() => fieldEdits(he, happyEyeballsFields));
  const [customAction, setCustomAction] = useState<ObjectAction>('keep');
  const [entries, setEntries] = useState(() => customSockoptEdits(sockopt));
  const [nextKey, setNextKey] = useState(entries.length);
  const invalid = action === 'use' && (fastOpenError(fastOpen) || [...sockoptScalars, xffField].some((definition) => fieldError(definition, edits[definition.name])) ||
    (heAction === 'use' && happyEyeballsFields.some((definition) => fieldError(definition, heEdits[definition.name]))) ||
    (customAction === 'use' && entries.some((entry) => customSockoptFields.some((definition) => fieldError(definition, entry.edits[definition.name])))));
  const fields = (definitions: typeof sockoptScalars, original: Record<string, unknown>, values: FieldEdits, change: (name: string, edit: FieldEdit) => void) =>
    <div className="xhttp-fields">{definitions.map((definition) => <XHTTPField key={definition.name} definition={definition} original={original} edit={values[definition.name]} onChange={(edit) => change(definition.name, edit)} />)}</div>;
  const change = (name: string, edit: FieldEdit) => setEdits((current) => ({ ...current, [name]: edit }));
  return <div role="dialog" aria-label="Edit inbound Sockopt fields" className="inbound-xhttp-form">
    <dl className="kv"><dt>id (read-only)</dt><dd className="mono">{inbound.id}</dd><dt>tag (read-only)</dt><dd>{inbound.tag}</dd>
      <dt>protocol (read-only)</dt><dd>{inbound.protocol}</dd>
      <dt>transport (read-only)</dt><dd><code>{inbound.transport ? originalValue(inbound.transport, 'Kind') : 'absent'}</code></dd>
      <dt>security (read-only)</dt><dd><code>{inbound.security ? originalValue(inbound.security, 'Kind') : 'absent'}</code></dd></dl>
    <p className="muted">Keep writes nothing; Use retains the original object or creates an empty object for absent/null. Unset removes only sockopt. Fields use Keep / Set / Unset. Collapsing groups and changing actions keeps your input.</p>
    <ObjectControl name="sockopt" action={action} onChange={setAction} original={inbound} />
    {action === 'use' ? <>
      {fields(sockoptGroups[0].fields, sockopt, edits, change)}
      <FastOpenField original={sockopt} edit={fastOpen} onChange={setFastOpen} />
      <details className="xhttp-group"><summary>TCP and interface</summary>{fields(sockoptGroups[1].fields, sockopt, edits, change)}</details>
      <details className="xhttp-group"><summary>Happy Eyeballs</summary>
        <ObjectControl name="happyEyeballs" action={heAction} onChange={setHeAction} original={sockopt} />
        <p className="muted">Use retains the object or creates an empty object. Unsigned decimal integers are exact; the backend defaults interleave=1 and maxConcurrentTry=4 only in compiled output when saved values are missing or zero.</p>
        {heAction === 'use' ? fields(happyEyeballsFields, he, heEdits, (name, edit) => setHeEdits((current) => ({ ...current, [name]: edit }))) : null}
      </details>
      <details className="xhttp-group"><summary>Custom socket options</summary>
        <ObjectControl name="customSockopt" action={customAction} onChange={setCustomAction} original={sockopt} />
        <p className="muted">Use retains the ordered list or creates an empty list for absent/null. Add appends an empty object. All six members are strings, including empty values.</p>
        {customAction === 'use' ? <>
          {entries.map((entry, index) => <fieldset className="xhttp-group" key={entry.key} aria-label={`Custom socket option ${index + 1}`}>
            <legend>Custom socket option {index + 1}</legend>
            {fields(customSockoptFields, entry.original, entry.edits, (name, edit) => setEntries((current) => current.map((row) => row.key === entry.key ? { ...row, edits: { ...row.edits, [name]: edit } } : row)))}
            <button type="button" aria-label={`Remove custom socket option ${index + 1}`} onClick={() => setEntries((current) => current.filter((row) => row.key !== entry.key))}>Remove custom socket option</button>
          </fieldset>)}
          <button type="button" onClick={() => { setEntries((current) => [...current, { key: nextKey, original: {}, edits: fieldEdits({}, customSockoptFields) }]); setNextKey(nextKey + 1); }}>Add custom socket option</button>
        </> : null}
      </details>
      <details className="xhttp-group"><summary>Trusted X-Forwarded-For headers</summary><XHTTPField definition={xffField} original={sockopt} edit={edits.trustedXForwardedFor} onChange={(edit) => change('trustedXForwardedFor', edit)} /></details>
    </> : null}
    <div className="draft-actions">
      <button type="button" disabled={!!invalid} onClick={() => onSubmit(action, edits, fastOpen, heAction, heEdits, customAction, entries)}>Submit Sockopt to local Draft</button>
      <button type="button" onClick={onCancel}>Cancel Sockopt edit</button>
    </div>
  </div>;
}
