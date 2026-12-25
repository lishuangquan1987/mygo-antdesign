package ant

import (
	"fmt"
	"image/color"
	"math"
	"sync"

	qrcode "github.com/lishuangquan1987/mygo-antdesign/v2/internal/qrcode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// QRCodeOption 定制 QRCode。
type QRCodeOption func(*qrcodeConfig)

// QRCodeStatusKind 二维码展示状态（antd QRCode 的 status：active / loading /
// expired / scanned）。
type QRCodeStatusKind int

const (
	// QRCodeActive 正常展示二维码（零值）。
	QRCodeActive QRCodeStatusKind = iota
	// QRCodeLoading 加载中：覆盖层显示加载指示，不展示二维码内容。
	QRCodeLoading
	// QRCodeExpired 已过期：覆盖层显示过期文案，传了 QRCodeOnRefresh 时显示
	// 「点击刷新」。
	QRCodeExpired
	// QRCodeScanned 已扫描：覆盖层显示已扫描文案，刷新按钮同过期态。
	QRCodeScanned
)

// QRCodeErrorLevelKind 二维码纠错级别（antd QRCode 的 errorLevel L/M/Q/H）。
type QRCodeErrorLevelKind int

const (
	// QRCodeErrorMedium 对应 antd 的 M（15% 纠错），也是 default / 零值。
	QRCodeErrorMedium QRCodeErrorLevelKind = iota
	// QRCodeErrorLow 对应 antd 的 L（7% 纠错）；配 icon 时扫码容错最低，
	// antd 自身也会对此组合给开发告警。
	QRCodeErrorLow
	// QRCodeErrorQuartile 对应 antd 的 Q（25% 纠错）。
	QRCodeErrorQuartile
	// QRCodeErrorHigh 对应 antd 的 H（30% 纠错）。
	QRCodeErrorHigh
)

type qrcodeConfig struct {
	size       float32 // 显示尺寸（DIP）；默认 160（同 antd）
	fg, bg     s.Color // 码色 / 底色；默认纯黑 / 纯白（antd 默认不随主题反色）
	bordered   bool    // 是否显示描边与内边距（antd bordered，默认 true）
	status     QRCodeStatusKind
	onRefresh  func() // QRCodeOnRefresh：过期 / 已扫描覆盖层的刷新回调
	errorLevel QRCodeErrorLevelKind
	icon       *ui.Bitmap // antd icon：居中覆盖的位图；nil 无图标
	iconSize   float32    // 图标边长（DIP）；antd iconSize 默认 40
}

// QRCodeSizeDIP 显示尺寸（裸 DIP，正方形；默认 160）。
func QRCodeSizeDIP(dip float32) QRCodeOption { return func(c *qrcodeConfig) { c.size = dip } }

// QRCodeColor 二维码码点颜色（antd color；默认纯黑，扫码可靠性优先，不建议
// 在暗色主题里反色）。传 style.RGB / 主题色均可。
func QRCodeColor(c s.Color) QRCodeOption { return func(cfg *qrcodeConfig) { cfg.fg = c } }

// QRCodeBgColor 二维码底色（antd bgColor；默认纯白）。外层面板仍是 antd 的
// 白色容器 + 12px 内边距，底色只改变码图区域。
func QRCodeBgColor(c s.Color) QRCodeOption { return func(cfg *qrcodeConfig) { cfg.bg = c } }

// QRCodeBordered 是否显示 antd 的 1px colorSplit 描边 + 12px 内边距 + 8px 圆角
// （默认 true）。false 为 antd 的 borderless：无描边、无内边距、直角。
func QRCodeBordered(b bool) QRCodeOption { return func(c *qrcodeConfig) { c.bordered = b } }

// QRCodeStatus 设置二维码状态（antd status）。active 正常显示；loading 显示
// 加载指示覆盖层；expired / scanned 显示对应文案，并在传了 QRCodeOnRefresh
// 时提供「点击刷新」按钮（文案走 Locale：QRCodeExpired / QRCodeScanned /
// QRCodeRefresh）。
func QRCodeStatus(status QRCodeStatusKind) QRCodeOption {
	return func(c *qrcodeConfig) { c.status = status }
}

// QRCodeOnRefresh 过期 / 已扫描覆盖层上「点击刷新」按钮的回调（antd onRefresh）。
// 不传时只显示状态文案，不渲染刷新按钮。
func QRCodeOnRefresh(fn func()) QRCodeOption { return func(c *qrcodeConfig) { c.onRefresh = fn } }

// QRCodeErrorLevel 设置纠错级别（antd QRCode 的 errorLevel）：QRCodeErrorLow
// (L,7%)、QRCodeErrorMedium(M,15%，默认)、QRCodeErrorQuartile(Q,25%)、
// QRCodeErrorHigh(H,30%)。更高级别容忍更多污损，但同一内容需要更高版本、
// 模块更密；未知枚举值按默认 M 处理。
func QRCodeErrorLevel(level QRCodeErrorLevelKind) QRCodeOption {
	return func(c *qrcodeConfig) { c.errorLevel = level }
}

// QRCodeIcon 设置码图正中的图标（antd icon）。antd 接收 URL，MyGo 没有
// 远程图片加载约定，这里直接收已解码的 *ui.Bitmap；传 nil 清除图标。默认
// 图标边长 40 DIP（可用 QRCodeIconSizeDIP 调整），居中绘制并按 antd
// rc-qrcode 的 excavation 规则把图标所覆盖的模块区域挖空为当前底色，图标
// 不会叠在二维码码点上。与 antd 相同，L 级纠错配图标会降低扫码成功率。
func QRCodeIcon(img *ui.Bitmap) QRCodeOption {
	return func(c *qrcodeConfig) { c.icon = img }
}

// QRCodeIconSizeDIP 设置 QRCodeIcon 的正方形边长（DIP；antd iconSize 的
// 数字形式默认 40）。antd 的对象形式可分别设宽高；本库暂只支持正方形。
// dip<=0 恢复默认40；未传 QRCodeIcon 时无效果。
func QRCodeIconSizeDIP(dip float32) QRCodeOption {
	return func(c *qrcodeConfig) {
		if dip <= 0 {
			dip = 40
		}
		c.iconSize = dip
	}
}

// QRCode 二维码（antd QRCode）：面板为白底 + 1px 分割线描边 + 圆角 8 + 12px
// 内边距；码点默认纯黑、底色默认纯白，不随主题反色（与 antd 一致——反色码
// 部分扫码软件无法识别；要反色用 QRCodeColor / QRCodeBgColor 显式指定）。
// 内容为空时显示占位文字；编码失败显示「生成失败」。状态覆盖层、颜色与
// borderless 见各 Option：
//
//	ant.QRCode("https://example.com", ant.QRCodeSizeDIP(128))
//	ant.QRCode("https://example.com", ant.QRCodeStatus(ant.QRCodeExpired),
//	    ant.QRCodeOnRefresh(func() { reload() }))
func QRCode(content string, opts ...QRCodeOption) ui.Element {
	c := ui.Current()
	cfg := &qrcodeConfig{size: 160, fg: black, bg: white, bordered: true, iconSize: 40}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)

	// 外层面板始终是 antd 的白色二维码容器；bordered=false 时按 antd 的
	// borderless 去掉描边 / 圆角 / 内边距（背景仍白）。码图 + 覆盖层放在内层，
	// 覆盖层才能贴满整个面板（含 12px 内边距区）。
	outer := []s.Attr{s.Background(white)}
	inner := []s.Attr{}
	if cfg.bordered {
		outer = append(outer,
			s.Radius(internal.ControlRadius(t, Large)),
			s.BorderWidth(1),
			s.BorderColor(internal.SplitColor(t)),
		)
		inner = append(inner, s.Padding(t.Space(3), t.Space(3)))
	}
	panel := ui.Box().Style(outer...)
	var bmp *ui.Bitmap
	modules := 0
	if content != "" {
		bmp, modules = qrBitmap(content, cfg.size, cfg.fg, cfg.bg, cfg.errorLevel)
	}

	panel.Children(func() {
		body := ui.Box().Style(inner...)
		body.Children(func() {
			if content == "" {
				// 空内容 / 编码失败沿用原占位（黑字 45%，白底）。
				ui.Text(loc().QRCodeEmpty).Style(s.TextColor(black.Alpha(0.45)))
				return
			}
			if bmp == nil {
				ui.Text(loc().QRCodeError).Style(s.TextColor(black.Alpha(0.45)))
				return
			}
			code := ui.Box().Style(s.Width(cfg.size), s.Height(cfg.size))
			code.Children(func() {
				ui.Image(bmp).Style(s.Width(cfg.size), s.Height(cfg.size))
				if cfg.icon != nil && modules > 0 {
					qrIconLayers(cfg, modules)
				}
			})
		})
		// 状态覆盖层（antd QRCode-cover）：只覆盖真实码图；空内容 / 编码失败
		// 仍显示占位，不叠状态层。背景 = colorBgContainer 96%，
		// 圆角同面板；过期 / 已扫描可带「点击刷新」。
		if cfg.status != QRCodeActive && bmp != nil {
			coverAttrs := []s.Attr{
				s.Attach(s.AnchorTopLeft, s.AnchorTopLeft),
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.Background(s.Palette.Surface.Alpha(0.96)),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Padding(t.Space(3), t.Space(3)),
			}
			if cfg.bordered {
				coverAttrs = append(coverAttrs, s.Radius(internal.ControlRadius(t, Large)))
			}
			cover := ui.Box().Style(coverAttrs...)
			cover.Children(func() {
				switch cfg.status {
				case QRCodeLoading:
					Icon(IconLoading, IconSizeDIP(t.Space(8)), IconColor(s.Palette.Accent))
				case QRCodeExpired, QRCodeScanned:
					label := loc().QRCodeExpired
					if cfg.status == QRCodeScanned {
						label = loc().QRCodeScanned
					}
					col := ui.Column().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(t.Space(1)))
					col.Children(func() {
						ui.Text(label).Style(s.TextColor(s.Palette.Text), s.FontSize(t.FontSize), s.SingleLine(true))
						if cfg.onRefresh != nil {
							qrRefreshButton(t, cfg.onRefresh)
						}
					})
				}
			})
		}
	})
	return panel
}

