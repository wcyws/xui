import { stateLabel } from '../../components/taskLabels';
import { useEffect, useRef, useState } from 'react';
import { useApiClient, nodeResetResult, type ApiError, type TaskRecord } from '../../api';
import { ErrorBlock, Spinner } from '../../components';

export function NodeResetPanel({ nodeId, blocked = false, onPendingChange }: { nodeId: string; blocked?: boolean; onPendingChange?: (id: string, pending: boolean) => void }) {
  const api = useApiClient();
  const [task, setTask] = useState<TaskRecord | null>(null);
  const [pending, setPending] = useState(false);
  const [reading, setReading] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const [unknown, setUnknown] = useState(false);
  const request = useRef(0);
  const taskRequest = useRef(0);
  const resetting = useRef(false);
  useEffect(() => {
    setPending(false); setError(null); setUnknown(false);
    return () => { request.current++; };
  }, [api, nodeId]);
  useEffect(() => { setReading(false); return () => { taskRequest.current++; }; }, [api]);
  useEffect(() => { if (blocked) { request.current++; setPending(false); } }, [blocked]);
  async function reset() {
    if (blocked || resetting.current || pending || reading) return;
    const token = ++request.current;
    setPending(true); setError(null); setUnknown(false);
    resetting.current = true; onPendingChange?.(nodeId, true);
    const response = await api.resetNodeTraffic(nodeId);
    resetting.current = false; onPendingChange?.(nodeId, false);
    if (token !== request.current) return;
    if (response.ok) { taskRequest.current++; setTask(response.value); }
    else { setError(response.error); setUnknown(response.error.cause === 'unreachable' || response.error.cause === 'invalid_response'); }
    setPending(false);
  }
  async function readTask() {
    if (!task || reading) return;
    const original = task;
    const token = ++taskRequest.current;
    setReading(true); setError(null);
    const response = await api.getTaskRecord(original.id);
    if (token !== taskRequest.current) return;
    if (response.ok && response.value.id === original.id && response.value.kind === original.kind && response.value.node_id === original.node_id) setTask(response.value);
    else setError(response.ok ? { phase: 'fetch', cause: 'invalid_response', message: '任务关联失配；保留原任务。' } : response.error);
    setReading(false);
  }
  const result = task && task.node_id ? nodeResetResult(task, task.node_id) : null;
  if (!nodeId && !task) return null;
  return <section className="panel" aria-label="节点额度 A 周期重置">
    <h2>{nodeId ? `节点额度 A 周期重置 · ${nodeId}` : '节点额度 A 重置任务'}</h2>
    <p>只清此节点额度 A 已持久的本周期；历史和用户 B 保留，其他限制仍有效。</p>
    <button type="button" disabled={!nodeId || blocked || pending || reading || resetting.current} onClick={reset}>重置此节点额度 A 本周期</button>
    {pending || reading ? <Spinner label="正在处理请求…" /> : null}
    {error ? <ErrorBlock error={error} title="重置请求或任务读取失败" /> : null}
    {unknown ? <p role="status">本次接受与提交结果未知；不会自动重发。刷新用量只能读取现值，不能证明本次提交。</p> : null}
    {task ? <>
      <p>任务 ID：<span className="mono">{task.id}</span> · 原目标：<span className="mono">{task.node_id}</span></p>
      <p>状态：{stateLabel(task.status)} · 阶段：{task.phase || '—'} · 进度：{task.progress}</p>
      <button type="button" disabled={pending || reading} onClick={readTask}>读取重置任务</button>
      <p>HTTP202 只表示已接受；请用“刷新用量”显式读取。本次 Complete 只证明本次限制执行，不表示全部用户放行或当前周期仍为 0。</p>
      {!result ? <p>无法确认本次完整结果；保留原任务关联。</p> : <>
        <p>本次结果：{stateLabel(result.outcome)}</p>
        <p>节点周期提交：{result.received?.reset_committed === true ? '已提交重置' : result.received?.reset_committed === false ? '未开始事务' : '提交未知'}</p>
        {result.transport_error ? <p>传输：{result.transport_error}</p> : null}
        {result.received ? <>
          <p>手动重置标记：<span className="mono">{result.received.reset_epoch ?? '未知'}</span> · 提交点周期：{result.received.node_cycle_usage === null ? '未知' : `${String(result.received.node_cycle_usage)} 字节`}</p>
          <p>执行：{stateLabel(result.received.execution)} · 失败阶段：{result.received.failure_phase || '—'}</p>
          <pre className="draft-json" aria-label="本次节点安全结果">{JSON.stringify(result.received, null, 2)}</pre>
        </> : null}
      </>}
    </> : null}
  </section>;
}
