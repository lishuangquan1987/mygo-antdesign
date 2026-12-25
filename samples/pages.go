package sample

import (
	"sort"
	"strings"
)

// ControlPage 每控件一页：把注册表中属于同一控件的示例片段聚合为
// 一个展示页（对齐 antd 官网「左侧控件目录、右侧该控件全部示例」的结构）。
type ControlPage struct {
	// Name 控件页名（对齐 antd 官网的英文控件名，如 "Button"）。
	Name string
	// Category 侧栏分组（沿用所在示例分组的分类）。
	Category Category
	// Package 示例来源分类（历史数据为 "widgets" / "extra"；文档站统一链接到 ant）。
	Package string
	// Summary 一句话简介（pageSummary 缺省时沿用分组 Summary）。
	Summary string
	// Samples 该控件的全部示例片段（跨分组聚合，顺序保持注册顺序）。
	Samples []Sample
}

// CategoryOrder 侧栏分组的固定展示顺序（对齐 ant.design/components
// 组件总览的类别顺序：通用 → 布局 → 导航 → 数据录入 → 数据展示 → 反馈 → 其他；
// 末尾「引导」「实验性」供移动端 antd-mobile 官网分类复用，桌面当前没有
// 这两类示例，总览 / 侧栏 / 文档站均按空分类跳过）。
var CategoryOrder = []Category{
	CatGeneral, CatLayout, CatNav, CatInput, CatDisplay, CatFeedback, CatOther,
	CatGuide, CatExperimental,
}

// pageCategory 控件页的分类覆写。分组（WidgetDemo）只有一个 Category，
// 但同一分组里的片段可能映射到不同分类的控件页（如布局组里的 FloatButton
// 属于「通用」、Affix 属于「其他」，反馈组里的 Tooltip/Popover/Tour 属于
// 「数据展示」）。此处按 antd 官网组件总览的归类逐页覆写。
var pageCategory = map[string]Category{
	"Divider":          CatLayout,
	"FloatButton":      CatGeneral,
	"Link":             CatGeneral,
	"Anchor":           CatNav,
	"Masonry":          CatLayout,
	"Segmented":        CatDisplay,
	"Calendar":         CatDisplay,
	"Popover":          CatDisplay,
	"Tooltip":          CatDisplay,
	"Tour":             CatDisplay,
	"Tree":             CatDisplay,
	"Carousel":         CatDisplay,
	"QRCode":           CatDisplay,
	"Cascader":         CatInput,
	"TreeSelect":       CatInput,
	"Upload":           CatInput,
	"Transfer":         CatInput,
	"Rating":           CatInput,
	"Result":           CatFeedback,
	"Skeleton":         CatFeedback,
	"Confirm":          CatFeedback,
	"Affix":            CatOther,
	"BorderBeam":       CatOther,
	"ContextMenu":      CatOther,
	"DateRangeInput":   CatInput,
	"OneTimeCodeInput": CatInput,
	"ShortcutRecorder": CatInput,
	"RangeCalendar":    CatDisplay,
	"PreviewCard":      CatDisplay,
}

