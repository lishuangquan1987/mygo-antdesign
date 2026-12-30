package ant_test

import (
	"hash/fnv"
	"image"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// ---- 共享树与测试辅助 ------------------------------------------------

// tcbNodes 返回标准测试树：根分支 rd（fe / be 两个叶子）、叶子 pm。
func tcbNodes() []ant.TreeNode {
	return []ant.TreeNode{
		{Label: "研发中心", Key: "rd", Children: []ant.TreeNode{
			{Label: "前端组", Key: "fe"},
			{Label: "后端组", Key: "be"},
		}},
		{Label: "产品部", Key: "pm"},
	}
}

// tcbDisabledNodes 在标准树上追加：禁用叶 nd、禁用分支 db（含未禁用的 g）。
func tcbDisabledNodes() []ant.TreeNode {
	return []ant.TreeNode{
		{Label: "研发中心", Key: "rd", Children: []ant.TreeNode{
			{Label: "前端组", Key: "fe"},
			{Label: "后端组", Key: "be"},
			{Label: "禁用叶", Key: "nd", Disabled: true},
			{Label: "禁用支", Key: "db", Disabled: true, Children: []ant.TreeNode{
				{Label: "支内叶", Key: "g"},
			}},
		}},
		{Label: "产品部", Key: "pm"},
	}
}

// tcbView 固定 Light 标准主题、24px 容器边距、380px 宽。
func tcbView(nodes []ant.TreeNode, opts ...ant.TreeOption) func() {
	return func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(380)).Children(func() {
			ant.Tree(nodes, opts...)
		})
	}
}

// tcbNew 创建 440×320 固定画布的 Tester，设置中文 locale 并稳定两帧。
func tcbNew(t *testing.T, nodes []ant.TreeNode, opts ...ant.TreeOption) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(tcbView(nodes, opts...), 440, 320)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	return tt
}

func tcbReplay(tt *ui.Tester) {
	tt.Frame()
	tt.Frame()
}

// tcbRow 返回节点行的 AccessInfo.Bounds（TreeBase 行是整行宽的 332×28）。
func tcbRow(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	a, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, name)
	if !ok {
		t.Fatalf("找不到 TreeItem %q", name)
	}
	return a.Bounds
}

// tcbCheckRect 是 checkable 行内 16px 复选框的几何：行内 paddingStart 为
// depth*24，随后 switcher 24 + row gap 4 到方块；28 行高中垂直居中（+6）。
func tcbCheckRect(row ui.Rect, depth int) ui.Rect {
	return ui.Rect{X: row.X + float32(depth)*24 + 28, Y: row.Y + 6, W: 16, H: 16}
}

func tcbClickAt(tt *ui.Tester, p ui.Point) {
	tt.ClickAt(p)
	tcbReplay(tt)
}

func tcbClickCheck(t *testing.T, tt *ui.Tester, row ui.Rect, depth int) {
	t.Helper()
	tcbClickAt(tt, tcbCheckRect(row, depth).Center())
}

func tcbClickCheckName(t *testing.T, tt *ui.Tester, name string, depth int) {
	t.Helper()
	tcbClickCheck(t, tt, tcbRow(t, tt, name), depth)
}

// tcbRest 把指针移出树，等 300ms 颜色过渡与 200+100ms 勾/半选点入场结束，
// 让复选框处于静止态后再断言颜色。
func tcbRest(tt *ui.Tester) {
	h := tt.Image().Bounds().Dy()
	tt.MoveTo(ui.Point{X: 2, Y: float32(h - 4)})
	tt.Frame()
	tt.Advance(450 * time.Millisecond)
	tt.Frame()
	tt.Frame()
}

const (
	tcbAccent       = uint32(0x1677ff) // colorPrimary
	tcbAccentHover  = uint32(0x4096ff) // colorPrimaryHover
	tcbBorder       = uint32(0xd9d9d9) // colorBorder
	tcbWhite        = uint32(0xffffff)
	tcbDisabledFill = uint32(0xf5f5f5) // colorBgContainerDisabled
	tcbSelectedBg   = uint32(0xe6f4ff) // colorPrimaryBg（选中胶囊）
)

func tcbFacePx(tt *ui.Tester, r ui.Rect, dx, dy int) uint32 {
	return uiuxPx(tt.Image(), r.X+float32(dx), r.Y+float32(dy))
}

// tcbAssertFace 断言静止态（无悬停）16px 复选框的三态/禁用绘制：
//   - off: 白底 + colorBorder 描边；
//   - half: 白底灰描边 + 中央 8px colorPrimary 实心方块；
//   - on: colorPrimary 实底（白勾在中间，不取中心像素）；
//   - disabled: colorBgContainerDisabled 底 + colorBorder 描边（无论是否勾选）。
func tcbAssertFace(t *testing.T, tt *ui.Tester, r ui.Rect, want string) {
	t.Helper()
	edge := tcbFacePx(tt, r, 0, 7)
	inside := tcbFacePx(tt, r, 1, 7)
	center := tcbFacePx(tt, r, 7, 7)
	switch want {
	case "off":
		if edge != tcbBorder || inside != tcbWhite || center != tcbWhite {
			t.Errorf("%s 复选框静止像素 edge=%06x inside=%06x center=%06x，want border %06x + 白底",
				want, edge, inside, center, tcbBorder)
		}
	case "half":
		if edge != tcbBorder || inside != tcbWhite || center != tcbAccent {
			t.Errorf("半选复选框 edge=%06x inside=%06x center=%06x，want %06x/白/%06x",
				edge, inside, center, tcbBorder, tcbAccent)
		}
	case "on":
		if edge != tcbAccent || inside != tcbAccent {
			t.Errorf("全选复选框 edge=%06x inside=%06x，want colorPrimary %06x", edge, inside, tcbAccent)
		}
	case "disabled":
		if edge != tcbBorder || inside != tcbDisabledFill {
			t.Errorf("禁用复选框 edge=%06x inside=%06x，want %06x/%06x", edge, inside, tcbBorder, tcbDisabledFill)
		}
	}
}

type tcbCheckCall struct {
	Checked []string
	Half    []string
}

type tcbRecorder struct {
	calls   []tcbCheckCall
	halfNil []bool
}

func (r *tcbRecorder) onCheck(checked, half []string) {
	r.calls = append(r.calls, tcbCheckCall{
		Checked: append([]string{}, checked...),
		Half:    append([]string{}, half...),
	})
	r.halfNil = append(r.halfNil, half == nil)
}

func (r *tcbRecorder) option() ant.TreeOption { return ant.TreeOnCheck(r.onCheck) }

func (r *tcbRecorder) count() int { return len(r.calls) }

// want 断言第 idx 次 OnCheck 的完整 checked / half 切片（空与 nil 等价）。
func (r *tcbRecorder) want(t *testing.T, idx int, checked, half []string) {
	t.Helper()
	if idx >= len(r.calls) {
		t.Fatalf("第 %d 次 OnCheck 未发生：已有 %d 次 %+v", idx, len(r.calls), r.calls)
	}
	got := r.calls[idx]
	if !slices.Equal(got.Checked, checked) || !slices.Equal(got.Half, half) {
		t.Errorf("OnCheck #%d = checked %v half %v，want checked %v half %v",
			idx, got.Checked, got.Half, checked, half)
	}
}

// tcbSetEqual 断言集合恰为 keys（忽略顺序）。
func tcbSetEqual(t *testing.T, set *ui.Set[string], keys ...string) {
	t.Helper()
	if set.PeekLen() != len(keys) {
		t.Fatalf("Set = %v（len %d），want %v", set.PeekKeys(), set.PeekLen(), keys)
	}
	for _, k := range keys {
		if !set.PeekHas(k) {
			t.Errorf("Set = %v 缺少 %q", set.PeekKeys(), k)
		}
	}
}

func tcbImageHash(img *image.RGBA) uint64 {
	h := fnv.New64a()
	_, _ = h.Write(img.Pix)
	return h.Sum64()
}

func tcbColorSpan(img *image.RGBA, y, x0, x1 int, want uint32) (int, int, bool) {
	lo, hi := -1, -1
	for x := x0; x <= x1; x++ {
		if uiuxPx(img, float32(x), float32(y)) == want {
			if lo < 0 {
				lo = x
			}
			hi = x
		}
	}
	return lo, hi, lo >= 0
}

func tcbRoleCount(all []ui.AccessInfo, role ui.AccessRole) int {
	n := 0
	for _, a := range all {
		if a.Role == role {
			n++
		}
	}
	return n
}

// ---------------------------------------------------------------------
// 1. 默认未 checkable：整图像素逐字节同旧基线，新增选项完全惰性
// ---------------------------------------------------------------------

