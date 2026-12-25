package ant_test

import (
	"fmt"
	"image"
	"image/color"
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

// Round 3：antd 6.7.2 Timeline 是三列左右分布（左 title 右对齐、右 content），
// pending 是主色旋转 loading 图标；不能退回 v5 的标题/说明上下堆叠或空心灰点。
func TestDisplay2TimelineSixLayoutAndPendingSpin(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Timeline([]ant.TimelineItem{
			{Title: "2026-11-27 09:00", Description: "创建订单"},
			{Title: "2026-11-27 09:05", Description: "已支付", Color: ant.TimelineGreen},
		}, ant.TimelinePending("等待发货"))
	}, 640, 220)
	tt.Frame()
	tt.Frame()

	ttl := display2Rect(t, tt, "2026-11-27 09:00")
	des := display2Rect(t, tt, "创建订单")
	if ttl.X+ttl.W > 320 {
		t.Errorf("Title 应位于左列（右对齐、右边界在中心线左侧）: %+v", ttl)
	}
	if des.X < 320 {
		t.Errorf("Description 应位于右列（起点在中心线右侧）: %+v", des)
	}
	if d := ttl.Y - des.Y; d < -4 || d > 4 {
		t.Errorf("同一项 Title 与 Description 应同行，Y 差 %v（title=%v desc=%v）", d, ttl.Y, des.Y)
	}
	if !tt.HasText("等待发货") {
		t.Error("TimelinePending 文案未渲染")
	}
	if !tt.FrameRequested() {
		t.Error("pending loading 图标未请求后续帧，旋转动画未启动")
	}

	// 无 pending 时不应有持续动画。
	ts := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Timeline([]ant.TimelineItem{{Title: "09:00", Description: "创建"}})
	}, 480, 120)
	ts.Frame()
	if ts.FrameRequested() {
		t.Error("无 pending 的 Timeline 不应持续请求帧")
	}
}

// Round 3：bordered Descriptions 的 antd 标签不显示冒号；非边框仍带冒号。
func TestDisplay2DescriptionsBorderedLabelNoColon(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Descriptions([]ant.DescriptionItem{
			{Label: "用户名", Value: "张三"},
		}, ant.DescriptionsBordered())
	}, 480, 180)
	tt.Frame()
	tt.Frame()
	if tt.HasText("用户名:") {
		t.Error("bordered Descriptions 标签仍带冒号（antd bordered 隐藏 ::after）")
	}
	if !tt.HasText("用户名") {
		t.Error("bordered Descriptions 标签未渲染")
	}

	tn := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Descriptions([]ant.DescriptionItem{
			{Label: "用户名", Value: "张三"},
		})
	}, 480, 180)
	tn.Frame()
	tn.Frame()
	if !tn.HasText("用户名:") {
		t.Error("非边框 Descriptions 标签应保留冒号")
	}
}

