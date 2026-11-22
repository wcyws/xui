import { stringify } from 'lossless-json';
import { vlessRealityFields } from './outboundVLESSConnectionFields';
import { readVLESSUpstreamObjects, readVLESSUpstreamOutbounds } from './outboundVLESSUpstreamFields';
import { applyFields, type FieldEdits } from './xhttpFields';

export { vlessRealityFields };

export function readOutboundVLESSRealityObjects(outbound: ReturnType<typeof readVLESSUpstreamOutbounds>[number]) {
  const objects = readVLESSUpstreamObjects(outbound);
  if (objects.transport.Kind !== 'xhttp' && objects.transport.Kind !== 'grpc') {
    throw new Error('所选普通 VLESS 传输必须是 XHTTP 或 gRPC。');
  }
  if (objects.security.Kind !== 'reality') throw new Error('所选普通 VLESS 安全设置必须是 Kind 为 reality 的 REALITY。');
  return { ...objects, reality: objects.security.Reality as Record<string, unknown> };
}

export function submitOutboundVLESSRealityFields(text: string, index: number, edits: FieldEdits) {
  const outbounds = readVLESSUpstreamOutbounds(text);
  const { reality } = readOutboundVLESSRealityObjects(outbounds[index]);
  return applyFields(reality, vlessRealityFields, edits) ? stringify(outbounds, null, 2)! : text;
}
