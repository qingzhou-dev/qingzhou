---
id: qingzhou-storage
type: module-design
status: draft
title: SQLite 持久化
parent: qingzhou-architecture
---

## Responsibility
管理 SQLite 数据库连接、表初始化与兼容性列迁移，并持久化角色、聊天消息、世界消息、世界状态和全局设置。初始化时还会种入预设角色与世界。

## Boundary
通过共享模型映射持久化数据；不决定 HTTP/API 行为或生成提示策略。SQLite schema 当前将嵌套世界状态与设置编码为 JSON 字段。预设内容初始化会调用卡片交换代码，格式处理本身仍归 `qingzhou-card-exchange` 所有。
