package antmobile

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Toast 视口宿主（docs/design/16 §4.4）：antd-mobile 的 Toast.show() 是静态
// 方法，Go 侧映射为包级函数 + 由 Apply 安装的自绘视口（ui.ToastViewportBase，
// 与 ant.Apply 的 message 视口同一机制，一个窗口只能有一个 Toast 视口）。
// antd-mobile Toast 的外观：深色圆角胶囊（亮色主题下近黑底、白字），居中显示，
// 可带语义图标与加载圈；位置 top / center / bottom。

// ToastKind 提示的图标类型。
type ToastKind string

const (
	ToastNone    ToastKind = "" // 纯文字
	ToastSuccess ToastKind = "success"
	ToastFail    ToastKind = "fail"
	ToastLoading ToastKind = "loading"
)

// ToastPosition 提示在窗口中的位置。
type ToastPosition string

const (
	ToastPositionTop    ToastPosition = "top"
	ToastPositionCenter ToastPosition = "center"
	ToastPositionBottom ToastPosition = "bottom"
)

// ToastOption 定制一条 Toast。
type ToastOption func(*toastConfig)

type toastConfig struct {
	kind     ToastKind
	position ToastPosition
	duration time.Duration // <=0 用默认 2s
	key      string
}

// ToastIcon 设置图标类型（success / fail / loading）。
func ToastIcon(k ToastKind) ToastOption { return func(c *toastConfig) { c.kind = k } }

// ToastPositionOf 设置显示位置（top / center / bottom，默认 center）。
func ToastPositionOf(p ToastPosition) ToastOption { return func(c *toastConfig) { c.position = p } }

// ToastDuration 设置显示时长；0 或负值用默认 2 秒。
func ToastDuration(d time.Duration) ToastOption { return func(c *toastConfig) { c.duration = d } }

// toastViewportInstalled 标记本窗口是否已安装视口（Apply 幂等）。
var toastViewportInstalled bool

// installToastViewport 安装 antd-mobile 外观的 Toast 视口。由 Apply 调用。
func installToastViewport() {
	if toastViewportInstalled {
		return
	}
	toastViewportInstalled = true
	ui.ToastViewportBase(func(viewport ui.Element) {
		// 视口铺满窗口、透传指针（与 ant 同理）：没有 toast 时不能挡住页面。
		viewport.Style(
			s.Align(s.Center),
			s.Justify(s.Center),
		).PassThrough(true)
	}, func(msg ui.ToastParts) {
		c := ui.Current()
		t := tokenOf(c)
		// antd-mobile toast：近黑胶囊底（暗色主题下反白），白字，圆角大档。
		bg, fg := s.RGB(0, 0, 0).Alpha(0.75), s.RGB(255, 255, 255)
		if t != nil && t.isDark {
			bg, fg = s.RGB(255, 255, 255).Alpha(0.85), s.RGB(0, 0, 0)
		}
		// 纯 ui 主题（未走 Apply/Sub）下的保底度量。
		base := float32(4)
		spacing, fontMain, radiusL := float32(4), float32(13), float32(12)
		if t != nil {
			base = t.Spacing
			spacing = t.Spacing
			fontMain = t.FontSizeMain
			radiusL = t.RadiusL
		}
		hgap := spacing * 6
		vpad := spacing * 5
		gap := spacing * 1.5
		if t == nil {
			hgap, vpad, gap = 24, 20, base*1.5
		}
		msg.Root.Style(
			s.Direction(s.Vertical),
			s.Align(s.Center),
			s.Gap(gap),
			s.Padding(vpad, hgap),
			s.Radius(radiusL),
			s.Background(bg),
			s.MinWidth(120),
			s.AlignSelf(s.Center),
		)
		msg.Root.Children(func() {
			switch ToastKind(msg.Type) {
			case ToastSuccess, ToastFail:
				toastGlyph(ToastKind(msg.Type), fg, 24)
			case ToastLoading:
				ui.Spinner().Style(s.Width(spacing*6), s.Height(spacing*6), s.TextColor(fg))
			}
			if msg.Title != "" {
				ui.Text(msg.Title).Style(s.TextColor(fg), s.FontSize(fontMain), s.SingleLine(true))
			}
			if msg.Description != "" {
				ui.Text(msg.Description).Style(s.TextColor(fg), s.FontSize(fontMain), s.SingleLine(true))
			}
		})
	})
}

// toastGlyph 画 Toast 的 success / fail 图标（圆 + 对勾 / 叉），纯绘制不依赖
// 图标数据；颜色来自调用方（toast 文字色）。
func toastGlyph(k ToastKind, color s.Color, sizeDIP float32) {
	ui.Box().Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		rad := r.W * 0.42
		var disc ui.Path
		disc.Circle(cx, cy, rad)
		p.FillPath(&disc, color)
		glyph := color
		if t := tokenOf(ui.Current()); t != nil && !t.isDark {
			// 亮色主题：图标底近黑，笔画用白保证对比。
			glyph = s.RGB(255, 255, 255)
		}
		var mark ui.Path
		if k == ToastSuccess {
			mark.MoveTo(cx-rad*0.45, cy)
			mark.LineTo(cx-rad*0.1, cy+rad*0.35)
			mark.LineTo(cx+rad*0.5, cy-rad*0.3)
		} else {
			// fail：两条对角短线；Path 一次只能一笔，拆两个子路径。
			mark.MoveTo(cx-rad*0.35, cy-rad*0.35)
			mark.LineTo(cx+rad*0.35, cy+rad*0.35)
		}
		p.StrokePath(&mark, 2, glyph)
		if k == ToastFail {
			var mark2 ui.Path
			mark2.MoveTo(cx+rad*0.35, cy-rad*0.35)
			mark2.LineTo(cx-rad*0.35, cy+rad*0.35)
			p.StrokePath(&mark2, 2, glyph)
		}
	}).Style(s.Width(sizeDIP), s.Height(sizeDIP))
}

// Toast 显示一条命令式轻提示（antd-mobile Toast.show）。在窗口已构建后调用：
//
//	antmobile.Toast("保存成功")
//	antmobile.Toast("加载中…", antmobile.ToastIcon(antmobile.ToastLoading))
//
// duration 到时自动消失；ToastClear 关闭全部。未调用 Apply 时惰性安装默认
// 宿主（首次 Toast 前补装）。
func Toast(title string, opts ...ToastOption) {
	cfg := toastConfig{duration: 2 * time.Second, position: ToastPositionCenter}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	installToastViewport()
	c := ui.Current()
	key := cfg.key
	if key == "" {
		key = "antmobile-toast"
	}
	c.AddToast(ui.Toast{
		ID:      key,
		Title:   title,
		Type:    string(cfg.kind),
		Timeout: cfg.duration,
	})
}

// ToastClear 关闭全部 Toast。
func ToastClear() { c := ui.Current(); c.CloseToast("") }
