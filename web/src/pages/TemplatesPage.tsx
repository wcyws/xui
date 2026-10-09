import { Fragment, useEffect, useRef, useState } from "react";
import { Link } from "react-router-dom";
import {
  useApiClient,
  type ApiClient,
  type ApiError,
  type DraftView,
  type NodeSummary,
} from "../api";
import type { TemplateView, TemplateInstantiateResult } from "../api/types";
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
  const [outboundId, setOutboundId] = useState("");
  const [targetId, setTargetId] = useState("");
  const [target, setTarget] = useState<DraftView | null>(null);
  const [name, setName] = useState("");
  const [tag, setTag] = useState("");
  const [dependency, setDependency] = useState("");
  const [dialer, setDialer] = useState("");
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
    setDependency("");
    setDialer("");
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
    setDependency("");
    setDialer("");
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
    setDependency("");
    setDialer("");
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
    setDependency("");
    setDialer("");
    if (!id) return;
    setPending("Reading current template");
    const result = await client.getTemplate(id);
    if (!current(token)) return;
    if (result.ok) {
      setView(result.value);
      setName(result.value.name);
    } else setError(result.error);
    setPending("");
  }
  async function store(update: boolean) {
    if (!source || !outboundId) return;
    const token = invalidate();
    setPending(
      update ? "Updating current template version" : "Creating template",
    );
    const input = {
      type: "outbound" as const,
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
      setDependency("");
      setDialer("");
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
    const token = invalidate();
    setPending("Instantiating and saving one outbound");
    const result = await client.instantiateTemplate(view.id, {
      target_node_id: targetId,
      tag,
      dependency_outbound_id: dependency,
      dialer_proxy_outbound_id: dialer,
    });
    if (!current(token)) return;
    if (result.ok) {
      setSaved(result.value);
      setTarget({ ...target, draft: result.value.draft });
    } else setError(result.error);
    setPending("");
  }
  const editable = !!source && !!outboundId && !!name;
  return (
    <>
      <PageHeader
        title="Templates"
        subtitle="Independent snapshots of saved Freedom, Blackhole, SOCKS5, HTTP, Hysteria2 and WireGuard outbounds."
      />
      <section
        className="panel templates-workspace"
        aria-label="Saved outbound templates"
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
                {row.name} · {row.protocol} · v{String(row.version)} ({row.id})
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
              <dt>Protocol</dt>
              <dd>{view.protocol}</dd>
              <dt>Saved source</dt>
              <dd>
                {view.source.node_id} / {view.source.outbound_id}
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
        <label>
          Saved source outbound
          <select
            aria-label="Template source outbound"
            value={outboundId}
            onChange={(event) => {
              invalidate();
              setOutboundId(event.target.value);
              setDependency("");
              setDialer("");
            }}
          >
            <option value="">Select a saved outbound</option>
            {source?.draft.document.outbounds
              .filter((row) => protocols.includes(row.protocol))
              .map((row, index) => (
                <option key={index} value={row.id}>
                  {row.id} · {row.tag} · {row.protocol}
                </option>
              ))}
          </select>
        </label>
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
            disabled={!!pending || !editable || !view}
            onClick={() => {
              void store(true);
            }}
          >
            Update current version from saved source
          </button>
        </div>
        <h3>Explicitly instantiate and save one outbound</h3>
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
        <label>
          New outbound tag
          <input
            aria-label="Template new tag"
            value={tag}
            onChange={(event) => {
              invalidate();
              setTag(event.target.value);
            }}
          />
        </label>
        {view?.references.dependency_required ? (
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
          <p>Dependency: absent in the template; kept empty.</p>
        )}
        {view?.references.dialer_proxy_required ? (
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
          <p>Dialer proxy: absent in the template; kept empty.</p>
        )}
        <p className="muted">
          Instantiation saves one independent outbound centrally. It does not
          Push. Canonical sorting may change the implicit default outbound;
          choose a target inbound route explicitly in the original workspace.
        </p>
        <button
          disabled={
            !!pending ||
            !view ||
            !target ||
            !tag ||
            (view.references.dependency_required && !dependency) ||
            (view.references.dialer_proxy_required && !dialer)
          }
          onClick={() => {
            void instantiate();
          }}
        >
          Instantiate and save outbound
        </button>
        <button
          onClick={() => {
            invalidate();
            setDependency("");
            setDialer("");
          }}
        >
          Cancel pending template action
        </button>
        {saved ? (
          <p role="status">
            Central Draft saved: {saved.outbound_id}, template version{" "}
            {String(saved.template_version)}. Compile and running state are
            separate.{" "}
            <Link to={`/nodes/${encodeURIComponent(saved.draft.node_id)}/xray`}>
              Open target saved Draft to edit, Save or Compile
            </Link>
          </p>
        ) : null}
      </section>
    </>
  );
}
