import React from "react";
import { parse, stringify } from "lossless-json";
import { MemoryRouter } from "react-router-dom";
import { TemplatesWorkspace } from "./TemplatesPage";
import { unavailableApiClient } from "../api/unavailableApiClient";
import { restApiClient } from "../api/restApiClient";
import type { ApiClient } from "../api/ApiClient";
import type { DraftView, TemplateView } from "../api/types";
import type { Result } from "../api/errors";

function templateForm(renderer: any) {
  return renderer.root.findByType("form");
}

function templateSubmit(renderer: any) {
  return templateForm(renderer).findByProps({ type: "submit" });
}

function submitTemplate(renderer: any) {
  if (templateSubmit(renderer).props.disabled) throw new Error("Template submit is disabled");
  templateForm(renderer).props.onSubmit({ preventDefault() {} });
}

function isTemplateControl(node: any, label: string) {
  return ["input", "select"].includes(node.type) && (
    node.props["aria-label"] === label ||
    node.parent?.type === "label" && node.parent.children.includes(label)
  );
}

function templateDialog(renderer: any, title: string) {
  return renderer.root.findAllByType("dialog").find((dialog: any) => dialog.findByType("h2").children.join("") === title);
}

// The tracked runner provides the existing React renderer; no new test platform.
export async function testTemplatesPage(
  assert: any,
  create: (element: React.ReactElement) => any,
  act: (callback: () => Promise<void>) => Promise<void>,
) {
  const time = "2026-10-09T00:00:00Z";
  const view: TemplateView = {
    id: "template",
    name: "saved",
    type: "outbound",
    schema_version: "xui-outbound-template/v1",
    version: 1,
    protocol: "http",
    source: {
      node_id: "source",
      outbound_id: "http",
      draft_version: 7,
      saved_at: time,
    },
    created_at: time,
    updated_at: time,
    references: { dependency_required: false, dialer_proxy_required: false, download_dialer_proxy_required: false },
    environment: [],
  };
  const draft = {
    draft: {
      node_id: "source",
      draft_version: 7,
      created_at: time,
      updated_at: time,
      last_applied_revision: "sentinel",
      document: {
        schema_version: "xui-draft/v1",
        inbounds: [],
        outbounds: [
          {
            id: "http",
            tag: "http",
            protocol: "http",
            http: { password: "must-not-render" },
          },
        ],
        core: {},
        raw_patch: { present: false, value: null },
      },
    },
    node_clients: [],
  } as unknown as DraftView;
  let resolveSource: (result: Result<DraftView>) => void = () => {};
  let resolveCreate: (result: Result<TemplateView>) => void = () => {};
  let creates = 0;
  const client: ApiClient = {
    ...unavailableApiClient,
    listNodes: async () => ({
      ok: true,
      value: [
        { id: "source", alias: "source" },
        { id: "other", alias: "other" },
      ] as any,
    }),
    listTemplates: async () => ({ ok: true, value: [view] }),
    getTemplate: async () => ({ ok: true, value: view }),
    getDraft: async (id) =>
      id === "source"
        ? new Promise((resolve) => {
            resolveSource = resolve;
          })
        : {
            ok: true,
            value: { ...draft, draft: { ...draft.draft, node_id: id } },
          },
    createTemplate: async () => {
      creates++;
      return new Promise((resolve) => {
        resolveCreate = resolve;
      });
    },
  };
  let renderer: any;
  try {
    await act(async () => {
      renderer = create(
        <MemoryRouter>
          <TemplatesWorkspace client={client} />
        </MemoryRouter>,
      );
    });
    const control = (label: string) =>
      renderer.root.find(
        (x: any) => isTemplateControl(x, label),
      );
    const button = (label: string) =>
      renderer.root
        .findAllByType("button")
        .find((x: any) => x.children.includes(label));
    const change = async (label: string, value: string) => {
      await act(async () => {
        control(label).props.onChange({ target: { value } });
      });
    };
    const click = async (label: string) => {
      await act(async () => {
        button(label).props.onClick();
      });
    };
    const submit = async () => act(async () => submitTemplate(renderer));
    await click("新建模板");
    await change("来源节点", "source");
    await change("模板名称", "during read");
    await change("来源节点", "other");
    await act(async () => {
      resolveSource({ ok: true, value: draft });
    });
    assert.equal(control("来源节点").props.value, "other");
    assert.equal(
      control("来源出站").findAllByType("option").length,
      2,
    );
    await change("来源节点", "source");
    await change("模板名称", "edited while reading");
    await act(async () => resolveSource({ ok: true, value: draft }));
    assert.equal(control("来源出站").findAllByType("option").length, 2);
    await change("来源节点", "other");
    await change("来源出站", "http");
    await change("模板名称", "new");
    await submit();
    assert.equal(creates, 1);
    await change("模板名称", "newer");
    await act(async () => {
      resolveCreate({ ok: true, value: { ...view, id: "stale-template" } });
    });
    assert.equal(control("模板名称").props.value, "newer");
    assert.equal(renderer.root.findByType("h2").children.join(""), "新建模板");
    assert.doesNotMatch(
      JSON.stringify(renderer.toJSON()),
      /stale-template|must-not-render/,
    );
    await submit();
    await act(async () => {
      resolveCreate({
        ok: false,
        error: {
          phase: "fetch",
          cause: "backend_error",
          message: "safe failure",
          code: "INTERNAL_ERROR",
          requestId: "failure-sentinel",
        },
      });
    });
    assert.equal(control("模板名称").props.value, "newer");
    assert.match(
      JSON.stringify(renderer.toJSON()),
      /INTERNAL_ERROR|failure-sentinel/,
    );
    await submit();
    await change("模板类型", "inbound");
    await act(async () =>
      resolveCreate({
        ok: false,
        error: {
          phase: "fetch",
          cause: "backend_error",
          message: "late failure",
          code: "INTERNAL_ERROR",
          requestId: "old-type-failure",
        },
      }),
    );
    assert.equal(control("模板类型").props.value, "inbound");
    assert.equal(control("来源节点").props.value, "");
    assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /old-type-failure/);
    await click("返回模板清单");
    await click(view.name);
    await click("删除模板");
    assert.ok(templateDialog(renderer, "删除模板定义"));
    await click("取消");
    assert.equal(templateDialog(renderer, "删除模板定义"), undefined);
  } finally {
    if (renderer)
      await act(async () => {
        renderer.unmount();
      });
  }
}

