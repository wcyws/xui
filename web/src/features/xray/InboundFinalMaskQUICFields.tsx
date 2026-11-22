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
  return <section className="xhttp-group" aria-label="QUIC 参数">
    <h4>QUIC 参数</h4>
    <FinalMaskPresence name="quicParams" original={originals.mask} action={edit.action} onChange={(action) => onChange({ ...edit, action })} />
    {edit.action === 'use' ? <>
      {fields(quicCommon, originals.quic, edit.fields, change)}
      <details className="xhttp-group"><summary>UDP 端口跳跃</summary>
        <FinalMaskPresence name="udpHop" original={originals.quic} action={edit.hopAction} onChange={(hopAction) => onChange({ ...edit, hopAction })} />
        {edit.hopAction === 'use' ? <>
          <section className="xhttp-group" aria-label="UDP 跳跃端口">
            <FinalMaskPresence name="ports" original={originals.hop} action={edit.portsAction} onChange={(portsAction) => onChange({ ...edit, portsAction })} />
            {edit.portsAction === 'use' ? <>
              <FinalMaskPresence name="range" original={originals.ports} action={edit.range.action} list onChange={(action) => onChange({ ...edit, range: { ...edit.range, action } })} />
              <p className="muted">有序端口端点对象（uint32）。添加会追加空对象，无条目时保存 []。业务范围由后端检查。</p>
              {edit.range.action === 'use' ? <>
                {edit.range.rows.map((row, index) => <fieldset className="xhttp-group" key={row.key} aria-label={`端口范围 ${index + 1}`}>
                  <legend>端口范围 {index + 1}</legend>
                  {fields(portFields, row.original, row.edits, (name, value) => onChange({ ...edit, range: { ...edit.range, rows: edit.range.rows.map((entry) => entry.key === row.key ? { ...entry, edits: { ...entry.edits, [name]: value } } : entry) } }))}
                  <button type="button" aria-label={`移除端口范围 ${index + 1}`} onClick={() => onChange({ ...edit, range: { ...edit.range, rows: edit.range.rows.filter((entry) => entry.key !== row.key) } })}>移除端口范围</button>
                </fieldset>)}
                <button type="button" onClick={() => onChange({ ...edit, range: { ...edit.range, rows: [...edit.range.rows, newPortEdit(edit.range.nextKey)], nextKey: edit.range.nextKey + 1 } })}>添加端口范围</button>
              </> : null}
            </> : null}
          </section>
          <section className="xhttp-group" aria-label="UDP 跳跃间隔">
            <FinalMaskPresence name="interval" original={originals.hop} action={edit.intervalAction} onChange={(intervalAction) => onChange({ ...edit, intervalAction })} />
            {edit.intervalAction === 'use' ? fields(intervalFields, originals.interval, edit.interval, (name, value) => onChange({ ...edit, interval: { ...edit.interval, [name]: value } })) : null}
          </section>
        </> : null}
      </details>
      <details className="xhttp-group"><summary>QUIC 调优</summary>
        <p className="muted">窗口使用精确 uint64，超时与流数使用 int64。输入检查整数表示和范围，编译再校验业务值。</p>
        {fields(quicTuning, originals.quic, edit.fields, change)}
      </details>
    </> : null}
  </section>;
}