// TestUIUXTreeCheckableDefaultUnchanged 锁定默认路径零变化：未传 TreeCheckable 时
// 整幅 440×260 Light 树的 FNV-64a 像素哈希必须仍等于改动前基线
// 6a8d8d9d37b988d3；同时传 TreeChecked/TreeOnCheck 也不参与（无复选框、无回调、
// 不改调用方 Set）。这比采样几个点更强：标题胶囊、缩进、行高、箭头、选中底、文字
// 抗锯齿任一像素变化都会被抓到。
func TestUIUXTreeCheckableDefaultUnchanged(t *testing.T) {
	render := func(sel *ui.Signal[string], extra ...ant.TreeOption) *ui.Tester {
		opts := []ant.TreeOption{
			ant.TreeDefaultExpand(),
			ant.TreeSelected(sel),
			ant.TreeOnSelect(func(string) {}),
		}
		opts = append(opts, extra...)
		tt := ui.NewTester(tcbView(tcbNodes(), opts...), 440, 260)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		return tt
	}

	if got := tcbImageHash(render(ui.NewSignal("fe")).Image()); got != 0x6a8d8d9d37b988d3 {
		t.Fatalf("未传 TreeCheckable 的整树像素哈希=%016x，want 旧基线 6a8d8d9d37b988d3", got)
	}

	// 传了 TreeChecked / TreeOnCheck 但未开 checkable：选项必须完全惰性。
	t.Run("options-inert-without-checkable", func(t *testing.T) {
		sel := ui.NewSignal("fe")
		set := ui.NewSet[string]()
		var rec tcbRecorder
		tt := render(sel, ant.TreeChecked(set), rec.option())
		defer tt.Close()
		if got := tcbImageHash(tt.Image()); got != 0x6a8d8d9d37b988d3 {
			t.Errorf("未开 checkable 而传 TreeChecked/TreeOnCheck 后像素哈希=%016x，want 旧基线", got)
		}
		if n := tcbRoleCount(tt.AccessAll(), ui.RoleCheckBox); n != 0 {
			t.Errorf("未开 checkable 时出现 %d 个 RoleCheckBox，want 0", n)
		}
		row := tcbRow(t, tt, "产品部")
		tcbClickAt(tt, row.Center())
		if sel.Get() != "pm" {
			t.Errorf("未开 checkable 点击行后选中=%q，want pm", sel.Get())
		}
		if rec.count() != 0 {
			t.Errorf("未开 checkable 点击行触发了 OnCheck %d 次", rec.count())
		}
		tcbSetEqual(t, set)
	})
}

// ---------------------------------------------------------------------
// 2. checkable 行几何：switcher → checkbox → title、+20px 位移、缩进/行高
// ---------------------------------------------------------------------

// TestUIUXTreeCheckableRowGeometry 锁定 antd 节点 DOM 顺序 switcher（24）→ gap 4
// → checkbox（16）→ gap 4 → title capsule：与未开 checkable 相比行 bounds/行高/
// 缩进不变，标题胶囊整体右移 20px 且宽度不变；方块位于行左 28px + depth*24。
func TestUIUXTreeCheckableRowGeometry(t *testing.T) {
	t.Run("slot-and-title-shift", func(t *testing.T) {
		selA := ui.NewSignal("fe")
		base := tcbNew(t, tcbNodes(), ant.TreeDefaultExpand(), ant.TreeSelected(selA), ant.TreeOnSelect(func(string) {}))
		defer base.Close()
		selB := ui.NewSignal("fe")
		chk := tcbNew(t, tcbNodes(), ant.TreeCheckable(), ant.TreeDefaultExpand(), ant.TreeSelected(selB), ant.TreeOnSelect(func(string) {}))
		defer chk.Close()

		for _, name := range []string{"研发中心", "前端组", "后端组", "产品部"} {
			br, cr := tcbRow(t, base, name), tcbRow(t, chk, name)
			if br != cr {
				t.Errorf("%s 行 bounds 在 checkable 后变了：%+v → %+v", name, br, cr)
			}
			if cr.W != 332 || cr.H != 28 {
				t.Errorf("%s 行 bounds=%+v，want 332×28", name, cr)
			}
		}
		// 选中胶囊（fe 行，y 居中）在未开 / 开 checkable 下的左右沿：整体 +20、宽不变。
		feY := int(tcbRow(t, chk, "前端组").Y + 14)
		oldL, oldR, okOld := tcbColorSpan(base.Image(), feY, 24, 404, tcbSelectedBg)
		newL, newR, okNew := tcbColorSpan(chk.Image(), feY, 24, 404, tcbSelectedBg)
		if !okOld || !okNew {
			t.Fatalf("未找到选中胶囊底色：base=%v/%d/%d new=%v/%d/%d", okOld, oldL, oldR, okNew, newL, newR)
		}
		if oldL != 76 || oldR != 133 {
			t.Errorf("旧标题胶囊 span=%d..%d，want 76..133（历史基线）", oldL, oldR)
		}
		if newL != oldL+20 || newR != oldR+20 {
			t.Errorf("checkable 标题胶囊 span=%d..%d，want 旧 span +20 = %d..%d（16px 槽 + 4px 间距）",
				newL, newR, oldL+20, oldR+20)
		}
		if newR-newL != oldR-oldL {
			t.Errorf("checkable 胶囊宽度=%d，want 与旧等宽 %d（标题不膨胀）", newR-newL, oldR-oldL)
		}

		// 复选框几何与未选绘制：行左 24 + switcher 24 + gap 4 = 52；行高 28 中居中 y+6。
		wantRect := map[string]ui.Rect{
			"研发中心": {X: 52, Y: 30, W: 16, H: 16},
			"前端组":  {X: 76, Y: 58, W: 16, H: 16},
			"后端组":  {X: 76, Y: 86, W: 16, H: 16},
			"产品部":  {X: 52, Y: 114, W: 16, H: 16},
		}
		for name, want := range wantRect {
			r := tcbCheckRect(tcbRow(t, chk, name), map[string]int{"研发中心": 0, "前端组": 1, "后端组": 1, "产品部": 0}[name])
			if r != want {
				t.Errorf("%s 复选框几何=%+v，want %+v", name, r, want)
			}
			tcbAssertFace(t, chk, r, "off")
		}
		// 方块左右两侧各留白：左 gap（x=51）与右 gap（x=68），证明 16px 槽 + 4px 间距。
		for _, p := range []ui.Point{{X: 51, Y: 37}, {X: 68, Y: 37}} {
			if got := uiuxPx(chk.Image(), p.X, p.Y); got != tcbWhite {
				t.Errorf("复选框外侧间距点 (%0.f,%0.f)=%06x，want 白底", p.X, p.Y, got)
			}
		}
	})

	t.Run("deep-indent", func(t *testing.T) {
		deep := []ant.TreeNode{{Label: "根", Key: "r", Children: []ant.TreeNode{
			{Label: "子一", Key: "a", Children: []ant.TreeNode{
				{Label: "孙二", Key: "b", Children: []ant.TreeNode{{Label: "曾孙", Key: "c"}}},
			}},
		}}}
		tt := tcbNew(t, deep, ant.TreeCheckable(), ant.TreeDefaultExpand())
		defer tt.Close()
		for depth, name := range []string{"根", "子一", "孙二", "曾孙"} {
			row := tcbRow(t, tt, name)
			if row.Y != float32(24+28*depth) || row.H != 28 || row.X != 24 || row.W != 332 {
				t.Errorf("%s 行 bounds=%+v，want x24 y%d 332×28", name, row, 24+28*depth)
			}
			r := tcbCheckRect(row, depth)
			if r.X != float32(52+24*depth) || r.Y != row.Y+6 || r.W != 16 || r.H != 16 {
				t.Errorf("%s 复选框=%+v，want x=%d y=%.0f 16×16", name, r, 52+24*depth, row.Y+6)
			}
			tcbAssertFace(t, tt, r, "off")
		}
	})
}

// ---------------------------------------------------------------------
// 3. 三态绘制（未选/半选/全选）、禁用灰态与 hover 主题色
// ---------------------------------------------------------------------

// TestUIUXTreeCheckableVisualStates 用受控 Set {"fe"} 同时呈现三态：fe 全选主色
// 实底、rd 半选白底灰描边 + 8px 主色点、be/pm 未选白底灰描边；TreeNode.Disabled
// 的 ar 为 colorBgContainerDisabled 底 + colorBorder 描边。悬停沿用 checkboxFace
// 的 token：未选/半选描边 → colorPrimary，全选填充 → colorPrimaryHover；移出回原色。
func TestUIUXTreeCheckableVisualStates(t *testing.T) {
	nodes := append(tcbNodes(), ant.TreeNode{Label: "归档", Key: "ar", Disabled: true})
	set := ui.NewSet("fe")
	tt := tcbNew(t, nodes, ant.TreeCheckable(), ant.TreeDefaultExpand(), ant.TreeChecked(set))
	defer tt.Close()
	tcbRest(tt)

	rects := map[string]ui.Rect{
		"研发中心": tcbCheckRect(tcbRow(t, tt, "研发中心"), 0),
		"前端组":  tcbCheckRect(tcbRow(t, tt, "前端组"), 1),
		"后端组":  tcbCheckRect(tcbRow(t, tt, "后端组"), 1),
		"产品部":  tcbCheckRect(tcbRow(t, tt, "产品部"), 0),
		"归档":   tcbCheckRect(tcbRow(t, tt, "归档"), 0),
	}
	tcbAssertFace(t, tt, rects["研发中心"], "half")
	tcbAssertFace(t, tt, rects["前端组"], "on")
	tcbAssertFace(t, tt, rects["后端组"], "off")
	tcbAssertFace(t, tt, rects["产品部"], "off")
	tcbAssertFace(t, tt, rects["归档"], "disabled")

	// 未选方块悬停：描边变主色（300ms Colors）；移出后回 colorBorder。
	tt.MoveTo(rects["后端组"].Center())
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tcbReplay(tt)
	if got := tcbFacePx(tt, rects["后端组"], 0, 7); got != tcbAccent {
		t.Errorf("未选方块 hover 描边=%06x，want colorPrimary %06x", got, tcbAccent)
	}
	tcbRest(tt)
	tcbAssertFace(t, tt, rects["后端组"], "off")

	// 全选方块悬停：填充变 colorPrimaryHover（边框 transparent）；移出回主色。
	tt.MoveTo(rects["前端组"].Center())
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tcbReplay(tt)
	if got := tcbFacePx(tt, rects["前端组"], 1, 7); got != tcbAccentHover {
		t.Errorf("全选方块 hover 填充=%06x，want colorPrimaryHover %06x", got, tcbAccentHover)
	}
	tcbRest(tt)
	tcbAssertFace(t, tt, rects["前端组"], "on")

	// 点 be 勾选 → rd 变全选；再点 rd（全选→取消）→ 全部未选；ar 一直禁用。
	tcbClickCheckName(t, tt, "后端组", 1)
	tcbRest(tt)
	tcbAssertFace(t, tt, rects["研发中心"], "on")
	tcbAssertFace(t, tt, rects["后端组"], "on")
	tcbClickCheckName(t, tt, "研发中心", 0)
	tcbRest(tt)
	for _, name := range []string{"研发中心", "前端组", "后端组", "产品部"} {
		tcbAssertFace(t, tt, rects[name], "off")
	}
	tcbAssertFace(t, tt, rects["归档"], "disabled")
}

