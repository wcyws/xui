import { useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import type { ApiClient, ApiError, DraftView, NodeSummary, TaskRecord } from '../../api';
import type { RelayConnection, RelayView, RelayMutation } from '../../api/types';
import { ErrorBlock, Spinner } from '../../components';
import { useTaskEvents } from '../../hooks/useTaskEvents';

const emptyConnection = (): RelayConnection => ({ landing_address: '', landing_listen: '', landing_port: 0, reality_target: '', server_name: '', fingerprint: '', flow: '' });
const object = (v: unknown): v is Record<string, unknown> => !!v && typeof v === 'object' && !Array.isArray(v);
function relation(task: TaskRecord) {
  if ((task.kind !== 'relay.deploy' && task.kind !== 'node.push') || !object(task.payload) || !object(task.payload.relay)) return null;
  const r = task.payload.relay;
  return typeof r.link_id === 'string' && (r.role === 'source' || r.role === 'landing') ? r : null;
}
function RelayTask({ accepted }: { accepted: TaskRecord }) {
  const observed = useTaskEvents(accepted.id);
  const task = observed.task;
  const payload = task && object(task.payload) ? task.payload : null;
  return <div className="panel" aria-label={`Relay ${relation(accepted)?.role ?? ''} task`}>
    <p>{relation(accepted)?.role === 'landing' ? '落地' : '入口'} · {accepted.node_id}</p>
    {observed.loading ? <Spinner label="读取原 Task…" /> : null}
    {observed.error ? <ErrorBlock error={observed.error} title="Task 结果读取失败" /> : null}
    {task ? <p>Task：{task.status} · {task.phase} · {task.progress}<br />该次实际结果：{typeof payload?.outcome === 'string' ? payload.outcome : '未取得'}<br />配置标识：{typeof payload?.revision_id === 'string' ? payload.revision_id : '未取得'}</p> : null}
    <Link to={`/tasks?task_id=${encodeURIComponent(accepted.id)}`}>查看原任务 {accepted.id} 的完整结果与日志</Link>
    <button type="button" onClick={observed.reconnect}>重读此 Task</button>
  </div>;
}

export function RelayPanel({ client, view, disabled, onBusy, onSaved }: {
  client: ApiClient; view: DraftView; disabled: boolean;
  onBusy: (busy: boolean) => void; onSaved: (view: DraftView) => void;
}) {
  const nodeId = view.draft.node_id;
  const [nodes, setNodes] = useState<NodeSummary[]>([]);
  const [links, setLinks] = useState<RelayView[]>([]);
  const [tasks, setTasks] = useState<TaskRecord[]>([]);
  const [editing, setEditing] = useState<RelayView | null>(null);
  const [landing, setLanding] = useState('');
  const [inbounds, setInbounds] = useState<string[]>([]);
  const [connection, setConnection] = useState<RelayConnection>(emptyConnection);
  const [pending, setPending] = useState(true);
  const [error, setError] = useState<ApiError | null>(null);
  const [saved, setSaved] = useState<RelayMutation | null>(null);
  const [deleting, setDeleting] = useState<string | null>(null);
  const live = useRef(false);
  const generation = useRef(0);
  const inFlight = useRef(false);
  const busyCallback = useRef(onBusy); busyCallback.current = onBusy;

  async function read(token: number) {
    const [directory, definitions, history] = await Promise.all([client.listNodes(), client.listRelays(), client.listTaskRecords()]);
    if (!live.current || generation.current !== token) return;
    if (directory.ok) setNodes(directory.value); else setError(directory.error);
    if (definitions.ok) setLinks(definitions.value); else { setLinks([]); setError(definitions.error); }
    if (history.ok) setTasks(history.value); else { setTasks([]); setError(history.error); }
  }
  useEffect(() => {
    live.current = true;
    const token = ++generation.current;
    setPending(true);
    void read(token).then(() => { if (live.current && generation.current === token) setPending(false); });
    return () => { live.current = false; generation.current++; busyCallback.current(false); };
  }, [client, nodeId]);

  function begin() {
    if (inFlight.current || pending || disabled) return null;
    inFlight.current = true;
    const token = ++generation.current;
    setPending(true); setError(null); setSaved(null); onBusy(true);
    return token;
  }
  function end(token: number) {
    if (!live.current || token !== generation.current) return;
    inFlight.current = false; setPending(false); onBusy(false);
  }
  async function refresh() {
    const token = begin(); if (token === null) return;
    await read(token); end(token);
  }
  async function mutate(kind: 'save' | 'delete', target?: RelayView) {
    const token = begin(); if (token === null) return;
    const result = kind === 'delete' && target ? await client.deleteRelay(target.id)
      : editing ? await client.updateRelay(editing.id, Object.fromEntries(Object.entries(connection).filter(([key, value]) => value !== editing.connection[key as keyof RelayConnection])))
      : await client.createRelay({ source_node_id: nodeId, landing_node_id: landing, source_inbound_ids: inbounds, mode: 'vless_raw_reality', ...connection });
    if (!live.current || generation.current !== token) return;
    if (result.ok) {
      setSaved(result.value); setEditing(null); setDeleting(null); setLanding(''); setInbounds([]); setConnection(emptyConnection());
      // Mutations use only saved inputs; local edits were required to settle
      // before entering. Read the changed selected Draft through its provider.
      const current = await client.getDraft(nodeId);
      if (!live.current || generation.current !== token) return;
      if (current.ok) onSaved(current.value); else setError(current.error);
      await read(token);
    } else setError(result.error);
    end(token);
  }
  async function deploy(link: RelayView) {
    const token = begin(); if (token === null) return;
    const result = await client.deployRelay(link.id);
    if (!live.current || generation.current !== token) return;
    if (result.ok) setTasks(previous => [...result.value, ...previous.filter(t => !result.value.some(v => v.id === t.id))]);
    else setError(result.error);
    end(token);
  }
  function edit(link: RelayView) { setEditing(link); setLanding(link.landing_node_id); setInbounds(link.source_inbound_ids); setConnection({ ...link.connection }); setDeleting(null); setSaved(null); setError(null); }
  const locked = pending || disabled;
  const valid = !!landing && inbounds.length > 0 && connection.landing_port > 0 && connection.landing_port <= 65535 && ['landing_address', 'landing_listen', 'reality_target', 'server_name', 'fingerprint'].every(key => !!connection[key as keyof RelayConnection]);
  const serviceInboundIds = links.filter(link => link.landing_node_id === nodeId).map(link => link.landing_inbound_id);
  const sources = (view.draft.document.inbounds ?? []).filter(inbound => !serviceInboundIds.includes(inbound.id));
  const own = links.filter(link => link.source_node_id === nodeId);
  const fields: [keyof Omit<RelayConnection, 'landing_port' | 'flow'>, string][] = [
    ['landing_address', '落地代理地址'], ['landing_listen', '落地监听地址'], ['reality_target', 'REALITY target（host:port）'], ['server_name', 'REALITY SNI'], ['fingerprint', '客户端 fingerprint'],
  ];
  return <section className="panel" aria-label="Encrypted Relay">
    <h3>加密中转 · VLESS / RAW / REALITY</h3>
    <p>从当前已保存入口选择落地节点。保存会同时保存关联与两端 Draft；显式部署先确认落地 applied，再执行入口。入口用户 B 只在入口计入，两端 A 各自执行。</p>
    {disabled ? <p>先保存或重读当前 Draft，并等待当前操作结束。中转不会使用未保存的 local 编辑。</p> : null}
    <button type="button" disabled={locked} onClick={refresh}>重读中转与最近 Task</button>
    {pending ? <Spinner label="正在处理中转…" /> : null}
    {error ? <ErrorBlock error={error} title="中转操作未完成" /> : null}
    {links.filter(link => link.landing_node_id === nodeId).map(link => <p key={link.id}>本节点作为落地：{link.id} · <Link to={`/nodes/${encodeURIComponent(link.source_node_id)}/xray`}>在源节点维护</Link></p>)}
    <fieldset disabled={locked}>
      <legend>{editing ? `修改中转 ${editing.id}` : '创建中转'}</legend>
      <p>源节点：{nodeId} · 已保存 Draft v{String(view.draft.draft_version)}</p>
      <label>落地节点<select aria-label="Relay landing node" value={landing} disabled={!!editing} onChange={e => { setLanding(e.target.value); setConnection(emptyConnection()); }}>
        <option value="">选择不同的已保存 Node</option>
        {nodes.filter(node => node.id !== nodeId).map(node => <option key={node.id} value={node.id}>{node.alias} · {node.id}</option>)}
      </select></label>
      <fieldset disabled={!!editing}><legend>已保存的普通源入口</legend>{sources.map(inbound => <label key={inbound.id}><input type="checkbox" aria-label={`Relay source inbound ${inbound.id}`} checked={inbounds.includes(inbound.id)} onChange={e => setInbounds(previous => e.target.checked ? [...previous, inbound.id] : previous.filter(id => id !== inbound.id))} />{inbound.tag} · {inbound.id}</label>)}</fieldset>
      {fields.map(([key, label]) => <label key={key}>{label}<input aria-label={label} value={connection[key]} onChange={e => setConnection(previous => ({ ...previous, [key]: e.target.value }))} /></label>)}
      <label>落地监听端口<input aria-label="落地监听端口" type="number" min="1" max="65535" value={connection.landing_port || ''} onChange={e => setConnection(previous => ({ ...previous, landing_port: Number(e.target.value) }))} /></label>
      <label>Flow<select aria-label="Relay flow" value={connection.flow} onChange={e => setConnection(previous => ({ ...previous, flow: e.target.value }))}><option value="">空 flow</option><option value="xtls-rprx-vision">xtls-rprx-vision</option></select></label>
      <p>代理地址与 SSH 管理地址分开。两端须先在原配置入口保存真实 Core/API；内部认证与 REALITY 配对由中心维护。</p>
      <button type="button" disabled={!valid || locked} onClick={() => mutate('save')}>{editing ? '保存中转修改' : '创建并保存两端'}</button>
      {editing ? <button type="button" onClick={() => { setEditing(null); setLanding(''); setInbounds([]); setConnection(emptyConnection()); }}>取消修改</button> : null}
    </fieldset>
    {saved ? <div role="status"><p>{saved.link.id}：中心保存已完成。</p>{saved.saved.map(node => <p key={node.node_id}>{node.node_id} · Draft v{node.draft_version} · {node.requires_push ? '待显式 Push' : '该端配置未改变'} · 最后确认 revision：{node.last_applied_revision || '无'}</p>)}</div> : null}
    {own.length === 0 && !pending ? <p>当前源节点没有中转关联。</p> : null}
    {own.map(link => <section key={link.id} aria-label={`Relay ${link.id}`}>
      <h4>{link.id} · v{link.version}</h4>
      <p>{link.source_node_id} → {link.landing_node_id}<br />入口：{link.source_inbound_ids.join(', ')} → 出站 {link.source_outbound_id}<br />落地入站：{link.landing_inbound_id} → 直出 {link.landing_outbound_id}<br />代理端点：{link.connection.landing_address}:{link.connection.landing_port} · SNI {link.connection.server_name}</p>
      <button type="button" disabled={locked} onClick={() => edit(link)}>修改连接</button>
      <button type="button" disabled={locked} onClick={() => deploy(link)}>显式部署：先落地后入口</button>
      <button type="button" disabled={locked} onClick={() => setDeleting(link.id)}>删除中转</button>
      {deleting === link.id ? <div role="dialog" aria-label="确认删除中转"><p>先在原入口明确改选出口并 Save，再删除此 link 的 owned 对象。存活引用会阻止删除；不会替你改成直连。两端删除配置仍需显式 Push，历史修订保留。</p><button type="button" disabled={locked} onClick={() => mutate('delete', link)}>确认删除此中转</button><button type="button" disabled={locked} onClick={() => setDeleting(null)}>取消删除</button></div> : null}
      <p>以下为已取得的该次 Task 记录。重读不会重新部署；记录不保证节点此刻仍运行该配置。</p>
      {tasks.filter(task => relation(task)?.link_id === link.id).slice(0, 4).map(task => <RelayTask key={task.id} accepted={task} />)}
    </section>)}
  </section>;
}
