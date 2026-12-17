# 0004 · v1 / v2 双线并行：v1 基于 MyGo v0.11.1，v2 迁移到 MyGo v1.x

日期：2026-12-16（2026-12-17 补充方案 A 发布模型）

## 状态

已采纳（v2 已在 `next/v2` 完成迁移，合并后成为 `main`；v1 维护线保留在 `release/v1`。
v2 的迁移台账见 `next/v2` 分支（合并后为 `main`）的 `docs/design/15-v2-migration.md`）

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

1. **同仓库、双分支、双维护线**：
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
3. **Tag 与发布（2026-12-17 方案 A）**：`v2.*` 只打在 `main`（提升后的 v2）上，
   `v2.x` 是唯一正常发布主线——新的 GitHub Release、Pages、Homebrew/Scoop 与安装包只发布
   v2.x。`v1.*` 只打在 `release/v1` 的提交上；`release/v1` 冻结为 legacy 维护线，
   关键 bug 修复通过**仅打 git tag（`v1.x.y`，如 `v1.0.2`）、不创建 GitHub Release**
   交付：Go module 按 tag 解析版本，`go get .../ant@latest` 仍能拿到最新 v1 tag；只有
   分支提交而没有 tag 不会被 `@latest` 拉取，已固定的旧版本也不会自动升级。不要为 v1
   创建 GitHub Release——会触发来自默认分支 main 的发布 workflow 并可能覆盖 v2 的
   Pages/Homebrew/Scoop 产物（见第 5 条）。发布前必须校验 tag 与 `go.mod` 的模块路径 /
   MyGo 依赖匹配，并更新 `release/v1` 的 CHANGELOG。
4. **共享与分叉**：控件实现、示例 view、Gallery 逻辑、截图基线不跨线共享（引擎不同，
   API 不同）；设计 Token 数值、色板生成、图标数据、antd 视觉规格、API 规则与测试守卫
   共享。跨线修复先在一侧完成再按需移植并重跑各自基线。
5. **CI / 发布 / 站点**：两条分支各自运行 build / test / style check / API check；
   v1 维护期可减重视觉矩阵。合并 `next/v2` 后 Pages 在线预览、静态文档站与包管理器清单
   只由 v2 发布（默认指向 main/v2）；v1 修复仅打 tag，不建 Release、不部署 Pages/包管理器。
   若未来要让 v1 也重新发布 GitHub Release/二进制，必须先补齐 workflow 的双线隔离
   （按 tag 判断分支与构建配置，v1 不覆盖 v2 站点/包管理器，或使用版本化路径/包名）。
6. **迁移工具**：v2 的机械改写使用官方 `mygo migrate-ui`。因本仓 `ant.Space(c, …)` 与
   `ui.Theme.Space(n)` 同名，beta.13 迁移器会误丢 `Space` 参数（实测 680 处）；用本地
   修补的迁移器副本（仅把「本包带 context 函数」的删参限制为直接标识符调用）重新迁移，
   不改动 MyGo 依赖源码。该修补将在正式版发布后复核是否已在上游修复。

## 后果

- 正向：v1 用户不受 v2 开发影响；v2 可以按 MyGo 1.x 模型彻底重写；同一仓库/社区入口。
- 负向：两条分支的控件、示例与基线要各自维护；按方案 A，v1 冻结后不再有新的正式
  GitHub Release/Pages/包管理器产物（只通过 git tag 交付 Go module 修复），若未来需要
  v1 重新公开发布二进制/站点，必须先完成 workflow 双线隔离，否则会与 v2 互相覆盖。
- 约束：v1 线不做与 v2 同步的新功能（只在必要时回补零破坏的小增量）；README 顶部用
  「v1 / v2 如何选择」表说明 MyGo 版本对照，并写明 v1 legacy tag-only 维护的发布模型。
