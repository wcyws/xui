import { parse, stringify } from 'lossless-json';
import type { DraftWireGuardConfig } from '../../api/types';
import { appendOutbound } from './outboundCreateFields';

// Reuse ordinary creation for the exact first-free ID and append order. Only
// the newly appended typed arm receives prepared parameters; old values and
// their lossless numeric tokens remain in the original local array.
export function appendWARPOutbound(text: string, tag: string, wireguard: DraftWireGuardConfig): string {
  const rows = parse(appendOutbound(text, 'wireguard', tag)) as Record<string, unknown>[];
  rows[rows.length - 1].wireguard = wireguard;
  return stringify(rows, null, 2)!;
}
