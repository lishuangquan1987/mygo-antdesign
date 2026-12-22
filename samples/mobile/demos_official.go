package mobiledemo

import (
	_ "embed"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
	sample "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
)

// 官方组件页补充示例（对齐 antd-mobile v5.43 官网组件菜单）：通用 / 导航 /
// 数据展示 / 数据录入 / 反馈 / 实验性六个分类各一组，每个此前缺少独立控件页
// 的官方组件配一个真实可交互示例（Icon、CapsuleTabs、IndexBar、Steps、
// ImageViewer、TextArea、Checkbox、Selector、Slider、Stepper、Rate、
// PickerView、CascadePickerView、Empty、Result、PasscodeInput、FloatingBubble）。
// 示例片段同样由 // sample: 标记与 go:embed 同源提取。

//go:embed demos_official.go
var officialSrc string

// officialDemos 返回官方组件页补充示例分组（追加在 mobileDemos 末尾）。
func officialDemos() []sample.WidgetDemo {
	return []sample.WidgetDemo{
		{
			Name:     "M-OfficialGeneral",
			Package:  "ant-mobile",
			Category: sample.CatGeneral,
			Summary:  "通用：Icon 图标一览与强调色切换",
			Samples: []sample.Sample{
				{
					Title:       "图标",
					Description: "常用图标一览：12 个图标覆盖线框 / 实心、多档尺寸与主题语义色，可切换强调色",
					Code:        sample.Extract(officialSrc, "iconGallery"),
					View:        IconGallery,
					Page:        "M-Icon",
				},
			},
		},
		{
			Name:     "M-OfficialNav",
			Package:  "ant-mobile",
			Category: sample.CatNav,
			Summary:  "导航：CapsuleTabs 胶囊页签 / IndexBar 索引条",
			Samples: []sample.Sample{
				{
					Title:       "胶囊页签",
					Description: "CapsuleTabs 受控选中：点击分区后标题、说明与切换次数实时联动",
					Code:        sample.Extract(officialSrc, "capsuleTabsOfficial"),
					View:        CapsuleTabsOfficial,
					Page:        "M-CapsuleTabs",
				},
				{
					Title:       "索引条",
					Description: "IndexBar 点击或按住拖动切换当前索引，回显索引字母与分组城市",
					Code:        sample.Extract(officialSrc, "indexBarOfficial"),
					View:        IndexBarOfficial,
					Page:        "M-IndexBar",
				},
			},
		},
		{
			Name:     "M-OfficialDisplay",
			Package:  "ant-mobile",
			Category: sample.CatDisplay,
			Summary:  "数据展示：Steps 步骤条 / ImageViewer 图片查看器",
			Samples: []sample.Sample{
				{
					Title:       "步骤条",
					Description: "Steps 受控当前步：上一步 / 下一步按钮更新信号，回显当前进度并处理边界禁用",
					Code:        sample.Extract(officialSrc, "stepsOfficial"),
					View:        StepsOfficial,
					Page:        "M-Steps",
				},
				{
					Title:       "图片查看器",
					Description: "按钮打开 ImageViewer：可横滑翻页，点右上角关闭按钮、按 Esc 或轻点图片关闭并回显关闭次数",
					Code:        sample.Extract(officialSrc, "imageViewerOfficial"),
					View:        ImageViewerOfficial,
					Page:        "M-ImageViewer",
				},
			},
		},
		{
			Name:     "M-OfficialInput",
			Package:  "ant-mobile",
			Category: sample.CatInput,
			Summary:  "数据录入：TextArea / Checkbox / Selector / Slider / Stepper / Rate / PickerView / CascadePickerView",
			Samples: []sample.Sample{
				{
					Title:       "字数统计",
					Description: "TextArea 多行输入配合 TextAreaShowCount 与 TextAreaMaxLength(50)，实时回显已输入字数",
					Code:        sample.Extract(officialSrc, "textAreaOfficial"),
					View:        TextAreaOfficial,
					Page:        "M-TextArea",
				},
				{
					Title:       "复选组与半选",
					Description: "Checkbox 全选 + CheckboxGroup 子项：未选 / 半选 / 全选三态联动，支持键盘切换",
					Code:        sample.Extract(officialSrc, "checkboxOfficial"),
					View:        CheckboxOfficial,
					Page:        "M-Checkbox",
				},
				{
					Title:       "卡片选择",
					Description: "Selector 三列单选网格与 SelectorMulti 两列多选网格，选中结果实时回显",
					Code:        sample.Extract(officialSrc, "selectorOfficial"),
					View:        SelectorOfficial,
					Page:        "M-Selector",
				},
				{
					Title:       "音量滑块",
					Description: "Slider 受控音量：拖动滑块或聚焦后按方向键调整，静音 / 重置按钮写回信号",
					Code:        sample.Extract(officialSrc, "sliderOfficial"),
					View:        SliderOfficial,
					Page:        "M-Slider",
				},
				{
					Title:       "步进器",
					Description: "Stepper 限制 1–5 范围：减少 / 增加按钮步进，边界禁用并回显当前数量",
					Code:        sample.Extract(officialSrc, "stepperOfficial"),
					View:        StepperOfficial,
					Page:        "M-Stepper",
				},
				{
					Title:       "评分",
					Description: "Rate 整星 / RateFloat 半星：点击或方向键评分、再点清零、Backspace 清零",
					Code:        sample.Extract(officialSrc, "rateOfficial"),
					View:        RateOfficial,
					Page:        "M-Rate",
				},
				{
					Title:       "内嵌滚轮",
					Description: "PickerView 单列滚轮：点按、上下拖动或方向键 / Home / End 切换，实时回显",
					Code:        sample.Extract(officialSrc, "pickerViewOfficial"),
					View:        PickerViewOfficial,
					Page:        "M-PickerView",
				},
				{
					Title:       "级联滚轮",
					Description: "CascadePickerView 省 → 市 → 区联动：切换省份后，城市 / 区县子列选项自动更新",
					Code:        sample.Extract(officialSrc, "cascadePickerViewOfficial"),
					View:        CascadePickerViewOfficial,
					Page:        "M-CascadePickerView",
				},
			},
		},
		{
			Name:     "M-OfficialFeedback",
			Package:  "ant-mobile",
			Category: sample.CatFeedback,
			Summary:  "反馈：Empty 空状态 / Result 结果",
			Samples: []sample.Sample{
				{
					Title:       "空状态",
					Description: "Empty 空状态插图与自定义描述，EmptyOnClick 点击回调回显次数",
					Code:        sample.Extract(officialSrc, "emptyOfficial"),
					View:        EmptyOfficial,
					Page:        "M-Empty",
				},
				{
					Title:       "支付结果",
					Description: "Result 支付成功 / 失败 / 等待三态切换，结果区按钮可点击并回显操作次数",
					Code:        sample.Extract(officialSrc, "resultOfficial"),
					View:        ResultOfficial,
					Page:        "M-Result",
				},
			},
		},
		{
			Name:     "M-OfficialExperimental",
			Package:  "ant-mobile",
			Category: sample.CatExperimental,
			Summary:  "实验性：PasscodeInput 验证码输入 / FloatingBubble 悬浮气泡",
			Samples: []sample.Sample{
				{
					Title:       "验证码输入",
					Description: "PasscodeInput 密码点、明文与错误态三种形态，支持键盘输入、退格与重置",
					Code:        sample.Extract(officialSrc, "passcodeOfficial"),
					View:        PasscodeOfficial,
					Page:        "M-PasscodeInput",
				},
				{
					Title:       "拖拽与点击",
					Description: "FloatingBubble 按住拖动改变位置（松手不触发点击），点按气泡计数",
					Code:        sample.Extract(officialSrc, "floatingBubbleOfficial"),
					View:        FloatingBubbleOfficial,
					Page:        "M-FloatingBubble",
				},
			},
		},
	}
}

