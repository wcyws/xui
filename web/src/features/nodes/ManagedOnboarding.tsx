import { useCallback, useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import { useApiClient, type ApiError, type NodeSummary, type PasswordPolicyState, type RecoveryTarget, type TaskRecord } from '../../api';
import { ErrorBlock } from '../../components';
import { stateLabel } from '../../components/taskLabels';
import { NodeFormModal } from './NodeFormModal';

export function ManagedOnboarding({ onCancel, onAccepted }: { onCancel: () => void; onAccepted: (task: TaskRecord) => void }) {
  const client = useApiClient();
  const [ip, setIP] = useState('');
  const [password, setPassword] = useState('');
  const [busy, setBusy] = useState(false);
  const pending = useRef(false);
  const [error, setError] = useState<ApiError | null>(null);

  async function submit(event: React.FormEvent) {
    event.preventDefault();
    if (pending.current || !ip.trim() || !password) return;
    pending.current = true;
    setBusy(true);
    setError(null);
    const request = client.onboardNode(ip.trim(), password);
    setPassword('');
    const reply = await request;
    pending.current = false;
    setBusy(false);
    if (reply.ok) onAccepted(reply.value);
    else setError(reply.error);
  }

  return <NodeFormModal open headingId="managed-onboarding-title" title="接入 Debian 节点" submitting={busy} onCancel={onCancel}
    save={<button form="managed-onboarding" type="submit" className="button-primary" disabled={busy || !ip.trim() || !password}>
      {busy ? '正在提交…' : '配置密钥并接入'}
    </button>}>
    <form id="managed-onboarding" className="node-onboarding" onSubmit={submit}>
      <label>节点 IP <input value={ip} required disabled={busy} onChange={e => setIP(e.target.value)} /></label>
      <label>当前 root 密码 <input type="password" autoComplete="off" value={password} required disabled={busy} onChange={e => setPassword(e.target.value)} /></label>
      <p>通过 root 连接 {ip.trim() || '目标 IP'} 的 SSH 22 端口。空 Debian 12/13 将安装 Xray 26.11.9 管理环境和节点组件 v0.1.7-pm07.3，管理地址为 127.0.0.1:10085。已有安装或端口冲突时停止。</p>
      <p>中心会保存此节点专用密钥。在新连接验证密钥并准备恢复后，关闭 SSH 密码登录。以后从节点列表直接管理。</p>
      {error && <ErrorBlock title="接入请求失败" error={error} />}
    </form>
  </NodeFormModal>;
}

const phases: Record<string, string> = {
  policy_state: '核对已恢复的 SSH 策略和管理环境', queued: '已接受', password_login: '验证原登录', environment_check: '检查空节点', management: '安装管理环境',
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
  const assetsVerified = Array.isArray(remote.completed_actions) && remote.completed_actions.includes('verified-assets');
  const trust = data.trust_conflict && typeof data.trust_conflict === 'object' ? data.trust_conflict as Record<string, unknown> : {};
  const prior = trust.trusted && typeof trust.trusted === 'object' ? trust.trusted as Record<string, unknown> : {};
  const observed = trust.observed && typeof trust.observed === 'object' ? trust.observed as Record<string, unknown> : {};
  return <section className="node-onboarding panel" aria-label="本次接入结果">
    <h2>{task.kind === 'node.onboard' ? '本次接入结果' : task.kind === 'node.onboard.download-recovery' ? '继续安装的结果' : '继续关闭密码登录的结果'}</h2>
    {task.kind === 'node.onboard' ? <p>显示此节点原接入任务的记录。再次提交同一目标只读取该任务。</p> :
      typeof data.source_task === 'string' && <p>原接入任务 <Link to={`/tasks?task_id=${encodeURIComponent(data.source_task)}`}>{data.source_task}</Link></p>}
    <p role="status">{phases[task.phase || 'queued'] ?? task.phase} · {stateLabel(task.status === 'success' ? 'succeeded' : task.status)}</p>
    <p>节点 {task.node_id} · <Link to={`/tasks?task_id=${encodeURIComponent(task.id)}`}>任务 {task.id}</Link></p>
    <dl>{Object.entries({ initial_login: '原密码登录', key: '管理密钥', management: '管理环境', password: 'SSH 密码登录', recovery: '恢复检查' }).map(([field, label]) =>
      <div key={field}><dt>{label}</dt><dd>{outcomes[String(data[field])] ?? '待核对'}</dd></div>)}</dl>
    {typeof prior.version === 'string' && <p>原 SSH 信任版本 {prior.version} · 原指纹 {String(prior.fingerprint)} · 本次观察 {String(observed.endpoint)} {String(observed.fingerprint)}</p>}
    {typeof data.detail === 'string' && <p>{data.detail}</p>}
    {task.kind === 'node.onboard.download-recovery' && assetsVerified && <p>节点已下载固定版本资产并完成摘要校验。</p>}
    {typeof nested.error_code === 'string' && <p>安装阶段 {String(nested.failure_phase)} · {nested.error_code}</p>}
    {error && <ErrorBlock error={error} title="接入进度读取失败，可打开原任务核对" />}
  </section>;
}

export function SavedPasswordPolicy({ node, blocked, refreshKey, targetRevision, onTarget, verified }: {
  node: NodeSummary; blocked: boolean; refreshKey: number; targetRevision: string; onTarget: (t?: RecoveryTarget) => void; verified?: RecoveryTarget;
}) {
  const client = useApiClient();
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
  async function submit() {
    if (blocked || sending.current || !state?.can_continue || !state.original) return;
    const token = generation.current;
    sending.current = true;
    setBusy(true);
    const after = (state.latest ?? state.original).id;
    const reply = await client.continuePasswordPolicy(node.id, after);
    if (generation.current !== token) return;
    sending.current = false;
    setBusy(false);
    if (reply.ok) { setState({...state, latest: reply.value, can_continue: false}); setError(null); }
    else setError(reply.error);
  }
  async function continueDownload() {
    const target = state?.download?.target;
    if (!target || verified !== target || !state?.original || !password || blocked || sending.current) return;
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
  if (!state?.original) return null;
  return <section aria-label="原节点接入与密码登录">
    <p>原接入任务 <Link to={`/tasks?task_id=${encodeURIComponent(state.original.id)}`}>{state.original.id}</Link> · {stateLabel(state.original.status === 'success' ? 'succeeded' : state.original.status)}</p>
    {state.download && <section aria-label="组件下载失败后的继续操作">
      <p>原接入的管理组件下载失败（download_failed），当时尚未安装公钥，密码登录策略保持原值。</p>
      {state.download.reason && <p>{state.download.reason}</p>}
      {state.download.target && <>
        <p>目标 {state.download.target.host}:{state.download.target.ssh_port}，SSH 信任版本 {state.download.target.trust_version}。请先复核已存密钥和本次密码。继续会在空 Debian 上下载安装管理组件，安装原专用公钥，在新连接验证并准备恢复后关闭 SSH 密码登录。</p>
        <label>继续安装使用的当前 root 密码 <input type="password" autoComplete="new-password" value={password}
          disabled={blocked || busy || verified !== state.download.target} onChange={e => setPassword(e.target.value)} /></label>
        <button type="button" disabled={blocked || busy || !password || verified !== state.download.target} onClick={continueDownload}>继续下载并安装管理组件</button>
      </>}
      {state.download.latest && <ManagedReceipt key={state.download.latest.id} accepted={state.download.latest}
        onTerminal={['queued', 'running'].includes(state.download.latest.status) ? refresh : undefined} />}
    </section>}
    {state.reason && <p>{state.reason}</p>}
    {state.can_continue && <><p>{node.host}:{node.sshPort} 的管理环境和密钥已验证，SSH 口令策略已恢复。继续将使用原密钥核对主机、关闭密码登录并从新连接验证。</p>
      <button type="button" disabled={blocked || busy} onClick={submit}>继续关闭 SSH 密码登录</button></>}
    {state.latest && <ManagedReceipt key={state.latest.id} accepted={state.latest}
      onTerminal={['queued', 'running'].includes(state.latest.status) ? refresh : undefined} />}
    {error && <ErrorBlock title={state.download ? "继续安装失败" : "继续关闭密码登录失败"} error={error} />}
  </section>;
}
