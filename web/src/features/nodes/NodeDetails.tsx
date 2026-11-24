import { useEffect, useRef, useState, type ReactNode } from 'react';
import { useApiClient, type NodeSummary, type SavedNodeDetail, type SavedObservation, type SavedSection, type SavedTraffic } from '../../api';
import type { ApiError } from '../../api/errors';
import { ErrorBlock } from '../../components';
import { isHistoricalObservation, SingBoxInstanceTraffic } from './SingBoxInstanceTraffic';

function scalar(value: unknown): string {
  if (value === null || value === undefined) return '未取得';
  if (typeof value === 'boolean') return value ? 'true' : 'false';
  return String(value);
}
const unit = (key: string) => /bytes|total$|usage$/.test(key) ? ' B' : key === 'seconds' || key === 'interval_seconds' ? ' s' : key === 'usage_percent' ? ' %' : key === 'sample_interval_ms' ? ' ms' : '';
// This table receives only the fixed public DTO, never the original material.
function Fields({ value, prefix = '' }: { value: unknown; prefix?: string }) {
  if (value === null || value === undefined) return <p>未取得</p>;
  if (Array.isArray(value) && value.length === 0) return <p>空集合（当次采集结果）</p>;
  if (typeof value !== 'object') return <p>{scalar(value)}</p>;
  return <dl>{Object.entries(value).map(([key, entry]) => <div key={key}><dt>{prefix + key}{unit(key)}</dt><dd>{entry !== null && typeof entry === 'object' ? <Fields value={entry} prefix={prefix + key + '.'} /> : scalar(entry)}</dd></div>)}</dl>;
}
function Section<T>({ name, section, children }: { name: string; section: SavedSection<T>; children?: ReactNode }) {
  return <section aria-label={name}><h4>{name}</h4><p>耗时 {section.duration_ns} ns · {section.error === null ? '段采集未报告错误' : '段采集失败：' + section.error}</p>{children ?? <Fields value={section.value} />}</section>;
}
function Traffic({ value }: { value: SavedTraffic }) {
  return <><p>节点 {value.node_id} · 来源 {value.source}</p><p>节点持久累计与本地周期；client 行是节点贡献，不是中心 B 或实时网卡速率。</p><Fields value={value.node} />{(['clients', 'inbounds', 'outbounds'] as const).map(scope => <section key={scope}><h5>{scope}</h5>{value[scope] === null ? <p>未取得</p> : value[scope].length === 0 ? <p>空集合</p> : <table><thead><tr><th>范围 ID</th><th>上行 lifetime B</th><th>下行 lifetime B</th><th>本地 cycle B</th><th>行更新时间</th></tr></thead><tbody>{value[scope].map((row, i) => <tr key={i}><td>{row.scope_id}</td><td>{row.uplink_total}</td><td>{row.downlink_total}</td><td>{row.cycle_usage}</td><td>{row.updated_at}</td></tr>)}</tbody></table>}</section>)}</>;
}

const confirmationReasons = new Map([
  ['no_live_window', '没有可用于确认的运行窗口'],
  ['window_invalid', '运行窗口已失效'],
  ['limits_unconfirmed', '未能确认限制执行'],
]);

function RuntimeConfirmation({ observation }: { observation: SavedObservation | null }) {
  const title = '采集时运行确认';
  const section = observation?.runtime_confirmation;
  if (!section) return <section aria-label={title}>
    <h4>{title}</h4>
    <p>{observation === null ? '未采集：中心没有该节点的完整观察。' : '已保存的观察中缺少运行确认段。'}</p>
  </section>;
  const { error, value } = section;
  if (error !== null) return <Section name={title} section={section}><p>运行确认未取得。</p></Section>;
  if (value === null) return <Section name={title} section={section}><p>运行确认段没有值。</p></Section>;

  const reason = confirmationReasons.get(value.reason);
  return <Section name={title} section={section}>
    <dl className="kv">
      <dt>节点确认结果</dt><dd>{value.confirmed ? '采集时已确认' : '采集时未确认'}</dd>
      <dt>采集时刻（UTC）</dt><dd><time dateTime={value.observed_at}>{value.observed_at}</time></dd>
      <dt>运行修订</dt><dd className="mono">{value.revision_id || '未取得'}</dd>
      <dt>原因</dt><dd>{reason ? `${reason}（${value.reason}）` : value.reason || '—'}</dd>
    </dl>
    <details>
      <summary>运行确认原字段</summary>
      <Fields value={value} />
    </details>
  </Section>;
}

