// SPDX-License-Identifier: GPL-3.0-only
// Template search, name-to-detail and dedicated creation views adapted from 1Panel
// frontend/src/views/container/{template,compose}/index.vue (e7ef3574, see ../LICENSE.1panel).
import { Fragment, useEffect, useRef, useState } from "react";
import { parse } from "lossless-json";
import { availableTag, suggestedInboundPort } from "../features/xray/inboundSuggestions";
import { Link } from "react-router-dom";
import {
  useApiClient,
  type ApiClient,
  type ApiError,
  type DraftView,
  type NodeSummary,
} from "../api";
import type { NodeDraft, DraftInbound, DraftOutbound, TemplateInput, TemplateInstantiateInput, TemplateInstantiateResult, TemplateView } from "../api/types";
import { NodeFormModal } from "../features/nodes/NodeFormModal";
import { ordinaryOutboundProtocols } from "../features/xray/outboundCreateFields";
import { readVLESSUpstreamObjects } from "../features/xray/outboundVLESSUpstreamFields";
import type { ProxyOutbound } from "../features/xray/outboundProxyFields";
import { ErrorBlock, PageHeader, Spinner } from "../components";

type TemplateType = TemplateView["type"];
type Screen = "list" | "detail" | "create" | "update" | "apply";
const readingSource = "正在读取来源草稿";

const typeLabels = { node: "整机配置", outbound: "出站", inbound: "入站" };

function sourceRows(draft: NodeDraft | undefined, type: TemplateType) {
  if (type === "inbound") return (draft?.document.inbounds ?? []).filter(row => ["vless", "hysteria2"].includes(row.protocol));
  return (draft?.document.outbounds ?? []).filter(row => {
    if (ordinaryOutboundProtocols.some(protocol => protocol.value === row.protocol)) return true;
    try { readVLESSUpstreamObjects(row as unknown as ProxyOutbound); return true; }
    catch { return false; }
  });
}

function snapshotMember(view: TemplateView, draft?: NodeDraft) {
  if (!draft || view.type === "node" || draft.node_id !== view.source.node_id ||
      String(draft.draft_version) !== String(view.source.draft_version)) return;
  const id = view.type === "inbound" ? view.source.inbound_id : view.source.outbound_id;
  const rows = sourceRows(draft, view.type).filter(row => row.id === id);
  if (rows.length === 1 && rows[0].protocol === view.protocol) return rows[0];
}

function templateKind(view: TemplateView) {
  if (view.type === "node") return typeLabels.node;
  const protocol = ordinaryOutboundProtocols.find(row => row.value === view.protocol)?.label ?? "VLESS";
  return `${typeLabels[view.type]} · ${protocol}`;
}

const environmentLabels: Record<string, string> = {
  "Core type": "内核类型",
  "Core target version": "目标内核版本",
  "Core APIAddress": "内核 API 地址",
  Listen: "监听地址",
  port: "端口",
  send_through: "发起连接的本地地址",
  "Sockopt interface": "套接字网络接口",
  "Masquerade type": "伪装类型",
  "Masquerade file directory": "伪装文件目录",
  "REALITY target": "REALITY 目标",
  "Upstream address": "上游地址",
  "Upstream port": "上游端口",
  "TLS serverName": "TLS 服务器名称",
  "Reality serverName": "REALITY 服务器名称",
  "WireGuard interface (stored hint)": "WireGuard 接口（已保存）",
  address: "地址",
};

function environmentLabel(name: string) {
  const member = /^(Inbound|Outbound) (\d+) /.exec(name);
  const scope = member ? `${member[1] === "Inbound" ? "入站" : "出站"} ${member[2]} · ` : "";
  const setting = member ? name.slice(member[0].length) : name;
  const download = setting.startsWith("Download ");
  const field = download ? setting.slice("Download ".length) : setting;
  const label = environmentLabels[field] ?? field
    .replace(/^Certificate (\d+) certificateFile$/, "证书 $1 · 证书文件")
    .replace(/^Certificate (\d+) keyFile$/, "证书 $1 · 私钥文件")
    .replace(/^WireGuard address (\d+)$/, "WireGuard 地址 $1")
    .replace(/^WireGuard endpoint (\d+)$/, "WireGuard 对端 $1");
  return `${scope}${download ? "下载 · " : ""}${label}`;
}

