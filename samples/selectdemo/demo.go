// Package select 提供选择类控件的示例。
package selectdemo

import (
	_ "embed"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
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
				Description: "裸开关与 SwitchWithLabel 带标签开关。",
				Code:        samples.Extract(demoSrc, "switch"),
				View:        SwitchDemo,
			},
			{
				Title:       "滑动条与评分",
				Description: "Slider 数值滑轨、Rating 星级评分；下方读数随拖动实时更新。",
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
				Description: "RangeSliderDouble 用两个滑块选择区间；下方显示当前区间。",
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
				Description: "ToggleGroup 等价 antd Radio.Button 默认组：连体按钮，选中项主色描边 + 主色文字。",
				Code:        samples.Extract(demoSrc, "radiobutton"),
				View:        RadioButtonDemo,
				Page:        "Radio",
			},
			{
				Title:       "单选禁用",
				Description: "禁用的单选项：禁用选中与禁用未选两种形态（开关 / 滑块 / 评分的禁用见各自示例）。",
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
				Description: "Loading 在切换请求期间显示加载指示，期间不可切换；开启 / 关闭两态都展示滑块内加载指示。",
				Code:        samples.Extract(demoSrc, "switchloading"),
				View:        SwitchLoadingDemo,
				Page:        "Switch",
			},
			{
				Title:       "滑块刻度",
				Description: "SliderMarks 在滑轨下方标出分档刻度；下方显示当前值。",
				Code:        samples.Extract(demoSrc, "slidermarks"),
				View:        SliderMarksDemo,
				Page:        "Slider",
			},
			{
				Title:       "滑轨禁用",
				Description: "禁用的滑动条与星级评分，保持当前值不可调；下方仍显示当前值。",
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
				Description: "Mentions 输入 @ 弹出候选，Placeholder 定制占位文字。",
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
				Description: "Autocomplete 保留输入并给出候选。",
				Code:        samples.Extract(demoSrc, "autosuggest"),
				View:        AutoSuggestDemo,
				Page:        "Autocomplete",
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
				Description: "SwitchWithLabel：点击文案或轨道都能切换；两个独立文案开关初始一开一关，可直接交互。",
				Code:        samples.Extract(demoSrc, "switchlabel"),
				View:        SwitchLabelDemo,
				Page:        "Switch",
			},
			{
				Title:       "轨道文字与尺寸",
				Description: "SwitchCheckedChildren / SwitchUncheckedChildren 在轨道内显示文字；Size(Small) 为小号开关（28×16）。",
				Code:        samples.Extract(demoSrc, "switchchildren"),
				View:        SwitchChildrenDemo,
				Page:        "Switch",
			},
			{
				Title:       "范围刻度与步长",
				Description: "NumberStep 让两端按 10 吸附，SliderMarks 在轨道下方标出刻度；下方实时显示当前区间。",
				Code:        samples.Extract(demoSrc, "rangeslider"),
				View:        RangeSliderDemo2,
				Page:        "RangeSlider",
			},
			{
				Title:       "六星评分",
				Description: "Rating 最大分值可配置。",
				Code:        samples.Extract(demoSrc, "ratesix"),
				View:        RateSixDemo,
				Page:        "Rating",
			},
			{
				Title:       "评分尺寸",
				Description: "Rating 的 Size：Small 15px / Middle 20px / Large 25px 星标。",
				Code:        samples.Extract(demoSrc, "ratesize"),
				View:        RateSizeDemo,
				Page:        "Rating",
			},
			{
				Title:       "日 周 月 年切换",
				Description: "Segmented 四个选项（日 / 周 / 月 / 年）互斥切换，常用于切换时间粒度。",
				Code:        samples.Extract(demoSrc, "segmented4"),
				View:        Segmented4Demo,
				Page:        "Segmented",
			},
			{
				Title:       "半选复选框",
				Description: "CheckboxState 展示半选（indeterminate）形态。",
				Code:        samples.Extract(demoSrc, "checkboxmixed"),
				View:        CheckboxMixedDemo,
				Page:        "Checkbox",
			},
			{
				Title:       "自定义候选",
				Description: "Combobox 候选来自业务数据；AllowClear 在有值时显示清除按钮。",
				Code:        samples.Extract(demoSrc, "comboboxcustom"),
				View:        ComboboxCustomDemo,
				Page:        "Select",
			},
			{
				Title:       "下拉尺寸",
				Description: "Size 三档：小 / 中 / 大。",
				Code:        samples.Extract(demoSrc, "selectsize"),
				View:        SelectSizeDemo,
				Page:        "Select",
			},
			{
				Title:       "多选尺寸",
				Description: "SelectMulti 三档尺寸：Small / Middle / Large 并列，高度、字号、内边距与圆角随档缩放。",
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
				Description: "Invalid 让下拉描边变红，配合错误提示。",
				Code:        samples.Extract(demoSrc, "selectinvalid"),
				View:        SelectInvalidDemo,
				Page:        "Select",
			},
			{
				Title:       "多选上限",
				Description: "SelectMultiMaxCount 限定最多选两项，超出不再接受。",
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
				Description: "AllowClear 一键清空已选值。",
				Code:        samples.Extract(demoSrc, "selectclear"),
				View:        SelectClearDemo,
				Page:        "Select",
			},
			{
				Title:       "分组加可清除",
				Description: "SelectGrouped 配 AllowClear：分组候选 + 一键清空。",
				Code:        samples.Extract(demoSrc, "selectgroupclear"),
				View:        SelectGroupClearDemo,
				Page:        "Select",
			},
			{
				Title:       "泛型下拉",
				Description: "SelectOf 以 {Label, Value} 解耦文案与取值，选中后直接写回枚举等强类型值。",
				Code:        samples.Extract(demoSrc, "selectof"),
				View:        SelectOfDemo,
				Page:        "Select",
			},
			{
				Title:       "范围滑块禁用",
				Description: "Disabled(true)：轨道与手柄变灰，不可拖动；下方仍显示当前区间。",
				Code:        samples.Extract(demoSrc, "rangesliderdisabled"),
				View:        RangeSliderDisabledDemo,
				Page:        "RangeSlider",
			},
			{
				Title:       "复选框组禁用",
				Description: "Disabled(true) 作用于组内全部复选框：主框与子项一并禁用，整组不可切换。",
				Code:        samples.Extract(demoSrc, "checkboxgroupdisabled"),
				View:        CheckboxGroupDisabledDemo,
				Page:        "CheckboxGroup",
			},
			{
				Title:       "Toggle 三档尺寸",
				Description: "Size 三档：Small 24 / Middle 32 / Large 40；字号、内边距与圆角随档缩放（小号 12px / 内边距 7 / 圆角 4，大号 16px / 15 / 8）。",
				Code:        samples.Extract(demoSrc, "togglesize"),
				View:        ToggleSizeDemo,
			},
			{
				Title:       "按钮组三档尺寸",
				Description: "ToggleGroup 的 Size 三档：Small 24 / Middle 32 / Large 40；字号、内边距与圆角同步缩放。",
				Code:        samples.Extract(demoSrc, "togglegroupsize"),
				View:        ToggleGroupSizeDemo,
			},
			{
				Title:       "单个单选",
				Description: "单个 Radio（不进 RadioGroup）：各自独立的信号；已选中 / 未选 / 禁用三种形态并列。",
				Code:        samples.Extract(demoSrc, "radiobasic"),
				View:        RadioBasicDemo,
			},
			{
				Title:       "竖向单选组",
				Description: "RadioGroup 默认横向；在返回的 Element 上设 Direction(Vertical) 即为竖排（antd vertical 语义）。",
				Code:        samples.Extract(demoSrc, "radiovertical"),
				View:        RadioVerticalDemo,
			},
			{
				Title:       "按钮组实底",
				Description: "ToggleGroupSolid 切到 antd Radio.Group 的 buttonStyle=\"solid\"：选中项主色实底 + 反色文字，悬停 / 按下取 colorPrimaryHover / colorPrimaryActive。",
				Code:        samples.Extract(demoSrc, "radiobuttonsolid"),
				View:        RadioButtonSolidDemo,
			},
		},
	}
}

