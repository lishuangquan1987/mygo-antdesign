# mygo-antdesign 改进落地总结（v0.6.0）

> 依据：[mygo-antdesign-改进分析报告](./mygo-antdesign-改进分析报告.md) · 落地日期：2026-12-02 · 版本：**v0.6.0 已发布** · 在线预览与文档：<https://lishuangquan1987.github.io/mygo-antdesign/> · 静态控件文档：<https://lishuangquan1987.github.io/mygo-antdesign/controls/>

## 一、完成情况总览

| 报告维度 | 改进项 | 状态 | 说明 |
| --- | --- | --- | --- |
| SEO | GitHub topics（16 个）、homepage 指向自有站点、开启 Discussions、关闭空 Wiki | ✅ 已生效 | API 直接设置 |
| SEO | 静态 HTML 控件文档（99 页）+ 目录 + sitemap + robots + llms.txt + favicon/OG 图 | ✅ 已上线 | 新增 `scripts/docsite`，随 Release 自动部署，sitemap 101 个 URL |
| SEO | wasm 首页 `lang=zh-CN`、description / canonical / OG / Twitter Card、`<noscript>` 文档入口 | ✅ 已上线 | release.yml 模板更新 |
| SEO | 英文 README（`README.en.md`） | ✅ | 含快速开始、控件覆盖、文档表、稳定性说明 |
| 规范 | 版本号统一（README 徽章 + `@latest`、mygo.json、CHANGELOG 按 tag 重建 0.3.1–0.6.0） | ✅ | 不再手写版本号 |
| 规范 | 商标免责声明、`CODE_OF_CONDUCT.md`、`NOTICE.md` | ✅ | README 顶部 + 文件 |
| 规范 | Dependabot 积压 PR 合并、`good first issue` / `help wanted` Issue（#6–#13） | ✅ | 8 个可认领任务 |
| 规范 | Release notes 从 CHANGELOG 生成（`scripts/releasenotes`） | ✅ | v0.6.0 Release 已使用 |
| 代码质量 | `widgets/doc.go`、`extra/doc.go` 独立包注释 | ✅ | |
| 代码质量 | Godoc Example：Button / Input / Form / Table / theme | ✅ | pkg.go.dev 可运行，CI 验证输出 |
| 代码质量 | `ant` 门面包（目录 = 包名，import 无需别名） | ✅ | `scripts/genfacade` 生成，测试 + CI 守卫不过期 |
| 代码质量 | 文件按功能重命名（gaps2 / mygo_names / native_packages / new_features_test / audit2） | ✅ | 纯移动 |
| 代码质量 | CI：push main 触发、Go 版本矩阵（最低 + stable）、门面过期检查；Makefile `lint` / `style` / `docsite`；golangci-lint 本地 0 issues | ✅ | |
| 上手 | FAQ（`docs/faq.md`）、入门教程（3 个完整程序，CI 逐块编译）、README 导入别名统一为 `ant`、`go install` 一行安装 | ✅ | |
| 上手 | README「稳定性」小节、教程/FAQ 入口、Discussions 引导 | ✅ | |
| 发布 | `SHA256SUMS`（已验证 5 个归档全部 OK）、SLSA 构建来源证明 | ✅ | v0.6.0 附件已附带 |
| 发布 | 修复 tag 触发的 Pages 部署（branch/tag 规则需分别配置） | ✅ | v0.6.0 通过 release 事件成功部署 |
| 文档口径 | 构造函数数 150+7、基线 manifest 路径、Go 版本下限 1.27.3（由 MyGo 决定） | ✅ | |

## 二、未在本轮完成（已转为 Issue，需决策或属破坏性改动）

| 项 | 原因 | 对应 Issue |
| --- | --- | --- |
| 拆分 `select.go`（1058 行）等大文件 | 纯重构但改动面大，单独 PR 更安全 | #6 |
| 统一构造函数为函数式选项（20 个 ≥4 位置参数） | 破坏性 API 变更，需先对齐命名方案 | #7 |
| macOS / Linux 截图基线或容差比对 | 需讨论方案与仓库体积 | #8 |
| Homebrew tap / Scoop bucket | 需在你的账号下新建 tap 仓库 | #9 |
| 更多控件 Godoc Example | 工作量型任务，适合贡献者 | #10 |
| Token 导出 CSS Variables / JSON | 需确认字段命名 | #11 |
| 在线预览减体积 / TinyGo 评估 | 需数据对比 | #12 |
| awesome-go 投递、介绍文章、视频 | 外部渠道与内容创作 | #13 |
| GitHub Social Preview 图片 | 只能在网页 Settings 上传（API 不支持），建议用 `docs/images/gallery.png` | — |
| release-please 自动 CHANGELOG | 现有手写 CHANGELOG 已理顺，暂不引入 | — |

## 三、需要你手动做的事

1. **撤销并轮换本对话中出现过的 GitHub token**（Settings → Developer settings → Tokens）。
2. 仓库 **Settings → General → Social preview** 上传预览图（推荐 `docs/images/gallery.png`，1280×640）。
3. 到 <https://goreportcard.com/report/github.com/lishuangquan1987/mygo-antdesign> 点一次刷新，README 的 Go Report Card 徽章即有数据。
4. 审阅并按需调整 8 个新 Issue（#6–#13）的措辞与标签。

## 四、关键链接

- Release v0.6.0：<https://github.com/lishuangquan1987/mygo-antdesign/releases/tag/v0.6.0>（5 平台安装包 + SHA256SUMS + SLSA 证明）
- Release 工作流（tag 触发、全绿）：<https://github.com/lishuangquan1987/mygo-antdesign/actions/runs/46870334869>
- 控件文档示例页：<https://lishuangquan1987.github.io/mygo-antdesign/controls/button.html>
- sitemap：<https://lishuangquan1987.github.io/mygo-antdesign/sitemap.xml>
