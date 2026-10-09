import { restApiClient } from './restApiClient';
import { unavailableApiClient } from './unavailableApiClient';
import type { AllClientsExportRequest } from './types';

export async function testStaticExportAllClients(assert: { equal: (actual: unknown, expected: unknown) => void }) {
  const input: AllClientsExportRequest = { clients: [{ client_id: 'a', format: 'raw', selection: [] }, { client_id: 'b', format: 'base64', selection: [] }] };
  const previous = globalThis.fetch;
  let path: unknown, options: RequestInit | undefined;
  const row = { node_id: 'n', inbound_id: 'v', protocol: 'vless', label: 'literal', source: { kind: 'applied', revision_id: 'r', draft_version: 1, recorded_at: '2026-10-09T00:00:00Z', read_at: '2026-10-09T00:00:00Z', unapplied: false }, endpoint: { advertised_host: 'test', advertised_port: 443, listen: null, listen_port: null }, identity: { changed_since_source: false, read_at: '2026-10-09T00:00:00Z' }, binding: { present: true, enabled: true, selected: true, read_at: '2026-10-09T00:00:00Z' }, center_b: { eligible: true, reason: '', expires_at: null, read_at: '2026-10-09T00:00:00Z' }, center_a: { quota_bytes: 1, usage_mode: 'sum_in_out', read_at: '2026-10-09T00:00:00Z' }, runtime: { state: 'unknown', revision_id: null, core_type: null, core_version: null, observed_at: null, read_at: '2026-10-09T00:00:00Z', node_a: null, client_b: null, decision: null }, status: 'exportable', reasons: [], uri: 'literal\n' };
  const data = { clients: [{ client_id: 'a', entry_name: 'client-0001/xui-links.txt', result: { rows: [row], artifact: { filename: 'xui-links.txt', media_type: 'text/plain; charset=utf-8', content: 'literal\n' } } }], artifact: { filename: 'xui-all-clients.zip', media_type: 'application/zip', encoding: 'base64', content: 'UEs=' } };
  let wire = JSON.stringify({ ok: true, request_id: 'request', data }).replace('"quota_bytes":1', '"quota_bytes":9223372036854775807');
  globalThis.fetch = async (url, init) => { path = url; options = init; return new Response(wire, { status: 200 }); };
  try {
    const response = await restApiClient.exportAllClients(input);
    assert.equal(path, '/api/v1/subscriptions/export/all-clients'); assert.equal(options?.method, 'POST'); assert.equal(options?.body, JSON.stringify(input));
    assert.equal(response.ok, true);
    if (response.ok) { assert.equal(String(response.value.clients[0].result.rows[0].center_a!.quota_bytes), '9223372036854775807'); assert.equal(response.value.artifact!.encoding, 'base64'); }
    wire = JSON.stringify({ ok: true, request_id: 'request', data: { ...data, artifact: null } }); assert.equal((await restApiClient.exportAllClients(input)).ok, true);
    wire = JSON.stringify({ ok: true, request_id: 'request', data: { ...data, clients: [{ ...data.clients[0], result: { rows: [{}], artifact: null } }] } }); assert.equal((await restApiClient.exportAllClients(input)).ok, false);
    wire = JSON.stringify({ ok: false, request_id: 'request', error: { code: 'UNAVAILABLE', message: 'unavailable' } }); assert.equal((await restApiClient.exportAllClients(input)).ok, false);
    assert.equal((await unavailableApiClient.exportAllClients(input)).ok, false);
  } finally { globalThis.fetch = previous; }
}
