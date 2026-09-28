# F05 有效输入消费接续

本轮[用户原文](2026-09-28_USER_F05_INPUT_TAKEOVER.md)完整保全；前片事实见[运行用户读取接续](2026-09-28_RUNTIME_USERS_CONTINUATION.md)。当前指派只在[STATUS](../core/STATUS.md)。启动文档任务[#1619](https://github.com/wcyws/xui/issues/1619)，产品任务[#1620](https://github.com/wcyws/xui/issues/1620)。

## 实际接手与异常恢复

继任 Supervisor `01a0e857-897d-7110-9742-2245657a6caf` 本次 turn `01a0e887-678f-7151-9284-4b38482a8a3d`，App Server/turn_context 双核 gpt-6-astra/high、danger-full-access/never、assigned `/work/xui`，capi 自有 HOME/CODEX_HOME/config/auth、sudo root。fetch 后 HEAD=origin/main `8ee228430e2a33bb887045a91de3527957028d93`、tracked clean，仅原有.local；11份启动/指定/按动作文件实际 blob 与读取范围见 `.local/supervisor-runtime-users-handoff-20260928/successor-ready.json`。前片记录 blob ef75bc6e、STATUS de6680ad 实际匹配最终版。

前任首 turn `01a0e83d-7fce-7db2-b89b-96cb86f13220` 实际额度不足 failed，不能按预期说自然结束；本继任首 turn 亦曾额度中断，当前均沿原会话恢复。继任先写真实 ready，明确 takeover gate 尚未满足；用户随后告知已重启前任原对话。前任恢复 turn `01a0e889-180c-7323-9f40-d5b82a05f742` 自然 completed/error=null，最后 final 明确交还共享写入权后，本任才 takeover 原 SUPERVISOR，保留收件/待办/下级原 ID。

前任 `01a0e83d-7f5e-7ce2-89bf-f6d7f9d1fba4` 已精确归档，同一 App Server archived 列表显式 modelProviders=[] 读回；[真实接手证据](https://github.com/wcyws/xui/issues/1617#issuecomment-5872716370)已发布，#1617 CLOSED。37个直属历史Role均accepted，inbox空，无在途下级；PM08-1612最新turn/最后final/精确归档再次核实。更早额度失败会话保持原样，未恢复或误归档，不记产品RED；没有改provider/daemon。

## 当前最小依赖判断

实际读取 PRODUCT 中心保存与节点应用、两层限制、Core扩展边界；ARCHITECTURE 总体框架、单配置、Node ownership及依赖方向，F05/F08/F04适用合同与已提交源码。已交 `PrepareEffectiveConfig` 位于 deploy/xrayconfig 并 import quota；已交 `GetInboundUserEmails` 位于 xray，只返回原样统计身份。两者均为当前F05消费的真实前置，不重做provider。

固定官方 Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `proxy/vless/validator.go:47-58` 对缺用户删除返回真实not found；`app/proxyman/command/command.go:125-146` 支持按tag读取全体当前用户。现有F05全量分支仍删除全部拒绝VLESS；F08从原始完整JSON仅过滤Hysteria，再经N04-F09替换整份文件/重启，会重新带入拒绝VLESS。纯VLESS A恢复仅按旧revision/路径RestartActive也不能证明当前Plan。采用既有预过滤/真实读取能力解决这些已观察问题，不吞错、不增加观测框架或新验收层。已完成[#1604跨域结论](https://github.com/wcyws/xui/issues/1604#issuecomment-5870597416)作为依据，不重派同一Reviewer。

新PM10 #1620负责冻结一个N06-F05最小消费片，必要的F08输入调整属于同一直接调用链。保持同次原始完整JSON作为认证来源、当前有效候选与Plan/实际Core/API/boot/revision的配对及caller独占窗口；预过滤启动不重复删除/重建，混合重建先满足双协议限制再启Core并核真实用户。日常F06/F07及其真实错误保持；F16只记实际完成结果、错误保部分动作和cause，Complete不表示完整Apply/Agent ready。具体最小接口由PM实读Reference/现有分层自主选择，不机械引入quota→deploy反向导入环。

PM允许产品路径限quota的apply_enforcement_plan*.go、必要apply_hysteria_client_changes*.go和本片窄配对/调用证明，及PM10 README/新worker任务，exact allowlist由PM冻结。PM独占Worker、固定产品独立验收/返修/唯一PR合并与Worker自然收口；Supervisor仅高层核对、文档与PM生命周期。没有授权旧业务删除。必要证明只覆盖预过滤VLESS、混合重建前后限制、A恢复前提及真实错误/部分报告，不重复旧片全矩阵。

完整N07-F04/N08-F06的有效文件置入/检查/受控启停/失败恢复、F05 production caller、来源保留/真实运行记录、Agent/IPC/周期及F12继续由原owner后继，本片不包办；普通技术自主，新ownership/产品冲突才再上报或用针对性Reviewer。启动文档#1621已合15fa29087a8c4d2df47a79eba862fa7f81f496c5（doc dea3e387），四文档原文逐字比对、226本地引用/diff通过。随后在原node-traffic树准备唯一codex/pm10-n06-f05-effective-inputs-1620分支，新PM10-1620 thread01a0e88f-f8af-7f40-96b1-42df325a9a7d、首turn01a0e88f-f97c-7c52-926c-aa8795ad8ec1实际启动；App Server/turn_context双核Sol/max、danger-full-access/never、assigned cwd/基线一致，并显式跨provider列表读回。当前PM fresh/冻结中，尚无新产品交付，实际文档取得由PM回执。动态启动同步任务[#1622](https://github.com/wcyws/xui/issues/1622)。

## 资源与协作

node-traffic为用户明确继续移交的未归档工作树，fresh核clean detached8ee22843，无活动Role依赖；继续分配同目录与唯一新产品分支，不因名字重建/改名。共享根仅使用本人唯一文档分支，不为main名称碰旧归档managed树。共享.local/c002锁、PM17六refs/旧stack/bundle、role-probe、四zcode heads继续保全，#1498不阻塞主线。

本轮派遣前fresh 40remote heads/35openPR，除main外四个无PR heads均为指定保全zcode引用。四公开标签查询均空；Reserve287/288/289/292实读，无本片新Reference manifest/UI DTO/PM16 brief/PM15 formatter触发，quota/Apply主线不可投，Zcode none。数字仅为本次观察。

全局发布后只通知仍有未完成任务的相关Role，实际fetch/read/集成回执；不为最终协调文档唤醒已交付Worker。前片一次多余文档turn及纠正保持在原记录，不伪称历史无偏差。本任继续产品，不继承前任停派。
