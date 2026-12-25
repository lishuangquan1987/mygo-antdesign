package ant_test

import (
	"image"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

type uiuxCaretStat struct {
	darkestGray int // 图标区域最深的灰度值；无灰像素时为 256
	grayPixels  int
	bluePixels  int // 含主色抗锯齿边缘（B 明显高于 R/G）
}

func uiuxCaretStatIn(img *image.RGBA, x0, x1, y0, y1 int) uiuxCaretStat {
	s := uiuxCaretStat{darkestGray: 256}
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			r8, g8, b8 := int(r>>8), int(g>>8), int(b>>8)
			if r8 == g8 && g8 == b8 && r8 < 220 {
				s.grayPixels++
				if r8 < s.darkestGray {
					s.darkestGray = r8
				}
			}
			if b8-r8 >= 60 && b8-g8 >= 25 {
				s.bluePixels++
			}
		}
	}
	return s
}

type uiuxCaretRow struct {
	y     int
	width int
}

func uiuxCaretRowShape(img *image.RGBA, x0, x1, y0, y1 int) []uiuxCaretRow {
	var rows []uiuxCaretRow
	for y := y0; y < y1; y++ {
		n := 0
		for x := x0; x < x1; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			r8, g8, b8 := int(r>>8), int(g>>8), int(b>>8)
			if r8 == g8 && g8 == b8 && r8 < 220 {
				n++
			}
		}
		if n > 0 {
			rows = append(rows, uiuxCaretRow{y: y, width: n})
		}
	}
	return rows
}

func uiuxDarkSpan(img *image.RGBA, x0, x1, y0, y1, threshold int) (minX, maxX int) {
	minX, maxX = 99999, -1
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if int(r>>8) < threshold && int(g>>8) < threshold && int(b>>8) < threshold {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
			}
		}
	}
	return minX, maxX
}