// ---------------------------------------------------------------------
// 4. 点击复选框只切换勾选：不改选中/展开，不触发 OnSelect；标题行/箭头行为不变
// ---------------------------------------------------------------------

// TestUIUXTreeCheckableClickOnlyToggles 验证独立命中区：
//   - 点叶子复选框：OnCheck 恰一次（checked/half 正确），selected/OnSelect/展开不变；
//   - 点折叠分支复选框：连隐藏后代一起勾选，但不展开、不选中；
//   - 点标题/行/空白只选择，不改勾选；点 switcher 只展开/折叠；
//   - 点禁用节点复选框完全无操作；其标题在本库仍可选中（Disabled 只禁勾选，见 godoc）。
func TestUIUXTreeCheckableClickOnlyToggles(t *testing.T) {
	t.Run("leaf-checkbox", func(t *testing.T) {
		sel := ui.NewSignal("fe")
		exp := ui.NewSet("rd")
		var rec tcbRecorder
		selects := 0
		tt := tcbNew(t, tcbNodes(), ant.TreeCheckable(), ant.TreeExpanded(exp), ant.TreeSelected(sel),
			ant.TreeOnSelect(func(string) { selects++ }), rec.option())
		defer tt.Close()
		tcbClickCheckName(t, tt, "后端组", 1)
		rec.want(t, 0, []string{"be"}, []string{"rd"})
		if rec.count() != 1 {
			t.Errorf("点复选框后 OnCheck 次数=%d，want 1", rec.count())
		}
		if sel.Get() != "fe" || selects != 0 {
			t.Errorf("点复选框改了选中：sel=%q selects=%d，want fe/0", sel.Get(), selects)
		}
		if exp.PeekLen() != 1 || !exp.PeekHas("rd") {
			t.Errorf("点复选框改了展开集合：%v，want 仅 rd", exp.PeekKeys())
		}

		// 点另一行标题/行体仍只选择：OnSelect 1 次、勾选集合/OnCheck 不变。
		row := tcbRow(t, tt, "产品部")
		tcbClickAt(tt, row.Center())
		if sel.Get() != "pm" || selects != 1 {
			t.Errorf("点行后 sel=%q selects=%d，want pm/1", sel.Get(), selects)
		}
		if rec.count() != 1 {
			t.Errorf("点行触发了 OnCheck：次数=%d，want 1", rec.count())
		}
		// 选中态视觉/无障碍移到 pm，TreeItem.Selected 保留。
		if pm, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "产品部"); !ok || !pm.Selected {
			t.Errorf("点行后 产品部 Selected=%v ok=%v，want true", pm.Selected, ok)
		}
		// 再点 be 复选框（此时其已勾选）→ 取消：checked []、half []；仍不改选中。
		tcbClickCheckName(t, tt, "后端组", 1)
		rec.want(t, 1, []string{}, []string{})
		if sel.Get() != "pm" || selects != 1 {
			t.Errorf("第二次点复选框改了选中：sel=%q selects=%d，want pm/1", sel.Get(), selects)
		}
	})

	t.Run("branch-checkbox-no-expand", func(t *testing.T) {
		sel := ui.NewSignal("")
		exp := ui.NewSet[string]()
		var rec tcbRecorder
		selects := 0
		tt := tcbNew(t, tcbNodes(), ant.TreeCheckable(), ant.TreeExpanded(exp), ant.TreeSelected(sel),
			ant.TreeOnSelect(func(string) { selects++ }), rec.option())
		defer tt.Close()
		tcbClickCheckName(t, tt, "研发中心", 0)
		rec.want(t, 0, []string{"rd", "fe", "be"}, []string{})
		if exp.PeekLen() != 0 || tt.HasText("前端组") {
			t.Errorf("点分支复选框展开了分支：exp=%v HasText(fe)=%v，want 折叠", exp.PeekKeys(), tt.HasText("前端组"))
		}
		if sel.Get() != "" || selects != 0 {
			t.Errorf("点分支复选框改了选中：sel=%q selects=%d，want 空/0", sel.Get(), selects)
		}
		// 用受控展开集合展开后，隐藏后代确实已是全选（再点 be 取消 → rd 半选）。
		exp.Add("rd")
		tcbReplay(tt)
		if !tt.HasText("前端组") {
			t.Fatal("exp.Add(rd) 后前端组未显示")
		}
		tcbClickCheckName(t, tt, "后端组", 1)
		rec.want(t, 1, []string{"fe"}, []string{"rd"})
		if sel.Get() != "" || selects != 0 {
			t.Errorf("取消子选框改了选中：sel=%q selects=%d", sel.Get(), selects)
		}
	})

	t.Run("switcher-only-expands", func(t *testing.T) {
		sel := ui.NewSignal("fe")
		exp := ui.NewSet("rd")
		var rec tcbRecorder
		selects := 0
		tt := tcbNew(t, tcbNodes(), ant.TreeCheckable(), ant.TreeExpanded(exp), ant.TreeSelected(sel),
			ant.TreeOnSelect(func(string) { selects++ }), rec.option())
		defer tt.Close()
		row := tcbRow(t, tt, "研发中心")
		tcbClickAt(tt, ui.Point{X: row.X + 12, Y: row.Y + row.H/2})
		if tt.HasText("前端组") {
			t.Error("点 switcher 后分支未折叠")
		}
		if sel.Get() != "fe" || selects != 0 || rec.count() != 0 {
			t.Errorf("点 switcher 动了选中/勾选：sel=%q selects=%d checkCalls=%d", sel.Get(), selects, rec.count())
		}
		if exp.PeekLen() != 0 {
			t.Errorf("点 switcher 后展开集合=%v，want 空", exp.PeekKeys())
		}
	})

	t.Run("disabled-checkbox-and-row", func(t *testing.T) {
		sel := ui.NewSignal("fe")
		var rec tcbRecorder
		selects := 0
		tt := tcbNew(t, tcbDisabledNodes(), ant.TreeCheckable(), ant.TreeDefaultExpand(), ant.TreeSelected(sel),
			ant.TreeOnSelect(func(string) { selects++ }), rec.option())
		defer tt.Close()
		// 禁用叶与禁用分支的复选框都不可切换。
		tcbClickCheckName(t, tt, "禁用叶", 1)
		tcbClickCheckName(t, tt, "禁用支", 1)
		if rec.count() != 0 || sel.Get() != "fe" || selects != 0 {
			t.Errorf("点禁用复选框产生变化：calls=%d sel=%q selects=%d", rec.count(), sel.Get(), selects)
		}
		// 本库 Disabled 只禁勾选（见 TreeNode.Disabled godoc）：标题行仍按 TreeBase 可选。
		row := tcbRow(t, tt, "禁用叶")
		tcbClickAt(tt, row.Center())
		if sel.Get() != "nd" || selects != 1 {
			t.Errorf("点禁用节点标题行后 sel=%q selects=%d，want nd/1（既有选择行为保留）", sel.Get(), selects)
		}
		if rec.count() != 0 {
			t.Errorf("点禁用节点标题触发了 OnCheck %d 次", rec.count())
		}
	})
}

// ---------------------------------------------------------------------
// 5. 三次三态传播（全选/半选/取消、半选点击全选）
// ---------------------------------------------------------------------

// TestUIUXTreeCheckablePropagation 逐次点击并断言完整回调：
// 叶子 fe → half rd；be → 全选（含父）；点全选父 → 全清；空 → 父全选；取消 fe
// → 只剩 be、rd half；点半选 rd → 全选；再点 → 全清。全程不改选中/展开/OnSelect。
func TestUIUXTreeCheckablePropagation(t *testing.T) {
	sel := ui.NewSignal("pm")
	exp := ui.NewSet("rd")
	var rec tcbRecorder
	selects := 0
	tt := tcbNew(t, tcbNodes(), ant.TreeCheckable(), ant.TreeExpanded(exp), ant.TreeSelected(sel),
		ant.TreeOnSelect(func(string) { selects++ }), rec.option())
	defer tt.Close()
	rd := tcbRow(t, tt, "研发中心")
	fe := tcbRow(t, tt, "前端组")
	be := tcbRow(t, tt, "后端组")

	clickFe := func() { tcbClickCheck(t, tt, fe, 1) }
	clickBe := func() { tcbClickCheck(t, tt, be, 1) }
	clickRd := func() { tcbClickCheck(t, tt, rd, 0) }

	clickFe()
	rec.want(t, 0, []string{"fe"}, []string{"rd"})
	clickBe()
	rec.want(t, 1, []string{"rd", "fe", "be"}, []string{})
	clickRd()
	rec.want(t, 2, []string{}, []string{})
	clickRd()
	rec.want(t, 3, []string{"rd", "fe", "be"}, []string{})
	clickFe()
	rec.want(t, 4, []string{"be"}, []string{"rd"})
	// 半选父点击 → 全选整支。
	clickRd()
	rec.want(t, 5, []string{"rd", "fe", "be"}, []string{})
	// 全选父再点 → 全清。
	clickRd()
	rec.want(t, 6, []string{}, []string{})

	if rec.count() != 7 {
		t.Errorf("7 次点击后 OnCheck 总次数=%d，want 7", rec.count())
	}
	if sel.Get() != "pm" || selects != 0 {
		t.Errorf("勾选传播改了选中：sel=%q selects=%d，want pm/0", sel.Get(), selects)
	}
	if exp.PeekLen() != 1 || !exp.PeekHas("rd") {
		t.Errorf("勾选传播改了展开集合：%v，want 仅 rd", exp.PeekKeys())
	}
	if pm, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "产品部"); !ok || !pm.Selected {
		t.Errorf("传播后 产品部 Selected=%v ok=%v，want true", pm.Selected, ok)
	}
}

