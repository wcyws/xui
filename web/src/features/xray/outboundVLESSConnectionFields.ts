import { stringify } from 'lossless-json';
import { isObject, readProxyOutbounds, type ProxyOutbound } from './outboundProxyFields';
import { applyFields, type FieldDefinition, type FieldEdits } from './xhttpFields';

export const vlessConnectionFields: FieldDefinition[] = [
  { name: 'address', kind: 'string' }, { name: 'port', kind: 'port' },
  { name: 'encryption', kind: 'string' }, { name: 'flow', kind: 'string' },
];
export const vlessRealityFields: FieldDefinition[] = [
  { name: 'Fingerprint', kind: 'string' }, { name: 'ServerName', kind: 'string' },
  { name: 'PublicKey', kind: 'string' }, { name: 'ShortID', kind: 'string' },
  { name: 'SpiderX', kind: 'string' },
];
export const readVLESSOutbounds = readProxyOutbounds;
export function readVLESSObjects(outbound: ProxyOutbound) {
  const endpoint = outbound.vless;
  if (outbound.protocol !== 'vless' || !isObject(endpoint)) throw new Error('所选 VLESS 配置必须是对象。');
  const transport = endpoint.transport, security = endpoint.security;
  if (!isObject(transport) || transport.Kind !== 'raw') throw new Error('所选 VLESS 传输的 Kind 必须为 raw。');
  if (!isObject(security) || security.Kind !== 'reality' || !isObject(security.Reality)) {
    throw new Error('所选 VLESS 安全设置的 Kind 必须为 reality，并包含 Reality 对象。');
  }
  return { endpoint, transport, security, reality: security.Reality };
}
export function submitVLESSFields(text: string, index: number, connectionEdits: FieldEdits, realityEdits: FieldEdits) {
  const outbounds = readVLESSOutbounds(text);
  const { endpoint, reality } = readVLESSObjects(outbounds[index]);
  const connectionChanged = applyFields(endpoint, vlessConnectionFields, connectionEdits);
  const realityChanged = applyFields(reality, vlessRealityFields, realityEdits);
  return connectionChanged || realityChanged ? stringify(outbounds, null, 2)! : text;
}
