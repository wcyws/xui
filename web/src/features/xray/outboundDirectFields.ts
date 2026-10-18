import { applyFreedomFinalRules, freedomFinalRulesEdit, freedomFinalRulesInvalid, readFreedomFinalRules, type FinalRulesEdit } from './outboundFreedomFinalRulesFields';
import { isLosslessNumber, parse, stringify } from 'lossless-json';
import { applyFields, fieldEdits, fieldError, type FieldDefinition, type FieldEdit, type FieldEdits } from './xhttpFields';
import type { PresenceAction, Row } from './finalMaskFields';

export type DirectOutbound = Row & { id: string; tag: string; protocol: string };
export const freedomFields: FieldDefinition[] = [
  { name: 'domain_strategy', kind: 'string', hint: 'For example AsIs or UseIP. Kept exactly as entered.' },
  { name: 'redirect', kind: 'string' }, { name: 'user_level', kind: 'uint32' },
  { name: 'proxy_protocol', kind: 'uint32', hint: 'Core commonly uses 1 or 2; no value is supplied automatically.' },
];
export const packetsFields: FieldDefinition[] = [{ name: 'packets', kind: 'string', hint: 'For example tlshello or a packet range. Backend/Core business rules are separate.' }];
export const rangeFields: FieldDefinition[] = ['from', 'to'].map((name) => ({ name, kind: 'int32' }));
export const fragmentRanges = ['length', 'interval', 'max_split'] as const;
export const noiseFields: FieldDefinition[] = [
  { name: 'type', kind: 'string', hint: 'Known values: rand, str, base64, hex.' },
  { name: 'packet', kind: 'string' }, { name: 'apply_to', kind: 'string', hint: 'Known values: ip, ipv4, ipv6.' },
];
const responseField: FieldDefinition = { name: 'type', kind: 'string' };
export type DirectRangeEdit = { action: PresenceAction; fields: FieldEdits };
export type DirectNoiseEdit = { key: number; original: Row; fields: FieldEdits; delay: DirectRangeEdit };
export type DirectEdit = {
  fields: FieldEdits;
  finalRules: FinalRulesEdit;
  fragment: { action: PresenceAction; fields: FieldEdits; ranges: Record<typeof fragmentRanges[number], DirectRangeEdit> };
  noises: { action: PresenceAction; rows: DirectNoiseEdit[]; nextKey: number };
  response: { action: PresenceAction; type: FieldEdit };
};
const isObject = (value: unknown): value is Row => value !== null && typeof value === 'object' && !Array.isArray(value) && !isLosslessNumber(value);
function object(value: unknown, path: string): Row {
  if (value != null && !isObject(value)) throw new Error(`${path} must be an object, absent or null.`);
  return (value ?? {}) as Row;
}
export function readDirectOutbounds(text: string): DirectOutbound[] {
  const rows = parse(text);
  if (!Array.isArray(rows) || !rows.every((row) => isObject(row) && ['id', 'tag', 'protocol'].every((name) => typeof row[name] === 'string'))) {
    throw new Error('outbounds must be an array with string id, tag and protocol fields.');
  }
  return rows as DirectOutbound[];
}
export function readDirectObjects(outbound: DirectOutbound) {
  const value = outbound[outbound.protocol];
  if (!isObject(value)) throw new Error('Selected Freedom or Blackhole configuration must be an object.');
  if (outbound.protocol === 'blackhole') return { value, response: object(value.response, 'response') };
  readFreedomFinalRules(value);
  const fragment = object(value.fragment, 'fragment');
  for (const name of fragmentRanges) object(fragment[name], `fragment.${name}`);
  if (value.noises != null && (!Array.isArray(value.noises) || !value.noises.every(isObject))) {
    throw new Error('noises must be an array of objects, absent or null.');
  }
  const noises = (value.noises ?? []) as Row[];
  for (const row of noises) object(row.delay, 'noise.delay');
  return { value, fragment, noises };
}
function rangeEdit(value: unknown, path: string): DirectRangeEdit {
  return { action: 'keep', fields: fieldEdits(object(value, path), rangeFields) };
}
export function newDirectNoise(key: number, original: Row = {}): DirectNoiseEdit {
  return { key, original, fields: fieldEdits(original, noiseFields), delay: rangeEdit(original.delay, 'noise.delay') };
}
export function directEdit(outbound: DirectOutbound): DirectEdit {
  const { value, fragment = {}, noises = [], response = {} } = readDirectObjects(outbound);
  return {
    fields: fieldEdits(value, freedomFields),
    finalRules: freedomFinalRulesEdit(outbound.protocol === 'freedom' ? value : {}),
    fragment: { action: 'keep', fields: fieldEdits(fragment, packetsFields), ranges: {
      length: rangeEdit(fragment.length, 'length'), interval: rangeEdit(fragment.interval, 'interval'), max_split: rangeEdit(fragment.max_split, 'max_split'),
    } },
    noises: { action: 'keep', rows: noises.map((row, key) => newDirectNoise(key, row)), nextKey: noises.length },
    response: { action: 'keep', type: fieldEdits(response, [responseField]).type },
  };
}
export function responseTypeError(edit: FieldEdit) {
  return edit.action === 'set' && !['none', 'http'].includes(edit.text) ? 'Choose none or http explicitly.' : null;
}
const invalidFields = (definitions: FieldDefinition[], edits: FieldEdits) => definitions.some((d) => fieldError(d, edits[d.name]));
const invalidRange = (edit: DirectRangeEdit) => edit.action === 'use' && invalidFields(rangeFields, edit.fields);
export function directInvalid(protocol: string, edit: DirectEdit): boolean {
  if (protocol === 'blackhole') return edit.response.action === 'use' && !!responseTypeError(edit.response.type);
  return invalidFields(freedomFields, edit.fields) || freedomFinalRulesInvalid(edit.finalRules) ||
    (edit.fragment.action === 'use' && (invalidFields(packetsFields, edit.fragment.fields) || fragmentRanges.some((name) => invalidRange(edit.fragment.ranges[name])))) ||
    (edit.noises.action === 'use' && edit.noises.rows.some((row) => invalidFields(noiseFields, row.fields) || invalidRange(row.delay)));
}
function presence(parent: Row, name: string, action: PresenceAction, use: () => unknown) {
  if (action === 'unset') delete parent[name];
  else if (action === 'use') parent[name] = use();
}
function applyRange(parent: Row, name: string, edit: DirectRangeEdit) {
  presence(parent, name, edit.action, () => {
    const value = { ...object(parent[name], name) };
    applyFields(value, rangeFields, edit.fields); return value;
  });
}
export function submitDirectFields(text: string, index: number, edit: DirectEdit) {
  const outbounds = readDirectOutbounds(text), outbound = outbounds[index];
  const { value, fragment = {}, response = {} } = readDirectObjects(outbound);
  const before = stringify(value);
  if (outbound.protocol === 'blackhole') {
    presence(value, 'response', edit.response.action, () => {
      const next = { ...response };
      applyFields(next, [responseField], { type: edit.response.type }); return next;
    });
  } else {
    applyFields(value, freedomFields, edit.fields);
    applyFreedomFinalRules(value, edit.finalRules);
    presence(value, 'fragment', edit.fragment.action, () => {
      const next = { ...fragment };
      applyFields(next, packetsFields, edit.fragment.fields);
      for (const name of fragmentRanges) applyRange(next, name, edit.fragment.ranges[name]);
      return next;
    });
    presence(value, 'noises', edit.noises.action, () => edit.noises.rows.map((row) => {
      const next = { ...row.original }; applyFields(next, noiseFields, row.fields); applyRange(next, 'delay', row.delay); return next;
    }));
  }
  return before === stringify(value) ? text : stringify(outbounds, null, 2)!;
}
