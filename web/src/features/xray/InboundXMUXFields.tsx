import { fieldError, originalValue, xmuxFields, type FieldDefinition, type FieldEdit, type FieldEdits } from './xhttpFields';

export function XHTTPField({ definition, original, edit, onChange, allowUnset = true }: {
  definition: FieldDefinition;
  original: Record<string, unknown>;
  edit: FieldEdit;
  onChange: (edit: FieldEdit) => void;
  allowUnset?: boolean;
}) {
  const { name, kind, hint } = definition;
  const error = fieldError(definition, edit);
  return <div className="xhttp-field">
    <label>{name}
      <select aria-label={`${name} action`} value={edit.action}
        onChange={(event) => onChange({ ...edit, action: event.target.value as FieldEdit['action'] })}>
        <option value="keep">Keep original</option><option value="set">Set value</option>{allowUnset ? <option value="unset">Unset</option> : null}
      </select>
    </label>
    <span className="muted xhttp-original">Original: <code>{definition.sensitive && Object.hasOwn(original, name) && original[name] !== null && original[name] !== '' ? 'stored value (hidden)' : originalValue(original, name)}</code></span>
    {edit.action === 'set' ? <>
      {kind === 'range' ? <label>Value type
        <select aria-label={`${name} type`} value={edit.rangeType}
          onChange={(event) => onChange({ ...edit, rangeType: event.target.value as FieldEdit['rangeType'] })}>
          <option value="integer">JSON integer (int32)</option><option value="text">Range text (string)</option>
        </select>
      </label> : null}
      {kind === 'mode' || kind === 'boolean' ? <label>Value
        <select aria-label={`${name} value`} value={edit.text}
          onChange={(event) => onChange({ ...edit, text: event.target.value })}>
          {kind === 'mode' ? <>
            <option value="">Empty string</option>
            {['auto', 'packet-up', 'stream-up', 'stream-one'].map((mode) => <option key={mode}>{mode}</option>)}
            {!['', 'auto', 'packet-up', 'stream-up', 'stream-one'].includes(edit.text) ? <option value={edit.text} disabled>{edit.text} (original unsupported value)</option> : null}
          </> : <><option value="" disabled>Select true or false</option><option value="true">true</option><option value="false">false</option></>}
        </select>
      </label> : kind === 'strings' ? <div className="xhttp-headers">
        {(edit.strings ?? []).map((value, index) => <div className="xhttp-header-row" key={index}>
          <input aria-label={`${name} row ${index + 1}`} value={value} spellCheck={false}
            onChange={(event) => onChange({ ...edit, strings: edit.strings!.map((row, i) => i === index ? event.target.value : row) })} />
          <button type="button" aria-label={`Remove ${name} row ${index + 1}`}
            onClick={() => onChange({ ...edit, strings: edit.strings!.filter((_, i) => i !== index) })}>Remove</button>
        </div>)}
        <button type="button" onClick={() => onChange({ ...edit, strings: [...(edit.strings ?? []), ''] })}>Add {name} row</button>
        <p className="muted">One string per row. Empty values, duplicates and order are kept; no rows sets [].</p>
      </div> : kind === 'headers' ? <div className="xhttp-headers">
        {edit.headers.map(([key, value], index) => <div className="xhttp-header-row" key={index}>
          <input aria-label={`Headers key ${index + 1}`} value={key} placeholder="Header key"
            onChange={(event) => onChange({ ...edit, headers: edit.headers.map((row, i) => i === index ? [event.target.value, row[1]] : row) })} />
          <input aria-label={`Headers value ${index + 1}`} value={value} placeholder="Header value"
            onChange={(event) => onChange({ ...edit, headers: edit.headers.map((row, i) => i === index ? [row[0], event.target.value] : row) })} />
          <button type="button" aria-label={`Remove header ${index + 1}`}
            onClick={() => onChange({ ...edit, headers: edit.headers.filter((_, i) => i !== index) })}>Remove</button>
        </div>)}
        <button type="button" onClick={() => onChange({ ...edit, headers: [...edit.headers, ['', '']] })}>Add header</button>
        <p className="muted">No rows sets an explicit empty object. For repeated keys, the last row is used.</p>
      </div> : definition.multiline ? <label>Value
        <textarea aria-label={`${name} value`} value={edit.text} spellCheck={false} rows={4}
          onChange={(event) => onChange({ ...edit, text: event.target.value })} />
      </label> : <label>Value
        <input aria-label={`${name} value`} value={edit.text} spellCheck={false} type={definition.sensitive ? 'password' : 'text'}
          inputMode={kind === 'int16' || kind === 'int32' || kind === 'int64' || kind === 'uint32' || kind === 'uint64' || kind === 'port' || (kind === 'range' && edit.rangeType === 'integer') ? 'numeric' : 'text'}
          onChange={(event) => onChange({ ...edit, text: event.target.value })} />
      </label>}
    </> : null}
    {hint ? <p className="muted">{hint}</p> : null}
    {error ? <p role="alert" className="draft-edit-error">{name}: {error}</p> : null}
  </div>;
}

export function InboundXMUXFields({ original, edits, onChange, side = 'inbound' }: {
  original: Record<string, unknown>;
  edits: FieldEdits;
  onChange: (name: string, edit: FieldEdit) => void;
  side?: 'inbound' | 'outbound';
}) {
  return <details className="xhttp-group">
    <summary>XMUX · client connection pool</summary>
    <p className="muted">{side === 'inbound' ? 'Saved and output on this inbound; connection pool behavior belongs to the client.' : 'Client connection pool for this outbound.'} The five range fields remain strings. Editing one limit keeps the other; backend reports conflicts.</p>
    <div className="xhttp-fields">{xmuxFields.map((definition) => <XHTTPField key={definition.name}
      definition={definition} original={original} edit={edits[definition.name]}
      onChange={(edit) => onChange(definition.name, edit)} />)}</div>
  </details>;
}
