# PM00 第二轮文档复查（#1310）

父任务 [#1303](https://github.com/wcyws/xui/issues/1303)，领域 [tracking #17](https://github.com/wcyws/xui/issues/17)。原阅读基线 `307a6767c3ca72f7de418ed07d88d5d94340e921`；交付集成基线 `e9d51041d707c8eaf3d1f0de88ec743fce864af6`（Reviewer #1313 已合并）。两基线之间产品代码未变。本报告仅记录本领域实际内容复查，不表示全仓或产品端到端验收。

## 逐文件实际范围与结论

原有39份Markdown全部逐份读取正文；下表为原基线的完整行范围（含空行），不是扫描计数推断。修订后的内容按下表问题再核对；删除的是失效状态、执行权限与错误消费说明，不搬旧快照。有效未实现规划、产品合同、Reference与必要验证保留。

| 文件（相对PM00） | 原全文行范围 | 内容判定/处理 |
|---|---|---|
| [README.md](README.md) | 1–159 | 重建全部任务索引；删除前任Session/起步派遣与旧轮状态；分清已接API、独立服务与未完主链。 |
| [c00-f02-open-controller-db-50.md](c00-f02-open-controller-db-50.md) | 1–22 | 修正待合并及migration/transaction未来状态；保留DB生命周期与固定验证。 |
| [workers/C01-F27.md](workers/C01-F27.md) | 1–34 | 保留九字段Task Create、事务/唯一约束及queued输入合同；已有C06-F01消费说明有效。 |
| [workers/C01-F28.md](workers/C01-F28.md) | 1–32 | 将RunTask/Retry/Get标为已实现消费者，保留C06-F07/C26-F09规划与只读Get合同。 |
| [workers/C01-F29.md](workers/C01-F29.md) | 1–31 | 删除RunTask未实现/terminal drift；保留SetPhase/CancelTask未实现和事务readback合同。 |
| [workers/C01-F34.md](workers/C01-F34.md) | 1–89 | 删除失效派遣/RED执行段；纠正Dashboard不读Task，保留排序裁决、Reference与固定验证。 |
| [workers/C02-F56.md](workers/C02-F56.md) | 1–77 | 修正已merge/closed；删除旧Session/路径许可，保留九字段DTO、cause与真实装配证据。 |
| [workers/C02-F76.md](workers/C02-F76.md) | 1–58 | 修正已merge/closed；删除错误启动链/root环境/等待PR；保留limit和列表数据流。 |
| [workers/C06-F01.md](workers/C06-F01.md) | 1–33 | 说明Retry已消费且Create不自动调用RunTask；保留其他有效规划caller。 |
| [workers/C06-F02.md](workers/C06-F02.md) | 1–70 | 删除旧等待与terminal drift；保留registry重复错误/lookup及实际runner消费，生产注册未接。 |
| [workers/C06-F03.md](workers/C06-F03.md) | 1–44 | 返回Task/error、失败写入尝试与原cause说明精确化；删除旧权限/上报指令，保留执行与验证。 |
| [workers/C06-F08.md](workers/C06-F08.md) | 1–48 | 替换已删除source引用；删除旧Ready/归档指令；保留新旧Task不变性与固定验证。 |
| [workers/C06-F09.md](workers/C06-F09.md) | 1–95 | 删除旧未合并与派遣；明确已接C28-F04/Task HTTP，保留error slice修复证据。 |
| [workers/C06-F10.md](workers/C06-F10.md) | 1–53 | 消除未来F56/映射措辞和旧权限；保留Get seam/cause与SQLite验证。 |
| [workers/C28-F01-production-composition.md](workers/C28-F01-production-composition.md) | 1–46 | 修正UI→HTTP调用方向、补NodeRepo.List(C01-F10)，删除旧startup状态；保留固定2007/16-route验证的原始范围。 |
| [workers/c00-f01-controller-config-644.md](workers/c00-f01-controller-config-644.md) | 1–49 | 保留有效配置wire/优先级/失败合同和固定交付；catalog配置字段不一致列入跨域剩余。 |
| [workers/c00-f02-foreign-keys-correction-130.md](workers/c00-f02-foreign-keys-correction-130.md) | 1–12 | 删旧Worker文档许可，保留每physical connection foreign_keys合同及验证。 |
| [workers/c00-f03-nodes-composition-140.md](workers/c00-f03-nodes-composition-140.md) | 1–29 | 删已结束RED停止/等GREEN指令，核实#140/#141与真实append；保留nodes provider合同。 |
| [workers/c00-f03-run-controller-migrations-78.md](workers/c00-f03-run-controller-migrations-78.md) | 1–23 | 删除仅2001错误当前状态，说明完整definitions和2008；保留唯一runner/error/lifecycle。 |
| [workers/c00-f04-build-controller-172.md](workers/c00-f04-build-controller-172.md) | 1–39 | 当前装配含Client/Node/Draft/Task，补owned SSH pool清理；旧#173边界只作为该次变更范围。 |
| [workers/c00-f05-f06-embedded-command-652.md](workers/c00-f05-f06-embedded-command-652.md) | 1–58 | 修正真实Snapshot reader和PM16构建脚本已交付；保留原binary smoke及其当时nil reader边界。 |
| [workers/c00-f05-f06-start-controller-646.md](workers/c00-f05-f06-start-controller-646.md) | 1–51 | 补StartController清理owned SSH pool；删除空交接标题，保留caller资源与optional polling合同。 |
| [workers/c00-f05-https-coordinator-650.md](workers/c00-f05-https-coordinator-650.md) | 1–72 | 保留固定双transport协调、TLS、cancel/wait及既有验证；未发现需改产品语义。 |
| [workers/c00-f05-startup-preflight-648.md](workers/c00-f05-startup-preflight-648.md) | 1–80 | 说明cmd真实consumer已存在，保留key/TLS加载、失败cause与固定验证。 |
| [workers/c01-f01-migrate-45.md](workers/c01-f01-migrate-45.md) | 1–70 | 删除旧未push/待PR状态和无需求seam扩展建议；保留Up cancellation实际限制与验证。 |
| [workers/c01-f02-withtx-52.md](workers/c01-f02-withtx-52.md) | 1–31 | 修正未来repository与Ready措辞，删旧执行归属；保留事务/rollback/panic合同。 |
| [workers/c01-f03-backup-controller-db.md](workers/c01-f03-backup-controller-db.md) | 1–40 | 纠正caller方向与已存在PR，删旧许可/启动段；保留WAL negative control及原实现证据。 |
| [workers/c01-f05-health-48.md](workers/c01-f05-health-48.md) | 1–32 | 修正C00-F02/C01-F02未来状态；保留单连接可回滚Health探针合同。 |
| [workers/c02-f01-build-router-165.md](workers/c02-f01-build-router-165.md) | 1–48 | 删除当前仅6路由断言，更新真实19入口；保留原credential切片与固定验证。 |
| [workers/c02-f01-c00-f04-node-create-composition-320.md](workers/c02-f01-c00-f04-node-create-composition-320.md) | 1–57 | 删除当前7路由/无运行入口错误状态；保留Node创建provider/错误链和原测试修正。 |
| [workers/c05-f02-host-key-provider-migration-integration.md](workers/c05-f02-host-key-provider-migration-integration.md) | 1–70 | 删除旧stack目标/启动权限；明确五项2005只属于固定验证，保留两次negative control及保全边界。 |
| [workers/common-result-error.md](workers/common-result-error.md) | 1–76 | 已落地HTTP映射不再列未完债；保留共享Result/DomainError合同与验证。 |
| [workers/concrete-http-server-631.md](workers/concrete-http-server-631.md) | 1–73 | 保留真实listener五秒shutdown和nil reader smoke；本文件没有声称当前cmd缺reader。 |
| [workers/controller-runnable-config-startup-contract-640.md](workers/controller-runnable-config-startup-contract-640.md) | 1–142 | 更新PM16构建consumer与Dashboard独立可用性；补owned SSH pool，保留完整配置/启动目标。 |
| [workers/dashboard-summary-router-wiring-627.md](workers/dashboard-summary-router-wiring-627.md) | 1–43 | 保留注入与GET adapter合同、RED/GREEN固定证据；持续polling仍不属于此接线。 |
| [workers/draft-compile-composition.md](workers/draft-compile-composition.md) | 1–46 | 删除旧启动/许可/放行，修正当前路由数量；保留12字段输出、同次读取/无写和独有Reference验证。 |
| [workers/draft-get-composition.md](workers/draft-get-composition.md) | 1–44 | 删除旧启动/许可/停止，核实merge；保留F08失败初始化持久边界和独有Reference验证。 |
| [workers/draft-patch-composition.md](workers/draft-patch-composition.md) | 1–49 | 删除旧启动/许可/停止与已完成跨owner待办；保留版本、四组presence、真实重开和Reference验证。 |
| [workers/http-common-adapters.md](workers/http-common-adapters.md) | 1–84 | 删除wire待router文档化债与旧扩展建议；纠正写失败保证，明确GET不decode、保留envelope合同。 |

## 源码与合同核对范围

- 启动链全文：docs/README、USER_REQUIREMENTS、USER_DIALOGUE索引、archive/README索引、PM_INDEX、PM00 README；DELIVERY/GITHUB/ZCODE_COLLABORATION全文已读。恢复时确认这些全局入口/协议与原基线无差异，最新用户对串行与允许路径的要求优先。
- 源码全文：`internal/controller/app/{controller,migrations,start_controller}.go`、`cmd/xpanel-controller/main.go`、`internal/controller/tasks/{run,registry,get,list,retry}.go`、`internal/controller/httpapi/{router.go,tasks/handler.go,common/response.go}`、`internal/controller/drafts/{get,patch,preview}.go`、`internal/controller/dashboard/{recent_tasks,persisted_summary_reader}.go`、`migrations/controller/drafts/migrations.go`、`web/build-production.sh`。这些正文证明真实装配、资源归属、状态投影与provider调用，而非仅凭符号存在。
- 源码局部：`app/config.go:1–208,254–310`（wire/default/load/validate），`store/nodes/list.go:1–45`；Task/store其余文件与相关测试按符号/调用/测试名称定位，未声称全部源码全文复核。未修改的旧实现验证仍归其原固定提交，不冒充本轮重新执行。
- 产品局部：PRODUCT的产品定义/运行裁决/P0/中心保存应用/两层限制（1–80）、Task列表与Dashboard readiness（126–148）；STATUS全文用于能力/缺口对照。API_COMMANDS读取HTTP目标表、F17/F18/F20冻结及公共wire段。catalog README全文，FUNCTION_CONTRACTS和active CSV按C00-F01/F04/F05/F06、C01-F10/F27–F34、C02-F01–F07/F17/F18/F20/F56/F58/F76、C06-F01–F04/F08–F10、C28-F01/F04相关行定向对照；没有全文审核534项合同。#1313相关10行/3边差异已逐项对照。
- GitHub重新核验：#140 CLOSED；#46/#51/#53/#141/#173/#1042/#1098/#1101/#1104/#1107/#1112/#1121/#1156/#1165/#1280/#1286/#1296 MERGED。保留任务中已有fixed-head与独立验收链接，不重新调查已结束Role的运行状态。

## 已修正问题与有效剩余

RunTask已消费UpdateStatus，实际返回Task/error；失败handler的failed落库只是尝试，返回原error。HTTP只把domain success映射为succeeded。Task GET/List已装配，Create/Retry/registry/runner服务存在但生产调度、Retry HTTP、SetPhase、日志/events/artifact/取消仍未闭合。Dashboard已接NodeRepo.List+Snapshot reader，但cmd仍注入nil polling；不能把持久读侧当持续采集完成。

GET/PATCH/compile均已装配，与Reviewer #1313的四处Draft消费修订一致。GET缺行初始化且F08失败保留初始化；PATCH只保存中心；compile保持Draft/version/applied不变。完整UI/Profile、固定revision/Bundle、Apply与限制结果回报仍为有效跨领域目标。本轮未删除任何产品代码或有效规划。

下列共享catalog不在PM00允许路径内，交Supervisor后续定向处理，不能把本批称为全局清干净：

| 位置（e9d51041） | 事实与所需后继 |
|---|---|
| FUNCTION_CONTRACTS.md C00-F01:16,22；active_function_ownership.csv C00-F01:2 的responsibility/debug_event | 仍写SSH超时/轮询周期/工作目录和笼统“缺少字段使用默认值”，与已冻结runnable配置wire不符。实际config不暴露这些字段，启用transport的bind必须显式给出，坏的present值失败。应由catalog owner按PRODUCT与本领域#640配置表同步；本轮不自改。 |
| FUNCTION_CONTRACTS.md C06-F02:2770；active_function_ownership.csv C06-F02:174 output | 仍为“无”，实际RegisterHandler返回error且duplicate保留原handler；应同步函数返回合同。C00-F05→C06-F02、C06-F01→C06-F03的目标边仍保留，生产尚未接线不是删规划边的理由。 |
| FUNCTION_CONTRACTS.md C02-F01:1124、C02-F03:1155、C02-F76:2276；active CSV同ID及active_call_edges | C02-F76已由BuildRouter注册并调用WriteAPIResultContext，但目标图缺C02-F01→C02-F76与C02-F76→C02-F03；需owner同步两端和边。源码为router.go:71、tasks/handler.go:114–137。本轮未改调用图。 |

Reviewer已解决的Task/Dashboard GET假DecodeJSON、C28-F01→C01-F10真边、RunTask返回/terminal、Draft生产消费不再作为待办；本领域表述已一致。其他PM任务、外部Reference源码与全仓catalog没有纳入本轮全文复查。

## 本轮验证

- 现有针对性测试：`go test -count=1 ./internal/controller/tasks ./internal/controller/app ./internal/controller/httpapi ./internal/controller/httpapi/tasks -run 'TestTaskRunner|TestTaskRetrier|TestRunControllerMigrations|TestBuildControllerComposes(Draft|Task)|TestBuildRouter(Task|Draft|Dashboard)'`，使用当前用户Go 1.27.1。tasks/app/router选中测试全部通过；httpapi/tasks该筛选没有选中测试，不能算该包测试通过。没有新增测试或跑全产品矩阵。
- 该验证与源码核对共同覆盖真实SQLite runner/retry、生产迁移、Draft/Task装配及router传递；没有声称重新执行旧binary smoke、整个UI或Apply主链。
- Markdown相对链接/锚点、全文任务索引、diff-check和只修改PM00文档的范围检查，结果记录于本任务PR自审。旧保全ref/stack未操作；无文档修复遗留债。最终merge、tracking与分支/工作区事实由#1310/#17保存。
