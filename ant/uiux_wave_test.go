package ant_test

import (
	"image"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// waveOuterRect is the ring's possible area around b: 6px plus 1px for
// anti-aliasing. It excludes the element's interior so state changes there do
// not count as click-wave evidence.
func waveOuterRect(b ui.Rect, pad float32) image.Rectangle {
	x0, y0 := int(b.X-pad), int(b.Y-pad)
	return image.Rect(x0, y0, int(b.X+b.W+pad), int(b.Y+b.H+pad))
}

// waveRingMask counts changed pixels outside b, on the 1px band just outside.
func waveRingDiff(a, baseline *image.RGBA, b ui.Rect, pad float32) int {
	outer := waveOuterRect(b, pad)
	outer = outer.Intersect(a.Bounds()).Intersect(baseline.Bounds())
	inner := image.Rect(int(b.X), int(b.Y), int(b.X+b.W), int(b.Y+b.H))
	n := 0
	for y := outer.Min.Y; y < outer.Max.Y; y++ {
		for x := outer.Min.X; x < outer.Max.X; x++ {
			if image.Pt(x, y).In(inner) {
				continue
			}
			ar, ag, ab, _ := a.At(x, y).RGBA()
			br, bg, bb, _ := baseline.At(x, y).RGBA()
			if ar != br || ag != bg || ab != bb {
				n++
			}
		}
	}
	return n
}

// waveExtentLeft measures how many consecutive pixels immediately left of b
// differ from baseline along its vertical centre.
func waveExtentLeft(img, baseline *image.RGBA, b ui.Rect) int {
	y := int(b.Y + b.H/2)
	extent := 0
	for x := int(b.X) - 1; x >= int(b.X)-12 && x >= 1; x-- {
		ar, ag, ab, _ := img.At(x, y).RGBA()
		br, bg, bb, _ := baseline.At(x, y).RGBA()
		if ar == br && ag == bg && ab == bb {
			if extent > 0 {
				break
			}
			continue
		}
		extent = int(b.X) - x
	}
	return extent
}

// TestUIUXClickWaveButtonContract 对照 antd 6.7.2 _util/wave/style.js：
// Button 点击后主按钮外有主色的 6px 扩散环（400ms EaseOutCirc）、整环
// 2s 后 opacity 0 卸载；普通文字按钮不属于 Wave 范围，禁用 / loading 无
// 反馈，ReduceMotion 下不播；Enter 激活也走 click → Wave。
func TestUIUXClickWaveButtonContract(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Button("主要", ant.Primary(), ant.OnClick(func() { clicks++ }))
		})
	}, 360, 120)
	tt.Frame()
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "主要")
	if !ok {
		t.Fatal("未找到主按钮")
	}
	b := info.Bounds
	tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Advance(300 * time.Millisecond)
	hovered := uiuxCopy(tt.Image())

	tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	if clicks != 1 {
		t.Fatalf("点击回调 = %d，want 1", clicks)
	}
	clicked0 := uiuxCopy(tt.Image())
	if n := waveRingDiff(clicked0, hovered, b, 8); n != 0 {
		t.Errorf("点击第一帧尚未推进时间就出现 %d 个环像素（antd box-shadow 从 0 开始）", n)
	}
	tt.Advance(96 * time.Millisecond)
	early := uiuxCopy(tt.Image())
	extEarly := waveExtentLeft(early, hovered, b)
	t.Logf("early extent=%d ringPixels=%d", extEarly, waveRingDiff(early, hovered, b, 8))
	if extEarly <= 0 {
		t.Fatal("点击 100ms 后按钮周围没有 Wave 扩散环")
	}
	if !tt.FrameRequested() {
		t.Fatal("点击 100ms 后 Wave 已静止（应还在播 400ms / 2s 过渡）")
	}
	// Primary 实底按钮的 wave currentColor 是主色，环必须带蓝色相而不是一圈灰。
	px := early.RGBAAt(int(b.X)-1, int(b.Y+b.H/2))
	if px.B <= px.R+8 || px.B <= px.G+4 {
		t.Errorf("主按钮 Wave 环色不是主色蓝调: rgb=%d,%d,%d", px.R, px.G, px.B)
	}

	tt.Advance(300 * time.Millisecond) // ~400ms after click: spread reaches 6px
	spread := uiuxCopy(tt.Image())
	extSpread := waveExtentLeft(spread, hovered, b)
	t.Logf("400ms extent=%d ringPixels=%d", extSpread, waveRingDiff(spread, hovered, b, 8))
	if extSpread != 6 {
		t.Errorf("400ms 时扩散环宽度 = %dpx，want 6px（antd box-shadow 0 0 0 6px）", extSpread)
	}
	if extSpread <= extEarly {
		t.Errorf("环没有继续外扩: 100ms=%dpx, 400ms=%dpx", extEarly, extSpread)
	}

	tt.Advance(1700 * time.Millisecond) // 2.1s: entire ring gone
	done := uiuxCopy(tt.Image())
	if d := waveRingDiff(done, hovered, b, 8); d != 0 {
		t.Errorf("2.1s 后 Wave 环仍留下 %d 个像素", d)
	}
	if tt.FrameRequested() {
		t.Error("2.1s 后 Wave 仍请求动画帧")
	}
	if d := uiuxDiff(done, hovered); d != 0 {
		t.Errorf("Wave 结束后整个按钮与点击前 hover 稳定态有 %d 个像素差（环未完全清除或点击改了外观）", d)
	}
	tt.Close()
}

