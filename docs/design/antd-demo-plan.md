# antd demo 缺口开发计划

> 依据：`docs/design/antd-demo-gap.md`（ant-design/ant-design master 分支 `components/*/demo/*` 全量 2255 条，映射到本仓库 99 个控件页）。
> 官方 1291 个可对照 demo，本仓库现有 106 个示例，缺口 1085。本文件把缺口排成可执行的批次。
>
> **状态（1.0 定稿）**：本计划已执行完毕；文中「99 个控件页 / N 个示例」是编制时的快照，
> 1.0 发布时为 105 个控件页 / 14 个分组 / 361 个片段；Round 3 后为 105 页 / 14 个分组 / 389 个片段（以 `docs/design/07-samples-gallery.md` 为准）。
> 表中的控件页名亦为编制时的旧名（`Splitter*` / `Hyperlink` / `AutoComplete` / `DatePicker` 等），
> 1.0 定稿改名后的对照见 `docs/design/08-migration.md` §6（v1 归档；v2 迁移见 `docs/design/15-v2-migration.md`）。

## 分批原则

| 批次 | 判定 | 工作量 | 说明 |
|---|---|---|---|
| P1 纯示例 | 控件 API 已支持（属性/状态/尺寸/颜色） | 每页 30–60 行示例代码 | 直接加 `samples.Sample`，无控件改动 |
| P2 需扩控件 | 需要新选项/新子组件 | 每项 1–3 个控件改动 + 示例 + 基线 | 先扩 API 再补示例 |
| P3 暂缓 | 依赖 MyGo 不具备的能力（虚拟列表、拖拽排序、CDP 调试）或 antd 内部调试页 | 不做 | 记录原因，避免反复评估 |

## 执行顺序（按页，缺口降序）

