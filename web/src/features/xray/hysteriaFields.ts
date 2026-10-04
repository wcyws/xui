import { isLosslessNumber, stringify } from 'lossless-json';
import { applyFields, readXHTTPInbounds, type FieldDefinition, type FieldEdits, type XHTTPInbound } from './xhttpFields';

export const readHysteriaInbounds = readXHTTPInbounds;
export type HysteriaInbound = XHTTPInbound;
export type MasqueradeAction = 'keep' | 'use' | 'unset';
export const timeoutField: FieldDefinition = {
  name: 'UDPIdleTimeout', kind: 'uint32',
  hint: 'Seconds, uint32 (0..4294967295). Saving 0 keeps 0; compilation outputs 60. Backend accepts 0 or 2..600.',
};
export const masqueradeType: FieldDefinition = {
  name: 'Type', kind: 'string', hint: 'Empty, 404, file, proxy or string. Saved exactly as entered; backend checks the type.',
};
export const masqueradeGroups: { title: string; fields: FieldDefinition[] }[] = [
  { title: 'String response', fields: [
    { name: 'Content', kind: 'string', multiline: true, hint: 'Response body; line breaks and empty content are kept.' },
    { name: 'Headers', kind: 'headers', hint: 'Response headers for string masquerade. Keys and values are saved without trimming.' },
    { name: 'StatusCode', kind: 'int32', hint: 'Signed int32. For string, 0 uses the Core default 200 at runtime; backend checks nonzero 100..999. Other types retain this value without consuming it.' },
  ] },
  { title: 'File response', fields: [
    { name: 'Dir', kind: 'string', hint: 'Existing directory read by the Node Core process. This form does not create or distribute files.' },
  ] },
  { title: 'Proxy response', fields: [
    { name: 'URL', kind: 'string', hint: 'Prepared reachable HTTP/HTTPS upstream. This form does not probe or deploy the upstream.' },
    { name: 'RewriteHost', kind: 'boolean', hint: 'Use the upstream Host when true; retain the incoming Host when false.' },
    { name: 'Insecure', kind: 'boolean', hint: 'Skip upstream TLS certificate verification when true. Does not change inbound TLS.' },
  ] },
];
export const masqueradeFields = [masqueradeType, ...masqueradeGroups.flatMap((group) => group.fields)];
const isObject = (value: unknown): value is Record<string, unknown> =>
  value !== null && typeof value === 'object' && !Array.isArray(value) && !isLosslessNumber(value);

export function readHysteriaObjects(inbound: HysteriaInbound) {
  if (!inbound || inbound.protocol !== 'hysteria2' || !isObject(inbound.transport) || inbound.transport.Kind !== 'hysteria') {
    throw new Error('Select an existing Hysteria2 inbound with Hysteria transport.');
  }
  const hysteria = inbound.transport.Hysteria;
  if (!isObject(hysteria)) throw new Error('Selected transport.Hysteria must be an object.');
  if (hysteria.Masquerade != null && !isObject(hysteria.Masquerade)) {
    throw new Error('Selected Masquerade must be an object, absent or null.');
  }
  return { hysteria, masquerade: (hysteria.Masquerade ?? {}) as Record<string, unknown> };
}

export function submitHysteriaFields(text: string, index: number, timeout: FieldEdits, action: MasqueradeAction, members: FieldEdits) {
  const inbounds = readHysteriaInbounds(text);
  const { hysteria, masquerade } = readHysteriaObjects(inbounds[index]);
  let changed = applyFields(hysteria, [timeoutField], timeout);
  if (action === 'unset' && Object.hasOwn(hysteria, 'Masquerade')) {
    delete hysteria.Masquerade;
    changed = true;
  } else if (action === 'use') {
    const membersChanged = applyFields(masquerade, masqueradeFields, members);
    if (hysteria.Masquerade == null || membersChanged) {
      hysteria.Masquerade = masquerade;
      changed = true;
    }
  }
  return changed ? stringify(inbounds, null, 2)! : text;
}
