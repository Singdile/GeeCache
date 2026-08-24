# ==========================================
# GeeCache 项目自动化 Makefile
# ==========================================

# 基础变量定义
SHELL := /bin/bash
BINARY_NAME := geecache
BIN_DIR := bin
MAIN_PATH := ./http-server/main.go

# 编译参数
GOCMD := go
GOBUILD := $(GOCMD) build
GOTEST := $(GOCMD) test
GOCLEAN := $(GOCMD) clean
GOMOD := $(GOCMD) mopppd

# 默认 Target
.PHONY: all
all: fmt vet test build

# ------------------------------------------
# 构建与清理
# ------------------------------------------

## build: 编译可执行二进制文件
.PHONY: build
build:
	@mkdir -p $(BIN_DIR)
	@echo "==> Building binary to $(BIN_DIR)/$(BINARY_NAME)..."
	$(GOBUILD) -v -o $(BIN_DIR)/$(BINARY_NAME) $(MAIN_PATH)

## clean: 清理编译生成的文件与测试缓存
.PHONY: clean
clean:
	@echo "==> Cleaning build artifacts..."
	@rm -rf $(BIN_DIR)
	$(GOCLEAN) -testcache

# ------------------------------------------
# 代码质量与测试
# ------------------------------------------

## fmt: 格式化所有 Go 代码
.PHONY: fmt
fmt:
	@echo "==> Running go fmt..."
	@go fmt ./...

## vet: 执行代码静态检查
.PHONY: vet
vet:
	@echo "==> Running go vet..."
	@$(GOCMD) vet ./...

## tidy: 同步并整理 go.mod / go.sum
.PHONY: tidy
tidy:
	@echo "==> Tidying dependencies..."
	@$(GOMOD) tidy

## test: 执行单元测试
.PHONY: test
test:
	@echo "==> Running unit tests..."
	$(GOTEST) -v ./...

## race: 执行并发竞态检测 (GeeCache 并发测试必备)
.PHONY: race
race:
	@echo "==> Running tests with data race detector..."
	$(GOTEST) -race -v ./...

## cover: 生成测试覆盖率报告并在浏览器打开
.PHONY: cover
cover:
	@echo "==> Generating test coverage..."
	@$(GOTEST) -coverprofile=coverage.out ./...
	@$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report saved to coverage.html"

# ------------------------------------------
# Protobuf 代码生成 (如果进阶使用了 pb 传输)
# ------------------------------------------

## proto: 根据 .proto 文件生成 Go 源码
.PHONY: proto
proto:
	@echo "==> Generating protobuf code..."
	@protoc --go_out=. --go_opt=paths=source_relative ./geecachepb/*.proto

# ------------------------------------------
# GeeCache 多节点集群联调与测试脚本
# ------------------------------------------

## run-cluster: 在后台启动 3 个分布式缓存节点 (8001, 8002, 8003)
.PHONY: run-cluster
run-cluster: build
	@echo "==> Starting 3-node cluster..."
	@./$(BIN_DIR)/$(BINARY_NAME) -port=8001 & echo $$! > .node1.pid
	@./$(BIN_DIR)/$(BINARY_NAME) -port=8002 & echo $$! > .node2.pid
	@./$(BIN_DIR)/$(BINARY_NAME) -port=8003 -api=1 & echo $$! > .node3.pid
	@echo "Cluster started! (Node 8003 has API gateway on :9999)"

## stop-cluster: 停止所有运行中的集群节点
.PHONY: stop-cluster
stop-cluster:
	@echo "==> Stopping cluster nodes..."
	@-kill `cat .node1.pid 2>/dev/null` 2>/dev/null || true
	@-kill `cat .node2.pid 2>/dev/null` 2>/dev/null || true
	@-kill `cat .node3.pid 2>/dev/null` 2>/dev/null || true
	@rm -f .node1.pid .node2.pid .node3.pid
	@echo "Cluster stopped."

## curl-test: 向 API 网关发送测试请求
.PHONY: curl-test
curl-test:
	@echo "==> Querying Tom..."
	curl "http://localhost:9999/api?key=Tom"
	@echo -e "\n==> Querying Jack..."
	curl "http://localhost:9999/api?key=Jack"
	@echo ""

# ------------------------------------------
# 帮助信息
# ------------------------------------------

## help: 显示 Makefile 使用帮助
.PHONY: help
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'
