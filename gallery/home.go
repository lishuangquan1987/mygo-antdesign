package main

import (
	"github.com/egoist/mygo/ui"
	"github.com/lishuangquan1987/mygo-antdesign/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/samples"
)

// catIcon 分类图标（图标库为 antd outlined 子集；未收录的组件图标
// 在卡片上回退到分类图标）。
var catIcon = map[samples.Category]string{
	samples.CatGeneral:  ant.Appstore,
	samples.CatLayout:   ant.Menu,
	samples.CatNav:      ant.IconExport,
	samples.CatInput:    ant.Edit,
	samples.CatDisplay:  ant.Picture,
	samples.CatFeedback: ant.Bell,
	samples.CatOther:    ant.More,
}

// pageIcon 组件页图标（对齐 antd 组件总览「每组件一图标」的形制；
// 按可用图标近似映射，未列出的组件回退分类图标）。
var pageIcon = map[string]string{
	"Button": ant.Appstore, "FloatButton": ant.Plus, "Title": ant.File,
	"Paragraph": ant.File, "Code": ant.File,
	"Link": ant.IconExport, "Divider": ant.Minus,
	"Split": ant.Menu,
	"Affix": ant.Lock, "BorderBeam": ant.Star, "IDE 风格": ant.Setting,
	"Anchor": ant.IconExport, "Breadcrumb": ant.Right, "Dropdown": ant.Down,
	"Pagination": ant.Left, "Steps": ant.Right, "Tabs": ant.Folder,
	"Sidebar": ant.Menu,
	"Input":   ant.Edit, "TextArea": ant.Edit, "SearchInput": ant.Search,
	"NumberInput":  ant.Edit,
	"DecimalInput": ant.Edit, "DateInput": ant.IconCalendar,
	"TimeInput": ant.IconCalendar, "Calendar": ant.IconCalendar, "Form": ant.Edit,
	"Autocomplete": ant.Search, "Mentions": ant.User, "Checkbox": ant.Check,
	"CheckboxGroup": ant.Check, "Radio": ant.Check, "Switch": ant.Check,
	"Toggle": ant.Check, "ToggleGroup": ant.Check, "Slider": ant.Filter,
	"RangeSlider": ant.Filter, "Rating": ant.Star, "Segmented": ant.Filter,
	"Select": ant.Down, "TokenField": ant.More, "Cascader": ant.Folder,
	"TreeSelect": ant.Folder, "Tree": ant.Folder, "Upload": ant.IconUpload,
	"Transfer": ant.IconExport, "ColorPicker": ant.Eye, "ColorWell": ant.Eye,
	"Avatar": ant.User, "Badge": ant.InfoCircle, "Card": ant.Appstore,
	"Carousel": ant.Picture, "Collapse": ant.Down, "Collapsible": ant.Down,
	"Accordion": ant.Down, "Descriptions": ant.File, "Empty": ant.InfoCircle,
	"Image": ant.Picture, "RemoteImage": ant.Picture, "List": ant.Menu,
	"Popover": ant.InfoCircle, "QRCode": ant.Appstore, "Statistic": ant.File,
	"Table": ant.Filter, "Tag": ant.More, "Timeline": ant.Menu,
	"Tooltip": ant.InfoCircle, "Tour": ant.QuestionCircle, "Meter": ant.Filter,
	"Markdown": ant.File, "CodeEditor": ant.File, "ChartPlot": ant.Picture,
	"RichTextEditor": ant.Edit, "GridView": ant.Appstore,
	"Alert": ant.InfoCircle, "Drawer": ant.Menu, "Message": ant.Mail,
	"Modal": ant.Appstore, "Notification": ant.IconNotification,
	"Popconfirm": ant.QuestionCircle, "ContextMenu": ant.More,
	"Confirm": ant.QuestionCircle, "Progress": ant.IconLoading, "Spinner": ant.IconLoading,
	"Result": ant.Check, "Skeleton": ant.Picture, "Watermark": ant.Picture,
	"Theme": ant.Setting, "BackButton": ant.Left, "DiffView": ant.File,
	"Scroll": ant.Menu, "Toolbar": ant.Menu, "FindBar": ant.Search,
	"EditableText": ant.Edit,
}

