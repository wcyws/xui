/**
 * Structured-error presentation components.
 *
 * `ErrorBlock` renders a single `ApiError` (phase + cause + message), and
 * `ErrorList` renders a collection. These are the only sanctioned way to show
 * API failures so that errors are never swallowed.
 */

import type { ApiError, ApiErrorCause, ApiErrorPhase } from '../api';

const PHASE_LABEL: Record<ApiErrorPhase, string> = {
  fetch: '读取',
  task: '任务',
  network: '网络',
  not_found: '未找到',
  unknown: '未知',
};

const CAUSE_LABEL: Record<ApiErrorCause, string> = {
  aborted: '已取消',
  timeout: '超时',
  unreachable: '无法连接',
  not_found: '未找到',
  invalid_response: '响应格式无效',
  backend_error: '后端错误',
  mock_fault: '模拟故障',
  unknown: '未知',
};

export interface ErrorBlockProps {
  error: ApiError;
  /** Optional heading shown above the detail, e.g. "Failed to load nodes". */
  title?: string;
  /** Next step shown in front of expandable error diagnostics. */
  guidance?: string;
}

export function ErrorBlock({ error, title, guidance }: ErrorBlockProps) {
  const diagnostics = (
    <>
      <div className="error-block__detail">
        <span className="error-block__phase">{PHASE_LABEL[error.phase]}</span>
        <span className="error-block__sep">/</span>
        <span className="error-block__cause">{CAUSE_LABEL[error.cause]}</span>
      </div>
      {(guidance || !/[a-z]/i.test(error.message) || /[\u3400-\u9fff]/.test(error.message)) ? (
        <div className="error-block__message">{error.message}</div>
      ) : (
        <details className="error-block__underlying"><summary>查看原始错误</summary><pre>{error.message}</pre></details>
      )}
      {guidance && error.code && <div className="error-block__ref">错误码：{error.code}</div>}
      {error.requestId && <div className="error-block__ref">请求标识：{error.requestId}</div>}
      {error.refId ? <div className="error-block__ref">关联标识： {error.refId}</div> : null}
      {error.underlying ? (
        <details className="error-block__underlying">
          <summary>诊断信息</summary>
          <pre>{error.underlying}</pre>
        </details>
      ) : null}
    </>
  );

  return (
    <div className="error-block" role="alert">
      <div className="error-block__title">{title ?? '请求失败'}</div>
      {guidance ? (
        <>
          <div className="error-block__message">{guidance}</div>
          <details className="error-block__underlying">
            <summary>查看诊断信息</summary>
            {diagnostics}
          </details>
        </>
      ) : diagnostics}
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
