import { stringify } from 'lossless-json';
import { isObject, readProxyOutbounds, type ProxyOutbound } from './outboundProxyFields';
import { applyFields, type FieldDefinition, type FieldEdits } from './xhttpFields';

export const vlessUpstreamFields: FieldDefinition[] = [
  { name: 'address', kind: 'string' }, { name: 'port', kind: 'port' },
  { name: 'id', kind: 'string', sensitive: true }, { name: 'encryption', kind: 'string' },
  { name: 'flow', kind: 'string' }, { name: 'level', kind: 'uint32' },
];
export const readVLESSUpstreamOutbounds = readProxyOutbounds;

export function readVLESSUpstreamObjects(outbound: ProxyOutbound) {
  const endpoint = outbound.vless;
  if (outbound.protocol !== 'vless' || !isObject(endpoint)) throw new Error('所选 VLESS 配置必须是对象。');
  if (endpoint.service_uuid != null && endpoint.service_uuid !== '') {
    throw new Error('此表单无法编辑内部凭据或冲突的凭据来源。原始 JSON 已保留。');
  }
  const transport = endpoint.transport, security = endpoint.security;
  const arms: Record<string, string> = { raw: 'Raw', xhttp: 'XHTTP', ws: 'WS', grpc: 'GRPC' };
  if (!isObject(transport) || typeof transport.Kind !== 'string' || !Object.hasOwn(arms, transport.Kind) || !isObject(transport[arms[transport.Kind]])) {
    throw new Error('所选 VLESS 传输须包含已有 RAW、XHTTP、WebSocket 或 gRPC 对象。');
  }
  if (!isObject(security) || typeof security.Kind !== 'string' || !['none', 'tls', 'reality'].includes(security.Kind) ||
      (security.Kind === 'tls' && !isObject(security.TLS)) || (security.Kind === 'reality' && !isObject(security.Reality))) {
    throw new Error('所选 VLESS 安全设置须为 none，或包含已有 TLS 或 REALITY 对象。');
  }
  return { endpoint, transport, security };
}

export function submitVLESSUpstreamFields(text: string, index: number, edits: FieldEdits) {
  const outbounds = readVLESSUpstreamOutbounds(text);
  const { endpoint } = readVLESSUpstreamObjects(outbounds[index]);
  return applyFields(endpoint, vlessUpstreamFields, edits) ? stringify(outbounds, null, 2)! : text;
}
