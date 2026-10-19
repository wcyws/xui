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
    setPending("Reading saved nodes and templates");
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
    setPending("Reading saved source Draft");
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
    setPending("Reading saved target Draft");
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
    setPending("Reading current template");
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
      update ? "Updating current template version" : "Creating template",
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
        `Template saved at version ${String(result.value.version)}. Existing instances remain independent.`,
      );
    } else setError(result.error);
    setPending("");
  }
  async function remove() {
    const token = invalidate();
    setPending("Deleting template definition");
    const result = await client.deleteTemplate(selected);
    if (!current(token)) return;
    if (result.ok) {
      setTemplates((rows) =>
        rows.filter((row) => row.id !== result.value.template_id),
      );
      setSelected("");
      setView(null);
      setNotice(
        "Template definition deleted. Existing instances remain in their saved Drafts.",
      );
    } else setError(result.error);
    setPending("");
  }
  async function instantiate() {
    if (!view || !target) return;
    if (view.type === "node" && nodeAction === "replace" && !confirmReplace) return;
    const token = invalidate();
    setPending(view.type === "node" ? "Instantiating and saving node configuration" : `Instantiating and saving one ${view.type}`);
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
                : target.draft.document.outbounds[Number(defaultId)].id,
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
        title="Templates"
        subtitle="Independent complete saved node configurations, VLESS/Hysteria2 inbound configurations and Freedom, Blackhole, SOCKS5, HTTP, Hysteria2, WireGuard and ordinary VLESS outbounds."
      />
      <section
        className="panel templates-workspace"
        aria-label="Saved configuration templates"
      >
        <p>
          Creating and updating use the backend saved source, never unsaved
          browser edits. Updating or deleting a template does not change
          existing instances.
        </p>
        <p className="muted">
          Reading a source or target Draft can initialize an empty central saved
          Draft. If the later identity read fails, that independent
          initialization remains. Template commands require saved rows and do
          not initialize them.
        </p>
        <button
          onClick={() => {
            void reload();
          }}
        >
          Reload templates and saved nodes
        </button>
        {pending ? <Spinner label={`${pending}…`} /> : null}
        {error ? (
          <>
            <ErrorBlock error={error} title="Template operation failed" />
            <p role="alert">
              {error.code} · {error.requestId}
            </p>
          </>
        ) : null}
        {notice ? <p role="status">{notice}</p> : null}
        <label>
          Current template
          <select
            aria-label="Current template"
            value={selected}
            onChange={(event) => {
              void selectTemplate(event.target.value);
            }}
          >
            <option value="">Select a saved template</option>
            {templates.map((row) => (
              <option key={row.id} value={row.id}>
                {row.name} · {row.type} · {row.type === "node" ? `${String(row.counts.inbounds)} inbounds / ${String(row.counts.outbounds)} outbounds` : row.protocol} · v
                {String(row.version)} ({row.id})
              </option>
            ))}
          </select>
        </label>
        {templates.length === 0 && !pending ? <p>No saved templates.</p> : null}
        {view ? (
          <section aria-label="Template preview">
            <h3>{view.name}</h3>
            <dl className="kv">
              <dt>Template ID</dt>
              <dd>{view.id}</dd>
              <dt>Current version</dt>
              <dd>{String(view.version)}</dd>
              <dt>Type</dt>
              <dd>{view.type}</dd>
              {view.type === "node" ? <><dt>Inbounds</dt><dd>{String(view.counts.inbounds)}</dd><dt>Outbounds</dt><dd>{String(view.counts.outbounds)}</dd></> : <><dt>Protocol</dt><dd>{view.protocol}</dd></>}
              <dt>Saved source</dt>
              <dd>
                {view.source.node_id}{view.type === "node" ? "" : " / "}
                {view.type === "node" ? null : view.type === "inbound"
                  ? view.source.inbound_id
                  : view.source.outbound_id}
              </dd>
              <dt>Source Draft version</dt>
              <dd>{String(view.source.draft_version)}</dd>
              <dt>Source saved at</dt>
              <dd>{view.source.saved_at}</dd>
              <dt>Created at</dt>
              <dd>{view.created_at}</dd>
              <dt>Updated at</dt>
              <dd>{view.updated_at}</dd>
              {view.environment.map((item, index) => (
                <Fragment key={index}>
                  <dt>{item.name}</dt>
                  <dd>{item.value}</dd>
                </Fragment>
              ))}
            </dl>
            <p>
              Sensitive values are hidden. Stored authentication and settings
              are reused in full. Addresses, interfaces and certificate/key
              files must fit the target; files and networks are not checked or
              deployed.
            </p>
            <button
              onClick={() => {
                invalidate();
                setConfirmDelete(true);
              }}
            >
              Delete template definition
            </button>
            {confirmDelete ? (
              <div role="dialog" aria-label="Delete template definition">
                <p>
                  Delete this definition? Existing instances remain independent.
                </p>
                <button
                  onClick={() => {
                    void remove();
                  }}
                >
                  Confirm delete definition
                </button>
                <button onClick={() => invalidate()}>Cancel delete</button>
              </div>
            ) : null}
          </section>
        ) : null}
        <h3>Create or explicitly update from a saved source</h3>
        <label>
          Template type
          <select
            aria-label="Template type"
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
            <option value="node">Node (complete saved configuration)</option>
            <option value="outbound">Outbound</option>
            <option value="inbound">Inbound (VLESS / Hysteria2)</option>
          </select>
        </label>
        <label>
          Saved source Node
          <select
            aria-label="Template source Node"
            value={sourceId}
            onChange={(event) => {
              void selectSource(event.target.value);
            }}
          >
            <option value="">Select a saved Node</option>
            {nodes.map((node) => (
              <option key={node.id} value={node.id}>
                {node.alias} ({node.id})
              </option>
            ))}
          </select>
        </label>
        {type !== "node" ? <label>
          Saved source {type}
          <select
            aria-label={`Template source ${type}`}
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
            <option value="">Select a saved {type}</option>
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
            Source saved Draft version {String(source.draft.draft_version)} ·{" "}
            {source.draft.updated_at}
          </p>
        ) : null}
        <label>
          Template name
          <input
            aria-label="Template name"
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
            Create template from saved source
          </button>
          <button
            disabled={!!pending || !editable || !view || view.type !== type}
            onClick={() => {
              void store(true);
            }}
          >
            Update current version from saved source
          </button>
        </div>
        <h3>Explicitly instantiate and save one {view?.type ?? type}</h3>
        <label>
          Saved target Node
          <select
            aria-label="Template target Node"
            value={targetId}
            onChange={(event) => {
              void selectTarget(event.target.value);
            }}
          >
            <option value="">Select a saved Node</option>
            {nodes.map((node) => (
              <option key={node.id} value={node.id}>
                {node.alias} ({node.id})
              </option>
            ))}
          </select>
        </label>
        {(view?.type ?? type) !== "node" ? <label>
          New {view?.type ?? type} tag
          <input
            aria-label="Template new tag"
            value={tag}
            onChange={(event) => {
              invalidate();
              setTag(event.target.value);
            }}
          />
        </label>
        : null}
        {(view?.type ?? type) === "node" ? <>
          <label>Node template action<select aria-label="Node template action" value={nodeAction} onChange={event => {invalidate(); setNodeAction(event.target.value as "instantiate" | "replace");}}>
            <option value="instantiate">Instantiate into an unconfigured target</option>
            <option value="replace">Replace the complete saved target configuration</option>
          </select></label>
          <label>Target Core APIAddress<input aria-label="Template target APIAddress" value={apiAddress} onChange={event => {invalidate(); setAPIAddress(event.target.value);}} /></label>
          {nodeAction === "instantiate" ? <p>The target must have an empty saved configuration, no applied revision and no bindings. Internal IDs, tags and references are kept. Check listeners, upstream addresses and files in Xray; associate existing users in Clients.</p> : <p>Replace Inbounds, Outbounds, Core and RawPatch from this complete template. All target bindings must be absent, including disabled bindings. The existing applied revision and running configuration stay unchanged. Check and Save in Xray, associate existing users in Clients, then explicitly Compile or Push.</p>}
        </> : null}
        {view?.type === "inbound" ? (
          <>
            <label>
              New inbound port
              <input
                aria-label="Template new port"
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
              Target default outbound
              <select
                aria-label="Template target default"
                value={defaultId}
                onChange={(event) => {
                  invalidate();
                  setDefaultId(event.target.value);
                }}
              >
                <option value="">Select explicitly</option>
                <option value="__none__">No explicit mapping</option>
                {target?.draft.document.outbounds.map((row, index) => (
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
            Target dependency outbound
            <select
              aria-label="Template target dependency"
              value={dependency}
              onChange={(event) => {
                invalidate();
                setDependency(event.target.value);
              }}
            >
              <option value="">Select a target ID explicitly</option>
              {target?.draft.document.outbounds.map((row, index) => (
                <option key={index} value={row.id}>
                  {row.id} · {row.tag}
                </option>
              ))}
            </select>
          </label>
        ) : (
          (view?.type ?? type) !== "node" ? <p>Dependency: absent in the template; kept empty.</p> : null
        )}
        {view && view.type !== "node" && view.references.dialer_proxy_required ? (
          <label>
            Target dialer proxy outbound
            <select
              aria-label="Template target dialer"
              value={dialer}
              onChange={(event) => {
                invalidate();
                setDialer(event.target.value);
              }}
            >
              <option value="">Select a target ID independently</option>
              {target?.draft.document.outbounds.map((row, index) => (
                <option key={index} value={row.id}>
                  {row.id} · {row.tag}
                </option>
              ))}
            </select>
          </label>
        ) : (
          (view?.type ?? type) !== "node" ? <p>Dialer proxy: absent in the template; kept empty.</p> : null
        )}
        {view?.type === "outbound" && view.references.download_dialer_proxy_required ? (
          <label>
            Target download dialer proxy outbound
            <select
              aria-label="Template target download dialer"
              value={downloadDialer}
              onChange={(event) => {
                invalidate();
                setDownloadDialer(event.target.value);
              }}
            >
              <option value="">Select a target ID independently</option>
              {target?.draft.document.outbounds.map((row, index) => (
                <option key={index} value={row.id}>
                  {row.id} · {row.tag}
                </option>
              ))}
            </select>
          </label>
        ) : view?.type === "outbound" ? <p>Download dialer proxy: absent in the template; kept empty.</p> : null}
        <p className="muted">
          Instantiation saves one independent configuration centrally. It does
          not Push. Canonical sorting may change the implicit default outbound;
          choose a target inbound route explicitly in the original workspace.
        </p>
        {view?.type === "inbound" ? (
          <p>
            Complete configuration includes environment settings and secrets. No
            source members are copied. Associate existing users explicitly in
            Clients before Compile.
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
          {view?.type === "node" && nodeAction === "replace" ? "Review complete replacement" : `Instantiate and save ${view?.type ?? type}`}
        </button>
        {confirmReplace && view?.type === "node" && target ? <div role="dialog" aria-label="Replace complete saved configuration">
          <p>Template {view.name} ({view.id}), version {String(view.version)} → target {nodes.find(node => node.id === targetId)?.alias} ({targetId}), read Draft version {String(target.draft.draft_version)}.</p>
          <p>Replace all Inbounds, Outbounds, Core and RawPatch. Target Core APIAddress: {apiAddress}. All bindings must be absent. Keep the existing applied revision and running configuration; saving centrally does not apply it.</p>
          <button onClick={() => {void instantiate();}}>Confirm complete replacement and save</button>
          <button onClick={() => invalidate()}>Cancel replacement</button>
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
          Cancel pending template action
        </button>
        {saved ? (
          <p role="status">
            Central Draft saved: {saved.type === "node" ? `node configuration at Draft version ${String(saved.draft.draft_version)}` : (saved.inbound_id ?? saved.outbound_id)},
            target {saved.draft.node_id}, template {saved.template_id} version {String(saved.template_version)}. Compile and
            running state are separate.{" "}
            <Link to={`/nodes/${encodeURIComponent(saved.draft.node_id)}/xray`}>
              Open target saved Draft to edit, Save or Compile
            </Link>
            {saved.type === "node" || saved.inbound_id ? (
              <>
                {" "}
                · <Link to="/clients">Associate existing users in Clients</Link>
              </>
            ) : null}
          </p>
        ) : null}
      </section>
    </>
  );
}
