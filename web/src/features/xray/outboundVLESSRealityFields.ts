import { stringify } from 'lossless-json';
import { vlessRealityFields } from './outboundVLESSConnectionFields';
import { readVLESSUpstreamObjects, readVLESSUpstreamOutbounds } from './outboundVLESSUpstreamFields';
import { applyFields, type FieldEdits } from './xhttpFields';

export { vlessRealityFields };

export function readOutboundVLESSRealityObjects(outbound: ReturnType<typeof readVLESSUpstreamOutbounds>[number]) {
  const objects = readVLESSUpstreamObjects(outbound);
  if (objects.transport.Kind !== 'xhttp' && objects.transport.Kind !== 'grpc') {
    throw new Error('Selected ordinary VLESS transport must be XHTTP or gRPC.');
  }
  if (objects.security.Kind !== 'reality') throw new Error('Selected ordinary VLESS security must be REALITY with Kind reality.');
  return { ...objects, reality: objects.security.Reality as Record<string, unknown> };
}

export function submitOutboundVLESSRealityFields(text: string, index: number, edits: FieldEdits) {
  const outbounds = readVLESSUpstreamOutbounds(text);
  const { reality } = readOutboundVLESSRealityObjects(outbounds[index]);
  return applyFields(reality, vlessRealityFields, edits) ? stringify(outbounds, null, 2)! : text;
}
