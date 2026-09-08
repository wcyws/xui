# 2026-09-08 Task-list API ownership 用户裁决

## 选择语境

Supervisor 说明：后台已经能查询最近任务，但尚无前端可调用的列表接口；可选 PM09 的 Dashboard 专用
recent-tasks endpoint，或 PM00 的全局通用 Task-list API。

## 用户原始表达

> 2

## 当前有效含义

用户选择第二项：由 PM00 owning 的通用 Task-list API 承担 C28-F04 的 HTTP/UI adoption，Dashboard 复用
该接口，不新增 Dashboard 专用 recent-tasks endpoint。规范化产品合同见
[`../core/PRODUCT.md`](../core/PRODUCT.md#task-列表-api-ownership)。
