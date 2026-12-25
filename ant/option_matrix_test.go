package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// optionMatrix 是「共享 ControlOption × 控件」的适用矩阵（AGENTS.md 2.3 R6）：
// 列出每个收 ControlOption 的构造函数对 9 个共享选项的支持情况。✓ 表示该选项
// 生效（本测试逐格构建并用 Tester 探测朗读名）；✗ 表示不支持，并已在对应控件
// 的 godoc 中注明——新增控件或补齐支持时同步更新此表。每一行都必须与构造函数
// 实际读取的 cfg 字段一致（第五轮复核曾发现 6 格与实现相反、17 个控件未登记）。
type optionSupport uint8

const (
	no optionSupport = iota
	yes
)

// 行内 9 格依次为：Size / Disabled / Loading / OnChange / Placeholder /
// AllowClear / AriaLabel / Invalid / OnClick。
//
// v2（MyGo 1.0）适配说明：这些共享选项在 v2 仍是构造期的静态标量
// （Disabled / Loading / Invalid 等不再逐帧重读外部变量）；AllowClear 在选择类
// 上改为「有值即显示」——selectClearVisible 恒 true，桌面端不再有悬停 / 聚焦
// 门控（v2 已知差异）。矩阵各格的适用性结论与 v1 一致，仅把控件状态参数从
// 指针改为 *ui.Signal（切片用 ui.NewSignalFunc）。
type matrixRow struct {
	control string
	build   func(opts ...ant.ControlOption) ui.Element
	cells   [9]optionSupport
}

