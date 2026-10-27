import { useEffect, useRef, useState } from 'react';
import type { FormEvent } from 'react';
import { Link } from 'react-router-dom';
import { stringify } from 'lossless-json';
import type { ApiClient, ApiError, NodeSummary, TaskRecord } from '../../api';
import { ErrorBlock, PageHeader, Spinner } from '../../components';
import type { CloudflareProvider, CertificateHostname, CertificateProfile, CertificateStatus, CertificateOperation } from './types';
import { DNSRecordsManager } from './DNSRecordsManager';
import { HostnameBindingEditor } from './HostnameBindingEditor';

function Operation({ title, value }: { title: string; value: CertificateOperation | null }) {
  return <section aria-label={title}><h4>{title}</h4>{value ? <>
    <p>{value.operation} · {value.trigger} · {value.outcome}{value.skip_reason ? ` · ${value.skip_reason}` : ''}</p>
    <dl><dt>Policy received for this operation</dt><dd>{value.policy_received_at}</dd><dt>Started / ended</dt><dd>{value.started_at} / {value.ended_at ?? 'unknown'}</dd>
      <dt>Failure</dt><dd>{value.failure_code ?? 'none recorded'} / {value.failure_phase ?? 'none recorded'}</dd>
      <dt>ACME exit</dt><dd>{value.acme_exit_code == null ? 'not recorded' : String(value.acme_exit_code)}</dd>
    </dl>
    {value.commit ? <><dl>
      <dt>Installation attempted / installed</dt><dd>{String(value.commit.install_attempted)} / {String(value.commit.installed)}</dd>
      <dt>Load requested / loaded during this operation</dt><dd>{String(value.commit.load_requested)} / {String(value.commit.loaded)}</dd>
      <dt>Source revision / Core boot</dt><dd>{value.commit.revision_id || 'not recorded'} / {value.commit.core_boot_id || 'not recorded'}</dd>
      <dt>Files restored</dt><dd>{value.commit.files_restored === null ? 'not attempted' : String(value.commit.files_restored)}</dd>
    </dl><details><summary>Operation restriction and recovery facts</summary><pre>{stringify(value.commit, null, 2)}</pre></details></> : <p>No installation result recorded.</p>}
  </> : <p>Not obtained.</p>}</section>;
}

