import { stringify } from 'lossless-json';
import { readXHTTPInbounds, type XHTTPInbound } from './xhttpFields';

export const isInboundCopySource = (row: XHTTPInbound) => row.protocol === 'vless' || row.protocol === 'hysteria2';

export function copyInbound(text: string, index: number, tag: string, port: number) {
  const inbounds = readXHTTPInbounds(text);
  const ids = new Set(inbounds.map((row) => row.id));
  let n = 1;
  while (n <= inbounds.length && ids.has(`inbound-${n}`)) n++;
  inbounds.push({ ...inbounds[index], id: `inbound-${n}`, tag, port });
  return stringify(inbounds, null, 2)!;
}
