import { isLosslessNumber, parse, stringify } from 'lossless-json';
import type { DraftCore } from '../../api';
import { defaultSingBoxDraftVersion } from './coreVersionFields';

export function readCore(text: string): (Partial<DraftCore> & Record<string, unknown>) | null {
  try {
    const value = parse(text);
    if (!value || typeof value !== 'object' || Array.isArray(value) || isLosslessNumber(value)) return null;
    const fields = value as Record<string, unknown>;
    if ([fields.core_type, fields.target_version, fields.api_address].every(field => field === undefined || typeof field === 'string')) {
      return fields;
    }
  } catch {
    // Keep an unfinished edit intact in the advanced editor.
  }
  return null;
}

export function CoreSettingsForm({ coreText, disabled, onChange }: {
  coreText: string;
  disabled: boolean;
  onChange: (text: string) => void;
}) {
  const core = readCore(coreText);
  if (!core) return <section className="core-settings" aria-label="内核配置">
    <h3>内核配置</h3>
    <p>请先在“高级 JSON 编辑”中修正内核配置。</p>
  </section>;
  const { core_type = '', target_version = '', api_address = '' } = core;

  function update(field: keyof DraftCore, value: string) {
    // The current Draft PATCH replaces the whole typed core group.
    onChange(stringify({ ...core, core_type, target_version, api_address, [field]: value }, null, 2)!);
  }

  return <fieldset className="core-settings" disabled={disabled}>
    <legend>内核配置</legend>
    <div className="core-settings__fields">
      <label>内核类型
        <select aria-label="内核类型" value={core_type} onChange={event => {
          const nextType = event.target.value;
          if (nextType === 'sing-box') {
            onChange(stringify({ ...core, core_type: nextType, target_version: defaultSingBoxDraftVersion, api_address }, null, 2)!);
          } else {
            onChange(stringify({ ...core, core_type: nextType, target_version: core_type === 'sing-box' ? '' : target_version, api_address }, null, 2)!);
          }
        }}>
          <option value="">请选择内核</option>
          <option value="xray">Xray</option>
          <option value="sing-box">sing-box</option>
          {core_type && core_type !== 'xray' && core_type !== 'sing-box' && <option value={core_type}>{core_type}</option>}
        </select>
      </label>
      <label>{core_type === 'sing-box' ? 'sing-box 目标版本' : 'Xray 目标版本'}
        <input aria-label={core_type === 'sing-box' ? 'sing-box 目标版本' : 'Xray 目标版本'} value={target_version} readOnly={core_type === 'sing-box'} onChange={event => update('target_version', event.target.value)} spellCheck={false} />
      </label>
      <label>内核 API 地址
        <input value={api_address} onChange={event => update('api_address', event.target.value)} spellCheck={false} />
      </label>
    </div>
    <p className="muted">版本和回环 API 地址须与节点上的设置一致。填写后请保存草稿。</p>
  </fieldset>;
}
