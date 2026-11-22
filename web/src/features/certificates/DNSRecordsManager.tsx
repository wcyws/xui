import { stateLabel } from '../../components/taskLabels';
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
    else setError(r.ok ? {phase: 'fetch', cause: 'invalid_response', message: '返回的 DNS 目标与请求不符。'} : r.error);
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
    if (operation === 'upsert' && (!content || !Number.isSafeInteger(Number(ttl)) || Number(ttl) < 1)) { setNotice('请输入地址和整数 TTL（1 表示自动）。'); return; }
    setReview({operation, hostnameId: hostname.id, nodeId, recordId, requested, facts, node: nodes.find(n => n.id === nodeId)?.alias ?? nodeId, provider: provider.name});
  }
  async function confirm() {
    if (!review || inFlight.current || requestPending) return;
    const frozen = review, n = generation.current; inFlight.current = true; setSubmitting(true); onRequestPending?.(true); setReview(null); setTask(null);
    try {
      const r = await (frozen.operation === 'proxy' ? client.setDNSProxy(frozen.hostnameId, frozen.recordId, frozen.requested.proxied) : client.upsertDNSRecord(frozen.hostnameId, frozen.requested as DNSUpsertInput));
      if (!current(n)) return;
      if (r.ok && r.value.node_id === frozen.nodeId && r.value.kind === `cloudflare.dns.${frozen.operation}`) { setTask(r.value); setNotice('任务已受理。读取结果后，请手动刷新当前 DNS 记录。'); }
      else setError(r.ok ? {phase: 'fetch', cause: 'invalid_response', message: '已受理的 DNS 任务目标与请求不符，结果未知。'} : r.error);
    } finally { inFlight.current = false; onRequestPending?.(false); if (active.current) setSubmitting(false); }
  }
  async function readTask() {
    if (!task) return; invalidate(); const n = generation.current; setReading(true);
    const r = await client.getTaskRecord(task.id);
    if (!current(n)) return;
    if (r.ok) setTask(r.value); else setError(r.error); setReading(false);
  }
  return <section className="panel node-onboarding" aria-label="Cloudflare DNS 记录"><h2>Cloudflare DNS 记录</h2>
    <p>选择已保存的节点、服务商和主机名。先读取当前记录，再选择新建或指定记录 ID。</p>
    <label>DNS 记录服务商<select aria-label="DNS 记录服务商" value={providerId} onChange={e => { targetChanged(); setProvider(e.target.value); setHostname(''); }}><option value="">请选择服务商</option>{providers.map(p => <option key={p.id} value={p.id}>{p.name} ({p.zone_id})</option>)}</select></label>
    <label>DNS 记录主机名<select aria-label="DNS 记录主机名" value={hostname?.id ?? ''} onChange={e => { targetChanged(); setHostname(e.target.value); }}><option value="">请选择主机名</option>{hostnames.filter(h => h.node_id === nodeId && h.provider_id === providerId).map(h => <option key={h.id} value={h.id}>{h.fqdn}</option>)}</select></label>
    <button disabled={!hostname || reading || busy} onClick={() => void read()}>读取当前 DNS 记录</button>
    {facts && <><p>区域 {facts.zone_name} ({facts.zone_id}) · {facts.fqdn} · 读取时间 {facts.read_at}</p>
      {facts.records.length === 0 ? <p>当前没有记录。</p> : <table><thead><tr><th>ID</th><th>类型</th><th>地址 / 内容</th><th>TTL</th><th>代理</th><th>支持代理</th></tr></thead><tbody>{facts.records.map(r => <tr key={r.id}><td>{r.id}</td><td>{r.type}</td><td>{r.content}</td><td>{r.ttl === 1 ? '1（自动）' : r.ttl}</td><td>{String(r.proxied)}</td><td>{String(r.proxiable)}</td></tr>)}</tbody></table>}
      <label>目标 DNS 记录<select aria-label="目标 DNS 记录" value={recordId} onChange={e => select(e.target.value)}><option value="">请选择连接</option><option value="new">新建 A / AAAA 记录</option>{facts.records.map(r => <option key={r.id} value={r.id}>{r.id} · {r.type} · {r.content} · TTL {r.ttl} · 代理 {String(r.proxied)}{r.type !== 'A' && r.type !== 'AAAA' ? ' （只读）' : ''}</option>)}</select></label>
      {(writable || recordId === 'new') && <><label>DNS 记录类型<select aria-label="DNS 记录类型" disabled={recordId !== 'new'} value={type} onChange={e => { invalidate(); setType(e.target.value as 'A' | 'AAAA'); }}><option>A</option><option>AAAA</option></select></label>
        <label>DNS 地址<input aria-label="DNS 地址" value={content} onChange={e => { invalidate(); setContent(e.target.value); }} /></label>
        <label>DNS TTL（秒）<input aria-label="DNS TTL（秒）" type="number" min="1" step="1" value={ttl} onChange={e => { invalidate(); setTTL(e.target.value); }} /></label>
        <label><input aria-label="DNS 代理状态" type="checkbox" checked={proxied} onChange={e => { invalidate(); setProxied(e.target.checked); }} />启用 Cloudflare 代理</label>
        <p>TTL 为 1 表示自动。Cloudflare 可能将代理记录的 TTL 调为自动。区域决定是否接受自定义 TTL，API 结果仅反映记录状态，传播及 Xray 连通性需另行验证。</p>
        <button disabled={busy || reading} onClick={() => prepare('upsert')}>{recordId === 'new' ? '核对新 DNS 记录' : '核对 DNS 地址和 TTL 修改'}</button>{' '}
        <button disabled={!writable || busy || reading} onClick={() => prepare('proxy')}>核对代理状态修改</button>
      </>}
    </>}
    {review && <section role="dialog" aria-label="确认 DNS 变更"><h3>确认 DNS 变更</h3>
      <p>节点 {review.node} ({review.nodeId}）· 服务商 {review.provider} ({review.facts.provider_id}）· 区域 {review.facts.zone_name} ({review.facts.zone_id})</p>
      <p>{review.facts.fqdn} · {review.recordId === 'new' ? '新记录' : `指定记录 ${review.recordId}`} · {review.operation === 'proxy' ? '仅修改代理状态' : '修改地址、TTL 和代理状态'}</p>
      <h4>修改前</h4><pre>{stringify(review.facts.records.find(r => r.id === review.recordId) ?? null, null, 2)}</pre>
      <h4>请求值</h4><pre>{stringify(review.requested, null, 2)}</pre>
      <p>启用代理后 TTL 可能调为自动。确认一次将创建一个任务。</p>
      <button disabled={busy} onClick={() => void confirm()}>确认 DNS 变更</button>{' '}<button onClick={invalidate}>取消 DNS 变更</button>
    </section>}
    {busy && <p role="status">正在提交 DNS 变更…</p>}{reading && <p role="status">正在读取 DNS 状态…</p>}{notice && <p role="status">{notice}</p>}{error && <ErrorBlock error={error} />}
    {task && <section aria-label="DNS 任务"><h3>DNS 任务</h3><p>{task.id} · {task.kind} · 节点 {task.node_id} · {stateLabel(task.status)} · {stateLabel(task.phase)} · {task.progress}</p>
      <button disabled={reading || busy} onClick={() => void readTask()}>读取 DNS 任务</button>{' '}<Link to={`/tasks?task_id=${encodeURIComponent(task.id)}`}>查看本次 DNS 任务</Link>
      <p>任务详情分别记录请求值、变更前状态、变更结果、独立观测及失败或未知情况。</p><pre>{stringify(task.payload, null, 2)}</pre>
    </section>}
  </section>;
}
