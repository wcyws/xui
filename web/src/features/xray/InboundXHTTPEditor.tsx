import { useEffect, useMemo, useState } from 'react';
import { InboundXMUXFields, XHTTPField } from './InboundXMUXFields';
import { fieldEdits, fieldError, readXHTTPInbounds, readXHTTPObjects, submitXHTTPFields, xhttpGroups, xmuxFields,
  type FieldEdit, type XHTTPInbound } from './xhttpFields';

export function InboundXHTTPEditor({ inboundsText, disabled, onSubmit }: {
  inboundsText: string;
  disabled: boolean;
  onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readXHTTPInbounds(inboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [inboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [inboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) =>
    row.protocol === 'vless' && row.transport?.Kind === 'xhttp');
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readXHTTPObjects(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === inboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="入站XHTTP编辑器">
    <h3>入站XHTTP设置</h3>
    <p className="muted">选择已有VLESS/XHTTP 入站，提交到本地草稿后保存到中心。手动下发后应用。</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">无法编辑XHTTP设置： {inputs.error || shapeError} 已保留原始 JSON。</p> : null}
    {!inputs.error && available.length === 0 ? <p>本地草稿中没有VLESS/XHTTP 入站。</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>已有本地XHTTP 入站
        <select aria-label="已有本地XHTTP 入站" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">选择已有VLESS/XHTTP 入站</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol} · xhttp</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: inboundsText })}>编辑入站 XHTTP 设置</button>
    </> : null}
    {current ? <XHTTPForm inbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(xhttp, xmux) => {
        onSubmit(submitXHTTPFields(inboundsText, opened.index, xhttp, xmux));
        setOpened(null);
      }} /> : null}
  </section>;
}

function XHTTPForm({ inbound, onCancel, onSubmit }: {
  inbound: XHTTPInbound;
  onCancel: () => void;
  onSubmit: (xhttp: ReturnType<typeof fieldEdits>, xmux: ReturnType<typeof fieldEdits>) => void;
}) {
  const { xhttp, xmux } = readXHTTPObjects(inbound);
  const [edits, setEdits] = useState(() => fieldEdits(xhttp, xhttpGroups.flatMap((group) => group.fields)));
  const [xmuxEdits, setXMUXEdits] = useState(() => fieldEdits(xmux, xmuxFields));
  const invalid = xhttpGroups.flatMap((group) => group.fields).some((definition) => fieldError(definition, edits[definition.name])) ||
    xmuxFields.some((definition) => fieldError(definition, xmuxEdits[definition.name]));
  const change = (name: string, edit: FieldEdit) => setEdits((current) => ({ ...current, [name]: edit }));
  const fields = (group: typeof xhttpGroups[number]) => <div className="xhttp-fields">{group.fields.map((definition) =>
    <XHTTPField key={definition.name} definition={definition} original={xhttp} edit={edits[definition.name]}
      onChange={(edit) => change(definition.name, edit)} />)}</div>;
  return <div role="dialog" aria-label="编辑入站 XHTTP 设置" className="inbound-xhttp-form">
    <dl className="kv"><dt>ID（只读）</dt><dd className="mono">{inbound.id}</dd>
      <dt>标签（只读）</dt><dd>{inbound.tag}</dd><dt>协议（只读）</dt><dd>{inbound.protocol}</dd>
      <dt>传输方式（只读）</dt><dd>{String(inbound.transport.Kind)}</dd></dl>
    <p className="muted">保留原值不会写入，设置会写入输入值，取消设置仅移除此字段。后端校验组合，切换模式或混淆、折叠分组均会保留其他值。</p>
    {fields(xhttpGroups[0])}
    <details className="xhttp-group"><summary>XHTTP 高级字段</summary>
      {xhttpGroups.slice(1).map((group) => <details className="xhttp-group" key={group.title}>
        <summary>{group.title}</summary>{fields(group)}
      </details>)}
      <InboundXMUXFields original={xmux} edits={xmuxEdits}
        onChange={(name, edit) => setXMUXEdits((current) => ({ ...current, [name]: edit }))} />
    </details>
    <div className="draft-actions">
      <button type="button" disabled={invalid} onClick={() => onSubmit(edits, xmuxEdits)}>提交 XHTTP 到本地草稿</button>
      <button type="button" onClick={onCancel}>取消编辑 XHTTP</button>
    </div>
  </div>;
}
