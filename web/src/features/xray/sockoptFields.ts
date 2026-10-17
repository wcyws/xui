import { isLosslessNumber, LosslessNumber, stringify } from 'lossless-json';
import { applyFields, fieldEdits, fieldError, readXHTTPInbounds, type FieldDefinition, type FieldEdits } from './xhttpFields';

type Row = Record<string, unknown>;
export type ObjectAction = 'keep' | 'use' | 'unset';
export type SockoptInbound = Row & { id: string; tag: string; protocol: string; transport?: Row; security?: Row };
export const sockoptGroups: { title: string; fields: FieldDefinition[] }[] = [
  { title: 'Common socket options', fields: [
    { name: 'mark', kind: 'int32' }, { name: 'tproxy', kind: 'string', hint: 'For example off, redirect or tproxy.' },
    { name: 'acceptProxyProtocol', kind: 'boolean' },
    { name: 'domainStrategy', kind: 'string', hint: 'For example AsIs, UseIP, UseIPv6v4, UseIPv6, UseIPv4v6, UseIPv4 or the Force variants. Backend checks the strategy.' },
    { name: 'dialerProxy', kind: 'string' },
  ] },
  { title: 'TCP and interface', fields: [
    { name: 'tcpKeepAliveInterval', kind: 'int32' }, { name: 'tcpKeepAliveIdle', kind: 'int32' },
    { name: 'tcpCongestion', kind: 'string', hint: 'For example bbr, cubic or reno.' },
    { name: 'tcpWindowClamp', kind: 'int32' }, { name: 'tcpMaxSeg', kind: 'int32' },
    { name: 'penetrate', kind: 'boolean' }, { name: 'tcpUserTimeout', kind: 'int32' },
    { name: 'v6only', kind: 'boolean' }, { name: 'interface', kind: 'string' }, { name: 'tcpMptcp', kind: 'boolean' },
    { name: 'addressPortStrategy', kind: 'string', hint: 'For example none, SrvPortOnly, SrvAddressOnly, SrvPortAndAddress, TxtPortOnly, TxtAddressOnly or TxtPortAndAddress. Backend checks the strategy.' },
  ] },
];
export const sockoptScalars = sockoptGroups.flatMap((group) => group.fields);
export const happyEyeballsFields: FieldDefinition[] = [
  { name: 'prioritizeIPv6', kind: 'boolean' }, { name: 'tryDelayMs', kind: 'uint64' },
  { name: 'interleave', kind: 'uint32' }, { name: 'maxConcurrentTry', kind: 'uint32' },
];
export const customSockoptFields: FieldDefinition[] = ['system', 'network', 'level', 'opt', 'value', 'type'].map((name) => ({ name, kind: 'string' }));
export const xffField: FieldDefinition = { name: 'trustedXForwardedFor', kind: 'strings' };
export type CustomSockoptEdit = { key: number; original: Row; edits: FieldEdits };
export type FastOpenEdit = { action: 'keep' | 'set' | 'unset'; type: 'boolean' | 'number'; booleanText: string; numberText: string };
const isObject = (value: unknown): value is Row => value !== null && typeof value === 'object' && !Array.isArray(value) && !isLosslessNumber(value);
export const readSockoptInbounds: (text: string) => SockoptInbound[] = readXHTTPInbounds;
export function readSockoptObject(inbound: SockoptInbound) {
  if (!inbound || !['vless', 'hysteria2'].includes(inbound.protocol)) throw new Error('Select an existing VLESS or Hysteria2.');
  return readSockoptValue(inbound.sockopt);
}
export function readSockoptValue(value: unknown) {
  if (value != null && !isObject(value)) throw new Error('Selected sockopt must be an object, absent or null.');
  const sockopt = (value ?? {}) as Row;
  if (sockopt.happyEyeballs != null && !isObject(sockopt.happyEyeballs)) throw new Error('happyEyeballs must be an object, absent or null.');
  if (sockopt.customSockopt != null && (!Array.isArray(sockopt.customSockopt) || !sockopt.customSockopt.every(isObject))) throw new Error('customSockopt must be an array of objects, absent or null.');
  return sockopt;
}
export function customSockoptEdits(sockopt: Row): CustomSockoptEdit[] {
  return ((sockopt.customSockopt ?? []) as Row[]).map((original, key) => ({ key, original, edits: fieldEdits(original, customSockoptFields) }));
}
export function fastOpenEdit(sockopt: Row): FastOpenEdit {
  const value = sockopt.tcpFastOpen;
  const number = isLosslessNumber(value) || typeof value === 'number';
  return { action: 'keep', type: number ? 'number' : 'boolean', booleanText: typeof value === 'boolean' ? String(value) : '', numberText: number ? String(value) : '' };
}
function fastOpenValue(edit: FastOpenEdit) {
  if (edit.type === 'boolean') {
    if (!['true', 'false'].includes(edit.booleanText)) throw new Error('Choose true or false.');
    return edit.booleanText === 'true';
  }
  const match = /^-?(0|[1-9]\d*)(\.\d+)?([eE][+-]?\d+)?$/.exec(edit.numberText);
  if (!match || match[0] !== edit.numberText || !Number.isFinite(Number(edit.numberText))) throw new Error('Use a finite JSON number, without surrounding spaces.');
  return new LosslessNumber(edit.numberText);
}
export function fastOpenError(edit: FastOpenEdit): string | null {
  if (edit.action !== 'set') return null;
  try { fastOpenValue(edit); return null; } catch (cause) { return cause instanceof Error ? cause.message : String(cause); }
}
function writeValue(object: Row, name: string, value: unknown) {
  if (Object.hasOwn(object, name) && stringify(object[name]) === stringify(value)) return false;
  object[name] = value; return true;
}
function removeValue(object: Row, name: string) {
  if (!Object.hasOwn(object, name)) return false;
  delete object[name]; return true;
}
export function submitSockoptFields(text: string, index: number, action: ObjectAction, edits: FieldEdits, fastOpen: FastOpenEdit,
  heAction: ObjectAction, heEdits: FieldEdits, customAction: ObjectAction, entries: CustomSockoptEdit[]) {
  const inbounds = readSockoptInbounds(text);
  return applySockoptFields(inbounds[index], action, edits, fastOpen, heAction, heEdits, customAction, entries) ? stringify(inbounds, null, 2)! : text;
}
export function applySockoptFields(inbound: SockoptInbound, action: ObjectAction, edits: FieldEdits, fastOpen: FastOpenEdit,
  heAction: ObjectAction, heEdits: FieldEdits, customAction: ObjectAction, entries: CustomSockoptEdit[]) {
  readSockoptObject(inbound);
  return applySockoptValue(inbound, action, edits, fastOpen, heAction, heEdits, customAction, entries);
}
export function applySockoptValue(inbound: Row, action: ObjectAction, edits: FieldEdits, fastOpen: FastOpenEdit,
  heAction: ObjectAction, heEdits: FieldEdits, customAction: ObjectAction, entries: CustomSockoptEdit[]) {
  const original = readSockoptValue(inbound.sockopt);
  if (action === 'keep') return false;
  if (action === 'unset') return removeValue(inbound, 'sockopt');
  const sockopt = { ...original };
  applyFields(sockopt, [...sockoptScalars, xffField], edits);
  if (fastOpen.action === 'set') writeValue(sockopt, 'tcpFastOpen', fastOpenValue(fastOpen));
  else if (fastOpen.action === 'unset') removeValue(sockopt, 'tcpFastOpen');
  if (heAction === 'unset') removeValue(sockopt, 'happyEyeballs');
  else if (heAction === 'use') {
    const he = { ...((sockopt.happyEyeballs ?? {}) as Row) };
    applyFields(he, happyEyeballsFields, heEdits); writeValue(sockopt, 'happyEyeballs', he);
  }
  if (customAction === 'unset') removeValue(sockopt, 'customSockopt');
  else if (customAction === 'use') writeValue(sockopt, 'customSockopt', entries.map((entry) => {
    const value = { ...entry.original }; applyFields(value, customSockoptFields, entry.edits); return value;
  }));
  return writeValue(inbound, 'sockopt', sockopt);
}

