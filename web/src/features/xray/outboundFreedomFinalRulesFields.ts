import { isLosslessNumber } from 'lossless-json';
import { applyFields, fieldEdits, fieldError, type FieldDefinition, type FieldEdits } from './xhttpFields';
import type { PresenceAction, Row } from './finalMaskFields';

export const finalRuleFields: FieldDefinition[] = [{ name: 'action', kind: 'string', hint: 'Core uses allow or block. Empty, whitespace and unknown values are kept exactly; no default is supplied.' }];
export const finalPortFields: FieldDefinition[] = ['from', 'to'].map((name) => ({ name, kind: 'uint32' }));
export const finalDelayFields: FieldDefinition[] = ['from', 'to'].map((name) => ({ name, kind: 'int32' }));
type ListEdit<T> = { action: PresenceAction; rows: T[]; nextKey: number };
export type FinalStringsEdit = ListEdit<{ key: number; value: string }>;
export type FinalPortEdit = { key: number; original: Row; fields: FieldEdits };
export type FinalRuleEdit = {
  key: number; original: Row; fields: FieldEdits;
  network: FinalStringsEdit; ip: FinalStringsEdit; port: ListEdit<FinalPortEdit>;
  delay: { action: PresenceAction; fields: FieldEdits };
};
export type FinalRulesEdit = ListEdit<FinalRuleEdit>;
const isObject = (value: unknown): value is Row => value !== null && typeof value === 'object' && !Array.isArray(value) && !isLosslessNumber(value);
export function readFreedomFinalRules(value: Row): Row[] {
  if (value.final_rules != null && (!Array.isArray(value.final_rules) || !value.final_rules.every(isObject))) {
    throw new Error('final_rules must be an array of objects, absent or null.');
  }
  const rules = (value.final_rules ?? []) as Row[];
  for (const rule of rules) {
    for (const name of ['network', 'ip']) {
      if (rule[name] != null && (!Array.isArray(rule[name]) || !(rule[name] as unknown[]).every((entry) => typeof entry === 'string'))) {
        throw new Error(`final_rules.${name} must be an array of strings, absent or null.`);
      }
    }
    if (rule.port != null && (!Array.isArray(rule.port) || !rule.port.every(isObject))) throw new Error('final_rules.port must be an array of objects, absent or null.');
    if (rule.block_delay != null && !isObject(rule.block_delay)) throw new Error('final_rules.block_delay must be an object, absent or null.');
  }
  return rules;
}
function stringsEdit(value: unknown): FinalStringsEdit {
  const rows = (value ?? []) as string[];
  return { action: 'keep', rows: rows.map((value, key) => ({ key, value })), nextKey: rows.length };
}
export function newFinalPort(key: number, original: Row = {}): FinalPortEdit {
  return { key, original, fields: fieldEdits(original, finalPortFields) };
}
export function newFinalRule(key: number, original: Row = {}): FinalRuleEdit {
  const ports = (original.port ?? []) as Row[];
  return { key, original, fields: fieldEdits(original, finalRuleFields), network: stringsEdit(original.network), ip: stringsEdit(original.ip),
    port: { action: 'keep', rows: ports.map((row, index) => newFinalPort(index, row)), nextKey: ports.length },
    delay: { action: 'keep', fields: fieldEdits((original.block_delay ?? {}) as Row, finalDelayFields) } };
}
export function freedomFinalRulesEdit(value: Row): FinalRulesEdit {
  const rules = readFreedomFinalRules(value);
  return { action: 'keep', rows: rules.map((row, key) => newFinalRule(key, row)), nextKey: rules.length };
}
const invalid = (definitions: FieldDefinition[], fields: FieldEdits) => definitions.some((d) => fieldError(d, fields[d.name]));
export function freedomFinalRulesInvalid(edit: FinalRulesEdit): boolean {
  return edit.action === 'use' && edit.rows.some((row) => invalid(finalRuleFields, row.fields) ||
    (row.port.action === 'use' && row.port.rows.some((port) => invalid(finalPortFields, port.fields))) ||
    (row.delay.action === 'use' && invalid(finalDelayFields, row.delay.fields)));
}
function presence(parent: Row, name: string, action: PresenceAction, use: () => unknown) {
  if (action === 'unset') delete parent[name];
  else if (action === 'use') parent[name] = use();
}
export function applyFreedomFinalRules(value: Row, edit: FinalRulesEdit) {
  presence(value, 'final_rules', edit.action, () => edit.rows.map((row) => {
    const next = { ...row.original };
    applyFields(next, finalRuleFields, row.fields);
    for (const name of ['network', 'ip'] as const) presence(next, name, row[name].action, () => row[name].rows.map((entry) => entry.value));
    presence(next, 'port', row.port.action, () => row.port.rows.map((port) => {
      const range = { ...port.original }; applyFields(range, finalPortFields, port.fields); return range;
    }));
    presence(next, 'block_delay', row.delay.action, () => {
      const range = { ...(row.original.block_delay ?? {}) as Row }; applyFields(range, finalDelayFields, row.delay.fields); return range;
    });
    return next;
  }));
}
