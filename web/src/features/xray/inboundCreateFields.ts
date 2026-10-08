import { stringify } from 'lossless-json';
import { readXHTTPInbounds } from './xhttpFields';

export type VLESSTransport = 'raw' | 'xhttp' | 'ws' | 'grpc';
export type VLESSSecurity = 'none' | 'tls' | 'reality';
export type InboundCreation = { tag: string; port: number } & (
  { protocol: 'vless'; transport: VLESSTransport; security: VLESSSecurity; decryption: string; flow: string } |
  { protocol: 'hysteria2' }
);

export function appendInbound(text: string, input: InboundCreation) {
  const inbounds = readXHTTPInbounds(text);
  const ids = new Set(inbounds.map((row) => row.id));
  let n = 1;
  while (n <= inbounds.length && ids.has(`inbound-${n}`)) n++;
  const transportArms = { raw: 'Raw', xhttp: 'XHTTP', ws: 'WS', grpc: 'GRPC' };
  const configuration = input.protocol === 'hysteria2' ? {
    protocol_config: { version: 2 },
    transport: { Kind: 'hysteria', Hysteria: { Version: 2 } },
    security: { Kind: 'tls', TLS: {} },
  } : {
    protocol_config: { decryption: input.decryption, ...(input.flow === '' ? {} : { flow: input.flow }) },
    transport: { Kind: input.transport, [transportArms[input.transport]]: {} },
    security: { Kind: input.security, ...(input.security === 'none' ? {} : { [input.security === 'tls' ? 'TLS' : 'Reality']: {} }) },
  };
  inbounds.push({ id: `inbound-${n}`, tag: input.tag, protocol: input.protocol, port: input.port, ...configuration });
  return stringify(inbounds, null, 2)!;
}
