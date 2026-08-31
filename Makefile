# Makefile —— ProGit 跨平台构建与发布
# 说明：make 变量 $(GOPATH) 优先使用 `go env GOPATH`，避免硬编码路径。

BINARY      := progit
VERSION     ?= 0.1.0
GOPATH_BIN  := $(shell go env GOPATH)/bin

.PHONY: all build build-windows build-linux install test demo clean fmt vet

## all: 默认构建当前平台
all: build

## build: 构建当前平台二进制
build:
	go build -ldflags "-s -w -X main.version=$(VERSION)" -o $(BINARY) .

## build-windows: 交叉编译 Windows amd64 -> progit.exe
build-windows:
	GOOS=windows GOARCH=amd64 go build -ldflags "-s -w -X main.version=$(VERSION)" -o $(BINARY).exe .

## build-linux: 交叉编译 Linux amd64 -> progit
build-linux:
	GOOS=linux GOARCH=amd64 go build -ldflags "-s -w -X main.version=$(VERSION)" -o $(BINARY) .

## install: 安装到 GOPATH/bin（或系统 PATH）
install: build
	@mkdir -p "$(GOPATH_BIN)"
	cp $(BINARY) "$(GOPATH_BIN)/$(BINARY)"
	@echo "已安装到 $(GOPATH_BIN)/$(BINARY)"

## test: 运行单元测试（覆盖 scanner 解析函数）
test:
	go test -v -cover ./...

## fmt: 格式化代码
fmt:
	go fmt ./...

## vet: 静态检查
vet:
	go vet ./...

## demo: 生成 asciinema 录制指令
demo:
	@echo "录制演示："
	@echo "  asciinema rec progit-demo.cast --command ./$(BINARY)"
	@echo "上传分享："
	@echo "  asciinema upload progit-demo.cast"
	@echo "转 GIF（需 agg）："
	@echo "  agg progit-demo.cast progit-demo.gif"

## clean: 清理构建产物
clean:
	rm -f $(BINARY) $(BINARY).exe *.cast *.gif
