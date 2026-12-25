// 本文件覆盖 Typography / Divider / Layout 三个示例包的通用校验：
// 元数据完整、代码提取成功、示例可在亮暗两种主题下渲染。
package typography_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/display"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/divider"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/feedback"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/input"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/layout"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/nav"
	selectdemo "github.com/lishuangquan1987/mygo-antdesign/v2/samples/selectdemo"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/typography"
)

var demos = []struct {
	name string
	d    samples.WidgetDemo
}{
	{"Typography", typography.Demo()},
	{"Divider", divider.Demo()},
	{"Layout", layout.Demo()},
	{"Input", input.Demo()},
	{"Select", selectdemo.Demo()},
	{"Display", display.Demo()},
	{"Feedback", feedback.Demo()},
	{"Nav", nav.Demo()},
}

func TestDemoCompleteness(t *testing.T) {
	for _, dc := range demos {
		d := dc.d
		if d.Name == "" || d.Category == "" || d.Summary == "" {
			t.Errorf("%s: Demo 元数据不完整: %v / %v / %v", dc.name, d.Name, d.Category, d.Summary)
		}
		if len(d.Samples) < 3 {
			t.Fatalf("%s: 示例数 = %d, want >= 3", dc.name, len(d.Samples))
		}
		for _, s := range d.Samples {
			if s.Title == "" || s.Description == "" {
				t.Errorf("%s: 示例 %q 缺少标题或描述", dc.name, s.Title)
			}
			if s.Code == "" || strings.Contains(s.Code, "// 未找到") || strings.Contains(s.Code, "// 标记段") {
				t.Errorf("%s: 示例 %q 的代码片段提取失败: %.40s…", dc.name, s.Title, s.Code)
			}
			if !strings.Contains(s.Code, "ant.") {
				t.Errorf("%s: 示例 %q 的代码不是真实用法", dc.name, s.Title)
			}
			if s.View == nil {
				t.Errorf("%s: 示例 %q 缺少 View", dc.name, s.Title)
			}
		}
	}
}

func TestDemoViewsRenderAllThemes(t *testing.T) {
	// 设计上持续动画的示例：会不断请求下一帧，不属于「意外失控」。
	// 只登记有明确无限动效的示例；新增条目须写明原因，其余示例仍须稳定。
	infiniteMotion := map[string]bool{
		"Display/状态徽标":        true, // BadgeStatusProcessing 的 1.2s 无限呼吸环
		"Display/时间轴待办节点":     true, // Timeline pending 的旋转加载指示
		"Display/骨架动画":        true, // SkeletonActive 的 1.4s 无限扫光
		"Feedback/可交互进度条":     true, // ProgressActive 的 2.4s 无限扫光
		"Display/锚点、瀑布流与边框流光": true, // BorderBeam 的 3s 无限旋转 conic 描边
		"Display/渐变流光描边":      true, // BorderBeam 的 3s 无限旋转 conic 描边
	}
	for _, dc := range demos {
		for _, s := range dc.d.Samples {
			for _, tk := range []*ant.AntToken{
				ant.Light(),
				ant.Dark(),
				ant.Light(ant.WithDensity(ant.Compact)),
			} {
				token := tk
				v := s.View
				tt := ui.NewTester(func() {
					ant.Apply(token)
					v()
				}, 480, 240)
				tt.Frame()
				// 首帧后允许再收敛一帧：滚动容器里的吸底元素等布局在部分字体
				// 度量下需要第二次布局才稳定（非持续动画）。之后仍请求帧才算失控。
				if tt.FrameRequested() {
					tt.Frame()
				}
				if tt.FrameRequested() && !infiniteMotion[dc.name+"/"+s.Title] {
					t.Errorf("%s 示例 %q 持续请求帧", dc.name, s.Title)
				}
			}
		}
	}
}
