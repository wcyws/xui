import { XHTTPField } from './InboundXMUXFields';
import { originalValue } from './xhttpFields';
import { maskTypes, maskTypeField, newMaskEdit, settingsError, type ListEdit, type MaskEdit, type PresenceAction, type Row } from './finalMaskFields';

export function FinalMaskPresence({ name, original, action, onChange, list = false }: {
  name: string; original: Row; action: PresenceAction; onChange: (action: PresenceAction) => void; list?: boolean;
}) {
  return <>
    <label>{name}<select aria-label={`${name} 操作`} value={action} onChange={(event) => onChange(event.target.value as PresenceAction)}>
      <option value="keep">保留原值</option><option value="use">使用并编辑 {list ? '列表' : '对象'}</option><option value="unset">取消设置</option>
    </select></label>
    <p className="muted">原值 {name}: <code>{originalValue(original, name)}</code></p>
  </>;
}
export function InboundFinalMaskLists({ name, original, edit, onChange }: {
  name: 'tcp' | 'udp'; original: Row; edit: ListEdit<MaskEdit>; onChange: (edit: ListEdit<MaskEdit>) => void;
}) {
  const changeRow = (key: number, patch: Partial<MaskEdit>) => onChange({ ...edit, rows: edit.rows.map((row) => row.key === key ? { ...row, ...patch } : row) });
  return <section aria-label={`${name.toUpperCase()} 掩码列表`} className="xhttp-group">
    <h4>{name.toUpperCase()} 掩码列表</h4>
    <FinalMaskPresence name={name} original={original} action={edit.action} list onChange={(action) => onChange({ ...edit, action })} />
    <p className="muted">已知类型： {maskTypes[name].join(', ')}。类型可编辑，后端检查支持情况。列表保留顺序和重复项；无条目时设置为 []。添加会追加一个空对象。</p>
    {edit.action === 'use' ? <>
      {edit.rows.map((row, index) => <fieldset className="xhttp-group" key={row.key} aria-label={`${name.toUpperCase()} 掩码 ${index + 1}`}>
        <legend>{name.toUpperCase()} 掩码 {index + 1}</legend>
        <XHTTPField definition={maskTypeField} original={row.original} edit={row.type} onChange={(type) => changeRow(row.key, { type })} />
        <div className="xhttp-field">
          <label>设置<select aria-label="设置操作" value={row.settings.action}
            onChange={(event) => changeRow(row.key, { settings: { ...row.settings, action: event.target.value as MaskEdit['settings']['action'] } })}>
            <option value="keep">保留原值</option><option value="set">设置 JSON 值</option><option value="unset">取消设置</option>
          </select></label>
          <span className="muted xhttp-original">原值： <code>{originalValue(row.original, 'settings')}</code></span>
          {row.settings.action === 'set' ? <label>原始 JSON 设置<textarea aria-label="设置值" value={row.settings.text} rows={5} spellCheck={false}
            onChange={(event) => changeRow(row.key, { settings: { ...row.settings, text: event.target.value } })} /></label> : null}
          <p className="muted">可填任意 JSON 值。更改类型会保留原始设置输入。</p>
          {settingsError(row.settings) ? <p role="alert" className="draft-edit-error">设置： {settingsError(row.settings)}</p> : null}
        </div>
        <button type="button" aria-label={`移除 ${name.toUpperCase()} 掩码 ${index + 1}`} onClick={() => onChange({ ...edit, rows: edit.rows.filter((entry) => entry.key !== row.key) })}>移除掩码</button>
      </fieldset>)}
      <button type="button" onClick={() => onChange({ ...edit, rows: [...edit.rows, newMaskEdit(edit.nextKey)], nextKey: edit.nextKey + 1 })}>添加 {name.toUpperCase()} 掩码</button>
    </> : null}
  </section>;
}
