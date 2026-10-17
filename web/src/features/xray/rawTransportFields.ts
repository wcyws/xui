import { stringify } from 'lossless-json';
import { isObject, type ProxyOutbound } from './outboundProxyFields';
import { readVLESSUpstreamObjects, readVLESSUpstreamOutbounds } from './outboundVLESSUpstreamFields';
import { applyFields, fieldEdits, fieldError, readXHTTPInbounds, type FieldDefinition, type FieldEdits, type XHTTPInbound } from './xhttpFields';
import type { PresenceAction } from './finalMaskFields';

type Row = Record<string, unknown>;
export const rawFields: FieldDefinition[] = [{ name: 'AcceptProxyProtocol', kind: 'boolean' }];
export const rawHeaderFields: FieldDefinition[] = [{ name: 'Type', kind: 'string', hint: 'Exact none or http; backend checks the value. none keeps authored request and response but Core ignores them.' }];
export const rawRequestFields: FieldDefinition[] = [{ name: 'Version', kind: 'string' }, { name: 'Method', kind: 'string' }, { name: 'Path', kind: 'strings' }];
export const rawResponseFields: FieldDefinition[] = ['Version', 'Status', 'Reason'].map((name) => ({ name, kind: 'string' }));
export type RawHeadersEdit = { action: 'keep' | 'set' | 'unset'; rows: { name: string; values: string[] }[] };
export type RawEdit = {
  fields: FieldEdits;
  headerAction: PresenceAction; header: FieldEdits;
  requestAction: PresenceAction; request: FieldEdits; requestHeaders: RawHeadersEdit;
  responseAction: PresenceAction; response: FieldEdits; responseHeaders: RawHeadersEdit;
};
function object(value: unknown, path: string): Row {
  if (value != null && !isObject(value)) throw new Error(`${path} must be an object, absent or null.`);
  return (value ?? {}) as Row;
}
function headers(value: unknown, path: string): Row {
  const result = object(value, path);
  if (!Object.values(result).every((list) => Array.isArray(list) && list.every((v) => typeof v === 'string'))) {
    throw new Error(`${path} must map names to ordered string lists.`);
  }
  return result;
}
export function readRawValue(raw: Row) {
  const header = object(raw.Header, 'Raw.Header');
  const request = object(header.Request, 'Raw.Header.Request'), response = object(header.Response, 'Raw.Header.Response');
  if (request.Path != null && (!Array.isArray(request.Path) || !request.Path.every((v) => typeof v === 'string'))) {
    throw new Error('Raw.Header.Request.Path must be an ordered string list, absent or null.');
  }
  headers(request.Headers, 'Raw.Header.Request.Headers'); headers(response.Headers, 'Raw.Header.Response.Headers');
  return { raw, header, request, response };
}
export const readRawInbounds = readXHTTPInbounds;
export const readRawOutbounds = readVLESSUpstreamOutbounds;
export function readInboundRawObjects(inbound: XHTTPInbound) {
  if (inbound.protocol !== 'vless' || !isObject(inbound.transport) || inbound.transport.Kind !== 'raw' || !isObject(inbound.transport.Raw)) {
    throw new Error('Selected VLESS transport must have an existing RAW object.');
  }
  return { ...readRawValue(inbound.transport.Raw), transport: inbound.transport, security: object(inbound.security, 'security') };
}
export function readOutboundRawObjects(outbound: ProxyOutbound) {
  const { transport, security } = readVLESSUpstreamObjects(outbound);
  if (transport.Kind !== 'raw') throw new Error('Selected VLESS transport must be RAW.');
  return { ...readRawValue(transport.Raw as Row), transport, security };
}
export function rawEdit(raw: Row): RawEdit {
  const { header, request, response } = readRawValue(raw);
  const edits = (value: unknown): RawHeadersEdit => ({ action: 'keep', rows: Object.entries((value ?? {}) as Record<string, string[]>).map(([name, values]) => ({ name, values: [...values] })) });
  return { fields: fieldEdits(raw, rawFields), headerAction: 'keep', header: fieldEdits(header, rawHeaderFields),
    requestAction: 'keep', request: fieldEdits(request, rawRequestFields), requestHeaders: edits(request.Headers),
    responseAction: 'keep', response: fieldEdits(response, rawResponseFields), responseHeaders: edits(response.Headers) };
}
export function rawInvalid(edit: RawEdit): boolean {
  const invalid = (defs: FieldDefinition[], fields: FieldEdits) => defs.some((d) => fieldError(d, fields[d.name]));
  const duplicate = (headers: RawHeadersEdit) => headers.action === 'set' && new Set(headers.rows.map((r) => r.name)).size !== headers.rows.length;
  return invalid(rawFields, edit.fields) || (edit.headerAction === 'use' && (invalid(rawHeaderFields, edit.header) ||
    (edit.requestAction === 'use' && (invalid(rawRequestFields, edit.request) || duplicate(edit.requestHeaders))) ||
    (edit.responseAction === 'use' && (invalid(rawResponseFields, edit.response) || duplicate(edit.responseHeaders)))));
}
function presence(parent: Row, name: string, action: PresenceAction, value: () => Row) {
  if (action === 'unset') delete parent[name];
  else if (action === 'use') parent[name] = value();
}
function applyHeaders(parent: Row, edit: RawHeadersEdit) {
  if (edit.action === 'unset') delete parent.Headers;
  else if (edit.action === 'set') parent.Headers = Object.fromEntries(edit.rows.map((r) => [r.name, [...r.values]]));
}
export function applyRawFields(raw: Row, edit: RawEdit): boolean {
  const original = readRawValue(raw), before = stringify(raw);
  applyFields(raw, rawFields, edit.fields);
  presence(raw, 'Header', edit.headerAction, () => {
    const header = { ...original.header }; applyFields(header, rawHeaderFields, edit.header);
    presence(header, 'Request', edit.requestAction, () => {
      const request = { ...original.request }; applyFields(request, rawRequestFields, edit.request); applyHeaders(request, edit.requestHeaders); return request;
    });
    presence(header, 'Response', edit.responseAction, () => {
      const response = { ...original.response }; applyFields(response, rawResponseFields, edit.response); applyHeaders(response, edit.responseHeaders); return response;
    });
    return header;
  });
  return before !== stringify(raw);
}
export function submitInboundRawFields(text: string, index: number, edit: RawEdit) {
  const rows = readRawInbounds(text), { raw } = readInboundRawObjects(rows[index]);
  return applyRawFields(raw, edit) ? stringify(rows, null, 2)! : text;
}
export function submitOutboundRawFields(text: string, index: number, edit: RawEdit) {
  const rows = readRawOutbounds(text), { raw } = readOutboundRawObjects(rows[index]);
  return applyRawFields(raw, edit) ? stringify(rows, null, 2)! : text;
}
