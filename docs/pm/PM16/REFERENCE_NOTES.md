# 已有入站基础字段表单 — Reference

实际只读 checkout `/work/xui/reference_projects/MHSanaei__3x-ui`，HEAD `2730e4d071ae7d05225d44930463fccfa89b630e`。PM 实际读取 `frontend/src/lib/xray/inbound-form-adapter.ts` 及 `frontend/src/pages/inbounds/form/InboundFormModal.tsx` 的载入、基础字段、advanced、取消和保存链；manifest仅是定位，已核实际HEAD。

采用：已有入站明确身份，编辑模式 protocol 只读；基础字段独立组织；打开时取当前对象，取消不提交；明确提交后再走既有保存链，错误仍可见。现代表单仍保未绑定子树的思路适用于 XUI 当前本地高级 JSON。

拒绝：其 `coerceJsonObject` 把坏 JSON 变 `{}`、缺省/空网络补全、schema默认值、自动tag/随机端口/凭据/证书、协议切换和第三层入站流量；不采用 wire payload 拼 Core JSON、字段剪枝/trim/归一化、AntD/react-hook-form/Zod 或新依赖。没有复制 Reference 业务代码。

XUI 的 `InboundConfig`/`DraftInbound` 已承载 tag/listen/port/default_outbound_id。`NormalizeDraft` 只在原后端编译路径把空listen投影为 `0.0.0.0`，空default表示无显式映射；`CompileMinimalRouting` 以现有 outbound ID 查实际tag。UI不持久化这些默认、不替换dangling引用。使用原 lossless-json 对当前本地 inbounds 文本改明确字段，保未编辑值、大数和absent/null。完整行为及实际证据见 [本任务](workers/inbound-basic-form.md)。

实际编译器严格限制协议payload键：VLESS仅decryption/flow，HY2仅version=2；未知键仍可在local载体保留，但原编译返回错误，基础编辑不代修。PM生产证明按真实前提使用合法payload、现存sockopt字段及raw patch大数/null，组件另证明未知高级子树无损。只读 Xray-core HEAD `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 Freedom redirect 地址/端口语义用于双真实marker出站判定路由A→B，不改Reference或生成新业务默认。
