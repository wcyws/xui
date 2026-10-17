import { stringify } from 'lossless-json';
import { readVLESSUpstreamObjects, readVLESSUpstreamOutbounds } from './outboundVLESSUpstreamFields';
import type { ProxyOutbound } from './outboundProxyFields';
import { applyFields, type FieldDefinition, type FieldEdits } from './xhttpFields';

export const vlessTransportFields: Record<'ws' | 'grpc', { common: FieldDefinition[]; advanced: FieldDefinition[] }> = {
  ws: {
    common: [
      { name: 'Host', kind: 'string', hint: 'Client request Host, saved exactly as entered.' },
      { name: 'Path', kind: 'string', hint: 'Client request path. Core path and early-data interpretation does not change the Draft.' },
    ],
    advanced: [
      { name: 'Headers', kind: 'headers', hint: 'Client request headers. Legacy Headers.Host is interpreted by Core without changing the Draft.' },
      { name: 'AcceptProxyProtocol', kind: 'boolean', hint: 'Saved and output only; this is not consumed by the outbound client.' },
      { name: 'HeartbeatPeriod', kind: 'uint32', hint: 'Ping interval in seconds. 0 disables it; 0..4294967295.' },
    ],
  },
  grpc: {
    common: [
      { name: 'ServiceName', kind: 'string', hint: 'Client service or stream name, saved exactly as entered.' },
      { name: 'Authority', kind: 'string', hint: 'Client authority.' },
      { name: 'MultiMode', kind: 'boolean', hint: 'Client stream mode.' },
    ],
    advanced: [
      { name: 'IdleTimeout', kind: 'int32', hint: 'Keepalive seconds. Signed int32 is saved; compilation outputs 0 for nonpositive values.' },
      { name: 'HealthCheckTimeout', kind: 'int32', hint: 'Keepalive timeout seconds. Signed int32 is saved; compilation outputs 0 for nonpositive values.' },
      { name: 'PermitWithoutStream', kind: 'boolean', hint: 'Client keepalive without an active stream.' },
      { name: 'InitialWindowsSize', kind: 'int32', hint: 'Client window. Signed int32 is saved; compilation outputs 0 for negative values.' },
      { name: 'UserAgent', kind: 'string', hint: 'Client user agent, saved without a UI default.' },
    ],
  },
};

export const readVLESSTransportOutbounds = readVLESSUpstreamOutbounds;

export function readVLESSTransportObject(outbound: ProxyOutbound) {
  const { transport, security } = readVLESSUpstreamObjects(outbound);
  if (transport.Kind !== 'ws' && transport.Kind !== 'grpc') {
    throw new Error('Select an existing ordinary VLESS WebSocket or gRPC outbound.');
  }
  const kind = transport.Kind;
  // The upstream reader has checked the matching arm without repairing it.
  const value = transport[kind === 'ws' ? 'WS' : 'GRPC'] as Record<string, unknown>;
  return { kind, value, security, fields: vlessTransportFields[kind] };
}

export function submitVLESSTransportFields(text: string, index: number, edits: FieldEdits) {
  const outbounds = readVLESSTransportOutbounds(text);
  const { value, fields } = readVLESSTransportObject(outbounds[index]);
  return applyFields(value, [...fields.common, ...fields.advanced], edits) ? stringify(outbounds, null, 2)! : text;
}
