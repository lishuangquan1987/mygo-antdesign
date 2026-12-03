// Package select 提供选择类控件的示例。
package selectdemo

import (
	_ "embed"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
	"github.com/lishuangquan1987/mygo-antdesign/internal"
	samples "github.com/lishuangquan1987/mygo-antdesign/samples"
)

//go:embed demo.go
var demoSrc string

// Demo 返回选择类控件的示例集合。
func Demo() samples.WidgetDemo {
	return samples.WidgetDemo{
		Name:     "选择控件",
		Package:  "ant",
		Category: samples.CatInput,
		Summary:  "Checkbox / Radio / Switch / Slider / Rate / Segmented / Select / Combobox：选中色随品牌色。",
		Samples: []samples.Sample{
			{
				Title:       "复选框",
				Description: "Checkbox 与三态全选框（全选 / 半选 / 未选）。",
				Code:        samples.Extract(demoSrc, "checkbox"),
				View:        CheckboxDemo,
			},
			{
				Title:       "单选组",
				Description: "RadioGroup 内一组 Radio，选中值受控。",
				Code:        samples.Extract(demoSrc, "radio"),
				View:        RadioDemo,
			},
			{
				Title:       "开关",
				Description: "Switch 无文字开关与带文字开关。",
				Code:        samples.Extract(demoSrc, "switch"),
				View:        SwitchDemo,
			},
			{
				Title:       "滑动条与评分",
				Description: "Slider 数值滑轨、Rate 星级评分。",
				Code:        samples.Extract(demoSrc, "slider"),
				View:        SliderDemo,
			},
			{
				Title:       "分段控制器",
				Description: "Segmented 切换互斥选项。",
				Code:        samples.Extract(demoSrc, "segmented"),
				View:        SegmentedDemo,
			},
			{
				Title:       "下拉选择",
				Description: "Select 下拉单选与 Combobox 输入过滤。",
				Code:        samples.Extract(demoSrc, "selectdemo"),
				View:        SelectDemo,
			},
			{
				Title:       "多选与可搜索",
				Description: "多选标签，可键入关键字过滤候选。",
				Code:        samples.Extract(demoSrc, "selectadvanced"),
				View:        SelectAdvancedDemo,
				Page:        "Select",
			},
			{
				Title:       "开关按钮",
				Description: "Toggle 保持按下的按钮，适合编辑器工具条。",
				Code:        samples.Extract(demoSrc, "toggle"),
				View:        ToggleDemo,
			},
			{
				Title:       "双滑块范围",
				Description: "RangeSliderDouble 用两个滑块选择区间。",
				Code:        samples.Extract(demoSrc, "rangedouble"),
				View:        RangeDoubleDemo,
			},
			{
				Title:       "开关按钮组",
				Description: "ToggleGroup 将多个 Toggle 组合为单选按钮组。",
				Code:        samples.Extract(demoSrc, "togglegroup"),
				View:        ToggleGroupDemo,
			},
			{
				Title:       "按钮式单选",
				Description: "ToggleGroup 等价 antd Radio.Button 组：连体按钮，选中项主色描边与文字。",
				Code:        samples.Extract(demoSrc, "radiobutton"),
				View:        RadioButtonDemo,
				Page:        "Radio",
			},
			{
				Title:       "禁用状态",
				Description: "单选组、开关、滑动条、评分与分段控制器的禁用形态。",
				Code:        samples.Extract(demoSrc, "disabled"),
				View:        DisabledDemo,
				Page:        "Radio",
			},
			{
				Title:       "复选框禁用",
				Description: "勾选与未勾选两种禁用形态并存。",
				Code:        samples.Extract(demoSrc, "checkboxdisabled"),
				View:        CheckboxDisabledDemo,
				Page:        "Checkbox",
			},
			{
				Title:       "开关禁用",
				Description: "开启与关闭两态的禁用开关。",
				Code:        samples.Extract(demoSrc, "switchdisabled"),
				View:        SwitchDisabledDemo,
				Page:        "Switch",
			},
			{
				Title:       "开关加载中",
				Description: "ControlLoading 在切换请求期间显示加载指示，期间不可切换。",
				Code:        samples.Extract(demoSrc, "switchloading"),
				View:        SwitchLoadingDemo,
				Page:        "Switch",
			},
			{
				Title:       "滑块刻度",
				Description: "SliderMarks 在滑轨下方标出分档刻度。",
				Code:        samples.Extract(demoSrc, "slidermarks"),
				View:        SliderMarksDemo,
				Page:        "Slider",
			},
			{
				Title:       "滑轨禁用",
				Description: "禁用的滑动条与星级评分，保持当前值不可调。",
				Code:        samples.Extract(demoSrc, "sliderdisabled"),
				View:        SliderDisabledDemo,
				Page:        "Slider",
			},
			{
				Title:       "分段禁用",
				Description: "整组禁用的分段控制器，选中项保持可见。",
				Code:        samples.Extract(demoSrc, "segmenteddisabled"),
				View:        SegmentedDisabledDemo,
				Page:        "Segmented",
			},
			{
				Title:       "下拉禁用",
				Description: "禁用的下拉选择与可输入筛选框。",
				Code:        samples.Extract(demoSrc, "selectdisabled"),
				View:        SelectDisabledDemo,
				Page:        "Select",
			},
			{
				Title:       "复选框分组（全选）",
				Description: "CheckboxGroup：一个三态主框控制下方一组 Checkbox（antd Checkbox.Group 的「全选」用法）。",
				Code:        samples.Extract(demoSrc, "checkboxgroup"),
				View:        CheckboxGroupDemo,
				Page:        "CheckboxGroup",
			},
			{
				Title:       "提及候选",
				Description: "Mentions 输入 @ 弹出候选，ControlPlaceholder 定制占位文字。",
				Code:        samples.Extract(demoSrc, "mentionsopts"),
				View:        MentionsOptsDemo,
				Page:        "Mentions",
			},
			{
				Title:       "多选禁用",
				Description: "SelectMulti 禁用后保留已选标签但不可改。",
				Code:        samples.Extract(demoSrc, "multidisabled"),
				View:        MultiDisabledDemo,
				Page:        "Select",
			},
			{
				Title:       "自动补全建议",
				Description: "AutoComplete 保留输入并给出候选。",
				Code:        samples.Extract(demoSrc, "autosuggest"),
				View:        AutoSuggestDemo,
				Page:        "AutoComplete",
			},
			{
				Title:       "搜索过滤",
				Description: "SelectSearch 键入关键字过滤候选。",
				Code:        samples.Extract(demoSrc, "selectsearch2"),
				View:        SelectSearchDemo2,
				Page:        "Select",
			},
			{
				Title:       "开关带文字",
				Description: "SwitchWithLabel 带文案开关，禁用保持状态。",
				Code:        samples.Extract(demoSrc, "switchlabel"),
				View:        SwitchLabelDemo,
				Page:        "Switch",
			},
			{
				Title:       "轨道文字与尺寸",
				Description: "SwitchCheckedChildren / SwitchUncheckedChildren 在轨道内显示文字；ControlSize(Small) 为小号开关（28×16）。",
				Code:        samples.Extract(demoSrc, "switchchildren"),
				View:        SwitchChildrenDemo,
				Page:        "Switch",
			},
			{
				Title:       "范围滑动",
				Description: "RangeSlider 双端滑动选择区间。",
				Code:        samples.Extract(demoSrc, "rangeslider"),
				View:        RangeSliderDemo2,
				Page:        "RangeSlider",
			},
			{
				Title:       "六星评分",
				Description: "Rate 最大分值可配置。",
				Code:        samples.Extract(demoSrc, "ratesix"),
				View:        RateSixDemo,
				Page:        "Rate",
			},
			{
				Title:       "四段控制",
				Description: "Segmented 四段选项切换。",
				Code:        samples.Extract(demoSrc, "segmented4"),
				View:        Segmented4Demo,
				Page:        "Segmented",
			},
			{
				Title:       "半选复选框",
				Description: "CheckboxIndeterminate 展示半选（indeterminate）形态。",
				Code:        samples.Extract(demoSrc, "checkboxmixed"),
				View:        CheckboxMixedDemo,
				Page:        "Checkbox",
			},
			{
				Title:       "自定义候选",
				Description: "Combobox 候选来自业务数据。",
				Code:        samples.Extract(demoSrc, "comboboxcustom"),
				View:        ComboboxCustomDemo,
				Page:        "Select",
			},
			{
				Title:       "下拉尺寸",
				Description: "ControlSize 三档：小 / 中 / 大。",
				Code:        samples.Extract(demoSrc, "selectsize"),
				View:        SelectSizeDemo,
				Page:        "Select",
			},
			{
				Title:       "多选尺寸",
				Description: "多选下拉同样支持尺寸档。",
				Code:        samples.Extract(demoSrc, "multisize"),
				View:        MultiSizeDemo,
				Page:        "Select",
			},
			{
				Title:       "分段尺寸",
				Description: "Segmented 按尺寸档缩放高度与字号。",
				Code:        samples.Extract(demoSrc, "segsize"),
				View:        SegSizeDemo,
				Page:        "Segmented",
			},
			{
				Title:       "校验失败",
				Description: "ControlInvalid 让下拉描边变红，配合错误提示。",
				Code:        samples.Extract(demoSrc, "selectinvalid"),
				View:        SelectInvalidDemo,
				Page:        "Select",
			},
			{
				Title:       "多选上限",
				Description: "ControlMaxCount 限定最多选两项，超出不再接受。",
				Code:        samples.Extract(demoSrc, "maxcount"),
				View:        MaxCountDemo,
				Page:        "Select",
			},
			{
				Title:       "分组选项",
				Description: "SelectGrouped 按「常用 / 其他」分组展示候选。",
				Code:        samples.Extract(demoSrc, "selectgroup"),
				View:        SelectGroupDemo,
				Page:        "Select",
			},
			{
				Title:       "可清除下拉",
				Description: "ControlAllowClear 一键清空已选值。",
				Code:        samples.Extract(demoSrc, "selectclear"),
				View:        SelectClearDemo,
				Page:        "Select",
			},
			{
				Title:       "分组加可清除",
				Description: "SelectGrouped 配 ControlAllowClear：分组候选 + 一键清空。",
				Code:        samples.Extract(demoSrc, "selectgroupclear"),
				View:        SelectGroupClearDemo,
				Page:        "Select",
			},
		},
	}
}

