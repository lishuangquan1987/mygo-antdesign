package ant_test

import (
	"fmt"
	"image"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

const tfLongText = "Alpha Bravo Charlie Delta Echo Foxtrot Golf Hotel India Juliett Kilo Lima Mike November Oscar Papa Quebec Romeo Sierra Tango Uniform Victor Whiskey Xray Yankee Zulu"

func tfView(build func()) func() {
	return func() {
		ant.Apply(ant.Light())
		ui.Column().Style(style.Width(style.Fill), style.Padding(24)).Children(build)
	}
}

func tfNewTester(build func(), w, h float32) *ui.Tester {
	tt := ui.NewTester(tfView(build), w, h)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	return tt
}

func tfLocaleVal(pick func(ant.Locale) string) string {
	if v := pick(ant.CurrentLocale()); v != "" {
		return v
	}
	return pick(ant.DefaultLocale())
}

func tfFilterLabel(col string) string {
	return fmt.Sprintf(tfLocaleVal(func(l ant.Locale) string { return l.TableFilterButtonFormat }), col)
}

func tfConfirmLabel() string {
	return tfLocaleVal(func(l ant.Locale) string { return l.TableFilterConfirm })
}

func tfResetLabel() string {
	return tfLocaleVal(func(l ant.Locale) string { return l.TableFilterReset })
}

func tfPopupTitle() string {
	return tfLocaleVal(func(l ant.Locale) string { return l.TableFilterTitle })
}

func tfMustAccess(t *testing.T, tt *ui.Tester, role ui.AccessRole, name string) ui.AccessInfo {
	t.Helper()
	a, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("无障碍树中未找到 role=%v name=%q", role, name)
	}
	return a
}

func tfOpenFilter(t *testing.T, tt *ui.Tester, label string) ui.AccessInfo {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatalf("点击漏斗 %q 失败: %v", label, err)
	}
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	return tfMustAccess(t, tt, ui.RoleButton, label)
}

func tfClick(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatalf("点击 %q 失败: %v", label, err)
	}
}

func tfClickConfirm(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if err := tt.Click(tfConfirmLabel()); err != nil {
		t.Fatalf("点击确定失败: %v", err)
	}
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
}

func tfFocusedName(tt *ui.Tester) string {
	for _, a := range tt.AccessAll() {
		if a.Focused {
			return a.Name
		}
	}
	return ""
}

func tfNextPageLabel() string {
	return tfLocaleVal(func(l ant.Locale) string { return l.PaginationNext })
}

func tfWithin(t *testing.T, r ui.Rect, w, h float32, what string) {
	t.Helper()
	if r.X < 0 || r.Y < 0 || r.X+r.W > w || r.Y+r.H > h {
		t.Errorf("%s 超出窗口: %+v，window=%vx%v", what, r, w, h)
	}
}

func tfAbs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func tfBluePixels(img *image.RGBA, r ui.Rect) int {
	b := img.Bounds()
	x0, x1 := int(math.Floor(float64(r.X))), int(math.Ceil(float64(r.X+r.W)))
	y0, y1 := int(math.Floor(float64(r.Y))), int(math.Ceil(float64(r.Y+r.H)))
	x0, y0 = max(x0, b.Min.X), max(y0, b.Min.Y)
	x1, y1 = min(x1, b.Max.X), min(y1, b.Max.Y)
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			rr, gg, bb, _ := img.At(x, y).RGBA()
			r8, g8, b8 := int(rr>>8), int(gg>>8), int(bb>>8)
			if b8-r8 >= 60 && b8-g8 >= 25 {
				n++
			}
		}
	}
	return n
}

func tfDarkSpan(img *image.RGBA, r ui.Rect, threshold int) (minX, maxX, count int) {
	b := img.Bounds()
	minX, maxX = 99999, -1
	x0, x1 := int(math.Floor(float64(r.X))), int(math.Ceil(float64(r.X+r.W)))
	y0, y1 := int(math.Floor(float64(r.Y))), int(math.Ceil(float64(r.Y+r.H)))
	x0, y0 = max(x0, b.Min.X), max(y0, b.Min.Y)
	x1, y1 = min(x1, b.Max.X), min(y1, b.Max.Y)
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			rr, gg, bb, _ := img.At(x, y).RGBA()
			if int(rr>>8) < threshold && int(gg>>8) < threshold && int(bb>>8) < threshold {
				count++
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
			}
		}
	}
	return minX, maxX, count
}

func tfHasRow(t *testing.T, tt *ui.Tester, names []string, want bool) {
	t.Helper()
	// MyGo beta.15 起 Tester.Texts 也包含文本框当前值；搜索框里的查询词不是
	// 表格行文本，比较行可见性前按 AccessInfo.Value 去掉输入框内容。
	texts := tt.Texts()
	for _, a := range tt.AccessAll() {
		if a.Role != ui.RoleTextField || a.Value == "" {
			continue
		}
		for i := len(texts) - 1; i >= 0; i-- {
			if texts[i] == a.Value {
				texts = append(texts[:i], texts[i+1:]...)
				break
			}
		}
	}
	for _, name := range names {
		if got := slices.Contains(texts, name); got != want {
			t.Errorf("行 %q 可见=%v，期望 %v；texts=%v", name, got, want, tt.Texts())
		}
	}
}

// TestTableFilterZeroValuesMatchLegacyLayout：不传任何新字段、与显式传全部零值
// 的旧列定义，整图像素完全一致；无筛选列不出漏斗按钮，旧排序/分页仍工作。
func TestTableFilterZeroValuesMatchLegacyLayout(t *testing.T) {
	rows := [][]string{{"3", "c"}, {"1", "a"}, {"2", "b"}, {"5", "e"}, {"4", "d"}}
	legacy := []ant.TableColumn{{Title: "编号", Sortable: true}, {Title: "字母", Width: 100}}
	explicit := []ant.TableColumn{
		{Title: "编号", Sortable: true},
		{Title: "字母", Width: 100, Filters: nil, OnFilter: nil, FilteredValues: nil, OnFilterChange: nil, Ellipsis: false},
	}
	build := func(cols []ant.TableColumn) *ui.Tester {
		return tfNewTester(func() {
			ant.Table(cols, rows, ant.TablePageSize(2))
		}, 480, 360)
	}
	a, b := build(legacy), build(explicit)
	defer a.Close()
	defer b.Close()
	if !uiuxSameRGBA(uiuxCopy(a.Image()), uiuxCopy(b.Image())) {
		t.Fatal("未传新字段与显式零值的表格初始画面不一致")
	}
	for _, tt := range []*ui.Tester{a, b} {
		for _, name := range []string{"编号", "字母"} {
			if _, ok := tt.AccessByRole(ui.RoleButton, tfFilterLabel(name)); ok {
				t.Errorf("无筛选列 %q 不应出现漏斗按钮", name)
			}
		}
	}
	// 旧管线（排序 + 翻页）在两种列定义下仍逐像素一致。
	for _, tt := range []*ui.Tester{a, b} {
		if err := tt.Click("编号"); err != nil {
			t.Fatalf("点击可排序表头失败: %v", err)
		}
		tt.Frame()
		if err := tt.Click("2"); err != nil {
			t.Fatalf("点击页码 2 失败: %v", err)
		}
		tt.Frame()
	}
	if !uiuxSameRGBA(uiuxCopy(a.Image()), uiuxCopy(b.Image())) {
		t.Fatal("排序+翻页后两种列定义画面不一致")
	}
	// 升序 1..5，每页 2：第 2 页是 3(c) 与 4(d)。
	if !a.HasExactText("3") || !a.HasExactText("4") || a.HasExactText("5") {
		t.Errorf("旧分页结果异常；texts=%v", a.Texts())
	}
}

// TestTableFilterTriggerGeometryAndSorterCoexist：漏斗按钮位于可排序表头内，
// 几何/ARIA 正确；无筛选列无漏斗；点击表头只排序、点击漏斗只开面板；确认后
// 漏斗激活为主色，排序图标仍显示。
func TestTableFilterTriggerGeometryAndSorterCoexist(t *testing.T) {
	rows := [][]string{{"研发", "32", "a"}, {"产品", "12", "b"}, {"测试", "8", "c"}}
	var events []string
	cols := []ant.TableColumn{
		{Title: "部门", ID: "dept", Sortable: true, Width: 260,
			Filters:        []ant.TableFilterItem{{Label: "研发", Value: "研发"}, {Label: "产品", Value: "产品"}, {Label: "测试", Value: "测试"}},
			OnFilterChange: func(id string, vals []string) { events = append(events, fmt.Sprintf("filter:%s:%v", id, vals)) }},
		{Title: "人数", Sortable: true, Width: 120},
		{Title: "备注"},
	}
	tt := tfNewTester(func() {
		ant.Table(cols, rows, ant.TableOnSort(func(c string, d bool) { events = append(events, fmt.Sprintf("sort:%s:%v", c, d)) }))
	}, 760, 320)
	defer tt.Close()
	label := tfFilterLabel("部门")
	hdr := tfMustAccess(t, tt, ui.RoleColumnHeader, "部门")
	fb := tfMustAccess(t, tt, ui.RoleButton, label)
	if !fb.Focusable || fb.Disabled || fb.HasPopup == ui.PopupNone || fb.Expanded {
		t.Errorf("漏斗初始无障碍属性异常: %+v", fb)
	}
	if fb.Bounds.X < hdr.Bounds.X || fb.Bounds.Y < hdr.Bounds.Y ||
		fb.Bounds.X+fb.Bounds.W > hdr.Bounds.X+hdr.Bounds.W ||
		fb.Bounds.Y+fb.Bounds.H > hdr.Bounds.Y+hdr.Bounds.H {
		t.Errorf("漏斗不在表头单元格内: filter=%+v header=%+v", fb.Bounds, hdr.Bounds)
	}
	if fb.Bounds.W <= 0 || fb.Bounds.H <= 0 || fb.Bounds.W > 32 || fb.Bounds.H > 32 {
		t.Errorf("漏斗按钮几何异常: %+v", fb.Bounds)
	}
	if d := tfAbs((fb.Bounds.Y + fb.Bounds.H/2) - (hdr.Bounds.Y + hdr.Bounds.H/2)); d > 1.5 {
		t.Errorf("漏斗未与表头垂直居中: diff=%.2f fb=%+v hdr=%+v", d, fb.Bounds, hdr.Bounds)
	}
	for _, name := range []string{"人数", "备注"} {
		if _, ok := tt.AccessByRole(ui.RoleButton, tfFilterLabel(name)); ok {
			t.Errorf("无筛选列 %q 不应出现漏斗按钮", name)
		}
	}
	idleBlue := tfBluePixels(tt.Image(), fb.Bounds)
	if idleBlue != 0 {
		t.Errorf("未筛选的漏斗图标不应是主色: blue=%d", idleBlue)
	}
	sorterRegion := ui.Rect{
		X: fb.Bounds.X + fb.Bounds.W + 1,
		Y: hdr.Bounds.Y,
		W: hdr.Bounds.X + hdr.Bounds.W - 1 - (fb.Bounds.X + fb.Bounds.W + 1),
		H: hdr.Bounds.H,
	}
	if tfBluePixels(tt.Image(), sorterRegion) != 0 {
		t.Error("未排序时表头排序箭头不应是主色")
	}
	// 点击表头只排序，不打开筛选面板。
	if err := tt.Click("部门"); err != nil {
		t.Fatalf("点击可排序表头失败: %v", err)
	}
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if len(events) != 1 || events[0] != "sort:dept:false" {
		t.Errorf("点击表头排序事件=%v，期望仅一次 sort:dept:false（ID 优先于 Title）", events)
	}
	if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); ok {
		t.Error("点击可排序表头不应打开筛选面板")
	}
	if tfBluePixels(tt.Image(), sorterRegion) == 0 {
		t.Error("升序后排序上箭头应为主色（排序图标未正常显示）")
	}
	// 点击漏斗：打开面板，排序事件不增加。
	opened := tfOpenFilter(t, tt, label)
	if !opened.Expanded || len(events) != 1 {
		t.Errorf("打开漏斗后 expanded=%v events=%v", opened.Expanded, events)
	}
	if err := tt.Click("研发"); err != nil {
		t.Fatalf("点击筛选项失败: %v", err)
	}
	tt.Frame()
	tfClickConfirm(t, tt)
	if len(events) != 2 || events[1] != "filter:dept:[研发]" {
		t.Errorf("确认筛选后事件=%v，期望过滤一次且排序未重复触发", events)
	}
	tfHasRow(t, tt, []string{"研发"}, true)
	tfHasRow(t, tt, []string{"产品", "测试"}, false)
	fb2 := tfMustAccess(t, tt, ui.RoleButton, label)
	if fb2.Expanded || fb2.Bounds != fb.Bounds {
		t.Errorf("确认后漏斗 expanded=%v bounds=%+v（原 %+v）", fb2.Expanded, fb2.Bounds, fb.Bounds)
	}
	if tfBluePixels(tt.Image(), fb2.Bounds) == 0 {
		t.Error("有已应用筛选值时漏斗图标应主色高亮")
	}
	if tfBluePixels(tt.Image(), sorterRegion) == 0 {
		t.Error("筛选后已激活的排序箭头不应消失")
	}
}

