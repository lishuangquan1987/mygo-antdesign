# mygo-antdesign 开发命令（可选；不依赖 Make 时可直接执行对应 go 命令）。
SHELL := bash
GO ?= go
VERSION ?= dev
BIN := bin/gallery
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: all help run build web test vet mygo-vet fmt lint check baselines docsite tokens tokens-check api-baseline api-check clean

# apidiff 固定版本：基线（api/ant.txt）与其生成工具绑定，避免工具漂移造成误报。
APIDIFF := golang.org/x/exp/cmd/apidiff@v0.0.0-20261201173642-769317750722

all: check

help:
	@echo "make run        运行 Gallery 示例应用（go run ./gallery）"
	@echo "make build      构建 Gallery 到 $(BIN)"
	@echo "make web        构建 Web/WASM 预览到 gallery/dist/web（含加载页与静态文档）"
	@echo "make test       运行全部测试（go test -count=1 ./...）"
	@echo "make vet        go vet ./..."
	@echo "make mygo-vet   mygo vet .（MyGo 1.x 保留模式静态检查）"
	@echo "make fmt        格式化代码（gofmt -w .）"
	@echo "make check      fmt 检查 + vet + test + 样式铁律"
	@echo "make baselines  重新生成截图基线（Gallery 级 + 逐示例）"
	@echo "make lint       golangci-lint（与 CI 一致）"
	@echo "make docsite    生成静态控件文档到 gallery/dist/web（controls/、sitemap.xml）"
	@echo "make tokens     重新生成设计 Token（tokens/*.json 与 tokens.css）"
	@echo "make tokens-check 校验 tokens/ 是否与 ant 包的主题预设一致"
	@echo "make api-baseline 重新生成导出 API 基线（api/ant.txt；有意破坏 API 后执行）"
	@echo "make api-check   对照基线检查 ant 包是否存在不兼容的 API 变更"
	@echo "make clean      删除构建产物 bin/"

run:
	$(GO) run ./gallery

build:
	mkdir -p bin
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN) ./gallery
	@echo "built $(BIN)"

# 本地复现在线预览（不含 native 示例）：构建 wasm、生成加载页与静态控件文档。
# 需要 mygo CLI（与 go.mod 的 mygo 版本一致）。打开方式：cd gallery/dist/web && python3 -m http.server
web:
	$(GO) run github.com/egoist/mygo/cmd/mygo@$(MYGO_VERSION) build -platform web -o dist ./gallery
	$(GO) run ./tools/pages -dir gallery/dist/web -version "dev-$$(git rev-parse --short HEAD 2>/dev/null || echo dev)"
	$(GO) run ./tools/docsite -out gallery/dist/web -version dev

test:
	$(GO) test -count=1 ./...

vet:
	$(GO) vet ./...

# MyGo 1.x 模型检查（与 CI 同步；固定 CLI 版本）。
MYGO_VERSION := v1.0.0-beta.14
MYGO_CLI := github.com/egoist/mygo/cmd/mygo@$(MYGO_VERSION)
mygo-vet:
	$(GO) run $(MYGO_CLI) vet .

fmt:
	gofmt -w .

check: fmt-check vet mygo-vet lint test style tokens-check api-check

fmt-check:
	@set -euo pipefail; \
	out="$$(git ls-files -z -- '*.go' | xargs -0 gofmt -l)"; \
	if [ -n "$$out" ]; then echo "未格式化：$$out"; exit 1; fi

# golangci-lint 版本必须与 CI（.github/workflows/ci.yml 的 golangci-lint-action，
# 当前 v2.15.0）严格一致：不同版本的默认规则集与分析器实现不同，本地「0 issues」
# 可能是假绿，CI 照样打回。安装见 AGENTS.md §5.1。
lint:
	golangci-lint run ./...

style:
	$(GO) run ./internal/check

docsite:
	$(GO) run ./tools/docsite -out gallery/dist/web

tokens:
	$(GO) run ./tools/tokens -out tokens

tokens-check:
	$(GO) run ./tools/tokens -out tokens -check

# 导出 API 兼容性守卫（1.0 API 冻结的机器化承诺）：
# 两个基线：api/ant.txt（公共包 ant）与 api/internal.txt（经 `Locale = internal.Locale`
# 等别名泄漏进公共面的 internal 导出符号——实测 ./ant 的比对**不覆盖** internal
# 类型字段，internal 必须单独建基线，比对时需 -allow-internal）。
# apidiff 的退出码恒为 0，必须按输出中的「Incompatible changes」判定。
api-baseline:
	$(GO) run $(APIDIFF) -w api/ant.txt ./ant
	$(GO) run $(APIDIFF) -allow-internal -w api/internal.txt ./internal
	$(GO) run $(APIDIFF) -w api/ant-mobile.txt ./ant-mobile
	@echo "基线已更新：api/ant.txt、api/internal.txt、api/ant-mobile.txt（请在 PR 说明中注明变更原因）"

api-check:
	@fail=0; \
	  for pair in "api/ant.txt ./ant" "api/internal.txt ./internal" "api/ant-mobile.txt ./ant-mobile"; do \
	    set -- $$pair; \
	    out="$$($(GO) run $(APIDIFF) -allow-internal $$1 $$2)"; rc=$$?; \
	    if [ $$rc -ne 0 ]; then \
	      echo "$$out"; \
	      echo "apidiff 运行失败（$$1 → $$2，退出码 $$rc）：工具不可用或基线格式不符，不能当作通过。"; \
	      fail=1; continue; \
	    fi; \
	    if echo "$$out" | grep -q "Incompatible changes"; then \
	      echo "$$out"; fail=1; \
	    fi; \
	  done; \
	  if [ $$fail -ne 0 ]; then \
	    echo "检测到不兼容的 API 变更（ant / internal / ant-mobile）。"; \
	    echo "1.0 后禁止破坏性变更；若为有意变更，请运行 make api-baseline 更新基线，并在 PR 说明中注明。"; \
	    exit 1; \
	  fi; \
	  echo "API 兼容性检查通过（无不兼容变更）"

# 重拍全部截图基线：桌面 Gallery 级 + 逐示例 4 主题组合，以及 ant-mobile
# 的 16 张（8 例 × 亮 / 暗）移动端基线。
baselines:
	$(GO) test ./gallery ./samples ./ant-mobile -count=1 -run 'TestGalleryBaselines|TestControlScreenshots|TestMobileScreenshots'

clean:
	rm -rf bin
