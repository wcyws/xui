import { useState } from 'react';
import { isLosslessNumber, stringify } from 'lossless-json';
import { Link } from 'react-router-dom';
import { appendInbound } from './inboundCreateFields';
import { appendOutbound } from './outboundCreateFields';
import { readProxyOutbounds } from './outboundProxyFields';
import { readXHTTPInbounds } from './xhttpFields';

type TransportChoice = 'raw' | 'ws' | 'grpc';
type OrdinaryTransport = { kind: 'raw' } | { kind: 'ws'; path: string } | { kind: 'grpc'; serviceName: string };
const isObject = (value: unknown): value is Record<string, unknown> =>
  value !== null && typeof value === 'object' && !Array.isArray(value) && !isLosslessNumber(value);
const neutralNumber = (value: unknown) => value == null || value === 0 || (isLosslessNumber(value) && String(value) === '0');
// Keep the path literal in both the HTTP request target and the decoded URL.Path.
const validWSPath = (value: string) => value.startsWith('/') && !/[^A-Za-z0-9\/._~!$&'()*+,;=:@\[\]-]/.test(value);

function ordinaryTransport(inbound: ReturnType<typeof readXHTTPInbounds>[number] | undefined): OrdinaryTransport | null {
  if (!inbound) return { kind: 'raw' };
  const config = inbound.transport;
  if (!isObject(config) || (config.Kind !== 'raw' && config.Kind !== 'ws' && config.Kind !== 'grpc')) return null;
  const arm = config.Kind === 'raw' ? 'Raw' : config.Kind === 'ws' ? 'WS' : 'GRPC';
  if (Object.entries(config).some(([key, value]) =>
    key !== 'Kind' && key !== arm && (!['Raw', 'XHTTP', 'WS', 'GRPC', 'Hysteria'].includes(key) || value != null))) return null;
  const settings = config[arm];
  if (!isObject(settings)) return null;
  if (config.Kind === 'raw') {
    return Object.entries(settings).every(([key, value]) =>
      (key === 'AcceptProxyProtocol' || key === 'Header') && value == null) ? { kind: 'raw' } : null;
  }
  if (config.Kind === 'grpc') {
    if (Object.keys(settings).some(key => !['ServiceName', 'Authority', 'MultiMode', 'IdleTimeout', 'HealthCheckTimeout', 'PermitWithoutStream', 'InitialWindowsSize', 'UserAgent'].includes(key)) ||
        typeof settings.ServiceName !== 'string' ||
        (settings.Authority != null && settings.Authority !== '') ||
        (settings.MultiMode != null && settings.MultiMode !== false) ||
        !neutralNumber(settings.IdleTimeout) || !neutralNumber(settings.HealthCheckTimeout) ||
        (settings.PermitWithoutStream != null && settings.PermitWithoutStream !== false) ||
        !neutralNumber(settings.InitialWindowsSize) ||
        (settings.UserAgent != null && settings.UserAgent !== '')) return null;
    return { kind: 'grpc', serviceName: settings.ServiceName };
  }
  if (Object.keys(settings).some(key => !['Host', 'Path', 'Headers', 'AcceptProxyProtocol', 'HeartbeatPeriod'].includes(key)) ||
      (settings.Host != null && settings.Host !== '') ||
      (settings.Headers != null && (!isObject(settings.Headers) || Object.keys(settings.Headers).length !== 0)) ||
      (settings.AcceptProxyProtocol != null && settings.AcceptProxyProtocol !== false) ||
      !neutralNumber(settings.HeartbeatPeriod) ||
      typeof settings.Path !== 'string' || !validWSPath(settings.Path)) return null;
  return { kind: 'ws', path: settings.Path };
}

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
    const initialTransport = ordinaryTransport(inbound);
    if (inbounds.length > 1 || outbounds.length > 1 || (inbound && inbound.protocol !== 'vless') ||
        (outbound && outbound.protocol !== 'freedom') || initialTransport === null) {
      return <p role="status">此草稿超出普通 VLESS RAW / WebSocket / gRPC 表单的编辑范围。原配置仍可在高级 JSON 编辑中查看。</p>;
    }
    return <InboundFields key={`${inboundsText}\n${outboundsText}`} inbound={inbound} outbound={outbound} initialTransport={initialTransport} disabled={disabled}
      onSubmit={(tag, listen, port, outboundTag, kind, path, serviceName) => {
        const nextOutbounds = outbound ? [{ ...outbound, tag: outboundTag }] : readProxyOutbounds(appendOutbound('[]', 'freedom', outboundTag));
        const nextIn = inbound ?? readXHTTPInbounds(appendInbound('[]', { protocol: 'vless', tag, port, transport: kind, security: 'none', decryption: 'none', flow: '' }))[0];
        const baseTransport = nextIn.transport.Kind === kind ? nextIn.transport :
          kind === 'raw' ? { Kind: 'raw', Raw: {} } : kind === 'ws' ? { Kind: 'ws', WS: {} } : { Kind: 'grpc', GRPC: {} };
        const transport = kind === 'raw' ? baseTransport : kind === 'ws'
          ? { ...baseTransport, WS: { ...baseTransport.WS as Record<string, unknown>, Path: path } }
          : { ...baseTransport, GRPC: { ...baseTransport.GRPC as Record<string, unknown>, ServiceName: serviceName } };
        const nextInbound = { ...nextIn, tag, listen, port, transport,
          ...(!inbound || !outbound ? { default_outbound_id: nextOutbounds[0].id } : {}) };
        onChange(stringify([nextInbound], null, 2)!, stringify(nextOutbounds, null, 2)!);
      }} />;
  } catch {
    return <p role="alert">请先在“高级 JSON 编辑”中修正入站和出站配置。</p>;
  }
}

