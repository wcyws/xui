import { stringify } from 'lossless-json';
import { ordinaryOutboundProtocols } from './outboundCreateFields';
import { isObject, readProxyOutbounds, type ProxyOutbound } from './outboundProxyFields';
import { readVLESSUpstreamObjects } from './outboundVLESSUpstreamFields';

export const isCopyProtocol = (row: ProxyOutbound) => {
  if (row.protocol === 'vless') {
    try { readVLESSUpstreamObjects(row); return true; }
    catch { return false; }
  }
  return ordinaryOutboundProtocols.some(({ value }) => value === row.protocol);
};

export function readCopySource(row: ProxyOutbound) {
  if (row.protocol === 'vless') { readVLESSUpstreamObjects(row); return row; }
  if (!isCopyProtocol(row) || !isObject(row[row.protocol])) {
    throw new Error('所选来源协议配置必须是对象。');
  }
  return row;
}

export function copyOutbound(text: string, index: number, tag: string) {
  const outbounds = readProxyOutbounds(text);
  const source = readCopySource(outbounds[index]);
  const ids = new Set(outbounds.map((row) => row.id));
  let n = 1;
  while (n <= outbounds.length && ids.has(`outbound-${n}`)) n++;
  outbounds.push({ ...source, id: `outbound-${n}`, tag });
  return stringify(outbounds, null, 2)!;
}
