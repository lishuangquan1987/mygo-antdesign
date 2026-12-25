package ant_test

import (
	"bytes"
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func paginationRoleButtons(tt *ui.Tester) []ui.AccessInfo {
	var out []ui.AccessInfo
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton {
			out = append(out, a)
		}
	}
	return out
}

// paginationScanInputFrame 在空输入框的中央做水平/垂直白→描边扫描。空框
// 的中央没有文字，第一枚非白像素就是1px描边；得到的是可见外框的宽高。
func paginationScanInputFrame(t *testing.T, img *image.RGBA, b ui.Rect) (w, h int) {
	t.Helper()
	isWhite := func(x, y int) bool {
		c := img.RGBAAt(x, y)
		return c.R == 255 && c.G == 255 && c.B == 255
	}
	cx, cy := int(b.X+b.W/2), int(b.Y+b.H/2)
	left, right := cx, cx
	for left > 0 && isWhite(left, cy) {
		left--
	}
	for right < img.Bounds().Dx()-1 && isWhite(right, cy) {
		right++
	}
	top, bottom := cy, cy
	for top > 0 && isWhite(cx, top) {
		top--
	}
	for bottom < img.Bounds().Dy()-1 && isWhite(cx, bottom) {
		bottom++
	}
	return right - left + 1, bottom - top + 1
}

// TestUIUXPaginationSizeGeometry 对照 antd 6.7.2 的 Pagination size：
// pagination/style/index.js:464-474 的 item-size-actual / item-spacing-actual，
// small=docs "small" 的 24px/4px 与 small options（:80-94；marginInlineStart
// 2px、快跳框 24高44宽，size changer 也要传小号），large=40px/12px、快跳框
// 40高50宽。页码项、上一页/下一页箭头、省略号都随 item size；默认与 Middle
// 必须像素一致。大档用 9 页窗口，同时覆盖省略号。
func TestUIUXPaginationSizeGeometry(t *testing.T) {
	dl := ant.DefaultLocale()
	cases := []struct {
		name                    string
		kind                    ant.SizeKind
		item, gap, option       float32
		quickW, quickH, selectH float32
	}{
		{"Small", ant.Small, 24, 4, 2, 44, 24, 24},
		{"Middle", ant.Middle, 32, 8, 16, 50, 32, 32},
		{"Large", ant.Large, 40, 12, 16, 50, 40, 40},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			page := ui.NewSignal(1)
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(8)).Children(func() {
					ant.Pagination(page, 42, ant.PaginationSize(tc.kind),
						ant.PaginationQuickJumper(), ant.PaginationPageSize(5))
				})
			}, 900, 180)
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()

			buttons := paginationRoleButtons(tt)
			if len(buttons) != 9 {
				t.Fatalf("分页项按钮 %d 个，want 9（箭头上/下一页、页码1-5、省略号、9、下一页）", len(buttons))
			}
			for _, b := range buttons {
				if b.Bounds.H != tc.item || b.Bounds.W != tc.item {
					t.Errorf("分页项 %q 尺寸=%v×%v，want %v×%v", b.Name, b.Bounds.W, b.Bounds.H, tc.item, tc.item)
				}
			}

			one, _ := tt.AccessByRole(ui.RoleButton, "1")
			two, _ := tt.AccessByRole(ui.RoleButton, "2")
			gotGap := two.Bounds.X - (one.Bounds.X + one.Bounds.W)
			if gotGap != tc.gap {
				t.Errorf("页码项间距=%.1f，want %.1f", gotGap, tc.gap)
			}
			// 按钮按遍历顺序排列：prev、1..5、省略号、9、next。next 是最后一个。
			next := buttons[len(buttons)-1]
			if next.Name != dl.PaginationNext {
				t.Fatalf("最后按钮可访问名=%q，want %q", next.Name, dl.PaginationNext)
			}

			sel, ok := uiuxSelAccessItem(tt, ui.RolePopUpButton, "")
			if !ok {
				t.Fatal("未找到每页条数选择器")
			}
			if sel.Name != "5 条/页" {
				t.Errorf("每页条数选择器当前值=%q，want 5 条/页", sel.Name)
			}
			if sel.Bounds.H != tc.selectH {
				t.Errorf("每页条数 Select 高度=%.1f，want %.1f", sel.Bounds.H, tc.selectH)
			}

			jumpTo, ok := uiuxSelAccessItem(tt, ui.RoleText, dl.PaginationJumpTo)
			if !ok {
				t.Fatalf("未找到快跳文案 %q", dl.PaginationJumpTo)
			}
			// options 的 MarginStart：root gap 之外再留白。Select 与 jump host
			// 都只取 optionsMargin。由两段间距反推，验证 small 的 2px 特例。
			if got := sel.Bounds.X - (next.Bounds.X + next.Bounds.W) - tc.gap; got != tc.option {
				t.Errorf("page size options 左外边距=%.1f，want %.1f", got, tc.option)
			}
			if got := jumpTo.Bounds.X - (sel.Bounds.X + sel.Bounds.W) - tc.gap; got != tc.option {
				t.Errorf("quick jumper options 左外边距=%.1f，want %.1f", got, tc.option)
			}

			field, ok := tt.AccessByRole(ui.RoleTextField, dl.PaginationJumpLabel)
			if !ok {
				t.Fatalf("未找到快跳输入框 %q", dl.PaginationJumpLabel)
			}
			gotW, gotH := paginationScanInputFrame(t, tt.Image(), field.Bounds)
			if gotW != int(tc.quickW) || gotH != int(tc.quickH) {
				t.Errorf("快跳输入框外框=%d×%d，want %.0f×%.0f", gotW, gotH, tc.quickW, tc.quickH)
			}
			// 键盘仍然能翻页。
			tt.ClickAt(field.Bounds.Center())
			tt.Type("2")
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if page.Peek() != 2 {
				t.Errorf("small/large 快跳输入后 page=%d，want 2", page.Peek())
			}
			tt.Close()
		})
	}
}