// pageZh 控件页的中文名（对齐 antd 官网「按钮 Button」式命名；
// 未列出的沿用英文名）。
var pageZh = map[string]string{
	"Button":           "按钮",
	"FloatButton":      "悬浮按钮",
	"Typography":       "排版",
	"Title":            "标题",
	"Paragraph":        "段落",
	"Code":             "代码",
	"Divider":          "分割线",
	"Space":            "间距",
	"Flex":             "弹性布局",
	"Grid":             "栅格",
	"Split":            "分割面板",
	"Anchor":           "锚点",
	"Breadcrumbs":      "面包屑",
	"Dropdown":         "下拉菜单",
	"Pagination":       "分页",
	"Steps":            "步骤条",
	"Tabs":             "标签页",
	"Sidebar":          "导航菜单",
	"Autocomplete":     "自动完成",
	"Cascader":         "级联选择",
	"Checkbox":         "多选框",
	"CheckboxGroup":    "复选框组",
	"ColorPicker":      "颜色选择器",
	"DateInput":        "日期选择框",
	"TimeInput":        "时间选择框",
	"Form":             "表单",
	"TextInput":        "输入框",
	"TextArea":         "文本域",
	"SearchInput":      "搜索框",
	"NumberInput":      "数字输入框",
	"Mentions":         "提及",
	"Radio":            "单选框",
	"Rating":           "评分",
	"Select":           "选择器",
	"Slider":           "滑动输入条",
	"RangeSlider":      "双端滑动输入条",
	"Switch":           "开关",
	"Transfer":         "穿梭框",
	"TreeSelect":       "树选择",
	"Upload":           "上传",
	"Avatar":           "头像",
	"Badge":            "徽标数",
	"Calendar":         "日历",
	"Card":             "卡片",
	"Carousel":         "走马灯",
	"Collapse":         "折叠面板",
	"Collapsible":      "折叠块",
	"Accordion":        "手风琴",
	"Descriptions":     "描述列表",
	"Empty":            "空状态",
	"Image":            "图片",
	"RemoteImage":      "网络图片",
	"List":             "列表",
	"Popover":          "气泡卡片",
	"QRCode":           "二维码",
	"Segmented":        "分段控制器",
	"Statistic":        "统计数值",
	"Table":            "表格",
	"Tag":              "标签",
	"Timeline":         "时间轴",
	"Tooltip":          "文字提示",
	"Tour":             "漫游式引导",
	"Tree":             "树形控件",
	"Alert":            "警告提示",
	"Drawer":           "抽屉",
	"Message":          "全局提示",
	"Modal":            "对话框",
	"Notification":     "通知提醒框",
	"Popconfirm":       "气泡确认框",
	"Progress":         "进度条",
	"Result":           "结果",
	"Skeleton":         "骨架屏",
	"Spinner":          "加载中",
	"Watermark":        "水印",
	"Affix":            "固钉",
	"BorderBeam":       "边框流光",
	"Masonry":          "瀑布流",
	"Meter":            "电平条",
	"Link":             "超链接",
	"DecimalInput":     "小数输入框",
	"TokenField":       "标签输入",
	"EditableText":     "可编辑文本",
	"Toggle":           "开关按钮",
	"ToggleGroup":      "开关按钮组",
	"GridView":         "网格视图",
	"Markdown":         "文档渲染",
	"CodeEditor":       "代码编辑器",
	"ChartPlot":        "坐标图",
	"RichTextEditor":   "富文本编辑器",
	"Toolbar":          "工具条",
	"Scroll":           "滚动容器",
	"DiffView":         "差异视图",
	"BackButton":       "路由前进 / 后退",
	"Theme":            "主题与本地化",
	"RichText":         "富文本片段",
	"SVGIcon":          "自定义图标",
	"TextInputBuffer":  "大文本缓冲输入",
	"FindBar":          "查找栏",
	"ContextMenu":      "右键菜单",
	"Confirm":          "确认对话",
	"IDE 风格":           "IDE 布局示例",
	"DateRangeInput":   "日期范围输入",
	"RangeCalendar":    "范围日历",
	"OneTimeCodeInput": "验证码输入",
	"ShortcutRecorder": "快捷键录制",
	"PreviewCard":      "预览卡片",
}

// mygoOnly antd 没有对应类型组件的 MyGo 独有控件：组件总览卡片上
// 加「MyGo」角标（与 antd 给新组件标版本号同一形制）。
// 类型相同但命名不同的控件（如 NumberInput ↔ InputNumber、
// Rating ↔ Rate）不算独有，用 MyGo 名称即可。
var mygoOnly = map[string]bool{
	"DecimalInput":     true,
	"Meter":            true,
	"Collapsible":      true,
	"Toggle":           true,
	"ToggleGroup":      true,
	"GridView":         true,
	"Markdown":         true,
	"CodeEditor":       true,
	"ChartPlot":        true,
	"RichTextEditor":   true,
	"Toolbar":          true,
	"Scroll":           true,
	"DiffView":         true,
	"BackButton":       true,
	"RichText":         true,
	"SVGIcon":          true,
	"TextInputBuffer":  true,
	"FindBar":          true,
	"ContextMenu":      true,
	"IDE 风格":           true,
	"ShortcutRecorder": true,
	"PreviewCard":      true,
}

