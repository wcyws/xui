/**
 * Generic async hook that surfaces the ApiClient `Result` shape directly to the
 * UI: `loading` while in flight, `error` (an `ApiError`, never swallowed) on
 * failure, and `data` on success.
 */

import { useEffect, useState, type DependencyList } from 'react';
import type { ApiClient } from '../api';
import type { ApiError, Result } from '../api';

export interface AsyncState<T> {
  loading: boolean;
  error: ApiError | null;
  data: T | null;
}

export type AsyncFetcher<T> = (client: ApiClient) => Promise<Result<T>>;

/**
 * Runs `fetcher` against the current client whenever `deps` change. The fetcher
 * returns a `Result`; this hook unwraps it into the `AsyncState` fields so
 * components never have to re-derive loading/error/data.
 */
export function useAsync<T>(
  client: ApiClient,
  fetcher: AsyncFetcher<T>,
  deps: DependencyList,
): AsyncState<T> {
  const [state, setState] = useState<AsyncState<T>>({
    loading: true,
    error: null,
    data: null,
  });

  // A token to ignore stale responses after deps change / unmount.
  useEffect(() => {
    let active = true;
    setState({ loading: true, error: null, data: null });
    fetcher(client)
      .then((result: Result<T>) => {
        if (!active) return;
        if (result.ok === true) {
          setState({ loading: false, error: null, data: result.value });
        } else {
          setState({ loading: false, error: result.error, data: null });
        }
      })
      .catch((e: unknown) => {
        // Defensive: a correctly implemented client never throws here, but if it
        // does we must not swallow it.
        if (!active) return;
        const message = e instanceof Error ? e.message : String(e);
        setState({
          loading: false,
          error: {
            phase: 'unknown',
            cause: 'unknown',
            message: 'Unexpected client error',
            underlying: message,
          },
          data: null,
        });
      });
    return () => {
      active = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, deps);

  return state;
}
