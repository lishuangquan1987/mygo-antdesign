package antmobile

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Popup / CenterPopup（antd-mobile v5.43.0 Popup 自建，docs/design/16 §6.6）。
//
// 对齐 popup.css / popup.js 与 center-popup.css / center-popup.js：
// Popup 四向滑出层（bottom / top / left / right，弹簧 mass 0.4 / tension 300 /
// friction 30，从屏幕外平移到 0），body 白底无圆角；CenterPopup 居中卡片
// （min-width 280、max-width 75vw、圆角 8、scale 0.8→1 + opacity 0→1，
// 弹簧 mass 1.2 / tension 200 / friction 25）。遮罩默认 rgba(0,0,0,0.55)。
// 关闭图标 18px Weak 色、内边距 4px、距角 8px（各方向位置见 popup.css）。

// PopupPosition 弹出方向。
type PopupPosition string

const (
	PopupBottom PopupPosition = "bottom"
	PopupTop    PopupPosition = "top"
	PopupLeft   PopupPosition = "left"
	PopupRight  PopupPosition = "right"
	PopupCenter PopupPosition = "center" // CenterPopup
)

// PopupOption 定制弹出层。
type PopupOption func(*popupConfig)

type popupConfig struct {
	position      PopupPosition
	closeOnMask   bool
	showCloseIcon bool
	onClose       func()
	topRadius     float32 // Picker / Cascader 弹层顶部 8px 圆角
	closeOnMaskFn func()
	closeOnSwipe  bool
}

// PopupPositionOf 设置弹出方向（默认 bottom；center 即 CenterPopup）。
func PopupPositionOf(p PopupPosition) PopupOption { return func(c *popupConfig) { c.position = p } }

// PopupCloseOnMaskClick 点击遮罩关闭（antd-mobile Popup 默认关；false 关闭该行为）。
func PopupCloseOnMaskClick(b bool) PopupOption { return func(c *popupConfig) { c.closeOnMask = b } }

// PopupCloseOnSwipe 向屏幕外侧快速轻扫关闭浮层（antd-mobile Popup closeOnSwipe，
// 默认 false）。仅 PopupBottom 向下、PopupTop 向上生效：在 250ms 内纵向移动
// 超过 50 DIP、均速超过 0.5 DIP/ms 的轻扫会触发 PopupOnClose 并关闭信号；
// 反向、过短、过慢或被取消的手势不关闭。左右侧弹层与 CenterPopup 不响应
// （CenterPopup 上游并无 closeOnSwipe 属性）。阈值取 antd-mobile 5.43.0
// 所用 @use-gesture/core 10.3.0 useDrag 的默认 swipe 参数，均速按整段指针
// 手势近似其末段速度。
func PopupCloseOnSwipe(b bool) PopupOption { return func(c *popupConfig) { c.closeOnSwipe = b } }

// PopupShowCloseIcon 显示右上 / 内侧关闭图标（默认关）。
func PopupShowCloseIcon(b bool) PopupOption { return func(c *popupConfig) { c.showCloseIcon = b } }

// PopupOnClose 用户交互关闭回调（遮罩点击 / 关闭图标 / 启用后的轻扫均触发；
// 仅应用侧 Set(false) 不触发），与 antd-mobile 的 onClose 一致。
func PopupOnClose(fn func()) PopupOption { return func(c *popupConfig) { c.onClose = fn } }

// popupTopRadius 仅供同包 Picker / Cascader 弹层设置顶部 8px 圆角。
func popupTopRadius(r float32) PopupOption { return func(c *popupConfig) { c.topRadius = r } }

// popupCloseMaskHook 遮罩点击时先调用 fn（Cascader 的 onCancel 语义）。
func popupCloseMaskHook(fn func()) PopupOption { return func(c *popupConfig) { c.closeOnMaskFn = fn } }

// 弹簧参数（popup.js / center-popup.js useSpring config）。
var (
	popupSlideSpring = ui.Animation{Spring: ui.SpringOptions{Mass: 0.4, Stiffness: 300, Damping: 30, Precision: 0.1}}
	centerSpring     = ui.Animation{Spring: ui.SpringOptions{Mass: 1.2, Stiffness: 200, Damping: 25}}
	maskSpring       = ui.Animation{Spring: ui.SpringOptions{Mass: 1, Stiffness: 250, Damping: 30, Precision: 0.01}}
)

