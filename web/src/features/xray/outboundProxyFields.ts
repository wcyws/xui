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
    throw new Error('outbounds 必须是数组，且各项 id、tag 和 protocol 均为字符串。');
  }
  return value as ProxyOutbound[];
}
export function readProxyObject(outbound: ProxyOutbound): Row {
  const value = outbound[outbound.protocol];
  if (!isObject(value)) throw new Error('所选 SOCKS5 或 HTTP 配置必须是对象。');
  return value;
}
export function submitProxyFields(text: string, index: number, edits: FieldEdits) {
  const outbounds = readProxyOutbounds(text);
  const value = readProxyObject(outbounds[index]);
  return applyFields(value, [...proxyUpstreamFields, ...proxyAuthFields], edits) ? stringify(outbounds, null, 2)! : text;
}
