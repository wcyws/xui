# 2026-08-30 Zcode 自然异步、Codex 非阻塞协作原始表达

本文件保留本轮直接形成 current Zcode 协作规则的关键原始表达摘录。current 要求与执行协议分别回到
`docs/user/USER_REQUIREMENTS.md` 和 `docs/core/ZCODE_COLLABORATION.md`；本文不保存 live 队列。

> 我的意思是别codex干两小时做铺垫，Zcode15分钟做完，不划算。你还记得我说的？

> 我只想有一个supervisor, 而不是两个并发.  怎么修改职责, 以及PM职责?  关键是完全不block codex开发

> 我理解的应该是codex -> 发现zcode可执行工作 -> 提issue或者其他与zcode交互方式 -> 跳过这部分任务并标记 -> 继续其他任务.  然后等zcode异步返回后, 能及时检查并回收. 能做到吗 想一个比较好的体系结构. 不要冲突, block codex

> 同意, 让一切都自然化, 自动化, 异步化.  现在请你修改相关文档, 请不要复杂化, 按照你刚才说的来, 最小化改动. 改动完成请review, 注意文档自然, 语义无冲突/冗余, 信息无丢失, 改动的时候要有全局观, 不是让你在后面追加补丁

> 文档中依然有大量zcode相关内容冲突, 比如要求用户提出supervisor启动zcode等等,  我希望你派subagent多review几次, 确保意思到位, 文档非常重要不容有失

> 和zcode相关的文档都要处理,  你现在转移交给PM了, 那PM相关文档呢? PM会看zcode-collaboration吗?  从全局角度审核一次.

> 继续.  请多派agent 自由review角度.  不要漏东西.  另外文档最好指令清晰, 精简但是不会漂移
