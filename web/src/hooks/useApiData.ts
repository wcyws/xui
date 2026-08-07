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
  XrayConfigSnapshot,
} from '../api';
import { useAsync } from './useAsync';

export function useDashboardSummary() {
  const client = useApiClient();
  return useAsync<DashboardSummary>(client, (c) => c.getDashboardSummary(), []);
}

export function useNodes() {
  const client = useApiClient();
  return useAsync<NodeSummary[]>(client, (c) => c.listNodes(), []);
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
