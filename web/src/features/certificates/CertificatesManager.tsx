import { stateLabel } from '../../components/taskLabels';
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
    <dl><dt>本次操作收到的策略</dt><dd>{value.policy_received_at}</dd><dt>开始 / 结束</dt><dd>{value.started_at} / {value.ended_at ?? '未知'}</dd>
      <dt>失败原因</dt><dd>{value.failure_code ?? '暂无记录'} / {value.failure_phase ?? '暂无记录'}</dd>
      <dt>ACME 退出状态</dt><dd>{value.acme_exit_code == null ? '暂无记录' : String(value.acme_exit_code)}</dd>
    </dl>
    {value.commit ? <><dl>
      <dt>已尝试安装 / 已安装</dt><dd>{String(value.commit.install_attempted)} / {String(value.commit.installed)}</dd>
      <dt>本次请求加载 / 已加载</dt><dd>{String(value.commit.load_requested)} / {String(value.commit.loaded)}</dd>
      <dt>来源版本 / 内核启动标识</dt><dd>{value.commit.revision_id || '暂无记录'} / {value.commit.core_boot_id || '暂无记录'}</dd>
      <dt>已恢复的文件</dt><dd>{value.commit.files_restored === null ? '尚未尝试' : String(value.commit.files_restored)}</dd>
    </dl><details><summary>操作限制与恢复记录</summary><pre>{stringify(value.commit, null, 2)}</pre></details></> : <p>暂无安装结果。</p>}
  </> : <p>尚未取得。</p>}</section>;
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
    const n = begin('正在读取已保存配置');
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
    event.preventDefault(); const n = begin('正在保存服务商');
    const r = await client.createCloudflareProvider({name: providerName, zone_id: zone, token});
    if (!current(n)) return;
    if (r.ok) { setProviders(v => [...v, r.value]); setToken(''); setProvider(r.value.id); setNotice('服务商已保存到中心。'); } else setError(r.error);
    setPending('');
  }
  async function saveHostname(event: FormEvent) {
    event.preventDefault(); const n = begin('正在保存主机名');
    const r = await client.createCertificateHostname({node_id: node, provider_id: provider, fqdn});
    if (!current(n)) return;
    if (r.ok) { setHostnames(v => [...v, r.value]); setHostname(r.value.id); setNotice('主机名已保存到中心。'); } else setError(r.error);
    setPending('');
  }
  async function saveProfile(event: FormEvent) {
    event.preventDefault(); const n = begin('正在保存证书配置');
    const r = await client.createCertificateProfile({name: profileName, hostname_id: hostname, ca_directory: ca, ...(email ? {account_email: email} : {}), certificate_path: crt, private_key_path: key});
    if (!current(n)) return;
    if (r.ok) { setProfiles(v => [...v, r.value]); setProfile(r.value.id); setNotice('证书配置已保存到中心。点击“签发证书”将其发送到节点。'); } else setError(r.error);
    setPending('');
  }
  async function operation(kind: 'issue' | 'renew') {
    const n = begin(kind === 'issue' ? '正在提交签发请求' : '正在提交强制续签请求'); setTask(null);
    const r = await (kind === 'issue' ? client.issueCertificate(node, profile) : client.renewCertificate(node, profile));
    if (!current(n)) return;
    if (r.ok) { setTask(r.value); setNotice('任务已受理，请读取结果以确认节点上的实际情况。'); } else setError(r.error);
    setPending('');
  }
  async function readFacts() {
    const n = begin('正在读取节点证书状态'); setFacts(null);
    const r = await client.getCertificateStatus(node);
    if (!current(n)) return;
    if (r.ok) setFacts(r.value); else setError(r.error);
    setPending('');
  }
  async function readTask() {
    if (!task) return; const n = begin('正在读取已受理的任务');
    const r = await client.getTaskRecord(task.id);
    if (!current(n)) return;
    if (r.ok) setTask(r.value); else setError(r.error);
    setPending('');
  }
  const nodeHostnames = hostnames.filter(h => h.node_id === node);
  const nodeProfiles = profiles.filter(p => p.node_id === node);
  const selected = nodeProfiles.find(p => p.id === profile);
  return <>
    <PageHeader title="证书管理" subtitle="保存证书策略，手动签发或续签，并查看节点上的证书状态。" />
    {error && <ErrorBlock error={error} />}
    {notice && <p role="status">{notice}</p>}
    {pending && <Spinner label={pending} />}
    <div className="node-onboarding"><fieldset disabled={!!pending || bindingRequestPending}>
      <button onClick={() => void reload()}>重新读取已保存配置</button>
      <label>目标节点<select aria-label="目标节点" value={node} onChange={e => { generation.current++; setNode(e.target.value); setHostname(''); setProfile(''); setFacts(null); setTask(null); setNotice(''); setError(null); }}>
        <option value="">请选择节点</option>{nodes.map(n => <option key={n.id} value={n.id}>{n.alias} ({n.id})</option>)}
      </select></label>
      <section className="panel"><h2>Cloudflare 服务商</h2>
        <ul>{providers.map(p => <li key={p.id}>{p.name} · 区域 {p.zone_id} · 令牌 {p.has_token ? '已保存' : '缺失'} · 保存时间 {p.updated_at}</li>)}</ul>
        <form className="panel" onSubmit={saveProvider} aria-label="保存 Cloudflare 服务商">
          <label>服务商名称<input required value={providerName} onChange={e => setProviderName(e.target.value)} /></label>
          <label>Cloudflare 区域 ID<input required value={zone} onChange={e => setZone(e.target.value)} /></label>
          <label>Cloudflare 令牌<input required type="password" autoComplete="new-password" value={token} onChange={e => setToken(e.target.value)} /></label>
          <button type="submit">保存服务商</button>
        </form>
      </section>
      <section className="panel"><h2>主机名</h2>
        <ul>{nodeHostnames.map(h => <li key={h.id}>{h.fqdn} · 服务商 {h.provider_id} · 保存时间 {h.updated_at}</li>)}</ul>
        <form className="panel" onSubmit={saveHostname} aria-label="保存主机名">
          <label>DNS 服务商<select aria-label="DNS 服务商" required value={provider} onChange={e => setProvider(e.target.value)}><option value="">请选择服务商</option>{providers.map(p => <option key={p.id} value={p.id}>{p.name}</option>)}</select></label>
          <label>主机名<input required value={fqdn} onChange={e => setFQDN(e.target.value)} /></label>
          <button type="submit" disabled={!node}>保存主机名</button>
        </form>
      </section>
      <section className="panel"><h2>证书配置</h2>
        <form className="panel" onSubmit={saveProfile} aria-label="保存证书配置">
          <label>配置名称<input required value={profileName} onChange={e => setProfileName(e.target.value)} /></label>
          <label>已保存的主机名<select aria-label="已保存的主机名" required value={hostname} onChange={e => setHostname(e.target.value)}><option value="">请选择主机名</option>{nodeHostnames.map(h => <option key={h.id} value={h.id}>{h.fqdn}</option>)}</select></label>
          <label>CA 目录 URL<input required type="url" value={ca} onChange={e => setCA(e.target.value)} /></label>
          <label>账户邮箱（可选）<input type="email" value={email} onChange={e => setEmail(e.target.value)} /></label>
          <label>节点证书文件路径<input required value={crt} onChange={e => setCRT(e.target.value)} /></label>
          <label>节点私钥文件路径<input required value={key} onChange={e => setKey(e.target.value)} /></label>
          <button type="submit" disabled={!node}>保存证书配置</button>
        </form>
        <label>已保存的配置<select aria-label="已保存的配置" value={profile} onChange={e => { setProfile(e.target.value); setTask(null); }}><option value="">请选择配置</option>{nodeProfiles.map(p => <option key={p.id} value={p.id}>{p.name}</option>)}</select></label>
        {selected && <dl><dt>中心已保存</dt><dd>{selected.updated_at}</dd><dt>主机名</dt><dd>{hostnames.find(h => h.id === selected.hostname_id)?.fqdn ?? selected.hostname_id}</dd><dt>CA 目录</dt><dd>{selected.ca_directory}</dd><dt>账户邮箱</dt><dd>{selected.account_email ?? '未填写'}</dd><dt>证书 / 私钥路径</dt><dd>{selected.certificate_path} / {selected.private_key_path}</dd></dl>}
        <button disabled={!selected} onClick={() => void operation('issue')}>签发证书</button>{' '}
        <button disabled={!selected} onClick={() => void operation('renew')}>强制续签证书</button>
        <p>签发会将已保存的策略发送至节点并请求签发。强制续签使用节点已收到的策略，每日自动检查也在该节点上运行。</p>
        {node && <p><Link to={`/nodes/${encodeURIComponent(node)}/xray`}>打开节点 TLS 设置</Link> ，保存相同的文件路径，再编译并手动下发。</p>}
      </section>
      {task && <section aria-label="证书任务"><h2>已受理的任务</h2><p>{task.id} · {stateLabel(task.status)} · {stateLabel(task.phase)}</p><button onClick={() => void readTask()}>读取已受理的任务</button> <Link to="/tasks">查看任务记录</Link><details><summary>任务记录</summary><pre>{stringify(task, null, 2)}</pre></details></section>}
      <section className="panel"><h2>节点观测</h2><button disabled={!node} onClick={() => void readFacts()}>读取节点证书状态</button>
        <p>加载和限制记录反映当时的操作。节点当前健康状态与流量需单独查看。</p>
        {facts && <>
          <dl><dt>中心接收 / 读取时间</dt><dd>{facts.received_at ?? '尚未取得'} / {facts.read_at}</dd><dt>读取失败</dt><dd>{facts.error_code ?? '暂无记录'}</dd><dt>文件状态</dt><dd>{facts.installation_error ?? (facts.installations === null ? '尚未取得' : '已取得')}</dd><dt>自主管理状态</dt><dd>{facts.autonomy_error ?? (facts.autonomy ? facts.autonomy.observed_at : '尚未取得')}</dd></dl>
          {facts.installations?.map(i => <article key={i.profile_id}><h3>当前文件 · {i.profile_id}</h3><p>文件： {i.certificate_path}</p><p>DNS 名称： {i.dns_names?.join(', ') || '无'} · 到期时间： {i.not_after}</p><p>最近安装： {i.last_result.stage} / {i.last_result.outcome} / {i.last_result.time} / {i.last_result.failure_step || 'no failure recorded'}</p></article>)}
          {facts.autonomy?.profiles.map(p => <article key={p.profile_id}><h3>{p.hostname} · {p.profile_id}</h3><p>节点收到的策略： {p.received_at}</p><p>{p.certificate_path} / {p.private_key_path}</p><Operation title="最近一次实际签发或续签" value={p.last_operation} /><Operation title="当前或已中断的操作" value={p.current_operation} /><Operation title="最近一次每日检查或跳过记录" value={p.last_check} /></article>)}
        </>}
      </section>
    </fieldset></div>
    <DNSRecordsManager client={client} nodeId={node} nodes={nodes} providers={providers} hostnames={hostnames} requestPending={dnsRequestPending} onRequestPending={onDNSRequestPending} />
    <HostnameBindingEditor client={client} nodeId={node} hostnames={hostnames} profiles={profiles} requestPending={bindingRequestPending} onRequestPending={onBindingRequestPending} />
  </>;
}
