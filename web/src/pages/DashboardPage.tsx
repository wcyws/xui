import { stateLabel } from '../components/taskLabels';
import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react';
import { useApiClient } from '../api';
import type { NodeHealthCard, NodeSummary, ProbeRecord, TaskRecord } from '../api/types';
import { ProbeSelections } from '../components/ProbeSelections';
import { NodeResources, type DetailReadReporter, type NodeDetailRead } from '../features/dashboard/NodeResources';
import { OnlineIdentityOverview } from '../features/dashboard/OnlineIdentityOverview';
/**
 * 就绪状态摘要, per-Node management/proxy checks, and recently saved
 * system/Xray/traffic observations and central A settings through existing REST contracts.
 */

import { ErrorBlock, PageHeader, Pill, Spinner } from '../components';
import { useDashboardSummary } from '../hooks/useApiData';

const probeStateLabels: Record<string, string> = { success: '成功', blocked: '已阻止', unsupported: '暂不支持' };

const probeReasonLabels: Record<string, string> = {
  source_timeout: '读取节点运行状态超时',
  source_cancelled: '已取消读取节点运行状态',
  source_unavailable: '检查来源不可用',
  runtime_unknown: '节点运行状态尚未确认',
  official_client_unavailable: '官方检查客户端不可用',
  local_listener_unavailable: '本地监听不可用',
  client_config_unavailable: '检查客户端配置不可用',
  client_start_failed: '客户端启动失败',
  client_start_timeout: '等待客户端就绪超时',
  check_cancelled: '检查已取消',
  local_proxy_unavailable: '本地代理不可用',
  http_204: '收到 HTTP 204 响应',
  proxy_https_request_failed: '代理 HTTPS 请求失败',
  center_client_quota_exhausted: '中心客户端额度 B 已用尽',
  runtime_client_ineligible: '节点端客户端额度 B 不可用',
  runtime_client_blocked: '节点端客户端访问受限',
  no_applied_revision: '尚无已应用的修订版本',
};

function probeReasonLabel(reason: string) {
  if (Object.hasOwn(probeReasonLabels, reason)) return probeReasonLabels[reason];
  const status = /^target_http_([1-9][0-9]{2})$/.exec(reason)?.[1];
  return status ? `目标返回 HTTP ${status}` : undefined;
}

function probeSelectionVersion(records: ProbeRecord[]) {
  return records.map(record => record.version).join(',');
}

export function DashboardPage() {
  const [refreshKey, refresh] = useState(0);
  const onRefresh = useCallback(() => refresh(v => v + 1), []);
  useEffect(() => { const timer = setInterval(onRefresh, 30000); return () => clearInterval(timer); }, [onRefresh]);
  const summary = useDashboardSummary(refreshKey);
  const summaryUnavailable = summary.error?.cause === 'backend_error' && summary.error.code === 'UNAVAILABLE';

  return (
    <div className="page">
      <PageHeader
        title="运行总览"
        subtitle="查看节点的管理状态、代理检查与最近一次采集结果。"
      />

      <nav className="workflow-links" aria-label="常用操作">
        <a href="/nodes"><strong>接入节点</strong><span>创建 SSH 凭据并验证连接</span></a>
        <a href="/xray"><strong>编辑配置</strong><span>选择节点并保存 Xray 草稿</span></a>
        <a href="/deployments"><strong>部署应用</strong><span>下发已保存配置并查看结果</span></a>
      </nav>
      {summary.loading ? <Spinner label="正在读取总览…" /> : null}
      {summary.error ? (
        <ErrorBlock
          error={summary.error}
          title={summaryUnavailable ? '暂时无法取得管理就绪汇总' : '暂时无法取得就绪状态'}
          guidance={summaryUnavailable ? '可在下方查看各节点的管理状态与观测时间。' : undefined}
        />
      ) : null}
      {summary.data ? (
        <section className="panel" aria-label="就绪状态摘要">
          <div className="panel__head">
            <h2>管理就绪状态</h2>
            <Pill tone={summary.data.state === 'ready' ? 'good' : 'warn'}>
              {summary.data.state === 'ready' ? '已就绪' : '未就绪'}
            </Pill>
          </div>
          <dl className="kv">
            <dt>生成时间</dt>
            <dd>{summary.data.generatedAt}</dd>
            <dt>来源</dt>
            <dd className="mono">{summary.data.source.kind}</dd>
            <dt>观测时间</dt>
            <dd>{summary.data.source.observedAt}</dd>
          </dl>
        </section>
      ) : null}
      <HealthCards refreshKey={refreshKey} onRefresh={onRefresh} />
    </div>
  );
}