// PageZh 返回控件页的中文名（未收录时返回英文名）。
func PageZh(name string) string {
	if zh, ok := pageZh[name]; ok && zh != "" {
		return zh
	}
	return name
}

// MobilePageZh 返回移动端控件页（"M-Button"）的中文名：去掉 "M-" 前缀后
// 查 pageZh（ant 与 ant-mobile 同名控件共用中文映射，如 Button→按钮）；
// antd-mobile 独有控件在 mobilePageZh 单独映射，仍未收录时返回原名。
func MobilePageZh(name string) string {
	bare := strings.TrimPrefix(name, "M-")
	if zh, ok := pageZh[bare]; ok && zh != "" {
		return zh
	}
	if zh, ok := mobilePageZh[bare]; ok && zh != "" {
		return zh
	}
	return bare
}

// mobilePageZh antd-mobile 独有控件的中文名（ant 包没有同名控件，
// pageZh 未收录）。
var mobilePageZh = map[string]string{
	"ActionSheet":    "动作面板",
	"CapsuleTabs":    "胶囊标签页",
	"JumboTabs":      "大标签页",
	"SideBar":        "侧边栏",
	"CheckList":      "复选列表",
	"Selector":       "选择卡片",
	"Picker":         "选择器",
	"PickerView":     "选择器视图",
	"DatePicker":     "日期选择",
	"SearchBar":      "搜索栏",
	"Stepper":        "步进器",
	"Rate":           "评分",
	"NoticeBar":      "公告栏",
	"Ellipsis":       "文本省略",
	"WaterMark":      "水印",
	"Footer":         "页脚",
	"ErrorBlock":     "错误占位",
	"Result":         "结果页",
	"ResultPage":     "整页结果",
	"Mask":           "遮罩",
	"Popup":          "弹出层",
	"CenterPopup":    "居中弹出层",
	"Toast":          "轻提示",
	"SwipeAction":    "滑动操作",
	"PullToRefresh":  "下拉刷新",
	"ImageViewer":    "图片查看器",
	"FloatingPanel":  "浮动面板",
	"FloatingBubble": "悬浮气泡",
	"InfiniteScroll": "无限滚动",
	"IndexBar":       "索引条",
	"CascadePicker":  "级联选择",
	"PasscodeInput":  "验证码输入",
	"NumberKeyboard": "数字键盘",
	"VirtualInput":   "虚拟输入",
	"ImageUploader":  "图片上传",
	"ScrollMask":     "滚动遮罩",
	"Swiper":         "滑动页",
	"PageIndicator":  "页码指示器",
	"Grid":           "栅格",
	"AutoCenter":     "自动居中",
	"SafeArea":       "安全区",
	"Space":          "间距",
	"Divider":        "分割线",
	"Loading":        "加载中",
	"SpinLoading":    "旋转加载",
	"DotLoading":     "点状加载",
}

// IsMyGoOnly 判断控件是否为 antd 没有对应类型的 MyGo 独有控件。
func IsMyGoOnly(name string) bool { return mygoOnly[name] }

