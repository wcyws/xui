import { parse, stringify } from 'lossless-json';
import type { CoreVersion } from '../../api/types';

export function normalizeCoreVersion(value: string, releases: readonly CoreVersion[]): string | null {
  return releases.find(r => r.version === value || r.tag === value)?.version ?? null;
}
export function submitCoreVersion(coreText: string, version: string, releases: readonly CoreVersion[]): string {
  const target = normalizeCoreVersion(version, releases);
  if (!target) throw new Error('请选择受支持的确切 Xray 版本。');
  const core = parse(coreText);
  if (!core || typeof core !== 'object' || Array.isArray(core) || (core as Record<string, unknown>).core_type !== 'xray') throw new Error('需要有效的 Xray 内核配置。');
  return stringify({ ...core, target_version: target }, null, 2)!;
}
