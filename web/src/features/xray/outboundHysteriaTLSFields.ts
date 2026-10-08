import { isLosslessNumber, stringify } from 'lossless-json';
import { readHysteriaOutbounds, type HysteriaOutbound } from './outboundHysteriaFields';
import { tlsFields } from './tlsFields';
import { applyFields, originalValue, type FieldDefinition, type FieldEdits } from './xhttpFields';

const hints: Record<string, string> = {
  Fingerprint: 'Empty string means None. No fingerprint is selected automatically; Core interprets this value.',
  PinnedPeerCertSHA256: 'Hex SHA256 certificate pin; the pinned Core also accepts comma-separated pins. Saved as one string and interpreted by Core.',
  VerifyPeerCertByName: 'Certificate verification name, interpreted by Core. No name is filled automatically.',
  ECHConfigList: 'Client ECH configuration, interpreted by Core.',
};
const groups = [
  { title: 'Client TLS', names: ['ServerName', 'ALPN', 'Fingerprint'] },
  { title: 'Certificate verification', names: ['PinnedPeerCertSHA256', 'VerifyPeerCertByName', 'DisableSystemRoot', 'AllowInsecure'] },
  { title: 'Advanced TLS', names: ['MinVersion', 'MaxVersion', 'CipherSuites', 'EnableSessionResumption', 'CurvePreferences', 'ECHConfigList'] },
];
export const outboundHysteriaTLSGroups = groups.map(({ title, names }) => ({ title,
  fields: names.map((name): FieldDefinition => {
    const field = tlsFields.find((definition) => definition.name === name)!;
    return { ...field, hint: hints[name] ?? (name === 'DisableSystemRoot' || name === 'ServerName' ? undefined : field.hint) };
  }),
}));
export const outboundHysteriaTLSFields = outboundHysteriaTLSGroups.flatMap((group) => group.fields);
type Row = Record<string, unknown>;
const isObject = (value: unknown): value is Row => value !== null && typeof value === 'object' && !Array.isArray(value) && !isLosslessNumber(value);

export function readOutboundHysteriaTLSObjects(outbound: HysteriaOutbound) {
  if (!outbound || outbound.protocol !== 'hysteria2' || !isObject(outbound.hysteria2)) {
    throw new Error('Select an existing Hysteria2 outbound with a hysteria2 object.');
  }
  const endpoint = outbound.hysteria2;
  if (!isObject(endpoint.security) || endpoint.security.Kind !== 'tls') {
    throw new Error('Selected Hysteria2 security must be a TLS object with Kind tls.');
  }
  if (!isObject(endpoint.security.TLS)) throw new Error('Selected hysteria2.security.TLS must be an object.');
  return { endpoint, security: endpoint.security, tls: endpoint.security.TLS };
}

export function outboundHysteriaTLSReadOnly(value: unknown, path: string[]): string {
  if (!isObject(value)) return stringify(value) ?? 'absent';
  const [name, ...rest] = path;
  if (!Object.hasOwn(value, name) || rest.length === 0) return originalValue(value, name);
  return outboundHysteriaTLSReadOnly(value[name], rest);
}

export function submitOutboundHysteriaTLSFields(text: string, index: number, edits: FieldEdits) {
  const outbounds = readHysteriaOutbounds(text);
  const { tls } = readOutboundHysteriaTLSObjects(outbounds[index]);
  return applyFields(tls, outboundHysteriaTLSFields, edits) ? stringify(outbounds, null, 2)! : text;
}