export async function testNodeTemplatePage(assert: any, create: any, act: any) {
  const time = "2026-10-10T00:00:00Z";
  const view: TemplateView = {
    id: "node-template", name: "node", type: "node", schema_version: "xui-node-template/v1", version: 2,
    source: {node_id: "source", draft_version: 7, saved_at: time},
    created_at: time, updated_at: time, counts: {inbounds: 2, outbounds: 6}, environment: [],
  };
  const savedDraft = {
    node_id: "target", draft_version: 3, created_at: time, updated_at: time,
    last_applied_revision: "", document: {schema_version: "xui-draft/v1", inbounds: [], outbounds: [], core: {}, raw_patch: {present: false, value: null}},
  } as any;
  const inputs: unknown[] = [];
  let resolveInstance: any;
  const client: ApiClient = {
    ...unavailableApiClient,
    listNodes: async () => ({ok: true, value: [{id: "source", alias: "source"}, {id: "target", alias: "target"}] as any}),
    listTemplates: async () => ({ok: true, value: [view]}),
    getTemplate: async () => ({ok: true, value: view}),
    getDraft: async id => ({ok: true, value: {draft: {...savedDraft, node_id: id}, node_clients: []} as any}),
    instantiateTemplate: async (_id, input) => {
      inputs.push(input);
      return new Promise(resolve => {resolveInstance = resolve;});
    },
  };
  let renderer: any;
  try {
    await act(async () => {renderer = create(<MemoryRouter><TemplatesWorkspace client={client} /></MemoryRouter>);});
    const control = (label: string) => renderer.root.find((x: any) => isTemplateControl(x, label));
    const change = async (label: string, value: string) => {await act(async () => {control(label).props.onChange({target: {value}});});};
    const click = async (label: string) => {await act(async () => {renderer.root.findAllByType("button").find((x: any) => x.children.join("") === label).props.onClick();});};
    const submit = async () => act(async () => submitTemplate(renderer));
    await click(view.name);
    await click("使用此模板");
    assert.equal(renderer.root.findAll((x: any) => isTemplateControl(x, "目标内核 API 地址")).length, 0);
    await change("目标节点", "target");
    await change("目标内核 API 地址", " literal API ");
    assert.equal(renderer.root.findAll((x: any) => isTemplateControl(x, "新标签")).length, 0);
    assert.equal(renderer.root.findAll((x: any) => isTemplateControl(x, "来源入站")).length, 0);
    await submit();
    assert.deepEqual(inputs, [{type: "node", target_node_id: "target", api_address: " literal API "}]);
    await change("目标内核 API 地址", "new literal");
    await act(async () => {resolveInstance({ok: true, value: {type: "node", template_id: view.id, template_version: 2, draft: savedDraft}});});
    assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /中心已保存草稿/);
    assert.equal(control("目标内核 API 地址").props.value, "new literal");
    await submit();
    await act(async () => {resolveInstance({ok: false, error: {phase: "fetch", cause: "backend_error", message: "safe SQL failure", code: "INTERNAL_ERROR", requestId: "node-sql-request"}});});
    assert.equal(control("目标内核 API 地址").props.value, "new literal");
    assert.match(JSON.stringify(renderer.toJSON()), /node-sql-request/);
    await submit();
    await click("返回模板详情");
    await click("返回模板清单");
    await click("新建模板");
    await change("模板类型", "inbound");
    await act(async () => {resolveInstance({ok: true, value: {type: "node", template_id: view.id, template_version: 2, draft: savedDraft}});});
    assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /中心已保存草稿/);
    assert.equal(control("模板类型").props.value, "inbound");
  } finally {
    if (renderer) await act(async () => {renderer.unmount();});
  }
}

