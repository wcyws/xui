import React from "react";
import { MemoryRouter } from "react-router-dom";
import { TemplatesWorkspace } from "./TemplatesPage";
import { unavailableApiClient } from "../api/unavailableApiClient";
import type { ApiClient } from "../api/ApiClient";
import type { DraftView, TemplateView } from "../api/types";
import type { Result } from "../api/errors";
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
        (x: any) =>
          ["select", "input"].includes(x.type) &&
          x.props["aria-label"] === label,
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
    await change("模板来源节点", "source");
    await change("模板来源节点", "other");
    await act(async () => {
      resolveSource({ ok: true, value: draft });
    });
    assert.equal(control("模板来源节点").props.value, "other");
    assert.equal(
      control("模板来源 outbound").findAllByType("option").length,
      2,
    );
    await change("模板来源 outbound", "http");
    await change("模板名称", "new");
    await click("从已保存来源创建模板");
    assert.equal(creates, 1);
    await change("模板名称", "newer");
    await act(async () => {
      resolveCreate({ ok: true, value: { ...view, id: "stale-template" } });
    });
    assert.equal(control("模板名称").props.value, "newer");
    assert.equal(control("当前模板").props.value, "");
    assert.doesNotMatch(
      JSON.stringify(renderer.toJSON()),
      /stale-template|must-not-render/,
    );
    await click("从已保存来源创建模板");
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
    await click("从已保存来源创建模板");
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
    assert.equal(control("模板来源节点").props.value, "");
    assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /old-type-failure/);
    await change("模板类型", "outbound");
    await change("当前模板", "template");
    await click("删除模板定义");
    assert.equal(
      renderer.root.findAll((x: any) => x.props.role === "dialog").length,
      1,
    );
    await click("取消待执行的模板操作");
    assert.equal(
      renderer.root.findAll((x: any) => x.props.role === "dialog").length,
      0,
    );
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
    const control = (label: string) => renderer.root.find((x: any) => ["input", "select"].includes(x.type) && x.props["aria-label"] === label);
    const change = async (label: string, value: string) => {await act(async () => {control(label).props.onChange({target: {value}});});};
    const click = async () => {await act(async () => {renderer.root.findAllByType("button").find((x: any) => x.children.join("") === "从模板创建并保存 node").props.onClick();});};
    await change("当前模板", view.id);
    await change("模板目标节点", "target");
    await change("模板目标 API 地址", " literal API ");
    assert.equal(renderer.root.findAll((x: any) => x.props["aria-label"] === "模板新标签").length, 0);
    assert.equal(renderer.root.findAll((x: any) => x.props["aria-label"] === "模板来源 inbound").length, 0);
    await click();
    assert.deepEqual(inputs, [{type: "node", target_node_id: "target", api_address: " literal API "}]);
    await change("模板目标 API 地址", "new literal");
    await act(async () => {resolveInstance({ok: true, value: {type: "node", template_id: view.id, template_version: 2, draft: savedDraft}});});
    assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /中心已保存草稿/);
    assert.equal(control("模板目标 API 地址").props.value, "new literal");
    await click();
    await act(async () => {resolveInstance({ok: false, error: {phase: "fetch", cause: "backend_error", message: "safe SQL failure", code: "INTERNAL_ERROR", requestId: "node-sql-request"}});});
    assert.equal(control("模板目标 API 地址").props.value, "new literal");
    assert.match(JSON.stringify(renderer.toJSON()), /node-sql-request/);
    await click();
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
    const control = (label: string) => renderer.root.find((x: any) => ["input", "select"].includes(x.type) && x.props["aria-label"] === label);
    const change = async (label: string, value: string) => {await act(async () => {control(label).props.onChange({target: {value}});});};
    const click = async (label: string) => {await act(async () => {renderer.root.findAllByType("button").find((x: any) => x.children.join("") === label).props.onClick();});};
    const dialogs = () => renderer.root.findAll((x: any) => x.props.role === "dialog");
    await change("当前模板",view.id); await change("模板目标节点","target");
    await change("模板目标 API 地址"," literal replacement "); await change("节点模板操作","replace");
    await click("核对完整替换");
    assert.equal(inputs.length,0); assert.equal(dialogs().length,1);
    assert.match(JSON.stringify(renderer.toJSON()),/replace-template|target alias|19|Inbounds|Outbounds|Core|RawPatch/);
    assert.doesNotMatch(JSON.stringify(renderer.toJSON()),/never-render-secret/);
    await click("取消替换"); assert.equal(inputs.length,0); assert.equal(dialogs().length,0);
    await click("核对完整替换"); await change("模板目标 API 地址","changed"); assert.equal(dialogs().length,0);
    await click("核对完整替换"); await change("节点模板操作","instantiate"); assert.equal(dialogs().length,0);
    await change("节点模板操作","replace"); await click("核对完整替换");
    await click("确认完整替换并保存");
    assert.deepEqual(inputs,[{type:"node",target_node_id:"target",api_address:"changed",replace_document:true}]);
    await change("模板名称","edited");
    await act(async () => {finish({ok:true,value:{type:"node",template_id:view.id,template_version:4,draft}});});
    assert.doesNotMatch(JSON.stringify(renderer.toJSON()),/中心已保存草稿/);
    await click("核对完整替换"); await click("确认完整替换并保存");
    await act(async () => {finish({ok:false,error:{phase:"fetch",cause:"backend_error",message:"safe failure",code:"INTERNAL_ERROR",requestId:"replace-failure"}});});
    assert.equal(control("模板目标 API 地址").props.value,"changed"); assert.match(JSON.stringify(renderer.toJSON()),/replace-failure/);
    await click("核对完整替换"); await click("确认完整替换并保存");
    await click("取消待执行的模板操作");
    await act(async () => {finish({ok:true,value:{type:"node",template_id:view.id,template_version:4,draft}});});
    assert.doesNotMatch(JSON.stringify(renderer.toJSON()),/中心已保存草稿/);
    await change("模板目标 API 地址","retry"); await click("核对完整替换");
    await click("确认完整替换并保存");
    await act(async () => {finish({ok:true,value:{type:"node",template_id:view.id,template_version:4,draft}});});
    assert.match(JSON.stringify(renderer.toJSON()),/中心已保存草稿/);
    assert.equal(renderer.root.findAllByType("a").some((x:any)=>x.props.href==="/nodes/target/xray"),true);
    await click("核对完整替换");
    await act(async () => {renderer.update(<MemoryRouter><TemplatesWorkspace client={{...client}}/></MemoryRouter>);});
    assert.equal(dialogs().length,0);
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
    listTemplates: async () => ({ok: true, value: [view, {...view, id: "second"}]}),
    getTemplate: async id => ({ok: true, value: {...view, id}}),
    getDraft: async id => ({ok: true, value: draft(id)}),
    createTemplate: async input => {creates.push(input); return {ok: true, value: view};},
    instantiateTemplate: async (id, input) => {instances.push({id, input}); return new Promise(resolve => {resolveInstance = resolve;});},
  };
  let renderer: any;
  try {
    await act(async () => {renderer = create(<MemoryRouter><TemplatesWorkspace client={client} /></MemoryRouter>);});
    const control = (label: string) => renderer.root.find((x: any) => ["select", "input"].includes(x.type) && x.props["aria-label"] === label);
    const button = (label: string) => renderer.root.findAllByType("button").find((x: any) => x.children.includes(label));
    const change = async (label: string, value: string) => {await act(async () => {control(label).props.onChange({target: {value}});});};
    const click = async (label: string) => {await act(async () => {button(label).props.onClick();});};
    await change("模板来源节点", "source");
    assert.deepEqual(control("模板来源 outbound").findAllByType("option").map((x: any) => x.props.value), ["", "empty", "unfinished"]);
    for (const id of ["empty", "unfinished"]) {
      await change("模板来源 outbound", id);
      await change("模板名称", id);
      assert.equal(button("从已保存来源创建模板").props.disabled, false);
      await click("从已保存来源创建模板");
    }
    assert.deepEqual(creates, ["empty", "unfinished"].map(id => ({type: "outbound", name: id, source_node_id: "source", source_outbound_id: id})));
    await change("模板目标节点", "target");
    await change("模板新标签", "new ordinary");
    const labels = ["模板目标依赖", "模板目标拨号代理", "模板目标下载拨号代理"];
    assert.deepEqual(labels.map(label => control(label).props.value), ["", "", ""]);
    assert.equal(button("从模板创建并保存 outbound").props.disabled, true);
    await change(labels[0], "dependency"); await change(labels[1], "common");
    assert.equal(button("从模板创建并保存 outbound").props.disabled, true);
    await change(labels[2], "download");
    assert.equal(button("从模板创建并保存 outbound").props.disabled, false);
    await click("从模板创建并保存 outbound");
    assert.deepEqual(instances, [{id: "ordinary", input: {target_node_id: "target", tag: "new ordinary", dependency_outbound_id: "dependency", dialer_proxy_outbound_id: "common", download_dialer_proxy_outbound_id: "download"}}]);
    await click("取消待执行的模板操作");
    assert.deepEqual(labels.map(label => control(label).props.value), ["", "", ""]);
    await act(async () => {resolveInstance({ok: true, value: {template_id: "ordinary", template_version: 1, outbound_id: "late-instance", draft: draft("target").draft}});});
    assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /中心已保存草稿|late-instance/);
    for (const [label, value] of [["模板来源节点", "source"], ["模板来源 outbound", "empty"], ["模板目标节点", "other"], ["当前模板", "second"]]) {
      await change(labels[2], "download"); await change(label, value);
      assert.equal(control(labels[2]).props.value, "");
    }
    await change(labels[2], "download"); await click("刷新模板和节点");
    await change("当前模板", "ordinary");
    assert.equal(control(labels[2]).props.value, "");
    await change("模板目标节点", "target");
    await change(labels[2], "download"); await change("模板类型", "inbound");
    await change("模板类型", "outbound"); await change("当前模板", "ordinary");
    assert.equal(control(labels[2]).props.value, "");
  } finally {
    if (renderer) await act(async () => {renderer.unmount();});
  }
}
