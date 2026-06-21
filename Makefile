# ==============================================================================
# NetMon - 进程级流量监控工具 Makefile
# ==============================================================================

# --- 变量定义 ---
APP_NAME := netmon
MAIN_PATH := ./cmd/netmon
OUTPUT_DIR := ./bin

# 统一使用项目内的第三方依赖目录
SDK_DIR := ./third_party/npcap-sdk

# 链接参数优化
LDFLAGS := -s -w

# ==============================================================================
# 基础命令
# ==============================================================================
.PHONY: all clean fmt vet run help build build-linux build-win-local build-win-cross

all: fmt vet build

help:
	@echo "可用命令:"
	@echo "  make build               - 编译适合当前系统的版本"
	@echo "  make build-linux         - 显式编译 Linux (amd64) 版本"
	@echo "  make build-win-local     - 在 Windows 机器上本地编译 .exe"
	@echo "  make build-win-cross     - 在 Linux 上交叉编译 .exe"
	@echo "  make clean               - 清理编译输出"
	@echo "  make fmt                 - 格式化代码"

fmt:
	@echo "==> 格式化代码..."
	go fmt ./...

vet:
	@echo "==> 运行静态检查..."
	go vet ./...

clean:
	@echo "==> 清理 $(OUTPUT_DIR) 目录..."
	rm -rf $(OUTPUT_DIR)

run: build
	@echo "==> 运行..."
	./$(OUTPUT_DIR)/$(APP_NAME)

# ==============================================================================
# 编译目标 (使用 GNU Make 的 target-specific variables 解决跨平台环境变量差异)
# ==============================================================================

# 默认编译
build: export CGO_ENABLED=1
build:
	@echo "==> 编译当前系统版本..."
	go build -ldflags="$(LDFLAGS)" -o $(OUTPUT_DIR)/$(APP_NAME) $(MAIN_PATH)

# Linux 版本
build-linux: export CGO_ENABLED=1
build-linux: export GOOS=linux
build-linux: export GOARCH=amd64
build-linux:
	@echo "==> 编译 Linux amd64 版本..."
	go build -ldflags="$(LDFLAGS)" -o $(OUTPUT_DIR)/$(APP_NAME)-linux-amd64 $(MAIN_PATH)

# Windows 本地编译
build-win-local: export CGO_ENABLED=1
build-win-local: export GOOS=windows
build-win-local: export GOARCH=amd64
build-win-local: export CGO_CFLAGS=-I $(SDK_DIR)/Include
build-win-local: export CGO_LDFLAGS=-L $(SDK_DIR)/Lib/x64 -lwpcap -lPacket
build-win-local:
	@echo "==> 在 Windows 环境本地编译..."
	go build -ldflags="$(LDFLAGS)" -o $(OUTPUT_DIR)/$(APP_NAME).exe $(MAIN_PATH)

# Arch Linux 交叉编译 Windows 版本
build-win-cross: export CGO_ENABLED=1
build-win-cross: export GOOS=windows
build-win-cross: export GOARCH=amd64
build-win-cross: export CC=x86_64-w64-mingw32-gcc
build-win-cross: export CGO_CFLAGS=-I $(SDK_DIR)/Include
build-win-cross: export CGO_LDFLAGS=-L $(SDK_DIR)/Lib/x64 -lwpcap -lPacket
build-win-cross:
	@echo "==> 在 Linux 上交叉编译 Windows 版本..."
	go build -ldflags="$(LDFLAGS)" -o $(OUTPUT_DIR)/$(APP_NAME)-windows-amd64.exe $(MAIN_PATH)