export async function testNodeTemplateReplacementPage(assert: any, create: any, act: any) {
  const time = "2026-10-11T00:00:00Z";
  const view: TemplateView = {id: "replace-template", name: "complete", type: "node", schema_version: "xui-node-template/v1", version: 4, source: {node_id: "source", draft_version: 8, saved_at: time}, created_at: time, updated_at: time, counts: {inbounds: 2, outbounds: 6}, environment: []};
  const draft = {node_id: "target", draft_version: 19, created_at: time, updated_at: time, last_applied_revision: "old-revision", document: {schema_version: "xui-draft/v1", inbounds: [], outbounds: [], core: {}, raw_patch: {present: true, value: {private: "never-render-secret"}}}} as any;
  const inputs: unknown[] = [];
  let finish: any;
  const client: ApiClient = {...unavailableApiClient,
    listNodes: async () => ({ok: true, value: [{id: "source", alias: "source"}, {id: "target", alias: "target alias"}] as any}),
    listTemplates: async () => ({ok: true, value: [view]}),
    getTemplate: async () => ({ok: true, value: view}),
    getDraft: async id => ({ok: true, value: {draft: {...draft, node_id: id}, node_clients: []} as any}),
    instantiateTemplate: async (_id, input) => {inputs.push(input); return new Promise(resolve => {finish = resolve;});},
  };
  let renderer: any;
  try {
    await act(async () => {renderer = create(<MemoryRouter><TemplatesWorkspace client={client}/></MemoryRouter>);});
    const control = (label: string) => renderer.root.find((node: any) => isTemplateControl(node, label));
    const change = async (label: string, value: string) => act(async () => control(label).props.onChange({target: {value}}));
    const click = async (label: string) => act(async () => {
      renderer.root.findAllByType("button").find((node: any) => node.children.join("") === label).props.onClick();
    });
    const submit = async () => act(async () => submitTemplate(renderer));
    const dialog = () => templateDialog(renderer, "替换完整已保存配置");
    await click(view.name); await click("使用此模板"); await change("目标节点", "target");
    await change("目标内核 API 地址", " literal replacement "); await change("节点模板操作", "replace");
    await submit();
    assert.equal(inputs.length, 0);
    assert.ok(dialog());
    const review = JSON.stringify(renderer.toJSON());
    for (const text of ["replace-template", "target alias", "19", "入站", "出站", "内核设置", "原始补丁"]) {
      assert.ok(review.includes(text), text);
    }
    assert.doesNotMatch(review, /never-render-secret/);
    await click("取消"); assert.equal(inputs.length, 0); assert.equal(dialog(), undefined);
    await submit(); await change("目标内核 API 地址", "changed"); assert.equal(dialog(), undefined);
    await submit(); await change("节点模板操作", "instantiate"); assert.equal(dialog(), undefined);
    await change("节点模板操作", "replace"); await submit();
    await click("确认完整替换并保存");
    assert.deepEqual(inputs, [{type:"node",target_node_id:"target",api_address:"changed",replace_document:true}]);
    await change("目标内核 API 地址", "edited");
    await act(async () => {finish({ok:true,value:{type:"node",template_id:view.id,template_version:4,draft}});});
    assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /中心已保存草稿/);
    await submit(); await click("确认完整替换并保存");
    await act(async () => {finish({ok:false,error:{phase:"fetch",cause:"backend_error",message:"safe failure",code:"INTERNAL_ERROR",requestId:"replace-failure"}});});
    assert.equal(control("目标内核 API 地址").props.value, "edited"); assert.match(JSON.stringify(renderer.toJSON()), /replace-failure/);
    await submit(); await click("确认完整替换并保存");
    await click("返回模板详情");
    await act(async () => {finish({ok:true,value:{type:"node",template_id:view.id,template_version:4,draft}});});
    assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /中心已保存草稿/);
    await click("使用此模板"); await change("目标节点", "target"); await change("节点模板操作", "replace");
    await change("目标内核 API 地址", "retry"); await submit(); await click("确认完整替换并保存");
    await act(async () => {finish({ok:true,value:{type:"node",template_id:view.id,template_version:4,draft}});});
    assert.match(JSON.stringify(renderer.toJSON()), /中心已保存草稿/);
    assert.ok(renderer.root.findAllByType("a").some((node: any) => node.props.href === "/nodes/target/xray"));
    await click("返回模板详情"); await click("使用此模板"); await change("目标节点", "target");
    await change("目标内核 API 地址", "again"); await change("节点模板操作", "replace"); await submit();
    await act(async () => {renderer.update(<MemoryRouter><TemplatesWorkspace client={{...client}}/></MemoryRouter>);});
    assert.equal(dialog(), undefined);
  } finally {if(renderer) await act(async()=>{renderer.unmount();});}
}

