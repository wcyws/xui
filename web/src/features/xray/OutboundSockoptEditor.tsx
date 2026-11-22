import { useEffect, useMemo, useState } from 'react';
import { originalValue } from './xhttpFields';
import { readOutboundSockoptObject, readSockoptOutbounds, submitOutboundSockoptFields } from './outboundSockoptFields';
import { outboundHysteriaTLSReadOnly } from './outboundHysteriaTLSFields';
import { SockoptFields } from './SockoptFields';

export function OutboundSockoptEditor({ outboundsText, disabled, onSubmit }: {
  outboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readSockoptOutbounds(outboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [outboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [outboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) => ['freedom', 'vless', 'hysteria2', 'socks', 'http', 'wireguard'].includes(row.protocol));
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readOutboundSockoptObject(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === outboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="出站Sockopt编辑器">
    <h3>出站Sockopt设置</h3>
    <p className="muted">选择已有 Freedom/VLESS/Hysteria2/SOCKS5/HTTP/WireGuard 出站。提交并保存后手动下发。套接字选项的实际效果由平台或 UDP 隧道决定，HTTP 仍仅支持 TCP。</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">无法编辑Sockopt设置： {inputs.error || shapeError} 已保留原始 JSON。</p> : null}
    {!inputs.error && available.length === 0 ? <p>本地草稿中没有Freedom/VLESS/Hysteria2/SOCKS5/HTTP/WireGuard 出站。</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>已有本地Sockopt 出站
        <select aria-label="已有本地Sockopt 出站" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">选择已有Freedom/VLESS/Hysteria2/SOCKS5/HTTP/WireGuard 出站</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>编辑出站 Sockopt 设置</button>
    </> : null}
    {current ? <SockoptFields source={inputs.rows[opened.index]} label="编辑出站 Sockopt 设置" onCancel={() => setOpened(null)}
      onSubmit={(...edits) => { onSubmit(submitOutboundSockoptFields(outboundsText, opened.index, ...edits)); setOpened(null); }} >
      <dl className="kv">{['id', 'tag', 'protocol', 'send_through', 'dependency_outbound_id'].map((name) => <div key={name}><dt>{name} （只读）</dt><dd><code>{originalValue(inputs.rows[opened.index], name)}</code></dd></div>)}
        {['vless', 'hysteria2'].includes(inputs.rows[opened.index].protocol) ? <>
          <dt>传输方式（只读）</dt><dd><code>{outboundHysteriaTLSReadOnly(inputs.rows[opened.index], [inputs.rows[opened.index].protocol, 'transport', 'Kind'])}</code></dd>
          <dt>安全方式（只读）</dt><dd><code>{outboundHysteriaTLSReadOnly(inputs.rows[opened.index], [inputs.rows[opened.index].protocol, 'security', 'Kind'])}</code></dd>
        </> : null}</dl>
    </SockoptFields> : null}
  </section>;
}
