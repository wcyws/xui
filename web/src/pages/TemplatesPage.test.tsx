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
    await change("Template source Node", "source");
    await change("Template source Node", "other");
    await act(async () => {
      resolveSource({ ok: true, value: draft });
    });
    assert.equal(control("Template source Node").props.value, "other");
    assert.equal(
      control("Template source outbound").findAllByType("option").length,
      2,
    );
    await change("Template source outbound", "http");
    await change("Template name", "new");
    await click("Create template from saved source");
    assert.equal(creates, 1);
    await change("Template name", "newer");
    await act(async () => {
      resolveCreate({ ok: true, value: { ...view, id: "stale-template" } });
    });
    assert.equal(control("Template name").props.value, "newer");
    assert.equal(control("Current template").props.value, "");
    assert.doesNotMatch(
      JSON.stringify(renderer.toJSON()),
      /stale-template|must-not-render/,
    );
    await click("Create template from saved source");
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
    assert.equal(control("Template name").props.value, "newer");
    assert.match(
      JSON.stringify(renderer.toJSON()),
      /INTERNAL_ERROR|failure-sentinel/,
    );
    await click("Create template from saved source");
    await change("Template type", "inbound");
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
    assert.equal(control("Template type").props.value, "inbound");
    assert.equal(control("Template source Node").props.value, "");
    assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /old-type-failure/);
    await change("Template type", "outbound");
    await change("Current template", "template");
    await click("Delete template definition");
    assert.equal(
      renderer.root.findAll((x: any) => x.props.role === "dialog").length,
      1,
    );
    await click("Cancel pending template action");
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
    const click = async () => {await act(async () => {renderer.root.findAllByType("button").find((x: any) => x.children.join("") === "Instantiate and save node").props.onClick();});};
    await change("Current template", view.id);
    await change("Template target Node", "target");
    await change("Template target APIAddress", " literal API ");
    assert.equal(renderer.root.findAll((x: any) => x.props["aria-label"] === "Template new tag").length, 0);
    assert.equal(renderer.root.findAll((x: any) => x.props["aria-label"] === "Template source inbound").length, 0);
    await click();
    assert.deepEqual(inputs, [{type: "node", target_node_id: "target", api_address: " literal API "}]);
    await change("Template target APIAddress", "new literal");
    await act(async () => {resolveInstance({ok: true, value: {type: "node", template_id: view.id, template_version: 2, draft: savedDraft}});});
    assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /Central Draft saved/);
    assert.equal(control("Template target APIAddress").props.value, "new literal");
    await click();
    await act(async () => {resolveInstance({ok: false, error: {phase: "fetch", cause: "backend_error", message: "safe SQL failure", code: "INTERNAL_ERROR", requestId: "node-sql-request"}});});
    assert.equal(control("Template target APIAddress").props.value, "new literal");
    assert.match(JSON.stringify(renderer.toJSON()), /node-sql-request/);
    await click();
    await change("Template type", "inbound");
    await act(async () => {resolveInstance({ok: true, value: {type: "node", template_id: view.id, template_version: 2, draft: savedDraft}});});
    assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /Central Draft saved/);
    assert.equal(control("Template type").props.value, "inbound");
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
    await change("Current template",view.id); await change("Template target Node","target");
    await change("Template target APIAddress"," literal replacement "); await change("Node template action","replace");
    await click("Review complete replacement");
    assert.equal(inputs.length,0); assert.equal(dialogs().length,1);
    assert.match(JSON.stringify(renderer.toJSON()),/replace-template|target alias|19|Inbounds|Outbounds|Core|RawPatch/);
    assert.doesNotMatch(JSON.stringify(renderer.toJSON()),/never-render-secret/);
    await click("Cancel replacement"); assert.equal(inputs.length,0); assert.equal(dialogs().length,0);
    await click("Review complete replacement"); await change("Template target APIAddress","changed"); assert.equal(dialogs().length,0);
    await click("Review complete replacement"); await change("Node template action","instantiate"); assert.equal(dialogs().length,0);
    await change("Node template action","replace"); await click("Review complete replacement");
    await click("Confirm complete replacement and save");
    assert.deepEqual(inputs,[{type:"node",target_node_id:"target",api_address:"changed",replace_document:true}]);
    await change("Template name","edited");
    await act(async () => {finish({ok:true,value:{type:"node",template_id:view.id,template_version:4,draft}});});
    assert.doesNotMatch(JSON.stringify(renderer.toJSON()),/Central Draft saved/);
    await click("Review complete replacement"); await click("Confirm complete replacement and save");
    await act(async () => {finish({ok:false,error:{phase:"fetch",cause:"backend_error",message:"safe failure",code:"INTERNAL_ERROR",requestId:"replace-failure"}});});
    assert.equal(control("Template target APIAddress").props.value,"changed"); assert.match(JSON.stringify(renderer.toJSON()),/replace-failure/);
    await click("Review complete replacement"); await click("Confirm complete replacement and save");
    await click("Cancel pending template action");
    await act(async () => {finish({ok:true,value:{type:"node",template_id:view.id,template_version:4,draft}});});
    assert.doesNotMatch(JSON.stringify(renderer.toJSON()),/Central Draft saved/);
    await change("Template target APIAddress","retry"); await click("Review complete replacement");
    await click("Confirm complete replacement and save");
    await act(async () => {finish({ok:true,value:{type:"node",template_id:view.id,template_version:4,draft}});});
    assert.match(JSON.stringify(renderer.toJSON()),/Central Draft saved/);
    assert.equal(renderer.root.findAllByType("a").some((x:any)=>x.props.href==="/nodes/target/xray"),true);
    await click("Review complete replacement");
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
    await change("Template source Node", "source");
    assert.deepEqual(control("Template source outbound").findAllByType("option").map((x: any) => x.props.value), ["", "empty", "unfinished"]);
    for (const id of ["empty", "unfinished"]) {
      await change("Template source outbound", id);
      await change("Template name", id);
      assert.equal(button("Create template from saved source").props.disabled, false);
      await click("Create template from saved source");
    }
    assert.deepEqual(creates, ["empty", "unfinished"].map(id => ({type: "outbound", name: id, source_node_id: "source", source_outbound_id: id})));
    await change("Template target Node", "target");
    await change("Template new tag", "new ordinary");
    const labels = ["Template target dependency", "Template target dialer", "Template target download dialer"];
    assert.deepEqual(labels.map(label => control(label).props.value), ["", "", ""]);
    assert.equal(button("Instantiate and save outbound").props.disabled, true);
    await change(labels[0], "dependency"); await change(labels[1], "common");
    assert.equal(button("Instantiate and save outbound").props.disabled, true);
    await change(labels[2], "download");
    assert.equal(button("Instantiate and save outbound").props.disabled, false);
    await click("Instantiate and save outbound");
    assert.deepEqual(instances, [{id: "ordinary", input: {target_node_id: "target", tag: "new ordinary", dependency_outbound_id: "dependency", dialer_proxy_outbound_id: "common", download_dialer_proxy_outbound_id: "download"}}]);
    await click("Cancel pending template action");
    assert.deepEqual(labels.map(label => control(label).props.value), ["", "", ""]);
    await act(async () => {resolveInstance({ok: true, value: {template_id: "ordinary", template_version: 1, outbound_id: "late-instance", draft: draft("target").draft}});});
    assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /Central Draft saved|late-instance/);
    for (const [label, value] of [["Template source Node", "source"], ["Template source outbound", "empty"], ["Template target Node", "other"], ["Current template", "second"]]) {
      await change(labels[2], "download"); await change(label, value);
      assert.equal(control(labels[2]).props.value, "");
    }
    await change(labels[2], "download"); await click("Reload templates and saved nodes");
    await change("Current template", "ordinary");
    assert.equal(control(labels[2]).props.value, "");
    await change("Template target Node", "target");
    await change(labels[2], "download"); await change("Template type", "inbound");
    await change("Template type", "outbound"); await change("Current template", "ordinary");
    assert.equal(control(labels[2]).props.value, "");
  } finally {
    if (renderer) await act(async () => {renderer.unmount();});
  }
}
