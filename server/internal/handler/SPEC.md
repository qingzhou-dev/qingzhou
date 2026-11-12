---
id: qingzhou-api
type: module-design
status: draft
title: Go HTTP API
parent: qingzhou-architecture
---

## Responsibility
将角色、聊天、世界、模型设置等 HTTP 请求映射为应用操作，并把普通响应或生成事件流返回给客户端。开放世界轮次保存状态后由处理器触发个人记忆精简；精简失败不影响本轮响应。推演结束后的 `npc_adds` 在与其它世界变化相同的原子更新内写入。API 路由与请求/响应处理在此边界内。

## Boundary
依赖应用服务、持久化接口和卡片交换能力来完成请求；不拥有数据库 schema、角色卡格式实现或 Vue 界面状态。消息列表接口在传入 `limit`/`before` 时返回 `messages`、`has_more` 与 `next_cursor`，未传时返回完整数组。服务启动和静态资源托管由 `cmd/server` 与 `internal/webdist` 配合完成，不属于此处理器模块。
