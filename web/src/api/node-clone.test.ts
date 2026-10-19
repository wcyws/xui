import { parse, stringify } from 'lossless-json';
import { restApiClient } from './restApiClient';
import { unavailableApiClient } from './unavailableApiClient';
import { mockApiClient } from './mockApiClient';

export async function testNodeCloneREST(assert: any) {
  const original = globalThis.fetch;
  const time = '2026-10-10T00:00:00Z';
  const input = { alias: 'literal', host: '127.0.0.62', port: 23062, credential: 'existing', api_address: '127.0.0.1:17102' };
  const data = {
    node: { ID: 'new', Alias: input.alias, Host: input.host, SSHPort: input.port, CredentialID: input.credential, CreatedAt: time, UpdatedAt: time },
    draft: { node_id: 'new', draft_version: 2, created_at: time, updated_at: time, last_applied_revision: '', document: {
      schema_version: 'xui-draft/v1', inbounds: [], outbounds: [], core: { core_type: 'xray', target_version: '26.7.28', api_address: input.api_address },
      raw_patch: { present: true, value: parse('{"big":18446744073709551615,"zero":0,"nil":null}') },
    } },
    source: { node_id: ' source/? ', draft_version: parse('9223372036854775807'), saved_at: time },
    node_policy: { node_id: 'new', quota_bytes: parse('9223372036854775807'), node_usage_mode: 'max_in_out', reset_policy: null },
  };
  let path = '', init: RequestInit | undefined;
  const respond = (value: unknown, status = 200) => {
    globalThis.fetch = async (url, options) => { path = String(url); init = options; return new Response(stringify(value), { status }); };
  };
  const envelope = (value: unknown) => ({ ok: true, request_id: 'request-literal', data: value });
  try {
    respond(envelope(data));
    const result = await restApiClient.cloneNode(data.source.node_id, input);
    assert.equal(result.ok, true);
    assert.equal(path, '/api/v1/nodes/%20source%2F%3F%20/clone');
    assert.equal(init?.method, 'POST'); assert.equal(String(init?.body), stringify(input));
    if (result.ok) { assert.equal(String(result.value.source.draft_version), '9223372036854775807'); assert.equal(String(result.value.node_policy?.quota_bytes), '9223372036854775807'); assert.equal(stringify(result.value.draft.document.raw_patch.value), '{"big":18446744073709551615,"zero":0,"nil":null}'); }
    for (const policy of [null, { ...data.node_policy, quota_bytes: 0 }]) { respond(envelope({ ...data, node_policy: policy })); assert.equal((await restApiClient.cloneNode(data.source.node_id, input)).ok, true); }
    for (const bad of [
      { ...data, source: { ...data.source, node_id: 'wrong' } },
      { ...data, node: { ...data.node, Host: 'wrong' } },
      { ...data, draft: { ...data.draft, node_id: 'wrong' } },
      { ...data, node_policy: { ...data.node_policy, node_id: 'wrong' } },
      { ...data, node_policy: { ...data.node_policy, reset_policy: { kind: 'fixed', first_reset_at: '2035-01-02T03:04:05Z', interval_seconds: 149 } } },
      { ...data, node_policy: { ...data.node_policy, extra: true } },
      { ...data, extra: true },
    ]) { respond(envelope(bad)); assert.equal((await restApiClient.cloneNode(data.source.node_id, input)).ok, false); }
    for (const key of Object.keys(data.node_policy)) {
      const policy: Record<string, unknown> = { ...data.node_policy }; delete policy[key];
      respond(envelope({ ...data, node_policy: policy }));
      assert.equal((await restApiClient.cloneNode(data.source.node_id, input)).ok, false);
    }
    respond({ ok: false, request_id: 'failed-request', error: { code: 'INTERNAL_ERROR', message: 'internal error' } }, 500);
    const failed = await restApiClient.cloneNode(data.source.node_id, input); assert.equal(failed.ok, false);
    if (!failed.ok) { assert.equal(failed.error.code, 'INTERNAL_ERROR'); assert.equal(failed.error.requestId, 'failed-request'); }
    assert.equal((await unavailableApiClient.cloneNode('source', input)).ok, false);
    assert.equal((await mockApiClient.cloneNode('source', input)).ok, false);
  } finally { globalThis.fetch = original; }
}