// Popup 受控弹出层（开合由信号绑定）：
//
//	open := ui.NewSignal(false)
//	antmobile.Popup(open, func() { /* 内容 */ },
//	    antmobile.PopupPositionOf(antmobile.PopupBottom))
func Popup(open *ui.Signal[bool], content func(), opts ...PopupOption) ui.Element {
	if open == nil {
		panic("antmobile.Popup: open signal must not be nil")
	}
	cfg := popupConfig{position: PopupBottom}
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

	ui.Show(open, func() {
		ui.Overlay(func() {
			// 真正的模态层：焦点移入并在弹层内循环，背景控件 / 读屏不可达，
			// 关闭后焦点回到触发元素；否则仅标 RoleDialog 的「伪模态」仍能用
			// Tab 走到遮罩后的页面。Popup 承载 Dialog / Modal / ActionSheet /
			// 各底部面板，一处修复覆盖全部。
			layer := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Modal()
			layer.Children(func() {
				mask := Mask()
				mask.Style(
					// 淡入淡出只做视觉：不给 mask 挂 Enter(Opacity 0)——进入态
					// 未被推进到终值时，元素整体不可交互（点遮罩 / 点关闭全部
					// 失效，CenterPopup 的回归测试曾因此挂掉）；Exit 淡出保留。
					ui.Animate(&ui.Transition{Animation: maskSpring, Opacity: true}),
					s.Exit(s.Opacity(0)),
				)
				if cfg.closeOnMask {
					mask.OnClick(func() {
						if cfg.closeOnMaskFn != nil {
							cfg.closeOnMaskFn()
						}
						if cfg.onClose != nil {
							cfg.onClose()
						}
						open.Set(false)
					})
				}
				if cfg.position == PopupCenter {
					buildCenterPopup(cfg, content, tok, open)
					return
				}

				body := ui.Column().Style(
					s.Position(s.Absolute),
					s.Background(tok.Background),
					s.AlignSelf(s.Stretch),
				)
				enter := s.Pose(s.Transform{})
				switch cfg.position {
				case PopupBottom:
					body.Style(s.Left(0), s.Right(0), s.Bottom(0), s.Width(s.Fill))
					enter = s.Pose(s.Transform{YPercent: 100})
				case PopupTop:
					body.Style(s.Left(0), s.Right(0), s.Top(0), s.Width(s.Fill))
					enter = s.Pose(s.Transform{YPercent: -100})
				case PopupLeft:
					body.Style(s.Left(0), s.Top(0), s.Bottom(0), s.Height(s.Fill))
					enter = s.Pose(s.Transform{XPercent: -100})
				case PopupRight:
					body.Style(s.Right(0), s.Top(0), s.Bottom(0), s.Height(s.Fill))
					enter = s.Pose(s.Transform{XPercent: 100})
				}
				body.Style(
					ui.Animate(&ui.Transition{Animation: popupSlideSpring, Pose: true}),
					s.Enter(enter), s.Exit(enter),
				)
				if cfg.topRadius > 0 {
					// s.Radius 四参数语义为 CSS border-radius：TL, TR, BR, BL
					//（MyGo style.Round）。底部弹层只圆顶部两角：(r, r, 0, 0)。
					// 此前 (r, 0, r, 0) 按 TL,TR,BR,BL 解释圆的是对角，顶部两角
					// 仍是直角。
					body.Style(s.Radius(cfg.topRadius, cfg.topRadius, 0, 0), s.Overflow(s.Clip))
				}
				// 内容先挂、关闭图标后挂：后画的兄弟在上层，否则满宽 header /
				// 按钮会盖住图标（既看不见也点不到）。
				body.Children(content)
				if cfg.showCloseIcon {
					spot := closeSpot{right: 8, top: 8}
					switch cfg.position {
					case PopupTop:
						spot = closeSpot{right: 8, bottom: 8}
					case PopupLeft:
						spot = closeSpot{right: 8, top: 8}
					case PopupRight:
						spot = closeSpot{left: 8, top: 8}
					}
					popupCloseIcon(body, tok, spot, open, cfg)
				}
			})
			if cfg.closeOnSwipe && (cfg.position == PopupBottom || cfg.position == PopupTop) {
				var (
					swipeStart ui.Point
					swipeAt    time.Time
					swipeOn    bool
				)
				layer.DragAxis(s.Vertical).OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						if ev.Button != 0 {
							return
						}
						swipeStart = ev.Window
						swipeAt = c.Now()
						swipeOn = true
					case ui.PointerRelease, ui.PointerCancel:
						if !swipeOn {
							return
						}
						swipeOn = false
						if ev.Kind != ui.PointerRelease || !open.Peek() {
							return
						}
						if !popupSwipeCloses(cfg.position, ev.Window.Y-swipeStart.Y, c.Now().Sub(swipeAt)) {
							return
						}
						if cfg.onClose != nil {
							cfg.onClose()
						}
						open.Set(false)
					}
				})
			}
		})
	})
	return ui.Box()
}

const (
	popupSwipeDistanceDIP         = float32(50)
	popupSwipeMaxDuration         = 250 * time.Millisecond
	popupSwipeMinVelocityDIPPerMS = float32(0.5)
)

