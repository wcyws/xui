import { parse, stringify } from 'lossless-json';
import type { CoreVersion, VersionedCore } from '../../api/types';

export function normalizeCoreVersion(value: string, releases: readonly CoreVersion[]): string | null {
  return releases.find(r => r.version === value || r.tag === value)?.version ?? null;
}
export function normalizeDraftCoreVersion(value: string, releases: readonly CoreVersion[], coreType: VersionedCore): string | null {
  const target = normalizeCoreVersion(value, releases);
  // Other official sing-box files may be installable; the existing draft
  // compiler and management runtime still target 1.14.4.
  return coreType === 'sing-box' && target !== '1.14.4' ? null : target;
}
export function submitCoreVersion(coreText: string, version: string, releases: readonly CoreVersion[], coreType: VersionedCore = 'xray'): string {
  const label = coreType === 'xray' ? 'Xray' : 'sing-box';
  const target = normalizeDraftCoreVersion(version, releases, coreType);
  if (!target) throw new Error(`请选择受支持的确切 ${label} 版本。`);
  const core = parse(coreText);
  if (!core || typeof core !== 'object' || Array.isArray(core) || (core as Record<string, unknown>).core_type !== coreType) throw new Error(`需要有效的 ${label} 内核配置。`);
  return stringify({ ...core, target_version: target }, null, 2)!;
}
