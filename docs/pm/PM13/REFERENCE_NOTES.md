# PM13 参考选择

## #2020 apt 索引刷新

问题：固定 apt update 如何返回可解释的真实退出结果与适合 Task 的实时输出；不能安装、升级、修改源/信任或自动修复。

- 官方 [Debian bookworm apt-get(8), APT 2.6.1](https://manpages.debian.org/bookworm/apt/apt-get.8.en.html) 与 [trixie apt-get(8)](https://manpages.debian.org/trixie/apt/apt-get.8.en.html)：update 同步源中 package indexes；总进度不可可靠预测；`-q=1` 输出适合日志且省略进度指示；`--error-on=any` 将临时错误也作为失败；正常0、错误100。采用固定 `LC_ALL=C apt-get -q=1 --error-on=any update`，不采用 `-qq`（隐含yes）、install/upgrade、simulate、print-uris或忽略错误选项。
- Debian apt `2.6.1` 实际源码 [private-update.cc](https://sources.debian.org/src/apt/2.6.1/apt-private/private-update.cc/)、[private-cmndline.cc](https://sources.debian.org/src/apt/2.6.1/apt-private/private-cmndline.cc/)、[update.cc](https://sources.debian.org/src/apt/2.6.1/apt-pkg/update.cc/)、[acqprogress.cc](https://sources.debian.org/src/apt/2.6.1/apt-private/acqprogress.cc/)、[acquire-item.cc](https://sources.debian.org/src/apt/2.6.1/apt-pkg/acquire-item.cc/)：update无额外参数，error-on映射APT::Update::Error-Mode；Any把transient标Failed，失败可保部分新或旧索引。Get/Hit/Err写真实stdout，Quiet1省略pulse；update最终错误URI清User/Password，但Acquire错误拼接仍可能保原URI认证。采用本题producer逐流完整行的最小URI userinfo替换，连分片认证也不泄露；合法UTF-8按字符边界保留，真正非法byte明确显示 `\xNN` 并写安全system说明。不从Fetched/单源变化推全部新鲜，不禁用既有apt配置/hooks，不造通用脱敏平台。
- `golang.org/x/crypto@v0.54.0/ssh/session.go` 的 `Wait`、wait、stdout/stderr 与 ExitMissingError：Wait完成真实双流copy后汇集退出请求，未收到退出状态返回ExitMissingError；非0返回ExitError。采用现XUI RunStream接口及原cause/context中的退出证据，不能把CommandResult零值作成功；不修改共享SSH provider。
- [React useEffect](https://react.dev/reference/react/useEffect) 的请求结果cleanup/ignore模式与项目既有React18.3.1接口：来源/目标换代后旧异步结果不得改新状态。本题沿原页面使用source、精确Node和generation隔离，pending ref锁到真实POST settle；不增加通用状态平台。组件交互检查与正常SPA实跑分别证明迟到隔离与真实点击/原Task消费。

实际读取原件与SHA256在本题验收材料的PM/Worker references与manifest；原Issue/PR给出最终保全入口。源码按发布包版本固定，React官方页面记录读取时间/hash，不声称本地Git checkout或commit；仅采用语义与现有接口，未复制apt/SSH/React源码。真实Debian apt2.6.1的双流/退出与最小UTF-8/URI检查见 [#2020](workers/apt-update.md#pm独立验收与交付)。

## #2022 具体内核包安装

问题：原可用列表的包名/版本/架构必须精确安装并取得真实安装事实，标准依赖/hooks获准，安装不等于运行新内核。

- 官方 [bookworm apt-get(8)](https://manpages.debian.org/bookworm/apt/apt-get.8.en.html)、[trixie apt-get(8)](https://manpages.debian.org/trixie/apt/apt-get.8.en.html)，固定 APT [2.6.1 private-install.cc](https://sources.debian.org/data/main/a/apt/2.6.1/apt-private/private-install.cc)、[3.0.3 private-install.cc](https://sources.debian.org/data/main/a/apt/3.0.3/apt-private/private-install.cc) 与两版本 `apt-pkg/cacheset.cc`、`apt-pkg/depcache.cc`（Ignore-Hold=false保原hold门槛）：`name:architecture=version` 是精确选择，install仅目标及依赖；`--no-remove` 拒绝需卸包的方案，`-y` 正常拒绝 downgrade/held，但Force-Yes/allow-downgrades/allow-change-held-packages和Ignore-Hold的目标全局配置会改变拒绝行为；`APT::Cmd::Pattern-Only=true` 禁止包不存在时的隐式regex回退。采用 `-q=1 -y --no-remove --no-install-recommends` 与精确单个参数，并仅把上述force/downgrade/held配置显式置false；不采用 meta/latest、启用force/allow/ignore-hold、upgrade、卸包/自动修复或重放。
- [Debian Policy control fields](https://www.debian.org/doc/debian-policy/ch-controlfields.html) 的 Package/Architecture/Version 与 [bookworm dpkg-query(1)](https://manpages.debian.org/bookworm/dpkg/dpkg-query.1.en.html)：消费原列表数字ABI具体image包三字段，限制到既有amd64/arm64及native架构；精确值原样保存/匹配，拒绝命令/路径/glob。apt真0之后读取 Package/Version/Architecture/db:Status-Status，完全匹配且installed才报告安装完成；无确认保unknown与已取得exit0，不以下载/退出零值冒安装，更不报告已运行。
- 官方 [bookworm Packages](https://deb.debian.org/debian/dists/bookworm/main/binary-amd64/Packages.xz)、[trixie Packages](https://deb.debian.org/debian/dists/trixie/main/binary-amd64/Packages.xz) 及实际signed image `.deb`：bookworm `linux-image-6.1.0-50-cloud-amd64`/`6.1.176-1`，trixie `linux-image-6.12.107+deb13-cloud-amd64`/`6.12.107-1`，均amd64。按官方索引hash核包，直接读image postinst、linux-base 4.12.1~deb12u1/4.12.1 的linux-run-hooks与initramfs-tools 0.142+deb12u3/0.148.4 maintainer：生成initramfs、标准hooks可能更新启动菜单，不能宣称boot文件不变。采用标准发行版流程，未显式切换默认项/重启；[Kernel Handbook hooks](https://kernel-team.pages.debian.net/kernel-handbook/ch-update-hooks.html) 说明同一边界，目标具体行为以两个发行版真实包为准，不把较新手册包拆分套到Debian12/13。

实际源文件、完整URL/版本/hash在本题 PM `.local/kernel-install/pm/references/`；唯一完整合同和派工前独立目标见 [kernel-install](workers/kernel-install.md)。只读原#2020参考，不修改/执行旧稳定运行材料；本题新原件和真实验收随Issue/PR保全，不复制Debian代码进产品。

## #2024 已安装内核的 GRUB 默认项

问题：已安装包必须关联当前真实有效菜单，准确固定持久默认并保其它启动安排；setter退出0不足确认，设置不等于已运行目标内核。

- 官方 bookworm grub2 `2.06-13+deb12u2` 的 [grub-set-default.in](https://sources.debian.org/data/main/g/grub2/2.06-13+deb12u2/util/grub-set-default.in)、`00_header.in`、`10_linux.in`、`grub-mkconfig.in`，只读 Supervisor 固定原件；PM补读相关完整脚本。trixie `2.12-9+deb13u2` 补取 [00_header](https://sources.debian.org/data/main/g/grub2/2.12-9+deb13u2/util/grub.d/00_header.in)、[10_linux](https://sources.debian.org/data/main/g/grub2/2.12-9+deb13u2/util/grub.d/10_linux.in)、[mkconfig](https://sources.debian.org/data/main/g/grub2/2.12-9+deb13u2/util/grub-mkconfig.in)、mkconfig_lib，实际对比差异并读默认/菜单/生成关键段；set-default已核与bookworm同字节，不声称两源码树全通读。set-default清prev/next且最后exit0；00_header优先next、默认分支可saved、prev另恢复saved；采用保完整env的准确fixed ID drop-in与标准生成/回读，不用该setter清无关安排或仅写env冒成功。
- 两版本 [grub-core/normal/menu.c](https://sources.debian.org/data/main/g/grub2/2.12-9+deb13u2/grub-core/normal/menu.c) 的 `get_entry_number`、`menuentry_eq`、`grub_menu_execute_entry`：numeric/title/ID、submenu path与转义是实际菜单选择机制；10_linux的simple ID不含release、版本normal/recovery ID包含release及设备ID。实际 `title_correction_code` 只为旧式标题 default 生成兼容重写行，改为准确 full ID 后正常消失；比较生成前后只排这些经源码核定的准确语法行，其它菜单/命令/参数保持。采用当前实际normal full ID/对应image/dpkg三字段和单独当前默认/once/recovery观察；拒绝available包、uname、包版本或拼接未读到的菜单作为同一事实，不造通用GRUB解释器。
- Debian官方两个 grub2-common `.deb` 内 `/usr/sbin/update-grub` 均为 `exec grub-mkconfig -o /boot/grub/grub.cfg`；mkconfig source主配置及排序drop-ins、执行实际生成器并做script-check后写文件。采用末位具名产品default drop-in、真实预览/生成和实际config/menu/env回读，冲突/支持外真实原因不可提交；不自动安装bootloader/改固件/重启/repair。官方两个真实installed内核、多entry标准菜单与隔离真实文件系统证明见[唯一合同](workers/kernel-default.md)。

实际来源/版本/bytes/SHA256在只读 `/work/xui/.local/supervisor-kernel-default-20261012/references/manifest.json` 和本题 PM `.local/kernel-default/references/manifest.json`，官方包及PM派工前独立image oracle在 `.local/kernel-default/pm/references/`。只读复用#2020/#2022参考与已验入口，不执行其旧root/DB/key、不复制外部源码进产品。采用/拒绝边界与支持条件只取唯一任务冻结；最终实际源码/材料仍由PM独立核验。
