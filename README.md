# 卿舟 (Qingzhou) - 角色扮演世界引擎 (RP World Engine)

> 基于 **Go (Golang)** 与 **Vue 3** 构建的轻量角色扮演引擎。融合 **【开放大世界跑团探索】** 与 **【独立角色卡深度互动】** 双重体验，单二进制部署，开箱即用。

---

## 🌟 核心双模式

| 模式 | 玩法 | 界面 |
| :--- | :--- | :--- |
| **🌍 开放大世界** | 多地点地图移动 + 多 NPC 共同在场 + 背包属性结算 + DM 动态因果裁决 | 侧边栏世界仪表盘 + DM 情境行动选项 |
| **🎭 独立角色卡** | 经典酒馆深度角色扮演 + 角色专属设定 + 动作高亮 + 多分支重新生成 | 沉浸式对话流 + 宏模板（`{{char}}` / `{{user}}`） |

---

## 🚀 快速启动

### 本地开发

```bash
make run      # 启动服务 → http://localhost:8080
make build    # 编译全栈
```

首次访问时设置访问密码（≥8 字符），之后每次登录使用密码。

### Docker 部署

```bash
# 本地构建并运行
docker compose up -d

# 构建并推送到 Docker Hub
docker compose build
docker push qingzhoudev/qingzhou:latest
```

数据持久化在 `qingzhou-storage` 卷中。首次启动后通过浏览器设置密码。

镜像 `qingzhoudev/qingzhou` 由 CI release workflow 在发布 GitHub Release 时自动构建推送（amd64 + arm64），也可本地构建推送。

---

## ✨ 功能特性

- **密码门禁**：PBKDF2-HMAC-SHA256 哈希存储，HMAC 签名令牌（7 天有效期），登录限流（5 次/15 分钟/IP）
- **长期剧情记忆**：长对话自动压缩为摘要注入提示词，避免上下文溢出
- **NPC 离场机制**：角色可离开当前场景，离场后不再参与在场 NPC 列表与提示词注入
- **动作括号约定**：对话输入中 `()` 包裹动作描写，专用按钮在光标处插入 `()` 并定位光标于括号内
- **移动端适配**：响应式布局、≥16px 输入防 iOS 缩放、触摸目标加大、捏合缩放保留
- **无障碍**：所有表单控件关联 label（WCAG 2-A），输入框 aria-label
- **安全加固**：上传大小限制（10 MB）+ 魔数校验、安全响应头、错误信息脱敏
- **CI/CD**：GitHub Actions 自动构建测试 + 发布时推送多架构 Docker 镜像（amd64/arm64）

---

## 🎯 预设内容

1. **开放大世界**：
   - 🏰 **《边境风雪：老橡木避难所与迷失古矿》**：多地点地图 + NPC（麦格老板、艾莉亚、幽灵）
   - 🌆 **《2077新夜城：雨水巷暗网猎杀》**：多地点地图 + NPC（幽灵、义体黑医安娜）
2. **独立角色卡**：
   - 🧙‍♀️ **艾莉亚·逐星者**：星辰尖塔高冷大魔导师
   - 🕶️ **幽灵 (Ghost)**：暗网义体黑客赏金特工
   - 🍺 **麦格老板**：老橡木酒馆游侠酒保
3. **酒馆卡片导入**：拖拽 SillyTavern `.png`（隐藏 tEXt）或 `.json` 角色卡，自动生成剧本

---

## 🏗️ 技术栈

| 层 | 技术 |
|---|---|
| 后端 | Go 1.27 · Gin · modernc.org/sqlite（纯 Go，无 CGO） |
| 前端 | Vue 3 · Vite 5 · Tailwind CSS · vue-tsc 2.x |
| 图标 | Phosphor Icons（线性描边） |
| 部署 | Docker multi-stage（node → golang → alpine，非 root 运行时） |
| CI | GitHub Actions（build/vet/test + dist 一致性检查 + release 发布 Docker） |

---

## 📁 项目结构

```
qingzhou/
├── server/                  # Go 后端
│   ├── cmd/server/main.go   # 入口 + 路由 + 安全中间件
│   ├── internal/
│   │   ├── auth/            # 密码哈希 + 令牌签发
│   │   ├── handler/         # HTTP 处理器
│   │   ├── service/         # LLM 调用 + 提示词组装 + 记忆压缩
│   │   ├── storage/         # SQLite 持久化
│   │   └── model/           # 数据模型
│   └── data/worlds/         # 预设世界 JSON
├── web/                     # Vue 3 前端
│   └── src/
│       ├── components/      # 组件
│       ├── composables/     # 组合式函数
│       └── utils/           # 纯函数工具
├── Dockerfile              # 多阶段构建
├── docker-compose.yml
└── .github/workflows/      # CI + Release
```
