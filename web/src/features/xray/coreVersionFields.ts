import { parse, stringify } from 'lossless-json';
export function normalizeCoreVersion(value: string): string | null {
  return value === '26.7.28' || value === 'v26.7.28' ? '26.7.28'
    : value === '26.9.9' || value === 'v26.9.9' ? '26.9.9' : null;
}
export function submitCoreVersion(coreText: string, version: string): string {
  const target = normalizeCoreVersion(version);
  if (!target) throw new Error('Select an exact supported Xray version.');
  const core = parse(coreText);
  if (!core || typeof core !== 'object' || Array.isArray(core) || (core as Record<string, unknown>).core_type !== 'xray') throw new Error('A valid Xray core group is required.');
  return stringify({ ...core, target_version: target }, null, 2)!;
}
