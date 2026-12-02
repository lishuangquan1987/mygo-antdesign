# 03 · 缺口控件与待补控件

> 对应需求 4：用 MyGo 实现 Ant Design 有而 MyGo 没有的控件。
>
> **核对基线**：MyGo v0.10.0（`go.mod` 锁定）、本库当前代码，核对日期 2026-11-27。
> 本文同时是**「还剩什么」的清单**：§一 已交付，§二 待实现，§三 明确不移植。

## 判定方法（已修正）

1. 以 Ant Design 组件总览（通用 / 布局 / 导航 / 数据录入 / 数据展示 / 反馈）为清单。
2. 与 MyGo v0.10.0 `package ui` 的**实际导出名**逐项比对（不是凭印象写控件名）。
3. 只有「MyGo 既没有同名控件、也没有等价组合原语」才归为缺口；有等价原语的（如 `ui.Divider`、`el.Sticky()`）不算缺口。
4. 缺口控件可以放在 `internal/widgets/`（与原生控件语义同族，如 `ant.Pagination`、`ant.Steps`）或 `internal/extra/`（跨原语的复杂组合，如 Tree/Upload/Transfer）。

> **早期草案的四处误判**（已在本版修正）：
> - `Divider`：v0.10.0 已有 `ui.Divider`，不是缺口；虚线/带文字由 `ant.Divider` 在原生基础上组合。
> - `Pagination`：已实现于 `internal/widgets/nav.go`（`ant.Pagination`），不在 `internal/extra/`。
> - `Timeline`：`ui.Timeline` 是**动效时间轴类型**，不是控件；antd Timeline 仍是待实现缺口。
> - `Spin` / `Affix`：MyGo 有 `ui.Spinner` 与元素方法 `el.Sticky().Top(...)`，只需薄包装，不属于「需要从零实现」。

## 一、已交付的缺口控件（v0.1.0 – v0.3 开发中）

