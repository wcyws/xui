import { applyDownloadFields, readDownloadObjects, type DownloadEdit } from './outboundVLESSXHTTPDownloadFields';
import { stringify } from 'lossless-json';
import { isObject, type ProxyOutbound } from './outboundProxyFields';
import { readVLESSUpstreamObjects, readVLESSUpstreamOutbounds } from './outboundVLESSUpstreamFields';
import { applyFields, xhttpGroups, xmuxFields, type FieldEdits } from './xhttpFields';

const outboundHints: Record<string, string> = {
  SessionIDTable: 'Client session generation. For example Base62 or an ASCII character set.',
  SessionIDLength: 'Client session generation length.',
  UplinkHTTPMethod: 'Client request method. Backend checks GET/mode; the original string is kept.',
  UplinkChunkSize: 'Client uplink chunking.',
  NoGRPCHeader: 'Client request header control, independent of the server SSE response header.',
  NoSSEHeader: 'Server SSE response header control; saved/output here, not consumed by the outbound client.',
  ScMaxEachPostBytes: 'Client upload chunk size and server packet upload size limit.',
  ScMinPostsIntervalMs: 'Client upload interval.',
  ScMaxBufferedPosts: 'Server upload queue; saved/output here, not consumed by the outbound client.',
  ScStreamUpServerSecs: 'Server stream-up response timing; saved/output here, not consumed by the outbound client.',
  ServerMaxHeaderBytes: 'Server HTTP header size; saved/output here, not consumed by the outbound client.',
};
export const outboundXHTTPGroups = xhttpGroups.map((group) => ({ ...group,
  fields: group.fields.map((field) => ({ ...field, hint: outboundHints[field.name] ?? field.hint })),
}));
export const readVLESSXHTTPOutbounds = readVLESSUpstreamOutbounds;

export function readVLESSXHTTPObjects(outbound: ProxyOutbound) {
  const { transport, security } = readVLESSUpstreamObjects(outbound);
  if (transport.Kind !== 'xhttp') throw new Error('Selected VLESS transport must be XHTTP.');
  if (outbound.xmux != null && !isObject(outbound.xmux)) throw new Error('Selected XMUX must be an object, absent or null.');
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