function savedTime(value: string) {
  return <time dateTime={value}>{new Date(value).toLocaleString("zh-CN")}</time>;
}

export function TemplatesPage() {
  const client = useApiClient();
  const identity = useRef({ client, key: 0 });
  if (identity.current.client !== client)
    identity.current = { client, key: identity.current.key + 1 };
  return <TemplatesWorkspace key={identity.current.key} client={client} />;
}

export function TemplatesWorkspace({ client }: { client: ApiClient }) {
  const [nodes, setNodes] = useState<NodeSummary[]>([]);
  const [templates, setTemplates] = useState<TemplateView[]>([]);
  const [query, setQuery] = useState("");
  const [screen, setScreen] = useState<Screen>("list");
  const [view, setView] = useState<TemplateView | null>(null);
  const [sourceId, setSourceId] = useState("");
  const [source, setSource] = useState<DraftView | null>(null);
  const [type, setType] = useState<TemplateType>("outbound");
  const [sourceMember, setSourceMember] = useState("");
  const [nameEdit, setName] = useState<string | null>(null);
  const [targetId, setTargetId] = useState("");
  const [target, setTarget] = useState<DraftView | null>(null);
  const [apiEdit, setAPIAddress] = useState<string | null>(null);
  const [nodeAction, setNodeAction] = useState<"instantiate" | "replace">("instantiate");
  const [memberHint, setMemberHint] = useState<DraftInbound | DraftOutbound>();
  const [tagEdit, setTag] = useState<string | null>(null);
  const [portEdit, setPort] = useState<string | null>(null);
  const [defaultId, setDefaultId] = useState("");
  const [dependency, setDependency] = useState("");
  const [dialer, setDialer] = useState("");
  const [downloadDialer, setDownloadDialer] = useState("");
  const [confirm, setConfirm] = useState<"delete" | "replace" | null>(null);
  const [pending, setPending] = useState("");
  const [error, setError] = useState<ApiError | null>(null);
  const [notice, setNotice] = useState("");
  const [saved, setSaved] = useState<TemplateInstantiateResult | null>(null);
  const generation = useRef(0);
  const active = useRef(false);
  const heading = useRef<HTMLHeadingElement>(null);
  const search = useRef<HTMLInputElement>(null);
  const focusSearch = useRef(false);

  function invalidate() {
    generation.current++;
    setPending("");
    setError(null);
    setNotice("");
    setSaved(null);
    setConfirm(null);
    return generation.current;
  }
  const current = (token: number) => active.current && token === generation.current;
  async function reload() {
    const token = invalidate();
    setView(null);
    setScreen("list");
    setPending("正在读取节点与模板");
    const [nodeResult, templateResult] = await Promise.all([
      client.listNodes(),
      client.listTemplates(),
    ]);
    if (!current(token)) return;
    if (nodeResult.ok) setNodes(nodeResult.value);
    else setError(nodeResult.error);
    if (templateResult.ok) setTemplates(templateResult.value);
    else setError(templateResult.error);
    setPending("");
  }
  useEffect(() => {
    active.current = true;
    void reload();
    return () => {
      active.current = false;
      generation.current++;
    };
  }, [client]);

  useEffect(() => {
    if (screen !== "list") heading.current?.focus();
    else if (focusSearch.current) search.current?.focus();
    focusSearch.current = false;
  }, [screen, view?.id, saved]);

  function returnToList() {
    invalidate();
    setView(null);
    focusSearch.current = true;
    setScreen("list");
  }

  async function selectTemplate(id: string) {
    const token = invalidate();
    setScreen("detail");
    setView(null);
    setPending("正在读取模板详情");
    const result = await client.getTemplate(id);
    if (!current(token)) return;
    if (result.ok) setView(result.value);
    else setError(result.error);
    setPending("");
  }

  function openEditor(mode: "create" | "update") {
    invalidate();
    setType(mode === "update" && view ? view.type : "outbound");
    setName(mode === "update" && view ? view.name : null);
    setSourceId("");
    setSource(null);
    setSourceMember("");
    setScreen(mode);
    if (mode === "update" && view && nodes.some(row => row.id === view.source.node_id)) {
      void selectSource(view.source.node_id, view);
    }
  }

  async function selectSource(id: string, original?: TemplateView) {
    const token = invalidate();
    setSourceId(id);
    setSource(null);
    setSourceMember("");
    if (!id) return;
    setPending(readingSource);
    const result = await client.getDraft(id);
    if (!current(token)) return;
    if (result.ok) {
      setSource(result.value);
      if (original) setSourceMember(snapshotMember(original, result.value.draft)?.id ?? "");
    }
    else setError(result.error);
    setPending("");
  }

  async function store() {
    const updating = screen === "update";
    if (!source || !name || (type !== "node" && !sourceMember) || (updating && !view)) return;
    const token = invalidate();
    setPending(updating ? "正在更新模板" : "正在创建模板");
    const input: TemplateInput = type === "node"
      ? { type, name, source_node_id: sourceId }
      : type === "inbound"
        ? { type, name, source_node_id: sourceId, source_inbound_id: sourceMember }
        : { type, name, source_node_id: sourceId, source_outbound_id: sourceMember };
    const result = await (updating && view
      ? client.updateTemplate(view.id, input)
      : client.createTemplate(input));
    if (!current(token)) return;
    if (result.ok) {
      setView(result.value);
      setTemplates(rows => [
        ...rows.filter(row => row.id !== result.value.id),
        result.value,
      ].sort((a, b) => a.id < b.id ? -1 : a.id > b.id ? 1 : 0));
      // A renamed or new item may no longer match the previous search.
      if (!result.value.name.toLocaleLowerCase().includes(query.trim().toLocaleLowerCase())) setQuery("");
      setScreen("detail");
      setNotice(`模板已保存为版本 ${String(result.value.version)}。已有实例保留在各自的草稿中。`);
    } else setError(result.error);
    setPending("");
  }

  async function remove(view: TemplateView) {
    const token = invalidate();
    setPending("正在删除模板定义");
    const result = await client.deleteTemplate(view.id);
    if (!current(token)) return;
    if (result.ok) {
      setTemplates(rows => rows.filter(row => row.id !== result.value.template_id));
      setView(null);
      focusSearch.current = true;
      setScreen("list");
      setNotice("模板定义已删除。已有实例仍保存在各自的草稿中。");
    } else setError(result.error);
    setPending("");
  }

  function clearTargetChoices() {
    setDefaultId("");
    setDependency("");
    setDialer("");
    setDownloadDialer("");
  }

  function openTarget() {
    invalidate();
    setTargetId("");
    setTarget(null);
    setTag(null);
    setPort(null);
    setAPIAddress(null);
    setNodeAction("instantiate");
    clearTargetChoices();
    setScreen("apply");
  }

  async function selectTarget(id: string) {
    const token = invalidate();
    setMemberHint(undefined);
    setNodeAction("instantiate");
    setTargetId(id);
    setTarget(null);
    clearTargetChoices();
    if (!id) return;
    setPending("正在读取目标草稿");
    const result = await client.getDraft(id);
    if (!current(token)) return;
    if (result.ok) {
      let hint = view ? snapshotMember(view, result.value.draft) : undefined;
      if (view?.type === "inbound" && id !== view.source.node_id && nodes.some(node => node.id === view.source.node_id)) {
        // A saved draft export is read-only, including when the original source is gone.
        const source = await client.exportNodeDraft(view.source.node_id);
        if (!current(token)) return;
        if (source.ok) {
          try { hint = snapshotMember(view, parse(await source.value.blob.text()) as NodeDraft); }
          catch { /* The target draft still supplies its own suggestions. */ }
        }
      }
      if (!current(token)) return;
      setMemberHint(hint);
      setTarget(result.value);
    }
    else setError(result.error);
    setPending("");
  }

  function returnToDetail() {
    invalidate();
    setScreen("detail");
  }

  const targetOutbounds = target?.draft.document.outbounds ?? [];
  async function instantiate(view: TemplateView) {
    if (!target || (view.type === "node" && nodeAction === "replace" && confirm !== "replace")) return;
    const token = invalidate();
    setPending("正在保存目标草稿");
    let input: TemplateInstantiateInput;
    if (view.type === "node") {
      input = { type: "node", target_node_id: targetId, api_address: apiAddress };
      if (nodeAction === "replace") input.replace_document = true;
    } else if (view.type === "inbound") {
      input = {
        type: "inbound",
        target_node_id: targetId,
        tag,
        port: Number(port),
        default_outbound_id: defaultId === "__none__" ? "" : targetOutbounds[Number(defaultId)].id,
        dialer_proxy_outbound_id: dialer,
      };
    } else {
      input = {
        target_node_id: targetId,
        tag,
        dependency_outbound_id: dependency,
        dialer_proxy_outbound_id: dialer,
        download_dialer_proxy_outbound_id: downloadDialer,
      };
    }
    const result = await client.instantiateTemplate(view.id, input);
    if (!current(token)) return;
    if (result.ok) setSaved(result.value);
    else setError(result.error);
    setPending("");
  }

  const nodeName = (id: string) => nodes.find(node => node.id === id)?.alias || id;
  const nodeOptions = nodes.map(node => (
    <option key={node.id} value={node.id}>
      {node.alias} · {node.host ? `${node.host}:${node.sshPort}` : node.id}
    </option>
  ));
  const outboundOptions = targetOutbounds.map((row, index) => (
    <option key={index} value={row.id}>{row.tag} · {row.id}</option>
  ));
  const searchText = query.trim().toLocaleLowerCase();
  const filtered = templates.filter(row => row.name.toLocaleLowerCase().includes(searchText));
  const nameCounts = new Map<string, number>();
  for (const row of filtered) nameCounts.set(row.name, (nameCounts.get(row.name) ?? 0) + 1);
  const sourceMembers = sourceRows(source?.draft, type);
  const name = nameEdit ?? (type === "node" ? nodes.find(node => node.id === sourceId)?.alias : sourceMembers.find(row => row.id === sourceMember)?.tag) ?? "";
  const inbounds = target?.draft.document.inbounds ?? [];
  const reserved = view?.type === "outbound"
    ? [...targetOutbounds.flatMap(row => [row.tag, row.sockopt?.dialerProxy, row.vless?.download_settings?.sockopt?.dialerProxy]), ...inbounds.map(row => row.sockopt?.dialerProxy)]
    : inbounds.map(row => row.tag);
  const tag = tagEdit ?? availableTag(memberHint?.tag || view?.name || "", reserved);
  const targetAPI = target?.draft.document.core.api_address;
  const port = portEdit ?? suggestedInboundPort(inbounds, memberHint && "port" in memberHint ? memberHint.port : undefined, targetAPI);
  const snapshotAPI = view?.environment.find(item => item.name === "Core APIAddress")?.value;
  const apiAddress = apiEdit ?? (targetAPI || (snapshotAPI === "Configured; value hidden. Inspect in the original editor." ? "" : snapshotAPI) || "");
  const canStore = !pending && !!source && !!name && (type === "node" || !!sourceMember);
  const needsDefaultOutbound = view?.type === "inbound";
  const needsDependency = view?.type === "outbound" && view.references.dependency_required;
  const needsDialer = !!view && view.type !== "node" && view.references.dialer_proxy_required;
  const needsDownloadDialer = view?.type === "outbound" && view.references.download_dialer_proxy_required;
  const validPort = Number.isInteger(Number(port)) && Number(port) >= 1 && Number(port) <= 65535;
  const canApply = !pending && !!view && !!target && (view.type === "node" ? !!apiAddress :
    !!tag && (!needsDefaultOutbound || !!defaultId && validPort) &&
    (!needsDependency || !!dependency) && (!needsDialer || !!dialer) && (!needsDownloadDialer || !!downloadDialer));
  const savedInbound = saved?.inbound_id
    ? saved.draft.document.inbounds?.find(row => row.id === saved.inbound_id)
    : undefined;
  const savedOutbound = saved?.outbound_id
    ? saved.draft.document.outbounds?.find(row => row.id === saved.outbound_id)
    : undefined;
  const savedVersionMatches = saved && view && String(saved.template_version) === String(view.version);

  const feedback = <>
    {pending ? <Spinner label={`${pending}…`} /> : null}
    {error ? <div>
      <ErrorBlock error={error} title={`${screen === "list" ? "读取清单" : "模板操作"}失败`} />
      {error.code || error.requestId ? <p className="muted">{[error.code, error.requestId].filter(Boolean).join(" · ")}</p> : null}
    </div> : null}
    {notice ? <p className="template-notice" role="status">{notice}</p> : null}
  </>;

  return (
    <div className="page template-workspace">
      <PageHeader title="配置模板" />
      {screen === "list" ? (
        <section className="panel" aria-label="已保存的配置模板">
          <div className="template-toolbar">
            <input ref={search} type="search" aria-label="按模板名称搜索" placeholder="按模板名称搜索" value={query}
              onChange={event => setQuery(event.target.value)} />
            <div className="template-actions">
              <button type="button" disabled={!!pending} onClick={() => void reload()}>刷新</button>
              <button type="button" className="button-primary" disabled={!!pending} onClick={() => openEditor("create")}>新建模板</button>
            </div>
          </div>
          {feedback}
          {filtered.length ? (
            <table className="config-table template-list">
              <thead><tr><th scope="col">名称</th><th scope="col">类型</th><th scope="col">来源节点</th><th scope="col">版本</th></tr></thead>
              <tbody>{filtered.map(row => (
                <tr key={row.id}>
                  <td>
                    <button type="button" className="template-name" disabled={!!pending} onClick={() => void selectTemplate(row.id)}>
                      {row.name}
                      {(nameCounts.get(row.name) ?? 0) > 1 ? <small className="template-list-id muted">{row.id}</small> : null}
                    </button>
                  </td>
                  <td>{templateKind(row)}</td>
                  <td><span className="template-mobile-label" aria-hidden="true">来源 </span>{nodeName(row.source.node_id)}</td>
                  <td><span className="template-mobile-label" aria-hidden="true">版本 </span>{String(row.version)}</td>
                </tr>
              ))}</tbody>
            </table>
          ) : !pending && !error ? <p className="template-empty">{query.trim() ? "没有匹配的模板。" : "暂无已保存的模板。"}</p> : null}
        </section>
      ) : (
        <section className="panel template-focus">
          <div className="template-actions">
            {screen === "apply" || screen === "update"
              ? <button type="button" onClick={returnToDetail}>返回模板详情</button>
              : <button type="button" onClick={returnToList}>返回模板清单</button>}
          </div>
          {screen === "detail" ? <>
            <h2 tabIndex={-1} ref={heading}>{view?.name ?? "模板详情"}</h2>
            {feedback}
            {view ? <>
              <dl className="kv">
                <dt>模板类型</dt><dd>{templateKind(view)}</dd>
                <dt>当前模板版本</dt><dd>{String(view.version)}</dd>
                <dt>来源节点</dt><dd>{nodeName(view.source.node_id)}</dd>
                {view.type === "node" ? <>
                  <dt>配置规模</dt><dd>{String(view.counts.inbounds)} 个入站，{String(view.counts.outbounds)} 个出站</dd>
                </> : <>
                  <dt>来源{typeLabels[view.type]}</dt><dd>{view.type === "inbound" ? view.source.inbound_id : view.source.outbound_id}</dd>
                </>}
                <dt>来源草稿版本</dt><dd>{String(view.source.draft_version)}</dd>
              </dl>
              <details className="template-details">
                <summary>来源标识与环境设置</summary>
                <dl className="kv">
                  <dt>模板 ID</dt><dd>{view.id}</dd>
                  <dt>来源节点 ID</dt><dd>{view.source.node_id}</dd>
                  <dt>来源保存时间</dt><dd>{savedTime(view.source.saved_at)}</dd>
                  <dt>创建时间</dt><dd>{savedTime(view.created_at)}</dd>
                  <dt>更新时间</dt><dd>{savedTime(view.updated_at)}</dd>
                  {view.environment.map((item, index) => (
                    <Fragment key={index}>
                      <dt>{environmentLabel(item.name)}</dt>
                      <dd>{item.value === "Configured; value hidden. Inspect in the original editor." ? "已配置，请在原编辑器查看。" : item.value}</dd>
                    </Fragment>
                  ))}
                </dl>
                <p className="muted">配置及其中的凭据按保存时的内容复用。请在目标草稿核对地址、网络接口和证书文件。</p>
              </details>
              <div className="template-actions">
                <button type="button" className="button-primary" disabled={!!pending} onClick={openTarget}>使用此模板</button>
                <button type="button" disabled={!!pending} onClick={() => openEditor("update")}>更新模板</button>
                <button type="button" className="template-danger" disabled={!!pending} onClick={() => { invalidate(); setConfirm("delete"); }}>删除模板</button>
              </div>
              {confirm === "delete" ? <NodeFormModal open title="删除模板定义" submitting={false} onCancel={invalidate}
                headingId="template-delete-title" save={<button type="button" className="template-danger" onClick={() => void remove(view)}>确认删除定义</button>}>
                <p>删除「{view.name}」的模板定义？已有实例仍保存在各自的草稿中。</p>
              </NodeFormModal> : null}
            </> : null}
          </> : screen === "create" || screen === "update" ? <>
            <h2 tabIndex={-1} ref={heading}>{screen === "create" ? "新建模板" : `更新「${view?.name}」`}</h2>
            {feedback}
            <form className="template-form" onSubmit={event => { event.preventDefault(); if (canStore) void store(); }}>
              <div className="template-fields">
                <label>模板名称<input placeholder="例如 华东入站" value={name} onChange={event => {
                  if (pending !== readingSource) invalidate();
                  setName(event.target.value);
                }} /></label>
                {screen === "create" ? (
                  <label>模板类型
                    <select aria-label="模板类型" value={type} onChange={event => {
                      invalidate();
                      setType(event.target.value as TemplateType);
                      setSourceId("");
                      setSource(null);
                      setSourceMember("");
                    }}>
                      <option value="outbound">出站</option>
                      <option value="inbound">入站（VLESS / Hysteria2）</option>
                      <option value="node">整机配置</option>
                    </select>
                  </label>
                ) : view ? <p>模板类型 · {templateKind(view)}</p> : null}
              </div>
              <div className="template-fields">
                <label>来源节点
                  <select aria-label="来源节点" value={sourceId} onChange={event => void selectSource(event.target.value)}>
                    <option value="">选择来源节点</option>
                    {nodeOptions}
                  </select>
                </label>
                {type !== "node" ? (
                  <label>来源{typeLabels[type]}
                    <select aria-label={`来源${typeLabels[type]}`} value={sourceMember} disabled={!source} onChange={event => { invalidate(); setSourceMember(event.target.value); }}>
                      <option value="">选择已保存的{typeLabels[type]}</option>
                      {sourceMembers.map((row, index) => (
                        <option key={index} value={row.id}>{row.tag} · {row.id} · {row.protocol}</option>
                      ))}
                    </select>
                  </label>
                ) : null}
              </div>
              {source ? <p>将使用来源草稿版本 {String(source.draft.draft_version)} · {savedTime(source.draft.updated_at)}</p> : null}
              <p className="muted">模板取自中心已保存的草稿。读取节点时，中心会为尚无草稿的节点初始化空草稿。</p>
              {screen === "update" ? <p className="muted">保存新版本后，已有实例保留各自的配置。</p> : null}
              <div className="template-actions">
                <button type="submit" className="button-primary" disabled={!canStore}>{screen === "update" ? "保存新版本" : "保存模板"}</button>
              </div>
            </form>
          </> : view ? <>
            <h2 tabIndex={-1} ref={heading}>{saved ? "中心已保存草稿" : "使用配置模板"}</h2>
            {feedback}
            {saved ? <>
              <div role="status" className="template-notice">
                草稿已保存到「{nodeName(saved.draft.node_id)}」，尚未下发。
              </div>
              <dl className="kv">
                <dt>目标节点</dt><dd>{nodeName(saved.draft.node_id)} <span className="muted">({saved.draft.node_id})</span></dd>
                <dt>目标草稿版本</dt><dd>{String(saved.draft.draft_version)}</dd>
                <dt>使用的模板</dt>
                <dd>{savedVersionMatches ? view.name : saved.template_id} · 版本 {String(saved.template_version)}</dd>
                {saved.inbound_id ? <><dt>新增入站</dt><dd>{savedInbound ? `${savedInbound.tag} · ` : ""}{saved.inbound_id}</dd></> : null}
                {saved.outbound_id ? <><dt>新增出站</dt><dd>{savedOutbound ? `${savedOutbound.tag} · ` : ""}{saved.outbound_id}</dd></> : null}
                {saved.type === "node" ? <>
                  <dt>已保存配置</dt><dd>{saved.draft.document.inbounds?.length ?? 0} 个入站，{saved.draft.document.outbounds?.length ?? 0} 个出站</dd>
                </> : null}
              </dl>
              {!savedVersionMatches ? <p className="muted">模板版本在保存前已更新。返回清单并重新打开模板，可查看当前来源。</p> : null}
              <div className="template-actions">
                <Link className="template-primary-link" to={`/nodes/${encodeURIComponent(saved.draft.node_id)}/xray`}>打开目标草稿</Link>
                {saved.type === "node" || saved.inbound_id ? <Link to="/clients">前往用户页关联已有用户</Link> : null}
              </div>
            </> : <>
              <p className="template-selection"><strong>{view.name}</strong> · {templateKind(view)} · 模板版本 {String(view.version)}</p>
              <form className="template-form" onSubmit={event => {
                event.preventDefault();
                if (!canApply) return;
                if (view.type === "node" && nodeAction === "replace") {
                  invalidate();
                  setConfirm("replace");
                } else void instantiate(view);
              }}>
                <label>目标节点
                  <select aria-label="目标节点" value={targetId} onChange={event => void selectTarget(event.target.value)}>
                    <option value="">选择保存草稿的节点</option>
                    {nodeOptions}
                  </select>
                </label>
                {!target ? <p className="muted">读取节点时，中心会为尚无草稿的节点初始化空草稿。</p> : <>
                  <p className="template-selection"><strong>{nodeName(targetId)}</strong> · 目标草稿版本 {String(target.draft.draft_version)}</p>
                  {view.type === "node" ? (
                    <div className="template-fields">
                      <label>节点模板操作
                        <select aria-label="节点模板操作" value={nodeAction} onChange={event => {
                          invalidate();
                          setNodeAction(event.target.value as "instantiate" | "replace");
                        }}>
                          <option value="instantiate">在未配置的节点上创建</option>
                          <option value="replace">替换完整已保存配置</option>
                        </select>
                      </label>
                      <label>目标内核 API 地址
                        <input placeholder="例如 127.0.0.1:10085" value={apiAddress} onChange={event => { invalidate(); setAPIAddress(event.target.value); }} />
                      </label>
                    </div>
                  ) : (
                    <div className="template-fields">
                      <label>新{typeLabels[view.type]}标签<input aria-label="新标签" placeholder="例如 direct" value={tag} onChange={event => { invalidate(); setTag(event.target.value); }} /></label>
                      {view.type === "inbound" ? <label>新入站端口
                        <input type="number" min="1" max="65535" placeholder="例如 8443" value={port} onChange={event => { invalidate(); setPort(event.target.value); }} />
                      </label> : null}
                    </div>
                  )}
                  {needsDefaultOutbound || needsDependency || needsDialer || needsDownloadDialer ? (
                    <div className="template-fields">
                      {needsDefaultOutbound ? <label>目标默认出站
                        <select aria-label="目标默认出站" value={defaultId} onChange={event => { invalidate(); setDefaultId(event.target.value); }}>
                          <option value="">请选择</option>
                          <option value="__none__">未指定映射</option>
                          {targetOutbounds.map((row, index) => (
                            <option key={index} value={String(index)}>{row.tag} · {row.id}</option>
                          ))}
                        </select>
                      </label> : null}
                      {needsDependency ? <label>目标依赖出站
                        <select aria-label="目标依赖出站" value={dependency} onChange={event => { invalidate(); setDependency(event.target.value); }}>
                          <option value="">选择目标出站</option>{outboundOptions}
                        </select>
                      </label> : null}
                      {needsDialer ? <label>目标拨号代理
                        <select aria-label="目标拨号代理" value={dialer} onChange={event => { invalidate(); setDialer(event.target.value); }}>
                          <option value="">选择目标出站</option>{outboundOptions}
                        </select>
                      </label> : null}
                      {needsDownloadDialer ? <label>目标下载拨号代理
                        <select aria-label="目标下载拨号代理" value={downloadDialer} onChange={event => { invalidate(); setDownloadDialer(event.target.value); }}>
                          <option value="">选择目标出站</option>{outboundOptions}
                        </select>
                      </label> : null}
                    </div>
                  ) : null}
                  <p className="template-impact">
                    {view.type === "node" ? (nodeAction === "replace"
                      ? "替换目标草稿的全部入站、出站、内核设置和原始补丁，保留已应用版本。目标须无用户绑定。"
                      : "将完整配置保存到无配置、无已应用版本及无用户绑定的节点，保留模板内部引用。")
                      : view.type === "inbound"
                        ? "在目标草稿新增一个入站。端口建议仅核对草稿，节点实际监听需另行确认。保存后可在用户页关联已有用户。"
                        : "在目标草稿新增一个出站。可在目标草稿核对入站的默认路由。"}
                    {" "}本次只保存到中心，需另行下发。
                  </p>
                  <div className="template-actions">
                    <button type="submit" className="button-primary" disabled={!canApply}>
                      {view.type === "node" && nodeAction === "replace" ? "核对完整替换" : "保存到目标草稿"}
                    </button>
                  </div>
                </>}
              </form>
              {confirm === "replace" && target && view.type === "node" ? (
                <NodeFormModal open title="替换完整已保存配置" submitting={false} onCancel={invalidate} headingId="template-replace-title"
                  save={<button type="button" className="template-danger" onClick={() => void instantiate(view)}>确认完整替换并保存</button>}>
                  <dl className="kv">
                    <dt>模板</dt><dd>{view.name} · 版本 {String(view.version)} <span className="muted">({view.id})</span></dd>
                    <dt>目标节点</dt><dd>{nodeName(targetId)} <span className="muted">({targetId})</span></dd>
                    <dt>目标草稿版本</dt><dd>{String(target.draft.draft_version)}</dd>
                    <dt>目标内核 API 地址</dt><dd>{apiAddress}</dd>
                  </dl>
                  <p>替换全部入站、出站、内核设置及原始补丁。目标须无用户绑定（包括停用的绑定）。中心保存后保留已应用版本及运行配置。</p>
                </NodeFormModal>
              ) : null}
            </>}
          </> : null}
        </section>
      )}
    </div>
  );
}
