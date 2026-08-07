/**
 * Subscribes to observable Task updates from the ApiClient. Mirrors the
 * `AsyncState` shape so live and one-shot fetches render through the same UI.
 */

import { useEffect, useState } from 'react';
import { useApiClient } from '../api';
import type { ApiError, Task } from '../api';

export interface WatchTaskState {
  loading: boolean;
  error: ApiError | null;
  task: Task | null;
}

export function useWatchTask(taskId: string | undefined): WatchTaskState {
  const client = useApiClient();
  const [state, setState] = useState<WatchTaskState>({
    loading: true,
    error: null,
    task: null,
  });

  useEffect(() => {
    if (!taskId) {
      setState({ loading: false, error: null, task: null });
      return;
    }
    setState({ loading: true, error: null, task: null });

    const unsubscribe = client.watchTask(taskId, {
      onTask: (task) => {
        setState({
          loading: false,
          // If a phase failed, surface it as a structured error too.
          error:
            task.state === 'failed'
              ? {
                  phase: 'task',
                  cause: 'backend_error',
                  message:
                    task.phases.find((p) => p.status === 'failed')?.message ??
                    'Task failed',
                  refId: task.id,
                }
              : null,
          task,
        });
      },
    });

    return unsubscribe;
  }, [client, taskId]);

  return state;
}
