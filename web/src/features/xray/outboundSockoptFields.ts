import { stringify } from 'lossless-json';
import { readProxyOutbounds } from './outboundProxyFields';
import { applySockoptValue, readSockoptValue, type SockoptInbound } from './sockoptFields';

export const readSockoptOutbounds = readProxyOutbounds;
export function readOutboundSockoptObject(outbound: SockoptInbound) {
  if (!outbound || !['freedom', 'vless', 'hysteria2', 'socks', 'http', 'wireguard'].includes(outbound.protocol)) throw new Error('Select an existing Freedom, VLESS, Hysteria2, SOCKS5, HTTP or WireGuard outbound.');
  return readSockoptValue(outbound.sockopt);
}
export function submitOutboundSockoptFields(text: string, index: number, ...edits: Parameters<typeof applySockoptValue> extends [unknown, ...infer Edits] ? Edits : never) {
  const outbounds = readSockoptOutbounds(text);
  readOutboundSockoptObject(outbounds[index]);
  return applySockoptValue(outbounds[index], ...edits) ? stringify(outbounds, null, 2)! : text;
}
