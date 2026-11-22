import { useEffect, useRef, useState } from 'react';
import type { NodeClientBinding, NodeClientBindingPatch, DraftInbound } from '../../api/types';
import type { Result } from '../../api/errors';

export function ClientBindingPatchPanel({ binding, inbounds, disabled, onSave }: {
  binding: NodeClientBinding;
  inbounds: DraftInbound[];
  disabled: boolean;
  onSave: (patch: NodeClientBindingPatch) => Promise<Result<NodeClientBinding> | null>;
}) {
  const [enabled, setEnabled] = useState(binding.enabled);
  const [inboundIds, setInboundIds] = useState([...binding.inbound_ids]);
  const request = useRef(0);
  useEffect(() => () => { request.current++; }, []);

  async function save(patch: NodeClientBindingPatch) {
    if (disabled) return;
    const token = ++request.current;
    const result = await onSave(patch);
    if (token !== request.current || !result?.ok) return;
    if (patch.enabled !== undefined) setEnabled(result.value.enabled);
    if (patch.inbound_ids !== undefined) setInboundIds([...result.value.inbound_ids]);
  }

  return <section aria-label="编辑已有绑定">
    <h3>编辑此绑定</h3>
    <p>每个字段单独保存，未提交的字段沿用原值。修改仅保存到中心，节点应用情况待核对。</p>
    <fieldset disabled={disabled}>
      <legend>绑定启用状态</legend>
      <p>当前已保存： {binding.enabled ? '启用' : '停用'}</p>
      <label>新启用状态
        <select aria-label="修改绑定启用状态" value={String(enabled)} onChange={e => setEnabled(e.target.value === 'true')}>
          <option value="true">启用</option><option value="false">停用</option>
        </select>
      </label>
      <button type="button" onClick={() => void save({ enabled })}>保存启用状态</button>
    </fieldset>
    <fieldset disabled={disabled}>
      <legend>绑定入站</legend>
      <p>当前已保存的顺序： {JSON.stringify(binding.inbound_ids)}</p>
      <ol aria-label="待保存的入站">{inboundIds.map((id, index) => <li key={`${index}:${id}`}>
        {id}{inbounds.some(inbound => inbound.id === id) ? '' : ' （已保存的草稿中不存在）'}{' '}
        <button type="button" aria-label={`移除绑定入站条目 ${index + 1}`} onClick={() => setInboundIds(values => values.filter((_, i) => i !== index))}>移除此项</button>
      </li>)}</ol>
      {inboundIds.length === 0 ? <p>尚未选择入站。保存空列表会保留此绑定。</p> : null}
      {inbounds.map(inbound => <label key={inbound.id}>
        <input type="checkbox" aria-label={`修改入站 ${inbound.id}`} checked={inboundIds.includes(inbound.id)} onChange={e =>
          setInboundIds(values => e.target.checked ? [...values, inbound.id] : values.filter(id => id !== inbound.id))} />
        {inbound.tag} ({inbound.id})
      </label>)}
      <button type="button" onClick={() => void save({ inbound_ids: inboundIds })}>保存绑定入站</button>
    </fieldset>
  </section>;
}