func TestUIUXClickWaveButtonExcludedCases(t *testing.T) {
	cases := []struct {
		name string
		view func()
		key  string
	}{
		{"text button", func() {
			ant.Button("文字按钮", ant.ButtonText())
		}, "文字按钮"},
		{"link button", func() {
			ant.Button("链接按钮", ant.ButtonLink())
		}, "链接按钮"},
		{"disabled", func() {
			ant.Button("禁用按钮", ant.Primary(), ant.Disabled(true))
		}, "禁用按钮"},
		{"loading", func() {
			ant.Button("加载中", ant.Primary(), ant.Loading(true))
		}, "加载中"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(24)).Children(tc.view)
			}, 360, 120)
			tt.Frame()
			tt.Frame()
			info, ok := tt.AccessByRole(ui.RoleButton, tc.key)
			if !ok {
				t.Fatalf("未找到按钮 %q", tc.key)
			}
			b := info.Bounds
			tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
			tt.Advance(300 * time.Millisecond)
			base := uiuxCopy(tt.Image())
			tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
			tt.Advance(96 * time.Millisecond)
			if n := waveRingDiff(tt.Image(), base, b, 8); n != 0 {
				t.Errorf("%s 不应有 Wave，96ms 时环区域出现 %d 个变化像素", tc.name, n)
			}
			if tt.FrameRequested() {
				t.Errorf("%s 没有 Wave 却仍在请求动画帧", tc.name)
			}
			tt.Close()
		})
	}
}

func waveFaceInRow(b ui.Rect, size float32) ui.Rect {
	return ui.Rect{X: b.X, Y: b.Y + (b.H-size)/2, W: size, H: size}
}

