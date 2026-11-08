import { restApiClient } from './restApiClient';
import { mockApiClient } from './mockApiClient';
import { unavailableApiClient } from './unavailableApiClient';

export async function testCommandPresets(assert: {
  equal(actual: unknown, expected: unknown): void;
  deepEqual(actual: unknown, expected: unknown): void;
}) {
  const collection = '/api/v1/system/command-presets';
  const input = { name: "  'exact' ", command: "  printf '%s' '引号'\r\n\tprintf last  " };
  const stamp = '2026-11-06T00:00:00.123456789Z';
  const id = 'exact /%2F';
  const target = collection + '/exact%20%2F%252F';
  const preset = { id, ...input, created_at: stamp, updated_at: stamp };
  const calls: { path: string; request?: RequestInit }[] = [];
  const originalFetch = globalThis.fetch;
  const respond = (data: unknown, status = 200) => {
    globalThis.fetch = async (url, request) => {
      calls.push({ path: String(url), request });
      return new Response(JSON.stringify({ ok: true, request_id: 'preset-contract', data }), { status });
    };
  };
  try {
    respond([preset]);
    assert.deepEqual(await restApiClient.listCommandPresets(), { ok: true, value: [preset] });
    assert.deepEqual(calls.pop(), { path: collection, request: { method: 'GET' } });

    respond(preset, 201);
    assert.deepEqual(await restApiClient.createCommandPreset(input), { ok: true, value: preset });
    const created = calls.pop();
    assert.equal(created?.path, collection);
    assert.equal(created?.request?.method, 'POST');
    assert.equal(created?.request?.body, JSON.stringify(input));

    respond(preset);
    assert.deepEqual(await restApiClient.updateCommandPreset(id, input), { ok: true, value: preset });
    const updated = calls.pop();
    assert.equal(updated?.path, target);
    assert.equal(updated?.request?.method, 'PUT');
    assert.equal(updated?.request?.body, JSON.stringify(input));

    respond({ preset_id: id });
    assert.deepEqual(await restApiClient.deleteCommandPreset(id), { ok: true, value: { preset_id: id } });
    assert.deepEqual(calls.pop(), { path: target, request: { method: 'DELETE' } });

    respond(preset);
    assert.equal((await restApiClient.createCommandPreset(input)).ok, false);
    respond({ ...preset, extra: true }, 201);
    assert.equal((await restApiClient.createCommandPreset(input)).ok, false);
    respond([{ ...preset, command: null }]);
    assert.equal((await restApiClient.listCommandPresets()).ok, false);
    respond({ ...preset, id: 'different' });
    assert.equal((await restApiClient.updateCommandPreset(id, input)).ok, false);
    respond({ preset_id: 'different' });
    assert.equal((await restApiClient.deleteCommandPreset(id)).ok, false);

    globalThis.fetch = async () => new Response(JSON.stringify({
      ok: false, request_id: 'preset-conflict', error: { code: 'CONFLICT', message: 'exact duplicate' },
    }), { status: 409 });
    const failed = await restApiClient.createCommandPreset(input);
    if (failed.ok) throw new Error("Expected exact-name conflict");
    assert.equal(failed.error.code, 'CONFLICT');
    assert.equal(failed.error.requestId, 'preset-conflict');
    for (const client of [mockApiClient, unavailableApiClient]) {
      assert.equal((await client.listCommandPresets()).ok, false);
      assert.equal((await client.createCommandPreset(input)).ok, false);
      assert.equal((await client.updateCommandPreset(id, input)).ok, false);
      assert.equal((await client.deleteCommandPreset(id)).ok, false);
    }
  } finally {
    globalThis.fetch = originalFetch;
  }
}