export function CertificatesManager({ client, dnsRequestPending = false, onDNSRequestPending, bindingRequestPending = false, onBindingRequestPending }: { client: ApiClient; dnsRequestPending?: boolean; onDNSRequestPending?: (pending: boolean) => void; bindingRequestPending?: boolean; onBindingRequestPending: (pending: boolean) => void }) {
  const [nodes, setNodes] = useState<NodeSummary[]>([]);
  const [providers, setProviders] = useState<CloudflareProvider[]>([]);
  const [hostnames, setHostnames] = useState<CertificateHostname[]>([]);
  const [profiles, setProfiles] = useState<CertificateProfile[]>([]);
  const [node, setNode] = useState('');
  const [providerName, setProviderName] = useState('');
  const [zone, setZone] = useState('');
  const [token, setToken] = useState('');
  const [provider, setProvider] = useState('');
  const [fqdn, setFQDN] = useState('');
  const [hostname, setHostname] = useState('');
  const [profileName, setProfileName] = useState('');
  const [ca, setCA] = useState('');
  const [email, setEmail] = useState('');
  const [crt, setCRT] = useState('');
  const [key, setKey] = useState('');
  const [profile, setProfile] = useState('');
  const [facts, setFacts] = useState<CertificateStatus | null>(null);
  const [task, setTask] = useState<TaskRecord | null>(null);
  const [pending, setPending] = useState('');
  const [notice, setNotice] = useState('');
  const [error, setError] = useState<ApiError | null>(null);
  const active = useRef(false), generation = useRef(0);
  const current = (n: number) => active.current && generation.current === n;
  function begin(label: string) { const n = ++generation.current; setPending(label); setError(null); setNotice(''); return n; }
  async function reload() {
    const n = begin('Reading saved configuration');
    const values = await Promise.all([client.listNodes(), client.listCloudflareProviders(), client.listCertificateHostnames(), client.listCertificateProfiles()]);
    if (!current(n)) return;
    const [a, b, c, d] = values;
    if (a.ok) setNodes(a.value); else setError(a.error);
    if (b.ok) setProviders(b.value); else setError(b.error);
    if (c.ok) setHostnames(c.value); else setError(c.error);
    if (d.ok) setProfiles(d.value); else setError(d.error);
    setPending('');
  }
  useEffect(() => { active.current = true; void reload(); return () => { active.current = false; generation.current++; }; }, [client]);
  async function saveProvider(event: FormEvent) {
    event.preventDefault(); const n = begin('Saving provider');
    const r = await client.createCloudflareProvider({name: providerName, zone_id: zone, token});
    if (!current(n)) return;
    if (r.ok) { setProviders(v => [...v, r.value]); setToken(''); setProvider(r.value.id); setNotice('Provider saved in the center.'); } else setError(r.error);
    setPending('');
  }
  async function saveHostname(event: FormEvent) {
    event.preventDefault(); const n = begin('Saving hostname');
    const r = await client.createCertificateHostname({node_id: node, provider_id: provider, fqdn});
    if (!current(n)) return;
    if (r.ok) { setHostnames(v => [...v, r.value]); setHostname(r.value.id); setNotice('Hostname saved in the center.'); } else setError(r.error);
    setPending('');
  }
  async function saveProfile(event: FormEvent) {
    event.preventDefault(); const n = begin('Saving certificate profile');
    const r = await client.createCertificateProfile({name: profileName, hostname_id: hostname, ca_directory: ca, ...(email ? {account_email: email} : {}), certificate_path: crt, private_key_path: key});
    if (!current(n)) return;
    if (r.ok) { setProfiles(v => [...v, r.value]); setProfile(r.value.id); setNotice('Certificate profile saved in the center. Use Issue to send it to the Node.'); } else setError(r.error);
    setPending('');
  }
  async function operation(kind: 'issue' | 'renew') {
    const n = begin(kind === 'issue' ? 'Submitting Issue' : 'Submitting forced renewal'); setTask(null);
    const r = await (kind === 'issue' ? client.issueCertificate(node, profile) : client.renewCertificate(node, profile));
    if (!current(n)) return;
    if (r.ok) { setTask(r.value); setNotice('Task accepted. Read its result to establish what happened on the Node.'); } else setError(r.error);
    setPending('');
  }
  async function readFacts() {
    const n = begin('Reading Node certificate facts'); setFacts(null);
    const r = await client.getCertificateStatus(node);
    if (!current(n)) return;
    if (r.ok) setFacts(r.value); else setError(r.error);
    setPending('');
  }
  async function readTask() {
    if (!task) return; const n = begin('Reading accepted Task');
    const r = await client.getTaskRecord(task.id);
    if (!current(n)) return;
    if (r.ok) setTask(r.value); else setError(r.error);
    setPending('');
  }
  const nodeHostnames = hostnames.filter(h => h.node_id === node);
  const nodeProfiles = profiles.filter(p => p.node_id === node);
  const selected = nodeProfiles.find(p => p.id === profile);
  return <>
    <PageHeader title="Certificates" subtitle="Save certificate policies, explicitly issue or renew, and read Node facts." />
    {error && <ErrorBlock error={error} />}
    {notice && <p role="status">{notice}</p>}
    {pending && <Spinner label={pending} />}
    <div className="node-onboarding"><fieldset disabled={!!pending || bindingRequestPending}>
      <button onClick={() => void reload()}>Reload saved configuration</button>
      <label>Target Node<select aria-label="Target Node" value={node} onChange={e => { generation.current++; setNode(e.target.value); setHostname(''); setProfile(''); setFacts(null); setTask(null); setNotice(''); setError(null); }}>
        <option value="">Choose a Node</option>{nodes.map(n => <option key={n.id} value={n.id}>{n.alias} ({n.id})</option>)}
      </select></label>
      <section className="panel"><h2>Cloudflare providers</h2>
        <ul>{providers.map(p => <li key={p.id}>{p.name} · zone {p.zone_id} · token {p.has_token ? 'stored' : 'missing'} · saved {p.updated_at}</li>)}</ul>
        <form className="panel" onSubmit={saveProvider} aria-label="Save Cloudflare provider">
          <label>Provider name<input required value={providerName} onChange={e => setProviderName(e.target.value)} /></label>
          <label>Cloudflare zone ID<input required value={zone} onChange={e => setZone(e.target.value)} /></label>
          <label>Cloudflare token<input required type="password" autoComplete="new-password" value={token} onChange={e => setToken(e.target.value)} /></label>
          <button type="submit">Save provider</button>
        </form>
      </section>
      <section className="panel"><h2>Hostnames</h2>
        <ul>{nodeHostnames.map(h => <li key={h.id}>{h.fqdn} · provider {h.provider_id} · saved {h.updated_at}</li>)}</ul>
        <form className="panel" onSubmit={saveHostname} aria-label="Save hostname">
          <label>DNS provider<select aria-label="DNS provider" required value={provider} onChange={e => setProvider(e.target.value)}><option value="">Choose a provider</option>{providers.map(p => <option key={p.id} value={p.id}>{p.name}</option>)}</select></label>
          <label>Explicit hostname<input required value={fqdn} onChange={e => setFQDN(e.target.value)} /></label>
          <button type="submit" disabled={!node}>Save hostname</button>
        </form>
      </section>
      <section className="panel"><h2>Certificate profiles</h2>
        <form className="panel" onSubmit={saveProfile} aria-label="Save certificate profile">
          <label>Profile name<input required value={profileName} onChange={e => setProfileName(e.target.value)} /></label>
          <label>Saved hostname<select aria-label="Saved hostname" required value={hostname} onChange={e => setHostname(e.target.value)}><option value="">Choose a hostname</option>{nodeHostnames.map(h => <option key={h.id} value={h.id}>{h.fqdn}</option>)}</select></label>
          <label>Explicit CA directory URL<input required type="url" value={ca} onChange={e => setCA(e.target.value)} /></label>
          <label>Account email (optional)<input type="email" value={email} onChange={e => setEmail(e.target.value)} /></label>
          <label>Node certificate file path<input required value={crt} onChange={e => setCRT(e.target.value)} /></label>
          <label>Node private key file path<input required value={key} onChange={e => setKey(e.target.value)} /></label>
          <button type="submit" disabled={!node}>Save certificate profile</button>
        </form>
        <label>Saved profile<select aria-label="Saved profile" value={profile} onChange={e => { setProfile(e.target.value); setTask(null); }}><option value="">Choose a profile</option>{nodeProfiles.map(p => <option key={p.id} value={p.id}>{p.name}</option>)}</select></label>
        {selected && <dl><dt>Center saved</dt><dd>{selected.updated_at}</dd><dt>Hostname</dt><dd>{hostnames.find(h => h.id === selected.hostname_id)?.fqdn ?? selected.hostname_id}</dd><dt>CA directory</dt><dd>{selected.ca_directory}</dd><dt>Account email</dt><dd>{selected.account_email ?? 'not supplied'}</dd><dt>Certificate / key path</dt><dd>{selected.certificate_path} / {selected.private_key_path}</dd></dl>}
        <button disabled={!selected} onClick={() => void operation('issue')}>Issue certificate</button>{' '}
        <button disabled={!selected} onClick={() => void operation('renew')}>Force renew certificate</button>
        <p>Issue sends this saved policy and then requests issuance. Forced renewal uses the policy already received by the Node. Automatic daily checks run on that Node.</p>
        {node && <p><Link to={`/nodes/${encodeURIComponent(node)}/xray`}>Open Node TLS settings</Link> to save the same file paths, compile, and explicitly Push.</p>}
      </section>
      {task && <section aria-label="Certificate Task"><h2>Accepted Task</h2><p>{task.id} · {task.status} · {task.phase}</p><button onClick={() => void readTask()}>Read accepted Task</button> <Link to="/tasks">Open Tasks</Link><details><summary>Task record</summary><pre>{stringify(task, null, 2)}</pre></details></section>}
      <section className="panel"><h2>Node observations</h2><button disabled={!node} onClick={() => void readFacts()}>Read Node certificate facts</button>
        <p>Historical load and restriction receipts describe their operation. Read current Node health and traffic observations separately.</p>
        {facts && <>
          <dl><dt>Center received / read</dt><dd>{facts.received_at ?? 'not obtained'} / {facts.read_at}</dd><dt>Read error</dt><dd>{facts.error_code ?? 'none recorded'}</dd><dt>File observation</dt><dd>{facts.installation_error ?? (facts.installations === null ? 'not obtained' : 'obtained')}</dd><dt>Autonomy observation</dt><dd>{facts.autonomy_error ?? (facts.autonomy ? facts.autonomy.observed_at : 'not obtained')}</dd></dl>
          {facts.installations?.map(i => <article key={i.profile_id}><h3>Current file · {i.profile_id}</h3><p>File: {i.certificate_path}</p><p>DNS names: {i.dns_names?.join(', ') || 'none'} · NotAfter: {i.not_after}</p><p>Latest install: {i.last_result.stage} / {i.last_result.outcome} / {i.last_result.time} / {i.last_result.failure_step || 'no failure recorded'}</p></article>)}
          {facts.autonomy?.profiles.map(p => <article key={p.profile_id}><h3>{p.hostname} · {p.profile_id}</h3><p>Node received policy: {p.received_at}</p><p>{p.certificate_path} / {p.private_key_path}</p><Operation title="Latest actual issue or renew" value={p.last_operation} /><Operation title="Current or interrupted operation" value={p.current_operation} /><Operation title="Latest daily check or skip" value={p.last_check} /></article>)}
        </>}
      </section>
    </fieldset></div>
    <DNSRecordsManager client={client} nodeId={node} nodes={nodes} providers={providers} hostnames={hostnames} requestPending={dnsRequestPending} onRequestPending={onDNSRequestPending} />
    <HostnameBindingEditor client={client} nodeId={node} hostnames={hostnames} profiles={profiles} requestPending={bindingRequestPending} onRequestPending={onBindingRequestPending} />
  </>;
}
