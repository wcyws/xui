# N08-F02 ValidateBundleTarget

现存接口：`NewBundleTargetValidator(meta MetaReader)`；`ValidateBundleTarget(manifest bundle.Manifest) error`；MetaReader为 `GetMeta(key string) (string, error)`。

有效职责是校验schema与目标Node，exact读取deploy-owned node.id并匹配；只读，不创建或关闭DB，不拥有策略/运行配置状态。metadata错误保留cause，不冒充target mismatch。

现有代码还校验Slot A/B，与当前单配置合同冲突；后续实现应删除该旧目标条件并消费当前Bundle配置标识，不能据旧v1/A、v1/B测试继续扩展旧管理流程。node.id已由PM01 InitNode生产生命周期提供，不再是未解决provider blocker。

实现路径 `internal/node/deploy/bundle_target.go`；PR #64记录exact metadata key/count、cause、只读和DB integration证明。当前文档不将这些旧测试等同于新合同实现完成。

验证记录对应所列交付版本；本轮只整理文档，未重跑产品测试。当前分工和产品语义见 [PM README](../README.md)。
