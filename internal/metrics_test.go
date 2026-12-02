package internal_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
	"github.com/lishuangquan1987/mygo-antdesign/internal/theme"
)

// TestSizeOfNormalizesZero SizeKind 的零值是 SizeSmall；控件配置里
// 「未指定」也表现为零值，若直接使用会把默认档误判成小号。
func TestSizeOfNormalizesZero(t *testing.T) {
	var unset internal.SizeKind
	if got := internal.SizeOf(unset); got != internal.SizeMiddle {
		t.Fatalf("SizeOf(零值) = %v, want Middle（未指定应归一到中档）", got)
	}
	if got := internal.SizeOf(internal.SizeLarge); got != internal.SizeLarge {
		t.Fatalf("SizeOf(Large) = %v, want Large", got)
	}
}

// TestControlHeightMatchesAntd 控件标准高度对齐 antd：
// large 40 / middle 32 / small 24（标准密度 Space 单位 = 4）。
func TestControlHeightMatchesAntd(t *testing.T) {
	var tk *ui.Theme
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, theme.Light())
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