// TestTableFilterPanelA11yAndFocusCycle：Tab 可达、Enter/Space 打开、自动进首项、
// 面板/复选框/重置/确定读屏属性、Esc 与外部点击关闭并回焦漏斗、再次点击漏斗关闭。
func TestTableFilterPanelA11yAndFocusCycle(t *testing.T) {
	rows := [][]string{{"研发", "A"}, {"产品", "B"}, {"测试", "C"}}
	cols := []ant.TableColumn{{Title: "部门", Filters: []ant.TableFilterItem{{Label: "研发", Value: "研发"}, {Label: "产品", Value: "产品"}, {Label: "测试", Value: "测试"}}}}
	tt := tfNewTester(func() { ant.Table(cols, rows) }, 560, 360)
	defer tt.Close()
	label := tfFilterLabel("部门")
	if err := tt.Focus(label); err != nil {
		t.Fatalf("漏斗应可聚焦: %v", err)
	}
	tt.Frame()
	if !tt.Focused(label) {
		t.Fatal("Tab/Focus 未把焦点给漏斗")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	popup := tfMustAccess(t, tt, ui.RolePopup, tfPopupTitle())
	if popup.Bounds.W <= 0 || popup.Bounds.H <= 0 {
		t.Fatalf("筛选面板未显示: %+v", popup.Bounds)
	}
	if err := tfMustAccess(t, tt, ui.RoleButton, label).Expanded; !err {
		t.Error("打开后漏斗 aria-expanded 未置位")
	}
	first := tfMustAccess(t, tt, ui.RoleCheckBox, "研发")
	if !first.Focused || !first.Focusable || first.Checked {
		t.Errorf("首项应为可聚焦未选中的复选框且自动获焦: %+v", first)
	}
	for _, name := range []string{"产品", "测试"} {
		a := tfMustAccess(t, tt, ui.RoleCheckBox, name)
		if a.Checked || !a.Focusable {
			t.Errorf("筛选项 %q 属性异常: %+v", name, a)
		}
	}
	reset := tfMustAccess(t, tt, ui.RoleButton, tfResetLabel())
	confirm := tfMustAccess(t, tt, ui.RoleButton, tfConfirmLabel())
	if !reset.Disabled {
		t.Error("草稿为空时重置按钮应禁用")
	}
	if confirm.Disabled || !confirm.Focusable {
		t.Errorf("确定按钮应可用且可聚焦: %+v", confirm)
	}
	// Esc：关闭、回焦漏斗、不改变结果。
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); ok {
		t.Error("Esc 后筛选面板应关闭")
	}
	if tfMustAccess(t, tt, ui.RoleButton, label).Expanded {
		t.Error("Esc 后漏斗 aria-expanded 应复位")
	}
	if !tt.Focused(label) {
		t.Error("Esc 关闭后焦点应回到漏斗")
	}
	// Space 再次打开；点击面板外空白处关闭并回焦漏斗。
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	tfMustAccess(t, tt, ui.RolePopup, tfPopupTitle())
	if tfFocusedName(tt) != "研发" {
		t.Errorf("Space 打开后首项未获焦: %q", tfFocusedName(tt))
	}
	tt.ClickAt(ui.Point{X: 8, Y: 8})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); ok {
		t.Error("点击外部后筛选面板应关闭")
	}
	if tt.Focused(label) != true {
		t.Error("点击外部关闭后焦点应回到漏斗")
	}
	// 点击漏斗打开、再次点击漏斗关闭（不触发排序之类）。
	if err := tt.Click(label); err != nil {
		t.Fatalf("点击漏斗打开失败: %v", err)
	}
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	tfMustAccess(t, tt, ui.RolePopup, tfPopupTitle())
	if err := tt.Click(label); err != nil {
		t.Fatalf("再次点击漏斗失败: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); ok {
		t.Error("再次点击漏斗后面板应关闭")
	}
}

// TestTableFilterDraftConfirmResetEscOutside：确认提交草稿、回调副本、当前页归 1；
// 重置只清草稿不应用；不变化不回调；取消（Esc/外部点击）丢弃草稿。
func TestTableFilterDraftConfirmResetEscOutside(t *testing.T) {
	rows := [][]string{{"研发", "张三"}, {"研发", "王五"}, {"研发", "孙八"}, {"产品", "李四"}, {"产品", "钱七"}, {"测试", "赵六"}}
	page := ui.NewSignal(1)
	var filterEvents []string
	var pageEvents []string
	var captured []string
	emptyNonNil := false
	calls := 0
	cols := []ant.TableColumn{{
		Title: "部门", ID: "dept",
		Filters: []ant.TableFilterItem{{Label: "研发", Value: "研发"}, {Label: "产品", Value: "产品"}, {Label: "测试", Value: "测试"}},
		OnFilterChange: func(id string, vals []string) {
			calls++
			if len(vals) == 0 {
				emptyNonNil = vals != nil
			}
			if calls == 1 {
				captured = append([]string(nil), vals...)
			}
			filterEvents = append(filterEvents, id+"|"+strings.Join(vals, ","))
			// 回调收到的必须是副本：调用方改写不会影响控件已应用值。
			if len(vals) > 0 {
				vals[0] = "MUTATED"
			}
			vals = append(vals, "JUNK")
			_ = vals
		},
	}, {Title: "姓名", Width: 120}}
	tt := tfNewTester(func() {
		ant.Table(cols, rows, ant.TablePageSize(2), ant.TableCurrent(page),
			ant.TableOnPageChange(func(p int) { pageEvents = append(pageEvents, fmt.Sprint(p)) }))
	}, 620, 400)
	defer tt.Close()
	label := tfFilterLabel("部门")
	// 先翻到第 2 页，确认筛选提交把当前页归 1。
	if err := tt.Click("2"); err != nil {
		t.Fatalf("翻到第 2 页失败: %v", err)
	}
	tt.Frame()
	if page.Peek() != 2 {
		t.Fatalf("翻页后 TableCurrent=%d，期望 2", page.Peek())
	}
	tfOpenFilter(t, tt, label)
	if err := tt.Click("研发"); err != nil {
		t.Fatalf("勾选研发失败: %v", err)
	}
	tt.Frame()
	tfClickConfirm(t, tt)
	tfHasRow(t, tt, []string{"张三", "王五"}, true)
	tfHasRow(t, tt, []string{"孙八", "李四", "钱七", "赵六"}, false)
	if calls != 1 || filterEvents[0] != "dept|研发" || !slices.Equal(captured, []string{"研发"}) {
		t.Errorf("首次确认回调不对: calls=%d events=%v captured=%v", calls, filterEvents, captured)
	}
	if page.Peek() != 1 || !slices.Equal(pageEvents, []string{"2"}) {
		t.Errorf("确认后页码=%d pageEvents=%v，期望归 1 且不触发 TableOnPageChange", page.Peek(), pageEvents)
	}
	if tfMustAccess(t, tt, ui.RoleButton, "2").Disabled {
		t.Error("过滤后仍有 2 页，页码 2 应可用")
	}
	// 重开：已应用值仍是干净的 研发（回调改写副本未污染内部状态）；直接确定不回调。
	tfOpenFilter(t, tt, label)
	cbs := func(name string) ui.AccessInfo { return tfMustAccess(t, tt, ui.RoleCheckBox, name) }
	if !cbs("研发").Checked || cbs("产品").Checked || cbs("测试").Checked {
		t.Error("重开后复选态与已应用值不一致")
	}
	tfClickConfirm(t, tt)
	if calls != 1 {
		t.Errorf("草稿未变化时确定不应回调，calls=%d", calls)
	}
	// 重置：清空草稿但不应用、不回调、面板保持打开。
	tfOpenFilter(t, tt, label)
	if err := tt.Click("研发"); err != nil {
		t.Fatalf("勾选研发失败: %v", err)
	}
	tt.Frame()
	if err := tt.Click("产品"); err != nil {
		t.Fatalf("勾选产品失败: %v", err)
	}
	tt.Frame()
	if err := tt.Click(tfResetLabel()); err != nil {
		t.Fatalf("点击重置失败: %v", err)
	}
	tt.Frame()
	if cbs("研发").Checked || cbs("产品").Checked || cbs("测试").Checked {
		t.Error("重置后草稿应全部取消勾选")
	}
	if !tfMustAccess(t, tt, ui.RoleButton, tfResetLabel()).Disabled {
		t.Error("重置后草稿为空，重置按钮应禁用")
	}
	if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); !ok {
		t.Error("重置不应关闭筛选面板")
	}
	if calls != 1 {
		t.Errorf("重置不应直接回调，calls=%d", calls)
	}
	tfHasRow(t, tt, []string{"张三", "王五"}, true)
	tfHasRow(t, tt, []string{"孙八", "李四", "钱七", "赵六"}, false)
	// 重置后的空草稿点确定才应用为清空；回调空切片非 nil。
	tfClickConfirm(t, tt)
	tfHasRow(t, tt, []string{"张三", "王五"}, true)
	if _, ok := tt.AccessByRole(ui.RoleButton, "3"); !ok {
		t.Error("清空筛选后应恢复 3 页分页（全部行已恢复）")
	}
	if calls != 2 || filterEvents[1] != "dept|" || !emptyNonNil {
		t.Errorf("重置后确认清除筛选异常: calls=%d events=%v emptyNonNil=%v", calls, filterEvents, emptyNonNil)
	}
	if page.Peek() != 1 || !slices.Equal(pageEvents, []string{"2"}) {
		t.Errorf("清空筛选后页码/事件异常: page=%d pageEvents=%v", page.Peek(), pageEvents)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "3"); !ok {
		t.Error("清空筛选后应恢复 3 页分页")
	}
	// 外部点击取消草稿：勾选产品后点击空白，不应用、不回调。
	tfOpenFilter(t, tt, label)
	tfClick(t, tt, "产品")
	tt.Frame()
	tt.ClickAt(ui.Point{X: 8, Y: 8})
	tt.Frame()
	if calls != 2 {
		t.Errorf("外部点击不应回调，calls=%d", calls)
	}
	tfHasRow(t, tt, []string{"张三", "王五"}, true)
	tfHasRow(t, tt, []string{"李四", "钱七"}, false)
	// 重开：草稿从已应用值（空）初始化，产品不应保持待确认勾选。
	tfOpenFilter(t, tt, label)
	if cbs("产品").Checked || cbs("研发").Checked {
		t.Error("外部点击取消后重开不应保留草稿")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	// 无变化直接确定不回调、关闭并回焦。
	tfOpenFilter(t, tt, label)
	tfClickConfirm(t, tt)
	if calls != 2 {
		t.Errorf("空草稿无变化确定不应回调，calls=%d", calls)
	}
	if !tt.Focused(label) {
		t.Error("确定关闭后焦点应回到漏斗")
	}
}

