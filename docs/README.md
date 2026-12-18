# 文档导航

> 面向用户的入口在仓库根目录：[README](../README.md)（英文主文档）· [README.zh-CN](../README.zh-CN.md)（中文补充）。

## 设计文档（docs/design）

> **版本约定**：当前主线是 **v2（MyGo 1.x 保留模式 + 信号，模块路径 `/v2`）**，入口见仓库 README 与 [15 v2 迁移](design/15-v2-migration.md)。标有 *v1 归档* / *v1.0 时期* 的文档记录的是 v1.x（MyGo v0.11.1 即时模式，`c *ui.Context` / `*T` 指针绑定 / `ui.Local`）时期的设计或定稿过程，其中的旧签名仅作历史参考，不要照抄到 v2 代码。

| 文档 | 内容 |
| --- | --- |
| [01 可行性分析](design/01-feasibility.md) | 技术契合度、架构分层、工作量与风险（立项快照，v1 时期表述） |
| [02 控件换肤映射](design/02-widget-mapping.md) | MyGo 原生控件 → antd 皮肤的逐项映射与状态（v2 基线；§一~八为历史条目） |
| [03 缺口控件](design/03-gap-widgets.md) | antd 有而 MyGo 无的控件：已交付与不移植项（0.x 时期清单快照） |
| [04 主题系统](design/04-theme-system.md) | Token 映射、运行时切换、全局/局部主题（v2 保留模式重建说明） |
| [05 紧凑密度](design/05-compact-density.md) | 标准/紧凑密度规范与数值表（v2 现状） |
| [06 开发计划](design/06-development-plan.md) | WBS、里程碑、DoD、风险与当前进度（§11 为各版本历史记录） |
| [07 示例与 Gallery](design/07-samples-gallery.md) | 示例结构、覆盖矩阵、截图回归、如何新增示例 |
| [08 迁移指南（v1 归档）](design/08-migration.md) | v1.x 从 MyGo 原生控件迁移的对照表与限制（v1 归档） |
| [09 antd 细节对齐](design/09-antd-parity.md) | 尺寸/间距/状态/交互的逐项审计与仍存在的差异（v1.0 时期，antd v5 基准） |
| [10 控件改造清单](design/10-checklist.md) | 原生控件 + antd 缺口控件的双清单（v2 基线） |
| [11 antd 一致性审核](design/11-antd-audit.md) | 对照 antd 6.7.2 的全局 Token 结论、v6 API 命名与逐控件审核台账（v1.0 时期记录，视觉结论仍适用） |
| [12 API 易用性建议](design/12-api-usability-1.0.md) | 1.0 冻结前的 API 易用性建议与实施记录（v1.0 定稿记录，已归档） |
| [13 逐控件 API 审核](design/13-api-audit-mygo-alignment.md) | 对照 MyGo v0.11.1 原生 111 个构造函数的逐控件判定与冻结公约（v1.0 定稿记录，已归档） |
| [14 1.0 API 定稿审核](design/14-api-review-1.0.md) | 发版前逐控件通读审核、由此增补的规则 R1–R9 与改名 / 修复台账（v1.0 定稿记录，已归档） |
| [15 v2 迁移](design/15-v2-migration.md) | **当前主线**：v2 迁到 MyGo 1.0（保留模式 + 信号）的约定、进度与遗留项 |
| [16 移动端 ant-mobile](design/16-mobile.md) | **🚧 实施中（M0–M4 完成）**：独立包 `ant-mobile` 按 antd-mobile v5.43.0 规范实现移动端控件、缺口补齐与文档计划 |
| [antd 缺口分析](design/antd-demo-gap.md) / [补齐计划](design/antd-demo-plan.md) | 对 antd 官方示例的差距盘点与排期（1.0 初期快照） |

## 指南与教程

- [FAQ 与排障](guides/faq.md)：平台依赖、字体、Wayland、Gatekeeper、wasm 浏览器要求、状态管理、基线平台。
- [入门教程](tutorial/01-getting-started.md)：从零写一个带主题的桌面窗口，逐步加入布局、表单与表格（代码块在 CI 中逐块编译）。
- [移动端教程](tutorial/02-mobile.md)：用 ant-mobile 写手机界面——NavBar/List、表单、Dialog/ActionSheet/Toast、TabBar、Picker 与主题切换（代码块在 CI 中逐块编译）。

## 文章与决策

- [介绍文章](articles/ant-design-for-go.md)：为什么 Go 桌面应用需要一套 Ant Design（可直接发布）。
- [ADR](decisions/)：架构决策记录（如「Apply 默认不跟随系统强调色」）。

## 项目自身材料（docs/meta）

- [改进分析报告](meta/improvement-analysis.md) / [落地总结](meta/improvement-summary.md)
- [awesome-go 投递包](meta/awesome-go.md)：收录门槛对照、条目文本与 PR 模板

## 目录约定

```
docs/
├── design/     设计文档（编号 01–16 + antd 差距分析；v1 时期文档已标注）
├── guides/     面向使用者的排障与指南
├── tutorial/   渐进式教程（含编译测试）
├── articles/   对外文章
├── decisions/  ADR
├── meta/       项目自身的分析与投递材料
└── images/     文档与 README 引用的截图
```
