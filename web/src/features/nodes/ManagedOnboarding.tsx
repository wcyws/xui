import { useCallback, useEffect, useRef, useState } from 'react';
import { Link, useLocation } from 'react-router-dom';
import { useApiClient, type ApiError, type CredentialView, type NodeSummary, type PasswordPolicyState, type RecoveryTarget, type TaskRecord } from '../../api';
import { ErrorBlock } from '../../components';
import { stateLabel } from '../../components/taskLabels';
import { credentialLabel } from './CredentialEdit';

export function ManagedOnboarding({ retry, credentials, onRegister, onCancel, onAccepted }: {
  retry?: {node:NodeSummary; after?:string} | null;
  credentials: CredentialView[];
  onRegister: () => void;
  onCancel: () => void;
  onAccepted: (task: TaskRecord) => void;
}) {
  const client = useApiClient();
  const [ip, setIP] = useState(retry?.node.host ?? '');
  const [port, setPort] = useState(String(retry?.node.sshPort ?? 22));
  const [alias, setAlias] = useState(retry?.node.alias ?? '');
  const [method, setMethod] = useState(retry && credentials.some(c => c.id === retry.node.credentialId) ? 'saved' : 'password');
  const [secret, setSecret] = useState('');
  const [credential, setCredential] = useState(retry?.node.credentialId ?? '');
  const [busy, setBusy] = useState(false);
  const pending = useRef(false);
  const [error, setError] = useState<ApiError | null>(null);
  const ready = ip.trim() && Number.isInteger(Number(port)) && Number(port) >= 1 && Number(port) <= 65535 &&
    (method === 'saved' ? credentials.some(c => c.id === credential) : secret);

  async function submit(event: React.FormEvent) {
    event.preventDefault();
    if (pending.current || !ready) return;
    pending.current = true;
    setBusy(true);
    setError(null);
    const auth = method === 'password' ? {password: secret} : method === 'private_key' ? {private_key: secret} : {credential_id: credential};
    const request = client.onboardNode({node_id:retry?.node.id, after_task_id:retry?.after, ip: ip.trim(), ssh_port: Number(port), alias: alias.trim(), ...auth});
    setSecret('');
    const reply = await request;
    pending.current = false;
    setBusy(false);
    if (reply.ok) onAccepted(reply.value);
    else setError(reply.error);
  }

  return <section className="panel fleet-admission" aria-labelledby="managed-onboarding-title">
    <button type="button" className="fleet-back" onClick={onCancel} disabled={busy}>← 返回节点清单</button>
    <h1 id="managed-onboarding-title">{retry ? `接入 ${retry.node.alias} · ${retry.node.host}:${retry.node.sshPort}` : '接入节点'}</h1>
    <form id="managed-onboarding" className="node-onboarding" onSubmit={submit}>
      <label>节点名称（可选）<input value={alias} disabled={busy} placeholder="默认使用节点 IP" onChange={e => setAlias(e.target.value)} /></label>
      <div className="node-form-modal__endpoint">
        <label>节点 IP<input value={ip} placeholder="192.0.2.10" required disabled={busy || !!retry} onChange={e => setIP(e.target.value)} /></label>
        <label>SSH 端口<input type="number" min="1" max="65535" required value={port} disabled={busy || !!retry} onChange={e => setPort(e.target.value)} /></label>
      </div>
      <label>root 认证方式<select value={method} disabled={busy} onChange={e => { setMethod(e.target.value); setSecret(''); setError(null); }}>
        <option value="password">密码</option><option value="private_key">公钥认证 · 输入匹配私钥</option><option value="saved">公钥认证 · 使用已存凭据</option>
      </select></label>
      {method === 'saved' ? <label>已存 root 私钥<select required value={credential} disabled={busy} onChange={e => setCredential(e.target.value)}>
        <option value="">请选择私钥凭据</option>{credentials.map(c => <option key={c.id} value={c.id}>{credentialLabel(c, credentials)}</option>)}
      </select>{credentials.length === 0 && <span className="muted">请在节点清单的「管理 SSH 凭据」新建私钥，或选择直接输入匹配私钥。</span>}</label> : method === 'password'
        ? <label>当前 root 密码<input type="password" autoComplete="new-password" value={secret} placeholder="输入目标节点的认证资料" required disabled={busy} onChange={e => setSecret(e.target.value)} /></label>
        : <label>与目标公钥匹配的 SSH 私钥<textarea autoComplete="off" spellCheck={false} value={secret} placeholder="输入目标节点的认证资料" required disabled={busy} onChange={e => setSecret(e.target.value)} /></label>}
      <p>在空 Debian 12/13 上安装管理组件。验证独立密钥连接和恢复通道后关闭 SSH 密码登录。</p>
      {!retry && <button type="button" disabled={busy} onClick={onRegister}>仅登记连接资料（不安装）</button>}
      {error && <ErrorBlock title="接入请求失败" error={error} />}
      <footer><button type="submit" className="button-primary" disabled={busy || !ready}>{busy ? '正在提交…' : '初始化并接入'}</button>
        <button type="button" disabled={busy} onClick={onCancel}>取消</button></footer>
    </form>
  </section>;
}

