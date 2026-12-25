package ant_test

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// 本文件是 Round 1 UI/UX 审计（Button / Slider / RangeSlider）的修复回归。
// 用 Tester 的无窗口渲染 + 真实 Tab / 指针输入验证：
//   - RangeSlider 紧凑档不再漏出原生刻度 / 手柄残影（P1-01）；
//   - Slider / RangeSlider 键盘聚焦可见且为 antd 手柄活动态（P1-02）；
//   - Slider marks 文字居中于刻度点（P2-01）；
//   - Button 的 0 2px 0 0 outline 阴影只在 antd 的 variant 上出现（P2-04）；
//   - Button loading 不被并入 Disabled：仍可 Tab 聚焦、点击仍被拦截（P2-05）。

func btnUXCompact() []ant.ThemeOption {
	return []ant.ThemeOption{
		ant.WithDensity(ant.Compact), ant.WithSpacing(3),
		ant.WithRadius(4), ant.WithFontSize(12),
	}
}

func btnUXSnap(tt *ui.Tester) *image.RGBA {
	src := tt.Image()
	if src == nil {
		return nil
	}
	b := src.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Bounds(), src, b.Min, draw.Src)
	return out
}

// btnUXDiff 统计两张图里 RGB 任一通道差超过 2 的像素数。
func btnUXDiff(a, b *image.RGBA) int {
	if a == nil || b == nil || a.Bounds() != b.Bounds() {
		return -1
	}
	n := 0
	bnd := a.Bounds()
	for y := bnd.Min.Y; y < bnd.Max.Y; y++ {
		for x := bnd.Min.X; x < bnd.Max.X; x++ {
			pa, pb := a.RGBAAt(x, y), b.RGBAAt(x, y)
			if btnUXAbsInt(int(pa.R)-int(pb.R)) > 2 || btnUXAbsInt(int(pa.G)-int(pb.G)) > 2 || btnUXAbsInt(int(pa.B)-int(pb.B)) > 2 {
				n++
			}
		}
	}
	return n
}

func btnUXAbsInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func btnUXNear(a, b float32) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d <= 1.01
}

// btnUXSettle 推进 Tester 时钟并再取一帧：状态过渡（200/300ms）播完后再断言。
func btnUXSettle(tt *ui.Tester) {
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
}

// btnUXDiffIn 只统计 [x0,x1)×[y0,y1) 范围内的差异像素。
func btnUXDiffIn(a, b *image.RGBA, x0, y0, x1, y1 int) int {
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			pa, pb := a.RGBAAt(x, y), b.RGBAAt(x, y)
			if btnUXAbsInt(int(pa.R)-int(pb.R)) > 2 || btnUXAbsInt(int(pa.G)-int(pb.G)) > 2 || btnUXAbsInt(int(pa.B)-int(pb.B)) > 2 {
				n++
			}
		}
	}
	return n
}

// ---- P1-01 RangeSlider 紧凑档：覆盖层必须盖住原生刻度与旋钮 ----

func TestUIUXRangeSliderCompactOverlayCoversNativeGeometry(t *testing.T) {
	cases := []struct {
		name  string
		opt   []ant.ThemeOption
		step  bool
		wantH float32
	}{
		{"standard-step", nil, true, 28},
		{"compact-step", btnUXCompact(), true, 28},
		{"standard-plain", nil, false, 20},
		{"compact-plain", btnUXCompact(), false, 20},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lo, hi := ui.NewSignal(20.0), ui.NewSignal(60.0)
			opts := tc.opt
			withStep := tc.step
			view := func() {
				ant.Apply(ant.Light(opts...))
				c := ui.Current()
				ui.Column().Style(s.Padding(c.Theme().Space(4)), s.Width(s.Fill)).Children(func() {
					if withStep {
						ant.RangeSlider(lo, hi, ant.NumberRange(0, 100), ant.NumberStep(10),
							ant.AriaLabel("范围滑块")).Style(s.Width(s.Fill))
					} else {
						ant.RangeSlider(lo, hi, ant.NumberRange(0, 100),
							ant.AriaLabel("范围滑块")).Style(s.Width(s.Fill))
					}
				})
			}
			tt := ui.NewTester(view, 640, 140)
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()
			r, ok := tt.Find("范围滑块")
			if !ok {
				t.Fatal("未找到 RangeSlider")
			}
			if r.H != tc.wantH {
				t.Fatalf("根矩形高度 = %v, want %v（原生 20/28px，不随密度缩放）", r.H, tc.wantH)
			}
			img := btnUXSnap(tt)
			if img == nil {
				t.Fatal("无渲染帧")
			}
			bg := img.RGBAAt(1, 1)
			// 轨道画在 r 中央、默认手柄半径 5（活动态 6）：28 高的行手柄底边最低
			// 到 r.Y+20，20 高的行到 r.Y+16。原生 knob 底边在 r.Y+18、刻度在
			// r.Y+22 左右。若覆盖层没到原生下缘，下面这条带会出现非背景像素
			// （紧凑档旧实现 r.H=21，会漏出 11 根刻度与月牙）。
			bandTop := int(r.Y) + 20
			if !tc.step {
				bandTop = int(r.Y) + 16
			}
			for y := bandTop; y < int(r.Y+r.H); y++ {
				for x := int(r.X + 1); x < int(r.X+r.W-1); x++ {
					if px := img.RGBAAt(x, y); px != bg {
						t.Fatalf("RangeSlider 下缘 (x=%d, y=%d) 有原生残留像素 %v（背景 %v）；覆盖层未盖住原生刻度/旋钮", x, y, px, bg)
					}
				}
			}
		})
	}
}

