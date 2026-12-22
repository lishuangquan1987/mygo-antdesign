package antmobile

import "sync/atomic"

// Locale 收集所有移动端控件的默认文案（antd-mobile ConfigProvider locale 的
// 轻量等价物）。字段值可含 fmt 占位符。默认文案为简体中文，经 SetLocale
// 整体替换：
//
//	l := DefaultLocale()
//	l.Ok, l.Cancel = "OK", "Cancel"
//	SetLocale(l)
//
// 本类型只增字段，不改名、不改类型。
type Locale struct {
	// Ok / Cancel 确认类控件（Dialog / Picker / Popup）按钮文字。
	Ok, Cancel string
	// Close 关闭按钮朗读名（Dialog / Popup / Toast 等的 ×）。
	Close string
	// ConfirmPicker Picker 弹层的确定按钮（antd-mobile locale「确定」，
	// 与 Ok 分开便于单独定制）。
	ConfirmPicker string
	// Empty 空状态默认描述（Empty 组件「暂无数据」）。
	Empty string
	// Clear 清除按钮朗读名（Input allowClear / SearchBar 清除）。
	Clear string
	// NavBarBack NavBar 返回箭头按钮未配置 NavBarBackText 时的默认朗读名。
	NavBarBack string
	// ImageUploaderUploading 图片上传中遮罩文案（antd locale.ImageUploader.uploading）。
	ImageUploaderUploading string
	// ImageUploaderAdd / ImageUploaderDelete 图片上传器添加、移除按钮的朗读名。
	ImageUploaderAdd    string
	ImageUploaderDelete string
	// CascaderPlaceholder CascaderView 未选择层的页签占位（「请选择」）。
	CascaderPlaceholder string
	// Search 搜索框占位（SearchBar placeholder）。
	Search string
	// CancelSearch SearchBar 的取消按钮文字。
	CancelSearch string
	// InfiniteScroll 的三态文案与重试按钮。
	InfLoading string
	InfNoMore  string
	InfFailed  string
	InfRetry   string
	// PullToRefresh 各状态文案。当前 MyGo PullToRefresh 只向组件暴露
	// refreshing 布尔状态：仅 PullLoading 在刷新中显示；PullDown / PullRelease
	// / PullDone 是保留的兼容字段（预留下拉 / 松手 / 完成阶段），暂不生效。
	PullDown    string // 下拉（未达阈值）——预留，暂不生效
	PullRelease string // 松手即刷新——预留，暂不生效
	PullLoading string // 刷新中（已接入）
	PullDone    string // 刷新完成——预留，暂不生效
	// ToastDefaultOk 预留的 Toast 默认确认按钮文案；当前 Toast 没有默认操作
	// 按钮（Action 由调用方显式添加），本字段暂不生效（保留兼容）。
	ToastDefaultOk string
	// ErrorBlock / Result 各状态默认标题与描述。
	ErrorDefaultTitle, ErrorDefaultDesc           string
	ErrorDisconnectedTitle, ErrorDisconnectedDesc string
	ErrorEmptyTitle, ErrorEmptyDesc               string
	ErrorBusyTitle, ErrorBusyDesc                 string
	// SelectAll 预留的 CheckList 全选文案；当前 CheckList 没有全选入口，
	// 本字段暂不生效（保留兼容）。
	SelectAll string
	// Stepper 减 / 加按钮朗读名。
	StepDown, StepUp string
	// Switch 开关朗读名。
	SwitchOn, SwitchOff string
	// RatingStarsFormat 星标朗读名格式（fmt：%d = 星数）；Rate / RateFloat
	// 未显式传 RateAriaLabel 时用作默认无障碍名（如「5 星」）。
	RatingStarsFormat string
	// ImagePreview 页码格式（fmt：%d/%d = 当前/总数）。
	ImagePreviewPageFormat string
	// PageIndicator 读屏页码格式（fmt：%d / %d = 当前页 / 总页数）。
	PageIndicatorFormat string
	// LineChart 无障碍默认文案。LineChartAria 是绘图区默认朗读名；
	// LineChartPointFormat 为点描述格式（%s=标签, %s=数值, %s=单位后缀），
	// LineChartZeroCountFormat 为 Count==0 时在点描述后再套的格式（%s=点描述），
	// LineChartSelectedFormat 为有选中点时概览与该点描述的拼接格式（%s=概览, %s=点描述）。
	LineChartAria            string
	LineChartPointFormat     string
	LineChartZeroCountFormat string
	LineChartSelectedFormat  string
	// PickerView / DatePicker 滚轮列朗读名（年 / 月 / 日）。
	WheelYear, WheelMonth, WheelDay string
	// NumberKeyboard 键盘按钮朗读名。KeyboardDelete 已接入删除键；
	// KeyboardConfirm 预留作确认键默认文案——确认键仅在显式传
	// NumberKeyboardConfirmText 时渲染，本字段暂不生效（保留兼容）。
	KeyboardDelete, KeyboardConfirm string
	// NoticeBar 展开收起。
	NoticeExpand, NoticeCollapse string
	// Collapse 展开收起朗读名（Collapse 标题行 Description 动态读取）。
	CollapseExpand, CollapseFold string
	// Calendar 月视图：月标题 time.Format 布局、上下月 / 上下年朗读名、周标题（周日起始 7 项）。
	CalendarMonthFormat string
	CalendarPrevMonth   string
	CalendarNextMonth   string
	CalendarPrevYear    string
	CalendarNextYear    string
	CalendarWeekdays    []string
	// CalendarPickerView / CalendarPicker 文案（对齐 antd-mobile locale.Calendar）。
	CalendarTitle       string
	CalendarConfirm     string
	CalendarStart       string
	CalendarEnd         string
	CalendarStartAndEnd string
	CalendarToday       string
}

