package ant_test

import (
	"time"

	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// countRedPixels 统计画面中接近语义错误红的像素数（错误文案与错误描边都算）。
func countRedPixels(img image.Image) int {
	if img == nil {
		return 0
	}
	b := img.Bounds()
	n := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			r8, g8, b8 := r>>8, g>>8, bl>>8
			if r8 > 180 && g8 < 130 && b8 < 140 && r8 > g8+80 {
				n++
			}
		}
	}
	return n
}

// FormItem 的实时校验不仅刷新错误文案，子控件（输入框 / 选择框）的错误描边
// 也要跟随信号即时出现与消失（v2 的 FormItemValue + FormItemRules）。
func TestFormItemInvalidBorderReactive(t *testing.T) {
	cases := []struct {
		name  string
		build func(sig *ui.Signal[string]) func()
	}{
		{
			name: "TextInput",
			build: func(sig *ui.Signal[string]) func() {
				return func() { ant.TextInput(sig) }
			},
		},
		{
			name: "Select",
			build: func(sig *ui.Signal[string]) func() {
				return func() { ant.Select(sig, []string{"北京", "上海"}) }
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sig := ui.NewSignal("")
			field := tc.build(sig)
			view := func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(20)).Children(func() {
					ant.FormItem("字段", field,
						ant.FormItemValue(sig.Get),
						ant.FormItemRules(ant.FormRule{Required: true, Message: "不能为空"}))
				})
			}
			tt := ui.NewTester(view, 480, 180)
			tt.Frame()
			// antd 默认 validateTrigger="onChange"：未触碰的空字段不显示错误 / 错误描边。
			if tt.HasText("不能为空") {
				t.Fatal("未触碰的空字段不应显示校验错误")
			}
			if untouched := countRedPixels(tt.Image()); untouched != 0 {
				t.Fatalf("未触碰的空字段不应绘制错误色，got %d 个红像素", untouched)
			}

			// 首次值变化 → touched 置真；填入合法值时仍不显示错误。
			sig.Set("北京")
			tt.Frame()
			tt.Advance(250 * time.Millisecond) // 等 200ms 描边过渡结束
			if tt.HasText("不能为空") {
				t.Fatal("填入有效值后错误文案应消失")
			}
			if good := countRedPixels(tt.Image()); good != 0 {
				t.Fatalf("校验通过后仍残留 %d 个错误红像素（描边未随校验结果恢复）", good)
			}

			// 已触碰后再清空：错误文案与描边都重新出现（双向响应，而非仅首次绑定）。
			sig.Set("")
			tt.Frame()
			tt.Advance(250 * time.Millisecond)
			if !tt.HasText("不能为空") || countRedPixels(tt.Image()) == 0 {
				t.Fatal("触碰后清空，校验错误与错误描边应出现")
			}
			// 再填有效值：错误描边恢复。
			sig.Set("北京")
			tt.Frame()
			tt.Advance(250 * time.Millisecond)
			if tt.HasText("不能为空") || countRedPixels(tt.Image()) != 0 {
				t.Fatal("已触碰字段修正后，错误文案 / 描边应消失")
			}
		})
	}
}
