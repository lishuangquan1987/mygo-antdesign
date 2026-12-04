package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// 1.0 契约：Button、选择类、输入类共用同一个 ControlOption 类型——同一个选项值
// 可以原样传给三类控件（此前是 ButtonOption / ControlOption / TextInputOption
// 三套平行类型，同名语义被迫叫不同名字）。
func TestControlOptionSharedAcrossControlKinds(t *testing.T) {
	small, disabled := ant.Size(ant.Small), ant.Disabled(true)
	change := ant.OnChange(func() {})
	var v string
	var on bool
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.Button(c, "保存", small, disabled, ant.OnClick(func() {}))
		ant.TextInput(c, &v, small, disabled, change, ant.Placeholder("用户名"))
		ant.Switch(c, &on, small, disabled, change)
		// 同一个切片混用三类控件的专属选项也不再需要转换。
		opts := []ant.ControlOption{ant.AriaLabel("x"), ant.AllowClear(), ant.ButtonVariant(ant.VariantSolid)}
		ant.Button(c, "变体", opts[2])
		ant.TextInput(c, &v, opts[0], opts[1])
	}
	tt := ui.NewTester(view, 720, 480)
	tt.Frame()
}
