# mygo-antdesign 开源项目改进分析报告

> 分析对象：<https://github.com/lishuangquan1987/mygo-antdesign>（main @ `0790f06`，2026-12-02）
> 分析范围：全部 138 个 Go 文件（约 3.2 万行，其中测试 7.7k 行）、README / AGENTS / CONTRIBUTING / docs、`.github/` 社区配置、GitHub 仓库元数据与 Release 记录、在线预览站点。
> 分析维度：开源项目规范、代码质量、使用者上手难易度、可发现性（SEO）、工程与发布。
>
> **阅读提示**：本文是当时的诊断快照（v1 即时模式 / MyGo v0.11.1 时期）；其中「包名/目录不一致」（2.1）、
> 「多包引入」（3.2）等问题已在 0.7 开发中修复——实现包下沉 `internal/`、包名与目录一致、对外只有 `ant`。
> 文中关于状态生命周期 / `view = f(state)` 等描述属于 v1 口径；v2 现状见 README 与 `docs/design/15-v2-migration.md`。

---

## 0. 总览

| 维度 | 现状评分 | 一句话结论 |
| --- | --- | --- |
| 开源规范 | ★★★☆☆ | 基础文件齐全（LICENSE / SECURITY / Issue & PR 模板 / Dependabot），但缺行为准则、第三方许可汇总、商标免责声明，版本信息四处不一致 |
| 代码质量 | ★★★★☆ | 零 panic、零 TODO、样式铁律静态门禁、测试占比 32%，是亮点；短板是大文件/大函数、按"批次"命名文件、导出 API 风格不统一、零 Godoc Example |
| 上手难度 | ★★★☆☆ | Gallery + 可复制示例体验很好；但包名与目录不一致、README 版本号过期、缺用户向教程与 FAQ、平台排障信息不足 |
| 可发现性 / SEO | ★☆☆☆☆ | **最大短板**：topics 为空、homepage 指向别人的仓库、在线站是纯 wasm 搜索引擎抓不到任何内容、只有中文、零外部推广 |
| 工程与发布 | ★★★☆☆ | 5 平台自动构建很完善；缺 checksums / 签名、无包管理器分发、版本号靠手改已出现漂移 |

**最值得先做的 5 件事**（详见第 6 节）：
1. 把 GitHub `homepage` 改成自己的在线预览站，补齐 `topics`（10 分钟，零成本曝光）。
2. 在线站增加静态 HTML 控件文档页 + sitemap + OG 标签，让搜索引擎能索引（解决"做了但搜不到"）。
3. 统一版本号来源（README / mygo.json / CHANGELOG / Release notes 现在四个地方各说各的）。
4. 新增英文 README（`README.en.md`）并投递 awesome-go / Go 周报。
5. 在 1.0 之前统一 API 为函数式选项、补 `doc.go` 与核心控件 Example，顺手把目录 `widgets` 改名为 `ant`。

---

## 1. 开源项目规范

### 1.1 已做好的（保持）

- MIT License、`SECURITY.md`（含私密上报渠道与 7 天响应承诺）、Issue 模板（bug / feature）、PR 模板、Dependabot（gomod + actions，每周）。
- `AGENTS.md` + `CONTRIBUTING.md` 明确了样式铁律、API 约定与新增控件的 DoD（示例 + 单测 + 截图基线三者缺一不可）。
- 有 ADR（`docs/decisions/0001`、`0002`）记录架构决策。

### 1.2 缺失或不一致的

