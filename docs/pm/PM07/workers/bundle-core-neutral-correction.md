# Core-neutral Bundle 历史技术证据

[PR #690](https://github.com/wcyws/xui/pull/690)、merge `6e0861f37db0a62d0d57ec473cfbd5b7c68d774e` 建立 Core 中立 envelope：CoreType/CoreVersion wire 为 core_type/core_version；KindCoreConfig=core-config；MediaTypeCoreConfig=application/vnd.xui.core-config.v1+json；Bundle.CoreConfig()/TrafficPolicy() 和同 kind 替换。业务 payload 保持 opaque json.RawMessage，contracts 只依赖 stdlib。该技术边界继续保留。

该版本 v1/Slot/SwitchAfterApply/stage-slot/switch 已由 [单配置 Bundle #1171](bundle-single-config-1171.md) 的 v2 合同替代；当前 wire、运行/恢复结果和验证见上述接口证据与 [PM README](../README.md)。共享类型仍由 PM07 唯一维护，PM08 消费。

历史验证覆盖 Core 元数据与 opaque 配置 round-trip、同 kind 替换、当时错误与 Node consumer；不代表新 Push/Apply 主链或限制执行完成。
