import { stateLabel } from '../../components/taskLabels';
import { useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import { stringify } from 'lossless-json';
import type { ApiClient } from '../../api/ApiClient';
import type { ApiError, Result } from '../../api/errors';
import type { CoreVersions, InstalledCoreFiles, OfficialCoreVersions, SavedNodeDetail, TaskRecord, VersionedCore } from '../../api/types';
import { ErrorBlock, Spinner } from '../../components';
import { OfficialCoreVersionList } from '../../components/OfficialCoreVersionList';
import { normalizeCoreVersion, normalizeDraftCoreVersion, submitCoreVersion } from './coreVersionFields';
import { hasSingBoxObservation, isHistoricalObservation, SingBoxInstanceTraffic, SingBoxRuntimeVersion } from '../nodes/SingBoxInstanceTraffic';

type ManagementUpdateCandidate = NonNullable<CoreVersions['management_update']> & { core_version?: string };

export function CoreVersionPanel({ client, nodeId, core = 'xray', coreText, savedTarget, savedCore, disabled, onSubmit, onPending }: {
 client: ApiClient; nodeId: string; core?: VersionedCore; coreText: string; savedTarget: string; savedCore?: string; disabled: boolean;
 onSubmit: (text: string) => void; onPending: (busy: boolean) => void;
}) {
 const [versions, setVersions] = useState<CoreVersions | null>(null);
 const [official, setOfficial] = useState<OfficialCoreVersions | null>(null);
 const [version, setVersion] = useState('');
 const [review, setReview] = useState<{ version: string; generation: number } | null>(null);
 const [pending, setPending] = useState(false);
 const [task, setTask] = useState<TaskRecord | null>(null);
 const [managementPending, setManagementPending] = useState(false);
 const detailOwner = useRef({ client, nodeId, core });
 if (detailOwner.current.client !== client || detailOwner.current.nodeId !== nodeId || detailOwner.current.core !== core) detailOwner.current = { client, nodeId, core };
 const [savedDetail, setDetail] = useState<{ owner: typeof detailOwner.current; value: SavedNodeDetail } | null>(null);
 const detail = savedDetail?.owner === detailOwner.current ? savedDetail.value : null;
 const detailSerial = useRef(0);
 const [installedRead, setInstalledRead] = useState<{ owner: typeof detailOwner.current; result: Result<InstalledCoreFiles> | null } | null>(null);
 const installed = installedRead?.owner === detailOwner.current ? installedRead.result : undefined;
 const installedSerial = useRef(0);
 const [error, setError] = useState<ApiError | null>(null);
 const [fieldError, setFieldError] = useState('');
 const generation = useRef(0), active = useRef(false);
 const label = core === 'xray' ? 'Xray' : 'sing-box';
 useEffect(() => { active.current = true; ++generation.current; let current = true;
  setReview(null); setVersions(null); setOfficial(null); setTask(null); setDetail(null); setInstalledRead(null);
  client.getCoreVersions(core).then(r => { if (!current) return; if (r.ok) setVersions(r.value); else setError(r.error); });
  return () => { current = false; active.current = false; ++generation.current; };
 }, [client, nodeId, core]);
 async function refreshOfficial() {
  const token = ++generation.current; setReview(null); setOfficial(null); setError(null);
  const r = await client.getOfficialCoreVersions(core);
  if (!active.current || token !== generation.current) return;
  if (r.ok) setOfficial(r.value); else setError(r.error);
 }
 async function install() {
  if (!review || review.generation !== generation.current || pending || managementPending || disabled) return;
  const token = generation.current, selected = review.version;
  setReview(null); setPending(true); onPending(true); setError(null);
  const r = await client.installCore(nodeId, selected, core);
  // Closing a page does not cancel backend acceptance. Busy ends only when
  // this original POST settles; stale acceptance never updates a new selection.
  setPending(false); onPending(false);
  if (!active.current || token !== generation.current) return;
  if (r.ok) setTask(r.value); else setError(r.error);
 }
 async function readTask() {
  if (!task) return; const id = task.id, token = generation.current;
  const r = await client.getTaskRecord(id);
  if (!active.current || token !== generation.current) return;
  if (r.ok) setTask(r.value); else setError(r.error);
 }
 async function readDetail() {
  const token = generation.current, serial = ++detailSerial.current, owner = detailOwner.current;
  setDetail(null); setError(null);
  const r = await client.getNodeDetail(nodeId);
  if (!active.current || token !== generation.current || serial !== detailSerial.current || owner !== detailOwner.current) return;
  if (r.ok) setDetail({ owner, value: r.value }); else setError(r.error);
 }
 async function readInstalled() {
  const serial = ++installedSerial.current, owner = detailOwner.current;
  setInstalledRead({ owner, result: null });
  const r = await client.getInstalledCoreFiles(nodeId, core);
  if (!active.current || owner !== detailOwner.current || serial !== installedSerial.current) return;
  setInstalledRead({ owner, result: r });
 }
 const releases = versions?.versions ?? [];
 const managementCandidates = versions?.management_updates ?? (versions?.management_update ? [versions.management_update] : []);
 const selected = normalizeCoreVersion(version, releases);
 const draftTarget = normalizeDraftCoreVersion(version, releases, core);
 const receipt = task?.payload && typeof task.payload === 'object' ? task.payload as Record<string, unknown> : null;
 const observed = detail?.observation;
 const xray = observed?.xray;
 const observedXray = xray?.error === null && xray.value.runtime && xray.value.runtime.pid > 0 && xray.value.version ? `Xray ${xray.value.version}` : null;
 const observedSingBox = hasSingBoxObservation(observed);
 function cancelReview() { ++generation.current; setReview(null); }
 return <section className="panel" aria-label={`${label} 版本`}>
  <h3>{label} 版本</h3>
  <p>{core === 'sing-box' ? '安装只准备所选二进制文件。将目标版本加入本地草稿后，请点击「保存草稿」。' : '安装所选二进制文件，再将目标版本加入本地草稿。保存后需手动下发。'}</p>
  <p>已保存目标： <strong>{savedTarget ? [savedCore, savedTarget].filter(Boolean).join(' ') : '尚未配置'}</strong>。安装不会变更当前运行的进程和配置。</p>
  {versions ? <p>{core === 'sing-box' ? '支持的安装版本' : '支持的目标版本'}： {releases.map(v => `${v.tag}${v.prerelease ? '（预发布版）' : ''}`).join('、')} · 读取时间 {versions.read_at}</p> : null}
  <label>目标版本 <input aria-label="目标版本" value={version} disabled={disabled} onChange={e => {
   ++generation.current; setReview(null); setVersion(e.target.value); setFieldError('');
  }} list="core-supported-versions" /></label>
  <datalist id="core-supported-versions">{versions?.versions.map(v => <option key={v.version} value={v.version} />)}</datalist>
  <button type="button" disabled={disabled || pending || managementPending || !selected} onClick={() => {
   if (selected) setReview({ version: selected, generation: generation.current });
  }}>核对内核安装</button>
  <button type="button" disabled={disabled || pending || !draftTarget} onClick={() => {
   try { onSubmit(submitCoreVersion(coreText, version, releases, core)); setFieldError(''); } catch (e) { setFieldError(e instanceof Error ? e.message : String(e)); }
  }}>将目标版本加入本地草稿</button>
  {selected && !draftTarget ? <p>此版本仅可安装及核验文件，不能作为草稿目标或运行版本。</p> : null}
  <button type="button" disabled={disabled || pending} onClick={refreshOfficial}>刷新官方版本</button>
  {review ? <div role="dialog" aria-label="确认安装内核">
   <p>安装 {label} {review.version} 目标 {nodeId}？保存和下发需另行操作。</p>
   <button type="button" disabled={pending || managementPending || disabled} onClick={install}>确认安装</button>
   <button type="button" onClick={cancelReview}>取消安装</button>
  </div> : null}
  {pending ? <Spinner label="正在提交内核安装任务…" /> : null}
  {fieldError ? <p role="alert">{fieldError}</p> : null}
  {error ? <ErrorBlock error={error} title="内核版本操作失败" /> : null}
  {selected === '26.9.9' ? <p>26.9.9 使用官方 REALITY 默认设置，取消早期隐含的最低客户端版本 26.3.27。显式 minClientVer 仍然有效。</p> : null}
  {official ? <OfficialCoreVersionList observation={official} /> : null}
  {task ? <div><p>历史安装任务 {task.id}: {stateLabel(task.status)} · {stateLabel(task.phase)}（任务记录，不代表现存文件）</p>
   {task.status === 'succeeded' && receipt?.core_type === core && typeof receipt.actual_version === 'string' &&
    ((receipt.outcome === 'installed' && receipt.installed === true) || (receipt.outcome === 'reused' && receipt.installed === false)) ?
    <p>二进制：{receipt.installed ? '新安装' : '可信同版复用'} · {label} {receipt.actual_version}，不代表运行版本已变更。</p> : null}
   <Link to={`/tasks?task_id=${encodeURIComponent(task.id)}`}>打开原安装任务</Link>
   <button type="button" onClick={readTask}>读取安装任务</button>
   <pre>{stringify(task.payload, null, 2)}</pre>
  </div> : null}
  {core === 'sing-box' && managementCandidates.length > 0 ? <ManagementUpdatePanel
   client={client} nodeId={nodeId} candidates={managementCandidates} owner={detailOwner.current}
   disabled={disabled || pending} onPending={busy => { setManagementPending(busy); onPending(busy); }} /> : null}
  <button type="button" disabled={pending} onClick={readInstalled}>读取所选节点已安装文件</button>
  {installed === null ? <Spinner label="正在核验所选节点已安装文件…" /> : null}
  {installed && !installed.ok ? <ErrorBlock error={installed.error} title="所选节点已安装文件不可用" /> : null}
  {installed?.ok ? <div aria-label="所选节点已安装文件">
   <p>节点 {installed.value.node_id} · {label} · 节点架构 {installed.value.architecture} · 中心读取完成（UTC）：<time>{installed.value.read_at}</time></p>
   <p>核对范围：固定受管版本文件{core === 'xray' ? '及 xray.service 中明确加载绑定的文件' : ''}。不是整机所有文件，也不是当前运行、应用或就绪的证明。</p>
   {installed.value.legacy_xray_path?.state === 'resolved' ? <p>旧加载路径：<code style={{ overflowWrap: 'anywhere' }}>{installed.value.legacy_xray_path.path}</code>（仅文件候选来源）</p> : null}
   {installed.value.legacy_xray_path?.state === 'unconfirmed' ? <p>旧加载路径未确认；不能据此判断没有旧文件。</p> : null}
   <ul>{installed.value.files.map(file => <li key={file.path}>
    <p>{file.source === 'versioned' ? '版本目录文件' : '加载绑定文件'} · <code style={{ overflowWrap: 'anywhere' }}>{file.path}</code></p>
    {file.expected_version !== null ? <p>目录预期版本：{file.expected_version}</p> : null}
    {file.state === 'verified' ? <p>已核验官方文件：{label} {file.actual_version} · SHA-256 <code style={{ overflowWrap: 'anywhere' }}>{file.sha256}</code></p> :
     <p>{file.state === 'missing' ? '缺失（文件或目标不存在）' : '未确认（未能核验此文件）'}</p>}
   </li>)}</ul>
  </div> : null}
  <button type="button" disabled={pending} onClick={readDetail}>读取节点已保存的观测</button>
  {detail ? <div><p>最近已保存观测 · 中心接收（UTC）：{observed?.received_at ?? '未知'} · 本次读取（UTC）：{detail.read_at}</p>
   {observed && isHistoricalObservation(observed.received_at, detail.read_at) ? <p>历史观察（超过 90 秒）</p> : null}
   {observedXray || !observedSingBox ? <p>采样时运行版本：{observedXray ?? '未取得'}</p> : null}
   {observedSingBox ? <>
    <p>已保存观察仅表示采集时事实，不保证当前在线、就绪、已应用或限制已执行。</p>
    <SingBoxRuntimeVersion observation={observed} />
    <SingBoxInstanceTraffic section={observed.sing_box_instance_traffic} />
   </> : null}
   <pre>{stringify({ actual_xray: observed?.xray ?? null, sing_box_instance_traffic: observed?.sing_box_instance_traffic ?? null, running: observed?.running_config ?? null,
    confirmation: observed?.runtime_confirmation ?? null, traffic: observed?.traffic ?? null }, null, 2)}</pre>
  </div> : null}
 </section>;
}

function ManagementUpdatePanel({ client, nodeId, candidates, owner, disabled, onPending }: {
 client: ApiClient; nodeId: string; candidates: ManagementUpdateCandidate[];
 owner: object; disabled: boolean; onPending: (busy: boolean) => void;
}) {
 const [choice, setChoice] = useState<{ owner: object; tag: string } | null>(null);
 const candidate = candidates.length === 1 ? candidates[0] : candidates.find(option => choice?.owner === owner && option.node_release === choice.tag);
 const context = useRef({ owner, candidate });
 if (context.current.owner !== owner || context.current.candidate !== candidate) context.current = { owner, candidate };
 const [review, setReview] = useState<typeof context.current | null>(null);
 const [result, setResult] = useState<{ owner: object; value: Result<TaskRecord> } | null>(null);
 const [readError, setReadError] = useState<{ owner: object; id: string; value: ApiError } | null>(null);
 const [pending, setPending] = useState(false);
 const submitting = useRef(false), active = useRef(false);
 useEffect(() => {
  active.current = true;
  return () => { active.current = false; };
 }, []);
 const current = result?.owner === owner ? result.value : null;
 const task = current?.ok ? current.value : null;
 const receipt = task?.payload && typeof task.payload === 'object' ? task.payload as Record<string, unknown> : null;

 function closeReview() {
  context.current = { owner, candidate };
  setReview(null);
 }

 async function confirm() {
  if (!active.current || !review?.candidate || review !== context.current || disabled || submitting.current) return;
  const { owner: submittedOwner, candidate: submittedCandidate } = review;
  submitting.current = true;
  closeReview(); setPending(true); setResult(null); setReadError(null); onPending(true);
  try {
   const value = await client.updateNodeManagement(nodeId, submittedCandidate.node_release);
   if (active.current && submittedOwner === context.current.owner) setResult({ owner: submittedOwner, value });
  } finally {
   submitting.current = false;
   if (active.current) setPending(false);
   onPending(false);
  }
 }

 async function readTask() {
  if (!task) return;
  const id = task.id;
  setReadError(null);
  const value = await client.getTaskRecord(id);
  if (!active.current || owner !== context.current.owner) return;
  if (!value.ok) {
   setReadError({ owner, id, value: value.error });
   return;
  }
  if (value.value.id !== id || value.value.node_id !== nodeId || value.value.kind !== 'node.management.update') return;
  setResult(previous => previous?.owner === owner && previous.value.ok && previous.value.value.id === id ? { owner, value } : previous);
 }

 return <section aria-label="节点管理组件更新">
  {candidates.length > 1 ? <label>管理组件配对 <select value={candidate?.node_release ?? ''} disabled={disabled || pending} onChange={e => {
   closeReview(); setChoice({ owner, tag: e.target.value });
  }}>
   <option value="">请选择</option>
   {candidates.map(option => <option key={option.node_release} value={option.node_release}>
    {`sing-box ${option.core_version} · ${option.source_node_release} → ${option.node_release}`}
   </option>)}
  </select></label> : null}
  <button type="button" disabled={disabled || pending || !candidate} onClick={() => setReview(context.current)}>核对节点管理更新</button>
  {candidate && review === context.current ? <div role="dialog" aria-label="确认节点管理组件更新">
   <p>节点 {nodeId}：CLI 与 Agent 从 {candidate.source_node_release} 更新到 {candidate.node_release}。更新会重启 Agent，保留正在运行的 sing-box。</p>
   {candidate.core_version ? <p>所需运行版本：sing-box {candidate.core_version}。执行前会核验实际运行版本和管理组件。</p> : null}
   <button type="button" disabled={disabled || pending} onClick={confirm}>确认更新管理组件</button>
   <button type="button" onClick={closeReview}>取消管理更新</button>
  </div> : null}
  {pending ? <Spinner label="正在提交节点管理更新任务…" /> : null}
  {current && !current.ok ? <ErrorBlock error={current.error} title="节点管理更新请求失败" /> : null}
  {task ? <div>
   <p>管理更新任务 {task.id} · {stateLabel(task.status)} · {task.phase === 'unknown' ? '结果未知' : stateLabel(task.phase)}
    {receipt?.outcome === 'partial' ? ' · 部分执行' : null}</p>
   <Link to={`/tasks?task_id=${encodeURIComponent(task.id)}`}>打开原管理更新任务</Link>
   <button type="button" onClick={readTask}>读取管理更新任务</button>
   {readError?.owner === owner && readError.id === task.id ? <ErrorBlock error={readError.value} title="管理更新任务读取失败" /> : null}
   <pre>{stringify(task.payload, null, 2)}</pre>
  </div> : null}
 </section>;
}
