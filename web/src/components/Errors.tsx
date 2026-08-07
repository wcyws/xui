/**
 * Structured-error presentation components.
 *
 * `ErrorBlock` renders a single `ApiError` (phase + cause + message), and
 * `ErrorList` renders a collection. These are the only sanctioned way to show
 * API failures so that errors are never swallowed.
 */

import type { ApiError, ApiErrorCause, ApiErrorPhase } from '../api';

const PHASE_LABEL: Record<ApiErrorPhase, string> = {
  fetch: 'Fetch',
  task: 'Task',
  network: 'Network',
  not_found: 'Not found',
  unknown: 'Unknown',
};

const CAUSE_LABEL: Record<ApiErrorCause, string> = {
  aborted: 'aborted',
  timeout: 'timeout',
  unreachable: 'unreachable',
  not_found: 'not found',
  invalid_response: 'invalid response',
  backend_error: 'backend error',
  mock_fault: 'mock fault',
  unknown: 'unknown',
};

export interface ErrorBlockProps {
  error: ApiError;
  /** Optional heading shown above the detail, e.g. "Failed to load nodes". */
  title?: string;
}

export function ErrorBlock({ error, title }: ErrorBlockProps) {
  return (
    <div className="error-block" role="alert">
      <div className="error-block__title">{title ?? 'Something went wrong'}</div>
      <div className="error-block__detail">
        <span className="error-block__phase">{PHASE_LABEL[error.phase]}</span>
        <span className="error-block__sep">/</span>
        <span className="error-block__cause">{CAUSE_LABEL[error.cause]}</span>
      </div>
      <div className="error-block__message">{error.message}</div>
      {error.refId ? <div className="error-block__ref">ref: {error.refId}</div> : null}
      {error.underlying ? (
        <details className="error-block__underlying">
          <summary>diagnostics</summary>
          <pre>{error.underlying}</pre>
        </details>
      ) : null}
    </div>
  );
}

export interface ErrorListProps {
  errors: ApiError[];
  title?: string;
}

export function ErrorList({ errors, title }: ErrorListProps) {
  if (errors.length === 0) return null;
  return (
    <div className="error-list">
      {title ? <div className="error-list__title">{title}</div> : null}
      <ul>
        {errors.map((error, idx) => (
          <li key={`${error.phase}-${error.cause}-${idx}`}>
            <ErrorBlock error={error} />
          </li>
        ))}
      </ul>
    </div>
  );
}
