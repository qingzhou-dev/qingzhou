---
id: qingzhou-web
type: module-design
status: draft
title: Vue Web 应用
parent: qingzhou-architecture
---

## Responsibility
提供卿舟的浏览器单页应用：内容大厅、单角色聊天、开放世界冒险及角色/世界/设置编辑界面。管理页面交互状态，并通过同源 REST 与流式请求连接 Go 服务。

## Boundary
界面与交互状态归前端；持久化、模型调用和游戏状态裁决归服务端。前端 API 辅助模块负责协议调用，Vue 组件呈现用户流程。当前应用使用 Vue 3、TypeScript 与 Vite；没有引入方案书中提到的 Pinia 或 Axios。

流式响应通过 `src/sse.ts` 的共享解析器处理：按 SSE 行协议分帧，兼容 LF/CRLF、跨网络分块和流末尾未终止的事件，分帧逻辑不进入各业务组件。前端测试使用 Vitest。

大厅的设置、世界列表与角色列表分别加载并可单独重试；失败只影响对应区域，已成功加载的内容保持可用。角色聊天首次只读取最近一页消息，更早消息由用户显式触发加载，插入后保持阅读位置。流式输出合并到动画帧滚动，且仅在用户接近底部时自动跟随。

世界编辑器额外展示“无角色卡的世界 NPC”，可调整驻留区域或删除；删除只影响世界数据，不动角色库。

角色编辑器可编辑「当前外貌与着装」，世界编辑器展示无卡 NPC 的当前外观。角色编辑器可编辑角色卡的提示词相关字段：`mes_example`、`post_history_instructions`、`alternate_greetings`（可增删，目前仅保留与导出）与 `creator_notes`。