export type SockoptEdit = {
  action: ObjectAction; edits: FieldEdits; fastOpen: FastOpenEdit;
  heAction: ObjectAction; heEdits: FieldEdits; customAction: ObjectAction;
  entries: CustomSockoptEdit[]; nextKey: number;
};
export function sockoptValueEdit(value: unknown): SockoptEdit {
  const sockopt = readSockoptValue(value);
  const entries = customSockoptEdits(sockopt);
  return { action: 'keep', edits: fieldEdits(sockopt, [...sockoptScalars, xffField]), fastOpen: fastOpenEdit(sockopt),
    heAction: 'keep', heEdits: fieldEdits((sockopt.happyEyeballs ?? {}) as Row, happyEyeballsFields),
    customAction: 'keep', entries, nextKey: entries.length };
}
export function sockoptValueInvalid(edit: SockoptEdit): boolean {
  return edit.action === 'use' && (!!fastOpenError(edit.fastOpen) || [...sockoptScalars, xffField].some(d => fieldError(d, edit.edits[d.name])) ||
    (edit.heAction === 'use' && happyEyeballsFields.some(d => fieldError(d, edit.heEdits[d.name]))) ||
    (edit.customAction === 'use' && edit.entries.some(row => customSockoptFields.some(d => fieldError(d, row.edits[d.name])))));
}
