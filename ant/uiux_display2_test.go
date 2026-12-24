package ant_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestDisplay2CollapseGhostPaintsInScrolledHost 是 D2-P0-01 的回归测试：
// ghost 去掉 ClipInset 之前，在滚动容器内的默认密度下，标题在布局 / 无障碍树里
// 存在却整块画不出来。这里复现 Gallery 的「滚动 + 先有普通 Collapse + 卡片宿主」
// 结构：旧实现会得到空白图（Find 能找到标题、像素全白），修复后应画出文字。
func TestDisplay2CollapseGhostPaintsInScrolledHost(t *testing.T) {
	st := ui.NewScrollState()
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#f5f5f5"))).Children(func() {
			ui.ScrollView().TrackScroll(st).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(24, 48), s.Gap(16)).Children(func() {
					for i := 0; i < 14; i++ {
						ui.Text(fmt.Sprintf("display2 spacer %02d", i))
					}
					// 普通 Collapse 先进入同一滚动宿主（与 Gallery 的页面顺序一致）。
					ui.Column().Style(s.Width(s.Fill), s.Background(s.Hex("#fff")), s.BorderWidth(1), s.BorderColor(s.Hex("#d9d9d9")), s.Radius(8)).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Padding(24, 48)).Children(func() {
							ant.Collapse([]ant.CollapseItem{
								{Key: "a1", Header: "display2 regular A1", Content: func() { ui.Text("regular content") }},
								{Key: "a2", Header: "display2 regular A2", Content: func() { ui.Text("regular content 2") }},
							})
						})
					})
					ui.Column().Style(s.Width(s.Fill), s.Background(s.Hex("#fff")), s.BorderWidth(1), s.BorderColor(s.Hex("#d9d9d9")), s.Radius(8)).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Padding(24, 48)).Children(func() {
							ant.Collapse([]ant.CollapseItem{
								{Key: "b1", Header: "display2 regular B1", Content: func() { ui.Text("regular content B") }},
							})
						})
					})
					// 复现 Gallery demoCard 的宿主：Surface 卡片 + 阴影 + 内边距 +
					// Align(Start) 的 demoHost，ghost 处于其中。
					ui.Column().Style(s.Width(s.Fill), s.Background(s.Hex("#fff")), s.BorderWidth(1), s.BorderColor(s.Hex("#d9d9d9")), s.Radius(8),
						s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: s.Palette.Text.Alpha(0.04)})).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Padding(24, 48)).Children(func() {
							ui.Text("display2 ghost card title")
							ui.Text("display2 ghost card desc")
						})
						ui.Column().Style(s.Width(s.Fill), s.Padding(24, 48)).Children(func() {
							ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Align(s.Start)).Children(func() {
								ant.Collapse([]ant.CollapseItem{
									{Key: "g1", Header: "GHOST HEADER ONE", Content: func() { ui.Text("ghost content") }},
									{Key: "g2", Header: "GHOST HEADER TWO", Content: func() { ui.Text("ghost content 2") }},
								}, ant.CollapseGhost())
							})
						})
					})
				})
			})
		})
	}, 1280, 800)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	tt.Frame()
	st.ScrollTo(0, 1e9) // 夹到滚动上限：ghost 进入视口
	tt.Frame()
	tt.Frame()
	tt.Frame()

	one := display2Rect(t, tt, "GHOST HEADER ONE")
	two := display2Rect(t, tt, "GHOST HEADER TWO")
	if one.H < 10 || two.H < 10 {
		t.Fatalf("ghost 标题无障碍 / 布局框异常: %+v %+v", one, two)
	}
	if n := display2DarkPixels(tt, one); n < 20 {
		t.Errorf("ghost 第一行在滚动宿主中没有画出文字（暗色像素 %d）：ClipInset 回归？", n)
	}
	if n := display2DarkPixels(tt, two); n < 20 {
		t.Errorf("ghost 第二行在滚动宿主中没有画出文字（暗色像素 %d）", n)
	}
}