// ---- P1-02 键盘焦点可见 ----

func TestUIUXSliderKeyboardFocusVisible(t *testing.T) {
	v := ui.NewSignal(50.0)
	view := func() {
		ant.Apply(ant.Light())
		c := ui.Current()
		ui.Column().Style(s.Padding(c.Theme().Space(6)), s.Width(s.Fill)).Children(func() {
			ant.Slider(v, ant.AriaLabel("音量")).Style(s.Width(360))
			ant.Button("其他", ant.AriaLabel("其他动作"))
		})
	}
	tt := ui.NewTester(view, 480, 130)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r, ok := tt.Find("音量")
	if !ok {
		t.Fatal("未找到 Slider")
	}
	before := btnUXSnap(tt)
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("音量") {
		t.Fatal("Tab 没有把焦点移到 Slider")
	}
	btnUXSettle(tt) // 200ms 手柄过渡 / 气泡出现
	after := btnUXSnap(tt)
	if n := btnUXDiff(before, after); n < 40 {
		t.Fatalf("Slider 键盘聚焦后只变化了 %d 个像素：焦点仍不可见", n)
	}
	// 手柄中心在 50%：x = r.X + r.W/2；活动态外圈 halo 半径 12、手柄半径 6。
	// 取中心右侧 9px、垂直居中：应在 halo 环内（蓝色 20% 叠加），而不是背景。
	cx, cy := int(math.Round(float64(r.X+r.W/2))), int(math.Round(float64(r.Y+r.H/2)))
	px := after.RGBAAt(cx+9, cy)
	bg := after.RGBAAt(1, 1)
	if px == bg {
		t.Fatalf("聚焦后手柄 (+9,0) 处仍是背景色 %v：未画 antd 手柄焦点光环", px)
	}
	if px.B <= px.R {
		t.Errorf("聚焦光环应带主色（蓝）色调，得到 %v", px)
	}
	// 失焦：再按一次 Tab 移到下一个可聚焦按钮，Slider 画面应恢复为默认。
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("其他动作") {
		t.Fatal("第二次 Tab 没有把焦点移出 Slider")
	}
	btnUXSettle(tt) // 失焦后 200ms 过渡回到默认
	blurred := btnUXSnap(tt)
	// 此时焦点在下方按钮（它有自己的焦点环，不在本区域），只比较活动手柄的
	// 焦点光环范围（中心 ±13px，覆盖 24px 光环）。
	cx0, cy0 := int(math.Round(float64(r.X+r.W/2))), int(math.Round(float64(r.Y+r.H/2)))
	if n := btnUXDiffIn(before, blurred, cx0-13, cy0-13, cx0+13, cy0+13); n != 0 {
		t.Errorf("失焦后 Slider 区域与默认态仍有 %d 个像素不同：焦点态没有复原", n)
	}
}

