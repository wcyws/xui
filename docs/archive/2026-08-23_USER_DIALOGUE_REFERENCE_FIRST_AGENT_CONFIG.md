# 2026-08-23 用户原始表达：Agent 配置应先参考同类项目

> 不是给你了参考项目了?  你能从参考项目得到哪些信息, 再由我决定

> github上很多高分项目, 比如xboard v2-node, 以及各类singbox一键脚本类似的东西.  大致扫一遍就明白了

## 当前有效含义

- 遇到产品合同缺口时，先定向检查已有 Reference；已有样本不足时，再横向抽查同类高关注项目，然后把
  可复用事实、架构差异和真正剩余的产品选择交给用户。
- 不应在尚未完成参考调查时，把所有实现细节都作为产品问题交给用户。
- Reference 只提供事实与方案依据；最终 XUI 产品行为仍由 current 合同或用户裁决确定。

## 本次调查结果

- 固定检查了 Xray-install、3x-ui、Remnawave/RemnaNode，并补查 v2node、Xboard-Node、XrayR、V2bX 与
  三个 sing-box 安装脚本。
- 同类节点程序普遍使用安装阶段生成的独立配置文件，并由 systemd 显式指定配置；缺失或无效配置通常
  启动失败。XUI 的本地自治和未来 reload 也支持采用独立 Agent JSON，而不是继续分散到 CLI/env。
- 参考项目对 Xray API 端口没有统一值；XUI current source 要求 loopback TCP，因此真正剩余的产品选择
  只有：`xray_api_address` 必填，或冻结 XUI 默认端口。
