# XUI 当前状态

- 文档版本：v3.7 P0
- 更新时间：2026-08-30
- GitHub：`wcyws/xui`
- 当前阶段：Controller 已可运行；Node IPC、deployment、流量/配额与自治主链尚未整体闭环。

## 当前工作锁

- 正式 Supervisor Session `01a052d9-ead5-7041-b8cf-3dab7c325819` 位于 `capi` host，系统分配 worktree
  `/home/capi/.codex/worktrees/9bea/xui`，模型 `gpt-5.6-sol` / reasoning `medium`。本 Session 使用当前 Linux
  用户自己的 HOME、Codex HOME、认证和 token，并具备 sudo/root 级权限能力；没有切换 Linux `root` 用户。
- 一次性 Reviewer `01a052db-6c43-7af2-ab7f-5a105ae8c1b5` 与 PM06
  `01a052e4-a93c-7be1-93a6-c463f08a9d57` 均已返回并归档；PM06 的唯一 Worker 也已归档。当前无 Active
  Reviewer、PM 或 Worker；原异常 Reviewer `01a0523d-4aee-7f50-97b4-afefaa3100e8` 继续保持
  visible/non-Active/未归档。
- Reviewer 已通过 #951 删除错误的 C17-F02 → C16-F09 inbound edge、保留 C17-F03 outbound edge。PM06
  C16-F07 `ValidateXMUX` 已完整收口：#952 CLOSED、#953 MERGED，product merge
  `ea8ebf2c806ec64cf626ba2202d7887ae1234150`，closeout #954 MERGED，durable main
  `4551730872eb1e66c45a853ef3cdc2e9fc4dfd75`；它已解除 C16-F08 的唯一依赖，但未启动后续项。
- 用户已要求本轮自然停止后暂停；当前冻结新调度，不创建下一 Reviewer/PM。恢复时以 fresh main、Role、
  GitHub、catalog 与 Zcode 公开接口重新判断，不从本快照直接启动 C16-F08。
- 当前 durable baseline 是 `4551730872eb1e66c45a853ef3cdc2e9fc4dfd75`；fresh 当前 main 仍须在每次派发前查询。
- 共享 `/work/xui` 已知落后且 dirty，只允许只读核验；任何新 Role 必须在创建流程分配的独立 worktree 工作。

## 近期已交付主链

