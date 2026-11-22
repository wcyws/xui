import { isLosslessNumber, parse, stringify } from 'lossless-json';
import { applyFields, type FieldDefinition, type FieldEdits } from './xhttpFields';

type Row = Record<string, unknown>;
export type HysteriaOutbound = Row & { id: string; tag: string; protocol: string };
export const hysteriaUpstreamFields: FieldDefinition[] = [
  { name: 'address', kind: 'string' }, { name: 'port', kind: 'port' },
];
export const hysteriaTransportFields: FieldDefinition[] = [
  { name: 'Auth', kind: 'string', sensitive: true },
  { name: 'UDPIdleTimeout', kind: 'uint32', hint: '后端接受 0 或 2 至 600 秒。0 按原值保存，编译输出为 60。' },
];
const isObject = (value: unknown): value is Row => value !== null && typeof value === 'object' && !Array.isArray(value) && !isLosslessNumber(value);

export function readHysteriaOutbounds(text: string): HysteriaOutbound[] {
  const value = parse(text);
  if (!Array.isArray(value) || !value.every((row) => isObject(row) &&
      ['id', 'tag', 'protocol'].every((field) => typeof row[field] === 'string'))) {
    throw new Error('outbounds 必须是数组，且各项 id、tag 和 protocol 均为字符串。');
  }
  return value as HysteriaOutbound[];
}
export function readHysteriaObjects(outbound: HysteriaOutbound) {
  const endpoint = outbound.hysteria2;
  if (!isObject(endpoint)) throw new Error('所选 Hysteria2 配置必须是对象。');
  const transport = endpoint.transport;
  if (!isObject(transport) || transport.Kind !== 'hysteria' || !isObject(transport.Hysteria)) {
    throw new Error('传输 Kind 必须为 hysteria，且包含 Hysteria 对象。');
  }
  return { endpoint, transport, hysteria: transport.Hysteria };
}
export function submitHysteriaFields(text: string, index: number, endpointEdits: FieldEdits, transportEdits: FieldEdits) {
  const outbounds = readHysteriaOutbounds(text);
  const { endpoint, hysteria } = readHysteriaObjects(outbounds[index]);
  const endpointChanged = applyFields(endpoint, hysteriaUpstreamFields, endpointEdits);
  const transportChanged = applyFields(hysteria, hysteriaTransportFields, transportEdits);
  return endpointChanged || transportChanged ? stringify(outbounds, null, 2)! : text;
}
