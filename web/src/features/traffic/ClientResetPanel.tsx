import { stateLabel } from '../../components/taskLabels';
import { useEffect, useRef, useState } from 'react';
import { useApiClient, clientResetResult, type ApiError, type TaskRecord } from '../../api';
import { ErrorBlock, Spinner } from '../../components';

export function ClientResetPanel({ clientId }: { clientId: string }) {
  const api = useApiClient();
  const [task, setTask] = useState<TaskRecord | null>(null);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const [acceptanceUnknown, setAcceptanceUnknown] = useState(false);
  const request = useRef(0);
  useEffect(() => {
    setTask(null); setPending(false); setError(null); setAcceptanceUnknown(false);
    return () => { request.current++; };
  }, [api, clientId]);

  async function reset() {
    const token = ++request.current;
    setPending(true); setError(null); setTask(null); setAcceptanceUnknown(false);
    const response = await api.resetClientTraffic(clientId);
    if (token !== request.current) return;
    if (response.ok) setTask(response.value);
    else { setError(response.error); setAcceptanceUnknown(response.error.cause === 'unreachable' || response.error.cause === 'invalid_response'); }
    setPending(false);
  }
  async function readTask() {
    if (!task) return;
    const token = ++request.current;
    setPending(true); setError(null);
    const response = await api.getTaskRecord(task.id);
    if (token !== request.current) return;
    if (response.ok) setTask(response.value);
    else setError(response.error);
    setPending(false);
  }
  const result = task ? clientResetResult(task, clientId) : null;
  return <section className="panel" aria-label="客户端额度 B 周期重置">
    <h2>客户端额度 B 周期重置 · {clientId}</h2>
    <p>只重置此客户端额度 B 本周期，历史和节点 A 不变，其他限制仍有效</p>
    <button type="button" disabled={pending} onClick={reset}>重置 B 本周期</button>
    {pending ? <Spinner label="正在处理请求…" /> : null}
    {error ? <ErrorBlock error={error} title="重置请求或任务读取失败" /> : null}
    {acceptanceUnknown ? <p role="status">接受与提交结果未知；请显式刷新账本核对，不要自动再次重置。</p> : null}
    {task ? <>
      <p>任务 ID：<span className="mono">{task.id}</span></p>
      <p>状态：{stateLabel(task.status)} · 阶段：{task.phase || '—'} · 进度：{task.progress}</p>
      <button type="button" disabled={pending} onClick={readTask}>读取重置任务</button>
      <p>HTTP202 只表示已接受。本次结果不是节点当前状态；请用“刷新账本”显式核对中心周期与历史。</p>
      {!result || error ? <p>无法确认本次完整结果；保留原任务记录。</p> : <>
        <p>本次结果：{result.outcome}</p>
        <p>中心周期：{result.reset_committed === true ? '已提交重置' : result.reset_committed === false ? '未开始重置' : '提交未知'}</p>
        <p>用量行：{result.usage_present === true ? '存在（包括真实零周期）' : result.usage_present === false ? '无用量行；保持空周期' : '未知'}</p>
        {result.error_code ? <p>错误：{result.error_code}</p> : null}
        {result.sync?.failure_phase === 'eligibility' ? <p>资格读取失败；请检查下方 B 策略编辑中的已有策略。</p> : null}
        {result.sync ? <>
          <p>本次资格标识：<span className="mono">{result.sync.policy_id || '—'}</span> · 失败阶段：{result.sync.failure_phase || '—'}</p>
          {result.sync.nodes.length === 0 ? <p>本次没有节点执行结果；空目标不表示全部节点已放行。</p> :
            result.sync.nodes.map((node) => <div key={node.node_id}>
              <h3>节点 · {node.node_id}</h3>
              <p>本次保存：{node.received ? String(node.received.saved) : '未知'} · 适用：{node.received?.applicability ?? '未知'} · 执行：{node.received?.execution ?? '未知'}</p>
              {node.transport_error ? <p>传输：{node.transport_error}</p> : null}
              {node.received ? <pre className="draft-json" aria-label={`本次节点安全结果 ${node.node_id}`}>{JSON.stringify(node.received, null, 2)}</pre> : null}
            </div>)}
        </> : null}
      </>}
      <details><summary>原始任务九字段</summary><pre className="draft-json">{JSON.stringify(task, null, 2)}</pre></details>
    </> : null}
  </section>;
}
