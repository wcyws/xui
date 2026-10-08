import { stringify } from 'lossless-json';
import { readProxyOutbounds, type ProxyOutbound } from './outboundProxyFields';
import { applyFields, type FieldDefinition, type FieldEdits } from './xhttpFields';

export const basicProtocols = ['freedom', 'blackhole', 'vless', 'hysteria2', 'socks', 'http', 'wireguard'];
export const outboundBasicFields: FieldDefinition[] = [
  { name: 'tag', kind: 'string' },
  { name: 'send_through', kind: 'string', hint: 'Optional source address string. Save and Compile do not prove host binding or network effects.' },
];
export function readBasicOutbound(outbound: ProxyOutbound) {
  if (outbound.send_through != null && typeof outbound.send_through !== 'string') {
    throw new Error('Selected send_through must be a string, absent or null.');
  }
  return outbound;
}
export function submitOutboundBasicFields(text: string, index: number, edits: FieldEdits) {
  const outbounds = readProxyOutbounds(text);
  const outbound = readBasicOutbound(outbounds[index]);
  return applyFields(outbound, outboundBasicFields, edits) ? stringify(outbounds, null, 2)! : text;
}
