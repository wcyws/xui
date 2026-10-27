import { useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import { stringify } from 'lossless-json';
import type { ApiClient, ApiError, NodeSummary, TaskRecord } from '../../api';
import { ErrorBlock } from '../../components';
import type { CertificateHostname, CloudflareProvider, DNSRecords, DNSUpsertInput } from './types';

type Review = { operation: 'upsert' | 'proxy'; hostnameId: string; nodeId: string; recordId: string; requested: DNSUpsertInput | { proxied: boolean }; facts: DNSRecords; node: string; provider: string };
export function DNSRecordsManager({ client, nodeId, nodes, providers, hostnames, requestPending = false, onRequestPending }: {
  client: ApiClient; nodeId: string; nodes: NodeSummary[]; providers: CloudflareProvider[]; hostnames: CertificateHostname[]; requestPending?: boolean; onRequestPending?: (pending: boolean) => void;
}) {
  const [providerId, setProvider] = useState(''), [hostnameId, setHostname] = useState('');
  const [facts, setFacts] = useState<DNSRecords | null>(null), [recordId, setRecord] = useState('');
  const [type, setType] = useState<'A' | 'AAAA'>('A'), [content, setContent] = useState(''), [ttl, setTTL] = useState('300'), [proxied, setProxied] = useState(false);
  const [review, setReview] = useState<Review | null>(null), [task, setTask] = useState<TaskRecord | null>(null);
  const [error, setError] = useState<ApiError | null>(null), [notice, setNotice] = useState('');
  const [reading, setReading] = useState(false), [submitting, setSubmitting] = useState(false);
  const active = useRef(false), generation = useRef(0), inFlight = useRef(false);
  const busy = submitting || requestPending;
  const current = (n: number) => active.current && generation.current === n;
  function invalidate() { generation.current++; setReview(null); setError(null); setNotice(''); setReading(false); }
  function targetChanged() { invalidate(); setFacts(null); setRecord(''); setTask(null); }
  useEffect(() => { active.current = true; targetChanged(); return () => { active.current = false; generation.current++; }; }, [client, nodeId, nodes, providers, hostnames]);
  const hostname = hostnames.find(h => h.id === hostnameId && h.node_id === nodeId && h.provider_id === providerId);
  const provider = providers.find(p => p.id === providerId);
  const record = facts?.records.find(r => r.id === recordId);
  const writable = record?.type === 'A' || record?.type === 'AAAA';
  async function read() {
    if (!hostname || !provider) return;
    invalidate(); const n = generation.current; setFacts(null); setRecord(''); setReading(true);
    const r = await client.getDNSRecords(hostname.id);
    if (!current(n)) return;
    if (r.ok && r.value.node_id === nodeId && r.value.provider_id === providerId && r.value.hostname_id === hostname.id && r.value.fqdn === hostname.fqdn && r.value.zone_id === provider.zone_id) setFacts(r.value);
    else setError(r.ok ? {phase: 'fetch', cause: 'invalid_response', message: 'DNS target response mismatch.'} : r.error);
    setReading(false);
  }
  function select(id: string) {
    invalidate(); setRecord(id);
    const r = facts?.records.find(r => r.id === id);
    if (r && (r.type === 'A' || r.type === 'AAAA')) { setType(r.type); setContent(r.content); setTTL(String(r.ttl)); setProxied(r.proxied); }
    if (id === 'new') { setContent(''); setTTL('300'); setProxied(false); }
  }
  function prepare(operation: 'upsert' | 'proxy') {
    if (!facts || !hostname || !provider || (inFlight.current || requestPending) || (!writable && recordId !== 'new')) return;
    invalidate();
    const requested = operation === 'proxy' ? {proxied} : { ...(recordId === 'new' ? {} : {record_id: recordId}), type, content, ttl: Number(ttl), proxied };
    if (operation === 'upsert' && (!content || !Number.isSafeInteger(Number(ttl)) || Number(ttl) < 1)) { setNotice('Enter the address and an integer TTL (1 means Automatic).'); return; }
    setReview({operation, hostnameId: hostname.id, nodeId, recordId, requested, facts, node: nodes.find(n => n.id === nodeId)?.alias ?? nodeId, provider: provider.name});
  }
  async function confirm() {
    if (!review || inFlight.current || requestPending) return;
    const frozen = review, n = generation.current; inFlight.current = true; setSubmitting(true); onRequestPending?.(true); setReview(null); setTask(null);
    try {
      const r = await (frozen.operation === 'proxy' ? client.setDNSProxy(frozen.hostnameId, frozen.recordId, frozen.requested.proxied) : client.upsertDNSRecord(frozen.hostnameId, frozen.requested as DNSUpsertInput));
      if (!current(n)) return;
      if (r.ok && r.value.node_id === frozen.nodeId && r.value.kind === `cloudflare.dns.${frozen.operation}`) { setTask(r.value); setNotice('Task accepted. Read its result, then explicitly refresh current DNS records.'); }
      else setError(r.ok ? {phase: 'fetch', cause: 'invalid_response', message: 'Accepted DNS Task target mismatch; result unknown.'} : r.error);
    } finally { inFlight.current = false; onRequestPending?.(false); if (active.current) setSubmitting(false); }
  }
  async function readTask() {
    if (!task) return; invalidate(); const n = generation.current; setReading(true);
    const r = await client.getTaskRecord(task.id);
    if (!current(n)) return;
    if (r.ok) setTask(r.value); else setError(r.error); setReading(false);
  }
  return <section className="panel node-onboarding" aria-label="Cloudflare DNS records"><h2>Cloudflare DNS records</h2>
    <p>Select a saved Node, provider and hostname. Read current records before choosing New or an exact record ID.</p>
    <label>DNS records provider<select aria-label="DNS records provider" value={providerId} onChange={e => { targetChanged(); setProvider(e.target.value); setHostname(''); }}><option value="">Choose a provider</option>{providers.map(p => <option key={p.id} value={p.id}>{p.name} ({p.zone_id})</option>)}</select></label>
    <label>DNS records hostname<select aria-label="DNS records hostname" value={hostname?.id ?? ''} onChange={e => { targetChanged(); setHostname(e.target.value); }}><option value="">Choose a hostname</option>{hostnames.filter(h => h.node_id === nodeId && h.provider_id === providerId).map(h => <option key={h.id} value={h.id}>{h.fqdn}</option>)}</select></label>
    <button disabled={!hostname || reading || busy} onClick={() => void read()}>Read current DNS records</button>
    {facts && <><p>Zone {facts.zone_name} ({facts.zone_id}) · {facts.fqdn} · read {facts.read_at}</p>
      {facts.records.length === 0 ? <p>No current records.</p> : <table><thead><tr><th>ID</th><th>Type</th><th>Address/content</th><th>TTL</th><th>Proxy</th><th>Proxiable</th></tr></thead><tbody>{facts.records.map(r => <tr key={r.id}><td>{r.id}</td><td>{r.type}</td><td>{r.content}</td><td>{r.ttl === 1 ? '1 (Automatic)' : r.ttl}</td><td>{String(r.proxied)}</td><td>{String(r.proxiable)}</td></tr>)}</tbody></table>}
      <label>DNS record target<select aria-label="DNS record target" value={recordId} onChange={e => select(e.target.value)}><option value="">Choose explicitly</option><option value="new">New A/AAAA record</option>{facts.records.map(r => <option key={r.id} value={r.id}>{r.id} · {r.type} · {r.content} · TTL {r.ttl} · proxy {String(r.proxied)}{r.type !== 'A' && r.type !== 'AAAA' ? ' (read only)' : ''}</option>)}</select></label>
      {(writable || recordId === 'new') && <><label>DNS record type<select aria-label="DNS record type" disabled={recordId !== 'new'} value={type} onChange={e => { invalidate(); setType(e.target.value as 'A' | 'AAAA'); }}><option>A</option><option>AAAA</option></select></label>
        <label>DNS address<input aria-label="DNS address" value={content} onChange={e => { invalidate(); setContent(e.target.value); }} /></label>
        <label>DNS TTL seconds<input aria-label="DNS TTL seconds" type="number" min="1" step="1" value={ttl} onChange={e => { invalidate(); setTTL(e.target.value); }} /></label>
        <label><input aria-label="DNS proxied" type="checkbox" checked={proxied} onChange={e => { invalidate(); setProxied(e.target.checked); }} />Cloudflare proxy enabled</label>
        <p>TTL 1 means Automatic. Cloudflare may normalize a proxied record to Automatic. Custom TTL is accepted or rejected by the zone; API results do not prove propagation or Xray connectivity.</p>
        <button disabled={busy || reading} onClick={() => prepare('upsert')}>{recordId === 'new' ? 'Review new DNS record' : 'Review DNS address/TTL update'}</button>{' '}
        <button disabled={!writable || busy || reading} onClick={() => prepare('proxy')}>Review proxy change only</button>
      </>}
    </>}
    {review && <section role="dialog" aria-label="Confirm DNS change"><h3>Confirm DNS change</h3>
      <p>Node {review.node} ({review.nodeId}) · provider {review.provider} ({review.facts.provider_id}) · zone {review.facts.zone_name} ({review.facts.zone_id})</p>
      <p>{review.facts.fqdn} · {review.recordId === 'new' ? 'New record' : `Exact record ${review.recordId}`} · {review.operation === 'proxy' ? 'Change proxy only' : 'Change address, TTL and proxy'}</p>
      <h4>Before</h4><pre>{stringify(review.facts.records.find(r => r.id === review.recordId) ?? null, null, 2)}</pre>
      <h4>Requested values</h4><pre>{stringify(review.requested, null, 2)}</pre>
      <p>Proxy enabled may normalize TTL to Automatic. One confirmed request creates a Task.</p>
      <button disabled={busy} onClick={() => void confirm()}>Confirm DNS change</button>{' '}<button onClick={invalidate}>Cancel DNS change</button>
    </section>}
    {busy && <p role="status">Submitting DNS change…</p>}{reading && <p role="status">Reading DNS facts…</p>}{notice && <p role="status">{notice}</p>}{error && <ErrorBlock error={error} />}
    {task && <section aria-label="DNS Task"><h3>DNS Task</h3><p>{task.id} · {task.kind} · Node {task.node_id} · {task.status} · {task.phase} · {task.progress}</p>
      <button disabled={reading || busy} onClick={() => void readTask()}>Read DNS Task</button>{' '}<Link to={`/tasks?task_id=${encodeURIComponent(task.id)}`}>Open exact DNS Task</Link>
      <p>The payload separates requested values, before, mutation, independent observation, and failure/unknown.</p><pre>{stringify(task.payload, null, 2)}</pre>
    </section>}
  </section>;
}
