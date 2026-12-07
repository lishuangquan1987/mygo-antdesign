package ant

import (
	"fmt"
	"image/color"
	"sync"

	qrcode "github.com/lishuangquan1987/mygo-antdesign/internal/qrcode"

	"github.com/egoist/mygo/ui"
)

// QRCodeOption 定制 QRCode。
type QRCodeOption func(*qrcodeConfig)

type qrcodeConfig struct {
	size float32 // 显示尺寸（DIP）；默认 96
}

// QRCodeSizeDIP 显示尺寸（裸 DIP，正方形；默认 96）。
func QRCodeSizeDIP(dip float32) QRCodeOption { return func(c *qrcodeConfig) { c.size = dip } }

// QRCode 二维码（antd QRCode）。码色与底色取自主题（亮色黑码白底、
// 暗色白码深底，对齐 antd dark 模式），内容为空时显示占位文字：
//
//	ant.QRCode(c, "https://example.com", ant.QRCodeSizeDIP(128))
func QRCode(c *ui.Context, content string, opts ...QRCodeOption) ui.Element {
	cfg := &qrcodeConfig{size: 96}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	pad := t.Space(3)
	panel := ui.Box(c).Padding(pad, pad).Radius(t.Radius).Background(t.Surface)
	panel.Children(func() {
		if content == "" {
			ui.Text(c, Loc().QRCodeEmpty).TextColor(t.TextMuted)
			return
		}
		if bmp := qrBitmap(content, t.Text, t.Surface); bmp != nil {
			ui.Image(c, bmp).Width(cfg.size).Height(cfg.size)
			return
		}
		ui.Text(c, Loc().QRCodeError).TextColor(t.TextMuted)
	})
	return panel
}

// qrCache 按内容与码色 / 底色缓存位图：即时模式每帧都会重建视图，而
// ui.NewBitmap 的转换与二维码编码都不便宜（文档要求位图只创建一次），
// 复用同一个 *ui.Bitmap 也让 MyGo 的纹理按稳定对象复用。
var qrCache sync.Map // string -> *ui.Bitmap

// qrBitmap 返回内容对应主题配色的二维码位图；内容无法编码时返回 nil。
func qrBitmap(content string, fg, bg ui.Color) *ui.Bitmap {
	key := fmt.Sprintf("%s|%d,%d,%d,%d|%d,%d,%d,%d", content,
		fg.R, fg.G, fg.B, fg.A, bg.R, bg.G, bg.B, bg.A)
	if v, ok := qrCache.Load(key); ok {
		return v.(*ui.Bitmap)
	}
	qr, err := qrcode.New(content, qrcode.Medium)
	if err != nil {
		return nil
	}
	qr.DisableBorder = true
	qr.ForegroundColor = color.RGBA{R: fg.R, G: fg.G, B: fg.B, A: fg.A}
	qr.BackgroundColor = color.RGBA{R: bg.R, G: bg.G, B: bg.B, A: bg.A}
	bmp := ui.NewBitmap(qr.Image(256))
	qrCache.Store(key, bmp)
	return bmp
}
