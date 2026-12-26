package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXTableRowHoverColorTransition：antd table/style/index.js:114-116
// 给 tbody 的 td/th 声明 background-color/border-color 200ms（缺省 CSS ease）。
// 本库 Table 数据行此前只有 s.Hover(Background(FillAlter))，没有 ui.Transition，
// 行悬停底色硬切；本轮在普通行与限高虚拟行都挂 200ms EaseCSS Colors。这里验证
// 入/出两个方向都经中间色、到终态后停帧。
func TestUIUXTableRowHoverColorTransition(t *testing.T) {
	view := dataFillView(func() {
		ant.Table(
			[]ant.TableColumn{{Title: "部门"}, {Title: "人数", Width: 100}},
			[][]string{{"平台研发", "32"}, {"产品设计", "12"}})
	})
	tt := ui.NewTester(view, 800, 340)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	row, ok := tt.Find("平台研发")
	if !ok {
		t.Fatal("找不到数据行 平台研发")
	}
	header, ok := tt.Find("部门")
	if !ok {
		t.Fatal("找不到表头 部门")
	}
	const x = 500 // 宽列内、避开文字与分隔线的纯背景采样点
	y := int(row.Center().Y)
	sample := func() uint32 { return uiuxPx(tt.Image(), x, float32(y)) }
	before := sample()
	final := uiuxPx(tt.Image(), x, header.Center().Y)
	if before == final {
		t.Fatal("行悬停前底色已等于表头底色，无法测到变化")
	}
	if tt.FrameRequested() {
		t.Fatal("Table 静止时不应请求帧")
	}

	if err := tt.Hover("平台研发"); err != nil {
		t.Fatalf("悬停数据行失败：%v", err)
	}
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Table 行悬停应启动 200ms 背景色过渡并请求帧")
	}
	hover0 := sample()
	if hover0 == before || hover0 == final {
		t.Errorf("Table 行悬停首帧应处于插值中而非起终态：before=%06x got=%06x final=%06x", before, hover0, final)
	}
	var hoverSamples []uint32
	for i := 0; i < 12 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		hoverSamples = append(hoverSamples, sample())
	}
	if tt.FrameRequested() {
		t.Fatal("Table 行 hover 过渡超过预期帧仍未停稳")
	}
	if len(hoverSamples) == 0 {
		t.Fatal("没有采到行 hover 过渡帧")
	}
	if got := hoverSamples[len(hoverSamples)-1]; got != final {
		t.Errorf("Table 行 hover 终态应等于表头 FillAlter 底：got=%06x want=%06x", got, final)
	}
	sawHoverMid := false
	for _, c := range append([]uint32{hover0}, hoverSamples...) {
		if c != before && c != final {
			sawHoverMid = true
		}
	}
	if !sawHoverMid {
		t.Errorf("Table 行 hover 应经过中间底色：before=%06x final=%06x samples=%06x", before, final, hoverSamples)
	}

	// 指针移出：从 FillAlter 平滑回白色并停帧。
	tt.MoveTo(ui.Point{X: 4, Y: 330})
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("指针移出 Table 行应启动回白过渡")
	}
	off0 := sample()
	if off0 == before || off0 == final {
		t.Errorf("指针移出首帧应处于回白插值中：before=%06x got=%06x hover=%06x", before, off0, final)
	}
	var offSamples []uint32
	for i := 0; i < 12 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		offSamples = append(offSamples, sample())
	}
	if tt.FrameRequested() {
		t.Fatal("Table 行 hover 回白过渡超过预期帧仍未停稳")
	}
	if got := offSamples[len(offSamples)-1]; got != before {
		t.Errorf("指针移出后行底应回到白色：got=%06x want=%06x", got, before)
	}
	if len(offSamples) == 0 {
		t.Fatal("没有采到行 hover 回白过渡帧")
	}
	sawOffMid := false
	for _, c := range offSamples {
		if c != before && c != final {
			sawOffMid = true
		}
	}
	if !sawOffMid {
		t.Errorf("Table 行 hover 回白应经过中间底色：before=%06x final=%06x samples=%06x", before, final, offSamples)
	}
}

