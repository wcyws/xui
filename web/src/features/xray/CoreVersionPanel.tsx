import { useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import { stringify } from 'lossless-json';
import type { ApiClient } from '../../api/ApiClient';
import type { ApiError } from '../../api/errors';
import type { CoreVersions, OfficialCoreVersions, SavedNodeDetail, TaskRecord } from '../../api/types';
import { ErrorBlock, Spinner } from '../../components';
import { normalizeCoreVersion, submitCoreVersion } from './coreVersionFields';

export function CoreVersionPanel({ client, nodeId, coreText, savedTarget, disabled, onSubmit, onPending }: {
 client: ApiClient; nodeId: string; coreText: string; savedTarget: string; disabled: boolean;
 onSubmit: (text: string) => void; onPending: (busy: boolean) => void;
}) {
 const [versions, setVersions] = useState<CoreVersions | null>(null);
 const [official, setOfficial] = useState<OfficialCoreVersions | null>(null);
 const [version, setVersion] = useState('');
 const [review, setReview] = useState<{ version: string; generation: number } | null>(null);
 const [pending, setPending] = useState(false);
 const [task, setTask] = useState<TaskRecord | null>(null);
 const [detail, setDetail] = useState<SavedNodeDetail | null>(null);
 const [error, setError] = useState<ApiError | null>(null);
 const [fieldError, setFieldError] = useState('');
 const generation = useRef(0), active = useRef(false);
 useEffect(() => { active.current = true; ++generation.current; let current = true;
  setReview(null); setVersions(null); setOfficial(null); setTask(null); setDetail(null);
  client.getCoreVersions().then(r => { if (!current) return; if (r.ok) setVersions(r.value); else setError(r.error); });
  return () => { current = false; active.current = false; ++generation.current; };
 }, [client, nodeId]);
 async function refreshOfficial() {
  const token = ++generation.current; setReview(null); setOfficial(null); setError(null);
  const r = await client.getOfficialCoreVersions();
  if (!active.current || token !== generation.current) return;
  if (r.ok) setOfficial(r.value); else setError(r.error);
 }
 async function install() {
  if (!review || review.generation !== generation.current || pending || disabled) return;
  const token = generation.current, selected = review.version;
  setReview(null); setPending(true); onPending(true); setError(null);
  const r = await client.installCore(nodeId, selected);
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
  const token = generation.current; const r = await client.getNodeDetail(nodeId);
  if (!active.current || token !== generation.current) return;
  if (r.ok) setDetail(r.value); else setError(r.error);
 }
 const selected = normalizeCoreVersion(version);
 const supported = selected && versions?.versions.some(v => v.version === selected);
 function cancelReview() { ++generation.current; setReview(null); }
 return <section className="panel" aria-label="Xray version">
  <h3>Xray version</h3>
  <p>Install the selected binary, submit the target to the local Draft, then use Save Draft and explicit Push.</p>
  <p>Saved target: <strong>{savedTarget || 'not configured'}</strong>. Installation leaves the running process and configuration unchanged.</p>
  {versions ? <p>Supported targets: {versions.versions.map(v => `${v.tag}${v.prerelease ? ' (prerelease)' : ''}`).join(', ')} · read {versions.read_at}</p> : null}
  <label>Target version <input aria-label="Target version" value={version} disabled={disabled} onChange={e => {
   ++generation.current; setReview(null); setVersion(e.target.value); setFieldError('');
  }} list="core-supported-versions" /></label>
  <datalist id="core-supported-versions">{versions?.versions.map(v => <option key={v.version} value={v.version} />)}</datalist>
  <button type="button" disabled={disabled || pending || !supported} onClick={() => setReview({ version: selected!, generation: generation.current })}>Review Core installation</button>
  <button type="button" disabled={disabled || pending || !supported} onClick={() => {
   try { onSubmit(submitCoreVersion(coreText, version)); setFieldError(''); } catch (e) { setFieldError(e instanceof Error ? e.message : String(e)); }
  }}>Submit target to local Draft</button>
  <button type="button" disabled={disabled || pending} onClick={refreshOfficial}>Refresh official releases</button>
  {review ? <div role="dialog" aria-label="Confirm Core installation">
   <p>Install Xray {review.version} on {nodeId}? Save and Push remain explicit.</p>
   <button type="button" disabled={pending || disabled} onClick={install}>Confirm installation</button>
   <button type="button" onClick={cancelReview}>Cancel installation</button>
  </div> : null}
  {pending ? <Spinner label="Submitting Core installation…" /> : null}
  {fieldError ? <p role="alert">{fieldError}</p> : null}
  {error ? <ErrorBlock error={error} title="Core version operation failed" /> : null}
  {selected === '26.9.9' ? <p>26.9.9 uses the official REALITY default without the earlier implicit 26.3.27 minimum client version. Explicit minClientVer remains unchanged.</p> : null}
  {official ? <div><p>Official observed page · {official.repository} · read {official.read_at}</p>
   <ul>{official.versions.map(v => <li key={v.tag}>{v.tag} · {v.prerelease ? 'prerelease' : 'release'} · {v.supported ? 'supported target' : 'unsupported target'} · {v.published_at}</li>)}</ul>
  </div> : null}
  {task ? <div><p>Installation Task {task.id}: {task.status} · {task.phase}</p>
   <Link to={`/tasks/${encodeURIComponent(task.id)}`}>Open original installation Task</Link>
   <button type="button" onClick={readTask}>Read installation Task</button>
   <pre>{stringify(task.payload, null, 2)}</pre>
  </div> : null}
  <button type="button" disabled={pending} onClick={readDetail}>Read saved Node observation</button>
  {detail ? <div><p>Latest saved observation · received {detail.observation?.received_at ?? 'unknown'} · read {detail.read_at}</p>
   <pre>{stringify({ actual_xray: detail.observation?.xray ?? null, running: detail.observation?.running_config ?? null,
    confirmation: detail.observation?.runtime_confirmation ?? null, traffic: detail.observation?.traffic ?? null }, null, 2)}</pre>
  </div> : null}
 </section>;
}