// TestDisplay2CollapseExpandedAndAnimated 覆盖 D2-P1-01：头部要暴露
// aria-expanded，点击后展开过程要有中间高度帧（不是瞬间跳到终态）。
func TestDisplay2CollapseExpandedAndAnimated(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(16)).Children(func() {
			ant.Collapse([]ant.CollapseItem{
				{Key: "one", Header: "第一项", Content: func() { ui.Text("第一项正文") }},
				{Key: "two", Header: "第二项", Content: func() { ui.Text("第二项正文") }},
			})
		})
	}, 560, 400)
	tt.Frame()
	tt.Frame()

	a, ok := tt.AccessByRole(ui.RoleButton, "第一项")
	if !ok {
		t.Fatal("Collapse 头应为带名称的 button，未找到「第一项」")
	}
	if a.Expanded {
		t.Fatal("收起项不应报告 expanded=true")
	}
	y0 := display2Rect(t, tt, "第二项").Y

	tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	yMid := display2Rect(t, tt, "第二项").Y

	if a2, ok := tt.AccessByRole(ui.RoleButton, "第一项"); !ok || !a2.Expanded {
		t.Fatalf("展开后 aria-expanded 应为 true: found=%v expanded=%v", ok, a2.Expanded)
	}
	tt.Advance(260 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	y1 := display2Rect(t, tt, "第二项").Y

	if y1 <= y0+10 {
		t.Fatalf("展开后第二项未下移（内容未展开）: y0=%v y1=%v", y0, y1)
	}
	if !(yMid > y0+0.2 && yMid < y1-0.2) {
		t.Errorf("展开没有中间高度帧（疑似仍是硬切）: y0=%v yMid=%v y1=%v", y0, yMid, y1)
	}
	if !tt.HasText("第一项正文") {
		t.Error("展开后正文未渲染")
	}

	// 收起同样应更新 expanded，并在动画结束后移走内容。
	tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if a3, ok := tt.AccessByRole(ui.RoleButton, "第一项"); !ok || a3.Expanded {
		t.Errorf("收起后 aria-expanded 应为 false: found=%v expanded=%v", ok, a3.Expanded)
	}
	if tt.HasText("第一项正文") {
		t.Error("收起动画结束后正文仍显示")
	}
	if y := display2Rect(t, tt, "第二项").Y; y > y0+1 {
		t.Errorf("收起后第二项未回到原位: got %v want ≤ %v", y, y0+1)
	}
}

// TestDisplay2DescriptionsSpacing 覆盖 D2-P2-01：单列行距应为 antd 的
// itemPaddingBottom=16，标题到表格应为 titleMarginBottom≈22，而不是同样 8px。
func TestDisplay2DescriptionsSpacing(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Descriptions([]ant.DescriptionItem{
			{Label: "字段甲", Value: "甲"},
			{Label: "字段乙", Value: "乙"},
			{Label: "字段丙", Value: "丙"},
		}, ant.DescriptionsColumns(1), ant.DescriptionsTitle("描述标题"))
	}, 520, 400)
	tt.Frame()
	tt.Frame()

	title := display2Rect(t, tt, "描述标题")
	l1 := display2Rect(t, tt, "字段甲:")
	l2 := display2Rect(t, tt, "字段乙:")
	if gap := l2.Y - l1.Y; gap < 31 {
		t.Errorf("单列行距过小: 相邻标签 Y 差 %v，期望 ≈35（行高 + 16 行距）", gap)
	}
	if gap := l1.Y - (title.Y + title.H); gap < 18 {
		t.Errorf("标题下距过小: %v，期望 ≈22（antd titleMarginBottom）", gap)
	}
}