| # | 问题 | 证据 | 建议 |
| --- | --- | --- | --- |
| 1.1 | 缺 `CODE_OF_CONDUCT.md` | `.github/` 下不存在 | 采用 Contributor Covenant 2.1，PR 模板/CONTRIBUTING 引用 |
| 1.2 | 缺第三方许可汇总 | `icon/` 来自 `@ant-design/icons`（MIT），`internal/qrcode` 来自第三方（有目录内 LICENSE），但根目录无 `NOTICE`/`THIRD_PARTY_LICENSES.md` | 新增汇总文件，随 Release 一起打包（`tools/package` 已带 LICENSE，可一并带上） |
| 1.3 | 商标免责声明缺失 | 仓库名、README 多次使用 "Ant Design"，无任何"非官方、与 Ant Design 团队 / 蚂蚁集团无关"声明 | README 顶部加一段 disclaimer；图标保留版权声明（已有） |
| 1.4 | 版本号四处不一致 | README 写 **v0.5.0**；`mygo.json` 写 **0.1.0**；最新 Release **v0.5.4**；CHANGELOG 有 "0.6.0（内容已完成，尚未打 tag）" 但其下又发了 0.5.3 / 0.5.4 | 用 `go list -m`/`git describe` 或 ldflags 注入，文档只保留一处真源；CHANGELOG 层级统一（`## [x.y.z]`），避免 `##/###` 混用 |
| 1.5 | Release notes 质量参差 | v0.5.2 **正文为空**，v0.5.4 仅一行英文，v0.5.3 中文长文 | 发布脚本从 CHANGELOG 对应小节自动生成 notes（`gh release create --notes-file`），或引入 release-please |
| 1.6 | Dependabot PR 积压 | 远端有 3 个 `dependabot/github_actions/*` 分支未合并（checkout 7、setup-go 7、upload-artifact 7） | 合并或配置 auto-merge；`actions/checkout@v4` 等在 workflow 中仍是旧主版本 |
| 1.7 | Wiki 空开、Discussions 关闭 | `has_wiki: true`、`has_discussions: false` | 关闭空 Wiki；开启 Discussions 作 Q&A（内容会被搜索引擎索引，见 4.3） |
| 1.8 | 缺治理与响应预期 | 无 MAINTAINERS / GOVERNANCE / 响应 SLA（仅 SECURITY 有 7 天） | 补一份简短 GOVERNANCE（谁是维护者、Issue 多久响应、版本支持策略已有于 SECURITY） |
| 1.9 | 缺"新手友好"标签引导 | 无 `good first issue` / `help wanted` | 挑 5–10 个小任务打标，是吸引首批贡献者最有效的手段 |
| 1.10 | 无 API 稳定性承诺 | 0.x 版本，README 未说明什么算破坏性变更、如何迁移 | 加 "Stability" 小节：`widgets`/`theme` 公开 API 在 1.0 前可能变化，CHANGELOG 的"变更"小节为迁移依据 |
| 1.11 | 提交信息与 release notes 中英混用 | CONTRIBUTING 要求中文提交；v0.5.4 notes 英文 | 二选一保持一致；若面向国际，建议提交/notes 英文、文档双语 |

---

## 2. 代码质量

### 2.1 已做好的（保持）

- **零 `panic`、零 `TODO/FIXME`**（库代码）；`gofmt`/`vet`/`golangci-lint v2.15`/竞态检测/覆盖率全部进 CI。
- **样式铁律静态门禁** `internal/check`：禁止 `widgets/`、`extra/` 出现裸颜色、裸间距（当时布局），保证主题 Token 真正贯穿。
- **测试 58 个文件 / 7.7k 行（占 32%）**，含键盘、无障碍、表单依赖、截图像素回归；`icon` 有 benchmark。
- 注释密度高、中文文档注释完整；`AGENTS.md` 把约定写成了机器可读的规范。

### 2.2 结构与命名

| # | 问题 | 证据 | 建议 |
| --- | --- | --- | --- |
| 2.1 | 包名与目录名不一致 | 目录 `widgets/`，包名 `ant`；包注释放在 `button.go` 而非 `doc.go`；`extra` 包注释在 `tree.go` | pkg.go.dev 会显示 "package ant" 位于 `.../widgets`，新手困惑。1.0 前把目录改为 `ant/`，或至少新增 `doc.go` 并在 README 统一用 `ant "…/widgets"` 别名（见 3.2） |
| 2.2 | 按"批次"而非"功能"命名文件 | `widgets/gaps2.go`、`mygo_names.go`、`native_packages.go`、`new_features_test.go`、`gallery/audit2_test.go` | 按控件/功能拆分重命名（如 `gaps2.go` → 按其中控件拆到各自文件），测试文件对应被测文件命名 |
| 2.3 | 文件内容与文件名错位 | `extra/treeselect.go` 中定义了 `Transfer` | 把 `Transfer` 移到 `extra/transfer.go` |
| 2.4 | 大文件 | `widgets/select.go` 1058 行、`nav.go` 726 行、`table.go`（`Table` 单函数 251 行）；`samples/*/demo.go` 多个 800–1100 行 | `select.go` 按 单选/多选/自动完成/Combobox 拆文件；`Table` 抽出排序/选择/虚拟滚动子函数；samples 的 `Demo()` 可按片段拆函数 |
| 2.5 | vendored 代码体量大 | `internal/qrcode/version.go` 3050 行、整个 qrcode 约 5k 行，占 internal 的 60% | 可接受，但应在 `NOTICE` 汇总，并考虑用 `go:embed` 数据表替代大常量文件以缩小二进制 |