// sample:checkbox
func CheckboxDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Gap(ui.Untrack(c.Theme).Space(1.5)))
	// 初始即展示三种状态：选中（协议）、禁用选中（隐私政策）、半选（全选）。
	// 禁用项用独立信号：否则点「同意用户协议」会连带改动禁用项，看起来像禁用失效。
	agree := ui.NewSignal(true)
	privacy := ui.NewSignal(true)
	all := ui.NewSignal(ui.CheckMixed)
	col.Children(func() {
		ant.Checkbox(agree, "同意用户协议")
		ant.Checkbox(privacy, "同意隐私政策", ant.Disabled(true))
		ant.CheckboxState(all, "全选（三态）")
	})
}

// /sample

// sample:radio
func RadioDemo() {
	col := ui.Column()
	size := ui.NewSignal("middle")
	col.Children(func() {
		ant.RadioGroup(func() {
			ant.Radio(size, "small", "小")
			ant.Radio(size, "middle", "中")
			ant.Radio(size, "large", "大")
		})
	})
}

// /sample

// sample:switch
func SwitchDemo() {
	// 上下两行：第一行裸开关、第二行带标签开关，两种形态各自独立状态
	// （裸开关初始开启，演示页一眼能同时看到开启与关闭两态）。
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(2)))
	on := ui.NewSignal(true)
	save := ui.NewSignal(false)
	col.Children(func() {
		row := ui.Row()
		row.Children(func() {
			ant.Switch(on)
		})
		ant.SwitchWithLabel(save, "自动保存")
	})
}

