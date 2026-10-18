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
  return <section className="inbound-xhttp" aria-label="Outbound Sockopt editor">
    <h3>Outbound Sockopt fields</h3>
    <p className="muted">Select an existing Freedom/VLESS/Hysteria2/SOCKS5/HTTP/WireGuard outbound in this local Draft. Submit locally, then Save Draft centrally and use explicit Push to apply. Saving and compiling do not guarantee every socket option takes effect on every platform or UDP tunnel. HTTP remains TCP only.</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">Cannot edit Sockopt fields: {inputs.error || shapeError} Original JSON is kept.</p> : null}
    {!inputs.error && available.length === 0 ? <p>No existing Freedom/VLESS/Hysteria2/SOCKS5/HTTP/WireGuard outbounds in the local Draft.</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>Existing local Sockopt outbound
        <select aria-label="Existing local Sockopt outbound" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">Select an existing Freedom/VLESS/Hysteria2/SOCKS5/HTTP/WireGuard outbound</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>Edit outbound Sockopt fields</button>
    </> : null}
    {current ? <SockoptFields source={inputs.rows[opened.index]} label="Edit outbound Sockopt fields" onCancel={() => setOpened(null)}
      onSubmit={(...edits) => { onSubmit(submitOutboundSockoptFields(outboundsText, opened.index, ...edits)); setOpened(null); }} >
      <dl className="kv">{['id', 'tag', 'protocol', 'send_through', 'dependency_outbound_id'].map((name) => <div key={name}><dt>{name} (read-only)</dt><dd><code>{originalValue(inputs.rows[opened.index], name)}</code></dd></div>)}
        {['vless', 'hysteria2'].includes(inputs.rows[opened.index].protocol) ? <>
          <dt>transport (read-only)</dt><dd><code>{outboundHysteriaTLSReadOnly(inputs.rows[opened.index], [inputs.rows[opened.index].protocol, 'transport', 'Kind'])}</code></dd>
          <dt>security (read-only)</dt><dd><code>{outboundHysteriaTLSReadOnly(inputs.rows[opened.index], [inputs.rows[opened.index].protocol, 'security', 'Kind'])}</code></dd>
        </> : null}</dl>
    </SockoptFields> : null}
  </section>;
}
