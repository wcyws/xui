# 2026-08-30 C14-F07 gRPC surface 裁决原文

## Supervisor 提交的选项

> 1. 八字段完整 gRPC surface（推荐，与 pinned Xray-core 一致）
> 2. 仅 `serviceName/authority/multiMode` 三字段

## 用户原始回复

> 1

## Current 含义

用户选择八字段完整 surface。C14-F07 必须覆盖 `serviceName`、`authority`、`multiMode`、
`idle_timeout`、`health_check_timeout`、`permit_without_stream`、`initial_windows_size`、`user_agent`，
并以 pinned Xray-core `v26.7.28@5ca6f4b7` 的字段类型和 JSON 语义为准。
