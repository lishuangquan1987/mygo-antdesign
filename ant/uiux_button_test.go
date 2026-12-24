package ant_test

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"testing"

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
	tt := ui.NewTester(view, 600, 96)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r, ok := tt.Find("范围")
	if !ok {
		t.Fatal("未找到 RangeSlider")
	}
	before := btnUXSnap(tt)
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	after := btnUXSnap(tt)
	if n := btnUXDiff(before, after); n < 60 {
		t.Fatalf("RangeSlider 键盘聚焦后只变化了 %d 个像素：焦点不可见", n)
	}
	// 两个 knob 各 20% / 60%；组内聚焦时两颗手柄都画 antd 活动态（原生焦点
	// 归属不可见，至少保证 Tab 可见，而不是旧实现的两截蓝色括号）。
	thumb := float32(10)
	cy := int(math.Round(float64(r.Y + r.H/2)))
	for _, frac := range []float32{0.2, 0.6} {
		cx := int(math.Round(float64(r.X + thumb/2 + (r.W-thumb)*frac)))
		px := after.RGBAAt(cx+9, cy)
		bg := after.RGBAAt(1, 1)
		if px == bg {
			t.Errorf("聚焦后 %.0f%% 手柄 (+9,0) 处仍是背景 %v：该手柄未画焦点光环", frac*100, px)
		} else if px.B <= px.R {
			t.Errorf("%.0f%% 手柄焦点光环应带主色（蓝）色调，得到 %v", frac*100, px)
		}
	}
	// 不能再残留原生 MyGo 焦点环在根矩形上下方露出的两截蓝色括号：
	// 焦点环外扩 1px + 3px 宽（ant 主题）→ 根矩形上方 4px、下方 3px 处应是背景。
	bg := after.RGBAAt(1, 1)
	lowCX := int(math.Round(float64(r.X + thumb/2 + (r.W-thumb)*0.2)))
	for _, yy := range []int{int(r.Y) - 4, int(r.Y+r.H) + 3} {
		if yy < 0 || yy >= after.Bounds().Dy() {
			continue
		}
		if px := after.RGBAAt(lowCX, yy); px != bg {
			t.Errorf("RangeSlider 焦点态在根矩形外 y=%d 处仍有原生焦点环残留像素 %v（背景 %v）", yy, px, bg)
		}
	}
	if n := btnUXDiff(before, after); n > 0 {
		// 聚焦之外不应改变选中区间（0.2..0.6 的填充轨道保持）。
		mid := after.RGBAAt(int(math.Round(float64(r.X+r.W*0.4))), cy)
		if mid.B <= mid.R {
			t.Errorf("选中段在聚焦后丢失主色：%v", mid)
		}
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
	tt.Frame()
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
	tt.Frame()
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