func TestUIUXRangeSliderKeyboardFocusVisible(t *testing.T) {
	lo, hi := ui.NewSignal(20.0), ui.NewSignal(60.0)
	view := func() {
		ant.Apply(ant.Light())
		c := ui.Current()
		ui.Column().Style(s.Padding(c.Theme().Space(6)), s.Width(s.Fill)).Children(func() {
			ant.RangeSlider(lo, hi, ant.AriaLabel("范围")).Style(s.Width(400))
		})
	}
	tt := ui.NewTester(view, 600, 140)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r, ok := tt.Find("范围")
	if !ok {
		t.Fatal("未找到 RangeSlider")
	}
	before := btnUXSnap(tt)
	thumb := float32(10)
	cy := int(math.Round(float64(r.Y + r.H/2)))
	center := func(frac float32) int {
		return int(math.Round(float64(r.X + thumb/2 + (r.W-thumb)*frac)))
	}
	cx0, cx1 := center(0.2), center(0.6)
	bg := before.RGBAAt(1, 1)
	isHalo := func(px color.RGBA) bool { return int(px.B) > int(px.R)+10 && int(px.B) > 240 }
	// halo 取样点避开 4px 轨道与手柄本体：(+8,-7) 位于半径 12 的光环内、轨道外
	// （低值柄右侧还压着浅蓝选中段 #91caff，直接取 (cy) 会误判成 halo）。
	haloAt := func(img *image.RGBA, cx int) color.RGBA { return img.RGBAAt(cx+8, cy-7) }
	tt.Key(0, ui.KeyTab)
	btnUXSettle(tt) // 200ms 手柄过渡
	after := btnUXSnap(tt)
	if n := btnUXDiff(before, after); n < 60 {
		t.Fatalf("RangeSlider 键盘聚焦后只变化了 %d 个像素：焦点不可见", n)
	}
	// Tab 进入范围滑块先聚焦低柄（MyGo 原生 Tab 顺序）：只低柄是活动态
	// （Round3：不再两柄同亮；高柄聚焦时高亮会慢半拍到第一次改值 —— 见报告）。
	if px := haloAt(after, cx0); !isHalo(px) {
		t.Errorf("Tab 聚焦后低柄 (+9,0)=%v，应为主色 halo", px)
	}
	if px := haloAt(after, cx1); isHalo(px) {
		t.Errorf("Tab 只聚焦低柄时高柄 (+9,0)=%v 不应有 halo（两柄同亮未修）", px)
	}
	// 原生的 MyGo 焦点环括号（3px 宽 + 1px 外扩）不能再从根矩形上下露出：
	// 下方 3px 处必须是背景（气泡只在上方）；上方 4px 处不能是 antd 的浅蓝
	// primaryBorder 括号（气泡是深色反色底，允许存在）。
	for _, cx := range []int{cx0, cx1} {
		if px := after.RGBAAt(cx, int(r.Y+r.H)+3); px != bg {
			t.Errorf("RangeSlider 焦点态根矩形下方 y=+3 仍有原生焦点环残留 %v（背景 %v）", px, bg)
		}
	}
	if px := after.RGBAAt(cx0, int(r.Y)-4); px != bg && px.B > px.R+20 && px.G > 180 {
		t.Errorf("RangeSlider 焦点态根矩形上方 y=-4 仍有原生浅蓝括号 %v", px)
	}
	// 活动柄随值变切换：Tab 到高柄 + Right 改高柄值 → 高柄亮、低柄灭。
	tt.Key(0, ui.KeyTab) // → 高柄
	tt.Frame()
	tt.Key(0, ui.KeyRight) // 高柄 60 → 61（值变即活动柄）
	tt.Frame()
	btnUXSettle(tt)
	moved := btnUXSnap(tt)
	if px := haloAt(moved, cx1); !isHalo(px) {
		t.Errorf("高柄改值后 (+9,0)=%v，应为主色 halo", px)
	}
	if px := haloAt(moved, cx0); isHalo(px) {
		t.Errorf("高柄改值后低柄 (+9,0)=%v 仍有 halo：活动柄未切到高柄", px)
	}
	if hi.Peek() != 61 {
		t.Errorf("高柄 Right 后 = %v, want 61", hi.Peek())
	}
	// 选中段在聚焦后仍保持主色。
	mid := after.RGBAAt(int(math.Round(float64(r.X+r.W*0.4))), cy)
	if mid.B <= mid.R {
		t.Errorf("选中段在聚焦后丢失主色：%v", mid)
	}
}

// TestUIUXSliderHoverScope 验证 antd 的两级 hover：滑轨 hover 只提亮轨道与
// 2px 描边（手柄不放大、无光环）；指针到手柄上才放大到 12px 并出现光环。
func TestUIUXSliderHoverScope(t *testing.T) {
	v := ui.NewSignal(50.0)
	view := func() {
		ant.Apply(ant.Light())
		c := ui.Current()
		ui.Column().Style(s.Padding(c.Theme().Space(6)), s.Width(s.Fill)).Children(func() {
			ant.Slider(v, ant.AriaLabel("音量")).Style(s.Width(360))
		})
	}
	tt := ui.NewTester(view, 480, 96)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r, ok := tt.Find("音量")
	if !ok {
		t.Fatal("未找到 Slider")
	}
	cy := int(math.Round(float64(r.Y + r.H/2)))
	cx := int(math.Round(float64(r.X + r.W/2))) // 值 50：手柄中心
	bg := tt.Image().RGBAAt(1, 1)
	base := btnUXSnap(tt)
	// 滑轨 hover（25% 处，远离 50% 手柄）。
	tt.MoveTo(ui.Point{X: r.X + r.W*0.25, Y: r.Y + r.H/2})
	btnUXSettle(tt) // 200ms 轨道过渡 + 300ms dot
	track := btnUXSnap(tt)
	// (+9,0) 落在手柄右侧的未激活段 rail 上：滑轨 hover 时它应是提亮的中性色
	// （colorFillSecondary，灰阶），不能出现偏蓝的 20% 主色光环。
	if px := track.RGBAAt(cx+9, cy); px.B > px.R+2 {
		t.Errorf("滑轨 hover 不应出现手柄光环：(+9,0)=%v 带主色蓝；应只是中性 rail", px)
	}
	// 未激活段 rail（手柄右侧 80% 处）应被提亮：滑轨 hover 与默认态不同。
	railY := cy
	if base.RGBAAt(int(r.X+r.W*0.8), railY) == track.RGBAAt(int(r.X+r.W*0.8), railY) {
		t.Error("滑轨 hover 后未激活段 rail 颜色没有变化（antd railHoverBg = colorFillSecondary）")
	}
	// 手柄 hover：出现 20% 主色光环。
	tt.MoveTo(ui.Point{X: float32(cx), Y: r.Y + r.H/2})
	btnUXSettle(tt) // 200ms 手柄过渡
	handle := btnUXSnap(tt)
	px := handle.RGBAAt(cx+9, cy)
	if px == bg {
		t.Fatalf("手柄 hover 后 (+9,0) 仍是背景 %v：没有 antd 手柄 halo", px)
	}
	if px.B <= px.R {
		t.Errorf("手柄 hover 光环应带主色（蓝）色调，得到 %v", px)
	}
}

