import { isLosslessNumber, stringify } from 'lossless-json';
import { applyFields, readXHTTPInbounds, type FieldDefinition, type FieldEdits } from './xhttpFields';

export const realityGroups: { title: string; fields: FieldDefinition[] }[] = [
  { title: '服务端 REALITY', fields: [
    { name: 'Target', kind: 'string', hint: '已有 TLS 目标地址。此处不扫描或生成目标。' },
    { name: 'ServerNames', kind: 'strings' },
    { name: 'PrivateKey', kind: 'string', sensitive: true, hint: '私钥已隐藏。生成仅填写两个密钥编辑值，需提交到草稿、保存并手动下发。' },
    { name: 'ShortIDs', kind: 'strings', hint: '服务端短 ID 为列表，独立于已保存的客户端短 ID。' },
  ] },
  { title: '已保存字段 · 仅用于出站', fields: [
    'Fingerprint', 'ServerName', 'PublicKey', 'ShortID', 'SpiderX',
  ].map((name) => ({ name, kind: 'string', hint: '此字段在草稿中保存，入站不使用。' })) },
];
export const realityFields = realityGroups.flatMap((group) => group.fields);
type Row = Record<string, unknown>;
export type RealityInbound = Row & { id: string; tag: string; protocol: string; security?: Row; transport?: Row };
export const readRealityInbounds = readXHTTPInbounds;
const isObject = (value: unknown): value is Row => value !== null && typeof value === 'object' && !Array.isArray(value) && !isLosslessNumber(value);
export function readRealityObject(inbound: RealityInbound) {
  if (!inbound || inbound.protocol !== 'vless' || !isObject(inbound.security) || inbound.security.Kind !== 'reality') {
    throw new Error('请选择使用 REALITY 的已有 VLESS 入站。');
  }
  if (!isObject(inbound.security.Reality)) throw new Error('所选 security.Reality 必须是对象。');
  return inbound.security.Reality;
}
export function submitRealityFields(text: string, index: number, edits: FieldEdits) {
  const inbounds = readRealityInbounds(text), reality = readRealityObject(inbounds[index]);
  return applyFields(reality, realityFields, edits) ? stringify(inbounds, null, 2)! : text;
}
