# 现存core-neutral Bundle接口

`internal/contracts/bundle`由PM07唯一维护，消费者为PM08；业务payload保持opaque `json.RawMessage`，contracts只依赖stdlib。

现存有效Core中立边界：Manifest.CoreType/CoreVersion wire为core_type/core_version；KindCoreConfig=core-config；MediaTypeCoreConfig=application/vnd.xui.core-config.v1+json；Bundle.CoreConfig()、TrafficPolicy()和同kind替换。旧Xray专名API已被替换。

现有容器wire为 `{"manifest":...,"components":[...]}`，SchemaVersionV1=`bundle.xui/v1`。但现存代码的Slot/SwitchAfterApply和stage-slot/switch不符合当前单配置目标；这不是继续使用它们的合同。后续实现必须按PM07 README与PRODUCT迁移目标/配置标识和Apply结果，不复制旧A/B字段或兼容承诺。

PR #690、merge `6e0861f37db0a62d0d57ec473cfbd5b7c68d774e`记录Core元数据与opaque配置round-trip、同kind替换、现存错误行为及Node直接consumer测试通过；该证明不代表新Push/Apply编排已实现。

验证记录对应所列交付版本；本轮只整理文档，未重跑产品测试。当前分工和产品语义见 [PM README](../README.md)。
