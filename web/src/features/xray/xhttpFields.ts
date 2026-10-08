import { isLosslessNumber, LosslessNumber, parse, stringify } from 'lossless-json';

export type FieldDefinition = { name: string; kind: 'string' | 'mode' | 'boolean' | 'range' | 'int16' | 'int32' | 'int64' | 'uint32' | 'uint64' | 'port' | 'strings' | 'headers'; hint?: string; multiline?: boolean; sensitive?: boolean };
export const xhttpGroups: { title: string; fields: FieldDefinition[] }[] = [
  { title: 'Common', fields: [{ name: 'Host', kind: 'string' }, { name: 'Path', kind: 'string' }, { name: 'Mode', kind: 'mode' }] },
  { title: 'Padding', fields: [
    { name: 'XPaddingBytes', kind: 'range' }, { name: 'XPaddingObfsMode', kind: 'boolean' },
    { name: 'XPaddingKey', kind: 'string' }, { name: 'XPaddingHeader', kind: 'string' },
    { name: 'XPaddingPlacement', kind: 'string', hint: 'cookie, header, query or queryInHeader' },
    { name: 'XPaddingMethod', kind: 'string', hint: 'repeat-x or tokenish' },
  ] },
  { title: 'Session and sequence', fields: [
    { name: 'SessionIDPlacement', kind: 'string', hint: 'path, cookie, header or query' },
    { name: 'SessionIDKey', kind: 'string' },
    { name: 'SessionIDTable', kind: 'string', hint: 'Client session generation; saved/output only on this inbound. For example Base62 or an ASCII character set.' },
    { name: 'SessionIDLength', kind: 'range', hint: 'Client session generation; saved/output only on this inbound.' },
    { name: 'SeqPlacement', kind: 'string', hint: 'path, cookie, header or query' }, { name: 'SeqKey', kind: 'string' },
  ] },
  { title: 'Uplink and client requests', fields: [
    { name: 'UplinkDataPlacement', kind: 'string', hint: 'auto, body, cookie or header; backend checks the mode combination.' },
    { name: 'UplinkDataKey', kind: 'string' },
    { name: 'UplinkHTTPMethod', kind: 'string', hint: 'Client request method; saved/output only on this inbound. Backend checks GET/mode.' },
    { name: 'UplinkChunkSize', kind: 'range', hint: 'Client chunking; saved/output only on this inbound.' },
    { name: 'Headers', kind: 'headers', hint: 'Client request headers, not server response headers. Use Host separately; backend rejects a Host header.' },
    { name: 'NoGRPCHeader', kind: 'boolean', hint: 'Client request header control; saved/output only on this inbound.' },
  ] },
  { title: 'Server and client tuning', fields: [
    { name: 'NoSSEHeader', kind: 'boolean', hint: 'Inbound SSE response header control.' },
    { name: 'ScMaxEachPostBytes', kind: 'range' },
    { name: 'ScMinPostsIntervalMs', kind: 'range', hint: 'Client upload interval; saved/output only on this inbound.' },
    { name: 'ScMaxBufferedPosts', kind: 'int64' }, { name: 'ScStreamUpServerSecs', kind: 'range' },
    { name: 'ServerMaxHeaderBytes', kind: 'int32' },
  ] },
];
export const xmuxFields: FieldDefinition[] = [
  { name: 'maxConcurrency', kind: 'string' }, { name: 'maxConnections', kind: 'string' },
  { name: 'cMaxReuseTimes', kind: 'string' }, { name: 'hMaxRequestTimes', kind: 'string' },
  { name: 'hMaxReusableSecs', kind: 'string' }, { name: 'hKeepAlivePeriod', kind: 'int64' },
];
export type FieldEdit = { action: 'keep' | 'set' | 'unset'; text: string; rangeType: 'integer' | 'text'; headers: [string, string][]; strings?: string[] };
export type FieldEdits = Record<string, FieldEdit>;
type Row = Record<string, unknown>;
export type XHTTPInbound = Row & { id: string; tag: string; protocol: string; transport: Row };
const isObject = (value: unknown): value is Row => value !== null && typeof value === 'object' && !Array.isArray(value) && !isLosslessNumber(value);

