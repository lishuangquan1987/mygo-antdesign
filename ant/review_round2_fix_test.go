package ant_test

import (
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// MyGo platform.AccessStates 的位值（internal 包，ui 未再导出）：
// AccessFocusable=1, AccessDisabled=2, AccessChecked=4, AccessMixed=8。
const (
	accessChecked = 4
	accessMixed   = 8
)

func rectOrFail(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(name)
	if !ok {
		t.Fatalf("找不到元素 %q", name)
	}
	return r
}

func diffPixels(a, b image.Image) int {
	if a == nil || b == nil {
		return 0
	}
	ab, bb := a.Bounds(), b.Bounds()
	if ab != bb {
		return -1
	}
	n := 0
	for y := ab.Min.Y; y < ab.Max.Y; y++ {
		for x := ab.Min.X; x < ab.Max.X; x++ {
			ar, ag, abl, aa := a.At(x, y).RGBA()
			br, bg, bbl, ba := b.At(x, y).RGBA()
			if ar != br || ag != bg || abl != bbl || aa != ba {
				n++
			}
		}
	}
	return n
}

// TestFormItemRetainsLayoutWhenBuiltLater Form 的布局上下文（这里用最明显的
// 横向布局检测）必须跟随 ui.Show / ui.Dynamic 延迟创建的 FormItem，不能退回
// 纵向布局：标签与控件应仍在同一行、控件起点仍为标签列宽。
func TestFormItemRetainsLayoutWhenBuiltLater(t *testing.T) {
	for _, mode := range []string{"Show", "Dynamic"} {
		t.Run(mode, func(t *testing.T) {
			late := ui.NewSignal(false)
			view := func() {
				ant.Apply(ant.Light())
				ant.Form(func() {
					ant.FormItem("字段A", func() {
						ant.TextInput(ui.NewSignal(""), ant.AriaLabel("输入A"))
					})
					if mode == "Show" {
						ui.Show(late.Get, func() {
							ant.FormItem("动态项", func() {
								ant.TextInput(ui.NewSignal(""), ant.AriaLabel("动态输入"))
							})
						})
					} else {
						ui.Dynamic(func() {
							if late.Get() {
								ant.FormItem("动态项", func() {
									ant.TextInput(ui.NewSignal(""), ant.AriaLabel("动态输入"))
								})
							}
						})
					}
				}, ant.FormLayout(ant.FormLayoutHorizontal), ant.FormLabelWidth(10))
			}
			tt := ui.NewTester(view, 520, 360)
			tt.Frame()
			late.Set(true)
			tt.Frame()
			first := rectOrFail(t, tt, "字段A")
			firstInput := rectOrFail(t, tt, "输入A")
			lateLabel := rectOrFail(t, tt, "动态项")
			lateInput := rectOrFail(t, tt, "动态输入")
			// 同行判定看是否掉到标签下一行，而非顶边 y 差为 0：横向 Row 内
			// labelRow 高 = ControlHeight（32px）、文字居中，Linux CJK 字体行高
			// 较大时文字节点顶边会比 32px 高的输入框顶边低 2~4px；而退回纵向
			// 布局时输入框顶边至少比标签顶边低「标签行高 + 间距」（>= lbl.H）。
			if dy := lateInput.Y - lateLabel.Y; dy < -1 || dy >= lateLabel.H {
				t.Fatalf("延迟 FormItem 的标签 y=%.2f 与控件 y=%.2f 不在同一行（横向布局丢失）", lateLabel.Y, lateInput.Y)
			}
			if dx := lateInput.X - firstInput.X; dx < -0.5 || dx > 0.5 {
				t.Fatalf("延迟 FormItem 控件起点 x=%.2f 与首项 x=%.2f 不一致（FormLabelWidth 未生效）", lateInput.X, firstInput.X)
			}
			if lateLabel.Y <= first.Y {
				t.Fatalf("延迟 FormItem 位于首项之前: late=%.2f first=%.2f", lateLabel.Y, first.Y)
			}
		})
	}
}

// TestCheckboxGroupIncludesLateBuiltChildren 组内分组（父级选值上下文）必须能
// 找到 ui.Show / ui.Dynamic 延迟构建的子复选框：主框能全选它、聚合状态也把
// 它算进去，分支收走后又要从聚合里移除。
func TestCheckboxGroupIncludesLateBuiltChildren(t *testing.T) {
	show := ui.NewSignal(false)
	base, late := ui.NewSignal(false), ui.NewSignal(false)
	view := func() {
		ant.Apply(ant.Light())
		ant.CheckboxGroup("全选组", func() {
			ant.Checkbox(base, "静态项")
			ui.Show(show.Get, func() {
				ant.Checkbox(late, "动态项")
			})
		})
	}
	tt := ui.NewTester(view, 380, 280)
	tt.Frame()
	show.Set(true)
	tt.Frame()
	if !tt.HasText("动态项") {
		t.Fatal("动态子复选框未渲染")
	}
	if err := tt.Click("全选组"); err != nil {
		t.Fatalf("点主框失败: %v", err)
	}
	tt.Frame()
	if !base.Peek() || !late.Peek() {
		t.Fatalf("主框全选后 base=%v late=%v，延迟子项没有登记进组", base.Peek(), late.Peek())
	}
	// 收走动态分支：注销后主框切换不应再动它。
	show.Set(false)
	tt.Frame()
	if err := tt.Click("全选组"); err != nil {
		t.Fatalf("收走动态分支后点主框失败: %v", err)
	}
	tt.Frame()
	if base.Peek() {
		t.Fatal("动态子项移除后，主框仍按「已全选」状态运作")
	}
	if !late.Peek() {
		t.Fatal("已被移除的动态子项信号不应再被主框改写")
	}
}

// TestCheckboxGroupDisabledPropagatesToLateChildren 组禁用也要随作用域传到
// ui.Show 延迟创建的子复选框（不能只在首次同步构建闭包内生效）。
func TestCheckboxGroupDisabledPropagatesToLateChildren(t *testing.T) {
	show := ui.NewSignal(false)
	late := ui.NewSignal(false)
	view := func() {
		ant.Apply(ant.Light())
		ant.CheckboxGroup("禁用组", func() {
			ui.Show(show.Get, func() {
				ant.Checkbox(late, "禁选动态项")
			})
		}, ant.Disabled(true))
	}
	tt := ui.NewTester(view, 380, 240)
	tt.Frame()
	show.Set(true)
	tt.Frame()
	if !tt.HasText("禁选动态项") {
		t.Fatal("禁用组的延迟子复选框未渲染")
	}
	_ = tt.Click("禁选动态项")
	tt.Frame()
	if late.Peek() {
		t.Fatal("禁用 CheckboxGroup 的延迟子项仍可被点击切换")
	}
}

// TestSidebarLateBuiltItemUsesSidebarContext 侧栏的选中信号与分区深度必须跟随
// ui.Show / ui.Dynamic 延迟创建的 SidebarSection / SidebarItem。
func TestSidebarLateBuiltItemUsesSidebarContext(t *testing.T) {
	show := ui.NewSignal(false)
	chosen := ui.NewSignal("")
	view := func() {
		ant.Apply(ant.Light())
		ant.Sidebar(chosen, func() {
			ant.SidebarItem("top", "顶层项")
			ant.SidebarSection("静态分区", func() {
				ant.SidebarItem("static", "静态项")
			})
			ui.Show(show.Get, func() {
				ant.SidebarSection("动态分区", func() {
					ant.SidebarItem("dyn", "动态项")
				})
			})
		})
	}
	tt := ui.NewTester(view, 360, 320)
	tt.Frame()
	show.Set(true)
	tt.Frame()
	// ButtonBase 的外框各条都同 X（缩进在它的内边距里），要量文字起点才有意义。
	topLeft := textLeft(t, tt, rectOrFail(t, tt, "顶层项"))
	staticLeft := textLeft(t, tt, rectOrFail(t, tt, "静态项"))
	dynLeft := textLeft(t, tt, rectOrFail(t, tt, "动态项"))
	if staticLeft <= topLeft+4 {
		t.Errorf("静态分区条目缩进基准无效: textLeft=%d，顶层 textLeft=%d", staticLeft, topLeft)
	}
	if dynLeft <= topLeft+4 {
		t.Errorf("延迟分区内条目缩进未生效: textLeft=%d，顶层 textLeft=%d（分区深度上下文丢失）", dynLeft, topLeft)
	}
	if err := tt.Click("动态项"); err != nil {
		t.Fatalf("点延迟条目失败: %v", err)
	}
	tt.Frame()
	if got := chosen.Peek(); got != "dyn" {
		t.Fatalf("点击延迟构建的 SidebarItem 后 selected=%q，want dyn（侧栏选中上下文丢失）", got)
	}
}

// TestButtonHoverChangesForegroundColor Button 的 Hover 文字色必须生效。选 link
// 变体：它悬停只改前景色（底色恒透明），整图 diff 能直接反映文字色是否切换。
func TestButtonHoverChangesForegroundColor(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ui.Row().Style(s.Padding(30)).Children(func() {
			ant.Button("链接", ant.ButtonLink())
		})
	}
	tt := ui.NewTester(view, 320, 120)
	tt.Frame()
	before := imageCopy(tt.Image())
	r := rectOrFail(t, tt, "链接")
	tt.MoveTo(r.Center())
	tt.Frame()
	tt.Advance(320 * time.Millisecond)
	tt.Frame()
	if changed := diffPixels(before, tt.Image()); changed <= 0 {
		t.Fatalf("悬停 link 按钮后前景色没有变化（changed pixels=%d）", changed)
	}
}

