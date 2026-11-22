import { useEffect, useMemo, useState } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { fieldEdits, fieldError, originalValue, type FieldEdit, type FieldEdits } from './xhttpFields';
import { certificateEdits, certificateFields, readTLSInbounds, readTLSObject, submitTLSFields, tlsFields, tlsGroups,
  type CertificateEdit, type CertificatesAction, type TLSInbound } from './tlsFields';

export function InboundTLSEditor({ inboundsText, disabled, onSubmit }: {
  inboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readTLSInbounds(inboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [inboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [inboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) =>
    ['vless', 'hysteria2'].includes(row.protocol) && (row.security as TLSInbound['security'])?.Kind === 'tls');
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readTLSObject(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === inboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="入站TLS编辑器">
    <h3>入站TLS设置</h3>
    <p className="muted">选择已有VLESS/Hysteria2 TLS 入站，提交到本地草稿后保存到中心。手动下发后应用。</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">无法编辑TLS设置： {inputs.error || shapeError} 已保留原始 JSON。</p> : null}
    {!inputs.error && available.length === 0 ? <p>本地草稿中没有VLESS/Hysteria2 TLS 入站。</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>已有本地TLS 入站
        <select aria-label="已有本地TLS 入站" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">选择已有VLESS/Hysteria2 TLS 入站</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol} · tls</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: inboundsText })}>编辑入站 TLS 设置</button>
    </> : null}
    {current ? <TLSForm inbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(edits, action, entries) => {
        onSubmit(submitTLSFields(inboundsText, opened.index, edits, action, entries)); setOpened(null);
      }} /> : null}
  </section>;
}

function TLSForm({ inbound, onCancel, onSubmit }: {
  inbound: TLSInbound; onCancel: () => void;
  onSubmit: (edits: FieldEdits, action: CertificatesAction, entries: CertificateEdit[]) => void;
}) {
  const tls = readTLSObject(inbound);
  const [edits, setEdits] = useState(() => fieldEdits(tls, tlsFields));
  const [action, setAction] = useState<CertificatesAction>('keep');
  const [entries, setEntries] = useState(() => certificateEdits(tls));
  const [nextKey, setNextKey] = useState(entries.length);
  const invalid = tlsFields.some((definition) => fieldError(definition, edits[definition.name])) ||
    (action === 'use' && entries.some((entry) => certificateFields.some((definition) => fieldError(definition, entry.edits[definition.name]))));
  const change = (name: string, edit: FieldEdit) => setEdits((current) => ({ ...current, [name]: edit }));
  const fields = (group: typeof tlsGroups[number]) => <div className="xhttp-fields">{group.fields.map((definition) =>
    <XHTTPField key={definition.name} definition={definition} original={tls} edit={edits[definition.name]}
      onChange={(edit) => change(definition.name, edit)} />)}</div>;
  return <div role="dialog" aria-label="编辑入站 TLS 设置" className="inbound-xhttp-form">
    <dl className="kv"><dt>ID（只读）</dt><dd className="mono">{inbound.id}</dd>
      <dt>标签（只读）</dt><dd>{inbound.tag}</dd><dt>协议（只读）</dt><dd>{inbound.protocol}</dd>
      <dt>传输方式（只读）</dt><dd><code>{inbound.transport ? originalValue(inbound.transport, 'Kind') : 'absent'}</code></dd>
      <dt>安全方式（只读）</dt><dd>tls</dd></dl>
    <p className="muted">保留原值不会写入，设置会写入输入值，取消设置仅移除此字段。后端校验组合，折叠分组会保留编辑内容。</p>
    {fields(tlsGroups[0])}
    {tlsGroups.slice(1).map((group) => <details className="xhttp-group" key={group.title}><summary>{group.title}</summary>{fields(group)}</details>)}
    <label>证书管理
      <select aria-label="证书列表操作" value={action} onChange={(event) => setAction(event.target.value as CertificatesAction)}>
        <option value="keep">保留原列表</option><option value="use">使用列表并编辑条目</option><option value="unset">取消证书设置</option>
      </select>
    </label>
    <p className="muted">原证书列表： <code>{originalValue(tls, 'Certificates')}</code></p>
    <p className="muted">使用会沿用已有条目，缺失或 null 时创建空列表。添加会追加空证书，移除仅影响所选条目。路径须指向节点已有文件。中心保存可能规范化空值、false 或零，本地文本保留未编辑的值。</p>
    {action === 'use' ? <>
      {entries.map((entry, index) => <fieldset className="xhttp-group" key={entry.key} aria-label={`证书 ${index + 1}`}>
        <legend>证书 {index + 1}</legend>
        <div className="xhttp-fields">{certificateFields.map((definition) => <XHTTPField key={definition.name}
          definition={definition} original={entry.original} edit={entry.edits[definition.name]}
          onChange={(edit) => setEntries((current) => current.map((row) => row.key === entry.key ?
            { ...row, edits: { ...row.edits, [definition.name]: edit } } : row))} />)}</div>
        <button type="button" aria-label={`移除证书 ${index + 1}`} onClick={() => setEntries((current) => current.filter((row) => row.key !== entry.key))}>移除证书</button>
      </fieldset>)}
      <button type="button" onClick={() => {
        setEntries((current) => [...current, { key: nextKey, original: {}, edits: fieldEdits({}, certificateFields) }]); setNextKey(nextKey + 1);
      }}>添加证书</button>
    </> : null}
    <div className="draft-actions">
      <button type="button" disabled={invalid} onClick={() => onSubmit(edits, action, entries)}>提交 TLS 到本地草稿</button>
      <button type="button" onClick={onCancel}>取消编辑 TLS</button>
    </div>
  </div>;
}
