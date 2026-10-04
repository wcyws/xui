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
  return <section aria-label="Draft revision history">
    <h3>Draft history</h3>
    <p className="muted">Saved history can include prepared configurations that were never applied. Select a specific revision to restore its Document.</p>
    <button type="button" disabled={busy || confirming} onClick={load}>Load revision history</button>
    {loading ? <Spinner label="Loading revision history…" /> : null}
    {error ? <ErrorBlock error={error} title="Revision history failed" /> : null}
    {revisions ? <>
      {revisions.length === 0 ? <p>No saved revisions.</p> : null}
      <label>Historical revision
        <select aria-label="Historical revision" value={revisionId} disabled={busy || confirming}
          onChange={(event) => setRevisionId(event.target.value)}>
          <option value="">Select a revision</option>
          {revisions.map((revision) => <option key={revision.revision_id} value={revision.revision_id}>
            {revision.revision_id} · Node {revision.node_id} · Draft {String(revision.draft_version)} · {revision.created_at}
          </option>)}
        </select>
      </label>
      <button type="button" disabled={busy || !revisionId || confirming} onClick={() => setConfirming(true)}>Restore selected Document</button>
    </> : null}
    {confirming ? <div role="dialog" aria-label="Confirm Document restore">
      <p>Restore revision <span className="mono">{revisionId}</span> on Node <span className="mono">{nodeId}</span>?</p>
      <p>This replaces the central saved Document and your local inbounds, outbounds, core and raw_patch text. Current clients and bindings stay current. Saving does not apply to the node; explicit Push is still required and compilation may fail.</p>
      <button type="button" disabled={busy} onClick={confirm}>Confirm restore</button>
      <button type="button" disabled={busy} onClick={() => setConfirming(false)}>Cancel restore</button>
    </div> : null}
  </section>;
}