func imageCopy(src *image.RGBA) *image.RGBA {
	if src == nil {
		return nil
	}
	b := src.Bounds()
	dst := image.NewRGBA(b)
	copy(dst.Pix, src.Pix)
	return dst
}

// TestTableSelectionCheckboxesExposeStateAndRowNames 表头 / 行复选框必须有
// checkbox 角色、checked / mixed 状态与带行号的朗读名（不再与表头共用「全选」）。
func TestTableSelectionCheckboxesExposeStateAndRowNames(t *testing.T) {
	sel := ui.NewSet[int]()
	view := func() {
		ant.Apply(ant.Light())
		ant.Table([]ant.TableColumn{{Title: "名称"}}, [][]string{{"甲"}, {"乙"}}, ant.TableSelection(sel))
	}
	tt := ui.NewTester(view, 420, 280)
	tt.Frame()
	r := rectOrFail(t, tt, "甲")
	tt.ClickAt(r.Center())
	tt.Frame()
	tree := tt.Access()
	var headerChecked, rowChecked, row2Checked, mixed bool
	var sawHeader, sawRow1, sawRow2 bool
	for i := range tree.Nodes {
		n := &tree.Nodes[i]
		if n.Role != ui.RoleCheckBox {
			continue
		}
		t.Logf("checkbox node label=%q states=%v", n.Label, n.States)
		switch n.Label {
		case "全选":
			sawHeader = true
			headerChecked = n.States&accessChecked != 0
			mixed = n.States&accessMixed != 0
		case "选择第 1 行":
			sawRow1 = true
			rowChecked = n.States&accessChecked != 0
		case "选择第 2 行":
			sawRow2 = true
			row2Checked = n.States&accessChecked != 0
		}
	}
	if !sawHeader || !sawRow1 || !sawRow2 {
		t.Fatalf("应有 checkbox 角色的「全选」「选择第 1 行」「选择第 2 行」三个节点：header=%v row1=%v row2=%v", sawHeader, sawRow1, sawRow2)
	}
	if !rowChecked || row2Checked {
		t.Errorf("选中第 1 行后检查状态: row1 checked=%v row2 checked=%v，want true/false", rowChecked, row2Checked)
	}
	if !mixed || headerChecked {
		t.Errorf("仅选一行时表头应为 mixed 而非 checked: mixed=%v checked=%v", mixed, headerChecked)
	}
}

