import { Fragment, useEffect, useMemo, useState } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { fieldEdits, fieldError, originalValue, type FieldEdit, type FieldEdits } from './xhttpFields';
import { proxyAuthFields, proxyUpstreamFields, readProxyObject, readProxyOutbounds, submitProxyFields, type ProxyOutbound } from './outboundProxyFields';

export function OutboundProxyEditor({ outboundsText, disabled, onSubmit }: {
  outboundsText: string;
  disabled: boolean;
  onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readProxyOutbounds(outboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [outboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [outboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) => row.protocol === 'socks' || row.protocol === 'http');
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readProxyObject(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === outboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="出站SOCKS5 和 HTTP编辑器">
    <h3>出站SOCKS5 / HTTP设置</h3>
    <p className="muted">选择已有SOCKS5 或 HTTP 出站，提交到本地草稿后保存到中心。手动下发后应用。</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">无法编辑代理设置： {inputs.error || shapeError} 已保留原始 JSON。</p> : null}
    {!inputs.error && available.length === 0 ? <p>本地草稿中没有SOCKS5 或 HTTP 出站。</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>已有本地SOCKS5 或 HTTP 出站
        <select aria-label="已有本地SOCKS5 或 HTTP 出站" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">选择已有SOCKS5 或 HTTP 出站</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>编辑出站 代理 设置</button>
    </> : null}
    {current ? <ProxyForm outbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(edits) => { onSubmit(submitProxyFields(outboundsText, opened.index, edits)); setOpened(null); }} /> : null}
  </section>;
}

function ProxyForm({ outbound, onCancel, onSubmit }: {
  outbound: ProxyOutbound;
  onCancel: () => void;
  onSubmit: (edits: FieldEdits) => void;
}) {
  const value = readProxyObject(outbound);
  const [edits, setEdits] = useState(() => fieldEdits(value, [...proxyUpstreamFields, ...proxyAuthFields]));
  const invalid = [...proxyUpstreamFields, ...proxyAuthFields].some((definition) => fieldError(definition, edits[definition.name]));
  const change = (name: string, edit: FieldEdit) => setEdits((current) => ({ ...current, [name]: edit }));
  const group = (definitions: typeof proxyUpstreamFields) => <div className="xhttp-fields">{definitions.map((definition) =>
    <XHTTPField key={definition.name} definition={definition} original={value} edit={edits[definition.name]}
      onChange={(edit) => change(definition.name, edit)} />)}</div>;
  return <div role="dialog" aria-label="编辑出站 代理 设置" className="inbound-xhttp-form">
    <dl className="kv">{['id', 'tag', 'protocol', 'send_through', 'dependency_outbound_id'].map((name) =>
      <Fragment key={name}><dt>{name} （只读）</dt><dd className="mono">{originalValue(outbound, name)}</dd></Fragment>)}</dl>
    <p className="muted">保留不会写入，设置会写入输入值，取消设置仅移除此字段。后端检查地址和成对的认证信息。</p>
    <h4>上游地址与端口</h4>
    {group(proxyUpstreamFields)}
    <details className="xhttp-group"><summary>上游认证和用户级别（可选）</summary>
      <p className="muted">用户名和密码供此上游代理使用，HTTP 仅支持 TCP。</p>
      {group(proxyAuthFields)}
    </details>
    <div className="draft-actions">
      <button type="button" disabled={invalid} onClick={() => onSubmit(edits)}>提交 代理 到本地草稿</button>
      <button type="button" onClick={onCancel}>取消编辑 代理</button>
    </div>
  </div>;
}
