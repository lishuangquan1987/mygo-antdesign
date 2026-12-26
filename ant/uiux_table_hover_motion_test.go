package ant_test

import (
	"testing"
	"time"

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
