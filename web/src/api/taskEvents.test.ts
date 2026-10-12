import type { TaskRecordObserver } from './ApiClient';
import { restApiClient } from './restApiClient';
import { parseTaskEventFrame } from './taskEvents';

function check(value: unknown, message: string): asserts value {
  if (!value) throw new Error(message);
}

const tick = () => new Promise((resolve) => setTimeout(resolve, 0));

export async function runTaskEventTests() {
  const originalFetch = globalThis.fetch;
  const taskId = 'opaque / task 中文';
  const time = '2026-10-12T00:00:00Z';
  const task = { id: taskId, kind: 'node.push', node_id: 'node-a', status: 'succeeded', phase: 'applied', progress: 100, payload: {}, created_at: time, updated_at: time };
  const frame = parseTaskEventFrame(': comment\r\nevent: log\r\nid: 2\r\ndata: one\r\ndata: two');
  check(frame?.event === 'log' && frame.id === '2' && frame.data === 'one\ntwo', 'SSE framing must preserve multiline data');
  let after = '9007199254740992';
  const sequence = '9007199254740993';
  const log = `id: ${sequence}\nevent: log\ndata: {"task_id":${JSON.stringify(taskId)},"sequence":${sequence},"stream":"system","source":"node.push","message":"<script>literal</script> 中文","created_at":"${time}"}\n\n`;
  const events: string[] = [];
  let completed = false;
  let signal: AbortSignal | null | undefined;
  const observer: TaskRecordObserver = {
    onTask: (value) => { check(value.phase === 'applied' && value.progress === 100, 'nine field task update'); events.push('task'); },
    onLog: (value) => { check(value.sequence === sequence && value.message.endsWith('中文'), 'int64 sequence and UTF-8 must survive'); events.push(value.sequence); },
    onPage: (value) => { check(value === sequence, 'page cursor must equal last received record'); completed = true; events.push('page'); },
    onEnd: () => { completed = true; events.push('end'); },
    onError: () => { completed = true; events.push('error'); },
  };
  try {
    let requests = 0;
    globalThis.fetch = async (url, options) => {
      requests++;
      check(String(url) === `/api/v1/tasks/${encodeURIComponent(taskId)}/events?after=${after}`, 'exact opaque ID must be encoded');
      check(new Headers(options?.headers).get('Last-Event-ID') === after, 'explicit reconnect cursor header');
      signal = options?.signal;
      const body = `event: task\ndata: ${JSON.stringify(task)}\n\n${log}${log}event: page\ndata: {"after":${sequence},"more":true}\n\n`;
      const bytes = new TextEncoder().encode(body);
      return new Response(new ReadableStream({
        start(controller) {
          // Split inside UTF-8 and inside event separators, not along frames.
          for (let i = 0; i < bytes.length; i += 7) controller.enqueue(bytes.slice(i, i + 7));
          controller.close();
        },
      }), { headers: { 'Content-Type': 'text/event-stream' } });
    };
    const stop = restApiClient.watchTaskRecordEvents(taskId, after, observer);
    for (let n = 0; n < 100 && !completed; n++) await tick();
    check(events.join(',') === `task,${sequence},page`, 'task event must not advance cursor; duplicates must not repeat');
    check(requests === 1 && signal?.aborted, 'page must close subscription without automatic history fetch');
    stop();

    events.length = 0; completed = false; after = sequence;
    globalThis.fetch = async () => new Response(JSON.stringify({ ok: false, error: { code: 'READ_DB_FAILED', message: 'safe DB message' }, request_id: 'request-live-error' }), { status: 500, headers: { 'Content-Type': 'application/json' } });
    restApiClient.watchTaskRecordEvents(taskId, after, {
      ...observer,
      onError: (error) => { check(error.code === 'READ_DB_FAILED' && error.requestId === 'request-live-error' && error.message === 'safe DB message', 'initial common envelope must remain visible'); completed = true; },
    });
    for (let n = 0; n < 100 && !completed; n++) await tick();
    check(completed, 'initial HTTP failure must complete as read error');

    completed = false;
    let release: (() => void) | undefined;
    globalThis.fetch = async () => new Response(new ReadableStream({ start(controller) { release = () => { controller.enqueue(new TextEncoder().encode(`event: task\ndata: ${JSON.stringify(task)}\n\n`)); controller.close(); }; } }), { headers: { 'Content-Type': 'text/event-stream' } });
    const before = events.length;
    const cancel = restApiClient.watchTaskRecordEvents(taskId, after, observer);
    await tick(); cancel(); release?.(); await tick(); await tick();
    check(events.length === before && !completed, 'unmount must suppress late task/error results');

    events.length = 0; completed = false;
    globalThis.fetch = async () => new Response('event: error\ndata: {"code":"TASK_EVENTS_READ_FAILED","message":"raw secret must not be surfaced"}\n\n', { headers: { 'Content-Type': 'text/event-stream' } });
    restApiClient.watchTaskRecordEvents(taskId, after, { ...observer, onError: (error) => { check(error.cause === 'backend_error' && !error.message.includes('raw secret'), 'opened stream read failure must be safe and distinct'); completed = true; events.push('error'); } });
    for (let n = 0; n < 100 && !completed; n++) await tick();
    check(events.join() === 'error', 'opened stream error cannot claim terminal success');
  } finally {
    globalThis.fetch = originalFetch;
  }
}