// TestUIUXClickWaveCheckboxQuick：Checkbox 的 TARGET_CLS 在 16px 本体上，
// 走 300ms EaseInOutCSS 的 wave-quick；只在勾选后播，取消勾选不播。
func TestUIUXClickWaveCheckboxQuick(t *testing.T) {
	agree := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Checkbox(agree, "同意协议")
		})
	}, 360, 120)
	tt.Frame()
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleCheckBox, "同意协议")
	if !ok {
		t.Fatal("未找到 Checkbox")
	}
	face := waveFaceInRow(info.Bounds, 16)
	center := ui.Point{X: info.Bounds.X + 8, Y: info.Bounds.Y + info.Bounds.H/2}
	tt.MoveTo(center)
	tt.Advance(300 * time.Millisecond)
	hoveredOff := uiuxCopy(tt.Image())

	tt.ClickAt(center)
	if !agree.Peek() {
		t.Fatal("点击后 Checkbox 未勾选")
	}
	tt.Advance(96 * time.Millisecond)
	mid := uiuxCopy(tt.Image())
	if n := waveRingDiff(mid, hoveredOff, face, 8); n == 0 {
		t.Fatal("Checkbox 勾选后 96ms 没有 Wave 环")
	}
	if !tt.FrameRequested() {
		t.Fatal("Checkbox wave-quick 在 96ms 已静止（应 300ms）")
	}
	tt.Advance(250 * time.Millisecond) // ~362ms: quick wave done
	checked := uiuxCopy(tt.Image())
	if n := waveRingDiff(checked, hoveredOff, face, 8); n != 0 {
		t.Errorf("Checkbox wave-quick 超过 300ms 后仍有 %d 个环像素", n)
	}
	if tt.FrameRequested() {
		t.Error("Checkbox wave-quick 300ms 后仍请求帧")
	}
	tt.Advance(100 * time.Millisecond)
	settled := uiuxCopy(tt.Image())
	if d := uiuxDiff(checked, settled); d != 0 {
		t.Errorf("Checkbox 勾选动画稳定后画面仍变化 %d 像素", d)
	}

	// 取消勾选：同一次点击只变回未选中态，不应出现 Wave。
	tt.ClickAt(center)
	if agree.Peek() {
		t.Fatal("再次点击后 Checkbox 应取消勾选")
	}
	tt.Advance(96 * time.Millisecond)
	if n := waveRingDiff(tt.Image(), settled, face, 8); n != 0 {
		t.Errorf("Checkbox 取消勾选时不应播 Wave，环区有 %d 个变化像素", n)
	}
	tt.Close()
}

// TestUIUXClickWaveRadioQuick：普通 Radio 同样只圈 16px 圆环本体、300ms；
// 已选项再点击也触发（antd 没按 checked 过滤），改选由 OnChange 驱动。
func TestUIUXClickWaveRadioQuick(t *testing.T) {
	val := ui.NewSignal("b")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.RadioGroup(func() {
				ant.Radio(val, "a", "甲")
				ant.Radio(val, "b", "乙")
			})
		})
	}, 360, 120)
	tt.Frame()
	tt.Frame()
	b, ok := tt.AccessByRole(ui.RoleRadio, "乙")
	if !ok {
		t.Fatal("未找到已选 Radio")
	}
	faceB := waveFaceInRow(b.Bounds, 16)
	centerB := ui.Point{X: b.Bounds.X + 8, Y: b.Bounds.Y + b.Bounds.H/2}
	tt.MoveTo(centerB)
	tt.Advance(300 * time.Millisecond)
	hovered := uiuxCopy(tt.Image())

	tt.ClickAt(centerB)
	if val.Peek() != "b" {
		t.Fatal("重新点击已选 Radio 不应改变值")
	}
	tt.Advance(96 * time.Millisecond)
	mid := uiuxCopy(tt.Image())
	if n := waveRingDiff(mid, hovered, faceB, 8); n == 0 {
		t.Fatal("重新点击已选 Radio 没有 Wave")
	}
	if !tt.FrameRequested() {
		t.Fatal("Radio wave-quick 96ms 后已静止（应 300ms）")
	}
	tt.Advance(250 * time.Millisecond)
	done := uiuxCopy(tt.Image())
	if n := waveRingDiff(done, hovered, faceB, 8); n != 0 {
		t.Errorf("Radio wave-quick 300ms 后仍有 %d 个环像素", n)
	}
	if d := uiuxDiff(done, hovered); d != 0 {
		t.Errorf("重新点击当前 Radio 后稳定画面变了 %d 像素", d)
	}

	// 改选另一项：只替换值，本体 quick wave 仍应出现。
	a, ok := tt.AccessByRole(ui.RoleRadio, "甲")
	if !ok {
		t.Fatal("未找到未选 Radio")
	}
	centerA := ui.Point{X: a.Bounds.X + 8, Y: a.Bounds.Y + a.Bounds.H/2}
	faceA := waveFaceInRow(a.Bounds, 16)
	tt.ClickAt(centerA)
	if val.Peek() != "a" {
		t.Fatal("点击甲后 value 未变为 a")
	}
	tt.Advance(96 * time.Millisecond)
	if n := waveRingDiff(tt.Image(), hovered, faceA, 8); n == 0 {
		t.Error("改选未选 Radio 没有 Wave")
	}
	tt.Close()
}

