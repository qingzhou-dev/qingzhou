.PHONY: all build build-web build-server run dev-web dev-server clean

all: build

# 编译前端
build-web:
	@echo "📦 构建前端 Vue 3 工程..."
	@cd web && npm run build

# 编译后端
build-server:
	@echo "🔨 编译 Go 后端服务..."
	@cd server && go build -o qingzhou-server cmd/server/main.go

# 一键编译全栈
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
	@rm -f server/qingzhou-server
	@rm -rf web/dist
