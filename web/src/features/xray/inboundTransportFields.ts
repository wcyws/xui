import { isLosslessNumber, stringify } from 'lossless-json';
import { applyFields, readXHTTPInbounds, type FieldDefinition, type FieldEdits, type XHTTPInbound } from './xhttpFields';

export const readTransportInbounds = readXHTTPInbounds;
export type TransportInbound = XHTTPInbound;
export const transportFields: Record<'ws' | 'grpc', { common: FieldDefinition[]; advanced: FieldDefinition[] }> = {
  ws: {
    common: [{ name: 'Host', kind: 'string' }, { name: 'Path', kind: 'string' }],
    advanced: [
      { name: 'Headers', kind: 'headers', hint: 'Client request headers; saved/output on this inbound. Legacy Headers.Host is interpreted by Core without changing the Draft.' },
      { name: 'AcceptProxyProtocol', kind: 'boolean', hint: 'Accept PROXY protocol on this inbound.' },
      { name: 'HeartbeatPeriod', kind: 'uint32', hint: 'Ping interval in seconds. 0 disables it; 0..4294967295.' },
    ],
  },
  grpc: {
    common: [
      { name: 'ServiceName', kind: 'string', hint: 'Service name or custom stream path, saved exactly as entered.' },
      { name: 'Authority', kind: 'string', hint: 'Client authority; saved/output on this inbound.' },
      { name: 'MultiMode', kind: 'boolean', hint: 'Client stream selection; the server supports both modes. Saved/output on this inbound.' },
    ],
    advanced: [
      { name: 'IdleTimeout', kind: 'int32', hint: 'Keepalive seconds. Signed int32 is saved; compilation outputs 0 for nonpositive values.' },
      { name: 'HealthCheckTimeout', kind: 'int32', hint: 'Keepalive timeout seconds. Signed int32 is saved; compilation outputs 0 for nonpositive values.' },
      { name: 'PermitWithoutStream', kind: 'boolean', hint: 'Client keepalive; saved/output on this inbound.' },
      { name: 'InitialWindowsSize', kind: 'int32', hint: 'Client window; signed int32 is saved. Compilation outputs 0 for negative values; inbound storage/output only.' },
      { name: 'UserAgent', kind: 'string', hint: 'Client user agent; saved/output on this inbound without a UI default.' },
    ],
  },
};

export function readTransportObject(inbound: TransportInbound) {
  const config = inbound.transport;
  if (inbound.protocol !== 'vless' || !config || !['ws', 'grpc'].includes(String(config.Kind))) {
    throw new Error('Select an existing VLESS WebSocket or gRPC inbound.');
  }
  const kind = config.Kind as 'ws' | 'grpc';
  const arm = kind === 'ws' ? 'WS' : 'GRPC';
  const value = config[arm];
  if (value === null || typeof value !== 'object' || Array.isArray(value) || isLosslessNumber(value)) {
    throw new Error(`Selected transport.${arm} must be an object.`);
  }
  return { kind, value: value as Record<string, unknown>, fields: transportFields[kind] };
}

export function submitTransportFields(text: string, index: number, edits: FieldEdits) {
  const inbounds = readTransportInbounds(text);
  const { value, fields } = readTransportObject(inbounds[index]);
  return applyFields(value, [...fields.common, ...fields.advanced], edits) ? stringify(inbounds, null, 2)! : text;
}