// TestTableFilterKeyboardNavigation：↑↓/Home/End 移动焦点，Space 与 Enter 都切换
// 复选项，Tab 进入重置/确定，Enter 激活确定并回焦；Space 在漏斗上开合。
func TestTableFilterKeyboardNavigation(t *testing.T) {
	rows := [][]string{{"研发", "甲"}, {"产品", "乙"}, {"测试", "丙"}}
	var events []string
	cols := []ant.TableColumn{{
		Title: "部门", ID: "dept",
		Filters:        []ant.TableFilterItem{{Label: "研发", Value: "研发"}, {Label: "产品", Value: "产品"}, {Label: "测试", Value: "测试"}},
		OnFilterChange: func(id string, vals []string) { events = append(events, id+"|"+strings.Join(vals, ",")) },
	}, {Title: "姓名", Width: 120}}
	tt := tfNewTester(func() { ant.Table(cols, rows) }, 560, 340)
	defer tt.Close()
	label := tfFilterLabel("部门")
	if err := tt.Focus(label); err != nil {
		t.Fatalf("漏斗应可聚焦: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if tfFocusedName(tt) != "研发" {
		t.Fatalf("Enter 打开后焦点应在首项，实际 %q", tfFocusedName(tt))
	}
	tt.Key(0, ui.KeyDown)
	if tfFocusedName(tt) != "产品" {
		t.Fatalf("↓ 后焦点应在产品，实际 %q", tfFocusedName(tt))
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if !tfMustAccess(t, tt, ui.RoleCheckBox, "产品").Checked {
		t.Error("Space 应切换产品为选中")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if tfMustAccess(t, tt, ui.RoleCheckBox, "产品").Checked {
		t.Error("Enter 应再次切换产品为未选中")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tfMustAccess(t, tt, ui.RoleCheckBox, "产品").Checked {
		t.Error("Enter 应切换产品为选中（第二次）")
	}
	tt.Key(0, ui.KeyUp)
	if tfFocusedName(tt) != "研发" {
		t.Errorf("↑ 后焦点应在研发，实际 %q", tfFocusedName(tt))
	}
	tt.Key(0, ui.KeyEnd)
	if tfFocusedName(tt) != "测试" {
		t.Errorf("End 后焦点应在最后一项，实际 %q", tfFocusedName(tt))
	}
	tt.Key(0, ui.KeyHome)
	if tfFocusedName(tt) != "研发" {
		t.Errorf("Home 后焦点应在首项，实际 %q", tfFocusedName(tt))
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	if tfFocusedName(tt) != "测试" {
		t.Fatalf("Tab 后焦点应在测试，实际 %q", tfFocusedName(tt))
	}
	tt.Key(0, ui.KeyTab)
	if tfFocusedName(tt) != tfResetLabel() {
		t.Fatalf("Tab 后焦点应在重置，实际 %q", tfFocusedName(tt))
	}
	tt.Key(0, ui.KeyTab)
	if tfFocusedName(tt) != tfConfirmLabel() {
		t.Fatalf("Tab 后焦点应在确定，实际 %q", tfFocusedName(tt))
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); ok {
		t.Error("Enter 激活确定后面板应关闭")
	}
	if !slices.Equal(events, []string{"dept|产品"}) {
		t.Errorf("键盘确认回调=%v，期望 [dept|产品]", events)
	}
	tfHasRow(t, tt, []string{"乙"}, true)
	tfHasRow(t, tt, []string{"甲", "丙"}, false)
	if !tt.Focused(label) {
		t.Error("键盘确认关闭后焦点应回到漏斗")
	}
	// Space 在漏斗上打开；重开时草稿从已应用[产品]初始化。
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); !ok {
		t.Fatal("Space 在漏斗上应打开筛选面板")
	}
	if tfFocusedName(tt) != "研发" || !tfMustAccess(t, tt, ui.RoleCheckBox, "产品").Checked {
		t.Errorf("Space 打开后首项焦点/已应用勾选异常: focus=%q", tfFocusedName(tt))
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); ok || !tt.Focused(label) {
		t.Error("Escape 应关闭面板并回焦漏斗")
	}
}

// TestTableFilterClosingKeepsExternalFocus：R10-01 回归。筛选面板因点击排序表头、
// 分页按钮、另一列漏斗而关闭，或焦点已 Tab 离开面板时，不得把焦点抢回漏斗；
// 只有焦点回到 0（外部空白）或仍在漏斗/面板链路时才补回漏斗。面板内选项点击、
// Esc/确定旧回焦路径保持不变。
func TestTableFilterClosingKeepsExternalFocus(t *testing.T) {
	rows := [][]string{
		{"研发", "北京", "张三"}, {"产品", "上海", "李四"}, {"测试", "北京", "王五"},
		{"研发", "上海", "赵六"}, {"产品", "北京", "钱七"}, {"测试", "上海", "孙八"},
	}
	cols := []ant.TableColumn{
		{
			Title: "部门", ID: "dept", Sortable: true, Width: 160,
			Filters: []ant.TableFilterItem{{Label: "研发", Value: "研发"}, {Label: "产品", Value: "产品"}, {Label: "测试", Value: "测试"}},
		},
		{
			Title: "城市", ID: "city", Width: 140,
			Filters: []ant.TableFilterItem{{Label: "北京", Value: "北京"}, {Label: "上海", Value: "上海"}},
		},
		{Title: "姓名", Width: 120},
	}
	deptLabel := tfFilterLabel("部门")
	cityLabel := tfFilterLabel("城市")
	newTable := func(t *testing.T) (*ui.Tester, *ui.Signal[int]) {
		t.Helper()
		page := ui.NewSignal(1)
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TablePageSize(2), ant.TableCurrent(page))
		}, 680, 420)
		t.Cleanup(tt.Close)
		return tt, page
	}
	popupClosed := func(t *testing.T, tt *ui.Tester, when string) {
		t.Helper()
		if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); ok {
			t.Errorf("%s：筛选面板应已关闭", when)
		}
	}

	t.Run("sorterHeaderKeepsFocusAndSorts", func(t *testing.T) {
		tt, _ := newTable(t)
		tfOpenFilter(t, tt, deptLabel)
		tfClick(t, tt, "部门")
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		popupClosed(t, tt, "点击排序表头后")
		sorter := tfMustAccess(t, tt, ui.RoleColumnHeader, "部门")
		if sorter.Sort != ui.SortAscending {
			t.Errorf("点击排序表头后 aria-sort=%v，期望升序", sorter.Sort)
		}
		if tfFocusedName(tt) != "部门" || !tt.Focused("部门") {
			t.Errorf("点击排序表头后焦点应留在排序表头，实际 %q", tfFocusedName(tt))
		}
		// 焦点没有被抢回漏斗：Space 应继续操作排序表头（切降序），而不是重开筛选。
		tt.Key(0, ui.KeySpace)
		tt.Frame()
		popupClosed(t, tt, "排序表头持有焦点按 Space 后")
		if got := tfMustAccess(t, tt, ui.RoleColumnHeader, "部门").Sort; got != ui.SortDescending {
			t.Errorf("排序表头上 Space 应切换为降序，实际 aria-sort=%v", got)
		}
		if tfFocusedName(tt) != "部门" {
			t.Errorf("键盘再次排序后焦点应仍在排序表头，实际 %q", tfFocusedName(tt))
		}
	})

	t.Run("pagerNextKeepsFocusAndPages", func(t *testing.T) {
		tt, page := newTable(t)
		next := tfNextPageLabel()
		tfOpenFilter(t, tt, deptLabel)
		tfClick(t, tt, next)
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		popupClosed(t, tt, "点击分页下一页后")
		if page.Peek() != 2 {
			t.Errorf("点击下一页后 current=%d，期望 2", page.Peek())
		}
		tfHasRow(t, tt, []string{"王五", "赵六"}, true)
		tfHasRow(t, tt, []string{"张三", "李四"}, false)
		if tfFocusedName(tt) != next || !tt.Focused(next) {
			t.Errorf("点击分页下一页后焦点应留在下一页按钮，实际 %q", tfFocusedName(tt))
		}
		// 面板关闭后的后续帧也不能再把焦点抢回漏斗。
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if tfFocusedName(tt) != next || !tt.Focused(next) {
			t.Errorf("分页刷新后焦点应仍在下一页按钮，实际 %q", tfFocusedName(tt))
		}
	})

	t.Run("pagerPageNumberKeepsFocus", func(t *testing.T) {
		tt, page := newTable(t)
		tfOpenFilter(t, tt, deptLabel)
		tfClick(t, tt, "2")
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		popupClosed(t, tt, "点击页码后")
		if page.Peek() != 2 {
			t.Errorf("点击页码 2 后 current=%d，期望 2", page.Peek())
		}
		if tfFocusedName(tt) != "2" || !tt.Focused("2") {
			t.Errorf("点击页码后焦点应留在分页按钮 2，实际 %q", tfFocusedName(tt))
		}
	})

	t.Run("outsideBlankRefocusesTrigger", func(t *testing.T) {
		tt, _ := newTable(t)
		tfOpenFilter(t, tt, deptLabel)
		tt.ClickAt(ui.Point{X: 8, Y: 8})
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		popupClosed(t, tt, "点击外部空白后")
		if tfFocusedName(tt) != deptLabel || !tt.Focused(deptLabel) {
			t.Errorf("点击外部空白关闭后焦点应回到漏斗，实际 %q", tfFocusedName(tt))
		}
	})

	t.Run("otherFilterPanelKeepsItsOwnFocus", func(t *testing.T) {
		tt, _ := newTable(t)
		tfOpenFilter(t, tt, deptLabel)
		tfClick(t, tt, cityLabel)
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); !ok {
			t.Error("点击另一列漏斗后第二列筛选面板应打开")
		}
		if tfFocusedName(tt) != "北京" || !tt.Focused("北京") {
			t.Errorf("点击另一列漏斗后焦点应在第二面板首项，实际 %q", tfFocusedName(tt))
		}
		if tt.Focused(deptLabel) {
			t.Error("第一列漏斗不应抢走第二面板首项焦点")
		}
		// 再关闭第二面板（空白）：回焦的是第二列漏斗，而不是第一列。
		tt.ClickAt(ui.Point{X: 8, Y: 8})
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		popupClosed(t, tt, "点击外部空白关闭第二面板后")
		if tfFocusedName(tt) != cityLabel || !tt.Focused(cityLabel) {
			t.Errorf("第二面板空白关闭后应回焦第二列漏斗，实际 %q", tfFocusedName(tt))
		}
	})

	t.Run("panelOptionClickStaysInPanel", func(t *testing.T) {
		tt, _ := newTable(t)
		tfOpenFilter(t, tt, deptLabel)
		tfClick(t, tt, "研发")
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); !ok {
			t.Error("点击面板内选项不应关闭面板")
		}
		if !tfMustAccess(t, tt, ui.RoleCheckBox, "研发").Checked {
			t.Error("点击面板内选项应切换勾选")
		}
		if tfFocusedName(tt) != "研发" || !tt.Focused("研发") {
			t.Errorf("点击面板内选项后焦点应在该选项，实际 %q", tfFocusedName(tt))
		}
	})

	t.Run("tabOutThenEscapeKeepsExternalFocus", func(t *testing.T) {
		tt, _ := newTable(t)
		tfOpenFilter(t, tt, deptLabel)
		reached := false
		for i := 0; i < 8; i++ {
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			if tfFocusedName(tt) == cityLabel {
				reached = true
				break
			}
		}
		if !reached {
			t.Fatalf("Tab 未离开面板到第二列漏斗，实际焦点 %q", tfFocusedName(tt))
		}
		if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); !ok {
			t.Fatal("焦点 Tab 离开面板时面板应保持打开")
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		popupClosed(t, tt, "焦点在面板外按 Esc 后")
		if tfFocusedName(tt) != cityLabel || !tt.Focused(cityLabel) {
			t.Errorf("焦点在面板外时 Esc 关闭不应把焦点抢回第一列漏斗，实际 %q", tfFocusedName(tt))
		}
	})

	t.Run("escapeAndConfirmStillReturnToTrigger", func(t *testing.T) {
		tt, _ := newTable(t)
		// Esc 关闭：回焦漏斗。
		tfOpenFilter(t, tt, deptLabel)
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		popupClosed(t, tt, "Esc 关闭后")
		if tfFocusedName(tt) != deptLabel || !tt.Focused(deptLabel) {
			t.Errorf("Esc 关闭后焦点应回到漏斗，实际 %q", tfFocusedName(tt))
		}
		// 点击确定关闭：回焦漏斗。
		tfOpenFilter(t, tt, deptLabel)
		tfClickConfirm(t, tt)
		popupClosed(t, tt, "点击确定关闭后")
		if tfFocusedName(tt) != deptLabel || !tt.Focused(deptLabel) {
			t.Errorf("确定关闭后焦点应回到漏斗，实际 %q", tfFocusedName(tt))
		}
	})
}

