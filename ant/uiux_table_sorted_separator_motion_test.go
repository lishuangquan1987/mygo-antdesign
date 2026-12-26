package ant_test

import (
	"testing"
	"time"

	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXTableSortedSeparatorStaysTransparent：antd 6.7.2 table/style/sorter.js:
// 34-39 的 `th.column-sort::before { background-color: transparent !important }`
// 要求已排序列的表头短竖分隔线即使不悬停也透明（:17-21 的 hover 透明只是另一
// 条件）。本地 Round125 只处理 hover，Dark 下已排序但指针移开后表头底 #303030
// 上仍露出 #2e2e2e 线。现共享同一条 200ms EaseCSS AnimateColorTo，目标在
// hover 或 sortOrder.Column==该列时都返回 Transparent；取消排序后恢复线色。
func TestUIUXTableSortedSeparatorStaysTransparent(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Dark())
		ui.Column().Style(style.Width(style.Fill), style.Padding(24)).Children(func() {
			ui.Column().Style(style.Width(style.Fill)).Children(func() {
				ant.Table([]ant.TableColumn{{Title: "部门", Sortable: true}, {Title: "人数", Sortable: true}, {Title: "备注"}},
					[][]string{{"平台研发", "32", "第一行"}, {"产品设计", "12", "第二行"}})
			})
		})
	}, 760, 260)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	var header ui.AccessInfo
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleColumnHeader && a.Name == "部门" {
			header = a
			break
		}
	}
	if header.Bounds.W == 0 {
		t.Fatal("找不到可排序表头「部门」")
	}
	b := header.Bounds
	y := int(b.Y + b.H/2)
	px := func(x int) uint32 { return uiuxPx(tt.Image(), float32(x), float32(y)) }
	sepX := -1
	for x := int(b.X+b.W) - 3; x <= int(b.X+b.W)+1; x++ {
		if px(x) == 0x2e2e2e {
			sepX = x
			break
		}
	}
	if sepX < 0 {
		t.Fatalf("Dark 表头右缘附近找不到 #2e2e2e 分隔线：%+v", b)
	}
	bgX := sepX - 1
	const (
		lineRest   = uint32(0x2e2e2e)
		headerRest = uint32(0x1d1d1d)
		headerSort = uint32(0x303030)
	)
	if got := px(sepX); got != lineRest {
		t.Fatalf("Dark 分隔线初态=%06x，want %06x", got, lineRest)
	}
	if got := px(bgX); got != headerRest {
		t.Fatalf("Dark 表头初态底=%06x，want %06x", got, headerRest)
	}

	// 鼠标点击「部门」列：进入升序状态，指针仍在表头上（hover 的透明已由
	// Round125 测试覆盖；这里随后移开指针，隔离 column-sort 条件）。
	if err := tt.Click("部门"); err != nil {
		t.Fatalf("点击表头「部门」排序失败：%v", err)
	}
	tt.Frame()
	tt.MoveTo(ui.Point{X: 4, Y: 4})
	tt.Frame()
	for i := 0; i < 40 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("排序表头移出 hover 后过渡超过预期仍未停稳")
	}
	if got := px(bgX); got != headerSort {
		t.Fatalf("Dark 已排序表头底=%06x，want tableHeaderSortBg %06x", got, headerSort)
	}
	// 旧实现 line 会回到 lineRest（#2e2e2e）；修复后必须透明为底同色。
	if got := px(sepX); got != headerSort {
		t.Errorf("Dark 已排序且未 hover 的分隔线=%06x，want 透明=底 %06x", got, headerSort)
	}

	// 再点两次同一表头（升序→降序→取消），指针仍在表头（hover 透明）。
	if err := tt.Click("部门"); err != nil {
		t.Fatalf("再次点击表头「部门」切换排序失败：%v", err)
	}
	tt.Frame()
	if err := tt.Click("部门"); err != nil {
		t.Fatalf("第三次点击表头「部门」取消排序失败：%v", err)
	}
	tt.Frame()
	// 移开指针：取消排序后 200ms 线应从透明淡回 lineRest。
	tt.MoveTo(ui.Point{X: 4, Y: 4})
	tt.Frame()
	for i := 0; i < 40 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("取消排序后表头过渡超过预期仍未停稳")
	}
	if got := px(bgX); got != headerRest {
		t.Errorf("取消排序后表头底=%06x，want 回到 %06x", got, headerRest)
	}
	if got := px(sepX); got != lineRest {
		t.Errorf("取消排序后分隔线=%06x，want 淡回 %06x", got, lineRest)
	}
}