// sample:iconGallery
// IconGallery 图标一览：12 个常用图标展示线框 / 实心与多档尺寸，可切换强调色。
func IconGallery() {
	type iconItem struct {
		label  string
		svg    string
		size   float32
		accent bool
	}
	items := []iconItem{
		{"搜索", antmobile.IconSearchOutline, 22, false},
		{"消息", antmobile.IconMessageOutline, 22, false},
		{"通知", antmobile.IconBellOutline, 20, false},
		{"收藏", antmobile.IconStarFill, 24, true},
		{"喜欢", antmobile.IconHeartFill, 22, true},
		{"相机", antmobile.IconCameraOutline, 22, false},
		{"位置", antmobile.IconLocationFill, 24, true},
		{"订单", antmobile.IconBillOutline, 22, false},
		{"设置", antmobile.IconSetOutline, 18, false},
		{"邮件", antmobile.IconMailOutline, 20, false},
		{"更多", antmobile.IconMoreOutline, 22, false},
		{"礼物", antmobile.IconGiftOutline, 24, true},
	}
	accent := ui.NewSignal(0)
	names := []string{"品牌蓝", "成功绿", "警示橙"}
	colors := []s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning}
	ui.Column().Style(s.Gap(12), s.AlignSelf(s.Stretch)).Children(func() {
		ui.Dynamic(func() {
			// 在 Dynamic 顶层读取一次信号，嵌套 Children 闭包复用该值（MyGo vet 要求）。
			selected := accent.Get()
			ui.Row().Style(s.Gap(8), s.Wrap(true), s.Align(s.Start)).Children(func() {
				for _, it := range items {
					item := it
					color := s.Palette.Text
					if item.accent {
						color = colors[selected]
					} else if item.label == "通知" || item.label == "设置" {
						color = s.Palette.TextMuted
					}
					ui.Column().Style(s.Width(68), s.Gap(4), s.Align(s.Center)).Children(func() {
						antmobile.Icon(item.svg, antmobile.IconSizeDIP(item.size), antmobile.IconColor(color))
						ui.Text(item.label).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
					})
				}
			})
		})
		ui.Row().Style(s.Gap(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
			antmobile.Button("切换强调色", antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonFill(antmobile.FillOutline),
				antmobile.ButtonOnClick(func() { accent.Set((accent.Get() + 1) % len(names)) }))
			ui.Text(func() string { return "当前强调色：" + names[accent.Get()] }).
				Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		})
		ui.Text("12 个图标覆盖 18 / 20 / 22 / 24 DIP 尺寸与主题语义色。").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:capsuleTabsOfficial
// CapsuleTabsOfficial 胶囊页签：点击分区后标题、说明与切换次数实时联动。
func CapsuleTabsOfficial() {
	cur := ui.NewSignal(0)
	changed := ui.NewSignal(0)
	sections := []string{"推荐", "新品", "热销", "折扣"}
	notes := []string{"为你精选的今日好物", "本周上新，抢先体验", "大家都在买的口碑商品", "限时折扣，满减叠加"}
	ui.Column().Style(s.Gap(12), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.CapsuleTabs(cur, sections,
			antmobile.CapsuleTabsOnChange(func(index int) { changed.Set(changed.Peek() + 1) }))
		ui.Dynamic(func() {
			i := cur.Get()
			ui.Column().Style(s.Gap(4), s.AlignSelf(s.Stretch)).Children(func() {
				ui.Text("当前分区："+sections[i]).Style(s.FontSize(14), s.FontWeight(600), s.TextColor(s.Palette.Text))
				ui.Text(notes[i]).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			})
		})
		ui.Text(func() string { return "切换次数：" + strconv.Itoa(changed.Get()) }).
			Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:indexBarOfficial
// IndexBarOfficial 索引条：点按或按住拖动切换当前索引，回显索引字母与分组城市。
func IndexBarOfficial() {
	cur := ui.NewSignal(0)
	letters := []string{"A", "B", "C", "D", "E", "F", "G"}
	groups := []string{
		"A · 安庆 · 鞍山", "B · 北京 · 保定", "C · 成都 · 重庆", "D · 大连 · 东莞",
		"E · 鄂州 · 恩施", "F · 福州 · 佛山", "G · 广州 · 桂林",
	}
	ui.Column().Style(s.Gap(10), s.AlignSelf(s.Stretch)).Children(func() {
		card := ui.Column().Style(
			s.AlignSelf(s.Stretch), s.Background(s.Palette.Surface), s.Radius(10),
			s.Padding(4, 8), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		)
		card.Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Stretch), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(8), s.Padding(10, 4)).Children(func() {
					ui.Text(func() string { return "当前索引：" + letters[cur.Get()] }).
						Style(s.FontSize(15), s.FontWeight(600), s.TextColor(s.Palette.Text))
					ui.Text(func() string { return "当前分组：" + groups[cur.Get()] }).
						Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
					ui.Text("点按右侧索引，或按住上下拖动。").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
				antmobile.IndexBar(cur, letters)
			})
		})
	})
}