// TestTableFilterMultiSelectORColumnsAND：同列多值 OR、多列 AND、回调按 Filters
// 顺序规范化、空 ID 列用 Title 作为 columnID。
func TestTableFilterMultiSelectORColumnsAND(t *testing.T) {
	rows := [][]string{
		{"研发", "北京", "A"}, {"研发", "上海", "B"}, {"产品", "北京", "C"},
		{"产品", "上海", "D"}, {"测试", "北京", "E"}, {"测试", "上海", "F"},
	}
	var events []string
	cols := []ant.TableColumn{
		{Title: "部门", ID: "dept", Filters: []ant.TableFilterItem{{Label: "研发", Value: "研发"}, {Label: "产品", Value: "产品"}, {Label: "测试", Value: "测试"}},
			OnFilterChange: func(id string, vals []string) { events = append(events, id+"|"+strings.Join(vals, ",")) }},
		{Title: "城市", Filters: []ant.TableFilterItem{{Label: "北京", Value: "北京"}, {Label: "上海", Value: "上海"}},
			OnFilterChange: func(id string, vals []string) { events = append(events, id+"|"+strings.Join(vals, ",")) }},
		{Title: "标记", Width: 90},
	}
	tt := tfNewTester(func() { ant.Table(cols, rows) }, 640, 360)
	defer tt.Close()
	label := tfFilterLabel("部门")
	tfOpenFilter(t, tt, label)
	// 先点产品、再点研发：回调 values 仍按 Filters 声明顺序（研发 在 产品 前）。
	tfClick(t, tt, "产品")
	tt.Frame()
	tfClick(t, tt, "研发")
	tt.Frame()
	tfClickConfirm(t, tt)
	tfHasRow(t, tt, []string{"A", "B", "C", "D"}, true)
	tfHasRow(t, tt, []string{"E", "F"}, false)
	if len(events) != 1 || events[0] != "dept|研发,产品" {
		t.Errorf("同列 OR 回调=%v，期望 [dept|研发,产品]", events)
	}
	// 第二列城市=北京，与部门 AND。
	tfOpenFilter(t, tt, tfFilterLabel("城市"))
	tfClick(t, tt, "北京")
	tt.Frame()
	tfClickConfirm(t, tt)
	tfHasRow(t, tt, []string{"A", "C"}, true)
	tfHasRow(t, tt, []string{"B", "D", "E", "F"}, false)
	if len(events) != 2 || events[1] != "城市|北京" {
		t.Errorf("多列 AND 回调=%v，期望第二列 columnID 回退到 Title 且 values=[北京]", events)
	}
	// 放开 OR 中的产品：只剩 研发 AND 北京 -> A。
	tfOpenFilter(t, tt, label)
	tfClick(t, tt, "产品")
	tt.Frame()
	tfClickConfirm(t, tt)
	tfHasRow(t, tt, []string{"A"}, true)
	tfHasRow(t, tt, []string{"B", "C", "D"}, false)
	if len(events) != 3 || events[2] != "dept|研发" {
		t.Errorf("取消一个 OR 值后回调=%v，期望 [dept|研发]", events)
	}
	// 标记列无筛选：没有漏斗。
	if _, ok := tt.AccessByRole(ui.RoleButton, tfFilterLabel("标记")); ok {
		t.Error("无筛选项的列不应出现漏斗")
	}
}

// TestTableFilterDefaultOnFilterAndCustomRow：nil OnFilter 默认按该列原始单元格
// 精确比较（缺列按空串）；自定义 OnFilter 收到原始行切片（同一底层数据）并可
// 实现包含等规则；未勾选的未知值不参与。
func TestTableFilterDefaultOnFilterAndCustomRow(t *testing.T) {
	t.Run("defaultExactAndMissingCell", func(t *testing.T) {
		rows := [][]string{{"R1", "x"}, {"R2", "y"}, {"R1"}}
		cols := []ant.TableColumn{
			{Title: "编码", Filters: []ant.TableFilterItem{{Label: "R1", Value: "R1"}, {Label: "R2", Value: "R2"}}},
			{Title: "标记", Filters: []ant.TableFilterItem{{Label: "x", Value: "x"}, {Label: "y", Value: "y"}}},
		}
		tt := tfNewTester(func() { ant.Table(cols, rows) }, 520, 320)
		defer tt.Close()
		tfOpenFilter(t, tt, tfFilterLabel("编码"))
		tfClick(t, tt, "R1")
		tt.Frame()
		tfClickConfirm(t, tt)
		if got := strings.Count(strings.Join(tt.Texts(), "\n"), "R1"); got != 2 {
			t.Errorf("默认精确筛选 R1 后应保留两行 R1，实际出现 %d 次；texts=%v", got, tt.Texts())
		}
		tfOpenFilter(t, tt, tfFilterLabel("标记"))
		tfClick(t, tt, "x")
		tt.Frame()
		tfClickConfirm(t, tt)
		if got := strings.Count(strings.Join(tt.Texts(), "\n"), "R1"); got != 1 {
			t.Errorf("缺列行不应匹配标记 x（按空串比较），R1 应只剩 1 次，实际 %d；texts=%v", got, tt.Texts())
		}
		if tt.HasExactText("R2") {
			t.Error("R2 不应匹配标记 x")
		}
	})
	t.Run("customOnFilterGetsOriginalRows", func(t *testing.T) {
		rows := [][]string{{"A", "foo bar", "R1"}, {"B", "baz", "R2"}, {"C", "bar", "R3"}, {"D", "foo", "R4"}}
		var events []string
		seen := map[int]bool{}
		badRow := 0
		cols := []ant.TableColumn{{
			Title:   "标签", // ID 留空：columnID 回退到 Title
			Filters: []ant.TableFilterItem{{Label: "含 foo", Value: "foo"}, {Label: "含 bar", Value: "bar"}},
			OnFilter: func(value string, row []string) bool {
				idx := -1
				for i := range rows {
					if len(rows[i]) > 0 && len(row) > 0 && &rows[i][0] == &row[0] {
						idx = i
						if !slices.Equal(row, rows[i]) {
							badRow++
						}
					}
				}
				if idx < 0 {
					badRow++
				} else {
					seen[idx] = true
				}
				return strings.Contains(row[1], value)
			},
			OnFilterChange: func(id string, vals []string) { events = append(events, id+"|"+strings.Join(vals, ",")) },
		}, {Title: "值", Width: 120}, {Title: "行", Width: 80}}
		tt := tfNewTester(func() { ant.Table(cols, rows) }, 620, 320)
		defer tt.Close()
		tfOpenFilter(t, tt, tfFilterLabel("标签"))
		tfClick(t, tt, "含 foo")
		tt.Frame()
		tfClickConfirm(t, tt)
		tfHasRow(t, tt, []string{"R1", "R4"}, true)
		tfHasRow(t, tt, []string{"R2", "R3"}, false)
		if badRow != 0 {
			t.Errorf("OnFilter 收到的 row 不是原始行切片/内容，bad=%d", badRow)
		}
		for i := range rows {
			if !seen[i] {
				t.Errorf("OnFilter 未按原始行下标 %d 调用", i)
			}
		}
		// 再勾选含 bar：列内 OR 得含 foo 或 bar -> R1,R3,R4。
		tfOpenFilter(t, tt, tfFilterLabel("标签"))
		tfClick(t, tt, "含 bar")
		tt.Frame()
		tfClickConfirm(t, tt)
		tfHasRow(t, tt, []string{"R1", "R3", "R4"}, true)
		tfHasRow(t, tt, []string{"R2"}, false)
		if !slices.Equal(events, []string{"标签|foo", "标签|foo,bar"}) {
			t.Errorf("自定义筛选回调=%v", events)
		}
		if badRow != 0 {
			t.Errorf("多次筛选后 OnFilter 原始行参数异常，bad=%d", badRow)
		}
	})
}

