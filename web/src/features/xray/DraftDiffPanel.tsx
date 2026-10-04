import { stringify } from 'lossless-json';
import type { DraftDiff, DraftChange, DraftBusinessChange } from '../../api';

const valueText = (change: DraftChange, side: 'before' | 'after') =>
  Object.hasOwn(change, side) ? stringify(change[side], null, 2) ?? 'null' : 'missing';

function Changes({ changes, business }: { changes: DraftChange[] | DraftBusinessChange[]; business?: boolean }) {
  return changes.length === 0 ? <p>No changes in this layer.</p> : <ol>
    {changes.map((change, index) => <li key={index}>
      <p className="mono">
        {change.operation}{business && 'section' in change ? ` · ${change.section}${change.object_id ? ` · ${change.object_id}` : ''}` : ''}
        {' · '}{change.path || '(root)'}
      </p>
      <dl>
        <dt>Before (applied)</dt><dd><pre className="draft-json">{valueText(change, 'before')}</pre></dd>
        <dt>After (saved)</dt><dd><pre className="draft-json">{valueText(change, 'after')}</pre></dd>
      </dl>
    </li>)}
  </ol>;
}

export function DraftDiffPanel({ diff }: { diff: DraftDiff }) {
  return <section aria-label="Saved Draft comparison">
    <h3>Saved Draft comparison</h3>
    <p className="muted">Applied → saved backend input for this request. Unsaved text is excluded. Central confirmation does not prove the live Node state.</p>
    <dl className="kv" aria-label="Comparison sources">
      <dt>Current saved node_id</dt><dd className="mono">{diff.current.node_id}</dd>
      <dt>Current saved draft_version</dt><dd>{String(diff.current.draft_version)}</dd>
      <dt>Current saved updated_at</dt><dd>{diff.current.updated_at}</dd>
      {diff.applied ? <>
        <dt>Applied node_id</dt><dd className="mono">{diff.applied.node_id}</dd>
        <dt>Applied revision_id</dt><dd className="mono">{diff.applied.revision_id}</dd>
        <dt>Applied draft_version</dt><dd>{String(diff.applied.draft_version)}</dd>
        <dt>Applied created_at</dt><dd>{diff.applied.created_at}</dd>
      </> : null}
    </dl>
    {diff.status === 'no_applied_revision' ? <p role="status">No centrally confirmed applied revision; cannot compare.</p> : <>
      <p role="status">{diff.changed ? 'Saved input differs from the last confirmed applied revision.' : 'No differences in saved input or final JSON.'}</p>
      <section aria-label="Business changes"><h4>Business changes</h4><Changes changes={diff.business_changes} business /></section>
      <section aria-label="Final JSON changes"><h4>Final JSON changes</h4><Changes changes={diff.json_changes} /></section>
    </>}
  </section>;
}