export async function testOrdinaryVLESSTemplateMappings(assert: any, create: any, act: any) {
  const time = "2026-10-19T00:00:00Z";
  const view: TemplateView = {
    id: "ordinary", name: "ordinary saved", type: "outbound",
    schema_version: "xui-outbound-template/v1", version: 1, protocol: "vless",
    source: {node_id: "source", outbound_id: "empty", draft_version: 2, saved_at: time},
    created_at: time, updated_at: time,
    references: {dependency_required: true, dialer_proxy_required: true, download_dialer_proxy_required: true}, environment: [],
  };
  const ordinary = (id: string, vless: unknown) => ({id, tag: id, protocol: "vless", vless});
  const outbounds = [
    ordinary("empty", {service_uuid: "", transport: {Kind: "raw", Raw: {}}, security: {Kind: "none"}}),
    ordinary("unfinished", {service_uuid: "", id: "", level: 0, transport: {Kind: "ws", WS: {}}, security: {Kind: "tls", TLS: {}}}),
    ordinary("internal", {service_uuid: "relay", transport: {Kind: "raw", Raw: {}}, security: {Kind: "none"}}),
    ordinary("badmatching", {service_uuid: "", transport: {Kind: "grpc", WS: {}}, security: {Kind: "none"}}),
  ];
  const draft = (id: string) => ({draft: {node_id: id, draft_version: 2, created_at: time, updated_at: time, last_applied_revision: "",
    document: {schema_version: "xui-draft/v1", inbounds: [], outbounds: id === "source" ? outbounds : ["dependency", "common", "download"].map(id => ({id, tag: id, protocol: "freedom"})), core: {}, raw_patch: {present: false, value: null}}}, node_clients: []}) as any;
  const creates: unknown[] = [], instances: unknown[] = [];
  let resolveInstance: any;
  const client: ApiClient = {
    ...unavailableApiClient,
    listNodes: async () => ({ok: true, value: ["source", "target", "other"].map(id => ({id, alias: id})) as any}),
    listTemplates: async () => ({ok: true, value: [view, {...view, id: "second", name: "another saved"}]}),
    getTemplate: async id => ({ok: true, value: id === "second" ? {...view, id, name: "another saved"} : view}),
    getDraft: async id => ({ok: true, value: draft(id)}),
    createTemplate: async input => {creates.push(input); return {ok: true, value: {...view, name: input.name}};},
    instantiateTemplate: async (id, input) => {instances.push({id, input}); return new Promise(resolve => {resolveInstance = resolve;});},
  };
  let renderer: any;
  try {
    await act(async () => {renderer = create(<MemoryRouter><TemplatesWorkspace client={client} /></MemoryRouter>);});
    const control = (label: string) => renderer.root.find((node: any) => isTemplateControl(node, label));
    const button = (label: string) => renderer.root.findAllByType("button").find((node: any) => node.children.includes(label));
    const change = async (label: string, value: string) => act(async () => control(label).props.onChange({target: {value}}));
    const click = async (label: string) => act(async () => button(label).props.onClick());
    const submit = async () => act(async () => submitTemplate(renderer));
    await change("按模板名称搜索", " ORDINARY ");
    assert.ok(button("ordinary saved"));
    assert.equal(button("another saved"), undefined);
    await click("ordinary saved");
    await click("返回模板清单");
    assert.equal(control("按模板名称搜索").props.value, " ORDINARY ");
    await change("按模板名称搜索", "");
    for (const id of ["empty", "unfinished"]) {
      await click("新建模板");
      await change("来源节点", "source");
      assert.deepEqual(control("来源出站").findAllByType("option").map((node: any) => node.props.value), ["", "empty", "unfinished"]);
      await change("来源出站", id);
      await change("模板名称", id);
      assert.equal(templateSubmit(renderer).props.disabled, false);
      await submit();
      if (id === "empty") await click("返回模板清单");
    }
    assert.deepEqual(creates, ["empty", "unfinished"].map(id => ({type: "outbound", name: id, source_node_id: "source", source_outbound_id: id})));
    await click("使用此模板");
    await change("目标节点", "target");
    await change("新标签", "new ordinary");
    const labels = ["目标依赖出站", "目标拨号代理", "目标下载拨号代理"];
    assert.deepEqual(labels.map(label => control(label).props.value), ["", "", ""]);
    assert.equal(templateSubmit(renderer).props.disabled, true);
    await change(labels[0], "dependency"); await change(labels[1], "common");
    assert.equal(templateSubmit(renderer).props.disabled, true);
    await change(labels[2], "download");
    assert.equal(templateSubmit(renderer).props.disabled, false);
    await submit();
    assert.deepEqual(instances, [{id: "ordinary", input: {target_node_id: "target", tag: "new ordinary", dependency_outbound_id: "dependency", dialer_proxy_outbound_id: "common", download_dialer_proxy_outbound_id: "download"}}]);
    await click("返回模板详情"); await click("使用此模板"); await change("目标节点", "target");
    assert.deepEqual(labels.map(label => control(label).props.value), ["", "", ""]);
    await act(async () => {resolveInstance({ok: true, value: {template_id: "ordinary", template_version: 1, outbound_id: "late-instance", draft: draft("target").draft}});});
    assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /中心已保存草稿|late-instance/);
    await change(labels[2], "download");
    await change("目标节点", "other");
    assert.equal(control(labels[2]).props.value, "");
    await change(labels[2], "download");
    await click("返回模板详情"); await click("更新模板");
    await change("来源节点", "source"); await change("来源出站", "empty");
    await click("返回模板详情"); await click("使用此模板"); await change("目标节点", "target");
    assert.equal(control(labels[2]).props.value, "");
    await change(labels[2], "download");
    await click("返回模板详情"); await click("返回模板清单"); await click("another saved");
    await click("使用此模板"); await change("目标节点", "target");
    assert.equal(control(labels[2]).props.value, "");
    await change(labels[2], "download");
    await click("返回模板详情"); await click("返回模板清单"); await click("刷新");
    await click("ordinary saved"); await click("使用此模板"); await change("目标节点", "target");
    assert.equal(control(labels[2]).props.value, "");
    await click("返回模板详情"); await click("返回模板清单"); await click("新建模板");
    await change("模板类型", "inbound"); await change("模板类型", "outbound");
    await click("返回模板清单"); await click("ordinary saved"); await click("使用此模板"); await change("目标节点", "target");
    assert.equal(control(labels[2]).props.value, "");
  } finally {
    if (renderer) await act(async () => {renderer.unmount();});
  }
}

