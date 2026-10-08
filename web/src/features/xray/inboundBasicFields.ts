import { isLosslessNumber, parse, stringify } from 'lossless-json';
import { applyFields, originalValue, type FieldDefinition, type FieldEdits } from './xhttpFields';

type Row = Record<string, unknown>;
export type BasicFields = { tag: string; listen: string; port: string; default_outbound_id: string };
export type BasicInbound = Row & { id: string; tag: string; protocol: string };
export type BasicOutbound = Row & { id: string; tag: string; protocol: string };
export const transportArms = { raw: 'Raw', xhttp: 'XHTTP', ws: 'WS', grpc: 'GRPC' } as const;
export type InboundCombination = { transport: keyof typeof transportArms; security: 'none' | 'tls' | 'reality' };

export function inboundCombination(inbound: BasicInbound): InboundCombination | null {
  const { transport, security } = inbound;
  if (inbound.protocol !== 'vless' || !isObject(transport) || !isObject(security) ||
      !Object.keys(transportArms).includes(transport.Kind as string) || !['none', 'tls', 'reality'].includes(security.Kind as string)) return null;
  return { transport: transport.Kind as InboundCombination['transport'], security: security.Kind as InboundCombination['security'] };
}

function applyCombination(row: BasicInbound, selected: InboundCombination | null) {
  const original = inboundCombination(row);
  if (!original || !selected) return false;
  let changed = false;
  if (selected.transport !== original.transport) {
    const group = row.transport as Row;
    group.Kind = selected.transport;
    for (const arm of ['Raw', 'XHTTP', 'WS', 'GRPC', 'Hysteria']) delete group[arm];
    group[transportArms[selected.transport]] = {};
    changed = true;
  }
  if (selected.security !== original.security) {
    const group = row.security as Row;
    group.Kind = selected.security;
    delete group.TLS;
    delete group.Reality;
    if (selected.security !== 'none') group[selected.security === 'tls' ? 'TLS' : 'Reality'] = {};
    changed = true;
  }
  return changed;
}

export const vlessFields: FieldDefinition[] = [
  { name: 'decryption', kind: 'string', sensitive: true },
  { name: 'flow', kind: 'string', hint: 'Common values: empty or xtls-rprx-vision. Applies to every actually bound user of this inbound; other strings are kept.' },
];
const isObject = (value: unknown): value is Row => value !== null && typeof value === 'object' && !Array.isArray(value) && !isLosslessNumber(value);
export function vlessProtocolConfig(inbound: BasicInbound): Row | null {
  return inbound.protocol === 'vless' && isObject(inbound.protocol_config) ? inbound.protocol_config : null;
}
export function basicKind(inbound: BasicInbound, group: 'transport' | 'security') {
  return isObject(inbound[group]) ? originalValue(inbound[group], 'Kind') : originalValue(inbound, group);
}

function rows(text: string, group: string): Row[] {
  const value = parse(text);
  if (!Array.isArray(value) || !value.every((row) => row !== null && typeof row === 'object' &&
      !Array.isArray(row) && ['id', 'tag', 'protocol'].every((field) => typeof row[field] === 'string'))) {
    throw new Error(`${group} must be an array with string id, tag and protocol fields.`);
  }
  return value;
}

export function readBasicInputs(inboundsText: string, outboundsText: string) {
  const inbounds = rows(inboundsText, 'inbounds') as BasicInbound[];
  for (const row of inbounds) {
    if (!(typeof row.port === 'number' || isLosslessNumber(row.port)) ||
        !['listen', 'default_outbound_id'].every((field) => row[field] == null || typeof row[field] === 'string')) {
      throw new Error('Inbound basic fields require a numeric port and optional string/null listen and default_outbound_id.');
    }
  }
  const outbounds = rows(outboundsText, 'outbounds') as BasicOutbound[];
  return { inbounds, outbounds };
}

export function basicFields(row: BasicInbound): BasicFields {
  return { tag: row.tag, listen: row.listen as string ?? '', port: String(row.port),
    default_outbound_id: row.default_outbound_id as string ?? '' };
}

// Change only the explicit field differences in the current local carrier.
export function submitBasicFields(text: string, index: number, original: BasicFields, fields: BasicFields, protocolEdits: FieldEdits | null = null, combination: InboundCombination | null = null) {
  const inbounds = parse(text) as Row[];
  const row = inbounds[index];
  let changed = false;
  for (const field of ['tag', 'listen', 'port', 'default_outbound_id'] as const) {
    if (fields[field] === original[field]) continue;
    row[field] = field === 'port' ? Number(fields.port) : fields[field];
    changed = true;
  }
  const protocol = vlessProtocolConfig(row as BasicInbound);
  if (protocol && protocolEdits) changed = applyFields(protocol, vlessFields, protocolEdits) || changed;
  changed = applyCombination(row as BasicInbound, combination) || changed;
  return changed ? stringify(inbounds, null, 2)! : text;
}
