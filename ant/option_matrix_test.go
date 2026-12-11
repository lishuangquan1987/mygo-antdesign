package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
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
type matrixRow struct {
	control string
	build   func(c *ui.Context, opts ...ant.ControlOption) ui.Element
	cells   [9]optionSupport
}

var (
	now time.Time
	col ui.Color
)

func optionMatrix() []matrixRow {
	var str string
	var strs []string
	var num float64
	var on bool
	var n int
	buf := ui.NewTextBuffer("x")
	rng := [2]float64{0, 1}
	return []matrixRow{
		// —— 按钮 / 链接 ——
		{"Button", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.Button(c, "b", o...) },
			[9]optionSupport{yes, yes, yes, no, no, no, yes, no, yes}},
		{"Link", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.Link(c, "查看", "https://example.com", o...)
		}, [9]optionSupport{no, yes, no, no, no, no, yes, no, yes}},
		// —— 文本输入 ——
		{"TextInput", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.TextInput(c, &str, o...) },
			[9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"PasswordInput", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.PasswordInput(c, &str, o...) },
			[9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"TextArea", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.TextArea(c, &str, o...) },
			[9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"SearchInput", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.SearchInput(c, &str, o...) },
			[9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"TextInputBuffer", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.TextInputBuffer(c, buf, o...)
		}, [9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"TextAreaBuffer", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.TextAreaBuffer(c, buf, o...)
		}, [9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"Mentions", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.Mentions(c, &str, []string{"a"}, o...)
		}, [9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"EditableText", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.EditableText(c, &str, o...)
		}, [9]optionSupport{no, yes, no, yes, no, no, yes, no, no}},
		{"TokenField", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.TokenField(c, &strs, []string{"a"}, o...)
		}, [9]optionSupport{no, yes, no, yes, yes, no, yes, no, no}},
		// —— 数值 / 日期 ——
		{"NumberInput", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.NumberInput(c, &num, o...) },
			[9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"DecimalInput", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.DecimalInput(c, &str, o...) },
			[9]optionSupport{no, yes, no, yes, no, no, yes, no, no}},
		{"Slider", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.Slider(c, &num, o...)
		},
			[9]optionSupport{no, yes, no, yes, no, no, yes, no, no}},
		{"RangeSlider", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.RangeSlider(c, &rng[0], &rng[1], o...)
		}, [9]optionSupport{no, yes, no, yes, no, no, yes, no, no}},
		{"Rating", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.Rating(c, &n, o...) },
			[9]optionSupport{no, yes, no, yes, no, no, yes, no, no}},
		{"DateInput", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.DateInput(c, &now, o...) },
			[9]optionSupport{yes, yes, no, yes, no, no, yes, yes, no}},
		{"TimeInput", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.TimeInput(c, &now, o...) },
			[9]optionSupport{yes, yes, no, yes, no, no, yes, yes, no}},
		{"DateRangePicker", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.DateRangePicker(c, &now, &now, o...)
		}, [9]optionSupport{yes, yes, no, yes, no, no, yes, yes, no}},
		{"Calendar", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.Calendar(c, &now, o...) },
			[9]optionSupport{no, yes, no, yes, no, no, yes, no, no}},
		// —— 选择 ——
		{"Select", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.Select(c, &str, []string{"a"}, o...)
		}, [9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"SelectGrouped", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.SelectGrouped(c, &str, []ant.SelectGroup{{Options: []string{"a"}}}, o...)
		}, [9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"SelectOf", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.SelectOf(c, &str, []ant.SelectItem[string]{{Label: "a", Value: "a"}}, o...)
		}, [9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"SelectMulti", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.SelectMulti(c, &strs, []string{"a"}, o...)
		}, [9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"SelectSearch", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.SelectSearch(c, &str, []string{"a"}, o...)
		}, [9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"Combobox", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.Combobox(c, &str, []string{"a"}, o...)
		}, [9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}}, // OnChange 仅在选中候选时
		{"Autocomplete", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.Autocomplete(c, &str, []string{"a"}, o...)
		}, [9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}}, // OnChange 仅在选中候选时
		{"Cascader", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.Cascader(c, &strs, []ant.CascaderNode{{Label: "a"}}, o...)
		}, [9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"TreeSelect", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.TreeSelect(c, &str, []ant.TreeNode{{Label: "a"}}, o...)
		}, [9]optionSupport{yes, yes, no, yes, yes, yes, yes, yes, no}},
		{"Transfer", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.Transfer(c, &strs, []ant.TransferItem{{Key: "a"}}, o...)
		}, [9]optionSupport{no, yes, no, yes, no, no, yes, no, no}},
		// —— 开关 / 勾选 ——
		{"Switch", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.Switch(c, &on, o...) },
			[9]optionSupport{yes, yes, yes, yes, no, no, yes, no, no}}, // Size 只区分 Small
		{"SwitchWithLabel", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.SwitchWithLabel(c, &on, "开关", o...)
		}, [9]optionSupport{yes, yes, yes, yes, no, no, yes, no, no}},
		{"Checkbox", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.Checkbox(c, &on, "复选", o...) },
			[9]optionSupport{no, yes, no, yes, no, no, yes, no, no}},
		{"CheckboxState", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.CheckboxState(c, new(ui.CheckState), "三态", o...)
		}, [9]optionSupport{no, yes, no, yes, no, no, yes, no, no}},
		{"CheckboxGroup", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.CheckboxGroup(c, "组", func() { ant.Checkbox(c, &on, "子项") }, o...)
		}, [9]optionSupport{no, yes, no, yes, no, no, yes, no, no}}, // OnChange 仅主框切换时
		{"Radio", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.Radio(c, &str, "a", "单选", o...)
		}, [9]optionSupport{no, yes, no, yes, no, no, yes, no, no}},
		{"Segmented", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.Segmented(c, &n, []string{"a"}, o...)
		}, [9]optionSupport{yes, yes, no, yes, no, no, yes, no, no}},
		{"Toggle", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.Toggle(c, &on, "B", o...) },
			[9]optionSupport{yes, yes, no, yes, no, no, yes, no, no}},
		{"ToggleGroup", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.ToggleGroup(c, &n, []string{"a"}, o...)
		}, [9]optionSupport{yes, yes, no, yes, no, no, yes, no, no}},
		// —— 颜色 ——
		{"ColorPicker", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.ColorPicker(c, &col, o...) },
			[9]optionSupport{yes, yes, no, yes, no, no, yes, yes, no}},
		{"ColorPanel", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.ColorPanel(c, &col, o...) },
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
					view := func(c *ui.Context) {
						ant.Apply(c, ant.Light())
						row.build(c, opts[i]())
					}
					tt := ui.NewTester(view, 320, 200)
					tt.Frame()
				}()
			}
			if row.cells[6] == yes {
				view := func(c *ui.Context) {
					ant.Apply(c, ant.Light())
					row.build(c, ant.AriaLabel("matrix-aria"))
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
		view := func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			row.build(c, nil, ant.Size(ant.Small), nil)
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
