# N08-F02 ValidateBundleTarget

接口：`NewBundleTargetValidator(meta MetaReader)`；`ValidateBundleTarget(manifest bundle.Manifest) error`；MetaReader 为 `GetMeta(key string) (string, error)`。

当前冻结合同见 [PM07 #1171](../../PM07/workers/bundle-single-config-1171.md)：只接受 `bundle.xui/v2`，检查 schema 与非空目标 Node，exact 读取 deploy-owned `node.id` 并匹配。Manifest 带 revisionId/Core 元数据，但本函数不校验 payload/Core/策略语义。v1 旧 stage-only 请求按 schema unsupported 拒绝，不解释为立即生效；旧 Slot 校验及专属错误删除。

只读，不创建或关闭 DB，不拥有策略/运行配置状态。metadata 错误保留 cause，不冒充 target mismatch；既有非 Slot 错误分类、NODE_BUNDLE_TARGET_VALIDATE 诊断保留，context 为 schema/node_id/revision_id/phase。node.id 已由 PM01 InitNode 生产生命周期提供，不是 provider blocker。

实现路径 `internal/node/deploy/bundle_target.go`。PR #64 是历史 exact metadata key/count、cause、只读与 DB integration 证据；新合同交付与验证由 #1171 唯一任务记录承接，不能据此宣称完整 Apply 完成。永久 owner PM08，本次仅授权 PM07 集成最小直接消费者迁移。
