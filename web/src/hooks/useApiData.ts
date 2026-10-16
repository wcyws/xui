/**
 * Domain data hooks built on top of `useAsync` and the ApiClient boundary.
 * Pages consume these rather than calling the client directly.
 */

import { useApiClient } from '../api';
import type {
  DashboardSummary,
  NodeDetail,
  NodeSummary,
  Task,
  TaskRecord,
  XrayConfigSnapshot,
} from '../api';
import type { KernelPackage, KernelDefaultState } from '../api/types';
import type { Result } from '../api';
import { useAsync } from './useAsync';

export function useDashboardSummary(refreshKey = 0) {
  const client = useApiClient();
  return useAsync<DashboardSummary>(client, (c) => c.getDashboardSummary(), [client, refreshKey]);
}

export function useNodes(refreshKey = 0) {
  const client = useApiClient();
  return useAsync<NodeSummary[]>(client, (c) => c.listNodes(), [refreshKey]);
}

// Keep System's explicit write target tied to the client which supplied it,
// including the render before useAsync clears a changed client's old data.
export function useSystemNodes(refreshKey = 0) {
  const client = useApiClient();
  const state = useAsync<{ source: typeof client; refreshKey: number; result: Result<NodeSummary[]> }>(
    client, async (c) => ({ ok: true, value: { source: c, refreshKey, result: await c.listNodes() } }), [client, refreshKey],
  );
  if (state.error) return { loading: false, error: state.error, data: null };
  if (state.loading || state.data?.source !== client || state.data.refreshKey !== refreshKey) return { loading: true, error: state.error, data: null };
  return state.data.result.ok
    ? { loading: false, error: null, data: state.data.result.value }
    : { loading: false, error: state.data.result.error, data: null };
}

export function useAvailableKernels(nodeId: string | undefined, refreshKey = 0) {
  const client = useApiClient();
  const state = useAsync<{ source: typeof client; nodeId: string | undefined; refreshKey: number; result: Result<KernelPackage[] | null> }>(
    client,
    async (c) => {
      const result: Result<KernelPackage[] | null> = nodeId ? await c.listAvailableKernels(nodeId) : { ok: true, value: null };
      return { ok: true, value: { source: c, nodeId, refreshKey, result } };
    },
    [client, nodeId, refreshKey],
  );
  if (state.error) return { loading: false, error: state.error, data: null };
  if (state.loading || state.data?.source !== client || state.data.nodeId !== nodeId || state.data.refreshKey !== refreshKey) return { loading: true, error: null, data: null };
  return state.data.result.ok
    ? { loading: false, error: null, data: state.data.result.value }
    : { loading: false, error: state.data.result.error, data: null };
}

export function useKernelDefault(nodeId: string | undefined, refreshKey = 0) {
  const client = useApiClient();
  const state = useAsync<{ source: typeof client; nodeId: string | undefined; refreshKey: number; result: Result<KernelDefaultState | null> }>(
    client,
    async (c) => {
      const result: Result<KernelDefaultState | null> = nodeId ? await c.getKernelDefault(nodeId) : { ok: true, value: null };
      return { ok: true, value: { source: c, nodeId, refreshKey, result } };
    }, [client, nodeId, refreshKey],
  );
  if (state.error) return { loading: false, error: state.error, data: null };
  if (state.loading || state.data?.source !== client || state.data.nodeId !== nodeId || state.data.refreshKey !== refreshKey) return { loading: true, error: null, data: null };
  return state.data.result.ok
    ? { loading: false, error: null, data: state.data.result.value }
    : { loading: false, error: state.data.result.error, data: null };
}

export function useNode(id: string | undefined) {
  const client = useApiClient();
  return useAsync<NodeDetail | null>(
    client,
    async (c) => {
      if (!id) {
        return { ok: true, value: null };
      }
      return c.getNode(id);
    },
    [id],
  );
}

export function useXrayConfig(nodeId: string | undefined) {
  const client = useApiClient();
  return useAsync<XrayConfigSnapshot | null>(
    client,
    async (c) => {
      if (!nodeId) return { ok: true, value: null };
      return c.getXrayConfig(nodeId);
    },
    [nodeId],
  );
}

export function useTasks() {
  const client = useApiClient();
  return useAsync<Task[]>(client, (c) => c.listTasks(), []);
}

export function useTaskRecords(refreshKey = 0) {
  const client = useApiClient();
  return useAsync<TaskRecord[]>(client, (c) => c.listTaskRecords(), [client, refreshKey]);
}