// Round 3：Skeleton 间距对齐 antd —— 标题到段落 24（无头像）/28（有头像）、
// 段落行间 16、有头像标题上留 12。用纯白底逐行扫描 x=80 上的骨架条。
func TestDisplay2SkeletonSpacing(t *testing.T) {
	view := func(avatar bool) func() {
		return func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#ffffff"))).Children(func() {
				opts := []ant.SkeletonOption{ant.SkeletonRows(2)}
				if avatar {
					opts = append(opts, ant.SkeletonAvatar())
				}
				ant.Skeleton(opts...)
			})
		}
	}
	measure := func(avatar bool) (int, []int) {
		tt := ui.NewTester(view(avatar), 400, 220)
		tt.Frame()
		img := tt.Image()
		var runs [][2]int
		in := false
		start := 0
		for y := 0; y < img.Bounds().Dy(); y++ {
			c := img.RGBAAt(80, y)
			dark := c.R < 250 || c.G < 250 || c.B < 250
			if dark && !in {
				start = y
				in = true
			} else if !dark && in {
				runs = append(runs, [2]int{start, y})
				in = false
			}
		}
		if len(runs) != 3 {
			t.Fatalf("avatar=%v: 期望 3 条骨架（标题+2 行），实测 %v", avatar, runs)
		}
		for i, r := range runs {
			if h := r[1] - r[0]; h < 15 || h > 18 {
				t.Errorf("avatar=%v: 第 %d 条骨架高度 %d，期望 ≈16（t.Space(4)）", avatar, i, h)
			}
		}
		return runs[0][0], []int{runs[1][0] - runs[0][1], runs[2][0] - runs[1][1]}
	}

	if top, gaps := measure(false); top != 0 || absInt(gaps[0]-24) > 2 || absInt(gaps[1]-16) > 2 {
		t.Errorf("无头像 Skeleton 间距不符：title 顶 %d（期望 0），gaps=%v（期望 24、16）", top, gaps)
	}
	if top, gaps := measure(true); absInt(top-12) > 2 || absInt(gaps[0]-28) > 2 || absInt(gaps[1]-16) > 2 {
		t.Errorf("有头像 Skeleton 间距不符：title 顶 %d（期望 12），gaps=%v（期望 28、16）", top, gaps)
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func display2SolidBitmap(r, g, b uint8) ui.ImageSource {
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
	return ui.NewBitmap(img)
}

// Round 3：Image 缩略图在 hover 和键盘 focus-visible 时显示 30% 黑遮罩与眼睛图标。
func TestDisplay2ImageHoverAndFocusCover(t *testing.T) {
	white := display2SolidBitmap(255, 255, 255)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Image(white, ant.ImageWidth(8))
	}, 240, 160)
	tt.Frame()
	tt.Frame()

	r := display2Rect(t, tt, "放大预览")
	cx, cy := int(r.X+r.W/2), int(r.Y+r.H/2)
	sample := func() color.RGBA { return tt.Image().RGBAAt(cx, cy) }
	before := sample()
	if before.R < 250 {
		t.Fatalf("初始缩略图中心不是白色: %+v（rect=%+v）", before, r)
	}

	if err := tt.Hover("放大预览"); err != nil {
		t.Fatalf("Hover 失败: %v", err)
	}
	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	hovered := sample()
	if hovered.R > before.R-25 {
		t.Errorf("hover 后缩略图中心未变暗: before=%v after=%v（遮罩 30%% 黑应约 178）", before, hovered)
	}

	// 移开指针待遮罩淡出，再用键盘焦点检查 focus-visible 同样显示遮罩。
	tt.MoveTo(ui.Point{X: 235, Y: 155})
	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	if err := tt.Focus("放大预览"); err != nil {
		t.Fatalf("Focus 失败: %v", err)
	}
	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	focused := sample()
	if focused.R > before.R-25 {
		t.Errorf("键盘焦点缩略图中心未变暗: before=%v focused=%v", before, focused)
	}
}

// Round 3：ImageGroup 共用预览层；点击左右按钮或键盘 ←/→ 切换图片。
func TestDisplay2ImageGroupSwitch(t *testing.T) {
	red := display2SolidBitmap(255, 0, 0)
	blue := display2SolidBitmap(0, 0, 255)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.ImageGroup([]ui.ImageSource{red, blue}, ant.ImageWidth(8))
	}, 480, 360)
	tt.Frame()
	tt.Frame()

	if err := tt.Click("放大预览"); err != nil {
		t.Fatalf("点击第一个缩略图失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	center := func() color.RGBA { return tt.Image().RGBAAt(240, 180) }
	if c := center(); c.R < 200 || c.B > 80 || c.G > 80 {
		t.Fatalf("打开预览后中心应为第一张（红）: %+v", c)
	}
	for _, want := range []string{"上一个", "下一个"} {
		if !tt.HasText(want) {
			t.Fatalf("组图预览缺少 %q 按钮", want)
		}
	}

	if err := tt.Click("下一个"); err != nil {
		t.Fatalf("点击下一个失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if c := center(); c.B < 200 || c.R > 80 || c.G > 80 {
		t.Fatalf("点击「下一个」后中心应为第二张（蓝）: %+v", c)
	}

	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	tt.Frame()
	if c := center(); c.R < 200 || c.B > 80 || c.G > 80 {
		t.Fatalf("键盘 ← 后中心应回到第一张（红）: %+v", c)
	}

	tt.Key(0, ui.KeyRight)
	tt.Frame()
	tt.Frame()
	if c := center(); c.B < 200 || c.R > 80 || c.G > 80 {
		t.Fatalf("键盘 → 后中心应为第二张（蓝）: %+v", c)
	}
}
