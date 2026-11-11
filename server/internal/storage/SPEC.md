---
id: qingzhou-storage
type: module-design
status: draft
title: SQLite 持久化
parent: qingzhou-architecture
---

## Responsibility
管理 SQLite 数据库连接、表初始化与兼容性列迁移，并持久化角色、聊天消息、世界消息、世界状态和全局设置。角色个人记忆的摘要、活动原文与归档分别持久化；世界 NPC 的相同记忆字段随世界 JSON 保存。初始化时还会种入预设角色与世界。

## Boundary
通过共享模型映射持久化数据；不决定 HTTP/API 行为或生成提示策略。世界状态的短期更新使用存储层串行读-改-写，基于最新持久化对象提交，以避免并发请求使用陈旧快照互相覆盖；持锁范围不包含模型网络请求。该同步机制针对当前单进程服务。SQLite schema 当前将嵌套世界状态与设置编码为 JSON 字段。个人记忆精简采用快照比较后更新，且角色资料编辑不会用陈旧快照覆盖并发写入的记忆。预设内容初始化会调用卡片交换代码，格式处理本身仍归 `qingzhou-card-exchange` 所有。
