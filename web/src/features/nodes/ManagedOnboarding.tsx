import { useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import { useApiClient, type ApiError, type TaskRecord } from '../../api';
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
  queued: '已接受', password_login: '验证原登录', environment_check: '检查空节点', management: '安装管理环境',
  install_key: '安装公钥', verify_key: '独立密钥登录', password_policy: '检查恢复并收紧密码', observe_password: '复核新会话',
  completed: '接入完成', unknown: '结果未知',
};
const outcomes: Record<string, string> = {
  pending: '待执行', saved: '已加密保存', installed: '公钥已安装', verified: '已验证', verification_failed: '已安装公钥，独立登录失败', unchanged: '保留原策略',
  session_verified: '原会话可恢复', armed: '已启用自动回滚', restored: '已恢复原策略', disabled: '已关闭',
  managed: '已安装并验证', failed: '失败', unknown: '结果未知', running: '进行中',
};

export function ManagedReceipt({ accepted }: { accepted: TaskRecord }) {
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
  const data = task.payload && typeof task.payload === 'object' ? task.payload as Record<string, unknown> : {};
  const nested = data.bootstrap && typeof data.bootstrap === 'object' ? data.bootstrap as Record<string, unknown> : {};
  const trust = data.trust_conflict && typeof data.trust_conflict === 'object' ? data.trust_conflict as Record<string, unknown> : {};
  const prior = trust.trusted && typeof trust.trusted === 'object' ? trust.trusted as Record<string, unknown> : {};
  const observed = trust.observed && typeof trust.observed === 'object' ? trust.observed as Record<string, unknown> : {};
  return <section className="node-onboarding panel" aria-label="本次接入结果">
    <h2>本次接入结果</h2>
    <p>显示此节点原接入任务的记录。再次提交同一目标只读取该任务。</p>
    <p role="status">{phases[task.phase || 'queued'] ?? task.phase} · {stateLabel(task.status === 'success' ? 'succeeded' : task.status)}</p>
    <p>节点 {task.node_id} · <Link to={`/tasks?task_id=${encodeURIComponent(task.id)}`}>任务 {task.id}</Link></p>
    <dl>{Object.entries({ initial_login: '原密码登录', key: '管理密钥', management: '管理环境', password: 'SSH 密码登录', recovery: '恢复检查' }).map(([field, label]) =>
      <div key={field}><dt>{label}</dt><dd>{outcomes[String(data[field])] ?? '待核对'}</dd></div>)}</dl>
    {typeof prior.version === 'string' && <p>原 SSH 信任版本 {prior.version} · 原指纹 {String(prior.fingerprint)} · 本次观察 {String(observed.endpoint)} {String(observed.fingerprint)}</p>}
    {typeof data.detail === 'string' && <p>{data.detail}</p>}
    {typeof nested.error_code === 'string' && <p>安装阶段 {String(nested.failure_phase)} · {nested.error_code}</p>}
    {error && <ErrorBlock error={error} title="接入进度读取失败，可打开原任务核对" />}
  </section>;
}
