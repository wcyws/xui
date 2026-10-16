import { useEffect, useRef, useState, type ReactNode } from 'react';
import { useApiClient, type SavedNodeDetail, type SavedSection } from '../../api';
import type { ApiError } from '../../api/errors';
import { ErrorBlock } from '../../components';
import { NodeTrafficQuota } from './NodeTrafficQuota';

function Field({ label, value, unavailable }: { label: string; value: ReactNode; unavailable?: string }) {
  return <div><dt>{label}</dt><dd>{unavailable || value === null || value === undefined ? `未取得（${unavailable ?? 'unavailable'}）` : value}</dd></div>;
}

function Section<T>({ name, section, children }: { name: string; section: SavedSection<T>; children: ReactNode }) {
  return <section aria-label={name}>
    <h5>{name}</h5>
    <p>采集耗时：{section.duration_ns} ns</p>
    {section.error !== null ? <p>段采集失败：{section.error}</p> : children}
  </section>;
}

export type NodeDetailRead = { detail?: SavedNodeDetail; error?: ApiError } | null;
export type DetailReadReporter = (nodeId: string, read: NodeDetailRead) => void;

export function NodeResources({ nodeId, refreshKey, onDetailRead }: { nodeId: string; refreshKey: number; onDetailRead?: DetailReadReporter }) {
  const client = useApiClient();
  const [read, reread] = useState(0);
  const current = useRef({ client, nodeId, refreshKey, read, generation: 0 });
  if (current.current.client !== client || current.current.nodeId !== nodeId || current.current.refreshKey !== refreshKey || current.current.read !== read) {
    current.current = { client, nodeId, refreshKey, read, generation: current.current.generation + 1 };
  }
  const generation = current.current.generation;
  const [state, setState] = useState<{ generation: number; detail?: SavedNodeDetail; error?: ApiError } | null>(null);
  useEffect(() => {
    let active = true;
    onDetailRead?.(nodeId, null);
    void client.getNodeDetail(nodeId).then(result => {
      if (!active || current.current.generation !== generation) return;
      setState(result.ok ? { generation, detail: result.value } : { generation, error: result.error });
      onDetailRead?.(nodeId, result.ok ? { detail: result.value } : { error: result.error });
    });
    return () => { active = false; };
  }, [client, nodeId, generation, onDetailRead]);
  function rereadDetail() {
    onDetailRead?.(nodeId, null);
    reread(v => v + 1);
  }
  const shown = state?.generation === generation ? state : null;
  const detail = shown?.detail;
  const observation = detail?.observation;
  const s = observation?.system.value;
  const x = observation?.xray.value;
  return <section aria-label="最近已保存资源">
    <h4>最近已保存的历史观察</h4>
    <p>system / Xray 是近邻、非原子统一时刻的观察；不保证当前在线、ready、代理可用、已应用或限制已执行。重读仅 GET 中心记录。</p>
    <button type="button" onClick={rereadDetail}>重读已保存资源</button>
    {!shown && <p role="status">正在读取已保存资源…</p>}
    {shown?.error && <><ErrorBlock error={shown.error} title="资源读取失败" /><p>code: {shown.error.code ?? '—'} · request_id: {shown.error.requestId ?? '—'}</p></>}
    {detail && <p>本次中心读取完成时间：<time>{detail.read_at}</time></p>}
    {detail && observation === null && <p>未采集：中心没有该 Node 的完整观察。</p>}
    {observation && s && x && <>
      <p>中心最近收到时间：<time>{observation.received_at}</time></p>
      <Section name="system" section={observation.system}>
        <dl className="kv">
          <Field label="CPU busy (%)" unavailable={s.unavailable?.cpu} value={s.cpu ? `${s.cpu.usage_percent} % · 采样 ${s.cpu.sample_interval_ms} ms` : null} />
          <Field label="Load 1 / 5 / 15 分钟" unavailable={s.unavailable?.load} value={s.load ? `${s.load.load1} / ${s.load.load5} / ${s.load.load15}` : null} />
          <Field label="Memory used / available / total (B)" unavailable={s.unavailable?.memory} value={s.memory ? `${s.memory.used_bytes} / ${s.memory.available_bytes} / ${s.memory.total_bytes} B` : null} />
          <Field label="根 Disk path · used / free / total (B)" unavailable={s.unavailable?.disk} value={s.disk ? `${s.disk.path} · ${s.disk.used_bytes} / ${s.disk.free_bytes} / ${s.disk.total_bytes} B` : null} />
        </dl>
        <details><summary>更多系统资源</summary><dl className="kv">
          <Field label="Swap total / free / used (B)" unavailable={s.unavailable?.swap} value={s.swap ? `${s.swap.total_bytes} / ${s.swap.free_bytes} / ${s.swap.used_bytes} B` : null} />
          <Field label="逐网卡累计 RX / TX (B)，含 loopback / virtual，非速率或 A/B 账本" unavailable={s.unavailable?.network} value={s.network === null ? null : s.network.length === 0 ? '空集合（当次采集结果）' : <ul>{s.network.map(n => <li key={n.name}>{n.name} · RX {n.received_bytes} B · TX {n.sent_bytes} B</li>)}</ul>} />
          <Field label="Uptime (s)" unavailable={s.unavailable?.uptime} value={s.uptime ? `${s.uptime.seconds} s` : null} />
          <Field label="Kernel release" unavailable={s.unavailable?.kernel} value={s.kernel?.release} />
        </dl></details>
      </Section>
      <Section name="Xray（当次采集值）" section={observation.xray}>
        <dl className="kv">
          <Field label="Xray PID · RSS (B)" unavailable={x.unavailable?.runtime} value={x.runtime ? `${x.runtime.pid} · ${x.runtime.rss_bytes} B` : null} />
          <Field label="Xray version" unavailable={x.unavailable?.version} value={x.version} />
        </dl>
        <details><summary>更多 Xray 资源</summary><dl className="kv">
          <Field label="Runtime started_at" unavailable={x.unavailable?.runtime} value={x.runtime?.started_at} />
          <Field label="Runtime exit_status" unavailable={x.unavailable?.runtime} value={x.runtime?.exit_status} />
          <Field label="Automatic restart count（仅自动重启，非历史总数）" unavailable={x.unavailable?.automatic_restart_count} value={x.automatic_restart_count} />
          <Field label="Listeners protocol / address / port" unavailable={x.unavailable?.listeners} value={x.listeners === null ? null : x.listeners.length === 0 ? '空集合（当次采集结果）' : <ul>{x.listeners.map((l, i) => <li key={i}>{l.protocol} / {l.address} / {l.port}</li>)}</ul>} />
        </dl></details>
      </Section>
    </>}
    {observation && <section aria-label="最近采集在线 Client 身份">
      <h5>最近采集在线 Client 身份</h5>
      <p>Core 跟踪的身份观察；非自然人数、设备、IP 或连接数，不保证现在在线或代理业务成功。</p>
      {!observation.xray_online ? <p>未取得（旧记录缺少在线观察段）</p> : observation.xray_online.error !== null || observation.xray_online.value === null ? <p>未取得（{observation.xray_online.error ?? 'unavailable'}）</p> : <>
        <p>身份数：{observation.xray_online.value.client_ids.length}</p>
        {observation.xray_online.value.client_ids.length === 0 ? <p>ClientID：[]（本次成功采集为空）</p> : <ul aria-label="在线 ClientID">{observation.xray_online.value.client_ids.map(id => <li key={id}>{id}</li>)}</ul>}
        <p>Node 观察时间：<time>{observation.xray_online.value.observed_at}</time></p>
        <p>来源：{observation.xray_online.value.source} · revision：{observation.xray_online.value.revision_id} · {observation.xray_online.value.core_type} {observation.xray_online.value.core_version}</p>
      </>}
      <p>中心接收时间：<time>{observation.received_at}</time> · 本次中心读取时间：<time>{detail?.read_at}</time></p>
    </section>}
    <NodeTrafficQuota nodeId={nodeId} refreshKey={refreshKey} detail={detail} detailError={shown?.error} onReread={rereadDetail} />
  </section>;
}
