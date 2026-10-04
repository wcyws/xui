# PM17 Reference

## 历史恢复的实现依据

2026-10-04 在共享 Reference checkout 只读实核 tracked clean；本次观察在 PM `.local/pm17-revision-restore-1849/reference-checkouts.json`，pin 不变。

- 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`：实读 `internal/web/service/xray_setting.go:27–49`、`xray.go:145–240` 与 `frontend/src/hooks/useXraySetting.ts` fetch/save 流程。采用显式保存对象、中心配置与当下受管理 Client 组装分离及失败传播；拒绝模板 healing、默认注入、按 email 账本和保存即运行。其相关入口不是 XUI typed immutable revision restore，不能据此恢复整个 DB 或旧身份。
- Remnawave backend `b22970cc88481a7e278b5767721672a18f8b2ada`：实读 `src/modules/config-profiles/config-profile.service.ts:194–301` 与 `src/modules/users/queries/get-prepared-config-with-users/get-prepared-config-with-users.handler.ts:37–82`。采用配置实体独立、准备运行配置时查询当前用户；拒绝 mutable profile 替代 immutable history、自动节点更新、认证/模板修复、ACTIVE 过滤替代 XUI 独立资格或通信拓扑。panel `79a7542f5929734a67b8bfb5c381261aff0d9584` 仅核 checkout，backend 才是本次实现证据。
- XUI 原 provider：GetRevision 原 typed Frozen、PatchDraft 四组 version+1/readback、CompileFrozen 同次当前身份、Prepare 创建新的 revision 与原 Finalize/applied 是本次最短恢复链。旧 PR213 的纯读 Node 过滤、empty[]、UTC/错误无 partial 成果承接；其 revision_number/opaque payload 与旧 stack 不适用生产2009 typed schema，详情见 [合同](workers/revision-restore.md)。

## 已交 Diff 的依据

- 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`：实读 `frontend/src/components/form/JsonEditor.tsx` 的 readOnly/view 处理、`hooks/useXraySetting.ts` 的 fetchXrayConfig/saveMut/saveAll、`pages/xray/XrayPage.tsx` advanced JSON 与显式 Save。采用显式后端读取/保存分离、只读 JSON 值展示；不采用保存即重启、默认模板、普通 JSON.parse 对大数的舍入或新的 CodeMirror 依赖。其页面没有本题 immutable applied Diff。
- Remnawave panel `79a7542f5929734a67b8bfb5c381261aff0d9584`：实读 `docs/learn-en/config-profiles.md` 配置对象与 Node/Inbound 关联；backend `b22970cc88481a7e278b5767721672a18f8b2ada` 实读 `src/modules/config-profiles/entities/config-profile.entity.ts` 和 `repositories/config-profile.repository.ts` create/findByUUID/update。采用配置实体 ID/创建时间与明确引用关系；拒绝 mutable profile update/关联重读作 XUI immutable 历史，拒绝其通信/商业流程。本题不用当前身份重建原revision。
- [wI2L/jsondiff](https://github.com/wI2L/jsondiff/tree/cc662875ff5888a22ab73d512826040d81b67811) `cc662875ff5888a22ab73d512826040d81b67811`：实读 `differ.go` compareObjects/compareArrays、`equal.go` JSON 类型与 json.Number 文本 equality、`pointer.go` 转义。采用 sorted key union、原位数组、缺 key 与 null 分开、UseNumber；只写本题展示差异的最小实现，拒绝 LCS/rationalize/factorize/move/copy/可执行patch框架及新依赖。没有复制源码。
- [RFC6901](https://www.rfc-editor.org/rfc/rfc6901) sections 3/4：实读 JSON Pointer `~0/~1` 与数组索引语义，用于显示精确路径。业务对象按现稳定 ID 对齐，不能把配置数组顺序集合化。

遵循 [REFERENCES](../../core/REFERENCES.md)/manifest 用途，实际 checkout 已核；不更新共享 pin，不新增 Reference ID。读取摘录与哈希只在 PM 自有 `.local/pm17-draft-diff-1837/`。
