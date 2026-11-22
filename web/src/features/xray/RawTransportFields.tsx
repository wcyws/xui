import { useState } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { originalValue, type FieldDefinition, type FieldEdits } from './xhttpFields';
import type { PresenceAction } from './finalMaskFields';
import { rawEdit, rawFields, rawHeaderFields, rawInvalid, rawRequestFields, rawResponseFields, readRawValue, type RawEdit, type RawHeadersEdit } from './rawTransportFields';

function ObjectAction({ name, action, onChange }: { name: string; action: PresenceAction; onChange: (action: PresenceAction) => void }) {
  return <label>{name}<select aria-label={`${name} 操作`} value={action} onChange={(e) => onChange(e.target.value as PresenceAction)}>
    <option value="keep">保留原值</option><option value="use">使用对象</option><option value="unset">取消设置</option>
  </select></label>;
}
function Headers({ original, edit, onChange }: { original: Record<string, unknown>; edit: RawHeadersEdit; onChange: (edit: RawHeadersEdit) => void }) {
  const duplicate = new Set(edit.rows.map((r) => r.name)).size !== edit.rows.length;
  return <div className="xhttp-field">
    <label>请求头<select aria-label="请求头操作" value={edit.action} onChange={(e) => onChange({ ...edit, action: e.target.value as RawHeadersEdit['action'] })}>
      <option value="keep">保留原值</option><option value="set">设置新值</option><option value="unset">取消设置</option>
    </select></label>
    <span className="muted">原值： <code>{originalValue(original, 'Headers')}</code></span>
    {edit.action === 'set' ? <>
      {edit.rows.map((row, i) => <div className="xhttp-headers" key={i}>
        <input aria-label={`请求头名称 ${i + 1}`} value={row.name} onChange={(e) => onChange({ ...edit, rows: edit.rows.map((r, n) => n === i ? { ...r, name: e.target.value } : r) })} />
        {row.values.map((value, j) => <div className="xhttp-header-row" key={j}>
          <input aria-label={`请求头 ${i + 1} 值 ${j + 1}`} value={value} spellCheck={false}
            onChange={(e) => onChange({ ...edit, rows: edit.rows.map((r, n) => n === i ? { ...r, values: r.values.map((v, m) => m === j ? e.target.value : v) } : r) })} />
          <button type="button" aria-label={`移除请求头 ${i + 1} 值 ${j + 1}`}
            onClick={() => onChange({ ...edit, rows: edit.rows.map((r, n) => n === i ? { ...r, values: r.values.filter((_, m) => m !== j) } : r) })}>移除值</button>
        </div>)}
        <button type="button" aria-label={`添加请求头 ${i + 1} 值`}
          onClick={() => onChange({ ...edit, rows: edit.rows.map((r, n) => n === i ? { ...r, values: [...r.values, ''] } : r) })}>添加值</button>
        <button type="button" aria-label={`移除请求头名称 ${i + 1}`} onClick={() => onChange({ ...edit, rows: edit.rows.filter((_, n) => n !== i) })}>移除请求头</button>
      </div>)}
      <button type="button" onClick={() => onChange({ ...edit, rows: [...edit.rows, { name: '', values: [] }] })}>添加请求头名称</button>
      <p className="muted">每个名称对应一组有序的候选字符串。无键时设置为 {`{}`}；没有值时设置为 []，保留空名称、空值和重复值。</p>
      {duplicate ? <p role="alert">每个请求头名称只占一行，其值追加到同一行。</p> : null}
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
    <p className="muted">保留不会写入。使用会沿用对象或创建空对象，设置或取消仅影响指定字段。切换操作或折叠分组会保留编辑。后端检查头部类型，表单不会填入内核默认值。</p>
    <p className="muted">acceptProxyProtocol 控制 RAW 服务端监听器。将其保存或输出到出站不会发送 PROXY 协议。HTTP 客户端生成请求头，服务端匹配路径并生成响应头；客户端仅读取响应头。内核为每个头和客户端路径各选一个候选值。保存和编译后仍需下发并实际验证网络效果。</p>
    {fields(rawFields, raw, edit.fields, (fields) => setEdit({ ...edit, fields }))}
    <ObjectAction name="Header" action={edit.headerAction} onChange={(headerAction) => setEdit({ ...edit, headerAction })} />
    <span className="muted">原头部配置： <code>{originalValue(raw, 'Header')}</code></span>
    {edit.headerAction === 'use' ? <details open className="xhttp-group"><summary>RAW 头部</summary>
      {fields(rawHeaderFields, originals.header, edit.header, (header) => setEdit({ ...edit, header }))}
      <ObjectAction name="Request" action={edit.requestAction} onChange={(requestAction) => setEdit({ ...edit, requestAction })} />
      <span className="muted">原请求： <code>{originalValue(originals.header, 'Request')}</code></span>
      {edit.requestAction === 'use' ? <fieldset aria-label="RAW 请求"><legend>请求</legend>
        {fields(rawRequestFields, originals.request, edit.request, (request) => setEdit({ ...edit, request }))}
        <Headers original={originals.request} edit={edit.requestHeaders} onChange={(requestHeaders) => setEdit({ ...edit, requestHeaders })} />
      </fieldset> : null}
      <ObjectAction name="Response" action={edit.responseAction} onChange={(responseAction) => setEdit({ ...edit, responseAction })} />
      <span className="muted">原响应： <code>{originalValue(originals.header, 'Response')}</code></span>
      {edit.responseAction === 'use' ? <fieldset aria-label="RAW 响应"><legend>响应（服务端发送设置）</legend>
        {fields(rawResponseFields, originals.response, edit.response, (response) => setEdit({ ...edit, response }))}
        <Headers original={originals.response} edit={edit.responseHeaders} onChange={(responseHeaders) => setEdit({ ...edit, responseHeaders })} />
      </fieldset> : null}
    </details> : null}
    <div className="draft-actions">
      <button type="button" disabled={rawInvalid(edit)} onClick={() => onSubmit(edit)}>提交 {side === 'inbound' ? '入站 RAW' : 'VLESS RAW'} 到本地草稿</button>
      <button type="button" onClick={onCancel}>取消 {side === 'inbound' ? '入站 RAW' : 'VLESS RAW'} 编辑</button>
    </div>
  </>;
}
