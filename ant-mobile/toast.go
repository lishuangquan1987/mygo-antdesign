package antmobile

import (
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Toast 视口宿主（docs/design/16 §4.4）：antd-mobile 的 Toast.show() 是静态
// 方法，Go 侧映射为包级函数 + 由 Apply 安装的自绘视口（ui.ToastViewportBase，
// 与 ant.Apply 的 message 视口同一机制，一个窗口只能有一个 Toast 视口）。
// antd-mobile Toast 的外观（toast.css）：黑色 70% 圆角 8 卡片、白字 15px/
// 1.5、max-width 204；纯文字内边距 12；带图标时内边距 35px 12px、min-width
// 150、图标 36px（成功 CheckOutline / 失败 CloseOutline）居中下距 8；加载
// SpinLoading 48px 居中下距 8；位置 top 20% / center 50% / bottom 80%。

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
	kind        ToastKind
	position    ToastPosition
	duration    time.Duration // 默认 2s；显式 0 表示不自动关闭（antd-mobile duration: 0）
	durationSet bool
	key         string
	// hooks 用指针承载回调：toastConfig 是 ToastOption 签名里出现的非导出
	// 类型，必须保持可比（apidiff 对旧基线不能报 toastConfig incompatible）。
	hooks *toastHooks
}

type toastHooks struct {
	onClose func()
}

// 编译期守卫：toastConfig 出现在导出 ToastOption 的签名里，旧 API 基线依赖
// 它保持可比（回调只能放在指针承载的 hooks 里）。
var _ = toastConfig{} == toastConfig{}

// ToastOnClose 关闭回调：到时自动消失或 ToastClear 关闭时触发。
func ToastOnClose(fn func()) ToastOption {
	return func(c *toastConfig) {
		if c.hooks == nil {
			c.hooks = &toastHooks{}
		}
		c.hooks.onClose = fn
	}
}

// ToastIcon 设置图标类型（success / fail / loading）。
func ToastIcon(k ToastKind) ToastOption { return func(c *toastConfig) { c.kind = k } }

// ToastPositionOf 设置显示位置（top / center / bottom，默认 center）。
func ToastPositionOf(p ToastPosition) ToastOption { return func(c *toastConfig) { c.position = p } }

// ToastDuration 设置显示时长；不设置默认 2 秒，0 表示常驻直到 ToastClear
// （antd-mobile duration: 0 的行为）。
func ToastDuration(d time.Duration) ToastOption {
	return func(c *toastConfig) { c.duration, c.durationSet = d, true }
}

// toastTypeEncode / toastTypeDecode 把位置与图标类型打包进 MyGo
// ui.Toast.Type 字符串传递（"position|kind"）：MyGo 的 Toast 只有一个自由
// 字符串字段，视口渲染时需要同时拿到两者。编码格式只在本包内成对使用，
// 改动时两处必须同步。
func toastTypeEncode(pos ToastPosition, kind ToastKind) string {
	return string(pos) + "|" + string(kind)
}

func toastTypeDecode(typ string) (ToastPosition, ToastKind) {
	if i := strings.IndexByte(typ, '|'); i >= 0 {
		return ToastPosition(typ[:i]), ToastKind(typ[i+1:])
	}
	// 无分隔符：兼容只写 kind 的旧调用方。
	return ToastPositionCenter, ToastKind(typ)
}

// toastViewports 按窗口（ui.Context）记录是否已安装视口：MyGo 的 Toast 视口
// 属于单个窗口的 engine，进程内多窗口 / 多 Tester 必须各自安装一次，不能用
// 进程级布尔去重。键为弱引用，窗口释放后下次安装时顺带清理，不随窗口数量
// 增长（清理搭车在安装路径上，触发频率与窗口创建同频——窗口场景下远高于
// 条目堆积速度；主题注册表 bridge.go 采用同一模式）。
var (
	toastViewportMu       sync.Mutex
	toastViewports        = map[weak.Pointer[ui.Context]]struct{}{}
	toastViewportInstalls atomic.Int64 // 实际安装次数（测试观测多窗口各装一次）
)