// /sample

// sample:slider
func SliderDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(3)))
	vol := ui.NewSignal(30.0)
	score := ui.NewSignal(3)
	col.Children(func() {
		ant.Slider(vol).Style(s.Width(s.Fill))
		ant.Rating(score)
		ui.Textf("音量：%v · 评分：%v", vol, score).Style(s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:segmented
func SegmentedDemo() {
	row := ui.Row()
	tab := ui.NewSignal(0)
	row.Children(func() {
		ant.Segmented(tab, []string{"全部", "进行中", "已完成"})
	})
}

// /sample

// sample:selectdemo
func SelectDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(2)))
	city := ui.NewSignal("上海")
	cmd := ui.NewSignal("")
	col.Children(func() {
		// OnChange 里读取信号即是新值：这里用轻提示给出反馈。
		ant.Select(city, []string{"北京", "上海", "广州", "深圳"}, ant.OnChange(func() {
			ant.Message("已选择 " + city.Get())
		}))
		ant.Combobox(cmd, []string{"重启服务", "重启网关", "重启集群"},
			ant.Placeholder("输入或选择命令"), ant.OnChange(func() {
				ant.Message("命令：" + cmd.Get())
			}))
	})
}

// /sample

// sample:selectadvanced
func SelectAdvancedDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(3)))
	cities := []string{"北京", "上海", "广州", "深圳", "杭州"}
	tags := ui.NewSignalFunc([]string{"北京", "上海"}, slices.Equal)
	city := ui.NewSignal("")
	col.Children(func() {
		ant.SelectMulti(tags, cities, ant.OnChange(func() {
			ant.Message("已选 " + strconv.Itoa(len(tags.Get())) + " 个城市")
		}))
		ant.SelectSearch(city, cities, ant.OnChange(func() {
			ant.Message("搜索选择：" + city.Get())
		}))
	})
}

// /sample

// sample:toggle
func ToggleDemo() {
	// 不 FillWidth：预览宿主会把内容宽度居中，与同页其它示例一致。
	c := ui.Current()
	host := ui.Column().Style(s.Gap(ui.Untrack(c.Theme).Space(2)))
	// 加粗初始按下：演示「保持按下」的选中态（主色实底 + 反色文字的单按钮开关）。
	bold := ui.NewSignal(true)
	italic := ui.NewSignal(false)
	host.Children(func() {
		row := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(2)), s.Align(s.Center))
		row.Children(func() {
			ant.Toggle(bold, "B")
			ant.Toggle(italic, "I")
		})
	})
}

// /sample

