import { useEffect, useRef, useState, type FormEvent, type MutableRefObject } from 'react';
import { Link } from 'react-router-dom';
import { useApiClient, type ApiError, type GlobalClient, type ClientPatch, type ClientUpdate } from '../../api';
import { ErrorBlock, Spinner } from '../../components';

type IdentityInput = Required<ClientPatch>;
const fields: [keyof IdentityInput, string][] = [
  ['name', '编辑显示名称'], ['email', '编辑显示邮箱'], ['vless_uuid', '编辑 VLESS UUID'], ['hy2_auth', '编辑 HY2 认证信息'],
];

export function ClientIdentityEditor({ client, drafts, onSaved }: {
  client: GlobalClient;
  drafts: MutableRefObject<Map<string, IdentityInput>>;
  onSaved: (saved: ClientUpdate) => void;
}) {
  const api = useApiClient();
  const [input, setInput] = useState<IdentityInput>(() => drafts.current.get(client.id) ?? {
    name: client.name, email: client.email, vless_uuid: client.vless_uuid, hy2_auth: client.hy2_auth,
  });
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const [saved, setSaved] = useState<ClientUpdate | null>(null);
  const request = useRef(0);
  const [showAuth, setShowAuth] = useState(false);
  useEffect(() => {
    setPending(false);
    setError(null);
    setSaved(null);
    return () => { request.current++; };
  }, [api, client.id]);

  function edit(key: keyof IdentityInput, value: string) {
    const next = { ...input, [key]: value };
    drafts.current.set(client.id, next);
    setInput(next);
    setSaved(null);
    setError(null);
  }
  async function save(event: FormEvent) {
    event.preventDefault();
    if (pending) return;
    const token = ++request.current;
    setPending(true);
    setError(null);
    setSaved(null);
    const result = await api.updateClient(client.id, input);
    if (token !== request.current) return;
    if (result.ok) {
      const persisted = result.value.client;
      const next = { name: persisted.name, email: persisted.email, vless_uuid: persisted.vless_uuid, hy2_auth: persisted.hy2_auth };
      drafts.current.delete(client.id);
      setInput(next);
      setSaved(result.value);
      onSaved(result.value);
    } else setError(result.error);
    setPending(false);
  }
  function field([key, label]: [keyof IdentityInput, string]) {
    const secret = key === 'vless_uuid' || key === 'hy2_auth';
    return <label key={key}>{label}
      <input aria-label={label} type={secret && !showAuth ? 'password' : 'text'} value={input[key]} required
        autoComplete={secret ? 'new-password' : 'off'} onChange={event => edit(key, event.target.value)} />
    </label>;
  }
  const uncertain = error && (error.phase === 'network' || error.cause === 'invalid_response');
  return <section className="panel client-workspace" aria-label="编辑客户端身份">
    <h2>编辑所选客户端身份 · {client.name}</h2>
    <p className="muted">将四项身份信息保存到中心。客户端 ID、统计标识和创建时间沿用原记录。</p>
    <dl className="kv">
      <dt>客户端 ID</dt><dd className="mono">{client.id}</dd>
      <dt>Xray 统计标识</dt><dd className="mono">{client.xray_user_stat_identity}</dd>
      <dt>创建时间</dt><dd>{client.created_at}</dd>
    </dl>
    <form aria-label="保存客户端身份" onSubmit={save}>
      <fieldset disabled={pending} className="client-fields">
        {fields.slice(0, 2).map(field)}
      </fieldset>
      <details className="editor-group">
        <summary>协议认证</summary>
        <fieldset disabled={pending} className="client-fields">{fields.slice(2).map(field)}</fieldset>
        <button type="button" aria-pressed={showAuth} onClick={() => setShowAuth(!showAuth)}>{showAuth ? '隐藏认证' : '显示认证'}</button>
      </details>
      <button type="submit" className="button-primary" disabled={pending || fields.some(([key]) => input[key] === '')}>保存客户端身份</button>
    </form>
    {pending ? <Spinner label="正在保存客户端身份…" /> : null}
    {error ? <>
      <ErrorBlock error={error} title="客户端身份保存请求失败" />
      <pre className="draft-json">{JSON.stringify({ code: error.code, request_id: error.requestId }, null, 2)}</pre>
      {uncertain ? <p role="status">保存结果待核实。请重新读取身份，核对中心状态后再操作。</p> : null}
    </> : null}
    {saved ? <>
      <p role="status">身份已保存到中心。此次保存尚未下发，节点运行状态待核实。</p>
      <p>此次保存涉及以下所有已绑定节点，包括已停用的绑定：</p>
      {saved.affected_node_ids.length === 0 ? <p>保存时没有绑定节点。</p> : <ul>{saved.affected_node_ids.map((id) => <li key={id}>
        <span className="mono">{id}</span>{' '}
        <Link to={`/nodes/${encodeURIComponent(id)}/xray`}>编译已保存的配置</Link>{' '}
        <Link to="/deployments">前往部署应用</Link>
      </li>)}</ul>}
    </> : <p className="muted">已读取中心保存的身份，尚未核实节点状态。保存后需手动编译、下发。</p>}
  </section>;
}
