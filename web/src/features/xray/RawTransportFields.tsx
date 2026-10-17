import { useState } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { originalValue, type FieldDefinition, type FieldEdits } from './xhttpFields';
import type { PresenceAction } from './finalMaskFields';
import { rawEdit, rawFields, rawHeaderFields, rawInvalid, rawRequestFields, rawResponseFields, readRawValue, type RawEdit, type RawHeadersEdit } from './rawTransportFields';

function ObjectAction({ name, action, onChange }: { name: string; action: PresenceAction; onChange: (action: PresenceAction) => void }) {
  return <label>{name}<select aria-label={`${name} action`} value={action} onChange={(e) => onChange(e.target.value as PresenceAction)}>
    <option value="keep">Keep original</option><option value="use">Use object</option><option value="unset">Unset</option>
  </select></label>;
}
function Headers({ original, edit, onChange }: { original: Record<string, unknown>; edit: RawHeadersEdit; onChange: (edit: RawHeadersEdit) => void }) {
  const duplicate = new Set(edit.rows.map((r) => r.name)).size !== edit.rows.length;
  return <div className="xhttp-field">
    <label>Headers<select aria-label="Headers action" value={edit.action} onChange={(e) => onChange({ ...edit, action: e.target.value as RawHeadersEdit['action'] })}>
      <option value="keep">Keep original</option><option value="set">Set value</option><option value="unset">Unset</option>
    </select></label>
    <span className="muted">Original: <code>{originalValue(original, 'Headers')}</code></span>
    {edit.action === 'set' ? <>
      {edit.rows.map((row, i) => <div className="xhttp-headers" key={i}>
        <input aria-label={`Headers key ${i + 1}`} value={row.name} onChange={(e) => onChange({ ...edit, rows: edit.rows.map((r, n) => n === i ? { ...r, name: e.target.value } : r) })} />
        {row.values.map((value, j) => <div className="xhttp-header-row" key={j}>
          <input aria-label={`Headers ${i + 1} value ${j + 1}`} value={value} spellCheck={false}
            onChange={(e) => onChange({ ...edit, rows: edit.rows.map((r, n) => n === i ? { ...r, values: r.values.map((v, m) => m === j ? e.target.value : v) } : r) })} />
          <button type="button" aria-label={`Remove Headers ${i + 1} value ${j + 1}`}
            onClick={() => onChange({ ...edit, rows: edit.rows.map((r, n) => n === i ? { ...r, values: r.values.filter((_, m) => m !== j) } : r) })}>Remove value</button>
        </div>)}
        <button type="button" aria-label={`Add Headers ${i + 1} value`}
          onClick={() => onChange({ ...edit, rows: edit.rows.map((r, n) => n === i ? { ...r, values: [...r.values, ''] } : r) })}>Add value</button>
        <button type="button" aria-label={`Remove Headers key ${i + 1}`} onClick={() => onChange({ ...edit, rows: edit.rows.filter((_, n) => n !== i) })}>Remove header</button>
      </div>)}
      <button type="button" onClick={() => onChange({ ...edit, rows: [...edit.rows, { name: '', values: [] }] })}>Add Headers key</button>
      <p className="muted">One unique name per key, with an ordered list of string candidates. No keys sets {`{}`}; no values sets []; empty names, values and repeated values are kept.</p>
      {duplicate ? <p role="alert">Headers: use a single key row for each name and add its values to that row.</p> : null}
    </> : null}
  </div>;
}
export function RawTransportFields({ raw, side, onSubmit, onCancel }: {
  raw: Record<string, unknown>; side: 'inbound' | 'outbound'; onSubmit: (edit: RawEdit) => void; onCancel: () => void;
}) {
  const originals = readRawValue(raw), [edit, setEdit] = useState(() => rawEdit(raw));
  const fields = (defs: FieldDefinition[], original: Record<string, unknown>, edits: FieldEdits, change: (fields: FieldEdits) => void) =>
    defs.map((definition) => <XHTTPField key={definition.name} definition={definition} original={original} edit={edits[definition.name]}
      onChange={(value) => change({ ...edits, [definition.name]: value })} />);
  return <>
    <p className="muted">Keep writes nothing. Use reuses the object or creates an empty object; Set and Unset change only explicit fields. Actions and collapsed groups keep edits. Backend checks header type; no Core defaults are filled.</p>
    <p className="muted">acceptProxyProtocol controls a RAW server listener. Saving/outputting it on an outbound does not send PROXY protocol. HTTP clients generate request headers; servers match request paths and generate response headers. Clients read response headers, not response settings. Core picks one candidate per header and one client path; list order does not mean every value is sent. Saving and compiling do not apply the Draft or prove HTTP/PROXY network effects.</p>
    {fields(rawFields, raw, edit.fields, (fields) => setEdit({ ...edit, fields }))}
    <ObjectAction name="Header" action={edit.headerAction} onChange={(headerAction) => setEdit({ ...edit, headerAction })} />
    <span className="muted">Original Header: <code>{originalValue(raw, 'Header')}</code></span>
    {edit.headerAction === 'use' ? <details open className="xhttp-group"><summary>RAW header</summary>
      {fields(rawHeaderFields, originals.header, edit.header, (header) => setEdit({ ...edit, header }))}
      <ObjectAction name="Request" action={edit.requestAction} onChange={(requestAction) => setEdit({ ...edit, requestAction })} />
      <span className="muted">Original Request: <code>{originalValue(originals.header, 'Request')}</code></span>
      {edit.requestAction === 'use' ? <fieldset aria-label="RAW Request"><legend>Request</legend>
        {fields(rawRequestFields, originals.request, edit.request, (request) => setEdit({ ...edit, request }))}
        <Headers original={originals.request} edit={edit.requestHeaders} onChange={(requestHeaders) => setEdit({ ...edit, requestHeaders })} />
      </fieldset> : null}
      <ObjectAction name="Response" action={edit.responseAction} onChange={(responseAction) => setEdit({ ...edit, responseAction })} />
      <span className="muted">Original Response: <code>{originalValue(originals.header, 'Response')}</code></span>
      {edit.responseAction === 'use' ? <fieldset aria-label="RAW Response"><legend>Response (server send settings)</legend>
        {fields(rawResponseFields, originals.response, edit.response, (response) => setEdit({ ...edit, response }))}
        <Headers original={originals.response} edit={edit.responseHeaders} onChange={(responseHeaders) => setEdit({ ...edit, responseHeaders })} />
      </fieldset> : null}
    </details> : null}
    <div className="draft-actions">
      <button type="button" disabled={rawInvalid(edit)} onClick={() => onSubmit(edit)}>Submit {side === 'inbound' ? 'inbound RAW' : 'VLESS RAW'} to local Draft</button>
      <button type="button" onClick={onCancel}>Cancel {side === 'inbound' ? 'inbound RAW' : 'VLESS RAW'} edit</button>
    </div>
  </>;
}
