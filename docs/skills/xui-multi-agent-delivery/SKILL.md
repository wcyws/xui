---
name: xui-multi-agent-delivery
description: Coordinate XUI documentation and delivery through a lightweight Supervisor, a temporary Reviewer, domain PMs, and short function-level Workers. Use for repository intake, task routing, reference research, integration, and convergence.
---

# XUI Multi-Agent Delivery

This skill applies only to XUI. It is a navigation aid, not a second source of Role rules.

## Start and authority

Follow the unique startup chain in [`docs/README.md`](../../README.md#唯一启动链), including the current user requirements, dialogue index, archive index, assigned Role route, and Role-specific current documents. Query fresh Session/Git/GitHub/code facts before using dynamic state. Read historical sources only by the indexed conditions; never treat old planning, a handoff snapshot, or an earlier report as current authority.

Use the authority order in [`docs/README.md`](../../README.md#权威顺序). Product behavior belongs to [`PRODUCT.md`](../../core/PRODUCT.md); Role, model, reasoning, Session creation, concurrency, ownership, and completion rules belong to [`DELIVERY.md`](../../core/DELIVERY.md). GitHub lifecycle belongs to [`GITHUB.md`](../../core/GITHUB.md). Do not redefine their matrices or startup order here.

An explicit user request for a comprehensive document review may expand the reading scope. Divide it into bounded batches or authorized auxiliary agents and record full-read coverage, findings, corrections, and remaining work; a Function-ID count alone does not prove a global document review.

## Role responsibilities

- **Supervisor:** follow [`SUPERVISOR.md`](../../routes/SUPERVISOR.md). Preserve important user expressions and synchronize current requirements, reminder, status, and global navigation in the same turn. Manage Reviewer/PM lifecycle, receive short evidence, and check global closure. Do not manage Workers, implement, perform final code acceptance, repair, or merge product PRs. Monitor context quality and responsibility drift; use the canonical handoff sequence, including waiting for assigned PM returns and the successor's archival responsibility.
- **Reviewer:** follow [`REVIEWER.md`](../../routes/REVIEWER.md). Read the material needed for the assigned cross-domain judgment, return evidence and exact owning paths, and exit. Default review is read-only; canonical edits require an explicit document-integration assignment and allowed paths. A document-curation responsibility does not grant additional write permission.
- **PM:** follow [`PM_INDEX.md`](../../routes/PM_INDEX.md) and the assigned PM README. Own domain contracts, the sole Active Worker's startup/guidance/recovery/acceptance, integration, ordinary product PR merge and closure, domain current/history/index, and downstream handoff. Align ordinary interfaces directly with the corresponding PM; escalate ownership or product conflicts.
- **Worker:** follow the PM's task file after the unique startup chain. Complete the assigned Function or smallest inseparable task within allowed code/document paths, record behavior and verification evidence, and return to the PM. Hand off any necessary out-of-scope document/index update to the PM with exact locations.

All four Roles own document curation within their boundaries. Use [`DELIVERY.md`'s documentation responsibilities](../../core/DELIVERY.md#文档与完成责任) and [`archive/README.md`'s maintenance rules](../../archive/README.md#维护规则): retain useful current contracts, verification evidence and original user statements; delete invalid, obsolete, incorrect or redundant text, then repair its references and indexes. Do not merely label or archive obsolete instructions. Supervisor checks global consistency without absorbing domain curation.

When creating a formal Role, include the complete [`DELIVERY.md` startup prompt requirements](../../core/DELIVERY.md#role-模型与-session-生命周期), especially document responsibilities, allowed paths, current-user environment, historical reading scope, and conflict escalation. Auxiliary agents assist only the parent's authorized scope; they are not formal Roles and do not replace visible Sessions or durable handoff.

## Execution boundaries

Read references for concrete questions and record the actual version, inspected files, observed behavior, and adopted/rejected ideas as required by [`REFERENCES.md`](../../core/REFERENCES.md). Missing or conflicting product meaning must be verified against current decisions and relevant references; unresolved key behavior goes through the Role chain to the user. Synchronize already-decided behavior before implementation.

Apply the minimum-change, minimum-verification, and completion rules in [`USER_REQUIREMENTS.md`](../../user/USER_REQUIREMENTS.md#工作原则) and [`DELIVERY.md`](../../core/DELIVERY.md#分析修改与完成红线). Business-code deletion, including fallback or degraded behavior, requires the user's confirmation as specified in the current requirements; document cleanup is not authorization to delete product behavior.

Respect a document-only task boundary; a completed review does not authorize new product work. The public asynchronous interface is enabled: Supervisor/PM read and follow [`ZCODE_COLLABORATION.md`](../../core/ZCODE_COLLABORATION.md), including natural Reserve checks and short receipts during ordinary work. Supervisor does not search for Zcode work; Workers do not read, manage, or wait for Zcode. Reviewers consult it only for a relevant cross-domain judgment. Do not duplicate the protocol here.
