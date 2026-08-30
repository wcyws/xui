---
name: xui-multi-agent-delivery
description: Route XUI work into the repository's current Supervisor, Reviewer, PM, and Worker documentation without duplicating project rules.
---

# XUI Multi-Agent Delivery

This skill is a route, not a second rule set.

## Start

1. Read [`docs/README.md`](../../README.md).
2. Follow its unique startup chain and the route for the assigned Role.
3. Use only the current documents named by that route and fresh Session/Git/GitHub/code facts.

## Canonical responsibility

- Role, Session, responsibility, concurrency, handoff, and document-maintenance rules:
  [`docs/core/DELIVERY.md`](../../core/DELIVERY.md)
- Supervisor-specific behavior: [`docs/routes/SUPERVISOR.md`](../../routes/SUPERVISOR.md)
- Reviewer-specific behavior: [`docs/routes/REVIEWER.md`](../../routes/REVIEWER.md)
- PM and Worker routing: [`docs/routes/PM_INDEX.md`](../../routes/PM_INDEX.md)
- GitHub lifecycle: [`docs/core/GITHUB.md`](../../core/GITHUB.md)
- Zcode public collaboration interface, only when current requirements say it is enabled:
  [`docs/core/ZCODE_COLLABORATION.md`](../../core/ZCODE_COLLABORATION.md)

Do not recover project rules from this skill, old prompts, `source/`, `archive/`, or hidden session memory. When these
links conflict, `docs/README.md` and the canonical documents it names control.
