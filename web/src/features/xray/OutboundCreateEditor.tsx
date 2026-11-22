import { useEffect, useMemo, useState } from 'react';
import { readProxyOutbounds } from './outboundProxyFields';
import { appendOutbound, outboundCreateProtocols, type OutboundCreateProtocol } from './outboundCreateFields';
import { outboundTransportArms, type OutboundCombination } from './outboundBasicFields';

function CreateForm({ onCancel, onSubmit }: {
  onCancel: () => void; onSubmit: (protocol: OutboundCreateProtocol, tag: string, combination?: OutboundCombination) => void;
}) {
  const [protocol, setProtocol] = useState<OutboundCreateProtocol | ''>('');
  const [tag, setTag] = useState('');
  const [transport, setTransport] = useState<OutboundCombination['transport'] | ''>('');
  const [security, setSecurity] = useState<OutboundCombination['security'] | ''>('');
  const vless = protocol === 'vless';
  const incompatible = vless && transport === 'ws' && security === 'reality';
  return <div role="dialog" aria-label="添加出站" className="inbound-xhttp-form">
    <label>协议<select aria-label="新出站协议" value={protocol}
      onChange={(event) => setProtocol(event.target.value as OutboundCreateProtocol | '')}>
      <option value="">请选择协议</option>
      {outboundCreateProtocols.map(({ value, label }) => <option key={value} value={value}>{label}</option>)}
    </select></label>
    <label>标签<input aria-label="新出站标签" value={tag} onChange={(event) => setTag(event.target.value)} /></label>
    {vless ? <>
      <label>传输方式<select aria-label="新 VLESS 传输方式" value={transport}
        onChange={(event) => setTransport(event.target.value as typeof transport)}>
        <option value="">请选择传输方式</option>
        {Object.entries(outboundTransportArms).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
      </select></label>
      <label>安全设置<select aria-label="新 VLESS 安全方式" value={security}
        onChange={(event) => setSecurity(event.target.value as typeof security)}>
        <option value="">请选择安全方式</option>
        <option value="none">无</option><option value="tls">TLS</option><option value="reality">REALITY</option>
      </select></label>
      <p className="muted">这是尚未保存的普通远端上游。请先在表单中补全连接和参数，再编译。远端认证 ID 须单独填写，与本地出站 ID、入站客户端身份及内部中转凭据分开。</p>
      {incompatible ? <p role="alert" className="draft-edit-error">WebSocket 与 REALITY 不兼容，请更换传输或安全方式。</p> : null}
    </> : null}
    <div className="draft-actions">
      <button type="button" disabled={protocol === '' || tag === '' || (vless && (transport === '' || security === '' || incompatible))}
        onClick={() => { if (protocol !== '') onSubmit(protocol, tag,
          vless && transport !== '' && security !== '' ? { transport, security } : undefined); }}>将出站加入本地草稿</button>
      <button type="button" onClick={onCancel}>取消创建出站</button>
    </div>
  </div>;
}

export function OutboundCreateEditor({ outboundsText, disabled, onSubmit }: {
  outboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [opened, setOpened] = useState<string | null>(null);
  const error = useMemo(() => {
    try { readProxyOutbounds(outboundsText); return null; }
    catch (cause) { return cause instanceof Error ? cause.message : String(cause); }
  }, [outboundsText]);
  useEffect(() => { setOpened(null); }, [outboundsText, disabled]);
  return <section className="inbound-xhttp" aria-label="创建出站">
    <h3>添加出站</h3>
    <p className="muted">先添加到本地草稿，选择新出站并补全协议字段，再保存。入站路由仍保留；编译可预览已保存值，手动下发才能应用。</p>
    {error ? <p role="alert" className="draft-edit-error">无法添加出站： {error} 已保留原始 JSON。</p> : null}
    <button type="button" disabled={disabled || !!error} onClick={() => setOpened(outboundsText)}>添加出站</button>
    {opened !== null && opened === outboundsText && !disabled && !error ? <CreateForm onCancel={() => setOpened(null)}
      onSubmit={(protocol, tag, combination) => { onSubmit(appendOutbound(outboundsText, protocol, tag, combination)); setOpened(null); }} /> : null}
  </section>;
}