// waveAt 点击后先推进到 ms 并返回截图。
func waveAt(tt *ui.Tester, since *time.Duration, mark time.Duration) *image.RGBA {
	if mark > *since {
		tt.Advance(mark - *since)
	}
	*since = mark
	return uiuxCopy(tt.Image())
}

// TestUIUXClickWaveNormalDuration：Switch / ToggleGroup / Toggle / FloatButton
// 用普通 wave：400ms 扩散完、2s 淡出（不是 quick 的 300ms）；整盒为
// target，只有禁用 / loading 不播。这里对稳定终态比较外圈，避免把控件
// 自身的选中态变化算成 wave。
func TestUIUXClickWaveNormalDuration(t *testing.T) {
	t.Run("switch", func(t *testing.T) {
		on := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24)).Children(func() {
				ant.Switch(on)
			})
		}, 360, 120)
		tt.Frame()
		tt.Frame()
		info, ok := tt.AccessByRole(ui.RoleSwitch, "开关")
		if !ok {
			t.Fatal("未找到 Switch")
		}
		b := info.Bounds
		center := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
		tt.MoveTo(center)
		tt.Advance(300 * time.Millisecond)
		hovered := uiuxCopy(tt.Image())
		tt.ClickAt(center)
		if !on.Peek() {
			t.Fatal("点击后 Switch 未打开")
		}
		var at time.Duration
		tt.Advance(100 * time.Millisecond)
		at = 100 * time.Millisecond
		early := uiuxCopy(tt.Image())
		if n := waveRingDiff(early, hovered, b, 8); n == 0 {
			t.Fatal("Switch 点击 100ms 后没有 Wave 环")
		}
		spread := waveAt(tt, &at, 420*time.Millisecond)
		done := waveAt(tt, &at, 2200*time.Millisecond)
		// 开关自身从 off→on 的轨道 / 把手阴影与 Wave 空间重叠：以已停稳
		// 的 on 态为基线，而不是点击前的 off 图。
		if n := waveRingDiff(spread, done, b, 8); n == 0 {
			t.Errorf("Switch Wave 420ms 相对 2.2s 终态已消失（应为 2s 淡出）")
		}
		if tt.FrameRequested() {
			t.Error("Switch Wave 结束后仍请求帧")
		}
		tt.Advance(200 * time.Millisecond)
		if d := uiuxDiff(done, tt.Image()); d != 0 {
			t.Errorf("Switch Wave 结束后画面仍变化 %d 像素", d)
		}
		tt.Close()
	})

	t.Run("toggle group radio button", func(t *testing.T) {
		selected := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24)).Children(func() {
				ant.ToggleGroup(selected, []string{"左", "中", "右"})
			})
		}, 360, 120)
		tt.Frame()
		tt.Frame()
		info, ok := tt.AccessByRole(ui.RoleRadio, "右")
		if !ok {
			t.Fatal("未找到 ToggleGroup 项")
		}
		b := info.Bounds
		center := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
		tt.MoveTo(center)
		tt.Advance(300 * time.Millisecond)
		hovered := uiuxCopy(tt.Image())
		tt.ClickAt(center)
		if selected.Peek() != 2 {
			t.Fatalf("点击右后 selected=%d，want 2", selected.Peek())
		}
		var at time.Duration
		tt.Advance(100 * time.Millisecond)
		at = 100 * time.Millisecond
		if n := waveRingDiff(tt.Image(), hovered, b, 8); n == 0 {
			t.Fatal("Radio.Button 点击后没有整颗按钮 Wave")
		}
		spread := waveAt(tt, &at, 420*time.Millisecond)
		done := waveAt(tt, &at, 2200*time.Millisecond)
		if n := waveRingDiff(spread, done, b, 8); n == 0 {
			t.Error("Radio.Button Wave 420ms 相对 2.2s 终态已消失（应为普通 2s 淡出）")
		}
		// 再点当前项也应有 feedback。
		tt.ClickAt(center)
		tt.Advance(96 * time.Millisecond)
		if n := waveRingDiff(tt.Image(), done, b, 8); n == 0 {
			t.Error("重复点击已选 Radio.Button 没有 Wave")
		}
		tt.Close()
	})

	t.Run("toggle", func(t *testing.T) {
		on := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24)).Children(func() {
				ant.Toggle(on, "加粗")
			})
		}, 360, 120)
		tt.Frame()
		tt.Frame()
		info, ok := tt.AccessByRole(ui.RoleToggleButton, "加粗")
		if !ok {
			t.Fatal("未找到 Toggle")
		}
		b := info.Bounds
		center := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
		tt.MoveTo(center)
		tt.Advance(300 * time.Millisecond)
		hovered := uiuxCopy(tt.Image())
		tt.ClickAt(center)
		if !on.Peek() {
			t.Fatal("点击后 Toggle 未打开")
		}
		tt.Advance(96 * time.Millisecond)
		if n := waveRingDiff(tt.Image(), hovered, b, 8); n == 0 {
			t.Fatal("Toggle 点击后没有整颗按钮 Wave")
		}
		tt.Advance(2200 * time.Millisecond)
		if n := waveRingDiff(tt.Image(), hovered, b, 8); n != 0 {
			t.Errorf("Toggle Wave 2.2s 后仍有 %d 个环像素", n)
		}
		tt.Close()
	})

	t.Run("float button", func(t *testing.T) {
		hits := 0
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24)).Children(func() {
				ant.FloatButton(ant.FloatInline(), ant.FloatPrimary(), ant.FloatDescription("帮助"), ant.FloatOnClick(func() { hits++ }))
			})
		}, 360, 160)
		tt.Frame()
		tt.Frame()
		info, ok := tt.AccessByRole(ui.RoleButton, "帮助")
		if !ok {
			t.Fatal("未找到 FloatButton")
		}
		b := info.Bounds
		center := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
		tt.MoveTo(center)
		tt.Advance(300 * time.Millisecond)
		hovered := uiuxCopy(tt.Image())
		tt.ClickAt(center)
		if hits != 1 {
			t.Fatalf("FloatButton 回调=%d，want 1", hits)
		}
		tt.Advance(96 * time.Millisecond)
		if n := waveRingDiff(tt.Image(), hovered, b, 8); n == 0 {
			t.Fatal("FloatButton 点击后没有 Wave")
		}
		tt.Advance(2200 * time.Millisecond)
		if n := waveRingDiff(tt.Image(), hovered, b, 8); n != 0 {
			t.Errorf("FloatButton Wave 2.2s 后仍有 %d 个环像素", n)
		}
		tt.Close()
	})
}

