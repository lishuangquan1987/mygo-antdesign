package ant_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	layout "github.com/lishuangquan1987/mygo-antdesign/v2/samples/layout"
)

// TestSpaceCompactButtonsNaturalWidth 回归 L-01：SpaceCompact 默认按 antd
// inline-flex 的自然宽度排列，首项不再被强制 Grow；按钮紧邻、只留 -1px 重叠。
// 同时覆盖 L-07：纯图标按钮必须带可朗读名称（示例已改为 AriaLabel("更多")）。
func TestSpaceCompactButtonsNaturalWidth(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		root := ui.Column().Style(s.Width(s.Fill), s.Padding(16))
		root.Children(func() {
			ant.SpaceCompact(
				func() { ant.Button("操作") },
				func() { ant.Button("", ant.ButtonIcon(ant.Down), ant.AriaLabel("更多")) },
			)
		})
	}
	tt := ui.NewTester(view, 480, 120)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	op, ok := tt.AccessByRole(ui.RoleButton, "操作")
	if !ok {
		t.Fatal("SpaceCompact 的「操作」按钮没有进入无障碍树")
	}
	more, ok := tt.AccessByRole(ui.RoleButton, "更多")
	if !ok {
		t.Fatal("图标按钮缺少无障碍名称：AriaLabel(\"更多\") 未生效")
	}
	gap := more.Bounds.X - (op.Bounds.X + op.Bounds.W)
	if gap < -1.5 || gap > 1.5 {
		t.Errorf("SpaceCompact 按钮未紧邻：操作右缘 %.2f，更多左缘 %.2f，间距 %.2f（期望约 -1px 重叠）",
			op.Bounds.X+op.Bounds.W, more.Bounds.X, gap)
	}
	// 首项不再被拉满：整组宽度应只是两枚按钮之和，480 宽的容器里不会铺到右侧。
	if right := more.Bounds.X + more.Bounds.W; right > 200 {
		t.Errorf("SpaceCompact 按钮组被拉伸到 x=%.2f（480 宽容器），应保持自然宽度", right)
	}
}

// TestSpaceCompactGrowFirstFillsFirstInput 回归 L-01 的显式入口：
// SpaceCompactGrowFirst 撑满父容器，并让首项输入框占满剩余宽度（旧
// SpaceCompact 的“首项占满”语义迁到这里）；SpaceCompactBlock 是它的旧名。
func TestSpaceCompactGrowFirstFillsFirstInput(t *testing.T) {
	v := ui.NewSignal("")
	view := func() {
		ant.Apply(ant.Light())
		root := ui.Column().Style(s.Width(s.Fill), s.Padding(16))
		root.Children(func() {
			ant.SpaceCompactGrowFirst(
				func() { ant.TextInput(v, ant.Placeholder("请输入关键词")) },
				func() { ant.Button("搜索", ant.Primary()) },
			)
		})
	}
	tt := ui.NewTester(view, 480, 120)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	input, ok := tt.AccessByRole(ui.RoleTextField, "请输入关键词")
	if !ok {
		t.Fatal("SpaceCompactGrowFirst 里的输入框没有进入无障碍树")
	}
	search, ok := tt.AccessByRole(ui.RoleButton, "搜索")
	if !ok {
		t.Fatal("SpaceCompactGrowFirst 的「搜索」按钮没有进入无障碍树")
	}
	if input.Bounds.W < 250 {
		t.Errorf("首项输入框未占满剩余宽度：文本区域宽 %.2f（480 宽容器、左右各 16 内边距，期望 ≈350–360）", input.Bounds.W)
	}
	// 按钮应贴在容器内容右缘：480 − 2×16 = 448（480 宽的 screen，内边距 16 → 右缘 464）。
	if right := search.Bounds.X + search.Bounds.W; math.Abs(float64(right-464)) > 1.5 {
		t.Errorf("搜索按钮未贴到组合右缘：右缘 %.2f，want 464", right)
	}
	// 搜索按钮紧接输入框（输入框文本区右侧到按钮之间只应有输入框的右内边距 ~12px）。
	if gap := search.Bounds.X - (input.Bounds.X + input.Bounds.W); gap < 0 || gap > 30 {
		t.Errorf("输入框与搜索按钮间距异常：%.2f（期望紧贴，仅输入框右内边距）", gap)
	}
}