// sample:rangedouble
func RangeDoubleDemo() {
	c := ui.Current()
	host := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(2)))
	lo := ui.NewSignal(20.0)
	hi := ui.NewSignal(80.0)
	host.Children(func() {
		ant.RangeSlider(lo, hi, ant.NumberRange(0, 100))
		ant.Paragraph("双滑块范围选择", ant.TextSecondary())
		ui.Textf("当前区间：%v ~ %v", lo, hi).Style(s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:togglegroup
func ToggleGroupDemo() {
	c := ui.Current()
	host := ui.Column().Style(s.Gap(ui.Untrack(c.Theme).Space(2)))
	align := ui.NewSignal(0)
	host.Children(func() {
		ant.ToggleGroup(align, []string{"左", "中", "右"})
	})
}

// /sample

// sample:radiobutton
func RadioButtonDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Gap(ui.Untrack(c.Theme).Space(3)))
	pick := ui.NewSignal(1)
	col.Children(func() {
		ant.ToggleGroup(pick, []string{"日", "周", "月"})
	})
}

// /sample

// sample:disabled
func DisabledDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Gap(ui.Untrack(c.Theme).Space(2)))
	pick := ui.NewSignal("A")
	// 禁用组用独立选中值：与启用组共用一个信号时，选中 "A" 会让
	// 「禁用选中」这一项永远处于未选态，示例就看不到「禁用 + 选中」外观。
	pickDis := ui.NewSignal("C")
	col.Children(func() {
		ant.RadioGroup(func() {
			ant.Radio(pick, "A", "正常选项")
		})
		ant.RadioGroup(func() {
			ant.Radio(pickDis, "C", "禁用选中", ant.Disabled(true))
			ant.Radio(pickDis, "D", "禁用未选", ant.Disabled(true))
		})
	})
}

// /sample

// sample:switchdisabled
func SwitchDisabledDemo() {
	c := ui.Current()
	row := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(4)), s.Align(s.Center))
	on := ui.NewSignal(true)
	off := ui.NewSignal(false)
	row.Children(func() {
		ant.Switch(on, ant.Disabled(true))
		ant.Switch(off, ant.Disabled(true))
		ant.SwitchWithLabel(on, "自动保存", ant.Disabled(true))
	})
}

// /sample

// sample:switchloading
func SwitchLoadingDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// 加载中不可切换（Loading 语义）；开 / 关两种轨道与滑块内指示都要覆盖。
	col := ui.Column().Style(s.Gap(t.Space(2)))
	onBusy := ui.NewSignal(true)
	offBusy := ui.NewSignal(false)
	col.Children(func() {
		ant.SwitchWithLabel(onBusy, "保存中…", ant.Loading(true))
		ant.SwitchWithLabel(offBusy, "同步中…", ant.Loading(true))
	})
}

// /sample

// sample:slidermarks
func SliderMarksDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(3)))
	level := ui.NewSignal(2.0)
	col.Children(func() {
		ant.Slider(level, ant.NumberRange(0, 3), ant.SliderMarks(map[float64]string{
			0: "低", 1: "中", 2: "高", 3: "极高",
		})).Style(s.Width(s.Fill))
		ui.Textf("当前值：%v", level).Style(s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:sliderdisabled
func SliderDisabledDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(3)))
	vol := ui.NewSignal(30.0)
	score := ui.NewSignal(3)
	col.Children(func() {
		ant.Slider(vol, ant.Disabled(true)).Style(s.Width(s.Fill))
		ant.Rating(score, ant.Disabled(true))
		ui.Textf("音量：%v · 评分：%v", vol, score).Style(s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:segmenteddisabled
func SegmentedDisabledDemo() {
	row := ui.Row()
	tab := ui.NewSignal(1)
	row.Children(func() {
		ant.Segmented(tab, []string{"全部", "进行中", "已完成"}, ant.Disabled(true))
	})
}

// /sample

// sample:selectdisabled
func SelectDisabledDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(2)))
	city := ui.NewSignal("上海")
	cmd := ui.NewSignal("")
	col.Children(func() {
		ant.Select(city, []string{"北京", "上海", "广州", "深圳"}, ant.Disabled(true))
		ant.Combobox(cmd, []string{"重启服务", "重启网关"}, ant.Disabled(true))
	})
}

// /sample

// sample:checkboxdisabled
func CheckboxDisabledDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Gap(ui.Untrack(c.Theme).Space(1.5)))
	on := ui.NewSignal(true)
	off := ui.NewSignal(false)
	col.Children(func() {
		ant.Checkbox(on, "已勾选（禁用）", ant.Disabled(true))
		ant.Checkbox(off, "未勾选（禁用）", ant.Disabled(true))
	})
}

// /sample

// sample:checkboxgroup
func CheckboxGroupDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Gap(ui.Untrack(c.Theme).Space(1.5)))
	a := ui.NewSignal(true)
	b := ui.NewSignal(false)
	col.Children(func() {
		ant.CheckboxGroup("通知方式", func() {
			ant.Checkbox(a, "邮件")
			ant.Checkbox(b, "短信")
		})
	})
}