// sample:checkbox
func CheckboxDemo(c *ui.Context) {
	col := ui.Column(c).Gap(6)
	// 初始即展示三种状态：选中（协议）、禁用选中（隐私政策）、半选（全选）。
	agree := ui.Local(col, "ant.sample.select.agree", func() bool { return true })
	all := ui.Local(col, "ant.sample.select.all", func() ui.CheckState { return ui.CheckMixed })
	col.Children(func() {
		ant.Checkbox(c, agree, "同意用户协议")
		ant.Checkbox(c, agree, "同意隐私政策", ant.ControlDisabled(true))
		ant.CheckboxIndeterminate(c, all, "全选（三态）")
	})
}

// /sample

// sample:radio
func RadioDemo(c *ui.Context) {
	col := ui.Column(c)
	size := ui.Local(col, "ant.sample.select.size", func() string { return "middle" })
	col.Children(func() {
		ant.RadioGroup(c, func() {
			ant.Radio(c, size, "small", "小")
			ant.Radio(c, size, "middle", "中")
			ant.Radio(c, size, "large", "大")
		})
	})
}

// /sample

// sample:switch
func SwitchDemo(c *ui.Context) {
	row := ui.Row(c).Gap(16).AlignItems(ui.Center)
	// 两个开关各自独立状态：第一个初始开启，演示页一眼能同时看到
	// 开启（主色轨道）与关闭（灰轨道）两态。
	on := ui.Local(row, "ant.sample.switch.on", func() bool { return true })
	save := ui.Local(row, "ant.sample.switch.save", func() bool { return false })
	row.Children(func() {
		ant.Switch(c, on)
		ant.SwitchWithLabel(c, save, "自动保存")
	})
}