### 2.3 API 设计一致性

| # | 问题 | 证据 | 建议 |
| --- | --- | --- | --- |
| 2.6 | 构造函数两种风格混用 | 157 个构造函数中 **92 个**用 `opts ...Option`，**65 个**用位置参数；位置参数最多 6 个（7 个函数） | 统一为"必要状态走位置参数，其余走 Option"的规则并写进 AGENTS.md；≥4 个位置参数的逐步改造（1.0 前是破坏性变更窗口） |
| 2.7 | 常量命名风格不一致 | `ButtonType`：`DefaultButton` vs `PrimaryType` / `DashedType` / `TextType` / `LinkType` | 统一为 `ButtonDefault` / `ButtonPrimary` … 或 `TypeDefault` … |
| 2.8 | 类型别名暴露 internal | `type SizeKind = internal.SizeKind` | 可接受，但 pkg.go.dev 上会跳到 internal 无文档；在 `widgets` 补注释 |
| 2.9 | 零 Godoc Example | `grep "^func Example"` 结果为 **0** | 至少为 `Button`、`Input`、`Form`、`Table`、`theme.Apply`、`theme.Sub` 各写一个 `ExampleXxx`，pkg.go.dev 直接可运行，也是最好的"用法文档" |

### 2.4 测试与 CI

| # | 问题 | 证据 | 建议 |
| --- | --- | --- | --- |
| 2.10 | 截图基线只在 Windows 逐字节比对 | README、`docs/07` §8；测试中 11 处 `t.Skip` | macOS / Linux 贡献者无法本地发现视觉回归。方案：各平台各一套 golden（CI 用 macOS/Linux runner 生成并比对）；或引入像素容差比对（如 `pixelmatch` 思路） |
| 2.11 | 只测一个 Go 版本 | CI matrix 仅 `1.27.4`；`go.mod` 为 `go 1.27.4`（patch 级最低版本） | `go.mod` 放宽到 `go 1.27`；CI 增加「最低支持版本」与「最新版本」两档 |
| 2.12 | push 到 main 不跑 CI | `ci.yml` 仅 `pull_request` | 增加 `push: main`（只是不跑 release），避免 main 变红无人知 |
| 2.13 | 无覆盖率可视化 | CI 算了 coverage.out 但不上报 | 接 Codecov 或生成徽章；至少在 README 加覆盖率徽章 |
| 2.14 | Makefile 无 `lint` 目标 | 只有 `check`（fmt+vet+test+样式） | 加 `make lint` 跑 golangci-lint，让本地与 CI 一致 |

---

## 3. 使用者上手难易度

### 3.1 已做好的（保持）

- **Gallery 即文档**：99 个控件页、每页可复制真实代码、亮/暗/密度/品牌色实时切换、wasm 在线预览无需安装——这是本项目最大的体验优势。
- README 快速开始完整可编译，并附效果图；`docs/08` 提供 MyGo 原生控件迁移表。
- 发布即带 5 平台安装包，下载即用。

### 3.2 阻碍新手上手的问题