// TestLayoutCompactDemoGeometry 从真实示例验证 L-01/L-07 的最终呈现：
// 示例的按钮组不再被撑开，且图标按钮有朗读名。
func TestLayoutCompactDemoGeometry(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		layout.CompactDemo()
	}
	tt := ui.NewTester(view, 900, 180)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	op, ok := tt.AccessByRole(ui.RoleButton, "操作")
	if !ok {
		t.Fatal("紧密组合示例中找不到「操作」")
	}
	more, ok := tt.AccessByRole(ui.RoleButton, "更多")
	if !ok {
		t.Fatal("紧密组合示例的图标按钮没有朗读名，应为 AriaLabel(\"更多\")")
	}
	if gap := more.Bounds.X - (op.Bounds.X + op.Bounds.W); gap < -1.5 || gap > 1.5 {
		t.Errorf("紧密组合示例的按钮组仍被撑开：操作右缘 %.2f，更多左缘 %.2f，间距 %.2f",
			op.Bounds.X+op.Bounds.W, more.Bounds.X, gap)
	}
	// 同页的 SpaceCompactGrowFirst 输入 + 搜索按钮：搜索仍在容器右缘（示例根宽 900）。
	search, ok := tt.AccessByRole(ui.RoleButton, "搜索")
	if !ok {
		t.Fatal("紧密组合示例中找不到「搜索」")
	}
	if right := search.Bounds.X + search.Bounds.W; math.Abs(float64(right-900)) > 1.5 {
		t.Errorf("SpaceCompactGrowFirst 示例未撑满容器：搜索右缘 %.2f，want 900", right)
	}
}

// TestLayoutSpaceDemos 回归 L-05：
//   - 大间距示例 = antd large 的 24px（不再是 SpaceGap(4)=16px），
//   - 自动换行示例在限定宽度内真的折行。
func TestLayoutSpaceDemos(t *testing.T) {
	t.Run("large gap is 24", func(t *testing.T) {
		view := func() {
			ant.Apply(ant.Light())
			layout.SpaceGap4Demo()
		}
		tt := ui.NewTester(view, 600, 120)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		b1, ok1 := tt.AccessByRole(ui.RoleButton, "一")
		b2, ok2 := tt.AccessByRole(ui.RoleButton, "二")
		b3, ok3 := tt.AccessByRole(ui.RoleButton, "三")
		if !ok1 || !ok2 || !ok3 {
			t.Fatal("大间距示例的三枚按钮未进入无障碍树")
		}
		gap1 := b2.Bounds.X - (b1.Bounds.X + b1.Bounds.W)
		gap2 := b3.Bounds.X - (b2.Bounds.X + b2.Bounds.W)
		if math.Abs(float64(gap1-24)) > 1.5 || math.Abs(float64(gap2-24)) > 1.5 {
			t.Errorf("大间距示例的间距 = %.2f / %.2f，want 24（antd Space large）", gap1, gap2)
		}
	})

	t.Run("wrap really wraps", func(t *testing.T) {
		view := func() {
			ant.Apply(ant.Light())
			layout.SpaceWrapDemo()
		}
		tt := ui.NewTester(view, 900, 240)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		ys := map[float32]bool{}
		for _, name := range []string{"标签一", "标签二", "标签三", "标签四", "标签五", "标签六"} {
			b, ok := tt.AccessByRole(ui.RoleButton, name)
			if !ok {
				t.Fatalf("自动换行示例的按钮 %q 未进入无障碍树", name)
			}
			ys[b.Bounds.Y] = true
		}
		if len(ys) < 2 {
			t.Errorf("自动换行示例在 900 宽下仍未折行（Y 值集合 %v）", ys)
		}
	})
}