function HealthCards({ refreshKey, onRefresh }: { refreshKey: number; onRefresh: () => void }) {
  const client = useApiClient();
  const source = useRef({ client, generation: 0 });
  if (source.current.client !== client) source.current = { client, generation: source.current.generation + 1 };
  const generation = source.current.generation;
  const [state, setState] = useState<{ generation: number; refreshKey: number; cards: NodeHealthCard[]; error: string } | null>(null);
  const currentRead = useRef({ generation, refreshKey });
  currentRead.current = { generation, refreshKey };
  const directoryRead = useRef(0);
  const refreshCards = useCallback(() => {
    directoryRead.current++;
    onRefresh();
  }, [onRefresh]);
  const [details, setDetails] = useState<{ generation: number; refreshKey: number; reads: Record<string, NodeDetailRead> } | null>(null);
  const onDetailRead = useCallback<DetailReadReporter>((nodeId, read) => {
    if (currentRead.current.generation !== generation || currentRead.current.refreshKey !== refreshKey) return;
    setDetails(previous => ({ generation, refreshKey, reads: {
      ...(previous?.generation === generation && previous.refreshKey === refreshKey ? previous.reads : {}),
      [nodeId]: read,
    } }));
  }, [generation, refreshKey]);
  useEffect(() => {
    let active = true;
    const read = ++directoryRead.current;
    void client.getNodeHealthCards().then(result => {
      if (!active || directoryRead.current !== read || source.current.generation !== generation) return;
      const cards = result.ok ? result.value : [];
      setDetails(previous => previous?.generation === generation && previous.refreshKey === refreshKey
        ? { ...previous, reads: Object.fromEntries(Object.entries(previous.reads).filter(([id]) => cards.some(card => card.node_id === id))) } : previous);
      setState({ generation, refreshKey, cards, error: result.ok ? '' : result.error.message });
    });
    return () => { active = false; };
  }, [client, generation, refreshKey]);
  const shown = state?.generation === generation ? state : null;
  const directory = shown?.refreshKey === refreshKey ? shown : null;
  const reads = details?.generation === generation && details.refreshKey === refreshKey ? details.reads : {};
  return <section className="dashboard-health" aria-label="节点健康">
    <div>
      <h2>节点健康与代理检查</h2>
      <p className="node-list__source muted">中心通过所选入口和客户端访问 https://www.google.com/generate_204。检查失败时，请结合节点状态和网络情况排查。</p>
    </div>
    {!shown && <p>正在读取节点健康状态…</p>}
    {shown?.error && <p role="alert">{shown.error}</p>}
    {shown?.cards.map(card => <HealthCard key={card.node_id} card={card} node={reads[card.node_id]?.detail?.node} refreshKey={refreshKey}
      currentDirectory={directory !== null} onRefresh={refreshCards} onDetailRead={onDetailRead} />)}
    <OnlineIdentityOverview cards={directory && !directory.error ? directory.cards : null} directoryError={directory?.error} reads={reads} />
  </section>;
}

function ProbeEntry({ inboundId, label, record }: { inboundId: string; label?: string; record?: ProbeRecord }) {
  const result = record?.result;
  const state = result?.state;
  const stateText = state && Object.hasOwn(probeStateLabels, state) ? probeStateLabels[state]
    : stateLabel(state ?? (record ? '尚未检查' : '未选择，尚未检查'));
  const tone = state === 'success' ? 'good' : state === 'failed' ? 'bad'
    : state === 'stale' || state === 'blocked' ? 'warn' : 'neutral';
  const reason = result?.reason ? probeReasonLabel(result.reason) : undefined;

  return <li className="probe-card__entry" aria-label={`入口 ${inboundId}`}>
    <div className="node-list__toolbar">
      <div>
        <strong>{label || inboundId}</strong>
        {label === undefined ? <span className="node-list__secondary">已保存的入口不在当前草稿中</span>
          : <span className="node-list__secondary mono">{inboundId}</span>}
        {record && <span className="node-list__secondary">所选客户端 <span className="mono">{record.selection.client_id}</span></span>}
      </div>
      <div>
        <Pill tone={tone}>{stateText}</Pill>
        {record && <span className="node-list__secondary">观测时间 {result?.observed_at
          ? <time dateTime={result.observed_at}>{result.observed_at}</time> : '—'}</span>}
      </div>
    </div>
    {record && <details className="node-list__metadata">
      <summary>检查证据</summary>
      <dl className="kv">
        <dt>对外地址</dt><dd className="mono">{record.selection.advertised.host}:{record.selection.advertised.port}</dd>
        <dt>检查原因</dt><dd>{result?.reason == null ? '等待读取样本' : <>{reason && `${reason} · `}<code>{result.reason}</code></>}</dd>
        <dt>来源修订版本</dt><dd className="mono">{result?.revision_id || '不可用'}</dd>
        <dt>下次自动检查</dt><dd><time dateTime={record.next_due}>{record.next_due}</time></dd>
      </dl>
    </details>}
  </li>;
}

