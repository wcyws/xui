# C29-F13 — SystemPage(nodeID)

- PM：PM16；tracking [#5](https://github.com/wcyws/xui/issues/5)；Worker Issue [#1094](https://github.com/wcyws/xui/issues/1094)
- 原交付 branch：`pm16/C29-F13-system-page`；source base：`09059a7476a74d70a049ba96361c72664398b184`；PR target：`main`

## 目标与合同

把 production `/system` 占位页替换为可用内核只读展示。页面先通过既有 `listNodes()` 获取持久 Node 列表并要求用户明确选择 Node；未选择时不请求内核。每次选择变化或手动 Refresh，恰好一次 bodyless/queryless `GET /api/v1/nodes/{encodeURIComponent(nodeID)}/system/kernels`。

成功响应按 backend 顺序显示且仅显示 `name`、`version`、`architecture`；合法空数组显示明确空状态。loading、backend error、network failure、非法 JSON/envelope/row 都必须可见；合法 backend error 的 `code`、`message`、`request_id`、可选 `details` 沿既有 structured error boundary 保留。production 默认仍为同源 REST；mock 仅允许显式 dev/test/demo 注入，无 fallback。

调用与数据链：`SystemPage → useNodes/restApiClient.listNodes → GET /api/v1/nodes`；选择或刷新后 `SystemPage → useAvailableKernels/restApiClient.listAvailableKernels → GET /api/v1/nodes/{encoded-id}/system/kernels → C02-F50 → C25-F04 → C05-F04`。

## 原交付实现路径

下列为原交付路径；其中 `web/README.md` 已迁为 [WEB](../WEB.md)。

- `web/src/api/types.ts`
- `web/src/api/ApiClient.ts`
- `web/src/api/restApiClient.ts`
- `web/src/api/unavailableApiClient.ts`
- `web/src/api/mockApiClient.ts`
- `web/src/hooks/useApiData.ts`
- `web/src/pages/SystemPage.tsx`
- `web/src/pages/index.ts`
- `web/src/App.tsx`
- `web/src/styles.css`
- `web/tests/restApiClient.contract.test.mjs`
- `web/tests/SystemPage.component.test.mjs`
- `web/README.md`
- `docs/pm/PM16/README.md`
- `docs/pm/PM16/workers/c29-f13-system-page.md`

## 范围与剩余目标

原#1095交付只包含可用内核只读展示，原合同与下方验证历史保持。当前正常System沿同一持久Node/production REST提供固定apt索引刷新、available准确三字段内核包安装、已安装内核实际GRUB菜单/default来源读取与full ID/snapshot影响确认、明确Node的一次标准重启、初始空upgrade/dist-upgrade模式及单次完整用户shell命令确认。各片独立运行与PM亲验证据分别取 [#2020](../../PM13/workers/apt-update.md#pm独立验收与交付)、[#2022](../../PM13/workers/kernel-install.md#pm-独立验收与收口)、[#2024](../../PM13/workers/kernel-default.md#worker-交付与-pm-验收)、[#2026](../../PM13/workers/node-reboot.md)、[#2035](../../PM13/workers/system-upgrade.md)与[#2041](../../PM13/workers/custom-command.md)；不扩写原#1095的SSR或只读证明。安装不等于运行，GRUB持久默认保env/其它菜单参数且next_entry仍优先一次；重启只有不同boot_id及同boot完整SystemInfo才rebooted，接受/断连/连通不足。包升级按明确模式保真实退出/前后对照及有来源kernel提示，不自动索引刷新/重启；单次命令保合法UTF8原文双流/退出与输出完整性，不套apt URI变换或以exit0推整个System/Core ready。

[#2044有限网络调优](../../PM13/workers/network-tuning.md#worker交付与pm独立亲验)保持初始空唯一bbr-fq-tfo preset；review完整展示准确Node alias/id/host:port、fq/bbr/3、已保存SSH账号权限及运行/自有sysctl.d文件影响，Confirm仅一次原planned tuning202 queued九字段Task。真实五阶段/exit/null、运行前后与marked regular自有file字节沿原Tasks；准确运行和file回读才applied，持久写非0保运行变化/partial，不rollback/retry。BBR新连接/passive继承listener、FQ不tc替换现接口、TFO3需应用支持，标准持久输入不保证加速/重启后/全连接或Core ready。#2044预先不同Cedar/Heron两基线、新normalbinary/DB-key亲验成功/immutable真实write1 partial及SQL-SSE-DOM/14旧Task不重放/17表与远端保全，按原版本复用，不借本题重述扩大证明。

[#2046明确组件清理](../../PM13/workers/provider-cleanup.md)新增初始空逐行完整.service和package:architecture；只用户明确输入有限准确目标，Prepare经原planned services/remove附属GET无body/零Task，显示实际完整before、真实包拥有unit关联、已知服务传播和全部APT具体删除包/版本/架构。额外目标blocked、不自动加入；ready snapshot才Review完整Node/账号权限/每项stop-remove及stop不禁自启、remove保配置、标准scripts/部分未知影响，Cancel零POST、Confirm仅一次原remove202 queued九字段Task。真实链为SystemPage/ProviderCleanupPanel→ApiClient/rest.prepareProviderCleanup→C02-F01→C25-F09→原NodeRepo/认证Run；POST removeProviderBloat→C02-F01→原Creator/单Dispatcher/Task→认证Run/RunStream stop、after_stop、标准remove/actual V3 dpkg前核范围→原Task/日志/Tasks。返回202只接受，不据零退出造完成。

apt/install/default/reboot/upgrade/command/tuning/cleanup八操作共享pending直到实际POST settle；prepare有独立reading，source/Node含ABA/Node-list/Refresh、所有输入改后改回、重新prepare、Cancel/unmount和其它操作选择/确认失效旧plan/review及迟到读/接受，不能从旧GET恢复Confirm。原Task保持准确Node/kind/链接，关页只中止读、后台继续、unknown不自动重发；各Refresh仍独立真实GET。清理Tasks完整保存before/after_stop/after、APT动作和阶段exit或null；after_stop确认inactive/MainPID0/Result success与启用保持后才卸包，所选包真实拥有unit且包removed/文件消失时，after如实not-found/null/缓存，不误报已确认包动作failed。真实非0保partial/已改变事实，缺退出/观察unknown；conffile保持，不disable/mask/purge/autoremove/rollback/retry，不承诺永久停止或任意标准脚本无副作用。#2046独立Cedar/Heron/Cormorant输入、正常生产亲验与完整保全/资源退出只取[唯一task](../../PM13/workers/provider-cleanup.md#worker交付与pm独立亲验)；原#1095与七旧能力证据按各自版本保持。

模板、其它运维写操作与独立Node IPC、旧rich Task及其它领域输出仍后继；八操作不冒完整System完成，无应用retry/cache或production mock fallback。

## 原 Worker 证据（2026-09-06）

以下构建、contract/component 结果仅对应原交付版本，本轮没有运行产品测试或浏览器。

- Fresh frozen task head：`515981e2e54665a5b70d291aeee7050d8f474f2d`；task source base：`09059a7476a74d70a049ba96361c72664398b184`（`origin/main`）。两者分别表示冻结任务起点与源基线，不是同一 commit。
- 原 handoff head：`6edaf639631624d523f6c989372942fed46ddc01`；不是当前分支或合并 head。
- 实现链：`SystemPage → useNodes → ApiClient.listNodes → restApiClient.listNodes → GET /api/v1/nodes`；明确选择或 Refresh 后 `SystemPage → useAvailableKernels → ApiClient.listAvailableKernels → restApiClient.listAvailableKernels → GET /api/v1/nodes/{encodeURIComponent(nodeID)}/system/kernels`。生产 `ApiProvider` 仍默认 REST，无 mock fallback；页面仅有只读 Refresh，无安装、升级、重启或命令按钮。
- Exact implementation commit：`af4a0b1cfda5ef89dffcd4c10feb9bf43c46a9d9`；唯一 PR：[#1095](https://github.com/wcyws/xui/pull/1095)，目标 `main`，已关联 Worker Issue #1094 与 PM tracking #5；现已合并，merge SHA `a96f911e4d42df0331f0e1a5d91b3b5c6d228037`（本轮 fresh GitHub 核验为 MERGED）。
- 验证：`npm ci`、`npm run typecheck`、`npm run build`、`node tests/restApiClient.contract.test.mjs`、`node tests/SystemPage.component.test.mjs`、`git diff --check` 与 changed-path allowlist audit 均通过。component test 覆盖 SSR loading/empty/error/success 视图，并记录 SSR 未选择时零 kernel 请求。SSR 不执行 useEffect，不能替代浏览器选择/Refresh 请求次数验证；未选择短路另有源码 guard，单次 encoded GET 有 REST contract 证据。原交付未做真实浏览器事件 smoke，未引入 browser test dependency。本子集遗留项：无。

当前REST、固定apt Task与旧rich Task边界见 [WEB](../WEB.md#api-boundary)，领域目标见 [PM16 README](../README.md)；#2020和[#2022内核包安装](../../PM13/workers/kernel-install.md#pm-独立验收与收口)的真实运行/独立验收不借用上方原#1095的SSR证明。