// homePage 组件总览（对齐 ant.design/components）：标题 + 说明 +
// 按类别分区的组件卡片栅格（图标 + 中文名 + 英文名，点击进入控件页）。
// 本项目有而 antd 没有的控件卡片带「MyGo」角标（对齐 antd 给新组件
// 标版本号的形制）。窄屏收紧页面内边距（水平 16px，桌面 40px）。
func (g *Gallery) homePage(c *ui.Context) {
	t := c.Theme()
	padY, padX := t.Space(8), t.Space(10)
	if g.narrow(c) {
		padY, padX = t.Space(4), t.Space(4)
	}

	ui.Scroll(c).Fill().Children(func() {
		col := ui.Column(c).FillWidth().Padding(padY, padX).Gap(t.Space(6))

		// 页头：标题 + 说明。
		col.Children(func() {
			head := ui.Column(c).FillWidth().Gap(t.Space(2))
			head.Children(func() {
				ui.Text(c, "组件总览").FontSize(t.Rem(1.71)).FontWeight(600).TextColor(t.Text)
				ui.Text(c, "mygo-antdesign 为 MyGo 原生 UI 提供 Ant Design 风格控件：换肤 MyGo 原生控件、补齐 antd 有而 MyGo 无的控件；全部控件亮暗双主题、标准/紧凑双密度，配真实代码示例。").
					TextColor(t.TextMuted).FontSize(fontAt(t, 0.9))
			})
		})

		// 全局工具条：总览页与控件页共用同一套主题/尺寸/对比开关，
		// 否则从总览页无法切换亮暗或进入并排对比（必须先点进某个控件）。
		col.Children(func() {
			strip := ui.Column(c).FillWidth().
				Padding(t.Space(3), t.Space(4)).
				Background(t.Surface).
				Radius(t.Radius+t.Space(0.5)).
				Border(1, t.Border)
			strip.Children(func() { g.tools(c, false) })
		})

		// 按类别分区：类别名 + 数量 + 卡片栅格（antd 组件总览形制）。
		pages := g.filtered()
		cardW := g.overviewCardWidth(c, t)
		for _, cat := range samples.CategoryOrder {
			var group []samples.ControlPage
			for _, p := range pages {
				if p.Category == cat {
					group = append(group, p)
				}
			}
			if len(group) == 0 {
				continue
			}
			col.Children(func() {
				secHead := ui.Row(c).AlignItems(ui.Center).Gap(t.Space(2))
				secHead.Children(func() {
					ui.Text(c, string(cat)).FontSize(t.Rem(1.29)).FontWeight(600).TextColor(t.Text)
					ui.Textf(c, "%d", len(group)).TextColor(t.TextMuted).FontSize(fontAt(t, 0.78))
				})

				row := ui.Row(c).FillWidth().Gap(t.Space(3)).Wrap()
				row.Children(func() {
					for _, p := range group {
						g.overviewCard(c, p, cat, cardW)
					}
				})
			})
		}
	})
}

// overviewCardWidth 计算总览卡片宽度：按窗口可用宽度选列数，让卡片正好
// 铺满一行，右侧不留大片空白。
// 宽屏每列不小于 210px；窄屏（手机）降到 160px 走两列——一列时每张卡片
// 独占一行、120px 高，7 张「通用」卡片就占掉一整屏，滚动成本过高。
// 窄屏没有固定侧栏，不能预留侧栏宽度——否则手机上卡片被挤成只剩图标的
// 一条，中文名/英文名全部裁掉。窄屏同时按收紧后的页面内边距（Space(4)）
// 计算可用宽度。
func (g *Gallery) overviewCardWidth(c *ui.Context, t *ui.Theme) float32 {
	w, _ := c.Size()
	side := t.Space(64)
	pad := t.Space(10)
	minCol := float32(210)
	if g.narrow(c) {
		side = 0
		pad = t.Space(4)
		minCol = 160
	}
	avail := w - side - 2*pad
	gap := t.Space(3)
	for cols := 5; cols >= 2; cols-- {
		cw := (avail - float32(cols-1)*gap) / float32(cols)
		if cw >= minCol {
			return cw
		}
	}
	return avail
}

// overviewCard 组件总览的一张卡片：图标 + 中文名 + 英文名（+ MyGo 角标）。
// hover 浮起（主色描边 + 阴影），点击进入控件页。
// 窄屏卡片矮一档（72px，宽屏 120px）、图标与内边距同步收紧，两列排布下
// 一屏能看全一个分类。
func (g *Gallery) overviewCard(c *ui.Context, p samples.ControlPage, cat samples.Category, width float32) {
	t := c.Theme()
	cardH, cardPad, iconSize := t.Space(30), t.Space(4), t.Space(6)
	if g.narrow(c) {
		cardH, cardPad, iconSize = t.Space(18), t.Space(3), t.Space(5)
	}
	card := ui.ButtonBase(c).Width(width).
		Height(cardH).
		Padding(cardPad).
		Radius(t.Radius+t.Space(0.5)).
		Background(t.Surface).
		Border(1, t.Border).
		AlignItems(ui.Center).
		Gap(t.Space(2))
	if p.Name == g.selected {
		card.Border(1, t.Accent)
		card.Shadow(0, 2, 8, 0, t.Accent.Alpha(0.15))
	}
	if card.Hovered() {
		card.Border(1, t.Accent.Alpha(0.6))
		card.Shadow(0, 2, 8, 0, t.Text.Alpha(0.10))
	}
	card.Children(func() {
		ic := pageIcon[p.Name]
		if ic == "" {
			ic = catIcon[cat]
		}
		ant.Icon(c, ic, ant.IconSizeDIP(iconSize), ant.IconColor(t.Accent))
		name := ui.Column(c).Gap(0).Grow(1)
		name.Children(func() {
			title := ui.Row(c).AlignItems(ui.Center).Gap(t.Space(1))
			title.Children(func() {
				ui.Text(c, samples.PageZh(p.Name)).
					FontSize(fontAt(t, 0.9)).FontWeight(600).TextColor(t.Text).SingleLine()
				// MyGo 角标在窄卡片里会挤掉中文名，两列排布下只保留中文名 + 英文名。
				if samples.IsMyGoOnly(p.Name) && !g.narrow(c) {
					ant.Tag(c, "MyGo", ant.TagPrimary())
				}
			})
			ui.Text(c, p.Name).TextColor(t.TextMuted).FontSize(fontAt(t, 0.72)).SingleLine()
		})
	})
	if card.Clicked() {
		g.selected = p.Name
		g.codeTab = 0
		writeHashPage(p.Name) // wasm 在线预览：深链同步（与侧栏导航项一致，桌面为 no-op）
	}
}