// /sample

// sample:mentionsopts
func MentionsOptsDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	v := ui.NewSignal("")
	col.Children(func() {
		ant.Mentions(v, []string{"张三", "李四", "王五"}, ant.Placeholder("输入 @ 召唤成员"))
	})
}

// /sample

// sample:multidisabled
func MultiDisabledDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	tags := ui.NewSignalFunc([]string{"北京", "上海"}, slices.Equal)
	col.Children(func() {
		ant.SelectMulti(tags, []string{"北京", "上海", "广州", "深圳"}, ant.Disabled(true))
	})
}

// /sample

// sample:autosuggest
func AutoSuggestDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	v := ui.NewSignal("")
	col.Children(func() {
		ant.Autocomplete(v, []string{"北京", "上海", "广州", "深圳"}, ant.Placeholder("输入城市名"))
	})
}

// /sample

// sample:selectsearch2
func SelectSearchDemo2() {
	col := ui.Column().Style(s.Width(s.Fill))
	v := ui.NewSignal("")
	col.Children(func() {
		ant.SelectSearch(v, []string{"北京", "上海", "广州", "深圳", "杭州", "成都"}, ant.Placeholder("输入关键字"))
	})
}

// /sample

// sample:switchlabel
func SwitchLabelDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// 两个独立、可交互的文案开关：点轨道或点文案都能切换，初始一开一关。
	col := ui.Column().Style(s.Gap(t.Space(2)))
	mail := ui.NewSignal(true)
	sms := ui.NewSignal(false)
	col.Children(func() {
		ant.SwitchWithLabel(mail, "邮件通知")
		ant.SwitchWithLabel(sms, "短信通知")
	})
}

// /sample

// sample:switchchildren
func SwitchChildrenDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(2)))
	a := ui.NewSignal(true)
	b := ui.NewSignal(false)
	s1 := ui.NewSignal(true)
	s2 := ui.NewSignal(false)
	col.Children(func() {
		// 轨道内文字（antd checkedChildren / unCheckedChildren）。
		ant.Space(ant.SpaceGap(2)).Children(func() {
			ant.Switch(a, ant.SwitchCheckedChildren("开"), ant.SwitchUncheckedChildren("关"))
			ant.Switch(b, ant.SwitchCheckedChildren("开"), ant.SwitchUncheckedChildren("关"))
		})
		// 小号开关（antd size="small"）。
		ant.Space(ant.SpaceGap(2)).Children(func() {
			ant.Switch(s1, ant.Size(ant.Small))
			ant.Switch(s2, ant.Size(ant.Small))
		})
	})
}

// /sample

// sample:rangeslider
func RangeSliderDemo2() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(1)))
	lo := ui.NewSignal(20.0)
	hi := ui.NewSignal(60.0)
	col.Children(func() {
		// NumberStep 让两端按步长吸附，SliderMarks 在轨道下方标出刻度
		// （步进吸附与刻度是两件事，需分别声明）。
		ant.RangeSlider(lo, hi, ant.NumberRange(0, 100), ant.NumberStep(10),
			ant.SliderMarks(map[float64]string{0: "0", 50: "50", 100: "100"})).Style(s.Width(s.Fill))
		ui.Textf("当前区间：%v ~ %v", lo, hi).Style(s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:ratesix
func RateSixDemo() {
	// FillWidth 与评分页首个示例对齐（星级左对齐，不居中）。
	col := ui.Column().Style(s.Width(s.Fill))
	v := ui.NewSignal(4)
	col.Children(func() {
		ant.Rating(v, ant.RatingMax(6))
	})
}

// /sample

// sample:ratesize
func RateSizeDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(2)))
	small, middle, large := ui.NewSignal(3), ui.NewSignal(3), ui.NewSignal(3)
	col.Children(func() {
		ant.Rating(small, ant.Size(ant.Small))
		ant.Rating(middle)
		ant.Rating(large, ant.Size(ant.Large))
	})
}

// /sample

// sample:segmented4
func Segmented4Demo() {
	col := ui.Column()
	v := ui.NewSignal(2)
	col.Children(func() {
		ant.Segmented(v, []string{"日", "周", "月", "年"})
	})
}

