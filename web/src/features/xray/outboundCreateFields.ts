import { stringify } from 'lossless-json';
import { readProxyOutbounds } from './outboundProxyFields';
import { outboundTransportArms, type OutboundCombination } from './outboundBasicFields';

export const ordinaryOutboundProtocols = [
  { value: 'freedom', label: 'Freedom' }, { value: 'blackhole', label: 'Blackhole' },
  { value: 'socks', label: 'SOCKS5' }, { value: 'http', label: 'HTTP' },
  { value: 'hysteria2', label: 'Hysteria2' }, { value: 'wireguard', label: 'WireGuard' },
] as const;
export const outboundCreateProtocols = [...ordinaryOutboundProtocols, { value: 'vless', label: 'VLESS' }] as const;
export type OutboundCreateProtocol = typeof outboundCreateProtocols[number]['value'];

export function appendOutbound(text: string, protocol: OutboundCreateProtocol, tag: string, combination?: OutboundCombination) {
  const outbounds = readProxyOutbounds(text);
  const ids = new Set(outbounds.map((row) => row.id));
  let n = 1;
  while (n <= outbounds.length && ids.has(`outbound-${n}`)) n++;
  const arm = protocol === 'vless' ? {
    transport: { Kind: combination!.transport, [outboundTransportArms[combination!.transport]]: {} },
    security: { Kind: combination!.security, ...(combination!.security === 'none' ? {} : {
      [combination!.security === 'tls' ? 'TLS' : 'Reality']: {},
    }) },
  } : protocol === 'hysteria2' ? {
    version: 2, transport: { Kind: 'hysteria', Hysteria: { Version: 2 } },
    security: { Kind: 'tls', TLS: {} },
  } : {};
  outbounds.push({ id: `outbound-${n}`, tag, protocol, [protocol]: arm });
  return stringify(outbounds, null, 2)!;
}
