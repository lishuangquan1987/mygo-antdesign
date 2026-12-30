package antmobile

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mobile "github.com/egoist/mygo/ui/mobile"
)

// WaterMark / ImageViewer / IndexBar（antd-mobile v5.43.0 M3，
// docs/design/16 §6.4）。独立实现，不导入 ant 包。

// WaterMarkOption 定制水印。
type WaterMarkOption func(*waterMarkConfig)

type waterMarkConfig struct {
	rotation float32 // 旋转角度（度，正顺时针；默认 -22 逆时针 22°）
	opacity  float32 // 0–1（默认 0.15）
	gapX     float32 // 水平间距（DIP）
	gapY     float32 // 垂直间距
}

// WaterMarkRotation 覆盖旋转角度（度；0–360）。
func WaterMarkRotation(deg float32) WaterMarkOption {
	return func(c *waterMarkConfig) { c.rotation = deg }
}

// WaterMarkOpacity 覆盖不透明度（0–1；默认 0.15）。
func WaterMarkOpacity(o float32) WaterMarkOption { return func(c *waterMarkConfig) { c.opacity = o } }

// WaterMarkGap 覆盖平铺间距（DIP；默认水平 24、垂直 48）。
func WaterMarkGap(x, y float32) WaterMarkOption {
	return func(c *waterMarkConfig) { c.gapX, c.gapY = x, y }
}

// waterMarkDefaults 水印默认参数（antd-mobile 组件基准）。
var waterMarkDefaults = waterMarkConfig{rotation: -22, opacity: 0.15, gapX: 24, gapY: 48}

// 水印平铺单元尺寸（antd-mobile water-mark.js width/height 默认 120×64）。
const (
	waterMarkTileW = float32(120)
	waterMarkTileH = float32(64)
)

// WaterMark 平铺文字水印（铺满父容器、不拦截输入）：
//
//	antmobile.WaterMark(func() { /* 页面内容 */ }, antmobile.WaterMarkGap(100, 80))
func WaterMark(content func(), text string, opts ...WaterMarkOption) ui.Element {
	cfg := waterMarkDefaults
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	// 选项可来自任意配置：非有限 / 越界值归一到安全默认，否则下面的平铺
	// 循环会因步距 0/负数/NaN 不前进（死循环），或让画笔收到 NaN 几何。
	if math.IsNaN(float64(cfg.rotation)) || math.IsInf(float64(cfg.rotation), 0) {
		cfg.rotation = waterMarkDefaults.rotation
	}
	if math.IsNaN(float64(cfg.opacity)) || math.IsInf(float64(cfg.opacity), 0) {
		cfg.opacity = waterMarkDefaults.opacity
	}
	if cfg.opacity < 0 {
		cfg.opacity = 0
	} else if cfg.opacity > 1 {
		cfg.opacity = 1
	}
	host := ui.Box().Style(s.Position(s.Relative), s.AlignSelf(s.Stretch), s.Grow(1), s.Shrink(1))
	host.Children(func() {
		content()
		// 水印层：DrawOver 铺满宿主、不拦截输入（PointerEvents 不注册点击）。
		// 与 ant.Watermark 同一绘制约定：在 DrawOver 回调内用画笔排版
		// （构建期预排的 TextLayout 不保证绘制期有效），并先 Clip 到宿主矩形。
		host.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			const fontSize = float32(14) // 水印字号（antd-mobile 组件基准）
			// antd water-mark.js 默认 fontColor rgba(0,0,0,.15)（黑白无关），
			// WaterMarkOpacity 覆盖其透明度。
			color := overlayBlack(cfg.opacity)
			// 平铺步距 = tile 尺寸 + gap（antd: gapX+width × gapY+height）。
			// 步距必须为正的有限值：负 gap 导致 step <= 0/NaN/±Inf 时回退到
			// 默认间距（仍允许 gap > -tile 的重叠平铺）。仅「正但极小」的
			// 步距同样危险（如 -tile+0.02 会让循环次数暴涨卡死 UI），所以
			// 下限压到半个 tile（仍保留最多 50% 的负 gap 重叠）。
			stepX := waterMarkTileW + cfg.gapX
			stepY := waterMarkTileH + cfg.gapY
			if !(stepX > 0) || math.IsInf(float64(stepX), 0) {
				stepX = waterMarkTileW + waterMarkDefaults.gapX
			}
			if !(stepY > 0) || math.IsInf(float64(stepY), 0) {
				stepY = waterMarkTileH + waterMarkDefaults.gapY
			}
			if stepX < waterMarkTileW/2 {
				stepX = waterMarkTileW / 2
			}
			if stepY < waterMarkTileH/2 {
				stepY = waterMarkTileH / 2
			}
			p.Clip(r, 0, func() {
				line := p.ShapeText(text, s.FontSize(fontSize), 0)
				// 旋转平铺：每块文字在 120×64 tile 中居中，绕 tile 中心旋转
				// cfg.rotation 度（默认 -22，与 antd-mobile 的 rotate 同向）。
				for y := r.Y - stepY; y < r.Y+r.H+stepY; y += stepY {
					for x := r.X - stepX; x < r.X+r.W+stepX; x += stepX {
						cx, cy := x+waterMarkTileW/2, y+waterMarkTileH/2
						p.Transform(ui.Rotation(cfg.rotation).Around(cx, cy), func() {
							p.Text(line, cx-line.Width/2, cy-line.Height/2, color)
						})
					}
				}
			})
		})
	})
	return host
}

