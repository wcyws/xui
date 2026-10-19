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
    references: { dependency_required: false, dialer_proxy_required: false, download_dialer_proxy_required: false },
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
    respond({...view, protocol: "vless"});
    assert.equal((await restApiClient.getTemplate(view.id)).ok,true);
    for (const references of [{dependency_required:false,dialer_proxy_required:false},{...view.references,download_dialer_proxy_required:null},{...view.references,extra:false}]) {
      respond({...view,references});assert.equal((await restApiClient.getTemplate(view.id)).ok,false);
    }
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
      { ...view, protocol: "vmess" },
      { ...view, source: null },
      null,
      { payload: "secret" },
      [view],
    ]) {
      respond(data);
      assert.equal((await restApiClient.getTemplate(view.id)).ok, false);
    }
    const inbound = {
      ...view,
      type: "inbound",
      schema_version: "xui-inbound-template/v1",
      protocol: "vless",
      source: {
        node_id: "source",
        inbound_id: "vless",
        draft_version: 7,
        saved_at: time,
      },
      references: { dialer_proxy_required: true },
    };
    respond(inbound);
    assert.equal((await restApiClient.getTemplate(view.id)).ok, true);
    const inInput = {
      type: "inbound" as const,
      name: "literal",
      source_node_id: "source",
      source_inbound_id: "vless",
    };
    respond(inbound);
    assert.equal((await restApiClient.createTemplate(inInput)).ok, true);
    assert.deepEqual(parse(String(calls.at(-1)?.init?.body)), inInput);
    respond([view, inbound]);
    assert.equal((await restApiClient.listTemplates()).ok, true);
    for (const bad of [
      { ...inbound, source: { ...inbound.source, outbound_id: null } },
      {
        ...inbound,
        references: { ...inbound.references, dependency_required: false },
      },
      { ...inbound, schema_version: "xui-outbound-template/v1" },
      { ...view, source: inbound.source },
      { ...inbound, protocol: "http" },
    ]) {
      respond(bad);
      assert.equal((await restApiClient.getTemplate(view.id)).ok, false);
    }
    const savedDraft = {
      node_id: "target",
      draft_version: 2,
      created_at: time,
      updated_at: time,
      last_applied_revision: "",
      document: {
        schema_version: "xui-draft/v1",
        inbounds: [],
        outbounds: [],
        core: {
          core_type: "xray",
          target_version: "26.7.28",
          api_address: "127.0.0.1:1",
        },
        raw_patch: { present: false, value: null },
      },
    };
    const outboundRequest = {
      target_node_id: "target", tag: "ordinary literal", dependency_outbound_id: "dependency",
      dialer_proxy_outbound_id: "common", download_dialer_proxy_outbound_id: "download",
    };
    const outboundResult = {template_id: view.id, template_version: 2, outbound_id: "outbound-2", draft: savedDraft};
    for (const request of [outboundRequest, {target_node_id: "target", tag: "ordinary literal", dependency_outbound_id: "", dialer_proxy_outbound_id: ""}]) {
      respond(outboundResult);
      assert.equal((await restApiClient.instantiateTemplate(view.id, request)).ok, true);
      assert.deepEqual(parse(String(calls.at(-1)?.init?.body)), request);
    }
    const node = {
      id: view.id, name: "whole node", type: "node",
      schema_version: "xui-node-template/v1", version: view.version,
      source: {node_id: "source", draft_version: view.version, saved_at: time},
      created_at: time, updated_at: time,
      counts: {inbounds: 0, outbounds: 6}, environment: [],
    };
    respond(node);
    const nodeRead = await restApiClient.getTemplate(view.id);
    assert.equal(nodeRead.ok, true);
    if (nodeRead.ok) assert.equal(String(nodeRead.value.version), "9223372036854775807");
    const nodeInput = {type: "node" as const, name: " whole ", source_node_id: " source "};
    assert.equal((await restApiClient.createTemplate(nodeInput)).ok, true);
    assert.deepEqual(parse(String(calls.at(-1)?.init?.body)), nodeInput);
    respond([node, inbound, view]);
    assert.equal((await restApiClient.listTemplates()).ok, true);
    for (const bad of [
      {...node, protocol: null}, {...node, references: {}},
      {...node, source: {...node.source, inbound_id: null}},
      {...node, counts: {inbounds: -1, outbounds: 6}},
      {...node, counts: {...node.counts, extra: 0}},
      {...node, environment: [{name: "x", value: "x", secret: "x"}]},
      {...node, schema_version: "xui-inbound-template/v1"},
    ]) {
      respond(bad);
      assert.equal((await restApiClient.getTemplate(view.id)).ok, false);
    }
    const nodeRequest = {type: "node" as const, target_node_id: "target", api_address: " explicit literal "};
    const nodeResult = {type: "node", template_id: view.id, template_version: view.version, draft: savedDraft};
    respond(nodeResult);
    assert.equal((await restApiClient.instantiateTemplate(view.id, nodeRequest)).ok, true);
    assert.deepEqual(parse(String(calls.at(-1)?.init?.body)), nodeRequest);
    const replacementRequest = {...nodeRequest, replace_document: true as const};
    assert.equal((await restApiClient.instantiateTemplate(view.id, replacementRequest)).ok, true);
    assert.deepEqual(parse(String(calls.at(-1)?.init?.body)), replacementRequest);
    for (const bad of [
      {...nodeResult, inbound_id: null}, {...nodeResult, outbound_id: "x"},
      {...nodeResult, type: "inbound"},
      {...nodeResult, draft: {...savedDraft, node_id: "other"}},
    ]) {
      respond(bad);
      assert.equal((await restApiClient.instantiateTemplate(view.id, nodeRequest)).ok, false);
    }
    const instance = {
      template_id: view.id,
      template_version: 2,
      inbound_id: "inbound-3",
      draft: savedDraft,
    };
    const request = {
      type: "inbound" as const,
      target_node_id: "target",
      tag: "literal",
      port: 24443,
      default_outbound_id: "",
      dialer_proxy_outbound_id: "",
    };
    respond(instance);
    assert.equal(
      (await restApiClient.instantiateTemplate(view.id, request)).ok,
      true,
    );
    assert.deepEqual(parse(String(calls.at(-1)?.init?.body)), parse(stringify(request)!));
    for (const bad of [
      { ...instance, outbound_id: null },
      { ...instance, inbound_id: "" },
      { ...instance, type: "inbound" },
      { ...instance, draft: { ...savedDraft, node_id: "other" } },
    ]) {
      respond(bad);
      assert.equal(
        (await restApiClient.instantiateTemplate(view.id, request)).ok,
        false,
      );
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
