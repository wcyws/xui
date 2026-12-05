// SPDX-License-Identifier: GPL-3.0-only
// Domain search and row detail/actions adapted from 1Panel
// frontend/src/views/website/ssl/index.vue (e7ef3574, see ../../LICENSE.1panel).
import { useEffect, useRef, useState, type FormEvent } from 'react';
import { Link } from 'react-router-dom';
import type { ApiClient, ApiError, NodeSummary } from '../../api';
import { EmptyState, ErrorBlock, PageHeader, Spinner } from '../../components';
import { NodeFormModal } from '../nodes/NodeFormModal';
import { CertificateDetails } from './CertificateDetails';
import { CertificateObservation } from './CertificateObservation';
import { DNSRecordsManager } from './DNSRecordsManager';
import { HostnameBindingEditor } from './HostnameBindingEditor';
import type { CertificateHostname, CertificateProfile, CloudflareProvider } from './types';
import './certificates.css';

const tools = {
  provider: 'Cloudflare 服务商',
  hostname: '主机名',
  dns: 'Cloudflare DNS 记录',
  binding: 'TLS 域名绑定',
  observation: '节点证书状态',
};
type Tool = keyof typeof tools;
type Screen = 'list' | 'detail' | 'create' | Tool;

export function CertificatesManager({ client, dnsRequestPending, onDNSRequestPending, bindingRequestPending, onBindingRequestPending, actionPending, onActionPending }: {
  client: ApiClient;
  dnsRequestPending: boolean;
  onDNSRequestPending: (pending: boolean) => void;
  bindingRequestPending: boolean;
  onBindingRequestPending: (pending: boolean) => void;
  actionPending: boolean;
  onActionPending: (pending: boolean) => void;
}) {
  const [nodes, setNodes] = useState<NodeSummary[]>([]);
  const [providers, setProviders] = useState<CloudflareProvider[]>([]);
  const [hostnames, setHostnames] = useState<CertificateHostname[]>([]);
  const [profiles, setProfiles] = useState<CertificateProfile[]>([]);
  const [nodeFilter, setNodeFilter] = useState('');
  const [domain, setDomain] = useState('');
  const [screen, setScreen] = useState<Screen>('list');
  const [profileId, setProfileId] = useState('');
  const [node, setNode] = useState('');
  const [providerName, setProviderName] = useState('');
  const [zone, setZone] = useState('');
  const [token, setToken] = useState('');
  const [provider, setProvider] = useState('');
  const [fqdn, setFQDN] = useState('');
  const [hostname, setHostname] = useState('');
  const [nameOverride, setNameOverride] = useState<string | null>(null);
  const profileName = nameOverride ?? hostnames.find(h => h.id === hostname)?.fqdn ?? '';
  const [ca, setCA] = useState('');
  const [email, setEmail] = useState('');
  const [crt, setCRT] = useState('');
  const [key, setKey] = useState('');
  const [pending, setPending] = useState('正在读取已保存配置');
  const [notice, setNotice] = useState('');
  const [error, setError] = useState<ApiError | null>(null);
  const active = useRef(false);
  const generation = useRef(0);
  const current = (n: number) => active.current && generation.current === n;
  const busy = !!pending || actionPending || dnsRequestPending || bindingRequestPending;

  function begin(label: string) {
    const n = ++generation.current;
    setPending(label);
    setError(null);
    setNotice('');
    return n;
  }

  async function reload() {
    const n = begin('正在读取已保存配置');
    const [nodeResult, providerResult, hostnameResult, profileResult] = await Promise.all([
      client.listNodes(), client.listCloudflareProviders(), client.listCertificateHostnames(), client.listCertificateProfiles(),
    ]);
    if (!current(n)) return;
    if (nodeResult.ok) setNodes(nodeResult.value); else setError(nodeResult.error);
    if (providerResult.ok) setProviders(providerResult.value); else setError(providerResult.error);
    if (hostnameResult.ok) setHostnames(hostnameResult.value); else setError(hostnameResult.error);
    if (profileResult.ok) setProfiles(profileResult.value); else setError(profileResult.error);
    setPending('');
  }

  useEffect(() => {
    active.current = true;
    void reload();
    return () => { active.current = false; generation.current++; };
  }, [client]);

  function selectNode(id: string) {
    const matches = hostnames.filter(h => h.node_id === id);
    setHostname(matches.length === 1 ? matches[0].id : '');
    setNode(id);
    setError(null);
    setNotice('');
  }

  function open(next: Screen) {
    setError(null);
    setNotice('');
    setScreen(next);
  }

  function openTool(tool: 'create' | Tool, source?: CertificateHostname) {
    if (tool === 'create') {
      selectNode(source?.node_id ?? nodeFilter);
      if (source) setHostname(source.id);
      setNameOverride(null);
      setCA('');
      setEmail('');
      setCRT('');
      setKey('');
    } else if (nodeFilter) selectNode(nodeFilter);
    open(tool);
  }

  async function saveProvider(event: FormEvent) {
    event.preventDefault();
    const n = begin('正在保存服务商');
    const r = await client.createCloudflareProvider({ name: providerName, zone_id: zone, token });
    if (!current(n)) return;
    if (r.ok) {
      setProviders(v => [...v, r.value]);
      setToken('');
      setProvider(r.value.id);
      setNotice('服务商已保存到中心。');
    } else setError(r.error);
    setPending('');
  }

  async function saveHostname(event: FormEvent) {
    event.preventDefault();
    const n = begin('正在保存主机名');
    const r = await client.createCertificateHostname({ node_id: node, provider_id: provider, fqdn });
    if (!current(n)) return;
    if (r.ok) {
      setHostnames(v => [...v, r.value]);
      setHostname(r.value.id);
      setNotice('主机名已保存到中心。');
    } else setError(r.error);
    setPending('');
  }

  async function saveProfile(event: FormEvent) {
    event.preventDefault();
    const n = begin('正在保存证书配置');
    const r = await client.createCertificateProfile({ name: profileName, hostname_id: hostname, ca_directory: ca,
      ...(email ? { account_email: email } : {}), certificate_path: crt, private_key_path: key });
    if (!current(n)) return;
    if (r.ok) {
      setProfiles(v => [...v, r.value]);
      setProfileId(r.value.id);
      open('detail');
      setNotice('配置已保存到中心，可以在此办理证书。');
    } else setError(r.error);
    setPending('');
  }

  const nodeHostnames = hostnames.filter(h => h.node_id === node);
  const nodeOptions = nodes.map(n => <option key={n.id} value={n.id}>{n.alias} · {n.host}:{n.sshPort}</option>);
  const query = domain.trim().toLowerCase();
  const rows = profiles.map(profile => ({
    profile,
    node: nodes.find(n => n.id === profile.node_id),
    hostname: hostnames.find(h => h.id === profile.hostname_id && h.node_id === profile.node_id),
  }));
  const filtered = rows.filter(row => (!nodeFilter || row.profile.node_id === nodeFilter) &&
    (!query || row.hostname?.fqdn.toLowerCase().includes(query)));
  const selected = rows.find(row => row.profile.id === profileId);
  const feedback = <>
    {error && <ErrorBlock error={error} />}
    {notice && <p className="cert-receipt" role="status">{notice}</p>}
    {pending && <Spinner label={pending} />}
  </>;

  return <div className="page cert-workspace">
    <PageHeader title="证书管理" />
    {screen === 'list' || screen === 'create' ? (
      <section className="panel" aria-label="已保存的证书配置">
        <div className="cert-toolbar">
          <div className="cert-actions">
            <input type="search" aria-label="搜索域名" placeholder="搜索域名" value={domain} onChange={e => setDomain(e.target.value)} />
            <select aria-label="筛选节点" value={nodeFilter} onChange={e => setNodeFilter(e.target.value)}>
              <option value="">全部节点</option>{nodeOptions}
            </select>
          </div>
          <div className="cert-actions">
            <button type="button" disabled={busy} onClick={() => void reload()}>刷新</button>
            <button type="button" className="button-primary" disabled={busy} onClick={() => openTool('create')}>新建证书配置</button>
          </div>
        </div>
        {screen === 'list' && feedback}
        {filtered.length > 0 ? <table className="config-table cert-list">
          <thead><tr><th scope="col">域名</th><th scope="col">节点</th><th scope="col">证书配置</th><th scope="col">办理</th></tr></thead>
          <tbody>{filtered.map(row => <tr key={row.profile.id}>
            <td>{row.hostname?.fqdn ?? row.profile.hostname_id}</td>
            <td>{row.node?.alias ?? row.profile.node_id}{row.node && <small>{row.node.host}:{row.node.sshPort}</small>}</td>
            <td>{row.profile.name}</td>
            <td><button type="button" disabled={busy || !row.node || !row.hostname} onClick={() => {
              setProfileId(row.profile.id);
              open('detail');
            }}>查看与办理</button></td>
          </tr>)}</tbody>
        </table> : !pending && !error && <EmptyState>{query || nodeFilter ? '没有匹配的证书配置。' : '暂无已保存的证书配置。'}</EmptyState>}
        {screen === 'create' && <NodeFormModal open title="新建证书配置" headingId="certificate-create-title" submitting={busy}
          onCancel={() => open('list')} save={<button type="submit" form="certificate-create" className="button-primary" disabled={busy || !node}>保存证书配置</button>}>
          {feedback}
          <form id="certificate-create" onSubmit={saveProfile} aria-label="保存证书配置">
            <fieldset disabled={busy} className="cert-fields">
              <label className="cert-field">目标节点<select aria-label="目标节点" required value={node} onChange={e => selectNode(e.target.value)}>
                <option value="">请选择节点</option>{nodeOptions}
              </select></label>
              <label className="cert-field">已保存的主机名<select aria-label="已保存的主机名" required value={hostname} onChange={e => setHostname(e.target.value)}>
                <option value="">请选择主机名</option>{nodeHostnames.map(h => <option key={h.id} value={h.id}>{h.fqdn}</option>)}
              </select></label>
              <label className="cert-field">配置名称<input required value={profileName} placeholder="例如：网站证书" onChange={e => setNameOverride(e.target.value)} /></label>
              <label className="cert-field">CA 目录 URL<input required type="url" placeholder="https://acme.example.com/directory" value={ca} onChange={e => setCA(e.target.value)} /></label>
              <label className="cert-field">账户邮箱（可选）<input type="email" placeholder="admin@example.com" value={email} onChange={e => setEmail(e.target.value)} /></label>
              <label className="cert-field">节点证书文件路径<input required placeholder="/etc/ssl/site/fullchain.pem" value={crt} onChange={e => setCRT(e.target.value)} /></label>
              <label className="cert-field">节点私钥文件路径<input required placeholder="/etc/ssl/site/privkey.pem" value={key} onChange={e => setKey(e.target.value)} /></label>
              <div className="cert-actions">
                <button type="button" onClick={() => open('hostname')}>管理主机名</button>
              </div>
            </fieldset>
          </form>
        </NodeFormModal>}
        <details className="cert-disclosure">
          <summary>域名、DNS 与 TLS 设置</summary>
          <div className="cert-actions">
            {(Object.keys(tools) as Tool[]).map(tool => <button key={tool} type="button" disabled={busy} onClick={() => openTool(tool)}>{tools[tool]}</button>)}
          </div>
        </details>
      </section>
    ) : <>
      <div><button type="button" disabled={busy} onClick={() => open('list')}>返回证书清单</button></div>
      {feedback}
      {screen === 'detail' ? selected?.node && selected.hostname && (
        <>
        <CertificateDetails key={selected.profile.id} client={client} node={selected.node} hostname={selected.hostname} profile={selected.profile}
          requestPending={actionPending} onRequestPending={onActionPending} />
        <details className="cert-disclosure"><summary>主机名与 DNS 服务商</summary>
          <dl className="kv cert-facts">
            <dt>主机名 ID</dt><dd>{selected.hostname.id}</dd>
            <dt>DNS 服务商</dt><dd>{providers.find(p => p.id === selected.hostname?.provider_id)?.name ?? selected.hostname.provider_id}</dd>
            <dt>服务商 ID</dt><dd>{selected.hostname.provider_id}</dd>
          </dl>
        </details>
        </>
      ) : <section className="panel cert-settings">
        <h2>{tools[screen]}</h2>
        {screen !== 'provider' && <label className="cert-field">目标节点
          <select disabled={busy} value={node} onChange={e => selectNode(e.target.value)}>
            <option value="">请选择节点</option>{nodeOptions}
          </select>
        </label>}
        {screen === 'provider' && <>
          <ul>{providers.map(p => <li key={p.id}>{p.name} · 区域 {p.zone_id} · 令牌 {p.has_token ? '已保存' : '缺失'} · 保存时间 {p.updated_at}</li>)}</ul>
          <form onSubmit={saveProvider} aria-label="保存 Cloudflare 服务商">
            <fieldset disabled={busy} className="cert-fields">
              <label className="cert-field">服务商名称<input required placeholder="例如：网站 DNS" value={providerName} onChange={e => setProviderName(e.target.value)} /></label>
              <label className="cert-field">Cloudflare 区域 ID<input required placeholder="例如：0123456789abcdef0123456789abcdef" value={zone} onChange={e => setZone(e.target.value)} /></label>
              <label className="cert-field">Cloudflare 令牌<input required type="password" autoComplete="new-password" placeholder="输入此区域的 API 令牌" value={token} onChange={e => setToken(e.target.value)} /></label>
              <button type="submit" className="button-primary">保存服务商</button>
            </fieldset>
          </form>
        </>}
        {screen === 'hostname' && <>
          <ul>{nodeHostnames.map(h => <li key={h.id}>{h.fqdn} · 服务商 {providers.find(p => p.id === h.provider_id)?.name ?? h.provider_id} · 保存时间 {h.updated_at}
            <button type="button" disabled={busy} onClick={() => openTool('create', h)}>为此主机名新建配置</button></li>)}</ul>
          <form onSubmit={saveHostname} aria-label="保存主机名">
            <fieldset disabled={busy} className="cert-fields">
              <label className="cert-field">DNS 服务商<select required value={provider} onChange={e => setProvider(e.target.value)}>
                <option value="">请选择服务商</option>{providers.map(p => <option key={p.id} value={p.id}>{p.name}</option>)}
              </select></label>
              <label className="cert-field">主机名<input required placeholder="www.example.com" value={fqdn} onChange={e => setFQDN(e.target.value)} /></label>
              <div className="cert-actions">
                <button type="submit" className="button-primary" disabled={!node}>保存主机名</button>
                <button type="button" onClick={() => open('provider')}>管理服务商</button>
              </div>
            </fieldset>
          </form>
        </>}
        {screen === 'dns' && <DNSRecordsManager client={client} nodeId={node} nodes={nodes} providers={providers} hostnames={hostnames}
          requestPending={dnsRequestPending} onRequestPending={onDNSRequestPending} />}
        {screen === 'binding' && <>
          {node && <Link to={`/nodes/${encodeURIComponent(node)}/xray`}>打开节点 TLS 设置</Link>}
          <HostnameBindingEditor client={client} nodeId={node} hostnames={hostnames} profiles={profiles}
            requestPending={bindingRequestPending} onRequestPending={onBindingRequestPending} />
        </>}
        {screen === 'observation' && node && <CertificateObservation key={node} client={client} nodeId={node} />}
      </section>}
    </>}
  </div>;
}
