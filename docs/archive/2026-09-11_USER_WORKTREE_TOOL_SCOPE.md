# 2026-09-11 用户关于 worktree 与机器级工具边界的纠正

> 这次仅提醒, 不中断, 我只是让你在worktree工作, 没说不能调用(读取)其他目录的文件, 工具等, ETC下面是机器级别的codex配置, 全部用户通用, 是可以正常使用的. 你不要矫枉过正

当前有效含义已经压缩进
[`../user/USER_REQUIREMENTS.md`](../user/USER_REQUIREMENTS.md)：独立 worktree 约束项目工作，不禁止正常
只读使用机器级公共工具或 skill；其他 Role worktree、未提交 diff 和个人敏感配置仍不在读取范围内。
