import { isLosslessNumber, stringify } from 'lossless-json';
import { readHysteriaOutbounds, type HysteriaOutbound } from './outboundHysteriaFields';
import { tlsFields } from './tlsFields';
import { applyFields, originalValue, type FieldDefinition, type FieldEdits } from './xhttpFields';

const hints: Record<string, string> = {
  Fingerprint: '空字符串表示不指定指纹。界面不会自动选择，由内核解释。',
  PinnedPeerCertSHA256: '十六进制 SHA256 证书指纹。固定版本内核也接受用逗号分隔的多个指纹，按单个字符串保存。',
  VerifyPeerCertByName: '证书校验名称，由内核解释，不会自动填入。',
  ECHConfigList: '客户端 ECH 配置，由内核解释。',
};
const groups = [
  { title: '客户端 TLS', names: ['ServerName', 'ALPN', 'Fingerprint'] },
  { title: '证书验证', names: ['PinnedPeerCertSHA256', 'VerifyPeerCertByName', 'DisableSystemRoot', 'AllowInsecure'] },
  { title: 'TLS 高级设置', names: ['MinVersion', 'MaxVersion', 'CipherSuites', 'EnableSessionResumption', 'CurvePreferences', 'ECHConfigList'] },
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
    throw new Error('请选择含 hysteria2 对象的已有 Hysteria2 出站。');
  }
  const endpoint = outbound.hysteria2;
  if (!isObject(endpoint.security) || endpoint.security.Kind !== 'tls') {
    throw new Error('所选 Hysteria2 安全设置的 Kind 必须为 tls，并包含 TLS 对象。');
  }
  if (!isObject(endpoint.security.TLS)) throw new Error('所选 hysteria2.security.TLS 必须是对象。');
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
