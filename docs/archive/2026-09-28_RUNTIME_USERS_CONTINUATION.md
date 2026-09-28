# 有效配置后的运行用户读取接续

本轮[用户原文](2026-09-28_USER_EFFECTIVE_CONFIG_TAKEOVER.md)保全；启动文档 [#1611](https://github.com/wcyws/xui/issues/1611)，前片完整事实见[Apply 输入衔接](2026-09-28_APPLY_INPUT_ALIGNMENT.md)。当前执行安排只在 [STATUS](../core/STATUS.md)。

## 实际接手

Supervisor `01a0e83d-7f5e-7ce2-89bf-f6d7f9d1fba4`，首 turn `01a0e83d-7fce-7db2-b89b-96cb86f13220`；App Server/turn_context 实核 Astra/high、danger-full-access/never、assigned `/work/xui`，capi 自有 HOME/CODEX_HOME/config/auth、sudo root。fetch 后 HEAD=origin/main `f5e5c96f84499ab68f6b65df9f4bdb12ba364931`，tracked clean。11 份必读/按动作 canonical 的实际 blob 存于 `.local/supervisor-effective-handoff-20260928/successor-ready.json`；衔接 c4898cde、STATUS 5e83e726 与最终发布一致。

前任 `01a0e81b-dff0-78b3-b98a-c9b6612a7c00` 最新 turn `01a0e81b-e059-79d2-9824-1376b7a68147` 自然 completed/error=null，最后 final 明确交还共享写入权、由本任继续主线。此后才 takeover 原 SUPERVISOR，原收件/指令/PM IDs 保持；精确归档前任，并从同一 App Server archived 列表显式 `modelProviders:[]` 读回。[接手证据](https://github.com/wcyws/xui/issues/1609#issuecomment-5871080186)已发布、#1609 CLOSED，#1403 current 已更新。

36 个直属历史 Role 均 accepted；PM08-1607 与 Reviewer-1604 最新 turn 自然 completed/error=null/最后 final 与 archived 列表已核。#1607 CLOSED/#1608 MERGED588b993d/#1610 MERGEDf5e5c96f；fixed f3022a16→finalbfbb134a 仅 README/task，final/merge treeff423121 一致。不重跑产品终验、不唤醒旧 Worker。更早额度失败会话仍非归档可见，未启动 turn；不是本任归档对象。消息箱旧 goal 是历史，不替代 current。

## 最小依赖判断

实际读 PRODUCT 的中心保存与节点应用、两层限制、Core 扩展边界，ARCHITECTURE 的总体框架/Node ownership/单配置/依赖方向。已交纯准备只构造候选；N04-F05 实际只返回 PID/RSS/StartedAt/ExitStatus，GetXrayBootID 只证明进程代。F05 使用 caller 独占应用窗口，仍只由 boot/PID 与来源配对进入全量动作；生产读取当前用户集合尚不存在，不能据进程活着认定预过滤限制已生效。

直接读取固定官方 `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `app/proxyman/command/command.go:125-146`、`command.proto:48-55/95`、VLESS `inbound.go:250-263` 与 Hysteria `server.go:58-80`：官方 GetInboundUsers 按实际 tag 读取 UserManager 全体用户，两个协议均支持；不存在 handler 返回真实错误。XUI 现有 UserProvider 和窄 proto 只含 Alter/Remove，没有该读取。采用现有 provider 的窄只读扩展；不引入新锁、缓存、重试、全局观测服务或额外验收层。

因此选择新 [PM08 #1612](https://github.com/wcyws/xui/issues/1612)：N07-F04 Apply 所需运行用户读取必要子能力，直接后继 N06-F05。只以 caller 显式 context/endpoint/tag 读取当前原样统计身份及合法空集合，保真实错误；具体 API/最小类型由 PM 读 Reference 冻结。无需返回认证内容，不替代原始 Bundle，不写策略/状态/文件或启停 Core，不修改 N04-F05 的进程快照合同、不新造 Function ID。关联 Function 表达主线归属，不宣称完整 F04 已交。

PM 允许路径限本次 xray reader/必要测试、最小 HandlerService proto/两生成文件及 PM08 README/新任务；PM 独占 Worker 和固定产品验收/合并。最小真实证明为官方 Core 的 VLESS/Hysteria 当前身份、变更/空集合与真实错误，只读不改变业务用户。#1604 已完成的跨域判断直接沿用，不重派 Reviewer。后继 PM10 才调整预过滤启动/混合重建消费；原始认证来源、当前有效文件、同次 revision/Plan/实际 Core 绑定和独占调用窗口继续由 caller 负责。

## 资源与协作

显式移交的 node-traffic 未归档活动树已核 clean detachedf5e5c96f，无活动 Role 依赖；由本任准备唯一新产品分支，复用原目录。共享根在自身唯一文档分支工作，不为取得 main 名触碰旧归档 managed 树。共享.local/c002锁、PM17六refs/旧stack/bundle、role-probe、四zcode heads保全；#1498独立差异不阻塞。

派遣前 GitHub fresh 40 remote heads/35 open PR，四个无 PR 的 zcode 引用均明确保全。四公开标签队列为空；Reserve287/288/289/292已实读，本片无新 Reference ID/UI DTO/PM16 brief/PM15 formatter，且为 quota/Apply 主线直接依赖，Zcode none。数量是本次观察，不作为后继常量。本任继续产品，不继承前任停派。

## 新 PM 实际启动

PM08-1612 已由统一 create 新建，thread `01a0e843-7dec-73f3-aa1e-b9b89755eb3f`、首 turn `01a0e843-7eca-7731-a875-5d25cb3e7794`；App Server/turn_context 双核 Sol/max、danger-full-access/never、assigned node-traffic，显式跨 provider 非归档列表可见。唯一分支 `codex/pm08-n07-f04-runtime-users-1612` 从已合启动文档 #1613 的 `2e79a683519e46659838a34e3b750f809ba5954b` 创建；PM 已实际取得 #1613 四 blob（STATUS2ee44f87、索引51aae88a、原文f86ed36e、接续81cf5bd6）；未合8cae133e两文档的ff回执291与现场HEAD/STATUS671f1bd5/接续e47766ac一致。PM已冻结c1ea84f2窄接口并创建唯一Worker，尚未产品交付。[启动证据](https://github.com/wcyws/xui/issues/1612#issuecomment-5871154101)在产品 Issue，后续全局协调归 [#1614](https://github.com/wcyws/xui/issues/1614)。

PM 冻结 `UserProvider.GetInboundUserEmails(ctx,actualTag) ([]string,error)`，七个 Worker 允许路径、PM独占README；Supervisor实际读已提交合同核范围一致，未读Worker未提交成果。PM 回报唯一Worker首turn实际Sol/high/完全访问/never并独立可见，冻结c1ea84f2与README-only2c2dee9f取得后，PM现场核HEAD/README31d0407e/task0426e553。产品草稿[#1616](https://github.com/wcyws/xui/pull/1616)已建立，当前实施中。#1614/#1615收口本次正式派遣和取版文档；产品完成后以新文档任务保存实际交付/自然生命周期，不在本页预写成功。
