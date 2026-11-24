import { useEffect, useRef, useState } from 'react';
import { useApiClient, type ApiError, type RevisionSummary } from '../../api';
import { ErrorBlock, Spinner } from '../../components';

export function DraftRevisionsPanel({ nodeId, disabled, onRestore }: {
  nodeId: string;
  disabled: boolean;
  onRestore: (revisionId: string) => Promise<boolean>;
}) {
  const client = useApiClient();
  const [revisions, setRevisions] = useState<RevisionSummary[] | null>(null);
  const [revisionId, setRevisionId] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const [confirming, setConfirming] = useState(false);
  const active = useRef(false);
  useEffect(() => {
    active.current = true;
    return () => { active.current = false; };
  }, []);

  async function load() {
    setLoading(true);
    setError(null);
    const result = await client.listRevisions(nodeId);
    if (!active.current) return;
    if (result.ok) setRevisions(result.value);
    else setError(result.error);
    setLoading(false);
  }
  async function confirm() {
    const saved = await onRestore(revisionId);
    if (active.current && saved) setConfirming(false);
  }
  const busy = disabled || loading;
  return <section aria-label="草稿修订历史">
    <h3>草稿历史</h3>
    <p className="muted">历史记录可能包含从未应用的配置。请选择要恢复配置文档的修订版本。</p>
    <button type="button" disabled={busy || confirming} onClick={load}>读取修订历史</button>
    {loading ? <Spinner label="正在读取修订历史…" /> : null}
    {error ? <ErrorBlock error={error} title="修订历史读取失败" /> : null}
    {revisions ? <>
      {revisions.length === 0 ? <p>暂无修订版本。</p> : null}
      <label>历史修订
        <select aria-label="历史修订" value={revisionId} disabled={busy || confirming}
          onChange={(event) => setRevisionId(event.target.value)}>
          <option value="">请选择修订版本</option>
          {revisions.map((revision) => <option key={revision.revision_id} value={revision.revision_id}>
            {revision.revision_id} · 节点 {revision.node_id} · 草稿 {String(revision.draft_version)} · {revision.created_at}
          </option>)}
        </select>
      </label>
      <button type="button" disabled={busy || !revisionId || confirming} onClick={() => setConfirming(true)}>恢复所选配置文档</button>
    </> : null}
    {confirming ? <div role="dialog" aria-label="确认恢复配置文档">
      <p>恢复修订版本 <span className="mono">{revisionId}</span> 到节点 <span className="mono">{nodeId}</span>?</p>
      <p>此操作将替换中心保存的配置文档及本地入站、出站、内核和 raw_patch 文本，保留客户端及绑定。恢复后需手动下发，编译仍可能失败。</p>
      <button type="button" disabled={busy} onClick={confirm}>确认恢复</button>
      <button type="button" disabled={busy} onClick={() => setConfirming(false)}>取消恢复</button>
    </div> : null}
  </section>;
}
