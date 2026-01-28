# Makefile for wx-book-gift-backend
# 方案三：开发友好版本 - 包含开发工具和完整构建功能

# 变量定义
APP_NAME := wx-gift
BIN_DIR := bin
CMD_DIR := cmd
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')
GIT_COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# Go 相关变量
GO := go
GOFMT := gofmt
GOLINT := golangci-lint
GOFLAGS := -ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME) -X main.GitCommit=$(GIT_COMMIT)"
GOBUILD := CGO_ENABLED=0 $(GO) build $(GOFLAGS)
GOBUILD_CGO := CGO_ENABLED=1 $(GO) build $(GOFLAGS)

# 构建目标平台（支持交叉编译）
GOOS ?= $(shell go env GOOS)
GOARCH ?= $(shell go env GOARCH)

# 默认目标
.DEFAULT_GOAL := help

# 颜色定义（用于输出）
COLOR_RESET := \033[0m
COLOR_BOLD := \033[1m
COLOR_GREEN := \033[32m
COLOR_YELLOW := \033[33m
COLOR_BLUE := \033[34m

##@ 构建相关

.PHONY: build
build: ## 构建应用（当前平台，启用 CGO 支持 SQLite）
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)构建应用（启用 CGO，支持 SQLite）...$(COLOR_RESET)"
	@mkdir -p $(BIN_DIR)
	@echo "$(COLOR_BLUE)构建主应用: $(APP_NAME)$(COLOR_RESET)"
	@GOOS=$(GOOS) GOARCH=$(GOARCH) $(GOBUILD_CGO) -o $(BIN_DIR)/$(APP_NAME) ./$(CMD_DIR)
	@echo "$(COLOR_GREEN)✓ 构建完成: $(BIN_DIR)/$(APP_NAME)$(COLOR_RESET)"

.PHONY: build-linux
build-linux: ## 构建 Linux 版本（amd64 + arm64，禁用 CGO，适合生产环境 MySQL）
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)构建 Linux 版本（amd64 + arm64）...$(COLOR_RESET)"
	@mkdir -p $(BIN_DIR)
	@echo "$(COLOR_BLUE)构建 Linux amd64 版本...$(COLOR_RESET)"
	@GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BIN_DIR)/$(APP_NAME)-linux-amd64 ./$(CMD_DIR)
	@echo "$(COLOR_BLUE)构建 Linux arm64 版本...$(COLOR_RESET)"
	@GOOS=linux GOARCH=arm64 $(GOBUILD) -o $(BIN_DIR)/$(APP_NAME)-linux-arm64 ./$(CMD_DIR)
	@echo "$(COLOR_GREEN)✓ Linux 版本构建完成（支持 amd64 和 arm64）$(COLOR_RESET)"
	@echo "$(COLOR_YELLOW)注意: 此版本禁用 CGO，仅支持 MySQL，不支持 SQLite$(COLOR_RESET)"

.PHONY: build-linux-amd64
build-linux-amd64: ## 构建 Linux amd64 版本
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)构建 Linux amd64 版本...$(COLOR_RESET)"
	@mkdir -p $(BIN_DIR)
	@GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BIN_DIR)/$(APP_NAME)-linux-amd64 ./$(CMD_DIR)
	@echo "$(COLOR_GREEN)✓ Linux amd64 版本构建完成$(COLOR_RESET)"

.PHONY: build-linux-arm64
build-linux-arm64: ## 构建 Linux arm64 版本
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)构建 Linux arm64 版本...$(COLOR_RESET)"
	@mkdir -p $(BIN_DIR)
	@GOOS=linux GOARCH=arm64 $(GOBUILD) -o $(BIN_DIR)/$(APP_NAME)-linux-arm64 ./$(CMD_DIR)
	@echo "$(COLOR_GREEN)✓ Linux arm64 版本构建完成$(COLOR_RESET)"

.PHONY: build-linux-cgo
build-linux-cgo: ## 构建 Linux 版本（启用 CGO，支持 SQLite，需要交叉编译工具链）
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)构建 Linux 版本（启用 CGO，支持 SQLite）...$(COLOR_RESET)"
	@echo "$(COLOR_YELLOW)警告: 启用 CGO 需要安装交叉编译工具链$(COLOR_RESET)"
	@echo "$(COLOR_BLUE)macOS: brew install FiloSottile/musl-cross/musl-cross$(COLOR_RESET)"
	@echo "$(COLOR_BLUE)或使用: CC=x86_64-linux-musl-gcc CXX=x86_64-linux-musl-g++$(COLOR_RESET)"
	@mkdir -p $(BIN_DIR)
	@echo "$(COLOR_BLUE)构建 Linux amd64 版本（CGO）...$(COLOR_RESET)"
	@GOOS=linux GOARCH=amd64 $(GOBUILD_CGO) -o $(BIN_DIR)/$(APP_NAME)-linux-amd64-cgo ./$(CMD_DIR)
	@echo "$(COLOR_GREEN)✓ Linux CGO 版本构建完成（支持 SQLite）$(COLOR_RESET)"

