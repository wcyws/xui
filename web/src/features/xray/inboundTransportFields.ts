import { isLosslessNumber, stringify } from 'lossless-json';
import { applyFields, readXHTTPInbounds, type FieldDefinition, type FieldEdits, type XHTTPInbound } from './xhttpFields';

export const readTransportInbounds = readXHTTPInbounds;
export type TransportInbound = XHTTPInbound;
export const transportFields: Record<'ws' | 'grpc', { common: FieldDefinition[]; advanced: FieldDefinition[] }> = {
  ws: {
    common: [{ name: 'Host', kind: 'string' }, { name: 'Path', kind: 'string' }],
    advanced: [
      { name: 'Headers', kind: 'headers', hint: '客户端请求头，在此入站保存并输出。旧 Headers.Host 由内核解释，草稿保留原值。' },
      { name: 'AcceptProxyProtocol', kind: 'boolean', hint: '在此入站接受 PROXY 协议。' },
      { name: 'HeartbeatPeriod', kind: 'uint32', hint: '心跳间隔（秒），0 表示关闭，范围 0 至 4294967295。' },
    ],
  },
  grpc: {
    common: [
      { name: 'ServiceName', kind: 'string', hint: '服务名或自定义流路径，按输入保存。' },
      { name: 'Authority', kind: 'string', hint: '客户端 authority，在此入站保存并输出。' },
      { name: 'MultiMode', kind: 'boolean', hint: '客户端流模式，服务端支持两种模式。在此入站保存并输出。' },
    ],
    advanced: [
      { name: 'IdleTimeout', kind: 'int32', hint: '保活间隔（秒），按有符号 int32 保存，非正值编译为 0。' },
      { name: 'HealthCheckTimeout', kind: 'int32', hint: '保活超时（秒），按有符号 int32 保存，非正值编译为 0。' },
      { name: 'PermitWithoutStream', kind: 'boolean', hint: '客户端保活，在此入站保存并输出。' },
      { name: 'InitialWindowsSize', kind: 'int32', hint: '客户端窗口，按有符号 int32 保存，负值编译为 0。在入站端仅保存并输出。' },
      { name: 'UserAgent', kind: 'string', hint: '客户端 User-Agent，在此入站按输入保存并输出，无界面默认值。' },
    ],
  },
};

export function readTransportObject(inbound: TransportInbound) {
  const config = inbound.transport;
  if (inbound.protocol !== 'vless' || !config || !['ws', 'grpc'].includes(String(config.Kind))) {
    throw new Error('请选择已有 VLESS WebSocket 或 gRPC 入站。');
  }
  const kind = config.Kind as 'ws' | 'grpc';
  const arm = kind === 'ws' ? 'WS' : 'GRPC';
  const value = config[arm];
  if (value === null || typeof value !== 'object' || Array.isArray(value) || isLosslessNumber(value)) {
    throw new Error(`所选传输配置 transport.${arm} 必须是对象。`);
  }
  return { kind, value: value as Record<string, unknown>, fields: transportFields[kind] };
}

export function submitTransportFields(text: string, index: number, edits: FieldEdits) {
  const inbounds = readTransportInbounds(text);
  const { value, fields } = readTransportObject(inbounds[index]);
  return applyFields(value, [...fields.common, ...fields.advanced], edits) ? stringify(inbounds, null, 2)! : text;
}