// /sample

// sample:slider
func SliderDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(12)
	vol := ui.Local(col, "ant.sample.slider.vol", func() float64 { return 30 })
	score := ui.Local(col, "ant.sample.slider.score", func() int { return 3 })
	col.Children(func() {
		ant.Slider(c, vol, 0, 100).FillWidth()
		ant.Rate(c, score, 5)
	})
}

// /sample

// sample:segmented
func SegmentedDemo(c *ui.Context) {
	row := ui.Row(c)
	tab := ui.Local(row, "ant.sample.segmented.tab", func() int { return 0 })
	row.Children(func() {
		ant.Segmented(c, tab, []string{"全部", "进行中", "已完成"})
	})
}

// /sample

// sample:selectdemo
func SelectDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(8)
	city := ui.Local(col, "ant.sample.select.city", func() string { return "上海" })
	cmd := ui.Local(col, "ant.sample.select.cmd", func() string { return "" })
	col.Children(func() {
		ant.Select(c, city, []string{"北京", "上海", "广州", "深圳"}, ant.OnChange(func() {}))
		ant.Combobox(c, cmd, []string{"重启服务", "重启网关", "重启集群"},
			ant.ControlPlaceholder("输入或选择命令"), ant.OnChange(func() {}))
	})
}

// /sample

