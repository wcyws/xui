import { stringify } from 'lossless-json';
import { isObject, readProxyOutbounds, type ProxyOutbound } from './outboundProxyFields';
import { applyFields, type FieldDefinition, type FieldEdits } from './xhttpFields';

export const muxProtocols = ['freedom', 'blackhole', 'vless', 'hysteria2', 'socks', 'http', 'wireguard'];
export const muxFields: FieldDefinition[] = [
  { name: 'enabled', kind: 'boolean' },
  { name: 'concurrency', kind: 'int16', hint: 'Signed int16: -32768..32767.' },
  { name: 'xudpConcurrency', kind: 'int16', hint: 'Signed int16: -32768..32767.' },
  { name: 'xudpProxyUDP443', kind: 'string', hint: 'reject, allow or skip. Other strings are kept; Compile reports unsupported policies. An empty string is saved as empty and only renders as reject.' },
];
export type MuxAction = 'keep' | 'use' | 'unset';
export function readMuxObject(outbound: ProxyOutbound): Record<string, unknown> {
  if (outbound.mux != null && !isObject(outbound.mux)) throw new Error('Selected mux must be an object, absent or null.');
  return outbound.mux ?? {} as Record<string, unknown>;
}
export function submitOutboundMuxFields(text: string, index: number, action: MuxAction, edits: FieldEdits) {
  const outbounds = readProxyOutbounds(text), outbound = outbounds[index];
  const mux = readMuxObject(outbound);
  let changed = false;
  if (action === 'unset' && Object.hasOwn(outbound, 'mux')) {
    delete outbound.mux;
    changed = true;
  } else if (action === 'use') {
    changed = applyFields(mux, muxFields, edits) || outbound.mux == null;
    if (changed) outbound.mux = mux;
  }
  return changed ? stringify(outbounds, null, 2)! : text;
}
