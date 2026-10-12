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
import type { KernelPackage } from '../api/types';
import { useAsync } from './useAsync';

export function useDashboardSummary() {
  const client = useApiClient();
  return useAsync<DashboardSummary>(client, (c) => c.getDashboardSummary(), []);
}

export function useNodes(refreshKey = 0) {
  const client = useApiClient();
  return useAsync<NodeSummary[]>(client, (c) => c.listNodes(), [refreshKey]);
}

export function useAvailableKernels(nodeId: string | undefined, refreshKey = 0) {
  const client = useApiClient();
  return useAsync<KernelPackage[] | null>(
    client,
    async (c) => {
      if (!nodeId) return { ok: true, value: null };
      return c.listAvailableKernels(nodeId);
    },
    [nodeId, refreshKey],
  );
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