// TestLayoutFlexRowDemo 回归 L-06：RowAlign(Center) 让不同高度的盒子垂直居中，
// RowWrap 在限定宽度内真的折行。
func TestLayoutFlexRowDemo(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		layout.RowAlignDemo()
	}
	tt := ui.NewTester(view, 900, 420)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	t.Run("RowAlign Center with different heights", func(t *testing.T) {
		left, ok1 := tt.Find("左")
		mid, ok2 := tt.Find("中")
		right, ok3 := tt.Find("右")
		if !ok1 || !ok2 || !ok3 {
			t.Fatal("Row 对齐示例的 左/中/右 未渲染")
		}
		if math.Abs(float64(left.Y-mid.Y)) > 1.5 || math.Abs(float64(right.Y-mid.Y)) > 1.5 {
			t.Errorf("不同高度盒子的文本未垂直居中：左 Y=%.2f 中 Y=%.2f 右 Y=%.2f", left.Y, mid.Y, right.Y)
		}
	})

	t.Run("RowWrap really wraps", func(t *testing.T) {
		ys := map[float32]bool{}
		for i := 1; i <= 6; i++ {
			r, ok := tt.Find("项 " + itoa(i))
			if !ok {
				t.Fatalf("Row 换行示例的「项 %d」未渲染", i)
			}
			ys[r.Y] = true
		}
		if len(ys) < 2 {
			t.Errorf("Row 换行示例在限定宽度内仍未折行（Y 值集合 %v）", ys)
		}
	})
}

// TestSplitDividerUpstreamBoundaries 记录 Split 分隔条的两个 MyGo 上游边界
// （docs/design/20-ui-ux-audit-v2.md §6「Layout」）：
//   - 读屏名由 MyGo ui.Split 固定为英文 "Divider"（ui/split.go:245），没有
//     label 选项，ant.Split 拿不到内部 div 节点，无法改中文；
//   - 分隔条由 MyGo 画成 1px colorBorder、hover/拖拽变主色 Accent
//     （ui/split.go:271-276），ant 层没有颜色/粗细选项，不能改成 antd
//     Splitter 的 2px + controlItemBgHover/Active/ActiveHover 浅蓝阶。
//
// 上游提供标签 / 样式选项后，这里的 Skip 会变成真实断言（由 ant 包装传值）。
func TestSplitDividerUpstreamBoundaries(t *testing.T) {
	size := ui.NewSignal(float32(150))
	view := func() {
		ant.Apply(ant.Light())
		root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16))
		root.Children(func() {
			sp := ant.Split(func() { ui.Text("左窗格") }, func() { ui.Text("右窗格") }, ant.SplitSizeDIP(size))
			sp.Style(s.Width(s.Fill), s.Height(120))
		})
	}
	tt := ui.NewTester(view, 400, 160)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	ai, ok := tt.AccessByRole(ui.RoleSplitter, "")
	if !ok {
		t.Fatal("Split 分隔条没有进入无障碍树")
	}
	pt := ui.Point{X: ai.Bounds.X + ai.Bounds.W/2, Y: ai.Bounds.Y + ai.Bounds.H/2}

	t.Run("localized accessible name", func(t *testing.T) {
		if ai.Name == "Divider" {
			t.Skip("BLOCKED-UPSTREAM: MyGo ui/split.go:245 hardcodes Label(\"Divider\") and ant.Split has no divider-node/label API; remove this guard once upstream allows a localized label.")
		}
		if ai.Name == "" {
			t.Error("Split 分隔条没有可访问名称")
		}
	})

	t.Run("antd track color and thickness", func(t *testing.T) {
		img := tt.Image()
		if img == nil {
			t.Fatal("无渲染帧")
		}
		def := img.RGBAAt(int(pt.X), int(pt.Y))
		tt.MoveTo(pt)
		tt.Frame()
		img = tt.Image()
		hover := img.RGBAAt(int(pt.X), int(pt.Y))
		border := def.R == 217 && def.G == 217 && def.B == 217
		accent := hover.R == 22 && hover.G == 119 && hover.B == 255
		if border && accent {
			t.Skip("BLOCKED-UPSTREAM: MyGo ui/split.go:225/271-276 draws a 1px colorBorder and solid Accent on hover; ant.Split exposes no divider style API; remove this guard once upstream can render antd's 2px controlItemBgHover/Active/ActiveHover track.")
		}
	})
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b [8]byte
	n := len(b)
	for i > 0 {
		n--
		b[n] = byte('0' + i%10)
		i /= 10
	}
	return string(b[n:])
}
