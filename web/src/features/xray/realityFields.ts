import { isLosslessNumber, stringify } from 'lossless-json';
import { applyFields, readXHTTPInbounds, type FieldDefinition, type FieldEdits } from './xhttpFields';

export const realityGroups: { title: string; fields: FieldDefinition[] }[] = [
  { title: 'Server REALITY', fields: [
    { name: 'Target', kind: 'string', hint: 'Existing TLS target address. No target scan or generation.' },
    { name: 'ServerNames', kind: 'strings' },
    { name: 'PrivateKey', kind: 'string', sensitive: true, hint: 'Hidden private key. Generate fills only the two key edits; submit locally, then Save and explicitly Push.' },
    { name: 'ShortIDs', kind: 'strings', hint: 'Server ShortIDs is a list, separate from the stored client ShortID.' },
  ] },
  { title: 'Saved fields · outbound only', fields: [
    'Fingerprint', 'ServerName', 'PublicKey', 'ShortID', 'SpiderX',
  ].map((name) => ({ name, kind: 'string', hint: 'Saved in this Draft; does not take effect on an inbound.' })) },
];
export const realityFields = realityGroups.flatMap((group) => group.fields);
type Row = Record<string, unknown>;
export type RealityInbound = Row & { id: string; tag: string; protocol: string; security?: Row; transport?: Row };
export const readRealityInbounds = readXHTTPInbounds;
const isObject = (value: unknown): value is Row => value !== null && typeof value === 'object' && !Array.isArray(value) && !isLosslessNumber(value);
export function readRealityObject(inbound: RealityInbound) {
  if (!inbound || inbound.protocol !== 'vless' || !isObject(inbound.security) || inbound.security.Kind !== 'reality') {
    throw new Error('Select an existing VLESS inbound with REALITY security.');
  }
  if (!isObject(inbound.security.Reality)) throw new Error('Selected security.Reality must be an object.');
  return inbound.security.Reality;
}
export function submitRealityFields(text: string, index: number, edits: FieldEdits) {
  const inbounds = readRealityInbounds(text), reality = readRealityObject(inbounds[index]);
  return applyFields(reality, realityFields, edits) ? stringify(inbounds, null, 2)! : text;
}
