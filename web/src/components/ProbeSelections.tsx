import { useEffect, useRef, useState } from 'react';
import { useApiClient } from '../api';
import type { NodeHealthCard, ProbeSelection } from '../api/types';

export function ProbeSelections({ card, onSaved }: { card: NodeHealthCard; onSaved: () => void }) {
  const client = useApiClient();
  const [editing, setEditing] = useState(false);
  const [selections, setSelections] = useState<ProbeSelection[]>([]);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState('');
  const generation = useRef(0);
  useEffect(() => () => { generation.current++; }, [client, card.node_id]);
  function update(inbound: string, patch: Partial<ProbeSelection>) {
    generation.current++;
    setSelections(old => old.map(s => s.inbound_id === inbound ? { ...s, ...patch } : s));
  }
  async function save() {
    const token = ++generation.current;
    setPending(true); setError('');
    const result = await client.putProbeSelections(card.node_id, selections);
    if (token !== generation.current) return;
    setPending(false);
    if (!result.ok) { setError(result.error.message); return; }
    setEditing(false); onSaved();
  }
  if (!editing) return <button type="button" onClick={() => { generation.current++; setSelections(card.selections.map(r => structuredClone(r.selection))); setEditing(true); }}>Choose monitored connections</button>;
  return <fieldset disabled={pending} className="probe-selections">
    <legend>One existing user connection per monitored ingress</legend>
    <p>Checks use this user's normal traffic allowance, every 10 minutes. Saving does not run a check immediately; background sampling is staggered.</p>
    {card.candidates.map(candidate => {
      const selected = selections.find(s => s.inbound_id === candidate.inbound_id);
      return <div key={candidate.inbound_id} className="panel">
        <label><input type="checkbox" checked={!!selected} onChange={e => { generation.current++; setSelections(old => e.target.checked ? [...old, { node_id: card.node_id, inbound_id: candidate.inbound_id, client_id: '', advertised: { host: '', port: 0 }, tls: { server_name: '' } }] : old.filter(s => s.inbound_id !== candidate.inbound_id)); }} />{candidate.label} ({candidate.inbound_id})</label>
        {selected && <div className="probe-fields">
          <label>Existing user connection<select value={selected.client_id} onChange={e => update(candidate.inbound_id, { client_id: e.target.value })}><option value="">Choose explicitly</option>{candidate.client_ids.map(id => <option key={id} value={id}>{id}</option>)}</select></label>
          <label>Advertised host<input value={selected.advertised.host} onChange={e => update(candidate.inbound_id, { advertised: { ...selected.advertised, host: e.target.value } })} /></label>
          <label>Advertised port<input type="number" min="1" max="65535" value={selected.advertised.port || ''} onChange={e => update(candidate.inbound_id, { advertised: { ...selected.advertised, port: Number(e.target.value) } })} /></label>
          <label>TLS / REALITY server name<input value={selected.tls.server_name} onChange={e => update(candidate.inbound_id, { tls: { ...selected.tls, server_name: e.target.value } })} /></label>
          <label><input type="checkbox" checked={selected.tls.reality_short_id !== undefined} onChange={e => update(candidate.inbound_id, { tls: { ...selected.tls, reality_short_id: e.target.checked ? '' : undefined } })} />Explicit REALITY short ID (empty allowed)</label>
          {selected.tls.reality_short_id !== undefined && <input aria-label="REALITY short ID" value={selected.tls.reality_short_id} onChange={e => update(candidate.inbound_id, { tls: { ...selected.tls, reality_short_id: e.target.value } })} />}
          <label>Optional TLS leaf SHA256 pin<input value={selected.tls.pin_sha256 ?? ''} onChange={e => update(candidate.inbound_id, { tls: { ...selected.tls, pin_sha256: e.target.value } })} /></label>
        </div>}
      </div>;
    })}
    {error && <p role="alert">{error}</p>}
    <button type="button" disabled={selections.some(s => !s.client_id || !s.advertised.host || s.advertised.port < 1 || s.advertised.port > 65535)} onClick={() => void save()}>Save monitoring choices</button>
    <button type="button" onClick={() => { generation.current++; setEditing(false); }}>Cancel</button>
  </fieldset>;
}
