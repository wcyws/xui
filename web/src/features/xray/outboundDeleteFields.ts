import { parse, stringify } from 'lossless-json';
import { ordinaryOutboundProtocols } from './outboundCreateFields';
import { isObject, readProxyOutbounds, type ProxyOutbound } from './outboundProxyFields';
import { readVLESSUpstreamObjects } from './outboundVLESSUpstreamFields';

export const isDeleteProtocol = (row: ProxyOutbound) => {
  if (row.protocol === 'vless') {
    try { readVLESSUpstreamObjects(row); return true; }
    catch { return false; }
  }
  return ordinaryOutboundProtocols.some(({ value }) => value === row.protocol);
};

export function readDeleteInputs(inboundsText: string, outboundsText: string) {
  const inbounds = parse(inboundsText);
  if (!Array.isArray(inbounds)) throw new Error('inbounds 必须是对象数组。');
  inbounds.forEach((row, index) => {
    if (!isObject(row)) throw new Error(`inbounds[${index}] 必须是对象。`);
  });
  return { inbounds: inbounds as Record<string, unknown>[], outbounds: readProxyOutbounds(outboundsText) };
}

// Inspect only the selected identity and surviving typed references. The same
// parsed input supplies both the confirmation and the single-index removal.
export function checkOutboundDeletion(inputs: ReturnType<typeof readDeleteInputs>, index: number) {
  const target = inputs.outbounds[index];
  const issues: string[] = [];
  if (!target || !isDeleteProtocol(target)) throw new Error(`outbounds[${index}] 不属于可删除的普通出站。`);
  for (const field of ['id', 'tag'] as const) {
    if (target[field] === '') issues.push(`outbounds[${index}].${field} 为空。`);
    inputs.outbounds.forEach((row, other) => {
      if (other !== index && row[field] === target[field]) {
        issues.push(`outbounds[${index}].${field} 与以下出站冲突：outbounds[${other}].${field}.`);
      }
    });
  }
  function reference(value: unknown, path: string, expected: string) {
    if (value == null || value === '') return;
    if (typeof value !== 'string') issues.push(`${path} 必须是字符串、缺失或 null。`);
    else if (value === expected) issues.push(`${path} 引用了所选出站。`);
  }
  function dialer(row: Record<string, unknown>, path: string) {
    if (row.sockopt == null) return;
    if (!isObject(row.sockopt)) issues.push(`${path}.sockopt must be an object, absent or null.`);
    else reference(row.sockopt.dialerProxy, `${path}.sockopt.dialerProxy`, target.tag);
  }
  inputs.inbounds.forEach((row, i) => {
    reference(row.default_outbound_id, `inbounds[${i}].default_outbound_id`, target.id);
    dialer(row, `inbounds[${i}]`);
  });
  inputs.outbounds.forEach((row, i) => {
    if (i === index) return;
    reference(row.dependency_outbound_id, `outbounds[${i}].dependency_outbound_id`, target.id);
    dialer(row, `outbounds[${i}]`);
    if (row.vless == null) return;
    const path = `outbounds[${i}].vless`;
    if (!isObject(row.vless)) issues.push(`${path} 必须是对象、缺失或 null。`);
    else if (row.vless.download_settings != null) {
      const downloadPath = `${path}.download_settings`;
      if (!isObject(row.vless.download_settings)) issues.push(`${downloadPath} 必须是对象、缺失或 null。`);
      else dialer(row.vless.download_settings, downloadPath);
    }
  });
  return { target, issues, remove: () => stringify(inputs.outbounds.filter((_, i) => i !== index), null, 2)! };
}