// sample:selectadvanced
func SelectAdvancedDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(3))
	cities := []string{"北京", "上海", "广州", "深圳", "杭州"}
	tags := ui.Local(col, "ant.sample.select.tags", func() []string { return []string{"北京", "上海"} })
	city := ui.Local(col, "ant.sample.select.search", func() string { return "" })
	col.Children(func() {
		ant.SelectMulti(c, tags, cities, ant.OnChange(func() {}))
		ant.SelectSearch(c, city, cities, ant.OnChange(func() {}))
	})
}

// /sample

// sample:toggle
func ToggleDemo(c *ui.Context) {
	// 不 FillWidth：预览宿主会把内容宽度居中，与同页其它示例一致。
	host := ui.Column(c).Gap(c.Theme().Space(2))
	// 加粗初始按下：演示「保持按下」的选中态（antd Toggle 默认按下为浅灰底）。
	bold := ui.Local(host, "ant.sample.select.bold", func() bool { return true })
	italic := ui.Local(host, "ant.sample.select.italic", func() bool { return false })
	host.Children(func() {
		row := ui.Row(c).Gap(c.Theme().Space(2)).AlignItems(ui.Center)
		row.Children(func() {
			ant.Toggle(c, bold, "B")
			ant.Toggle(c, italic, "I")
		})
	})
}

// /sample

// sample:rangedouble
func RangeDoubleDemo(c *ui.Context) {
	host := ui.Column(c).FillWidth().Gap(c.Theme().Space(2))
	lo := ui.Local(host, "ant.sample.select.rangelo", func() float64 { return 20 })
	hi := ui.Local(host, "ant.sample.select.rangehi", func() float64 { return 80 })
	host.Children(func() {
		ant.RangeSlider(c, lo, hi, ant.NumberRange(0, 100))
		ant.Paragraph(c, "双滑块范围选择", ant.Secondary())
	})
}

// /sample

// sample:togglegroup
func ToggleGroupDemo(c *ui.Context) {
	host := ui.Column(c).Gap(c.Theme().Space(2))
	align := ui.Local(host, "ant.sample.select.togglegroup", func() int { return 0 })
	host.Children(func() {
		ant.ToggleGroup(c, align, []string{"左", "中", "右"})
	})
}

// /sample

// sample:radiobutton
func RadioButtonDemo(c *ui.Context) {
	col := ui.Column(c).Gap(c.Theme().Space(3))
	pick := ui.Local(col, "ant.sample.select.rdbtn", func() int { return 1 })
	col.Children(func() {
		ant.ToggleGroup(c, pick, []string{"日", "周", "月"})
	})
}

// /sample

// sample:disabled
func DisabledDemo(c *ui.Context) {
	col := ui.Column(c).Gap(8)
	pick := ui.Local(col, "ant.sample.select.dis.pick", func() string { return "A" })
	// 禁用组用独立选中值：与启用组共用一个 Local 时，选中 "A" 会让
	// 「禁用选中」这一项永远处于未选态，示例就看不到「禁用 + 选中」外观。
	pickDis := ui.Local(col, "ant.sample.select.dis.pickdis", func() string { return "C" })
	col.Children(func() {
		ant.RadioGroup(c, func() {
			ant.Radio(c, pick, "A", "正常选项")
		})
		ant.RadioGroup(c, func() {
			ant.Radio(c, pickDis, "C", "禁用选中", ant.ControlDisabled(true))
			ant.Radio(c, pickDis, "D", "禁用未选", ant.ControlDisabled(true))
		})
	})
}

// /sample

