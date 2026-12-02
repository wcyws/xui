import { parse, stringify } from 'lossless-json';
import type { CoreVersion, VersionedCore } from '../../api/types';
import catalog from '../../../../internal/contracts/coreversions/versions.json';

const singBoxChecker = catalog['sing-box'].controller.config_checker;
export const singBoxDraftVersions = [singBoxChecker.version, ...singBoxChecker.additional_versions];
export const defaultSingBoxDraftVersion = catalog['sing-box'].releases.findLast(
  release => !release.prerelease && singBoxDraftVersions.includes(release.version),
)?.version ?? singBoxChecker.version;

export function normalizeCoreVersion(value: string, releases: readonly CoreVersion[]): string | null {
  return releases.find(r => r.version === value || r.tag === value)?.version ?? null;
}
export function normalizeDraftCoreVersion(value: string, releases: readonly CoreVersion[], coreType: VersionedCore): string | null {
  const target = normalizeCoreVersion(value, releases);
  return coreType === 'sing-box' && (target === null || !singBoxDraftVersions.includes(target)) ? null : target;
}
export function submitCoreVersion(coreText: string, version: string, releases: readonly CoreVersion[], coreType: VersionedCore = 'xray'): string {
  const label = coreType === 'xray' ? 'Xray' : 'sing-box';
  const target = normalizeDraftCoreVersion(version, releases, coreType);
  if (!target) throw new Error(`请选择受支持的确切 ${label} 版本。`);
  const core = parse(coreText);
  if (!core || typeof core !== 'object' || Array.isArray(core) || (core as Record<string, unknown>).core_type !== coreType) throw new Error(`需要有效的 ${label} 内核配置。`);
  return stringify({ ...core, target_version: target }, null, 2)!;
}
