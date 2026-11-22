import { useEffect, useMemo, useState } from 'react';
import { originalValue } from './xhttpFields';
import { readSockoptInbounds, readSockoptObject, submitSockoptFields } from './sockoptFields';
import { SockoptFields } from './SockoptFields';

export function InboundSockoptEditor({ inboundsText, disabled, onSubmit }: {
  inboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readSockoptInbounds(inboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [inboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [inboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) => ['vless', 'hysteria2'].includes(row.protocol));
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readSockoptObject(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === inboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="入站Sockopt编辑器">
    <h3>入站Sockopt设置</h3>
    <p className="muted">选择已有VLESS/Hysteria2 入站，提交到本地草稿后保存到中心。手动下发后应用。</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">无法编辑Sockopt设置： {inputs.error || shapeError} 已保留原始 JSON。</p> : null}
    {!inputs.error && available.length === 0 ? <p>本地草稿中没有VLESS/Hysteria2 入站。</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>已有本地Sockopt 入站
        <select aria-label="已有本地Sockopt 入站" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">选择已有VLESS/Hysteria2 入站</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: inboundsText })}>编辑入站 Sockopt 设置</button>
    </> : null}
    {current ? <SockoptFields source={inputs.rows[opened.index]} label="编辑入站 Sockopt 设置" onCancel={() => setOpened(null)}
      onSubmit={(...edits) => { onSubmit(submitSockoptFields(inboundsText, opened.index, ...edits)); setOpened(null); }} >
      <dl className="kv"><dt>ID（只读）</dt><dd className="mono">{inputs.rows[opened.index].id}</dd><dt>标签（只读）</dt><dd>{inputs.rows[opened.index].tag}</dd>
        <dt>协议（只读）</dt><dd>{inputs.rows[opened.index].protocol}</dd>
        <dt>传输方式（只读）</dt><dd><code>{inputs.rows[opened.index].transport ? originalValue(inputs.rows[opened.index].transport!, 'Kind') : 'absent'}</code></dd>
        <dt>安全方式（只读）</dt><dd><code>{inputs.rows[opened.index].security ? originalValue(inputs.rows[opened.index].security!, 'Kind') : 'absent'}</code></dd></dl>
    </SockoptFields> : null}
  </section>;
}