// sample:switchdisabled
func SwitchDisabledDemo(c *ui.Context) {
	row := ui.Row(c).Gap(16).AlignItems(ui.Center)
	on := ui.Local(row, "ant.sample.select.dis.on", func() bool { return true })
	off := ui.Local(row, "ant.sample.select.dis.off", func() bool { return false })
	row.Children(func() {
		ant.Switch(c, on, ant.ControlDisabled(true))
		ant.Switch(c, off, ant.ControlDisabled(true))
		ant.SwitchWithLabel(c, on, "自动保存", ant.ControlDisabled(true))
	})
}

// /sample

// sample:switchloading
func SwitchLoadingDemo(c *ui.Context) {
	row := ui.Row(c).Gap(c.Theme().Space(4)).AlignItems(ui.Center)
	busy := ui.Local(row, "ant.sample.select.swload", func() bool { return true })
	row.Children(func() {
		ant.SwitchWithLabel(c, busy, "同步中…", ant.ControlLoading(true))
	})
}

// /sample

// sample:slidermarks
func SliderMarksDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(3))
	level := ui.Local(col, "ant.sample.select.marks", func() float64 { return 2 })
	col.Children(func() {
		ant.Slider(c, level, 0, 3, ant.SliderMarks(map[float64]string{
			0: "低", 1: "中", 2: "高", 3: "极高",
		})).FillWidth()
	})
}

// /sample

// sample:sliderdisabled
func SliderDisabledDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(12)
	vol := ui.Local(col, "ant.sample.select.dis.vol", func() float64 { return 30 })
	score := ui.Local(col, "ant.sample.select.dis.score", func() int { return 3 })
	col.Children(func() {
		ant.Slider(c, vol, 0, 100, ant.ControlDisabled(true)).FillWidth()
		ant.Rate(c, score, 5, ant.ControlDisabled(true))
	})
}

// /sample

// sample:segmenteddisabled
func SegmentedDisabledDemo(c *ui.Context) {
	row := ui.Row(c)
	tab := ui.Local(row, "ant.sample.select.dis.tab", func() int { return 1 })
	row.Children(func() {
		ant.Segmented(c, tab, []string{"全部", "进行中", "已完成"}, ant.ControlDisabled(true))
	})
}

// /sample

// sample:selectdisabled
func SelectDisabledDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(8)
	city := ui.Local(col, "ant.sample.select.dis.city", func() string { return "上海" })
	cmd := ui.Local(col, "ant.sample.select.dis.cmd", func() string { return "" })
	col.Children(func() {
		ant.Select(c, city, []string{"北京", "上海", "广州", "深圳"}, ant.ControlDisabled(true))
		ant.Combobox(c, cmd, []string{"重启服务", "重启网关"}, ant.ControlDisabled(true))
	})
}

// /sample

// sample:checkboxdisabled
func CheckboxDisabledDemo(c *ui.Context) {
	col := ui.Column(c).Gap(6)
	on := ui.Local(col, "ant.sample.select.dis.cb1", func() bool { return true })
	off := ui.Local(col, "ant.sample.select.dis.cb2", func() bool { return false })
	col.Children(func() {
		ant.Checkbox(c, on, "已勾选（禁用）", ant.ControlDisabled(true))
		ant.Checkbox(c, off, "未勾选（禁用）", ant.ControlDisabled(true))
	})
}

// /sample

// sample:checkboxgroup
func CheckboxGroupDemo(c *ui.Context) {
	col := ui.Column(c).Gap(6)
	a := ui.Local(col, "ant.sample.select.cg1", func() bool { return true })
	b := ui.Local(col, "ant.sample.select.cg2", func() bool { return false })
	col.Children(func() {
		ant.CheckboxGroup(c, "通知方式", func() {
			ant.Checkbox(c, a, "邮件")
			ant.Checkbox(c, b, "短信")
		})
	})
}

// /sample

// sample:mentionsopts
func MentionsOptsDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	v := ui.Local(col, "ant.sample.select.mentions2", func() string { return "" })
	col.Children(func() {
		ant.Mentions(c, v, []string{"张三", "李四", "王五"}, ant.ControlPlaceholder("输入 @ 召唤成员"))
	})
}

// /sample