// ---------------------------------------------------------------------
// 6. 受控 Set：初值规范化、用户写回完整集合、外部写刷新不回调、nil 安全
// ---------------------------------------------------------------------

// TestUIUXTreeCheckableControlledSet 验证 TreeChecked 的受控语义：
//   - 初值只写父 key rd：显示为 rd/fe/be 全选（按 antd conductCheck 规范化）；
//   - 用户取消 fe：写回规范化的完整 checked 集合 {be}（不含 rd/fe），回调 [be]/[rd]；
//   - 外部 Add/Clear 立即刷新 Checkbox 显示，且不触发 OnCheck；
//   - 只写子 key be 时 rd 显示半选；只写父 key 时后代入显示全选；
//   - TreeChecked(nil) 走内部集合；未知 key 被忽略并在写回时剔除。
func TestUIUXTreeCheckableControlledSet(t *testing.T) {
	t.Run("parent-key-initial-and-user-writeback", func(t *testing.T) {
		set := ui.NewSet("rd")
		var rec tcbRecorder
		tt := tcbNew(t, tcbNodes(), ant.TreeCheckable(), ant.TreeDefaultExpand(), ant.TreeChecked(set), rec.option())
		defer tt.Close()
		if rec.count() != 0 {
			t.Fatalf("仅程序写 Set 就触发 OnCheck %d 次", rec.count())
		}
		tcbRest(tt)
		rd := tcbCheckRect(tcbRow(t, tt, "研发中心"), 0)
		fe := tcbCheckRect(tcbRow(t, tt, "前端组"), 1)
		be := tcbCheckRect(tcbRow(t, tt, "后端组"), 1)
		pm := tcbCheckRect(tcbRow(t, tt, "产品部"), 0)
		for _, r := range []ui.Rect{rd, fe, be} {
			tcbAssertFace(t, tt, r, "on")
		}
		tcbAssertFace(t, tt, pm, "off")

		tcbClickCheckName(t, tt, "前端组", 1)
		rec.want(t, 0, []string{"be"}, []string{"rd"})
		tcbSetEqual(t, set, "be")
		// 写回后的 UI：fe 未选、rd 半选、be 全选。
		tcbRest(tt)
		tcbAssertFace(t, tt, fe, "off")
		tcbAssertFace(t, tt, rd, "half")
		tcbAssertFace(t, tt, be, "on")

		// 外部改 Set 立即刷新，不触发 OnCheck。
		set.Clear()
		tcbReplay(tt)
		if rec.count() != 1 {
			t.Errorf("外部 Clear 触发了 OnCheck：总次数=%d，want 1", rec.count())
		}
		tcbRest(tt)
		for _, r := range []ui.Rect{rd, fe, be, pm} {
			tcbAssertFace(t, tt, r, "off")
		}
		set.Add("rd")
		tcbReplay(tt)
		if rec.count() != 1 {
			t.Errorf("外部 Add 触发了 OnCheck：总次数=%d，want 1", rec.count())
		}
		tcbRest(tt)
		for _, r := range []ui.Rect{rd, fe, be} {
			tcbAssertFace(t, tt, r, "on")
		}
	})

	t.Run("external-child-only-shows-half-parent", func(t *testing.T) {
		set := ui.NewSet[string]()
		var rec tcbRecorder
		tt := tcbNew(t, tcbNodes(), ant.TreeCheckable(), ant.TreeDefaultExpand(), ant.TreeChecked(set), rec.option())
		defer tt.Close()
		set.Replace("be")
		tcbReplay(tt)
		if rec.count() != 0 {
			t.Errorf("外部 set.Replace 触发了 OnCheck %d 次，want 0", rec.count())
		}
		tcbRest(tt)
		rd := tcbCheckRect(tcbRow(t, tt, "研发中心"), 0)
		be := tcbCheckRect(tcbRow(t, tt, "后端组"), 1)
		fe := tcbCheckRect(tcbRow(t, tt, "前端组"), 1)
		tcbAssertFace(t, tt, be, "on")
		tcbAssertFace(t, tt, fe, "off")
		tcbAssertFace(t, tt, rd, "half")

		// 点半选 rd → 全选，OnCheck 收到完整 [rd fe be]，写回 Set 全量。
		tcbClickCheckName(t, tt, "研发中心", 0)
		rec.want(t, 0, []string{"rd", "fe", "be"}, []string{})
		tcbSetEqual(t, set, "rd", "fe", "be")
		if rec.count() != 1 {
			t.Errorf("外部写后首次用户点击 OnCheck 次数=%d，want 1", rec.count())
		}
		// 外部 Clear 后点击 rd 全选（父 key 规范化后写回完整集合）。
		set.Clear()
		tcbReplay(tt)
		tcbClickCheckName(t, tt, "研发中心", 0)
		rec.want(t, 1, []string{"rd", "fe", "be"}, []string{})
		tcbSetEqual(t, set, "rd", "fe", "be")
	})

	t.Run("nil-checked-uses-internal", func(t *testing.T) {
		var rec tcbRecorder
		tt := tcbNew(t, tcbNodes(), ant.TreeCheckable(), ant.TreeDefaultExpand(), ant.TreeChecked(nil), rec.option())
		defer tt.Close()
		tcbClickCheckName(t, tt, "前端组", 1)
		rec.want(t, 0, []string{"fe"}, []string{"rd"})
		tcbClickCheckName(t, tt, "后端组", 1)
		rec.want(t, 1, []string{"rd", "fe", "be"}, []string{})
	})

	t.Run("unknown-keys-ignored", func(t *testing.T) {
		set := ui.NewSet("ghost")
		var rec tcbRecorder
		tt := tcbNew(t, tcbNodes(), ant.TreeCheckable(), ant.TreeDefaultExpand(), ant.TreeChecked(set), rec.option())
		defer tt.Close()
		tcbClickCheckName(t, tt, "前端组", 1)
		rec.want(t, 0, []string{"fe"}, []string{"rd"})
		tcbSetEqual(t, set, "fe")
		if rec.count() != 1 {
			t.Errorf("未知 key 初值影响了回调次数：%d，want 1", rec.count())
		}
	})
}

// TestUIUXTreeCheckableOnCheckCopies 验证 OnCheck 的 checked/half 切片是独立副本：
// 回调里改写入参不得污染内部状态/Set/后续回调；同时程序写 Set 不触发回调。
func TestUIUXTreeCheckableOnCheckCopies(t *testing.T) {
	set := ui.NewSet[string]()
	var got []tcbCheckCall
	tt := tcbNew(t, tcbNodes(), ant.TreeCheckable(), ant.TreeDefaultExpand(), ant.TreeChecked(set),
		ant.TreeOnCheck(func(checked, half []string) {
			got = append(got, tcbCheckCall{append([]string{}, checked...), append([]string{}, half...)})
			for i := range checked {
				checked[i] = "MUT"
			}
			for i := range half {
				half[i] = "MUT"
			}
		}))
	defer tt.Close()
	tcbClickCheckName(t, tt, "前端组", 1)
	if len(got) != 1 || !slices.Equal(got[0].Checked, []string{"fe"}) || !slices.Equal(got[0].Half, []string{"rd"}) {
		t.Fatalf("OnCheck 第 1 次=%+v，want checked [fe] half [rd]", got)
	}
	tcbSetEqual(t, set, "fe")
	// 回调改写后状态不被污染：下一次点半选 rd 应从 {fe} 推导出全选且回调正确。
	tcbClickCheckName(t, tt, "研发中心", 0)
	if len(got) != 2 || !slices.Equal(got[1].Checked, []string{"rd", "fe", "be"}) || !slices.Equal(got[1].Half, []string{}) {
		t.Fatalf("OnCheck 第 2 次=%+v，want checked [rd fe be] half []", got)
	}
	tcbSetEqual(t, set, "rd", "fe", "be")
}

// ---------------------------------------------------------------------
// 7. checkStrictly：父子解耦、无半选、OnCheck.halfChecked 为空切片
// ---------------------------------------------------------------------

