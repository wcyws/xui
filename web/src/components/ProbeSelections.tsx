import { useLayoutEffect, useRef, useState } from 'react';
import { useApiClient } from '../api';
import type { NodeHealthCard, ProbeRecord, ProbeSelection } from '../api/types';

export function ProbeSelections({ card, onSaved }: { card: NodeHealthCard; onSaved: (records: ProbeRecord[]) => void }) {
  const client = useApiClient();
  const [editing, setEditing] = useState(false);
  const [selections, setSelections] = useState<ProbeSelection[]>([]);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState('');
  const generation = useRef(0);
  useLayoutEffect(() => () => { generation.current++; }, [client, card.node_id]);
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
    setEditing(false); onSaved(result.value);
  }
  if (!editing) return <button type="button" onClick={() => { generation.current++; setSelections(card.selections.map(r => structuredClone(r.selection))); setEditing(true); }}>设置代理检查</button>;
  return <fieldset disabled={pending} className="probe-selections">
    <legend>为每个监测入口选择一个现有客户端连接</legend>
    <p>每次检查使用该客户端的正常流量额度。保存后，后台将错开各入口的检查时间，同一连接至少间隔 10 分钟。</p>
    {card.candidates.map(candidate => {
      const selected = selections.find(s => s.inbound_id === candidate.inbound_id);
      return <div key={candidate.inbound_id} className="panel">
        <label><input type="checkbox" checked={!!selected} onChange={e => { generation.current++; setSelections(old => e.target.checked ? [...old, { node_id: card.node_id, inbound_id: candidate.inbound_id, client_id: '', advertised: { host: '', port: 0 }, tls: { server_name: '' } }] : old.filter(s => s.inbound_id !== candidate.inbound_id)); }} />{candidate.label} ({candidate.inbound_id})</label>
        {selected && <div className="probe-fields">
          <label>已有客户端连接<select value={selected.client_id} onChange={e => update(candidate.inbound_id, { client_id: e.target.value })}><option value="">请选择连接</option>{candidate.client_ids.map(id => <option key={id} value={id}>{id}</option>)}</select></label>
          <label>对外主机地址<input value={selected.advertised.host} onChange={e => update(candidate.inbound_id, { advertised: { ...selected.advertised, host: e.target.value } })} /></label>
          <label>对外端口<input type="number" min="1" max="65535" value={selected.advertised.port || ''} onChange={e => update(candidate.inbound_id, { advertised: { ...selected.advertised, port: Number(e.target.value) } })} /></label>
          <label>TLS / REALITY 服务器名称<input value={selected.tls.server_name} onChange={e => update(candidate.inbound_id, { tls: { ...selected.tls, server_name: e.target.value } })} /></label>
          <label><input type="checkbox" checked={selected.tls.reality_short_id !== undefined} onChange={e => update(candidate.inbound_id, { tls: { ...selected.tls, reality_short_id: e.target.checked ? '' : undefined } })} />REALITY 短 ID（可留空）</label>
          {selected.tls.reality_short_id !== undefined && <input aria-label="REALITY 短 ID" value={selected.tls.reality_short_id} onChange={e => update(candidate.inbound_id, { tls: { ...selected.tls, reality_short_id: e.target.value } })} />}
          <label>TLS 叶证书 SHA256 指纹（可选）<input value={selected.tls.pin_sha256 ?? ''} onChange={e => update(candidate.inbound_id, { tls: { ...selected.tls, pin_sha256: e.target.value } })} /></label>
        </div>}
      </div>;
    })}
    {selections.filter(s => !card.candidates.some(c => c.inbound_id === s.inbound_id)).map(s => <div key={s.inbound_id} className="panel">
      <label><input type="checkbox" checked onChange={() => { generation.current++; setSelections(old => old.filter(value => value.inbound_id !== s.inbound_id)); }} />已保存的入口 {s.inbound_id} 已不在当前草稿中，可取消勾选，保存后停止监测。</label>
    </div>)}
    {error && <p role="alert">{error}</p>}
    <button type="button" disabled={selections.some(s => !s.client_id || !s.advertised.host || s.advertised.port < 1 || s.advertised.port > 65535)} onClick={() => void save()}>保存监测设置</button>
    <button type="button" onClick={() => { generation.current++; setEditing(false); }}>取消</button>
  </fieldset>;
}
