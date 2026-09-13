# 2026-09-13 capi 接替 root Supervisor

用户原始表达：

> 当前同系统下Root用户在本项目有一个supervis，因为token问题被迫中断，我需要你以cpi身份接替他的工作

## 本轮核对与范围

- 当前 Linux 用户为 `capi`，系统未登记 `cpi`；已向用户说明按当前 `capi` 身份接手，保留原文拼写。
- 本任务 `01a09821-6930-72f2-a5d8-9f81ae36058a` 使用 capi 自己的 HOME `/home/capi`、CODEX_HOME `/home/capi/.codex` 和认证；实际模型 `gpt-6-astra / medium`，assigned cwd `/work/xui`，完全访问、approval never，具备 sudo 能力。
- root 前任 `01a09617-d2f8-7d01-ad41-2b302b12d828` 为 systemError：先额度耗尽，随后恢复尝试遭当前账号不支持所选模型错误。原任务与 assigned 工作区保留，接替不借用 root 的认证或 token。
- 承接 Issue #1167 的专门文档集成与 Git 收口，不启动产品开发、PM/Worker 或 Zcode。fresh origin/main 仍为 `9d1e38cf58e9fd40337b530a104032c1f7230cef`；接管时该 Issue OPEN，尚无对应提交/PR。
- 接管时 214 项文档工作区状态、文件、patch 与哈希已保存到 `/home/capi/.codex/task-artifacts/xui-docs-1167-20260913`；前任原始 212 项备份仍保留。共享 main 与真实 index 不切换或重置。
