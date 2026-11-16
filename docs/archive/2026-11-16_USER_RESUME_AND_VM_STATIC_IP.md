# 持续自动推进与测试 VM 固定 IP 原文

日期：2026-11-16（Asia/Shanghai）。

## 测试 VM 固定地址

来源：用户在原 Supervisor 会话 `01a1df94-432f-7292-a931-2207c83ecff3` 的输入。

> 帮我做一件事情, 两台VM帮我改一下IP地址 .22的改成10.1.2.5, .23改成.6 (固定IP不在DHCP范围)

## 用户手动接续后持续推进

来源：用户在新会话 `01a1e21f-0b31-7d73-9833-6ded53a669bb` 提供午夜前最终交接入口后的输入。

> 请持续自动推进

当前资源和执行边界取 [USER_REQUIREMENTS](../user/USER_REQUIREMENTS.md#测试资源与宿主边界)，当前安排取 [Supervisor tracking #1403](https://github.com/wcyws/xui/issues/1403)。