function HealthCard({ card, node, refreshKey, currentDirectory, onRefresh, onDetailRead }: {
  card: NodeHealthCard;
  node?: NodeSummary;
  refreshKey: number;
  currentDirectory: boolean;
  onRefresh: () => void;
  onDetailRead: DetailReadReporter;
}) {
  const client = useApiClient();
  const [pending, setPending] = useState(false);
  const [task, setTask] = useState<TaskRecord | null>(null);
  const [error, setError] = useState('');
  const token = useRef(0);
  const selectionVersion = useRef(probeSelectionVersion(card.selections));
  useLayoutEffect(() => () => { token.current++; }, [client, card.node_id]);
  const clearProbe = useCallback(() => {
    token.current++;
    setTask(null);
    setError('');
    setPending(false);
  }, []);
  useLayoutEffect(() => {
    if (!currentDirectory) return;
    const version = probeSelectionVersion(card.selections);
    if (version === selectionVersion.current) return;
    selectionVersion.current = version;
    clearProbe();
  }, [card.selections, clearProbe, currentDirectory]);
  function selectionsSaved(records: ProbeRecord[]) {
    // The PUT already supplies the version that the next manual check uses.
    selectionVersion.current = probeSelectionVersion(records);
    clearProbe();
    onRefresh();
  }
  useEffect(() => {
    if (!task || (task.status !== 'queued' && task.status !== 'running')) return;
    let active = true;
    const current = token.current;
    const timer = setTimeout(() => {
      void client.getTaskRecord(task.id).then(result => {
        if (!active || current !== token.current) return;
        if (!result.ok) { setError(result.error.message); return; }
        setTask(result.value);
        if (result.value.status !== 'queued' && result.value.status !== 'running') onRefresh();
      });
    }, 1000);
    return () => { active = false; clearTimeout(timer); };
  }, [client, task, onRefresh, refreshKey]);
  async function probe() {
    const current = ++token.current; setPending(true); setError('');
    const result = await client.probeNode(card.node_id);
    if (current !== token.current) return;
    setPending(false);
    if (result.ok) setTask(result.value); else setError(result.error.message);
  }
  const removed = card.selections.filter(record => !card.candidates.some(c => c.inbound_id === record.selection.inbound_id));
  return <article className="panel probe-card" aria-label={`节点 ${card.alias}`}>
    <header className="node-list__toolbar">
      <div><h3>{card.alias}</h3><span className="node-list__secondary mono">{node?.host ? `SSH ${node.host}:${node.sshPort}` : card.node_id}</span></div>
      <div>
        <span className="node-list__status"><span aria-hidden="true" className="node-list__dot" data-state={card.management.state} />管理状态： {stateLabel(card.management.state)}</span>
        <span className="node-list__secondary">管理观测时间 {card.management.observed_at
          ? <time dateTime={card.management.observed_at}>{card.management.observed_at}</time> : '不可用'}</span>
      </div>
    </header>
    <div className="node-list__actions">
      <a className="panel__link" href={`/statistics?node_id=${encodeURIComponent(card.node_id)}`}>查看用量历史</a>
      <button type="button" className="button-primary" disabled={pending || task?.status === 'queued' || task?.status === 'running'} onClick={() => void probe()}>立即检查所选连接</button>
      <ProbeSelections card={card} onSaved={selectionsSaved} />
    </div>
    {task && <p>
      本次任务 <a href={`/tasks?task_id=${encodeURIComponent(task.id)}`}>{task.id}</a> · {stateLabel(task.status)}
      {task.phase && <> / {task.phase === 'checks_not_successful' ? '检查未成功' : stateLabel(task.phase)}</>}
    </p>}
    {error && <p role="alert">{error}</p>}
    <section aria-label="各入口最近代理检查">
      <h4>各入口最近代理检查</h4>
      {card.candidates.length === 0 && <p className="muted">尚未配置已保存的入口。</p>}
      <ul className="probe-card__entries">
        {card.candidates.map(candidate => <ProbeEntry key={candidate.inbound_id} inboundId={candidate.inbound_id} label={candidate.label}
          record={card.selections.find(record => record.selection.inbound_id === candidate.inbound_id)} />)}
        {removed.map(record => <ProbeEntry key={record.selection.inbound_id} inboundId={record.selection.inbound_id} record={record} />)}
      </ul>
    </section>
    <details className="probe-card__resources">
      <summary>资源、用量与额度</summary>
      <p className="node-list__secondary mono">节点 ID {card.node_id}</p>
      <NodeResources nodeId={card.node_id} refreshKey={refreshKey} onDetailRead={onDetailRead} />
    </details>
  </article>;
}
