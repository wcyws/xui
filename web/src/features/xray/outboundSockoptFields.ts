import { stringify } from 'lossless-json';
import { readProxyOutbounds } from './outboundProxyFields';
import { applySockoptFields } from './sockoptFields';

export const readSockoptOutbounds = readProxyOutbounds;
export function submitOutboundSockoptFields(text: string, index: number, ...edits: Parameters<typeof applySockoptFields> extends [unknown, ...infer Edits] ? Edits : never) {
  const outbounds = readSockoptOutbounds(text);
  return applySockoptFields(outbounds[index], ...edits) ? stringify(outbounds, null, 2)! : text;
}
