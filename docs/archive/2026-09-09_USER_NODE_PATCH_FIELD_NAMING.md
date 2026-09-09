# 2026-09-09 用户关于 Node PATCH 字段命名的原始裁决

## 语境

Supervisor 提议 C02-F11 PATCH 使用 `alias`、`host`、`ssh_port`、`credential_id`；字段缺失保持原值，
显式 JSON `null` 返回 invalid。用户同意行为方向，但要求字段名必须先查其他项目，尤其 Xray/sing-box，
不能由项目自行编造。

## 用户原话

> 同意, 不过字段名字最好去查一下其他项目怎么写的, 不要自己编造, 尤其是xray/singbox相关字段

## 当前有效含义

- 显式 JSON `null` 拒绝、字段缺失不修改的行为已获确认。
- 字段名必须先核对本项目既有 wire 和相关项目主源，不能凭空选择。
- Xray/sing-box 的字段只有业务语义相同时才可采用，不能把代理配置字段套到节点 SSH 管理接口。
- 主源核验与最终字段合同分别见
  [`../core/NODE_UPDATE_FIELD_RESEARCH.md`](../core/NODE_UPDATE_FIELD_RESEARCH.md) 与
  [`../core/PRODUCT.md`](../core/PRODUCT.md#node-修改合同)。
