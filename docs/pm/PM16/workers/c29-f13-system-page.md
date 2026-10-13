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

[#2044有限网络调优](../../PM13/workers/network-tuning.md#worker交付与pm独立亲验)新增初始空的唯一bbr-fq-tfo preset；review完整展示准确Node alias/id/host:port、net.core.default_qdisc=fq、net.ipv4.tcp_congestion_control=bbr、net.ipv4.tcp_fastopen=3及已保存SSH账号权限、运行/自有sysctl.d文件影响，Confirm仅一次原planned tuning POST/202 queued九字段Task，Cancel零POST。七操作apt/install/default/reboot/upgrade/command/tuning共用pending直到实际POST settle，来源/Node含ABA/list/Refresh/preset或输入改后改回/Cancel/unmount及互相review失效旧确认与迟到接受；原Task保精确Node/kind/链接，关页不取消后台、unknown不自动重试。Refresh重读真实Node列表及本Node只读kernel/default来源，不执行设置。

本题原Tasks消费真实五阶段/退出/null、before/after sysctl观察与marked regular自有file前后字节；三运行值准确且自有file字节回读才applied，实际持久写非0保已改变运行效果/partial，缺退出/观察为unknown，无自动回滚/重试。BBR新连接默认/passive继承listener、FQ不tc替换现接口、TFO3仍需应用socket支持，持久文件只是标准启动输入，不保证加速、重启后或所有连接/应用生效。PM本人不同派工前Cedar/Heron及两baseline、新normalbinary/DB-key正常SPA/真实SSH亲验成功和immutable真实write1 partial、SQL-SSE-DOM/同key新Controller-browser/14旧Task不重放、完整17表及远端配置账本字节保全已核，实际原件取#2044，旧证明仍各自按版本复用。

模板、其它运维写操作与独立Node IPC、旧rich Task及其它领域输出仍后继；有限preset不冒完整System完成。无应用retry/cache或production mock fallback。

## 原 Worker 证据（2026-09-06）

以下构建、contract/component 结果仅对应原交付版本，本轮没有运行产品测试或浏览器。

- Fresh frozen task head：`515981e2e54665a5b70d291aeee7050d8f474f2d`；task source base：`09059a7476a74d70a049ba96361c72664398b184`（`origin/main`）。两者分别表示冻结任务起点与源基线，不是同一 commit。
- 原 handoff head：`6edaf639631624d523f6c989372942fed46ddc01`；不是当前分支或合并 head。
- 实现链：`SystemPage → useNodes → ApiClient.listNodes → restApiClient.listNodes → GET /api/v1/nodes`；明确选择或 Refresh 后 `SystemPage → useAvailableKernels → ApiClient.listAvailableKernels → restApiClient.listAvailableKernels → GET /api/v1/nodes/{encodeURIComponent(nodeID)}/system/kernels`。生产 `ApiProvider` 仍默认 REST，无 mock fallback；页面仅有只读 Refresh，无安装、升级、重启或命令按钮。
- Exact implementation commit：`af4a0b1cfda5ef89dffcd4c10feb9bf43c46a9d9`；唯一 PR：[#1095](https://github.com/wcyws/xui/pull/1095)，目标 `main`，已关联 Worker Issue #1094 与 PM tracking #5；现已合并，merge SHA `a96f911e4d42df0331f0e1a5d91b3b5c6d228037`（本轮 fresh GitHub 核验为 MERGED）。
- 验证：`npm ci`、`npm run typecheck`、`npm run build`、`node tests/restApiClient.contract.test.mjs`、`node tests/SystemPage.component.test.mjs`、`git diff --check` 与 changed-path allowlist audit 均通过。component test 覆盖 SSR loading/empty/error/success 视图，并记录 SSR 未选择时零 kernel 请求。SSR 不执行 useEffect，不能替代浏览器选择/Refresh 请求次数验证；未选择短路另有源码 guard，单次 encoded GET 有 REST contract 证据。原交付未做真实浏览器事件 smoke，未引入 browser test dependency。本子集遗留项：无。

当前REST、固定apt Task与旧rich Task边界见 [WEB](../WEB.md#api-boundary)，领域目标见 [PM16 README](../README.md)；#2020和[#2022内核包安装](../../PM13/workers/kernel-install.md#pm-独立验收与收口)的真实运行/独立验收不借用上方原#1095的SSR证明。