| antd 组件 | 本库 API | 位置 | 组合方式 | 复杂度 | 备注 |
| --- | --- | --- | --- | --- | --- |
| Alert | `ant.Alert` | internal/widgets | `Row` + `Box` + `Text` + SVG 图标 | 低 | 四级别（success/info/warning/error）+ 描述 + 可关闭 |
| Card | `ant.Card` | internal/widgets | `Column` + `Radius` + `Surface` + 头/体/操作区 | 低 | 头部 extra、底部 actions |
| Tag | `ant.Tag` | internal/widgets | `Box` + 小圆角 + 语义色派生（7 色系） | 低 | 可关闭；暗色由 `Mix` 自动成立 |
| Badge（计数/红点） | `ant.Badge` / `BadgeDot` | internal/widgets | `ui.Overlay` + `AttachTo` 骑角 | 低 | 原生 `ui.Badge` 只是文本胶囊 |
| Pagination | `ant.Pagination` | internal/widgets | `Row` + `ButtonBase` 页码 + 窗口折叠 | 中 | `OnPageChange`；当前固定每页 10 条 |
| Steps | `ant.Steps` | internal/widgets | `Row` + 圆点 + 连接线 | 中 | 完成/进行/等待三态 |
| Message / Notification | `ant.Message` / `MessageTypeTyped` / `Notify` | internal/widgets | `c.Toast` / `c.AddToast` | 低 | 复用 MyGo 底部 toast viewport，不是独立浮层 |
| Modal.confirm / Popconfirm | `ant.Confirm` / `ant.Popconfirm` | internal/widgets | `ui.AlertDialog` / `ui.Popover` + `ButtonBase` | 低 | `Confirm` 只回调 `onOk`；`Popconfirm` 气泡确认已实现 |
| Divider（虚线/带文字/竖线） | `ant.Divider` / `VerticalDivider` / `DashedVerticalDivider` | internal/widgets | `Box` + `BorderWidth` | 低 | 实线可直接用原生 `ui.Divider` |
| Tree | `ant.Tree` | internal/extra | `ui.Tree` + `TreeItem` 递归 | 中 | 声明式节点 + 展开状态 + `OnTreeNodeSelect` |
| Upload | `ant.Upload` | internal/extra | 系统文件对话框 + `ui.Drop` / `DragOver` + 列表 | 高 | 桌面语义；Tester 无窗口环境不能点 |
| Transfer | `ant.Transfer` | internal/extra | 两列 `Column` + 行 `ButtonBase` + 中间移动按钮 | 中 | 右列选中 Key 由调用方持有 |
| Carousel | `ant.Carousel` | internal/extra | 当前页容器 + `ButtonBase` 指示点 | 中 | ✅ 切页滑入动效已实现（250ms，ReduceMotion 直接就位） |
| QRCode | `ant.QRCode` | internal/extra | `skip2/go-qrcode` → `ui.NewBitmap` → `ui.Image` | 中 | 码色随主题（前景=Text，背景=Surface） |
| Cascader | `ant.Cascader` | internal/extra | `ui.Popover` + 多列 `Column` | 高 | 逐级下钻，叶子写回路径 |
| TreeSelect | `ant.TreeSelect` | internal/extra | `ui.Popover` + `ant.Tree` | 高 | 选中后收起 |
| Empty | `ant.Empty` | internal/widgets | `Column` + 虚线框 + 图标 + 描述 + 操作区 | 低 | 默认插画由图标 + 主题色生成，支持自定义 image/footer |
| Result | `ant.Result` | internal/widgets | 状态图标 + 标题 + 副标题 + 操作区 | 低 | success/info/warning/error 四态 |
| Skeleton | `ant.Skeleton` | internal/widgets | `Box` + `SurfaceHover` + `Radius` | 低 | ✅ `SkeletonActive(true)` 呼吸动画；默认静态保证基线稳定 |
| Statistic | `ant.Statistic` | internal/widgets | `Text` 大字号 + 趋势色 | 低 | 前缀/后缀/精度/涨跌（红涨绿跌） |
| Descriptions | `ant.Descriptions` | internal/widgets | `Grid` 键值成对布局 | 低 | 列数/标题/外框（简化：外框 + 内边距） |
| Timeline（antd） | `ant.Timeline` | internal/widgets | `Column` + 圆点 + 连接线 | 中 | 节点色（蓝/绿/红/灰）、标题 + 描述 |
| Spin | `ant.Spin` | internal/widgets | `ui.Spinner` + 提示文字 | 低 | 可容器内居中；复用 MyGo 原生指示器 |
| Tooltip | `ant.Tooltip` | internal/widgets | `ui.TooltipBase` 反色气泡 | 低 | 悬停 0.6s / 键盘聚焦立即显示，Esc 关闭 |
| Popconfirm | `ant.Popconfirm` | internal/widgets | `ui.Popover` + `ButtonBase` | 中 | 触发器点击弹出，确认/取消回调 |
| Collapse | `ant.Collapse` | internal/widgets | `ButtonBase` 头部 + 图标箭头 + 内容区 | 中 | 手风琴模式、默认展开、按 Key 记忆 |
| Form | `ant.Form` / `FormItem` / `FormGroup` | internal/widgets | `ui.Form` 语义 + 自绘纵向标签 | 低 | 纵向标签 + 红色必填星号 + 24px 项距 + 帮助/错误文字 |
| List | `ant.List` | internal/widgets | `ui.List`（虚拟滚动）+ 行内边距与分隔线 | 低 | 行选中/多选由 `ListState` 提供 |
| Sidebar / Menu | `ant.Sidebar` / `SidebarItem` / `SidebarItemWithIcon` / `SidebarSection` | internal/widgets | `ui.Sidebar` 系列 | 低 | 分区 + 条目 + 选中态，键盘可导航 |
| Splitter | `ant.Splitter` / `SplitterVertical` / `SplitterPercent` / `SplitterVerticalPercent` | internal/widgets | `ui.Split` 系列 | 低 | 分隔条可拖拽，尺寸/百分比两种模式 |
| AutoComplete | `ant.AutoComplete` | internal/widgets | `ui.Autocomplete` | 低 | 保留键入内容 + 候选建议 |
| Drawer | `ant.Drawer` | internal/widgets | `ui.DialogBase` + 右侧锚定 + `Scroll` 内容区 | 中 | 遮罩/标题栏/关闭按钮，点遮罩或 Esc 关闭；打开 220ms 滑入 |
| Image | `ant.ImageEl` | internal/widgets | `ui.Image` + `ButtonBase` + `ui.Modal` | 中 | 可指定宽度，点击放大预览 |
| ColorPicker | `ant.ColorPicker` / `ColorPanel` | internal/widgets | `ui.ColorWell` / `ui.ColorPicker` | 低 | 色块 + 展开面板 / 常驻面板 |
| Progress（环形） | `ant.ProgressCircle` | internal/widgets | `ui.Box.Draw` + `ui.Path` 圆弧 | 中 | 中心百分比，成功/错误状态色 |
| Toggle | `ant.Toggle` / `ToggleGroup` | internal/widgets | `ui.ToggleBase` | 低 | 保持按下的按钮 / 连体状态按钮组 |
| Affix | `ant.Affix` | internal/widgets | `el.Sticky().Top(...)` | 低 | 吸顶，无需额外状态 |
| Watermark | `ant.Watermark` | internal/widgets | `ui.Overlay` + `Painter.Text` 平铺 | 中 | 半透明平铺、不拦截输入 |
| Mentions | `ant.Mentions` | internal/widgets | `ant.Input` + `ui.Popover` 候选 | 高 | 输入 @ 触发候选并插入 |
| Tour | `ant.Tour` | internal/widgets | `ui.Overlay` 绝对定位卡片 | 中 | 右下角步骤卡片（简化版，不遮挡高亮） |
| Notification | `ant.Notification` | internal/widgets | `ui.Overlay` 右上角卡片 | 中 | 标题 + 描述 + 关闭 |
| FloatButton | `ant.FloatButton` | internal/widgets | `ui.Overlay` + `ButtonBase` | 低 | 右下角悬浮按钮 |
| Anchor | `ant.Anchor` | internal/widgets | `ButtonBase` 目录 + 选中态 | 中 | 高亮当前项，滚动由调用方处理 |
| BorderBeam | `ant.BorderBeam` | internal/widgets | `BorderConicGradient` | 中 | 主题色渐变边框（静态） |
| Masonry | `ant.Masonry` | internal/widgets | `Row` + 多列 `Column` | 中 | 按列均衡分配（无虚拟滚动） |

