import { Fragment, useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import type { ApiClient, ApiError, CopyOutboundResult, DraftView, DraftOutbound, NodeSummary } from '../../api';
import { ErrorBlock, Spinner } from '../../components';
import { readVLESSUpstreamObjects } from './outboundVLESSUpstreamFields';
import { type ProxyOutbound } from './outboundProxyFields';

const copyProtocols = ['freedom', 'blackhole', 'socks', 'http', 'hysteria2', 'wireguard'];
function canCopy(row: DraftOutbound) {
  if (copyProtocols.includes(row.protocol)) return true;
  if (row.protocol !== 'vless') return false;
  try { readVLESSUpstreamObjects(row as unknown as ProxyOutbound); return true; }
  catch { return false; }
}

function CopyForm({ client, view, onCancel }: { client: ApiClient; view: DraftView; onCancel: () => void }) {
  const [nodes, setNodes] = useState<NodeSummary[]>([]);
  const [sourceId, setSourceId] = useState('');
  const [targetId, setTargetId] = useState('');
  const [targetView, setTargetView] = useState<DraftView | null>(null);
  const [tag, setTag] = useState('');
  const [dependency, setDependency] = useState('');
  const [dialer, setDialer] = useState('');
  const [downloadDialer, setDownloadDialer] = useState('');
  const [loading, setLoading] = useState(false);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const [saved, setSaved] = useState<CopyOutboundResult | null>(null);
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
  const source = (view.draft.document.outbounds ?? []).find((row) => row.id === sourceId);
  const needsDependency = !!source?.dependency_outbound_id;
  const needsDialer = !!source?.sockopt?.dialerProxy;
  const needsDownloadDialer = !!source?.vless?.download_settings?.sockopt?.dialerProxy;
  // Only named non-sensitive carrier members enter this summary. Never dump an arm.
  const environmentValues: [string, string | number | undefined][] = [
    ['send_through', source?.send_through], ['Sockopt 接口', source?.sockopt?.interface],
  ];
  if (source?.protocol === 'socks' || source?.protocol === 'http') {
    const arm = source[source.protocol];
    environmentValues.push(['上游地址', arm?.address], ['上游端口', arm?.port === undefined ? undefined : String(arm.port)]);
  }
  if (source?.protocol === 'hysteria2') {
    const arm = source.hysteria2;
    environmentValues.push(['上游地址', arm?.address], ['上游端口', arm?.port === undefined ? undefined : String(arm.port)], ['TLS 服务器名称', arm?.security?.TLS?.ServerName]);
    arm?.security?.TLS?.Certificates?.forEach((certificate, index) => environmentValues.push(
      [`Certificate ${index + 1} certificateFile`, certificate.certificateFile], [`Certificate ${index + 1} keyFile`, certificate.keyFile]));
  }
  if (source?.protocol === 'vless') {
    const arm = source.vless;
    environmentValues.push(['上游地址', arm?.address], ['上游端口', arm?.port === undefined ? undefined : String(arm.port)],
      ['TLS 服务器名称', arm?.security?.TLS?.ServerName], ['REALITY 服务器名称', arm?.security?.Reality?.ServerName]);
    arm?.security?.TLS?.Certificates?.forEach((certificate, index) => environmentValues.push(
      [`Certificate ${index + 1} certificateFile`, certificate.certificateFile], [`Certificate ${index + 1} keyFile`, certificate.keyFile]));
  }
  const download = source?.vless?.download_settings;
  if (download) {
    environmentValues.push(['下载地址', download.address], ['下载端口', String(download.port)],
      ['下载 Sockopt 接口', download.sockopt?.interface], ['下载 TLS 服务器名称', download.security?.TLS?.ServerName],
      ['下载 REALITY 服务器名称', download.security?.Reality?.ServerName]);
    download.security?.TLS?.Certificates?.forEach((certificate, index) => environmentValues.push(
      [`下载证书 ${index + 1} certificateFile`, certificate.certificateFile], [`下载证书 ${index + 1} keyFile`, certificate.keyFile]));
  }
  if (source?.protocol === 'wireguard') {
    environmentValues.push(['WireGuard 接口（已保存提示）', source.wireguard?.interface]);
    source.wireguard?.addresses?.forEach((address, index) => environmentValues.push([`WireGuard 地址 ${index + 1}`, address]));
    source.wireguard?.peers?.forEach((peer, index) => environmentValues.push([`WireGuard 对端地址 ${index + 1}`, peer.endpoint]));
  }
  async function selectTarget(id: string) {
    const request = ++generation.current;
    setTargetId(id); setTargetView(null); setDependency(''); setDialer(''); setDownloadDialer(''); setError(null); setSaved(null); setLoading(!!id);
    if (!id) return;
    const result = await client.getDraft(id);
    if (!active.current || generation.current !== request) return;
    if (result.ok) setTargetView(result.value);
    else setError(result.error);
    setLoading(false);
  }
  async function submit() {
    if (!source || !targetView) return;
    const request = ++generation.current;
    setPending(true); setError(null); setSaved(null);
    const result = await client.copyOutbound(view.draft.node_id, sourceId, {
      target_node_id: targetId, tag, dependency_outbound_id: needsDependency ? dependency : '', dialer_proxy_outbound_id: needsDialer ? dialer : '',
      ...(needsDownloadDialer ? { download_dialer_proxy_outbound_id: downloadDialer } : {}),
    });
    if (!active.current || generation.current !== request) return;
    if (result.ok) setSaved(result.value);
    else setError(result.error);
    setPending(false);
  }
  const blocked = pending || !!saved;
  return <div role="dialog" aria-label="跨节点复制出站" className="inbound-xhttp-form">
    <label>已保存的来源<select aria-label="复制来源出站" disabled={blocked} value={sourceId} onChange={(event) => {
      setSourceId(event.target.value); setDependency(''); setDialer(''); setDownloadDialer(''); setError(null); setSaved(null);
    }}>
      <option value="">请选择已保存的出站</option>
      {(view.draft.document.outbounds ?? []).filter(canCopy).map((row) =>
        <option key={row.id} value={row.id}>{row.id} · {row.tag} · {row.protocol}</option>)}
    </select></label>
    <label>目标节点<select aria-label="跨节点复制出站目标" disabled={blocked} value={targetId} onChange={(event) => { void selectTarget(event.target.value); }}>
      <option value="">请选择另一个已保存节点</option>
      {nodes.map((node) => <option key={node.id} value={node.id}>{node.alias} ({node.id})</option>)}
    </select></label>
    {loading ? <Spinner label="正在读取目标已保存的草稿…" /> : null}
    <label>新标签<input aria-label="目标出站标签" disabled={blocked} value={tag} onChange={(event) => setTag(event.target.value)} /></label>
    {source ? <>
      {needsDependency ? <label>目标依赖出站<select aria-label="目标依赖出站" disabled={!targetView || blocked} value={dependency} onChange={(event) => setDependency(event.target.value)}>
        <option value="">请选择目标出站</option>
        {(targetView?.draft.document.outbounds ?? []).map((row, index) => <option key={index} value={row.id}>{row.id} · {row.tag} · {row.protocol}</option>)}
      </select></label> : <p>来源未引用依赖，保持为空</p>}
      {needsDialer ? <label>目标拨号代理出站<select aria-label="目标拨号代理出站" disabled={!targetView || blocked} value={dialer} onChange={(event) => setDialer(event.target.value)}>
        <option value="">请选择目标出站</option>
        {(targetView?.draft.document.outbounds ?? []).map((row, index) => <option key={index} value={row.id}>{row.id} · {row.tag} · {row.protocol}</option>)}
      </select></label> : <p>来源未指定拨号代理，保持为空</p>}
      {needsDownloadDialer ? <label>目标下载拨号代理出站<select aria-label="目标下载拨号代理出站" disabled={!targetView || blocked} value={downloadDialer} onChange={(event) => setDownloadDialer(event.target.value)}>
        <option value="">请选择目标出站</option>
        {(targetView?.draft.document.outbounds ?? []).map((row, index) => <option key={index} value={row.id}>{row.id} · {row.tag} · {row.protocol}</option>)}
      </select></label> : <p>来源未指定下载拨号代理，保持为空</p>}
      <p className="muted">确认复用已保存的上游认证和连接设置。敏感值可在原编辑器中核对。来源 IP、接口、上游和证书文件须适合目标环境；复制不会检查或部署文件和网络。</p>
      <section aria-label="已保存的出站环境值"><dl className="kv">
        {environmentValues.filter(([, value]) => value !== undefined && value !== '').map(([label, value]) =>
          <Fragment key={label}><dt>{label}</dt><dd>{typeof value === 'string' && /:\/\/|[@?#]/.test(value) ? '值已配置并隐藏，请在原编辑器核对。' : value}</dd></Fragment>)}
      </dl></section>
    </> : null}
    <p className="muted">复制会添加一个出站，保留已有显式路由。排序可能改变隐含的默认出站，建议为目标入站明确选择路由。</p>
    {error ? <><ErrorBlock error={error} title="跨节点复制出站失败" /><p role="alert">{error.code} · {error.requestId}</p></> : null}
    {saved ? <p role="status">中心已保存目标节点草稿（{saved.outbound_id}）。此次操作尚未下发。 <Link to={`/nodes/${encodeURIComponent(saved.draft.node_id)}/xray`}>打开目标草稿以编辑或编译</Link></p> : null}
    <div className="draft-actions">
      <button type="button" disabled={blocked || loading || !source || !targetView || !tag || (needsDependency && !dependency) || (needsDialer && !dialer) || (needsDownloadDialer && !downloadDialer)} onClick={() => { void submit(); }}>复制出站并保存到目标节点</button>
      <button type="button" onClick={onCancel}>取消跨节点复制出站</button>
    </div>
  </div>;
}

export function CrossNodeOutboundCopyEditor({ client, view, disabled }: { client: ApiClient; view: DraftView; disabled: boolean }) {
  const [opened, setOpened] = useState<DraftView | null>(null);
  useEffect(() => { setOpened(null); }, [client, view, disabled]);
  return <section className="inbound-xhttp" aria-label="跨节点复制已保存出站">
    <h3>将已保存的出站复制到另一节点</h3>
    <p className="muted">仅复制已保存的来源值；本地修改仍保留。此命令会在中心保存目标草稿，下发需另行操作。</p>
    <button type="button" disabled={disabled} onClick={() => setOpened(view)}>将已保存的出站复制到另一节点</button>
    {opened === view && !disabled ? <CopyForm client={client} view={view} onCancel={() => setOpened(null)} /> : null}
  </section>;
}