// TestUIUXTableSorterCaret 对齐 antd 6.7.2 的排序指示：实心
// CaretUp/CaretDown（非线形 Up/Down）、12px、down 上叠 -0.3em，sorter 位于
// 标题弹性区之后的列右缘。默认 headerIconColor=colorTextTertiary×0.65，悬停
// 变 colorText×0.65 且 300ms 过渡；激活方向 colorPrimary，非激活方向仍随
// 表头悬停。升序/降序/取消三次点击与移出后的颜色和像素恢复都覆盖。
func TestUIUXTableSorterCaret(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(style.Width(style.Fill), style.Padding(24)).Children(func() {
			ui.Column().Style(style.Width(style.Fill)).Children(func() {
				ant.Table([]ant.TableColumn{{Title: "部门", Sortable: true}, {Title: "人数", Sortable: true}, {Title: "备注"}},
					[][]string{{"平台研发", "32", "第一行"}, {"产品设计", "12", "第二行"}})
			})
		})
	}, 760, 260)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	header, ok := tt.Find("部门")
	if !ok {
		t.Fatal("找不到可排序的部门表头")
	}
	// 右侧区域只包含排序箭头：留出标题区后扫描到单元格右边前4px，避免
	// 非bordered表头分隔线（在列右缘）。
	x0 := int(header.X + header.W/2)
	x1 := int(header.X + header.W - 4)
	y0, y1 := int(header.Y), int(header.Y+header.H)
	midY := int(math.Round(float64(header.Y + header.H/2)))
	idleImg := uiuxCopy(tt.Image())
	idle := uiuxCaretStatIn(idleImg, x0, x1, y0, y1)
	t.Logf("idle caret: darkest=#%02x gray=%d blue=%d", idle.darkestGray, idle.grayPixels, idle.bluePixels)
	if idle.grayPixels < 20 || idle.bluePixels != 0 {
		t.Fatalf("默认灰箭头像素异常: gray=%d blue=%d", idle.grayPixels, idle.bluePixels)
	}
	if idle.darkestGray < 165 || idle.darkestGray > 190 {
		t.Errorf("默认排序箭头最深灰=%d，want≈180（colorTextTertiary×.65）", idle.darkestGray)
	}
	// 实心三角形的上下轮廓：CaretUp 自尖到宽，CaretDown 自宽到尖。
	top := uiuxCaretRowShape(idleImg, x0, x1, y0, midY)
	bottom := uiuxCaretRowShape(idleImg, x0, x1, midY, y1)
	t.Logf("caret rows: up=%v down=%v", top, bottom)
	if len(top) < 4 || len(bottom) < 4 {
		t.Fatalf("排序箭头不是可辨的上下实心三角: up=%d rows down=%d rows", len(top), len(bottom))
	}
	if top[0].width >= top[len(top)-1].width || bottom[0].width <= bottom[len(bottom)-1].width {
		t.Errorf("排序箭头方向/实心形状不符: up=%v down=%v", top, bottom)
	}
	if gap := bottom[0].y - top[len(top)-1].y; gap > 4 {
		t.Errorf("上下箭头间距=%d行，未体现 antd -0.3em 叠放", gap)
	}
	// 标题区 flex:1 后，sorter 紧贴列内容右缘：12px 盒右缘=单元格右缘-padding16，
	// 几何中心约在右缘内缩6px。
	minX, maxX := uiuxDarkSpan(idleImg, x0, x1, y0, y1, 220)
	gotCenter := float32(minX+maxX) / 2
	wantCenter := header.X + header.W - 16 - 6
	t.Logf("sorter span x=%d..%d center=%.2f want=%.2f header=%+v", minX, maxX, gotCenter, wantCenter, header)
	if minX > maxX || math.Abs(float64(gotCenter-wantCenter)) > 1.0 {
		t.Errorf("排序箭头没有位于表头列内容右缘: center=%.2f want=%.2f", gotCenter, wantCenter)
	}

	// 默认→悬停：100ms 处在 300ms 颜色过渡途中，400ms 到悬停色。
	tt.MoveTo(header.Center())
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	mid := uiuxCaretStatIn(tt.Image(), x0, x1, y0, y1)
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	hover := uiuxCaretStatIn(tt.Image(), x0, x1, y0, y1)
	hoverImg := uiuxCopy(tt.Image())
	t.Logf("hover caret: 100ms=#%02x settled=#%02x", mid.darkestGray, hover.darkestGray)
	if mid.darkestGray >= idle.darkestGray-15 {
		t.Errorf("悬停 100ms 颜色未开始过渡: idle=%d mid=%d", idle.darkestGray, mid.darkestGray)
	}
	if mid.darkestGray <= hover.darkestGray+5 {
		t.Errorf("悬停 100ms 应处于过渡途中: mid=%d hover=%d", mid.darkestGray, hover.darkestGray)
	}
	if hover.darkestGray < 85 || hover.darkestGray > 120 {
		t.Errorf("悬停排序箭头最深灰=%d，want≈110（colorText×.65）", hover.darkestGray)
	}
	if mid.bluePixels != 0 || hover.bluePixels != 0 {
		t.Error("未排序的悬停箭头不应变成主色")
	}
	if tt.Animating() {
		t.Error("悬停颜色过渡 400ms 后仍在动画")
	}
	if uiuxSameRGBA(idleImg, hoverImg) {
		t.Error("悬停表头后箭头颜色/表头底色未变化")
	}
	// 移出：过渡回默认色，完整画面恢复。
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if tt.Animating() {
		t.Error("移出表头 400ms 后仍在动画")
	}
	if !uiuxSameRGBA(idleImg, uiuxCopy(tt.Image())) {
		t.Error("移出后表头未恢复默认态")
	}

	// 第一次点击：升序，上箭头主色、下箭头保留悬停灰。
	if err := tt.Click("部门"); err != nil {
		t.Fatalf("点击部门表头失败: %v", err)
	}
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	upAsc := uiuxCaretStatIn(tt.Image(), x0, x1, y0, midY)
	downAsc := uiuxCaretStatIn(tt.Image(), x0, x1, midY, y1)
	t.Logf("ascending caret: up=%+v down=%+v", upAsc, downAsc)
	if upAsc.bluePixels == 0 || upAsc.grayPixels != 0 {
		t.Errorf("升序上箭头应为主色: %+v", upAsc)
	}
	if downAsc.bluePixels != 0 || downAsc.darkestGray > 120 || downAsc.darkestGray < 85 {
		t.Errorf("升序非激活下箭头应为悬停灰: %+v", downAsc)
	}
	// 第二次点击：降序，下箭头主色、上箭头悬停灰。
	if err := tt.Click("部门"); err != nil {
		t.Fatalf("第二次点击部门表头失败: %v", err)
	}
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	upDesc := uiuxCaretStatIn(tt.Image(), x0, x1, y0, midY)
	downDesc := uiuxCaretStatIn(tt.Image(), x0, x1, midY, y1)
	t.Logf("descending caret: up=%+v down=%+v", upDesc, downDesc)
	if downDesc.bluePixels == 0 || downDesc.grayPixels != 0 {
		t.Errorf("降序下箭头应为主色: %+v", downDesc)
	}
	if upDesc.bluePixels != 0 || upDesc.darkestGray > 120 || upDesc.darkestGray < 85 {
		t.Errorf("降序非激活上箭头应为悬停灰: %+v", upDesc)
	}
	// 第三次点击：取消排序，双箭头均非主色；移出后回到初始画面。
	if err := tt.Click("部门"); err != nil {
		t.Fatalf("第三次点击部门表头失败: %v", err)
	}
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	clear := uiuxCaretStatIn(tt.Image(), x0, x1, y0, y1)
	if clear.bluePixels != 0 {
		t.Errorf("取消排序后仍残留主色箭头: %+v", clear)
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if tt.Animating() {
		t.Error("取消排序并移出 400ms 后仍在动画")
	}
	if !uiuxSameRGBA(idleImg, uiuxCopy(tt.Image())) {
		t.Error("取消排序并移出后表头未恢复初始画面")
	}
	tt.Close()
}