// TestTableFilterSortBeforePagePipeline：filter → sort → paginate；确认筛选归 1；
// 排序在过滤后的全量结果上进行；分页总数/页码按钮随筛选更新；清空恢复。
func TestTableFilterSortBeforePagePipeline(t *testing.T) {
	rows := [][]string{
		{"研发", "7", "R7"}, {"产品", "1", "R1"}, {"研发", "6", "R6"},
		{"测试", "2", "R2"}, {"研发", "5", "R5"}, {"产品", "3", "R3"},
		{"测试", "4", "R4"},
	}
	page := ui.NewSignal(1)
	var filterEvents, pageEvents []string
	cols := []ant.TableColumn{
		{Title: "部门", ID: "dept", Filters: []ant.TableFilterItem{{Label: "研发", Value: "研发"}, {Label: "产品", Value: "产品"}, {Label: "测试", Value: "测试"}},
			OnFilterChange: func(id string, vals []string) { filterEvents = append(filterEvents, id+"|"+strings.Join(vals, ",")) }},
		{Title: "编号", ID: "num", Sortable: true, Width: 100},
		{Title: "行", Width: 80},
	}
	tt := tfNewTester(func() {
		ant.Table(cols, rows, ant.TablePageSize(2), ant.TableCurrent(page),
			ant.TableOnPageChange(func(p int) { pageEvents = append(pageEvents, fmt.Sprint(p)) }))
	}, 760, 420)
	defer tt.Close()
	for _, p := range []string{"1", "2", "3", "4"} {
		if _, ok := tt.AccessByRole(ui.RoleButton, p); !ok {
			t.Fatalf("初始应有页码 %s", p)
		}
	}
	if err := tt.Click("编号"); err != nil {
		t.Fatalf("点击编号表头排序失败: %v", err)
	}
	tt.Frame()
	r1, _ := tt.Find("R1")
	r2, _ := tt.Find("R2")
	if !(r1.Y < r2.Y) {
		t.Fatalf("升序第一页应显示 R1,R2；R1.y=%v R2.y=%v", r1.Y, r2.Y)
	}
	if err := tt.Click("3"); err != nil {
		t.Fatalf("翻到第 3 页失败: %v", err)
	}
	tt.Frame()
	if page.Peek() != 3 {
		t.Fatalf("点击页码后 current=%d，期望 3", page.Peek())
	}
	tt.Frame()
	tfHasRow(t, tt, []string{"R5", "R6"}, true)
	tfHasRow(t, tt, []string{"R7", "R1", "R2"}, false)
	// 过滤部门=研发：命中 7,6,5，升序 5,6,7；当前页归 1，共 2 页。
	tfOpenFilter(t, tt, tfFilterLabel("部门"))
	tfClick(t, tt, "研发")
	tt.Frame()
	tfClickConfirm(t, tt)
	if page.Peek() != 1 {
		t.Errorf("确认筛选后当前页=%d，期望归 1", page.Peek())
	}
	if len(filterEvents) != 1 || filterEvents[0] != "dept|研发" {
		t.Errorf("筛选回调=%v", filterEvents)
	}
	if len(pageEvents) != 1 || pageEvents[0] != "3" {
		t.Errorf("筛选归页不应调用 TableOnPageChange；pageEvents=%v", pageEvents)
	}
	tfHasRow(t, tt, []string{"R5", "R6"}, true)
	tfHasRow(t, tt, []string{"R7", "R1", "R2", "R3", "R4"}, false)
	r5, _ := tt.Find("R5")
	r6, _ := tt.Find("R6")
	if !(r5.Y < r6.Y) {
		t.Error("过滤后升序应先 R5 再 R6")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "2"); !ok {
		t.Error("3 条命中每页 2 应有页码 2")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "3"); ok {
		t.Error("过滤后只应有 2 页，不应保留旧页码 3")
	}
	// 第 2 页：只剩 R7。
	if err := tt.Click("2"); err != nil {
		t.Fatalf("点击过滤后的页码 2 失败: %v", err)
	}
	tt.Frame()
	tfHasRow(t, tt, []string{"R7"}, true)
	if len(pageEvents) != 2 || pageEvents[1] != "2" {
		t.Errorf("过滤后翻页 pageEvents=%v", pageEvents)
	}
	// 再点编号：降序在过滤后的全量 7,6,5 上排序；排序不重置当前页。
	if err := tt.Click("编号"); err != nil {
		t.Fatalf("切换降序失败: %v", err)
	}
	tt.Frame()
	if page.Peek() != 2 {
		t.Errorf("排序不应改写当前页，page=%d", page.Peek())
	}
	tfHasRow(t, tt, []string{"R5"}, true) // 降序第 2 页：7,6 / 5
	tfHasRow(t, tt, []string{"R6", "R7"}, false)
	// 清空筛选：当前页 2 -> 归 1；全部 7 行降序 7,6,5,4,3,2,1，共 4 页。
	tfOpenFilter(t, tt, tfFilterLabel("部门"))
	tfClick(t, tt, tfResetLabel())
	tt.Frame()
	tfClickConfirm(t, tt)
	if page.Peek() != 1 {
		t.Errorf("清空筛选后当前页=%d，期望 1", page.Peek())
	}
	if len(filterEvents) != 2 || filterEvents[1] != "dept|" {
		t.Errorf("清空筛选回调=%v", filterEvents)
	}
	if len(pageEvents) != 2 {
		t.Errorf("清空筛选归页不应触发 TableOnPageChange；pageEvents=%v", pageEvents)
	}
	for _, p := range []string{"1", "2", "3", "4"} {
		if _, ok := tt.AccessByRole(ui.RoleButton, p); !ok {
			t.Errorf("清空筛选后应恢复页码 %s", p)
		}
	}
	tfHasRow(t, tt, []string{"R7", "R6"}, true)
	tfHasRow(t, tt, []string{"R5", "R4", "R3", "R2", "R1"}, false)
	r7, _ := tt.Find("R7")
	r6, _ = tt.Find("R6")
	if !(r7.Y < r6.Y) {
		t.Error("清空筛选后应保持降序（排序态不随筛选丢失）")
	}
}