.PHONY: build-linux-optimized
build-linux-optimized: ## 构建 Linux 优化版本（减小体积，适合生产环境）
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)构建 Linux 优化版本...$(COLOR_RESET)"
	@mkdir -p $(BIN_DIR)
	@echo "$(COLOR_BLUE)构建 Linux amd64 优化版本...$(COLOR_RESET)"
	@GOOS=linux GOARCH=amd64 $(GOBUILD) -trimpath -ldflags "-s -w $(GOFLAGS)" -o $(BIN_DIR)/$(APP_NAME)-linux-amd64 ./$(CMD_DIR)
	@echo "$(COLOR_BLUE)构建 Linux arm64 优化版本...$(COLOR_RESET)"
	@GOOS=linux GOARCH=arm64 $(GOBUILD) -trimpath -ldflags "-s -w $(GOFLAGS)" -o $(BIN_DIR)/$(APP_NAME)-linux-arm64 ./$(CMD_DIR)
	@echo "$(COLOR_GREEN)✓ Linux 优化版本构建完成$(COLOR_RESET)"

.PHONY: build-windows
build-windows: ## 构建 Windows 版本
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)构建 Windows 版本...$(COLOR_RESET)"
	@mkdir -p $(BIN_DIR)
	@GOOS=windows GOARCH=amd64 $(GOBUILD) -o $(BIN_DIR)/$(APP_NAME)-windows-amd64.exe ./$(CMD_DIR)
	@echo "$(COLOR_GREEN)✓ Windows 版本构建完成$(COLOR_RESET)"

.PHONY: build-darwin
build-darwin: ## 构建 macOS 版本
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)构建 macOS 版本...$(COLOR_RESET)"
	@mkdir -p $(BIN_DIR)
	@GOOS=darwin GOARCH=amd64 $(GOBUILD) -o $(BIN_DIR)/$(APP_NAME)-darwin-amd64 ./$(CMD_DIR)
	@GOOS=darwin GOARCH=arm64 $(GOBUILD) -o $(BIN_DIR)/$(APP_NAME)-darwin-arm64 ./$(CMD_DIR)
	@echo "$(COLOR_GREEN)✓ macOS 版本构建完成$(COLOR_RESET)"

.PHONY: build-all
build-all: ## 构建所有平台版本
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)构建所有平台版本...$(COLOR_RESET)"
	@$(MAKE) build-linux
	@$(MAKE) build-windows
	@$(MAKE) build-darwin
	@echo "$(COLOR_GREEN)✓ 所有平台版本构建完成$(COLOR_RESET)"

.PHONY: build-linux-all
build-linux-all: ## 构建所有 Linux 版本（amd64 + arm64 + 优化版本）
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)构建所有 Linux 版本...$(COLOR_RESET)"
	@$(MAKE) build-linux
	@$(MAKE) build-linux-optimized
	@echo "$(COLOR_GREEN)✓ 所有 Linux 版本构建完成$(COLOR_RESET)"

.PHONY: build-optimized
build-optimized: ## 构建优化版本（减小体积）
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)构建优化版本...$(COLOR_RESET)"
	@mkdir -p $(BIN_DIR)
	@GOOS=$(GOOS) GOARCH=$(GOARCH) $(GOBUILD) -trimpath -ldflags "-s -w $(GOFLAGS)" -o $(BIN_DIR)/$(APP_NAME) ./$(CMD_DIR)
	@echo "$(COLOR_GREEN)✓ 优化版本构建完成$(COLOR_RESET)"

##@ 开发相关

.PHONY: dev
dev: ## 开发模式运行主应用（使用 air 热重载）
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)启动开发模式（主应用）...$(COLOR_RESET)"
	@air

.PHONY: dev-draw
dev-draw: ## 开发模式运行开奖程序（使用 air 热重载）
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)启动开发模式（开奖程序）...$(COLOR_RESET)"
	@cd $(CMD_DIR)/draw && air

.PHONY: run
run: ## 运行主应用（开发环境，不使用 air）
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)运行主应用...$(COLOR_RESET)"
	@$(GO) run ./$(CMD_DIR) -env=dev

.PHONY: run-prod
run-prod: ## 运行主应用（生产环境）
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)运行主应用（生产环境）...$(COLOR_RESET)"
	@$(GO) run ./$(CMD_DIR) -env=prod

.PHONY: run-draw
run-draw: ## 运行开奖程序（开发环境，不使用 air）
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)运行开奖程序...$(COLOR_RESET)"
	@$(GO) run ./$(CMD_DIR)/draw -env=dev

.PHONY: run-draw-prod
run-draw-prod: ## 运行开奖程序（生产环境）
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)运行开奖程序（生产环境）...$(COLOR_RESET)"
	@$(GO) run ./$(CMD_DIR)/draw -env=prod


##@ 测试相关

.PHONY: test
test: ## 运行所有测试
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)运行测试...$(COLOR_RESET)"
	@$(GO) test -v ./...

.PHONY: test-coverage
test-coverage: ## 运行测试并生成覆盖率报告
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)运行测试并生成覆盖率报告...$(COLOR_RESET)"
	@$(GO) test -v -coverprofile=coverage.out ./...
	@$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "$(COLOR_GREEN)✓ 覆盖率报告已生成: coverage.html$(COLOR_RESET)"