// pageOverrides 片段 → 控件页名。key 为「分组名|片段标题」；
// 一个片段演示多个控件时展开为多页（各页共享同一 Code/View）。
// 未列出的片段归属到所在分组的 Name。
var pageOverrides = map[string][]string{
	// Typography
	// Divider（4 个片段同属一个控件）
	// 布局
	"布局|Space 间距容器": {"Space"},
	"布局|Flex 弹性布局":  {"Flex"},
	"布局|Grid 网格":    {"Grid"},
	"布局|分隔面板":       {"Split"},
	"布局|悬浮按钮":       {"FloatButton"},
	"布局|固钉":         {"Affix"},
	"布局|百分比与垂直分隔":   {"Split"},
	"布局|垂直分隔":       {"Split"},
	// 输入框
	"输入框|基础输入框":        {"TextInput"},
	"输入框|多行文本":         {"TextArea"},
	"输入框|搜索框与数字输入":     {"SearchInput", "NumberInput"},
	"输入框|尺寸与状态":        {"TextInput"},
	"输入框|日期与时间":        {"DateInput", "TimeInput"},
	"输入框|表单":           {"Form"},
	"输入框|自动补全":         {"Autocomplete"},
	"输入框|文本域三档尺寸":      {"TextArea"},
	"输入框|自动补全三档尺寸":     {"Autocomplete"},
	"输入框|提及三档尺寸":       {"Mentions"},
	"输入框|颜色选择":         {"ColorPicker"},
	"输入框|提及（Mentions）": {"Mentions"},
	// 选择控件
	"选择控件|复选框":         {"Checkbox"},
	"选择控件|单选组":         {"Radio"},
	"选择控件|开关":          {"Switch"},
	"选择控件|滑动条与评分":      {"Slider", "Rating"},
	"选择控件|分段控制器":       {"Segmented"},
	"选择控件|下拉选择":        {"Select"},
	"选择控件|开关按钮":        {"Toggle"},
	"选择控件|双滑块范围":       {"RangeSlider"},
	"选择控件|开关按钮组":       {"ToggleGroup"},
	"选择控件|Toggle 三档尺寸": {"Toggle"},
	"选择控件|按钮组三档尺寸":     {"ToggleGroup"},
	"选择控件|单个单选":        {"Radio"},
	"选择控件|竖向单选组":       {"Radio"},
	"选择控件|按钮组实底":       {"Radio"},
	// 表格（片段用 Sample.Page 声明页名，不再需要 override）
	// 数据展示
	"数据展示|标签":          {"Tag"},
	"数据展示|徽标":          {"Badge"},
	"数据展示|头像":          {"Avatar"},
	"数据展示|卡片":          {"Card"},
	"数据展示|空状态与结果页":     {"Empty", "Result"},
	"数据展示|骨架屏与统计数值":    {"Skeleton", "Statistic"},
	"数据展示|描述列表与时间轴":    {"Descriptions", "Timeline"},
	"数据展示|折叠面板":        {"Collapse"},
	"数据展示|列表":          {"List"},
	"数据展示|图片":          {"Image"},
	"数据展示|折叠块与电平条":     {"Meter"},
	"数据展示|锚点、瀑布流与边框流光": {"Anchor"},
	// 导航
	"导航|面包屑与页签": {"Breadcrumbs", "Tabs"},
	"导航|分页器":    {"Pagination"},
	"导航|侧栏导航":   {"Sidebar"},
	"导航|带图标的侧栏": {"Sidebar"},
	// 反馈
	"反馈|提示条":       {"Alert"},
	"反馈|模态对话框":     {"Modal"},
	"反馈|轻提示与通知":    {"Message"},
	"反馈|可交互进度条":    {"Progress"},
	"反馈|加载中":       {"Spinner"},
	"反馈|文字提示与气泡确认": {"Tooltip", "Popconfirm"},
	"反馈|水印、引导与通知":  {"Watermark", "Tour", "Notification"},
	"反馈|确认对话":      {"Confirm"},
	// 缺口控件
	"缺口控件|树形控件":     {"Tree"},
	"缺口控件|级联选择":     {"Cascader"},
	"缺口控件|级联选择三档尺寸": {"Cascader"},
	"缺口控件|上传":       {"Upload"},
	"缺口控件|穿梭框":      {"Transfer"},
	"缺口控件|走马灯与二维码":  {"Carousel", "QRCode"},
	"缺口控件|树形下拉三档尺寸": {"TreeSelect"},
	// 原生补充（无 antd 对应物）
	"原生补充|Toolbar 工具条":        {"Toolbar"},
	"原生补充|GridView 网格视图":      {"GridView"},
	"原生补充|Scroll 滚动容器":        {"Scroll"},
	"原生补充|RichText 富文本片段":     {"RichText"},
	"原生补充|SVGIcon 自定义图标":      {"SVGIcon"},
	"原生补充|大文本缓冲输入":            {"TextInputBuffer"},
	"原生补充|大文本缓冲三档尺寸":          {"TextInputBuffer"},
	"原生补充|大文本缓冲禁用":            {"TextInputBuffer"},
	"原生补充|日期范围三档尺寸":           {"DateRangeInput"},
	"原生补充|日期范围禁用":             {"DateRangeInput"},
	"原生补充|FindBar 查找栏":        {"FindBar"},
	"原生补充|Markdown 文档":        {"Markdown"},
	"原生补充|CodeEditor 代码编辑器":   {"CodeEditor"},
	"原生补充|ChartPlot 坐标图":      {"ChartPlot"},
	"原生补充|RichTextEditor 富文本": {"RichTextEditor"},
	"原生补充|RemoteImage 网络图片":   {"RemoteImage"},
	"输入框|取色块":                 {"ColorPicker"},
	"缺口控件|取色块三档尺寸":            {"ColorPicker"},
}

