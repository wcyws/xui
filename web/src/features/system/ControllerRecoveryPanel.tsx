import { useEffect, useRef, useState } from 'react';
import { useApiClient } from '../../api';
import type { ApiClient } from '../../api/ApiClient';
import type { ApiError, TaskRecord } from '../../api';
import type { ControllerRestorePreview } from '../../api/types';
import { ErrorBlock } from '../../components';
import { stateLabel } from '../../components/taskLabels';

type State = {
  source: ApiClient;
  file: File | null;
  preview: ControllerRestorePreview | null;
  confirming: boolean;
  operation: 'export' | 'preview' | 'restore' | 'read' | null;
  error: ApiError | null;
  task: TaskRecord | null;
};
const empty = (source: ApiClient): State => ({ source, file: null, preview: null, confirming: false, operation: null, error: null, task: null });

function RecoveryOutcome({ task }: { task: TaskRecord }) {
  // Read the original recovery payload. The generic Task view keeps it opaque.
  const result = task.payload as {
    outcome?: string;
    database_installed?: boolean | null;
    reconciliation?: { nodes: { node_id: string; outcome: string; error_code?: string }[] } | null;
  } | null;
  const installed = result?.database_installed;
  const nodes = result?.reconciliation?.nodes;
  return <>
    {result?.outcome ? <p>恢复结果：{stateLabel(result.outcome)}</p> : null}
    <p>备份数据库：{installed === true ? '已装入' : installed === false ? '未装入' : '尚无装入结果'}</p>
    {Array.isArray(nodes) && nodes.length > 0 ? <>
      <h3>各节点补账</h3>
      <ul>{nodes.map(node => <li key={node.node_id}>
        <code>{node.node_id}</code> · {stateLabel(node.outcome)}{node.error_code ? ` · ${node.error_code}` : ''}
      </li>)}</ul>
    </> : null}
  </>;
}

