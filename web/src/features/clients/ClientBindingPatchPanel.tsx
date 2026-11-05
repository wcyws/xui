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

  return <section aria-label="Edit existing Binding fields">
    <h3>Edit this Binding</h3>
    <p>Save each field independently. Omitted fields keep their saved value. This saves central state; node application has not been checked.</p>
    <fieldset disabled={disabled}>
      <legend>Binding enabled</legend>
      <p>Currently saved: {binding.enabled ? 'Enabled' : 'Disabled'}</p>
      <label>Pending enabled value
        <select aria-label="Patch Binding enabled" value={String(enabled)} onChange={e => setEnabled(e.target.value === 'true')}>
          <option value="true">Enabled</option><option value="false">Disabled</option>
        </select>
      </label>
      <button type="button" onClick={() => void save({ enabled })}>Save Binding enabled</button>
    </fieldset>
    <fieldset disabled={disabled}>
      <legend>Binding inbounds</legend>
      <p>Currently saved in order: {JSON.stringify(binding.inbound_ids)}</p>
      <ol aria-label="Pending Binding inbounds">{inboundIds.map((id, index) => <li key={`${index}:${id}`}>
        {id}{inbounds.some(inbound => inbound.id === id) ? '' : ' (unavailable in saved Draft)'}{' '}
        <button type="button" aria-label={`Remove Binding inbound entry ${index + 1}`} onClick={() => setInboundIds(values => values.filter((_, i) => i !== index))}>Remove this entry</button>
      </li>)}</ol>
      {inboundIds.length === 0 ? <p>No inbounds selected. Saving this empty list keeps the Binding row.</p> : null}
      {inbounds.map(inbound => <label key={inbound.id}>
        <input type="checkbox" aria-label={`Patch inbound ${inbound.id}`} checked={inboundIds.includes(inbound.id)} onChange={e =>
          setInboundIds(values => e.target.checked ? [...values, inbound.id] : values.filter(id => id !== inbound.id))} />
        {inbound.tag} ({inbound.id})
      </label>)}
      <button type="button" onClick={() => void save({ inbound_ids: inboundIds })}>Save Binding inbounds</button>
    </fieldset>
  </section>;
}
