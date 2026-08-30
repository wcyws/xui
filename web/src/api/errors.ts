/**
 * Structured errors returned by every `ApiClient` method.
 *
 * Contract: the API boundary NEVER throws raw errors and never swallows them.
 * Every method resolves to a `Result<T>` whose `ok` branch carries data, or
 * whose `error` branch carries an `ApiError` with enough detail for the UI to
 * show which phase failed and why.
 */

/** Which logical operation produced the error. Maps to UI "phase". */
export type ApiErrorPhase =
  | 'fetch' // initial data load failed
  | 'task' // a Task-level failure surfaced from the backend
  | 'network' // transport/availability failure (real REST only)
  | 'not_found' // requested entity does not exist
  | 'unknown'; // anything else

/** Stable cause codes the UI can switch on without parsing messages. */
export type ApiErrorCause =
  | 'aborted' // caller cancelled
  | 'timeout'
  | 'unreachable' // network/host down (real REST)
  | 'not_found'
  | 'invalid_response' // malformed payload
  | 'backend_error' // server returned an error
  | 'mock_fault' // synthetic failure injected by the mock layer
  | 'unknown';

export interface ApiError {
  phase: ApiErrorPhase;
  cause: ApiErrorCause;
  /** Human-readable detail suitable for display. */
  message: string;
  /** Structured backend code, when the server supplied one. */
  code?: string;
  /** Backend request correlation id, when the server supplied one. */
  requestId?: string;
  /** Structured backend diagnostics, when the server supplied them. */
  details?: unknown;
  /** Optional Task/Node id the error relates to. */
  refId?: string;
  /** Optional underlying error message, for diagnostics only. */
  underlying?: string;
}

/** Discriminated result type so callers must handle both branches. */
export type Result<T> =
  | { ok: true; value: T }
  | { ok: false; error: ApiError };

/** Convenience constructors kept here so mock + real clients share them. */
export const ok = <T>(value: T): Result<T> => ({ ok: true, value });

export const err = (
  phase: ApiErrorPhase,
  cause: ApiErrorCause,
  message: string,
  extra?: Pick<ApiError, 'code' | 'requestId' | 'details' | 'refId' | 'underlying'>,
): Result<never> => ({
  ok: false,
  error: { phase, cause, message, ...extra },
});
