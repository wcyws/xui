import { parse, stringify } from "lossless-json";
import { restApiClient } from "./restApiClient";
import { unavailableApiClient } from "./unavailableApiClient";
export async function testTemplatesREST(assert: any) {
  const original = globalThis.fetch;
  const time = "2026-10-09T00:00:00Z";
  const view = {
    id: " id/? ",
    name: "literal",
    type: "outbound",
    schema_version: "xui-outbound-template/v1",
    version: parse("9223372036854775807"),
    protocol: "http",
    source: {
      node_id: "source",
      outbound_id: "http",
      draft_version: parse("9223372036854775807"),
      saved_at: time,
    },
    created_at: time,
    updated_at: time,
    references: { dependency_required: false, dialer_proxy_required: false },
    environment: [],
  };
  const calls: { path: string; init?: RequestInit }[] = [];
  const respond = (data: unknown, status = 200) => {
    globalThis.fetch = async (path, init) => {
      calls.push({ path: String(path), init });
      return new Response(
        stringify({ ok: true, request_id: "literal-request", data }),
        { status },
      );
    };
  };
  try {
    respond(view);
    const get = await restApiClient.getTemplate(view.id);
    assert.equal(get.ok, true);
    if (get.ok) assert.equal(String(get.value.version), "9223372036854775807");
    assert.equal(calls.at(-1)?.path, "/api/v1/templates/%20id%2F%3F%20");
    assert.equal(calls.at(-1)?.init?.body, undefined);
    const input = {
      type: "outbound" as const,
      name: "name",
      source_node_id: " source/ ",
      source_outbound_id: " http? ",
    };
    respond(view);
    assert.equal((await restApiClient.createTemplate(input)).ok, true);
    assert.deepEqual(parse(String(calls.at(-1)?.init?.body)), input);
    assert.equal((await restApiClient.updateTemplate(view.id, input)).ok, true);
    assert.equal(calls.at(-1)?.init?.method, "PATCH");
    respond([view]);
    assert.equal((await restApiClient.listTemplates()).ok, true);
    respond([]);
    const empty = await restApiClient.listTemplates();
    assert.equal(empty.ok, true);
    if (empty.ok) assert.deepEqual(empty.value, []);
    respond({ template_id: view.id });
    assert.equal((await restApiClient.deleteTemplate(view.id)).ok, true);
    assert.equal(calls.at(-1)?.init?.body, undefined);
    for (const data of [
      { ...view, protocol: "vless" },
      { ...view, source: null },
      null,
      { payload: "secret" },
      [view],
    ]) {
      respond(data);
      assert.equal((await restApiClient.getTemplate(view.id)).ok, false);
    }
    globalThis.fetch = async () =>
      new Response(
        '{"ok":false,"request_id":"failure-id","error":{"code":"INTERNAL_ERROR","message":"safe failure"}}',
        { status: 500 },
      );
    const failure = await restApiClient.createTemplate(input);
    assert.equal(failure.ok, false);
    if (!failure.ok) {
      assert.equal(failure.error.code, "INTERNAL_ERROR");
      assert.equal(failure.error.requestId, "failure-id");
    }
    globalThis.fetch = async () => new Response("{bad");
    assert.equal((await restApiClient.listTemplates()).ok, false);
    globalThis.fetch = async () => {
      throw new Error("network");
    };
    assert.equal((await restApiClient.createTemplate(input)).ok, false);
    assert.equal((await unavailableApiClient.createTemplate(input)).ok, false);
  } finally {
    globalThis.fetch = original;
  }
}