export function NodeDetails({ node, selectable, onClose }: { node: NodeSummary; selectable: boolean; onClose: () => void }) {
  const client = useApiClient();
  const current = useRef({ client, id: node.id, selectable, generation: 0 });
  if (current.current.client !== client || current.current.id !== node.id || current.current.selectable !== selectable) current.current = { client, id: node.id, selectable, generation: current.current.generation + 1 };
  const generation = current.current.generation;
  const serial = useRef(0);
  const mounted = useRef(true);
  const [read, setRead] = useState(0);
  const [state, setState] = useState<{ generation: number; pending: boolean; detail?: SavedNodeDetail; error?: ApiError }>({ generation, pending: true });
  useEffect(() => { mounted.current = true; return () => { mounted.current = false; serial.current++; }; }, []);
  useEffect(() => {
    const token = ++serial.current;
    if (!selectable) return;
    setState({ generation, pending: true });
    void client.getNodeDetail(node.id).then(result => {
      if (!mounted.current || token !== serial.current || current.current.generation !== generation) return;
      setState(result.ok ? { generation, pending: false, detail: result.value } : { generation, pending: false, error: result.error });
    });
    return () => { serial.current++; };
  }, [client, node.id, selectable, generation, read]);
  const shown = state.generation === generation ? state : undefined;
  const detail = shown?.detail;
  const observation = detail?.observation;
  const singBoxSample = observation?.sing_box_instance_traffic;
  return <section id="node-details" tabIndex={-1} aria-label="节点已保存详情">
    <h3>详情 · {node.id}</h3>
    <p>历史观察仅表示采集当时的事实，不保证当前在线、就绪、已应用或限制已执行。重读只读取中心已保存记录。</p>
    <button onClick={() => { serial.current++; onClose(); }}>关闭详情</button>
    <button disabled={!selectable} onClick={() => { serial.current++; setRead(v => v + 1); }}>重读已保存观察</button>
    {!selectable ? <p>请先成功读取当前节点列表。</p> : shown?.pending ? <p role="status">正在读取已保存详情…</p> : null}
    {shown?.error ? <><ErrorBlock error={shown.error} title="详情读取失败" /><p>错误码： {shown.error.code ?? '—'} · 请求 ID： {shown.error.requestId ?? '—'}</p></> : null}
    {detail ? <>
      <p>本次中心读取完成时间：{detail.read_at}</p>
      {observation ? <p>中心最近收到时间：{observation.received_at}</p> : null}
      {observation && singBoxSample !== undefined ? <>
        {isHistoricalObservation(observation.received_at, detail.read_at) ? <p>历史观察（超过 90 秒）</p> : null}
        <p>采样时运行版本：{singBoxSample?.error === null && singBoxSample.value ? `sing-box ${singBoxSample.value.core_version}` : '未取得'}</p>
        <SingBoxInstanceTraffic section={singBoxSample} />
      </> : null}
      <RuntimeConfirmation observation={detail.observation} />
      <h4>中心节点记录</h4><Fields value={detail.node} />
    </> : null}
    {observation ? <>
      <p>格式版本：{observation.schema_version} · 原采集材料 request_id：{observation.request_id}</p>
      <Section name="system" section={observation.system} />
      <Section name="xray（当次采集值）" section={observation.xray} />
      <Section name="running_config（持久运行行，无采样时钟）" section={observation.running_config} />
      <Section name="traffic" section={observation.traffic}><Traffic value={observation.traffic.value} /></Section>
      <Section name="certificates" section={observation.certificates} />
      {!observation.node_a_cycle ? <p>节点额度 A 自动周期：缺少独立观察，收到与提交未知。</p> : <Section name="Node A 自动周期（历史观察）" section={observation.node_a_cycle}>{observation.node_a_cycle.error !== null || !observation.node_a_cycle.value ? <p>本段不可消费；其他观察保持。</p> : <><p>节点收到计划：{observation.node_a_cycle.value.reset_policy ? observation.node_a_cycle.value.reset_policy.kind : '关闭或未设置'} · 节点观察时间：{observation.node_a_cycle.value.observed_at}</p><Fields value={observation.node_a_cycle.value.reset_policy} /><p>关联最近 plan：{scalar(observation.node_a_cycle.value.plan_id)} · {observation.node_a_cycle.value.reset_policy ? '下一安排边界：' + scalar(observation.node_a_cycle.value.next_reset_at) : '关闭；保留进度仅作历史'}</p><p>cycle 已提交逻辑边界：{scalar(observation.node_a_cycle.value.last_reset_at)} · 实际提交：{scalar(observation.node_a_cycle.value.last_committed_at)}</p><p>该次施限：{scalar(observation.node_a_cycle.value.execution)} · 失败阶段：{scalar(observation.node_a_cycle.value.failure_phase)}</p></>}</Section>}
    </> : null}
  </section>;
}