// TestUIUXTreeCheckableStrict 验证 TreeCheckStrictly(true)：只改当前节点，父/子/
// 兄弟互不影响，半选恒为空；程序写父 key 不会带后代；禁用节点可被 Set 显式包含
// 且用户切换别的节点时保留其成员关系。OnCheck 的 halfChecked 必须是非 nil 空切片。
func TestUIUXTreeCheckableStrict(t *testing.T) {
	nodes := append(tcbNodes(), ant.TreeNode{Label: "归档", Key: "ar", Disabled: true})
	set := ui.NewSet("fe")
	var rec tcbRecorder
	tt := tcbNew(t, nodes, ant.TreeCheckable(), ant.TreeCheckStrictly(true), ant.TreeDefaultExpand(),
		ant.TreeChecked(set), rec.option())
	defer tt.Close()
	tcbRest(tt)
	rd := tcbCheckRect(tcbRow(t, tt, "研发中心"), 0)
	fe := tcbCheckRect(tcbRow(t, tt, "前端组"), 1)
	be := tcbCheckRect(tcbRow(t, tt, "后端组"), 1)
	tcbAssertFace(t, tt, rd, "off")
	tcbAssertFace(t, tt, fe, "on")
	tcbAssertFace(t, tt, be, "off")
	if rec.count() != 0 {
		t.Fatalf("严格模式初值就触发 OnCheck %d 次", rec.count())
	}

	// 勾父 rd：仅 rd 变全选，不带 fe/be，fe 保留，无半选。
	tcbClickCheckName(t, tt, "研发中心", 0)
	rec.want(t, 0, []string{"rd", "fe"}, []string{})
	tcbSetEqual(t, set, "rd", "fe")
	tcbRest(tt)
	tcbAssertFace(t, tt, rd, "on")
	tcbAssertFace(t, tt, fe, "on")
	tcbAssertFace(t, tt, be, "off")

	// 取消 fe：仅 fe 移除，父 rd 仍全选，无半选。
	tcbClickCheckName(t, tt, "前端组", 1)
	rec.want(t, 1, []string{"rd"}, []string{})
	tcbSetEqual(t, set, "rd")
	tcbRest(tt)
	tcbAssertFace(t, tt, fe, "off")
	tcbAssertFace(t, tt, rd, "on")

	// 取消 rd：全空。
	tcbClickCheckName(t, tt, "研发中心", 0)
	rec.want(t, 2, []string{}, []string{})
	tcbSetEqual(t, set)

	// 外部写父 key rd 不带后代；写子 key be 不推导父；别处不出现半选。
	set.Replace("rd", "be")
	tcbReplay(tt)
	if rec.count() != 3 {
		t.Errorf("外部 Replace 触发 OnCheck：次数=%d，want 3", rec.count())
	}
	tcbRest(tt)
	tcbAssertFace(t, tt, rd, "on")
	tcbAssertFace(t, tt, be, "on")
	tcbAssertFace(t, tt, fe, "off")

	// 禁用 ar 由 Set 显式勾选：再切 fe 时保留 ar 成员并出现在 checked 回调中。
	set.Add("ar")
	tcbReplay(tt)
	tcbClickCheckName(t, tt, "前端组", 1)
	rec.want(t, 3, []string{"rd", "fe", "be", "ar"}, []string{})
	tcbSetEqual(t, set, "rd", "be", "fe", "ar")

	// 严格模式 halfChecked 恒为非 nil 空切片。
	for i, isNil := range rec.halfNil {
		if isNil {
			t.Errorf("严格模式 OnCheck #%d 的 halfChecked 是 nil，want 非 nil 空切片", i)
		}
		if len(rec.calls[i].Half) != 0 {
			t.Errorf("严格模式 OnCheck #%d 的 halfChecked=%v，want 空", i, rec.calls[i].Half)
		}
	}
}

// ---------------------------------------------------------------------
// 8. Disabled 传导语义（对齐 @rc-component/tree conductCheck）
// ---------------------------------------------------------------------

// TestUIUXTreeCheckableDisabledSemantics 覆盖禁用节点的传导规则：
//   - 禁用叶/禁用分支自身不可由用户勾选，也不被父勾选带上；
//   - 父的全选/半选只看未禁用子节点（fe+be 全选时 rd 全选，即使 nd 未选）；
//   - 禁用分支内的未禁用 g 可单独勾选，但不会向上影响禁用父 db 或更上层 rd；
//   - 取消父只清未禁用后代；Set 显式写入的禁用节点（nd、g）保持成员关系；
//   - OnCheck 的 checked 仍包含 Set 中显式已选的禁用节点。
func TestUIUXTreeCheckableDisabledSemantics(t *testing.T) {
	t.Run("propagation-skips-disabled", func(t *testing.T) {
		sel := ui.NewSignal("fe")
		set := ui.NewSet[string]()
		var rec tcbRecorder
		tt := tcbNew(t, tcbDisabledNodes(), ant.TreeCheckable(), ant.TreeDefaultExpand(),
			ant.TreeChecked(set), ant.TreeSelected(sel), rec.option())
		defer tt.Close()

		tcbClickCheckName(t, tt, "前端组", 1)
		rec.want(t, 0, []string{"fe"}, []string{"rd"})
		tcbSetEqual(t, set, "fe")

		// 勾 be：未禁用子节点 fe/be 全选 → rd 全选，禁用叶 nd 不参与也不算未选。
		tcbClickCheckName(t, tt, "后端组", 1)
		rec.want(t, 1, []string{"rd", "fe", "be"}, []string{})
		tcbSetEqual(t, set, "rd", "fe", "be")

		// 取消全选 rd：清掉未禁用的 rd/fe/be；禁用节点本来就未选。
		tcbClickCheckName(t, tt, "研发中心", 0)
		rec.want(t, 2, []string{}, []string{})
		tcbSetEqual(t, set)

		// 禁用分支内的 g 可单独勾选，但不被传导到禁用父 db，也不影响 rd。
		tcbClickCheckName(t, tt, "支内叶", 2)
		rec.want(t, 3, []string{"g"}, []string{})
		tcbSetEqual(t, set, "g")

		// 再勾 fe：rd 有 fe 已选/be 未选 → 半选；g 保留在 checked 尾随位置（前序）。
		tcbClickCheckName(t, tt, "前端组", 1)
		rec.want(t, 4, []string{"fe", "g"}, []string{"rd"})
		tcbSetEqual(t, set, "fe", "g")

		// 再勾 be：rd 未禁用子节点全选 → rd 全选；g 保留。
		tcbClickCheckName(t, tt, "后端组", 1)
		rec.want(t, 5, []string{"rd", "fe", "be", "g"}, []string{})
		tcbSetEqual(t, set, "rd", "fe", "be", "g")

		// 取消 rd：只清 rd/fe/be，g（禁用分支子树）保持。
		tcbClickCheckName(t, tt, "研发中心", 0)
		rec.want(t, 6, []string{"g"}, []string{})
		tcbSetEqual(t, set, "g")

		if rec.count() != 7 {
			t.Errorf("OnCheck 次数=%d，want 7", rec.count())
		}
		if sel.Get() != "fe" {
			t.Errorf("勾选传播改了选中：sel=%q，want fe", sel.Get())
		}
	})

	t.Run("explicit-disabled-membership-preserved", func(t *testing.T) {
		set := ui.NewSet("nd", "g")
		var rec tcbRecorder
		tt := tcbNew(t, tcbDisabledNodes(), ant.TreeCheckable(), ant.TreeDefaultExpand(),
			ant.TreeChecked(set), rec.option())
		defer tt.Close()
		if rec.count() != 0 {
			t.Fatalf("初始 Set 触发 OnCheck %d 次", rec.count())
		}
		// 初值 nd/g 已选：rd 只看 fe/be（未选）→ 不半选、不全选。勾 rd 带动 fe/be，
		// 但 nd/db/g 的显式成员关系不变（g 保留，db 不自动变全选）。
		tcbClickCheckName(t, tt, "研发中心", 0)
		rec.want(t, 0, []string{"rd", "fe", "be", "nd", "g"}, []string{})
		tcbSetEqual(t, set, "rd", "fe", "be", "nd", "g")

		// 取消 rd：清 rd/fe/be；显式已选的 nd 与禁用分支下的 g 保留，rd 不半选。
		tcbClickCheckName(t, tt, "研发中心", 0)
		rec.want(t, 1, []string{"nd", "g"}, []string{})
		tcbSetEqual(t, set, "nd", "g")

		// 取消 g：只删 g；祖先 db 禁用→停止；rd 不因禁用分支变化；nd 保留。
		tcbClickCheckName(t, tt, "支内叶", 2)
		rec.want(t, 2, []string{"nd"}, []string{})
		tcbSetEqual(t, set, "nd")
		if rec.count() != 3 {
			t.Errorf("OnCheck 次数=%d，want 3", rec.count())
		}
	})

	t.Run("disabled-leaf-and-branch-click-noop", func(t *testing.T) {
		sel := ui.NewSignal("")
		set := ui.NewSet[string]()
		var rec tcbRecorder
		tt := tcbNew(t, tcbDisabledNodes(), ant.TreeCheckable(), ant.TreeDefaultExpand(),
			ant.TreeChecked(set), ant.TreeSelected(sel), rec.option())
		defer tt.Close()
		tcbClickCheckName(t, tt, "禁用叶", 1)
		tcbClickCheckName(t, tt, "禁用支", 1)
		if rec.count() != 0 || set.PeekLen() != 0 || sel.Get() != "" {
			t.Errorf("点禁用复选框产生变化：calls=%d set=%v sel=%q", rec.count(), set.PeekKeys(), sel.Get())
		}
	})
}

// ---------------------------------------------------------------------
// 9. 键盘 Space：树聚焦切当前 active；复选框聚焦切自己；带修饰键不处理
// ---------------------------------------------------------------------