// qrIconLayers 在已渲染的码图 Box（当前 children 上下文）上叠加 antd/rc-qrcode
// 的 icon。rc getImageSettings 以模块为单位计算：numCells=模块数、scale=
// numCells/size；w=h=iconSize*scale，x=y=numCells/2-w/2；再按 floor/ceil
// 得到被挖空的整数模块矩形。这里把模块坐标换回 DIP 像素，先叠一层与码图
// 实际底色一致的 Box 遮掉 excavation，再把图标按原始 x/y/w/h 叠上去，保持
// 与 rc-qrcode 相同的居中、留白量与模块对齐。
func qrIconLayers(cfg *qrcodeConfig, modules int) {
	mod := cfg.size / float32(modules)
	iconMods := cfg.iconSize * float32(modules) / cfg.size
	n := float32(modules)
	x, y := n/2-iconMods/2, n/2-iconMods/2
	floorX, floorY := float32(math.Floor(float64(x))), float32(math.Floor(float64(y)))
	ceilW := float32(math.Ceil(float64(iconMods + x - floorX)))
	ceilH := float32(math.Ceil(float64(iconMods + y - floorY)))
	// excavation 实际是“该处完全没有码点”后的底色。bgColor 带透明度时，
	// canvas 上看到的是它与白色面板合成后的不透明颜色，这里用同一结果把
	// 下方旧码点完全盖掉（A=0 沿用 qrEncode 的约定按不透明处理）。
	bg := cfg.bg
	if bg.A == 0 {
		bg.A = 255
	} else if bg.A < 255 {
		bg = bg.Over(white)
	}
	ui.Box().Style(
		s.Attach(s.AnchorTopLeft, s.AnchorTopLeft),
		s.Left(floorX*mod), s.Top(floorY*mod),
		s.Width(ceilW*mod), s.Height(ceilH*mod),
		s.Background(bg),
	)
	ui.Image(cfg.icon).Style(
		s.Attach(s.AnchorTopLeft, s.AnchorTopLeft),
		s.Left(x*mod), s.Top(y*mod),
		s.Width(iconMods*mod), s.Height(iconMods*mod),
	)
}

