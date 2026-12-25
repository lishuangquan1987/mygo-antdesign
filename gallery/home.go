package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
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
	"EditableText":   ant.Edit,
	"DateRangeInput": ant.IconCalendar, "RangeCalendar": ant.IconCalendar,
	"OneTimeCodeInput": ant.Check, "ShortcutRecorder": ant.Setting, "PreviewCard": ant.Eye,
}

// homePage 组件总览（对齐 ant.design/components）：标题 + 说明 +
// 按类别分区的组件卡片栅格（图标 + 中文名 + 英文名，点击进入控件页）。
// 本项目有而 antd 没有的控件卡片带「MyGo」角标（对齐 antd 给新组件
// 标版本号的形制）。窄屏收紧页面内边距（水平 16px，桌面 40px）。
//
// query 是触发本次构建的搜索词（pageKey 已随搜索词重建本页）；窗口宽度
// 经内层 ui.DynamicOn 跟随：宽屏拖拽窗口时卡片列数 / 宽度重新铺满，不必
// 切主题。滚动位置存 homeScroll，主题重建根视图后仍停在原处。
func (g *Gallery) homePage(query string) {
	c := ui.Current()
	ui.DynamicOn(func() int { return int(c.Size().Get().Width) }, func(width int) {
		c := ui.Current()
		t := ui.Untrack(c.Theme)
		narrow := width > 0 && width < narrowBreakpoint
		// 桌面与控件页页头/内容共用同一水平留白 (t.Space(6)=24)，不再 40 vs 16。
		padY, padX := t.Space(8), t.Space(6)
		if narrow {
			padY, padX = t.Space(4), t.Space(4)
		}

		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(g.homeScroll).Children(func() {
			col := ui.Column().Style(s.Width(s.Fill), s.Padding(padY, padX), s.Gap(t.Space(6)))

			col.Children(func() {
				// 页头：标题 + 说明。
				head := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
				head.Children(func() {
					ui.Text("组件总览").Style(s.FontSize(t.Rem(1.71)), s.FontWeight(600), s.TextColor(s.Palette.Text))
					ui.Text("mygo-antdesign 为 MyGo 原生 UI 提供 Ant Design 风格控件：换肤 MyGo 原生控件、补齐 antd 有而 MyGo 无的控件；全部控件亮暗双主题、标准/紧凑双密度，配真实代码示例。").
						Style(s.TextColor(s.Palette.TextMuted), s.FontSize(fontAt(t, 0.9)))
				})
			})

			col.Children(func() {
				// 全局工具条：总览页与控件页共用同一套主题/尺寸/对比开关，
				// 否则从总览页无法切换亮暗或进入并排对比（必须先点进某个控件）。
				strip := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(3), t.Space(4)), s.Background(s.Palette.Surface), s.Radius(t.Radius+t.Space(0.5)), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
				strip.Children(func() { g.tools(false) })
			})

			// 按类别分区：类别名 + 数量 + 卡片栅格（antd 组件总览形制）。
			pages := g.filtered(query)
			if len(pages) == 0 {
				// 搜索无结果：总览区给出空状态提示，避免页头与工具条下方
				// 大片空白（与控件页未命中时的空状态一致）。
				col.Children(func() {
					box := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(16), 0), s.Align(s.Center))
					box.Children(func() {
						g.noMatchEmpty()
					})
				})
				return
			}
			cardW := g.overviewCardWidth(t, float32(width))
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
					secHead := ui.Row().Style(s.Align(s.Center), s.Gap(t.Space(2)))
					secHead.Children(func() {
						ui.Text(string(cat)).Style(s.FontSize(t.Rem(1.29)), s.FontWeight(600), s.TextColor(s.Palette.Text))
						ui.Textf("%d", len(group)).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(fontAt(t, 0.78)))
					})

					row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Wrap(true))
					row.Children(func() {
						for _, p := range group {
							g.overviewCard(p, cat, cardW)
						}
					})
				})
			}
		})
	})
}

