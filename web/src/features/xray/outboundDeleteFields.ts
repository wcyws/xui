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
  if (!Array.isArray(inbounds)) throw new Error('inbounds must be an array of objects.');
  inbounds.forEach((row, index) => {
    if (!isObject(row)) throw new Error(`inbounds[${index}] must be an object.`);
  });
  return { inbounds: inbounds as Record<string, unknown>[], outbounds: readProxyOutbounds(outboundsText) };
}

// Inspect only the selected identity and surviving typed references. The same
// parsed input supplies both the confirmation and the single-index removal.
export function checkOutboundDeletion(inputs: ReturnType<typeof readDeleteInputs>, index: number) {
  const target = inputs.outbounds[index];
  const issues: string[] = [];
  if (!target || !isDeleteProtocol(target)) throw new Error(`outbounds[${index}] is not an ordinary deletion candidate.`);
  for (const field of ['id', 'tag'] as const) {
    if (target[field] === '') issues.push(`outbounds[${index}].${field} is empty.`);
    inputs.outbounds.forEach((row, other) => {
      if (other !== index && row[field] === target[field]) {
        issues.push(`outbounds[${index}].${field} conflicts with outbounds[${other}].${field}.`);
      }
    });
  }
  function reference(value: unknown, path: string, expected: string) {
    if (value == null || value === '') return;
    if (typeof value !== 'string') issues.push(`${path} must be a string, absent or null.`);
    else if (value === expected) issues.push(`${path} references the selected outbound.`);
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
    if (!isObject(row.vless)) issues.push(`${path} must be an object, absent or null.`);
    else if (row.vless.download_settings != null) {
      const downloadPath = `${path}.download_settings`;
      if (!isObject(row.vless.download_settings)) issues.push(`${downloadPath} must be an object, absent or null.`);
      else dialer(row.vless.download_settings, downloadPath);
    }
  });
  return { target, issues, remove: () => stringify(inputs.outbounds.filter((_, i) => i !== index), null, 2)! };
}
