---
id: qingzhou-card-exchange
type: module-design
status: draft
title: 角色卡与世界包交换
parent: qingzhou-architecture
---

## Responsibility
将角色卡文件与开放世界包解析为应用共享模型，并提供相应的导出/序列化支持。当前格式处理包括 JSON 和 PNG 元数据块（角色卡 `chara`/`ccv3`，世界包 `qingzhou_world`）及其 Base64/压缩载荷。

## Boundary
依赖共享模型承载解析结果；格式规则仅由此模块实现。它不负责上传 HTTP、文件保存、业务校验流程或 UI。对方案书中 TavernCard 兼容的描述不作超出当前解析代码的保证。
