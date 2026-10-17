import { stringify } from 'lossless-json';
import { isObject, readProxyOutbounds, type ProxyOutbound } from './outboundProxyFields';
import { applyFields, type FieldDefinition, type FieldEdits } from './xhttpFields';

export const basicProtocols = ['freedom', 'blackhole', 'vless', 'hysteria2', 'socks', 'http', 'wireguard'];
export const outboundBasicFields: FieldDefinition[] = [
  { name: 'tag', kind: 'string' },
  { name: 'send_through', kind: 'string', hint: 'Optional source address string. Save and Compile do not prove host binding or network effects.' },
];
export const outboundTransportArms = { raw: 'Raw', xhttp: 'XHTTP', ws: 'WS', grpc: 'GRPC' } as const;
export type OutboundCombination = { transport: keyof typeof outboundTransportArms; security: 'none' | 'tls' | 'reality' };

export function outboundCombination(outbound: ProxyOutbound): OutboundCombination | null {
  const endpoint = outbound.vless;
  if (outbound.protocol !== 'vless' || !isObject(endpoint) ||
      (endpoint.service_uuid != null && endpoint.service_uuid !== '')) return null;
  const { transport, security } = endpoint;
  if (!isObject(transport) || !isObject(security) ||
      typeof transport.Kind !== 'string' || !Object.hasOwn(outboundTransportArms, transport.Kind) ||
      !['none', 'tls', 'reality'].includes(security.Kind as string)) return null;
  return { transport: transport.Kind as OutboundCombination['transport'], security: security.Kind as OutboundCombination['security'] };
}

function applyCombination(outbound: ProxyOutbound, selected: OutboundCombination | null) {
  const original = outboundCombination(outbound);
  if (!original || !selected) return false;
  const endpoint = outbound.vless as Record<string, unknown>;
  let changed = false;
  if (selected.transport !== original.transport) {
    const group = endpoint.transport as Record<string, unknown>;
    group.Kind = selected.transport;
    for (const arm of ['Raw', 'XHTTP', 'WS', 'GRPC', 'Hysteria']) delete group[arm];
    group[outboundTransportArms[selected.transport]] = {};
    changed = true;
  }
  if (selected.security !== original.security) {
    const group = endpoint.security as Record<string, unknown>;
    group.Kind = selected.security;
    delete group.TLS;
    delete group.Reality;
    if (selected.security !== 'none') group[selected.security === 'tls' ? 'TLS' : 'Reality'] = {};
    changed = true;
  }
  return changed;
}
export function readBasicOutbound(outbound: ProxyOutbound) {
  if (outbound.send_through != null && typeof outbound.send_through !== 'string') {
    throw new Error('Selected send_through must be a string, absent or null.');
  }
  return outbound;
}
export function submitOutboundBasicFields(text: string, index: number, edits: FieldEdits, combination: OutboundCombination | null = null) {
  const outbounds = readProxyOutbounds(text);
  const outbound = readBasicOutbound(outbounds[index]);
  const fieldsChanged = applyFields(outbound, outboundBasicFields, edits);
  const combinationChanged = applyCombination(outbound, combination);
  return fieldsChanged || combinationChanged ? stringify(outbounds, null, 2)! : text;
}
