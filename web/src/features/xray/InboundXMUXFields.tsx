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
      <select aria-label={`${name} 操作`} value={edit.action}
        onChange={(event) => onChange({ ...edit, action: event.target.value as FieldEdit['action'] })}>
        <option value="keep">保留原值</option><option value="set">设置新值</option>{allowUnset ? <option value="unset">取消设置</option> : null}
      </select>
    </label>
    <span className="muted xhttp-original">原值： <code>{definition.sensitive && Object.hasOwn(original, name) && original[name] !== null && original[name] !== '' ? '已保存的值（已隐藏）' : originalValue(original, name)}</code></span>
    {edit.action === 'set' ? <>
      {kind === 'range' ? <label>值类型
        <select aria-label={`${name} 类型`} value={edit.rangeType}
          onChange={(event) => onChange({ ...edit, rangeType: event.target.value as FieldEdit['rangeType'] })}>
          <option value="integer">JSON 整数（int32）</option><option value="text">范围文本（字符串）</option>
        </select>
      </label> : null}
      {kind === 'mode' || kind === 'boolean' ? <label>值
        <select aria-label={`${name} 值`} value={edit.text}
          onChange={(event) => onChange({ ...edit, text: event.target.value })}>
          {kind === 'mode' ? <>
            <option value="">空字符串</option>
            {['auto', 'packet-up', 'stream-up', 'stream-one'].map((mode) => <option key={mode}>{mode}</option>)}
            {!['', 'auto', 'packet-up', 'stream-up', 'stream-one'].includes(edit.text) ? <option value={edit.text} disabled>{edit.text} （不支持的原值）</option> : null}
          </> : <><option value="" disabled>请选择 true 或 false</option><option value="true">true</option><option value="false">false</option></>}
        </select>
      </label> : kind === 'strings' ? <div className="xhttp-headers">
        {(edit.strings ?? []).map((value, index) => <div className="xhttp-header-row" key={index}>
          <input aria-label={`${name} 行 ${index + 1}`} value={value} spellCheck={false}
            onChange={(event) => onChange({ ...edit, strings: edit.strings!.map((row, i) => i === index ? event.target.value : row) })} />
          <button type="button" aria-label={`移除 ${name} 行 ${index + 1}`}
            onClick={() => onChange({ ...edit, strings: edit.strings!.filter((_, i) => i !== index) })}>移除</button>
        </div>)}
        <button type="button" onClick={() => onChange({ ...edit, strings: [...(edit.strings ?? []), ''] })}>添加 {name} 行</button>
        <p className="muted">每行一个字符串，保留空值、重复项和顺序。无条目时设置为 []。</p>
      </div> : kind === 'headers' ? <div className="xhttp-headers">
        {edit.headers.map(([key, value], index) => <div className="xhttp-header-row" key={index}>
          <input aria-label={`请求头名称 ${index + 1}`} value={key} placeholder="请求头名称"
            onChange={(event) => onChange({ ...edit, headers: edit.headers.map((row, i) => i === index ? [event.target.value, row[1]] : row) })} />
          <input aria-label={`请求头值 ${index + 1}`} value={value} placeholder="请求头值"
            onChange={(event) => onChange({ ...edit, headers: edit.headers.map((row, i) => i === index ? [row[0], event.target.value] : row) })} />
          <button type="button" aria-label={`移除请求头 ${index + 1}`}
            onClick={() => onChange({ ...edit, headers: edit.headers.filter((_, i) => i !== index) })}>移除</button>
        </div>)}
        <button type="button" onClick={() => onChange({ ...edit, headers: [...edit.headers, ['', '']] })}>添加请求头</button>
        <p className="muted">无条目时保存空对象。键名重复时采用最后一行。</p>
      </div> : definition.multiline ? <label>值
        <textarea aria-label={`${name} 值`} value={edit.text} spellCheck={false} rows={4}
          onChange={(event) => onChange({ ...edit, text: event.target.value })} />
      </label> : <label>值
        <input aria-label={`${name} 值`} value={edit.text} spellCheck={false} type={definition.sensitive ? 'password' : 'text'}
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
    <summary>XMUX 客户端连接池</summary>
    <p className="muted">{side === 'inbound' ? '保存在此入站并随配置输出，连接池行为由客户端决定。' : '此出站的客户端连接池。'} 五项范围字段按字符串保存。修改其中一项保留其余限制，由后端报告冲突。</p>
    <div className="xhttp-fields">{xmuxFields.map((definition) => <XHTTPField key={definition.name}
      definition={definition} original={original} edit={edits[definition.name]}
      onChange={(edit) => onChange(definition.name, edit)} />)}</div>
  </details>;
}
