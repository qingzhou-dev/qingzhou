.PHONY: all build build-web sync-dist build-server build-linux-amd64 build-linux-arm64 build-all run dev-web dev-server clean

all: build

# 编译前端
build-web:
	@echo "📦 构建前端 Vue 3 工程..."
	@cd web && npm run build
	@$(MAKE) sync-dist

# 同步前端构建产物到后端 embed 目录
sync-dist:
	@mkdir -p server/internal/webdist
	@rm -rf server/internal/webdist/dist
	@cp -r web/dist server/internal/webdist/dist

# 编译后端 (当前系统架构)
build-server: build-web
	@echo "🔨 编译 Go 后端服务 (嵌入式前端)..."
	@cd server && go build -ldflags="-s -w" -o qingzhou-server cmd/server/main.go

# 编译 Ubuntu / Linux x86_64 单文件独立运行包
build-linux-amd64: build-web
	@echo "🐧 交叉编译 Ubuntu / Linux x86_64 单文件可执行程序 (嵌入式纯静态)..."
	@cd server && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o qingzhou-linux-amd64 cmd/server/main.go
	@echo "✅ 构建完成: server/qingzhou-linux-amd64"

# 编译 Ubuntu / Linux ARM64 单文件独立运行包 (如 Graviton / 树莓派)
build-linux-arm64: build-web
	@echo "🐧 交叉编译 Ubuntu / Linux ARM64 单文件可执行程序..."
	@cd server && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o qingzhou-linux-arm64 cmd/server/main.go
	@echo "✅ 构建完成: server/qingzhou-linux-arm64"

# 一键编译所有平台独立发布包
build-all: build-server build-linux-amd64 build-linux-arm64
	@echo "🎉 所有平台单文件发布包已构建完毕！"

# 一键编译本地全栈
build: build-web build-server
	@echo "✅ 全栈构建完成！可执行文件位于 server/qingzhou-server"

# 启动服务 (单端口 8080 同时承载 API 与前端静态页面)
run:
	@./server/qingzhou-server

# 前端开发热重载模式 (访问 http://localhost:5173)
dev-web:
	@cd web && npm run dev

# 后端开发运行
dev-server:
	@cd server && go run cmd/server/main.go

clean:
	@rm -f server/qingzhou-server server/qingzhou-linux-amd64 server/qingzhou-linux-arm64
	@rm -rf web/dist server/internal/webdist/dist