// installToastViewport 安装 antd-mobile 外观的 Toast 视口。由 Apply 调用。
func installToastViewport() {
	c := ui.Current()
	key := weak.Make(c)
	toastViewportMu.Lock()
	for k := range toastViewports {
		if k.Value() == nil {
			delete(toastViewports, k)
		}
	}
	if _, ok := toastViewports[key]; ok {
		toastViewportMu.Unlock()
		return
	}
	toastViewports[key] = struct{}{}
	toastViewportInstalls.Add(1)
	toastViewportMu.Unlock()
	ui.ToastViewportBase(func(viewport ui.Element) {
		// 视口铺满窗口，Align/Justify(Center) 才能让根按中心定位（antd
		// top 20% / center 50% / bottom 80% 的 translateY(-50%) 语义）；
		// 透传指针（与 ant 同理）：没有 toast 时不能挡住页面，有 toast 时
		// 也要能点击其后的按钮。
		viewport.Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Align(s.Center),
			s.Justify(s.Center),
		).PassThrough(true)
	}, func(msg ui.ToastParts) {
		c := ui.Current()
		tok := tokenOf(c)
		if tok == nil {
			tok = fallbackToken
		}
		// Type 编码 "position|kind"（由 Toast() 经 toastTypeEncode 写入）。
		pos, kind := toastTypeDecode(msg.Type)
		sizeReader := c.Size()
		bg := overlayBlack(0.7)
		fg := pureWhite
		hasIcon := kind == ToastSuccess || kind == ToastFail || kind == ToastLoading

		root := msg.Root
		attrs := []s.Attr{
			s.Position(s.Relative),
			s.Background(bg),
			s.Radius(dip8),
			s.MaxWidth(dip204),
			s.Shrink(0),
			s.Overflow(s.Clip),
			// antd-mobile 5.43.0 toast.js 经 Mask 的 react-spring opacity
			// （mass 1 / tension 250 / friction 30 / precision .01）淡入淡出，
			// rest 后才 destroyOnClose。maskSpring 与 Mask/Popup 同参；
			// MyGo 的 ui.For Exit 会保留退场 ghost 至动画完成再卸载。
			ui.Animate(&ui.Transition{Animation: maskSpring, Opacity: true}),
			s.Enter(s.Opacity(0)),
			s.Exit(s.Opacity(0)),
		}
		if hasIcon {
			attrs = append(attrs,
				s.Direction(s.Vertical),
				s.Align(s.Center),
				s.Padding(dip35, dip12),
				s.MinWidth(dip150),
			)
		} else {
			attrs = append(attrs, s.Padding(dip12), s.MinWidth(0))
		}
		// 位置：视口垂直居中，按 20% / 80% 相对偏移（antd top 20%/80% + translateY(-50%)）。
		attrs = append(attrs, s.Dynamic(func() s.Attr {
			h := sizeReader.Get().Height
			switch pos {
			case ToastPositionTop:
				return s.Top(-0.3 * h)
			case ToastPositionBottom:
				return s.Top(0.3 * h)
			}
			return s.Top(0)
		}))
		root.Style(attrs...)
		// antd-mobile Toast 默认 maskClickable=true：遮罩 pointer-events:none，
		// 整张提示不拦截背后点击（仍保留 RoleStatus 给读屏朗读）。IgnoreInput
		// 让卡片及其文字一起透传指针；只为视觉的 Toast 不承载可交互按钮。
		root.IgnoreInput(true)
		root.Children(func() {
			switch kind {
			case ToastSuccess:
				iconBox := ui.Box().Style(s.MarginBottom(dip8), s.Align(s.Center), s.Justify(s.Center))
				iconBox.Children(func() {
					Icon(IconCheckOutline, IconColor(fg), IconSizeDIP(36))
				})
			case ToastFail:
				iconBox := ui.Box().Style(s.MarginBottom(dip8), s.Align(s.Center), s.Justify(s.Center))
				iconBox.Children(func() {
					Icon(IconCloseOutline, IconColor(fg), IconSizeDIP(36))
				})
			case ToastLoading:
				loadBox := ui.Box().Style(s.MarginBottom(dip8), s.Align(s.Center), s.Justify(s.Center))
				loadBox.Children(func() {
					SpinLoading(LoadingColor(fg), LoadingSizeDIP(48))
				})
			}
			if msg.Title != "" {
				ui.Text(msg.Title).Style(
					s.TextColor(fg),
					s.FontSize(tok.FontSize7),
					s.LineHeight(1.5),
					s.TextAlign(s.Center),
				)
			}
			if msg.Description != "" {
				ui.Text(msg.Description).Style(
					s.TextColor(fg),
					s.FontSize(tok.FontSize7),
					s.LineHeight(1.5),
					s.TextAlign(s.Center),
				)
			}
		})
	})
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
	timeout := cfg.duration
	if !cfg.durationSet {
		timeout = 2 * time.Second
	} else if cfg.duration == 0 {
		timeout = -1 // MyGo Toast：负值表示直到 CloseToast 才关闭（常驻）
	} else if cfg.duration < 0 {
		timeout = time.Millisecond // antd-mobile：负值 setTimeout 立即触发；映射为尽快关闭
	}
	installToastViewport()
	c := ui.Current()
	key := cfg.key
	if key == "" {
		key = "antmobile-toast"
	}
	var onClose func()
	if cfg.hooks != nil {
		onClose = cfg.hooks.onClose
	}
	c.AddToast(ui.Toast{
		ID:      key,
		Title:   title,
		Type:    toastTypeEncode(cfg.position, cfg.kind),
		Timeout: timeout,
		OnClose: onClose,
	})
}

// ToastClear 关闭全部 Toast。
func ToastClear() { c := ui.Current(); c.CloseToast("") }