// TestTableFilterControlledValues：FilteredValues 受控初值、外部 Set 响应式刷新、
// 面板选中态来自受控值、确认经 OnFilterChange 更新应用信号；外部 Set 分页超界
// 只读钳制不改写 TableCurrent。
func TestTableFilterControlledValues(t *testing.T) {
	newControlled := func(t *testing.T, page *ui.Signal[int], calls *[]string) ([]ant.TableColumn, [][]string, *ui.Signal[[]string]) {
		t.Helper()
		rows := [][]string{{"研发", "A"}, {"研发", "B"}, {"产品", "C"}, {"产品", "D"}, {"测试", "E"}}
		fv := ui.NewSignalFunc([]string{"研发"}, slices.Equal)
		cols := []ant.TableColumn{{
			Title: "部门", ID: "dept",
			Filters:        []ant.TableFilterItem{{Label: "研发", Value: "研发"}, {Label: "产品", Value: "产品"}, {Label: "测试", Value: "测试"}},
			FilteredValues: func() []string { return fv.Get() },
			OnFilterChange: func(id string, vals []string) {
				if calls != nil {
					*calls = append(*calls, id+"|"+strings.Join(vals, ","))
				}
				fv.Set(vals)
			},
		}, {Title: "标记", Width: 100}}
		return cols, rows, fv
	}
	t.Run("reactive", func(t *testing.T) {
		page := ui.NewSignal(2)
		var calls []string
		cols, rows, fv := newControlled(t, page, &calls)
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TablePageSize(1), ant.TableCurrent(page))
		}, 560, 360)
		defer tt.Close()
		// 受控初值：[研发] 命中 A,B，每页 1 -> 第 2 页显示 B（A 不在本页）。
		tfHasRow(t, tt, []string{"B"}, true)
		tfHasRow(t, tt, []string{"A", "C", "D", "E"}, false)
		if len(calls) != 0 {
			t.Errorf("受控初值不应触发 OnFilterChange: %v", calls)
		}
		label := tfFilterLabel("部门")
		tfOpenFilter(t, tt, label)
		if !tfMustAccess(t, tt, ui.RoleCheckBox, "研发").Checked {
			t.Error("受控初值 [研发] 应在面板勾选")
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		// 外部 Set 产品：信号驱动行区/分页/激活态刷新，不调用 OnFilterChange。
		fv.Set([]string{"产品"})
		tt.Frame()
		tfHasRow(t, tt, []string{"D"}, true) // 产品 C,D 的第 2 页
		tfHasRow(t, tt, []string{"C", "A", "B", "E"}, false)
		if len(calls) != 0 {
			t.Errorf("外部 Set 不应触发 OnFilterChange: %v", calls)
		}
		tfOpenFilter(t, tt, label)
		if !tfMustAccess(t, tt, ui.RoleCheckBox, "产品").Checked || tfMustAccess(t, tt, ui.RoleCheckBox, "研发").Checked {
			t.Error("外部 Set 后重开面板勾选态未跟随 FilteredValues")
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		// 外部 Set 空：恢复全部 5 行 -> 5 页；第 2 页是 B。
		fv.Set([]string{})
		tt.Frame()
		tfHasRow(t, tt, []string{"B"}, true)
		if _, ok := tt.AccessByRole(ui.RoleButton, "5"); !ok {
			t.Error("外部清空受控值后应恢复 5 页分页")
		}
		if len(calls) != 0 {
			t.Errorf("外部清空不应触发 OnFilterChange: %v", calls)
		}
		// 面板打开期间外部 Set：勾选态同步到新的受控值（内部草稿随之重置）。
		tfOpenFilter(t, tt, label)
		fv.Set([]string{"产品"})
		tt.Frame()
		if !tfMustAccess(t, tt, ui.RoleCheckBox, "产品").Checked || tfMustAccess(t, tt, ui.RoleCheckBox, "研发").Checked {
			t.Error("面板打开期间外部 Set 后勾选态未同步到 FilteredValues")
		}
		fv.Set([]string{})
		tt.Frame()
		for _, name := range []string{"研发", "产品", "测试"} {
			if tfMustAccess(t, tt, ui.RoleCheckBox, name).Checked {
				t.Errorf("面板打开期间外部清空后 %q 仍被勾选", name)
			}
		}
		if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); !ok {
			t.Error("外部 Set 不应关闭已打开的筛选面板")
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		// 受控确认：勾选测试，确定 -> OnFilterChange -> 应用更新 fv -> 行区只剩 E、页码归 1。
		tfOpenFilter(t, tt, label)
		for _, name := range []string{"研发", "产品", "测试"} {
			if tfMustAccess(t, tt, ui.RoleCheckBox, name).Checked {
				t.Errorf("外部清空后 %q 不应勾选", name)
			}
		}
		tfClick(t, tt, "测试")
		tt.Frame()
		tfClickConfirm(t, tt)
		if !slices.Equal(calls, []string{"dept|测试"}) {
			t.Errorf("受控确认回调=%v，期望 [dept|测试]", calls)
		}
		if !slices.Equal(fv.Peek(), []string{"测试"}) {
			t.Errorf("应用回调更新后的受控值=%v", fv.Peek())
		}
		if page.Peek() != 1 {
			t.Errorf("受控确认后当前页=%d，期望 1", page.Peek())
		}
		tfHasRow(t, tt, []string{"E"}, true)
		tfHasRow(t, tt, []string{"A", "B", "C", "D"}, false)
	})
	t.Run("externalSetClampsReadOnly", func(t *testing.T) {
		page := ui.NewSignal(3)
		cols, rows, fv := newControlled(t, page, nil)
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TablePageSize(1), ant.TableCurrent(page))
		}, 560, 360)
		defer tt.Close()
		// 研发只有 2 行 -> 2 页；current=3 超界显示末页 B，但不写回信号。
		tfHasRow(t, tt, []string{"B"}, true)
		tfHasRow(t, tt, []string{"A"}, false)
		if page.Peek() != 3 {
			t.Errorf("超界页码被写回为 %d，期望保持 3（只读钳制）", page.Peek())
		}
		// 产品 2 行 -> 仍是 2 页；current=3 继续钳到末页 D。
		fv.Set([]string{"产品"})
		tt.Frame()
		tfHasRow(t, tt, []string{"D"}, true)
		if page.Peek() != 3 {
			t.Errorf("外部 Set 后超界页码被写回为 %d，期望保持 3", page.Peek())
		}
		// 研发+产品 4 行 -> 4 页；current=3 合法，显示 C。
		fv.Set([]string{"研发", "产品"})
		tt.Frame()
		tfHasRow(t, tt, []string{"C"}, true)
		tfHasRow(t, tt, []string{"D"}, false)
		// 只剩测试 1 行 -> 1 页；current=3 钳到 E。
		fv.Set([]string{"测试"})
		tt.Frame()
		tfHasRow(t, tt, []string{"E"}, true)
		if page.Peek() != 3 {
			t.Errorf("外部 Set 缩窄结果后页码被写回为 %d，期望仍为 3", page.Peek())
		}
	})
}

// TestTableFilterTreeSubtreeAndRootPagination：TableExpandable 下过滤逐层求值，
// 父行失败则整个子树丢弃（即使子孙自身命中）；分页按过滤后的顶层行计；展开/
// 收起和清空筛选仍正常。
func TestTableFilterTreeSubtreeAndRootPagination(t *testing.T) {
	rows := [][]string{
		{"src", "研发"}, {"main.go", "研发"}, {"ant.go", "测试"},
		{"docs", "产品"}, {"README.md", "研发"}, {"assets", "测试"},
	}
	children := func(row int) []int {
		switch row {
		case 0:
			return []int{1, 2}
		case 3:
			return []int{4}
		}
		return nil
	}
	expanded := ui.NewSet(0, 3)
	page := ui.NewSignal(1)
	cols := []ant.TableColumn{
		{Title: "名称", Width: 180},
		{Title: "部门", ID: "dept", Filters: []ant.TableFilterItem{{Label: "研发", Value: "研发"}, {Label: "产品", Value: "产品"}, {Label: "测试", Value: "测试"}}},
	}
	tt := tfNewTester(func() {
		ant.Table(cols, rows, ant.TableExpandable(children, expanded), ant.TablePageSize(2), ant.TableCurrent(page))
	}, 720, 460)
	defer tt.Close()
	if _, ok := tt.AccessByRole(ui.RoleButton, "2"); !ok {
		t.Fatal("3 个顶层行每页 2 条应有 2 页")
	}
	// 部门=研发：命中 src(0),main.go(1),README.md(4)；README 的父行 docs(3)
	// 不命中，整个 docs 子树丢弃；ant.go 自身不命中。只剩 src 与 main.go。
	tfOpenFilter(t, tt, tfFilterLabel("部门"))
	tfClick(t, tt, "研发")
	tt.Frame()
	tfClickConfirm(t, tt)
	tfHasRow(t, tt, []string{"src", "main.go"}, true)
	tfHasRow(t, tt, []string{"ant.go", "docs", "README.md", "assets"}, false)
	if _, ok := tt.AccessByRole(ui.RoleButton, "2"); ok {
		t.Error("过滤后只剩 1 个顶层行，不应再显示第 2 页")
	}
	if page.Peek() != 1 {
		t.Errorf("过滤后当前页=%d，期望 1", page.Peek())
	}
	// 收起/展开仍生效。
	if err := tt.Click(ant.DefaultLocale().TableCollapse); err != nil {
		t.Fatalf("点击收起行失败: %v", err)
	}
	tt.Frame()
	tfHasRow(t, tt, []string{"main.go"}, false)
	tfHasRow(t, tt, []string{"src"}, true)
	if err := tt.Click(ant.DefaultLocale().TableExpand); err != nil {
		t.Fatalf("点击展开行失败: %v", err)
	}
	tt.Frame()
	tfHasRow(t, tt, []string{"main.go"}, true)
	// 换成部门=测试：命中 ant.go(2) 与 assets(5)；ant.go 的父行 src(0) 不命中
	// 被丢弃，只剩顶层 assets。
	tfOpenFilter(t, tt, tfFilterLabel("部门"))
	tfClick(t, tt, "研发")
	tt.Frame()
	tfClick(t, tt, "测试")
	tt.Frame()
	tfClickConfirm(t, tt)
	tfHasRow(t, tt, []string{"assets"}, true)
	tfHasRow(t, tt, []string{"src", "main.go", "ant.go", "docs", "README.md"}, false)
	// 清空筛选：恢复 3 个顶层行/2 页，src 的展开态保留，main.go/ant.go 重新可见。
	tfOpenFilter(t, tt, tfFilterLabel("部门"))
	tfClick(t, tt, tfResetLabel())
	tt.Frame()
	tfClickConfirm(t, tt)
	tfHasRow(t, tt, []string{"src", "main.go", "ant.go", "docs", "README.md"}, true)
	tfHasRow(t, tt, []string{"assets"}, false) // 第 2 页
	if _, ok := tt.AccessByRole(ui.RoleButton, "2"); !ok {
		t.Error("清空筛选后应恢复 2 页")
	}
	if err := tt.Click("2"); err != nil {
		t.Fatalf("点击第 2 页失败: %v", err)
	}
	tt.Frame()
	tfHasRow(t, tt, []string{"assets"}, true)
}

// TestTableFilterSelectionAndCustomRender：筛选后行选择（按原始行下标）与表头全选
// 只作用于命中行；TableRender 自绘内容继续使用原始 rows 数据。
func TestTableFilterSelectionAndCustomRender(t *testing.T) {
	rows := [][]string{{"研发", "张三", "R0"}, {"产品", "李四", "R1"}, {"研发", "王五", "R2"}, {"测试", "赵六", "R3"}}
	sel := ui.NewSet[int]()
	cols := []ant.TableColumn{
		{Title: "部门", ID: "dept", Filters: []ant.TableFilterItem{{Label: "研发", Value: "研发"}, {Label: "产品", Value: "产品"}, {Label: "测试", Value: "测试"}}},
		{Title: "姓名", Width: 100},
		{Title: "备注"},
	}
	tt := tfNewTester(func() {
		ant.Table(cols, rows, ant.TableSelection(sel), ant.TableRender(func(row, col int) ui.Element {
			if col == 2 {
				return ui.Text("备注:" + rows[row][col])
			}
			return ui.Text(rows[row][col])
		}))
	}, 700, 360)
	defer tt.Close()
	tfOpenFilter(t, tt, tfFilterLabel("部门"))
	tfClick(t, tt, "研发")
	tt.Frame()
	tfClickConfirm(t, tt)
	tfHasRow(t, tt, []string{"张三", "王五", "备注:R0", "备注:R2"}, true)
	tfHasRow(t, tt, []string{"李四", "赵六", "备注:R1", "备注:R3"}, false)
	// 点击命中行：按原始行下标 0 选中。
	if err := tt.Click("张三"); err != nil {
		t.Fatalf("点击张三行失败: %v", err)
	}
	tt.Frame()
	if sel.Len() != 1 || !sel.Has(0) || sel.Has(1) {
		t.Errorf("筛选后点击行选中集异常: len=%d has0=%v has1=%v", sel.Len(), sel.Has(0), sel.Has(1))
	}
	sel.Clear()
	tt.Frame()
	// 表头全选只选命中的原始行 0 与 2，过滤掉的行 1/3 不选。
	if err := tt.Click(ant.DefaultLocale().SelectAll); err != nil {
		t.Fatalf("点击表头全选失败: %v", err)
	}
	tt.Frame()
	if sel.Len() != 2 || !sel.Has(0) || !sel.Has(2) || sel.Has(1) || sel.Has(3) {
		t.Errorf("筛选后全选应只选命中行 0,2，实际 len=%d", sel.Len())
	}
	if !tfMustAccess(t, tt, ui.RoleCheckBox, ant.DefaultLocale().SelectAll).Checked {
		t.Error("命中行全选后表头全选框应为选中")
	}
	if err := tt.Click(ant.DefaultLocale().SelectAll); err != nil {
		t.Fatalf("再次点击全选失败: %v", err)
	}
	tt.Frame()
	if sel.Len() != 0 {
		t.Errorf("再次点击全选应清空，实际 len=%d", sel.Len())
	}
}

