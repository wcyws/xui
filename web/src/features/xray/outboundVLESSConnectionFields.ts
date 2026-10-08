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
  if (outbound.protocol !== 'vless' || !isObject(endpoint)) throw new Error('Selected VLESS configuration must be an object.');
  const transport = endpoint.transport, security = endpoint.security;
  if (!isObject(transport) || transport.Kind !== 'raw') throw new Error('Selected VLESS transport must be Kind raw.');
  if (!isObject(security) || security.Kind !== 'reality' || !isObject(security.Reality)) {
    throw new Error('Selected VLESS security must be Kind reality with a Reality object.');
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
