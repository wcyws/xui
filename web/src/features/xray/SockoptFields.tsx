import { useState, type ReactNode } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { fieldEdits, originalValue, type FieldEdit, type FieldEdits } from './xhttpFields';
import { customSockoptFields, fastOpenError, happyEyeballsFields,
  sockoptValueEdit, sockoptValueInvalid, readSockoptValue, type SockoptEdit, sockoptGroups, sockoptScalars, submitSockoptFields, xffField, type FastOpenEdit, type ObjectAction, type SockoptInbound } from './sockoptFields';

function ObjectControl({ name, action, onChange, original }: {
  name: string; action: ObjectAction; onChange: (action: ObjectAction) => void; original: Record<string, unknown>;
}) {
  return <>
    <label>{name}<select aria-label={`${name} 操作`} value={action} onChange={(event) => onChange(event.target.value as ObjectAction)}>
      <option value="keep">保留原值</option><option value="use">使用并编辑 {name === 'customSockopt' ? '列表' : '对象'}</option><option value="unset">取消设置</option>
    </select></label>
    <p className="muted">原值 {name}: <code>{originalValue(original, name)}</code></p>
  </>;
}
function FastOpenField({ original, edit, onChange }: { original: Record<string, unknown>; edit: FastOpenEdit; onChange: (edit: FastOpenEdit) => void }) {
  const error = fastOpenError(edit);
  return <div className="xhttp-field">
    <label>tcpFastOpen<select aria-label="tcpFastOpen 操作" value={edit.action} onChange={(event) => onChange({ ...edit, action: event.target.value as FastOpenEdit['action'] })}>
      <option value="keep">保留原值</option><option value="set">设置新值</option><option value="unset">取消设置</option>
    </select></label>
    <span className="muted xhttp-original">原值： <code>{originalValue(original, 'tcpFastOpen')}</code></span>
    {edit.action === 'set' ? <>
      <label>值类型<select aria-label="tcpFastOpen 类型" value={edit.type} onChange={(event) => onChange({ ...edit, type: event.target.value as FastOpenEdit['type'] })}>
        <option value="boolean">布尔值</option><option value="number">JSON 数字</option>
      </select></label>
      <label>值{edit.type === 'boolean' ? <select aria-label="tcpFastOpen 值" value={edit.booleanText} onChange={(event) => onChange({ ...edit, booleanText: event.target.value })}>
        <option value="" disabled>请选择 true 或 false</option><option value="true">true</option><option value="false">false</option>
      </select> : <input aria-label="tcpFastOpen 值" spellCheck={false} value={edit.numberText} onChange={(event) => onChange({ ...edit, numberText: event.target.value })} />}</label>
    </> : null}
    <p className="muted">支持布尔值或有限 JSON 数字（含负数、小数和指数表示），由后端校验。</p>
    {error ? <p role="alert" className="draft-edit-error">tcpFastOpen: {error}</p> : null}
  </div>;
}
export function SockoptFields({ source, label, children, onCancel, onSubmit }: {
  source: SockoptInbound; label: string; children: ReactNode; onCancel: () => void; onSubmit: (...edits: Parameters<typeof submitSockoptFields> extends [string, number, ...infer Edits] ? Edits : never) => void;
}) {
  readSockoptValue(source.sockopt);
  const [edit, setEdit] = useState(() => sockoptValueEdit(source.sockopt));
  return <div role="dialog" aria-label={label} className="inbound-xhttp-form">
    {children}
    <SockoptValueFields container={source} edit={edit} onChange={setEdit} />
    <div className="draft-actions">
      <button type="button" disabled={sockoptValueInvalid(edit)} onClick={() => onSubmit(edit.action, edit.edits, edit.fastOpen, edit.heAction, edit.heEdits, edit.customAction, edit.entries)}>提交 Sockopt 到本地草稿</button>
      <button type="button" onClick={onCancel}>取消编辑 Sockopt</button>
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
    <p className="muted">保留不会写入。使用会沿用原对象，缺失或 null 时创建空对象。取消设置仅移除 sockopt。字段可保留、设置或移除，切换操作或折叠分组会保留输入。</p>
    <ObjectControl name="sockopt" action={action} onChange={setAction} original={container} />
    {action === 'use' ? <>
      {fields(sockoptGroups[0].fields, sockopt, edits, change)}
      <FastOpenField original={sockopt} edit={fastOpen} onChange={setFastOpen} />
      <details className="xhttp-group"><summary>TCP 与网络接口</summary>{fields(sockoptGroups[1].fields, sockopt, edits, change)}</details>
      <details className="xhttp-group"><summary>Happy Eyeballs</summary>
        <ObjectControl name="happyEyeballs" action={heAction} onChange={setHeAction} original={sockopt} />
        <p className="muted">使用会沿用对象或创建空对象。无符号十进制整数精确保存，缺失或为零时，后端仅在编译输出中采用 interleave=1、maxConcurrentTry=4。</p>
        {heAction === 'use' ? fields(happyEyeballsFields, he, heEdits, (name, edit) => setHeEdits((current) => ({ ...current, [name]: edit }))) : null}
      </details>
      <details className="xhttp-group"><summary>自定义套接字选项</summary>
        <ObjectControl name="customSockopt" action={customAction} onChange={setCustomAction} original={sockopt} />
        <p className="muted">使用会沿用有序列表，缺失或 null 时创建空列表。添加会追加空对象。六项成员均为字符串，可为空。</p>
        {customAction === 'use' ? <>
          {entries.map((entry, index) => <fieldset className="xhttp-group" key={entry.key} aria-label={`自定义套接字选项 ${index + 1}`}>
            <legend>自定义套接字选项 {index + 1}</legend>
            {fields(customSockoptFields, entry.original, entry.edits, (name, edit) => setEntries((current) => current.map((row) => row.key === entry.key ? { ...row, edits: { ...row.edits, [name]: edit } } : row)))}
            <button type="button" aria-label={`移除自定义套接字选项 ${index + 1}`} onClick={() => setEntries((current) => current.filter((row) => row.key !== entry.key))}>移除自定义套接字选项</button>
          </fieldset>)}
          <button type="button" onClick={() => { onChange({ ...edit, entries: [...entries, { key: nextKey, original: {}, edits: fieldEdits({}, customSockoptFields) }], nextKey: nextKey + 1 }); }}>添加自定义套接字选项</button>
        </> : null}
      </details>
      <details className="xhttp-group"><summary>可信的 X-Forwarded-For 请求头</summary><XHTTPField definition={xffField} original={sockopt} edit={edits.trustedXForwardedFor} onChange={(edit) => change('trustedXForwardedFor', edit)} /></details>
    </> : null}
  </div>;
}