| # | 问题 | 证据 | 建议 |
| --- | --- | --- | --- |
| 3.1 | 安装命令版本号硬编码且已过期 | `go get …@v0.5.0`，实际 v0.5.4 | 改为 `go get github.com/lishuangquan1987/mygo-antdesign/widgets@latest`（直接拉子包），或去掉版本 |
| 3.2 | README 示例的导入别名与真实包名矛盾 | 包注释推荐 `ant`，README 示例写 `widgets "…/widgets"`，二者不一致 | 全站统一（推荐 `ant`），并在 "安装" 处明确"导入的是子包 `widgets` / `theme` / `extra` / `icon`" |
| 3.3 | 缺"为什么需要它"的前置说明 | 读者需先知道 MyGo 是什么、支持哪些平台、与 antd 的关系 | README 加 3 行背景 + 与 Fyne / Gio / Eureka 等的选型对比表（是否即时模式、cgo、包体、主题能力、控件数） |
| 3.4 | 平台依赖与排障信息不足 | 仅一句"Linux 需 X11/Wayland 运行库" | 增加 FAQ：Linux 缺字体 / 无 X11 / Wayland 下的表现、macOS Gatekeeper、Windows 高 DPI、wasm 预览浏览器要求（`DecompressionStream` 需较新浏览器） |
| 3.5 | 缺渐进式教程 | 只有"登录表单"一例；`docs/01–10` 全是面向维护者的研发文档 | 新增 `docs/tutorial/`：Hello Window → 布局 → 主题 → 表单与校验 → 表格 → 打包发布，每步可运行 |
| 3.6 | 无项目模板 | 新手要从零建 `go.mod` + 窗口样板 | 提供 `template/` 或独立 `mygo-antdesign-starter` 仓库，支持 `gonew`；Gallery 的 `quickstart.go` 可作为真源 |
| 3.7 | 状态生命周期说明缺失 | 即时模式，所有控件用 `&state` 指针传状态；新手不清楚状态要放在 `View` 外、何时重置 | 在 AGENTS/README 的 "核心概念" 中用一段 + 一张图说明 `view = f(state)` 与状态提升 |
| 3.8 | 在线预览首屏体验 | wasm gzip 后约 7 MB，仅一个 spinner；`index.html` 为 `lang="en"` 但内容中文，无 favicon、无进度提示 | 加载页加进度条/已下载 MB；补 favicon 与 `lang="zh"`；评估 TinyGo 或拆分 native 示例进一步减体积（`WEB_EXCLUDE_NATIVE` 已有开关，可默认开） |
| 3.9 | 无 FAQ / Troubleshooting 独立页 | 散落在 README 各处 | 汇总为 `docs/guides/faq.md` 并在 README 链接 |
| 3.10 | 设计资源缺失 | 无 Figma / Token JSON 导出 | 导出 `theme` 的 Token 为 JSON/CSS Variables，方便设计师与前端协作，也是差异化卖点 |

---

## 4. 可发现性（SEO / 被发现的程度）

这是当前最弱的维度：项目质量不错，但**几乎不可能被陌生人发现**。

### 4.1 GitHub 仓库元数据（零成本、立竿见影）

| # | 问题 | 证据 | 建议 |
| --- | --- | --- | --- |
| 4.1 | `topics` 为空 | API 返回 `topics: []` | 设置：`go` `golang` `gui` `ui` `ui-components` `ui-kit` `antd` `ant-design` `desktop-app` `widget-library` `immediate-mode` `cross-platform` `wasm` `dark-mode` `theming` `mygo` |
| 4.2 | `homepage` 指向别人的仓库 | `homepage: https://github.com/egoist/mygo` | 改为 <https://lishuangquan1987.github.io/mygo-antdesign/>（GitHub 侧栏与搜索权重都会给这个链接） |
| 4.3 | `description` 未覆盖中文与核心搜索词 | "Ant Design style widget library for MyGo's native UI (package ui)" | 英文保留并加 "Go UI component library"；GitHub description 不支持双语，可在 README 首段加中文关键词 |
| 4.4 | Discussions 关闭 | `has_discussions: false` | 开启；Q&A 帖子会被 Google 索引，形成长尾流量 |
| 4.5 | Social Preview 未设置 | 无法从 API 确认，默认无 | 上传一张 1280×640 预览图（Gallery 亮暗对比即可），链接在微信/Twitter/HN 分享时有图 |
| 4.6 | 0 star、无社交证明 | `stargazers_count: 0` | 见 4.4 外部渠道；README 可加 Star History 图表（有数据后再加） |

### 4.2 在线站点本身不可被索引（最大的技术性 SEO 问题）