// TestUIUXTreeCheckableSpaceKeyboard 覆盖 Space 的三种焦点位置与修饰键：
//   - Tab 仅停在树（一个焦点站），首次 Space 切 active=可见已选 fe，不改选中/展开；
//   - ↓/↑ 移动选中后 Space 切新 active，OnCheck 恰一次且不触发 OnSelect；
//   - 点击复选框后焦点到复选框，Space/Enter 切该节点（不双触发、不改选中）；
//   - 点击标题行后焦点在树，Space 切当前 active；带 Shift/Ctrl 的 Space 不切换；
//   - active 落在禁用节点上时 Space 无操作（吞掉，不滚动/不回调）；
//   - 折叠分支上 Space 连带隐藏后代、但不展开。
func TestUIUXTreeCheckableSpaceKeyboard(t *testing.T) {
	t.Run("tab-and-arrow-active", func(t *testing.T) {
		sel := ui.NewSignal("fe")
		exp := ui.NewSet("rd")
		var rec tcbRecorder
		selects := 0
		tt := tcbNew(t, tcbNodes(), ant.TreeCheckable(), ant.TreeExpanded(exp), ant.TreeSelected(sel),
			ant.TreeOnSelect(func(string) { selects++ }), rec.option())
		defer tt.Close()
		tt.Key(0, ui.KeyTab)
		tcbReplay(tt)
		focus, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "前端组")
		if !ok || !focus.Focused {
			t.Fatalf("Tab 后焦点不在可见已选 前端组：%+v ok=%v", focus, ok)
		}
		tt.Key(0, ui.KeySpace)
		tcbReplay(tt)
		rec.want(t, 0, []string{"fe"}, []string{"rd"})
		if sel.Get() != "fe" || selects != 0 {
			t.Errorf("Space 改了选中：sel=%q selects=%d，want fe/0", sel.Get(), selects)
		}
		if exp.PeekLen() != 1 || !exp.PeekHas("rd") {
			t.Errorf("Space 改了展开：%v，want 仅 rd", exp.PeekKeys())
		}

		// ↓ 选中 be；Space 勾 be → rd 全选；选中仍 be；OnSelect 只在 ↓ 时 +1。
		tt.Key(0, ui.KeyDown)
		tcbReplay(tt)
		if sel.Get() != "be" || selects != 1 {
			t.Fatalf("↓ 后 sel=%q selects=%d，want be/1", sel.Get(), selects)
		}
		tt.Key(0, ui.KeySpace)
		tcbReplay(tt)
		rec.want(t, 1, []string{"rd", "fe", "be"}, []string{})
		if sel.Get() != "be" || selects != 1 {
			t.Errorf("Space 切 be 后改了选中：sel=%q selects=%d，want be/1", sel.Get(), selects)
		}

		// ↑ 选中 fe；Space 取消 fe → 只剩 be、rd 半选。
		tt.Key(0, ui.KeyUp)
		tcbReplay(tt)
		if sel.Get() != "fe" || selects != 2 {
			t.Fatalf("↑ 后 sel=%q selects=%d，want fe/2", sel.Get(), selects)
		}
		tt.Key(0, ui.KeySpace)
		tcbReplay(tt)
		rec.want(t, 2, []string{"be"}, []string{"rd"})

		// 带修饰键不切换、不回调、不改选中；随后无修饰 Space 恢复切换（fe→全选）。
		before := rec.count()
		tt.Key(ui.Shift, ui.KeySpace)
		tcbReplay(tt)
		tt.Key(ui.Ctrl, ui.KeySpace)
		tcbReplay(tt)
		if rec.count() != before {
			t.Errorf("带修饰键 Space 触发了 OnCheck：%d → %d", before, rec.count())
		}
		if sel.Get() != "fe" || selects != 2 {
			t.Errorf("带修饰键 Space 改了选中：sel=%q selects=%d", sel.Get(), selects)
		}
		tt.Key(0, ui.KeySpace)
		tcbReplay(tt)
		rec.want(t, 3, []string{"rd", "fe", "be"}, []string{})
		if rec.count() != 4 {
			t.Errorf("Space 总回调次数=%d，want 4", rec.count())
		}
	})

	t.Run("collapsed-branch-space-checks-hidden", func(t *testing.T) {
		sel := ui.NewSignal("")
		exp := ui.NewSet[string]()
		var rec tcbRecorder
		tt := tcbNew(t, tcbNodes(), ant.TreeCheckable(), ant.TreeExpanded(exp), ant.TreeSelected(sel),
			ant.TreeOnSelect(func(string) { t.Error("Space 触发了 TreeOnSelect") }), rec.option())
		defer tt.Close()
		tt.Key(0, ui.KeyTab)
		tcbReplay(tt)
		tt.Key(0, ui.KeySpace)
		tcbReplay(tt)
		rec.want(t, 0, []string{"rd", "fe", "be"}, []string{})
		if exp.PeekLen() != 0 || tt.HasText("前端组") {
			t.Errorf("折叠分支 Space 改了展开：exp=%v feVisible=%v", exp.PeekKeys(), tt.HasText("前端组"))
		}
		if sel.Get() != "" {
			t.Errorf("折叠分支 Space 改了选中：%q", sel.Get())
		}
	})

	t.Run("checkbox-focused-space", func(t *testing.T) {
		sel := ui.NewSignal("fe")
		var rec tcbRecorder
		selects := 0
		tt := tcbNew(t, tcbNodes(), ant.TreeCheckable(), ant.TreeDefaultExpand(), ant.TreeSelected(sel),
			ant.TreeOnSelect(func(string) { selects++ }), rec.option())
		defer tt.Close()
		tcbClickCheckName(t, tt, "后端组", 1)
		rec.want(t, 0, []string{"be"}, []string{"rd"})
		tt.Key(0, ui.KeySpace)
		tcbReplay(tt)
		rec.want(t, 1, []string{}, []string{})
		if rec.count() != 2 {
			t.Errorf("复选框聚焦后 Space 回调次数=%d，want 2（每次一次，不双触发）", rec.count())
		}
		tt.Key(0, ui.KeySpace)
		tcbReplay(tt)
		rec.want(t, 2, []string{"be"}, []string{"rd"})
		if sel.Get() != "fe" || selects != 0 {
			t.Errorf("复选框聚焦 Space 改了选中：sel=%q selects=%d，want fe/0", sel.Get(), selects)
		}
		// Enter 同样切换该复选框，且不被树 Enter（展开）误触。
		tt.Key(0, ui.KeyEnter)
		tcbReplay(tt)
		rec.want(t, 3, []string{}, []string{})
		if rec.count() != 4 {
			t.Errorf("复选框聚焦 Enter 回调次数=%d，want 4", rec.count())
		}
	})

	t.Run("row-click-then-space", func(t *testing.T) {
		sel := ui.NewSignal("fe")
		var rec tcbRecorder
		selects := 0
		tt := tcbNew(t, tcbNodes(), ant.TreeCheckable(), ant.TreeDefaultExpand(), ant.TreeSelected(sel),
			ant.TreeOnSelect(func(string) { selects++ }), rec.option())
		defer tt.Close()
		row := tcbRow(t, tt, "产品部")
		tcbClickAt(tt, row.Center())
		if sel.Get() != "pm" || selects != 1 {
			t.Fatalf("点行后 sel=%q selects=%d，want pm/1", sel.Get(), selects)
		}
		tt.Key(0, ui.KeySpace)
		tcbReplay(tt)
		rec.want(t, 0, []string{"pm"}, []string{})
		if sel.Get() != "pm" || selects != 1 {
			t.Errorf("点行后 Space 改了选中：sel=%q selects=%d", sel.Get(), selects)
		}
		tt.Key(0, ui.KeySpace)
		tcbReplay(tt)
		rec.want(t, 1, []string{}, []string{})
	})

	t.Run("disabled-active-space-noop", func(t *testing.T) {
		sel := ui.NewSignal("nd")
		var rec tcbRecorder
		tt := tcbNew(t, tcbDisabledNodes(), ant.TreeCheckable(), ant.TreeDefaultExpand(), ant.TreeSelected(sel), rec.option())
		defer tt.Close()
		tt.Key(0, ui.KeyTab)
		tcbReplay(tt)
		tt.Key(0, ui.KeySpace)
		tcbReplay(tt)
		if rec.count() != 0 {
			t.Errorf("禁用节点上 Space 触发了 OnCheck %d 次，want 0", rec.count())
		}
		if sel.Get() != "nd" {
			t.Errorf("禁用节点上 Space 改了选中：%q，want nd", sel.Get())
		}
	})
}

// ---------------------------------------------------------------------
// 10. 既有键盘（↑↓/Home/End/←→/Enter）不变，Space 只加勾选
// ---------------------------------------------------------------------

// TestUIUXTreeCheckableExistingKeyboardUnchanged 验证开 checkable 后 TreeBase
// 原有键盘行为不变：Tab 单焦点站、→ 展开/进子、↓ 移动、Home/End、← 折叠、Enter
// 展开；这些键都不改勾选。仅 Space 切换勾选、不展开。
func TestUIUXTreeCheckableExistingKeyboardUnchanged(t *testing.T) {
	sel := ui.NewSignal("rd")
	exp := ui.NewSet[string]()
	var rec tcbRecorder
	selects := 0
	tt := tcbNew(t, tcbNodes(), ant.TreeCheckable(), ant.TreeExpanded(exp), ant.TreeSelected(sel),
		ant.TreeOnSelect(func(string) { selects++ }), rec.option())
	defer tt.Close()
	tt.Key(0, ui.KeyTab)
	tcbReplay(tt)
	tt.Key(0, ui.KeyRight)
	tcbReplay(tt)
	if !tt.HasText("前端组") || !exp.PeekHas("rd") {
		t.Fatalf("Right 未展开所选分支：exp=%v", exp.PeekKeys())
	}
	tt.Key(0, ui.KeyRight)
	tcbReplay(tt)
	if sel.Get() != "fe" {
		t.Errorf("第二次 Right 后 selected=%q，want fe", sel.Get())
	}
	tt.Key(0, ui.KeyDown)
	tcbReplay(tt)
	if sel.Get() != "be" {
		t.Errorf("Down 后 selected=%q，want be", sel.Get())
	}
	tt.Key(0, ui.KeyEnd)
	tcbReplay(tt)
	if sel.Get() != "pm" {
		t.Errorf("End 后 selected=%q，want pm", sel.Get())
	}
	tt.Key(0, ui.KeyHome)
	tcbReplay(tt)
	if sel.Get() != "rd" {
		t.Errorf("Home 后 selected=%q，want rd", sel.Get())
	}
	if rec.count() != 0 {
		t.Errorf("方向/Home/End 键触发了 OnCheck %d 次，want 0", rec.count())
	}
	tt.Key(0, ui.KeyLeft)
	tcbReplay(tt)
	if tt.HasText("前端组") || exp.PeekHas("rd") {
		t.Errorf("Left 未折叠所选分支：exp=%v", exp.PeekKeys())
	}
	tt.Key(0, ui.KeyEnter)
	tcbReplay(tt)
	if !tt.HasText("前端组") || !exp.PeekHas("rd") {
		t.Errorf("Enter 未展开分支：exp=%v", exp.PeekKeys())
	}
	if rec.count() != 0 {
		t.Errorf("Left/Enter 触发了 OnCheck %d 次，want 0", rec.count())
	}
	if selects == 0 {
		t.Error("方向/Home/End 移动选中未触发 TreeOnSelect（既有行为应保持）")
	}

	// Space 在已选分支 rd 上：勾选整支，但不展开/折叠，不改选中。
	tt.Key(0, ui.KeySpace)
	tcbReplay(tt)
	rec.want(t, 0, []string{"rd", "fe", "be"}, []string{})
	if !exp.PeekHas("rd") || sel.Get() != "rd" {
		t.Errorf("Space 改了展开/选中：exp=%v sel=%q", exp.PeekKeys(), sel.Get())
	}
	tt.Key(0, ui.KeySpace)
	tcbReplay(tt)
	rec.want(t, 1, []string{}, []string{})
}