// ---- P2-01 marks 标签居中 ----

func TestUIUXSliderMarksCenteredOnTicks(t *testing.T) {
	cases := []struct {
		name  string
		opt   []ant.ThemeOption
		thumb float32
	}{
		{"standard", nil, 10},
		{"compact", btnUXCompact(), 7.5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			level := ui.NewSignal(2.0)
			opts := tc.opt
			view := func() {
				ant.Apply(ant.Light(opts...))
				c := ui.Current()
				ui.Column().Style(s.Padding(c.Theme().Space(6)), s.Width(s.Fill)).Children(func() {
					ant.Slider(level, ant.NumberRange(0, 3),
						ant.AriaLabel("滑块"),
						ant.SliderMarks(map[float64]string{0: "低", 1: "中", 2: "高", 3: "极高"}),
					).Style(s.Width(400))
				})
			}
			tt := ui.NewTester(view, 520, 130)
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()
			r, ok := tt.Find("滑块")
			if !ok {
				t.Fatal("未找到 Slider")
			}
			for k, label := range []string{"低", "中", "高", "极高"} {
				lr, ok := tt.Find(label)
				if !ok {
					t.Fatalf("未找到刻度标签 %q", label)
				}
				got := lr.X + lr.W/2
				// 与画轨/手柄同一坐标：起点 r.X+thumb/2、长度 r.W-thumb（同 antSlider）。
				want := r.X + tc.thumb/2 + (r.W-tc.thumb)*float32(k)/3
				if !btnUXNear(got, want) {
					t.Errorf("%s: 标签中心 x=%.1f, 刻度点 x=%.1f（相差 %.1fpx）；应如 antd Mark 以刻度值为中心",
						label, got, want, got-want)
				}
				if lr.Y < r.Y+r.H {
					t.Errorf("%s: 标签应在滑轨下方，得到 y=%.1f, 滑轨底=%.1f", label, lr.Y, r.Y+r.H)
				}
			}
		})
	}
}

// ---- P2-04 Button 底部 outline 阴影 ----

func TestUIUXButtonOutlineShadowOnlyWhereAntdHasIt(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		c := ui.Current()
		ui.Column().Style(s.Padding(c.Theme().Space(6)), s.Gap(c.Theme().Space(5))).Children(func() {
			ant.Button("主要", ant.Primary(), ant.AriaLabel("主要按钮"))
			ant.Button("默认", ant.AriaLabel("默认按钮"))
			ant.Button("文字", ant.ButtonText(), ant.AriaLabel("文字按钮"))
			ant.Button("禁用", ant.Primary(), ant.Disabled(true), ant.AriaLabel("禁用按钮"))
		})
	}
	tt := ui.NewTester(view, 320, 300)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	img := btnUXSnap(tt)
	if img == nil {
		t.Fatal("无渲染帧")
	}
	bg := img.RGBAAt(1, 1)
	below := func(name string) color.RGBA {
		r, ok := tt.Find(name)
		if !ok {
			t.Fatalf("未找到 %q", name)
		}
		return img.RGBAAt(int(math.Round(float64(r.X+r.W/2))), int(math.Floor(float64(r.Y+r.H)))+1)
	}
	// antd 6.7.2：solid / outlined / dashed 有 0 2px 0 0 的底部阴影；primary 的
	// 是主色 10% 左右的 outline 色；text / filled / link 与禁用态没有。
	pp := below("主要按钮")
	if pp == bg {
		t.Errorf("主按钮下方 y=底+1 仍是背景 %v：缺 antd 的 0 2px 0 0 outline 阴影", pp)
	} else if pp.B <= pp.R {
		t.Errorf("主按钮阴影应带主色（蓝）色调，得到 %v", pp)
	}
	dp := below("默认按钮")
	if dp == bg {
		t.Errorf("默认描边按钮下方仍是背景 %v：缺 defaultShadow（0 2px 0 0 colorTmpOutline）", dp)
	} else if dp.R != dp.G || dp.G != dp.B {
		t.Errorf("默认描边按钮的阴影应为中性色（colorTmpOutline 2%%），得到 %v", dp)
	}
	for _, name := range []string{"文字按钮", "禁用按钮"} {
		if px := below(name); px != bg {
			t.Errorf("%s 不应有阴影，下方得到 %v（背景 %v）", name, px, bg)
		}
	}
}

// ---- P2-05 Button loading 不等于 disabled ----