// TestTableFilterEmptyStateAndPager：无命中行时显示空态、隐藏分页；清空筛选恢复。
func TestTableFilterEmptyStateAndPager(t *testing.T) {
	rows := [][]string{{"研发", "甲"}, {"产品", "乙"}, {"测试", "丙"}}
	cols := []ant.TableColumn{{
		Title: "部门", ID: "dept",
		Filters: []ant.TableFilterItem{{Label: "研发", Value: "研发"}, {Label: "空", Value: "__none__"}},
	}, {Title: "姓名", Width: 100}}
	tt := tfNewTester(func() {
		ant.Table(cols, rows, ant.TablePageSize(2), ant.TableEmpty("没有匹配的记录"))
	}, 560, 360)
	defer tt.Close()
	if _, ok := tt.AccessByRole(ui.RoleButton, "2"); !ok {
		t.Fatal("初始 3 行每页 2 应有页码 2")
	}
	tfOpenFilter(t, tt, tfFilterLabel("部门"))
	tfClick(t, tt, "空")
	tt.Frame()
	tfClickConfirm(t, tt)
	if !tt.HasExactText("没有匹配的记录") {
		t.Errorf("无命中行时应显示 TableEmpty 空态；texts=%v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "1"); ok {
		t.Error("无命中行时应隐藏分页，不应有页码 1")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "2"); ok {
		t.Error("无命中行时应隐藏分页，不应有页码 2")
	}
	if _, ok := tt.Find("部门"); !ok {
		t.Error("空态下表头仍应显示")
	}
	// 重置 + 确定清空筛选：空态消失、行与分页恢复。
	tfOpenFilter(t, tt, tfFilterLabel("部门"))
	tfClick(t, tt, tfResetLabel())
	tt.Frame()
	tfClickConfirm(t, tt)
	if tt.HasExactText("没有匹配的记录") {
		t.Errorf("清空筛选后空态应消失；texts=%v", tt.Texts())
	}
	tfHasRow(t, tt, []string{"甲", "乙"}, true)
	if _, ok := tt.AccessByRole(ui.RoleButton, "2"); !ok {
		t.Error("清空筛选后应恢复页码 2")
	}
}

// TestTableFilterNarrowWindowAndListScroll：窄窗里面板被限制在窗口内并贴边；
// 选项列表内部滚动可用，点击滚动后的末项能正常筛选；长选项文案也不会撑出窗口。
func TestTableFilterNarrowWindowAndListScroll(t *testing.T) {
	var items []ant.TableFilterItem
	for i := 0; i < 12; i++ {
		items = append(items, ant.TableFilterItem{Label: fmt.Sprintf("选项-%02d", i+1), Value: fmt.Sprintf("v%02d", i+1)})
	}
	rows := [][]string{{"甲", "A"}, {"乙", "B"}, {"丙", "C"}}
	cols := []ant.TableColumn{
		{Title: "名称", Width: 100},
		{Title: "分类", Width: 150, Filters: items},
	}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(style.Width(style.Fill), style.Padding(16)).Children(func() {
			ant.Table(cols, rows)
		})
	}, 320, 460)
	tt.SetLocale("zh-Hans")
	defer tt.Close()
	tt.Frame()
	label := tfFilterLabel("分类")
	btn := tfOpenFilter(t, tt, label)
	popup := tfMustAccess(t, tt, ui.RolePopup, tfPopupTitle())
	tfWithin(t, popup.Bounds, 320, 460, "窄窗筛选面板")
	if d := tfAbs((popup.Bounds.X + popup.Bounds.W) - (btn.Bounds.X + btn.Bounds.W)); d > 1.5 {
		t.Errorf("面板右缘未与漏斗右缘对齐: popup=%+v trigger=%+v", popup.Bounds, btn.Bounds)
	}
	last := tfMustAccess(t, tt, ui.RoleCheckBox, "选项-12")
	if last.Bounds.H > 0 && last.Bounds.W > 0 {
		t.Fatalf("12 项的末项初始应在滚动区外(被裁剪)，实际 bounds=%+v", last.Bounds)
	}
	tt.Scroll(ui.Point{X: popup.Bounds.X + popup.Bounds.W/2, Y: popup.Bounds.Y + 60}, 0, 200)
	tt.Frame()
	last = tfMustAccess(t, tt, ui.RoleCheckBox, "选项-12")
	if last.Bounds.H <= 0 || last.Bounds.W <= 0 {
		t.Fatalf("滚动后末项应可见并可点击，bounds=%+v", last.Bounds)
	}
	if err := tt.Click("选项-12"); err != nil {
		t.Fatalf("点击滚动后的末项失败: %v", err)
	}
	tt.Frame()
	if !tfMustAccess(t, tt, ui.RoleCheckBox, "选项-12").Checked {
		t.Error("点击滚动后的末项应勾选")
	}
	tfClickConfirm(t, tt)
	if _, ok := tt.AccessByRole(ui.RoleCheckBox, "选项-12"); ok {
		t.Error("确定后面板应关闭")
	}
	// v12 不匹配任何原始行 -> 空态。
	if !tt.HasExactText("暂无数据") {
		t.Errorf("无命中行应显示默认空态；texts=%v", tt.Texts())
	}
	// 长文案：面板宽度被窗口钳制，左右不越界（右缘对齐漏斗的请求被 clamp）。
	longItems := []ant.TableFilterItem{
		{Label: "这是一个非常非常非常非常非常长的筛选选项文案一", Value: "a"},
		{Label: "这是另一个同样非常非常非常非常非常长的筛选选项文案二", Value: "b"},
	}
	longCols := []ant.TableColumn{
		{Title: "部门", ID: "dept", Width: 140, Filters: longItems},
		{Title: "说明", Width: 80},
	}
	tt2 := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(style.Width(style.Fill), style.Padding(8)).Children(func() {
			ant.Table(longCols, rows)
		})
	}, 280, 440)
	tt2.SetLocale("zh-Hans")
	defer tt2.Close()
	tt2.Frame()
	btn2 := tfOpenFilter(t, tt2, tfFilterLabel("部门"))
	popup2 := tfMustAccess(t, tt2, ui.RolePopup, tfPopupTitle())
	if popup2.Bounds.X < 3.9 || popup2.Bounds.Y < 3.9 ||
		popup2.Bounds.X+popup2.Bounds.W > 276.1 || popup2.Bounds.Y+popup2.Bounds.H > 436.1 {
		t.Errorf("长文案窄窗面板超出窗口(未 clamp): %+v window=280x440", popup2.Bounds)
	}
	if popup2.Bounds.X > 5 {
		t.Errorf("长文案面板右缘对齐会越界，应被钳到窗口左边距 4；实际 X=%.1f", popup2.Bounds.X)
	}
	_ = btn2
}

// TestTableFilterLocaleAndFallback：新增 Locale 字段可自定义且空字段回退到
// DefaultLocale；默认中文字段齐全。
func TestTableFilterLocaleAndFallback(t *testing.T) {
	old := ant.CurrentLocale()
	defer ant.SetLocale(old)
	rows := [][]string{{"研发", "R1"}, {"产品", "R2"}}
	cols := []ant.TableColumn{{
		Title: "部门", ID: "dept",
		Filters: []ant.TableFilterItem{{Label: "研发", Value: "研发"}, {Label: "产品", Value: "产品"}},
	}, {Title: "标记", Width: 100}}
	dl := ant.DefaultLocale()
	if dl.TableFilterButton == "" || dl.TableFilterButtonFormat == "" || dl.TableFilterTitle == "" ||
		dl.TableFilterReset == "" || dl.TableFilterConfirm == "" || dl.TableFilterEmpty == "" {
		t.Fatalf("DefaultLocale 新增筛选文案不应为空: %+v", dl)
	}
	l := dl
	l.TableFilterButton = "Filter"
	l.TableFilterButtonFormat = "Filter %s"
	l.TableFilterTitle = "Filter"
	l.TableFilterReset = "Clear"
	l.TableFilterConfirm = "Apply"
	l.TableFilterEmpty = "No filters"
	ant.SetLocale(l)
	tt := tfNewTester(func() { ant.Table(cols, rows) }, 560, 300)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Filter 部门"); !ok {
		t.Errorf("自定义漏斗朗读名未生效；locale=%+v", ant.CurrentLocale())
	}
	tfOpenFilter(t, tt, "Filter 部门")
	tfMustAccess(t, tt, ui.RolePopup, "Filter")
	if !tfMustAccess(t, tt, ui.RoleButton, "Clear").Disabled {
		t.Error("自定义文案下重置初始应禁用")
	}
	if tfMustAccess(t, tt, ui.RoleButton, "Apply").Disabled {
		t.Error("自定义文案下确定应可用")
	}
	tfClick(t, tt, "研发")
	tt.Frame()
	if err := tt.Click("Apply"); err != nil {
		t.Fatalf("点击 Apply 失败: %v", err)
	}
	tt.Frame()
	tfHasRow(t, tt, []string{"R1"}, true)
	tfHasRow(t, tt, []string{"R2"}, false)
	tt.Close()

	// 新增字段留空 -> 回退 DefaultLocale（中文默认文案），旧字段不受影响。
	l2 := dl
	l2.TableFilterButton = ""
	l2.TableFilterButtonFormat = ""
	l2.TableFilterTitle = ""
	l2.TableFilterReset = ""
	l2.TableFilterConfirm = ""
	l2.TableFilterEmpty = ""
	ant.SetLocale(l2)
	tt2 := tfNewTester(func() { ant.Table(cols, rows) }, 560, 300)
	defer tt2.Close()
	if _, ok := tt2.AccessByRole(ui.RoleButton, tfFilterLabel("部门")); !ok {
		t.Errorf("空字段未回退 DefaultLocale；期望漏斗名 %q", tfFilterLabel("部门"))
	}
	tfOpenFilter(t, tt2, tfFilterLabel("部门"))
	if tfPopupTitle() != dl.TableFilterTitle {
		t.Errorf("空字段回退标题=%q，want %q", tfPopupTitle(), dl.TableFilterTitle)
	}
	if got := tfResetLabel(); got != dl.TableFilterReset {
		t.Errorf("空字段回退重置=%q，want %q", got, dl.TableFilterReset)
	}
	if got := tfConfirmLabel(); got != dl.TableFilterConfirm {
		t.Errorf("空字段回退确定=%q，want %q", got, dl.TableFilterConfirm)
	}
	tfMustAccess(t, tt2, ui.RolePopup, dl.TableFilterTitle)
	tfMustAccess(t, tt2, ui.RoleButton, dl.TableFilterReset)
	tfMustAccess(t, tt2, ui.RoleButton, dl.TableFilterConfirm)
}

