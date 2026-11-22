import { isLosslessNumber, stringify } from 'lossless-json';
import { applyFields, fieldEdits, readXHTTPInbounds, type FieldDefinition, type FieldEdits } from './xhttpFields';

export const tlsGroups: { title: string; fields: FieldDefinition[] }[] = [
  { title: '通用 TLS 设置', fields: [
    { name: 'ALPN', kind: 'strings' },
    { name: 'MinVersion', kind: 'string', hint: '可为空或 1.0 / 1.1 / 1.2 / 1.3，版本由后端校验。' },
    { name: 'MaxVersion', kind: 'string', hint: '可为空或 1.0 / 1.1 / 1.2 / 1.3，版本由后端校验。' },
    { name: 'CipherSuites', kind: 'string' },
  ] },
  { title: '服务端 TLS 高级设置', fields: [
    { name: 'RejectUnknownSNI', kind: 'boolean' },
    { name: 'EnableSessionResumption', kind: 'boolean' },
    { name: 'CurvePreferences', kind: 'strings' },
    { name: 'ECHServerKeys', kind: 'string', sensitive: true, hint: '已有的 ECH 服务端密钥，按输入保存，不会生成密钥。' },
    { name: 'AllowInsecure', kind: 'boolean', hint: '可保存 true，但固定版本内核会编译失败。显式设置为 false 可解决；false 会省略旧配置键。' },
  ] },
  { title: '已保存字段 · 仅用于出站', fields: [
    { name: 'ServerName', kind: 'string' }, { name: 'Fingerprint', kind: 'string' },
    { name: 'DisableSystemRoot', kind: 'boolean' }, { name: 'PinnedPeerCertSHA256', kind: 'string' },
    { name: 'VerifyPeerCertByName', kind: 'string' }, { name: 'ECHConfigList', kind: 'string' },
  ].map((field) => ({ ...field, hint: '此字段在草稿中保存，入站不使用。' } as FieldDefinition)) },
];
export const tlsFields = tlsGroups.flatMap((group) => group.fields);
export const certificateFields: FieldDefinition[] = [
  { name: 'certificateFile', kind: 'string', hint: '目标节点上已有的证书文件路径。' },
  { name: 'keyFile', kind: 'string', hint: '目标节点上已有的私钥文件路径，此处不会上传或分发。' },
  { name: 'usage', kind: 'string', hint: '例如 encipherment、verify 或 issue，由内核解释。' },
  { name: 'ocspStapling', kind: 'uint64', hint: '无符号十进制 JSON 整数，范围 0 至 18446744073709551615。类型化保存可能省略空值、false 或零值的证书成员。' },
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
    throw new Error('请选择使用 TLS 的已有 VLESS 或 Hysteria2 入站。');
  }
  if (!isObject(inbound.security.TLS)) throw new Error('所选 security.TLS 必须是对象。');
  const tls = inbound.security.TLS;
  if (tls.Certificates != null && (!Array.isArray(tls.Certificates) || !tls.Certificates.every(isObject))) {
    throw new Error('Certificates 必须是对象数组、缺失或 null。');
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
