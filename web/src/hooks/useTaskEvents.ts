import { useEffect, useRef, useState } from 'react';
import { useApiClient } from '../api';
import type { ApiClient, ApiError, TaskLogRecord, TaskRecord } from '../api';

export interface TaskEventsState {
  loading: boolean;
  error: ApiError | null;
  task: TaskRecord | null;
  logs: TaskLogRecord[];
  after: string;
  ended: boolean;
  page: boolean;
}

const empty = (): TaskEventsState => ({
  loading: true, error: null, task: null, logs: [], after: '0', ended: false, page: false,
});

export function useTaskEvents(taskId: string | undefined) {
  const client = useApiClient();
  const [restart, setRestart] = useState(0);
  const [state, setState] = useState<TaskEventsState>(empty);
  const current = useRef<{ client: ApiClient; taskId: string | undefined; value: TaskEventsState }>({ client, taskId, value: empty() });

  useEffect(() => {
    let active = true;
    let stop: () => void = () => undefined;
    if (current.current.client !== client || current.current.taskId !== taskId) {
      current.current = { client, taskId, value: empty() };
    }
    const update = (change: (previous: TaskEventsState) => TaskEventsState) => {
      if (!active) return;
      current.current.value = change(current.current.value);
      setState(current.current.value);
    };
    if (!taskId) {
      update(() => ({ ...empty(), loading: false }));
      return () => { active = false; };
    }
    update((previous) => ({ ...previous, loading: true, error: null, ended: false, page: false }));
    void client.getTaskRecord(taskId).then((result) => {
      if (!active) return;
      if (!result.ok) {
        update((previous) => ({ ...previous, loading: false, error: result.error }));
        return;
      }
      update((previous) => ({ ...previous, task: result.value }));
      stop = client.watchTaskRecordEvents(taskId, current.current.value.after, {
        onTask: (task) => update((previous) => ({ ...previous, task, loading: false })),
        onLog: (log) => {
          update((previous) => BigInt(log.sequence) <= BigInt(previous.after) ? previous :
            { ...previous, logs: [...previous.logs, log], after: log.sequence, loading: false });
          if (current.current.value.logs.length === 1024) {
            update((previous) => ({ ...previous, page: true }));
            stop();
          }
        },
        onPage: (after) => update((previous) => ({ ...previous, after, loading: false, page: true })),
        onEnd: (after) => update((previous) => ({ ...previous, after, loading: false, ended: true })),
        onError: (error) => update((previous) => ({ ...previous, error, loading: false })),
      });
    });
    return () => { active = false; stop(); };
  }, [client, taskId, restart]);

  const visible = current.current.client === client && current.current.taskId === taskId ? state : empty();
  const reconnect = () => setRestart((value) => value + 1);
  const nextPage = () => {
    current.current.value = { ...current.current.value, logs: [] };
    setRestart((value) => value + 1);
  };
  const replay = () => {
    current.current.value = empty();
    setRestart((value) => value + 1);
  };
  return { ...visible, reconnect, nextPage, replay };
}
