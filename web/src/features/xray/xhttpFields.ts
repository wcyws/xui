import { isLosslessNumber, LosslessNumber, parse, stringify } from 'lossless-json';

export type FieldDefinition = { name: string; kind: 'string' | 'mode' | 'boolean' | 'range' | 'int16' | 'int32' | 'int64' | 'uint32' | 'uint64' | 'port' | 'strings' | 'headers'; hint?: string; multiline?: boolean; sensitive?: boolean };
export const xhttpGroups: { title: string; fields: FieldDefinition[] }[] = [
  { title: '通用设置', fields: [{ name: 'Host', kind: 'string' }, { name: 'Path', kind: 'string' }, { name: 'Mode', kind: 'mode' }] },
  { title: '填充设置', fields: [
    { name: 'XPaddingBytes', kind: 'range' }, { name: 'XPaddingObfsMode', kind: 'boolean' },
    { name: 'XPaddingKey', kind: 'string' }, { name: 'XPaddingHeader', kind: 'string' },
    { name: 'XPaddingPlacement', kind: 'string', hint: '可选 cookie、header、query 或 queryInHeader' },
    { name: 'XPaddingMethod', kind: 'string', hint: '可选 repeat-x 或 tokenish' },
  ] },
  { title: '会话与序号', fields: [
    { name: 'SessionIDPlacement', kind: 'string', hint: '可选 path、cookie、header 或 query' },
    { name: 'SessionIDKey', kind: 'string' },
    { name: 'SessionIDTable', kind: 'string', hint: '客户端会话生成方式，例如 Base62 或 ASCII 字符集。在此入站仅保存并输出。' },
    { name: 'SessionIDLength', kind: 'range', hint: '客户端会话生成设置，在此入站仅保存并输出。' },
    { name: 'SeqPlacement', kind: 'string', hint: '可选 path、cookie、header 或 query' }, { name: 'SeqKey', kind: 'string' },
  ] },
  { title: '上行与客户端请求', fields: [
    { name: 'UplinkDataPlacement', kind: 'string', hint: '可选 auto、body、cookie 或 header，后端校验模式组合。' },
    { name: 'UplinkDataKey', kind: 'string' },
    { name: 'UplinkHTTPMethod', kind: 'string', hint: '客户端请求方法，在此入站仅保存并输出。后端校验 GET 与模式的组合。' },
    { name: 'UplinkChunkSize', kind: 'range', hint: '客户端分块，在此入站仅保存并输出。' },
    { name: 'Headers', kind: 'headers', hint: '客户端请求头。Host 须单独填写，后端会拒绝在列表中设置 Host。' },
    { name: 'NoGRPCHeader', kind: 'boolean', hint: '客户端请求头控制，在此入站仅保存并输出。' },
  ] },
  { title: '服务端与客户端调优', fields: [
    { name: 'NoSSEHeader', kind: 'boolean', hint: '入站 SSE 响应头控制。' },
    { name: 'ScMaxEachPostBytes', kind: 'range' },
    { name: 'ScMinPostsIntervalMs', kind: 'range', hint: '客户端上传间隔，在此入站仅保存并输出。' },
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
    throw new Error('inbounds 必须是数组，各项 id、tag 和 protocol 均为字符串。');
  }
  return value as XHTTPInbound[];
}
export function readXHTTPObjects(inbound: XHTTPInbound) {
  if (!isObject(inbound.transport) || !isObject(inbound.transport.XHTTP)) {
    throw new Error('所选传输配置和 XHTTP 必须是对象。');
  }
  if (inbound.xmux != null && !isObject(inbound.xmux)) throw new Error('所选 XMUX 必须是对象、缺失或 null。');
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
  if (!match || match[0] !== text) throw new Error('请输入十进制整数，不含空格、小数或指数。');
  const number = BigInt(text), limit = 1n << BigInt(bits - 1);
  if (number < -limit || number >= limit) throw new Error(`整数必须符合有符号 int${bits}.`);
  return json ? new LosslessNumber(text) : number;
}
function setValue(definition: FieldDefinition, edit: FieldEdit): unknown {
  switch (definition.kind) {
    case 'uint32': case 'uint64': case 'port': {
      const match = /^(0|[1-9]\d*)$/.exec(edit.text);
      if (!match || match[0] !== edit.text) throw new Error('请输入无符号十进制 JSON 整数，不含符号、空格、小数或指数。');
      if (definition.kind === 'port' && (BigInt(edit.text) < 1n || BigInt(edit.text) > 65535n)) throw new Error('端口范围为 1 至 65535。');
      const max = definition.kind === 'uint64' ? 18446744073709551615n : 4294967295n;
      if (BigInt(edit.text) > max) throw new Error(`整数须符合类型范围： ${definition.kind} (0..${max}).`);
      return new LosslessNumber(edit.text);
    }
    case 'int16': return integer(edit.text, 16, true);
    case 'int32': return integer(edit.text, 32, true);
    case 'int64': return integer(edit.text, 64, true);
    case 'range': {
      if (edit.rangeType === 'integer') return integer(edit.text, 32, true);
      if (edit.text !== '') {
        const match = /^([+-]?\d+)(?:-([+-]?\d+))?$/.exec(edit.text);
        if (!match || match[0] !== edit.text) throw new Error('范围文本须为空、有符号整数或“左端-右端”。');
        integer(match[1], 32, false);
        if (match[2] !== undefined) integer(match[2], 32, false);
      }
      return edit.text;
    }
    case 'boolean':
      if (edit.text !== 'true' && edit.text !== 'false') throw new Error('请选择 true 或 false。');
      return edit.text === 'true';
    case 'mode':
      if (!['', 'auto', 'packet-up', 'stream-up', 'stream-one'].includes(edit.text)) throw new Error('请选择 XHTTP 模式或留空。');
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