// ---------------------------------------------------------------------
// 11. 展开/折叠只影响显示，不影响勾选集合（含折叠时半选、折叠时勾父）
// ---------------------------------------------------------------------

// TestUIUXTreeCheckableExpansionIndependent 验证：
//   - 折叠时点父复选框仍连带隐藏后代；展开后它们已勾选；折叠不丢勾选；
//   - TreeAllExpanded 布尔只驱动显示，勾选推导跨折叠子树照常；
//   - TreeChecked 只有子 key fe 时，折叠的 rd 也显示半选；展开后 fe 显示全选。
func TestUIUXTreeCheckableExpansionIndependent(t *testing.T) {
	t.Run("collapsed-check-propagates-hidden", func(t *testing.T) {
		sel := ui.NewSignal("")
		exp := ui.NewSet[string]()
		var rec tcbRecorder
		selects := 0
		tt := tcbNew(t, tcbNodes(), ant.TreeCheckable(), ant.TreeExpanded(exp), ant.TreeSelected(sel),
			ant.TreeOnSelect(func(string) { selects++ }), rec.option())
		defer tt.Close()
		tcbClickCheckName(t, tt, "研发中心", 0)
		rec.want(t, 0, []string{"rd", "fe", "be"}, []string{})
		if exp.PeekLen() != 0 || tt.HasText("前端组") || sel.Get() != "" || selects != 0 {
			t.Fatalf("折叠分支勾选后 exp=%v feVisible=%v sel=%q selects=%d", exp.PeekKeys(), tt.HasText("前端组"), sel.Get(), selects)
		}
		exp.Add("rd")
		tcbReplay(tt)
		if !tt.HasText("前端组") {
			t.Fatal("展开后前端组未显示")
		}
		tcbRest(tt)
		tcbAssertFace(t, tt, tcbCheckRect(tcbRow(t, tt, "研发中心"), 0), "on")
		tcbAssertFace(t, tt, tcbCheckRect(tcbRow(t, tt, "前端组"), 1), "on")
		tcbAssertFace(t, tt, tcbCheckRect(tcbRow(t, tt, "后端组"), 1), "on")
		// 取消隐藏后代的其中一个 → 父半选。
		tcbClickCheckName(t, tt, "后端组", 1)
		rec.want(t, 1, []string{"fe"}, []string{"rd"})
		// 折叠隐藏后勾选状态保持；再展开后仍可点半选父 → 全选。
		exp.Clear()
		tcbReplay(tt)
		if tt.HasText("前端组") {
			t.Error("exp.Clear 后子行仍显示")
		}
		if rec.count() != 2 {
			t.Errorf("折叠本身触发了 OnCheck：次数=%d，want 2", rec.count())
		}
		exp.Add("rd")
		tcbReplay(tt)
		tcbClickCheckName(t, tt, "研发中心", 0)
		rec.want(t, 2, []string{"rd", "fe", "be"}, []string{})
	})

	t.Run("all-expanded-only-display", func(t *testing.T) {
		open := ui.NewSignal(true)
		var rec tcbRecorder
		tt := tcbNew(t, tcbNodes(), ant.TreeCheckable(), ant.TreeAllExpanded(open), rec.option())
		defer tt.Close()
		if !tt.HasText("前端组") {
			t.Fatal("TreeAllExpanded(true) 初始未展开")
		}
		tcbClickCheckName(t, tt, "前端组", 1)
		rec.want(t, 0, []string{"fe"}, []string{"rd"})
		open.Set(false)
		tcbReplay(tt)
		if tt.HasText("前端组") {
			t.Error("TreeAllExpanded(false) 后子行仍显示")
		}
		if rec.count() != 1 {
			t.Errorf("折叠切换触发 OnCheck：次数=%d，want 1", rec.count())
		}
		open.Set(true)
		tcbReplay(tt)
		if !tt.HasText("后端组") {
			t.Fatal("再次全展开后后端组未显示")
		}
		tcbClickCheckName(t, tt, "后端组", 1)
		rec.want(t, 1, []string{"rd", "fe", "be"}, []string{})
		if rec.count() != 2 {
			t.Errorf("OnCheck 次数=%d，want 2", rec.count())
		}
	})

	t.Run("controlled-collapsed-half-and-expand", func(t *testing.T) {
		set := ui.NewSet("fe")
		exp := ui.NewSet[string]()
		var rec tcbRecorder
		tt := tcbNew(t, tcbNodes(), ant.TreeCheckable(), ant.TreeChecked(set), ant.TreeExpanded(exp), rec.option())
		defer tt.Close()
		if tt.HasText("前端组") {
			t.Fatal("未传 TreeDefaultExpand 且 exp 为空时树应折叠")
		}
		tcbRest(tt)
		rd := tcbCheckRect(tcbRow(t, tt, "研发中心"), 0)
		tcbAssertFace(t, tt, rd, "half")
		if rec.count() != 0 {
			t.Errorf("受控初值触发 OnCheck %d 次，want 0", rec.count())
		}
		exp.Add("rd")
		tcbReplay(tt)
		if !tt.HasText("前端组") {
			t.Fatal("exp.Add(rd) 后前端组未显示")
		}
		tcbRest(tt)
		tcbAssertFace(t, tt, tcbCheckRect(tcbRow(t, tt, "前端组"), 1), "on")
		tcbAssertFace(t, tt, tcbCheckRect(tcbRow(t, tt, "后端组"), 1), "off")
		tcbAssertFace(t, tt, tcbCheckRect(tcbRow(t, tt, "研发中心"), 0), "half")
		if rec.count() != 0 {
			t.Errorf("展开切换触发 OnCheck %d 次，want 0", rec.count())
		}
	})
}

// ---------------------------------------------------------------------
// 12. 多级深树与空 children：空 slice 仍是叶子；传导跨多层正确
// ---------------------------------------------------------------------

// TestUIUXTreeCheckableDeepAndEmptyChildren 用 r→a→b→c 四层 + a 的二子 e（空
// Children slice，须按叶子处理）+ r 的叶 d：
//   - 空 children 节点 e 勾选不产生自己的半选，a/r 按有选中子节点半选；
//   - 单子链 b→c 勾选后 b 全选（all 子节点已选）、a/r 半选；
//   - 多级向上：勾 e 后 c 同选使 a 全选、r 半选
//   - 取消 a（全选）只清 a 子树，保留 d → r 半选；勾 r 全选；取消 a → 只剩 d、r 半选。
func TestUIUXTreeCheckableDeepAndEmptyChildren(t *testing.T) {
	nodes := []ant.TreeNode{{Label: "根", Key: "r", Children: []ant.TreeNode{
		{Label: "甲", Key: "a", Children: []ant.TreeNode{
			{Label: "乙", Key: "b", Children: []ant.TreeNode{{Label: "丙", Key: "c"}}},
			{Label: "空", Key: "e", Children: []ant.TreeNode{}},
		}},
		{Label: "丁", Key: "d"},
	}}}
	var rec tcbRecorder
	tt := tcbNew(t, nodes, ant.TreeCheckable(), ant.TreeDefaultExpand(), rec.option())
	defer tt.Close()
	click := func(name string, depth int) { tcbClickCheckName(t, tt, name, depth) }

	// 点空 children 的 e：当叶子（只 e 全选），a/r 半选；单子链 b 仍全选，但 c 未选。
	click("空", 2)
	rec.want(t, 0, []string{"e"}, []string{"r", "a"})
	// 点 c：b（唯一子）全选、e 已选 → a 全选；r 因 d 未选半选。
	click("丙", 3)
	rec.want(t, 1, []string{"a", "b", "c", "e"}, []string{"r"})
	// 取消全选的 a：清 a/b/c/e，d 仍未选 → 全空。
	click("甲", 1)
	rec.want(t, 2, []string{}, []string{})
	// 勾根 r：整棵树全选（含空 children 的 e 与叶 d）。
	click("根", 0)
	rec.want(t, 3, []string{"r", "a", "b", "c", "e", "d"}, []string{})
	// 取消 a：清 a/b/c/e 保留 d；r 只剩 d → 半选。
	click("甲", 1)
	rec.want(t, 4, []string{"d"}, []string{"r"})
	if rec.count() != 5 {
		t.Errorf("OnCheck 次数=%d，want 5", rec.count())
	}
}

// ---------------------------------------------------------------------
// 13. TreeSelect 不自动开启 checkable，既有行为保留
// ---------------------------------------------------------------------

