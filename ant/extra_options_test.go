package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestExtraOptionsSmoke 覆盖缺口控件里「只设置配置字段」的 Option：
// 字段拼错或没被读取时不会编译失败，只有渲染能发现。
func TestExtraOptionsSmoke(t *testing.T) {
	cases := []struct {
		name string
		view func(*ui.Context)
	}{
		{"qrcode-size", func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ant.QRCode(c, "https://example.com", ant.QRCodeSizeDIP(96))
		}},
		{"carousel-no-dots", func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ant.Carousel(c, []func(){
				func() { ui.Text(c, "第一页") },
				func() { ui.Text(c, "第二页") },
			}, ant.CarouselDots(false), ant.CarouselArrows(), ant.CarouselHeight(20))
		}},
		{"transfer-options", func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			right := []string{"b"}
			ant.Transfer(c, &right, []ant.TransferItem{{Key: "a", Label: "甲"}, {Key: "b", Label: "乙"}},
				ant.TransferTitles("待选", "已选"), ant.TransferSearchable(true))
		}},
		{"treeselect-options", func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			sel := ""
			ant.TreeSelect(c, &sel, []ant.TreeNode{
				{Label: "根", Children: []ant.TreeNode{{Label: "叶", Key: "leaf"}}},
			}, ant.Disabled(false), ant.OnChange(func() {}))
		}},
		{"upload-options", func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			// 超长文件名走 trimName 的截断分支：文件列表由调用方持有，预置即可。
			files := []ant.UploadFile{{Name: "2026 年第三季度财务报告最终版.pdf"}}
			ant.Upload(c, &files,
				ant.UploadPictureCard(),
				ant.UploadExtensions([]string{"pdf", "png"}),
				ant.UploadMaxCount(3),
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
