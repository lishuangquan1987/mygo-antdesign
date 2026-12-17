# 投递 awesome-go 与对外推广：现状、差距与执行清单

> 对应改进分析报告 §4.13–4.18 与 Issue #13。本文是**可执行**的投递包：条目文本、PR 模板、差距项与时间点。
> 更新日期：2026-12-02（v1.0 发布前）。当前版本与模块路径以 README 为准：`main` 为 v2 主线（`/v2`），`release/v1` 为冻结的 v1.x 维护线。

## 一、结论先说

`awesome-go` 的收录门槛里，本项目目前有 **2 项硬性不满足、1 项需补链接**，因此现在提交会被 CI 直接拦下。其余条件已达标。

| 门槛（来自 awesome-go CONTRIBUTING） | 本项目 | 结论 |
| --- | --- | --- |
| 开源许可（OSI） | MIT | ✅ |
| 仓库根有 `go.mod` | 有 | ✅ |
| 至少一个 SemVer Release（`vX.Y.Z`） | v1.0.0（及 0.3.1–0.7.1） | ✅ |
| **首提交距今 ≥ 5 个月** | 首提交 2026-11-26 → 满 5 个月为 **2027-04-26** | ❌ 需等待 |
| **英文文档（README + pkg.go.dev 注释）** | `README.md` 已是英文主文档（2026-12-02 调整），中文作为 `README.zh-CN.md` 补充；公开 API 的 Godoc 仍以中文为主 | ◐ README 已达标，Godoc 待补齐 |
| 测试覆盖率 ≥ 80%（非数据类） | **92.0%**（CI 口径：`go test -coverpkg=./ant,./internal ./ant ./internal ./samples ./gallery`，含示例渲染测试） | ✅ |
| 持续维护、2 周内响应 | 单人维护，Issue 有标签与模板 | ✅（保持） |
| pkg.go.dev 可访问 | `.../ant` 门面包有包注释与 14 个 Example | ✅ |
| 单 PR 只加一条、分类正确、按字母序 | 见下方条目文本 | ✅（待执行） |
| PR 正文含仓库链接 + pkg.go.dev + 覆盖率链接 | 覆盖率链接缺（无 Codecov） | ⚠️ 需补 |

**执行时间点：2027-04-26 之后。** 在此之前先做第二节的两项准备，否则提交也会被打回，反而消耗维护者耐心。

## 二、提交前的三项准备

### 2.1 英文文档（最关键）

awesome-go 明确要求「README 与 pkg.go.dev 的公开 API 注释为英文」。README 已改为英文主文档（`README.md`），中文版 `README.zh-CN.md` 作为补充；剩余工作集中在 Godoc 注释（以中文为主）。

建议分两步，避免一次性翻译 500+ 导出符号：

1. ~~让 GitHub 首页是英文~~：已完成 —— `README.md` 为英文主文档，`README.zh-CN.md` 为中文补充，仓库首页与语言切换链接均已就位。
2. **补公开 API 的英文 Godoc**：优先 `ant` 门面包对外暴露的高频符号（Button / Input / Form / Table / Select / Modal / ant.Apply 等约 60 个），其余保留中文但保证 `godoc` 首行是英文单句摘要（Go 风格要求首句为摘要句，中英混排也满足工具解析）。

> 这一步同时改善 pkg.go.dev 的可读性 —— 它是 Go 用户搜索 "go antd" 的第一落点（报告 §4.16）。

### 2.2 覆盖率链接

awesome-go 要求 PR 正文给出覆盖率报告链接。两种做法：

- 接 **Codecov**（GitHub App 授权 + `codecov/codecov-action` 上传 `coverage.out`，README 加徽章）；
- 或接 **Coveralls**。

CI 已经生成 `coverage.out`（`.github/workflows/ci.yml` 的「覆盖率」步骤），只需加一个上传步骤。需要仓库管理员在 Codecov/Coveralls 侧授权，属于一次性人工操作。

### 2.3 仓库元数据（已就绪，仅核对）

- topics 已设（`go` `golang` `gui` `antd` …）；
- `homepage` 指向在线预览站；
- Discussions 已开启。

## 三、条目文本（可直接粘贴）

### 3.1 awesome-go（分类：GUI → Toolkits）

`README.md` 中 GUI 段落的条目按字母序插入（`mygo-antdesign` 位于 `m` 开头附近，需按当时列表实际邻居调整位置）：

```md
- [mygo-antdesign](https://github.com/lishuangquan1987/mygo-antdesign) - Ant Design style widget library for MyGo, with theming, dual density, and a live WebAssembly gallery.
```

要求：链接文字必须是仓库名、描述一句话、非营销词、以句号结尾 —— 上面已满足。

### 3.2 awesome-ant-design

该列表按「资源 / 实现」分类，建议投到 *Related Projects* 或 *Tools* 下（以仓库当时分类为准）：

```md
- [mygo-antdesign](https://github.com/lishuangquan1987/mygo-antdesign) - Ant Design tokens and widgets for Go desktop apps (MyGo).
```

### 3.3 PR 正文模板（awesome-go）

```md
Forge link: https://github.com/lishuangquan1987/mygo-antdesign
pkg.go.dev: https://pkg.go.dev/github.com/lishuangquan1987/mygo-antdesign/ant
Coverage: <Codecov / Coveralls 链接>

Adds `mygo-antdesign` under GUI.

It brings Ant Design's design tokens and widget semantics to Go desktop UI
(built on MyGo, pure Go, no cgo): runtime light/dark switching, brand color,
standard/compact density, 99 documented widget pages with runnable examples,
and pixel-regression baselines in CI.

Latest release: v1.0.0. License: MIT.
```

## 四、其它渠道（按性价比排序）

| 渠道 | 做法 | 状态 |
| --- | --- | --- |
| MyGo 官方 README「Ecosystem」 | 给上游 <https://github.com/egoist/mygo> 提 PR，把本库列入生态列表 | 待执行（最精准的流量） |
| 掘金 / 知乎 / V2EX | 发布 [`docs/articles/ant-design-for-go.md`](../articles/ant-design-for-go.md)（已写好，可直接发布） | 文章已就绪 |
| B 站 / 视频号 | 3 分钟演示：切主题、切密度、复制示例代码、wasm 在线体验 | 待录制 |
| Reddit r/golang、Hacker News | 英文标题 + 在线体验链接；配合 3.1 的英文 README | 待执行（需英文 README 先到位） |
| Go 周报（GoCN / GolangWeekly） | 用英文摘要 + 仓库链接投稿 | 待执行 |

## 五、验收

- [ ] `README.md` 为英文、`README.zh-CN.md` 为中文，互相链接
- [ ] 高频公开 API 有英文 Godoc 摘要
- [ ] Codecov / Coveralls 覆盖率链接可用，README 有徽章
- [ ] 首提交满 5 个月（2027-04-26 之后）
- [ ] awesome-go PR 只改 README、单条、字母序、正文含三链接
- [ ] MyGo 生态 PR 已提
- [ ] 介绍文章已发布（至少 1 个渠道）