func TestUIUXButtonLoadingStaysFocusableButBlocksClick(t *testing.T) {
	clicks := 0
	view := func() {
		ant.Apply(ant.Light())
		c := ui.Current()
		ui.Column().Style(s.Padding(c.Theme().Space(6)), s.Gap(c.Theme().Space(3))).Children(func() {
			ant.Button("加载中", ant.Primary(), ant.Loading(true),
				ant.AriaLabel("加载按钮"), ant.OnClick(func() { clicks++ }))
			ant.Button("普通", ant.AriaLabel("普通按钮"))
		})
	}
	tt := ui.NewTester(view, 360, 150)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	base := btnUXSnap(tt)
	// antd Button：loading 只加 ant-btn-loading / 拦 onClick，不设 disabled；
	// 因此加载按钮仍在 Tab 顺序里，只是按下去不执行。
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("加载按钮") {
		t.Fatal("loading 按钮应仍可被 Tab 聚焦（antd 只在 Disabled 时禁用）")
	}
	focused := btnUXSnap(tt)
	if btnUXDiff(base, focused) == 0 {
		t.Error("loading 按钮聚焦后没有可见焦点环")
	}
	if err := tt.Click("加载按钮"); err != nil {
		t.Fatalf("点击 loading 按钮失败: %v", err)
	}
	if clicks != 0 {
		t.Errorf("loading 按钮仍触发了 OnClick %d 次", clicks)
	}
	// 下一次 Tab 应落在普通按钮上（loading 没有把焦点陷阱住）。
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("普通按钮") {
		t.Error("Tab 未继续移动到下一个按钮")
	}
	// 供调试视觉：若上面像素断言偏离，可把快照存到 .audit 之外不可见；这里不落盘。
	_ = focused
}

// ---- Round 3 P2：控件级值气泡 / marks 点击 / 过渡 / Rating 语义 / 阴影 token ----

// darkPixels 统计 img 内 [x0,x1)×[y0,y1) 中三通道都 < 120 的像素数（气泡反色底）。
func btnUXDarkPixels(img *image.RGBA, x0, y0, x1, y1 int) int {
	b := img.Bounds()
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			px := img.RGBAAt(x, y)
			if px.R < 120 && px.G < 120 && px.B < 120 {
				n++
			}
		}
	}
	return n
}

