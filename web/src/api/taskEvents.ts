import { parse, isLosslessNumber } from 'lossless-json';
import type { TaskRecordObserver } from './ApiClient';
import type { ApiError } from './errors';
import type { TaskLogRecord, TaskRecord } from './types';

type ObjectValue = Record<string, unknown>;
const object = (value: unknown): value is ObjectValue =>
  typeof value === 'object' && value !== null && !Array.isArray(value);

function cursor(value: unknown): string | null {
  const raw = isLosslessNumber(value) ? value.value :
    typeof value === 'number' && Number.isSafeInteger(value) ? String(value) :
    typeof value === 'string' ? value : '';
  return /^[0-9]+$/.test(raw) && BigInt(raw) <= 9223372036854775807n ? BigInt(raw).toString() : null;
}

function readError(message: string, cause: ApiError['cause'] = 'invalid_response'): ApiError {
  return { phase: 'fetch', cause, message };
}

/** A pure SSE frame parser; TextDecoder and buffering handle network chunks. */
export function parseTaskEventFrame(frame: string): { event: string; id: string; data: string } | null {
  let event = 'message';
  let id = '';
  const data: string[] = [];
  for (const line of frame.split(/\r\n|\r|\n/)) {
    if (line.startsWith(':')) continue;
    const colon = line.indexOf(':');
    const field = colon < 0 ? line : line.slice(0, colon);
    const value = colon < 0 ? '' : line.slice(colon + 1).replace(/^ /, '');
    if (field === 'event') event = value;
    if (field === 'id') id = value;
    if (field === 'data') data.push(value);
  }
  return data.length ? { event, id, data: data.join('\n') } : null;
}

// Explicit reconnection gives the UI the real initial HTTP error envelope and
// keeps read failures separate from the last known business result.
export function watchTaskRecordEvents(
  taskId: string, after: string, observer: TaskRecordObserver,
  parseTask: (value: unknown) => TaskRecord | null,
): () => void {
  const controller = new AbortController();
  let active = true;
  let finished = false;
  let last = after;
  const fail = (error: ApiError) => {
    if (!active || finished) return;
    finished = true;
    controller.abort();
    observer.onError(error);
  };
  const dispatch = (frame: string) => {
    if (!active || finished) return;
    const event = parseTaskEventFrame(frame);
    if (!event) return;
    if (event.event === 'task') {
      const task = parseTask(JSON.parse(event.data));
      if (!task || task.id !== taskId) throw new Error('invalid task');
      observer.onTask(task);
    } else if (event.event === 'log') {
      const value = parse(event.data);
      if (!object(value)) throw new Error('invalid log');
      const sequence = cursor(value.sequence);
      if (!sequence || sequence === '0' || event.id !== sequence || value.task_id !== taskId ||
        !['stdout', 'stderr', 'system'].includes(String(value.stream)) ||
        typeof value.source !== 'string' || !value.source || typeof value.message !== 'string' ||
        typeof value.created_at !== 'string') throw new Error('invalid log');
      if (BigInt(sequence) <= BigInt(last)) return;
      last = sequence;
      observer.onLog({ ...value, sequence } as unknown as TaskLogRecord);
    } else if (event.event === 'page' || event.event === 'end') {
      const value = parse(event.data);
      const next = object(value) ? cursor(value.after) : null;
      if (next !== last || event.event === 'page' && (!object(value) || value.more !== true)) throw new Error('invalid cursor');
      finished = true;
      if (event.event === 'page') observer.onPage(last);
      else observer.onEnd(last);
      controller.abort();
    } else if (event.event === 'error') {
      fail(readError('Task events could not be read. Reconnect to read existing records.', 'backend_error'));
    }
  };
  void (async () => {
    let response: Response;
    try {
      response = await fetch(`/api/v1/tasks/${encodeURIComponent(taskId)}/events?after=${after}`, {
        method: 'GET', headers: after === '0' ? {} : { 'Last-Event-ID': after },
        signal: controller.signal, cache: 'no-store',
      });
    } catch {
      fail(readError('Task events disconnected. Reconnect to read existing records.', 'unreachable'));
      return;
    }
    if (!active) return;
    if (response.status !== 200) {
      let body: unknown;
      try { body = await response.json(); } catch { /* handled below */ }
      const error = readError('Task events could not be read.', 'backend_error');
      if (object(body) && body.ok === false && object(body.error)) {
        if (typeof body.error.message === 'string') error.message = body.error.message;
        if (typeof body.error.code === 'string') error.code = body.error.code;
        if (typeof body.request_id === 'string') error.requestId = body.request_id;
      }
      fail(error);
      return;
    }
    if (!response.headers.get('content-type')?.startsWith('text/event-stream') || !response.body) {
      fail(readError('Task events response is invalid.'));
      return;
    }
    const reader = response.body.getReader();
    const decoder = new TextDecoder();
    let buffer = '';
    try {
      while (active && !finished) {
        const { done, value } = await reader.read();
        if (done) break;
        buffer += decoder.decode(value, { stream: true });
        for (;;) {
          const boundary = /\r\n\r\n|\n\n|\r\r/.exec(buffer);
          if (!boundary) break;
          const frame = buffer.slice(0, boundary.index);
          buffer = buffer.slice(boundary.index + boundary[0].length);
          dispatch(frame);
        }
      }
      if (active && !finished) fail(readError('Task events disconnected. Reconnect to read existing records.', 'unreachable'));
    } catch {
      fail(readError('Task events could not be read. Reconnect to read existing records.'));
    } finally {
      await reader.cancel().catch(() => undefined);
    }
  })();
  return () => { active = false; controller.abort(); };
}
