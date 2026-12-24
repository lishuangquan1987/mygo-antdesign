package ant_test

import (
	"bytes"
	"image/png"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// d1PNG 把当前 Tester 帧编码成 PNG，用于比较动画前后的像素。
func d1PNG(t *testing.T, tt *ui.Tester) []byte {
	t.Helper()
	img := tt.Image()
	if img == nil {
		t.Fatal("d1: 无渲染帧")
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("d1: PNG 编码失败: %v", err)
	}
	return buf.Bytes()
}

// d1DarkPixels 统计区域内比背景明显更暗的像素数。
func d1DarkPixels(tt *ui.Tester, x0, y0, x1, y1 int) int {
	img := tt.Image()
	if img == nil {
		return 0
	}
	br, _, _, _ := img.At(2, 2).RGBA()
	bg := int(br >> 8)
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			r, _, _, _ := img.At(x, y).RGBA()
			if int(r>>8) <= bg-3 {
				n++
			}
		}
	}
	return n
}

// TestDisplay1CardBorderlessHasShadow 对应 DISPLAY-01：CardBordered(false)
// 必须像 antd 一样带 boxShadowTertiary，而不是只删掉边框、在白底上隐形。
// 无标题、空内容的无边框卡除了阴影外全是白底，扫描整帧任何明显更暗的像素
// 即阴影存在。
func TestDisplay1CardBorderlessHasShadow(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			ant.Card("", func() {}, ant.CardBordered(false))
		})
	}
	tt := ui.NewTester(view, 240, 120)
	tt.Frame()
	tt.Frame()
	if got := d1DarkPixels(tt, 0, 0, 240, 120); got == 0 {
		t.Fatal("CardBordered(false) 在亮色下没有任何可见阴影（应带 antd boxShadowTertiary）")
	}

	// 暗色同样应带阴影（antd 暗色用白色低透明度阴影）。
	darkView := func() {
		ant.Apply(ant.Dark())
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			ant.Card("", func() {}, ant.CardBordered(false))
		})
	}
	td := ui.NewTester(darkView, 240, 120)
	td.Frame()
	td.Frame()
	img := td.Image()
	if img == nil {
		t.Fatal("d1: 暗色无渲染帧")
	}
	br, _, _, _ := img.At(2, 2).RGBA()
	bg := int(br >> 8)
	diff := 0
	for y := 0; y < 120; y++ {
		for x := 0; x < 240; x++ {
			r, _, _, _ := img.At(x, y).RGBA()
			if int(r>>8) >= bg+2 {
				diff++
			}
		}
	}
	if diff == 0 {
		t.Fatal("CardBordered(false) 在暗色下没有任何可见阴影（应带 antd boxShadowTertiary）")
	}
}

// TestDisplay1CardExtraWithoutTitleStaysRight 对应 DISPLAY-02：无标题但带
// CardExtra 时，extra 必须仍靠右（antd extra 的 margin-inline-start:auto）。
func TestDisplay1CardExtraWithoutTitleStaysRight(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			ant.Card("", func() { ant.Paragraph("正文") }, ant.CardExtra(func() {
				ant.Button("更多A", ant.ButtonText())
			}))
		})
	}
	tt := ui.NewTester(view, 360, 140)
	tt.Frame()
	tt.Frame()
	r, ok := tt.Find("更多A")
	if !ok {
		t.Fatal("未找到无标题卡片的 extra 按钮「更多A」")
	}
	if r.X < 200 {
		t.Fatalf("无标题 Card 的 extra 贴在左侧：x=%.1f（画布 360，应贴右约 x=282）", r.X)
	}
	if r.X+r.W > 330 {
		t.Fatalf("无标题 Card 的 extra 超出卡片右侧：right=%.1f", r.X+r.W)
	}
}

// TestDisplay1CardHoverableShadow 对应 P2-04：hoverable 卡片悬停时应出现
// antd boxShadowCard 的三层阴影（而不是静态无阴影或旧单层阴影）。
func TestDisplay1CardHoverableShadow(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			ant.Card("悬停查看", func() { ant.Paragraph("说明") }, ant.CardHoverable())
		})
	}
	tt := ui.NewTester(view, 300, 200)
	tt.Frame()
	tt.Frame()
	r, ok := tt.Find("说明")
	if !ok {
		t.Fatal("未找到 hoverable 卡片正文「说明」")
	}
	bottom := int(math.Round(float64(r.Y + r.H + 24))) // 正文底部 + 内容下内边距 24
	band0, band1 := bottom+2, bottom+16
	if band1 > 200 {
		band1 = 200
	}
	before := d1DarkPixels(tt, 40, band0, 260, band1)
	if before != 0 {
		t.Fatalf("悬停前卡片下方就有阴影像素 %d（默认卡应无阴影）", before)
	}
	if err := tt.Hover("悬停查看"); err != nil {
		t.Fatalf("悬停卡片失败: %v", err)
	}
	tt.Advance(300 * time.Millisecond) // 等 box-shadow / border-color 的 200ms 过渡结束
	tt.Frame()
	tt.Frame()
	after := d1DarkPixels(tt, 40, band0, 260, band1)
	if after == 0 {
		t.Fatalf("悬停 300ms 后卡片下方仍无阴影（band y=%d..%d）；boxShadowCard 未生效", band0, band1)
	}
}