// sample:multidisabled
func MultiDisabledDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	tags := ui.Local(col, "ant.sample.select.mdis", func() []string { return []string{"北京", "上海"} })
	col.Children(func() {
		ant.SelectMulti(c, tags, []string{"北京", "上海", "广州", "深圳"}, ant.ControlDisabled(true))
	})
}

// /sample

// sample:autosuggest
func AutoSuggestDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	v := ui.Local(col, "ant.sample.select.autosug", func() string { return "" })
	col.Children(func() {
		ant.AutoComplete(c, v, []string{"北京", "上海", "广州", "深圳"}, ant.ControlPlaceholder("输入城市名"))
	})
}

// /sample

// sample:selectsearch2
func SelectSearchDemo2(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	v := ui.Local(col, "ant.sample.select.ss2", func() string { return "" })
	col.Children(func() {
		ant.SelectSearch(c, v, []string{"北京", "上海", "广州", "深圳", "杭州", "成都"}, ant.ControlPlaceholder("输入关键字"))
	})
}

// /sample

// sample:switchlabel
func SwitchLabelDemo(c *ui.Context) {
	row := ui.Row(c).Gap(c.Theme().Space(4)).AlignItems(ui.Center)
	on := ui.Local(row, "ant.sample.select.swl1", func() bool { return true })
	off := ui.Local(row, "ant.sample.select.swl2", func() bool { return false })
	row.Children(func() {
		ant.SwitchWithLabel(c, on, "已启用（禁用）", ant.ControlDisabled(true))
		ant.SwitchWithLabel(c, off, "已停用（禁用）", ant.ControlDisabled(true))
	})
}

// /sample

// sample:switchchildren
func SwitchChildrenDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(2))
	a := ui.Local(col, "ant.sample.select.swc1", func() bool { return true })
	b := ui.Local(col, "ant.sample.select.swc2", func() bool { return false })
	s1 := ui.Local(col, "ant.sample.select.swc3", func() bool { return true })
	s2 := ui.Local(col, "ant.sample.select.swc4", func() bool { return false })
	col.Children(func() {
		// 轨道内文字（antd checkedChildren / unCheckedChildren）。
		ant.Space(c, ant.GapUnits(2)).Children(func() {
			ant.Switch(c, a, ant.SwitchCheckedChildren("开"), ant.SwitchUncheckedChildren("关"))
			ant.Switch(c, b, ant.SwitchCheckedChildren("开"), ant.SwitchUncheckedChildren("关"))
		})
		// 小号开关（antd size="small"）。
		ant.Space(c, ant.GapUnits(2)).Children(func() {
			ant.Switch(c, s1, ant.ControlSize(ant.Small))
			ant.Switch(c, s2, ant.ControlSize(ant.Small))
		})
	})
}

// /sample

// sample:rangeslider
func RangeSliderDemo2(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	lo := ui.Local(col, "ant.sample.select.rslo", func() float64 { return 20 })
	hi := ui.Local(col, "ant.sample.select.rshi", func() float64 { return 60 })
	col.Children(func() {
		ant.RangeSlider(c, lo, hi, ant.NumberRange(0, 100)).FillWidth()
	})
}

// /sample

// sample:ratesix
func RateSixDemo(c *ui.Context) {
	// FillWidth 与评分页首个示例对齐（星级左对齐，不居中）。
	col := ui.Column(c).FillWidth()
	v := ui.Local(col, "ant.sample.select.rate6", func() int { return 4 })
	col.Children(func() {
		ant.Rate(c, v, 6)
	})
}

// /sample

// sample:segmented4
func Segmented4Demo(c *ui.Context) {
	col := ui.Column(c)
	v := ui.Local(col, "ant.sample.select.seg4", func() int { return 2 })
	col.Children(func() {
		ant.Segmented(c, v, []string{"日", "周", "月", "年"})
	})
}

// /sample

// sample:checkboxmixed
func CheckboxMixedDemo(c *ui.Context) {
	col := ui.Column(c).Gap(6)
	st := ui.Local(col, "ant.sample.select.mixed", func() ui.CheckState { return ui.CheckMixed })
	col.Children(func() {
		ant.CheckboxIndeterminate(c, st, "半选（部分子项已选）")
	})
}

// /sample

// sample:comboboxcustom
func ComboboxCustomDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	v := ui.Local(col, "ant.sample.select.cbcustom", func() string { return "" })
	col.Children(func() {
		ant.Combobox(c, v, []string{"产品-研发", "产品-设计", "产品-运营"}, ant.ControlPlaceholder("选择业务线"))
	})
}

