/**
 * Production same-origin REST client.
 *
 * The Dashboard summary is the only REST route currently covered by the
 * frozen contract. All other methods deliberately retain the existing honest
 * unavailable behavior until their routes exist.
 */

import type { ApiClient, TaskObserver } from './ApiClient';
import { err, ok, type Result } from './errors';
import { unavailableApiClient } from './unavailableApiClient';
import type {
  DashboardSummary,
  NodeDetail,
  NodeSummary,
  Task,
  XrayConfigSnapshot,
} from './types';

const DASHBOARD_SUMMARY_PATH = '/api/v1/dashboard/summary';
const RFC3339 = /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2}):(\d{2})(?:\.(\d{1,9}))?(Z|[+-]\d{2}:\d{2})$/;

type JsonObject = Record<string, unknown>;

function isObject(value: unknown): value is JsonObject {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function isNonEmptyString(value: unknown): value is string {
  return typeof value === 'string' && value.trim().length > 0;
}

function isTimestamp(value: unknown): value is string {
  if (!isNonEmptyString(value)) return false;
  const match = RFC3339.exec(value);
  if (!match) return false;

  const year = Number(match[1]);
  const month = Number(match[2]);
  const day = Number(match[3]);
  const hour = Number(match[4]);
  const minute = Number(match[5]);
  const second = Number(match[6]);
  const offset = match[8];
  const offsetHour = offset === 'Z' ? 0 : Number(offset.slice(1, 3));
  const offsetMinute = offset === 'Z' ? 0 : Number(offset.slice(4, 6));
  const leapYear = year % 4 === 0 && (year % 100 !== 0 || year % 400 === 0);
  const daysInMonth = [31, leapYear ? 29 : 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31];

  return (
    month >= 1 &&
    month <= 12 &&
    day >= 1 &&
    day <= daysInMonth[month - 1] &&
    hour <= 23 &&
    minute <= 59 &&
    second <= 59 &&
    offsetHour <= 23 &&
    offsetMinute <= 59 &&
    Number.isFinite(Date.parse(value))
  );
}

function parseDashboardSummary(body: unknown): DashboardSummary | null {
  if (!isObject(body) || body.ok !== true || !isNonEmptyString(body.request_id)) {
    return null;
  }
  if (!isObject(body.data) || !isTimestamp(body.data.generated_at)) return null;
  if (body.data.state !== 'ready' && body.data.state !== 'not_ready') return null;
  if (!isObject(body.data.source)) return null;
  if (body.data.source.kind !== 'persisted_node_snapshots') return null;
  if (!isTimestamp(body.data.source.observed_at)) return null;

  return {
    state: body.data.state,
    generatedAt: body.data.generated_at,
    source: {
      kind: 'persisted_node_snapshots',
      observedAt: body.data.source.observed_at,
    },
  };
}

function parseUnavailableEnvelope(body: unknown): boolean {
  if (!isObject(body) || body.ok !== false || !isNonEmptyString(body.request_id)) {
    return false;
  }
  if (!isObject(body.error)) return false;
  return body.error.code === 'UNAVAILABLE' && isNonEmptyString(body.error.message);
}

function dashboardUnavailable(
  cause: 'unreachable' | 'invalid_response',
): Result<never> {
  return err(
    cause === 'unreachable' ? 'network' : 'fetch',
    cause,
    'Dashboard unavailable',
  );
}

class RestApiClient implements ApiClient {
  readonly kind = 'rest' as const;

  async getDashboardSummary(): Promise<Result<DashboardSummary>> {
    let response: Response;
    try {
      response = await fetch(DASHBOARD_SUMMARY_PATH, { method: 'GET' });
    } catch {
      return dashboardUnavailable('unreachable');
    }

    let body: unknown;
    try {
      body = await response.json();
    } catch {
      return dashboardUnavailable('invalid_response');
    }

    if (response.status === 200) {
      const summary = parseDashboardSummary(body);
      return summary ? ok(summary) : dashboardUnavailable('invalid_response');
    }

    if (response.status === 503) {
      return parseUnavailableEnvelope(body)
        ? dashboardUnavailable('unreachable')
        : dashboardUnavailable('invalid_response');
    }

    return dashboardUnavailable('invalid_response');
  }

  listNodes(): Promise<Result<NodeSummary[]>> {
    return unavailableApiClient.listNodes();
  }

  getNode(id: string): Promise<Result<NodeDetail>> {
    return unavailableApiClient.getNode(id);
  }

  getXrayConfig(nodeId: string): Promise<Result<XrayConfigSnapshot>> {
    return unavailableApiClient.getXrayConfig(nodeId);
  }

  listTasks(): Promise<Result<Task[]>> {
    return unavailableApiClient.listTasks();
  }

  getTask(id: string): Promise<Result<Task>> {
    return unavailableApiClient.getTask(id);
  }

  watchTask(id: string, observer: TaskObserver): () => void {
    return unavailableApiClient.watchTask(id, observer);
  }
}

export const restApiClient: ApiClient = new RestApiClient();