// pageSummary 控件页的一句话简介（对齐 antd 官网口吻；未列出的沿用分组 Summary）。
var pageSummary = map[string]string{
	// 通用
	"Title":       "提供 H1–H5 五级标题，字重与行高对齐 antd Typography。",
	"Paragraph":   "段落与文本组件：次要文字、删除线、加粗、下划线、标记、复制、省略（截断时悬停看全文）与链接。",
	"Code":        "行内代码与代码块样式，等宽字体展示。",
	"Button":      "按钮用于开始一个即时操作。五种类型 × danger × 三档尺寸，支持图标 / 形状 / 幽灵 / Loading / Block。",
	"Divider":     "分割线用于区隔内容，支持水平/垂直、实线/点线/虚线与带文字。",
	"Space":       "给一组子元素统一加间距，支持三档尺寸与纵向排列。",
	"Flex":        "弹性布局：主轴/交叉轴对齐、间距与换行。",
	"Grid":        "等宽网格布局，间距随密度缩放。",
	"Split":       "分割面板：左右 / 上下分栏，按像素或百分比分配，分隔条可拖拽（Split / SplitPercent / SplitVertical / SplitVerticalPercent）。",
	"FloatButton": "固定在窗口右下角的悬浮按钮，用于全局动作。",
	"Affix":       "固钉：把内容固定在滚动容器的顶部或底部。",
	"IDE 风格":      "紧凑密度下的 IDE 布局示例：侧栏 + 页签 + 代码区 + 状态栏。",
	// 数据录入
	"TextInput":    "输入框：前缀/后缀、密码、字数限制、清除与三档尺寸。",
	"TextArea":     "多行文本输入，可设行数与最大长度。",
	"SearchInput":  "搜索框：回车提交触发搜索；默认白底描边图标按钮，SearchEnterButton 可切主色实底。",
	"NumberInput":  "数字输入框：范围与步进约束；上下步进按钮常显、Tab 可达，三档尺寸外框完整。",
	"DateInput":    "日期选择框：可输入日期或从日历面板选择（antd DatePicker 风格）。",
	"TimeInput":    "时间选择：点击右侧时钟按钮打开 HH/MM 面板，也可按区域 12/24 小时制分段输入、↑↓ 步进。",
	"Form":         "表单：纵向标签 + 必填校验 + 帮助/错误文字。",
	"Autocomplete": "自动补全：保留键入内容并给出候选。",
	"ColorPicker":  "颜色选择器：色块展开面板 / 常驻面板。",
	"Mentions":     "提及：输入 @ 触发候选并插入；候选面板为 listbox，高亮项通过 active descendant 朗读。",
	"Link":         "超链接，主色文字。",
	"DecimalInput": "金额输入：字符串承载，避免浮点舍入。",
	"TokenField":   "标签输入：输入即成标签，附候选建议。",
	"EditableText": "原位编辑文本：点击文字或铅笔图标进入编辑，Enter 保存、Esc 取消。",
	"Calendar":     "日历：月历浏览与选择。",
	"Checkbox":     "复选框：8px 标签间距，标签文字可点击切换。",
	"Radio":        "单选组：互斥选择；另有单个单选、竖向单选组与按钮组实底示例。",
	"Switch":       "开关：44×22 轨道 + 18px 滑块，选中主色。",
	"Slider":       "滑动条：单端取值，主题化轨道与滑块。",
	"Rating":       "评分：星级选择，支持三档尺寸（15 / 20 / 25px），选中色对齐 antd。",
	"Segmented":    "分段控制器：一组互斥选项。",
	"Select":       "下拉选择：自绘触发器与 32px 选项面板，支持键盘导航。",
	"Toggle":       "开关按钮：保持按下的状态按钮。",
	"RangeSlider":  "双端滑动条：区间取值。",
	"ToggleGroup":  "开关按钮组：连体按钮，默认主色描边 + 主色文字（antd Radio.Button outline）；ToggleGroupSolid 可切换为实底。",
	// 数据展示
	"Tag":          "标签：7 色系语义色 + 可关闭。",
	"Badge":        "徽标：计数与红点，贴合在宿主右上角；另有状态徽标。",
	"Avatar":       "头像：姓名首字回退，支持图片。",
	"Card":         "卡片：头部 extra 与底部 actions，8px 圆角轻阴影。",
	"Empty":        "空状态：默认插画 + 描述 + 操作区。",
	"Result":       "结果页：success/info/warning/error 四态。",
	"Skeleton":     "骨架屏：内容加载前的占位。",
	"Statistic":    "统计数值：大字号 + 涨跌趋势色。",
	"Descriptions": "描述列表：键值成对展示，支持多列与外框。",
	"Timeline":     "时间轴：节点色（蓝/绿/红/灰）+ 标题描述，支持末尾待办节点。",
	"Collapse":     "折叠面板：头部点击展开/收起，支持手风琴。",
	"List":         "列表：虚拟滚动 + 行分隔线 + 选中/多选。",
	"Image":        "图片：可指定宽度，点击放大预览。",
	"Collapsible":  "折叠块：单项展开/收起，带原生动画。",
	"Accordion":    "每项独立展开的折叠组（antd Collapse 但各项互不影响）。",
	"Meter":        "电平条：按阈值变色（正常/警告/危险）；MeterLabel 提供朗读名，示例同时用文字给出等级与数值。",
	"Anchor":       "锚点目录：高亮当前项，点击后由调用方滚动定位。",
	"Masonry":      "瀑布流：条目按列轮流分配（第 i 项进第 i % 列），顶部对齐。",
	"BorderBeam":   "边框流光：主题色渐变描边。",
	"Table":        "表格：列定义、表头排序（第三次点击取消，TableOnSortClear）、行多选、TableExpandable 树形展开、空态与限高滚动。",
	// 导航
	"Breadcrumbs": "面包屑：指示当前页面在层级结构中的位置。",
	"Tabs":        "页签：32px 间距 + 主色下划线，支持卡片式（card）样式。",
	"Dropdown":    "下拉菜单：声明式菜单项、分隔线与危险项。",
	"Pagination":  "分页器：32×32 页码、翻页箭头、省略号悬停跳页、总数文案与每页条数。",
	"Steps":       "步骤条：完成 / 进行 / 等待 / 错误四态，标题在图标右侧，支持详情、竖向、点状与进度。",
	"Sidebar":     "侧栏导航：分区 + 条目 + 选中态，键盘可导航。",
	// 反馈
	"Alert":        "提示条：info/success/warning/error 四级别，可关闭。",
	"Modal":        "对话框：打开时缩放淡入，头部/内容/底部操作区。",
	"Message":      "轻提示：顶部居中短暂出现的全局消息，带语义色图标。",
	"Progress":     "进度条：线形 8px 条高 + 百分比文字。",
	"Spinner":      "加载中：指示器 + 提示文字，可容器内居中。",
	"Tooltip":      "文字提示：悬停显示反色气泡，长文默认自动换行。",
	"Popconfirm":   "气泡确认：点击触发器弹出确认/取消。",
	"Drawer":       "抽屉：右侧滑入面板，带遮罩与标题栏。",
	"Popover":      "气泡卡片：点击锚点弹出任意内容。",
	"ContextMenu":  "右键菜单：右键/菜单键触发。",
	"Watermark":    "水印：半透明文字平铺，不拦截输入。",
	"Tour":         "引导：右下角步骤卡片漫游。",
	"Notification": "通知：右上角卡片，标题 + 描述 + 关闭。",
	"Confirm":      "确认对话框：标题 + 可选说明，确定 / 取消回调（antd Modal.confirm 风格）。",
	// 缺口控件
	"Tree":       "树形控件：声明式节点树 + 展开状态；节点可键盘导航并暴露 aria-selected。",
	"Cascader":   "级联选择：逐级下钻、叶子写回路径，支持尺寸 / AllowClear / 键盘导航。",
	"TreeSelect": "树形下拉：下拉面板内嵌树，父分支可选中、点箭头仅展开，支持尺寸 / AllowClear。",
	"Upload":     "上传：拖放区 + 系统文件对话框 + 可移除列表，支持条状/图片卡片、进度与错误状态、禁用。",
	"Transfer":   "穿梭框：双栏 + 方框复选 + 箭头移动，头部全选/反选、搜索、行级 Disabled。",
	"Carousel":   "走马灯：箭头、当前点 24px、自动播放进度与 hover 暂停。",
	"QRCode":     "二维码：默认深色码配浅色底，支持尺寸、过期/已扫描/加载中状态、自定义配色与无边框。",
	// 原生补充（无 antd 对应物）
	"Toolbar":          "工具条：横向容器，内置按钮悬停高亮；当前不提供溢出收纳（MyGo 原生）。",
	"GridView":         "网格视图：等宽网格 + 虚拟滚动（antd 无此组件）。",
	"Scroll":           "滚动容器：纵向 / 双向 / 横向（antd 靠 CSS overflow，无此组件）。",
	"DiffView":         "差异视图：左右对照两段文本，按行高亮新增 / 删除（无 antd 对应物）。",
	"BackButton":       "路由前进 / 后退：配合 ui.Router 的历史栈（无 antd 对应物）。",
	"Theme":            "主题与本地化：局部主题、高对比（含焦点环）、跟随系统、预设色、焦点环与反色文字、Locale 文案替换。",
	"RichText":         "富文本片段：多段不同字重 / 颜色的行内文本（antd 用 Typography 嵌套实现）。",
	"SVGIcon":          "自定义图标：渲染调用方解析的 *ui.SVG（内置图标请用 Icon）。",
	"TextInputBuffer":  "大文本缓冲输入：绑定 *ui.TextBuffer 的单行 / 多行输入（antd 无此变体）。",
	"FindBar":          "查找栏：编辑器查找 / 上一个 / 下一个 / 匹配计数（antd 无此组件）。",
	"CheckboxGroup":    "复选组：总复选框控制一组复选框。",
	"Markdown":         "Markdown 渲染：标题、列表、行内代码与链接。",
	"CodeEditor":       "代码编辑器：语法高亮、行号，可编辑与只读浏览。",
	"ChartPlot":        "坐标图：轴刻度 + 绘图区，自绘数据标记。",
	"RichTextEditor":   "富文本编辑器：可编辑段落与加粗（含只读浏览）。",
	"RemoteImage":      "网络图片：占位图加载完成后淡入。",
	"DateRangeInput":   "日期范围输入：MyGo 1.0 原生 DateRangeInput，单框 + 双月范围日历。",
	"RangeCalendar":    "范围日历：常驻月历选择起止区间，可并排显示 1–3 个月。",
	"OneTimeCodeInput": "一次性验证码输入：等宽方格、分组、字母数字、掩码与完成/提交回调。",
	"ShortcutRecorder": "快捷键录制：按下组合键即写入信号，支持校验与录制状态回调。",
	"PreviewCard":      "悬停预览卡片：延迟弹出可交互的内容预览，支持受控开关与方位设置。",
}

