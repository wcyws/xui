import { useEffect, useRef, useState } from 'react';
import { useApiClient } from '../../api';
import type { ApiClient } from '../../api/ApiClient';
import type { ApiError, TaskRecord } from '../../api';
import type { NodeSummary, NodeRestorePreview, NodeRestoreReceipt } from '../../api/types';
import { ErrorBlock } from '../../components';

type State = {
  source: ApiClient; file: File | null; preview: NodeRestorePreview | null;
  confirming: boolean; stopped: boolean; operation: 'export' | 'preview' | 'restore' | 'task' | 'state' | null;
  task: TaskRecord | null; receipt: NodeRestoreReceipt | null; error: ApiError | null;
};
const empty = (source: ApiClient): State => ({ source, file: null, preview: null, confirming: false, stopped: false, operation: null, task: null, receipt: null, error: null });

/** Direct adaptation of ControllerRecoveryPanel's original File/Task flow. */
export function NodeRecoveryPanel({ node, pending = false, beginRequest }: { node: NodeSummary; pending?: boolean; beginRequest?: () => (() => void) | null }) {
  const client = useApiClient();
  const [stored, setState] = useState<State>(() => empty(client));
  const state = stored.source === client ? stored : empty(client);
  const scope = useRef({ source: client, token: 0, mounted: true, busy: false });
  const abort = useRef<AbortController | null>(null);
  const fileInput = useRef<HTMLInputElement>(null);
  if (scope.current.source !== client) {
    abort.current?.abort();
    scope.current = { source: client, token: scope.current.token + 1, mounted: true, busy: false };
  }
  useEffect(() => { if (fileInput.current) fileInput.current.value = ''; setState(empty(client)); }, [client]);
  useEffect(() => { scope.current.mounted = true; return () => { scope.current.mounted = false; scope.current.token += 1; abort.current?.abort(); }; }, []);
  const active = (token: number) => scope.current.mounted && scope.current.source === client && scope.current.token === token;
  const begin = (operation: State['operation']) => {
    if (scope.current.busy || pending) return null;
    const release = beginRequest?.();
    if (beginRequest && !release) return null;
    scope.current.busy = true;
    const token = ++scope.current.token;
    setState(s => ({ ...(s.source === client ? s : empty(client)), operation, error: null, confirming: false, stopped: false }));
    return { token, release };
  };
  const finish = (token: number, patch: Partial<State>) => {
    if (!active(token)) return;
    scope.current.busy = false;
    setState(s => ({ ...s, ...patch, operation: null }));
  };
  const cancel = () => {
    scope.current.token += 1; scope.current.busy = false;
    abort.current?.abort(); abort.current = null;
    setState(s => ({ ...s, source: client, preview: null, confirming: false, stopped: false, operation: null, error: null }));
  };
  const download = async () => {
    if (scope.current.busy) return;
    const request = begin('export');
    if (!request) return;
    const { token, release } = request;
    try {
      abort.current = new AbortController();
      const result = await client.backupNode(node.id, abort.current.signal);
      if (!active(token)) return;
      if (result.ok) {
        const url = URL.createObjectURL(result.value.blob), link = document.createElement('a');
        link.href = url; link.download = result.value.filename; document.body.appendChild(link); link.click(); link.remove(); URL.revokeObjectURL(url);
      }
      finish(token, { error: result.ok ? null : result.error });
    } finally {
      release?.();
    }
  };
  const preview = async () => {
    if (scope.current.busy || !state.file) return;
    const request = begin('preview');
    if (!request) return;
    const { token, release } = request;
    try {
      setState(s => ({ ...s, preview: null })); abort.current = new AbortController();
      const result = await client.previewNodeRestore(node.id, state.file, abort.current.signal);
      finish(token, result.ok ? { preview: result.value } : { error: result.error });
    } finally {
      release?.();
    }
  };
  const confirm = async () => {
    if (scope.current.busy || !state.file || !state.preview || !state.confirming || !state.stopped) return;
    const request = begin('restore');
    if (!request) return;
    const { token, release } = request;
    try {
      const result = await client.restoreNode(node.id, state.file);
      finish(token, result.ok ? { task: result.value, receipt: null, preview: null } : { error: result.error, preview: null });
    } finally {
      release?.();
    }
  };
  const read = async (actual: boolean) => {
    if (scope.current.busy || !state.task) return;
    const task = state.task;
    const request = begin(actual ? 'state' : 'task');
    if (!request) return;
    const { token, release } = request;
    try {
      if (actual) {
        const result = await client.readNodeRestoreState(node.id, task.id);
        finish(token, result.ok ? { receipt: result.value } : { error: result.error });
      } else {
        const result = await client.getTaskRecord(task.id);
        const matches = result.ok && result.value.id === task.id && result.value.node_id === node.id && result.value.kind === 'node.restore' && result.value.created_at === task.created_at;
        finish(token, matches ? { task: result.value } : { error: result.ok ? { phase: 'fetch', cause: 'invalid_response', message: 'Original Node restore Task association differs' } : result.error });
      }
    } finally {
      release?.();
    }
  };
  const busy = state.operation !== null;
  const requestBusy = busy || pending;
  return <section className="panel node-recovery" aria-labelledby="node-recovery-title">
    <h2 id="node-recovery-title">Node 备份与恢复</h2>
    <p>{node.alias} · {node.id} · {node.host}:{node.sshPort}</p>
    <p>下载此 Node 的完整自治状态，包括累计用量、周期、完整配置及证书私钥和自治资料。包包含敏感数据，请妥善保管。</p>
    <button type="button" disabled={requestBusy} onClick={download}>{state.operation === 'export' ? '正在下载…' : '下载 Node 备份包'}</button>
    <label htmlFor="node-recovery-file">选择原 Node 备份包</label>
    <input ref={fileInput} id="node-recovery-file" type="file" accept=".tar.gz,application/gzip" disabled={state.operation === 'restore' || state.operation === 'task' || state.operation === 'state'} onChange={event => {
      cancel(); const file = event.target.files?.[0] ?? null;
      setState(s => ({ ...s, source: client, file, task: null, receipt: null }));
    }} />
    {state.file ? <p>已选择：{state.file.name} · {state.file.size} bytes</p> : null}
    <button type="button" disabled={requestBusy || !state.file} onClick={preview}>{state.operation === 'preview' ? '正在预检…' : '预检 Node 备份包'}</button>
    {state.operation === 'preview' ? <button type="button" onClick={cancel}>取消 Node 预检</button> : null}
    {state.preview ? <div>
      <h3>Node 预检结果</h3>
      <p>同一逻辑 Node：{state.preview.target_node_id} · 包时间：{state.preview.manifest.created_at}</p>
      <p>Core {state.preview.manifest.core_version} · {state.preview.manifest.architecture} · revision {state.preview.manifest.revision_id}</p>
      <p>完整包 SHA256：<code>{state.preview.package_sha256}</code> · 已核对全部 {state.preview.members_verified} 个成员。</p>
      <details><summary>包成员、文件、来源和目标准备信息</summary><pre className="task-payload">{JSON.stringify(state.preview, null, 2)}</pre></details>
      <p>预检不创建恢复任务或替换运行状态。确认时会重新核对同一原文件与当前事实。</p>
      <button type="button" disabled={busy} onClick={() => setState(s => ({ ...s, confirming: true, stopped: false }))}>核对 Node 恢复影响</button>
      <button type="button" disabled={busy} onClick={cancel}>取消 Node 恢复</button>
    </div> : null}
    {state.confirming && state.preview ? <div role="dialog" aria-label="确认恢复 Node">
      <p>目标：{node.alias} · {node.id} · {node.host}:{node.sshPort}；恢复 {state.preview.manifest.created_at} 的完整 Node 状态。</p>
      <p>当前本机事实可读时，保全真实累计、A、周期及清零进度。灾损时从包的时间点继续；备份后的未记用量、A 编辑和清零无法还原，可能多允许用量或再次受限。</p>
      <p>当前中心身份、Binding、B 和账本保留。当前限制在首次业务启动前生效；不隐式 Push 旧配置为新成功。实际采集切点与停止之间的缺口会随结果披露。</p>
      <p>替代机须先完成可信管理准备并在此 Node 保存、核对其 SSH 地址。将被替代的旧实例须已停用；同机恢复会停止当前运行后重建。202 只表示接受，以原 Task 和此次实际状态为准；断连可能留下 partial/unknown。</p>
      <label><input type="checkbox" checked={state.stopped} disabled={busy} onChange={event => setState(s => ({ ...s, stopped: event.target.checked }))} />已核对目标准备，并停用将被替代的旧实例</label>
      <button type="button" disabled={busy} onClick={cancel}>取消</button>
      <button type="button" disabled={requestBusy || !state.stopped} onClick={confirm}>确认恢复 Node</button>
    </div> : null}
    {state.operation === 'restore' ? <p>正在提交恢复，请勿重复提交。关闭页面不会取消已接受的任务。</p> : null}
    {state.error ? <><ErrorBlock error={state.error} title="Node 备份恢复响应未确认" /><p>页面不会自动重发恢复。响应中断时，先在 Tasks 检查原任务及实际结果。</p></> : null}
    {state.task ? <div>
      <p>原 Node 恢复 Task：{state.task.id} · {state.task.status} · {state.task.phase}</p>
      <a href={`/tasks?task_id=${encodeURIComponent(state.task.id)}`}>查看原恢复任务 {state.task.id}</a>
      <button type="button" disabled={requestBusy} onClick={() => read(false)}>回读原 Node 恢复任务</button>
      <button type="button" disabled={requestBusy} onClick={() => read(true)}>只读核对此次 Node 恢复</button>
      <details><summary>原恢复任务记录</summary><pre className="task-payload">{JSON.stringify(state.task, null, 2)}</pre></details>
      {state.receipt ? <div><p>此次实际状态：{state.receipt.outcome} · {state.receipt.phase} · 缺口起点 {state.receipt.gap_after}</p><pre className="task-payload">{JSON.stringify(state.receipt, null, 2)}</pre></div> : null}
    </div> : null}
  </section>;
}