// ImageViewerOption 定制图片查看器。
type ImageViewerOption func(*viewerConfig)

type viewerConfig struct {
	onClose       func()
	onIndexChange func(index int)
}

// ImageViewerOnClose 关闭回调。
func ImageViewerOnClose(fn func()) ImageViewerOption { return func(c *viewerConfig) { c.onClose = fn } }

// ImageViewerOnIndexChange 当前有效页索引变化回调（对应 antd-mobile
// MultiImageViewer onIndexChange；无 info/事件对象、无 Promise/异步等待）。
// 观察受控 page 信号并钳制到 0..count-1：仅有效索引变化时调用一次并传新索引；
// 初次构建、同值 Set、钳制后与原值相同都不调用。用户横向翻页与外部 page.Set
// 均可触发；count<=0 或 nil 不挂观察。不改翻页/关闭/OnClose/PageView 或页码。
func ImageViewerOnIndexChange(fn func(index int)) ImageViewerOption {
	return func(c *viewerConfig) { c.onIndexChange = fn }
}

// ImageViewer 受控图片查看层（open 由 bool 信号绑定、当前页由 int 信号绑定；
// 图片区经 mobile.PageView 横滑翻页，每页包 mobile.Zoomable（捏合/双击缩放）；
// 另提供遮罩 + 页码 + 关闭）：
//
//	open := ui.NewSignal(false)
//	page := ui.NewSignal(0)
//	antmobile.ImageViewer(open, page, 3, func(i int) { /* 第 i 张图 */ })
func ImageViewer(open *ui.Signal[bool], page *ui.Signal[int], count int, build func(i int), opts ...ImageViewerOption) ui.Element {
	if open == nil {
		panic("antmobile.ImageViewer: open signal must not be nil")
	}
	if page == nil {
		panic("antmobile.ImageViewer: page signal must not be nil")
	}
	cfg := viewerConfig{}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	// 受控查看层的两个内置关闭手势都自己清 open（与 Popup/Dialog 一致），
	// 不能只回调 onClose：否则按 godoc 示例没传 OnClose 时永远关不掉。
	// open 已是 false 时不再回调：退场 ghost 仍保留关闭按钮 / Esc 快捷键，
	// 且单击定时器可能尚未清理，重复关闭不应重复触发 OnClose。
	closeViewer := func() {
		if !open.Peek() {
			return
		}
		open.Set(false)
		if cfg.onClose != nil {
			cfg.onClose()
		}
	}
	root := ui.Box()
	root.Children(func() {
		// antd-mobile ImageViewer 把整块内容放在 Mask 里，随 Mask 的 opacity
		// spring 一起淡入淡出，退场到 onRest 才 destroyOnClose。MyGo 在层/子树
		// 刚建的同一帧会跳过 Enter（父节点尚未 laid），退出也只处理 layer 根
		// 直接子节点，所以照 Popup 分两拍：alive 先开 Overlay+Modal 层并让
		// 它布局一帧，AfterFrame 后 shown 才在已 laid 的层内用单行 For 建带
		// Enter/Exit 的视觉根；退场先 shown=false，For 的 ghost 走完 spring 后
		// OnCleanup 再 alive=false 关层并归还焦点。初始 open=true 时两信号同帧
		// 为 true（与上游 visible 初始为 true 一样直接显示终态，不播 Enter）。
		alive := ui.NewSignal(open.Peek())
		shown := ui.NewSignal(open.Peek())
		// rows 是仅通过 Peek 使用的内部引用计数，由 For 构建 / OnCleanup 维护。
		rows := ui.NewSignal(0).OwnedWrite()
		// 退场中重开时 For 复活 ghost 行不会重跑行构造，需要 AfterFrame
		// 把焦点重新放回层内；首次/完整重开由行构造内的 closeBtn.Focus 完成。
		needFocus := open.Peek()
		ui.Watch(open.Get, func(on, _ bool) {
			if on {
				alive.Set(true)
				needFocus = true
				return
			}
			shown.Set(false)
			// 若内容行尚未真正建出就关了，没有 ghost 的 OnCleanup 可等。
			if rows.Peek() == 0 {
				alive.Set(false)
			}
		})
		ui.Show(alive, func() {
			// 全屏查看层是模态层：背景控件不可聚焦 / 读屏不可达，打开时焦点
			// 进入层内（首个可聚焦项为右上关闭按钮），关闭后回到触发元素。
			pageText := func() string {
				return fmt.Sprintf(loc().ImagePreviewPageFormat, page.Get()+1, count)
			}
			modalSet := false
			var closeBtn ui.Element
			ui.Overlay(func() {
				layer := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Modal()
				layer.OverlayShortcut(0, ui.KeyEscape, closeViewer)
				layer.Children(func() {
					ui.AfterFrame(func() {
						if open.Peek() && !shown.Peek() {
							shown.Set(true)
							return
						}
						if needFocus && open.Peek() && shown.Peek() && closeBtn != (ui.Element{}) {
							needFocus = false
							closeBtn.Focus()
						}
					})
					ui.For(func() []bool {
						if shown.Get() {
							return []bool{true}
						}
						return nil
					}, func(v bool) bool { return v }, func(bool) {
						rows.Set(rows.Peek() + 1)
						ui.OnCleanup(func() {
							rows.Set(rows.Peek() - 1)
							if !open.Peek() && rows.Peek() == 0 {
								alive.Set(false)
							}
						})
						// 视觉根：antd ImageViewer 用 Mask opacity='thick'（黑 75%），
						// 遮罩和图片 / 页码 / 关闭按钮一起随 Mask 的 spring 淡入淡出。
						// 把 opacity 动画放在这个包含全部内容的整层根上，而非只动背景。
						viewer := ui.Box().Style(
							s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
							s.Background(overlayBlack(0.75)),
							ui.Animate(&ui.Transition{Animation: maskSpring, Opacity: true}),
							s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
						)
						viewer.Children(func() {
							// 图片区：PageView 手势横滑翻页；每页 Zoomable 支持双指捏合 /
							// 双击放大与放大后拖动（翻页后新页缩放复位）。
							sheet := ui.Box().Style(
								s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
							)
							sheet.Children(func() {
								mobile.PageView(page, count, func(i int) {
									zoom := ui.NewSignal(mobile.Zoom{Scale: 1})
									z := mobile.Zoomable(zoom, mobile.ZoomOptions{Min: 1, Max: 4}, func() { build(i) })
									z.Style(s.AlignSelf(s.Stretch), s.Grow(1), s.Shrink(1))
									// antd ImageViewer：轻点图片关闭（Slide onTap）。Zoomable 的双击
									// 缩放与单击共用 pointer 手势，故单击延迟 250ms 关闭，双击
									// 按下（Clicks==2）时取消，拖动 / 捏合不触发关闭。
									pressX, pressY, moved := float32(0), float32(0), false
									var tapCancel func()
									z.OnPointer(func(ev ui.PointerEvent) {
										switch ev.Kind {
										case ui.PointerPress:
											if ev.Clicks >= 2 {
												if tapCancel != nil {
													tapCancel()
													tapCancel = nil
												}
												return
											}
											pressX, pressY, moved = ev.Window.X, ev.Window.Y, false
										case ui.PointerMove:
											if absf(ev.Window.X-pressX) > 6 || absf(ev.Window.Y-pressY) > 6 {
												moved = true
											}
										case ui.PointerRelease:
											if ev.Clicks == 1 && !moved {
												if tapCancel != nil {
													tapCancel()
												}
												tapCancel = c.After(250*time.Millisecond, func() {
													tapCancel = nil
													closeViewer()
												})
											}
										case ui.PointerCancel:
											moved = true
											if tapCancel != nil {
												tapCancel()
												tapCancel = nil
											}
										}
									})
									ui.OnCleanup(func() {
										if tapCancel != nil {
											tapCancel()
											tapCancel = nil
										}
									})
								}).Style(s.AlignSelf(s.Stretch), s.Grow(1), s.Shrink(1), s.Height(s.Fill))
							})
							// 页码指示：image-viewer.css indicator（顶部居中、14px、Border 色、
							// 无底框）。只读 status（读屏朗读「1/3」），不再兼任关闭按钮。
							ui.Row().Style(
								s.Position(s.Absolute), s.Top(dip12), s.Left(s.Percent(50)),
								s.TranslatePercent(-50, 0),
							).Role(ui.RoleStatus).Label(pageText).Children(func() {
								// page 信号 0 起算；展示给用户的页码对齐 antd ImageViewer，从 1
								// 起算（第一张显示 1/3）。
								ui.Text(pageText).Style(
									s.TextColor(tok.Border),
									s.FontSize(tok.FontSize6),
								)
							})
							// 关闭操作：右上角可见 ×，可聚焦 / 可触控（内边距 8 → 38px 目标），
							// 读屏名为 Locale.Close；Esc 与点击图片、关闭按钮共用 closeViewer。
							closeBtn = ui.ButtonBase().Style(
								s.Position(s.Absolute), s.Top(dip8), s.Right(dip8),
								s.Padding(dip8),
								s.Background(s.Transparent),
								s.Align(s.Center), s.Justify(s.Center),
							)
							closeBtn.Label(loc().Close)
							closeBtn.Children(func() {
								Icon(IconCloseOutline, IconColor(tok.TextLightSolid), IconSizeDIP(22))
							})
							closeBtn.OnClick(closeViewer)
						})
						if !modalSet {
							modalSet = true
							layer.Modal()
							// Modal 在层打开后才设，MyGo 不再按层打开路径找首焦点；
						}
						// 直接聚焦首个可聚焦项（关闭按钮）。Enter 首帧 opacity 0
						// 不影响 Focus（命中测试才跳过透明元素）。
						needFocus = false
						closeBtn.Focus()
					})
				})
			})
		})
	})
	if cfg.onIndexChange != nil && count > 0 {
		clamp := func(i int) int {
			if i < 0 {
				return 0
			}
			if i >= count {
				return count - 1
			}
			return i
		}
		last := clamp(page.Peek())
		ui.Effect(func() {
			idx := clamp(page.Get())
			if idx == last {
				return
			}
			last = idx
			cfg.onIndexChange(idx)
		})
	}
	return root
}