const phases: Record<string, string> = {
  policy_state: '核对已恢复的 SSH 策略和管理环境', queued: '已接受', password_login: '验证密码登录', key_login: '验证密钥登录', environment_check: '检查空节点', management: '安装管理环境',
  install_key: '安装公钥', verify_key: '独立密钥登录', password_policy: '检查恢复并收紧密码', observe_password: '复核新会话',
  completed: '接入完成', unknown: '结果未知',
};
const outcomes: Record<string, string> = {
  pending: '待执行', saved: '已加密保存', installed: '公钥已安装', verified: '已验证', verification_failed: '已安装公钥，独立登录失败', unchanged: '保留原策略',
  session_verified: '原会话可恢复', armed: '已启用自动回滚', restored: '已恢复原策略', disabled: '已关闭',
  managed: '已安装并验证', failed: '失败', unknown: '结果未知', running: '进行中',
};

export function ManagedReceipt({ accepted, onTerminal }: { accepted: TaskRecord; onTerminal?: () => void }) {
  const client = useApiClient();
  const location = useLocation();
  const [task, setTask] = useState(accepted);
  const [error, setError] = useState<ApiError | null>(null);
  useEffect(() => {
    setTask(accepted);
    setError(null);
    return client.watchTaskRecordEvents(accepted.id, '0', {
      onTask(record) {
        if (record.id === accepted.id && record.node_id === accepted.node_id && record.kind === accepted.kind) setTask(record);
        else setError({ phase: 'fetch', cause: 'invalid_response', message: '任务与本次接入节点不匹配。' });
      },
      onLog() {}, onEnd() {}, onPage() {}, onError: setError,
    });
  }, [accepted, client]);
  const terminal = ['success', 'succeeded', 'failed'].includes(task.status);
  useEffect(() => {
    if (terminal) onTerminal?.();
  }, [terminal, onTerminal]);
  const data = task.payload && typeof task.payload === 'object' ? task.payload as Record<string, unknown> : {};
  const nested = data.bootstrap && typeof data.bootstrap === 'object' ? data.bootstrap as Record<string, unknown> : {};
  const remote = nested.receipt && typeof nested.receipt === 'object' ? nested.receipt as Record<string, unknown> : {};
  // Exit 41 carried only the original generic detail on older centers.
  const componentDetected = task.phase === 'environment_check' && data.initial_login === 'verified' &&
    typeof data.detail === 'string' && (data.detail.startsWith('空机检查发现已有组件：') || data.detail === '目标已有管理组件，请从原管理入口核对。');
  const assetsVerified = Array.isArray(remote.completed_actions) && remote.completed_actions.includes('verified-assets');
  const trust = data.trust_conflict && typeof data.trust_conflict === 'object' ? data.trust_conflict as Record<string, unknown> : {};
  const prior = trust.trusted && typeof trust.trusted === 'object' ? trust.trusted as Record<string, unknown> : {};
  const observed = trust.observed && typeof trust.observed === 'object' ? trust.observed as Record<string, unknown> : {};
  const diagnostics = <>

    {task.kind === 'node.onboard' ? <p>显示此节点原接入任务的记录。再次提交同一目标只读取该任务。</p> :
      typeof data.source_task === 'string' && <p>{data.dd_installation ? 'DD 恢复任务' : '原接入任务'} <Link state={{fleet:location.search}} to={`/tasks?task_id=${encodeURIComponent(data.source_task)}`}>{data.source_task}</Link></p>}
    <p role="status">{phases[task.phase || 'queued'] ?? task.phase} · {stateLabel(task.status === 'success' ? 'succeeded' : task.status)}</p>
    <p><Link state={{fleet:location.search}} to={`/tasks?task_id=${encodeURIComponent(task.id)}`}>查看原任务</Link></p>
    <dl>{Object.entries({ initial_login: '首次认证', key: '管理密钥', management: '管理环境', password: 'SSH 密码登录', recovery: '恢复检查' }).map(([field, label]) =>
      <div key={field}><dt>{label}</dt><dd>{outcomes[String(data[field])] ?? '待核对'}</dd></div>)}</dl>
    {typeof prior.version === 'string' && <p>原 SSH 信任版本 {prior.version} · 原指纹 {String(prior.fingerprint)} · 本次观察 {String(observed.endpoint)} {String(observed.fingerprint)}</p>}
    {task.kind === 'node.onboard.download-recovery' && assetsVerified && <p>节点已下载固定版本资产并完成摘要校验。</p>}
    {typeof nested.error_code === 'string' && <p>安装阶段 {String(nested.failure_phase)} · {nested.error_code}</p>}
    {error && <ErrorBlock error={error} title="接入进度读取失败，可打开原任务核对" />}
  </>;
  return <section className="node-onboarding panel admission-receipt" aria-label="本次接入结果">
    <h2>{componentDetected ? '已通过 SSH，检测到已有组件' : task.kind === 'node.onboard' ? '本次接入结果' : task.kind === 'node.onboard.download-recovery' ? '继续安装的结果' : '继续关闭密码登录的结果'}</h2>
    {typeof data.detail === 'string' && <p>{data.detail}</p>}
    {componentDetected && <p>请在原中心的节点清单按地址回访。来源未知时，请先向原管理员核对该地址与安装记录。若需恢复原中心，请使用原中心备份及配对密钥，打开<Link to="/system">系统维护 → 中心备份与恢复</Link>。</p>}
    {componentDetected ? <details><summary>查看任务与分步结果</summary>{diagnostics}</details> : diagnostics}
  </section>;
}

