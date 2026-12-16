package ant_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestTokenOptions 验证直接改动度量的 Option（WithRadius / WithSpacing）
// 与禁用焦点环（WithoutFocusRing）真的写进了 Token 与桥接后的 ui.Theme。
func TestTokenOptions(t *testing.T) {
	tok := ant.Light(ant.WithRadius(10), ant.WithSpacing(5), ant.WithoutFocusRing())
	if tok.Radius != 10 {
		t.Errorf("WithRadius: Radius = %v, want 10", tok.Radius)
	}
	if tok.Spacing != 5 {
		t.Errorf("WithSpacing: Spacing = %v, want 5", tok.Spacing)
	}

	var focus s.Color
	view := func() {
		ant.Apply(tok)
		focus = ui.Current().Theme().Focus
		ui.Text("正文")
	}
	ui.NewTester(view, 200, 80).Frame()
	if focus != s.Transparent {
		t.Errorf("WithoutFocusRing: Focus = %+v, want 透明", focus)
	}
}
