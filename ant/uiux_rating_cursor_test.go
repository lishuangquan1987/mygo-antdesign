package ant_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXRatingCursor：antd 6.7.2 rate/style/index.js:9-13 的
// `.ant-rate-star` cursor:pointer；:80-84 的 `.ant-rate-disabled .ant-rate-star`
// cursor:default（不是 not-allowed）。v1 Rating 每颗星是 20×20 的
// ui.ButtonBase，整行 RoleSlider、朗读名「评分」；改前启用/禁用星中心 cursor
// 全 default(0)，星间 gap 也是 Default。本轮只给启用星加 pointer、禁用星
// 显式 default；未改点击/清零、hover 1.1、几何、颜色、动画或 API。
// 边界：v1 Rating 无 antd 的 allowHalf/tooltips/character 等 API，只覆盖
// 现有星标节点；整行与星间 gap 保持 Default，不把整行设成 pointer。
func TestUIUXRatingCursor(t *testing.T) {
	// 行 bounds 为 n 颗正方形星加 n-1 个 gap；由行宽和行高反推星间距，
	// 不写死密度/主题下的像素值。
	ratingRects := func(t *testing.T, tt *ui.Tester, n int) []ui.Rect {
		t.Helper()
		info, ok := tt.Access("评分")
		if !ok {
			t.Fatal("找不到 Rating 可访问滑块")
		}
		b := info.Bounds
		if n < 2 || b.H <= 0 || b.W <= 0 {
			t.Fatalf("Rating 行 bounds=%+v n=%d 不合法", b, n)
		}
		gap := (b.W - float32(n)*b.H) / float32(n-1)
		if gap < 0 {
			t.Fatalf("Rating 行 bounds=%+v n=%d 推出负 gap=%.2f", b, n, gap)
		}
		rects := make([]ui.Rect, n)
		for i := range n {
			rects[i] = ui.Rect{X: b.X + float32(i)*(b.H+gap), Y: b.Y, W: b.H, H: b.H}
		}
		return rects
	}
	checkStars := func(t *testing.T, tt *ui.Tester, rects []ui.Rect, want ui.Cursor) {
		t.Helper()
		for i, b := range rects {
			for _, p := range []ui.Point{
				{X: b.X + b.W/2, Y: b.Y + b.H/2},
				{X: b.X + 1, Y: b.Y + b.H/2},
				{X: b.X + b.W - 1, Y: b.Y + b.H/2},
				{X: b.X + b.W/2, Y: b.Y + 1},
				{X: b.X + b.W/2, Y: b.Y + b.H - 1},
			} {
				tt.Move(p.X, p.Y)
				tt.Frame()
				if got := tt.Cursor(); got != want {
					t.Fatalf("第 %d 颗星 (%.1f,%.1f) cursor = %v，want %v", i+1, p.X, p.Y, got, want)
				}
			}
		}
	}
	checkPoint := func(t *testing.T, tt *ui.Tester, x, y float32, want ui.Cursor, what string) {
		t.Helper()
		tt.Move(x, y)
		tt.Frame()
		if got := tt.Cursor(); got != want {
			t.Fatalf("%s (%.1f,%.1f) cursor = %v，want %v", what, x, y, got, want)
		}
	}
	checkGap := func(t *testing.T, tt *ui.Tester, rects []ui.Rect) {
		t.Helper()
		if len(rects) < 2 {
			t.Fatal("checkGap 需要至少两颗星")
		}
		left, right := rects[0], rects[1]
		checkPoint(t, tt, (left.X+left.W+right.X)/2, left.Y+left.H/2, ui.CursorDefault, "星间 gap")
	}
	checkRowDisabled := func(t *testing.T, tt *ui.Tester, disabled bool) {
		t.Helper()
		info, ok := tt.Access("评分")
		if !ok {
			t.Fatal("找不到 Rating 可访问滑块")
		}
		if info.Disabled != disabled {
			t.Fatalf("Rating 行 Access.Disabled=%v，want %v", info.Disabled, disabled)
		}
	}
	themes := []struct {
		name  string
		apply func(*ui.Context)
	}{
		{"light_standard", func(c *ui.Context) { ant.Apply(c, ant.Light()) }},
		{"light_compact", func(c *ui.Context) { ant.Apply(c, ant.Light(ant.WithDensity(ant.Compact))) }},
		{"dark_standard", func(c *ui.Context) { ant.Apply(c, ant.Dark()) }},
		{"dark_compact", func(c *ui.Context) { ant.Apply(c, ant.Dark(ant.WithDensity(ant.Compact))) }},
	}

	t.Run("enabled", func(t *testing.T) {
		score, fired := 3, 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(40).Children(func() {
				ant.Rating(c, &score, ant.OnChange(func() { fired++ }))
			})
		}, 360, 120)
		tt.Frame()
		checkRowDisabled(t, tt, false)
		rects := ratingRects(t, tt, 5)
		checkStars(t, tt, rects, ui.CursorPointer)
		checkGap(t, tt, rects)

		target := rects[3]
		cx, cy := target.X+target.W/2, target.Y+target.H/2
		tt.ClickAt(cx, cy)
		tt.Frame()
		if score != 4 || fired != 1 {
			t.Fatalf("点第 4 颗后 score=%d fired=%d，want 4/1", score, fired)
		}
		checkStars(t, tt, []ui.Rect{target}, ui.CursorPointer)
		tt.ClickAt(cx, cy)
		tt.Frame()
		if score != 0 || fired != 2 {
			t.Fatalf("再点第 4 颗清零后 score=%d fired=%d，want 0/2", score, fired)
		}
		checkStars(t, tt, []ui.Rect{rects[0]}, ui.CursorPointer)
	})

	t.Run("disabled", func(t *testing.T) {
		score, fired := 3, 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(40).Children(func() {
				ant.Rating(c, &score, ant.Disabled(true), ant.OnChange(func() { fired++ }))
			})
		}, 360, 120)
		tt.Frame()
		checkRowDisabled(t, tt, true)
		rects := ratingRects(t, tt, 5)
		checkStars(t, tt, rects, ui.CursorDefault)
		checkGap(t, tt, rects)
		target := rects[1]
		tt.ClickAt(target.X+target.W/2, target.Y+target.H/2)
		tt.Frame()
		if score != 3 || fired != 0 {
			t.Fatalf("禁用 Rating 点击后 score=%d fired=%d，want 3/0", score, fired)
		}
	})

	t.Run("hover_preview_and_scale", func(t *testing.T) {
		score, fired := 3, 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(40).Children(func() {
				ant.Rating(c, &score, ant.OnChange(func() { fired++ }))
			})
		}, 360, 120)
		tt.Frame()
		rects := ratingRects(t, tt, 5)
		centers := make([]ui.Point, 5)
		for i, b := range rects {
			centers[i] = ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
		}
		px := func(p ui.Point) color.RGBA { return tt.Image().RGBAAt(int(p.X), int(p.Y)) }
		filled, unfilled := px(centers[0]), px(centers[4])
		if filled == unfilled {
			t.Fatalf("初始实星/空星中心像素相同 =%v，无法验证 hover 预览", filled)
		}

		// 冷采样：星5左外侧 0.5px 在未 hover 时 Default；hover 后 1.1 缩放
		// 使其落入命中区并 pointer。
		edge := ui.Point{X: rects[4].X - 0.5, Y: rects[4].Y + rects[4].H/2}
		checkPoint(t, tt, edge.X, edge.Y, ui.CursorDefault, "星5左外侧冷采样")

		tt.Move(centers[4].X, centers[4].Y)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("hover 第5颗 cursor = %v，want CursorPointer", got)
		}
		for i, p := range centers {
			if got := px(p); got != filled {
				t.Fatalf("hover 第5颗时星%d中心 =%v，want 实星 %v", i+1, got, filled)
			}
		}
		if score != 3 || fired != 0 {
			t.Fatalf("hover 第5颗不应改值: score=%d fired=%d，want 3/0", score, fired)
		}
		checkPoint(t, tt, edge.X, edge.Y, ui.CursorPointer, "hover 放大后星5左外侧暖采样")

		gapX := (rects[0].X + rects[0].W + rects[1].X) / 2
		gapY := rects[0].Y + rects[0].H/2
		tt.Move(gapX, gapY)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorDefault {
			t.Fatalf("移回 gap 中点 cursor = %v，want CursorDefault", got)
		}
		for i, p := range centers {
			want := filled
			if i >= 3 {
				want = unfilled
			}
			if got := px(p); got != want {
				t.Fatalf("移回 gap 后星%d中心 =%v，want %v（应恢复 1-3 实星/4-5 空星）", i+1, got, want)
			}
		}
		if score != 3 || fired != 0 {
			t.Fatalf("hover 离开不应改值: score=%d fired=%d，want 3/0", score, fired)
		}

		tt.Move(centers[1].X, centers[1].Y)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("hover 第2颗 cursor = %v，want CursorPointer", got)
		}
		for i, p := range centers {
			want := unfilled
			if i <= 1 {
				want = filled
			}
			if got := px(p); got != want {
				t.Fatalf("hover 第2颗时星%d中心 =%v，want %v（应仅 1-2 实星）", i+1, got, want)
			}
		}

		tt.Move(30, 50)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorDefault {
			t.Fatalf("移出 Rating cursor = %v，want CursorDefault", got)
		}
		for i, p := range centers {
			want := filled
			if i >= 3 {
				want = unfilled
			}
			if got := px(p); got != want {
				t.Fatalf("移出后星%d中心 =%v，want %v（应恢复 1-3 实星/4-5 空星）", i+1, got, want)
			}
		}
	})

	t.Run("max_count", func(t *testing.T) {
		score, fired := 0, 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(40).Children(func() {
				ant.Rating(c, &score, ant.RatingMax(3), ant.OnChange(func() { fired++ }))
			})
		}, 360, 120)
		tt.Frame()
		checkRowDisabled(t, tt, false)
		rects := ratingRects(t, tt, 3)
		checkStars(t, tt, rects, ui.CursorPointer)
		checkGap(t, tt, rects)
		outside := rects[2]
		checkPoint(t, tt, outside.X+outside.W+10, outside.Y+outside.H/2,
			ui.CursorDefault, "RatingMax(3) 第 4 颗位置")
		target := rects[2]
		tt.ClickAt(target.X+target.W/2, target.Y+target.H/2)
		tt.Frame()
		if score != 3 || fired != 1 {
			t.Fatalf("点第 3 颗后 score=%d fired=%d，want 3/1", score, fired)
		}
	})

	t.Run("theme_density_matrix", func(t *testing.T) {
		for _, tc := range themes {
			t.Run(tc.name, func(t *testing.T) {
				t.Run("enabled_no_callback", func(t *testing.T) {
					score := 2
					tt := ui.NewTester(func(c *ui.Context) {
						tc.apply(c)
						ui.Column(c).Padding(40).Children(func() {
							ant.Rating(c, &score)
						})
					}, 360, 120)
					tt.Frame()
					checkRowDisabled(t, tt, false)
					rects := ratingRects(t, tt, 5)
					checkStars(t, tt, rects, ui.CursorPointer)
					checkGap(t, tt, rects)
				})
				t.Run("disabled", func(t *testing.T) {
					score := 2
					tt := ui.NewTester(func(c *ui.Context) {
						tc.apply(c)
						ui.Column(c).Padding(40).Children(func() {
							ant.Rating(c, &score, ant.Disabled(true))
						})
					}, 360, 120)
					tt.Frame()
					checkRowDisabled(t, tt, true)
					rects := ratingRects(t, tt, 5)
					checkStars(t, tt, rects, ui.CursorDefault)
					checkGap(t, tt, rects)
				})
			})
		}
	})
}
