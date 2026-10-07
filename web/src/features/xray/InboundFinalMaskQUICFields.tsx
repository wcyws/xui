import { XHTTPField } from './InboundXMUXFields';
import { FinalMaskPresence } from './InboundFinalMaskLists';
import { quicCommon, quicTuning, portFields, intervalFields, newPortEdit, type QUICEdit, type Row } from './finalMaskFields';
import { type FieldDefinition, type FieldEdit, type FieldEdits } from './xhttpFields';

export function InboundFinalMaskQUICFields({ originals, edit, onChange }: {
  originals: { mask: Row; quic: Row; hop: Row; ports: Row; interval: Row }; edit: QUICEdit; onChange: (edit: QUICEdit) => void;
}) {
  const fields = (definitions: FieldDefinition[], original: Row, edits: FieldEdits, change: (name: string, value: FieldEdit) => void) =>
    <div className="xhttp-fields">{definitions.map((definition) => <XHTTPField key={definition.name} definition={definition} original={original} edit={edits[definition.name]} onChange={(value) => change(definition.name, value)} />)}</div>;
  const change = (name: string, value: FieldEdit) => onChange({ ...edit, fields: { ...edit.fields, [name]: value } });
  return <section className="xhttp-group" aria-label="QUIC parameters">
    <h4>QUIC parameters</h4>
    <FinalMaskPresence name="quicParams" original={originals.mask} action={edit.action} onChange={(action) => onChange({ ...edit, action })} />
    {edit.action === 'use' ? <>
      {fields(quicCommon, originals.quic, edit.fields, change)}
      <details className="xhttp-group"><summary>UDP Hop</summary>
        <FinalMaskPresence name="udpHop" original={originals.quic} action={edit.hopAction} onChange={(hopAction) => onChange({ ...edit, hopAction })} />
        {edit.hopAction === 'use' ? <>
          <section className="xhttp-group" aria-label="UDP Hop ports">
            <FinalMaskPresence name="ports" original={originals.hop} action={edit.portsAction} onChange={(portsAction) => onChange({ ...edit, portsAction })} />
            {edit.portsAction === 'use' ? <>
              <FinalMaskPresence name="range" original={originals.ports} action={edit.range.action} list onChange={(action) => onChange({ ...edit, range: { ...edit.range, action } })} />
              <p className="muted">Ordered port endpoint objects (uint32). Add appends an empty object; no rows sets []. Backend owns business limits.</p>
              {edit.range.action === 'use' ? <>
                {edit.range.rows.map((row, index) => <fieldset className="xhttp-group" key={row.key} aria-label={`Port range ${index + 1}`}>
                  <legend>Port range {index + 1}</legend>
                  {fields(portFields, row.original, row.edits, (name, value) => onChange({ ...edit, range: { ...edit.range, rows: edit.range.rows.map((entry) => entry.key === row.key ? { ...entry, edits: { ...entry.edits, [name]: value } } : entry) } }))}
                  <button type="button" aria-label={`Remove port range ${index + 1}`} onClick={() => onChange({ ...edit, range: { ...edit.range, rows: edit.range.rows.filter((entry) => entry.key !== row.key) } })}>Remove port range</button>
                </fieldset>)}
                <button type="button" onClick={() => onChange({ ...edit, range: { ...edit.range, rows: [...edit.range.rows, newPortEdit(edit.range.nextKey)], nextKey: edit.range.nextKey + 1 } })}>Add port range</button>
              </> : null}
            </> : null}
          </section>
          <section className="xhttp-group" aria-label="UDP Hop interval">
            <FinalMaskPresence name="interval" original={originals.hop} action={edit.intervalAction} onChange={(intervalAction) => onChange({ ...edit, intervalAction })} />
            {edit.intervalAction === 'use' ? fields(intervalFields, originals.interval, edit.interval, (name, value) => onChange({ ...edit, interval: { ...edit.interval, [name]: value } })) : null}
          </section>
        </> : null}
      </details>
      <details className="xhttp-group"><summary>QUIC tuning</summary>
        <p className="muted">Exact uint64 windows and signed int64 timeouts/streams. Input checks only integer representation and type range; Compile checks business values.</p>
        {fields(quicTuning, originals.quic, edit.fields, change)}
      </details>
    </> : null}
  </section>;
}
