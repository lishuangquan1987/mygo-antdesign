package main

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"

	samples "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/alldemos"
)

// ensureDesktopDemosForFixes 补齐尚未注册的桌面示例分组：本文件按 zz 前缀
// 最后执行，前面测试可能只注册了 Button / extrademo / table 等子集；按分组
// Name 去重后补齐全量，避免重复注册 panic。
func ensureDesktopDemosForFixes(t *testing.T) {
	t.Helper()
	registered := map[string]bool{}
	for _, d := range samples.All() {
		registered[d.Name] = true
	}
	for _, d := range alldemos.All() {
		if registered[d.Name] {
			continue
		}
		samples.Register(d)
		registered[d.Name] = true
	}
}

// 紧凑档（「小」尺寸）下侧栏宽度被 sidebarWidth 钳到至少 232 DIP；总览卡片
// 宽度若仍按未钳制的 t.Space(64)（=192）计算，会多算 40px 可用宽度，导致
// 实际一行放不下、提前换行并在右侧留下大片空白。回归断言：960 宽一行 3 列、
// 1280 宽一行 4 列，且首行卡片右缘正好贴到内容区右内边距。Round3 起桌面
// 总览与控件页统一为 24px gutter（Space(6)；紧凑档 Space=3 → 18px），
// 不再是总览独有的 Space(10)=30px。
func TestGalleryOverviewGridCompactFitsColumns(t *testing.T) {
	ensureDesktopDemosForFixes(t)
	type cardBox struct{ x, y, w, h float32 }
	for _, tc := range []struct {
		width    int
		wantCols int
	}{
		{1280, 4},
		{960, 3},
	} {
		t.Run(fmt.Sprintf("small-%d", tc.width), func(t *testing.T) {
			g := NewGallery()
			g.size.Set(sizeSmall)
			tt := ui.NewTester(g.View, float32(tc.width), 800)
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()
			var cards []cardBox
			for _, a := range tt.AccessAll() {
				// 总览卡片是 ButtonBase（可访问名「中文名 英文名」），宽度远大于
				// 工具条分段项；侧栏按钮在 x<232（紧凑档侧栏 232 宽）一侧，按 X 排除。
				if a.Role != ui.RoleButton || a.Bounds.W <= 100 || a.Bounds.X < 232 {
					continue
				}
				cards = append(cards, cardBox{a.Bounds.X, a.Bounds.Y, a.Bounds.W, a.Bounds.H})
			}
			if len(cards) == 0 {
				t.Fatalf("未找到总览卡片（AccessAll 共 %d 项）", len(tt.AccessAll()))
			}
			firstRowY := cards[0].y
			for _, c := range cards {
				if c.y < firstRowY {
					firstRowY = c.y
				}
			}
			cols := 0
			rightmost := float32(0)
			for _, c := range cards {
				if c.x+c.w > float32(tc.width)+0.5 {
					t.Errorf("卡片超出窗口右缘：x=%.1f w=%.1f（窗口 %d）", c.x, c.w, tc.width)
				}
				if c.y == firstRowY {
					cols++
					if c.x+c.w > rightmost {
						rightmost = c.x + c.w
					}
				}
			}
			if cols != tc.wantCols {
				t.Errorf("首行卡片列数 = %d，期望 %d（小尺寸侧栏实际宽 232，卡片按可用宽度铺满）", cols, tc.wantCols)
			}
			// 首行应铺满可用内容宽：窗口宽 - 页面右内边距 Space(6)（紧凑档 18px）。
			wantRight := float32(tc.width) - 18
			if diff := rightmost - wantRight; diff > 1 || diff < -1 {
				t.Errorf("首行最右卡片右缘 = %.1f，期望 %.1f（右侧不应留出多余空白）", rightmost, wantRight)
			}
		})
	}
}

// 同一控件页可能存在同名示例（当前为 ColorPicker 页两个「取色块」）：展开态
// 键必须包含示例下标，否则展开一张卡会联动展开另一张同名卡。
func TestGalleryDuplicateSampleTitlesExpandIndependently(t *testing.T) {
	ensureDesktopDemosForFixes(t)
	// 在全部控件页中查找第一组同页同名示例（当前 ColorPicker「取色块」x2）。
	var page samples.ControlPage
	idxA, idxB := -1, -1
	for _, p := range samples.Pages() {
		seen := map[string]int{}
		for i, s := range p.Samples {
			if prev, ok := seen[s.Title]; ok {
				page, idxA, idxB = p, prev, i
				break
			}
			seen[s.Title] = i
		}
		if idxA >= 0 {
			break
		}
	}
	if idxA < 0 {
		// samples 域已把 ColorPicker 的重名「取色块」改名；没有真实重名数据时
		// 无法做展开互不串联的交互断言，但键必须含下标的单元契约仍可验证。
		if sampleKey("Probe", 0) == sampleKey("Probe", 1) {
			t.Fatal("sampleKey 未包含示例下标：两个不同示例的展开键相同")
		}
		t.Skip("当前示例数据已无同页同名示例（ColorPicker 取色块已改名）；sampleKey 含下标的单元契约已通过，交互回归待有重名数据时恢复")
	}
	if sampleKey(page.Name, idxA) == sampleKey(page.Name, idxB) {
		t.Fatalf("同名示例的展开键相同：%q", sampleKey(page.Name, idxA))
	}
	countCollapseButtons := func(g *Gallery) int {
		tt := ui.NewTester(g.View, 1280, 800)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		n := 0
		for _, txt := range tt.Texts() {
			if txt == "收起代码" {
				n++
			}
		}
		return n
	}

	g := NewGallery()
	g.selected.Set(page.Name)
	g.expanded.Add(sampleKey(page.Name, idxA))
	if got := countCollapseButtons(g); got != 1 {
		t.Errorf("只展开第 %d 个示例时「收起代码」出现 %d 次，期望 1（同名示例被联动展开）", idxA+1, got)
	}
	g.expanded.Add(sampleKey(page.Name, idxB))
	if got := countCollapseButtons(g); got != 2 {
		t.Errorf("分别展开两个同名示例后「收起代码」出现 %d 次，期望 2", got)
	}
	g.expanded.Delete(sampleKey(page.Name, idxA))
	if got := countCollapseButtons(g); got != 1 {
		t.Errorf("收起第 %d 个示例后「收起代码」出现 %d 次，期望 1", idxA+1, got)
	}
}
