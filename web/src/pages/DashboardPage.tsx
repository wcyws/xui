import { stateLabel } from '../components/taskLabels';
import { useCallback, useEffect, useRef, useState } from 'react';
import { useApiClient } from '../api';
import type { NodeHealthCard, TaskRecord } from '../api/types';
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

export function DashboardPage() {
  const [refreshKey, refresh] = useState(0);
  useEffect(() => { const timer = setInterval(() => refresh(v => v + 1), 30000); return () => clearInterval(timer); }, []);
  const summary = useDashboardSummary(refreshKey);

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
        <ErrorBlock error={summary.error} title="暂时无法取得就绪状态" />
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
      <HealthCards refreshKey={refreshKey} onRefresh={() => refresh(v => v + 1)} />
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
    void client.getNodeHealthCards().then(result => {
      if (!active || source.current.generation !== generation) return;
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
  if (!shown) return <><OnlineIdentityOverview cards={null} reads={reads} /><p>正在读取节点健康状态…</p></>;
  return <section aria-label="节点健康">
    <h2>节点健康与代理检查</h2>
    <p>中心通过所选入口和客户端访问 https://www.google.com/generate_204。检查失败时，请结合节点状态和网络情况排查。</p>
    <OnlineIdentityOverview cards={directory && !directory.error ? directory.cards : null} directoryError={directory?.error} reads={reads} />
    {shown.error && <p role="alert">{shown.error}</p>}
    {shown.cards.map(card => <HealthCard key={card.node_id} card={card} refreshKey={refreshKey} onRefresh={onRefresh} onDetailRead={onDetailRead} />)}
  </section>;
}
function HealthCard({ card, refreshKey, onRefresh, onDetailRead }: { card: NodeHealthCard; refreshKey: number; onRefresh: () => void; onDetailRead: DetailReadReporter }) {
  const client = useApiClient();
  const [pending, setPending] = useState(false);
  const [task, setTask] = useState<TaskRecord | null>(null);
  const [error, setError] = useState('');
  const token = useRef(0);
  useEffect(() => () => { token.current++; }, [client, card.node_id]);
  const selectionVersion = card.selections.map(s => s.version).join(',');
  useEffect(() => { token.current++; setTask(null); setError(''); setPending(false); }, [selectionVersion]);
  useEffect(() => {
    if (!task || (task.status !== 'queued' && task.status !== 'running')) return;
    let active = true;
    const timer = setTimeout(() => {
      void client.getTaskRecord(task.id).then(result => {
        if (!active) return;
        if (!result.ok) { setError(result.error.message); return; }
        setTask(result.value);
        if (result.value.status !== 'queued' && result.value.status !== 'running') onRefresh();
      });
    }, 1000);
    return () => { active = false; clearTimeout(timer); };
  }, [client, task, onRefresh]);
  async function probe() {
    const current = ++token.current; setPending(true); setError('');
    const result = await client.probeNode(card.node_id);
    if (current !== token.current) return;
    setPending(false);
    if (result.ok) setTask(result.value); else setError(result.error.message);
  }
  return <article className="panel" aria-label={`节点 ${card.alias}`}>
    <h3>{card.alias} <small>{card.node_id}</small></h3>
    <p>管理状态： <strong>{stateLabel(card.management.state)}</strong> · 观测时间 {card.management.observed_at ?? '不可用'}</p>
    <NodeResources nodeId={card.node_id} refreshKey={refreshKey} onDetailRead={onDetailRead} />
    {card.candidates.length === 0 && <p>尚未配置已保存的入口。</p>}
    {card.candidates.map(candidate => {
      const record = card.selections.find(s => s.selection.inbound_id === candidate.inbound_id);
      const result = record?.result;
      const reason = result?.reason ? probeReasonLabel(result.reason) : undefined;
      const state = result?.state;
      const stateText = state && Object.hasOwn(probeStateLabels, state) ? probeStateLabels[state] : stateLabel(state || '尚未检查');
      return <div key={candidate.inbound_id}>
        <h4>{candidate.label} ({candidate.inbound_id})</h4>
        {!record ? <p>未选择，尚未检查</p> : <>
          <p>用户 {record.selection.client_id} · {record.selection.advertised.host}:{record.selection.advertised.port}</p>
          <p>代理： <strong>{stateText}</strong> · {result?.reason == null ? '等待读取样本' : <>{reason && `${reason} · `}<code>{result.reason}</code></>}</p>
          <p>观测时间 {result?.observed_at ?? '—'} · 来源修订版本 {result?.revision_id || '不可用'} · 下次自动检查 {record.next_due}</p>
        </>}
      </div>;
    })}
    {card.selections.filter(s => !card.candidates.some(c => c.inbound_id === s.selection.inbound_id)).map(s => <p key={s.version}>已保存的入口 {s.selection.inbound_id} 已不在当前草稿中： {s.result?.state ?? '尚未检查'}</p>)}
    <ProbeSelections card={card} onSaved={() => { token.current++; setTask(null); onRefresh(); }} />
    <button type="button" disabled={pending || task?.status === 'queued' || task?.status === 'running'} onClick={() => void probe()}>立即检查所选连接</button>
    {task && <p>任务 <a href={`/tasks?task_id=${encodeURIComponent(task.id)}`}>{task.id}</a>: {stateLabel(task.status)} / {stateLabel(task.phase)}</p>}
    {error && <p role="alert">{error}</p>}
  </article>;
}
