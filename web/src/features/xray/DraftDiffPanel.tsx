import { stringify } from 'lossless-json';
import type { DraftDiff, DraftChange, DraftBusinessChange } from '../../api';

const valueText = (change: DraftChange, side: 'before' | 'after') =>
  Object.hasOwn(change, side) ? stringify(change[side], null, 2) ?? 'null' : 'missing';

function Changes({ changes, business }: { changes: DraftChange[] | DraftBusinessChange[]; business?: boolean }) {
  return changes.length === 0 ? <p>此层没有变化。</p> : <ol>
    {changes.map((change, index) => <li key={index}>
      <p className="mono">
        {change.operation}{business && 'section' in change ? ` · ${change.section}${change.object_id ? ` · ${change.object_id}` : ''}` : ''}
        {' · '}{change.path || '(root)'}
      </p>
      <dl>
        <dt>变更前（已应用）</dt><dd><pre className="draft-json">{valueText(change, 'before')}</pre></dd>
        <dt>变更后（已保存）</dt><dd><pre className="draft-json">{valueText(change, 'after')}</pre></dd>
      </dl>
    </li>)}
  </ol>;
}

export function DraftDiffPanel({ diff }: { diff: DraftDiff }) {
  return <section aria-label="比较已保存草稿">
    <h3>比较已保存草稿</h3>
    <p className="muted">比较本次后端读取的已应用版本和已保存配置。本地修改不参与，节点当前运行情况需单独核对。</p>
    <dl className="kv" aria-label="比较来源">
      <dt>当前保存的节点 ID</dt><dd className="mono">{diff.current.node_id}</dd>
      <dt>当前保存的草稿版本</dt><dd>{String(diff.current.draft_version)}</dd>
      <dt>当前草稿更新时间</dt><dd>{diff.current.updated_at}</dd>
      {diff.applied ? <>
        <dt>已应用节点 ID</dt><dd className="mono">{diff.applied.node_id}</dd>
        <dt>已应用修订 ID</dt><dd className="mono">{diff.applied.revision_id}</dd>
        <dt>已应用草稿版本</dt><dd>{String(diff.applied.draft_version)}</dd>
        <dt>已应用版本创建时间</dt><dd>{diff.applied.created_at}</dd>
      </> : null}
    </dl>
    {diff.status === 'no_applied_revision' ? <p role="status">中心尚未确认任何已应用版本，暂时无法比较。</p> : <>
      <p role="status">{diff.changed ? '已保存配置与最近确认应用的版本不同。' : '已保存输入和最终 JSON 均无差异。'}</p>
      <section aria-label="配置变更"><h4>配置变更</h4><Changes changes={diff.business_changes} business /></section>
      <section aria-label="最终 JSON 变更"><h4>最终 JSON 变更</h4><Changes changes={diff.json_changes} /></section>
    </>}
  </section>;
}