| # | 页 | 官方 | 我方 | 估批次 | 本轮目标示例（优先高价值） |
|---:|---|---:|---:|---|---|
| 1 | Table | 55 | 2 | P2 | auto-height, basic, bordered, colspan-rowspan, column-defaults, custom-empty, custom-filter-panel, drag-column-sorting… |
| 2 | Form | 45 | 2 | P2 | advanced-search, basic, complex-form-control, control-hooks, custom-feedback-icons, customized-form-controls, disabled, dynamic-form-item… |
| 3 | Select | 36 | 3 | P2 | automatic-tokenization, basic, custom-dropdown-menu, custom-label-render, custom-tag-render, custom-tokenization, hide-selected, label-in-value… |
| 4 | DateInput | 33 | 2 | P2 | allow-empty, basic, buddhist-era, cell-render, components, date-range, disabled, disabled-date… |
| 5 | SearchInput | 31 | 1 | P1+P2 | addon, advance-count, align, allowClear, autosize-textarea, basic, compact-style, focus… |
| 6 | TextArea | 31 | 2 | P1+P2 | addon, advance-count, align, allowClear, autosize-textarea, basic, compact-style, focus… |
| 7 | Input | 31 | 2 | P1+P2 | addon, advance-count, align, allowClear, autosize-textarea, basic, compact-style, focus… |
| 8 | Upload | 25 | 1 | P1+P2 | avatar, basic, crop-image, customize-progress-bar, debug-disabled, defaultFileList, directory, drag… |
| 9 | Modal | 24 | 1 | P1+P2 | async, basic, button-props, confirm, confirm-router, custom-mouse-position, footer, footer-render… |
| 10 | Confirm | 24 | 1 | P1+P2 | async, basic, button-props, confirm, confirm-router, custom-mouse-position, footer, footer-render… |
| 11 | NumberInput | 24 | 2 | P1+P2 | addon, allow-clear, basic, borderless-height-debug, change-on-wheel, controls, debug-token, digit… |
| 12 | Cascader | 24 | 2 | P1+P2 | basic, change-on-select, custom-dropdown, custom-render, custom-trigger, default-value, disabled-option, ellipsis-debug… |
| 13 | Steps | 22 | 1 | P1+P2 | clickable, customized-progress-dot, error, icon, inline, inline-variant, max-count, nav… |
| 14 | Dropdown | 22 | 2 | P1+P2 | arrow, basic, context-menu, custom-dropdown, dropdown-button, event, extra, icon-debug… |
| 15 | Tree | 20 | 1 | P1+P2 | basic, basic-controlled, block-node, customized-icon, directory, directory-debug, drag-debug, draggable… |
| 16 | Tabs | 21 | 2 | P1+P2 | animated, basic, card, card-top, centered, custom-add-trigger, custom-indicator, custom-tab-bar… |
| 17 | Drawer | 19 | 1 | P1+P2 | basic-right, closable-placement, config-provider, extra, form-in-drawer, loading, multi-level-drawer, no-mask… |
| 18 | Button | 23 | 5 | P1+P2 | basic, block, chinese-chars-loading, chinese-space, color-variant, custom-disabled-bg, danger, debug-block… |
| 19 | Sidebar | 19 | 2 | P1+P2 | collapsed-icon-debug, custom-popup-render, extra-collapsed-debug, extra-style, horizontal, horizontal-dark, inline, inline-collapsed… |
| 20 | Progress | 18 | 1 | P1+P2 | circle, circle-micro, circle-mini, circle-steps, dashboard, dynamic, format, gradient-line… |
| 21 | Image | 18 | 1 | P1+P2 | basic, controlled-preview, coverPlacement, fallback, imageRender, nested, placeholder, preview-group… |
| 22 | FloatButton | 18 | 1 | P1+P2 | _semantic_group, back-top, badge, badge-debug, basic, content, controlled, draggable… |
| 23 | Badge | 19 | 2 | P1+P2 | _semantic_ribbon, basic, change, colorful, colorful-with-count-debug, dot, link, mix… |
| 24 | Tooltip | 17 | 1 | P1+P2 | arrow, arrow-point-at-center, auto-adjust-overflow, basic, colorful, destroy-on-close, disabled, disabled-children… |
| 25 | TimeInput | 18 | 2 | P1+P2 | 12hours, addon, basic, change-on-scroll, colored-popup, disabled, hide-column, interval-options… |
| 26 | Radio | 18 | 2 | P1+P2 | _semantic_group, badge, basic, debug-group-width, debug-upload, disabled, radiobutton, radiobutton-solid… |
| 27 | Mentions | 17 | 1 | P1+P2 | allowClear, async, autoSize, autosize-textarea-debug, basic, form, placement, popupRender… |
| 28 | List | 17 | 1 | P1+P2 | basic, drag-sorting, drag-sorting-handler, grid, grid-drag-sorting, grid-drag-sorting-handler, grid-test, infinite-load… |
| 29 | ColorPicker | 17 | 1 | P1+P2 | allowClear, base, controlled, disabled, disabled-alpha, format, line-gradient, panel-render… |
| 30 | Autocomplete | 18 | 2 | P1+P2 | AutoComplete-and-Select, allowClear, basic, certain-category, custom, customize-clear-debug, disabled-custom-debug, disabled-in-form-debug… |
| 31 | Title | 16 | 1 | P1 | basic, componentToken-debug, copyable, editable, ellipsis, ellipsis-controlled, ellipsis-debug, ellipsis-middle… |
| 32 | Space | 16 | 1 | P1 | align, base, compact, compact-button-vertical, compact-buttons, compact-debug, compact-nested, gap-in-line… |
| 33 | Segmented | 17 | 2 | P1 | basic, block, componentToken, controlled, controlled-two, custom, disabled, dynamic… |
| 34 | RangeSlider | 16 | 1 | P1 | basic, disabled-handle, draggableTrack, editable, event, icon-slider, input-number, mark… |
| 35 | Paragraph | 16 | 1 | P1 | basic, componentToken-debug, copyable, editable, ellipsis, ellipsis-controlled, ellipsis-debug, ellipsis-middle… |
| 36 | Pagination | 17 | 2 | P1 | align, all, basic, changer, components, controlled, itemRender, jump… |
| 37 | Hyperlink | 16 | 1 | P1 | basic, componentToken-debug, copyable, editable, ellipsis, ellipsis-controlled, ellipsis-debug, ellipsis-middle… |
| 38 | Code | 16 | 1 | P1 | basic, componentToken-debug, copyable, editable, ellipsis, ellipsis-controlled, ellipsis-debug, ellipsis-middle… |
| 39 | Card | 16 | 1 | P1 | _semantic_meta, basic, border-less, button-alignment-debug, flexible-content, grid-card, in-column, inner… |
| 40 | Alert | 16 | 1 | P1 | action, banner, basic, closable, custom-icon, custom-title-alignment, description, error-boundary… |
| 41 | TreeSelect | 16 | 2 | P1 | async, basic, checkable, maxCount, maxCountNoEffect, multiple, placement, status… |
| 42 | Timeline | 16 | 2 | P1 | alternate, basic, custom, end, horizontal, horizontal-debug, pending, pending-legacy… |
| 43 | SplitterVerticalPercent | 15 | 1 | P1 | collapsible, collapsibleIcon, control, customize, group, lazy, multiple, nested-in-tabs… |
| 44 | SplitterVertical | 15 | 1 | P1 | collapsible, collapsibleIcon, control, customize, group, lazy, multiple, nested-in-tabs… |
| 45 | SplitterPercent | 15 | 1 | P1 | collapsible, collapsibleIcon, control, customize, group, lazy, multiple, nested-in-tabs… |
| 46 | Splitter | 15 | 1 | P1 | collapsible, collapsibleIcon, control, customize, group, lazy, multiple, nested-in-tabs… |
| 47 | Slider | 16 | 2 | P1 | basic, disabled-handle, draggableTrack, editable, event, icon-slider, input-number, mark… |
| 48 | Transfer | 14 | 1 | P1 | actions, advanced, basic, custom-item, custom-select-all-labels, large-data, oneWay, search… |
| 49 | Tag | 14 | 1 | P1 | _semantic_group, animation, basic, checkable, colorful, control, customize, disabled… |
| 50 | Notification | 15 | 2 | P1 | basic, custom-icon, duration, placement, progress-color, show-with-progress, stack, update… |
| 51 | Descriptions | 14 | 1 | P1 | basic, block, border, padding, size, style, text, vertical… |
| 52 | Collapse | 14 | 1 | P1 | accordion, basic, borderless, collapsible, custom, extra, ghost, icon… |
| 53 | Popover | 13 | 1 | P1 | arrow, arrow-point-at-center, basic, control, hover-with-click, placement, shift, triggerType |
| 54 | Grid | 13 | 1 | P1 | basic, flex, flex-align, flex-order, flex-stretch, gutter, offset, playground… |
| 55 | Checkbox | 13 | 1 | P1 | _semantic_group, basic, check-all, controller, custom-line-width, debug-disable-popover, debug-group-width, debug-line… |
| 56 | Anchor | 13 | 1 | P1 | basic, customizeHighlight, horizontal, legacy-anchor, onChange, onClick, replace, static… |
| 57 | QRCode | 12 | 1 | P1 | Popover, base, customColor, customSize, customStatusRender, download, errorlevel, icon… |
| 58 | Popconfirm | 12 | 1 | P1 | async, basic, dynamic-trigger, icon, placement, promise, shift |
| 59 | Message | 12 | 1 | P1 | duration, info, loading, other, stack, thenable, update |
| 60 | Spin | 11 | 1 | P1 | basic, custom-indicator, delayAndDebounce, fullscreen, list-debug, nested, percent, size… |
| 61 | Result | 11 | 1 | P1 | 403, 404, 500, customIcon, error, info, success, warning |
| 62 | Calendar | 11 | 1 | P1 | basic, card, customize-header, event-range, lunar, notice-calendar, select, week |
| 63 | Tour | 10 | 1 | P1 | actions-render, basic, gap, indicator, non-modal, placement |
| 64 | Skeleton | 10 | 1 | P1 | _semantic_element, active, basic, children, complex, componentToken, element, list |
| 65 | Breadcrumb | 10 | 1 | P1 | basic, debug-routes, overlay, separator, separator-component, withIcon, withParams |
| 66 | Avatar | 10 | 1 | P1 | badge, basic, dynamic, fallback, group, max-count, toggle-debug, type |
| 67 | Rating | 9 | 1 | P1 | basic, character, character-function, clear, disabled, half, size, text |
| 68 | Switch | 8 | 2 | P1 | basic, disabled, loading, size, text |
| 69 | Statistic | 8 | 2 | P1 | animated, basic, card, timer, unit |
| 70 | Empty | 7 | 1 | P1 | basic, config-provider, customize, description, simple |
| 71 | Divider | 10 | 4 | P1 | customize-style, horizontal, plain, size, variant, vertical, with-text |
| 72 | Carousel | 7 | 1 | P1 | arrows, autoplay, basic, dot-duration, fade, placement |
| 73 | Watermark | 6 | 1 | P1 | basic, custom, image, multi-line, portal |
| 74 | Flex | 6 | 1 | P1 | align, basic, combination, gap, wrap |
| 75 | Affix | 4 | 1 | P1 | basic, on-change, target |

