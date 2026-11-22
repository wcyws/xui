import { useEffect, useRef, useState } from 'react';
import { useApiClient, type ApiError, type GlobalClient } from '../../api';
import type { ClientDeleteReport } from '../../api/types';
import { ErrorBlock, Spinner } from '../../components';

export function ClientDeletePanel({ client, onDeleted }: {
  client: GlobalClient;
  onDeleted: (report: ClientDeleteReport) => void;
}) {
  const api = useApiClient();
  const [confirmation, setConfirmation] = useState<Pick<GlobalClient, 'id' | 'name' | 'email'> | null>(null);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const request = useRef(0);
  const inFlight = useRef(false);
  useEffect(() => {
    setConfirmation(null);
    setPending(false);
    setError(null);
    inFlight.current = false;
    return () => { request.current++; };
  }, [api, client.id]);

  async function confirm() {
    if (!confirmation || inFlight.current) return;
    const target = confirmation.id;
    const token = ++request.current;
    inFlight.current = true;
    setPending(true);
    setError(null);
    const result = await api.deleteClient(target);
    if (token !== request.current) return;
    inFlight.current = false;
    setPending(false);
    if (result.ok) onDeleted(result.value);
    else setError(result.error);
  }
  const uncertain = error && (error.phase === 'network' || error.cause === 'invalid_response');
  return <section className="panel client-workspace" aria-label="删除客户端身份">
    <h2>删除所选客户端</h2>
    {confirmation ? <>
      <div role="group" aria-label="确认删除客户端">
        <p>删除此全局身份及其全部节点绑定？</p>
        <dl className="kv">
          <dt>客户端 ID</dt><dd className="mono">{confirmation.id}</dd>
          <dt>名称</dt><dd>{confirmation.name}</dd>
          <dt>邮箱</dt><dd>{confirmation.email}</dd>
        </dl>
        <p>保留流量历史、周期用量和策略。中心删除后，需手动下发才会影响运行中的节点。</p>
        <button type="button" disabled={pending} onClick={confirm}>确认删除</button>{' '}
        <button type="button" disabled={pending} onClick={() => { setConfirmation(null); setError(null); }}>取消删除</button>
      </div>
    </> : <button type="button" onClick={() => {
      setConfirmation({ id: client.id, name: client.name, email: client.email });
      setError(null);
    }}>删除客户端</button>}
    {pending ? <Spinner label="正在删除客户端…" /> : null}
    {error ? <>
      <ErrorBlock error={error} title="客户端删除请求失败" />
      <pre className="draft-json">{JSON.stringify({ code: error.code, request_id: error.requestId }, null, 2)}</pre>
      {uncertain ? <p role="status">删除结果待核实。请读取身份或刷新客户端列表，核对中心状态后再操作。</p> : null}
    </> : null}
  </section>;
}
