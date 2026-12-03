import { useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import { stringify } from 'lossless-json';
import type { ApiClient, ApiError, NodeSummary, TaskRecord } from '../../api';
import { ErrorBlock, Spinner } from '../../components';
import { stateLabel } from '../../components/taskLabels';
import { CertificateObservation } from './CertificateObservation';
import type { CertificateHostname, CertificateProfile } from './types';

function operationOutcome(task: TaskRecord) {
  if (task.status === 'queued' || task.status === 'running') return '尚未确定';
  const payload = task.payload;
  const outcome = payload && typeof payload === 'object' && 'outcome' in payload ? payload.outcome : null;
  switch (outcome) {
    case 'success': return '已完成';
    case 'skipped': return '已跳过';
    case 'failed': return '失败';
    case 'unknown': return '未知';
    default: return '未取得';
  }
}

function certificatePhase(phase: string) {
  switch (phase) {
    case 'policy': return '发送策略';
    case 'issue': return '签发';
    case 'renew': return '强制续签';
    default: return stateLabel(phase);
  }
}

export function CertificateDetails({ client, node, hostname, profile, requestPending, onRequestPending }: {
  client: ApiClient;
  node: NodeSummary;
  hostname: CertificateHostname;
  profile: CertificateProfile;
  requestPending: boolean;
  onRequestPending: (pending: boolean) => void;
}) {
  const [view, setView] = useState<'action' | 'observation'>('action');
  const [admission, setAdmission] = useState<TaskRecord | null>(null);
  const [result, setResult] = useState<TaskRecord | null>(null);
  const [submitting, setSubmitting] = useState('');
  const [reading, setReading] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const heading = useRef<HTMLHeadingElement>(null);
  const active = useRef(false);
  const inFlight = useRef(false);

  useEffect(() => {
    active.current = true;
    heading.current?.focus();
    return () => { active.current = false; };
  }, []);

  async function operation(kind: 'issue' | 'renew') {
    if (inFlight.current || requestPending || reading) return;
    inFlight.current = true;
    onRequestPending(true);
    setSubmitting(kind === 'issue' ? '正在提交签发请求' : '正在提交强制续签请求');
    setError(null);
    setAdmission(null);
    setResult(null);
    try {
      const response = await (kind === 'issue' ? client.issueCertificate(node.id, profile.id) : client.renewCertificate(node.id, profile.id));
      if (!active.current) return;
      if (response.ok) setAdmission(response.value); else setError(response.error);
    } finally {
      inFlight.current = false;
      onRequestPending(false);
      if (active.current) setSubmitting('');
    }
  }

  async function readTask() {
    if (!admission || inFlight.current || requestPending || reading) return;
    setReading(true);
    setError(null);
    const response = await client.getTaskRecord(admission.id);
    if (!active.current) return;
    if (response.ok) setResult(response.value); else setError(response.error);
    setReading(false);
  }

  const task = result ?? admission;
  const address = node.host.includes(':') && !node.host.startsWith('[') ? `[${node.host}]` : node.host;
  return <section className="panel cert-focus" aria-label="证书配置详情">
    <h2 tabIndex={-1} ref={heading}>{hostname.fqdn}</h2>
    <dl className="kv cert-facts" aria-label="所选证书目标">
      <dt>节点</dt><dd>{node.alias} · {address}:{node.sshPort}</dd>
      <dt>证书配置</dt><dd>{profile.name}</dd>
      <dt>中心保存时间</dt><dd><time dateTime={profile.updated_at}>{profile.updated_at}</time></dd>
    </dl>
    <div className="cert-actions" role="group" aria-label="证书操作">
      <button type="button" disabled={requestPending} aria-pressed={view === 'action'} onClick={() => setView('action')}>签发与续签</button>
      <button type="button" disabled={requestPending} aria-pressed={view === 'observation'} onClick={() => setView('observation')}>节点证书状态</button>
    </div>
    {view === 'action' ? <div className="cert-action-panel">
      <div className="cert-actions">
        <button type="button" className="button-primary" disabled={requestPending || reading} onClick={() => void operation('issue')}>签发证书</button>
        <button type="button" disabled={requestPending || reading} onClick={() => void operation('renew')}>强制续签证书</button>
      </div>
      <p className="muted">签发会发送中心已保存的策略。强制续签使用节点已收到的策略，节点也会每日检查。</p>
      {submitting && <Spinner label={submitting} />}
      {error && <ErrorBlock error={error} />}
      {admission && task && <section className="cert-receipt" aria-label="已受理的任务">
        <dl className="kv cert-facts" role="status">
          <dt>任务状态</dt><dd>{stateLabel(task.status)}</dd>
          <dt>本次办理结果</dt><dd>{operationOutcome(task)}</dd>
          {task.phase && <><dt>任务阶段</dt><dd>{certificatePhase(task.phase)}</dd></>}
        </dl>
        <p className="mono">{admission.id}</p>
        <div className="cert-actions">
          <Link to={`/tasks?task_id=${encodeURIComponent(admission.id)}`}>查看原任务详情与日志</Link>
          <button type="button" disabled={requestPending || reading} onClick={() => void readTask()}>读取已受理的任务</button>
        </div>
        {reading && <Spinner label="正在读取已受理的任务" />}
        <details><summary>原任务记录</summary><pre>{stringify(task, null, 2)}</pre></details>
      </section>}
    </div> : <CertificateObservation client={client} nodeId={node.id} profileId={profile.id} />}
    <details className="cert-disclosure">
      <summary>已保存的证书设置</summary>
      <dl className="kv cert-facts">
        <dt>节点 ID</dt><dd>{node.id}</dd>
        <dt>配置 ID</dt><dd>{profile.id}</dd>
        <dt>CA 目录</dt><dd>{profile.ca_directory}</dd>
        <dt>账户邮箱</dt><dd>{profile.account_email ?? '未填写'}</dd>
        <dt>证书路径</dt><dd>{profile.certificate_path}</dd>
        <dt>私钥路径</dt><dd>{profile.private_key_path}</dd>
      </dl>
      <Link to={`/nodes/${encodeURIComponent(node.id)}/xray`}>打开节点 TLS 设置</Link>
    </details>
  </section>;
}