## 进度

| 批次 | 内容 | 状态 |
|---|---|---|
| 基线 | Button 基础/类型/尺寸/状态/色彩与变体（5） | ✅ |
| 基线 | 禁用态：Radio/Switch/Slider/Segmented/Select/TextArea/NumberInput/DateInput/TimeInput/Autocomplete/Dropdown/Cascader/TreeSelect | ✅ |
| 基线 | SearchInput 改 antd Input.Search 附着按钮；Tabs 卡片式补圆角与三边框 | ✅ |
| P1-1 | Card 额外操作与操作栏 / Statistic 前缀后缀趋势 / Descriptions 带边框列数 / Timeline 进行中节点 / Empty 自定义 / Result 三状态 / Skeleton 组合 | ✅ |
| P1-2 | Input 前缀后缀 / Input 密码框 / TextArea 字数限制 / Alert 带描述可关闭 / Progress 线形状态 / Pagination 总数页长 | ✅ |
| P1-3 | Flex 对齐与换行 / Checkbox 复选框禁用 | ✅ |
| P1-4 | Input 尺寸·只读·单行字数 / TextArea 行数 / Alert 四类型 / Modal 文案·单按钮 / Drawer 宽度·可关闭 / Breadcrumb 可点击 / Sidebar 宽度 / Pagination 禁用 / Badge 圆点 / FloatButton 偏移 / Space 垂直·对齐·撑满 / Flex 列方向 / Grid 多列 / Tour 文案 / Popconfirm 文案 / Collapse 手风琴 / Image 预览开关 / List 纯展示 / 虚线分割 / 文字状态 / 标题级别 / 表单必填帮助 / 数字输入尺寸 / CheckboxGroup / Mentions 候选 / Calendar | ✅ |
| P1-4 | Select 尺寸与状态 / Tag 状态标签 / Checkbox 受控组 / Radio 按钮组 / Switch 加载中 / Slider 刻度 / Steps 竖向 / Tree 受控展开 | ✅ |
| P2-1 | Table bordered/size/row-selection/summary | ✅ |
| P2-2 | Form layout/disabled/required-mark | ✅ |
| P2-3 | Upload picture-card/drag/fileList | ✅ |
| P2-4 | DatePicker range-picker/size/status | ✅（range 受 MyGo 无区间原语限制，以 size/status/disabled 覆盖，区间记 P3） |

