package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// optionMatrix 是「共享 ControlOption × 控件」的适用矩阵（AGENTS.md 2.3 R6）：
// 列出每个收 ControlOption 的控件对 8 个共享选项的支持情况。✓ 表示该选项
// 必须生效（本测试逐格构建并用 Tester 探测）；✗ 表示暂不支持，并已在对应控件
// 的 godoc 中注明——新增控件或补齐支持时同步更新此表。
type optionSupport uint8

const (
	no optionSupport = iota
	yes
)

type matrixRow struct {
	control string
	build   func(c *ui.Context, opts ...ant.ControlOption) ui.Element
	size,
	disabled,
	loading,
	onChange,
	placeholder,
	allowClear,
	ariaLabel,
	invalid optionSupport
}

func optionMatrix() []matrixRow {
	var str string
	var strs []string
	var num float64
	var on bool
	var n int
	return []matrixRow{
		{"Button", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.Button(c, "b", o...) },
			yes, yes, yes, no, no, no, yes, no}, // OnChange 不是按钮语义（用 OnClick）
		{"TextInput", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.TextInput(c, &str, o...) },
			yes, yes, no, yes, yes, yes, yes, yes},
		{"PasswordInput", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.PasswordInput(c, &str, o...) },
			yes, yes, no, yes, yes, yes, yes, yes},
		{"TextArea", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.TextArea(c, &str, o...) },
			yes, yes, no, yes, yes, yes, yes, yes},
		{"NumberInput", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.NumberInput(c, &num, o...) },
			yes, yes, no, yes, yes, yes, yes, no},
		{"SearchInput", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.SearchInput(c, &str, o...) },
			yes, yes, no, yes, yes, no, yes, yes},
		{"DateInput", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.DateInput(c, &now, o...) },
			yes, yes, no, yes, no, no, yes, no},
		{"TimeInput", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.TimeInput(c, &now, o...) },
			yes, yes, no, yes, no, no, yes, no},
		{"Select", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.Select(c, &str, []string{"a"}, o...)
		},
			yes, yes, no, yes, yes, yes, yes, yes},
		{"SelectMulti", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.SelectMulti(c, &strs, []string{"a"}, o...)
		},
			yes, yes, no, yes, yes, yes, yes, yes},
		{"SelectSearch", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.SelectSearch(c, &str, []string{"a"}, o...)
		},
			yes, yes, no, yes, yes, no, yes, yes},
		{"Combobox", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.Combobox(c, &str, []string{"a"}, o...)
		},
			yes, yes, no, yes, yes, no, yes, yes},
		{"Autocomplete", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.Autocomplete(c, &str, []string{"a"}, o...)
		},
			yes, yes, no, yes, yes, no, yes, yes},
		{"Mentions", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.Mentions(c, &str, []string{"a"}, o...)
		},
			yes, yes, no, yes, yes, yes, yes, yes},
		{"Cascader", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.Cascader(c, &strs, []ant.CascaderNode{{Label: "a"}}, o...)
		},
			yes, yes, no, yes, yes, yes, yes, yes},
		{"TreeSelect", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.TreeSelect(c, &str, []ant.TreeNode{{Label: "a"}}, o...)
		},
			yes, yes, no, yes, yes, yes, yes, yes},
		{"Transfer", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.Transfer(c, &strs, []ant.TransferItem{{Key: "a"}}, o...)
		},
			no, yes, no, yes, no, no, yes, no},
		{"ColorPicker", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.ColorPicker(c, &col, o...) },
			yes, yes, no, no, no, no, yes, yes},
		{"Switch", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.Switch(c, &on, o...) },
			yes, yes, no, yes, no, no, yes, no},
		{"Slider", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.Slider(c, &num, 0, 10, o...) },
			no, yes, no, yes, no, no, yes, no},
		{"Rating", func(c *ui.Context, o ...ant.ControlOption) ui.Element { return ant.Rating(c, &n, 5, o...) },
			yes, yes, no, yes, no, no, no, no},
		{"Segmented", func(c *ui.Context, o ...ant.ControlOption) ui.Element {
			return ant.Segmented(c, &n, []string{"a"}, o...)
		},
			yes, yes, no, yes, no, no, no, no},
	}
}

var (
	now time.Time
	col ui.Color
)

// ariaProbeSkip 朗读名已生效、但 Tester 的 Find 不按其定位的控件（Slider 把
// 朗读名设在整行容器上）：这些控件只做构建级检查。
var ariaProbeSkip = map[string]bool{"Slider": true}

// TestOptionMatrixSupportedCellsBuild 逐格构建矩阵中标 ✓ 的组合（不得 panic），
// 并对 AriaLabel ✓ 的控件用朗读名定位元素，证明选项确实生效。
func TestOptionMatrixSupportedCellsBuild(t *testing.T) {
	for _, row := range optionMatrix() {
		row := row
		t.Run(row.control, func(t *testing.T) {
			cells := []struct {
				name string
				ok   optionSupport
				opt  func() ant.ControlOption
			}{
				{"Size", row.size, func() ant.ControlOption { return ant.Size(ant.Small) }},
				{"Disabled", row.disabled, func() ant.ControlOption { return ant.Disabled(true) }},
				{"Loading", row.loading, func() ant.ControlOption { return ant.Loading(true) }},
				{"OnChange", row.onChange, func() ant.ControlOption { return ant.OnChange(func() {}) }},
				{"Placeholder", row.placeholder, func() ant.ControlOption { return ant.Placeholder("ph") }},
				{"AllowClear", row.allowClear, func() ant.ControlOption { return ant.AllowClear() }},
				{"Invalid", row.invalid, func() ant.ControlOption { return ant.Invalid(true) }},
			}
			for _, cell := range cells {
				if cell.ok != yes {
					continue
				}
				view := func(c *ui.Context) {
					ant.Apply(c, ant.Light())
					row.build(c, cell.opt())
				}
				tt := ui.NewTester(view, 320, 200)
				tt.Frame()
			}
			if row.ariaLabel == yes && !ariaProbeSkip[row.control] {
				view := func(c *ui.Context) {
					ant.Apply(c, ant.Light())
					row.build(c, ant.AriaLabel("matrix-aria"))
				}
				tt := ui.NewTester(view, 320, 200)
				tt.Frame()
				if _, ok := tt.Find("matrix-aria"); !ok {
					t.Errorf("%s: AriaLabel 应生效（元素应能按朗读名定位）", row.control)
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