export function SavedPasswordPolicy({ node, blocked, refreshKey, targetRevision, onTarget, verified, displayedTask }: {
  node: NodeSummary; blocked: boolean; refreshKey: number; targetRevision: string; onTarget: (t?: RecoveryTarget) => void; verified?: RecoveryTarget; displayedTask?: string;
}) {
  const client = useApiClient();
  const location = useLocation();
  const [state, setState] = useState<PasswordPolicyState | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const sending = useRef(false);
  const generation = useRef(0);
  const [password, setPassword] = useState('');
  const [revision, setRevision] = useState(0);
  useEffect(() => { setPassword(''); }, [verified]);
  const observedTargetRevision = useRef(targetRevision);
  useEffect(() => {
    if (observedTargetRevision.current === targetRevision) return;
    observedTargetRevision.current = targetRevision;
    if (state?.download) setRevision(n => n + 1);
  }, [targetRevision, state]);
  const refresh = useCallback(() => setRevision(n => n + 1), []);
  useEffect(() => {
    let active = true;
    onTarget(undefined);
    setPassword('');
    client.getPasswordPolicy(node.id).then(reply => {
      if (!active) return;
      if (reply.ok) { setState(reply.value); onTarget(reply.value.download?.target); setError(null); }
      else { setState(null); setError(reply.error); }
    });
    return () => { active = false; };
  }, [client, node.id, refreshKey, revision, onTarget]);
  useEffect(() => {
    sending.current = false;
    setBusy(false);
    setState(null);
    setError(null);
    return () => { generation.current++; };
  }, [client, node.id]);
  const source = state?.managed ?? state?.original;
  async function submit() {
    if (blocked || sending.current || !state?.can_continue || !source) return;
    const token = generation.current;
    sending.current = true;
    setBusy(true);
    const after = (state.latest ?? source).id;
    const reply = await client.continuePasswordPolicy(node.id, after);
    if (generation.current !== token) return;
    sending.current = false;
    setBusy(false);
    if (reply.ok) { setState({...state, latest: reply.value, can_continue: false}); setError(null); }
    else setError(reply.error);
  }
  async function continueDownload() {
    const target = state?.download?.target;
    if (!target || verified !== target || !state?.original || (target.login_method !== 'publickey' && !password) || blocked || sending.current) return;
    const token = generation.current;
    sending.current = true;
    setBusy(true);
    const request = client.continueDownload(node.id, state.original.id, target, password);
    setPassword('');
    const reply = await request;
    if (generation.current !== token) return;
    sending.current = false;
    setBusy(false);
    if (reply.ok) { setState({...state, download: {latest: reply.value}}); onTarget(undefined); setError(null); }
    else setError(reply.error);
  }
  if (error && !state) return <ErrorBlock title="读取原接入结果失败" error={error} />;
  if (!state || !source) return null;
  return <section aria-label="原节点接入与密码登录">
    {state.original?.phase === 'environment_check' && state.original.status === 'failed' && state.original.id !== displayedTask && <ManagedReceipt accepted={state.original} />}
    {state.original && <p>原接入任务 <Link state={{fleet:location.search}} to={`/tasks?task_id=${encodeURIComponent(state.original.id)}`}>{state.original.id}</Link> · {stateLabel(state.original.status === 'success' ? 'succeeded' : state.original.status)}</p>}
    {state.managed && <p>{state.dd_installation ? 'DD 恢复任务' : '管理安装任务'} <Link state={{fleet:location.search}} to={`/tasks?task_id=${encodeURIComponent(state.managed.id)}`}>{state.managed.id}</Link></p>}
    {state.dd_installation && <details><summary>核对 DD 安装来源</summary>
      <p>原根任务 <Link state={{fleet:location.search}} to={`/tasks?task_id=${encodeURIComponent(state.dd_installation.root_task_id)}`}>{state.dd_installation.root_task_id}</Link></p>
      {state.dd_installation.previous_task_id && <p>本次继续自 <Link state={{fleet:location.search}} to={`/tasks?task_id=${encodeURIComponent(state.dd_installation.previous_task_id)}`}>{state.dd_installation.previous_task_id}</Link></p>}
      {state.dd_installation.attempt_task_id !== state.dd_installation.task_id && <p>管理安装执行任务 <Link state={{fleet:location.search}} to={`/tasks?task_id=${encodeURIComponent(state.dd_installation.attempt_task_id)}`}>{state.dd_installation.attempt_task_id}</Link></p>}
      <p>安装归属 {state.dd_installation.task_id} · 计划 {state.dd_installation.plan_id}</p>
    </details>}
    {state.download && <section aria-label="组件下载失败后的继续操作">
      <p>原接入的管理组件下载失败（download_failed），SSH 密码登录策略保持原值。</p>
      {state.download.reason && <p>{state.download.reason}</p>}
      {state.download.target && <>
        <p>目标 {state.download.target.host}:{state.download.target.ssh_port}，SSH 信任版本 {state.download.target.trust_version}。{state.download.target.login_method === 'publickey' ? '请先只复核已存私钥。' : '请先复核已存密钥和本次密码。'}继续安装后将验证独立密钥连接和恢复通道，再关闭 SSH 密码登录。</p>
        {state.download.target.login_method !== 'publickey' && <label>继续安装使用的当前 root 密码 <input type="password" autoComplete="new-password" value={password}
          disabled={blocked || busy || verified !== state.download.target} onChange={e => setPassword(e.target.value)} /></label>}
        <button type="button" disabled={blocked || busy || (state.download.target.login_method !== 'publickey' && !password) || verified !== state.download.target} onClick={continueDownload}>继续下载并安装管理组件</button>
      </>}
      {state.download.latest && <ManagedReceipt key={state.download.latest.id} accepted={state.download.latest}
        onTerminal={['queued', 'running'].includes(state.download.latest.status) ? refresh : undefined} />}
    </section>}
    {state.reason && <p>{state.reason}</p>}
    {state.can_continue && <><p>{node.host}:{node.sshPort}  将用已存密钥核对管理身份和恢复通道，关闭密码登录并从新连接复核。</p>
      <button type="button" disabled={blocked || busy} onClick={submit}>核验并关闭 SSH 密码登录</button></>}
    {state.latest && <ManagedReceipt key={state.latest.id} accepted={state.latest}
      onTerminal={['queued', 'running'].includes(state.latest.status) ? refresh : undefined} />}
    {error && <ErrorBlock title={state.download ? "继续安装失败" : "继续关闭密码登录失败"} error={error} />}
  </section>;
}
