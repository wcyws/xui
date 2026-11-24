import { isLosslessNumber, stringify } from 'lossless-json';
import { applyFields, readXHTTPInbounds, type FieldDefinition, type FieldEdits, type XHTTPInbound } from './xhttpFields';

export const readHysteriaInbounds = readXHTTPInbounds;
export type HysteriaInbound = XHTTPInbound;
export type MasqueradeAction = 'keep' | 'use' | 'unset';
export const timeoutField: FieldDefinition = {
  name: 'UDPIdleTimeout', kind: 'uint32',
  hint: '单位为秒，类型为 uint32（0 至 4294967295）。后端接受 0 或 2 至 600，0 按原值保存，编译输出为 60。',
};
export const masqueradeType: FieldDefinition = {
  name: 'Type', kind: 'string', hint: '可为空、404、file、proxy 或 string。按输入保存，由后端校验类型。',
};
export const masqueradeGroups: { title: string; fields: FieldDefinition[] }[] = [
  { title: '字符串响应', fields: [
    { name: 'Content', kind: 'string', multiline: true, hint: '响应正文，保留换行和空内容。' },
    { name: 'Headers', kind: 'headers', hint: '字符串伪装的响应头。键和值按输入保存，保留空格。' },
    { name: 'StatusCode', kind: 'int32', hint: '有符号 int32。字符串伪装中，0 表示运行时使用内核默认值 200；非零范围为 100 至 999。其他类型保留此值，仅字符串伪装使用。' },
  ] },
  { title: '文件响应', fields: [
    { name: 'Dir', kind: 'string', hint: '节点内核进程读取的已有目录。此表单不会创建或分发文件。' },
  ] },
  { title: '代理响应', fields: [
    { name: 'URL', kind: 'string', hint: '已准备且可访问的 HTTP/HTTPS 上游。此表单不会探测或部署上游。' },
    { name: 'RewriteHost', kind: 'boolean', hint: '为 true 时使用上游 Host，为 false 时保留传入 Host。' },
    { name: 'Insecure', kind: 'boolean', hint: '为 true 时跳过上游 TLS 证书校验，入站 TLS 设置独立。' },
  ] },
];
export const masqueradeFields = [masqueradeType, ...masqueradeGroups.flatMap((group) => group.fields)];
const isObject = (value: unknown): value is Record<string, unknown> =>
  value !== null && typeof value === 'object' && !Array.isArray(value) && !isLosslessNumber(value);

export function readHysteriaObjects(inbound: HysteriaInbound) {
  if (!inbound || inbound.protocol !== 'hysteria2' || !isObject(inbound.transport) || inbound.transport.Kind !== 'hysteria') {
    throw new Error('请选择使用 Hysteria 传输的已有 Hysteria2 入站。');
  }
  const hysteria = inbound.transport.Hysteria;
  if (!isObject(hysteria)) throw new Error('所选 transport.Hysteria 必须是对象。');
  if (hysteria.Masquerade != null && !isObject(hysteria.Masquerade)) {
    throw new Error('所选 Masquerade 必须是对象、缺失或 null。');
  }
  return { hysteria, masquerade: (hysteria.Masquerade ?? {}) as Record<string, unknown> };
}

export function submitHysteriaFields(text: string, index: number, timeout: FieldEdits, action: MasqueradeAction, members: FieldEdits) {
  const inbounds = readHysteriaInbounds(text);
  const { hysteria, masquerade } = readHysteriaObjects(inbounds[index]);
  let changed = applyFields(hysteria, [timeoutField], timeout);
  if (action === 'unset' && Object.hasOwn(hysteria, 'Masquerade')) {
    delete hysteria.Masquerade;
    changed = true;
  } else if (action === 'use') {
    const membersChanged = applyFields(masquerade, masqueradeFields, members);
    if (hysteria.Masquerade == null || membersChanged) {
      hysteria.Masquerade = masquerade;
      changed = true;
    }
  }
  return changed ? stringify(inbounds, null, 2)! : text;
}