// qrRefreshButton 过期 / 已扫描覆盖层的「点击刷新」链接按钮（antd 用
// Button type=link，文案 QRCodeRefresh）。
func qrRefreshButton(t *ui.Theme, onRefresh func()) ui.Element {
	btn := ui.ButtonBase().Style(
		s.Padding(0),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Hover(s.Opacity(0.8)),
	)
	btn.Children(func() {
		ui.Text(loc().QRCodeRefresh).Style(s.TextColor(s.Palette.Accent), s.FontSize(t.FontSize), s.SingleLine(true))
	})
	btn.OnClick(onRefresh)
	return btn
}

// qrCacheLimit 缓存上限：二维码内容可能随输入变化，无边界的 map 会让历史内容
// 与位图常驻内存；按 FIFO 淘汰最旧条目（常见静态二维码仍稳定命中）。
const qrCacheLimit = 64

// qrCache 按内容、显示尺寸与码色 / 底色缓存位图（包括编码失败的空结果）：
// 即时模式每帧都会重建视图，而 ui.NewBitmap 的转换与二维码编码都不便宜
// （文档要求位图只创建一次），复用同一个 *ui.Bitmap 也让 MyGo 的纹理按稳定
// 对象复用。
type qrCacheEntry struct {
	bmp     *ui.Bitmap
	modules int
}

