# 2026-08-24 Supervisor 自主交接与漂移自检

本文件保留用户对 Supervisor 交接方式、上下文污染识别和职责漂移自检的原始表达。当前执行规则以
`docs/routes/SUPERVISOR.md` 和 `docs/user/USER_REQUIREMENTS.md` 为准。

> 你调整文档, 加一条, supervisor现在可以启动新的supervisor, 确认启动交接完成后, 把自己归档(或者给用户提示词, 由用户手动归档). 另外补充重点, 1. 我发现连续多轮都是我手动提示是否被污染, 是否需要交接, supervisor不会自己意识到这一点. 2. supervisor在工作期间的漂移抑制做的不够, 交接给新的supervisor就要提示职责, 不要漂移, 同时也要自检是否漂移, 尤其是与PM, reviewer相互通信对话, 容易造成漂移.
>
> 修改文档请不要扩大化, 项目化, 放到最合适的位置就行了. 最小改动达成目标

执行含义：Supervisor 主动检查上下文污染和职责边界，特别在与 Reviewer/PM 多轮通信后进行自检；需要
交接时，可启动新 Supervisor，并在确认其接管后归档自己，或向用户提供完整提示词后由用户手动归档。