// TestUIUXClickWaveStepsAcrossRebuild：Steps 在 current 变化后整段 Dynamic
// 重建，Wave 必须由稳定 host 保存目标盒，且环色取点击后新状态（主色）而不是
// 点击前等待态的灰色；不同方向 / 点状布局的点击 target 同上。
func TestUIUXClickWaveStepsAcrossRebuild(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []ant.StepsOption
	}{
		{"horizontal", nil},
		{"vertical", []ant.StepsOption{ant.StepsVertical()}},
		{"title below", []ant.StepsOption{ant.StepsTitleVertical()}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			step := ui.NewSignal(0)
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(24)).Children(func() {
					ant.Steps(step, []ant.StepItem{ant.Step("第一步"), ant.Step("第二步"), ant.Step("第三步")},
						append(tc.opts, ant.StepsOnChange(func(int) {}))...)
				})
			}, 640, 300)
			tt.Frame()
			tt.Frame()
			if err := tt.Click("第二步"); err != nil {
				t.Fatalf("点击第二步失败：%v", err)
			}
			tt.Frame()
			if step.Peek() != 1 {
				t.Fatalf("点击后 current=%d，want 1", step.Peek())
			}
			// 可点击项是 RoleButton（其朗读名合并了“进行中 第二步”）；Wave
			// 的 target 只是其中 32px 的图标本体，由布局方向求它的盒。
			var item *navNode
			for _, n := range navNodes(tt) {
				if n.Role == ui.RoleButton && strings.Contains(n.Label, "第二步") {
					nn := n
					item = &nn
					break
				}
			}
			if item == nil {
				t.Fatal("未找到第二步 RoleButton 可访问节点")
			}
			icon := ui.Rect{X: float32(item.X), Y: float32(item.Y), W: 32, H: 32}
			switch tc.name {
			case "vertical":
				icon.X = float32(item.X)
			case "title below":
				icon.X = float32(item.X + (item.W-32)/2)
			}
			tt.Advance(2200 * time.Millisecond)
			done := uiuxCopy(tt.Image())
			if tt.FrameRequested() {
				t.Error("Steps Wave 2.2s 后仍请求帧")
			}
			// Replay a second click on the same step after the first has settled:
			// the wave must survive the Dynamic rebuild.
			if err := tt.Click("第二步"); err != nil {
				t.Fatalf("重复点击第二步失败：%v", err)
			}
			tt.Advance(96 * time.Millisecond)
			mid := uiuxCopy(tt.Image())
			if n := waveRingDiff(mid, done, icon, 8); n == 0 {
				t.Fatal("Steps 点击 96ms 后没有 Wave（Dynamic 重建把环丢了）")
			}
			if !tt.FrameRequested() {
				t.Fatal("Steps Wave 96ms 后已静止（应 400ms/2s）")
			}
			// Process icon 的 filled colorSource 为主色：环上有蓝调。
			px := mid.RGBAAt(int(icon.X)-1, int(icon.Y+icon.H/2))
			if px.B <= px.R+8 || px.B <= px.G+4 {
				t.Errorf("Steps Wave 环色不是当前步主色蓝调: rgb=%d,%d,%d", px.R, px.G, px.B)
			}
			tt.Advance(420 * time.Millisecond)
			late := uiuxCopy(tt.Image())
			if n := waveRingDiff(late, done, icon, 8); n == 0 {
				t.Error("Steps Wave 420ms 后已消失（应普通 2s 淡出）")
			}
			tt.Advance(1700 * time.Millisecond)
			after := uiuxCopy(tt.Image())
			if n := waveRingDiff(after, done, icon, 8); n != 0 {
				t.Errorf("Steps Wave 2.2s 后仍有 %d 个环像素", n)
			}
			tt.Close()
		})
	}
}

