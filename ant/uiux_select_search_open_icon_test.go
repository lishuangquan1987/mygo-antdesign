package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXMotionSelectSearchOpenIcon：antd 6.7.2 select/useIcons.js:48-61
// 在 `open && showSearch` 时把 suffix 从 DownOutlined 换成 SearchOutlined
// （同 12px、同 colorTextQuaternary）。v1 SelectSearch 此前打开仍画 Down；
// 本轮按 cb.Open() 切换图标；审查补漏同时让 allowClear 看非空搜索词、
// 动态禁用关闭已开 popup，并在关闭时把搜索词同步回选中值（防 Esc 后
// clear 残留/旧过滤残留）。用像素形状验证：关闭 Down 的深色像素簇为 10×6（约24个），打开
// Search 为 10×10（约42个），最深色在开合两态均保持 quaternary 199。
func TestUIUXMotionSelectSearchOpenIcon(t *testing.T) {
	city := ""
	aria := "搜索触发器"
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Children(func() {
			ant.SelectSearch(c, &city, []string{"北京", "上海", "广州"}, ant.AriaLabel(aria))
			ui.Button(c, "后")
		})
	}, 360, 160)
	tt.Frame()
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	info, ok := tt.Access(aria)
	if !ok {
		t.Fatalf("找不到 SelectSearch 输入框 %q", aria)
	}
	// Access 为内部输入框；向右移动到外框箭头槽（与 suffix 颜色测试同区）。
	x0 := int(info.Bounds.X + info.Bounds.W)
	x1 := x0 + 20
	y0 := int(info.Bounds.Y + 4)
	y1 := int(info.Bounds.Y + info.Bounds.H - 4)
	darkCount := func() (n, minY, maxY int) {
		minY, maxY = 999, -1
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				got := tt.Image().RGBAAt(x, y)
				if int(got.R)+int(got.G)+int(got.B) < 3*250 {
					n++
					if y < minY {
						minY = y
					}
					if y > maxY {
						maxY = y
					}
				}
			}
		}
		return n, minY, maxY
	}
	if got := suffixArrowDarkest(tt, "search", info.Bounds); !uiuxMotionRGB(got, 199, 199, 199) {
		t.Fatalf("关闭态箭头最深像素 = %v，want 199", got)
	}
	if n, minY, maxY := darkCount(); n < 20 || n > 30 || maxY-minY+1 != 6 {
		t.Fatalf("关闭态箭头簇 = count %d y=%d..%d，want Down(约24,高6)", n, minY, maxY)
	}
	if err := tt.Click(aria); err != nil {
		t.Fatalf("点击 SelectSearch 失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("上海") {
		t.Fatal("点击后搜索候选未打开")
	}
	if got := suffixArrowDarkest(tt, "search", info.Bounds); !uiuxMotionRGB(got, 199, 199, 199) {
		t.Fatalf("打开态 suffix 最深像素 = %v，want 199（SearchOutlined 同箭头色）", got)
	}
	if n, minY, maxY := darkCount(); n < 35 || n > 50 || maxY-minY+1 != 10 {
		t.Fatalf("打开态 suffix 簇 = count %d y=%d..%d，want SearchOutlined(约42,高10)", n, minY, maxY)
	}
	tt.Advance(320 * time.Millisecond)
	tt.Frame()
	if n, _, _ := darkCount(); n < 35 {
		t.Fatalf("打开 320ms 后 suffix 簇 count=%d，未保持 SearchOutlined", n)
	}
	if tt.FramePending() {
		t.Fatal("打开态过渡结束后仍请求帧")
	}
	// Esc 前先输入搜索词，主测也覆盖“关闭态 query 清回 selected”：否则
	// 空 query 的 Esc 重开断言恒真，抓不到删掉关闭同步的回退。
	tt.Type("上")
	tt.Frame()
	if !tt.HasText("上海") || tt.HasText("北京") || tt.HasText("广州") {
		t.Fatalf("键入「上」后应只匹配 上海：HasText(上海)=%v HasText(北京)=%v HasText(广州)=%v",
			tt.HasText("上海"), tt.HasText("北京"), tt.HasText("广州"))
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if tt.HasText("上海") {
		t.Fatal("Esc 后搜索候选未关闭")
	}
	if n, minY, maxY := darkCount(); n < 20 || n > 30 || maxY-minY+1 != 6 {
		t.Fatalf("Esc 关闭后 suffix 簇 = count %d y=%d..%d，want 回 Down(约24,高6)", n, minY, maxY)
	}
	if tt.FramePending() {
		t.Fatal("Esc 关闭后仍请求帧")
	}
	if err := tt.Click(aria); err != nil {
		t.Fatalf("Esc 后再次点击 SelectSearch 失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("北京") || !tt.HasText("广州") {
		t.Fatal("Esc 关闭应把搜索词清回选中值，重新打开应显示全部候选")
	}

	t.Run("allowclear_search_text", func(t *testing.T) {
		// antd rc-select useAllowClear 条件 displayValues || mergedSearchValue：
		// 空选中但键入搜索词时 clear 也应显示（并替代 suffix）；点击只清
		// 搜索词不触发 OnChange（selected 未变）。
		city := ""
		changed := 0
		aria := "搜索触发器"
		clearText := ant.DefaultLocale().Clear
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.SelectSearch(c, &city, []string{"北京", "上海", "广州"},
					ant.AllowClear(), ant.AriaLabel(aria), ant.OnChange(func() { changed++ }))
				ui.Button(c, "后")
			})
		}, 360, 160)
		tt.Frame()
		tt.Move(2, 2)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		if _, ok := tt.Find(clearText); ok {
			t.Fatal("空选中且无搜索词时不应显示 clear")
		}
		if err := tt.Click(aria); err != nil {
			t.Fatalf("点击 SelectSearch 失败: %v", err)
		}
		tt.Frame()
		if _, ok := tt.Find(clearText); ok {
			t.Fatal("刚聚焦、空选中且无搜索词时不应显示 clear")
		}
		tt.Type("上")
		tt.Frame()
		if city != "" || !tt.HasText("上海") {
			t.Fatalf("键入搜索词后 city=%q HasText(上海)=%v，want 空/true", city, tt.HasText("上海"))
		}
		cr, ok := tt.Find(clearText)
		if !ok {
			t.Fatal("空选中但输入搜索词时应显示 clear（rc-select useAllowClear）")
		}
		tt.ClickAt(cr.X+cr.W/2, cr.Y+cr.H/2)
		for i := 0; i < 4; i++ {
			tt.Frame()
			if city != "" {
				t.Fatalf("清搜索词第 %d 帧 city 回弹为 %q", i+1, city)
			}
		}
		if changed != 0 {
			t.Fatalf("只清搜索词（selected 未变）不应触发 OnChange，实际 %d 次", changed)
		}
		if _, ok := tt.Find(clearText); ok {
			t.Fatal("清搜索词后 clear 应消失")
		}
		// Esc 关闭也必须同步清回 query（antd BaseSelect rawOpen=false 清
		// searchValue）：clear 消失、suffix 回 Down、再次打开显示全部。
		tt.Type("上")
		tt.Frame()
		if city != "" || !tt.HasText("上海") {
			t.Fatalf("第二次键入搜索词后 city=%q HasText(上海)=%v，want 空/true", city, tt.HasText("上海"))
		}
		if _, ok := tt.Find(clearText); !ok {
			t.Fatal("第二次键入搜索词后 clear 应再次出现")
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		if tt.HasText("上海") {
			t.Fatal("AllowClear SelectSearch Esc 后候选未关闭")
		}
		if _, ok := tt.Find(clearText); ok {
			t.Fatal("Esc 关闭后搜索词应清回选中值（空），clear 不应残留")
		}
		info, ok := tt.Access(aria)
		if !ok {
			t.Fatalf("Esc 后找不到 SelectSearch 输入框 %q", aria)
		}
		if got := suffixArrowDarkest(tt, "search", info.Bounds); !uiuxMotionRGB(got, 199, 199, 199) {
			t.Fatalf("Esc 后 suffix 最深像素 = %v，want 199（回 Down）", got)
		}
		if n, height := selectSearchArrowCluster(tt, info.Bounds); n < 20 || n > 30 || height != 6 {
			t.Fatalf("Esc 后 suffix 簇 = count %d 高 %d，want 回 Down(约24,高6)", n, height)
		}
		if changed != 0 {
			t.Fatalf("Esc 清搜索词不应触发 OnChange，实际 %d 次", changed)
		}
		if err := tt.Click(aria); err != nil {
			t.Fatalf("AllowClear Esc 后再次点击失败: %v", err)
		}
		tt.Frame()
		if !tt.HasText("北京") || !tt.HasText("广州") {
			t.Fatal("AllowClear SelectSearch Esc 后重新打开应显示全部候选，而非旧搜索词过滤")
		}
		if changed != 0 {
			t.Fatalf("重新打开不应触发 OnChange，实际 %d 次", changed)
		}
	})

	t.Run("disabled_closes_open_popup", func(t *testing.T) {
		// antd BaseSelect disabled 时 nextOpen=false；MyGo combobox 的 afterInput
		// 在 disabled 时被跳过，需要显式 SetOpen(false) 才关掉已开的 popup。
		city := ""
		disabled := false
		aria := "搜索触发器"
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.SelectSearch(c, &city, []string{"北京", "上海", "广州"},
					ant.Disabled(disabled), ant.AriaLabel(aria))
				ui.Button(c, "后")
			})
		}, 360, 160)
		tt.Frame()
		tt.Move(2, 2)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		if err := tt.Click(aria); err != nil {
			t.Fatalf("点击 SelectSearch 失败: %v", err)
		}
		tt.Frame()
		if !tt.HasText("上海") {
			t.Fatal("点击后 SelectSearch 未打开")
		}
		tt.Type("上")
		tt.Frame()
		if !tt.HasText("上海") || tt.HasText("北京") {
			t.Fatalf("键入「上」后应只显示 上海：HasText(上海)=%v HasText(北京)=%v", tt.HasText("上海"), tt.HasText("北京"))
		}
		disabled = true
		tt.Frame()
		if tt.HasText("上海") {
			t.Fatal("动态 Disable 后已打开的 popup 应关闭（BaseSelect nextOpen=false）")
		}
		for i := 0; i < 2; i++ {
			tt.Frame()
			if tt.HasText("上海") {
				t.Fatalf("动态 Disable 后第 %d 帧 popup 又重新打开", i+1)
			}
		}
		disabled = false
		tt.Frame()
		tt.Frame()
		if tt.HasText("上海") {
			t.Fatal("重新启用不应自动重开 popup")
		}
		if err := tt.Click(aria); err != nil {
			t.Fatalf("重新启用后点击失败: %v", err)
		}
		tt.Frame()
		if !tt.HasText("北京") || !tt.HasText("上海") {
			t.Fatalf("禁用关闭应清掉旧搜索词，重新打开应显示全部候选：HasText(北京)=%v HasText(上海)=%v", tt.HasText("北京"), tt.HasText("上海"))
		}
	})
}

// selectSearchArrowCluster 返回标准 SelectSearch 右端 suffix 槽的深色像素簇
// 数量与 y 方向高度（Down 约 24/高 6，SearchOutlined 约 42/高 10）。
func selectSearchArrowCluster(tt *ui.Tester, b ui.Rect) (n, height int) {
	minY, maxY := 999, -1
	for y := int(b.Y + 4); y <= int(b.Y+b.H-4); y++ {
		for x := int(b.X + b.W); x <= int(b.X+b.W)+20; x++ {
			got := tt.Image().RGBAAt(x, y)
			if int(got.R)+int(got.G)+int(got.B) < 3*250 {
				n++
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if maxY < minY {
		return n, 0
	}
	return n, maxY - minY + 1
}