| 能力 | GitHub 闭环 | 产品 merge / durable main |
| --- | --- | --- |
| PM04 C09-F08 node client view | #845 CLOSED；#846/#847 MERGED | `93f228e7e22747185967d8e025a9b8467ab454ec` / `621074bd9c5e66b68634f45712399d36d1fe626a` |
| C17 maps canonical Review | #849 MERGED；旧 Supervisor current #850 MERGED | maps provider 保持 C17-F01；edge `C23-F09 -> C17-F01` |
| PM06 C17-F08 canonical JSON | #851 CLOSED；#852/#853 MERGED | `d591b610c93fd30b3106c8e862b746149eab3a34` / `c8cd62c9983d14bcd5e3729eb578fa0ab2a466ad` |
| PM06 C17-F04 minimal routing | #854 CLOSED；#855/#856 MERGED | `93d3160c1bda7d2e4597baee6211057f30ae0d34` / `08343e0bad7c33cebb99d15f036c12611abcfb9f` |
| PM06 C15-F01 security constructor | #857 CLOSED；#858/#859 MERGED | `98bbccb80bea2e5dd132d938a0cf042cf1b9a6d0` / `70105b0c68289912c20014f907b6dcd7106a03df` |
| PM05 C12-F08 inbound validation | #860 CLOSED；#861/#862 MERGED | `d3e16098916582b0d68bc98cb5c48c9963d6ca36` / `de6dfd7f0eed95b7654ed845f6a7f3a8e637b242` |
| PM05 C12-F09 VLESS inbound IR | #863 CLOSED；#864/#865 MERGED | `3db5c63ac1949b0f438281f80d70b354c37389ea` / `2f2fc1ce63ab76bec78e3ac2285773994adbe106` |
| PM05 C12-F10 Hysteria2 inbound IR | #866 CLOSED；#867/#868 MERGED | `f90e8b5406c3438eae512fbe13b5dca5d020b552` / `cf8ee6e8003213303cb88bf6c91833c5ebf419b5` |
| PM06 C14-F05 XHTTP renderer | #869 CLOSED；#870/#871 MERGED | `f156234706f386ba2df1624474b0e51e9442b1d4` / `43aa049ab04aa2e17c514e773a4ac9454cb62471` |
| PM06 C14-F08 Hysteria renderer | #873 CLOSED；#874/#875 MERGED | `d615998b10bc92d9aee8cbf6d4beabf775443f9d` / `93fc1c3d355344bef799a4ac5ff8ea00daeb3481` |
| PM06 C14-F04 RAW renderer | #878 CLOSED；#879 MERGED | `22a19ebf305da68aa1c509c34624af24b3515d40` / `8a9fedc53df3feba1ddd5adbe72789fff2b00f42` |
| PM06 C14-F06 WebSocket renderer | #882 CLOSED；#883/#884 MERGED | `13691ae87eeb84f3dc427b4ea462ee3410fe7b67` / `aa3b824ff2f08a2c685fb0cb1d295edbbc470d56` |
| PM06 C14-F07 gRPC renderer | #889 CLOSED；#890 MERGED | `b8e94821e2fa39b20a2a1ca5351d48af3909e58d` / `b8e94821e2fa39b20a2a1ca5351d48af3909e58d` |
| PM06 C15-F02 security validation | #893 CLOSED；#894/#895 MERGED | `35cb37898e87fd2a61d69d57d61b5ac2a944ed84` / `9d57b31dfcf5aa88f7c501b3f310f826f1c48657` |
| PM06 C15-F04 REALITY renderer | #897 CLOSED；#898/#899 MERGED | `aced414419a4f3eeaf9d1d32894e0972456e087d` / `d99bdf7b18dcdc86362948092dcacd3fbebb89f1` |
| PM06 C15-F08 VLESS encryption fields | #901 CLOSED；#902 MERGED | `99ee1c9b18a3e8a477968489a4eb946585ab4db7` / `1e98eb4a69b4a321f03fb10c4108d066385e6e8f` |
| PM06 C16-F05 FinalMask validation | #906 CLOSED；#907/#908 MERGED | `f31001d614cee9022ff6615716d376cd50bfb32c` / `4768ff0ee873475bdef39846ac256e99bcee517c` |
| PM05 C13-F12 outbound validation | #910 CLOSED；#911/#912 MERGED | `b55f98c78c444ceaa5bb6bdd4cf3936efc2443f3` / `13b11c650a341f4e67fe08646240f9d9d96e0ba4` |
| PM05 C13-F05 Freedom outbound IR | #915 CLOSED；#916/#917 MERGED | `5c9db6f247663cd3fbdf3d6d8f2d89055f47efe5` / `3fa2e3a3b885a584237e0711b8e5266449b51035` |
| PM05 C13-F11 Blackhole outbound IR | #920 CLOSED；#921/#922 MERGED | `f88bcb5350213ada92b87147ff850e88e3568122` / `cd9b5eaddb503d54e1633ea250e34414b484d885` |
| PM06 C16-F06 FinalMask renderer | #928 CLOSED；#929/#930 MERGED | `2bf213f9d8495ca3602cb28447e62f1d44c42bb4` / `269c07456656447cca3583f06a504ffb4b0eb202` |
| PM05 C13-F07 Hysteria2 outbound IR | #933 CLOSED；#934/#935 MERGED | `23f15a3bcda4043fa7881744d93c5e6a1ccf28ba` / `7cf2dade5499770d762f097ea81335985e48e5de` |
| PM05 C13-F08 WireGuard outbound IR | #939 CLOSED；#940 MERGED | `29fd4c3fb3e2f87b7b6081a9ed870519707265e4` / `0cf1d1611b261ff9a93866c740c8b53eead3456d` |
| PM05 C13-F09 SOCKS outbound IR | #942 CLOSED；#943 MERGED | `38a912cb1f69cc94f3d0ec30031c1bd15e90fb15` / `ee1250af9e10940f6f6b5ada56c6fc1646898d71` |
| PM05 C13-F10 HTTP outbound IR | #945 CLOSED；#946 MERGED | `811de79b049d62116bd73910f9ebad17c2109c0e` / `bf03032f17f3a4e9682fb7141f76c9ccba214131` |
| PM06 C16-F09 Mux/XUDP renderer | #948 CLOSED；#949 MERGED | `14a90577752111f27c59d7f65567cd5af935a776` / `0cec368cd83ca9ddd4a8977558410621ec7e2e92` |
| PM06 C16-F07 XMUX validation | #952 CLOSED；#953/#954 MERGED | `ea8ebf2c806ec64cf626ba2202d7887ae1234150` / `4551730872eb1e66c45a853ef3cdc2e9fc4dfd75` |

上述实现 commit 均已进入 durable main；当前 `go test ./internal/xraymodel/...` 与
`go vet ./internal/xraymodel/...` fresh 通过。Function 细节、fixed head 和领域验证由对应 PM current、Worker
文档、Issue/PR 与 Git 历史保留，本文件不重复完整流水账。

## 当前 blocker 与下一步

1. C12-F09/F10 已完成 inbound builder；PM06 C16-F05 已提供唯一 typed FinalMask seam，PM05 C13-F12 已提供
   outbound aggregate/combination validator，C13-F05/F11 已提供 Freedom/Blackhole outbound IR。C11-F04
   outbound builders 中仅 C13-F06 尚缺且其 relay 标识未裁决；C11-F04 未启动。
