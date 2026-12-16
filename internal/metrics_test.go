package internal_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// TestSizeZeroValueIsMiddle SizeKind 的零值是 SizeMiddle：控件配置里
// 「未指定」即中档，显式传 SizeSmall 不再被归一化吞掉。
func TestSizeZeroValueIsMiddle(t *testing.T) {
	var unset internal.SizeKind
	if unset != internal.SizeMiddle {
		t.Fatalf("SizeKind 零值 = %v, want Middle（零值即默认档）", unset)
	}
}

// TestControlHeightMatchesAntd 控件标准高度对齐 antd：
// large 40 / middle 32 / small 24（标准密度 Space 单位 = 4）。
func TestControlHeightMatchesAntd(t *testing.T) {
	var tk *ui.Theme
	tt := ui.NewTester(func() {
		c := ui.Current()
		ant.Apply(ant.Light())
		tk = c.Theme()
	}, 120, 60)
	tt.Frame()
	if tk == nil {
		t.Fatal("未取到主题")
	}
	cases := []struct {
		size internal.SizeKind
		want float32
	}{
		{internal.SizeLarge, 40},
		{internal.SizeMiddle, 32},
		{internal.SizeSmall, 24},
	}
	for _, c := range cases {
		if got := internal.ControlHeight(tk, c.size); got != c.want {
			t.Errorf("ControlHeight(%v) = %v, want %v", c.size, got, c.want)
		}
	}
}
