import { useState, type ReactNode } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { fieldEdits, originalValue, type FieldEdit, type FieldEdits } from './xhttpFields';
import { customSockoptFields, fastOpenError, happyEyeballsFields, readSockoptObject,
  sockoptValueEdit, sockoptValueInvalid, readSockoptValue, type SockoptEdit, sockoptGroups, sockoptScalars, submitSockoptFields, xffField, type FastOpenEdit, type ObjectAction, type SockoptInbound } from './sockoptFields';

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
export function SockoptFields({ source, label, children, onCancel, onSubmit }: {
  source: SockoptInbound; label: string; children: ReactNode; onCancel: () => void; onSubmit: (...edits: Parameters<typeof submitSockoptFields> extends [string, number, ...infer Edits] ? Edits : never) => void;
}) {
  readSockoptObject(source);
  const [edit, setEdit] = useState(() => sockoptValueEdit(source.sockopt));
  return <div role="dialog" aria-label={label} className="inbound-xhttp-form">
    {children}
    <SockoptValueFields container={source} edit={edit} onChange={setEdit} />
    <div className="draft-actions">
      <button type="button" disabled={sockoptValueInvalid(edit)} onClick={() => onSubmit(edit.action, edit.edits, edit.fastOpen, edit.heAction, edit.heEdits, edit.customAction, edit.entries)}>Submit Sockopt to local Draft</button>
      <button type="button" onClick={onCancel}>Cancel Sockopt edit</button>
    </div>
  </div>;
}

export function SockoptValueFields({ container, edit, onChange }: {
  container: Record<string, unknown>; edit: SockoptEdit; onChange: (edit: SockoptEdit) => void;
}) {
  const sockopt = readSockoptValue(container.sockopt), he = (sockopt.happyEyeballs ?? {}) as Record<string, unknown>;
  const { action, edits, fastOpen, heAction, heEdits, customAction, entries, nextKey } = edit;
  const setAction = (action: ObjectAction) => onChange({ ...edit, action });
  const setEdits = (fn: (value: FieldEdits) => FieldEdits) => onChange({ ...edit, edits: fn(edits) });
  const setFastOpen = (fastOpen: FastOpenEdit) => onChange({ ...edit, fastOpen });
  const setHeAction = (heAction: ObjectAction) => onChange({ ...edit, heAction });
  const setHeEdits = (fn: (value: FieldEdits) => FieldEdits) => onChange({ ...edit, heEdits: fn(heEdits) });
  const setCustomAction = (customAction: ObjectAction) => onChange({ ...edit, customAction });
  const setEntries = (fn: (value: SockoptEdit['entries']) => SockoptEdit['entries']) => onChange({ ...edit, entries: fn(entries) });
  const fields = (definitions: typeof sockoptScalars, original: Record<string, unknown>, values: FieldEdits, change: (name: string, edit: FieldEdit) => void) =>
    <div className="xhttp-fields">{definitions.map((definition) => <XHTTPField key={definition.name} definition={definition} original={original} edit={values[definition.name]} onChange={(edit) => change(definition.name, edit)} />)}</div>;
  const change = (name: string, edit: FieldEdit) => setEdits((current) => ({ ...current, [name]: edit }));
  return <div className="inbound-xhttp-form">
    <p className="muted">Keep writes nothing; Use retains the original object or creates an empty object for absent/null. Unset removes only sockopt. Fields use Keep / Set / Unset. Collapsing groups and changing actions keeps your input.</p>
    <ObjectControl name="sockopt" action={action} onChange={setAction} original={container} />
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
          <button type="button" onClick={() => { onChange({ ...edit, entries: [...entries, { key: nextKey, original: {}, edits: fieldEdits({}, customSockoptFields) }], nextKey: nextKey + 1 }); }}>Add custom socket option</button>
        </> : null}
      </details>
      <details className="xhttp-group"><summary>Trusted X-Forwarded-For headers</summary><XHTTPField definition={xffField} original={sockopt} edit={edits.trustedXForwardedFor} onChange={(edit) => change('trustedXForwardedFor', edit)} /></details>
    </> : null}
  </div>;
}
