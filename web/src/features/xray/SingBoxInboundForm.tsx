import { useState } from 'react';
import { stringify } from 'lossless-json';
import { Link } from 'react-router-dom';
import { appendInbound } from './inboundCreateFields';
import { appendOutbound } from './outboundCreateFields';
import { readProxyOutbounds } from './outboundProxyFields';
import { readXHTTPInbounds } from './xhttpFields';

export function SingBoxInboundForm({ inboundsText, outboundsText, disabled, onChange }: {
  inboundsText: string;
  outboundsText: string;
  disabled: boolean;
  onChange: (inbounds: string, outbounds: string) => void;
}) {
  try {
    const inbounds = readXHTTPInbounds(inboundsText);
    const outbounds = readProxyOutbounds(outboundsText);
    const inbound = inbounds[0];
    const outbound = outbounds[0];
    if (inbounds.length > 1 || outbounds.length > 1 || (inbound && inbound.protocol !== 'vless') || (outbound && outbound.protocol !== 'freedom')) {
      return <p role="status">此草稿超出普通 VLESS TCP 表单的编辑范围。原配置仍可在高级 JSON 编辑中查看。</p>;
    }
    return <InboundFields key={`${inboundsText}\n${outboundsText}`} inbound={inbound} outbound={outbound} disabled={disabled}
      onSubmit={(tag, listen, port, outboundTag) => {
        const nextOutbounds = outbound ? [{ ...outbound, tag: outboundTag }] : readProxyOutbounds(appendOutbound('[]', 'freedom', outboundTag));
        const nextIn = inbound ?? readXHTTPInbounds(appendInbound('[]', { protocol: 'vless', tag, port, transport: 'raw', security: 'none', decryption: 'none', flow: '' }))[0];
        onChange(stringify([{ ...nextIn, tag, listen, port, default_outbound_id: nextOutbounds[0].id }], null, 2)!, stringify(nextOutbounds, null, 2)!);
      }} />;
  } catch {
    return <p role="alert">请先在“高级 JSON 编辑”中修正入站和出站配置。</p>;
  }
}

function InboundFields({ inbound, outbound, disabled, onSubmit }: {
  inbound: ReturnType<typeof readXHTTPInbounds>[number] | undefined;
  outbound: ReturnType<typeof readProxyOutbounds>[number] | undefined;
  disabled: boolean;
  onSubmit: (tag: string, listen: string, port: number, outboundTag: string) => void;
}) {
  const [tag, setTag] = useState(inbound?.tag ?? '');
  const [listen, setListen] = useState(typeof inbound?.listen === 'string' ? inbound.listen : '');
  const [port, setPort] = useState(inbound?.port == null ? '' : String(inbound.port));
  const [outboundTag, setOutboundTag] = useState(outbound?.tag ?? 'direct');
  const validPort = /^\d+$/.test(port) && Number(port) > 0 && Number(port) <= 65535;
  return <fieldset className="inbound-xhttp-form" disabled={disabled}>
    <legend>sing-box 普通 VLESS TCP</legend>
    <label>入站标签<input value={tag} onChange={event => setTag(event.target.value)} /></label>
    <label>监听 IP<input value={listen} onChange={event => setListen(event.target.value)} /></label>
    <label>监听端口<input inputMode="numeric" value={port} onChange={event => setPort(event.target.value)} /></label>
    <label>直接出站标签<input value={outboundTag} onChange={event => setOutboundTag(event.target.value)} /></label>
    {port && !validPort ? <p role="alert">监听端口须为 1 至 65535 的整数。</p> : null}
    <button type="button" disabled={!tag.trim() || !listen.trim() || !validPort || !outboundTag.trim()}
      onClick={() => onSubmit(tag.trim(), listen.trim(), Number(port), outboundTag.trim())}>更新本地草稿</button>
    <p className="muted">保存后，在<Link to="/clients">客户端</Link>为此节点的入站关联已有身份，再校验已保存草稿。</p>
  </fieldset>;
}