func TestUIUXClickWaveKeyboardAndReduceMotion(t *testing.T) {
	t.Run("keyboard", func(t *testing.T) {
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24)).Children(func() {
				ant.Button("键盘按钮", ant.Primary())
			})
		}, 360, 120)
		tt.Frame()
		tt.Frame()
		info, _ := tt.AccessByRole(ui.RoleButton, "键盘按钮")
		b := info.Bounds
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		tt.Advance(250 * time.Millisecond) // Focus ring, no color transition waiting
		focused := uiuxCopy(tt.Image())
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		tt.Advance(96 * time.Millisecond)
		// 焦点环仅围内侧 1px + 3px，Wave 会从 0 扩到 6px；量最外面第 5–6px
		// 与 FocusVisible 基线（无 Wave）在环带上的差异。
		if n := waveRingDiff(tt.Image(), focused, b, 8); n == 0 {
			t.Error("Enter 键盘激活没有播 Wave（antd 的 click 监听同样捕获键盘触发）")
		}
		tt.Advance(2100 * time.Millisecond)
		if !tt.Focused("键盘按钮") {
			t.Fatal("键盘 Wave 结束后焦点应仍留在按钮")
		}
		tt.Close()
	})

	t.Run("reduce motion", func(t *testing.T) {
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24)).Children(func() {
				ant.Button("减少动态", ant.Primary())
			})
		}, 360, 120)
		tt.Frame()
		tt.Frame()
		info, _ := tt.AccessByRole(ui.RoleButton, "减少动态")
		b := info.Bounds
		center := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
		tt.SetReduceMotion(true)
		tt.MoveTo(center)
		tt.Advance(300 * time.Millisecond)
		base := uiuxCopy(tt.Image())
		tt.ClickAt(center)
		tt.Advance(96 * time.Millisecond)
		if n := waveRingDiff(tt.Image(), base, b, 8); n != 0 {
			t.Errorf("ReduceMotion 下仍有 %d 个 Wave 像素（antd genNoMotionStyle 关闭过渡）", n)
		}
		if tt.FrameRequested() {
			t.Error("ReduceMotion 下 Wave 仍请求动画帧")
		}
		tt.Close()
	})
}
