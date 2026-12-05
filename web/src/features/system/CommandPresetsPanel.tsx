import { useEffect, useImperativeHandle, useRef, useState, type Ref } from 'react';
import { useApiClient, type ApiClient, type ApiError, type Result } from '../../api';
import type { CommandPreset, CommandPresetInput } from '../../api/types';
import { NodeFormModal } from '../nodes/NodeFormModal';
import { ErrorBlock, Spinner } from '../../components';

type Scope = {
  client: ApiClient;
  generation: number;
  mounted: boolean;
  writing: boolean;
};

type Draft = CommandPresetInput & { id?: string };
type DeleteReview = { preset: CommandPreset };

export interface CommandPresetDeleteReviewControl {
  cancelDeleteReview: () => void;
}

type Library = {
  scope: Scope;
  loading: boolean;
  rows: CommandPreset[] | null;
  readError: ApiError | null;
  writeError: ApiError | null;
  notice: string;
  pending: boolean;
  selectedId: string | null;
  draft: Draft | null;
  deleting: DeleteReview | null;
};

function empty(scope: Scope): Library {
  return {
    scope, loading: true, rows: null, readError: null, writeError: null, notice: '',
    pending: scope.writing, selectedId: null, draft: null, deleting: null,
  };
}

export function CommandPresetsPanel({ onLoad, onDeleteReview, deleteReviewRef }: {
  onLoad?: (command: string) => void;
  onDeleteReview?: () => void;
  deleteReviewRef?: Ref<CommandPresetDeleteReviewControl>;
}) {
  const client = useApiClient();
  const current = useRef<Scope>({ client, generation: 0, mounted: true, writing: false });
  if (current.current.client !== client) {
    current.current = { client, generation: 0, mounted: true, writing: false };
  }
  const scope = current.current;
  const [stored, setLibrary] = useState(() => empty(scope));
  const library = stored.scope === scope ? stored : empty(scope);
  const generation = scope.generation;
  const active = (expected: number) => current.current === scope && scope.mounted && scope.generation === expected;
  const currentDeleteReview = useRef<DeleteReview | null>(null);
  const cancelDeleteReview = (review: DeleteReview) => {
    if (!active(generation) || currentDeleteReview.current !== review) return;
    currentDeleteReview.current = null;
    setLibrary(state => state.deleting === review ? { ...state, deleting: null } : state);
  };
  useImperativeHandle(deleteReviewRef, () => ({
    cancelDeleteReview: () => {
      if (currentDeleteReview.current) cancelDeleteReview(currentDeleteReview.current);
    },
  }));

  const read = async (notice = '') => {
    const version = ++scope.generation;
    currentDeleteReview.current = null;
    setLibrary({ ...empty(scope), notice });
    const result = await client.listCommandPresets();
    if (!active(version)) return;
    setLibrary(state => ({
      ...state, loading: false, rows: result.ok ? result.value : null,
      readError: result.ok ? null : result.error,
    }));
  };

  useEffect(() => {
    scope.mounted = true;
    void read();
    return () => { scope.mounted = false; };
  }, [scope]);

  const write = async (request: () => Promise<Result<unknown>>, notice: string) => {
    if (!active(generation) || scope.writing) return;
    scope.writing = true;
    setLibrary(state => ({ ...state, pending: true, writeError: null, notice: '' }));
    const result = await request();
    scope.writing = false;
    if (current.current !== scope || !scope.mounted) return;
    if (!active(generation)) {
      setLibrary(state => ({ ...state, pending: false }));
      return;
    }
    if (result.ok) {
      void read(notice);
    } else {
      setLibrary(state => ({ ...state, pending: false, writeError: result.error }));
    }
  };

  const { rows, draft, deleting, loading, pending } = library;
  const selected = rows?.find(row => row.id === library.selectedId);
  const locked = loading || pending || deleting !== null;
  const changeDraft = (patch: Partial<CommandPresetInput>) => {
    setLibrary(state => state.draft ? { ...state, draft: { ...state.draft, ...patch } } : state);
  };
  const save = () => {
    if (!draft || locked) return;
    const input = { name: draft.name, command: draft.command };
    const id = draft.id;
    void write(() => id === undefined ? client.createCommandPreset(input) : client.updateCommandPreset(id, input),
      id === undefined ? '快捷命令已保存' : '快捷命令已更新');
  };
  const load = () => {
    if (selected && !locked && !scope.writing && active(generation)) onLoad?.(selected.command);
  };

  return <section className="panel command-presets" aria-labelledby="command-presets-title">
    <h2 id="command-presets-title">自存快捷命令</h2>
    <button type="button" onClick={() => { if (active(generation)) void read(); }}>重新读取快捷命令</button>
    <button type="button" disabled={locked} onClick={() => setLibrary(state => ({ ...state, draft: { name: '', command: '' } }))}>新建快捷命令</button>
    {loading ? <Spinner label="正在读取快捷命令…" /> : null}
    {library.readError ? <ErrorBlock title="无法读取快捷命令" error={library.readError} /> : null}
    {library.writeError && !draft ? <>
      <ErrorBlock title="未确认快捷命令变更" error={library.writeError} />
      <p>可以重新读取已存记录，核对当前状态后再决定下一步。</p>
    </> : null}
    {library.notice ? <p role="status">{library.notice}</p> : null}

    {rows?.length === 0 ? <p>还没有已存快捷命令。</p> : null}
    {rows?.length ? <ul>
      {rows.map(row => <li key={row.id}>
        <label>
          <input type="radio" name="command-preset" checked={selected === row} disabled={locked}
            onChange={() => setLibrary(state => ({ ...state, selectedId: row.id }))} />
          <span style={{ whiteSpace: 'pre-wrap' }}>{row.name}</span>
        </label>
        <pre style={{ whiteSpace: 'pre-wrap', overflowWrap: 'anywhere' }}>{row.command}</pre>
      </li>)}
    </ul> : null}
    <button type="button" disabled={locked || !selected || !onLoad} onClick={load}>载入编辑框</button>
    <button type="button" disabled={locked || !selected} onClick={() => {
      if (selected) setLibrary(state => ({ ...state, draft: { id: selected.id, name: selected.name, command: selected.command } }));
    }}>编辑快捷命令</button>
    <button type="button" disabled={locked || !selected} onClick={() => {
      if (!selected || locked || scope.writing || currentDeleteReview.current || !active(generation)) return;
      const review = { preset: selected };
      currentDeleteReview.current = review;
      onDeleteReview?.();
      setLibrary(state => ({ ...state, deleting: review }));
    }}>删除快捷命令</button>

    {draft ? <NodeFormModal open title={draft.id === undefined ? '新建快捷命令' : '编辑快捷命令'} headingId="command-preset-title"
      submitting={pending} onCancel={() => setLibrary(state => ({ ...state, draft: null, writeError: null }))}
      save={<button type="button" className="button-primary" disabled={locked} onClick={save}>{draft.id === undefined ? '保存快捷命令' : '更新快捷命令'}</button>}>
      {library.writeError && <><ErrorBlock title="未确认快捷命令变更" error={library.writeError} />
        <p>可以取消编辑并重新读取已存记录，核对当前状态后再决定下一步。</p></>}
      <div className="template-form">
        <label htmlFor="command-preset-name">快捷命令名称</label>
        <textarea id="command-preset-name" placeholder="例如：查看系统时间" rows={1} disabled={locked} value={draft.name} onChange={event => changeDraft({ name: event.target.value })} />
        <label htmlFor="command-preset-text">快捷命令文本</label>
        <textarea id="command-preset-text" placeholder="date -u" rows={5} disabled={locked} value={draft.command} onChange={event => changeDraft({ command: event.target.value })} />
      </div>
    </NodeFormModal> : null}

    {deleting ? <div role="dialog" aria-label="确认删除快捷命令">
      <p style={{ whiteSpace: 'pre-wrap' }}>{deleting.preset.name} · {deleting.preset.id}</p>
      <button type="button" disabled={pending} onClick={() => cancelDeleteReview(deleting)}>取消删除</button>
      <button type="button" disabled={pending} onClick={() => {
        if (currentDeleteReview.current !== deleting) return;
        void write(() => client.deleteCommandPreset(deleting.preset.id), '快捷命令已删除');
      }}>确认删除</button>
    </div> : null}
  </section>;
}
