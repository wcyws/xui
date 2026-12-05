import { useEffect, useMemo, useState } from 'react';
import { readXHTTPInbounds } from './xhttpFields';
import { availableTag, suggestedInboundPort } from './inboundSuggestions';
import { appendInbound, type InboundCreation, type VLESSSecurity, type VLESSTransport } from './inboundCreateFields';

function CreateForm({ inbounds, apiAddress, onCancel, onSubmit }: {
  inbounds: ReturnType<typeof readXHTTPInbounds>; apiAddress?: string;
  onCancel: () => void; onSubmit: (input: InboundCreation) => void;
}) {
  const [protocol, setProtocol] = useState<'vless' | 'hysteria2' | ''>('');
  const [tagEdit, setTag] = useState<string | null>(null);
  const tag = tagEdit ?? availableTag(protocol && protocol + '-in', inbounds.map(row => row.tag));
  const [port, setPort] = useState(() => suggestedInboundPort(inbounds.map(row => ({ port: row.port })), undefined, apiAddress));
  const [transport, setTransport] = useState<VLESSTransport | ''>('');
  const [security, setSecurity] = useState<VLESSSecurity | ''>('');
  const [decryption, setDecryption] = useState('');
  const [flow, setFlow] = useState('');
  const portValid = /^\d+$/.test(port) && Number(port) >= 1 && Number(port) <= 65535;
  const incompatible = transport === 'ws' && security === 'reality';
  const valid = protocol !== '' && tag !== '' && portValid &&
    (protocol === 'hysteria2' || (transport !== '' && security !== '' && decryption !== '' && !incompatible));
  return <div role="dialog" aria-label="添加入站" className="inbound-xhttp-form">
    <label>协议<select aria-label="新入站协议" value={protocol}
      onChange={(event) => setProtocol(event.target.value as typeof protocol)}>
      <option value="">请选择协议</option><option value="vless">VLESS</option><option value="hysteria2">Hysteria2</option>
    </select></label>
    <label>标签<input aria-label="新入站标签" placeholder="例如 vless-in" value={tag} onChange={(event) => setTag(event.target.value)} /></label>
    <label>端口<input aria-label="新入站端口" inputMode="numeric" placeholder="例如 8443" value={port} onChange={(event) => setPort(event.target.value)} /></label>
    <p className="muted">端口参考本地草稿，节点实际监听需另行核对。</p>
    {port !== '' && !portValid ? <p role="alert" className="draft-edit-error">端口必须是 1 至 65535 的整数。</p> : null}
    {protocol === 'vless' ? <>
      <label>传输方式<select aria-label="新入站传输方式" value={transport}
        onChange={(event) => setTransport(event.target.value as typeof transport)}>
        <option value="">请选择传输方式</option><option value="raw">RAW</option><option value="xhttp">XHTTP</option>
        <option value="ws">WebSocket</option><option value="grpc">gRPC</option>
      </select></label>
      <label>安全设置<select aria-label="新入站安全设置" value={security}
        onChange={(event) => setSecurity(event.target.value as typeof security)}>
        <option value="">请选择安全方式</option><option value="none">无</option><option value="tls">TLS</option><option value="reality">REALITY</option>
      </select></label>
      {incompatible ? <p role="alert" className="draft-edit-error">WebSocket 不支持 REALITY。请选择其他传输或安全方式。</p> : null}
      <label>VLESS 解密参数<input aria-label="新入站解密参数" value={decryption} onChange={(event) => setDecryption(event.target.value)} /></label>
      <p className="muted">填写协议解密值，例如 none。该值与安全配置、客户端身份分别设置。</p>
      <label>VLESS 流控（可选）<input aria-label="新入站流控" value={flow} onChange={(event) => setFlow(event.target.value)} /></label>
      <p className="muted">流控留空会省略此字段。当前内核支持 xtls-rprx-vision，编译后仍需实际验证网络兼容性。</p>
    </> : protocol === 'hysteria2' ? <p>固定使用 Hysteria2 版本 2、Hysteria 传输版本 2 和 TLS。</p> : null}
    <div className="draft-actions">
      <button type="button" disabled={!valid} onClick={() => {
        if (!valid) return;
        if (protocol === 'hysteria2') onSubmit({ protocol, tag, port: Number(port) });
        else if (transport !== '' && security !== '') onSubmit({ protocol, tag, port: Number(port), transport, security, decryption, flow });
      }}>将入站加入本地草稿</button>
      <button type="button" onClick={onCancel}>取消创建入站</button>
    </div>
  </div>;
}

export function InboundCreateEditor({ inboundsText, apiAddress, disabled, onSubmit }: {
  inboundsText: string; apiAddress?: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [opened, setOpened] = useState<string | null>(null);
  const { inbounds, error } = useMemo(() => {
    try { return { inbounds: readXHTTPInbounds(inboundsText), error: null }; }
    catch (cause) { return { inbounds: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [inboundsText]);
  useEffect(() => { setOpened(null); }, [inboundsText, disabled]);
  return <section className="inbound-xhttp" aria-label="创建入站">
    <h3>添加入站</h3>
    <p className="muted">先在本地添加入站，通过基础、传输、安全和高级表单补全设置，再保存草稿。监听地址与默认出站在基础设置中填写。保存后，到客户端页将已有身份绑定到此节点和新入站，再返回编译并手动下发。</p>
    {error ? <p role="alert" className="draft-edit-error">无法添加入站： {error} 已保留原始 JSON。</p> : null}
    <button type="button" disabled={disabled || !!error} onClick={() => setOpened(inboundsText)}>添加入站</button>
    {opened !== null && opened === inboundsText && !disabled && !error ? <CreateForm inbounds={inbounds} apiAddress={apiAddress} onCancel={() => setOpened(null)}
      onSubmit={(input) => { onSubmit(appendInbound(inboundsText, input)); setOpened(null); }} /> : null}
  </section>;
}