// popupSwipeCloses 判读一次纵向手势是否达到 antd-mobile Popup closeOnSwipe
// 的关闭阈值。dy 为窗口 DIP 位移，elapsed 为按压至松开的时长；elapsed 为零
// （同一时钟刻度的快速样本或 Tester 未推进时钟）按极短轻扫处理。方向由
// position 决定：bottom 只认向下（dy>0），top 只认向上（dy<0）。
func popupSwipeCloses(position PopupPosition, dy float32, elapsed time.Duration) bool {
	if position != PopupBottom && position != PopupTop {
		return false
	}
	if elapsed < 0 || elapsed >= popupSwipeMaxDuration {
		return false
	}
	if position == PopupBottom && dy <= 0 || position == PopupTop && dy >= 0 {
		return false
	}
	dist := absf(dy)
	if dist <= popupSwipeDistanceDIP {
		return false
	}
	if elapsed == 0 {
		return true
	}
	velocity := dist / (float32(elapsed) / float32(time.Millisecond))
	return velocity > popupSwipeMinVelocityDIPPerMS
}

// buildCenterPopup 渲染 CenterPopup：overlay 顶层的白色圆角卡片直接居中
// 挂载（min-width 280 / max-width 75vw / radius 8，scale 0.8→1 + opacity 0→1）。
// 关闭图标按 v5.43 center-popup.css 绝对定位在卡片右上（right/top 8px），
// 不占布局流、不把内容整体下压。MyGo 的 Overflow(Clip) 会把绝对定位子级
// 排除出命中测试，因此做成双层：外层负责圆角背景 + 动画 + 定位关闭图标，
// 内层只负责把内容裁进圆角——既不占位，关闭图标又可命中。
func buildCenterPopup(cfg popupConfig, content func(), tok *MobileToken, open *ui.Signal[bool]) {
	card := ui.Column().Style(
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
		s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Transparent),
	).PassThrough(true)
	card.Children(func() {
		surface := ui.Box().Style(
			s.Background(tok.Background),
			s.Radius(tok.RadiusM),
			s.MinWidth(dip280),
			s.MaxWidth(s.Percent(75)),
			s.Shrink(0),
			s.Position(s.Relative),
			ui.Animate(&ui.Transition{Animation: centerSpring, Opacity: true, Pose: true}),
			s.Enter(s.Opacity(0), s.Pose(s.Transform{Scale: 0.8})),
			s.Exit(s.Opacity(0), s.Pose(s.Transform{Scale: 0.8})),
		)
		surface.Children(func() {
			inner := ui.Column().Style(
				s.Width(s.Fill),
				s.Radius(tok.RadiusM),
				s.Overflow(s.Clip),
			)
			inner.Children(content)
		})
		if cfg.showCloseIcon {
			// 26×26 命中区（18px 图标 + 4px padding），悬浮右上角，不占高度。
			popupCloseIcon(surface, tok, closeSpot{right: 8, top: 8}, open, cfg)
		}
	})
}

// closeSpot 关闭图标在弹出体内的方位（DIP 距角 8px，popup.css）。
type closeSpot struct {
	left, right, top, bottom float32
}

// popupCloseIcon 在弹出体内放一个绝对定位的关闭图标（18px Weak 色）。
func popupCloseIcon(body ui.Element, tok *MobileToken, spot closeSpot, open *ui.Signal[bool], cfg popupConfig) {
	attrs := []s.Attr{s.Position(s.Absolute), s.Padding(sp4)}
	switch {
	case spot.right > 0 && spot.top > 0:
		attrs = append(attrs, s.Right(spot.right), s.Top(spot.top))
	case spot.right > 0 && spot.bottom > 0:
		attrs = append(attrs, s.Right(spot.right), s.Bottom(spot.bottom))
	case spot.left > 0 && spot.top > 0:
		attrs = append(attrs, s.Left(spot.left), s.Top(spot.top))
	}
	body.Children(func() {
		icon := ui.ButtonBase().Style(attrs...)
		icon.Label(loc().Close)
		icon.Children(func() {
			Icon(IconCloseOutline, IconColor(tok.Weak), IconSizeDIP(18))
		})
		icon.OnClick(func() {
			if open != nil {
				open.Set(false)
			}
			if cfg.onClose != nil {
				cfg.onClose()
			}
		})
	})
}

// sp4 popup.less close-icon padding: 4px（组件基准）。
const sp4 = float32(4)

// CenterPopup 居中弹出层（Popup 的 center 档独立入口，与 antd-mobile 的
// CenterPopup 对应）：
//
//	open := ui.NewSignal(false)
//	antmobile.CenterPopup(open, func() { /* 居中内容 */ })
func CenterPopup(open *ui.Signal[bool], content func(), opts ...PopupOption) ui.Element {
	if open == nil {
		panic("antmobile.CenterPopup: open signal must not be nil")
	}
	all := append([]PopupOption{PopupPositionOf(PopupCenter)}, opts...)
	return Popup(open, content, all...)
}
