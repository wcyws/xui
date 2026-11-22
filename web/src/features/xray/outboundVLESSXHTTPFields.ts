import { applyDownloadFields, readDownloadObjects, type DownloadEdit } from './outboundVLESSXHTTPDownloadFields';
import { stringify } from 'lossless-json';
import { isObject, type ProxyOutbound } from './outboundProxyFields';
import { readVLESSUpstreamObjects, readVLESSUpstreamOutbounds } from './outboundVLESSUpstreamFields';
import { applyFields, xhttpGroups, xmuxFields, type FieldEdits } from './xhttpFields';

const outboundHints: Record<string, string> = {
  SessionIDTable: '客户端会话生成方式，例如 Base62 或 ASCII 字符集。',
  SessionIDLength: '客户端生成的会话标识长度。',
  UplinkHTTPMethod: '客户端请求方法，按原字符串保存，由后端校验 GET 与模式的组合。',
  UplinkChunkSize: '客户端上行分块。',
  NoGRPCHeader: '客户端请求头控制，与服务端 SSE 响应头分别配置。',
  NoSSEHeader: '服务端 SSE 响应头，保存并输出，出站客户端不使用。',
  ScMaxEachPostBytes: '客户端上传分块大小和服务端上传包大小上限。',
  ScMinPostsIntervalMs: '客户端上传间隔。',
  ScMaxBufferedPosts: '服务端上传队列，保存并输出，出站客户端不使用。',
  ScStreamUpServerSecs: '服务端 stream-up 响应时序，保存并输出，出站客户端不使用。',
  ServerMaxHeaderBytes: '服务端 HTTP 头大小，保存并输出，出站客户端不使用。',
};
export const outboundXHTTPGroups = xhttpGroups.map((group) => ({ ...group,
  fields: group.fields.map((field) => ({ ...field, hint: outboundHints[field.name] ?? field.hint })),
}));
export const readVLESSXHTTPOutbounds = readVLESSUpstreamOutbounds;

export function readVLESSXHTTPObjects(outbound: ProxyOutbound) {
  const { transport, security } = readVLESSUpstreamObjects(outbound);
  if (transport.Kind !== 'xhttp') throw new Error('所选 VLESS 传输必须为 XHTTP。');
  if (outbound.xmux != null && !isObject(outbound.xmux)) throw new Error('所选 XMUX 必须是对象、缺失或 null。');
  readDownloadObjects(outbound.vless as Record<string,unknown>);
  return { transport, security, xhttp: transport.XHTTP as Record<string, unknown>, xmux: (outbound.xmux ?? {}) as Record<string, unknown> };
}

export function submitVLESSXHTTPFields(text: string, index: number, edits: FieldEdits, xmuxEdits: FieldEdits, download?: DownloadEdit) {
  const outbounds = readVLESSXHTTPOutbounds(text), outbound = outbounds[index];
  const { xhttp, xmux } = readVLESSXHTTPObjects(outbound);
  const changed = applyFields(xhttp, outboundXHTTPGroups.flatMap((group) => group.fields), edits);
  const xmuxChanged = applyFields(xmux, xmuxFields, xmuxEdits);
  if (xmuxChanged) outbound.xmux = xmux;
  const downloadChanged=download ? applyDownloadFields(outbound,download) : false;
  return changed || xmuxChanged || downloadChanged ? stringify(outbounds, null, 2)! : text;
}
