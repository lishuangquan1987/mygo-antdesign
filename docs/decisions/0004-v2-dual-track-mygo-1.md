# 0004 · v1 / v2 双线并行：v1 基于 MyGo v0.11.1，v2 迁移到 MyGo v1.x

日期：2026-12-16

## 状态

已采纳（实现进行中，见 `docs/design/15-v2-migration.md`）

## 背景

- `mygo-antdesign v1.0.0` 已于 2026-12-16 发布，API 冻结在 **MyGo v0.11.1**（立即模式，
  `func(c *ui.Context, …)` + `*T` 指针绑定 + `ui.Local`），见 ADR 0003。
- MyGo 1.0 把 `ui` 引擎整体换成了**保留模式 + 信号**（`func()` 视图只运行一次、
  `*ui.Signal[T]`、`style` 属性、`ui.Show/For/Dynamic`、控件不再轮询 `Hovered()` /
  `Clicked()`）。1.x 预发布（当前 `v1.0.0-beta.13`）已具备官方迁移工具
  `mygo migrate-ui` 与迁移文档。
- 两代 MyGo 的编程模型不兼容，且同一个 Go 构建只能依赖一个 `github.com/egoist/mygo`
  版本；v1 与 v2 的 `ant` 不能在同一个程序中共存。用户需要的是：继续用 MyGo 0.11.1
  的项目留在 v1 线，升级到 MyGo 1.x 的项目平滑使用 v2 线；两条线在同一仓库平行演进。

## 决策

1. **同仓库、双分支、双发布线**：
   - `release/v1`：v1 维护线，`module github.com/lishuangquan1987/mygo-antdesign`，
     `require github.com/egoist/mygo v0.11.x`（当前 v0.11.1）；API 冻结，只做
     bugfix / 安全修复 / 必要的小增量（`v1.0.1`、`v1.1.0`…）。`v1.0.0` 已发布
     （commit `00e9a60`），`v1.0.1` 为首个补丁（当前基线 `35307a9`）。
   - `next/v2`：v2 迁移线，目标 `module github.com/lishuangquan1987/mygo-antdesign/v2`，
     `require github.com/egoist/mygo v1.x`（当前 `v1.0.0-beta.13`，MyGo 1.0 正式版
     发布后升级）；API 以 MyGo 1.x 的信号模型重新设计，在 `v2.0.0` 前可调整。
     迁移完成并验收后把 `next/v2` 提升为 `main`。
2. **模块路径隔离**：v2 使用 `/v2` 主版本后缀，v1 保持无后缀；这样 `go get` 能分别
   解析 v1.x / v2.x，`.../ant@latest` 仍只命中 v1 线。模块路径切换在 v2 发布前完成，
   切换时同步仓库内所有 import 与文档示例。**为什么 v1 不能写成 `/v1/ant`**：Go 的
   major-version suffix 只允许 v2 及以上（`/v2`、`/v3`…）；把模块声明为
   `.../mygo-antdesign/v1` 或 `require .../v1 v1.x.y` 会被 `go` 判为 malformed module
   path（`major version suffixes ... are only allowed for v2 or later`）。v1.x 的标准
   路径只能是仓库根下的 `.../ant`（`.../mygo-antdesign/ant`）。
3. **Tag 与发布**：`v1.*` 只打在 `release/v1` 的提交上；`v2.*` 只打在 `main`
   （提升后的 v2）上。发布前必须校验 tag 与 `go.mod` 的模块路径 / MyGo 依赖匹配。
4. **共享与分叉**：控件实现、示例 view、Gallery 逻辑、截图基线不跨线共享（引擎不同，
   API 不同）；设计 Token 数值、色板生成、图标数据、antd 视觉规格、API 规则与测试守卫
   共享。跨线修复先在一侧完成再按需移植并重跑各自基线。
5. **CI / 发布 / 站点**：两条分支各自运行 build / test / style check / API check；
   v1 维护期可减重视觉矩阵。在线预览与静态文档站、包管理器清单需区分版本
   （默认指向 v2；v1 归档到版本化路径/包名或仅保留 Release 附件）。在实施前保持
   现有 v1 站点不变。
6. **迁移工具**：v2 的机械改写使用官方 `mygo migrate-ui`。因本仓 `ant.Space(c, …)` 与
   `ui.Theme.Space(n)` 同名，beta.13 迁移器会误丢 `Space` 参数（实测 680 处）；用本地
   修补的迁移器副本（仅把「本包带 context 函数」的删参限制为直接标识符调用）重新迁移，
   不改动 MyGo 依赖源码。该修补将在正式版发布后复核是否已在上游修复。

## 后果

- 正向：v1 用户不受 v2 开发影响；v2 可以按 MyGo 1.x 模型彻底重写；同一仓库/社区入口。
- 负向：两条分支的控件、示例与基线要各自维护，v2 在迁移期有大量一次性工作；
  Pages 与 Homebrew/Scoop 需要版本化，否则 v1/v2 发布互相覆盖。
- 约束：v1 线不做与 v2 同步的新功能（只在必要时回补零破坏的小增量）；v2 迁移未完成前
  不在 README 宣称 v2 可用，README 将新增「v1 / v2 如何选择」章节并标注 MyGo 版本对照。
