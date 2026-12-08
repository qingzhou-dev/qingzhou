---
id: qingzhou-auth
type: module-design
status: active
title: 访问密码与令牌
parent: qingzhou-architecture
---

## Responsibility
平台的单密码访问门禁：密码哈希、签名会话令牌的签发与校验、API Key 脱敏工具。纯逻辑包，不依赖 HTTP 框架与存储实现（由调用方注入 settings）。

## Boundary
密码以 PBKDF2-HMAC-SHA256（210k 迭代、随机盐）哈希后存入 settings 的 `auth_password_hash`；令牌签名密钥 `auth_secret` 随机生成后同样持久化在 settings，重启不失效。令牌为无状态 HMAC-SHA256 签名（`payload.sig`，payload 含 7 天过期 Unix 时间戳），校验用常数时间比较。API Key 脱敏：`MaskAPIKey` 仅回显尾 4 位，`IsMaskedAPIKey` 识别客户端回传的脱敏值（以前缀 `****` 判断），防止把脱敏值当新 Key 写回。本模块不实现路由、不读写数据库、不持有会话吊销列表（改密码沿用同一签名密钥，旧令牌继续有效）。

## Contracts
- `HashPassword` / `VerifyPassword`：往返一致；错误密码与畸形哈希一律拒绝。
- `IssueToken` / `VerifyToken`：合法令牌通过；篡改、过期（≥7 天）、换密钥签发的令牌一律拒绝。
- 门禁语义由 handler 层执行：未配置密码时除 `POST /auth/setup`、`POST /auth/login`、`POST /auth/logout` 外全部返回 401 `auth_not_configured`（强制先配置）；配置后其余接口需 Bearer 令牌，缺失/失效返回 401 `auth_required`。`POST /auth/password` 需有效会话并校验旧密码。
