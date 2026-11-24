import { Fragment, useEffect, useMemo, useState } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { originalValue, type FieldDefinition, type FieldEdit, type FieldEdits } from './xhttpFields';
import type { PresenceAction, Row } from './finalMaskFields';
import { newWireGuardPeer, readWireGuardObject, readWireGuardOutbounds, reservedBytes, reservedError, submitWireGuardFields,
  wireGuardEdit, wireGuardFields, wireGuardInvalid, wireGuardPeerFields, type WireGuardEdit, type WireGuardOutbound } from './outboundWireGuardFields';

export function OutboundWireGuardEditor({ outboundsText, disabled, onSubmit }: {
  outboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readWireGuardOutbounds(outboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [outboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [outboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) => row.protocol === 'wireguard');
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readWireGuardObject(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === outboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="出站WireGuard编辑器">
    <h3>出站WireGuard设置</h3>
    <p className="muted">选择已有WireGuard 出站，提交到本地草稿后保存到中心。编译可预览已保存值。</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">无法编辑WireGuard设置： {inputs.error || shapeError} 已保留原始 JSON。</p> : null}
    {!inputs.error && available.length === 0 ? <p>本地草稿中没有WireGuard 出站。</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>已有本地WireGuard 出站
        <select aria-label="已有本地WireGuard 出站" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">选择已有WireGuard 出站</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>编辑出站 WireGuard 设置</button>
    </> : null}
    {current ? <WireGuardForm outbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(edit) => { onSubmit(submitWireGuardFields(outboundsText, opened.index, edit)); setOpened(null); }} /> : null}
  </section>;
}
function WireGuardPresence({ name, original, action, onChange }: {
  name: string; original: Row; action: PresenceAction; onChange: (action: PresenceAction) => void;
}) {
  return <div className="xhttp-field"><label>{name}
    <select aria-label={`${name} 操作`} value={action} onChange={(event) => onChange(event.target.value as PresenceAction)}>
      <option value="keep">保留原值</option><option value="use">使用列表</option><option value="unset">取消设置</option>
    </select>
  </label><span className="muted xhttp-original">原值： <code>{name === 'peers' && original.peers != null
    ? `${(original.peers as Row[]).length} 个对端；密钥已隐藏` : originalValue(original, name)}</code></span></div>;
}
function WireGuardFields({ definitions, original, edits, onChange }: {
  definitions: FieldDefinition[]; original: Row; edits: FieldEdits; onChange: (name: string, edit: FieldEdit) => void;
}) {
  return <div className="xhttp-fields">{definitions.map((definition) => <XHTTPField key={definition.name}
    definition={definition} original={original} edit={edits[definition.name]} onChange={(edit) => onChange(definition.name, edit)} />)}</div>;
}
function WireGuardForm({ outbound, onCancel, onSubmit }: { outbound: WireGuardOutbound; onCancel: () => void; onSubmit: (edit: WireGuardEdit) => void }) {
  const value = readWireGuardObject(outbound);
  const [edit, setEdit] = useState(() => wireGuardEdit(value));
  const bytes = typeof value.reserved === 'string' ? reservedBytes(value.reserved) : null;
  return <div role="dialog" aria-label="编辑出站 WireGuard 设置" className="inbound-xhttp-form">
    <dl className="kv">{['id', 'tag', 'protocol', 'send_through', 'dependency_outbound_id'].map((name) =>
      <Fragment key={name}><dt>{name} （只读）</dt><dd className="mono">{originalValue(outbound, name)}</dd></Fragment>)}</dl>
    <p className="muted">保留不会写入。使用会沿用原列表，缺失或 null 时创建空列表。设置写入输入值，取消设置仅移除相应键。切换操作或折叠分组会保留输入。</p>
    <h4>私钥</h4>
    <WireGuardFields definitions={[wireGuardFields[0]]} original={value} edits={edit.fields}
      onChange={(name, field) => setEdit((current) => ({ ...current, fields: { ...current.fields, [name]: field } }))} />
    <h4>地址</h4>
    <WireGuardPresence name="addresses" original={value} action={edit.addresses.action}
      onChange={(action) => setEdit((current) => ({ ...current, addresses: { ...current.addresses, action } }))} />
    {edit.addresses.action === 'use' ? <div className="xhttp-headers">
      {edit.addresses.rows.map((row, index) => <div className="xhttp-header-row" key={row.key}>
        <input aria-label={`地址行 ${index + 1}`} value={row.value} spellCheck={false}
          onChange={(event) => setEdit((current) => ({ ...current, addresses: { ...current.addresses,
            rows: current.addresses.rows.map((entry) => entry.key === row.key ? { ...entry, value: event.target.value } : entry),
          } }))} />
        <button type="button" aria-label={`移除地址行 ${index + 1}`} onClick={() => setEdit((current) => ({ ...current, addresses: {
          ...current.addresses, rows: current.addresses.rows.filter((entry) => entry.key !== row.key),
        } }))}>移除</button>
      </div>)}
      <button type="button" onClick={() => setEdit((current) => ({ ...current, addresses: { ...current.addresses,
        rows: [...current.addresses.rows, { key: current.addresses.nextKey, value: '' }], nextKey: current.addresses.nextKey + 1,
      } }))}>添加地址行</button>
      <p className="muted">每行一个字符串，保留空值、重复项和顺序。无条目时保存 []。</p>
    </div> : null}
    <details className="xhttp-group"><summary>对端列表</summary>
    <WireGuardPresence name="peers" original={value} action={edit.peers.action}
      onChange={(action) => setEdit((current) => ({ ...current, peers: { ...current.peers, action } }))} />
    {edit.peers.action === 'use' ? <>
      {edit.peers.rows.map((row, index) => <fieldset key={row.key} aria-label={`对端 ${index + 1}`} className="outbound-wireguard-peer"><legend>对端 {index + 1}</legend>
        <button type="button" aria-label={`移除对端 ${index + 1}`} onClick={() => setEdit((current) => ({ ...current, peers: {
          ...current.peers, rows: current.peers.rows.filter((entry) => entry.key !== row.key),
        } }))}>移除对端</button>
        <WireGuardFields definitions={wireGuardPeerFields} original={row.original} edits={row.fields}
          onChange={(name, field) => setEdit((current) => ({ ...current, peers: { ...current.peers, rows: current.peers.rows.map((entry) =>
            entry.key === row.key ? { ...entry, fields: { ...entry.fields, [name]: field } } : entry) } }))} />
      </fieldset>)}
      <button type="button" onClick={() => setEdit((current) => ({ ...current, peers: { ...current.peers,
        rows: [...current.peers.rows, newWireGuardPeer(current.peers.nextKey)], nextKey: current.peers.nextKey + 1,
      } }))}>添加对端</button>
    </> : null}
    </details>
    <details className="xhttp-group"><summary>保留字节与 MTU</summary>
      <div className="xhttp-field"><label>保留字节
        <select aria-label="保留字节操作" value={edit.reserved.action}
          onChange={(event) => setEdit((current) => ({ ...current, reserved: { ...current.reserved, action: event.target.value as FieldEdit['action'] } }))}>
          <option value="keep">保留原值</option><option value="set">设置新值</option><option value="unset">取消设置</option>
        </select>
      </label><span className="muted xhttp-original">原 Base64： <code>{originalValue(value, 'reserved')}</code></span>
        {bytes !== null ? <p className="muted">解码字节： <code>{bytes.length ? bytes.join(',') : '(empty)'}</code>。字节数由后端校验。</p> :
          typeof value.reserved === 'string' ? <p role="alert" className="draft-edit-error">原保留字节不是有效 Base64。在主动设置或取消前仍保留原值。</p> : null}
        {edit.reserved.action === 'set' ? <label>值<input aria-label="保留字节值" value={edit.reserved.text} spellCheck={false}
          onChange={(event) => setEdit((current) => ({ ...current, reserved: { ...current.reserved, text: event.target.value } }))} /></label> : null}
        <p className="muted">可留空，或输入三个用逗号分隔的十进制字节（0 至 255），例如 1,2,3。按 Base64 保存。</p>
        {reservedError(edit.reserved) ? <p role="alert" className="draft-edit-error">{reservedError(edit.reserved)}</p> : null}
      </div>
      <WireGuardFields definitions={[wireGuardFields[1]]} original={value} edits={edit.fields}
        onChange={(name, field) => setEdit((current) => ({ ...current, fields: { ...current.fields, [name]: field } }))} />
    </details>
    <h4>运行字段</h4>
    <WireGuardFields definitions={wireGuardFields.slice(2)} original={value} edits={edit.fields}
      onChange={(name, field) => setEdit((current) => ({ ...current, fields: { ...current.fields, [name]: field } }))} />
    <p className="muted">保留原始 JSON 中的 interface 和 workers。当前渲染器不会输出它们，隧道需实际验证。</p>
    <div className="draft-actions">
      <button type="button" disabled={wireGuardInvalid(edit)} onClick={() => onSubmit(edit)}>提交 WireGuard 到本地草稿</button>
      <button type="button" onClick={onCancel}>取消编辑 WireGuard</button>
    </div>
  </div>;
}
