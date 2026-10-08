import { isLosslessNumber, parse, stringify } from 'lossless-json';
import { applyFields, type FieldDefinition, type FieldEdits } from './xhttpFields';

type Row = Record<string, unknown>;
export type HysteriaOutbound = Row & { id: string; tag: string; protocol: string };
export const hysteriaUpstreamFields: FieldDefinition[] = [
  { name: 'address', kind: 'string' }, { name: 'port', kind: 'port' },
];
export const hysteriaTransportFields: FieldDefinition[] = [
  { name: 'Auth', kind: 'string', sensitive: true },
  { name: 'UDPIdleTimeout', kind: 'uint32', hint: 'Backend accepts 0 or 2..600 seconds. Zero stays saved as zero and compiles to 60.' },
];
const isObject = (value: unknown): value is Row => value !== null && typeof value === 'object' && !Array.isArray(value) && !isLosslessNumber(value);

export function readHysteriaOutbounds(text: string): HysteriaOutbound[] {
  const value = parse(text);
  if (!Array.isArray(value) || !value.every((row) => isObject(row) &&
      ['id', 'tag', 'protocol'].every((field) => typeof row[field] === 'string'))) {
    throw new Error('outbounds must be an array with string id, tag and protocol fields.');
  }
  return value as HysteriaOutbound[];
}
export function readHysteriaObjects(outbound: HysteriaOutbound) {
  const endpoint = outbound.hysteria2;
  if (!isObject(endpoint)) throw new Error('Selected Hysteria2 configuration must be an object.');
  const transport = endpoint.transport;
  if (!isObject(transport) || transport.Kind !== 'hysteria' || !isObject(transport.Hysteria)) {
    throw new Error('Selected transport must be Kind hysteria with a Hysteria object.');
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
