# 桌面日历 —— MyGo 原生 UI 版本
# MyGo 纯 Go、无 cgo，任意平台可交叉编译全部平台的应用与安装包。

GO ?= go
GOTOOLCHAIN ?= go1.27.4
# 版本信息通过 ldflags 注入（go build 直接构建时使用）。
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME ?= $(shell date '+%Y-%m-%d_%H:%M:%S')
GIT_COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
LDFLAGS = -w -s -X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME) -X main.gitCommit=$(GIT_COMMIT)

.PHONY: dev build build-all run test clean generate

# 开发模式：mygo dev 构建开发版并启动，改 Go 代码自动重建重启。
dev:
	GOTOOLCHAIN=$(GOTOOLCHAIN) $(GO) tool mygo dev

# 构建当前平台的安装包（含图标、桌面项等）。
build:
	GOTOOLCHAIN=$(GOTOOLCHAIN) $(GO) tool mygo build

# 交叉构建全部平台（macOS 通用二进制 / Windows / Linux）。
build-all:
	GOTOOLCHAIN=$(GOTOOLCHAIN) $(GO) tool mygo build -platform darwin/universal,windows/amd64,linux/amd64

# 直接构建当前平台裸二进制（不走打包，便于快速验证，注入版本信息）。
run:
	GOTOOLCHAIN=$(GOTOOLCHAIN) $(GO) build -ldflags="$(LDFLAGS)" -o desktopcal .

test:
	GOTOOLCHAIN=$(GOTOOLCHAIN) $(GO) test ./...

# 生成资源（binding/图标等，MyGo 目前原生 UI 无需生成 TS 客户端）。
generate:
	GOTOOLCHAIN=$(GOTOOLCHAIN) $(GO) tool mygo generate

clean:
	rm -rf build/out dist desktopcal
