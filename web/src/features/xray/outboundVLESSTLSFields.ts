import { stringify } from 'lossless-json';
import { outboundHysteriaTLSFields, outboundHysteriaTLSGroups } from './outboundHysteriaTLSFields';
import { readVLESSUpstreamObjects, readVLESSUpstreamOutbounds } from './outboundVLESSUpstreamFields';
import { applyFields, type FieldEdits } from './xhttpFields';

export const outboundVLESSTLSGroups = outboundHysteriaTLSGroups;
export const outboundVLESSTLSFields = outboundHysteriaTLSFields;

export function readOutboundVLESSTLSObjects(outbound: ReturnType<typeof readVLESSUpstreamOutbounds>[number]) {
  const objects = readVLESSUpstreamObjects(outbound);
  if (objects.security.Kind !== 'tls') throw new Error('Selected ordinary VLESS security must be TLS with Kind tls.');
  return { ...objects, tls: objects.security.TLS as Record<string, unknown> };
}

export function submitOutboundVLESSTLSFields(text: string, index: number, edits: FieldEdits) {
  const outbounds = readVLESSUpstreamOutbounds(text);
  const { tls } = readOutboundVLESSTLSObjects(outbounds[index]);
  return applyFields(tls, outboundVLESSTLSFields, edits) ? stringify(outbounds, null, 2)! : text;
}