export function readXHTTPInbounds(text: string): XHTTPInbound[] {
  const value = parse(text);
  if (!Array.isArray(value) || !value.every((row) => isObject(row) &&
      ['id', 'tag', 'protocol'].every((field) => typeof row[field] === 'string'))) {
    throw new Error('inbounds must be an array with string id, tag and protocol fields.');
  }
  return value as XHTTPInbound[];
}
export function readXHTTPObjects(inbound: XHTTPInbound) {
  if (!isObject(inbound.transport) || !isObject(inbound.transport.XHTTP)) {
    throw new Error('Selected transport and XHTTP must be objects.');
  }
  if (inbound.xmux != null && !isObject(inbound.xmux)) throw new Error('Selected XMUX must be an object, absent or null.');
  return { xhttp: inbound.transport.XHTTP, xmux: (inbound.xmux ?? {}) as Row };
}
export function originalValue(object: Row, name: string) {
  if (!Object.hasOwn(object, name)) return 'absent';
  return stringify(object[name]) ?? 'absent';
}
export function fieldEdits(object: Row, definitions: FieldDefinition[]): FieldEdits {
  return Object.fromEntries(definitions.map(({ name }) => {
    const value = object[name];
    return [name, { action: 'keep', text: typeof value === 'string' ? value :
      typeof value === 'boolean' ? String(value) : isLosslessNumber(value) || typeof value === 'number' ? String(value) : '',
      rangeType: typeof value === 'string' ? 'text' : 'integer',
      strings: Array.isArray(value) && value.every((entry) => typeof entry === 'string') ? [...value] : [],
      headers: isObject(value) && Object.values(value).every((entry) => typeof entry === 'string') ? Object.entries(value) as [string, string][] : [] }];
  }));
}
function integer(text: string, bits: 16 | 32 | 64, json: boolean) {
  const match = (json ? /^-?(0|[1-9]\d*)$/ : /^[+-]?\d+$/).exec(text);
  if (!match || match[0] !== text) throw new Error('Use a decimal integer, without spaces, decimals or exponent.');
  const number = BigInt(text), limit = 1n << BigInt(bits - 1);
  if (number < -limit || number >= limit) throw new Error(`Integer must fit signed int${bits}.`);
  return json ? new LosslessNumber(text) : number;
}
function setValue(definition: FieldDefinition, edit: FieldEdit): unknown {
  switch (definition.kind) {
    case 'uint32': case 'uint64': case 'port': {
      const match = /^(0|[1-9]\d*)$/.exec(edit.text);
      if (!match || match[0] !== edit.text) throw new Error('Use an unsigned decimal JSON integer, without signs, spaces, decimals or exponent.');
      if (definition.kind === 'port' && (BigInt(edit.text) < 1n || BigInt(edit.text) > 65535n)) throw new Error('Port must be 1..65535.');
      const max = definition.kind === 'uint64' ? 18446744073709551615n : 4294967295n;
      if (BigInt(edit.text) > max) throw new Error(`Integer must fit ${definition.kind} (0..${max}).`);
      return new LosslessNumber(edit.text);
    }
    case 'int16': return integer(edit.text, 16, true);
    case 'int32': return integer(edit.text, 32, true);
    case 'int64': return integer(edit.text, 64, true);
    case 'range': {
      if (edit.rangeType === 'integer') return integer(edit.text, 32, true);
      if (edit.text !== '') {
        const match = /^([+-]?\d+)(?:-([+-]?\d+))?$/.exec(edit.text);
        if (!match || match[0] !== edit.text) throw new Error('Range text must be empty, a signed integer or left-right.');
        integer(match[1], 32, false);
        if (match[2] !== undefined) integer(match[2], 32, false);
      }
      return edit.text;
    }
    case 'boolean':
      if (edit.text !== 'true' && edit.text !== 'false') throw new Error('Choose true or false.');
      return edit.text === 'true';
    case 'mode':
      if (!['', 'auto', 'packet-up', 'stream-up', 'stream-one'].includes(edit.text)) throw new Error('Choose an XHTTP mode or an empty string.');
      return edit.text;
    case 'headers': return Object.fromEntries(edit.headers);
    case 'strings': return [...(edit.strings ?? [])];
    default: return edit.text;
  }
}
export function fieldError(definition: FieldDefinition, edit: FieldEdit): string | null {
  if (edit.action !== 'set') return null;
  try { setValue(definition, edit); return null; }
  catch (cause) { return cause instanceof Error ? cause.message : String(cause); }
}
export function applyFields(object: Row, definitions: FieldDefinition[], edits: FieldEdits) {
  let changed = false;
  for (const definition of definitions) {
    const edit = edits[definition.name];
    if (edit.action === 'keep') continue;
    if (edit.action === 'unset') {
      if (Object.hasOwn(object, definition.name)) { delete object[definition.name]; changed = true; }
    } else {
      const value = setValue(definition, edit);
      if (!Object.hasOwn(object, definition.name) || stringify(object[definition.name]) !== stringify(value)) {
        object[definition.name] = value;
        changed = true;
      }
    }
  }
  return changed;
}
export function submitXHTTPFields(text: string, index: number, xhttpEdits: FieldEdits, xmuxEdits: FieldEdits) {
  const inbounds = readXHTTPInbounds(text), inbound = inbounds[index];
  const { xhttp, xmux } = readXHTTPObjects(inbound);
  const xhttpChanged = applyFields(xhttp, xhttpGroups.flatMap((group) => group.fields), xhttpEdits);
  const xmuxChanged = applyFields(xmux, xmuxFields, xmuxEdits);
  if (xmuxChanged) inbound.xmux = xmux;
  return xhttpChanged || xmuxChanged ? stringify(inbounds, null, 2)! : text;
}