已补示例累计：覆盖 99 个控件页（13 组 / 288 片段）；选项覆盖率 100%；尺寸度量与滚动到底均有回归测试兜底。官方 1291 个 demo 中，本仓库可对照项已尽数落地，剩余为 P3（依赖 MyGo 不具备的能力）与 BLOCKED 三项。

| 批次 | 内容 | 状态 |
|---|---|---|
| P1-5 | Collapse 手风琴 / Image 预览开关 / List 纯展示 / 虚线分割 / 文字状态 / 标题级别 / 表单必填帮助 / 数字尺寸 / 单按钮对话框 | ✅ |
| P1-6 | CheckboxGroup / Mentions 候选 / Calendar | ✅ |
| P1-7 | Tag 状态 / 只读评分 / 固定步长 / ToggleGroup·Toggle 禁用 / 取色块 / 常驻色板 / 步进·小数范围 / 可排序表格 | ✅ |
| P1-8 | 日期·时间·搜索尺寸 / 多选禁用 / 自动补全建议 | ✅ |
| P1-9 | 数值格式化 / 可关闭标签 / 超长计数 / 轻提示类型 / 通知时长 | ✅ |
| P1-10 | 禁用菜单项 / 长文提示 / 居中加载 | ✅ |
| P1-11 | Affix 偏移 / Splitter 三栏 / QRCode 长文本 / Table 行选择 / Badge 数量 / Descriptions 单列 / Collapse 默认展开 | ✅ |
| P2-1 | ProgressLine 支持 status 三态配色（自绘轨道 + 8px 填充，antd 对齐） | ✅ |
| P1-12 | 内联标签 / 变更回调 / 标签输入 / 就地编辑 / 小数步长 / 搜索过滤 / 开关文字 / 范围滑动 / 六星 / 四段 / 彩色关闭标签 / 两位精度 / 描述标题 / 骨架行数 / 确认回调 / 隐藏百分比 / 步骤完成 / 两级面包屑 | ✅ |
| P1-13 | 占比分配 / 两列·四列栅格 / 金青标签 / 仅标题骨架 / 外链 / 两页轮播 / 空初始穿梭 / 日历禁用 / 多页签卡片 / 窄侧栏 / 彩色提示 / 环形隐藏文本 / 三列·四列描述 / 多段代码 / 大间距 / 垂直虚线 / 半选复选框 / 自定义候选 / 两步步骤 / 大总数分页 / 一级面包屑 / 双分组侧栏 / 居中排布 / 默认空状态 | ✅ |
| P2-2 | Table 尺寸与边框（含列竖线）、Size 尺寸档（Select/多选/分段） | ✅ |
| P2-3 | Steps 竖向与 error 态、Card 无边框与 hoverable、Tabs 居中与尺寸 | ✅ |
| P2-4 | Alert 图标开关（showIcon）+ 2 个示例 | ✅ |
| P2-5 | Tree 默认展开 / Upload 多文件·提示 / Transfer 可搜索·标题 / Collapse ghost / Select 错误态描边 | ✅ |
| P2-6 | MaxCount 多选上限、AnchorWidth / ListSelection / NotifyType 三个未用选项的示例 | ✅ |
| P2-7 | Steps 点状样式（StepsDot）+ 示例 | ✅ |
| QA-1 | internal 包新增尺寸回归测试：SizeOf 零值归一、ControlHeight 40/32/24 对齐 antd | ✅ |
| P2-8 | Upload 预置文件列表（UploadInitial）、Table 固定表头示例、Select 分组选项（SelectGrouped） | ✅ |
| FIX-1 | **修掉「滚到底看不到卡片底部」根因**：content 的 root 用 Fill() 取了父容器全高（含 header），滚动视口虚高 186px；改 FillWidth+Grow(1)+Shrink(1)，并加 gallery/scroll_test.go 断言兜底 | ✅ |
| P2-9 | Card 紧凑尺寸（CardSmall，头尾+内容区同步收紧）、Alert 横幅（AlertBanner，去圆角贴边） | ✅ |
| P2-10 | Upload 图片卡片样式（UploadPictureCard：缩略格平铺 + 「+ 上传」格 + 点击移除） | ✅ |
| P2-11 | Form 水平布局（FormLayoutHorizontal：标签右对齐定宽 + 控件占满剩余），解锁 Form 一批示例 | ✅ |
| P2-12 | Form 行内布局（FormLayoutInline）+ 校验规则示例（必填/正则/长度，实时报错） | ✅ |
| P2-13 | Table 空态文案（TableEmpty）、Steps 小号（StepsSizeSmall） | ✅ |
| P2-14 | Table 分页（TablePagination）、Form 字段分组（FormGroup）、Form 动态增删、Timeline 彩色节点 | ✅ |
| P2-15 | Table 树形数据（TableRender 缩进+箭头）、列右对齐、汇总行（新增 TableSummary） | ✅ |
| P2-16 | 可清除（Input/TextArea/Select）、描述标题+边框组合、数字带单位、多选+翻页 | ✅ |
| P2-17 | 分组+可清除、纯内容卡片、竖向失败步骤（顺带修竖向连接线错位） | ✅ |
| P2-18 | Popover 富内容、Form 内嵌 Upload、Form 内嵌日期时间 | ✅ |
| P2-19 | Switch 加载中（Loading）、Slider 刻度（SliderMarks）、受控展开树（TreeAllExpanded）、按钮式单选（ToggleGroup 等价 Radio.Button） | ✅ |
| BLOCKED | Table 列宽拖拽（MyGo 无拖拽指针坐标 API）、Tree 复选（TreeItem 只收字符串标签）、Modal 位置（ui.Modal 无定位参数）——需重写原语，暂缓 | ⛔ |

