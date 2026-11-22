import { parse, stringify } from 'lossless-json';
export function normalizeCoreVersion(value: string): string | null {
  return value === '26.7.28' || value === 'v26.7.28' ? '26.7.28'
    : value === '26.9.9' || value === 'v26.9.9' ? '26.9.9' : null;
}
export function submitCoreVersion(coreText: string, version: string): string {
  const target = normalizeCoreVersion(version);
  if (!target) throw new Error('请选择受支持的确切 Xray 版本。');
  const core = parse(coreText);
  if (!core || typeof core !== 'object' || Array.isArray(core) || (core as Record<string, unknown>).core_type !== 'xray') throw new Error('需要有效的 Xray 内核配置。');
  return stringify({ ...core, target_version: target }, null, 2)!;
}