// TestDisplay2DescriptionsLongValueWraps 覆盖 D2-P2-02：非边框描述列表的
// 长值必须换行增高，而不是 SingleLine 裁掉；且不横向溢出容器。
func TestDisplay2DescriptionsLongValueWraps(t *testing.T) {
	long := strings.Repeat("很长的描述文字", 12)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Descriptions([]ant.DescriptionItem{
			{Label: "说明", Value: long},
		}, ant.DescriptionsColumns(1))
	}, 320, 400)
	tt.Frame()
	tt.Frame()

	r := display2Rect(t, tt, long)
	if r.H < 40 {
		t.Errorf("长值未换行（H=%v，疑似仍被 SingleLine 截断）", r.H)
	}
	if r.X < -0.5 || r.X+r.W > 320.5 {
		t.Errorf("长值横向溢出窗口: %+v", r)
	}
}

// TestDisplay2ResultLongCopyWraps 覆盖 DISPLAY-03：Result 标题 / 副标题在窄
// 容器中应换行并居中，不能 SingleLine 裁切。
func TestDisplay2ResultLongCopyWraps(t *testing.T) {
	title := strings.Repeat("结果标题", 12)
	subtitle := strings.Repeat("结果补充说明", 14)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Result(ant.StatusSuccess, title, ant.ResultSubTitle(subtitle))
	}, 360, 480)
	tt.Frame()
	tt.Frame()

	tr := display2Rect(t, tt, title)
	if tr.H < 50 {
		t.Errorf("Result 标题未换行（H=%v，疑似仍被 SingleLine 截断）", tr.H)
	}
	if tr.X < -0.5 || tr.X+tr.W > 360.5 {
		t.Errorf("Result 标题横向溢出: %+v", tr)
	}
	sr := display2Rect(t, tt, subtitle)
	if sr.H < 34 {
		t.Errorf("Result 副标题未换行（H=%v，疑似仍被 SingleLine 截断）", sr.H)
	}
	if sr.X < -0.5 || sr.X+sr.W > 360.5 {
		t.Errorf("Result 副标题横向溢出: %+v", sr)
	}
}

func display2Rect(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(name)
	if !ok {
		t.Fatalf("未找到节点 %q", name)
	}
	return r
}

func display2DarkPixels(tt *ui.Tester, r ui.Rect) int {
	img := tt.Image()
	if img == nil {
		return 0
	}
	b := img.Bounds()
	x0, y0 := int(r.X), int(r.Y)
	x1, y1 := int(r.X+r.W), int(r.Y+r.H)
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
			c := img.RGBAAt(x, y)
			if c.R < 160 && c.G < 160 && c.B < 160 {
				n++
			}
		}
	}
	return n
}

// Round 2：Collapsible / Accordion 的展开面板此前是硬切（MyGo CollapsibleBase
// 自带 Show 无动画）。补上与 ant.Collapse 同款的 200ms 高度 + 透明度过渡，
// 断言关闭时第二项上移经过中间帧。
func TestDisplay2CollapsibleAnimatesClose(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(16)).Children(func() {
			ant.Collapsible("高级设置", func() {
				ant.Paragraph("折叠块正文")
			}, ant.CollapsibleDefaultOpen())
			ant.Collapsible("通知方式", func() { ant.Paragraph("通知正文") })
		})
	}, 560, 320)
	tt.Frame()
	tt.Frame()

	y0 := display2Rect(t, tt, "通知方式").Y
	h := display2Rect(t, tt, "高级设置")
	tt.ClickAt(ui.Point{X: h.X + h.W/2, Y: h.Y + h.H/2})
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	yMid := display2Rect(t, tt, "通知方式").Y
	tt.Advance(260 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	y1 := display2Rect(t, tt, "通知方式").Y

	if y1 >= y0-10 {
		t.Fatalf("收起后第二项未上移（内容未收起）: y0=%.2f y1=%.2f", y0, y1)
	}
	if !(yMid < y0-0.2 && yMid > y1+0.2) {
		t.Errorf("Collapsible 收起没有中间高度帧（疑似仍是硬切）: y0=%.2f yMid=%.2f y1=%.2f", y0, yMid, y1)
	}
	if tt.HasText("折叠块正文") {
		t.Error("收起动画结束后正文仍显示")
	}
}