// TestCascaderReselectDoesNotReFireOnChange 重选同一个叶子不应重复触发 OnChange。
func TestCascaderReselectDoesNotReFireOnChange(t *testing.T) {
	path := ui.NewSignalFunc([]string(nil), nil)
	fired := 0
	nodes := []ant.CascaderNode{{Label: "浙江", Children: []ant.CascaderNode{{Label: "杭州"}}}}
	view := func() {
		ant.Apply(ant.Light())
		ant.Cascader(path, nodes, ant.OnChange(func() { fired++ }))
	}
	tt := ui.NewTester(view, 400, 240)
	tt.Frame()
	trigger := rectOrFail(t, tt, "请选择")
	for round := 0; round < 2; round++ {
		tt.ClickAt(trigger.Center())
		tt.Frame()
		if err := tt.Click("浙江"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if err := tt.Click("杭州"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	if fired != 1 {
		t.Errorf("重复选择同一叶子后 OnChange 触发 %d 次, want 1", fired)
	}
	if got := path.Peek(); len(got) != 2 || got[0] != "浙江" || got[1] != "杭州" {
		t.Errorf("path = %v, want [浙江 杭州]", got)
	}
}

// TestTreeSelectReselectDoesNotReFireOnChange 重选同一个叶子不应重复触发 OnChange。
func TestTreeSelectReselectDoesNotReFireOnChange(t *testing.T) {
	sel := ui.NewSignal("")
	fired := 0
	view := func() {
		ant.Apply(ant.Light())
		ant.TreeSelect(sel, []ant.TreeNode{{Label: "北京", Key: "bj"}}, ant.OnChange(func() { fired++ }))
	}
	tt := ui.NewTester(view, 400, 240)
	tt.Frame()
	trigger := rectOrFail(t, tt, "请选择")
	for round := 0; round < 2; round++ {
		tt.ClickAt(trigger.Center())
		tt.Frame()
		if err := tt.Click("北京"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	if fired != 1 {
		t.Errorf("重复选择同一叶子后 OnChange 触发 %d 次, want 1", fired)
	}
	if sel.Peek() != "bj" {
		t.Errorf("selected = %q, want bj", sel.Peek())
	}
}

// TestNumberInputRejectsNonFinite ParseFloat 接受的 Inf/Infinity 不得写进信号。
func TestNumberInputRejectsNonFinite(t *testing.T) {
	v := ui.NewSignal(0.0)
	view := func() {
		ant.Apply(ant.Light())
		ui.Row().Style(s.Padding(30)).Children(func() {
			ant.NumberInput(v, ant.AriaLabel("端口"))
		})
	}
	tt := ui.NewTester(view, 360, 140)
	tt.Frame()
	r := rectOrFail(t, tt, "端口")
	tt.ClickAt(ui.Point{X: r.X + 20, Y: r.Y + r.H/2})
	for _, in := range []string{"Inf", "Infinity", "NaN"} {
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Type(in)
		tt.Frame()
		if v.Peek() != 0 {
			t.Fatalf("NumberInput 接受非法输入 %q，value=%v，want 0", in, v.Peek())
		}
	}
	// 正常数字仍要能写回。
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("42")
	tt.Frame()
	if v.Peek() != 42 {
		t.Fatalf("NumberInput 合法输入 42 未写回，value=%v", v.Peek())
	}
}

// TestSelectOptionHeightFollowsSize 下拉选项行高应随 Size 档变化（此前写死 Middle）。
func TestSelectOptionHeightFollowsSize(t *testing.T) {
	heights := map[string]float32{}
	for name, opt := range map[string]ant.ControlOption{"Small": ant.Size(ant.Small), "Large": ant.Size(ant.Large)} {
		sel := ui.NewSignal("")
		view := func() {
			ant.Apply(ant.Light())
			ant.Select(sel, []string{"北京", "上海"}, opt)
		}
		tt := ui.NewTester(view, 320, 220)
		tt.Frame()
		if err := tt.Click("请选择"); err != nil {
			t.Fatalf("%s: 点触发器失败: %v", name, err)
		}
		tt.Frame()
		r := rectOrFail(t, tt, "北京")
		heights[name] = r.H
	}
	if !(heights["Small"] < heights["Large"]) {
		t.Errorf("Select 选项行高未随 Size 档变化: Small=%.2f Large=%.2f", heights["Small"], heights["Large"])
	}
}

// TestTreeSelectOptionHeightFollowsSize TreeSelect 弹层里的树行也要跟随 Size。
func TestTreeSelectOptionHeightFollowsSize(t *testing.T) {
	heights := map[string]float32{}
	for name, opt := range map[string]ant.ControlOption{"Small": ant.Size(ant.Small), "Large": ant.Size(ant.Large)} {
		sel := ui.NewSignal("")
		view := func() {
			ant.Apply(ant.Light())
			ant.TreeSelect(sel, []ant.TreeNode{{Label: "北京", Key: "bj"}}, opt)
		}
		tt := ui.NewTester(view, 360, 260)
		tt.Frame()
		if err := tt.Click("请选择"); err != nil {
			t.Fatalf("%s: 点触发器失败: %v", name, err)
		}
		tt.Frame()
		heights[name] = rectOrFail(t, tt, "北京").H
	}
	if !(heights["Small"] < heights["Large"]) {
		t.Errorf("TreeSelect 选项行高未随 Size 档变化: Small=%.2f Large=%.2f", heights["Small"], heights["Large"])
	}
}

// TestFormItemLateBuiltKeepsInvalidState ui.Show 延迟创建的控件仍要拿到 FormItem
// 的实时校验态（accessibility Invalid 状态）。
func TestFormItemLateBuiltKeepsInvalidState(t *testing.T) {
	const accessInvalid = 1 << 14 // platform.AccessInvalid
	show, val := ui.NewSignal(false), ui.NewSignal("")
	view := func() {
		ant.Apply(ant.Light())
		ant.FormItem("条件字段", func() {
			ui.Show(show.Get, func() {
				ant.TextInput(val, ant.AriaLabel("条件输入"))
			})
		}, ant.FormItemValue(val.Get), ant.FormItemRules(ant.FormRule{Required: true, Message: "不能为空"}))
	}
	tt := ui.NewTester(view, 480, 220)
	tt.Frame()
	show.Set(true)
	tt.Frame()
	fieldState := func() (found bool, invalid bool) {
		tree := tt.Access()
		for i := range tree.Nodes {
			n := &tree.Nodes[i]
			if n.Role == ui.RoleTextField && n.Label == "条件输入" {
				return true, n.States&accessInvalid != 0
			}
		}
		return false, false
	}
	ok, invalid := fieldState()
	if !ok {
		t.Fatal("延迟创建的输入框不在无障碍树里")
	}
	if invalid {
		t.Fatal("未触碰的空字段不应带 Invalid 状态（antd 默认 onChange 校验）")
	}
	// 先填合法值触发 touched，再清空 → live 校验失败，延迟创建的控件应继承 Invalid。
	val.Set("x")
	tt.Frame()
	if _, invalid := fieldState(); invalid {
		t.Fatal("合法值不应为 AccessInvalid")
	}
	val.Set("")
	tt.Frame()
	if _, invalid := fieldState(); !invalid {
		t.Fatal("ui.Show 延迟创建的输入框没有继承 FormItem 的 Invalid 状态")
	}
	val.Set("x")
	tt.Frame()
	if _, invalid := fieldState(); invalid {
		t.Fatal("校验通过后延迟创建的输入框仍为 AccessInvalid")
	}
}