// DefaultLocale 返回简体中文默认文案（真源；控件代码经 installedLocale()
// 取用，不得内嵌文案字面量；自定义 Locale 漏填字段时用 locOr 回退到这里）。
// 自定义 Locale 建议从 DefaultLocale() 出发按需修改，避免漏字段。
func DefaultLocale() *Locale {
	return &Locale{
		Ok:                       "确定",
		Cancel:                   "取消",
		Close:                    "关闭",
		ConfirmPicker:            "确定",
		Empty:                    "暂无数据",
		Clear:                    "清除",
		NavBarBack:               "返回",
		ImageUploaderUploading:   "上传中...",
		ImageUploaderAdd:         "添加图片",
		ImageUploaderDelete:      "删除图片",
		CascaderPlaceholder:      "请选择",
		Search:                   "搜索",
		CancelSearch:             "取消",
		InfLoading:               "加载中",
		InfNoMore:                "没有更多了",
		InfFailed:                "加载失败",
		InfRetry:                 "重新加载",
		PullDown:                 "下拉刷新",
		PullRelease:              "松手立即刷新",
		PullLoading:              "加载中...",
		PullDone:                 "刷新成功",
		ToastDefaultOk:           "确定",
		ErrorDefaultTitle:        "页面遇到一些小问题",
		ErrorDefaultDesc:         "待会来试试",
		ErrorDisconnectedTitle:   "网络有点忙",
		ErrorDisconnectedDesc:    "动动手指帮忙修复",
		ErrorEmptyTitle:          "没有找到你需要的东西",
		ErrorEmptyDesc:           "找找其他的吧",
		ErrorBusyTitle:           "前方拥堵",
		ErrorBusyDesc:            "刷新试试",
		SelectAll:                "全选",
		StepDown:                 "减少",
		StepUp:                   "增加",
		SwitchOn:                 "已开启",
		SwitchOff:                "已关闭",
		RatingStarsFormat:        "%d 星",
		ImagePreviewPageFormat:   "%d/%d",
		PageIndicatorFormat:      "第 %d / %d 页",
		LineChartAria:            "折线图",
		LineChartPointFormat:     "%s：%s%s",
		LineChartZeroCountFormat: "%s（0）",
		LineChartSelectedFormat:  "%s，已选 %s",
		WheelYear:                "年",
		WheelMonth:               "月",
		WheelDay:                 "日",
		KeyboardDelete:           "删除",
		KeyboardConfirm:          "确定",
		NoticeExpand:             "展开",
		NoticeCollapse:           "收起",
		CollapseExpand:           "展开",
		CollapseFold:             "收起",
		CalendarMonthFormat:      "2006年1月",
		CalendarPrevMonth:        "上个月",
		CalendarNextMonth:        "下个月",
		CalendarPrevYear:         "上一年",
		CalendarNextYear:         "下一年",
		CalendarWeekdays:         []string{"日", "一", "二", "三", "四", "五", "六"},
		CalendarTitle:            "日期选择",
		CalendarConfirm:          "确认",
		CalendarStart:            "开始",
		CalendarEnd:              "结束",
		CalendarStartAndEnd:      "开始/结束",
		CalendarToday:            "今日",
	}
}

var localeValue atomic.Pointer[Locale]

func init() { localeValue.Store(cloneLocale(DefaultLocale())) }

// cloneLocale 深拷贝 Locale（结构体与 CalendarWeekdays 切片），确保调用方
// 持有的 *Locale 与包内已安装 / 返回的副本互不别名。
func cloneLocale(l *Locale) *Locale {
	if l == nil {
		return nil
	}
	c := *l
	if l.CalendarWeekdays != nil {
		c.CalendarWeekdays = append([]string(nil), l.CalendarWeekdays...)
	}
	return &c
}

// installedLocale 返回包内私有文案副本（已由 SetLocale 深拷贝，不对外泄露，
// 控件内部只读）；仅用于内部读取，避免每次构建分配副本。
func installedLocale() *Locale {
	if l := localeValue.Load(); l != nil {
		return l
	}
	return DefaultLocale()
}

// locOr 返回当前 Locale 的一条文案，自定义 Locale 漏填（空串）时回退默认
// 文案，保证可见文案 / 朗读名不为空。用法：locOr(loc().X, DefaultLocale().X)。
func locOr(cur, def string) string {
	if cur != "" {
		return cur
	}
	return def
}

// SetLocale 整体替换默认文案（传入 nil 视为恢复默认）。与 ant 包一致：
// 全局生效，应在构建根视图前设置。传入的 *Locale 会被深拷贝（含
// CalendarWeekdays 切片）：调用方之后修改自己的对象不会影响已安装文案。
func SetLocale(l *Locale) {
	if l == nil {
		l = DefaultLocale()
	}
	localeValue.Store(cloneLocale(l))
}

// CurrentLocale 返回当前文案的副本（深拷贝结构体与 CalendarWeekdays）。
// 修改返回值不会影响全局文案；要替换请再次调用 SetLocale。
func CurrentLocale() *Locale {
	l := localeValue.Load()
	if l == nil {
		return DefaultLocale()
	}
	return cloneLocale(l)
}