// TestUIUXSliderValueBubbleHoverFocus 验证 Slider 的 antd 控件级值气泡：
// 手柄悬停 / 键盘聚焦时出现（反色底），指针移开与失焦后消失。
func TestUIUXSliderValueBubbleHoverFocus(t *testing.T) {
	v := ui.NewSignal(30.0)
	view := func() {
		ant.Apply(ant.Light())
		c := ui.Current()
		ui.Column().Style(s.Padding(c.Theme().Space(10)), s.Width(s.Fill)).Children(func() {
			ant.Slider(v, ant.AriaLabel("音量")).Style(s.Width(360))
			ant.Button("之后", ant.AriaLabel("之后动作"))
		})
	}
	tt := ui.NewTester(view, 480, 190)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r, ok := tt.Find("音量")
	if !ok {
		t.Fatal("未找到 Slider")
	}
	cx := r.X + 5 + (r.W-10)*0.3 // 值 30 的手柄中心 x
	cy := r.Y + r.H/2
	// 气泡画在手柄上方；扫描手柄上方 30px 宽 × 40px 高区域里的深色像素。
	region := func(img *image.RGBA) int {
		return btnUXDarkPixels(img, int(cx-30), int(r.Y-40), int(cx+30), int(r.Y-2))
	}
	base := btnUXSnap(tt)
	if n := region(base); n != 0 {
		t.Fatalf("默认态手柄上方不应有气泡，却有 %d 个深色像素", n)
	}
	// 悬停手柄：气泡出现。只悬停滑轨时（远离手柄）不应出现气泡。
	tt.MoveTo(ui.Point{X: r.X + r.W*0.8, Y: cy})
	btnUXSettle(tt)
	if n := region(btnUXSnap(tt)); n != 0 {
		t.Errorf("指针在滑轨（非手柄）上时不应有值气泡，得到 %d 个深色像素", n)
	}
	tt.MoveTo(ui.Point{X: cx, Y: cy})
	tt.Frame()
	// 过渡：200ms 起步后 100ms 的帧应尚未到终态（不是硬切）。
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	mid := btnUXSnap(tt)
	btnUXSettle(tt)
	hover := btnUXSnap(tt)
	if n := region(hover); n < 30 {
		t.Fatalf("手柄悬停后应显示值气泡（上方深色像素），只得到 %d 个", n)
	}
	if btnUXDiff(mid, hover) == 0 {
		t.Error("手柄 hover 状态没有 200ms 过渡：100ms 帧已与终态相同")
	}
	// 指针移到窗口空白处：气泡收起。
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	btnUXSettle(tt)
	if n := region(btnUXSnap(tt)); n != 0 {
		t.Errorf("指针移开后值气泡未消失，仍剩 %d 个深色像素", n)
	}
	// 键盘 Tab 聚焦：气泡出现；再 Tab 失焦后消失。
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("音量") {
		t.Fatal("Tab 没有把焦点移到 Slider")
	}
	btnUXSettle(tt)
	if n := region(btnUXSnap(tt)); n < 30 {
		t.Errorf("键盘聚焦 Slider 后应显示值气泡，得到 %d 个深色像素", n)
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("之后动作") {
		t.Fatal("第二次 Tab 没有把焦点移出 Slider")
	}
	btnUXSettle(tt)
	if n := region(btnUXSnap(tt)); n != 0 {
		t.Errorf("失焦后值气泡未消失，仍剩 %d 个深色像素", n)
	}
}

// TestUIUXRangeSliderValueBubbleAndActiveKnob 验证范围滑块：气泡只属于活动柄
// （悬停 / 拖动 / 键盘聚焦的柄），活动柄随改值切换。
func TestUIUXRangeSliderValueBubbleAndActiveKnob(t *testing.T) {
	lo, hi := ui.NewSignal(20.0), ui.NewSignal(60.0)
	view := func() {
		ant.Apply(ant.Light())
		c := ui.Current()
		ui.Column().Style(s.Padding(c.Theme().Space(10)), s.Width(s.Fill)).Children(func() {
			ant.RangeSlider(lo, hi, ant.AriaLabel("范围")).Style(s.Width(400))
		})
	}
	tt := ui.NewTester(view, 600, 190)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r, ok := tt.Find("范围")
	if !ok {
		t.Fatal("未找到 RangeSlider")
	}
	cy := r.Y + r.H/2
	cx0 := int(math.Round(float64(r.X + 5 + (r.W-10)*0.2)))
	cx1 := int(math.Round(float64(r.X + 5 + (r.W-10)*0.6)))
	above := func(img *image.RGBA, cx int) int {
		return btnUXDarkPixels(img, cx-28, int(r.Y-40), cx+28, int(r.Y-2))
	}
	if above(btnUXSnap(tt), cx0) != 0 || above(btnUXSnap(tt), cx1) != 0 {
		t.Fatal("默认态两个手柄上方都不应有气泡")
	}
	// 悬停低柄：只有低柄上方有气泡。
	tt.MoveTo(ui.Point{X: float32(cx0), Y: cy})
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	mid := btnUXSnap(tt)
	btnUXSettle(tt)
	img := btnUXSnap(tt)
	if btnUXDiff(mid, img) == 0 {
		t.Error("RangeSlider 低柄 hover 状态没有 200ms 过渡：100ms 帧已与终态相同")
	}
	if above(img, cx0) < 30 {
		t.Errorf("悬停低柄后低柄上方应有值气泡，得到 %d 个深色像素", above(img, cx0))
	}
	if above(img, cx1) != 0 {
		t.Errorf("只悬停低柄时高柄上方不应有气泡，得到 %d 个深色像素", above(img, cx1))
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	btnUXSettle(tt)
	// Tab（低柄）→ 低柄气泡；Tab（高柄）+ Right 改值 → 气泡切到高柄。
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	btnUXSettle(tt)
	img = btnUXSnap(tt)
	if above(img, cx0) < 30 || above(img, cx1) != 0 {
		t.Errorf("Tab 聚焦低柄后应只显示低柄气泡：low=%d high=%d", above(img, cx0), above(img, cx1))
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	btnUXSettle(tt)
	img = btnUXSnap(tt)
	if hi.Peek() != 61 {
		t.Fatalf("高柄 Right 后 = %v, want 61", hi.Peek())
	}
	if above(img, cx1) < 30 || above(img, cx0) != 0 {
		t.Errorf("高柄改值后应只显示高柄气泡：low=%d high=%d", above(img, cx0), above(img, cx1))
	}
}

// TestUIUXSliderMarksClickable 验证 marks 文字点击跳值（antd rc-slider Mark onClick）。
func TestUIUXSliderMarksClickable(t *testing.T) {
	v := ui.NewSignal(1.0)
	fired := 0
	view := func() {
		ant.Apply(ant.Light())
		c := ui.Current()
		ui.Column().Style(s.Padding(c.Theme().Space(6)), s.Width(s.Fill)).Children(func() {
			ant.Slider(v, ant.NumberRange(0, 3), ant.AriaLabel("档位"),
				ant.SliderMarks(map[float64]string{0: "低", 1: "中", 2: "高", 3: "极高"}),
				ant.OnChange(func() { fired++ })).Style(s.Width(360))
		})
	}
	tt := ui.NewTester(view, 480, 120)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	for _, tc := range []struct {
		label string
		want  float64
	}{{"极高", 3}, {"低", 0}, {"高", 2}} {
		lr, ok := tt.Find(tc.label)
		if !ok {
			t.Fatalf("未找到刻度文字 %q", tc.label)
		}
		tt.ClickAt(ui.Point{X: lr.X + lr.W/2, Y: lr.Y + lr.H/2})
		tt.Frame()
		if v.Peek() != tc.want {
			t.Fatalf("点击刻度 %q 后值 = %v, want %v", tc.label, v.Peek(), tc.want)
		}
	}
	if fired != 3 {
		t.Errorf("点击刻度触发 OnChange %d 次，want 3", fired)
	}
	// 禁用：点击刻度不改值、不回调。
	dv := ui.NewSignal(1.0)
	dfired := 0
	view2 := func() {
		ant.Apply(ant.Light())
		c := ui.Current()
		ui.Column().Style(s.Padding(c.Theme().Space(6)), s.Width(s.Fill)).Children(func() {
			ant.Slider(dv, ant.NumberRange(0, 3), ant.AriaLabel("禁用档位"),
				ant.SliderMarks(map[float64]string{0: "低", 1: "中", 2: "高", 3: "极高"}),
				ant.Disabled(true), ant.OnChange(func() { dfired++ })).Style(s.Width(360))
		})
	}
	tt2 := ui.NewTester(view2, 480, 120)
	tt2.SetLocale("zh-Hans")
	tt2.Frame()
	lr, ok := tt2.Find("极高")
	if !ok {
		t.Fatal("未找到禁用滑块的刻度文字")
	}
	tt2.ClickAt(ui.Point{X: lr.X + lr.W/2, Y: lr.Y + lr.H/2})
	tt2.Frame()
	if dv.Peek() != 1 || dfired != 0 {
		t.Errorf("禁用滑块点击刻度后值=%v 回调=%d，want 1/0", dv.Peek(), dfired)
	}
}

// TestUIUXRangeSliderMarksClickable 验证范围滑块的 marks 点击：最近柄跳到该
// 刻度（等距优先低柄），不越过另一柄。
func TestUIUXRangeSliderMarksClickable(t *testing.T) {
	lo, hi := ui.NewSignal(20.0), ui.NewSignal(60.0)
	fired := 0
	view := func() {
		ant.Apply(ant.Light())
		c := ui.Current()
		ui.Column().Style(s.Padding(c.Theme().Space(6)), s.Width(s.Fill)).Children(func() {
			ant.RangeSlider(lo, hi, ant.NumberRange(0, 100), ant.AriaLabel("区间"),
				ant.SliderMarks(map[float64]string{20: "20", 25: "25", 50: "50", 60: "60"}),
				ant.OnChange(func() { fired++ })).Style(s.Width(400))
		})
	}
	tt := ui.NewTester(view, 560, 130)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	click := func(label string) {
		lr, ok := tt.Find(label)
		if !ok {
			t.Fatalf("未找到刻度文字 %q", label)
		}
		tt.ClickAt(ui.Point{X: lr.X + lr.W/2, Y: lr.Y + lr.H/2})
		tt.Frame()
	}
	click("25")
	if lo.Peek() != 25 || hi.Peek() != 60 {
		t.Fatalf("点击 25 后区间 = %v..%v，want 25..60", lo.Peek(), hi.Peek())
	}
	click("50")
	if lo.Peek() != 25 || hi.Peek() != 50 {
		t.Fatalf("点击 50 后区间 = %v..%v，want 25..50", lo.Peek(), hi.Peek())
	}
	click("20")
	if lo.Peek() != 20 || hi.Peek() != 50 {
		t.Fatalf("点击 20 后区间 = %v..%v，want 20..50", lo.Peek(), hi.Peek())
	}
	if fired != 3 {
		t.Errorf("范围滑块点击刻度触发 OnChange %d 次，want 3", fired)
	}
}

// TestUIUXRatingSemanticsSizeAndFocus 验证 Rating（antd Rate）的尺寸档、radio
// 语义（aria-checked / posinset / setsize）与键盘焦点：Tab 逐星、方向键改值、
// Enter 选中该星、焦点星有可见焦点样式。
func TestUIUXRatingSemanticsSizeAndFocus(t *testing.T) {
	score := ui.NewSignal(2)
	view := func() {
		ant.Apply(ant.Light())
		c := ui.Current()
		ui.Column().Style(s.Padding(c.Theme().Space(6)), s.Gap(c.Theme().Space(4)), s.Width(s.Fill)).Children(func() {
			ant.Rating(score, ant.AriaLabel("评分"))
			ant.Rating(score, ant.AriaLabel("小评分"), ant.Size(ant.Small))
			ant.Rating(score, ant.AriaLabel("大评分"), ant.Size(ant.Large))
		})
	}
	tt := ui.NewTester(view, 480, 260)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	// 尺寸：starSize = controlHeight × 0.625（15/20/25），星间距 8。
	for _, tc := range []struct {
		name string
		star float32
	}{{"评分", 20}, {"小评分", 15}, {"大评分", 25}} {
		r, ok := tt.Find(tc.name)
		if !ok {
			t.Fatalf("未找到评分行 %q", tc.name)
		}
		want := 5*tc.star + 4*8
		if !btnUXNear(r.W, want) {
			t.Errorf("%s 行宽 = %.1f, want %.1f（5×%.0f + 4×8）", tc.name, r.W, want, tc.star)
		}
	}
	// a11y 语义：行是 radiogroup；每颗星 role=radio，aria-checked = value > index。
	if _, ok := tt.AccessByRole(ui.RoleRadioGroup, "评分"); !ok {
		t.Error("评分行应以 RoleRadioGroup + 名称「评分」暴露")
	}
	for i := 1; i <= 5; i++ {
		info, ok := tt.AccessByRole(ui.RoleRadio, fmt.Sprintf("评分 %d", i))
		if !ok {
			t.Fatalf("第 %d 颗星应以 RoleRadio 暴露，名称「评分 %d」", i, i)
		}
		if info.Checked != (i <= 2) {
			t.Errorf("第 %d 颗星 Checked = %v，want %v（value=2）", i, info.Checked, i <= 2)
		}
		if info.PosInSet != i {
			t.Errorf("第 %d 颗星 PosInSet = %d, want %d", i, info.PosInSet, i)
		}
	}
	// Tab → 第一颗星；焦点应有可见样式（虚线黄框 / 放大），且 Focused 名称正确。
	base := btnUXSnap(tt)
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("评分 1") {
		t.Fatal("Tab 应把焦点移到第一颗星「评分 1」")
	}
	btnUXSettle(tt)
	focused := btnUXSnap(tt)
	s1, _ := tt.Find("评分 1")
	region := func(img *image.RGBA) int {
		x0, y0 := int(s1.X-4), int(s1.Y-4)
		return btnUXDiffIn(img, base, x0, y0, int(s1.X+s1.W+4), int(s1.Y+s1.H+4))
	}
	if region(focused) < 20 {
		t.Errorf("第一颗星聚焦后周边只变化 %d 个像素：焦点不可见（应有黄色虚线框 + 1.1 缩放）", region(focused))
	}
	// 方向键改值（焦点星保持），aria-checked 随之更新。
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if score.Peek() != 3 {
		t.Fatalf("Right 后评分 = %d, want 3", score.Peek())
	}
	if a, ok := tt.AccessByRole(ui.RoleRadio, "评分 3"); !ok || !a.Checked {
		t.Errorf("Right 后第 3 颗星应 Checked=true（ok=%v checked=%v）", ok, a.Checked)
	}
	if a, ok := tt.AccessByRole(ui.RoleRadio, "评分 4"); !ok || a.Checked {
		t.Errorf("Right 后第 4 颗星应 Checked=false（ok=%v checked=%v）", ok, a.Checked)
	}
	// Tab 到第二颗星并 Enter 选中：值变为 2。
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("评分 2") {
		t.Fatal("Tab 应把焦点移到第二颗星「评分 2」")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if score.Peek() != 2 {
		t.Errorf("聚焦第二颗星按 Enter 后评分 = %d, want 2", score.Peek())
	}
	// 再按 Space：同点击当前值 → 清零（antd rc-rate Enter/Space 都触发星标 onClick）。
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if score.Peek() != 0 {
		t.Errorf("聚焦第二颗星再按 Space 后评分 = %d, want 0（再次点击清零）", score.Peek())
	}
}

// TestUIUXButtonShadowTokens 把按钮底部阴影钉到 antd 6.7.2 的 token：亮色默认
// button 阴影 = colorFillQuaternary(0.02) 黑；亮色主按钮 = colorPrimaryBg
// (#e6f4ff) 的 getAlphaColor；暗色默认阴影用 0.04 白（比旧 0.02 亮一档）。
func TestUIUXButtonShadowTokens(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		c := ui.Current()
		ui.Column().Style(s.Padding(c.Theme().Space(6)), s.Gap(c.Theme().Space(5))).Children(func() {
			ant.Button("默认", ant.AriaLabel("亮默认"))
			ant.Button("主要", ant.Primary(), ant.AriaLabel("亮主要"))
		})
	}
	tt := ui.NewTester(view, 320, 200)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	img := btnUXSnap(tt)
	below := func(name string) color.RGBA {
		r, ok := tt.Find(name)
		if !ok {
			t.Fatalf("未找到 %q", name)
		}
		return img.RGBAAt(int(math.Round(float64(r.X+r.W/2))), int(math.Floor(float64(r.Y+r.H)))+1)
	}
	if px := below("亮默认"); px != (color.RGBA{250, 250, 250, 255}) {
		t.Errorf("亮色默认按钮阴影 = %v, want (250,250,250) = 黑 2%% 叠白（colorFillQuaternary）", px)
	}
	if px := below("亮主要"); !colorNear(px, color.RGBA{230, 244, 255, 255}, 2) {
		t.Errorf("亮色主按钮阴影 = %v, want ≈(230,244,255) = colorPrimaryBg #e6f4ff", px)
	}
	// 暗色：defaultShadow 为白 4%（旧实现是 2%），在暗容器上应明显提亮。
	viewDark := func() {
		ant.Apply(ant.Dark())
		c := ui.Current()
		ui.Column().Style(s.Padding(c.Theme().Space(6)), s.Gap(c.Theme().Space(5))).Children(func() {
			ant.Button("暗默认", ant.AriaLabel("暗默认"))
			ant.Button("暗主要", ant.Primary(), ant.AriaLabel("暗主要"))
		})
	}
	ttd := ui.NewTester(viewDark, 320, 200)
	ttd.SetLocale("zh-Hans")
	ttd.Frame()
	imgD := btnUXSnap(ttd)
	bgD := imgD.RGBAAt(1, 1)
	belowD := func(name string) color.RGBA {
		r, ok := ttd.Find(name)
		if !ok {
			t.Fatalf("未找到 %q", name)
		}
		return imgD.RGBAAt(int(math.Round(float64(r.X+r.W/2))), int(math.Floor(float64(r.Y+r.H)))+1)
	}
	pxD := belowD("暗默认")
	if int(pxD.R)-int(bgD.R) < 7 || pxD.R != pxD.G || pxD.G != pxD.B {
		t.Errorf("暗色默认按钮阴影 = %v（背景 %v）：应比背景亮至少 7 且为中性 white 4%%", pxD, bgD)
	}
	if pxM := belowD("暗主要"); pxM == bgD {
		t.Errorf("暗色主按钮下方仍为背景 %v：缺阴影", bgD)
	}
}

func colorNear(a, b color.RGBA, tol int) bool {
	return btnUXAbsInt(int(a.R)-int(b.R)) <= tol &&
		btnUXAbsInt(int(a.G)-int(b.G)) <= tol &&
		btnUXAbsInt(int(a.B)-int(b.B)) <= tol
}
