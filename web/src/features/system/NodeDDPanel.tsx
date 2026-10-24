import type { ApiError, TaskRecord } from '../../api';
import type { NodeDDInput, NodeDDResumeInput, NodeSummary } from '../../api/types';
import { ErrorBlock } from '../../components';

type DDStep = { id: string; attempted: boolean; completed: boolean; outcome: string };
type DDResult = {
  node_id: string; root_task_id: string; previous_task_id?: string; installation_id: string;
  options: NodeDDInput; outcome: string; phase: string; missing_interval: string;
  continuation: string; error_code?: string; continue_without_backup: boolean;
  attempts: Record<'capture' | 'freeze' | 'prepare' | 'reboot' | 'bootstrap' | 'restore', DDStep>;
  final_package?: { sha256: string };
  final_system?: { installation_id: string; os_version: string; architecture: string; boot_id: string };
};
const object = (value: unknown): value is Record<string, unknown> => typeof value === 'object' && value !== null && !Array.isArray(value);

// This consumer reads DD's safety projection; ordinary Task payloads remain opaque.
export function readNodeDDResult(task: TaskRecord, nodeId: string): DDResult | null {
  const p = task.payload;
  if (task.kind !== 'node.dd' || task.node_id !== nodeId || !object(p) || p.node_id !== nodeId || typeof p.root_task_id !== 'string' || !p.root_task_id || typeof p.installation_id !== 'string' || !p.installation_id || typeof p.outcome !== 'string' || typeof p.phase !== 'string' || typeof p.missing_interval !== 'string' || typeof p.continuation !== 'string' || typeof p.continue_without_backup !== 'boolean' || !object(p.attempts)) return null;
  const o = p.options;
  if (!object(o) || o.confirm !== true || (o.os_version !== '12' && o.os_version !== '13') || typeof o.target_disk !== 'string' || !object(o.bootstrap) || typeof o.bootstrap.node_release !== 'string' || !object(o.bootstrap.core) || o.bootstrap.core.type !== 'xray' || (o.bootstrap.core.version !== '26.7.28' && o.bootstrap.core.version !== '26.9.9') || typeof o.bootstrap.core.api_address !== 'string') return null;
  for (const name of ['capture', 'freeze', 'prepare', 'reboot', 'bootstrap', 'restore']) {
    const step = p.attempts[name];
    if (!object(step) || typeof step.id !== 'string' || typeof step.attempted !== 'boolean' || typeof step.completed !== 'boolean' || typeof step.outcome !== 'string') return null;
  }
  if (p.previous_task_id !== undefined && typeof p.previous_task_id !== 'string') return null;
  if (p.error_code !== undefined && typeof p.error_code !== 'string') return null;
  if (p.final_package !== undefined && (!object(p.final_package) || typeof p.final_package.sha256 !== 'string')) return null;
  const final = p.final_system;
  if (final !== undefined && (!object(final) || !['installation_id', 'os_version', 'architecture', 'boot_id'].every(key => typeof final[key] === 'string'))) return null;
  return p as DDResult;
}

export function nodeDDNeedsLossConfirmation(task: TaskRecord, nodeId: string): boolean {
  const p = readNodeDDResult(task, nodeId);
  return !!p && task.status === 'failed' && p.attempts.capture.outcome === 'failed' && !p.final_package && ['freeze', 'prepare', 'reboot', 'bootstrap', 'restore'].every(name => !p.attempts[name as keyof DDResult['attempts']].attempted);
}

export type NodeDDReview = { input: NodeDDInput; taskId?: string; resume?: NodeDDResumeInput };
export interface NodeDDControl {
  osVersion: '12' | '13' | ''; disk: string; release: string; coreVersion: '26.7.28' | '26.9.9' | ''; apiAddress: string;
  taskId: string; withoutBackup: boolean; pending: boolean; reading: boolean;
  review: NodeDDReview | null; task: TaskRecord | null; error: ApiError | null;
  onOS: (value: '12' | '13' | '') => void; onDisk: (value: string) => void;
  onRelease: (value: string) => void; onCore: (value: '26.7.28' | '26.9.9' | '') => void;
  onAPI: (value: string) => void; onTaskID: (value: string) => void; onWithoutBackup: (value: boolean) => void;
  onRead: () => void; onReview: () => void; onReviewResume: () => void; onCancel: () => void; onConfirm: () => void;
}

