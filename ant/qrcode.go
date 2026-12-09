package ant

import (
	"fmt"
	"image/color"
	"math"
	"sync"

	qrcode "github.com/lishuangquan1987/mygo-antdesign/internal/qrcode"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// QRCodeOption 定制 QRCode。
type QRCodeOption func(*qrcodeConfig)

type qrcodeConfig struct {
	size float32 // 显示尺寸（DIP）；默认 160（同 antd）
}

// QRCodeSizeDIP 显示尺寸（裸 DIP，正方形；默认 160）。
func QRCodeSizeDIP(dip float32) QRCodeOption { return func(c *qrcodeConfig) { c.size = dip } }

// QRCode 二维码（antd QRCode）：面板为白底 + 1px 分割线描边 + 圆角 8 + 12px
// 内边距；码点固定纯黑、底色固定纯白，不随主题反色（与 antd 一致——反色码
// 部分扫码软件无法识别）。内容为空时显示占位文字：
//
//	ant.QRCode(c, "https://example.com", ant.QRCodeSizeDIP(128))
func QRCode(c *ui.Context, content string, opts ...QRCodeOption) ui.Element {
	cfg := &qrcodeConfig{size: 160}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	panel := ui.Box(c).Padding(t.Space(3), t.Space(3)).
		Radius(internal.ControlRadius(t, Large)).
		Background(white).Border(1, internal.SplitColor(t))
	panel.Children(func() {
		if content == "" {
			ui.Text(c, loc().QRCodeEmpty).TextColor(black.Alpha(0.45))
			return
		}
		if bmp := qrBitmap(content, cfg.size); bmp != nil {
			ui.Image(c, bmp).Width(cfg.size).Height(cfg.size)
			return
		}
		ui.Text(c, loc().QRCodeError).TextColor(black.Alpha(0.45))
	})
	return panel
}

// qrCache 按内容、显示尺寸缓存位图：即时模式每帧都会重建视图，而
// ui.NewBitmap 的转换与二维码编码都不便宜（文档要求位图只创建一次），
// 复用同一个 *ui.Bitmap 也让 MyGo 的纹理按稳定对象复用。
var qrCache sync.Map // string -> *ui.Bitmap

// qrBitmap 返回内容对应的二维码位图（黑码白底）；内容无法编码时返回 nil。
// 位图按「每模块 k 个整数像素」生成并做 2× 超采样（k ≥ 2×显示尺寸 / 模块数）：
// 此前固定 256px 再缩放到显示尺寸，模块节距是非整数，码点边缘发虚、
// 模块宽度不均。
func qrBitmap(content string, size float32) *ui.Bitmap {
	key := fmt.Sprintf("%s|%v", content, size)
	if v, ok := qrCache.Load(key); ok {
		return v.(*ui.Bitmap)
	}
	qr, err := qrcode.New(content, qrcode.Medium)
	if err != nil {
		return nil
	}
	modules := len(qr.Bitmap())
	k := int(math.Ceil(2 * float64(size) / float64(modules)))
	if k < 1 {
		k = 1
	}
	qr.DisableBorder = true
	qr.ForegroundColor = color.RGBA{A: 255}
	qr.BackgroundColor = color.RGBA{R: 255, G: 255, B: 255, A: 255}
	bmp := ui.NewBitmap(qr.Image(-k))
	qrCache.Store(key, bmp)
	return bmp
}