// /sample

// sample:stepsOfficial
// StepsOfficial 步骤条：上一步 / 下一步按钮受控更新 Steps 的 current 信号。
func StepsOfficial() {
	cur := ui.NewSignal(1)
	names := []string{"填写信息", "确认订单", "在线支付", "完成"}
	ui.Column().Style(s.Gap(12), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.Steps(cur, []antmobile.Step{
			{Title: "填写信息", Description: "收件地址"},
			{Title: "确认订单", Description: "核对金额"},
			{Title: "在线支付", Description: "支付方式"},
			{Title: "完成", Description: "等待发货"},
		})
		ui.Text(func() string {
			return "第 " + strconv.Itoa(cur.Get()+1) + " / " + strconv.Itoa(len(names)) + " 步：" + names[cur.Get()]
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		ui.Dynamic(func() {
			curStep := cur.Get()
			ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
				antmobile.Button("上一步", antmobile.ButtonSize(antmobile.SizeSmall),
					antmobile.ButtonFill(antmobile.FillOutline),
					antmobile.ButtonDisabled(curStep <= 0),
					antmobile.ButtonOnClick(func() {
						if cur.Peek() > 0 {
							cur.Set(cur.Get() - 1)
						}
					}))
				antmobile.Button("下一步", antmobile.ButtonSize(antmobile.SizeSmall),
					antmobile.ButtonColor(antmobile.ColorPrimary),
					antmobile.ButtonDisabled(curStep >= len(names)-1),
					antmobile.ButtonOnClick(func() {
						if cur.Peek() < len(names)-1 {
							cur.Set(cur.Get() + 1)
						}
					}))
			})
		})
	})
}

