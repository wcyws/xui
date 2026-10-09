import { restApiClient } from './restApiClient';
import type { StaticExportRequest } from './types';

export async function testStaticExportXray(assert: { equal: (actual: unknown, expected: unknown) => void }) {
  const original = globalThis.fetch;
  const input: StaticExportRequest = { client_id: 'native-client', format: 'xray_json', local_socks_port: 23484, selection: [{ node_id: 'node', inbound_id: 'vless', advertised: { host: '127.0.0.1', port: 23084 }, tls: { server_name: 'native.xui.test' } }] };
  let artifact = { filename: 'xui-xray-client.json', media_type: 'application/json', content: '{"literal":9007199254740993}\n' };
  let calls = 0;
  globalThis.fetch = async (url, init) => {
    calls++;
    assert.equal(url, '/api/v1/subscriptions/export'); assert.equal(init?.method, 'POST'); assert.equal(init?.body, JSON.stringify(input));
    return new Response(JSON.stringify({ ok: true, request_id: 'native-request', data: { rows: [], artifact } }), { status: 200 });
  };
  try {
    const result = await restApiClient.exportStaticSubscription(input);
    assert.equal(result.ok, true); if (result.ok) assert.equal(result.value.artifact?.content, artifact.content);
    for (const pair of [{ filename: 'xui-xray-client.json', media_type: 'text/plain; charset=utf-8' }, { filename: 'xui-links.txt', media_type: 'application/json' }]) {
      artifact = { ...artifact, ...pair };
      assert.equal((await restApiClient.exportStaticSubscription(input)).ok, false);
    }
    assert.equal(calls, 3);
  } finally { globalThis.fetch = original; }
}
