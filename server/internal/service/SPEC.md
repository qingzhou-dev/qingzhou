---
id: qingzhou-services
type: module-design
status: draft
title: 角色与世界应用服务
parent: qingzhou-architecture
---

## Responsibility
组织角色对话与开放世界推演所需的提示上下文、模型请求和游戏规则处理。包含角色/世界上下文组装、OpenAI 兼容流式模型调用，以及背包、商店、银行等确定性工具逻辑。

## Boundary
使用共享模型表达输入与结果；面向模型服务的网络调用由 LLM 服务负责。确定性游戏操作的权威结果由本模块计算，而不是从叙事文本推断。模块不定义 HTTP 路由、不负责 SQLite 读写，也不实现角色卡文件编码。