// TestUIUXPaginationSizeNormalization：未传/显式 Middle/未知值都应归到
// Middle，三份画面逐像素相同。Small 不应回落为 Middle。
func TestUIUXPaginationSizeNormalization(t *testing.T) {
	render := func(opts ...ant.PaginationOption) []byte {
		page := ui.NewSignal(1)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(8)).Children(func() {
				args := []ant.PaginationOption{ant.PaginationQuickJumper(), ant.PaginationPageSize(10)}
				args = append(args, opts...)
				ant.Pagination(page, 42, args...)
			})
		}, 700, 160)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		out := append([]byte(nil), tt.Image().Pix...)
		tt.Close()
		return out
	}
	unset := render()
	explicit := render(ant.PaginationSize(ant.Middle))
	unknown := render(ant.PaginationSize(ant.SizeKind(99)))
	if !bytes.Equal(unset, explicit) {
		t.Error("默认与显式 PaginationSize(Middle) 画面不逐像素一致")
	}
	if !bytes.Equal(unset, unknown) {
		t.Error("未知 PaginationSize 未归一化为 Middle")
	}
	if bytes.Equal(unset, render(ant.PaginationSize(ant.Small))) {
		t.Error("Small 与 Middle 画面相同，尺寸选项未生效")
	}
}

// TestUIUXPaginationCompactSmallGeometry：紧凑密度把间距单位压到3px，
// Small 的设计比例（24/32→18、4→3、44→33）仍要完整；此前同一几何下
// 快跳 TextInput 的内层底色会盖住上下描边，只剩左右括号。
func TestUIUXPaginationCompactSmallGeometry(t *testing.T) {
	dl := ant.DefaultLocale()
	page := ui.NewSignal(1)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light(ant.WithDensity(ant.Compact)))
		ui.Column().Style(s.Padding(8)).Children(func() {
			ant.Pagination(page, 42, ant.PaginationSize(ant.Small),
				ant.PaginationQuickJumper(), ant.PaginationPageSize(5))
		})
	}, 900, 180)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	buttons := paginationRoleButtons(tt)
	if len(buttons) != 9 {
		t.Fatalf("紧凑 Small 分页项按钮=%d，want 9", len(buttons))
	}
	for _, b := range buttons {
		if b.Bounds.H != 18 || b.Bounds.W < 18 {
			t.Errorf("紧凑 Small 页码项 %q=%v×%v，want 高18、宽≥18", b.Name, b.Bounds.W, b.Bounds.H)
		}
	}
	if w := buttons[0].Bounds.W; w != 18 {
		t.Errorf("紧凑 Small 上一页箭头宽=%.1f，want 18", w)
	}
	if w := buttons[len(buttons)-1].Bounds.W; w != 18 {
		t.Errorf("紧凑 Small 下一页箭头宽=%.1f，want 18", w)
	}
	one, _ := tt.AccessByRole(ui.RoleButton, "1")
	two, _ := tt.AccessByRole(ui.RoleButton, "2")
	if got := two.Bounds.X - (one.Bounds.X + one.Bounds.W); got != 3 {
		t.Errorf("紧凑 Small 页码项间距=%.1f，want 3", got)
	}
	sel, ok := uiuxSelAccessItem(tt, ui.RolePopUpButton, "")
	if !ok {
		t.Fatal("未找到每页条数选择器")
	}
	if sel.Bounds.H != 18 {
		t.Errorf("紧凑 Small 每页条数 Select 高=%.1f，want 18", sel.Bounds.H)
	}
	jumpTo, ok := uiuxSelAccessItem(tt, ui.RoleText, dl.PaginationJumpTo)
	if !ok {
		t.Fatalf("未找到快跳文案 %q", dl.PaginationJumpTo)
	}
	next := buttons[len(buttons)-1]
	if got := sel.Bounds.X - (next.Bounds.X + next.Bounds.W) - 3; got != 1.5 {
		t.Errorf("紧凑 Small options 左外边距=%.1f，want 1.5", got)
	}
	if got := jumpTo.Bounds.X - (sel.Bounds.X + sel.Bounds.W) - 3; got != 1.5 {
		t.Errorf("紧凑 Small quick jumper 左外边距=%.1f，want 1.5", got)
	}
	field, ok := tt.AccessByRole(ui.RoleTextField, dl.PaginationJumpLabel)
	if !ok {
		t.Fatalf("未找到快跳输入框 %q", dl.PaginationJumpLabel)
	}
	gotW, gotH := paginationScanInputFrame(t, tt.Image(), field.Bounds)
	if gotW != 33 || gotH != 18 {
		t.Errorf("紧凑 Small 快跳输入框外框=%d×%d，want 33×18", gotW, gotH)
	}
	tt.Close()
}
