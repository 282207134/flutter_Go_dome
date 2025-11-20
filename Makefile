# Gin框架学习项目 Makefile

# 变量定义
APP_NAME = gin-study-project
MAIN_FILE = cmd/main.go
BUILD_DIR = build
BINARY_NAME = $(BUILD_DIR)/$(APP_NAME)

# Go相关变量
GO = go
GOFMT = gofmt
GOLINT = golint
GOVET = go vet
GOTEST = go test

# 默认目标
.PHONY: help
help: ## 显示帮助信息
	@echo "Gin框架学习项目 - 可用命令："
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# 运行相关
.PHONY: run
run: ## 运行项目
	@echo "正在启动Gin学习项目..."
	$(GO) run $(MAIN_FILE)

.PHONY: build
build: ## 构建项目
	@echo "正在构建项目..."
	@mkdir -p $(BUILD_DIR)
	$(GO) build -o $(BINARY_NAME) $(MAIN_FILE)
	@echo "构建完成: $(BINARY_NAME)"

.PHONY: build-linux
build-linux: ## 构建Linux版本
	@echo "正在构建Linux版本..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 $(GO) build -o $(BINARY_NAME)-linux-amd64 $(MAIN_FILE)
	@echo "Linux版本构建完成: $(BINARY_NAME)-linux-amd64"

.PHONY: build-windows
build-windows: ## 构建Windows版本
	@echo "正在构建Windows版本..."
	@mkdir -p $(BUILD_DIR)
	GOOS=windows GOARCH=amd64 $(GO) build -o $(BINARY_NAME)-windows-amd64.exe $(MAIN_FILE)
	@echo "Windows版本构建完成: $(BINARY_NAME)-windows-amd64.exe"

# 依赖管理
.PHONY: deps
deps: ## 安装依赖
	@echo "正在安装依赖..."
	$(GO) mod download
	$(GO) mod tidy

.PHONY: update-deps
update-deps: ## 更新依赖
	@echo "正在更新依赖..."
	$(GO) get -u ./...
	$(GO) mod tidy

# 代码质量
.PHONY: fmt
fmt: ## 格式化代码
	@echo "正在格式化代码..."
	$(GOFMT) -s -w .

.PHONY: vet
vet: ## 代码检查
	@echo "正在进行代码检查..."
	$(GOVET) ./...

.PHONY: lint
lint: ## 代码规范检查
	@echo "正在进行代码规范检查..."
	@if command -v $(GOLINT) >/dev/null 2>&1; then \
		$(GOLINT) ./...; \
	else \
		echo "golint未安装，请运行: go install golang.org/x/lint/golint@latest"; \
	fi

.PHONY: check
check: fmt vet lint ## 执行所有代码检查

# 测试相关
.PHONY: test
test: ## 运行测试
	@echo "正在运行测试..."
	$(GOTEST) -v ./...

.PHONY: test-coverage
test-coverage: ## 运行测试并生成覆盖率报告
	@echo "正在运行测试并生成覆盖率报告..."
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "覆盖率报告已生成: coverage.html"

.PHONY: benchmark
benchmark: ## 运行基准测试
	@echo "正在运行基准测试..."
	$(GOTEST) -bench=. -benchmem ./...

# 文档相关
.PHONY: docs
docs: ## 生成Swagger文档
	@echo "正在生成Swagger文档..."
	@if command -v swag >/dev/null 2>&1; then \
		swag init -g cmd/main.go; \
	else \
		echo "swag未安装，请运行: go install github.com/swaggo/swag/cmd/swag@latest"; \
	fi

.PHONY: serve-docs
serve-docs: ## 启动文档服务器
	@echo "正在启动文档服务器..."
	@if command -v swag >/dev/null 2>&1; then \
		swag serve cmd/main.go; \
	else \
		echo "swag未安装，请运行: go install github.com/swaggo/swag/cmd/swag@latest"; \
	fi

# 清理相关
.PHONY: clean
clean: ## 清理构建文件
	@echo "正在清理构建文件..."
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html
	@rm -f docs/docs.go docs/swagger.json docs/swagger.yaml

.PHONY: clean-all
clean-all: clean ## 清理所有临时文件
	@echo "正在清理所有临时文件..."
	$(GO) clean -cache
	$(GO) clean -testcache

# 开发相关
.PHONY: dev
dev: ## 开发模式运行（自动重启）
	@echo "正在启动开发模式..."
	@if command -v air >/dev/null 2>&1; then \
		air; \
	else \
		echo "air未安装，请运行: go install github.com/cosmtrek/air@latest"; \
		echo "或者使用: make run"; \
	fi

.PHONY: install-tools
install-tools: ## 安装开发工具
	@echo "正在安装开发工具..."
	$(GO) install github.com/swaggo/swag/cmd/swag@latest
	$(GO) install github.com/cosmtrek/air@latest
	$(GO) install golang.org/x/lint/golint@latest
	$(GO) install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Docker相关
.PHONY: docker-build
docker-build: ## 构建Docker镜像
	@echo "正在构建Docker镜像..."
	docker build -t $(APP_NAME):latest .

.PHONY: docker-run
docker-run: ## 运行Docker容器
	@echo "正在运行Docker容器..."
	docker run -p 8080:8080 --name $(APP_NAME) $(APP_NAME):latest

.PHONY: docker-stop
docker-stop: ## 停止Docker容器
	@echo "正在停止Docker容器..."
	docker stop $(APP_NAME) || true
	docker rm $(APP_NAME) || true

# 部署相关
.PHONY: release
release: clean test build ## 发布版本
	@echo "正在准备发布版本..."
	@echo "发布完成"

# Git相关
.PHONY: git-init
git-init: ## 初始化Git仓库
	@echo "正在初始化Git仓库..."
	git init
	git add .
	git commit -m "Initial commit: Gin框架学习项目"

.PHONY: git-status
git-status: ## 查看Git状态
	git status

.PHONY: git-push
git-push: ## 推送到远程仓库
	@echo "正在推送到远程仓库..."
	git push origin main

# 项目信息
.PHONY: info
info: ## 显示项目信息
	@echo "项目名称: $(APP_NAME)"
	@echo "Go版本: $(shell go version)"
	@echo "构建目录: $(BUILD_DIR)"
	@echo "二进制文件: $(BINARY_NAME)"
	@echo ""
	@echo "模块信息:"
	$(GO) list -m all

# 快速启动
.PHONY: quick-start
quick-start: deps docs run ## 快速启动项目（安装依赖->生成文档->运行）

# 完整检查
.PHONY: full-check
full-check: deps check test-coverage ## 完整检查（安装依赖->代码检查->测试覆盖率）

# 默认目标
.DEFAULT_GOAL := help