function InboundFields({ inbound, outbound, initialTransport, disabled, onSubmit }: {
  inbound: ReturnType<typeof readXHTTPInbounds>[number] | undefined;
  outbound: ReturnType<typeof readProxyOutbounds>[number] | undefined;
  initialTransport: OrdinaryTransport;
  disabled: boolean;
  onSubmit: (tag: string, listen: string, port: number, outboundTag: string, kind: TransportChoice, path: string, serviceName: string) => void;
}) {
  const [tag, setTag] = useState(inbound?.tag ?? '');
  const [listen, setListen] = useState(typeof inbound?.listen === 'string' ? inbound.listen : '');
  const [port, setPort] = useState(inbound?.port == null ? '' : String(inbound.port));
  const [outboundTag, setOutboundTag] = useState(outbound?.tag ?? 'direct');
  const [kind, setKind] = useState<TransportChoice>(initialTransport.kind);
  const [path, setPath] = useState(initialTransport.kind === 'ws' ? initialTransport.path : '/');
  const [serviceName, setServiceName] = useState(initialTransport.kind === 'grpc' ? initialTransport.serviceName : '');
  const validPort = /^\d+$/.test(port) && Number(port) > 0 && Number(port) <= 65535;
  const validPath = kind !== 'ws' || validWSPath(path);
  return <fieldset className="inbound-xhttp-form" disabled={disabled}>
    <legend>sing-box 普通 VLESS</legend>
    <label>入站标签<input value={tag} onChange={event => setTag(event.target.value)} /></label>
    <label>监听 IP<input value={listen} onChange={event => setListen(event.target.value)} /></label>
    <label>监听端口<input inputMode="numeric" value={port} onChange={event => setPort(event.target.value)} /></label>
    <label>传输方式<select value={kind} onChange={event => setKind(event.target.value as TransportChoice)}><option value="raw">RAW（TCP）</option><option value="ws">WebSocket</option><option value="grpc">gRPC</option></select></label>
    {kind === 'ws' ? <label>WebSocket 路径<input value={path} onChange={event => setPath(event.target.value)} /></label> : null}
    {kind === 'grpc' ? <label>gRPC 服务名<input value={serviceName} onChange={event => setServiceName(event.target.value)} /></label> : null}
    <label>直接出站标签<input value={outboundTag} onChange={event => setOutboundTag(event.target.value)} /></label>
    {port && !validPort ? <p role="alert">监听端口须为 1 至 65535 的整数。</p> : null}
    {!validPath ? <p role="alert">WebSocket 须填写以 / 开头的普通路径，不含查询、片段或需编码的字符。</p> : null}
    <button type="button" disabled={!tag.trim() || !listen.trim() || !validPort || !outboundTag.trim() || !validPath}
      onClick={() => onSubmit(tag.trim(), listen.trim(), Number(port), outboundTag.trim(), kind, path, serviceName)}>更新本地草稿</button>
    <p className="muted">保存后，在<Link to="/clients">客户端</Link>为此节点的入站关联已有身份，再校验已保存草稿。</p>
  </fieldset>;
}