| # | 问题 | 证据 | 建议 |
| --- | --- | --- | --- |
| 4.7 | 站点是纯 wasm，HTML 里只有一个 spinner | `release.yml` 生成的 `index.html` 只有加载动画与脚本，**没有任何可抓取文本**；Google 对 wasm 应用索引极差 | 构建时**额外生成静态 HTML**：每控件一页（`/controls/button.html`），含名称、分类、一句话描述、PNG 截图（`samples/testdata/golden` 已有 1000+ 张）、示例代码（`go:embed` 片段已有）、"在线体验"按钮跳到 wasm 深链。`samples/pages.go` 已有 99 页结构，数据全在仓库里，纯脚本即可生成 |
| 4.8 | 缺 SEO 基础标签 | 模板无 `meta description`、`og:*`、`twitter:card`、`canonical`、`robots` | 模板补齐；每页独立 title/description |
| 4.9 | 缺 `sitemap.xml` / `robots.txt` | Pages 根目录无 | 随静态页生成 |
| 4.10 | `lang="en"` 与中文内容不符 | `index.html` 模板 | 改 `lang="zh-CN"`（英文 README 对应英文页） |
| 4.11 | 深链只有 hash，不被视为独立 URL | `gallery/webhash_wasm.go` 用 `location.hash` | 静态页用真实路径；wasm 内仍可用 hash |
| 4.12 | 无结构化数据 | — | 控件页加 `SoftwareApplication` / `CodeSample` JSON-LD（可选） |

### 4.3 内容与渠道

| # | 问题 | 证据 | 建议 |
| --- | --- | --- | --- |
| 4.13 | 只有中文 README | 无 `README.en.md` | 英文 README（可略简，链接到中文详版）；这是进入 awesome-go、Go 周报、Reddit r/golang、HN 的前提 |
| 4.14 | 未投递任何聚合目录 | — | 依次：awesome-go（`GUI` 分类）、awesome-ant-design、Go Trending 靠 star 自然进入 |
| 4.15 | 无外部技术文章 / 视频 | — | 一篇"用 Go 写 antd 风格桌面应用"发 掘金 / 知乎 / V2EX / 公众号；B 站 3 分钟演示视频嵌入 README |
| 4.16 | pkg.go.dev 文档页质量 | 有包注释，但无 Example、包名 `ant` 挂在 `widgets` 路径下、`SizeKind` 别名指向 internal | 见 2.1 / 2.9；pkg.go.dev 是 Go 用户搜索 "go antd" 的第一落点 |
| 4.17 | 关键词布局 | 仓库名含 `mygo`（搜索量极低） | 在 README 首段、description、topics 中同时覆盖 "Ant Design for Go" "Go antd" "Go UI library antd style" 等搜索意图 |
| 4.18 | 上游 MyGo 生态未互相链接 | `homepage` 指向 mygo，但 mygo 侧是否回链未知 | 给 MyGo 提 PR 把本库列入其 README "Ecosystem"，这是最精准的流量来源 |

---

## 5. 工程与发布

| # | 问题 | 证据 | 建议 |
| --- | --- | --- | --- |
| 5.1 | Release 附件无校验与签名 | `gh release upload` 直接上传 zip/tar.gz | 生成 `SHA256SUMS`；可选 cosign 签名 + SLSA provenance（`actions/attest-build-provenance`） |
| 5.2 | 无包管理器分发 | 只能从 Releases 页下载 | Homebrew tap、Scoop bucket、AUR、WinGet；至少给出 `go install` 一行命令（`go install …/gallery@latest`） |
| 5.3 | `mygo.json` 版本陈旧 | `"version": "0.1.0"` | 由 ldflags / 发布脚本同步 |
| 5.4 | 仓库体积持续增长 | `samples/testdata/golden` 9.2 MB PNG 已入库，1132 张基线且在增长 | 降低基线分辨率 / 转 WebP / 按平台拆目录 / Git LFS；至少在 CONTRIBUTING 说明不要提交多余 PNG |
| 5.5 | 发布流程文档与实际略有出入 | README "版本与发布" 段仍写"只构建安装包"，现已有 Pages 任务 | 同步更新（本次修复 Pages 时已更新"在线预览"段，"版本与发布"段待改） |
| 5.6 | 无 changelog 自动化 | 手写，已出现层级混乱 | release-please 或 `git-cliff`，从 Conventional Commits 生成 |
| 5.7 | CI 成本 | cross-build 跑 Windows + macOS runner 每次 PR | 可接受；若成本敏感，改为仅在带 `ci:full` 标签或 main 合并后跑 |
| 5.8 | README 中的统计数字手工维护 | "148 个控件构造函数"，实测 `widgets` 150 + `extra` 7 = 157 | 用脚本从 AST 生成 README 统计段（或测试守卫，像 quickstart 那样） |

---

## 6. 改进清单（按优先级）

### P0 — 一周内，零成本或低成本、收益最大