// TestUIUXTableSortableHeaderAlign：可排序标题的 flex:1 容器保留 column.align。
// 左对齐标题贴内容左缘、sorter 在列右缘；居中标题以剩余标题区（扣除箭头与
// 间距）为中心，而非整列中心；右对齐标题贴标题区右缘（与 sorter 留4px）。
func TestUIUXTableSortableHeaderAlign(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(style.Width(style.Fill), style.Padding(24)).Children(func() {
			ant.Table([]ant.TableColumn{
				{Title: "左对齐", Sortable: true, Width: 180},
				{Title: "居中", Sortable: true, Align: style.Center, Width: 180},
				{Title: "右对齐", Sortable: true, Align: style.End, Width: 180},
			}, [][]string{{"一", "二", "三"}})
		})
	}, 700, 180)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	img := uiuxCopy(tt.Image())
	for _, tc := range []struct {
		title string
		align style.Alignment
	}{
		{"左对齐", style.Start},
		{"居中", style.Center},
		{"右对齐", style.End},
	} {
		cell, ok := tt.Find(tc.title)
		if !ok {
			t.Fatalf("找不到可排序表头 %q", tc.title)
		}
		x0, x1 := int(cell.X), int(cell.X+cell.W)
		// 正文标题色远比 idle 灰色箭头深；阈值100只取标题字形。
		minX, maxX := uiuxDarkSpan(img, x0, x1, int(cell.Y), int(cell.Y+cell.H), 100)
		t.Logf("%s cell=%+v text x=%d..%d", tc.title, cell, minX, maxX)
		if minX > maxX {
			t.Fatalf("%q 未找到标题文字暗像素", tc.title)
		}
		switch tc.align {
		case style.Start:
			if rel := minX - int(cell.X); rel < 12 || rel > 22 {
				t.Errorf("左对齐标题起点相对单元格=%dpx，want≈17px", rel)
			}
			if float32(maxX) >= cell.X+cell.W/2 {
				t.Error("左对齐标题不应进入列右半区")
			}
		case style.Center:
			got := float32(minX+maxX) / 2
			want := cell.X + 16 + (cell.W-16-16-12-4)/2
			if math.Abs(float64(got-want)) > 2 {
				t.Errorf("居中标题中心=%.1f，want %.1f（标题弹性区中心）", got, want)
			}
		case style.End:
			titleRight := int(cell.X + cell.W - 16 - 12 - 4)
			if titleRight-maxX < 0 || titleRight-maxX > 5 {
				t.Errorf("右对齐标题右缘距标题区右缘=%dpx，want 0..5", titleRight-maxX)
			}
		}
	}
	tt.Close()
}
