import { stateLabel } from '../../components/taskLabels';
import { useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import { stringify } from 'lossless-json';
import type { ApiClient } from '../../api/ApiClient';
import type { ApiError } from '../../api/errors';
import type { CoreVersions, OfficialCoreVersions, SavedNodeDetail, TaskRecord, VersionedCore } from '../../api/types';
import { ErrorBlock, Spinner } from '../../components';
import { OfficialCoreVersionList } from '../../components/OfficialCoreVersionList';
import { normalizeCoreVersion, submitCoreVersion } from './coreVersionFields';
import { hasSingBoxObservation, isHistoricalObservation, SingBoxInstanceTraffic, SingBoxRuntimeVersion } from '../nodes/SingBoxInstanceTraffic';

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
 const detailOwner = useRef({ client, nodeId, core });
 if (detailOwner.current.client !== client || detailOwner.current.nodeId !== nodeId || detailOwner.current.core !== core) detailOwner.current = { client, nodeId, core };
 const [savedDetail, setDetail] = useState<{ owner: typeof detailOwner.current; value: SavedNodeDetail } | null>(null);
 const detail = savedDetail?.owner === detailOwner.current ? savedDetail.value : null;
 const detailSerial = useRef(0);
 const [error, setError] = useState<ApiError | null>(null);
 const [fieldError, setFieldError] = useState('');
 const generation = useRef(0), active = useRef(false);
 const label = core === 'xray' ? 'Xray' : 'sing-box';
 useEffect(() => { active.current = true; ++generation.current; let current = true;
  setReview(null); setVersions(null); setOfficial(null); setTask(null); setDetail(null);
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
  if (!review || review.generation !== generation.current || pending || disabled) return;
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
 const releases = versions?.versions ?? [];
 const selected = normalizeCoreVersion(version, releases);
 const receipt = task?.payload && typeof task.payload === 'object' ? task.payload as Record<string, unknown> : null;
 const observed = detail?.observation;
 const xray = observed?.xray;
 const observedXray = xray?.error === null && xray.value.runtime && xray.value.runtime.pid > 0 && xray.value.version ? `Xray ${xray.value.version}` : null;
 const observedSingBox = hasSingBoxObservation(observed);
 function cancelReview() { ++generation.current; setReview(null); }
 return <section className="panel" aria-label={`${label} 版本`}>
  <h3>{label} 版本</h3>
  <p>{core === 'sing-box' ? '安装只准备所选二进制文件。保存草稿与应用分别独立；sing-box 业务应用暂不可用。' : '安装所选二进制文件，再将目标版本加入本地草稿。保存后需手动下发。'}</p>
  <p>已保存目标： <strong>{savedTarget ? [savedCore, savedTarget].filter(Boolean).join(' ') : '尚未配置'}</strong>。安装不会变更当前运行的进程和配置。</p>
  {versions ? <p>支持的目标版本： {releases.map(v => `${v.tag}${v.prerelease ? '（预发布版）' : ''}`).join('、')} · 读取时间 {versions.read_at}</p> : null}
  <label>目标版本 <input aria-label="目标版本" value={version} disabled={disabled} onChange={e => {
   ++generation.current; setReview(null); setVersion(e.target.value); setFieldError('');
  }} list="core-supported-versions" /></label>
  <datalist id="core-supported-versions">{versions?.versions.map(v => <option key={v.version} value={v.version} />)}</datalist>
  <button type="button" disabled={disabled || pending || !selected} onClick={() => {
   if (selected) setReview({ version: selected, generation: generation.current });
  }}>核对内核安装</button>
  <button type="button" disabled={disabled || pending || !selected} onClick={() => {
   try { onSubmit(submitCoreVersion(coreText, version, releases, core)); setFieldError(''); } catch (e) { setFieldError(e instanceof Error ? e.message : String(e)); }
  }}>将目标版本加入本地草稿</button>
  <button type="button" disabled={disabled || pending} onClick={refreshOfficial}>刷新官方版本</button>
  {review ? <div role="dialog" aria-label="确认安装内核">
   <p>安装 {label} {review.version} 目标 {nodeId}？保存和下发需另行操作。</p>
   <button type="button" disabled={pending || disabled} onClick={install}>确认安装</button>
   <button type="button" onClick={cancelReview}>取消安装</button>
  </div> : null}
  {pending ? <Spinner label="正在提交内核安装任务…" /> : null}
  {fieldError ? <p role="alert">{fieldError}</p> : null}
  {error ? <ErrorBlock error={error} title="内核版本操作失败" /> : null}
  {selected === '26.9.9' ? <p>26.9.9 使用官方 REALITY 默认设置，取消早期隐含的最低客户端版本 26.3.27。显式 minClientVer 仍然有效。</p> : null}
  {official ? <OfficialCoreVersionList observation={official} /> : null}
  {task ? <div><p>安装任务 {task.id}: {stateLabel(task.status)} · {stateLabel(task.phase)}</p>
   {task.status === 'succeeded' && receipt?.core_type === core && typeof receipt.actual_version === 'string' &&
    ((receipt.outcome === 'installed' && receipt.installed === true) || (receipt.outcome === 'reused' && receipt.installed === false)) ?
    <p>二进制：{receipt.installed ? '新安装' : '可信同版复用'} · {label} {receipt.actual_version}，不代表运行版本已变更。</p> : null}
   <Link to={`/tasks?task_id=${encodeURIComponent(task.id)}`}>打开原安装任务</Link>
   <button type="button" onClick={readTask}>读取安装任务</button>
   <pre>{stringify(task.payload, null, 2)}</pre>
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
