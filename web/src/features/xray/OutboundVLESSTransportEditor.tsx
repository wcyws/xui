import { useEffect, useMemo, useState } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { fieldEdits, fieldError, type FieldEdit, type FieldEdits } from './xhttpFields';
import { readVLESSTransportOutbounds, readVLESSTransportObject, submitVLESSTransportFields } from './outboundVLESSTransportFields';
import { isObject, type ProxyOutbound } from './outboundProxyFields';

export function OutboundVLESSTransportEditor({ outboundsText, disabled, onSubmit }: {
  outboundsText: string;
  disabled: boolean;
  onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readVLESSTransportOutbounds(outboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [outboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [outboundsText, disabled]);
  const available = inputs.rows.flatMap((row, index) =>
    row.protocol === 'vless' && isObject(row.vless) && isObject(row.vless.transport) &&
    (row.vless.transport.Kind === 'ws' || row.vless.transport.Kind === 'grpc')
      ? [{ row, index, kind: row.vless.transport.Kind }] : []);
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readVLESSTransportObject(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === outboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="出站VLESS WebSocket 和 gRPC编辑器">
    <h3>出站VLESS WebSocket / gRPC设置</h3>
    <p className="muted">选择已有普通 VLESS WebSocket 或 gRPC 出站，提交到本地草稿后保存到中心。手动下发后应用。</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">无法编辑VLESS 传输设置： {inputs.error || shapeError} 已保留原始 JSON。</p> : null}
    {!inputs.error && available.length === 0 ? <p>本地草稿中没有普通 VLESS WebSocket 或 gRPC 出站。</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>已有本地VLESS WebSocket 或 gRPC 出站
        <select aria-label="已有本地VLESS WebSocket 或 gRPC 出站" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">选择已有普通 VLESS WebSocket 或 gRPC 出站</option>
          {available.map(({ row, index, kind }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol} · {kind}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>编辑出站 VLESS 传输 设置</button>
    </> : null}
    {current ? <TransportForm outbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(edits) => {
        onSubmit(submitVLESSTransportFields(outboundsText, opened.index, edits));
        setOpened(null);
      }} /> : null}
  </section>;
}

function TransportForm({ outbound, onCancel, onSubmit }: {
  outbound: ProxyOutbound;
  onCancel: () => void;
  onSubmit: (edits: FieldEdits) => void;
}) {
  const { kind, value, fields, security } = readVLESSTransportObject(outbound);
  const [edits, setEdits] = useState(() => fieldEdits(value, [...fields.common, ...fields.advanced]));
  const invalid = [...fields.common, ...fields.advanced].some((definition) => fieldError(definition, edits[definition.name]));
  const change = (name: string, edit: FieldEdit) => setEdits((current) => ({ ...current, [name]: edit }));
  const group = (definitions: typeof fields.common) => <div className="xhttp-fields">{definitions.map((definition) =>
    <XHTTPField key={definition.name} definition={definition} original={value} edit={edits[definition.name]}
      onChange={(edit) => change(definition.name, edit)} />)}</div>;
  return <div role="dialog" aria-label="编辑出站 VLESS 传输 设置" className="inbound-xhttp-form">
    <dl className="kv"><dt>ID（只读）</dt><dd className="mono">{outbound.id}</dd>
      <dt>标签（只读）</dt><dd>{outbound.tag}</dd><dt>协议（只读）</dt><dd>{outbound.protocol}</dd>
      <dt>传输类型（只读）</dt><dd>{kind}</dd>
      <dt>安全类型（只读）</dt><dd>{String(security.Kind)}</dd></dl>
    <p className="muted">保留原值不会写入，设置会写入输入值，取消设置仅移除此字段。后端校验组合，折叠高级设置会保留编辑内容。</p>
    {group(fields.common)}
    <details className="xhttp-group"><summary>高级 {kind === 'ws' ? 'WebSocket' : 'gRPC'} 字段</summary>
      {group(fields.advanced)}
    </details>
    <div className="draft-actions">
      <button type="button" disabled={invalid} onClick={() => onSubmit(edits)}>提交 VLESS 传输 到本地草稿</button>
      <button type="button" onClick={onCancel}>取消编辑 VLESS 传输</button>
    </div>
  </div>;
}
