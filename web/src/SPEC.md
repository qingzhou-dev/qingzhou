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
