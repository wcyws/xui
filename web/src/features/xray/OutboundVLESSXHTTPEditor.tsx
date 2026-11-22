import { OutboundVLESSXHTTPDownloadFields } from './OutboundVLESSXHTTPDownloadFields';
import { downloadEdit, downloadInvalid, type DownloadEdit } from './outboundVLESSXHTTPDownloadFields';
import { Fragment, useEffect, useMemo, useState } from 'react';
import { InboundXMUXFields, XHTTPField } from './InboundXMUXFields';
import { fieldEdits, fieldError, originalValue, xmuxFields, type FieldEdit, type FieldEdits } from './xhttpFields';
import { outboundXHTTPGroups, readVLESSXHTTPObjects, readVLESSXHTTPOutbounds, submitVLESSXHTTPFields } from './outboundVLESSXHTTPFields';
import { isObject, type ProxyOutbound } from './outboundProxyFields';

export function OutboundVLESSXHTTPEditor({ outboundsText, disabled, onSubmit }: {
  outboundsText: string;
  disabled: boolean;
  onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readVLESSXHTTPOutbounds(outboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [outboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [outboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) =>
    row.protocol === 'vless' && isObject(row.vless) && isObject(row.vless.transport) && row.vless.transport.Kind === 'xhttp');
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readVLESSXHTTPObjects(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === outboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="出站VLESS XHTTP编辑器">
    <h3>出站VLESS XHTTP设置</h3>
    <p className="muted">选择已有普通 VLESS/XHTTP 出站，提交到本地草稿后保存到中心。手动下发后应用。</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">无法编辑VLESS XHTTP设置： {inputs.error || shapeError} 已保留原始 JSON。</p> : null}
    {!inputs.error && available.length === 0 ? <p>本地草稿中没有VLESS/XHTTP 出站。</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>已有本地VLESS XHTTP 出站
        <select aria-label="已有本地VLESS XHTTP 出站" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">选择已有VLESS/XHTTP 出站</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol} · xhttp</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>编辑出站 VLESS XHTTP 设置</button>
    </> : null}
    {current ? <VLESSXHTTPForm outbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(edits, xmux, download) => { onSubmit(submitVLESSXHTTPFields(outboundsText, opened.index, edits, xmux, download)); setOpened(null); }} /> : null}
  </section>;
}

function VLESSXHTTPForm({ outbound, onCancel, onSubmit }: {
  outbound: ProxyOutbound;
  onCancel: () => void;
  onSubmit: (edits: FieldEdits, xmux: FieldEdits, download: DownloadEdit) => void;
}) {
  const { transport, security, xhttp, xmux } = readVLESSXHTTPObjects(outbound);
  const [edits, setEdits] = useState(() => fieldEdits(xhttp, outboundXHTTPGroups.flatMap((group) => group.fields)));
  const [xmuxEdits, setXMUXEdits] = useState(() => fieldEdits(xmux, xmuxFields));
  const [download, setDownload] = useState(() => downloadEdit(outbound.vless as Record<string,unknown>));
  const invalid = downloadInvalid(download) || outboundXHTTPGroups.flatMap((group) => group.fields).some((definition) => fieldError(definition, edits[definition.name])) ||
    xmuxFields.some((definition) => fieldError(definition, xmuxEdits[definition.name]));
  const change = (name: string, edit: FieldEdit) => setEdits((current) => ({ ...current, [name]: edit }));
  const fields = (group: typeof outboundXHTTPGroups[number]) => <div className="xhttp-fields">{group.fields.map((definition) =>
    <XHTTPField key={definition.name} definition={definition} original={xhttp} edit={edits[definition.name]}
      onChange={(edit) => change(definition.name, edit)} />)}</div>;
  return <div role="dialog" aria-label="编辑出站 VLESS XHTTP 设置" className="inbound-xhttp-form">
    <dl className="kv">{['id', 'tag', 'protocol'].map((name) => <Fragment key={name}>
      <dt>{name} （只读）</dt><dd className="mono">{originalValue(outbound, name)}</dd></Fragment>)}
      <dt>传输类型（只读）</dt><dd className="mono">{originalValue(transport, 'Kind')}</dd>
      <dt>安全类型（只读）</dt><dd className="mono">{originalValue(security, 'Kind')}</dd>
    </dl>
    <p className="muted">保留原值不会写入，设置会写入输入值，取消设置仅移除此字段。后端校验组合，切换模式或混淆、折叠分组均会保留其他值。</p>
    {fields(outboundXHTTPGroups[0])}
    <details className="xhttp-group"><summary>XHTTP 高级字段</summary>
      {outboundXHTTPGroups.slice(1).map((group) => <details className="xhttp-group" key={group.title}>
        <summary>{group.title}</summary>{fields(group)}
      </details>)}
      <InboundXMUXFields side="outbound" original={xmux} edits={xmuxEdits}
        onChange={(name, edit) => setXMUXEdits((current) => ({ ...current, [name]: edit }))} />
    </details>
    <OutboundVLESSXHTTPDownloadFields endpoint={outbound.vless as Record<string,unknown>} edit={download} onChange={setDownload} />
    <div className="draft-actions">
      <button type="button" disabled={invalid} onClick={() => onSubmit(edits, xmuxEdits, download)}>提交 VLESS XHTTP 到本地草稿</button>
      <button type="button" onClick={onCancel}>取消编辑 VLESS XHTTP</button>
    </div>
  </div>;
}
