import { Fragment, useEffect, useRef, useState } from "react";
import { Link } from "react-router-dom";
import {
  useApiClient,
  type ApiClient,
  type ApiError,
  type DraftView,
  type NodeSummary,
} from "../api";
import type {
  TemplateView,
  TemplateInstantiateResult,
  TemplateInput,
} from "../api/types";
import { readVLESSUpstreamObjects } from "../features/xray/outboundVLESSUpstreamFields";
import type { ProxyOutbound } from "../features/xray/outboundProxyFields";
import { ErrorBlock, PageHeader, Spinner } from "../components";

const protocols = [
  "freedom",
  "blackhole",
  "socks",
  "http",
  "hysteria2",
  "wireguard",
];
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
  const [selected, setSelected] = useState("");
  const [view, setView] = useState<TemplateView | null>(null);
  const [sourceId, setSourceId] = useState("");
  const [source, setSource] = useState<DraftView | null>(null);
  const [type, setType] = useState<"outbound" | "inbound" | "node">("outbound");
  const [apiAddress, setAPIAddress] = useState("");
  const [nodeAction, setNodeAction] = useState<"instantiate" | "replace">("instantiate");
  const [confirmReplace, setConfirmReplace] = useState(false);
  const [port, setPort] = useState("");
  const [defaultId, setDefaultId] = useState("");
  const [outboundId, setOutboundId] = useState("");
  const [targetId, setTargetId] = useState("");
  const [target, setTarget] = useState<DraftView | null>(null);
  const [name, setName] = useState("");
  const [tag, setTag] = useState("");
  const [dependency, setDependency] = useState("");
  const [dialer, setDialer] = useState("");
  const [downloadDialer, setDownloadDialer] = useState("");
  const [confirmDelete, setConfirmDelete] = useState(false);
  const [pending, setPending] = useState("");
  const [error, setError] = useState<ApiError | null>(null);
  const [notice, setNotice] = useState("");
  const [saved, setSaved] = useState<TemplateInstantiateResult | null>(null);
  const generation = useRef(0);
  const active = useRef(false);
  function invalidate() {
    generation.current++;
    setPending("");
    setError(null);
    setNotice("");
    setSaved(null);
    setConfirmDelete(false);
    setConfirmReplace(false);
    return generation.current;
  }
  const current = (token: number) =>
    active.current && token === generation.current;
  async function reload() {
    const token = invalidate();
    setSelected("");
    setView(null);
    setSourceId("");
    setSource(null);
    setOutboundId("");
    setTargetId("");
    setTarget(null);
    setAPIAddress("");
    setDefaultId("");
    setDependency("");
    setDialer("");
    setDownloadDialer("");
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
  async function selectSource(id: string) {
    const token = invalidate();
    setSourceId(id);
    setSource(null);
    setOutboundId("");
    setDefaultId("");
    setDependency("");
    setDialer("");
    setDownloadDialer("");
    if (!id) return;
    setPending("正在读取来源草稿");
    const result = await client.getDraft(id);
    if (!current(token)) return;
    if (result.ok) setSource(result.value);
    else setError(result.error);
    setPending("");
  }
  async function selectTarget(id: string) {
    const token = invalidate();
    setTargetId(id);
    setTarget(null);
    setAPIAddress("");
    setDefaultId("");
    setDependency("");
    setDialer("");
    setDownloadDialer("");
    if (!id) return;
    setPending("正在读取目标草稿");
    const result = await client.getDraft(id);
    if (!current(token)) return;
    if (result.ok) setTarget(result.value);
    else setError(result.error);
    setPending("");
  }
  async function selectTemplate(id: string) {
    const token = invalidate();
    setSelected(id);
    setView(null);
    setAPIAddress("");
    setDefaultId("");
    setDependency("");
    setDialer("");
    setDownloadDialer("");
    if (!id) return;
    setPending("正在读取当前模板");
    const result = await client.getTemplate(id);
    if (!current(token)) return;
    if (result.ok) {
      if (result.value.type !== type) {
        setType(result.value.type);
        setSourceId("");
        setSource(null);
        setOutboundId("");
        setTargetId("");
        setTarget(null);
        setAPIAddress("");
        setPort("");
      }
      setView(result.value);
      setName(result.value.name);
    } else setError(result.error);
    setPending("");
  }
  async function store(update: boolean) {
    if (!source || (type !== "node" && !outboundId)) return;
    const token = invalidate();
    setPending(
      update ? "正在更新当前模板版本" : "正在创建模板",
    );
    const input: TemplateInput =
      type === "node" ? {type, name, source_node_id: sourceId} : type === "inbound"
        ? {
            type,
            name,
            source_node_id: sourceId,
            source_inbound_id: outboundId,
          }
        : {
            type,
            name,
            source_node_id: sourceId,
            source_outbound_id: outboundId,
          };
    const result = await (update
      ? client.updateTemplate(selected, input)
      : client.createTemplate(input));
    if (!current(token)) return;
    if (result.ok) {
      setSelected(result.value.id);
      setView(result.value);
      setDefaultId("");
      setDependency("");
      setDialer("");
      setDownloadDialer("");
      setTemplates((rows) =>
        [
          ...rows.filter((row) => row.id !== result.value.id),
          result.value,
        ].sort((a, b) => (a.id < b.id ? -1 : a.id > b.id ? 1 : 0)),
      );
      setNotice(
        `模板已保存，版本 ${String(result.value.version)}. Existing instances remain independent.`,
      );
    } else setError(result.error);
    setPending("");
  }
  async function remove() {
    const token = invalidate();
    setPending("正在删除模板定义");
    const result = await client.deleteTemplate(selected);
    if (!current(token)) return;
    if (result.ok) {
      setTemplates((rows) =>
        rows.filter((row) => row.id !== result.value.template_id),
      );
      setSelected("");
      setView(null);
      setNotice(
        "模板定义已删除。已有实例仍保存在各自的草稿中。",
      );
    } else setError(result.error);
    setPending("");
  }
  const targetOutbounds = target?.draft.document.outbounds ?? [];
  async function instantiate() {
    if (!view || !target) return;
    if (view.type === "node" && nodeAction === "replace" && !confirmReplace) return;
    const token = invalidate();
    setPending(view.type === "node" ? "正在从模板创建并保存节点配置" : `正在从模板创建并保存 ${view.type}`);
    const result = await client.instantiateTemplate(
      view.id,
      view.type === "node" ? {type: "node", target_node_id: targetId, api_address: apiAddress, ...(nodeAction === "replace" ? {replace_document: true as const} : {})} : view.type === "inbound"
        ? {
            type: "inbound",
            target_node_id: targetId,
            tag,
            port: Number(port),
            default_outbound_id:
              defaultId === "__none__"
                ? ""
                : targetOutbounds[Number(defaultId)].id,
            dialer_proxy_outbound_id: dialer,
          }
        : {
            target_node_id: targetId,
            tag,
            dependency_outbound_id: dependency,
            dialer_proxy_outbound_id: dialer,
            download_dialer_proxy_outbound_id: downloadDialer,
          },
    );
    if (!current(token)) return;
    if (result.ok) {
      setSaved(result.value);
      setTarget({ ...target, draft: result.value.draft });
    } else setError(result.error);
    setPending("");
  }
  const editable = !!source && (type === "node" || !!outboundId) && !!name;
  return (
    <>
      <PageHeader
        title="配置模板"
        subtitle="管理完整节点配置、VLESS / Hysteria2 入站，以及 Freedom、Blackhole、SOCKS5、HTTP、Hysteria2、WireGuard 和普通 VLESS 出站模板。"
      />
      <section
        className="panel templates-workspace"
        aria-label="已保存的配置模板"
      >
        <p>
          创建或更新使用中心已保存的来源。更新或删除模板不会修改已有实例。
        </p>
        <p className="muted">
          读取来源或目标草稿时，中心可能初始化空草稿。若之后身份读取失败，此草稿仍保留。模板操作要求记录已保存，不会初始化记录。
        </p>
        <button
          onClick={() => {
            void reload();
          }}
        >
          刷新模板和节点
        </button>
        {pending ? <Spinner label={`${pending}…`} /> : null}
        {error ? (
          <>
            <ErrorBlock error={error} title="模板操作失败" />
            <p role="alert">
              {error.code} · {error.requestId}
            </p>
          </>
        ) : null}
        {notice ? <p role="status">{notice}</p> : null}
        <label>
          当前模板
          <select
            aria-label="当前模板"
            value={selected}
            onChange={(event) => {
              void selectTemplate(event.target.value);
            }}
          >
            <option value="">请选择已保存的模板</option>
            {templates.map((row) => (
              <option key={row.id} value={row.id}>
                {row.name} · {row.type} · {row.type === "node" ? `${String(row.counts.inbounds)} 个入站 / ${String(row.counts.outbounds)} outbounds` : row.protocol} · v
                {String(row.version)} ({row.id})
              </option>
            ))}
          </select>
        </label>
        {templates.length === 0 && !pending ? <p>暂无已保存的模板。</p> : null}
        {view ? (
          <section aria-label="模板预览">
            <h3>{view.name}</h3>
            <dl className="kv">
              <dt>模板 ID</dt>
              <dd>{view.id}</dd>
              <dt>当前版本</dt>
              <dd>{String(view.version)}</dd>
              <dt>类型</dt>
              <dd>{view.type}</dd>
              {view.type === "node" ? <><dt>入站</dt><dd>{String(view.counts.inbounds)}</dd><dt>出站</dt><dd>{String(view.counts.outbounds)}</dd></> : <><dt>协议</dt><dd>{view.protocol}</dd></>}
              <dt>已保存的来源</dt>
              <dd>
                {view.source.node_id}{view.type === "node" ? "" : " / "}
                {view.type === "node" ? null : view.type === "inbound"
                  ? view.source.inbound_id
                  : view.source.outbound_id}
              </dd>
              <dt>来源草稿版本</dt>
              <dd>{String(view.source.draft_version)}</dd>
              <dt>来源保存时间</dt>
              <dd>{view.source.saved_at}</dd>
              <dt>创建时间</dt>
              <dd>{view.created_at}</dd>
              <dt>更新时间</dt>
              <dd>{view.updated_at}</dd>
              {view.environment.map((item, index) => (
                <Fragment key={index}>
                  <dt>{item.name}</dt>
                  <dd>{item.value}</dd>
                </Fragment>
              ))}
            </dl>
            <p>
              敏感值已隐藏。认证和设置将完整复用，请核对地址、接口和证书文件是否适合目标环境。此处不会检查或部署文件和网络。
            </p>
            <button
              onClick={() => {
                invalidate();
                setConfirmDelete(true);
              }}
            >
              删除模板定义
            </button>
            {confirmDelete ? (
              <div role="dialog" aria-label="删除模板定义">
                <p>
                  删除此定义？已生成的实例仍独立保留。
                </p>
                <button
                  onClick={() => {
                    void remove();
                  }}
                >
                  确认删除定义
                </button>
                <button onClick={() => invalidate()}>取消删除</button>
              </div>
            ) : null}
          </section>
        ) : null}
        <h3>从已保存的来源创建或更新模板</h3>
        <label>
          模板类型
          <select
            aria-label="模板类型"
            value={type}
            onChange={(event) => {
              invalidate();
              setType(event.target.value as "inbound" | "outbound" | "node");
              setSelected("");
              setView(null);
              setSourceId("");
              setSource(null);
              setOutboundId("");
              setTargetId("");
              setTarget(null);
              setAPIAddress("");
              setDependency("");
              setDialer("");
              setDownloadDialer("");
              setDefaultId("");
              setPort("");
              setTag("");
            }}
          >
            <option value="node">节点（完整配置）</option>
            <option value="outbound">出站</option>
            <option value="inbound">入站（VLESS / Hysteria2）</option>
          </select>
        </label>
        <label>
          已保存的来源节点
          <select
            aria-label="模板来源节点"
            value={sourceId}
            onChange={(event) => {
              void selectSource(event.target.value);
            }}
          >
            <option value="">请选择已保存的节点</option>
            {nodes.map((node) => (
              <option key={node.id} value={node.id}>
                {node.alias} ({node.id})
              </option>
            ))}
          </select>
        </label>
        {type !== "node" ? <label>
          已保存的来源 {type}
          <select
            aria-label={`模板来源 ${type}`}
            value={outboundId}
            onChange={(event) => {
              invalidate();
              setOutboundId(event.target.value);
              setDefaultId("");
              setDependency("");
              setDialer("");
              setDownloadDialer("");
            }}
          >
            <option value="">请选择已保存的 {type}</option>
            {(type === "inbound"
              ? source?.draft.document.inbounds
              : source?.draft.document.outbounds
            )
              ?.filter((row) => {
                if (type === "inbound") return ["vless", "hysteria2"].includes(row.protocol);
                if (protocols.includes(row.protocol)) return true;
                try { readVLESSUpstreamObjects(row as unknown as ProxyOutbound); return true; }
                catch { return false; }
              })
              .map((row, index) => (
                <option key={index} value={row.id}>
                  {row.id} · {row.tag} · {row.protocol}
                </option>
              ))}
          </select>
        </label>
        : null}
        {source ? (
          <p>
            来源草稿版本 {String(source.draft.draft_version)} ·{" "}
            {source.draft.updated_at}
          </p>
        ) : null}
        <label>
          模板名称
          <input
            aria-label="模板名称"
            value={name}
            onChange={(event) => {
              invalidate();
              setName(event.target.value);
            }}
          />
        </label>
        <div className="draft-actions">
          <button
            disabled={!!pending || !editable}
            onClick={() => {
              void store(false);
            }}
          >
            从已保存来源创建模板
          </button>
          <button
            disabled={!!pending || !editable || !view || view.type !== type}
            onClick={() => {
              void store(true);
            }}
          >
            从已保存来源更新当前版本
          </button>
        </div>
        <h3>创建并保存一个独立的 {view?.type ?? type}</h3>
        <label>
          已保存的目标节点
          <select
            aria-label="模板目标节点"
            value={targetId}
            onChange={(event) => {
              void selectTarget(event.target.value);
            }}
          >
            <option value="">请选择已保存的节点</option>
            {nodes.map((node) => (
              <option key={node.id} value={node.id}>
                {node.alias} ({node.id})
              </option>
            ))}
          </select>
        </label>
        {(view?.type ?? type) !== "node" ? <label>
          新 {view?.type ?? type} 标签
          <input
            aria-label="模板新标签"
            value={tag}
            onChange={(event) => {
              invalidate();
              setTag(event.target.value);
            }}
          />
        </label>
        : null}
        {(view?.type ?? type) === "node" ? <>
          <label>节点模板操作<select aria-label="节点模板操作" value={nodeAction} onChange={event => {invalidate(); setNodeAction(event.target.value as "instantiate" | "replace");}}>
            <option value="instantiate">在未配置的目标节点上创建</option>
            <option value="replace">替换目标节点的完整已保存配置</option>
          </select></label>
          <label>目标内核 API 地址<input aria-label="模板目标 API 地址" value={apiAddress} onChange={event => {invalidate(); setAPIAddress(event.target.value);}} /></label>
          {nodeAction === "instantiate" ? <p>目标须有空的已保存配置，没有已应用修订或绑定。内部 ID、标签与引用将保留。请在 Xray 页核对监听、上游地址和文件，再在客户端页关联已有用户。</p> : <p>完整替换模板中的入站、出站、内核和原始补丁。目标节点不能有任何绑定，包括已停用绑定。保留现有已应用修订和运行配置。请在 Xray 页核对并保存，在客户端页关联已有用户，再手动编译或下发。</p>}
        </> : null}
        {view?.type === "inbound" ? (
          <>
            <label>
              新入站端口
              <input
                aria-label="模板新端口"
                type="number"
                min="1"
                max="65535"
                value={port}
                onChange={(event) => {
                  invalidate();
                  setPort(event.target.value);
                }}
              />
            </label>
            <label>
              目标默认出站
              <select
                aria-label="模板目标默认出站"
                value={defaultId}
                onChange={(event) => {
                  invalidate();
                  setDefaultId(event.target.value);
                }}
              >
                <option value="">请选择</option>
                <option value="__none__">未指定映射</option>
                {targetOutbounds.map((row, index) => (
                  <option key={index} value={String(index)}>
                    {row.id} · {row.tag}
                  </option>
                ))}
              </select>
            </label>
          </>
        ) : null}
        {view?.type === "outbound" && view.references.dependency_required ? (
          <label>
            目标依赖出站
            <select
              aria-label="模板目标依赖"
              value={dependency}
              onChange={(event) => {
                invalidate();
                setDependency(event.target.value);
              }}
            >
              <option value="">请选择目标 ID</option>
              {targetOutbounds.map((row, index) => (
                <option key={index} value={row.id}>
                  {row.id} · {row.tag}
                </option>
              ))}
            </select>
          </label>
        ) : (
          (view?.type ?? type) !== "node" ? <p>模板中未指定依赖，保持为空。</p> : null
        )}
        {view && view.type !== "node" && view.references.dialer_proxy_required ? (
          <label>
            目标拨号代理出站
            <select
              aria-label="模板目标拨号代理"
              value={dialer}
              onChange={(event) => {
                invalidate();
                setDialer(event.target.value);
              }}
            >
              <option value="">请单独选择目标 ID</option>
              {targetOutbounds.map((row, index) => (
                <option key={index} value={row.id}>
                  {row.id} · {row.tag}
                </option>
              ))}
            </select>
          </label>
        ) : (
          (view?.type ?? type) !== "node" ? <p>模板中未指定拨号代理，保持为空。</p> : null
        )}
        {view?.type === "outbound" && view.references.download_dialer_proxy_required ? (
          <label>
            目标下载拨号代理出站
            <select
              aria-label="模板目标下载拨号代理"
              value={downloadDialer}
              onChange={(event) => {
                invalidate();
                setDownloadDialer(event.target.value);
              }}
            >
              <option value="">请单独选择目标 ID</option>
              {targetOutbounds.map((row, index) => (
                <option key={index} value={row.id}>
                  {row.id} · {row.tag}
                </option>
              ))}
            </select>
          </label>
        ) : view?.type === "outbound" ? <p>模板中未指定下载拨号代理，保持为空。</p> : null}
        <p className="muted">
          此操作在中心保存一份独立配置，尚未下发。排序可能改变隐含的默认出站，请在原工作区为目标入站明确选择路由。
        </p>
        {view?.type === "inbound" ? (
          <p>
            完整配置包含环境设置和密钥，不复制来源成员。请在客户端页绑定已有用户，再编译。
          </p>
        ) : null}
        <button
          disabled={
            !!pending ||
            !view ||
            !target ||
            (view.type === "node" ? !apiAddress : !tag) ||
            (view.type === "outbound" &&
              view.references.dependency_required &&
              !dependency) ||
            (view.type === "inbound" &&
              (!defaultId ||
                !port ||
                !Number.isInteger(Number(port)) ||
                Number(port) < 1 ||
                Number(port) > 65535)) ||
            (view.type !== "node" && view.references.dialer_proxy_required && !dialer) ||
            (view.type === "outbound" && view.references.download_dialer_proxy_required && !downloadDialer)
          }
          onClick={() => {
            if (view?.type === "node" && nodeAction === "replace") {
              invalidate();
              setConfirmReplace(true);
            } else void instantiate();
          }}
        >
          {view?.type === "node" && nodeAction === "replace" ? "核对完整替换" : `从模板创建并保存 ${view?.type ?? type}`}
        </button>
        {confirmReplace && view?.type === "node" && target ? <div role="dialog" aria-label="替换完整已保存配置">
          <p>模板 {view.name} ({view.id}），版本 {String(view.version)} → 目标 {nodes.find(node => node.id === targetId)?.alias} ({targetId}），已读取草稿版本 {String(target.draft.draft_version)}.</p>
          <p>替换全部入站、出站、内核和原始补丁。目标内核 API 地址： {apiAddress}。目标不能有绑定。中心保存后保留现有已应用版本与运行配置，需另行下发。</p>
          <button onClick={() => {void instantiate();}}>确认完整替换并保存</button>
          <button onClick={() => invalidate()}>取消替换</button>
        </div> : null}
        <button
          onClick={() => {
            invalidate();
            setDefaultId("");
            setAPIAddress("");
            setDependency("");
            setDialer("");
            setDownloadDialer("");
          }}
        >
          取消待执行的模板操作
        </button>
        {saved ? (
          <p role="status">
            中心已保存草稿： {saved.type === "node" ? `节点配置草稿版本 ${String(saved.draft.draft_version)}` : (saved.inbound_id ?? saved.outbound_id)}，目标 {saved.draft.node_id}，模板 {saved.template_id} 版本 {String(saved.template_version)}。编译与运行情况需单独核对。{" "}
            <Link to={`/nodes/${encodeURIComponent(saved.draft.node_id)}/xray`}>
              打开目标草稿，编辑、保存或编译
            </Link>
            {saved.type === "node" || saved.inbound_id ? (
              <>
                {" "}
                · <Link to="/clients">前往客户端页关联已有用户</Link>
              </>
            ) : null}
          </p>
        ) : null}
      </section>
    </>
  );
}
