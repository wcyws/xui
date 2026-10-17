import { stringify } from 'lossless-json';
import { isObject, type ProxyOutbound } from './outboundProxyFields';

import { outboundVLESSTLSFields } from './outboundVLESSTLSFields';
import { vlessRealityFields } from './outboundVLESSRealityFields';
import { applyFields, fieldEdits, fieldError, xhttpGroups, xmuxFields, type FieldDefinition, type FieldEdits } from './xhttpFields';
import {
  applyFinalMaskFields,
  finalMaskValueEdit,
  finalMaskInvalid,
  readFinalMaskValue,
  type FinalMaskEdit,
  type PresenceAction,
  type Row,
} from './finalMaskFields';
import { applySockoptValue, sockoptValueEdit, sockoptValueInvalid, readSockoptValue, type SockoptEdit } from './sockoptFields';

export const downloadEndpointFields: FieldDefinition[] = [
  { name: 'address', kind: 'string' },
  { name: 'port', kind: 'port' },
];
export const downloadSecurityKind: FieldDefinition = { name: 'Kind', kind: 'string' };
const hints: Record<string, string> = {
  NoSSEHeader: 'Server SSE response header; saved and output, not consumed by this client.',
  ScMaxBufferedPosts: 'Server upload queue; saved and output, not consumed by this client.',
  ScStreamUpServerSecs: 'Server response timing; saved and output, not consumed by this client.',
  ServerMaxHeaderBytes: 'Server header limit; saved and output, not consumed by this client.',
  Mode: 'Saved and validated mode. The independent download request uses GET with the parent session.',
  SessionIDTable: 'Saved and output; this download reuses the parent session ID.',
  SessionIDLength: 'Saved and output; this download reuses the parent session ID.',
  SeqPlacement: 'Saved and output; this download GET sends no upload sequence.',
  SeqKey: 'Saved and output; this download GET sends no upload sequence.',
  UplinkDataPlacement: 'Saved and output; this download GET has no upload body.',
  UplinkDataKey: 'Saved and output; this download GET has no upload body.',
  UplinkHTTPMethod: 'Saved and validated; this download request uses GET.',
  UplinkChunkSize: 'Saved and output; this download GET has no upload body.',
  NoGRPCHeader: 'Saved and output; this download GET has no upload body.',
  ScMaxEachPostBytes: 'Saved and output; upload packet size does not control this download GET.',
  ScMinPostsIntervalMs: 'Saved and output; upload interval does not control this download GET.',
};
export const downloadXHTTPGroups = xhttpGroups.map((group) => ({
  ...group,
  fields: group.fields.map((field) => ({ ...field, hint: hints[field.name] ?? field.hint })),
}));
export const downloadXHTTPFields = downloadXHTTPGroups.flatMap((group) => group.fields);
function object(value: unknown, path: string): Row {
  if (value != null && !isObject(value)) throw new Error(`${path} must be an object, absent or null.`);
  return (value ?? {}) as Row;
}
export function readDownloadObjects(endpoint: Row) {
  const download = object(endpoint.download_settings, 'download_settings');
  const transport = object(download.transport, 'download_settings.transport');
  if (transport.Kind != null && transport.Kind !== '' && transport.Kind !== 'xhttp') throw new Error('download_settings transport must be XHTTP.');
  const xhttp = object(transport.XHTTP, 'download_settings.transport.XHTTP');
  const security = object(download.security, 'download_settings.security');
  const tls = object(security.TLS, 'download_settings.security.TLS'),
    reality = object(security.Reality, 'download_settings.security.Reality');
  const xmux = object(download.xmux, 'download_settings.xmux');
  readSockoptValue(download.sockopt);
  readFinalMaskValue(download.final_mask);
  return { download, transport, xhttp, security, tls, reality, xmux };
}
export type DownloadEdit = {
  action: PresenceAction;
  endpoint: FieldEdits;
  xhttpAction: PresenceAction;
  xhttp: FieldEdits;
  securityAction: PresenceAction;
  security: FieldEdits;
  tlsAction: PresenceAction;
  tls: FieldEdits;
  realityAction: PresenceAction;
  reality: FieldEdits;
  sockopt: SockoptEdit;
  finalMask: FinalMaskEdit;
  xmuxAction: PresenceAction;
  xmux: FieldEdits;
};
export function downloadEdit(endpoint: Row): DownloadEdit {
  const o = readDownloadObjects(endpoint);
  return {
    action: 'keep',
    endpoint: fieldEdits(o.download, downloadEndpointFields),
    xhttpAction: 'keep',
    xhttp: fieldEdits(o.xhttp, downloadXHTTPFields),
    securityAction: 'keep',
    security: fieldEdits(o.security, [downloadSecurityKind]),
    tlsAction: 'keep',
    tls: fieldEdits(o.tls, outboundVLESSTLSFields),
    realityAction: 'keep',
    reality: fieldEdits(o.reality, vlessRealityFields),
    sockopt: sockoptValueEdit(o.download.sockopt),
    finalMask: finalMaskValueEdit(o.download.final_mask),
    xmuxAction: 'keep',
    xmux: fieldEdits(o.xmux, xmuxFields),
  };
}
export function downloadInvalid(e: DownloadEdit): boolean {
  const invalid = (defs: FieldDefinition[], edits: FieldEdits) => defs.some((d) => fieldError(d, edits[d.name]));
  return (
    e.action === 'use' &&
    (invalid(downloadEndpointFields, e.endpoint) ||
      (e.xhttpAction === 'use' && invalid(downloadXHTTPFields, e.xhttp)) ||
      (e.securityAction === 'use' &&
        (invalid([downloadSecurityKind], e.security) ||
          (e.tlsAction === 'use' && invalid(outboundVLESSTLSFields, e.tls)) ||
          (e.realityAction === 'use' && invalid(vlessRealityFields, e.reality)))) ||
      sockoptValueInvalid(e.sockopt) ||
      finalMaskInvalid(e.finalMask) ||
      (e.xmuxAction === 'use' && invalid(xmuxFields, e.xmux)))
  );
}
function presence(parent: Row, name: string, action: PresenceAction, value: () => Row) {
  if (action === 'unset') delete parent[name];
  else if (action === 'use') parent[name] = value();
}
export function applyDownloadFields(outbound: ProxyOutbound, e: DownloadEdit): boolean {
  const endpoint = outbound.vless as Row,
    o = readDownloadObjects(endpoint);
  const before = stringify(endpoint.download_settings),
    had = Object.hasOwn(endpoint, 'download_settings');
  presence(endpoint, 'download_settings', e.action, () => {
    const d: Row = { ...o.download };
    applyFields(d, downloadEndpointFields, e.endpoint);
    const t = { ...o.transport };
    if (t.Kind == null || t.Kind === '') {
      t.Kind = 'xhttp';
      t.XHTTP = t.XHTTP ?? {};
      d.transport = t;
    }
    presence(t, 'XHTTP', e.xhttpAction, () => {
      const x = { ...o.xhttp };
      applyFields(x, downloadXHTTPFields, e.xhttp);
      return x;
    });
    if (e.xhttpAction !== 'keep') d.transport = t;
    presence(d, 'security', e.securityAction, () => {
      const s = { ...o.security };
      applyFields(s, [downloadSecurityKind], e.security);
      presence(s, 'TLS', e.tlsAction, () => {
        const tls = { ...o.tls };
        applyFields(tls, outboundVLESSTLSFields, e.tls);
        return tls;
      });
      presence(s, 'Reality', e.realityAction, () => {
        const r = { ...o.reality };
        applyFields(r, vlessRealityFields, e.reality);
        return r;
      });
      return s;
    });
    const s = e.sockopt;
    applySockoptValue(d, s.action, s.edits, s.fastOpen, s.heAction, s.heEdits, s.customAction, s.entries);
    applyFinalMaskFields(d, e.finalMask);
    presence(d, 'xmux', e.xmuxAction, () => {
      const x = { ...o.xmux };
      applyFields(x, xmuxFields, e.xmux);
      return x;
    });
    return d;
  });
  return had !== Object.hasOwn(endpoint, 'download_settings') || before !== stringify(endpoint.download_settings);
}
