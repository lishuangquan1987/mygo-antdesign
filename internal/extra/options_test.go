package extra_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal/extra"
	"github.com/lishuangquan1987/mygo-antdesign/internal/theme"
)

// TestOptionsSmoke 覆盖 extra 包里「只设置配置字段」的 Option：
// 字段拼错或没被读取时不会编译失败，只有渲染能发现。
func TestOptionsSmoke(t *testing.T) {
	cases := []struct {
		name string
		view func(*ui.Context)
	}{
		{"qrcode-size", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			extra.QRCode(c, "https://example.com", extra.QRCodeSize(96))
		}},
		{"carousel-no-dots", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			extra.Carousel(c, []func(*ui.Context){
				func(c *ui.Context) { ui.Text(c, "第一页") },
				func(c *ui.Context) { ui.Text(c, "第二页") },
			}, extra.CarouselDots(false), extra.CarouselArrows(true), extra.CarouselHeight(80))
		}},
		{"transfer-options", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			right := []string{"b"}
			extra.Transfer(c, []extra.TransferItem{{Key: "a", Label: "甲"}, {Key: "b", Label: "乙"}},
				&right, extra.TransferTitles("待选", "已选"), extra.TransferSearchable(true))
		}},
		{"treeselect-options", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			sel := ""
			extra.TreeSelect(c, &sel, []extra.TreeNode{
				{Label: "根", Children: []extra.TreeNode{{Label: "叶", Key: "leaf"}}},
			}, extra.TreeSelectDisabled(false), extra.TreeSelectOnSelect(func(string) {}))
		}},
		{"upload-options", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			extra.Upload(c,
				extra.UploadPictureCard(),
				extra.UploadExtensions("pdf", "png"),
				extra.UploadMaxCount(3),
				// 超长文件名走 trimName 的截断分支。
				extra.UploadInitial("2026 年第三季度财务报告最终版.pdf"),
			)
		}},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(tc.view, 720, 480)
			tt.Frame()
			if tt.Image() == nil {
				t.Fatal("无渲染帧")
			}
		})
	}
}