| 项 | 对应 | 工作量 |
| --- | --- | --- |
| 设置 GitHub `topics`、把 `homepage` 改为自己的 Pages 站、上传 Social Preview、开启 Discussions、关闭空 Wiki | 4.1–4.5 | < 1 小时 |
| 统一版本号：README 改 `@latest`、"当前版本" 由脚本生成、`mygo.json` 同步、CHANGELOG 层级修正 | 1.4 / 3.1 / 5.3 | 1 小时 |
| README 顶部加商标免责声明；新增 `CODE_OF_CONDUCT.md`、`NOTICE`（第三方许可汇总） | 1.1–1.3 | 1 小时 |
| 在线站 `index.html`：`lang="zh-CN"`、favicon、`meta description`、OG 标签 | 4.8 / 4.10 | 1 小时 |
| 打 5–10 个 `good first issue`；合并积压的 Dependabot PR | 1.6 / 1.9 | 2 小时 |

### P1 — 一个月内，需要一定开发

| 项 | 对应 | 工作量 |
| --- | --- | --- |
| **静态 HTML 控件文档页生成器**（99 页 + sitemap + robots，复用 `samples/pages.go`、golden PNG、embed 代码） | 4.7–4.12 | 2–3 天 |
| 英文 `README.en.md` + 投递 awesome-go / Go 周报 / MyGo README 生态位 | 4.13–4.18 | 1–2 天 |
| 核心控件 Godoc Example（Button / Input / Form / Table / theme.Apply / Sub） | 2.9 | 1 天 |
| `doc.go` + README 全站统一 `ant` 别名；`go.mod` 放宽到 `go 1.27`；CI 加最低版本与 push-main 触发 | 2.1 / 3.2 / 2.11 / 2.12 | 1 天 |
| FAQ + 平台排障页；教程第一篇（Hello Window → 主题） | 3.4 / 3.5 / 3.9 | 2 天 |
| Release 加 `SHA256SUMS`；提供 `go install` 与 Homebrew tap | 5.1 / 5.2 | 1 天 |
| 文件按功能重命名（`gaps2.go`、`mygo_names.go`、`treeselect.go` 中的 `Transfer`） | 2.2 / 2.3 | 0.5 天 |

### P2 — 1.0 之前，结构性改进

| 项 | 对应 | 说明 |
| --- | --- | --- |
| API 统一为函数式选项，消除 ≥4 个位置参数的构造函数；常量命名统一 | 2.6 / 2.7 | 破坏性变更，集中在一次 minor 版本完成并写迁移指南 |
| 目录 `widgets/` → `ant/`（或新建 `ant` 包做门面转发） | 2.1 | 可先用门面包过渡，老路径标 deprecated |
| 拆分 `select.go` / `nav.go` / `table.go` 大文件与大函数 | 2.4 | 纯内部重构，无 API 变化 |
| 多平台截图基线或容差比对 | 2.10 | 降低非 Windows 贡献者门槛 |
| 项目模板仓库 / `gonew` 支持；Token 导出为 CSS Variables / JSON | 3.6 / 3.10 | 生态与差异化 |
| release-please / git-cliff 自动 CHANGELOG 与 release notes | 1.5 / 5.6 | 一劳永逸解决版本漂移 |
| 技术文章 + 演示视频 + 与 Fyne/Gio 的选型对比表 | 3.3 / 4.15 | 建立可信度 |

---

## 7. 附：本次核对的关键数据

| 指标 | 数值 |
| --- | --- |
| Go 文件 / 总行数 / 测试行数 | 138 / 31,974 / 7,693（测试占 32%） |
| `widgets` / `extra` 构造函数 | 150 / 7（README 写 141 / 7） |
| 采用 `opts ...Option` / 位置参数的构造函数 | 92 / 65 |
| 导出声明（widgets+extra+theme+icon） | 约 600 |
| Godoc Example 函数 | 0 |
| `panic(` / `TODO|FIXME` （库代码） | 0 / 0 |
| 图标常量 | 44（antd outlined 子集） |
| 截图基线 | 1132 张 + 3 张 Gallery 级，`samples/testdata/golden` 9.2 MB |
| GitHub stars / forks / open issues / topics | 0 / 1 / 3 / 空 |
| `has_wiki` / `has_discussions` / `homepage` | true（空） / false / 指向上游 mygo |
| 最新 Release 与 notes 长度 | v0.5.4（68 字符）；v0.5.2 为空 |
| `go.mod` 版本要求 | `go 1.27.4`，MyGo `v0.11.1` |
