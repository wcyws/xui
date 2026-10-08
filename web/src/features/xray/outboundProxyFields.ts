import { isLosslessNumber, parse, stringify } from 'lossless-json';
import { applyFields, type FieldDefinition, type FieldEdits } from './xhttpFields';

type Row = Record<string, unknown>;
export type ProxyOutbound = Row & { id: string; tag: string; protocol: string };
export const proxyUpstreamFields: FieldDefinition[] = [
  { name: 'address', kind: 'string' }, { name: 'port', kind: 'port' },
];
export const proxyAuthFields: FieldDefinition[] = [
  { name: 'username', kind: 'string' }, { name: 'password', kind: 'string', sensitive: true },
  { name: 'user_level', kind: 'uint32' },
];
export const isObject = (value: unknown): value is Row => value !== null && typeof value === 'object' && !Array.isArray(value) && !isLosslessNumber(value);

export function readProxyOutbounds(text: string): ProxyOutbound[] {
  const value = parse(text);
  if (!Array.isArray(value) || !value.every((row) => isObject(row) &&
      ['id', 'tag', 'protocol'].every((field) => typeof row[field] === 'string'))) {
    throw new Error('outbounds must be an array with string id, tag and protocol fields.');
  }
  return value as ProxyOutbound[];
}
export function readProxyObject(outbound: ProxyOutbound): Row {
  const value = outbound[outbound.protocol];
  if (!isObject(value)) throw new Error('Selected SOCKS5 or HTTP configuration must be an object.');
  return value;
}
export function submitProxyFields(text: string, index: number, edits: FieldEdits) {
  const outbounds = readProxyOutbounds(text);
  const value = readProxyObject(outbounds[index]);
  return applyFields(value, [...proxyUpstreamFields, ...proxyAuthFields], edits) ? stringify(outbounds, null, 2)! : text;
}
