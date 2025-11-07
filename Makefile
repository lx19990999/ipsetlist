# Makefile for IPSetList

# 构建变量
BINARY_NAME=ipsetlist
VERSION=1.0.0
BUILD_DIR=build

# Go参数
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# 构建标志
LDFLAGS=-ldflags "-s -w -X main.Version=$(VERSION)"

# 默认目标
.PHONY: all
all: test build

# 构建当前平台
.PHONY: build
build:
	$(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME) -v

# 运行测试
.PHONY: test
test:
	$(GOTEST) -v ./...

# 清理构建文件
.PHONY: clean
clean:
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_NAME).exe

# 下载依赖
.PHONY: deps
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# 格式化代码
.PHONY: fmt
fmt:
	gofmt -s -w .

# 检查代码
.PHONY: vet
vet:
	$(GOCMD) vet ./...

# 构建所有平台
.PHONY: build-all
build-all: build-windows build-linux build-darwin

# Windows构建
.PHONY: build-windows
build-windows:
	GOOS=windows GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe
	GOOS=windows GOARCH=386 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-386.exe

# Linux构建
.PHONY: build-linux
build-linux:
	GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64
	GOOS=linux GOARCH=386 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-386
	GOOS=linux GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64

# macOS构建
.PHONY: build-darwin
build-darwin:
	GOOS=darwin GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64
	GOOS=darwin GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64

# 运行程序
.PHONY: run
run:
	$(GOCMD) run main.go

# 安装到系统
.PHONY: install
install: build
	cp $(BINARY_NAME) /usr/local/bin/

# 卸载
.PHONY: uninstall
uninstall:
	rm -f /usr/local/bin/$(BINARY_NAME)

# 创建发布包
.PHONY: package
package: build-all
	mkdir -p $(BUILD_DIR)/releases
	cd $(BUILD_DIR) && \
	for file in $(BINARY_NAME)-*; do \
		if [[ "$$file" == *.exe ]]; then \
			zip releases/$$file.zip $$file; \
		else \
			tar -czf releases/$$file.tar.gz $$file; \
		fi; \
	done

# 显示帮助
.PHONY: help
help:
	@echo "可用的目标:"
	@echo "  make              - 运行测试并构建当前平台"
	@echo "  make build        - 构建当前平台"
	@echo "  make test         - 运行测试"
	@echo "  make clean        - 清理构建文件"
	@echo "  make deps         - 下载依赖"
	@echo "  make fmt          - 格式化代码"
	@echo "  make vet          - 检查代码"
	@echo "  make build-all    - 构建所有平台"
	@echo "  make build-windows- 构建Windows版本"
	@echo "  make build-linux  - 构建Linux版本"
	@echo "  make build-darwin - 构建macOS版本"
	@echo "  make run          - 运行程序"
	@echo "  make install      - 安装到系统"
	@echo "  make uninstall    - 卸载程序"
	@echo "  make package      - 创建发布包"
	@echo "  make help         - 显示帮助"