// /sample

// sample:checkboxmixed
func CheckboxMixedDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Gap(ui.Untrack(c.Theme).Space(1.5)))
	st := ui.NewSignal(ui.CheckMixed)
	col.Children(func() {
		ant.CheckboxState(st, "半选（部分子项已选）")
	})
}

// /sample

// sample:comboboxcustom
func ComboboxCustomDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	v := ui.NewSignal("")
	col.Children(func() {
		ant.Combobox(v, []string{"产品-研发", "产品-设计", "产品-运营"},
			ant.Placeholder("选择业务线"), ant.AllowClear())
	})
}

// /sample

// sample:selectsize
func SelectSizeDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(2)))
	a := ui.NewSignal("北京")
	b := ui.NewSignal("北京")
	d := ui.NewSignal("北京")
	opts := []string{"北京", "上海", "广州"}
	col.Children(func() {
		ant.Select(a, opts, ant.Size(ant.Small))
		ant.Select(b, opts, ant.Size(ant.Middle))
		ant.Select(d, opts, ant.Size(ant.Large))
	})
}

// /sample

// sample:multisize
func MultiSizeDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(2)))
	a := ui.NewSignalFunc([]string{"北京", "上海"}, slices.Equal)
	b := ui.NewSignalFunc([]string{"北京", "上海"}, slices.Equal)
	d := ui.NewSignalFunc([]string{"北京", "上海"}, slices.Equal)
	opts := []string{"北京", "上海", "广州"}
	col.Children(func() {
		ant.SelectMulti(a, opts, ant.Size(ant.Small))
		ant.SelectMulti(b, opts, ant.Size(ant.Middle))
		ant.SelectMulti(d, opts, ant.Size(ant.Large))
	})
}

// /sample

// sample:segsize
func SegSizeDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Gap(ui.Untrack(c.Theme).Space(2)))
	a := ui.NewSignal(0)
	b := ui.NewSignal(0)
	col.Children(func() {
		ant.Segmented(a, []string{"全部", "进行中"}, ant.Size(ant.Small))
		ant.Segmented(b, []string{"全部", "进行中"}, ant.Size(ant.Large))
	})
}

// /sample

// sample:selectinvalid
func SelectInvalidDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(1)))
	v := ui.NewSignal("")
	col.Children(func() {
		ant.Select(v, []string{"北京", "上海"}, ant.Invalid(true), ant.Placeholder("请选择城市"))
		ui.Text("请选择一个城市").Style(s.TextColor(s.Palette.Danger), s.FontSize(ui.Untrack(c.Theme).Rem(0.86)))
	})
}

// /sample

