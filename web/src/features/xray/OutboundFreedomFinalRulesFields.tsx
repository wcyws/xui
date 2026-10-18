import { XHTTPField } from './InboundXMUXFields';
import { originalValue, type FieldDefinition, type FieldEdits, type FieldEdit } from './xhttpFields';
import type { PresenceAction, Row } from './finalMaskFields';
import { finalRuleFields, finalPortFields, finalDelayFields, newFinalPort, newFinalRule,
  type FinalStringsEdit, type FinalRulesEdit, type FinalRuleEdit } from './outboundFreedomFinalRulesFields';

function Presence({ original, member, action, onChange }: {
  original: Row; member: string; action: PresenceAction; onChange: (action: PresenceAction) => void;
}) {
  return <div className="xhttp-field"><label>{member}
    <select aria-label={`${member} action`} value={action} onChange={(event) => onChange(event.target.value as PresenceAction)}>
      <option value="keep">Keep original</option><option value="use">Use object / list</option><option value="unset">Unset</option>
    </select>
  </label><span className="muted xhttp-original">Original: <code>{originalValue(original, member)}</code></span></div>;
}
function Fields({ definitions, original, fields, onChange }: {
  definitions: FieldDefinition[]; original: Row; fields: FieldEdits; onChange: (name: string, edit: FieldEdit) => void;
}) {
  return <div className="xhttp-fields">{definitions.map((definition) => <XHTTPField key={definition.name}
    definition={definition} original={original} edit={fields[definition.name]} onChange={(edit) => onChange(definition.name, edit)} />)}</div>;
}
function Strings({ name, original, edit, onChange }: {
  name: string; original: Row; edit: FinalStringsEdit; onChange: (edit: FinalStringsEdit) => void;
}) {
  return <fieldset><legend>{name}</legend>
    <Presence original={original} member={name} action={edit.action} onChange={(action) => onChange({ ...edit, action })} />
    {edit.action === 'use' ? <>
      {edit.rows.map((row, index) => <div className="xhttp-header-row" key={row.key}>
        <input aria-label={`${name} row ${index + 1}`} value={row.value} spellCheck={false}
          onChange={(event) => onChange({ ...edit, rows: edit.rows.map((entry) => entry.key === row.key ? { ...entry, value: event.target.value } : entry) })} />
        <button type="button" aria-label={`Remove ${name} row ${index + 1}`} onClick={() => onChange({ ...edit, rows: edit.rows.filter((entry) => entry.key !== row.key) })}>Remove</button>
      </div>)}
      <button type="button" onClick={() => onChange({ ...edit, rows: [...edit.rows, { key: edit.nextKey, value: '' }], nextKey: edit.nextKey + 1 })}>Add {name} row</button>
      <p className="muted">One string per row. Empty values, duplicates, whitespace and order are kept.</p>
    </> : null}
  </fieldset>;
}
export function OutboundFreedomFinalRulesFields({ original, edit, onChange }: {
  original: Row; edit: FinalRulesEdit; onChange: (edit: FinalRulesEdit) => void;
}) {
  const update = (key: number, change: (row: FinalRuleEdit) => FinalRuleEdit) => onChange({ ...edit, rows: edit.rows.map((row) => row.key === key ? change(row) : row) });
  return <details className="xhttp-group"><summary>Freedom final rules</summary>
    <Presence original={original} member="final_rules" action={edit.action} onChange={(action) => onChange({ ...edit, action })} />
    {edit.action === 'use' ? <>
      {edit.rows.map((row, index) => {
        const name = `Final rule ${index + 1}`;
        return <fieldset key={row.key} aria-label={name} className="outbound-direct-noise"><legend>{name}</legend>
          <button type="button" aria-label={`Remove final rule ${index + 1}`} onClick={() => onChange({ ...edit, rows: edit.rows.filter((entry) => entry.key !== row.key) })}>Remove final rule</button>
          <Fields definitions={finalRuleFields} original={row.original} fields={row.fields} onChange={(field, value) => update(row.key, (entry) => ({ ...entry, fields: { ...entry.fields, [field]: value } }))} />
          {(['network', 'ip'] as const).map((member) => <Strings key={member} name={member} original={row.original} edit={row[member]}
            onChange={(value) => update(row.key, (entry) => ({ ...entry, [member]: value }))} />)}
          <fieldset><legend>port</legend>
            <Presence original={row.original} member="port" action={row.port.action} onChange={(action) => update(row.key, (entry) => ({ ...entry, port: { ...entry.port, action } }))} />
            {row.port.action === 'use' ? <>
              {row.port.rows.map((port, portIndex) => <fieldset key={port.key} aria-label={`${name} port ${portIndex + 1}`} className="outbound-direct-range"><legend>Port {portIndex + 1}</legend>
                <button type="button" aria-label={`Remove port ${portIndex + 1}`} onClick={() => update(row.key, (entry) => ({ ...entry, port: { ...entry.port, rows: entry.port.rows.filter((p) => p.key !== port.key) } }))}>Remove port</button>
                <Fields definitions={finalPortFields} original={port.original} fields={port.fields} onChange={(field, value) => update(row.key, (entry) => ({ ...entry, port: { ...entry.port, rows: entry.port.rows.map((p) => p.key === port.key ? { ...p, fields: { ...p.fields, [field]: value } } : p) } }))} />
              </fieldset>)}
              <button type="button" onClick={() => update(row.key, (entry) => ({ ...entry, port: { ...entry.port, rows: [...entry.port.rows, newFinalPort(entry.port.nextKey)], nextKey: entry.port.nextKey + 1 } }))}>Add port</button>
            </> : null}
          </fieldset>
          <fieldset aria-label={`${name} block_delay`} className="outbound-direct-range"><legend>block_delay</legend>
            <Presence original={row.original} member="block_delay" action={row.delay.action} onChange={(action) => update(row.key, (entry) => ({ ...entry, delay: { ...entry.delay, action } }))} />
            {row.delay.action === 'use' ? <Fields definitions={finalDelayFields} original={(row.original.block_delay ?? {}) as Row} fields={row.delay.fields}
              onChange={(field, value) => update(row.key, (entry) => ({ ...entry, delay: { ...entry.delay, fields: { ...entry.delay.fields, [field]: value } } }))} /> : null}
          </fieldset>
        </fieldset>;
      })}
      <button type="button" onClick={() => onChange({ ...edit, rows: [...edit.rows, newFinalRule(edit.nextKey)], nextKey: edit.nextKey + 1 })}>Add final rule</button>
    </> : null}
    <p className="muted">Only explicit changes apply. Empty lists are omitted after Save; absent action or range endpoints become typed zero values. Compile does not prove Core acceptance or network behavior.</p>
  </details>;
}
