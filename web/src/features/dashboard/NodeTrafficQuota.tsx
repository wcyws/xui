import { useEffect, useRef, useState } from 'react';
import { useApiClient, type NodeQuotaPolicy, type SavedNodeDetail } from '../../api';
import type { ApiError } from '../../api/errors';
import { ErrorBlock } from '../../components';

const modes = {
  max_in_out: '取 inbound / outbound 较大值',
  sum_in_out: 'inbound + outbound 合计',
  outbound_only: '仅 outbound',
};

export function NodeTrafficQuota({ nodeId, refreshKey, detail, detailError, onReread }: {
  nodeId: string; refreshKey: number; detail?: SavedNodeDetail; detailError?: ApiError; onReread: () => void;
}) {
  const client = useApiClient();
  const [read, reread] = useState(0);
  const current = useRef({ client, nodeId, refreshKey, read, generation: 0 });
  if (current.current.client !== client || current.current.nodeId !== nodeId || current.current.refreshKey !== refreshKey || current.current.read !== read) {
    current.current = { client, nodeId, refreshKey, read, generation: current.current.generation + 1 };
  }
  const generation = current.current.generation;
  const [state, setState] = useState<{ generation: number; policy?: NodeQuotaPolicy; error?: ApiError } | null>(null);
  useEffect(() => {
    let active = true;
    void client.getNodeQuota(nodeId).then(result => {
      if (!active || current.current.generation !== generation) return;
      setState(result.ok ? { generation, policy: result.value } : { generation, error: result.error });
    });
    return () => { active = false; };
  }, [client, nodeId, generation]);
  const shown = state?.generation === generation ? state : null;
  const observation = detail?.observation;
  const traffic = observation?.traffic;
  const value = traffic?.value;
  return <section aria-label="最近计量与中心 A 设置">
    <section aria-label="最近已保存流量">
      <h4>最近已保存流量（历史观察）</h4>
      <button type="button" onClick={onReread}>重读已保存流量</button>
      {!detail && !detailError && <p role="status">正在读取已保存流量…</p>}
      {detailError && <><ErrorBlock error={detailError} title="流量读取失败" /><p>Node {nodeId} · code: {detailError.code ?? '—'} · request_id: {detailError.requestId ?? '—'}</p></>}
      {detail && <p>本次中心读取完成时间：<time>{detail.read_at}</time></p>}
      {detail && observation === null && <p>未采集：中心没有该 Node 的流量观察。</p>}
      {observation && traffic && value && <>
        <p>中心最近收到观察：<time>{observation.received_at}</time></p>
        <p>Node {value.node_id} · 来源 source：{value.source} · 采集耗时 duration_ns：{traffic.duration_ns} ns</p>
        <p>段 error：{traffic.error ?? '无'}</p>
        {traffic.error !== null ? <p>流量段采集失败；本段计量未知。</p> : <>
          {value.node === null ? <p>Node counter 未取得；本地 A cycle 未知。</p> : <dl className="kv">
            <div><dt>Node 累计 inbound_total (B)</dt><dd>{value.node.inbound_total} B</dd></div>
            <div><dt>Node 累计 outbound_total (B)</dt><dd>{value.node.outbound_total} B</dd></div>
            <div><dt>Node 本地 A cycle_usage (B)</dt><dd>{value.node.cycle_usage} B</dd></div>
            <div><dt>Node 行 updated_at</dt><dd><time>{value.node.updated_at}</time></dd></div>
          </dl>}
          <details><summary>展开 inbound / outbound / client 原行</summary>
            <p>保留全部历史贡献与原顺序。client 是该 Node 的贡献，不是中心 B、在线人数或当前绑定数。</p>
            {(['inbounds', 'outbounds', 'clients'] as const).map(scope => <section key={scope} aria-label={`流量 ${scope}`}>
              <h5>{scope}</h5>
              {value[scope] === null ? <p>未取得（未知）</p> : value[scope].length === 0 ? <p>空集合（当次成功观察）</p> :
                <table><thead><tr><th>scope_id</th><th>累计 uplink_total (B)</th><th>累计 downlink_total (B)</th><th>本地 cycle_usage (B)</th><th>行 updated_at</th></tr></thead>
                  <tbody>{value[scope].map((row, i) => <tr key={i}><td>{row.scope_id}</td><td>{row.uplink_total} B</td><td>{row.downlink_total} B</td><td>{row.cycle_usage} B</td><td><time>{row.updated_at}</time></td></tr>)}</tbody>
                </table>}
            </section>)}
          </details>
        </>}
      </>}
    </section>
    <section aria-label="中心当前保存的 A 设置">
      <h4>中心当前保存的 A 设置</h4>
      <button type="button" onClick={() => reread(v => v + 1)}>重读中心 A 设置</button>
      {!shown && <p role="status">正在读取中心 A 设置…</p>}
      {shown?.error && <>
        {shown.error.code === 'NOT_FOUND' ? <p>中心 A 设置未配置（404）；未创建默认策略。</p> : <ErrorBlock error={shown.error} title="中心 A 设置读取失败" />}
        <p>Node {nodeId} · {shown.error.message} · code: {shown.error.code ?? '—'} · request_id: {shown.error.requestId ?? '—'}</p>
      </>}
      {shown?.policy && <dl className="kv">
        <div><dt>中心 A quota_bytes (B)，0 为 0，非无限</dt><dd>{String(shown.policy.quota_bytes)} B</dd></div>
        <div><dt>中心 A node_usage_mode</dt><dd>{modes[shown.policy.node_usage_mode]}（{shown.policy.node_usage_mode}）</dd></div>
      </dl>}
      <p>当前中心设置与历史 cycle 可能来自不同策略或时点；不表示 Node 已收到或当前允许使用，不计算余额或百分比。设置读取没有观察时钟。</p>
    </section>
  </section>;
}
