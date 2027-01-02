package ant_test

import (
	"image"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXImagePreviewCursor：antd 6.7.2 image/style/index.js:18-29 的
// .ant-image-cover 覆盖图片整块的预览触发层 cursor:pointer；:191-210 的
// singleBtn 与 :258-263 的 .ant-image-preview-close pointer；:306-323 的
// .ant-image-preview-actions-action（antd 默认缩放/翻转/旋转等）pointer；
// v1 既有 1:1 重置扩展动作复用同一 actions-action pointer 语义。其禁用态
// （antd 的 actions-action-disabled / switch-disabled）为
// not-allowed。v1 ant/media.go 的 Image 预览触发 box 是 ButtonBase、右上
// 关闭 closeBtn、工具条 btn（缩小/放大/旋转）与 reset（1:1）都是
// ButtonBase（不自动设 cursor），改前全 default(0)。本轮只在这四处补
// CursorPointer：整个触发层/关闭/四个工具按钮 pointer；预览遮罩
// （backdrop）保持 default（antd preview-mask 不设 cursor）。不改预览
// 缩放/旋转/重置/关闭/打开行为、几何/颜色/动画/API/token/golden/v2。
// 边界：v1 没有 antd 的 preview switch prev/next（单图）、可移动
// grab/grabbing 拖拽、progress；v1 工具按钮无 Disabled 状态（缩放越界
// 静默钳制 0.25..4），故不声称 antd 的 disabled not-allowed 已对齐；
// 既有 Access/a11y 状态未改（预览关闭/工具为 RoleButton/Focusable/
// Disabled=false；打开后非按钮节点只有预览 Dialog 面板 RoleDialog、空名、
// 不可聚焦；预览 ui.Image 无 Label 按 MyGo access.go:617-618 不进 Access
// 树，无 RoleImage/switch/aria）。
func TestUIUXImagePreviewCursor(t *testing.T) {
	src := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 64, 64)))
	checkPoint := func(t *testing.T, tt *ui.Tester, x, y float32, want ui.Cursor, what string) {
		t.Helper()
		tt.Move(x, y)
		tt.Frame()
		if got := tt.Cursor(); got != want {
			t.Fatalf("%s (%.1f,%.1f) cursor = %v，want %v", what, x, y, got, want)
		}
	}
	checkRect := func(t *testing.T, tt *ui.Tester, b ui.Rect, want ui.Cursor, what string) {
		t.Helper()
		if b.W <= 2 || b.H <= 2 {
			t.Fatalf("%s bounds=%+v 太小", what, b)
		}
		for _, p := range []ui.Point{
			{X: b.X + b.W/2, Y: b.Y + b.H/2},
			{X: b.X + 1, Y: b.Y + 1},
			{X: b.X + b.W - 2, Y: b.Y + 1},
			{X: b.X + 1, Y: b.Y + b.H - 2},
			{X: b.X + b.W - 2, Y: b.Y + b.H - 2},
		} {
			checkPoint(t, tt, p.X, p.Y, want, what)
		}
	}
	buttonAccess := func(t *testing.T, tt *ui.Tester, name string) ui.Rect {
		t.Helper()
		info, ok := tt.Access(name)
		if !ok {
			t.Fatalf("找不到按钮 Access %q", name)
		}
		if info.Role != ui.RoleButton || info.Disabled {
			t.Fatalf("%s Role=%v Disabled=%v，want RoleButton/false", name, info.Role, info.Disabled)
		}
		b := info.Bounds
		if b.W <= 0 || b.H <= 0 {
			t.Fatalf("%s bounds=%+v 不可见", name, b)
		}
		return b
	}
	openPreview := func(t *testing.T, tt *ui.Tester) {
		t.Helper()
		b := buttonAccess(t, tt, "放大预览")
		tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if _, ok := tt.Access("关闭"); !ok {
			t.Fatal("点放大预览后未打开预览（找不到 关闭）")
		}
	}
	checkButtonSet := func(t *testing.T, tt *ui.Tester, what string) map[string]ui.Rect {
		t.Helper()
		out := map[string]ui.Rect{}
		for _, name := range []string{"关闭", "缩小", "放大", "旋转", "重置"} {
			b := buttonAccess(t, tt, name)
			checkRect(t, tt, b, ui.CursorPointer, what+" "+name)
			out[name] = b
		}
		return out
	}
	previewPanelRect := func(t *testing.T, tt *ui.Tester) ui.Rect {
		t.Helper()
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleDialog && a.Name == "" && !a.Focusable &&
				a.Bounds.W > 0 && a.Bounds.H > 0 {
				return a.Bounds
			}
		}
		t.Fatal("打开预览后找不到空名不可聚焦的 RoleDialog 预览面板")
		return ui.Rect{}
	}
	// 除五按钮本身外，预览 Dialog 面板（RoleDialog，空名、不可聚焦，
	// 几何与居中预览图相同）与工具条 gap/左内余白都必须 default，防止把
	// pointer 误设给预览面板/工具容器/整块宿主。
	checkToolbarContext := func(t *testing.T, tt *ui.Tester, buttons map[string]ui.Rect, what string) {
		t.Helper()
		checkRect(t, tt, previewPanelRect(t, tt), ui.CursorDefault, what+" 预览 Dialog 面板")
		gapX := (buttons["缩小"].X + buttons["缩小"].W + buttons["放大"].X) / 2
		checkPoint(t, tt, gapX, buttons["放大"].Y+buttons["放大"].H/2, ui.CursorDefault, what+" 工具条按钮间 gap")
		checkPoint(t, tt, buttons["缩小"].X-2, buttons["缩小"].Y+buttons["缩小"].H/2, ui.CursorDefault, what+" 工具条左内余白")
	}

	t.Run("trigger_and_preview_controls", func(t *testing.T) {
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.Image(c, src, ant.ImageWidth(16), ant.ImagePreview(true))
			})
		}, 640, 480)
		tt.Frame()
		tb := buttonAccess(t, tt, "放大预览")
		if tb.W < 60 || tb.H < 60 {
			t.Fatalf("放大预览 bounds=%+v，want 64×64 左右", tb)
		}
		checkRect(t, tt, tb, ui.CursorPointer, "图片预览触发层")
		checkPoint(t, tt, tb.X-1, tb.Y+tb.H/2, ui.CursorDefault, "图片触发层左外1px")
		checkPoint(t, tt, 10, 10, ui.CursorDefault, "图片触发层外 padding")

		// pressed 仍 pointer；CancelPress 不打开预览。
		tt.Press(tb.X+tb.W/2, tb.Y+tb.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("按下图片预览触发层时 cursor=%v，want pointer", got)
		}
		tt.CancelPress()
		tt.Frame()
		if _, ok := tt.Access("关闭"); ok {
			t.Fatal("取消按下图片预览触发层后不应打开预览")
		}
		tt.ClickAt(tb.X+tb.W/2, tb.Y+tb.H/2)
		tt.Frame()
		if _, ok := tt.Access("关闭"); !ok {
			t.Fatal("点图片预览触发层后未打开预览")
		}
		buttons := checkButtonSet(t, tt, "预览打开")
		checkPoint(t, tt, 300, 300, ui.CursorDefault, "预览遮罩 backdrop")
		// 预览打开后除五个按钮外非按钮节点是预览 Dialog 面板（RoleDialog，
		// name 空、不可聚焦，bounds 与居中预览图相同）；其整块应 default。
		checkToolbarContext(t, tt, buttons, "预览打开")

		// 四个工具按钮 pressed 仍 pointer；CancelPress 不关闭预览。
		for _, name := range []string{"缩小", "放大", "旋转", "重置"} {
			b := buttons[name]
			tt.Press(b.X+b.W/2, b.Y+b.H/2)
			tt.Frame()
			if got := tt.Cursor(); got != ui.CursorPointer {
				t.Fatalf("按下预览%s按钮时 cursor=%v，want pointer", name, got)
			}
			tt.CancelPress()
			tt.Frame()
			if _, ok := tt.Access("关闭"); !ok {
				t.Fatalf("取消按下预览%s按钮后预览不应关闭", name)
			}
		}
		// 依次点击放大/缩小/旋转/重置：按钮仍全部 pointer、预览仍开。
		for _, name := range []string{"放大", "缩小", "旋转", "重置"} {
			b := buttons[name]
			tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
			tt.Frame()
			if _, ok := tt.Access("关闭"); !ok {
				t.Fatalf("点预览工具 %s 后预览不应关闭", name)
			}
			// 每次工具动作后 zoom/rotate 值变化，四个工具/关闭仍全部 pointer
			// （防止只看当前按钮/只默认缩放态）。
			checkButtonSet(t, tt, "工具点击后 "+name)
		}
		// 关闭按钮 pressed 仍 pointer；CancelPress 不关；点击关闭后预览消失，
		// 触发层重新出现且 pointer。
		cb := buttons["关闭"]
		tt.Press(cb.X+cb.W/2, cb.Y+cb.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("按下预览关闭按钮时 cursor=%v，want pointer", got)
		}
		tt.CancelPress()
		tt.Frame()
		if _, ok := tt.Access("关闭"); !ok {
			t.Fatal("取消按下预览关闭按钮后预览不应关闭")
		}
		tt.ClickAt(cb.X+cb.W/2, cb.Y+cb.H/2)
		tt.Frame()
		if _, ok := tt.Access("关闭"); ok {
			t.Fatal("点预览关闭按钮后仍找到 关闭")
		}
		rb := buttonAccess(t, tt, "放大预览")
		checkRect(t, tt, rb, ui.CursorPointer, "关闭预览后触发层")
		// 再打开后点关闭，验证重复打开路径仍 pointer。
		openPreview(t, tt)
		cb2 := buttonAccess(t, tt, "关闭")
		tt.ClickAt(cb2.X+cb2.W/2, cb2.Y+cb2.H/2)
		tt.Frame()
		if _, ok := tt.Access("关闭"); ok {
			t.Fatal("第二次关闭预览后仍找到 关闭")
		}
	})

	t.Run("preview_disabled", func(t *testing.T) {
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.Image(c, src, ant.ImageWidth(16), ant.ImagePreview(false))
			})
		}, 640, 480)
		tt.Frame()
		if _, ok := tt.Access("放大预览"); ok {
			t.Fatal("ImagePreview(false) 不应有 放大预览 按钮")
		}
		// Light standard: 16 主题单位=64px，位于 padding 20 之后，中心 52,52。
		checkPoint(t, tt, 52, 52, ui.CursorDefault, "ImagePreview(false) 图片中心")
		checkPoint(t, tt, 21, 21, ui.CursorDefault, "ImagePreview(false) 图片角")
		if _, ok := tt.Access("关闭"); ok {
			t.Fatal("ImagePreview(false) 不应有预览关闭")
		}
	})

	t.Run("default_options_preview", func(t *testing.T) {
		// 不传 ImageWidth（原图 64px）且默认 ImagePreview(true)：触发器/关闭/
		// 工具仍按默认 options 路径 pointer。
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.Image(c, src)
			})
		}, 640, 480)
		tt.Frame()
		tb := buttonAccess(t, tt, "放大预览")
		checkRect(t, tt, tb, ui.CursorPointer, "默认 options 预览触发层")
		// 默认 width=0 时触发层外与 padding 也必须 default，防止宿主溢出。
		checkPoint(t, tt, tb.X+tb.W+8, tb.Y+tb.H/2, ui.CursorDefault, "默认 options 触发层右外 8px")
		checkPoint(t, tt, 600, tb.Y+tb.H/2, ui.CursorDefault, "默认 options 触发层远端空白")
		checkPoint(t, tt, 10, 10, ui.CursorDefault, "默认 options 外 padding")
		tt.ClickAt(tb.X+tb.W/2, tb.Y+tb.H/2)
		tt.Frame()
		if _, ok := tt.Access("关闭"); !ok {
			t.Fatal("默认 options 点放大预览后未打开预览")
		}
		bs := checkButtonSet(t, tt, "默认 options 预览")
		checkPoint(t, tt, 300, 300, ui.CursorDefault, "默认 options 预览遮罩")
		checkToolbarContext(t, tt, bs, "默认 options 预览")
	})

	t.Run("theme_density_matrix", func(t *testing.T) {
		themes := []struct {
			name  string
			apply func(*ui.Context)
		}{
			{"light_standard", func(c *ui.Context) { ant.Apply(c, ant.Light()) }},
			{"light_compact", func(c *ui.Context) { ant.Apply(c, ant.Light(ant.WithDensity(ant.Compact))) }},
			{"dark_standard", func(c *ui.Context) { ant.Apply(c, ant.Dark()) }},
			{"dark_compact", func(c *ui.Context) { ant.Apply(c, ant.Dark(ant.WithDensity(ant.Compact))) }},
		}
		for _, tc := range themes {
			t.Run(tc.name, func(t *testing.T) {
				tt := ui.NewTester(func(c *ui.Context) {
					tc.apply(c)
					ui.Column(c).Padding(20).Children(func() {
						ant.Image(c, src, ant.ImageWidth(16), ant.ImageMaxWidth(150), ant.ImagePreview(true))
					})
				}, 640, 480)
				tt.Frame()
				tb := buttonAccess(t, tt, "放大预览")
				checkRect(t, tt, tb, ui.CursorPointer, tc.name+" 预览触发层")
				tt.ClickAt(tb.X+tb.W/2, tb.Y+tb.H/2)
				tt.Frame()
				bs := checkButtonSet(t, tt, tc.name+" 预览")
				checkPoint(t, tt, 20, 300, ui.CursorDefault, tc.name+" 预览遮罩")
				checkToolbarContext(t, tt, bs, tc.name)
				cb := bs["关闭"]
				tt.ClickAt(cb.X+cb.W/2, cb.Y+cb.H/2)
				tt.Frame()
				if _, ok := tt.Access("关闭"); ok {
					t.Fatalf("%s 点关闭后仍找到 关闭", tc.name)
				}
				rb := buttonAccess(t, tt, "放大预览")
				checkPoint(t, tt, rb.X+rb.W/2, rb.Y+rb.H/2, ui.CursorPointer, tc.name+" 关闭后触发层")
			})
		}
	})
}