export async function testTemplateReceipts(assert: any, create: any, act: any) {
  const time = "2026-12-02T08:00:00Z";
  const draft = {
    node_id: "receipt-target", draft_version: 5, created_at: time, updated_at: time, last_applied_revision: "",
    document: {
      schema_version: "xui-draft/v1", inbounds: null, outbounds: null,
      core: { core_type: "", target_version: "", api_address: "127.0.0.1:19859" },
      raw_patch: { present: false, value: null },
    },
  };
  const fetchBefore = globalThis.fetch;
  try {
    for (const [version, receivedVersion] of [
      ["2", "2"],
      ["9223372036854775806", "9223372036854775807"],
    ]) {
      const view = {
        id: "receipt-template", name: "核对整机模板", type: "node", schema_version: "xui-node-template/v1",
        version: parse(version), source: { node_id: "receipt-source", draft_version: 4, saved_at: time },
        created_at: time, updated_at: time, counts: { inbounds: 0, outbounds: 0 }, environment: [],
      };
      const receipt = { type: "node", template_id: view.id, template_version: parse(receivedVersion), draft };
      globalThis.fetch = async (url) => {
        const pathname = String(url);
        const templatePath = `/api/v1/templates/${view.id}`;
        const data = pathname === templatePath ? view :
          pathname === `${templatePath}/instantiate` ? receipt :
          pathname === "/api/v1/templates" ? [view] :
          pathname === "/api/v1/nodes/receipt-target/draft" ? { draft, node_clients: [] } : undefined;
        assert.ok(data, pathname);
        return new Response(stringify({ ok: true, request_id: "receipt-request", data }));
      };
      const client: ApiClient = {
        ...unavailableApiClient,
        listNodes: async () => ({ ok: true, value: ["receipt-source", "receipt-target"].map(id => ({
          id, alias: id, host: "127.0.0.1", sshPort: 1, credentialId: "fixture", createdAt: time, updatedAt: time,
        })) }),
        listTemplates: () => restApiClient.listTemplates(),
        getTemplate: id => restApiClient.getTemplate(id),
        getDraft: id => restApiClient.getDraft(id),
        instantiateTemplate: (id, input) => restApiClient.instantiateTemplate(id, input),
      };
      let renderer: any;
      try {
        await act(async () => { renderer = create(<MemoryRouter><TemplatesWorkspace client={client} /></MemoryRouter>); });
        const click = (text: string) => act(async () => renderer.root.findAllByType("button")
          .find((node: any) => node.children.join("") === text).props.onClick());
        const change = (label: string, value: string) => act(async () => renderer.root
          .find((node: any) => isTemplateControl(node, label)).props.onChange({ target: { value } }));
        const values = () => renderer.root.findAllByType("dd").map((node: any) => node.children.join(""));
        await click(view.name);
        assert.ok(values().includes(version));
        assert.ok(values().includes("0 个入站，0 个出站"));
        await click("使用此模板");
        await change("目标节点", "receipt-target");
        await change("目标内核 API 地址", draft.document.core.api_address);
        await act(async () => submitTemplate(renderer));
        assert.ok(values().includes("0 个入站，0 个出站"));
        const updated = /模板版本在保存前已更新/.test(JSON.stringify(renderer.toJSON()));
        assert.equal(updated, version !== receivedVersion);
        assert.ok(values().includes(`${updated ? view.id : view.name} · 版本 ${receivedVersion}`));
      } finally {
        if (renderer) await act(async () => renderer.unmount());
      }
    }
  } finally {
    globalThis.fetch = fetchBefore;
  }
}
