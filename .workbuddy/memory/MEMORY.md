# mygo-antdesign 项目长期备忘

## 项目概况
- Ant Design 风格的 MyGo 原生控件库（widgets/ 换肤 + extra/ 复杂控件），Go + MyGo ui 即时模式
- Gallery 桌面应用（gallery/）展示 99 控件页 / 93 片段；已按 ant.design/components 复刻（2026-11-29, commit f3577c5）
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
- 截图基线按平台生效（samples/golden/manifest.json）；重生成 = 删文件 + 重跑 TestGalleryBaselines / TestControlScreenshots；审计截图 GALLERY_CAPTURE=1；docs 嵌图 WRITE_DOCS_SCREENSHOTS=1
- 逐示例基线会跳过「含动画」示例（samples/golden_test.go 的 animated 表：Button/状态、反馈/加载中、RemoteImage）——它们没有基线属正常
- 样式铁律：widgets/extra 只读主题、只用 t.Space/t.Rem（go run ./internal/check 校验）
- MyGo 陷阱：Column 默认 Align Start、Text 块级撑满交叉轴、Scroll 内容无限高（Grow 失效）、ui.Local 跨帧持久化（key 区分）
- 非撑满演示（Checkbox/Radio/Segmented/ToggleGroup）水平居中是演示卡既定设计（gallery/app.go 非 Fill 宿主 .Center()），非缺陷
- 上游 mygo 缺陷：ui/date.go 的日历标题 `.Grow(1)` 在 Shrink(0) 容器里把整行撑满宽（widgets/native.go 的 Calendar 已包一层内容宽 Row 规避）

## 基线资产
- samples/golden/gallery-*.png（3 张 960×640）、samples/golden/controls/（逐示例 4 组合）
- images/gallery/（审计截图 220 张，gitignore 内不入库）

## 版本状态
- v0.3.1 tag 已推送；CHANGELOG 到 0.6.0（99 控件页 / 93 片段）