// TestUIUXTableHeaderHoverColorTransition：antd 6.7.2
// table/style/sorter.js:11-16 的 `.ant-table-thead th.ant-table-column-has-sorters`
// 比通用 thead th（table/style/index.js:91 的 200ms）更具体，声明
// transition: all 300ms（motionDurationSlow，CSS 默认 ease）。可排序表头
// ButtonBase 的已排序/hover 底色（FillSecondary / FillContent）用该 300ms
// EaseCSS Colors 过渡；具体时长回归见下方 TestUIUXTableSortableHeaderHoverCSSEase300。
func TestUIUXTableHeaderHoverColorTransition(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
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
	if tt.FrameRequested() {
		t.Fatal("静止 Table 不应请求帧")
	}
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
	// 表头左上内边距处是纯 FillAlter 底（避开标题、箭头与列分隔线）。
	x := int(header.Bounds.X) + 4
	y := int(header.Bounds.Y) + 4
	px := func() uint32 { return uiuxPx(tt.Image(), float32(x), float32(y)) }
	before := px()
	if before != 0xfafafa {
		t.Fatalf("Table 表头初始纯背景=%06x，want FillAlter #fafafa", before)
	}
	tt.MoveTo(ui.Point{X: header.Bounds.X + header.Bounds.W/2, Y: header.Bounds.Y + header.Bounds.H/2})
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Table 可排序表头 hover 应启动 300ms 背景色过渡并请求帧")
	}
	first := px()
	if first == before || first == 0xf0f0f0 {
		t.Errorf("Table 表头 hover 首帧应处于 FillAlter→FillContent 之间：got=%06x", first)
	}
	hoverSamples := []uint32{first}
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		hoverSamples = append(hoverSamples, px())
	}
	if tt.FrameRequested() {
		t.Fatal("Table 表头 hover 过渡超过预期帧仍未停稳")
	}
	if got := hoverSamples[len(hoverSamples)-1]; got != 0xf0f0f0 {
		t.Errorf("Table 表头 hover 终态=%06x，want FillContent #f0f0f0", got)
	}
	if !containsOtherThan(hoverSamples, 0xfafafa, 0xf0f0f0) {
		t.Errorf("Table 表头 hover 应经过中间底色：samples=%06x", hoverSamples)
	}
	// 指针移出表头：从 FillContent 平滑回 FillAlter 并停帧。
	tt.MoveTo(ui.Point{X: 4, Y: 4})
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Table 表头 hover 移出应启动回程过渡")
	}
	leaveSamples := []uint32{px()}
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		leaveSamples = append(leaveSamples, px())
	}
	if tt.FrameRequested() {
		t.Fatal("Table 表头移出过渡超过预期帧仍未停稳")
	}
	if got := leaveSamples[len(leaveSamples)-1]; got != before {
		t.Errorf("Table 表头移出终态=%06x，want %06x", got, before)
	}
	if !containsOtherThan(leaveSamples, 0xf0f0f0, before) {
		t.Errorf("Table 表头移出应经过中间底色：samples=%06x", leaveSamples)
	}
}

// TestUIUXTableSortableHeaderHoverCSSEase300：antd table/style/sorter.js:11-16
// 对可排序 th 声明 transition: all 300ms，覆盖通用 thead 的 200ms。旧实现
// 复用 tableColorMotion(200ms)，在 Tester 时钟约 200ms 处已停帧；本测试在
// 同一时点仍须 Animating/FrameRequested，并在之后 300ms 窗口内经过中间色、
// 到 FillContent #f0f0f0 停帧，防止误用通用 200ms。
func TestUIUXTableSortableHeaderHoverCSSEase300(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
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
	x, y := int(header.Bounds.X)+4, int(header.Bounds.Y)+4
	px := func() uint32 { return uiuxPx(tt.Image(), float32(x), float32(y)) }
	const before, final = 0xfafafa, 0xf0f0f0
	if got := px(); got != before {
		t.Fatalf("Table 表头初始纯背景=%06x，want FillAlter #fafafa", got)
	}
	tt.MoveTo(ui.Point{X: header.Bounds.X + header.Bounds.W/2, Y: header.Bounds.Y + header.Bounds.H/2})
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("Table 可排序表头 hover 未启动 300ms CSS ease 过渡")
	}
	tt.Advance(96 * time.Millisecond)
	mid := px()
	if mid == before || mid == final {
		t.Fatalf("Table 表头 hover 96ms=%06x，应为 FillAlter→FillContent 中间色", mid)
	}
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("Table 表头 hover 96ms 时应仍在 300ms 过渡中")
	}
	// 到旧 200ms 终点时仍须在跑：300/200 在这里分界（Tester 时钟按帧推进，
	// 200ms 旧实现此前在 Advance(96)+Advance(104) 后已 FrameRequested=false）。
	tt.Advance(104 * time.Millisecond)
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("Table 表头 hover 200ms 时应仍在 300ms 过渡中（旧 200ms 实现会已停帧）")
	}
	settle := func() {
		for i := 0; i < 20 && tt.FrameRequested(); i++ {
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
		}
	}
	settle()
	if tt.FrameRequested() {
		t.Fatal("Table 表头 hover 过渡超过 300ms 窗口仍未停稳")
	}
	if got := px(); got != final {
		t.Errorf("Table 表头 hover 终态=%06x，want FillContent #f0f0f0", got)
	}
	// 移出：同样走 300ms 回程。
	tt.MoveTo(ui.Point{X: 4, Y: 4})
	if !tt.Animating() {
		t.Fatal("Table 表头移出未启动 300ms 回程过渡")
	}
	settle()
	if got := px(); got != before {
		t.Errorf("Table 表头移出终态=%06x，want FillAlter #fafafa", got)
	}
}