var qrCache struct {
	mu      sync.Mutex
	entries map[string]qrCacheEntry
	order   []string
}

// qrCacheKey 把内容、纠错级别、尺寸与前景 / 背景色压成缓存键。style.Color
// 携带可选的色板令牌（token 未导出），这里直接用实际 RGBA 分量即可区分
// 渲染结果；纠错级别影响模块矩阵，必须单独入键。
func qrCacheKey(content string, size float32, fg, bg s.Color, level QRCodeErrorLevelKind) string {
	return fmt.Sprintf("%s|%d|%v|%d,%d,%d,%d|%d,%d,%d,%d",
		content, level, size, fg.R, fg.G, fg.B, fg.A, bg.R, bg.G, bg.B, bg.A)
}

// qrBitmap 返回内容对应的二维码位图；内容无法编码时返回 nil。
// 位图按「每模块 k 个整数像素」生成并做 2× 超采样（k ≥ 2×显示尺寸 / 模块数）：
// 此前固定 256px 再缩放到显示尺寸，模块节距是非整数，码点边缘发虚、
// 模块宽度不均。
func qrBitmap(content string, size float32, fg, bg s.Color, level QRCodeErrorLevelKind) (*ui.Bitmap, int) {
	key := qrCacheKey(content, size, fg, bg, level)
	qrCache.mu.Lock()
	if qrCache.entries != nil {
		if e, ok := qrCache.entries[key]; ok {
			qrCache.mu.Unlock()
			return e.bmp, e.modules
		}
	}
	qrCache.mu.Unlock()

	recovery := qrRecoveryLevel(level)
	bmp, modules := qrEncode(content, size, fg, bg, recovery)
	qrCache.mu.Lock()
	if qrCache.entries == nil {
		qrCache.entries = map[string]qrCacheEntry{}
	}
	if _, ok := qrCache.entries[key]; !ok {
		if len(qrCache.order) >= qrCacheLimit {
			old := qrCache.order[0]
			qrCache.order = qrCache.order[1:]
			delete(qrCache.entries, old)
		}
		qrCache.entries[key] = qrCacheEntry{bmp: bmp, modules: modules}
		qrCache.order = append(qrCache.order, key)
	}
	qrCache.mu.Unlock()
	return bmp, modules
}

// qrEncode 生成二维码位图；编码失败返回 nil。fg / bg 的 A 为 0 时按不透明处理
// （零值构造的 style.Color 没有 set 标记）。
func qrEncode(content string, size float32, fg, bg s.Color, level qrcode.RecoveryLevel) (*ui.Bitmap, int) {
	qr, err := qrcode.New(content, level)
	if err != nil {
		return nil, 0
	}
	qr.DisableBorder = true
	// Bitmap() 的结果含 4 模块 quiet zone；先关闭边框再计数，才得到实际
	// 显示的矩阵模块数。它同时用于超采样倍率与 icon excavation 的模块坐标
	//（此前先计数后 DisableBorder，导致倍率按带 quiet zone 的 57 而非49算）。
	modules := len(qr.Bitmap())
	k := int(math.Ceil(2 * float64(size) / float64(modules)))
	if k < 1 {
		k = 1
	}
	fgA, bgA := fg.A, bg.A
	if fgA == 0 {
		fgA = 255
	}
	if bgA == 0 {
		bgA = 255
	}
	qr.ForegroundColor = color.RGBA{R: fg.R, G: fg.G, B: fg.B, A: fgA}
	qr.BackgroundColor = color.RGBA{R: bg.R, G: bg.G, B: bg.B, A: bgA}
	return ui.NewBitmap(qr.Image(-k)), modules
}

// qrRecoveryLevel 把 antd 的 L/M/Q/H 映射到内部编码器的 Low/Medium/High/
// Highest（该库把 Q 命名为 High、把 H 命名为 Highest，见 internal/qrcode/
// version.go:19-30）。未知值回落默认 M。
func qrRecoveryLevel(level QRCodeErrorLevelKind) qrcode.RecoveryLevel {
	switch level {
	case QRCodeErrorLow:
		return qrcode.Low
	case QRCodeErrorQuartile:
		return qrcode.High
	case QRCodeErrorHigh:
		return qrcode.Highest
	default:
		return qrcode.Medium
	}
}