> 说明：`ant.AvatarEl`、`ant.Breadcrumb`、`ant.Tabs`、`ant.Dropdown`、`ant.Space` / `Flex` / `Grid` 等是**原生控件换肤**，不是缺口控件，见 [02 映射](02-widget-mapping.md)。

## 二、缺口清单状态

**全部完成（v0.3）。** P1（Empty/Result/Skeleton/Statistic/Descriptions/Timeline/Spin）、
P2（Popconfirm/Collapse/Form/Tooltip/List/Sidebar/Splitter/AutoComplete/Drawer/Image/
ColorPicker/环形 Progress/Toggle/Affix/Watermark/Mentions/Tour/Notification）、
P3（FloatButton/Anchor/BorderBeam/Masonry）以及首批缺口控件（Tree/Upload/Transfer/
Carousel/QRCode/Cascader/TreeSelect）均已在 `internal/widgets/` 或 `internal/extra/` 落地，并配有
单元测试与 `samples/` 示例。

> 说明：`Tour` 为右下角步骤卡片的简化版（不遮挡/高亮目标元素）；`Watermark` 为窗口级平铺；
> `Masonry` 按列轮转分配（无高度测量与虚拟滚动）；`BorderBeam` 为静态渐变边框（无旋转动画）。
> 这些差异记录在 [06 已知限制](06-development-plan.md#12-已知限制)。

## 三、明确不移植

- **App / ConfigProvider / Util**：Web 框架层概念。ConfigProvider 的职责由 `internal/theme/` 承担，App 包裹由 `ui.View` 承担，不伪造同名控件。
- **Pro 组件（ProTable / ProForm / ProLayout 等）**：商业组件，超出 v0.x 范围。
- **移动端专有组件**：MyGo 已原生支持移动端，后续版本再评估。
- **强 Web 语义的原生能力**：如 SSR、CSS-in-JS、路由级 Code Splitting，不映射到桌面控件。
- **SplitButton**：antd 的「主按钮 + 下拉箭头」在桌面端可由 `ant.Dropdown` + `ant.Button` 组合表达，不再单独提供同名控件。

## 四、缺口控件统一开发规范

1. **位置**：与原生控件同族的放 `internal/widgets/`（如 Pagination、Steps、Alert）；跨多个原语的复杂组合放 `internal/extra/`（如 Tree、Upload、Transfer）。
2. **签名**：函数式选项 + 贴近原生，例如 `ant.Pagination(c, &page, total, ant.OnPageChange(fn))`、`ant.Cascader(c, &path, nodes, ant.CascaderOnChange(fn))`。
3. **主题**：与换肤控件共用同一套 Token，禁止硬编码颜色；`internal/check` 会扫描 `internal/widgets/` 与 `internal/extra/`。
4. **密度**：必须同时支持标准/紧凑（间距走 `t.Space` / `t.Rem`，见 [05](05-compact-density.md)）。
5. **无障碍**：基于 Base 的实现天然带键盘与朗读；纯组合控件需补 `Role` / `Label`。
6. **示例与回归**：在 `samples/<分类>/` 写可编译示例并注册到 `gallery/main.go`，跑 Gallery 截图基线（见 [07](07-samples-gallery.md)）。

## 五、实现顺序（更新）

```
已完成  Card → Tag → Badge → Pagination → Steps → Alert → Message/Notify → Confirm
        → Tree → Upload → Transfer → Carousel → QRCode → Cascader → TreeSelect
        → Empty → Result → Skeleton → Statistic → Descriptions → Timeline → Spin
        → Popconfirm → Collapse → Tooltip → Form → List → Sidebar → Splitter → AutoComplete
        → Drawer → Image → ColorPicker → 环形 Progress → Toggle → Affix
        → Watermark → Mentions → Tour → Notification → FloatButton → Anchor → BorderBeam → Masonry
缺口清单已全部完成；SplitButton 由 ant.Dropdown 覆盖（见 §三）
```

每完成一个控件，同步在 `samples/` 添加示例、在 `gallery/main.go` 注册，并生成/更新截图基线。
可用 `go run ./tools/visualcheck -group 数据展示 -theme light` 把某个示例分组的
每个示例渲染成 PNG（`ui.NewTester` 无窗口渲染），人工核对效果。
