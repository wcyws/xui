import { XHTTPField } from './InboundXMUXFields';
import { originalValue } from './xhttpFields';
import { maskTypes, maskTypeField, newMaskEdit, settingsError, type ListEdit, type MaskEdit, type PresenceAction, type Row } from './finalMaskFields';

export function FinalMaskPresence({ name, original, action, onChange, list = false }: {
  name: string; original: Row; action: PresenceAction; onChange: (action: PresenceAction) => void; list?: boolean;
}) {
  return <>
    <label>{name}<select aria-label={`${name} action`} value={action} onChange={(event) => onChange(event.target.value as PresenceAction)}>
      <option value="keep">Keep original</option><option value="use">Use / edit {list ? 'list' : 'object'}</option><option value="unset">Unset</option>
    </select></label>
    <p className="muted">Original {name}: <code>{originalValue(original, name)}</code></p>
  </>;
}
export function InboundFinalMaskLists({ name, original, edit, onChange }: {
  name: 'tcp' | 'udp'; original: Row; edit: ListEdit<MaskEdit>; onChange: (edit: ListEdit<MaskEdit>) => void;
}) {
  const changeRow = (key: number, patch: Partial<MaskEdit>) => onChange({ ...edit, rows: edit.rows.map((row) => row.key === key ? { ...row, ...patch } : row) });
  return <section aria-label={`${name.toUpperCase()} masks`} className="xhttp-group">
    <h4>{name.toUpperCase()} masks</h4>
    <FinalMaskPresence name={name} original={original} action={edit.action} list onChange={(action) => onChange({ ...edit, action })} />
    <p className="muted">Known types: {maskTypes[name].join(', ')}. Type is an editable string; backend checks support. Use keeps order and duplicates; no rows sets []. Add appends an empty object.</p>
    {edit.action === 'use' ? <>
      {edit.rows.map((row, index) => <fieldset className="xhttp-group" key={row.key} aria-label={`${name.toUpperCase()} mask ${index + 1}`}>
        <legend>{name.toUpperCase()} mask {index + 1}</legend>
        <XHTTPField definition={maskTypeField} original={row.original} edit={row.type} onChange={(type) => changeRow(row.key, { type })} />
        <div className="xhttp-field">
          <label>settings<select aria-label="settings action" value={row.settings.action}
            onChange={(event) => changeRow(row.key, { settings: { ...row.settings, action: event.target.value as MaskEdit['settings']['action'] } })}>
            <option value="keep">Keep original</option><option value="set">Set JSON value</option><option value="unset">Unset</option>
          </select></label>
          <span className="muted xhttp-original">Original: <code>{originalValue(row.original, 'settings')}</code></span>
          {row.settings.action === 'set' ? <label>Raw JSON settings<textarea aria-label="settings value" value={row.settings.text} rows={5} spellCheck={false}
            onChange={(event) => changeRow(row.key, { settings: { ...row.settings, text: event.target.value } })} /></label> : null}
          <p className="muted">Any JSON value. Settings remain opaque; changing type keeps your settings input.</p>
          {settingsError(row.settings) ? <p role="alert" className="draft-edit-error">settings: {settingsError(row.settings)}</p> : null}
        </div>
        <button type="button" aria-label={`Remove ${name.toUpperCase()} mask ${index + 1}`} onClick={() => onChange({ ...edit, rows: edit.rows.filter((entry) => entry.key !== row.key) })}>Remove mask</button>
      </fieldset>)}
      <button type="button" onClick={() => onChange({ ...edit, rows: [...edit.rows, newMaskEdit(edit.nextKey)], nextKey: edit.nextKey + 1 })}>Add {name.toUpperCase()} mask</button>
    </> : null}
  </section>;
}
