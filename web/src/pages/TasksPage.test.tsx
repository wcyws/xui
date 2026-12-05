import { MemoryRouter, useNavigate } from 'react-router-dom';
// @ts-expect-error The repository's existing component runner uses this package without a types dependency.
import { act, create } from 'react-test-renderer';
import { ApiProvider, unavailableApiClient } from '../api';
import type { ApiClient, TaskRecord, TaskRecordObserver } from '../api';
import { TasksPage } from './TasksPage';

function check(value: unknown, message: string): asserts value {
  if (!value) throw new Error(message);
}

const flush = async () => { await act(async () => { await new Promise((resolve) => setTimeout(resolve, 0)); }); };
const stamp = '2026-10-12T00:00:00Z';
const record = (id: string): TaskRecord => ({ id, kind: 'node.push', node_id: 'node', status: 'running', phase: 'apply', progress: 0, payload: { revision_id: 'opaque-revision' }, created_at: stamp, updated_at: stamp });

export async function runTasksPageTests() {
  const watchers: { id: string; after: string; observer: TaskRecordObserver; stopped: boolean }[] = [];
  const reads: string[] = [];
  let navigate: ReturnType<typeof useNavigate> | undefined;
  let delayed: ((value: { ok: true; value: TaskRecord }) => void) | undefined;
  const client: ApiClient = {
    ...unavailableApiClient,
    listTaskRecords: async () => ({ ok: true, value: [record('task-B')] }),
    getTaskRecord: async (id) => {
      reads.push(id);
      if (id === 'late-task') return new Promise((resolve) => { delayed = resolve; });
      return { ok: true, value: record(id) };
    },
    watchTaskRecordEvents: (id, after, observer) => {
      const watch = { id, after, observer, stopped: false };
      watchers.push(watch);
      return () => { watch.stopped = true; };
    },
  };
  function NavigateProbe() { navigate = useNavigate(); return null; }
  const app = (api: ApiClient) => <ApiProvider client={api}><MemoryRouter initialEntries={['/tasks?task_id=task-A']}><NavigateProbe /><TasksPage /></MemoryRouter></ApiProvider>;
  let tree: ReturnType<typeof create>;
  await act(async () => { tree = create(app(client)); });
  try {
    await flush();
    check(reads.join() === 'task-A' && watchers[0]?.id === 'task-A', 'saved URL must fresh-read a task outside the newest list');
    const text = () => JSON.stringify(tree.toJSON());
    const click = async (label: string) => {
      const button = tree.root.findAllByType('button').find((node: { children: unknown[] }) => node.children.join('') === label);
      check(button, `missing ${label} button`);
      await act(async () => { button.props.onClick(); }); await flush();
    };
    await act(async () => {
      watchers[0].observer.onTask(record('task-A'));
      watchers[0].observer.onLog({ task_id: 'task-A', sequence: '1', stream: 'system', source: 'node.push', message: '<script>safe literal</script>', created_at: stamp });
      watchers[0].observer.onError({ phase: 'fetch', cause: 'backend_error', message: 'real read error' });
    });
    check(text().includes('执行中') && text().includes('应用中') && text().includes('real read error'), 'read failure must retain last known task state');
    check(tree.root.findAllByType('script').length === 0 && text().includes('<script>safe literal</script>'), 'log messages must be React text');
    await click('重新连接');
    check(watchers[0].stopped && watchers[1].after === '1', 'reconnect must clean previous subscription and retain cursor');
    await act(async () => {
      watchers[1].observer.onLog({ task_id: 'task-A', sequence: '1', stream: 'system', source: 'node.push', message: 'duplicate', created_at: stamp });
      watchers[0].observer.onTask({ ...record('task-A'), phase: 'late-stale' });
    });
    check(!text().includes('duplicate') && !text().includes('late-stale'), 'duplicate and late old subscription must be ignored');
    await act(async () => { navigate?.('/tasks?task_id=late-task'); }); await flush();
    await act(async () => { navigate?.('/tasks?task_id=task-B'); }); await flush();
    await act(async () => { delayed?.({ ok: true, value: { ...record('late-task'), phase: 'late-request' } }); }); await flush();
    check(!text().includes('late-request') && watchers.at(-1)?.id === 'task-B', 'task switch must ignore an earlier GET');

    const replacementWatchers: typeof watchers = [];
    const replacement: ApiClient = { ...client, watchTaskRecordEvents: (id, after, observer) => { const watch = { id, after, observer, stopped: false }; replacementWatchers.push(watch); return () => { watch.stopped = true; }; } };
    await act(async () => { tree.update(app(replacement)); }); await flush();
    check(watchers.at(-1)?.stopped && replacementWatchers[0].after === '0', 'API source change must reset cursor and clean previous subscription');
    await act(async () => {
      const observer = replacementWatchers[0].observer;
      for (let i = 1; i <= 1024; i++) observer.onLog({ task_id: 'task-B', sequence: String(i), stream: 'system', source: 'task.runner', message: `line ${i}`, created_at: stamp });
      observer.onPage('1024');
    });
    const displayedLogCount = () => tree.root.findAllByProps({ className: 'task-logs' })[0]?.findAllByType('li').length ?? 0;
    check(replacementWatchers[0].stopped && displayedLogCount() === 1024, 'page must be bounded even across reconnects');
    await click('下一页日志');
    check(replacementWatchers[1].after === '1024' && displayedLogCount() === 0, 'explicit next page must release previous logs and retain cursor');
    await act(async () => { replacementWatchers[1].observer.onEnd('1024'); });
    check(text().includes('任务已结束，订阅已关闭。'), 'terminal end must be shown without another subscription');
    const count = replacementWatchers.length; await flush(); check(replacementWatchers.length === count, 'no automatic reconnect after terminal end');
    await click('从头读取');
    check(replacementWatchers.at(-1)?.after === '0', 'explicit replay must start at zero');
    await act(async () => { tree.unmount(); });
    check(replacementWatchers.at(-1)?.stopped, 'unmount must clean current stream');
  } finally {
    if (tree!) await act(async () => { tree.unmount(); });
  }
}