// /sample

// sample:selectsize
func SelectSizeDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(2))
	a := ui.Local(col, "ant.sample.select.sz1", func() string { return "北京" })
	b := ui.Local(col, "ant.sample.select.sz2", func() string { return "北京" })
	d := ui.Local(col, "ant.sample.select.sz3", func() string { return "北京" })
	opts := []string{"北京", "上海", "广州"}
	col.Children(func() {
		ant.Select(c, a, opts, ant.ControlSize(ant.Small))
		ant.Select(c, b, opts, ant.ControlSize(ant.Middle))
		ant.Select(c, d, opts, ant.ControlSize(ant.Large))
	})
}

// /sample

// sample:multisize
func MultiSizeDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(2))
	tags := ui.Local(col, "ant.sample.select.msz", func() []string { return []string{"北京", "上海"} })
	col.Children(func() {
		ant.SelectMulti(c, tags, []string{"北京", "上海", "广州"}, ant.ControlSize(ant.Small))
	})
}

// /sample

// sample:segsize
func SegSizeDemo(c *ui.Context) {
	col := ui.Column(c).Gap(c.Theme().Space(2))
	a := ui.Local(col, "ant.sample.select.segsz1", func() int { return 0 })
	b := ui.Local(col, "ant.sample.select.segsz2", func() int { return 0 })
	col.Children(func() {
		ant.Segmented(c, a, []string{"全部", "进行中"}, ant.ControlSize(ant.Small))
		ant.Segmented(c, b, []string{"全部", "进行中"}, ant.ControlSize(ant.Large))
	})
}

// /sample

// sample:selectinvalid
func SelectInvalidDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(1))
	v := ui.Local(col, "ant.sample.select.invalid", func() string { return "" })
	col.Children(func() {
		ant.Select(c, v, []string{"北京", "上海"}, ant.ControlInvalid(true), ant.ControlPlaceholder("请选择城市"))
		ui.Text(c, "请选择一个城市").TextColor(c.Theme().Danger).FontSize(internal.FontText(c.Theme(), 0.86))
	})
}

// /sample

// sample:maxcount
func MaxCountDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(1))
	tags := ui.Local(col, "ant.sample.select.maxcount", func() []string { return []string{"北京"} })
	col.Children(func() {
		ant.SelectMulti(c, tags, []string{"北京", "上海", "广州", "深圳"}, ant.ControlMaxCount(2))
		ui.Textf(c, "已选 %d / 2", len(*tags)).TextColor(c.Theme().TextMuted)
	})
}

// /sample

// sample:selectgroup
func SelectGroupDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(1))
	v := ui.Local(col, "ant.sample.select.group", func() string { return "上海" })
	col.Children(func() {
		ant.SelectGrouped(c, v, []ant.SelectGroup{
			{Label: "热门城市", Options: []string{"北京", "上海", "广州"}},
			{Label: "其他城市", Options: []string{"杭州", "成都", "西安"}},
		}, ant.ControlPlaceholder("选择城市"))
		ui.Text(c, "展开后可见「热门城市 / 其他城市」两个分组标题").TextColor(c.Theme().TextMuted)
	})
}

// /sample

// sample:selectclear
func SelectClearDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(1))
	v := ui.Local(col, "ant.sample.select.clear", func() string { return "上海" })
	col.Children(func() {
		ant.Select(c, v, []string{"北京", "上海", "广州"}, ant.ControlAllowClear())
		ui.Text(c, "点击右侧 × 清空选择，箭头仍在右侧").TextColor(c.Theme().TextMuted)
	})
}

// /sample

// sample:selectgroupclear
func SelectGroupClearDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(1))
	v := ui.Local(col, "ant.sample.select.gclear", func() string { return "成都" })
	col.Children(func() {
		ant.SelectGrouped(c, v, []ant.SelectGroup{
			{Label: "热门", Options: []string{"北京", "上海", "广州"}},
			{Label: "其他", Options: []string{"成都", "西安"}},
		}, ant.ControlAllowClear())
		ui.Text(c, "分组候选 + 右侧 × 可清空").TextColor(c.Theme().TextMuted)
	})
}

// /sample