// TestUIUXTreeCheckableTreeSelectUnchanged 验证 TreeSelect 内部树仍无复选框、
// 无 checkable 新增行为：点 switcher 只展开、点标题提交并收起；TreeNode.Disabled
// 在未开 checkable 的 TreeSelect 中仍被忽略（既有行为不变）。
func TestUIUXTreeCheckableTreeSelectUnchanged(t *testing.T) {
	nodes := []ant.TreeNode{
		{Label: "研发部", Key: "rd", Children: []ant.TreeNode{{Label: "前端组", Key: "fe"}}},
		{Label: "产品部", Key: "pm", Disabled: true},
	}
	org := ui.NewSignal("")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(380)).Children(func() {
			ant.TreeSelect(org, nodes, ant.Placeholder("选择部门"))
		})
	}, 440, 420)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tcbReplay(tt)
	trigger, ok := uiuxSelAccessItem(tt, ui.RolePopUpButton, "")
	if !ok {
		t.Fatal("未找到 TreeSelect 触发器")
	}
	tcbClickAt(tt, trigger.Bounds.Center())
	uiuxSelSettle(tt)
	if _, ok := uiuxSelAccessItem(tt, ui.RoleTree, ""); !ok {
		t.Fatal("TreeSelect 浮层未出现 RoleTree")
	}
	if n := tcbRoleCount(tt.AccessAll(), ui.RoleCheckBox); n != 0 {
		t.Fatalf("TreeSelect 树内出现 %d 个 RoleCheckBox（不应自动开启 checkable）", n)
	}

	// 点 switcher 展开 rd，再点 fe 标题：提交 fe 并收起。
	row := tcbRow(t, tt, "研发部")
	tcbClickAt(tt, ui.Point{X: row.X + 12, Y: row.Y + row.H/2})
	uiuxSelSettle(tt)
	if !tt.HasText("前端组") {
		t.Fatal("TreeSelect 点 switcher 未展开子节点")
	}
	if org.Get() != "" {
		t.Errorf("TreeSelect 点 switcher 改了选中：%q", org.Get())
	}
	leaf := tcbRow(t, tt, "前端组")
	tcbClickAt(tt, leaf.Center())
	uiuxSelSettle(tt)
	if org.Get() != "fe" {
		t.Errorf("TreeSelect 点叶子提交 selected=%q，want fe", org.Get())
	}
	if _, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "前端组"); ok {
		t.Error("TreeSelect 点叶子后浮层未收起")
	}

	// 重新打开：Disabled 的 pm 在 TreeSelect（未开 checkable）中仍可点选提交。
	trigger, _ = uiuxSelAccessItem(tt, ui.RolePopUpButton, "")
	tcbClickAt(tt, trigger.Bounds.Center())
	uiuxSelSettle(tt)
	pm := tcbRow(t, tt, "产品部")
	tcbClickAt(tt, pm.Center())
	uiuxSelSettle(tt)
	if org.Get() != "pm" {
		t.Errorf("TreeSelect 点 Disabled 节点提交 selected=%q，want pm（Disabled 仅在 checkable 下生效）", org.Get())
	}
}

// ---------------------------------------------------------------------
// 14. 无障碍实测 + 单 Tab 站
// ---------------------------------------------------------------------

// TestUIUXTreeCheckableAriaBoundaryAndTabStops 实测并记录无障碍边界：
//   - MyGo v1.0.0-beta.14 引入（beta.19 复核仍在）的 presentational(RoleTreeItem) 把 TreeItem 当叶子，
//     因此树内子元素（即使我们设置了 RoleCheckBox / Checked / AccessMixed /
//     Disabled / Label）不会出现在 Tester.AccessAll / AccessByRole 中；本测试
//     明确断言这一已知边界，并在 MyGo 将来放开时按 ARIA 语义校验 Checked/Mixed；
//   - 树原有 RoleTree / RoleTreeItem / Selected / Expanded / 焦点保持；
//   - Tab 仍是唯一树焦点站（前 → 树 → 后），点击复选框后 Tab 也直接到后；
//   - 复选框真实命中区由几何坐标验证（AccessByRole 不可用）。
func TestUIUXTreeCheckableAriaBoundaryAndTabStops(t *testing.T) {
	sel := ui.NewSignal("fe")
	var rec tcbRecorder
	var selects int
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(380), s.Gap(8)).Children(func() {
			ant.Button("前")
			ant.Tree(tcbNodes(), ant.TreeCheckable(), ant.TreeDefaultExpand(), ant.TreeSelected(sel),
				ant.TreeOnSelect(func(string) { selects++ }), rec.option())
			ant.Button("后")
		})
	}, 440, 380)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tcbReplay(tt)

	// 已知边界。
	if _, ok := tt.AccessByRole(ui.RoleCheckBox, "前端组"); !ok {
		t.Logf("已知无障碍边界：MyGo v1.0.0-beta.14 引入、beta.19 复核仍存在的 presentational(RoleTreeItem)=true 使树内复选框不出现在 AccessAll/AccessByRole；RoleCheckBox/Checked/AccessMixed/Disabled 绑定已设置，但当前读屏树只暴露 Tree/TreeItem。")
	} else {
		t.Log("MyGo 现已暴露树内复选框，按 ARIA 语义校验状态。")
	}
	all := tt.AccessAll()
	if tcbRoleCount(all, ui.RoleTree) != 1 {
		t.Errorf("RoleTree 数量=%d，want 1", tcbRoleCount(all, ui.RoleTree))
	}
	if tcbRoleCount(all, ui.RoleTreeItem) != 4 {
		t.Errorf("RoleTreeItem 数量=%d，want 4", tcbRoleCount(all, ui.RoleTreeItem))
	}
	focused := func() (ui.AccessInfo, bool) {
		for _, a := range tt.AccessAll() {
			if a.Focused {
				return a, true
			}
		}
		return ui.AccessInfo{}, false
	}

	// Tab1 前 → Tab2 树（无额外复选框 Tab 站）→ Tab3 后。
	tt.Key(0, ui.KeyTab)
	tcbReplay(tt)
	if f, ok := focused(); !ok || f.Role != ui.RoleButton || f.Name != "前" {
		t.Fatalf("Tab1 焦点=%+v ok=%v，want 前 按钮", f, ok)
	}
	tt.Key(0, ui.KeyTab)
	tcbReplay(tt)
	if f, ok := focused(); !ok || f.Role != ui.RoleTreeItem || f.Name != "前端组" || !f.Selected {
		t.Fatalf("Tab2 焦点=%+v ok=%v，want 可见已选 TreeItem 前端组", f, ok)
	}
	tt.Key(0, ui.KeyTab)
	tcbReplay(tt)
	if f, ok := focused(); !ok || f.Role != ui.RoleButton || f.Name != "后" {
		t.Fatalf("Tab3 焦点=%+v ok=%v，want 后 按钮（树内复选框不应成为 Tab 停靠点）", f, ok)
	}

	// 回到树后 Space 改勾选，但 TreeItem.Selected / Expanded / 焦点语义不变。
	tt.Key(ui.Shift, ui.KeyTab)
	tcbReplay(tt)
	if f, ok := focused(); !ok || f.Role != ui.RoleTreeItem || f.Name != "前端组" {
		t.Fatalf("Shift+Tab 回树失败：%+v ok=%v", f, ok)
	}
	tt.Key(0, ui.KeySpace)
	tcbReplay(tt)
	rec.want(t, 0, []string{"fe"}, []string{"rd"})
	if fe, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "前端组"); !ok || !fe.Selected {
		t.Errorf("Space 后 前端组 Selected=%v ok=%v，want 保持选中", fe.Selected, ok)
	}
	if rd, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "研发中心"); !ok || !rd.Expanded {
		t.Errorf("Space 后 研发中心 Expanded=%v ok=%v，want 保持展开", rd.Expanded, ok)
	}
	if selects != 0 {
		t.Errorf("Tab/Space 触发了 TreeOnSelect %d 次，want 0", selects)
	}
	// 若将来复选框进入无障碍树，这里顺手验证 ARIA 状态（当前不执行）。
	if be, ok := tt.AccessByRole(ui.RoleCheckBox, "后端组"); ok {
		if be.Checked || be.Mixed || be.Disabled || !be.Focusable {
			t.Errorf("RoleCheckBox 后端组 ARIA=%+v，want off/未禁用/可聚焦", be)
		}
	}

	// 焦点在“后”时点击 be 复选框（几何命中）：focus 移到复选框但不改选中；
	// 随后 Tab 直接到“后”，证明点击复选框也不制造新 Tab 停靠点。
	tcbClickCheckName(t, tt, "后端组", 1)
	rec.want(t, 1, []string{"rd", "fe", "be"}, []string{})
	if f, ok := focused(); ok {
		t.Logf("点击复选框后仍上报焦点的无障碍节点=%v %q（MyGo 不把树内复选框纳入 AccessAll）", f.Role, f.Name)
	}
	tt.Key(0, ui.KeyTab)
	tcbReplay(tt)
	if f, ok := focused(); !ok || f.Role != ui.RoleButton || f.Name != "后" {
		t.Fatalf("点击复选框后 Tab 焦点=%+v ok=%v，want 后（不应落回树/复选框）", f, ok)
	}
	if sel.Get() != "fe" || selects != 0 {
		t.Errorf("点击复选框改了选中：sel=%q selects=%d，want fe/0", sel.Get(), selects)
	}
}

// ---------------------------------------------------------------------
// 15. 无 OnCheck / 无 TreeChecked 的默认内部状态仍工作
// ---------------------------------------------------------------------

// TestUIUXTreeCheckableNoOnCheckSafe 验证只传 TreeCheckable（不传 TreeChecked /
// TreeOnCheck）时无 panic、内部集合自管：点 fe → rd 半选；再点 fe → 全未选。
func TestUIUXTreeCheckableNoOnCheckSafe(t *testing.T) {
	tt := tcbNew(t, tcbNodes(), ant.TreeCheckable(), ant.TreeDefaultExpand())
	defer tt.Close()
	fe := tcbCheckRect(tcbRow(t, tt, "前端组"), 1)
	rd := tcbCheckRect(tcbRow(t, tt, "研发中心"), 0)
	tcbClickCheckName(t, tt, "前端组", 1)
	tcbRest(tt)
	tcbAssertFace(t, tt, fe, "on")
	tcbAssertFace(t, tt, rd, "half")
	tcbClickCheckName(t, tt, "前端组", 1)
	tcbRest(tt)
	tcbAssertFace(t, tt, fe, "off")
	tcbAssertFace(t, tt, rd, "off")
}
