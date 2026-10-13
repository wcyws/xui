# #2035 正常 System 系统包升级

- integrating Role：PM13-2035；上级SUPERVISOR。
- 唯一分支：codex/pm13-system-upgrade-2035；基线dc84000cbf25f9fea2d07b7281a815dc896bbf1a。
- 本节为Supervisor已公开能力授权；PM启动后按实际provider/官方来源冻结合同、最小文件清单和独立验收预期，再派唯一正式Worker。
- 原授权：`/work/xui/.local/supervisor-next-capability-20261013/assignment.md`；选择与自然边界：[公开记录](https://github.com/wcyws/xui/issues/1403#issuecomment-6138389177)。

# 正常 System 系统包升级完整能力

本文件是 Supervisor 对 integrating PM13 的能力授权，基线 `dc84000cbf25f9fea2d07b7281a815dc896bbf1a`。本轮唯一 SUPERVISOR 为 `01a13383-3ec3-7e70-b841-8360919e92f7`，assigned `/work/xui`，root 自有环境。具体 Issue、PM 标识与 assigned 树见同目录 selection.json / create-request.json；正式 PM 创建前已公开 #1403。

## 选择与自然周期

完成正常 System 明确 Node/升级模式及影响确认 → 既定 `POST /api/v1/nodes/{id}/system/upgrade` → 原九字段202 Task → 同库单Dispatcher/共享认证SSH执行标准 Debian 包升级 → 原Tasks真实阶段、stdout/stderr、退出/结果及重启提示 → 同DB-key新Controller/browser回看。两个明确模式沿 C25-F03 的 `upgrade/dist-upgrade` 原合同，不把普通升级、可调整依赖的升级或发行版跨版本迁移混称。不是仅交一个helper、handler或测试caller。

已有 apt索引刷新、准确kernel安装、GRUB默认设置、#2026真实新boot/系统观察、#2032正常LAN Docker控制链按版本复用。升级形成这些基础之上的完整日常运维结果，较独立任意命令/优化更直接接续当前运维目标。自动流量周期、可信readiness/history、Profile/完整内部VLESS及出站downloadSettings、完整Relay/证书签发续签/WARP、完整备份恢复/DD、使用中Node删除和其它Agent命令/生产周期分别留各owner，不混入本题。最新main/55开放Issue/25开放PR/36远端heads、全部Role排重，无在途本题；PM13 tracking仅保留缺口，没有活动系统升级实现。旧Zcode repository栈及accepted成果不重派。

本任周期：手动root接续已闭合后，推进本项完整能力、PM亲验/唯一产品PR与同PR文档、Worker自然收口、必要材料/Git保全及PM高层收口；到此按DELIVERY同Role自动交接，不追加不紧密业务延任。持续推进/无人值守/自动交接授权保持。压缩只自查，实际理解漂移按DELIVERY安全返回；在途子链未交回不换任。

## 职责与冻结边界

integrating PM13 唯一管理正式Worker、冻结实现合同、审固定成果、本人独立产品亲验、返修、合并和领域文档。Supervisor只核能力方向、必要跨域路径和高层闭环。PM00/PM03/PM13/PM16永久owner不变；不使用辅助agent。PM初始 `gpt-6.1-sol/max`、never/full、root自有HOME/CODEX_HOME/config/auth/socket。现Task/SSH/System接线明确，主要不确定点是标准升级结果与实际包变化的亲验，可由默认PM档独立冻结。

PM派Worker前先读完整适用current/Reference与实际provider，公开scope-frozen checkpoint、精确wire/输出/命令及错误合同、实际文件清单和本人独立验收预期后自主继续；普通技术不逐项请Supervisor审批。真实业务/授权冲突沿原链报告，不能让Worker猜关键产品选择。

- 只操作明确持久Node，模式必须用户明确确认，确认说明 `dist-upgrade` 可能调整依赖并移除包；按官方apt语义和实际原provider确定最小实现。不开放任意apt参数、修改sources/发行版目标、自动autoremove/purge或任意shell平台。apt索引刷新仍为现有独立显式操作，升级使用节点当前来源/索引，页面明确前提，不隐式重做整套操作。
- 单次非交互标准升级，配置文件/服务重启处理依据 Debian 标准、原kernel安装的适用做法及用户配置保全要求冻结。不得以强制/忽略认证/破坏包管理锁/伪造成功使验收通过。PM必须明确真实退出与升级后观察各自证明什么；退出0不许称所有包均最新、节点已重启或Core ready。重启需求有真实依据才陈述；未获得证据须未知/未确认，不能补false。后续重启仍由用户另行确认原#2026入口，不自动重启。
- 使用原caller-owned DB、TaskCreator/registry/单Dispatcher/Feedback/TaskLog和取消排空。新任务只接受本进程一次授权；页面关闭不取消后台，进程重开对旧queued/running保原退出/观察并标真实未知，不重放命令、不从payload恢复授权。缺退出证据不填0，真实非零和SSH中断分开；可能部分改变明确披露，不造事务回滚/自动重试。真实stdout/stderr与安全system接现有来源机制，不发明进度或另造Task平台。
- 正常System原Node/API来源/既有动作保持，相关POST局部pending至实际settle，取消零POST、换Node/API含ABA/迟到响应/卸载按当前风格隔离；原Task保存正确Node/kind与输入结果。失败显示原事实与显式后续操作，不自动retry。
- 升级允许节点系统包的真实必要变化；中心配置、身份、Binding、历史/账本/资格和Node持久配置/限制必须保全，正常运行计数变化如实记录。OS包/boot/System事实不冒已确认Core执行；不为本题清空状态、替换身份或绕过限制。

## 精确允许路径

Worker产品及必要测试仅以下文件；PM在派工前取实际需要的子集，不新增第二条实现分支/PR：

```
internal/controller/systemops/system_upgrade.go
internal/controller/systemops/system_upgrade_test.go
internal/controller/httpapi/systemops/system_upgrade.go
internal/controller/httpapi/systemops/system_upgrade_test.go
internal/controller/app/controller.go
internal/controller/app/controller_test.go
internal/controller/app/start_controller.go
internal/controller/app/start_controller_test.go
internal/controller/app/system_upgrade_production_test.go
internal/controller/httpapi/router.go
internal/controller/httpapi/router_test.go
internal/contracts/task/log.go
internal/contracts/task/log_test.go
cmd/xpanel-controller/system_upgrade_production_test.go
web/src/features/system/SystemUpgradePanel.tsx
web/src/pages/SystemPage.tsx
web/src/pages/SystemPage.test.tsx
web/src/api/ApiClient.ts
web/src/api/types.ts
web/src/api/restApiClient.ts
web/src/api/unavailableApiClient.ts
web/src/api/mockApiClient.ts
web/src/hooks/useApiData.ts
web/src/styles.css
web/tests/SystemPage.component.test.mjs
web/tests/restApiClient.contract.test.mjs
docs/pm/PM13/workers/system-upgrade.md
```

共享文件只作本题真实接线/消费及必要现有测试期望，log仅新具名source。现Task/SSH/store/schema、Agent、Node IPC、Dockerfile/build脚本和其余产品只读复用；不改业务/兼容/fallback或做抽象重构。确需新增路径先向Supervisor给具体路径、实际依赖和最小理由，一次补齐。删除业务代码必须沿链取得用户授权。

PM单写以下文档本题受影响段，同一产品PR完成；Worker只维护自己task的合同/交付证据，不能改global：

```
docs/pm/PM13/README.md
docs/pm/PM13/REFERENCE_NOTES.md
docs/pm/PM13/workers/system-upgrade.md
docs/pm/PM03/README.md
docs/pm/PM00/README.md
docs/pm/PM00/workers/task-feedback.md
docs/pm/PM16/README.md
docs/pm/PM16/PLAN.md
docs/pm/PM16/WEB.md
docs/pm/PM16/workers/c29-f13-system-page.md
docs/core/STATUS.md
docs/core/ARCHITECTURE.md
docs/core/PRODUCT.md
docs/core/DELIVERY_STAGES.md
docs/catalog/FUNCTION_CONTRACTS.md
docs/catalog/active_function_ownership.csv
docs/catalog/active_call_edges.csv
docs/catalog/API_COMMANDS.md
docs/catalog/reference_manifest.yaml
```

current替换本题失效缺口并保历史准确入口，不逐轮追加旧证明。PM13 README中“最终Docker/内外网部署尚未交”已被#2032部分交付事实取代，本题顺手精确修正为Docker/LAN已交及public/普通-p/TLS信任原证明限制，不重开#2032。

catalog可变主体 C25-F03、C02-F49、C29-F13、C00-F04/F05、C02-F01；直接provider导航 C05-F05、C06-F01/F02/F04/F05、C01-F07/F29/F30/F31/F34及公共C02-F02/F03，只同步本题真实caller/输入输出/source/恢复消费/最小证明与路径。双方CSV/MD/edge保持一致，constructor注入不冒业务调用，不改owner/points/永久owned paths。原C25-F03只有粗粒度合同，PM先完整核实际直接调用再冻结，不照旧planned关系造实现；N02-F17/N11-F02保持planned独立，不因SSH实现宣称Node IPC已交付。

## 验收、资源与材料

PM派工前确定独立新输入/Node/DB-key/升级前实际包状态与预期，优先先验证标准升级/结果证据及生产接线。Worker随固定结果交正常可运行Controller embeddedSPA、真实Debian/共享认证SSH升级材料、完整输入/预期/oracle与命令，PM审diff/provider及断言后用自己的新输入本人亲跑正常System→202→真实包变化→原Task SQL/HTTP/SSE/DOM→同DB-key新Controller/browser回看。不能只跑no-op已最新节点或只看PASS，也不必重写Worker工具、全量重跑旧accepted矩阵。

两模式的适用差异与真实包变化、真实失败/部分或未确认结果、旧任务不重放、明确保全和最小受影响Go/Web/normalbuild证明属于本题；PM按能力挑最小充分案例，不以测试数量或历史矩阵作为gate。退出0、重启提示与实际OS/Core状态的证明分开；如需要重启消费，复用已accepted #2026而不重做整套GRUB/新boot专项。

唯一远端操作者为本题PM，Worker仅按PM明确安排同一VM时段操作，不并行写Node。用户Node `10.1.2.22/root` 任意用途/破坏授权保持，密码只读 `/work/xui/.local/user-resources/node-test-vm-20261012.json` 的受限profile，不在提示/日志/Git中泄露；优先同VM而不是新建同类VM。资源事实由PM fresh只读核后决定，不能复用旧PID或启动旧题失败脚本。

宿主 `10.1.2.3/wcyws` 仅 `/volume2/docker/test/` 可写，test外全部只读，尤其默认Docker `/volume1/@docker/` 的zerotier/devbox/smartdns/clash不可变更；sudo不放宽。#2032独立test daemon与容器已停，约15GB可再生缓存已清、约1.2GB原件保留。如本题必要恢复Docker测试，仅PM根据 `/work/xui/.local/pm00-controller-docker-2032` 最终包/README及最终launch-private.sh fresh核精确资源、write backing、只读sys挂载后在test内恢复，不直接调用默认daemon。普通可运行LinuxController可用于本题独立验收，Docker已验包按原版本复用，不重复要求Docker发布矩阵。只证明LAN/现linuxamd64，不制造公网/普通-p/生产TLS信任声明。

一次性材料在本人assigned `.local/system-upgrade/`，closeout必要材料逐项保存到本题稳定根（PM明确映射），特别亲验binary/source/hash不得被后续build覆盖。保留失败原件，manifest只证完整性不替读正文或运行。不要重hash40GB/#2026及PM2032稳定全部材料。所有旧accepted、54历史普通ack、两旧accepted outbox、c002/PM17六refs/old-stack.bundle/1498和旧失件事实保持；禁止清理旧树/旧refs/原DB-key。

完整产品/PM本人亲验、唯一PR实际merge与Issue闭合、同PRcurrent/catalog、Worker自然非asyncfinal/completed-errornull/accepted/精确archive、Worker树/分支及必要资源保全闭合后，PM report delivered并立即自然final；给Supervisor短证据/原件入口/版本限制、本人clean assigned/已合唯一branch。Supervisor处理PM自身自然归档/资源Git及高层收口。未完安全交回用decision保同一任务，不能把setup/PRReady称交付。

## 启动与参考

按 docs/README唯一链，完整适用DELIVERY、PM_INDEX/PM13、PRODUCT/STATUS及ARCH适用段、WORKFLOW/GITHUB和ZCODE职责；先读本授权和真实Function完整CSV/MD/API、Task反馈与直接Task/SSH/System源码。普通技术由PM依参考择优，不用旧source覆盖current。

Supervisor已核Debian官方apt-get bookworm手册：upgrade保留需改变依赖状态的包，dist-upgrade可能移除包，二者须有正确索引；这是标准语义依据，不是已冻结具体命令/错误/重启提示实现。来源 https://manpages.debian.org/bookworm/apt/apt-get.8.en.html 。PM须按实际目标版本完整核适用apt/dpkg/非交互配置及重启证据来源，记录版本、采用/拒绝理由，明确本产品剩余选择；不把标准手册当运行证明。

首turn fresh核本人真实thread/非空turn/config/model/权限、assigned branch/HEAD、root自有HOME/CODEX_HOME/config/auth/gh/socket owner-mode（不输出秘密）、完整持久global/cwd归档/非归档分页。用自己的PM标识向SUPERVISOR report status；你已由正式create启动，不重复建自己。PM唯一正式create Worker，不使用辅助agent。

本题关键链跨Task生命周期/共享SSH/真实系统写入/production接线，当前无可划算独立Zcode包且四active标签无返回。主线不等待、不凑mock/旁包，不逐Function重复none；自然出现真实隔离包才由PM按协议冻结判断。