2. C14-F04/F05/F06/F07/F08 已提供 RAW/XHTTP/WebSocket/gRPC/Hysteria renderer；C15-F02/F04/F08 已提供
   security combination validator、side-filtered REALITY renderer 与 VLESS encryption/flow renderer。
   C17-F02/F03 仍等待其余 C14/C15/C16
   renderer；C17-F01 的
   direct callees 中仅 C17-F04/F08 已完成，且完整 C11-F04 NodeIR 尚不可用，因此 C17-F02/F03/F01 均未启动。
3. C23-F09 继续等待 C17-F01 提供 raw-patch 后与 final JSON 一致的 `CompiledNode.AppliedIdentities`；
   N05-F01 继续等待 C23-F09 → N08-F04 → N03-F23/N03-F24 的完整真实 build/apply/read 链。不得直接启动
   C17-F01、C23-F09 或 N05-F01。
4. PM05 C13-F11 `BuildBlackholeOutboundIR` 已完整收口；#920 CLOSED、#921/#922 MERGED，产品 merge
   `f88bcb5350213ada92b87147ff850e88e3568122`，durable main
   `cd9b5eaddb503d54e1633ea250e34414b484d885`。唯一 Worker/PM 已归档，产品与 closeout 分支已回收；
   C11-F04 尚缺 C13-F06。C13-F06 relay 标识与 C15-F03 冲突均不得自行裁决；也不直接启动 C11-F04、
   C17-F02/F03/F01、C23-F09 或 N05-F01。
5. C16-F06 `RenderFinalMask` 已完整收口：#928 CLOSED、#929/#930 MERGED，product merge
   `2bf213f9d8495ca3602cb28447e62f1d44c42bb4`，durable main
   `269c07456656447cca3583f06a504ffb4b0eb202`；它解除 C17-F02/F03 的 FinalMask renderer 依赖。唯一
   Worker/PM 已归档，相关任务分支和 clean worktree 已回收。PM05 C13-F07 `BuildHysteria2OutboundIR` 也已
   完整收口：#933 CLOSED、#934/#935 MERGED，product merge `23f15a3bcda4043fa7881744d93c5e6a1ccf28ba`，
   durable main `7cf2dade5499770d762f097ea81335985e48e5de`；它解除 C11-F04 的 HY2 outbound 依赖。PM05 C13-F08/F09/F10
   也已完整收口并解除 WireGuard/SOCKS/HTTP outbound 依赖。C16-F09 `RenderMux` 已提供独立 Mux/XUDP
   renderer；不启动或预派 caller/整条链。pinned Xray-core 只在 outbound 配置持有
   `MuxSettings`，因此 catalog 已删除 C17-F02 → C16-F09 inbound edge，保留 C17-F03 → C16-F09
   outbound edge。C16-F07 `ValidateXMUX` 已完成并解除 C16-F08 的唯一依赖；用户要求本轮自然停止后暂停，
   因此 C16-F08 与后续 compiler 链均未启动或预派。
6. N01-F01 仍受 N01-F03 及 N05-F01/N06-F01/N09-F04/N12-F06 阻塞。N04-F02 `StartSlot` 仍缺真实
   CoreSlot/systemd environment/symlink 合同；N02 仍无 accept/serve loop、startup composition 和用户可达 IPC。

## 当前能力基线

- Controller 已具备真实 SQLite、Repository、HTTP/API/SPA、HTTP/HTTPS lifecycle、compile-time embedded SPA
  与 retained production binary smoke。
- Node 已具备 state DB/meta、Bundle inspect/target validation/extraction、基础 IPC command leaves、Xray
  stop/restart/status/boot-id/log/stats leaves；这些能力不代表完整 Agent runtime 或 deployment 主链。
- N05-F01 相关已完成 prerequisites 包括 N05-F02/F03/F04/F05、N03-F10/F12/F23/F24、N04-F06/F10、
  N08-F04 与 PM04 C09-F08；compiler maps 和 C23-F09 仍是当前真实 blocker。
- active catalog：543 Functions / 1602 points。保守完成进度：104/543 Functions（19.15%）、271/1602 points
  （16.92%）；合同纠正、文档与 bounded slice 不重复计数。
- Zcode 已启用；Codex 主线绝对优先。PM 只在正常领域工作中低成本投递非下一步依赖且路径隔离的任务，
  发布后立即继续主线；Supervisor 在自然调度点检查返回并交 owning/integrating PM 异步回收，不等待、
  不亲自准备或验收 Zcode 工作。具体协议只认 `ZCODE_COLLABORATION.md`，动态队列必须 fresh 查询。
  本次自然收口点 fresh 查询没有 open `codex-review` 项。

## 状态维护规则

本文件只保存当前阶段、工作锁、真实 blocker、下一步和近期仍被消费的证据。整理频率与有效完成标准只由
[`DELIVERY.md`](DELIVERY.md#文档与完成责任) 规定；不得继续追加已收口 Function 的完整流水账。