// TestTableEllipsisDefaultTextAndPixels：Ellipsis 列默认文本单行省略：文本盒宽=列
// 内容宽、行高为单行、右侧绘制省略号；对照未开启 Ellipsis 的长文本会换行增高。
func TestTableEllipsisDefaultTextAndPixels(t *testing.T) {
	rows := [][]string{{tfLongText, "长文本行"}, {"短", "短文本行"}, {"短2", "第三行"}}
	cols := []ant.TableColumn{{Title: "长文本", Width: 180, Ellipsis: true}, {Title: "说明", Width: 180}}
	tt := tfNewTester(func() { ant.Table(cols, rows) }, 560, 420)
	defer tt.Close()
	long, ok := tt.Find(tfLongText)
	if !ok {
		t.Fatalf("未找到省略列长文本；texts=%v", tt.Texts())
	}
	short, ok := tt.Find("短")
	if !ok {
		t.Fatal("未找到短文本行")
	}
	if want := float32(180 - 32); tfAbs(long.W-want) > 1.5 {
		t.Errorf("省略文本盒宽=%.2f，want≈%.2f（列宽-左右内边距）", long.W, want)
	}
	if long.H > 24 {
		t.Errorf("省略单元格应为单行，文本高=%.2f", long.H)
	}
	pitch := short.Y - long.Y
	if pitch < 40 || pitch > 60 {
		t.Errorf("省略行行距=%.2f，期望单行行高附近（约 51.5）", pitch)
	}
	minX, maxX, count := tfDarkSpan(tt.Image(), long, 160)
	if count < 30 {
		t.Fatalf("省略文本区域暗像素过少(%d)，可能未绘制", count)
	}
	contentRight := int(math.Round(float64(long.X + long.W)))
	if minX > int(long.X)+3 {
		t.Errorf("省略文本应从内容左缘开始: minX=%d boxX=%.1f", minX, long.X)
	}
	// 单行截断时省略号贴在内容右缘（实测最右暗像素约在右缘内 7px）。
	if maxX < contentRight-12 || maxX > contentRight+1 {
		t.Errorf("未在文本右缘看到省略号像素: maxX=%d 内容右缘=%d（minX=%d count=%d）", maxX, contentRight, minX, count)
	}
	// 对照：不开启 Ellipsis 时同一长文本换行增高，短行被推下。
	cols2 := []ant.TableColumn{{Title: "长文本", Width: 180}, {Title: "说明", Width: 180}}
	tt2 := tfNewTester(func() { ant.Table(cols2, rows) }, 560, 420)
	defer tt2.Close()
	long2, ok := tt2.Find(tfLongText)
	if !ok {
		t.Fatal("对照表未找到长文本")
	}
	short2, ok := tt2.Find("短")
	if !ok {
		t.Fatal("对照表未找到短文本行")
	}
	if long2.H <= 3*long.H {
		t.Errorf("未开启 Ellipsis 的长文本未换行增高: H=%.2f（省略 H=%.2f）", long2.H, long.H)
	}
	if short2.Y-long2.Y <= 3*pitch {
		t.Errorf("未开启 Ellipsis 时短行应被换行长文推下: 对照行距=%.2f 省略行距=%.2f", short2.Y-long2.Y, pitch)
	}
}

// TestTableEllipsisNoWidthNarrowAndOtherColumn：无 Width 的省略列在剩余/均分布局
// 内截断、不侵入后列；窄列仍单行省略；未开启 Ellipsis 的其它列照旧换行。
func TestTableEllipsisNoWidthNarrowAndOtherColumn(t *testing.T) {
	t.Run("noWidthUsesRemainingSpace", func(t *testing.T) {
		cols := []ant.TableColumn{{Title: "长文本", Ellipsis: true}, {Title: "说明", Width: 120}}
		rows := [][]string{{tfLongText, "s"}}
		tt := tfNewTester(func() { ant.Table(cols, rows) }, 560, 220)
		defer tt.Close()
		long, ok := tt.Find(tfLongText)
		if !ok {
			t.Fatal("未找到长文本")
		}
		title2, ok := tt.Find("说明")
		if !ok {
			t.Fatal("未找到第二列表头")
		}
		if long.W >= 360 || long.H > 24 {
			t.Errorf("无 Width 省略列未按剩余宽单行截断: %+v", long)
		}
		if long.X+long.W > title2.X-20 {
			t.Errorf("省略列文本侵入后列: long=%+v 第二列表头=%+v", long, title2)
		}
	})
	t.Run("narrowColumn", func(t *testing.T) {
		text := "这是一个非常长的中文文本用于窄列省略测试"
		cols := []ant.TableColumn{{Title: "窄列", Width: 80, Ellipsis: true}, {Title: "说明", Width: 120}}
		rows := [][]string{{text, "s"}}
		tt := tfNewTester(func() { ant.Table(cols, rows) }, 420, 220)
		defer tt.Close()
		long, ok := tt.Find(text)
		if !ok {
			t.Fatal("未找到窄列长文本")
		}
		if long.W > 48+1.5 {
			t.Errorf("窄列省略文本宽=%.2f，超过列内容宽 48", long.W)
		}
		if long.H > 24 {
			t.Errorf("窄列省略后应仍为单行: H=%.2f", long.H)
		}
	})
	t.Run("otherColumnStillWraps", func(t *testing.T) {
		cols := []ant.TableColumn{{Title: "省略", Width: 160, Ellipsis: true}, {Title: "换行", Width: 160}}
		rows := [][]string{{"省略列短文本", tfLongText}}
		tt := tfNewTester(func() { ant.Table(cols, rows) }, 520, 320)
		defer tt.Close()
		long, ok := tt.Find(tfLongText)
		if !ok {
			t.Fatal("未找到换行列长文本")
		}
		if long.H <= 60 {
			t.Errorf("未设置 Ellipsis 的列应继续换行增高: H=%.2f", long.H)
		}
	})
}

// TestTableEllipsisCustomRenderHeaderAndRowStates：Ellipsis 不裁剪 TableRender
// 自绘内容；表头不省略且保留排序/筛选按钮；行 hover/选中底色仍随状态变化，
// 点击选择仍按原始行工作。
func TestTableEllipsisCustomRenderHeaderAndRowStates(t *testing.T) {
	t.Run("customRenderNotClipped", func(t *testing.T) {
		rows := [][]string{{tfLongText, "x"}, {"短", "y"}}
		cols := []ant.TableColumn{{Title: "长文本", Width: 180, Ellipsis: true}, {Title: "说明", Width: 160}}
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableRender(func(row, col int) ui.Element {
				return ui.Text(rows[row][col])
			}))
		}, 560, 320)
		defer tt.Close()
		long, ok := tt.Find(tfLongText)
		if !ok {
			t.Fatal("未找到自定义渲染长文本")
		}
		if long.H <= 50 {
			t.Errorf("TableRender 自绘长文本不应被 Ellipsis 强制单行，实际 H=%.2f", long.H)
		}
	})
	t.Run("headerKeepsSortAndFilterIcons", func(t *testing.T) {
		rows := [][]string{{tfLongText, "研发", "R1"}, {"短", "产品", "R2"}}
		var sorted int
		cols := []ant.TableColumn{{
			Title: "列标题很长", Sortable: true, Width: 240, Ellipsis: true,
			Filters:        []ant.TableFilterItem{{Label: "研发", Value: "研发"}, {Label: "产品", Value: "产品"}},
			OnFilter:       func(value string, row []string) bool { return row[1] == value },
			OnFilterChange: func(string, []string) {},
		}, {Title: "说明"}, {Title: "行", Width: 80}}
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableOnSort(func(string, bool) { sorted++ }))
		}, 700, 300)
		defer tt.Close()
		hdr := tfMustAccess(t, tt, ui.RoleColumnHeader, "列标题很长")
		label := tfFilterLabel("列标题很长")
		fb := tfMustAccess(t, tt, ui.RoleButton, label)
		if fb.Bounds.X < hdr.Bounds.X || fb.Bounds.X+fb.Bounds.W > hdr.Bounds.X+hdr.Bounds.W {
			t.Errorf("省略列表头的筛选按钮未被保留在表头内: fb=%+v hdr=%+v", fb.Bounds, hdr.Bounds)
		}
		if err := tt.Click("列标题很长"); err != nil {
			t.Fatalf("点击省略列表头排序失败: %v", err)
		}
		tt.Frame()
		if sorted != 1 {
			t.Errorf("省略列表头点击应排序，sorted=%d", sorted)
		}
		if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); ok {
			t.Error("点击省略列表头不应打开筛选")
		}
		tfOpenFilter(t, tt, label)
		tfClick(t, tt, "研发")
		tt.Frame()
		tfClickConfirm(t, tt)
		tfHasRow(t, tt, []string{"R1"}, true)
		tfHasRow(t, tt, []string{"R2"}, false)
		long, ok := tt.Find(tfLongText)
		if !ok {
			t.Fatal("过滤后长文本行未渲染")
		}
		if long.H > 24 {
			t.Errorf("省略列正文过滤后仍应单行省略，H=%.2f", long.H)
		}
	})
	t.Run("rowHoverAndSelectionBackgrounds", func(t *testing.T) {
		rows := [][]string{{tfLongText, "甲"}, {"短", "乙"}}
		sel := ui.NewSet(0)
		cols := []ant.TableColumn{{Title: "名称", Width: 220, Ellipsis: true}, {Title: "备注"}}
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(sel))
		}, 600, 320)
		defer tt.Close()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		long, ok := tt.Find(tfLongText)
		if !ok {
			t.Fatal("未找到省略长文本")
		}
		short, ok := tt.Find("短")
		if !ok {
			t.Fatal("未找到短文本行")
		}
		// 在第一列右侧内边距取底色采样点（避开文字与分隔线）。
		x := long.X + long.W + 6
		selectedBg := tt.Image().RGBAAt(int(x), int(long.Center().Y))
		normalBg := tt.Image().RGBAAt(int(x), int(short.Center().Y))
		if selectedBg == normalBg {
			t.Errorf("选中行底色应与未选中行不同: %v vs %v", selectedBg, normalBg)
		}
		if err := tt.Hover("短"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		hoverBg := tt.Image().RGBAAt(int(x), int(short.Center().Y))
		if hoverBg == normalBg {
			t.Errorf("未选中行 hover 后底色应变化: %v -> %v", normalBg, hoverBg)
		}
		if err := tt.Click("短"); err != nil {
			t.Fatalf("点击省略表格行失败: %v", err)
		}
		tt.Frame()
		if sel.Has(0) || !sel.Has(1) {
			t.Errorf("点击第二行应替换选中集为 row 1: has0=%v has1=%v", sel.Has(0), sel.Has(1))
		}
	})
}
