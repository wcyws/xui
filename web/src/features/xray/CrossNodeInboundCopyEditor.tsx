import { Fragment, useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import type { ApiClient, ApiError, CopyInboundResult, DraftView, NodeSummary } from '../../api';
import { ErrorBlock, Spinner } from '../../components';

function CopyForm({ client, view, onCancel }: { client: ApiClient; view: DraftView; onCancel: () => void }) {
  const [nodes, setNodes] = useState<NodeSummary[]>([]);
  const [sourceId, setSourceId] = useState('');
  const [targetId, setTargetId] = useState('');
  const [targetView, setTargetView] = useState<DraftView | null>(null);
  const [tag, setTag] = useState('');
  const [port, setPort] = useState('');
  // null is unselected; the empty string is an explicit no-mapping choice.
  const [outbound, setOutbound] = useState<string | null>(null);
  const [choices, setChoices] = useState<Record<string, string>>({});
  const [loading, setLoading] = useState(false);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const [saved, setSaved] = useState<CopyInboundResult | null>(null);
  const active = useRef(false);
  const generation = useRef(0);
  useEffect(() => {
    active.current = true;
    client.listNodes().then((result) => {
      if (!active.current) return;
      if (result.ok) setNodes(result.value.filter((node) => node.id !== view.draft.node_id));
      else setError(result.error);
    });
    return () => { active.current = false; generation.current++; };
  }, [client, view]);

  const members = view.node_clients.filter((member) => member.Binding.InboundIDs?.includes(sourceId));
  const existing = new Map(targetView?.node_clients.map((member) => [member.ClientID, member.Binding]));
  const newMembers = members.filter((member) => !existing.has(member.ClientID));
  const source = (view.draft.document.inbounds ?? []).find((inbound) => inbound.id === sourceId);
  // These are saved wire fields, not an object/configuration dump.
  const masquerade = (source?.transport?.Hysteria as {
    Masquerade?: { Type?: string; Dir?: string; URL?: string; Content?: string; Headers?: Record<string, string> };
  } | null | undefined)?.Masquerade;
  const realityTarget = source?.security?.Reality?.Target;
  const targetHasURL = realityTarget && /:\/\/|[@?#]/.test(realityTarget);
  const environmentValues: [string, string | undefined][] = [
    ['Listen', source?.listen],
    ['Sockopt 接口', source?.sockopt?.interface],
    ['Sockopt 拨号代理', source?.sockopt?.dialerProxy],
    ['伪装类型', masquerade?.Type],
    ['伪装文件目录', masquerade?.Dir],
    ['REALITY 目标', targetHasURL ? undefined : realityTarget],
  ];
  source?.security?.TLS?.Certificates?.forEach((certificate, index) => {
    environmentValues.push([`Certificate ${index + 1} certificateFile`, certificate.certificateFile],
      [`Certificate ${index + 1} keyFile`, certificate.keyFile]);
  });
  const hiddenValues: [string, unknown][] = [
    ['REALITY 目标 URL', targetHasURL],
    ['REALITY 私钥', source?.security?.Reality?.PrivateKey],
    ['TLS ECH 服务端密钥', source?.security?.TLS?.ECHServerKeys],
    ['Hysteria 认证', source?.transport?.Hysteria?.Auth],
    ['WebSocket 请求头', source?.transport?.WS?.Headers],
    ['伪装 URL', masquerade?.URL],
    ['伪装内容', masquerade?.Content],
    ['伪装请求头', masquerade?.Headers],
  ];
  const validPort = /^\d+$/.test(port) && Number(port) >= 1 && Number(port) <= 65535;
  async function selectTarget(id: string) {
    const request = ++generation.current;
    setTargetId(id); setTargetView(null); setOutbound(null); setChoices({}); setError(null); setSaved(null);
    setLoading(!!id);
    if (!id) return;
    const result = await client.getDraft(id);
    if (!active.current || generation.current !== request) return;
    if (result.ok) setTargetView(result.value);
    else setError(result.error);
    setLoading(false);
  }
  async function submit() {
    if (!targetView || outbound === null) return;
    const request = ++generation.current;
    const bindingDefaults = Object.fromEntries(newMembers.map((member) => [member.ClientID, choices[member.ClientID] === 'true']));
    setPending(true); setError(null); setSaved(null);
    const result = await client.copyInbound(view.draft.node_id, sourceId, {
      target_node_id: targetId, tag, port: Number(port), default_outbound_id: outbound, binding_defaults: bindingDefaults,
    });
    if (!active.current || generation.current !== request) return;
    if (result.ok) setSaved(result.value);
    else setError(result.error);
    setPending(false);
  }
  return <div role="dialog" aria-label="跨节点复制入站" className="inbound-xhttp-form">
    <label>已保存的来源<select aria-label="复制来源入站" disabled={pending || !!saved} value={sourceId} onChange={(event) => {
      setSourceId(event.target.value); setChoices({}); setError(null); setSaved(null);
    }}>
      <option value="">请选择已保存的入站</option>
      {(view.draft.document.inbounds ?? []).filter((inbound) => inbound.protocol === 'vless' || inbound.protocol === 'hysteria2')
        .map((inbound) => <option key={inbound.id} value={inbound.id}>{inbound.id} · {inbound.tag} · {inbound.protocol}</option>)}
    </select></label>
    <label>目标节点<select aria-label="跨节点复制目标" disabled={pending || !!saved} value={targetId} onChange={(event) => { void selectTarget(event.target.value); }}>
      <option value="">请选择另一个已保存节点</option>
      {nodes.map((node) => <option key={node.id} value={node.id}>{node.alias} ({node.id})</option>)}
    </select></label>
    {loading ? <Spinner label="正在读取目标草稿与绑定…" /> : null}
    <label>新标签<input aria-label="目标入站标签" disabled={pending || !!saved} value={tag} onChange={(event) => setTag(event.target.value)} /></label>
    <label>新端口<input aria-label="目标入站端口" disabled={pending || !!saved} inputMode="numeric" value={port} onChange={(event) => setPort(event.target.value)} /></label>
    <label>目标出站<select aria-label="目标默认出站" disabled={!targetView || pending || !!saved} value={outbound === null ? 'unselected' : `id:${outbound}`} onChange={(event) => setOutbound(event.target.value === 'unselected' ? null : event.target.value.slice(3))}>
      <option value="unselected">选择目标出站或不映射</option>
      <option value="id:">未指定映射</option>
      {(targetView?.draft.document.outbounds ?? []).map((row) => <option key={row.id} value={`id:${row.id}`}>{row.id} · {row.tag}</option>)}
    </select></label>
    <p className="muted">将复制全部已保存来源成员（含已停用的成员），引用相同的全局客户端。目标节点的启用状态决定这些客户端所有目标入站的编译结果。</p>
    {source && targetView ? <ul>{members.map((member) => {
      const binding = existing.get(member.ClientID);
      return <li key={member.ClientID}>
        {member.ClientID} — 来源 {member.Binding.Enabled ? '启用' : '停用'}; {binding
          ? `保留目标节点的现有绑定：${binding.Enabled ? '启用' : '停用'}`
          : <label>目标节点新状态<select aria-label={`新绑定 ${member.ClientID}`} disabled={pending || !!saved} value={choices[member.ClientID] ?? ''}
            onChange={(event) => setChoices((current) => ({ ...current, [member.ClientID]: event.target.value }))}>
            <option value="">选择启用或停用</option><option value="true">启用</option><option value="false">停用</option>
          </select></label>}
      </li>;
    })}</ul> : null}
    {source ? <p className="muted">将复制完整的 {source.protocol} 配置。请确认监听地址、接口、证书路径、伪装及 REALITY 目标适合目标环境。敏感值已隐藏，文件和密钥不会下发。保留证书配置引用；引用不可用仍可能导致编译失败。</p> : null}
    {source ? <section aria-label="已保存的目标环境值">
      <p>请在目标环境中核对下列已保存的值：</p>
      <dl className="kv">
        {environmentValues.filter(([, value]) => value !== undefined && value !== '').map(([label, value]) =>
          <Fragment key={label}><dt>{label}</dt><dd>{value}</dd></Fragment>)}
        {hiddenValues.filter(([, value]) => !!value).map(([label]) =>
          <Fragment key={label}><dt>{label}</dt><dd>已配置，请在原编辑器中查看。此处已隐藏。</dd></Fragment>)}
      </dl>
    </section> : null}
    {error ? <><ErrorBlock error={error} title="跨节点复制失败" /><p role="alert">{error.code} · {error.requestId}</p></> : null}
    {saved ? <p role="status">已保存目标节点的中心草稿与绑定（{saved.inbound_id}）。此次操作尚未下发。 <Link to={`/nodes/${encodeURIComponent(saved.draft.node_id)}/xray`}>打开目标草稿以编辑或编译</Link></p> : null}
    <div className="draft-actions">
      <button type="button" disabled={pending || !!saved || loading || !source || !targetView || !tag || !validPort || outbound === null || newMembers.some((member) => !choices[member.ClientID])}
        onClick={() => { void submit(); }}>复制并保存至目标</button>
      <button type="button" onClick={onCancel}>取消跨节点复制</button>
    </div>
  </div>;
}

export function CrossNodeInboundCopyEditor({ client, view, disabled }: { client: ApiClient; view: DraftView; disabled: boolean }) {
  const [opened, setOpened] = useState<DraftView | null>(null);
  useEffect(() => { setOpened(null); }, [client, view, disabled]);
  return <section className="inbound-xhttp" aria-label="跨节点复制已保存入站">
    <h3>将已保存的入站复制到另一节点</h3>
    <p className="muted">仅复制中心已保存的来源。本地未保存的修改仍保留。目标草稿与绑定将一同保存，需另行下发。</p>
    <button type="button" disabled={disabled} onClick={() => setOpened(view)}>将已保存的入站复制到另一节点</button>
    {opened === view && !disabled ? <CopyForm client={client} view={view} onCancel={() => setOpened(null)} /> : null}
  </section>;
}