// overviewCardWidth 计算总览卡片宽度：按窗口可用宽度选列数，让卡片正好
// 铺满一行，右侧不留大片空白。
// 宽屏每列不小于 210px；窄屏（手机）降到 160px 走两列——一列时每张卡片
// 独占一行、120px 高，7 张「通用」卡片就占掉一整屏，滚动成本过高。
// 窄屏没有固定侧栏，不能预留侧栏宽度——否则手机上卡片被挤成只剩图标的
// 一条，中文名/英文名全部裁掉。窄屏同时按收紧后的页面内边距（Space(4)）
// 计算可用宽度。winW 是本次构建时的窗口宽度（DIP）。
func (g *Gallery) overviewCardWidth(t *ui.Theme, winW float32) float32 {
	w := winW
	// 与宽屏侧栏实际宽度保持一致：sidebarWidth 在紧凑档（Space=3 时
	// t.Space(64)=192）会把宽度钳到至少 232 DIP，这里不能直接用
	// t.Space(64)，否则卡片按偏大的可用宽度排布，实际放不下而提前换行、
	// 右侧留下大片空白。
	side := sidebarWidth(t)
	pad := t.Space(6)
	minCol := float32(210)
	if t.FontSize > 14 {
		// 「大」尺寸把字号抬到 16px；侧栏同时封顶 280 后，若最小列宽仍按 210
		// 计算，1280 首页会从 3 列（约 290px）跳成 4 列（约 214px），长名称被
		// 截成「大文本缓…」。最小列宽随字号同比放大（16px → 240），保持卡片
		// 足以容纳中文名 + 英文名。
		minCol = minCol * t.FontSize / 14
	}
	if g.narrow() {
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
func (g *Gallery) overviewCard(p samples.ControlPage, cat samples.Category, width float32) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	cardH, cardPad, iconSize := t.Space(30), t.Space(4), t.Space(6)
	if g.narrow() {
		cardH, cardPad, iconSize = t.Space(18), t.Space(3), t.Space(5)
	}
	// hover 浮起（主色描边 + 阴影）交给 s.Hover，移入 / 移出由引擎处理，
	// 不再轮询 Hovered()。
	card := ui.ButtonBase().Style(
		s.Width(width), s.Height(cardH), s.Padding(cardPad), s.Radius(t.Radius+t.Space(0.5)),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Align(s.Center), s.Gap(t.Space(2)),
		s.Hover(
			s.BorderColor(s.Palette.Accent.Alpha(0.6)),
			s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 8, Spread: 0, Color: s.Palette.Text.Alpha(0.10)}),
		),
	)
	card.Children(func() {
		ic := pageIcon[p.Name]
		if ic == "" {
			ic = catIcon[cat]
		}
		ant.Icon(ic, ant.IconSizeDIP(iconSize), ant.IconColor(s.Palette.Accent))
		name := ui.Column().Style(s.Gap(0), s.Grow(1))
		name.Children(func() {
			title := ui.Row().Style(s.Align(s.Center), s.Gap(t.Space(1)))
			title.Children(func() {
				ui.Text(pageHeading(p.Name)).
					Style(s.FontSize(fontAt(t, 0.9)), s.FontWeight(600), s.TextColor(s.Palette.Text), s.SingleLine(true))
				// MyGo 角标在窄卡片里会挤掉中文名，两列排布下只保留中文名 + 英文名。
				if samples.IsMyGoOnly(p.Name) && !g.narrow() {
					ant.Tag("MyGo", ant.TagPrimary())
				}
			})
			// 非英文页名（IDE 风格→IDE 布局示例）不再把近义中文名当双语副标题，
			// 只显示一个名称（与页头 / 侧栏一致）。
			if isASCIIPageName(p.Name) {
				ui.Text(p.Name).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(fontAt(t, 0.72)), s.SingleLine(true))
			}
		})
	})
	card.OnClick(func() {
		g.searchOrigin = "" // 主动点选结果后清空搜索不回跳
		g.selected.Set(p.Name)
		g.codeTab.Set(0)
		writeHashPage(p.Name) // wasm 在线预览：深链同步（与侧栏导航项一致，桌面为 no-op）
	})
}
