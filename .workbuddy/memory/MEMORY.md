# mygo-antdesign 项目长期备忘

## 仓库结构（2026-12-02 整理）
- 英文 `README.md`（主）+ `README.zh-CN.md`（补充，两端互链）；CONTRIBUTING/SECURITY/NOTICE 亦为英文；AGENTS.md 仍中文（面向 agent/维护者）
- `docs/`：design（01–10 + antd 差距）、guides（FAQ）、tutorial、articles、decisions、meta（改进分析/投递）、images；入口 `docs/README.md`
- `samples/testdata/golden/`（Go testdata 约定，不放包内）；开发命令在 `tools/`（原 scripts/）
- 文档统计守卫 `tools/docsite/stats_test.go` 校验中英 README 的控件页/片段/基线/构造函数数

## 项目概况
- Ant Design 风格的 MyGo 原生控件库（实现：internal/widgets 换肤 + internal/extra 复杂控件；对外只有 ant/），Go + MyGo ui 即时模式
- Gallery 桌面应用（gallery/）展示 99 控件页 / 291 片段 / 1144 张逐示例基线（`scripts/docsite/stats_test.go` 守卫文档数字）
- 分类对齐 antd 7 大类：通用/布局/导航/数据录入/数据展示/反馈/其他（samples/registry.go + pages.go pageCategory 覆写）

## 用户偏好与工作方式
- 用户（李双全）以 antd 官网像素级效果为审美标准，会截图文自查细节；要求"没有瑕疵"
- 指令风格：三点式（改什么/怎么改/自测提交推送），期望直接执行不需确认
- 提交信息风格： conventional commits 中文（feat(gallery,samples): ...，多行 body 分小节）

## 技术要点（踩坑记录）
- **字体清晰度：字号必须取整**（2026-11-29, commit e3886d0）——MyGo DirectWrite 以 `fontEmSize = 字号 × 缩放` 栅格化字形，非整数字号（如 t.Rem(0.9)=12.6px）无法贴合像素网格、笔画发虚；antd 网页版用整数 px 字号。**所有非整数倍字号一律用 `internal.Rem(t, n)`（n×基准字号并舍入整数）**，不要直接 t.Rem(小数)。已全仓替换
- **ui/editor 文本不可被 ui.Tester.HasText 测到**：editor 用专用文本画布（texts.NewText），不注册进 rt.labels；测试只能断言外围按钮文案
- Gallery 代码视图懒加载：折叠分支不构建 editor（ui.Local key=页名|示例标题）；codepanel.go 已删除
- ViewImage 对相同内容图拒绝重复查看；用 Go imgcrop 工具（$TEMP/imgcrop）裁剪放大代替
- **看图/裁剪前先用 pxscan 量出图片真实尺寸与颜色边界**（$TEMP/pxscan）：凭显示尺寸估算坐标会反复误判（曾把 1264×761 的图当 1080×705 分析）
- 截图基线按平台生效（samples/testdata/golden/manifest.json）；重生成 = 删文件 + 重跑 TestGalleryBaselines / TestControlScreenshots；审计截图 GALLERY_CAPTURE=1；docs 嵌图 WRITE_DOCS_SCREENSHOTS=1
- 逐示例基线会跳过「含动画」示例（samples/golden_test.go 的 animated 表：Button/状态、反馈/加载中、RemoteImage）——它们没有基线属正常
- 样式铁律：widgets/extra 只读主题、只用 t.Space/t.Rem（go run ./internal/check 校验）
- MyGo 陷阱：Column 默认 Align Start、Text 块级撑满交叉轴、Scroll 内容无限高（Grow 失效）、ui.Local 跨帧持久化（key 区分）
- 非撑满演示（Checkbox/Radio/Segmented/ToggleGroup）水平居中是演示卡既定设计（gallery/app.go 非 Fill 宿主 .Center()），非缺陷
- **`tools/genfacade` 按符号名排序输出**（2026-12-02）：门面与文件布局解耦，拆/改文件名不产生 ant/ant.go diff；`go generate ./widgets` 幂等（CI 有守卫）
- **截图基线跨平台**：基线平台（Windows）逐字节；其它平台 `GOLDEN_TOLERANCE=1` 走 `internal/golden` 容差（通道差 ≤32、占比 ≤25%，GOLDEN_DIFF_DELTA/RATIO 可覆盖）。CI 的 `visual` 任务在 Ubuntu（装 fonts-noto-cjk）+ macOS 上跑
- **GitHub Actions：`secrets` 不能用于 `if` 表达式**，否则整份 workflow 被判 Invalid（Actions 出现以文件路径命名的失败 run）；改为 shell 内判断。CI 已加 actionlint（`-shellcheck=` 关闭联动）
- **API 规则**：位置参数最多 3 个（必要状态），区间/步长/外观走 Option（2026-12-02 统一 12 个构造函数，AGENTS.md 2.3）
- **设计 Token 导出**：`make tokens` → `tokens/*.json` + `tokens.css`，CI `-check` 守卫；改 theme 预设后必须重跑
- 上游 mygo 缺陷：ui/date.go 的日历标题 `.Grow(1)` 在 Shrink(0) 容器里把整行撑满宽（widgets/native.go 的 Calendar 已包一层内容宽 Row 规避）

- **统一入口 `ant/`**（2026-12-02）：由 `tools/genfacade` 从 internal/{widgets,theme,extra,icon} 生成（588 符号），使用者只 import `…/ant`；跨包重名用 renames 显式改名（图标常量 → `IconXxx`，`widgets.Icon` → `SVGIcon`），未登记冲突生成失败
- **改任何导出符号后必须 `go generate ./widgets`**（CI 会重新生成并 diff，ant/ant.go 过期即红）

## 基线资产
- samples/testdata/golden/gallery-*.png（3 张 960×640）、samples/testdata/golden/controls/（逐示例 4 组合）
- images/gallery/（审计截图 220 张，gitignore 内不入库）

## 版本状态
- v0.6.0 已发布；Unreleased 已累积 0.7 内容（API 统一、Token 导出、容差基线、打包清单、预览减重）
- 覆盖率 85.6%（`go test -cover -coverpkg=./widgets,./extra,./theme,./icon,./internal ...`）
- 待人工：建 homebrew-tap / scoop-bucket 仓库 + PACKAGING_PUSH_TOKEN；Social Preview 图；awesome-go 需 5 个月历史（2027-04-26 后）与英文文档
