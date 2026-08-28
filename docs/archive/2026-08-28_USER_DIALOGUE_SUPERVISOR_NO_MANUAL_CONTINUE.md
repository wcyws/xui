# 2026-08-28 Supervisor 接管后自动续跑纠正

本文件无损保留本轮用户对 Supervisor 连续执行与换届行为的原始表达。它只作原始证据；current 规则见
`docs/user/USER_REQUIREMENTS.md` 与 `docs/routes/SUPERVISOR.md`，动态状态必须 fresh 核验。

## 原始表达

> 不要老停下来

> 继续

> 继续 ，并p准备交接 要求supervisor自动化， 不要停下来等用户手动启动工作， 除非重大决策或故障

> 你看了文档没 ，下一个接替你的supervisor，没有我说的那几类问题，也不要停下来，尤其是刚刚交接完成的时候，他总喜欢停下来等我继续，我希望不要再犯这种问题

## 当前有效含义

- Supervisor 不得把接管成功、阶段汇报或单个 PM/Function 收口当作停点。
- 新 Supervisor 完成 fresh 接管确认后立即按 current 自动继续主链，不等待用户再次发送“继续”。
- 只有重大产品裁决、真实故障/blocker 或正式换届允许暂停新增推进。
- 交接必须把上述规则写入仓库 current，不能只依赖交接提示或口头提醒。
