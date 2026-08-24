# N03-F23 / N03-F24 — Current Node TrafficPolicy

任务：在一个 PM10-owned deep module 内实现 shared typed TrafficPolicy contract、Node-local singleton current-policy 原子替换与 typed mode reader。

包含 Function IDs：N03-F23 `ReplaceCurrentTrafficPolicy(ctx, policy)`、N03-F24 `CurrentNodeUsageMode(ctx)`。Function Issue #768；PM tracking #715；唯一 branch `pm10/n03-f23-n03-f24-current-policy-768`；只允许一个产品 PR。

合同与数据流：`internal/contracts/trafficpolicy` 定义 string-backed `NodeUsageMode` 三值 `max_in_out`、`sum_in_out`、`outbound_only` 及 `TrafficPolicyDocument{node_usage_mode}`。已解码并验证的 typed document → N03-F23 → caller-owned/migrated `state.db` 中 PM10-owned singleton current-policy row；N03-F24 从同一 row 返回 typed mode。缺失、非法 stored value 或 DB read failure 直接返回 error，不得 default/fallback。

兼容要求：`internal/node/traffic.NodeUsageMode` alias shared type，并保持已有 public constant names/values 与 `ComputeNodeUsage` API。修改前 fresh 枚举仓内 callers，并向 PM 报告 exact compatibility impact。

状态边界：N03-F23 必须用单条 SQLite statement 原子 insert/replace singleton；replacement 不清零、不修改 `traffic_counters` 或其他 usage/enforcement state。使用现有 state.db 与 PM10-owned `migrations/node/traffic`；不得新建文件、DB、daemon、slot binding、bundle-current pointer，亦不得复用 traffic_counters。

允许代码：`internal/contracts/trafficpolicy/**`、`internal/node/state/trafficpolicy/**`、`migrations/node/traffic/**`；为 alias/兼容验证可修改 `internal/node/traffic/node_usage.go` 与对应 focused test。允许文档：本文件；PM 负责 PM10 README/tracking/lifecycle。不得修改 PM07/PM08/Controller policy、active catalog、其他 PM current/source 或 Zcode。

错误/日志：采用现有 Node state repository 的 structured DomainError/cause/context 风格，为 replace/read 各自提供稳定 operation/event/failure identity；missing 必须保留 domain not-found identity，invalid stored value 与 DB read failure 必须可区分且保留 cause。不要增加 retry、多层 wrapper、fallback 或无需求校验。

最小证明：三值 typed contract/严格 validation；singleton insert/replace 始终一 row；reopen 后读取；missing/invalid stored mode 失败；replace/read 前后 seeded traffic_counters 完全不变；NodeUsageMode alias/API compatibility。运行 focused test/vet、gofmt、diff/path check 和 fixed-head Standards + Spec review。

不在本任务：N08-F04、C23-F01/C23-F09、C19-F01、N02-F09、identity/report seam、N05-F01、scheduler/Agent runtime、quota/enforcement、Controller/UI，以及任何商业计费、余额、订单、价格、套餐或支付语义。三值只表示节点流量用量计算/计量模式。

启动链：从系统实际分配 cwd 的 `docs/README.md` 唯一链开始，完整读取 USER_REQUIREMENTS、USER_DIALOGUE 索引、archive 索引、Worker route、本文件、PM10 README、live #715/#768、DELIVERY/GITHUB、active N03-F23/N03-F24/N05-F01/N08-F04 catalog/call edges 与实际 state/migration/code。archive/source 只作线索，不恢复动态结论；Zcode 未启用。只使用实际分配 cwd/worktree，不切换或修改共享 `/work/xui`。

文档责任：启动、关键节点和 Ready handoff 时按相关性整理本文件，保留可恢复的合同、状态、证据、阻塞、依赖与下一步；只有真实相关内容转历史时才向 PM 交接精确 archive/index 位置，不只追加。冲突按 Worker → PM10 → Supervisor 上报具体路径、影响与待裁决项，不自行补造产品含义。
