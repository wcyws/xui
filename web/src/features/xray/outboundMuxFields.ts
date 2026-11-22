import { stringify } from 'lossless-json';
import { isObject, readProxyOutbounds, type ProxyOutbound } from './outboundProxyFields';
import { applyFields, type FieldDefinition, type FieldEdits } from './xhttpFields';

export const muxProtocols = ['freedom', 'blackhole', 'vless', 'hysteria2', 'socks', 'http', 'wireguard'];
export const muxFields: FieldDefinition[] = [
  { name: 'enabled', kind: 'boolean' },
  { name: 'concurrency', kind: 'int16', hint: '有符号 int16：−32768 至 32767。' },
  { name: 'xudpConcurrency', kind: 'int16', hint: '有符号 int16：−32768 至 32767。' },
  { name: 'xudpProxyUDP443', kind: 'string', hint: '可用 reject、allow 或 skip。其他字符串按输入保存，编译将报告不支持的策略。空字符串按空值保存，仅在渲染时采用 reject。' },
];
export type MuxAction = 'keep' | 'use' | 'unset';
export function readMuxObject(outbound: ProxyOutbound): Record<string, unknown> {
  if (outbound.mux != null && !isObject(outbound.mux)) throw new Error('所选 mux 必须是对象、缺失或 null。');
  return outbound.mux ?? {} as Record<string, unknown>;
}
export function submitOutboundMuxFields(text: string, index: number, action: MuxAction, edits: FieldEdits) {
  const outbounds = readProxyOutbounds(text), outbound = outbounds[index];
  const mux = readMuxObject(outbound);
  let changed = false;
  if (action === 'unset' && Object.hasOwn(outbound, 'mux')) {
    delete outbound.mux;
    changed = true;
  } else if (action === 'use') {
    changed = applyFields(mux, muxFields, edits) || outbound.mux == null;
    if (changed) outbound.mux = mux;
  }
  return changed ? stringify(outbounds, null, 2)! : text;
}