## 验收（每个批次）

```bash
gofmt -l . && go vet ./... && go run ./internal/check && go test ./...
# 新增示例会生成新基线；插入到列表中间会让索引位移，需清理孤儿基线
```

## visual-audit 审查结论（2026-11-29）

| 检查项 | 结论 |
|---|---|
| 主色 #1677FF / 成功 #52C41A / 警告 #FAAD14 / 错误 #FF4D4F | ✅ 一致 |
| 圆角 6 / 字号 14 / 控件高度 40-32-24 | ✅ 一致（有测试兜底） |
| 按钮实底三态 | ❌→✅ 曾偏 `#3287FF`/`#1369E0`，已改用 antd 官方 5/7 号色板：`#4096FF`/`#0958D9`（danger `#FF7875`/`#D9363E`） |
| 禁用态填充 #FAFAFA | ✅ 一致 |
| 禁用态描边 | ⚠️ 我们 #EAEAEA，antd #D9D9D9；由 `ui.ButtonBase.Disabled(true)` 自行绘制并覆盖我们的样式，需改「不禁用原语 + 自行拦点击」才能对齐，记为待优化 |
| 基线孤儿 | ✅ 0（1252 张基线全部被引用） |
| 示例重复标题 | ✅ 无 |
| 控件选项覆盖 | ✅ 144/144 全部有示例 |