// pageKey 生成片段在 override 表里的 key。
func pageKey(group, title string) string {
	return group + "|" + title
}

// OverrideKeys 返回 pageOverrides 的全部 key（测试用于发现失效映射）。
func OverrideKeys() []string {
	out := make([]string, 0, len(pageOverrides))
	for k := range pageOverrides {
		out = append(out, k)
	}
	return out
}

// Pages 把注册表展开为「每控件一页」：同控件的片段聚合为一页，
// 一个片段演示多个控件时按 override 展开为多页（共享同一 Code/View）。
// 顺序按 CategoryOrder 与注册顺序；同页名的片段合并。
func Pages() []ControlPage {
	index := map[string]int{}
	out := make([]ControlPage, 0, 128)
	add := func(p ControlPage) {
		if i, ok := index[p.Name]; ok {
			out[i].Samples = append(out[i].Samples, p.Samples...)
			return
		}
		index[p.Name] = len(out)
		out = append(out, p)
	}
	for _, cat := range CategoryOrder {
		for _, d := range registry {
			if d.Category != cat {
				continue
			}
			for _, s := range d.Samples {
				// 目标页优先取 Sample.Page（声明式，推荐）；
				// 旧式多控件片段仍可用 pageOverrides 按「分组|标题」映射。
				names := []string{d.Name}
				if s.Page != "" {
					names = []string{s.Page}
				} else if over, ok := pageOverrides[pageKey(d.Name, s.Title)]; ok && len(over) > 0 {
					names = over
				}
				for _, name := range names {
					summary := d.Summary
					if s, ok := pageSummary[name]; ok {
						summary = s
					}
					category := d.Category
					if cat, ok := pageCategory[name]; ok {
						category = cat
					}
					add(ControlPage{
						Name:     name,
						Category: category,
						Package:  d.Package,
						Summary:  summary,
						Samples:  []Sample{s},
					})
				}
			}
		}
	}
	// 每页内排序：显式声明 Page 的专属示例排在前，经 pageOverrides 展开过来的
	// 多控件组合片段排在后——否则「搜索框 + 数字输入」这类片段会在 NumberInput 页
	// 占据首位，页面首屏看不到本页控件的主要形态。
	for i := range out {
		name := out[i].Name
		sort.SliceStable(out[i].Samples, func(a, b int) bool {
			sa, sb := out[i].Samples[a], out[i].Samples[b]
			return sa.Page == name && sb.Page != name
		})
	}
	return out
}

// FragmentCount 返回去重后的示例片段总数（一个片段演示多个控件只计一次）。
func FragmentCount() int {
	n := 0
	for _, d := range registry {
		n += len(d.Samples)
	}
	return n
}

// MatchPage 判断控件页是否命中搜索词（控件名/中文名/简介/分类，大小写不敏感）。
func MatchPage(p ControlPage, query string) bool {
	q := strings.TrimSpace(strings.ToLower(query))
	if q == "" {
		return true
	}
	return strings.Contains(strings.ToLower(p.Name), q) ||
		strings.Contains(string(p.Category), q) ||
		strings.Contains(PageZh(p.Name), q) ||
		strings.Contains(strings.ToLower(p.Summary), q)
}
