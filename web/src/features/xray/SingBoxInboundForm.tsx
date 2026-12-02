import { useState } from 'react';
import { isLosslessNumber, stringify } from 'lossless-json';
import { Link } from 'react-router-dom';
import { appendInbound } from './inboundCreateFields';
import { appendOutbound } from './outboundCreateFields';
import { readProxyOutbounds } from './outboundProxyFields';
import { certificateFields, tlsFields } from './tlsFields';
import { readXHTTPInbounds, type FieldDefinition } from './xhttpFields';

import type { EditorTab } from './EditorTabs';

type FormSections = { activeTab?: EditorTab; firstPort?: string; canSubmit?: boolean };
type TransportChoice = 'raw' | 'ws' | 'grpc';
type ProtocolChoice = 'vless' | 'hysteria2';
type OrdinaryTransport = { kind: 'raw' } | { kind: 'ws'; path: string } | { kind: 'grpc'; serviceName: string } | { kind: 'hysteria' };
type OrdinarySecurity = { kind: 'none' } | { kind: 'tls'; certificatePath: string; keyPath: string };
const isObject = (value: unknown): value is Record<string, unknown> =>
  value !== null && typeof value === 'object' && !Array.isArray(value) && !isLosslessNumber(value);
const numberEquals = (value: unknown, expected: number) => value === expected || (isLosslessNumber(value) && String(value) === String(expected));
const neutralNumber = (value: unknown) => value == null || numberEquals(value, 0);
const emptyList = (value: unknown) => value == null || (Array.isArray(value) && value.length === 0);
// Keep the path literal in both the HTTP request target and the decoded URL.Path.
const validWSPath = (value: string) => value.startsWith('/') && !/[^A-Za-z0-9\/._~!$&'()*+,;=:@\[\]-]/.test(value);
const absoluteNodePath = (value: string) => value.startsWith('/');
const directDomainStrategies = [
  ['', '默认（节点系统解析，原行为）'],
  ['ipv4_only', '仅 IPv4（查询 A）'],
  ['ipv6_only', '仅 IPv6（查询 AAAA）'],
  ['prefer_ipv4', '优先 IPv4（查询两族）'],
  ['prefer_ipv6', '优先 IPv6（查询两族）'],
] as const;

function editableDomainStrategy(outbound: ReturnType<typeof readProxyOutbounds>[number] | undefined): string | null {
  if (!outbound) return '';
  if (!isObject(outbound.freedom)) return null;
  const strategy = outbound.freedom.domain_strategy;
  if (strategy === undefined) return '';
  return typeof strategy === 'string' ? strategy : null;
}

function neutralTLSField(value: unknown, field: FieldDefinition | undefined): boolean {
  switch (field?.kind) {
    case 'string': return value == null || value === '';
    case 'boolean': return value == null || value === false;
    case 'strings': return value == null || (Array.isArray(value) && value.length === 0);
    case 'uint64': return neutralNumber(value);
    default: return false;
  }
}

function ordinarySecurity(inbound: ReturnType<typeof readXHTTPInbounds>[number] | undefined): OrdinarySecurity | null {
  if (!inbound) return { kind: 'none' };
  const config = inbound.security;
  if (!isObject(config) || (config.Kind !== 'none' && config.Kind !== 'tls') || config.Reality != null ||
      Object.keys(config).some(key => !['Kind', 'TLS', 'Reality'].includes(key))) return null;
  if (config.Kind === 'none') return config.TLS == null ? { kind: 'none' } : null;
  const tls = config.TLS;
  if (!isObject(tls) || !Array.isArray(tls.Certificates) || tls.Certificates.length !== 1 ||
      Object.entries(tls).some(([key, value]) => key === 'ServerName' ? value != null && typeof value !== 'string' :
        key !== 'Certificates' && !neutralTLSField(value, tlsFields.find(field => field.name === key)))) return null;
  const cert = tls.Certificates[0];
  if (!isObject(cert) || typeof cert.certificateFile !== 'string' || !absoluteNodePath(cert.certificateFile) ||
      typeof cert.keyFile !== 'string' || !absoluteNodePath(cert.keyFile) ||
      (cert.usage != null && cert.usage !== '' && cert.usage !== 'encipherment') ||
      Object.entries(cert).some(([key, value]) => !['certificateFile', 'keyFile', 'usage'].includes(key) &&
        !neutralTLSField(value, certificateFields.find(field => field.name === key)))) return null;
  return { kind: 'tls', certificatePath: cert.certificateFile, keyPath: cert.keyFile };
}

function ordinaryTransport(inbound: ReturnType<typeof readXHTTPInbounds>[number] | undefined): OrdinaryTransport | null {
  if (!inbound) return { kind: 'raw' };
  const config = inbound.transport;
  if (!isObject(config) || (config.Kind !== 'raw' && config.Kind !== 'ws' && config.Kind !== 'grpc' && config.Kind !== 'hysteria')) return null;
  const arm = config.Kind === 'raw' ? 'Raw' : config.Kind === 'ws' ? 'WS' : config.Kind === 'grpc' ? 'GRPC' : 'Hysteria';
  if (Object.entries(config).some(([key, value]) =>
    key !== 'Kind' && key !== arm && (!['Raw', 'XHTTP', 'WS', 'GRPC', 'Hysteria'].includes(key) || value != null))) return null;
  const settings = config[arm];
  if (!isObject(settings)) return null;
  if (config.Kind === 'hysteria') {
    if (Object.keys(settings).some(key => !['Version', 'Auth', 'UDPIdleTimeout', 'Masquerade'].includes(key)) ||
        !numberEquals(settings.Version, 2) || (settings.Auth != null && settings.Auth !== '') ||
        (!neutralNumber(settings.UDPIdleTimeout) && !numberEquals(settings.UDPIdleTimeout, 60)) ||
        settings.Masquerade != null) return null;
    return { kind: 'hysteria' };
  }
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

function ordinaryHysteriaInbound(inbound: ReturnType<typeof readXHTTPInbounds>[number]): boolean {
  const protocol = inbound.protocol_config;
  const mask = inbound.final_mask;
  const neutralFields = (value: unknown, nullOnly: string[] = []) => value == null || (isObject(value) &&
    Object.entries(value).every(([key, field]) => nullOnly.includes(key) ? field == null :
      field == null || field === false || field === '' || neutralNumber(field) || emptyList(field)));
  return isObject(protocol) && Object.keys(protocol).length === 1 && numberEquals(protocol.version, 2) &&
    emptyList(inbound.profile_refs) && (inbound.traffic_policy_ref == null || inbound.traffic_policy_ref === '') &&
    (mask == null || (isObject(mask) && Object.entries(mask).every(([key, field]) =>
      key === 'quicParams' ? field == null : (key === 'tcp' || key === 'udp') && emptyList(field)))) &&
    neutralFields(inbound.sockopt, ['tcpFastOpen', 'happyEyeballs']) && neutralFields(inbound.xmux);
}

export function SingBoxInboundForm({ inboundsText, outboundsText, disabled, onChange, ...sections }: FormSections & {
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
    const initialSecurity = ordinarySecurity(inbound);
    const savedHY2 = inbound?.protocol === 'hysteria2';
    if (inbounds.length > 1 || outbounds.length > 1 || (inbound && inbound.protocol !== 'vless' && !savedHY2) ||
        (outbound && outbound.protocol !== 'freedom') || initialTransport === null ||
        (savedHY2 ? initialTransport.kind !== 'hysteria' || initialSecurity?.kind !== 'tls' || !ordinaryHysteriaInbound(inbound)
          : initialTransport.kind === 'hysteria')) {
      return <p role="status">此草稿超出普通 VLESS RAW / WebSocket / gRPC 或 Hysteria2 / TLS 表单的编辑范围。原配置仍可在高级 JSON 编辑中查看。</p>;
    }
    return <InboundFields {...sections} key={`${inboundsText}\n${outboundsText}`} inbound={inbound} outbound={outbound} initialTransport={initialTransport} initialSecurity={initialSecurity} disabled={disabled}
      onSubmit={(tag, listen, port, outboundTag, protocol, kind, path, serviceName, choice, domainStrategy, sourceIP) => {
        const nextOutbounds = outbound ? [{ ...outbound, tag: outboundTag }] : readProxyOutbounds(appendOutbound('[]', 'freedom', outboundTag));
        if (sourceIP !== undefined) {
          if (sourceIP === '') delete nextOutbounds[0].send_through;
          else nextOutbounds[0].send_through = sourceIP;
        }
        if (domainStrategy !== undefined) {
          const freedom = { ...nextOutbounds[0].freedom as Record<string, unknown> };
          if (domainStrategy === '') delete freedom.domain_strategy;
          else freedom.domain_strategy = domainStrategy;
          nextOutbounds[0].freedom = freedom;
        }
        const nextIn = inbound ?? readXHTTPInbounds(appendInbound('[]', protocol === 'hysteria2'
          ? { protocol, tag, port }
          : { protocol, tag, port, transport: kind, security: 'none', decryption: 'none', flow: '' }))[0];
        let transport = nextIn.transport;
        if (protocol === 'vless') {
          const baseTransport = nextIn.transport.Kind === kind ? nextIn.transport :
            kind === 'raw' ? { Kind: 'raw', Raw: {} } : kind === 'ws' ? { Kind: 'ws', WS: {} } : { Kind: 'grpc', GRPC: {} };
          transport = kind === 'raw' ? baseTransport : kind === 'ws'
            ? { ...baseTransport, WS: { ...baseTransport.WS as Record<string, unknown>, Path: path } }
            : { ...baseTransport, GRPC: { ...baseTransport.GRPC as Record<string, unknown>, ServiceName: serviceName } };
        }
        // Preserve existing TLS metadata/neutral fields on ordinary transport edits.
        // An unsupported saved security arm is never rewritten by this form.
        let security = nextIn.security;
        if (choice?.kind === 'none' && initialSecurity?.kind === 'tls') security = { Kind: 'none' };
        if (choice?.kind === 'tls') {
          const config = initialSecurity?.kind === 'tls' ? nextIn.security as Record<string, unknown> : { Kind: 'tls', TLS: {} };
          const tls = config.TLS as Record<string, unknown>;
          const cert = initialSecurity?.kind === 'tls' ? (tls.Certificates as Record<string, unknown>[])[0] : {};
          security = { ...config, TLS: { ...tls, Certificates: [{ ...cert, certificateFile: choice.certificatePath, keyFile: choice.keyPath }] } };
        }
        const nextInbound = { ...nextIn, tag, listen, port, transport,
          ...(choice ? { security } : {}),
          ...(!inbound || !outbound ? { default_outbound_id: nextOutbounds[0].id } : {}) };
        onChange(stringify([nextInbound], null, 2)!, stringify(nextOutbounds, null, 2)!);
      }} />;
  } catch {
    return <p role="alert">请先在“高级 JSON 编辑”中修正入站和出站配置。</p>;
  }
}

function InboundFields({ inbound, outbound, initialTransport, initialSecurity, disabled, onSubmit, activeTab, firstPort, canSubmit = true }: FormSections & {
  inbound: ReturnType<typeof readXHTTPInbounds>[number] | undefined;
  outbound: ReturnType<typeof readProxyOutbounds>[number] | undefined;
  initialTransport: OrdinaryTransport;
  initialSecurity: OrdinarySecurity | null;
  disabled: boolean;
  onSubmit: (tag: string, listen: string, port: number, outboundTag: string, protocol: ProtocolChoice, kind: TransportChoice, path: string, serviceName: string, security: OrdinarySecurity | null, domainStrategy: string | undefined, sourceIP: string | undefined) => void;
}) {
  const [tag, setTag] = useState(inbound?.tag ?? (firstPort ? 'vless-in' : ''));
  const [listen, setListen] = useState(typeof inbound?.listen === 'string' ? inbound.listen : firstPort ? '0.0.0.0' : '');
  const [port, setPort] = useState(inbound?.port == null ? firstPort ?? '' : String(inbound.port));
  const [outboundTag, setOutboundTag] = useState(outbound?.tag ?? 'direct');
  const savedSourceIP = outbound?.send_through;
  const initialSourceIP = savedSourceIP === undefined ? '' : typeof savedSourceIP === 'string' ? savedSourceIP : null;
  const [sourceIP, setSourceIP] = useState<string>();
  const initialDomainStrategy = editableDomainStrategy(outbound);
  const [domainStrategy, setDomainStrategy] = useState(initialDomainStrategy ?? '');
  const [newProtocol, setNewProtocol] = useState<ProtocolChoice>('vless');
  const protocol: ProtocolChoice = inbound ? (inbound.protocol === 'hysteria2' ? 'hysteria2' : 'vless') : newProtocol;
  const hy2 = protocol === 'hysteria2';
  const [kind, setKind] = useState<TransportChoice>(initialTransport.kind === 'hysteria' ? 'raw' : initialTransport.kind);
  const [path, setPath] = useState(initialTransport.kind === 'ws' ? initialTransport.path : '/');
  const [serviceName, setServiceName] = useState(initialTransport.kind === 'grpc' ? initialTransport.serviceName : '');
  const [securityKind, setSecurityKind] = useState<OrdinarySecurity['kind']>(initialSecurity?.kind ?? 'none');
  const [certificatePath, setCertificatePath] = useState(initialSecurity?.kind === 'tls' ? initialSecurity.certificatePath : '');
  const [keyPath, setKeyPath] = useState(initialSecurity?.kind === 'tls' ? initialSecurity.keyPath : '');
  const validPort = /^\d+$/.test(port) && Number(port) > 0 && Number(port) <= 65535;
  const validPath = hy2 || kind !== 'ws' || validWSPath(path);
  const validSecurity = securityKind !== 'tls' || (absoluteNodePath(certificatePath) && absoluteNodePath(keyPath));
  return <fieldset className="inbound-xhttp-form sing-box-form" disabled={disabled}>
    <legend>sing-box 普通 {hy2 ? 'Hysteria2' : 'VLESS'}</legend>
    <div hidden={activeTab && activeTab !== 'protocol' && !(firstPort && activeTab === 'basic')}>
      <label>入站协议<select value={protocol} disabled={!!inbound} onChange={event => {
        if (inbound) return;
        const next = event.target.value as ProtocolChoice;
        if (firstPort && tag === protocol + '-in') setTag(next + '-in');
        setNewProtocol(next);
        if (next === 'hysteria2') setSecurityKind('tls');
      }}><option value="vless">VLESS</option><option value="hysteria2">Hysteria2</option></select></label>
      <label>入站标签<input value={tag} onChange={event => setTag(event.target.value)} /></label>
      <label>监听 IP<input value={listen} onChange={event => setListen(event.target.value)} /></label>
      <label>监听端口<input inputMode="numeric" value={port} onChange={event => setPort(event.target.value)} /></label>
    </div>
    <div hidden={activeTab && activeTab !== 'stream'}>
      {hy2 ? <><label>传输方式<select value="hysteria" disabled><option value="hysteria">Hysteria2 / QUIC（UDP）</option></select></label>
        <p className="muted">Hysteria2 使用 QUIC（UDP），必须使用 TLS。</p></> :
        <><label>传输方式<select value={kind} onChange={event => setKind(event.target.value as TransportChoice)}><option value="raw">RAW（TCP）</option><option value="ws">WebSocket</option><option value="grpc">gRPC</option></select></label>
          {kind === 'ws' ? <label>WebSocket 路径<input value={path} onChange={event => setPath(event.target.value)} /></label> : null}
          {kind === 'grpc' ? <label>gRPC 服务名<input value={serviceName} onChange={event => setServiceName(event.target.value)} /></label> : null}</>}
    </div>
    <div hidden={activeTab && activeTab !== 'security'}>
      {initialSecurity === null ? <p role="status">已保存的安全配置超出普通 TLS 编辑范围。原值保留，请在高级 JSON 编辑中修改。</p> : <>
        <label>安全方式<select value={securityKind} disabled={hy2} onChange={event => { if (!hy2) setSecurityKind(event.target.value as OrdinarySecurity['kind']); }}>
          {!hy2 ? <option value="none">None（无 TLS）</option> : null}<option value="tls">TLS</option>
        </select></label>
        {securityKind === 'tls' ? <>
          <label>证书文件路径<input value={certificatePath} onChange={event => setCertificatePath(event.target.value)} /></label>
          <label>私钥文件路径<input value={keyPath} onChange={event => setKeyPath(event.target.value)} /></label>
          <p className="muted">填写目标节点现有的绝对文件路径，仅保存引用，不上传证书或私钥。保存草稿后点击「校验已保存草稿」，查看本次所选节点官方校验的实际结果。</p>
          {!validSecurity ? <p role="alert">证书与私钥均须填写绝对路径。</p> : null}
        </> : null}
      </>}
    </div>
    <div hidden={activeTab && activeTab !== 'protocol' && !(firstPort && activeTab === 'basic')}>
      <label>直接出站标签<input value={outboundTag} onChange={event => setOutboundTag(event.target.value)} /></label>
      {initialSourceIP === null ? <p role="status">已保存的直接出站源 IP 配置超出普通表单的编辑范围。原值保留，请在高级 JSON 编辑中修改。</p> : <>
        <label>出站源 IP（本节点）<input value={sourceIP ?? initialSourceIP} onChange={event => setSourceIP(event.target.value)} /></label>
        <details><summary>出站源 IP 说明</summary><p className="muted">请填写所选节点实际已有的具体本地 IP，不是中心的地址。留空保持原系统选址。只绑定相同地址族的目标，另一族仍由系统选址；域名解析策略独立。保存或官方校验不能证明地址归属、实际连接或 NAT 后的公网 IP。</p></details>
      </>}
      {initialDomainStrategy === null ? <p role="status">已保存的直接出站域名解析配置超出普通表单的编辑范围。原值保留，请在高级 JSON 编辑中修改。</p> : <>
        <label>域名解析地址族<select value={domainStrategy} onChange={event => setDomainStrategy(event.target.value)}>
          {directDomainStrategies.map(([value, label]) => <option key={value} value={value}>{label}</option>)}
          {!directDomainStrategies.some(([value]) => value === initialDomainStrategy) ?
            <option value={initialDomainStrategy} disabled>不支持（原值：{JSON.stringify(initialDomainStrategy)}）</option> : null}
        </select></label>
        <details><summary>域名解析说明</summary><p className="muted">使用节点原有系统 DNS。仅 IPv4/IPv6 在所选族无记录、查询失败或拨号失败时不改走另一族；优先 IPv4/IPv6 查询两族，可使用另一可用地址族。直接填写的 IP 地址不强制换族。校验配置不代表已应用或节点 DNS 可达。</p></details>
      </>}
    </div>
    {port && !validPort ? <p role="alert">监听端口须为 1 至 65535 的整数。</p> : null}
    {!validPath ? <p role="alert">WebSocket 须填写以 / 开头的普通路径，不含查询、片段或需编码的字符。</p> : null}
    <button type="button" disabled={!canSubmit || !tag.trim() || !listen.trim() || !validPort || !outboundTag.trim() || !validPath || !validSecurity}
      onClick={() => onSubmit(tag.trim(), listen.trim(), Number(port), outboundTag.trim(), protocol, kind, path, serviceName,
        initialSecurity === null ? null : securityKind === 'tls' ? { kind: 'tls', certificatePath, keyPath } : { kind: 'none' },
        initialDomainStrategy === null || domainStrategy === initialDomainStrategy ? undefined : domainStrategy, sourceIP)}>{firstPort ? '使用这组设置' : '更新本地草稿'}</button>
    <p className="muted">保存后，在<Link to="/clients">客户端</Link>为此节点的入站关联已有身份，再校验已保存草稿。</p>
  </fieldset>;
}
