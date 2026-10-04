# PM17 Diff Reference

- 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`：实读 `frontend/src/components/form/JsonEditor.tsx` 的 readOnly/view 处理、`hooks/useXraySetting.ts` 的 fetchXrayConfig/saveMut/saveAll、`pages/xray/XrayPage.tsx` advanced JSON 与显式 Save。采用显式后端读取/保存分离、只读 JSON 值展示；不采用保存即重启、默认模板、普通 JSON.parse 对大数的舍入或新的 CodeMirror 依赖。其页面没有本题 immutable applied Diff。
- Remnawave panel `79a7542f5929734a67b8bfb5c381261aff0d9584`：实读 `docs/learn-en/config-profiles.md` 配置对象与 Node/Inbound 关联；backend `b22970cc88481a7e278b5767721672a18f8b2ada` 实读 `src/modules/config-profiles/entities/config-profile.entity.ts` 和 `repositories/config-profile.repository.ts` create/findByUUID/update。采用配置实体 ID/创建时间与明确引用关系；拒绝 mutable profile update/关联重读作 XUI immutable 历史，拒绝其通信/商业流程。本题不用当前身份重建原revision。
- [wI2L/jsondiff](https://github.com/wI2L/jsondiff/tree/cc662875ff5888a22ab73d512826040d81b67811) `cc662875ff5888a22ab73d512826040d81b67811`：实读 `differ.go` compareObjects/compareArrays、`equal.go` JSON 类型与 json.Number 文本 equality、`pointer.go` 转义。采用 sorted key union、原位数组、缺 key 与 null 分开、UseNumber；只写本题展示差异的最小实现，拒绝 LCS/rationalize/factorize/move/copy/可执行patch框架及新依赖。没有复制源码。
- [RFC6901](https://www.rfc-editor.org/rfc/rfc6901) sections 3/4：实读 JSON Pointer `~0/~1` 与数组索引语义，用于显示精确路径。业务对象按现稳定 ID 对齐，不能把配置数组顺序集合化。

遵循 [REFERENCES](../../core/REFERENCES.md)/manifest 用途，实际 checkout 已核；不更新共享 pin，不新增 Reference ID。读取摘录与哈希只在 PM 自有 `.local/pm17-draft-diff-1837/`。