// TestDisplay1BadgeProcessingPulse 对应 P2-07：BadgeStatusProcessing 应像
// antd .ant-badge-status-processing::after 一样持续扩散淡出；其它状态保持静态。
func TestDisplay1BadgeProcessingPulse(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ui.Row().Style(s.Padding(8)).Children(func() {
			ant.BadgeStatus(ant.BadgeStatusProcessing, "部署中")
		})
	}
	tt := ui.NewTester(view, 200, 40)
	tt.Frame()
	first := d1PNG(t, tt)
	if !tt.FrameRequested() {
		t.Fatal("processing 状态徽标没有请求后续帧，脉冲动画未启动")
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	second := d1PNG(t, tt)
	if bytes.Equal(first, second) {
		t.Fatal("processing 状态徽标 300ms 后像素无变化，扩散脉冲未生效")
	}

	// 非 processing 状态不应有持续动画。
	staticView := func() {
		ant.Apply(ant.Light())
		ui.Row().Style(s.Padding(8)).Children(func() {
			ant.BadgeStatus(ant.BadgeStatusSuccess, "运行中")
		})
	}
	ts := ui.NewTester(staticView, 200, 40)
	ts.Frame()
	if ts.FrameRequested() {
		t.Error("success 状态徽标不应持续请求帧（只有 processing 才有脉冲）")
	}
}

// TestDisplay1AvatarLargeFontAndSquareRadius 对应 P2-08：antd 三档文字头像
// 的字号都是 14px（大字头像不放大首字）；方形圆角按档位 4/6/8，large 方形为 8。
func TestDisplay1AvatarLargeFontAndSquareRadius(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
			ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
				ant.Avatar("王", ant.AvatarSize(ant.Large))
				ant.Avatar("C", ant.AvatarSize(ant.Large))
			})
			ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
				ant.Avatar("方", ant.AvatarSquare(), ant.AvatarSize(ant.Large))
			})
		})
	}
	tt := ui.NewTester(view, 240, 160)
	tt.Frame()
	tt.Frame()

	cjk, ok1 := tt.Find("王")
	latin, ok2 := tt.Find("C")
	if !ok1 || !ok2 {
		t.Fatal("未找到 large 头像的首字")
	}
	if d := math.Abs(float64(cjk.H - latin.H)); d > 0.4 {
		t.Fatalf("large 头像首字高度不一致：中文 %.1f vs 拉丁 %.1f（antd 两档同为 14px，应相等）", cjk.H, latin.H)
	}

	// large 方形 40px：半径 8 时 (x0+3, y0+0) 在圆角之外、显示背景；
	// 旧实现恒用半径 4 时该像素仍在灰底内。
	sq, ok := tt.Find("方")
	if !ok {
		t.Fatal("未找到 large 方形头像的首字")
	}
	cx, cy := sq.X+sq.W/2, sq.Y+sq.H/2
	x0, y0 := int(math.Round(float64(cx-20))), int(math.Round(float64(cy-20)))
	img := tt.Image()
	if img == nil {
		t.Fatal("d1: 无渲染帧")
	}
	br, _, _, _ := img.At(2, 2).RGBA()
	bg := int(br >> 8)
	r, _, _, _ := img.At(x0+3, y0).RGBA()
	if int(r>>8) < bg-12 {
		t.Fatalf("large 方形头像左上角 (x0+3,y0) 像素=%d，背景=%d：圆角仍为小半径（应 8px，antd borderRadiusLG）", int(r>>8), bg)
	}
}

// TestDisplay1BadgeAvatarInverseStaysWhite 对应 P2-10：antd 的徽标数字与头像
// 首字都用 colorTextLightSolid（恒白），不能因为主色很浅（AccentText 变深）
// 而翻转成近黑。
func TestDisplay1BadgeAvatarInverseStaysWhite(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light(ant.WithPrimary(s.Hex("#fadb14")))) // 亮黄主色：AccentText 会变近黑
		ui.Row().Style(s.Padding(16), s.Gap(24), s.Align(s.Center)).Children(func() {
			ant.Badge(5, func() { ant.Avatar("Z") })
			ant.Avatar("李")
		})
	}
	tt := ui.NewTester(view, 320, 120)
	tt.Frame()
	tt.Frame()
	tt.Frame()

	li, ok := tt.Find("Z")
	if !ok {
		t.Fatal("未找到徽标下的头像首字「Z」")
	}
	img := tt.Image()
	if img == nil {
		t.Fatal("d1: 无渲染帧")
	}
	// 肩标（32px 头像）中心在头像右上角；徽标内高 20，文本居中。
	ax, ay := li.X+li.W/2, li.Y+li.H/2
	bcx, bcy := int(math.Round(float64(ax+16))), int(math.Round(float64(ay-16)))
	whiteBadge := 0
	for y := bcy - 8; y <= bcy+8; y++ {
		for x := bcx - 8; x <= bcx+8; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if r>>8 > 200 && g>>8 > 200 && b>>8 > 200 {
				whiteBadge++
			}
		}
	}
	if whiteBadge == 0 {
		t.Fatalf("浅主色下 Badge 数字反色不是白色：徽标中心 (%d,%d) 周围没有白/浅色文字像素（antd badgeTextColor=colorTextLightSolid）", bcx, bcy)
	}

	name, ok := tt.Find("李")
	if !ok {
		t.Fatal("未找到文字头像「李」")
	}
	whiteAvatar := 0
	for y := int(name.Y) - 2; y < int(name.Y+name.H)+2; y++ {
		for x := int(name.X) - 2; x < int(name.X+name.W)+2; x++ {
			_, g, _, _ := img.At(x, y).RGBA()
			if g>>8 > 230 {
				whiteAvatar++
			}
		}
	}
	if whiteAvatar == 0 {
		t.Fatal("浅主色下 Avatar 首字不是白色（antd avatarColor=colorTextLightSolid）")
	}
}
