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
    references: { dependency_required: false, dialer_proxy_required: false },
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
