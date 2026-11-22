import { useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import { useApiClient, type ApiError, type GlobalClient, type NodeSummary } from '../../api';
import type { ClientDeleteReport } from '../../api/types';
import { ErrorBlock, Spinner } from '../../components';

export function ClientUnassignPanel({ client, node, disabled, onPending, onUnassigned }: {
  client: GlobalClient;
  node: NodeSummary;
  disabled: boolean;
  onPending: (pending: boolean) => void;
  onUnassigned: (report: ClientDeleteReport) => void;
}) {
  const api = useApiClient();
  const [confirmation, setConfirmation] = useState(false);
  const [pending, setPending] = useState(false);
  const [report, setReport] = useState<ClientDeleteReport | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const request = useRef(0);
  const inFlight = useRef(false);
  useEffect(() => {
    setConfirmation(false);
    setPending(false);
    setReport(null);
    setError(null);
    inFlight.current = false;
    return () => { request.current++; };
  }, [api, client.id, node.id]);
  useEffect(() => {
    if (!disabled) setReport(null);
  }, [disabled]);

  async function confirm() {
    if (!confirmation || disabled || inFlight.current) return;
    const token = ++request.current;
    inFlight.current = true;
    setPending(true);
    onPending(true);
    setError(null);
    const result = await api.unassignClient(client.id, node.id);
    if (token !== request.current) return;
    inFlight.current = false;
    setPending(false);
    onPending(false);
    if (result.ok) {
      setReport(result.value);
      setConfirmation(false);
      onUnassigned(result.value);
    } else setError(result.error);
  }
  const uncertain = error && (error.phase === 'network' || error.cause === 'invalid_response');
  return <section aria-label="解除客户端与节点的绑定">
    <h3>解除与此节点的绑定</h3>
    {confirmation ? <div role="group" aria-label="确认解除节点绑定">
      <p>仅移除此客户端与此节点的绑定？</p>
      <dl className="kv">
        <dt>客户端 ID</dt><dd className="mono">{client.id}</dd>
        <dt>名称</dt><dd>{client.name}</dd>
        <dt>邮箱</dt><dd>{client.email}</dd>
        <dt>节点 ID</dt><dd className="mono">{node.id}</dd>
        <dt>节点名称</dt><dd>{node.alias}</dd>
        <dt>节点主机地址</dt><dd>{node.host}</dd>
      </dl>
      <p>保留全局身份、其他绑定、草稿和流量历史。运行中的节点需手动下发后才会变更。</p>
      <button type="button" disabled={pending || disabled} onClick={confirm}>确认解除绑定</button>{' '}
      <button type="button" disabled={pending} onClick={() => { setConfirmation(false); setError(null); }}>取消解除绑定</button>
    </div> : <button type="button" disabled={disabled || pending} onClick={() => {
      setConfirmation(true);
      setReport(null);
      setError(null);
    }}>解除与此节点的绑定</button>}
    {pending ? <Spinner label="正在解除绑定…" /> : null}
    {error ? <>
      <ErrorBlock error={error} title="解除客户端绑定请求失败" />
      <pre className="draft-json">{JSON.stringify({ code: error.code, request_id: error.requestId }, null, 2)}</pre>
      {uncertain ? <p role="status">解除结果待核实。请重新读取已保存的绑定，核对中心状态后再操作。</p> : null}
    </> : null}
    {report ? <>
      <p role="status">中心已移除客户端 {report.client_id} 与节点 {report.affected_node_ids[0]}的绑定。尚未下发，节点应用情况待核实。</p>
      <Link className="link-button" to={`/nodes/${encodeURIComponent(node.id)}/xray`}>打开 Xray 工作区编译已保存的配置</Link>{' '}
      <Link className="link-button" to="/deployments">前往部署页手动下发</Link>
    </> : null}
  </section>;
}