func optionMatrix() []matrixRow {
	// MyGo 1.0 的状态绑定是 *ui.Signal：这些信号由构建闭包持有，跨 Frame 持久。
	str := ui.NewSignal("")
	strs := ui.NewSignalFunc([]string(nil), nil)
	num := ui.NewSignal(0.0)
	on := ui.NewSignal(false)
	n := ui.NewSignal(0)
	buf := ui.NewTextBuffer("x")
	rngLo, rngHi := ui.NewSignal(0.0), ui.NewSignal(1.0)
	now := ui.NewSignal(time.Time{})
	drange := ui.NewSignal(ui.DateRange{})
	col := ui.NewSignal(s.Hex("#1677ff"))
	return []matrixRow{
		// —— 按钮 / 链接 ——
		{"Button", func(o ...ant.ControlOption) ui.Element { return ant.Button("b", o...) },
			[9]optionSupport{yes, yes, yes, no, no, no, yes, no, yes}},
		{"Link", func(o ...ant.ControlOption) ui.Element {
			return ant.Link("查看", "https://example.com", o...)
		}, [9]optionSupport{no, yes, no, no, no, no, yes, no, yes}},
		// —— 文本输入 ——
		{"TextInput", func(o ...ant.ControlOption) ui.Element { return ant.TextInput(str, o...) },
			[9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"PasswordInput", func(o ...ant.ControlOption) ui.Element { return ant.PasswordInput(str, o...) },
			[9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"TextArea", func(o ...ant.ControlOption) ui.Element { return ant.TextArea(str, o...) },
			[9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"SearchInput", func(o ...ant.ControlOption) ui.Element { return ant.SearchInput(str, o...) },
			[9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"TextInputBuffer", func(o ...ant.ControlOption) ui.Element {
			return ant.TextInputBuffer(buf, o...)
		}, [9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"TextAreaBuffer", func(o ...ant.ControlOption) ui.Element {
			return ant.TextAreaBuffer(buf, o...)
		}, [9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"Mentions", func(o ...ant.ControlOption) ui.Element {
			return ant.Mentions(str, []string{"a"}, o...)
		}, [9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"EditableText", func(o ...ant.ControlOption) ui.Element {
			return ant.EditableText(str, o...)
		}, [9]optionSupport{no, yes, no, yes, no, no, yes, no, no}},
		{"TokenField", func(o ...ant.ControlOption) ui.Element {
			return ant.TokenField(strs, []string{"a"}, o...)
		}, [9]optionSupport{no, yes, no, yes, yes, no, yes, no, no}},
		// —— 数值 / 日期 ——
		{"NumberInput", func(o ...ant.ControlOption) ui.Element { return ant.NumberInput(num, o...) },
			[9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"DecimalInput", func(o ...ant.ControlOption) ui.Element { return ant.DecimalInput(str, o...) },
			[9]optionSupport{no, yes, no, yes, no, no, yes, no, no}},
		{"Slider", func(o ...ant.ControlOption) ui.Element {
			return ant.Slider(num, o...)
		},
			[9]optionSupport{no, yes, no, yes, no, no, yes, no, no}},
		{"RangeSlider", func(o ...ant.ControlOption) ui.Element {
			return ant.RangeSlider(rngLo, rngHi, o...)
		}, [9]optionSupport{no, yes, no, yes, no, no, yes, no, no}},
		{"Rating", func(o ...ant.ControlOption) ui.Element { return ant.Rating(n, o...) },
			[9]optionSupport{yes, yes, no, yes, no, no, yes, no, no}},
		{"DateInput", func(o ...ant.ControlOption) ui.Element { return ant.DateInput(now, o...) },
			[9]optionSupport{yes, yes, no, yes, no, no, yes, yes, no}},
		{"TimeInput", func(o ...ant.ControlOption) ui.Element { return ant.TimeInput(now, o...) },
			[9]optionSupport{yes, yes, no, yes, no, no, yes, yes, no}},
		{"DateRangePicker", func(o ...ant.ControlOption) ui.Element {
			return ant.DateRangePicker(now, now, o...)
		}, [9]optionSupport{yes, yes, no, yes, no, no, yes, yes, no}},
		{"DateRangeInput", func(o ...ant.ControlOption) ui.Element {
			return ant.DateRangeInput(drange, o...)
		}, [9]optionSupport{yes, yes, no, yes, no, no, yes, yes, no}},
		{"Calendar", func(o ...ant.ControlOption) ui.Element { return ant.Calendar(now, o...) },
			[9]optionSupport{no, yes, no, yes, no, no, yes, no, no}},
		// —— 选择 ——
		{"Select", func(o ...ant.ControlOption) ui.Element {
			return ant.Select(str, []string{"a"}, o...)
		}, [9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"SelectGrouped", func(o ...ant.ControlOption) ui.Element {
			return ant.SelectGrouped(str, []ant.SelectGroup{{Options: []string{"a"}}}, o...)
		}, [9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"SelectOf", func(o ...ant.ControlOption) ui.Element {
			return ant.SelectOf(str, []ant.SelectItem[string]{{Label: "a", Value: "a"}}, o...)
		}, [9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"SelectMulti", func(o ...ant.ControlOption) ui.Element {
			return ant.SelectMulti(strs, []string{"a"}, o...)
		}, [9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"SelectSearch", func(o ...ant.ControlOption) ui.Element {
			return ant.SelectSearch(str, []string{"a"}, o...)
		}, [9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"Combobox", func(o ...ant.ControlOption) ui.Element {
			return ant.Combobox(str, []string{"a"}, o...)
		}, [9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}}, // OnChange 仅在选中候选时
		{"Autocomplete", func(o ...ant.ControlOption) ui.Element {
			return ant.Autocomplete(str, []string{"a"}, o...)
		}, [9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}}, // OnChange 仅在选中候选时
		{"Cascader", func(o ...ant.ControlOption) ui.Element {
			return ant.Cascader(strs, []ant.CascaderNode{{Label: "a"}}, o...)
		}, [9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"TreeSelect", func(o ...ant.ControlOption) ui.Element {
			return ant.TreeSelect(str, []ant.TreeNode{{Label: "a"}}, o...)
		}, [9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"Transfer", func(o ...ant.ControlOption) ui.Element {
			return ant.Transfer(strs, []ant.TransferItem{{Key: "a"}}, o...)
		}, [9]optionSupport{no, yes, no, yes, no, no, yes, no, no}},
		// —— 开关 / 勾选 ——
		{"Switch", func(o ...ant.ControlOption) ui.Element { return ant.Switch(on, o...) },
			[9]optionSupport{yes, yes, yes, yes, no, no, yes, no, no}}, // Size 只区分 Small
		{"SwitchWithLabel", func(o ...ant.ControlOption) ui.Element {
			return ant.SwitchWithLabel(on, "开关", o...)
		}, [9]optionSupport{yes, yes, yes, yes, no, no, yes, no, no}},
		{"Checkbox", func(o ...ant.ControlOption) ui.Element { return ant.Checkbox(on, "复选", o...) },
			[9]optionSupport{no, yes, no, yes, no, no, yes, no, no}},
		{"CheckboxState", func(o ...ant.ControlOption) ui.Element {
			return ant.CheckboxState(ui.NewSignal(ui.CheckOff), "三态", o...)
		}, [9]optionSupport{no, yes, no, yes, no, no, yes, no, no}},
		{"CheckboxGroup", func(o ...ant.ControlOption) ui.Element {
			return ant.CheckboxGroup("组", func() { ant.Checkbox(on, "子项") }, o...)
		}, [9]optionSupport{no, yes, no, yes, no, no, yes, no, no}}, // OnChange 仅主框切换时
		{"Radio", func(o ...ant.ControlOption) ui.Element {
			return ant.Radio(str, "a", "单选", o...)
		}, [9]optionSupport{no, yes, no, yes, no, no, yes, no, no}},
		{"Segmented", func(o ...ant.ControlOption) ui.Element {
			return ant.Segmented(n, []string{"a"}, o...)
		}, [9]optionSupport{yes, yes, no, yes, no, no, yes, no, no}},
		{"Toggle", func(o ...ant.ControlOption) ui.Element { return ant.Toggle(on, "B", o...) },
			[9]optionSupport{yes, yes, no, yes, no, no, yes, no, no}},
		{"ToggleGroup", func(o ...ant.ControlOption) ui.Element {
			return ant.ToggleGroup(n, []string{"a"}, o...)
		}, [9]optionSupport{yes, yes, no, yes, no, no, yes, no, no}},
		// —— 颜色 ——
		{"ColorPicker", func(o ...ant.ControlOption) ui.Element { return ant.ColorPicker(col, o...) },
			[9]optionSupport{yes, yes, no, yes, no, no, yes, yes, no}},
		{"ColorPanel", func(o ...ant.ControlOption) ui.Element { return ant.ColorPanel(col, o...) },
			[9]optionSupport{no, yes, no, yes, no, no, yes, no, no}},
	}
}

// matrixColumns 矩阵的列名，顺序与每行 cells 的 9 格一一对应（也是
// opts 数组的顺序）：失败报告里指出具体是哪个共享选项。
var matrixColumns = [9]string{"Size", "Disabled", "Loading", "OnChange", "Placeholder", "AllowClear", "AriaLabel", "Invalid", "OnClick"}

// TestOptionMatrixSupportedCellsBuild 逐格构建矩阵中标 ✓ 的组合（不得 panic），
// 并对 AriaLabel ✓ 的控件用朗读名定位元素，证明选项确实生效。某一格 panic 时
// 报告出具体选项列名，而不是只让整个控件的子测试失败。
func TestOptionMatrixSupportedCellsBuild(t *testing.T) {
	for _, row := range optionMatrix() {
		t.Run(row.control, func(t *testing.T) {
			opts := [9]func() ant.ControlOption{
				func() ant.ControlOption { return ant.Size(ant.Small) },
				func() ant.ControlOption { return ant.Disabled(true) },
				func() ant.ControlOption { return ant.Loading(true) },
				func() ant.ControlOption { return ant.OnChange(func() {}) },
				func() ant.ControlOption { return ant.Placeholder("ph") },
				func() ant.ControlOption { return ant.AllowClear() },
				func() ant.ControlOption { return ant.AriaLabel("matrix-aria") },
				func() ant.ControlOption { return ant.Invalid(true) },
				func() ant.ControlOption { return ant.OnClick(func() {}) },
			}
			for i, ok := range row.cells {
				if ok != yes {
					continue
				}
				func() {
					defer func() {
						if r := recover(); r != nil {
							t.Errorf("%s + %s：矩阵标为支持，构建时却 panic: %v",
								row.control, matrixColumns[i], r)
						}
					}()
					view := func() {
						ant.Apply(ant.Light())
						row.build(opts[i]())
					}
					tt := ui.NewTester(view, 320, 200)
					tt.Frame()
				}()
			}
			if row.cells[6] == yes {
				view := func() {
					ant.Apply(ant.Light())
					row.build(ant.AriaLabel("matrix-aria"))
				}
				tt := ui.NewTester(view, 320, 200)
				tt.Frame()
				if _, ok := tt.Find("matrix-aria"); !ok {
					t.Errorf("%s: AriaLabel 标为支持，但元素未能按朗读名定位", row.control)
				}
			}
		})
	}
}

// TestOptionMatrixNilOptionsAreSkipped nil 选项一律跳过（R8）：所有矩阵控件
// 传入 nil 选项都不得 panic。
func TestOptionMatrixNilOptionsAreSkipped(t *testing.T) {
	for _, row := range optionMatrix() {
		view := func() {
			ant.Apply(ant.Light())
			row.build(nil, ant.Size(ant.Small), nil)
		}
		tt := ui.NewTester(view, 320, 200)
		tt.Frame()
	}
}

// TestOptionMatrixCoversAllControlOptionConstructors 所有收 ...ControlOption 的
// 导出构造函数都必须登记在矩阵里（防止新增控件漏登记）：解析 ant/ 源码取函数
// 清单，与矩阵的 control 列逐一比对。
func TestOptionMatrixCoversAllControlOptionConstructors(t *testing.T) {
	registered := map[string]bool{}
	for _, row := range optionMatrix() {
		registered[row.control] = true
	}
	seen := map[string]bool{}
	for _, name := range ant.ControlOptionConstructorsForTest(t) {
		seen[name] = true
		if !registered[name] {
			t.Errorf("构造函数 %s 收 ...ControlOption，但未登记到 optionMatrix()", name)
		}
	}
	for name := range registered {
		if !seen[name] {
			t.Errorf("矩阵登记了 %s，但包内没有收 ...ControlOption 的同名构造函数", name)
		}
	}
}
