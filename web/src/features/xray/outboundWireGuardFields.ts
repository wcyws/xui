import { isLosslessNumber, parse, stringify } from 'lossless-json';
import { applyFields, fieldEdits, fieldError, type FieldDefinition, type FieldEdit, type FieldEdits } from './xhttpFields';
import type { PresenceAction, Row } from './finalMaskFields';

export type WireGuardOutbound = Row & { id: string; tag: string; protocol: string };
export const wireGuardFields: FieldDefinition[] = [
  { name: 'private_key', kind: 'string', sensitive: true }, { name: 'mtu', kind: 'int32' },
  { name: 'no_kernel_tun', kind: 'boolean' }, { name: 'domain_strategy', kind: 'string' },
];
export const wireGuardPeerFields: FieldDefinition[] = [
  { name: 'endpoint', kind: 'string' }, { name: 'public_key', kind: 'string' },
  { name: 'pre_shared_key', kind: 'string', sensitive: true },
];
export type AddressEdit = { key: number; value: string };
export type PeerEdit = { key: number; original: Row; fields: FieldEdits };
export type WireGuardEdit = {
  fields: FieldEdits; reserved: FieldEdit;
  addresses: { action: PresenceAction; rows: AddressEdit[]; nextKey: number };
  peers: { action: PresenceAction; rows: PeerEdit[]; nextKey: number };
};
const isObject = (value: unknown): value is Row => value !== null && typeof value === 'object' && !Array.isArray(value) && !isLosslessNumber(value);
export function readWireGuardOutbounds(text: string): WireGuardOutbound[] {
  const rows = parse(text);
  if (!Array.isArray(rows) || !rows.every((row) => isObject(row) && ['id', 'tag', 'protocol'].every((name) => typeof row[name] === 'string'))) {
    throw new Error('outbounds must be an array with string id, tag and protocol fields.');
  }
  return rows as WireGuardOutbound[];
}
export function readWireGuardObject(outbound: WireGuardOutbound): Row {
  const value = outbound.wireguard;
  if (!isObject(value)) throw new Error('Selected WireGuard configuration must be an object.');
  if (value.addresses != null && (!Array.isArray(value.addresses) || !value.addresses.every((entry) => typeof entry === 'string'))) {
    throw new Error('addresses must be a string list, absent or null.');
  }
  if (value.peers != null && (!Array.isArray(value.peers) || !value.peers.every(isObject))) {
    throw new Error('peers must be an object list, absent or null.');
  }
  if (value.reserved != null && typeof value.reserved !== 'string') throw new Error('reserved must be a Base64 string, absent or null.');
  return value;
}
export function reservedBytes(value: string): number[] | null {
  // Go's encoding/base64 ignores CR/LF but requires padded standard Base64.
  const text = value.replace(/[\r\n]/g, '');
  const match = /^(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?$/.exec(text);
  if (!match || match[0] !== text) return null;
  return Array.from(atob(text), (char) => char.charCodeAt(0));
}
export function encodeReserved(text: string): string {
  if (text === '') return '';
  const parts = text.split(',');
  if (parts.length !== 3 || parts.some((part) => {
    const match = /^[\t\n\v\f\r ]*\d+[\t\n\v\f\r ]*$/.exec(part);
    return !match || match[0] !== part || Number(part) > 255;
  })) throw new Error('Use an empty value or three comma-separated decimal bytes (0..255).');
  return btoa(String.fromCharCode(...parts.map(Number)));
}
export function reservedError(edit: FieldEdit): string | null {
  if (edit.action !== 'set') return null;
  try { encodeReserved(edit.text); return null; }
  catch (cause) { return cause instanceof Error ? cause.message : String(cause); }
}
export function newWireGuardPeer(key: number, original: Row = {}): PeerEdit {
  return { key, original, fields: fieldEdits(original, wireGuardPeerFields) };
}
export function wireGuardEdit(value: Row): WireGuardEdit {
  const addresses = (value.addresses ?? []) as string[], peers = (value.peers ?? []) as Row[];
  const bytes = typeof value.reserved === 'string' ? reservedBytes(value.reserved) : null;
  return {
    fields: fieldEdits(value, wireGuardFields),
    reserved: { ...fieldEdits({}, [{ name: 'reserved', kind: 'string' }]).reserved, text: bytes?.join(',') ?? '' },
    addresses: { action: 'keep', rows: addresses.map((value, key) => ({ key, value })), nextKey: addresses.length },
    peers: { action: 'keep', rows: peers.map((row, key) => newWireGuardPeer(key, row)), nextKey: peers.length },
  };
}
export function wireGuardInvalid(edit: WireGuardEdit): boolean {
  return wireGuardFields.some((d) => fieldError(d, edit.fields[d.name])) || !!reservedError(edit.reserved) ||
    (edit.peers.action === 'use' && edit.peers.rows.some((row) => wireGuardPeerFields.some((d) => fieldError(d, row.fields[d.name]))));
}
export function submitWireGuardFields(text: string, index: number, edit: WireGuardEdit): string {
  const rows = readWireGuardOutbounds(text), value = readWireGuardObject(rows[index]);
  const before = stringify(value);
  applyFields(value, wireGuardFields, edit.fields);
  if (edit.reserved.action === 'unset') delete value.reserved;
  else if (edit.reserved.action === 'set') value.reserved = encodeReserved(edit.reserved.text);
  if (edit.addresses.action === 'unset') delete value.addresses;
  else if (edit.addresses.action === 'use') value.addresses = edit.addresses.rows.map((row) => row.value);
  if (edit.peers.action === 'unset') delete value.peers;
  else if (edit.peers.action === 'use') value.peers = edit.peers.rows.map((row) => {
    const next = { ...row.original }; applyFields(next, wireGuardPeerFields, row.fields); return next;
  });
  return before === stringify(value) ? text : stringify(rows, null, 2)!;
}
