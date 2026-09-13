# Reviewer 任务准备：单配置 Apply 共享合同

状态：Reviewer `01a0982d-2294-7a02-afd0-3d90b3d9aff0` 已完成，结论见[阶段 Review](REVIEW_2026-09-13_APPLY_CONTRACT.md)。协调记录：[Issue #1169](https://github.com/wcyws/xui/issues/1169)。

## 目标与界限

核对已合并的单运行配置合同与现存 Bundle/Node Apply 的跨 PM 差异，给出可执行的最小迁移切片、唯一 owner 与直接消费者。此次只读，不修改产品代码、不删除旧实现、不启动 PM/Worker；不得扩大为全仓重审或完整 Apply 实现。

## 启动要求

正式 Reviewer 使用 capi 项目、独立可恢复 worktree、`gpt-6-astra / medium`、完全访问，并保留当前用户自己的 HOME/CODEX_HOME/认证。先走 `docs/README.md` 唯一启动链及 `docs/routes/REVIEWER.md`，fresh 核对 assigned cwd、身份、模型、权限、main、GitHub 与实际代码。当前准备基线是 `0921f53a807c068008bfa3261e158037831b13b5`，不能把共享 `/work/xui` 的旧 HEAD 当最新基线；不得切换或清理共享工作区。

## 必要读取范围

- PRODUCT 的中心保存与节点应用、两层流量与限制；ARCHITECTURE 的 PM07/08/10 状态及文件 ownership；DELIVERY 的 Wave 2/3 与职责。
- PM07、PM08 README；只有直接消费者需要时定向读 PM10、PM09、PM17。
- active catalog 中 Bundle、N08-F01/F02/F03/F04/F05/F06、N07-F04、C19-F03 的合同与直接调用边；不要默认展开所有函数。
- 主线 `internal/contracts/bundle/bundle.go`、`internal/node/deploy/` 及相关实际消费者；定向核对 GitHub #7、#41 的旧 tracking 与相关已合并交付证据。

## 已核对线索

- PR #1168 已合并，Issue #1167 已关闭；最新主线为上述基线，任务列表未见活动 XUI PM/Worker。
- `internal/contracts/bundle/bundle.go` 中仍有 Slot 类型、Manifest.Slot、SwitchAfterApply、stage-slot 和 ApplyResult.Slot；这是现存代码事实，不改变用户已经确认的单配置目标。
- PM07 是共享 Bundle 唯一文件 owner，PM08 消费并拥有节点执行；PM10 提供独立策略。GitHub #7/#41 仍保留旧模型与 Slot 描述，不能照旧启动。

## 输出与完成要求

按 Reviewer 路由返回短证据：检查范围、主线 SHA/文件位置、已实现能力与差异、最小首个任务、Function ID 或必要共享合同组、owner/消费者、允许路径、输入输出、依赖与最小验证、应修订的 PM README/tracking/current 路由。

若迁移需要删除业务代码、fallback 或兼容流程，先列当前作用、删除原因与影响，交 Supervisor 取得用户裁决；本次只读任务不含删除授权。不要发明新产品选择、兼容层或兜底。缺少产品依据先定向核对已登记 Reference；已有迟报/SSH/离线裁决不重复询问。

Reviewer 对本次分析文档责任负责，但本次没有 canonical 文件写权限；把所需更新的精确位置与 owner 交还 Supervisor，结论完成后退出，不成为常驻审批层。Zcode 未启用。
