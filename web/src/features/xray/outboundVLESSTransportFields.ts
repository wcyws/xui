import { stringify } from 'lossless-json';
import { readVLESSUpstreamObjects, readVLESSUpstreamOutbounds } from './outboundVLESSUpstreamFields';
import type { ProxyOutbound } from './outboundProxyFields';
import { applyFields, type FieldDefinition, type FieldEdits } from './xhttpFields';

export const vlessTransportFields: Record<'ws' | 'grpc', { common: FieldDefinition[]; advanced: FieldDefinition[] }> = {
  ws: {
    common: [
      { name: 'Host', kind: 'string', hint: '客户端请求 Host，按输入保存。' },
      { name: 'Path', kind: 'string', hint: '客户端请求路径。路径和早期数据由内核解释，草稿保留原值。' },
    ],
    advanced: [
      { name: 'Headers', kind: 'headers', hint: '客户端请求头，旧 Headers.Host 由内核解释，草稿保留原值。' },
      { name: 'AcceptProxyProtocol', kind: 'boolean', hint: '保存并输出此值，出站客户端不使用。' },
      { name: 'HeartbeatPeriod', kind: 'uint32', hint: '心跳间隔（秒），0 表示关闭，范围 0 至 4294967295。' },
    ],
  },
  grpc: {
    common: [
      { name: 'ServiceName', kind: 'string', hint: '客户端服务名或流名称，按输入保存。' },
      { name: 'Authority', kind: 'string', hint: '客户端 authority。' },
      { name: 'MultiMode', kind: 'boolean', hint: '客户端流模式。' },
    ],
    advanced: [
      { name: 'IdleTimeout', kind: 'int32', hint: '保活间隔（秒），按有符号 int32 保存，非正值编译为 0。' },
      { name: 'HealthCheckTimeout', kind: 'int32', hint: '保活超时（秒），按有符号 int32 保存，非正值编译为 0。' },
      { name: 'PermitWithoutStream', kind: 'boolean', hint: '无活动流时的客户端保活。' },
      { name: 'InitialWindowsSize', kind: 'int32', hint: '客户端窗口，按有符号 int32 保存，负值编译为 0。' },
      { name: 'UserAgent', kind: 'string', hint: '客户端 User-Agent，按输入保存，无界面默认值。' },
    ],
  },
};

export const readVLESSTransportOutbounds = readVLESSUpstreamOutbounds;

export function readVLESSTransportObject(outbound: ProxyOutbound) {
  const { transport, security } = readVLESSUpstreamObjects(outbound);
  if (transport.Kind !== 'ws' && transport.Kind !== 'grpc') {
    throw new Error('请选择已有普通 VLESS WebSocket 或 gRPC 出站。');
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
