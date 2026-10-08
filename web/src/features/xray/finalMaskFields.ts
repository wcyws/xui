import { isLosslessNumber, parse, stringify } from 'lossless-json';
import { applyFields, fieldEdits, fieldError, readXHTTPInbounds, type FieldDefinition, type FieldEdit, type FieldEdits } from './xhttpFields';

export type Row = Record<string, unknown>;
export type PresenceAction = 'keep' | 'use' | 'unset';
export const maskTypes = {
  tcp: ['fragment', 'sudoku', 'header-custom', 'xmc'],
  udp: ['salamander', 'mkcp-legacy', 'header-custom', 'xdns', 'xicmp', 'noise', 'sudoku', 'realm'],
};
export const maskTypeField: FieldDefinition = { name: 'type', kind: 'string' };
export const quicCommon: FieldDefinition[] = [
  { name: 'congestion', kind: 'string', hint: 'Known values: reno, bbr, brutal, force-brutal. Backend checks support.' },
  { name: 'debug', kind: 'boolean' },
  { name: 'bbrProfile', kind: 'string', hint: 'Known values: conservative, standard, aggressive.' },
  { name: 'brutalUp', kind: 'string', hint: 'Bandwidth string, preserved as entered.' },
  { name: 'brutalDown', kind: 'string', hint: 'Bandwidth string, preserved as entered.' },
];
export const quicTuning: FieldDefinition[] = [
  ...['initStreamReceiveWindow', 'maxStreamReceiveWindow', 'initConnectionReceiveWindow', 'maxConnectionReceiveWindow'].map((name): FieldDefinition => ({ name, kind: 'uint64' })),
  ...['maxIdleTimeout', 'keepAlivePeriod', 'maxIncomingStreams'].map((name): FieldDefinition => ({ name, kind: 'int64' })),
  { name: 'disablePathMTUDiscovery', kind: 'boolean' },
];
export const quicFields = [...quicCommon, ...quicTuning];
export const portFields: FieldDefinition[] = ['from', 'to'].map((name) => ({ name, kind: 'uint32' }));
export const intervalFields: FieldDefinition[] = ['from', 'to'].map((name) => ({ name, kind: 'int32' }));
export type MaskEdit = { key: number; original: Row; type: FieldEdit; settings: { action: 'keep' | 'set' | 'unset'; text: string } };
export type PortEdit = { key: number; original: Row; edits: FieldEdits };
export type ListEdit<T> = { action: PresenceAction; rows: T[]; nextKey: number };
export type QUICEdit = {
  action: PresenceAction; fields: FieldEdits; hopAction: PresenceAction; portsAction: PresenceAction;
  range: ListEdit<PortEdit>; intervalAction: PresenceAction; interval: FieldEdits;
};
export type FinalMaskEdit = { action: PresenceAction; tcp: ListEdit<MaskEdit>; udp: ListEdit<MaskEdit>; quic: QUICEdit };
const isObject = (value: unknown): value is Row => value !== null && typeof value === 'object' && !Array.isArray(value) && !isLosslessNumber(value);
export const readFinalMaskInbounds = readXHTTPInbounds;
function object(value: unknown, path: string): Row {
  if (value != null && !isObject(value)) throw new Error(`${path} must be an object, absent or null.`);
  return (value ?? {}) as Row;
}
function list(value: unknown, path: string): Row[] {
  if (value != null && (!Array.isArray(value) || !value.every(isObject))) throw new Error(`${path} must be an array of objects, absent or null.`);
  return (value ?? []) as Row[];
}
export function readFinalMaskObjects(inbound: Row) {
  if (!inbound || !['vless', 'hysteria2'].includes(String(inbound.protocol))) throw new Error('Select an existing VLESS or Hysteria2 inbound.');
  return readFinalMaskValue(inbound.final_mask);
}
export function readFinalMaskValue(value: unknown) {
  const mask = object(value, 'final_mask'), quic = object(mask.quicParams, 'quicParams');
  const hop = object(quic.udpHop, 'udpHop'), ports = object(hop.ports, 'ports'), interval = object(hop.interval, 'interval');
  list(mask.tcp, 'tcp'); list(mask.udp, 'udp'); list(ports.range, 'ports.range');
  return { mask, quic, hop, ports, interval };
}
export function newMaskEdit(key: number, original: Row = {}): MaskEdit {
  return { key, original, type: fieldEdits(original, [maskTypeField]).type,
    settings: { action: 'keep', text: Object.hasOwn(original, 'settings') ? stringify(original.settings, null, 2)! : '' } };
}
export function newPortEdit(key: number, original: Row = {}): PortEdit {
  return { key, original, edits: fieldEdits(original, portFields) };
}
export function finalMaskEdit(inbound: Row): FinalMaskEdit {
  readFinalMaskObjects(inbound);
  return finalMaskValueEdit(inbound.final_mask);
}
export function finalMaskValueEdit(value: unknown): FinalMaskEdit {
  const { mask, quic, ports, interval } = readFinalMaskValue(value);
  const masks = (name: 'tcp' | 'udp'): ListEdit<MaskEdit> => {
    const rows = list(mask[name], name).map((row, key) => newMaskEdit(key, row));
    return { action: 'keep', rows, nextKey: rows.length };
  };
  const ranges = list(ports.range, 'ports.range').map((row, key) => newPortEdit(key, row));
  return { action: 'keep', tcp: masks('tcp'), udp: masks('udp'), quic: {
    action: 'keep', fields: fieldEdits(quic, quicFields), hopAction: 'keep', portsAction: 'keep',
    range: { action: 'keep', rows: ranges, nextKey: ranges.length }, intervalAction: 'keep', interval: fieldEdits(interval, intervalFields),
  } };
}
export function settingsError(edit: MaskEdit['settings']): string | null {
  if (edit.action !== 'set') return null;
  try { parse(edit.text); return null; } catch { return 'Use one valid JSON value (object, array, string, number, boolean or null).'; }
}
export function finalMaskInvalid(edit: FinalMaskEdit): boolean {
  if (edit.action !== 'use') return false;
  if ([edit.tcp, edit.udp].some((list) => list.action === 'use' && list.rows.some((row) => settingsError(row.settings)))) return true;
  const q = edit.quic;
  if (q.action !== 'use') return false;
  if (quicFields.some((d) => fieldError(d, q.fields[d.name]))) return true;
  if (q.hopAction !== 'use') return false;
  return (q.portsAction === 'use' && q.range.action === 'use' && q.range.rows.some((row) => portFields.some((d) => fieldError(d, row.edits[d.name])))) ||
    (q.intervalAction === 'use' && intervalFields.some((d) => fieldError(d, q.interval[d.name])));
}
function applyPresence(parent: Row, name: string, action: PresenceAction, value: () => unknown) {
  if (action === 'unset') delete parent[name];
  else if (action === 'use') parent[name] = value();
}
export function submitFinalMaskFields(text: string, index: number, edit: FinalMaskEdit) {
  const inbounds = readFinalMaskInbounds(text), inbound = inbounds[index];
  readFinalMaskObjects(inbound);
  return applyFinalMaskFields(inbound, edit) ? stringify(inbounds, null, 2)! : text;
}
// Shared local-field transform; callers choose the existing carrier container.
export function applyFinalMaskFields(inbound: Row, edit: FinalMaskEdit): boolean {
  const originals = readFinalMaskValue(inbound.final_mask);
  const before = stringify(inbound.final_mask), hadMask = Object.hasOwn(inbound, 'final_mask');
  applyPresence(inbound, 'final_mask', edit.action, () => {
    const mask = { ...originals.mask };
    for (const name of ['tcp', 'udp'] as const) applyPresence(mask, name, edit[name].action, () => edit[name].rows.map((row) => {
      const value = { ...row.original }; applyFields(value, [maskTypeField], { type: row.type });
      if (row.settings.action === 'unset') delete value.settings;
      else if (row.settings.action === 'set') value.settings = parse(row.settings.text);
      return value;
    }));
    const q = edit.quic;
    applyPresence(mask, 'quicParams', q.action, () => {
      const quic = { ...originals.quic }; applyFields(quic, quicFields, q.fields);
      applyPresence(quic, 'udpHop', q.hopAction, () => {
        const hop = { ...originals.hop };
        applyPresence(hop, 'ports', q.portsAction, () => {
          const ports = { ...originals.ports };
          applyPresence(ports, 'range', q.range.action, () => q.range.rows.map((row) => {
            const value = { ...row.original }; applyFields(value, portFields, row.edits); return value;
          }));
          return ports;
        });
        applyPresence(hop, 'interval', q.intervalAction, () => {
          const interval = { ...originals.interval }; applyFields(interval, intervalFields, q.interval); return interval;
        });
        return hop;
      });
      return quic;
    });
    return mask;
  });
  return hadMask !== Object.hasOwn(inbound, 'final_mask') || before !== stringify(inbound.final_mask);
}