// IndexBarOption 定制索引条。
type IndexBarOption func(*indexBarConfig)

type indexBarConfig struct {
	onSelect func(index int)
}

// IndexBarOnSelect 选中索引回调。
func IndexBarOnSelect(fn func(index int)) IndexBarOption {
	return func(c *indexBarConfig) { c.onSelect = fn }
}

// indexItemH 索引条单项高度（组件基准；保证 24px 触控行）。
// indexBubble 索引气泡直径。
const (
	indexItemH  = float32(16)
	indexBubble = float32(47)
)

// IndexBar 右侧索引条（选中索引由信号绑定；手指在索引条上按下 / 滑动
// 实时定位并弹出当前索引气泡，松开气泡消失）：
//
//	cur := ui.NewSignal(0)
//	antmobile.IndexBar(cur, []string{"A", "B", "C"})
func IndexBar(selected *ui.Signal[int], items []string, opts ...IndexBarOption) ui.Element {
	if selected == nil {
		panic("antmobile.IndexBar: selected signal must not be nil")
	}
	cfg := indexBarConfig{}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	active := ui.NewSignal(false)
	var col ui.Element
	var pressY float32
	var dragged bool
	pick := func(ev ui.PointerEvent) {
		if len(items) == 0 {
			return
		}
		// 事件可能落在子项（按钮）上；统一换算为索引条自身的纵向偏移再取整。
		localY := ev.Window.Y - col.Bounds().Y
		idx := int(localY / indexItemH)
		if idx < 0 {
			idx = 0
		}
		if idx >= len(items) {
			idx = len(items) - 1
		}
		if selected.Peek() != idx {
			selected.Set(idx)
			if cfg.onSelect != nil {
				cfg.onSelect(idx)
			}
		}
	}

	col = ui.Column().Style(
		s.Background(s.Transparent),
		s.AlignSelf(s.End),
		s.Shrink(0),
		s.Position(s.Relative),
	).Role(ui.RoleList)
	rows := make([]ui.Element, len(items))
	onPtr := func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			pressY = ev.Window.Y
			dragged = false
			active.Set(true)
			pick(ev)
		case ui.PointerMove:
			if active.Peek() {
				if absf(ev.Window.Y-pressY) > 3 {
					dragged = true
				}
				pick(ev)
			}
		case ui.PointerRelease, ui.PointerCancel:
			active.Set(false)
		}
	}
	col.DragAxis(s.Vertical).OnPointer(onPtr)
	col.Children(func() {
		for i, label := range items {
			idx := i
			row := ui.ButtonBase().Style(
				s.Height(indexItemH),
				s.Padding(0, dip12),
				s.Background(s.Transparent),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Shrink(0),
			)
			row.Role(ui.RoleListItem).Label(label).AccessSelected(func() bool {
				return selected.Get() == idx
			})
			row.Children(func() {
				item := ui.Box().Style(
					s.Width(indexItemH), s.Height(indexItemH),
					s.Align(s.Center), s.Justify(s.Center),
					s.Radius(indexItemH/2),
				)
				item.Style(s.Dynamic(func() s.Attr {
					if selected.Get() == idx {
						return s.Of(s.Background(tok.Primary))
					}
					return s.Of(s.Background(s.Transparent))
				}))
				item.Children(func() {
					ui.Text(label).Style(
						s.Dynamic(func() s.Attr {
							if selected.Get() == idx {
								return s.TextColor(tok.TextLightSolid)
							}
							return s.TextColor(tok.Weak)
						}),
						s.FontSize(tok.FontSize4),
						s.LineHeight(1),
						s.SingleLine(true),
					)
				})
			})
			row.DragAxis(s.Vertical).OnPointer(onPtr)
			// 键盘索引：上 / 下逐项移动，Home / End 跳首尾；复用行按钮焦点，
			// 与指针选择共用同一 selected / onSelect 通路。
			row.OnKey(func(k ui.KeyEvent) bool {
				var next int
				switch k.Key {
				case ui.KeyUp:
					next = idx - 1
				case ui.KeyDown:
					next = idx + 1
				case ui.KeyHome:
					next = 0
				case ui.KeyEnd:
					next = len(items) - 1
				default:
					return false
				}
				if next < 0 {
					next = 0
				}
				if next >= len(items) {
					next = len(items) - 1
				}
				if selected.Peek() != next {
					selected.Set(next)
					if cfg.onSelect != nil {
						cfg.onSelect(next)
					}
				}
				if next < len(rows) && next != idx {
					rows[next].Focus()
				}
				return true
			})
			row.OnClick(func() {
				// 拖动松手不把按压起点行当作点击选中（拖动过程中已实时选中目标行）。
				if dragged {
					dragged = false
					return
				}
				if selected.Peek() != idx {
					selected.Set(idx)
					if cfg.onSelect != nil {
						cfg.onSelect(idx)
					}
				}
			})
			rows[idx] = row
		}
		// 当前索引气泡（按下 / 滑动时显示，固定于索引条左侧中线上）。
		ui.Dynamic(func() {
			if !active.Get() || len(items) == 0 {
				return
			}
			idx := selected.Get()
			if idx < 0 || idx >= len(items) {
				return
			}
			bubble := ui.Box().Style(
				s.Position(s.Absolute),
				s.Right(dip60), s.Top(s.Percent(50)),
				s.TranslatePercent(0, -50),
				s.Width(indexBubble), s.Height(indexBubble),
				s.Radius(indexBubble/2),
				s.Background(tok.Light),
				s.Align(s.Center), s.Justify(s.Center),
				s.Shrink(0),
			)
			bubble.Children(func() {
				ui.Text(items[idx]).Style(
					s.TextColor(tok.TextLightSolid),
					s.FontSize(dip25),
					s.LineHeight(1),
					s.SingleLine(true),
				)
			})
		})
	})
	return col
}
