import { stringify } from 'lossless-json';
import { type XHTTPInbound } from './xhttpFields';

export const isInboundDeleteCandidate = (row: XHTTPInbound) => row.protocol === 'vless' || row.protocol === 'hysteria2';

// Confirmation and removal use the same parsed local array and selected index.
export function checkInboundDeletion(inbounds: XHTTPInbound[], index: number) {
  const target = inbounds[index];
  const issues: string[] = [];
  if (!target || !isInboundDeleteCandidate(target)) throw new Error(`inbounds[${index}] is not a P0 deletion candidate.`);
  for (const field of ['id', 'tag'] as const) {
    if (target[field] === '') issues.push(`inbounds[${index}].${field} is empty.`);
    inbounds.forEach((row, other) => {
      if (other !== index && row[field] === target[field]) {
        issues.push(`inbounds[${index}].${field} conflicts with inbounds[${other}].${field}.`);
      }
    });
  }
  return { target, issues, remove: () => stringify(inbounds.filter((_, i) => i !== index), null, 2)! };
}
