package ant

import (
	"reflect"
	"testing"
)

// TestTablePageWindow 分页器页码窗口的四种形态：总页数 ≤ 7 全列；靠前、
// 靠后、中间各带省略号。此前中间分支没有用例覆盖。
func TestTablePageWindow(t *testing.T) {
	cases := []struct {
		cur, total int
		want       []int
	}{
		{1, 5, []int{1, 2, 3, 4, 5}},
		{3, 7, []int{1, 2, 3, 4, 5, 6, 7}},
		{1, 10, []int{1, 2, 3, 4, 5, 0, 10}},
		{3, 10, []int{1, 2, 3, 4, 5, 0, 10}},
		{8, 10, []int{1, 0, 6, 7, 8, 9, 10}},
		{10, 10, []int{1, 0, 6, 7, 8, 9, 10}},
		{5, 10, []int{1, 0, 4, 5, 6, 0, 10}},
	}
	for _, c := range cases {
		if got := tablePageWindow(c.cur, c.total); !reflect.DeepEqual(got, c.want) {
			t.Errorf("tablePageWindow(%d, %d) = %v, want %v", c.cur, c.total, got, c.want)
		}
	}
}

// TestFormItemInvalidGetAndInputStatusColor 校验 FormItem 构建期初始状态的
// 读取（不读 live 信号）以及 inputStatusColor 三种语义状态的悬停色映射。
// Segmented 的悬停态用到这两个函数，此前覆盖率为 0。
func TestFormItemInvalidGetAndInputStatusColor(t *testing.T) {
	th := Light().toTheme()
	prev := formItemInvalidPush(formItemInvalidState{static: true})
	t.Cleanup(func() { formItemInvalidPush(prev) })
	if !formItemInvalidGet() {
		t.Error("formItemInvalidGet() = false, 期望 true（构建期已推入 static 错误态）")
	}
	if got, want := inputStatusColor(th, StatusError), HoverColor(th, th.Danger); got != want {
		t.Errorf("StatusError 悬停色 = %v, want %v", got, want)
	}
	if got, want := inputStatusColor(th, StatusWarning), HoverColor(th, th.Warning); got != want {
		t.Errorf("StatusWarning 悬停色 = %v, want %v", got, want)
	}
	// 共享的 FormItem 错误态会把空状态升级为 error。
	if got, want := inputStatusColor(th, ""), HoverColor(th, th.Danger); got != want {
		t.Errorf("空状态在 FormItem 错误时悬停色 = %v, want %v", got, want)
	}

	// live 校验时构建期 staticForStyle 不烘焙错误色（由 Invalid 动态切换），
	// formItemInvalidGet 只取 static，不读取 live。
	formItemInvalidPush(formItemInvalidState{static: false, live: func() bool { return true }})
	if formItemInvalidGet() {
		t.Error("live 状态不应被 formItemInvalidGet 读取为初始错误态")
	}
	if got, want := inputStatusColor(th, ""), HoverColor(th, th.Accent); got != want {
		t.Errorf("live 状态静态悬停色 = %v, want %v（主色）", got, want)
	}
}
