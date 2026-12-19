# mygo-antdesign 改进落地总结（v0.6.0 + 补充轮）

> 说明：文中数字、路径与 API 形态为当时状态（v1 即时模式 / MyGo v0.11.1 时期）；0.7 开发中已把实现包下沉
> `internal/`（对外只有 `ant`），当前目录结构见 [README](../../README.md#project-layout)，v2 现状见
> `docs/design/15-v2-migration.md`。
>
> 依据：[改进分析报告](./improvement-analysis.md) · 第一轮落地：2026-12-02（v0.6.0 已发布）· **补充轮：2026-12-02，覆盖分析报告 P1/P2 中剩余的 8 个 Issue（#6–#13）** · 在线预览与文档：<https://lishuangquan1987.github.io/mygo-antdesign/> · 静态控件文档：<https://lishuangquan1987.github.io/mygo-antdesign/controls/>

## 一、完成情况总览

| 报告维度 | 改进项 | 状态 | 说明 |
| --- | --- | --- | --- |
| SEO | GitHub topics（16 个）、homepage 指向自有站点、开启 Discussions、关闭空 Wiki | ✅ 已生效 | API 直接设置 |
| SEO | 静态 HTML 控件文档（99 页）+ 目录 + sitemap + robots + llms.txt + favicon/OG 图 | ✅ 已上线 | 新增 `tools/docsite`，随 Release 自动部署，sitemap 101 个 URL |
| SEO | wasm 首页 `lang=zh-CN`、description / canonical / OG / Twitter Card、`<noscript>` 文档入口 | ✅ 已上线 | release.yml 模板更新 |
| SEO | 英文 README（`README.en.md`） | ✅ | 含快速开始、控件覆盖、文档表、稳定性说明 |
| 规范 | 版本号统一（README 徽章 + `@latest`、mygo.json、CHANGELOG 按 tag 重建 0.3.1–0.6.0） | ✅ | 不再手写版本号 |
| 规范 | 商标免责声明、`CODE_OF_CONDUCT.md`、`NOTICE.md` | ✅ | README 顶部 + 文件 |
| 规范 | Dependabot 积压 PR 合并、`good first issue` / `help wanted` Issue（#6–#13） | ✅ | 8 个可认领任务 |
| 规范 | Release notes 从 CHANGELOG 生成（`tools/releasenotes`） | ✅ | v0.6.0 Release 已使用 |
| 代码质量 | `widgets/doc.go`、`extra/doc.go` 独立包注释 | ✅ | |
| 代码质量 | Godoc Example：Button / Input / Form / Table / theme（补充轮扩到 14 个） | ✅ | pkg.go.dev 可运行，CI 验证输出 |
| 代码质量 | `ant` 门面包（目录 = 包名，import 无需别名） | ✅ | `tools/genfacade` 生成，测试 + CI 守卫不过期 |
| 代码质量 | 文件按功能重命名（gaps2 / mygo_names / native_packages / new_features_test / audit2） | ✅ | 纯移动 |
| 代码质量 | CI：push main 触发、Go 版本矩阵（最低 + stable）、门面过期检查；Makefile `lint` / `style` / `docsite`；golangci-lint 本地 0 issues | ✅ | |
| 上手 | FAQ（`docs/guides/faq.md`）、入门教程（3 个完整程序，CI 逐块编译）、README 导入别名统一为 `ant`、`go install` 一行安装 | ✅ | |
| 上手 | README「稳定性」小节、教程/FAQ 入口、Discussions 引导 | ✅ | |
| 发布 | `SHA256SUMS`（已验证 5 个归档全部 OK）、SLSA 构建来源证明 | ✅ | v0.6.0 附件已附带 |
| 发布 | 修复 tag 触发的 Pages 部署（branch/tag 规则需分别配置） | ✅ | v0.6.0 通过 release 事件成功部署 |
| 文档口径 | 构造函数数 151+7、基线 manifest 路径、Go 版本下限 1.27.5（由 MyGo 决定） | ✅ | 补充轮实测 |

## 二、补充轮完成情况（Issue #6–#13）

| Issue | 项 | 状态 | 落地内容 |
| --- | --- | --- | --- |
| #6 | 拆分 `select.go`（1058 行） | ✅ | 拆为 `control.go` / `checkbox.go` / `switch.go` / `slider.go` / `segmented.go` / `select.go` / `select_multi.go` / `select_search.go` / `combobox.go`；`genfacade` 改为按符号名排序，拆文件不再产生门面 diff |
| #7 | 位置参数 ≥4 的构造函数改 Option | ✅ | 实际 12 个（报告里的 20 个含已符合规则的）：`NumberInput(V)` / `Stepper` / `StepSlider` / `RangeSlider(Double)` / `DecimalInput` / `Meter` / `Notify` / `Confirm` / `FindBar` / `GridView`；规则写入 AGENTS.md（最多 3 个位置参数），CHANGELOG 与 docs/08 给出迁移表；默认值与旧行为一致，截图基线零变化 |
| #8 | 跨平台截图基线 / 容差比对 | ✅ | 新增 `internal/golden`（单通道差 > 32、占比 ≤ 25% 通过，可 `GOLDEN_DIFF_DELTA` / `GOLDEN_DIFF_RATIO` 覆盖），`GOLDEN_TOLERANCE=1` 时启用；CI 新增 `visual` 任务（Ubuntu 预装 Noto CJK + macOS），两种平台均已跑绿 |
| #9 | Homebrew tap / Scoop bucket | ✅ 代码侧完成，待建仓库 | `packaging/` 模板 + `tools/pkgmeta` 读 `SHA256SUMS` 渲染清单；Release 新增 `packaging` 任务（附件上传，配置 `PACKAGING_PUSH_TOKEN` 后自动推 tap/bucket）；README 补 `brew` / `scoop` 命令；一次性建仓步骤见 `packaging/README.md` |
| #10 | 更多控件 Godoc Example | ✅ | 新增 11 个：Select / SelectMulti / Tabs / Modal / Drawer / Notification / Steps / Pagination（widgets）、Tree / Upload / Carousel（extra），共 14 个可运行示例 |
| #11 | Token 导出 CSS Variables / JSON | ✅ | `theme.Export` / `ExportCSS` / `CSSVarName` + `tools/tokens`（`make tokens`）：四套预设 JSON + `tokens.css`（`:root` + 4 个类）；CI 校验不过期；Release 附件 `...-tokens-<版本>.zip`；文档站 `/tokens/` 与页脚可下载 |
| #12 | 在线预览减体积 / TinyGo 评估 | ✅ | 默认 `WEB_EXCLUDE_NATIVE=true`：gzip 7.0 MB → **5.3 MB（-24%）**；加载页改为进度条 + 已下载 MB 并跟随系统亮暗；实测 `-ldflags "-s -w"` 无收益、TinyGo 不可行（结论写入 FAQ） |
| #13 | awesome-go 投递 / 介绍文章 | ✅ 材料就绪，外部动作待执行 | 文章 `docs/articles/ant-design-for-go.md`（可直接发布）+ 投递包 `docs/meta/awesome-go.md`（门槛逐条对照、条目文本、PR 模板、渠道）；awesome-go 的两项硬门槛（5 个月历史、英文文档）与时间点已写明 |
| — | 覆盖率门槛（awesome-go 要求 ≥80%） | ✅ | 79.4% → **85.6%**：新增 widgets/extra/theme 三份选项冒烟测试；顺带修复 `theme.WithoutFocusRing()` 被 `WithAccent` 覆盖导致失效的缺陷 |

## 三、仍待人工执行（外部动作）

| 项 | 原因 | 下一步 |
| --- | --- | --- |
| ~~新建 `homebrew-tap` / `scoop-bucket` 仓库并配置 `PACKAGING_PUSH_TOKEN`~~ | ✅ 已完成：仓库已建、清单已用 v0.6.0 的 `SHA256SUMS` 发布、Secret 已写入；Release 工作流重跑 9/9 绿 | 下一次发布会自动更新两个仓库 |
| ~~GitHub Social Preview 图片~~ | ✅ 已由维护者上传 | — |
| awesome-go PR | 硬门槛未满足：首提交 2026-11-26，满 5 个月为 **2027-04-26**；且需英文 README + 英文 Godoc | 先做 `docs/meta/awesome-go.md` §2 的两项准备，到期提交 |
| 介绍文章发布 / 演示视频 | 需要发布账号 | 文章已就绪，可发掘金/知乎/V2EX；B 站 3 分钟演示待录 |
| MyGo 上游 README「Ecosystem」PR | 需向上游仓库提交 | 英文条目已写好（`docs/meta/awesome-go.md` §4） |
| release-please 自动 CHANGELOG | 现有手写 CHANGELOG 已理顺 | 暂不引入，`tools/releasenotes` 已覆盖 Release notes |

## 四、需要你手动做的事

1. **撤销并轮换本对话中出现过的 GitHub token**（Settings → Developer settings → Tokens）。
2. 仓库 **Settings → General → Social preview** 上传预览图（推荐 `docs/images/gallery.png`，1280×640）。
3. 到 <https://goreportcard.com/report/github.com/lishuangquan1987/mygo-antdesign> 点一次刷新，README 的 Go Report Card 徽章即有数据。
4. 已代做并验证：<https://github.com/lishuangquan1987/homebrew-tap>、<https://github.com/lishuangquan1987/scoop-bucket> 已创建，`PACKAGING_PUSH_TOKEN` 已写入 Secrets，清单已发布（sha256 已下载核对）。后续只需在每次发布后确认 `packaging` 任务绿。

## 五、关键链接

- Release v0.6.0：<https://github.com/lishuangquan1987/mygo-antdesign/releases/tag/v0.6.0>（5 平台安装包 + SHA256SUMS + SLSA 证明）
- Release 工作流（tag 触发、全绿）：<https://github.com/lishuangquan1987/mygo-antdesign/actions/runs/46870334869>
- 控件文档示例页：<https://lishuangquan1987.github.io/mygo-antdesign/controls/button.html>
- sitemap：<https://lishuangquan1987.github.io/mygo-antdesign/sitemap.xml>
