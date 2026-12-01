import type { NodeHealthCard, SavedXrayOnline } from '../../api/types';
import type { NodeDetailRead } from './NodeResources';

export function OnlineIdentityOverview({ cards, directoryError, reads }: {
  cards: NodeHealthCard[] | null; directoryError?: string; reads: Record<string, NodeDetailRead>;
}) {
  const sources: { card: NodeHealthCard; value: SavedXrayOnline; receivedAt: string; readAt: string }[] = [];
  const missing: { card: NodeHealthCard; reason: string }[] = [];
  for (const card of cards ?? []) {
    const read = reads[card.node_id];
    const observation = read?.detail?.observation;
    const section = observation?.xray_online;
    if (section && section.error === null && section.value !== null) {
      sources.push({ card, value: section.value, receivedAt: observation!.received_at, readAt: read!.detail!.read_at });
    } else {
      const reason = !read ? '正在读取详情' : read.error ? `${read.error.message} · 错误码： ${read.error.code ?? '—'} · 请求 ID： ${read.error.requestId ?? '—'}`
        : !observation ? '中心没有完整观察' : !section ? '旧记录缺少在线观察段' : section.error ?? '在线观察不可用';
      missing.push({ card, reason });
    }
  }
  const ids = [...new Set(sources.flatMap(s => s.value.client_ids))].sort();
  const complete = cards !== null && cards.length > 0 && missing.length === 0;
  return <section className="panel" aria-label="跨节点最近已保存在线身份总览">
    <h3>跨节点最近已保存在线客户端身份总览</h3>
    <p>各节点来自不同时间的最近已保存观察，按原 ClientID 去重；不是共同瞬时快照、当前全局在线、自然人数、设备/IP/连接数、持续在线或业务成功。</p>
    {cards === null ? <p role={directoryError ? 'alert' : 'status'}>{directoryError ? `节点目录读取失败：${directoryError}；覆盖范围未确认。` : '正在读取节点目录；覆盖范围未确认。'}</p>
      : cards.length === 0 ? <p>没有配置节点；没有成功观察覆盖。</p> : <>
        <p>成功覆盖：{sources.length} / {cards.length} 个已配置节点；{complete ? '全部已配置节点的最近保存在线观察均读取成功。' : '部分覆盖，未取得来源不能按零计入。'}</p>
        {sources.length === 0 ? <p>在线身份总览不可用；没有成功来源。</p> : ids.length === 0 && !complete ? <p>已取得来源的 ClientID：[]；部分覆盖，无法确定跨节点去重总数。</p> : <>
          <p>{complete ? '去重身份总数' : '已取得来源去重身份数'}：{ids.length}</p>
          {ids.length === 0 ? <p>ClientID：[]（全部来源本次成功观察为空）</p> : <ul aria-label="跨节点原 ClientID">
            {ids.map(id => <li key={id}>
              <strong>{id}</strong>
              <table aria-label={`ClientID ${id} 的全部来源`}><thead><tr><th>节点名称 / 原 NodeID</th><th>来源</th><th>修订 ID</th><th>内核 / 版本</th><th>节点观测时间</th><th>中心 received_at</th><th>本次详情 read_at</th></tr></thead>
                <tbody>{sources.filter(s => s.value.client_ids.includes(id)).map(s => <tr key={s.card.node_id}>
                  <td>{s.card.alias} / {s.value.node_id}</td><td>{s.value.source}</td><td>{s.value.revision_id}</td><td>{s.value.core_type} / {s.value.core_version}</td>
                  <td><time>{s.value.observed_at}</time></td><td><time>{s.receivedAt}</time></td><td><time>{s.readAt}</time></td>
                </tr>)}</tbody>
              </table>
            </li>)}
          </ul>}
        </>}
        <ul aria-label="每节点在线观察覆盖">
          {sources.map(s => <li key={s.card.node_id}>{s.card.alias} / {s.value.node_id}：成功，{s.value.client_ids.length} 个原身份；来源 {s.value.source} · 修订版本 {s.value.revision_id} · {s.value.core_type} {s.value.core_version} · 观测时间 <time>{s.value.observed_at}</time> · 接收时间 <time>{s.receivedAt}</time> · 读取时间 <time>{s.readAt}</time></li>)}
          {missing.map(s => <li key={s.card.node_id}>{s.card.alias} / {s.card.node_id}：未取得（{s.reason}）</li>)}
        </ul>
      </>}
  </section>;
}