// sample:maxcount
func MaxCountDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(1)))
	tags := ui.NewSignalFunc([]string{"北京"}, slices.Equal)
	col.Children(func() {
		ant.SelectMulti(tags, []string{"北京", "上海", "广州", "深圳"}, ant.SelectMultiMaxCount(2))
		ui.Text(func() string { return "已选 " + strconv.Itoa(len(tags.Get())) + " / 2" }).Style(s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:selectgroup
func SelectGroupDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(1)))
	v := ui.NewSignal("上海")
	col.Children(func() {
		ant.SelectGrouped(v, []ant.SelectGroup{
			{Label: "热门城市", Options: []string{"北京", "上海", "广州"}},
			{Label: "其他城市", Options: []string{"杭州", "成都", "西安"}},
		}, ant.Placeholder("选择城市"))
		ui.Text("展开后可见「热门城市 / 其他城市」两个分组标题").Style(s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:selectclear
func SelectClearDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(1)))
	v := ui.NewSignal("上海")
	col.Children(func() {
		ant.Select(v, []string{"北京", "上海", "广州"}, ant.AllowClear())
		ui.Text("点击右侧 × 清空选择，箭头仍在右侧").Style(s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:selectgroupclear
func SelectGroupClearDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(1)))
	v := ui.NewSignal("成都")
	col.Children(func() {
		ant.SelectGrouped(v, []ant.SelectGroup{
			{Label: "热门", Options: []string{"北京", "上海", "广州"}},
			{Label: "其他", Options: []string{"成都", "西安"}},
		}, ant.AllowClear())
		ui.Text("分组候选 + 右侧 × 可清空").Style(s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:selectof
func SelectOfDemo() {
	// 值与文案解耦：选中「测试」写回的是 env 枚举值，无需先转成字符串再反查。
	c := ui.Current()
	type env int
	const (
		dev env = iota
		test
		prod
	)
	names := map[env]string{dev: "开发", test: "测试", prod: "生产"}
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(1)))
	sel := ui.NewSignal(test)
	col.Children(func() {
		ant.SelectOf(sel, []ant.SelectItem[env]{
			{Label: "开发", Value: dev},
			{Label: "测试", Value: test},
			{Label: "生产", Value: prod},
		}, ant.OnChange(func() { ant.Message("切换到" + names[sel.Get()] + "环境") }))
		ui.Text(func() string { return "当前环境：" + names[sel.Get()] }).Style(s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:rangesliderdisabled
func RangeSliderDisabledDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(1)))
	lo := ui.NewSignal(20.0)
	hi := ui.NewSignal(60.0)
	col.Children(func() {
		ant.RangeSlider(lo, hi, ant.NumberRange(0, 100), ant.Disabled(true)).Style(s.Width(s.Fill))
		ui.Textf("当前区间：%v ~ %v", lo, hi).Style(s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:checkboxgroupdisabled
func CheckboxGroupDisabledDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Gap(ui.Untrack(c.Theme).Space(1.5)))
	a := ui.NewSignal(true)
	b := ui.NewSignal(false)
	col.Children(func() {
		// 组级 Disabled(true) 对子项一并生效（antd Checkbox.Group disabled）。
		ant.CheckboxGroup("通知方式", func() {
			ant.Checkbox(a, "邮件")
			ant.Checkbox(b, "短信")
		}, ant.Disabled(true))
	})
}

// /sample

// sample:togglesize
func ToggleSizeDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	row := ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center))
	small, middle, large := ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(true)
	row.Children(func() {
		ant.Toggle(small, "小", ant.Size(ant.Small))
		ant.Toggle(middle, "中", ant.Size(ant.Middle))
		ant.Toggle(large, "大", ant.Size(ant.Large))
	})
}

// /sample

// sample:togglegroupsize
func ToggleGroupSizeDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// 一行三档：Small / Middle / Large 并列，便于比较高度、字号、内边距与圆角。
	row := ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center))
	small, middle, large := ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0)
	row.Children(func() {
		ant.ToggleGroup(small, []string{"左", "中", "右"}, ant.Size(ant.Small))
		ant.ToggleGroup(middle, []string{"左", "中", "右"}, ant.Size(ant.Middle))
		ant.ToggleGroup(large, []string{"左", "中", "右"}, ant.Size(ant.Large))
	})
}

// /sample

// sample:radiobasic
func RadioBasicDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	row := ui.Row().Style(s.Gap(t.Space(4)), s.Align(s.Center))
	// 三个各自独立的 Radio（不进 RadioGroup）：已选中 / 未选 / 禁用并列。
	chosen := ui.NewSignal("a")
	other := ui.NewSignal("x")
	locked := ui.NewSignal("c")
	row.Children(func() {
		ant.Radio(chosen, "a", "已选中")
		ant.Radio(other, "b", "未选中")
		ant.Radio(locked, "c", "禁用", ant.Disabled(true))
	})
}

// /sample

// sample:radiovertical
func RadioVerticalDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	col := ui.Column().Style(s.Width(s.Fill))
	pick := ui.NewSignal("b")
	col.Children(func() {
		// RadioGroup 默认横向；返回的 Element 可继续 .Style 覆写为竖向（antd vertical）。
		ant.RadioGroup(func() {
			ant.Radio(pick, "a", "选项 A")
			ant.Radio(pick, "b", "选项 B")
			ant.Radio(pick, "c", "选项 C")
		}).Style(s.Direction(s.Vertical), s.Align(s.Start), s.Gap(t.Space(2)))
	})
}

// /sample

// sample:radiobuttonsolid
func RadioButtonSolidDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	col := ui.Column().Style(s.Gap(t.Space(3)))
	pick := ui.NewSignal(1)
	col.Children(func() {
		// ToggleGroupSolid：antd Radio.Group buttonStyle="solid" 的实底按钮组。
		ant.ToggleGroup(pick, []string{"日", "周", "月"}, ant.ToggleGroupSolid())
	})
}

// /sample