/** Controller scope deliberately has no Node selection or Node-list dependency. */
export function ControllerRecoveryPanel({ pending = false, beginRequest }: { pending?: boolean; beginRequest?: () => (() => void) | null } = {}) {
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
  const renderToken = scope.current.token;
  useEffect(() => {
    if (fileInput.current) fileInput.current.value = '';
    setState(empty(client));
  }, [client]);
  useEffect(() => { scope.current.mounted = true; return () => { scope.current.mounted = false; scope.current.token += 1; abort.current?.abort(); }; }, []);
  const active = (token: number) => scope.current.mounted && scope.current.source === client && scope.current.token === token;
  const cancel = () => {
    scope.current.token += 1;
    scope.current.busy = false;
    abort.current?.abort(); abort.current = null;
    setState(s => ({ ...s, source: client, preview: null, confirming: false, operation: null, error: null }));
  };
  const begin = (operation: State['operation']) => {
    if (scope.current.busy || pending) return null;
    const release = beginRequest?.();
    if (beginRequest && !release) return null;
    scope.current.busy = true;
    const token = ++scope.current.token;
    setState(s => ({ ...(s.source === client ? s : empty(client)), operation, error: null, confirming: false }));
    return { token, release };
  };
  const finish = (token: number, patch: Partial<State>) => {
    if (!active(token)) return;
    scope.current.busy = false;
    setState(s => ({ ...s, ...patch, operation: null }));
  };
  const download = async () => {
    if (scope.current.busy) return;
    const request = begin('export');
    if (!request) return;
    const { token, release } = request;
    try {
      abort.current = new AbortController();
      const result = await client.backupController(abort.current.signal);
      if (!active(token)) return;
      if (result.ok) {
        const url = URL.createObjectURL(result.value.blob);
        const link = document.createElement('a');
        link.href = url; link.download = result.value.filename;
        document.body.appendChild(link); link.click(); link.remove();
        URL.revokeObjectURL(url);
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
      setState(s => ({ ...s, preview: null }));
      abort.current = new AbortController();
      const result = await client.previewControllerRestore(state.file, abort.current.signal);
      finish(token, result.ok ? { preview: result.value } : { error: result.error });
    } finally {
      release?.();
    }
  };
  const confirm = async () => {
    if (!active(renderToken) || scope.current.busy || !state.file || !state.preview || !state.confirming) return;
    const request = begin('restore');
    if (!request) return;
    const { token, release } = request;
    try {
      // The exact selected File is uploaded again. Preview is not authorization
      // and no server-side preview cache participates in this operation.
      const result = await client.restoreController(state.file);
      finish(token, result.ok ? { task: result.value, preview: null } : { error: result.error, preview: null });
    } finally {
      release?.();
    }
  };
  const readTask = async () => {
    if (scope.current.busy || !state.task) return;
    const request = begin('read');
    if (!request) return;
    const { token, release } = request;
    try {
      const result = await client.getTaskRecord(state.task.id);
      const matches = result.ok && result.value.id === state.task.id && result.value.kind === 'controller.restore' &&
        result.value.node_id === null && result.value.created_at === state.task.created_at;
      finish(token, matches ? { task: result.value } : { error: result.ok ? {
        phase: 'fetch', cause: 'invalid_response', message: '原中心恢复任务的关联信息不一致',
      } : result.error });
    } finally {
      release?.();
    }
  };
  const busy = state.operation !== null;
  const requestBusy = busy || pending;
  return <section className="panel controller-recovery" aria-labelledby="controller-recovery-title">
    <h2 id="controller-recovery-title">中心备份与恢复</h2>
    <p>下载整个中心 SQLite 状态和安全配置说明。包包含敏感数据，请妥善保管。</p>
    <p>原加密 key 必须由目标部署单独提供；监听、数据库路径与 TLS PEM 使用目标实例配置。包不包含 key 或 PEM 内容。</p>
    <button type="button" disabled={requestBusy} onClick={download}>{state.operation === 'export' ? '正在下载…' : '下载中心备份包'}</button>
    <label htmlFor="controller-recovery-file">选择原中心备份包</label>
    <input ref={fileInput} id="controller-recovery-file" type="file" accept=".tar.gz,application/gzip" disabled={state.operation === 'restore' || state.operation === 'read'} onChange={event => {
      cancel();
      const file = event.target.files?.[0] ?? null;
      setState(s => ({ ...s, source: client, file, task: null }));
    }} />
    {state.file ? <p>已选择：{state.file.name} · {state.file.size} 字节</p> : null}
    <button type="button" disabled={requestBusy || !state.file} onClick={preview}>{state.operation === 'preview' ? '正在预检…' : '预检备份包'}</button>
    {state.operation === 'preview' ? <button type="button" onClick={cancel}>取消预检</button> : null}
    {state.preview ? <div className="controller-recovery-preview">
      <h3>预检结果</h3>
      <p>包时间：{state.preview.manifest.created_at} · 来源版本：{state.preview.manifest.source_version}</p>
      <p>数据库 SHA256：<code>{state.preview.manifest.database_sha256}</code></p>
      <p>支持的 schema 与完整性检查通过；密文检查：{state.preview.key_check} · 已验证 {state.preview.verified_encrypted_rows} 行。</p>
      <details><summary>来源与目标部署配置、外部依赖</summary>
        <pre>{JSON.stringify({ source: state.preview.source_config, target: state.preview.target_config, external_dependencies: state.preview.manifest.external_dependencies }, null, 2)}</pre>
      </details>
      <p>预检不会改库或创建任务。导入时会重新校验原文件。</p>
      <button type="button" disabled={busy} onClick={() => setState(s => ({ ...s, confirming: true }))}>核对恢复影响</button>
      <button type="button" disabled={busy} onClick={cancel}>取消恢复</button>
    </div> : null}
    {state.confirming && state.preview ? <div role="dialog" aria-label="确认恢复中心">
      <p>确认将当前中心恢复到 {state.preview.manifest.created_at} 的整个备份状态。</p>
      <p>备份中的客户端身份、绑定、enabled、额度和周期计划成为权威。备份后的中心编辑与手动 B 清零将丢失，先前的禁用或额度阻断可能重新允许新连接。</p>
      <p>节点当前配置、累计计数、counter-来源、本机 A/到期和 ACME 状态保留。恢复后先整轮补账，再检查周期并重新下发客户端策略；不会隐式下发或重置节点。</p>
      <p>服务会收完旧 HTTP/SSE、任务、轮询和 SSH 后换库。离线或同步失败可能产生 partial/unknown；202 只表示已接受，以同一原任务回读为准。关闭页面不会取消已接受的恢复。</p>
      <button type="button" disabled={busy} onClick={cancel}>取消</button>
      <button type="button" disabled={requestBusy} onClick={confirm}>确认恢复中心</button>
    </div> : null}
    {state.operation === 'restore' ? <p>正在提交恢复，请勿重复提交…</p> : null}
    {state.error ? <><ErrorBlock error={state.error} title="中心备份恢复响应未确认" /><p>页面不会自动重发导入。若响应中断，先在 Tasks 检查是否已接受及实际结果。</p></> : null}
    {state.task ? <div className="controller-recovery-task">
      <p>原恢复任务：{state.task.id} · {stateLabel(state.task.status)} · {stateLabel(state.task.phase)}</p>
      <a href={`/tasks?task_id=${encodeURIComponent(state.task.id)}`}>查看原恢复任务 {state.task.id}</a>
      <button type="button" disabled={requestBusy} onClick={readTask}>回读原恢复任务</button>
      <RecoveryOutcome task={state.task} />
      <details><summary>原任务数据</summary><pre>{JSON.stringify(state.task, null, 2)}</pre></details>
    </div> : null}
  </section>;
}
