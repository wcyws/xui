# PM13 参考选择

## #2020 apt 索引刷新

问题：固定 apt update 如何返回可解释的真实退出结果与适合 Task 的实时输出；不能安装、升级、修改源/信任或自动修复。

- 官方 [Debian bookworm apt-get(8), APT 2.6.1](https://manpages.debian.org/bookworm/apt/apt-get.8.en.html) 与 [trixie apt-get(8)](https://manpages.debian.org/trixie/apt/apt-get.8.en.html)：update 同步源中 package indexes；总进度不可可靠预测；`-q=1` 输出适合日志且省略进度指示；`--error-on=any` 将临时错误也作为失败；正常0、错误100。采用固定 `LC_ALL=C apt-get -q=1 --error-on=any update`，不采用 `-qq`（隐含yes）、install/upgrade、simulate、print-uris或忽略错误选项。
- Debian apt `2.6.1` 实际源码 [private-update.cc](https://sources.debian.org/src/apt/2.6.1/apt-private/private-update.cc/)、[private-cmndline.cc](https://sources.debian.org/src/apt/2.6.1/apt-private/private-cmndline.cc/)、[update.cc](https://sources.debian.org/src/apt/2.6.1/apt-pkg/update.cc/)、[acqprogress.cc](https://sources.debian.org/src/apt/2.6.1/apt-private/acqprogress.cc/)：update 无额外参数，error-on映射APT::Update::Error-Mode；Any把transient标Failed；失败可保部分新或旧索引。AcqTextStatus Get/Hit/Err行写真实stdout，Quiet1保行并省略pulse；最终错误URI清User/Password。采用原输出/退出事实，不从“Fetched”或单源变化推所有索引新鲜，不禁用目标既有apt配置/正常hooks。
- `golang.org/x/crypto@v0.54.0/ssh/session.go` 的 `Wait`、wait、stdout/stderr 与 ExitMissingError：Wait完成真实双流copy后汇集退出请求，未收到退出状态返回ExitMissingError；非0返回ExitError。采用现XUI RunStream接口及原cause/context中的退出证据，不能把CommandResult零值作成功；不修改共享SSH provider。

实际读取原件与SHA256保存在本题 PM `.local/apt-update/references/`；源码按发布包版本固定，不声称本地Git checkout或commit。仅采用语义与现有接口，未复制apt/SSH源码。Worker实现遇到具体UTF-8/React或URI暴露问题时再定向查实际官方库接口，并在原任务交付段说明采用与限制。