export function NodeDDPanel({ node, control: c }: { node?: NodeSummary; control: NodeDDControl }) {
  const result = node && c.task ? readNodeDDResult(c.task, node.id) : null;
  const loss = node && c.task ? nodeDDNeedsLossConfirmation(c.task, node.id) : false;
  return <section className="panel">
    <h2>重装 Node 系统</h2>
    {!node ? <p>请选择一个已保存的 Node。</p> : <>
      <p>{node.alias} · {node.id} · {node.host}:{node.sshPort}</p>
      <p>这会清空所选整盘并安装 Debian，之后在同一 Node 恢复管理和自治状态。请先核对整盘、发行版本和安装后 SSH 访问。重装期间服务中断。</p>
      <label htmlFor="dd-os">目标 Debian</label><select id="dd-os" disabled={c.pending} value={c.osVersion} onChange={e => c.onOS(e.target.value as '12' | '13' | '')}><option value="">请选择</option><option value="12">Debian 12</option><option value="13">Debian 13</option></select>
      <label htmlFor="dd-disk">整目标盘</label><input id="dd-disk" disabled={c.pending} value={c.disk} placeholder="/dev/vda" onChange={e => c.onDisk(e.target.value)} />
      <label htmlFor="dd-release">精确 Node 发行 tag</label><input id="dd-release" disabled={c.pending} value={c.release} onChange={e => c.onRelease(e.target.value)} />
      <label htmlFor="dd-core">Xray 版本</label><select id="dd-core" disabled={c.pending} value={c.coreVersion} onChange={e => c.onCore(e.target.value as '26.7.28' | '26.9.9' | '')}><option value="">请选择</option><option value="26.7.28">26.7.28</option><option value="26.9.9">26.9.9</option></select>
      <label htmlFor="dd-api">本机 Core API 地址</label><input id="dd-api" disabled={c.pending} value={c.apiAddress} onChange={e => c.onAPI(e.target.value)} />
      <button type="button" disabled={c.pending || !c.osVersion || !c.disk || !c.release || !c.coreVersion || !c.apiAddress} onClick={c.onReview}>核对重装影响</button>
      <h3>回看原 DD Task</h3>
      <label htmlFor="dd-task-id">原 Task ID</label><input id="dd-task-id" disabled={c.pending} value={c.taskId} onChange={e => c.onTaskID(e.target.value)} />
      <button type="button" disabled={c.pending || c.reading || !c.taskId} onClick={c.onRead}>{c.reading ? '正在读取…' : '只读刷新原 DD Task'}</button>
      <p>读取或刷新不会继续执行。SSH key 变化时，先到 <a href="/nodes">Nodes</a> 核对四字段并确认，再完成 fresh SSH test，最后在这里显式继续原 DD。确认 key 本身不代表测试通过。</p>
      {result && c.task ? <>
        <p>原任务：<a href={`/tasks?task_id=${encodeURIComponent(c.task.id)}`}>{c.task.id}</a> · {c.task.status} · {result.phase} · {result.outcome} · {c.task.progress}%</p>
        <p>原根任务 {result.root_task_id} · 本次安装 {result.installation_id}</p>
        <p>目标 Debian {result.options.os_version} · {result.options.target_disk} · {result.options.bootstrap.node_release} · Xray {result.options.bootstrap.core.version}</p>
        {result.final_package ? <p>最终包 SHA256：{result.final_package.sha256}</p> : null}
        {result.final_system ? <p>最终系统：Debian {result.final_system.os_version} · {result.final_system.architecture} · boot {result.final_system.boot_id} · installation {result.final_system.installation_id}</p> : <p>尚未证明本次最终系统；准备成功、旧 OS 新 boot 或 installer SSH 都不是完成。</p>}
        <ul>{Object.entries(result.attempts).map(([name, step]) => <li key={name}>{name} · {step.id} · attempted {String(step.attempted)} · completed {String(step.completed)} · {step.outcome || '未执行'}</li>)}</ul>
        <p>继续条件：{result.continuation}{result.error_code ? ` · ${result.error_code}` : ''}</p>
        <p>缺失区间：{result.missing_interval}</p>
        {result.continue_without_backup ? <p>已确认无包继续；不会宣称自治恢复成功或完成 100%。</p> : null}
        {loss ? <label><input id="dd-without-backup" type="checkbox" disabled={c.pending} checked={c.withoutBackup} onChange={e => c.onWithoutBackup(e.target.checked)} />原 capture 已确认失败且尚无破坏步骤；我确认失去 Node 本地自治状态，允许无包继续。</label> : null}
        <button type="button" disabled={c.pending || c.task.status !== 'failed' || (loss && !c.withoutBackup)} onClick={c.onReviewResume}>核对继续原 DD</button>
      </> : null}
      {c.review ? <div role="dialog" aria-label="确认 DD 重装">
        <p>{node.id} · Debian {c.review.input.os_version} · 整盘 {c.review.input.target_disk} · {c.review.input.bootstrap.node_release} · Xray {c.review.input.bootstrap.core.version}</p>
        {c.review.taskId ? <p>只继续原 Task {c.review.taskId}；保留已发生步骤和 unknown 历史，不重放脚本、Bootstrap 或 import。</p> : <p>确认后 Controller 接受一个后台 DD Task；关闭页面不取消它。</p>}
        <p>所选整盘上的 OS、数据和旧 SSH key 将被替换。完整包与精确管理计划须先相配，最终冻结后记录实际 cut/stop。备份前后未记录的变化无法重建；中心身份、Binding、B 和账本保持，丢失的新本地 A、计数和周期进度只能按包恢复。</p>
        {c.review.resume?.continue_without_backup ? <p>本次额外确认无包继续：不恢复任何 Node 本地自治状态，不宣称完整 DD 成功。</p> : null}
        <button type="button" disabled={c.pending} onClick={c.onCancel}>取消 DD</button>
        <button type="button" disabled={c.pending} onClick={c.onConfirm}>{c.pending ? '正在提交 DD…' : '确认 DD'}</button>
      </div> : null}
    </>}
    {c.error ? <><ErrorBlock error={c.error} title="未确认 DD 结果" /><p>先只读原 Tasks；请求不会自动重发。</p></> : null}
  </section>;
}
