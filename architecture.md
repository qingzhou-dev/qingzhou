---
id: qingzhou-architecture
type: architecture-design
status: draft
title: 卿舟系统架构
parent: qingzhou-goal
---

## Topology
卿舟由 Vue 3/TypeScript 单页应用与 Go HTTP 服务组成。浏览器通过 `/api/v1` 调用同源 API；服务端同时托管上传资源与前端静态站点，并可使用磁盘构建产物或嵌入式资源提供页面。服务启动时组装路由、SQLite 存储及应用处理器。

## Boundaries and dependencies
- `qingzhou-web` 负责界面、交互状态及 HTTP/SSE 客户端调用；业务持久化由服务端负责。
- `qingzhou-api` 接受 HTTP 请求、组织响应及流式事件，并调用应用服务、存储和卡片解析能力。
- `qingzhou-services` 负责角色对话上下文、模型流式访问、开放世界推演和确定性游戏工具逻辑；不负责 HTTP 路由或数据库访问。
- `qingzhou-storage` 负责 SQLite 数据结构、读写、预设数据和世界/角色持久化；数据字段映射由共享模型定义。
- `qingzhou-card-exchange` 负责角色卡与开放世界包的解析和序列化，并以共享模型作为交换格式。

主要依赖方向为：Web → HTTP API → 应用服务；HTTP API → 存储/卡片交换；应用服务 → 模型类型与远端 OpenAI 兼容接口；存储 → 卡片交换（预设数据初始化）及模型类型；卡片交换 → 模型类型。应用服务不直接依赖 HTTP 或持久化实现。

## Cross-cutting decisions
- 角色一对一对话与开放世界冒险是两条独立流程，各自拥有上下文组装及持久化数据模型，不共享为一个通用会话树。
- 开放世界的背包使用、买卖、存取款由服务端工具逻辑确定性执行；模型负责叙事和行动推演，不作为这些操作的最终裁决者。
- 当前服务使用 SQLite，并将世界和设置等嵌套数据序列化存放。此选择支持自包含部署的动机与方案书一致，但具体运维/并发取舍尚未由用户确认。
- 当前模型流由服务端直接请求 OpenAI 兼容聊天补全协议；方案书中列出的原生 Gemini、Anthropic 等适配器不属于当前架构。

## Current implementation boundary
本图描述代码实际存在的能力。方案书是设计输入而非规格节点；其中未实现的世界书/RAG、Token 预算、通用状态指令解析和任意会话树不视为当前模块职责。
