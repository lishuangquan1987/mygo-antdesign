package sample_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	sample "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/alldemos"
)

// allDemos 返回 Gallery 注册的全部示例分组。
func allDemos() []sample.WidgetDemo { return alldemos.All() }

// TestAllDemoSamplesRender 校验每个示例分组：
//   - 至少一个示例；
//   - 代码片段由 // sample: 标记成功提取（非空、非错误提示）；
//   - 在亮/暗主题下都能渲染出帧。
func TestAllDemoSamplesRender(t *testing.T) {
	for _, d := range allDemos() {
		if d.Name == "" || d.Summary == "" {
			t.Errorf("示例分组缺少 Name/Summary：%+v", d)
		}
		if len(d.Samples) == 0 {
			t.Fatalf("%s 没有示例", d.Name)
		}
		for _, s := range d.Samples {
			if s.Title == "" || s.Description == "" {
				t.Errorf("%s 的示例缺少标题/描述", d.Name)
			}
			if strings.TrimSpace(s.Code) == "" ||
				strings.HasPrefix(s.Code, "// 未找到") ||
				strings.HasPrefix(s.Code, "// 标记段") {
				t.Errorf("%s/%s 代码片段提取失败：%.60q", d.Name, s.Title, s.Code)
				continue
			}
			if s.View == nil {
				t.Errorf("%s/%s 缺少 View", d.Name, s.Title)
				continue
			}
			for _, tk := range []*ant.AntToken{ant.Light(), ant.Dark()} {
				token := tk
				view := func() {
					ant.Apply(token)
					s.View()
				}
				tt := ui.NewTester(view, 720, 520)
				tt.Frame()
				if tt.Image() == nil {
					t.Errorf("%s/%s 在 %v 主题下无渲染帧", d.Name, s.Title, token.Density)
				}
			}
		}
	}
}
