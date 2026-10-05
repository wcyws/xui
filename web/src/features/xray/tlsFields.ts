import { isLosslessNumber, stringify } from 'lossless-json';
import { applyFields, fieldEdits, readXHTTPInbounds, type FieldDefinition, type FieldEdits } from './xhttpFields';

export const tlsGroups: { title: string; fields: FieldDefinition[] }[] = [
  { title: 'Common TLS', fields: [
    { name: 'ALPN', kind: 'strings' },
    { name: 'MinVersion', kind: 'string', hint: 'Empty or 1.0 / 1.1 / 1.2 / 1.3. Backend checks versions.' },
    { name: 'MaxVersion', kind: 'string', hint: 'Empty or 1.0 / 1.1 / 1.2 / 1.3. Backend checks versions.' },
    { name: 'CipherSuites', kind: 'string' },
  ] },
  { title: 'Advanced server TLS', fields: [
    { name: 'RejectUnknownSNI', kind: 'boolean' },
    { name: 'EnableSessionResumption', kind: 'boolean' },
    { name: 'CurvePreferences', kind: 'strings' },
    { name: 'ECHServerKeys', kind: 'string', sensitive: true, hint: 'Existing ECH server key value. Saved as entered; no key generation.' },
    { name: 'AllowInsecure', kind: 'boolean', hint: 'Stored field. true can be saved, but compilation fails on the current pinned Core. Set false explicitly to resolve it; false omits the old wire key.' },
  ] },
  { title: 'Stored fields · outbound only', fields: [
    { name: 'ServerName', kind: 'string' }, { name: 'Fingerprint', kind: 'string' },
    { name: 'DisableSystemRoot', kind: 'boolean' }, { name: 'PinnedPeerCertSHA256', kind: 'string' },
    { name: 'VerifyPeerCertByName', kind: 'string' }, { name: 'ECHConfigList', kind: 'string' },
  ].map((field) => ({ ...field, hint: 'Saved in this Draft; does not take effect on an inbound.' } as FieldDefinition)) },
];
export const tlsFields = tlsGroups.flatMap((group) => group.fields);
export const certificateFields: FieldDefinition[] = [
  { name: 'certificateFile', kind: 'string', hint: 'Existing certificate file path on the target Node.' },
  { name: 'keyFile', kind: 'string', hint: 'Existing private key file path on the target Node. No upload or distribution.' },
  { name: 'usage', kind: 'string', hint: 'For example encipherment, verify or issue; interpreted by Core.' },
  { name: 'ocspStapling', kind: 'uint64', hint: 'Unsigned decimal JSON integer, 0..18446744073709551615. Empty/false/zero certificate members may be omitted by the saved typed provider.' },
  { name: 'oneTimeLoading', kind: 'boolean' }, { name: 'buildChain', kind: 'boolean' },
];
type Row = Record<string, unknown>;
export type TLSInbound = Row & { id: string; tag: string; protocol: string; security?: Row; transport?: Row };
export type CertificatesAction = 'keep' | 'use' | 'unset';
export type CertificateEdit = { key: number; original: Row; edits: FieldEdits };
export const readTLSInbounds = readXHTTPInbounds;
const isObject = (value: unknown): value is Row => value !== null && typeof value === 'object' && !Array.isArray(value) && !isLosslessNumber(value);

export function readTLSObject(inbound: TLSInbound) {
  if (!inbound || !['vless', 'hysteria2'].includes(inbound.protocol) || !isObject(inbound.security) || inbound.security.Kind !== 'tls') {
    throw new Error('Select an existing VLESS or Hysteria2 inbound with TLS security.');
  }
  if (!isObject(inbound.security.TLS)) throw new Error('Selected security.TLS must be an object.');
  const tls = inbound.security.TLS;
  if (tls.Certificates != null && (!Array.isArray(tls.Certificates) || !tls.Certificates.every(isObject))) {
    throw new Error('Certificates must be an array of objects, absent or null.');
  }
  return tls;
}
export function certificateEdits(tls: Row): CertificateEdit[] {
  return ((tls.Certificates ?? []) as Row[]).map((original, key) => ({ key, original, edits: fieldEdits(original, certificateFields) }));
}
export function submitTLSFields(text: string, index: number, edits: FieldEdits, action: CertificatesAction, entries: CertificateEdit[]) {
  const inbounds = readTLSInbounds(text), tls = readTLSObject(inbounds[index]);
  let changed = applyFields(tls, tlsFields, edits);
  if (action === 'unset' && Object.hasOwn(tls, 'Certificates')) {
    delete tls.Certificates; changed = true;
  } else if (action === 'use') {
    const certificates = entries.map((entry) => {
      const value = { ...entry.original };
      applyFields(value, certificateFields, entry.edits);
      return value;
    });
    if (stringify(tls.Certificates) !== stringify(certificates)) { tls.Certificates = certificates; changed = true; }
  }
  return changed ? stringify(inbounds, null, 2)! : text;
}