// /sample

// sample:imageViewerOfficial
// ImageViewerOfficial 图片查看器：按钮打开，可横滑翻页，点右上角关闭按钮 / Esc / 轻点图片关闭并回显次数。
func ImageViewerOfficial() {
	open := ui.NewSignal(false)
	page := ui.NewSignal(0)
	closed := ui.NewSignal(0)
	// 离线可用的内联 SVG 插画（真实项目可改成自己的本地资源或远端 URL）。
	illustration := func(bg, accent string) string {
		return `<svg xmlns="http://www.w3.org/2000/svg" width="390" height="520" viewBox="0 0 390 520"><rect width="390" height="520" fill="` + bg + `"/><circle cx="285" cy="140" r="62" fill="` + accent + `" fill-opacity="0.8"/><path d="M0 430 L110 310 L200 390 L270 330 L390 420 L390 520 L0 520 Z" fill="#ffffff" fill-opacity="0.22"/><rect x="28" y="448" width="166" height="10" rx="5" fill="#ffffff" fill-opacity="0.85"/></svg>`
	}
	colors := [][2]string{{"#1677ff", "#13c2c2"}, {"#00b578", "#52c41a"}, {"#ff8f1f", "#fa541c"}}
	ui.Column().Style(s.Gap(10), s.AlignSelf(s.Stretch), s.Align(s.Start)).Children(func() {
		ui.Text("打开后可左右滑动切换 3 张图片；点右上角关闭按钮、按 Esc 或轻点图片关闭。").
			Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		antmobile.Button("查看图片", antmobile.ButtonColor(antmobile.ColorPrimary),
			antmobile.ButtonOnClick(func() { open.Set(true) }))
		ui.Text(func() string {
			if closed.Get() == 0 {
				return "查看器尚未关闭"
			}
			return "查看器已关闭 " + strconv.Itoa(closed.Get()) + " 次"
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		antmobile.ImageViewer(open, page, 3, func(i int) {
			antmobile.Image(illustration(colors[i][0], colors[i][1]),
				antmobile.ImageWidthDIP(390), antmobile.ImageHeightDIP(520),
				antmobile.ImageFit(antmobile.ImageFitContain))
		}, antmobile.ImageViewerOnClose(func() {
			open.Set(false)
			closed.Set(closed.Peek() + 1)
		}))
	})
}

// /sample

// sample:textAreaOfficial
// TextAreaOfficial 多行输入：TextAreaShowCount + TextAreaMaxLength(50)，实时回显字数。
func TextAreaOfficial() {
	text := ui.NewSignal("")
	ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.TextArea(text,
			antmobile.TextAreaPlaceholder("请输入反馈内容（最多 50 字）"),
			antmobile.TextAreaRows(4),
			antmobile.TextAreaMaxLength(50),
			antmobile.TextAreaShowCount(true),
			antmobile.TextAreaAriaLabel("反馈内容"),
		)
		ui.Text(func() string {
			n := len([]rune(text.Get()))
			return "已输入 " + strconv.Itoa(n) + " 字，还可输入 " + strconv.Itoa(50-n) + " 字"
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:checkboxOfficial
// CheckboxOfficial 全选复选框 + CheckboxGroup 子项：未选 / 半选 / 全选三态联动。
func CheckboxOfficial() {
	all := ui.NewSignal(false)
	sel := ui.NewSet(0)
	items := []string{"邮件通知", "短信通知", "站内信"}
	ui.Column().Style(s.Gap(12), s.AlignSelf(s.Stretch)).Children(func() {
		ui.Dynamic(func() {
			antmobile.Checkbox(all, "全选",
				antmobile.CheckboxIndeterminate(sel.Len() > 0 && sel.Len() < len(items)),
				antmobile.CheckboxOnChange(func() {
					if all.Get() {
						for i := range items {
							sel.Add(i)
						}
					} else {
						for i := range items {
							sel.Delete(i)
						}
					}
				}),
			)
		})
		antmobile.CheckboxGroup(sel, items,
			antmobile.CheckboxGroupAriaLabel("通知方式"),
			antmobile.CheckboxGroupOnChange(func(index int) {
				all.Set(sel.Len() == len(items))
			}),
		)
		ui.Text(func() string {
			n := sel.Len()
			if n == len(items) {
				return "已选 " + strconv.Itoa(n) + " / " + strconv.Itoa(len(items)) + " 项（全选）"
			}
			if n > 0 {
				return "已选 " + strconv.Itoa(n) + " / " + strconv.Itoa(len(items)) + " 项"
			}
			return "未选择任何通知方式"
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		ui.Text(func() string {
			if sel.Len() > 0 && sel.Len() < len(items) {
				return "全选框：半选（部分子项已选中）"
			}
			if sel.Len() == len(items) {
				return "全选框：已选中"
			}
			return "全选框：未选中"
		}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:selectorOfficial
// SelectorOfficial 单选卡片与多选卡片：均为等宽网格，选中结果实时回显。
func SelectorOfficial() {
	size := ui.NewSignal(1)
	sizes := []string{"小杯", "中杯", "大杯"}
	extra := ui.NewSet(0)
	extras := []string{"加珍珠", "加椰果", "少冰", "半糖"}
	ui.Column().Style(s.Gap(14), s.AlignSelf(s.Stretch)).Children(func() {
		ui.Text("单选 · 杯型（Selector 三列网格）").Style(s.FontSize(13), s.FontWeight(600), s.TextColor(s.Palette.Text))
		antmobile.Selector(size, sizes, antmobile.SelectorColumns(3))
		ui.Text(func() string {
			if size.Get() < 0 {
				return "杯型：未选择"
			}
			return "杯型：" + sizes[size.Get()]
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		ui.Text("多选 · 配料（SelectorMulti 两列网格）").Style(s.FontSize(13), s.FontWeight(600), s.TextColor(s.Palette.Text))
		antmobile.SelectorMulti(extra, extras, antmobile.SelectorColumns(2))
		ui.Text(func() string {
			names := make([]string, 0, len(extras))
			for i, name := range extras {
				if extra.Has(i) {
					names = append(names, name)
				}
			}
			if len(names) == 0 {
				return "配料：未选择"
			}
			return "配料：" + strings.Join(names, "、")
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:sliderOfficial
// SliderOfficial 受控滑块：拖动或键盘方向键调整音量，按钮写回信号并回显数值。
func SliderOfficial() {
	volume := ui.NewSignal(40.0)
	ui.Column().Style(s.Gap(10), s.AlignSelf(s.Stretch)).Children(func() {
		ui.Text(func() string {
			return "当前音量：" + strconv.Itoa(int(volume.Get())) + " / 100"
		}).Style(s.FontSize(14), s.FontWeight(600), s.TextColor(s.Palette.Text))
		antmobile.Slider(volume,
			antmobile.SliderRange(0, 100),
			antmobile.SliderStep(5),
			antmobile.SliderAriaLabel("音量"),
		)
		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			antmobile.Button("静音", antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonFill(antmobile.FillOutline),
				antmobile.ButtonOnClick(func() { volume.Set(0) }))
			antmobile.Button("重置 40", antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonFill(antmobile.FillOutline),
				antmobile.ButtonOnClick(func() { volume.Set(40) }))
			ui.Text("拖动滑块或聚焦后按方向键调整").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
	})
}

// /sample

// sample:stepperOfficial
// StepperOfficial 受控步进器：范围 1–5、步长 1，加减按钮调整并回显数量。
func StepperOfficial() {
	qty := ui.NewSignal(2.0)
	ui.Column().Style(s.Gap(10), s.AlignSelf(s.Stretch), s.Align(s.Start)).Children(func() {
		ui.Text(func() string {
			return "购买数量：" + strconv.Itoa(int(qty.Get()))
		}).Style(s.FontSize(14), s.FontWeight(600), s.TextColor(s.Palette.Text))
		antmobile.Stepper(qty,
			antmobile.StepperRange(1, 5),
			antmobile.StepperStep(1),
			antmobile.StepperAriaLabel("购买数量"),
		)
		ui.Text(func() string {
			if qty.Get() >= 5 {
				return "已达上限 5 件"
			}
			if qty.Get() <= 1 {
				return "已达下限 1 件"
			}
			return "范围 1–5 件，点击减少 / 增加按钮调整"
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:rateOfficial
// RateOfficial 受控评分：Rate 整星与 RateFloat 半星各自回显当前分值。
func RateOfficial() {
	stars := ui.NewSignal(3)
	half := ui.NewSignal(3.5)
	ui.Column().Style(s.Gap(14), s.AlignSelf(s.Stretch)).Children(func() {
		ui.Text("整星评分（Rate）").Style(s.FontSize(13), s.FontWeight(600), s.TextColor(s.Palette.Text))
		ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
			antmobile.Rate(stars, antmobile.RateCount(5), antmobile.RateClearable(true),
				antmobile.RateAriaLabel("整星评分"))
			ui.Text(func() string {
				if stars.Get() == 0 {
					return "当前评分：未评分"
				}
				return "当前评分：" + strconv.Itoa(stars.Get()) + " 星"
			}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		})
		ui.Text("半星评分（RateFloat + RateAllowHalf）").Style(s.FontSize(13), s.FontWeight(600), s.TextColor(s.Palette.Text))
		ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
			antmobile.RateFloat(half, antmobile.RateCount(5), antmobile.RateAllowHalf(true), antmobile.RateClearable(true),
				antmobile.RateAriaLabel("半星评分"))
			ui.Text(func() string {
				if half.Get() == 0 {
					return "当前评分：未评分"
				}
				return "当前评分：" + strconv.FormatFloat(half.Get(), 'f', 1, 64) + " 星"
			}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		})
		ui.Text("点击星星评分，再点当前分值清零；聚焦后 ←/→ 按 1 星或 0.5 星步进，Home / End 跳边界，Backspace 清零。").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:pickerViewOfficial
// PickerViewOfficial 内嵌单列滚轮：点按可见选项或上下拖动，实时回显当前选择。
func PickerViewOfficial() {
	val := ui.NewSignal(1)
	options := []string{"周一", "周二", "周三", "周四", "周五", "周六", "周日"}
	ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
		ui.Text(func() string {
			return "当前选择：" + options[val.Get()]
		}).Style(s.FontSize(14), s.FontWeight(600), s.TextColor(s.Palette.Text))
		antmobile.PickerView(val, options, antmobile.PickerAriaLabel("星期"))
		ui.Text("点击可见选项，或在滚轮上上下拖动后松手；聚焦后也可用 ↑ / ↓ 与 Home / End 切换。").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:cascadePickerViewOfficial
// CascadePickerViewOfficial 内嵌级联滚轮：切换省份后，城市 / 区县子列选项联动更新。
func CascadePickerViewOfficial() {
	top := ui.NewSignal(0)
	data := []antmobile.CascaderOptionData{
		{Label: "浙江", Children: []antmobile.CascaderOptionData{
			{Label: "杭州", Children: []antmobile.CascaderOptionData{{Label: "西湖"}, {Label: "滨江"}}},
			{Label: "宁波", Children: []antmobile.CascaderOptionData{{Label: "海曙"}}},
		}},
		{Label: "江苏", Children: []antmobile.CascaderOptionData{
			{Label: "南京", Children: []antmobile.CascaderOptionData{{Label: "玄武"}, {Label: "鼓楼"}}},
			{Label: "苏州", Children: []antmobile.CascaderOptionData{{Label: "姑苏"}}},
		}},
	}
	ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
		ui.Text(func() string {
			return "当前省份：" + data[top.Get()].Label
		}).Style(s.FontSize(14), s.FontWeight(600), s.TextColor(s.Palette.Text))
		antmobile.CascadePickerViewWith(top, data, antmobile.CascadeAriaLabels([]string{"省份", "城市", "区县"}))
		ui.Text("先点省份切换城市列，再点城市切换区县列。").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:emptyOfficial
// EmptyOfficial 空状态：自定义描述 + EmptyOnClick 点击回调，点按空状态区域计数。
func EmptyOfficial() {
	hits := ui.NewSignal(0)
	ui.Column().Style(s.Gap(6), s.AlignSelf(s.Stretch), s.Align(s.Center)).Children(func() {
		antmobile.Empty(
			antmobile.EmptyDescription("暂无收藏，点击空状态区域试试"),
			antmobile.EmptyOnClick(func() { hits.Set(hits.Peek() + 1) }),
		)
		ui.Text(func() string {
			if hits.Get() == 0 {
				return "尚未点击空状态"
			}
			return "已点击空状态 " + strconv.Itoa(hits.Get()) + " 次"
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:resultOfficial
// ResultOfficial 结果状态：成功 / 失败 / 等待三态切换，结果区按钮可点击并回显次数。
func ResultOfficial() {
	status := ui.NewSignal(0)
	hits := ui.NewSignal(0)
	ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
		ui.Row().Style(s.Gap(6), s.Wrap(true), s.Align(s.Center)).Children(func() {
			antmobile.Button("成功", antmobile.ButtonSize(antmobile.SizeMini), antmobile.ButtonFill(antmobile.FillOutline),
				antmobile.ButtonOnClick(func() { status.Set(0) }))
			antmobile.Button("失败", antmobile.ButtonSize(antmobile.SizeMini), antmobile.ButtonFill(antmobile.FillOutline),
				antmobile.ButtonOnClick(func() { status.Set(1) }))
			antmobile.Button("等待", antmobile.ButtonSize(antmobile.SizeMini), antmobile.ButtonFill(antmobile.FillOutline),
				antmobile.ButtonOnClick(func() { status.Set(2) }))
		})
		ui.Dynamic(func() {
			switch status.Get() {
			case 1:
				antmobile.Result("支付失败",
					antmobile.ResultStatus(antmobile.ErrorBlockDisconnected),
					antmobile.ResultDescription("银行卡余额不足，请更换支付方式"),
					antmobile.ResultButtons(func() {
						ui.Row().Style(s.Gap(8), s.Justify(s.Center), s.MarginTop(16)).Children(func() {
							antmobile.Button("重新支付", antmobile.ButtonSize(antmobile.SizeSmall),
								antmobile.ButtonColor(antmobile.ColorPrimary),
								antmobile.ButtonOnClick(func() {
									hits.Set(hits.Peek() + 1)
									status.Set(2)
								}))
						})
					}),
				)
			case 2:
				antmobile.Result("等待支付",
					antmobile.ResultStatus(antmobile.ErrorBlockBusy),
					antmobile.ResultDescription("订单已创建，请在 30 分钟内完成支付"),
					antmobile.ResultButtons(func() {
						ui.Row().Style(s.Gap(8), s.Justify(s.Center), s.MarginTop(16)).Children(func() {
							antmobile.Button("模拟支付成功", antmobile.ButtonSize(antmobile.SizeSmall),
								antmobile.ButtonColor(antmobile.ColorPrimary),
								antmobile.ButtonOnClick(func() {
									hits.Set(hits.Peek() + 1)
									status.Set(0)
								}))
						})
					}),
				)
			default:
				antmobile.Result("支付成功",
					antmobile.ResultStatus(antmobile.ErrorBlockDefault),
					antmobile.ResultDescription("订单已提交，预计明天送达"),
					antmobile.ResultButtons(func() {
						ui.Row().Style(s.Gap(8), s.Justify(s.Center), s.MarginTop(16)).Children(func() {
							antmobile.Button("查看订单", antmobile.ButtonSize(antmobile.SizeSmall),
								antmobile.ButtonColor(antmobile.ColorPrimary),
								antmobile.ButtonOnClick(func() { hits.Set(hits.Peek() + 1) }))
						})
					}),
				)
			}
		})
		ui.Text(func() string {
			if hits.Get() == 0 {
				return "操作按钮尚未点击；上方按钮可切换结果状态"
			}
			return "已点击操作按钮 " + strconv.Itoa(hits.Get()) + " 次"
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:passcodeOfficial
// PasscodeOfficial 验证码输入三种形态：密码点、明文、错误描边；支持键盘输入、退格与重置。
func PasscodeOfficial() {
	code := ui.NewSignal("")
	plain := ui.NewSignal("12")
	bad := ui.NewSignal("000000")
	ui.Column().Style(s.Gap(10), s.AlignSelf(s.Stretch)).Children(func() {
		ui.Text("密码点（默认掩码）").Style(s.FontSize(13), s.FontWeight(600), s.TextColor(s.Palette.Text))
		antmobile.PasscodeInput(code,
			antmobile.PasscodeLength(6),
			antmobile.PasscodePassword(true),
			antmobile.PasscodeAriaLabel("支付密码"),
		)
		ui.Text("明文显示").Style(s.FontSize(13), s.FontWeight(600), s.TextColor(s.Palette.Text))
		antmobile.PasscodeInput(plain,
			antmobile.PasscodeLength(4),
			antmobile.PasscodePlain(true),
			antmobile.PasscodeAriaLabel("明文验证码"),
		)
		ui.Text("错误态（红色描边 + 抖动）").Style(s.FontSize(13), s.FontWeight(600), s.TextColor(s.Palette.Text))
		antmobile.PasscodeInput(bad,
			antmobile.PasscodeLength(6),
			antmobile.PasscodeError(true),
			antmobile.PasscodeAriaLabel("错误示例"),
		)
		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			antmobile.Button("重置验证码", antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonFill(antmobile.FillOutline),
				antmobile.ButtonOnClick(func() {
					code.Set("")
					plain.Set("")
				}))
			ui.Text(func() string {
				return "密码 " + strconv.Itoa(len([]rune(code.Get()))) + " 位 · 明文 " + strconv.Itoa(len([]rune(plain.Get()))) + " 位"
			}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		})
	})
}

// /sample

// sample:floatingBubbleOfficial
// FloatingBubbleOfficial 悬浮气泡：按住拖动改变位置（松手不触发点击），点按气泡计数。
func FloatingBubbleOfficial() {
	clicks := ui.NewSignal(0)
	last := ui.NewSignal("尚未拖动")
	ui.Column().Style(s.Gap(10), s.AlignSelf(s.Stretch)).Children(func() {
		ui.Text(func() string { return "点击次数：" + strconv.Itoa(clicks.Get()) }).
			Style(s.FontSize(14), s.FontWeight(600), s.TextColor(s.Palette.Text))
		ui.Text(func() string { return "位置：" + last.Get() }).
			Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		host := ui.Box().Style(
			s.Height(240), s.AlignSelf(s.Stretch), s.Background(s.Palette.Surface),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(12), s.Padding(10),
		)
		host.Children(func() {
			antmobile.FloatingBubble(
				antmobile.FloatingBubbleAxis("xy"),
				antmobile.FloatingBubbleOnClick(func() { clicks.Set(clicks.Peek() + 1) }),
				antmobile.FloatingBubbleOnOffsetChange(func(x, y float32) {
					last.Set("x=" + strconv.Itoa(int(x)) + "，y=" + strconv.Itoa(int(y)))
				}),
			).Label("悬浮气泡")
		})
		ui.Text("点按气泡计数；按住拖动松手后气泡停在新位置。").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample
