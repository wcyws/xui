import { stringify } from 'lossless-json';
import type { CFXHTTPPreset } from '../../api';
import { readXHTTPInbounds } from './xhttpFields';

export function appendCFXHTTPPreset(text: string, preset: CFXHTTPPreset): string {
  const rows = readXHTTPInbounds(text);
  if (rows.some((row) => row.id === preset.inbound.id)) throw new Error('Inbound ID already exists in the local Draft.');
  rows.push(preset.inbound);
  return stringify(rows, null, 2)!;
}
