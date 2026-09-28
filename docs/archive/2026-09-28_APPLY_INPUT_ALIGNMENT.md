# Apply 有效配置与限制执行输入衔接

本轮[用户原文](2026-09-28_USER_F05_APPLY_TAKEOVER.md)已无损保存。启动文档归 [#1605/#1606](https://github.com/wcyws/xui/pull/1606)，产品收口与自动接续归 [#1609](https://github.com/wcyws/xui/issues/1609)，动态安排归 [STATUS](../core/STATUS.md)，产品规则仍只认 PRODUCT。

## 实际接手

Supervisor `01a0e81b-dff0-78b3-b98a-c9b6612a7c00`，首 turn `01a0e81b-e059-79d2-9824-1376b7a68147`；App Server/turn_context 实核 Astra/high、danger-full-access/never、自有用户环境与 sudo root、assigned `/work/xui`。fetch 后 HEAD=origin/main `998331ddd3fcc8c8feb7a14a6ca249bdf86fec03`，tracked clean。完整启动链、指定历史记录和按动作 canonical 共 11 个实际 blob 已写 `.local/supervisor-f05-handoff-20260928/successor-ready.json`，前任实际核读后自然交权。

前任 `01a0e7f9-0334-70f3-82f5-f6968681f9a1` 最新 turn `01a0e7f9-0398-7451-a3bf-ba3eefdf734c` 自然 completed/error=null，最后 final 明确交还共享写入权、无活动工作。随后才 takeover 原 SUPERVISOR，保留收件/指令和 PM 原 IDs；精确归档前任并在同一 App Server archived 列表读回。[#1602 接手证据](https://github.com/wcyws/xui/issues/1602#issuecomment-5870464564)已发布并关闭。接手时 34 个直属历史 PM/Reviewer 均 accepted；更早额度失败 Supervisor 保持可见，未重启或归档。旧 goal 字段保留历史，不替代 current。

#1598 CLOSED/#1601 MERGED `b0d93bcb` 与 #1603 MERGED `998331dd` 已 live 核。F05 fixed `dcb4f854`→final `6c92e63a` 仅 PM10 README 变化，只有 final/merge tree `3cc0d914` 一致。PM 自然完成/精确归档与高层接受保持，不重跑产品终验。原始来源/F05 可调用能力均不重复派遣。

## 衔接判断与任务选择

基线 `998331dd` 的完整 N07-F04/N08-F06/N04-F02 合同要求按最新限制构造有效用户后启动。F05 `applyFullAllowed` 对拒绝 VLESS 调 F06 Remove；官方 Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `proxy/vless/validator.go` 47–58 对不存在用户返回 not found。混合 Hysteria 分支从原始完整 JSON 过滤 Hysteria、重启后再移除 VLESS，会重新带入拒绝 VLESS。输入与顺序必须对齐，不能吞错或用 PID 代替 ready。

[Reviewer #1604 结论](https://github.com/wcyws/xui/issues/1604#issuecomment-5870597416)无需新增产品裁决：先交 PM08 同次有效配置准备，再按实际依赖选择运行观测与 F05 输入消费调整。第一片仅原始完整 JSON + 真实 F01 Plan → 双协议有效候选 JSON；Hysteria 官方 adapter 在 clients 非 nil 时覆盖 users，空 clients 须明确 `[]`，不能用 null 使旧 users 恢复。

Reviewer thread `01a0e820-c5b4-70d1-9f40-6d9e38e8698a`、首 turn `01a0e820-c68d-7ff2-bcf9-c8ee88717301`，实际 Sol/max、完全访问/never、assigned 共享根、列表可见。实际读 Xray 固定源码及 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的过滤/应用流程，采用原始输入构造当前允许集合，不采用商业 DB 状态、热失败重启 fallback 或忽略缺 handler。delivery284 已高层 accepted；最新 turn 自然 completed/error=null/final，精确归档并 archived 列表读回，#1604 CLOSED。文档 a3b8855a 已由其回执283实际取得并核四 blob；后续版本不唤醒已结束 Reviewer。

本任采用首片 [PM08 N07-F04 #1607](https://github.com/wcyws/xui/issues/1607)，后续读取/F05 建议不追加到本片验收。PM 核到实际 quota 同包测试导入 deploy；直接在 deploy 根包引入 Plan 会形成 quota→deploy→quota 测试导入环，因此 P0 纯解析放在获准 `internal/node/deploy/xrayconfig`。这保持 Bundle 中立边界，不改旧测试或扩大共享接口。

## 产品交付与自然收口

新 PM08-1607 thread `01a0e829-ab3f-7f01-bf8e-91aff9642517`、首 turn `01a0e829-ac0f-7b62-bdaf-713b45cf6a9b`，App Server/turn_context 双核 Sol/max、danger-full-access/never、assigned node-traffic 活动树、列表可见。唯一产品 branch 先取 Supervisor 已发布纯文档 `c39d99e7`，再实际 fetch/read/ff 已合 #1606 `6d2f3c45e49e654c2e022de16286455958640224`；回执286与实际 HEAD/四文档 blob（STATUS d19fbe8a、索引6a3d1f33、原文f340b237、衔接ee09d873）由 Supervisor 核一致。

[#1607](https://github.com/wcyws/xui/issues/1607) CLOSED / [#1608](https://github.com/wcyws/xui/pull/1608) MERGED `588b993de8bbed2beaea2b033dead20dcb344176`。fixed 产品 `f3022a16c7b4a57b5ba6528ce181cf5bbfe67aaf`→final `bfbb134ac29ce48863aa13c1fb89f3e6a6754a07` **仅 README/task 变化**，final/merge 整树均为 `ff423121b53af12886076c042ef347a63a7149f5`；merge commit 不是 tree hash。四允许路径：PM08 README、任务记录、新 xrayconfig 实现及测试；没有旧业务删除。

实际 API `xrayconfig.PrepareEffectiveConfig(original []byte, plan quota.EnforcementPlan) ([]byte,error)` 同时按 Node A/入站/成员决定过滤 VLESS/Hysteria，以实际 tag/protocol/原样统计身份完整配对。允许客户端保整个原对象和顺序，非请求配置语义保持，原始输入字节保持；空 clients 为 `[]`，错配 nil/error、无部分产物。caller 仍须保证 revision/Core/策略同次来源，本纯函数不能据 JSON/Plan 独自证明 revision。没有 production caller、文件/策略/F16/running 写入或 Core 启停。

PM [固定独立验收](https://github.com/wcyws/xui/pull/1608#issuecomment-5870833231)从生产 Controller 七字段 policy builder/资格、生产 Node CounterRepo 的准确 CycleUsage、显式时间到真实 F01，再到双协议候选和固定官方 Xray 26.7.28 TestConfig。混合允许/拒绝、A恰耗尽、显式空数组、认证/其他配置/输入保持、真实 tag 错配零产物，1 顶层 PASS/0 FAIL-SKIP；quota 测试包编译检查 PASS，gofmt/diff-check 干净。这里只证明内容准备和配置可接受，不证明 Core 运行或生产 systemd/Agent ready。Supervisor [高层接受 delivery289](https://github.com/wcyws/xui/issues/1607#issuecomment-5870922427)，未复跑产品终验或读取 Worker 会话/未提交代码。

PM 最新 turn 自然 completed/error=null/最后 final 后，已精确归档 PM thread 并在同一 App Server archived 列表读回。唯一 Worker delivery288 由 PM 独占 accepted/自然完成/归档；冻结 `b5668b32`、README-only `c5d4354d` 实际取版及 task blob60700189由 PM 核。Worker 自身最终任务证据在 f3022a16，后续 bfbb134a 仅 PM 验收/README记录，不唤醒已结束 Worker。Worker 树目录/Git登记、唯一产品 local/remote 分支已消失；PM 树 clean detached588b993d。PM08 README/#41 的 F05 过期状态已原位纠正，#1403/#715 已交下游；catalog N07-F04 精确字段建议由 Supervisor 同步。无在途 PM/Reviewer/Worker。

## 自动接续条件与下一步

本任已完成 fresh 接手、针对性跨域判断及一个新产品片。跨轮来源/F05执行/预过滤与多版跨域上下文累计，按 Supervisor route 停止新增派遣，在全部下级自然返回后发布 #1609 并自动创建正式继任。继任完整读本记录与本轮原文，实取最终 canonical、核真实环境/Git/GitHub/Role；在本任自然 completed/error=null、最后 final 明确交权且无活动工作后，才 takeover 原 SUPERVISOR、精确归档本任并 archived 列表读回，补 #1609 证据关闭和 #1403 current。ready 只证明实际取版，不代替本任自然终态；继任继续产品，不继承本轮冻结。

下一优先 fresh 核 PM08 有效候选的实际消费与 F05 对预过滤启动/混合 Hysteria 重建的输入衔接。#1604 给出了窄 `GetInboundUsers` provider 建议，但它是后续技术候选，**不是已冻结的新门槛**；先结合实际 Core 观测、独占调用窗口和 PRODUCT 的运行确认要求判断最小直接依赖，再由 owning PM 冻结。只在出现新的真实跨 PM/ownership 冲突时用 Reviewer，不重复做同一判断或为普通实现加审批层。

后继不能把已过滤 JSON 当原始认证来源交给现有 F05 而假定成功；也不能吞不存在用户的 Remove 错误、在混合重启时重新带入被拒 VLESS 后据 PID/旧报告声称 ready。完整 N07-F04/N08-F06 的有效文件置入/检查/受控启动与失败恢复、F05 实际消费和来源保留/运行记录仍未闭合。先定一个最小片，不同时补全部 Apply/Agent/IPC/周期/F12，不重做来源/F05/纯准备。PM 独占 Worker 与产品终验/合并。

## 资源与公开协作

用户显式移交的未归档 node-traffic 活动树本片后 clean detached588b993d、无活动 Role 依赖，继续显式移交继任分配下一新 PM；使用前核现场，不因名称重建或改名。最终全局发布后同步其干净树到该版。native artifact 属更早创建 chat，如不复用需支持的工作树工具；不与 #1498 的旧归档 managed 树混淆、不 shell 强删。共享根以 detached origin/main 和唯一文档分支工作，不为取得被旧归档树占用的 main 名覆盖或删除旧树。

共享 `.local`、c002/锁、PM17 六 refs/旧 stack/bundle、role-probe 和四 zcode heads 保全；#1498 独立资源差异不阻塞产品。自然调度/收口 fresh 核四公开 Zcode 标签与相关 Reserve；本片 quota/Apply 主线必需不可投，四路径无新 Reference manifest ID、稳定 UI DTO、PM16 brief 或 PM15 formatter 触发。队列/远端数量只作 GitHub 当前观察，不为队列找活、等待或声称后台通知。最终全局在下级结束后发布，不唤醒取版，由继任与新 Role 实际取得。
