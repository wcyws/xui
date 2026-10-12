# PM13 参考选择

## #2020 apt 索引刷新

问题：固定 apt update 如何返回可解释的真实退出结果与适合 Task 的实时输出；不能安装、升级、修改源/信任或自动修复。

- 官方 [Debian bookworm apt-get(8), APT 2.6.1](https://manpages.debian.org/bookworm/apt/apt-get.8.en.html) 与 [trixie apt-get(8)](https://manpages.debian.org/trixie/apt/apt-get.8.en.html)：update 同步源中 package indexes；总进度不可可靠预测；`-q=1` 输出适合日志且省略进度指示；`--error-on=any` 将临时错误也作为失败；正常0、错误100。采用固定 `LC_ALL=C apt-get -q=1 --error-on=any update`，不采用 `-qq`（隐含yes）、install/upgrade、simulate、print-uris或忽略错误选项。
- Debian apt `2.6.1` 实际源码 [private-update.cc](https://sources.debian.org/src/apt/2.6.1/apt-private/private-update.cc/)、[private-cmndline.cc](https://sources.debian.org/src/apt/2.6.1/apt-private/private-cmndline.cc/)、[update.cc](https://sources.debian.org/src/apt/2.6.1/apt-pkg/update.cc/)、[acqprogress.cc](https://sources.debian.org/src/apt/2.6.1/apt-private/acqprogress.cc/)、[acquire-item.cc](https://sources.debian.org/src/apt/2.6.1/apt-pkg/acquire-item.cc/)：update无额外参数，error-on映射APT::Update::Error-Mode；Any把transient标Failed，失败可保部分新或旧索引。Get/Hit/Err写真实stdout，Quiet1省略pulse；update最终错误URI清User/Password，但Acquire错误拼接仍可能保原URI认证。采用本题producer逐流完整行的最小URI userinfo替换，连分片认证也不泄露；合法UTF-8按字符边界保留，真正非法byte明确显示 `\xNN` 并写安全system说明。不从Fetched/单源变化推全部新鲜，不禁用既有apt配置/hooks，不造通用脱敏平台。
- `golang.org/x/crypto@v0.54.0/ssh/session.go` 的 `Wait`、wait、stdout/stderr 与 ExitMissingError：Wait完成真实双流copy后汇集退出请求，未收到退出状态返回ExitMissingError；非0返回ExitError。采用现XUI RunStream接口及原cause/context中的退出证据，不能把CommandResult零值作成功；不修改共享SSH provider。
- [React useEffect](https://react.dev/reference/react/useEffect) 的请求结果cleanup/ignore模式与项目既有React18.3.1接口：来源/目标换代后旧异步结果不得改新状态。本题沿原页面使用source、精确Node和generation隔离，pending ref锁到真实POST settle；不增加通用状态平台。组件交互检查与正常SPA实跑分别证明迟到隔离与真实点击/原Task消费。

实际读取原件与SHA256在本题验收材料的PM/Worker references与manifest；原Issue/PR给出最终保全入口。源码按发布包版本固定，React官方页面记录读取时间/hash，不声称本地Git checkout或commit；仅采用语义与现有接口，未复制apt/SSH/React源码。真实Debian apt2.6.1的双流/退出与最小UTF-8/URI检查见 [#2020](workers/apt-update.md#pm独立验收与交付)。
