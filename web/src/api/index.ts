/**
 * Public surface of the API boundary. The UI imports from here only.
 */

export type {
  ApiClient,
  TaskObserver,
} from './ApiClient';
export { isOk, isErr } from './ApiClient';
export type {
  ApiError,
  ApiErrorCause,
  ApiErrorPhase,
  Result,
} from './errors';
export { err, ok } from './errors';
export type {
  DashboardSummary,
  InboundSummary,
  NodeDetail,
  NodeHealth,
  NodeSummary,
  OutboundSummary,
  Task,
  TaskKind,
  TaskLogEntry,
  TaskPhase,
  TaskPhaseStatus,
  TaskState,
  XrayConfigSnapshot,
} from './types';
export { unavailableApiClient } from './unavailableApiClient';
export { mockApiClient } from './mockApiClient';
export { ApiProvider, useApiClient } from './context';
