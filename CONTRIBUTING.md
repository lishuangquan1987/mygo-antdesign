# 贡献指南

欢迎参与 mygo-antdesign！请先阅读 [README](README.md) 与 [AGENTS.md](AGENTS.md)（样式铁律与 API 约定的权威来源）。

## 环境要求

- Go **1.27.4+**（`go.mod` 锁定 MyGo v0.11.1）
- 无 cgo 依赖；Linux/CI 是截图基线**渲染**平台，Windows 是基线**比对**平台（以 `samples/golden/controls/manifest.json` 为准）

## 本地检查

提交前在仓库根目录运行：

```bash
go build ./...          # 构建
go vet ./...            # 静态检查
go test -count=1 ./...  # 单元测试 + 截图基线
golangci-lint run       # lint（配置见 .golangci.yml）
go run ./internal/check # 样式铁律：禁止 widgets/extra 裸颜色/裸间距
```

## 新增控件 / 示例的 DoD

1. 签名遵循函数式选项约定（见 AGENTS.md §4.1）。
2. 颜色 / 间距全部走 Token（`go run ./internal/check` 通过）。
3. 标准与紧凑密度、亮 / 暗主题截图无异常。
4. 键盘可达；无文字的交互元素必须有 `Label`（朗读名）。
5. 示例写入 `samples/<分组>/demo.go` 并注册到 `gallery/main.go`；新示例的
   截图基线会在基线平台首次运行测试时自动生成。
6. 默认文案进 `internal.Locale`（不要在控件里硬编码用户可见文字）。

## API 稳定性与弃用策略

当前处于 v0.x：API 仍可能调整，但遵循以下约定：

1. **不兼容变更**在 CHANGELOG 的「变更」小节明示，并给出迁移写法
   （必要时同步 docs/08 迁移指南）。
2. **弃用**先标记后删除：旧 API 加 `// Deprecated: 使用 xxx` 注释，保留
   至少一个次版本；`go vet` 会对弃用调用给出提示。
3. 导出的构造函数 / 选项新增参数一律走**函数式选项**（追加 Option），
   不改既有签名。

## 提交信息

使用中文，格式 `feat(widgets): ...` / `fix(theme): ...` / `docs: ...`，
一个提交一个主题。

## 报告问题

- Bug：使用 issue 模板（附最小复现与截图）。
- 视觉差异：附 `go run ./scripts/visualcheck -group <分组>` 的输出 PNG。