.PHONY: test-short
test-short: ## 运行快速测试（跳过集成测试）
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)运行快速测试...$(COLOR_RESET)"
	@$(GO) test -short -v ./...

##@ 代码质量

.PHONY: fmt
fmt: ## 格式化代码
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)格式化代码...$(COLOR_RESET)"
	@$(GOFMT) -s -w .
	@echo "$(COLOR_GREEN)✓ 代码格式化完成$(COLOR_RESET)"

.PHONY: vet
vet: ## 运行 go vet 检查
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)运行 go vet...$(COLOR_RESET)"
	@$(GO) vet ./...
	@echo "$(COLOR_GREEN)✓ go vet 检查完成$(COLOR_RESET)"

.PHONY: lint
lint: ## 运行代码检查（需要安装 golangci-lint）
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)运行代码检查...$(COLOR_RESET)"
	@if command -v $(GOLINT) > /dev/null; then \
		$(GOLINT) run ./...; \
	else \
		echo "$(COLOR_YELLOW)警告: golangci-lint 未安装，跳过检查$(COLOR_RESET)"; \
		echo "$(COLOR_BLUE)安装: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest$(COLOR_RESET)"; \
	fi

.PHONY: check
check: fmt vet lint ## 运行所有代码检查

##@ 依赖管理

.PHONY: deps
deps: ## 下载依赖
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)下载依赖...$(COLOR_RESET)"
	@$(GO) mod download
	@$(GO) mod tidy
	@echo "$(COLOR_GREEN)✓ 依赖下载完成$(COLOR_RESET)"

.PHONY: deps-update
deps-update: ## 更新依赖
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)更新依赖...$(COLOR_RESET)"
	@$(GO) get -u ./...
	@$(GO) mod tidy
	@echo "$(COLOR_GREEN)✓ 依赖更新完成$(COLOR_RESET)"

.PHONY: deps-verify
deps-verify: ## 验证依赖
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)验证依赖...$(COLOR_RESET)"
	@$(GO) mod verify
	@echo "$(COLOR_GREEN)✓ 依赖验证完成$(COLOR_RESET)"

##@ 数据库相关

.PHONY: migrate
migrate: ## 执行数据库迁移（通过运行应用自动执行）
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)数据库迁移会在应用启动时自动执行$(COLOR_RESET)"
	@echo "$(COLOR_BLUE)提示: 运行 'make run' 或 'make run-prod' 会自动执行迁移$(COLOR_RESET)"

##@ Docker 相关

.PHONY: docker-build
docker-build: ## 构建 Docker 镜像
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)构建 Docker 镜像...$(COLOR_RESET)"
	@docker build -t $(APP_NAME):$(VERSION) .
	@docker tag $(APP_NAME):$(VERSION) $(APP_NAME):latest
	@echo "$(COLOR_GREEN)✓ Docker 镜像构建完成$(COLOR_RESET)"

.PHONY: docker-run
docker-run: ## 运行 Docker 容器
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)运行 Docker 容器...$(COLOR_RESET)"
	@docker run --rm -p 8080:8080 $(APP_NAME):latest

##@ 清理相关

.PHONY: clean
clean: ## 清理构建产物
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)清理构建产物...$(COLOR_RESET)"
	@rm -rf $(BIN_DIR)
	@rm -f coverage.out coverage.html
	@echo "$(COLOR_GREEN)✓ 清理完成$(COLOR_RESET)"

.PHONY: clean-all
clean-all: clean ## 清理所有生成文件（包括测试缓存）
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)清理所有文件...$(COLOR_RESET)"
	@$(GO) clean -cache -testcache -modcache
	@echo "$(COLOR_GREEN)✓ 完全清理完成$(COLOR_RESET)"


##@ 帮助信息

.PHONY: help
help: ## 显示帮助信息
	@echo "$(COLOR_BOLD)$(COLOR_GREEN)wx-book-gift-backend Makefile$(COLOR_RESET)"
	@echo ""
	@echo "$(COLOR_BOLD)用法:$(COLOR_RESET)"
	@echo "  make [target]"
	@echo ""
	@echo "$(COLOR_BOLD)可用目标:$(COLOR_RESET)"
	@awk 'BEGIN {FS = ":.*##"; printf ""} /^[a-zA-Z_-]+:.*?##/ { \
		printf "  $(COLOR_BLUE)%-20s$(COLOR_RESET) %s\n", $$1, $$2 \
	} /^##@/ { \
		printf "\n$(COLOR_BOLD)$(COLOR_GREEN)%s$(COLOR_RESET)\n", substr($$0, 5) \
	}' $(MAKEFILE_LIST)
	@echo ""
	@echo "$(COLOR_BOLD)示例:$(COLOR_RESET)"
	@echo "  make build          # 构建应用"
	@echo "  make run            # 运行主应用（开发环境）"
	@echo "  make test           # 运行测试"
	@echo "  make check          # 运行代码检查"
	@echo ""
