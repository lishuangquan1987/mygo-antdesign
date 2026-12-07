package sample_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
	"github.com/lishuangquan1987/mygo-antdesign/internal/golden"
)

// controlManifest 记录逐示例基线的生成平台（字体栈不同会导致跨平台像素差异）。
type controlManifest struct {
	GOOS   string `json:"goos"`
	GOARCH string `json:"goarch"`
}

// controlCombo 一种亮暗 × 密度组合。
type controlCombo struct {
	name    string
	dark    bool
	density ant.Density
}

// controlCombos 与 Gallery 级基线保持一致的 4 种组合。
var controlCombos = []controlCombo{
	{"light-standard", false, ant.Comfortable},
	{"dark-standard", true, ant.Comfortable},
	{"light-compact", false, ant.Compact},
	{"dark-compact", true, ant.Compact},
}

// controlFile 把示例名与组合转成安全文件名。
func controlFile(group string, index int, title, combo string) string {
	name := fmt.Sprintf("%s-%02d-%s-%s", group, index+1, title, combo)
	repl := strings.NewReplacer("/", "_", `\`, "_", ":", "_", "*", "_", "?", "_", " ", "_")
	return repl.Replace(name) + ".png"
}

// animated 记录含加载动画或网络依赖的示例：逐帧像素不稳定，不纳入基线。
var animated = map[string]bool{
	"Button/加载中状态":          true, // 加载态 spinner 逐帧不同
	"反馈/加载中":                true,
	"原生补全/RemoteImage 网络图片": true,
	"反馈/居中加载":               true, // Spinner 旋转逐帧不同
	"选择控件/开关加载中":            true, // 加载态内含旋转指示
	"数据展示/骨架动画":             true, // SkeletonActive 呼吸动画逐帧不同
}

// TestControlScreenshots 生成/比对「逐示例」截图基线（docs/design/07 §5.2 / F6）：
// 每个示例按 4 种亮暗 × 密度组合以 480×360 渲染，与
// samples/testdata/golden/controls/ 逐字节比对；首次运行生成基线。跨平台只渲染
// 不比对（基线带 manifest 平台信息）。
func TestControlScreenshots(t *testing.T) {
	dir := filepath.Join("testdata", "golden", "controls")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(dir, "manifest.json")
	var m controlManifest
	if data, err := os.ReadFile(manifestPath); err == nil {
		_ = json.Unmarshal(data, &m)
	}
	// 基线平台逐字节比对；非基线平台默认只渲染不比对，只有显式
	// GOLDEN_TOLERANCE=1 时才做像素容差比对（CI 的 visual 任务开启）。
	crossPlatform := os.Getenv("GOLDEN_TOLERANCE") != ""
	otherPlatform := m.GOOS != "" && (m.GOOS != runtime.GOOS || m.GOARCH != runtime.GOARCH)

	render := func(s func(*ui.Context), cb controlCombo) []byte {
		view := func(c *ui.Context) {
			token := ant.Light(ant.WithDensity(cb.density))
			if cb.dark {
				token = ant.Dark(ant.WithDensity(cb.density))
			}
			ant.Apply(c, token)
			// 基线画布用容器白底（antd 文档的卡片底）+ 16px 内边距：页面灰 #f5f5f5 与
			// colorFillTertiary / colorBgContainerDisabled 同色，会让禁用态、填充态、
			// 进度轨道在基线里「隐形」；贴边则会让首行 / 首列字形被裁。
			page := ui.Column(c).Fill().Padding(c.Theme().Space(4)).Background(token.BgContainer)
			page.Children(func() { s(c) })
		}
		tt := ui.NewTester(view, 480, 360)
		// 与 Gallery 一致：原生控件文案 / 日期格式随 MyGo 的 zh-Hans。
		tt.SetLocale("zh-Hans")
		tt.Frame()
		img := tt.Image()
		if img == nil {
			t.Fatal("无渲染帧")
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			t.Fatalf("编码 PNG 失败: %v", err)
		}
		return buf.Bytes()
	}

	wrote := false
	for _, demo := range allDemos() {
		for i, s := range demo.Samples {
			if animated[demo.Name+"/"+s.Title] {
				// 含加载动画的示例逐帧像素不稳定，不纳入逐字节基线。
				continue
			}
			for _, cb := range controlCombos {
				path := filepath.Join(dir, controlFile(demo.Name, i, s.Title, cb.name))
				got := render(s.View, cb)
				if otherPlatform && !crossPlatform {
					continue
				}
				if otherPlatform {
					// 非基线平台：用像素容差做粗粒度守卫，基线缺失则跳过。
					want, err := os.ReadFile(path)
					if err != nil {
						continue
					}
					rep, err := golden.Compare(want, got, golden.FromEnv())
					if err != nil {
						t.Fatalf("跨平台比对 %s 失败: %v", path, err)
					}
					if !rep.OK {
						t.Errorf("逐示例截图跨平台容差比对未通过：%s（%s）", path, rep)
					}
					continue
				}
				want, err := os.ReadFile(path)
				if err != nil {
					if err := os.WriteFile(path, got, 0o644); err != nil {
						t.Fatal(err)
					}
					wrote = true
					continue
				}
				if !bytes.Equal(want, got) {
					t.Errorf("逐示例截图与基线不一致：%s（如为预期改动，删除该文件重新生成）", path)
				}
			}
		}
	}
	if wrote {
		data, err := json.MarshalIndent(controlManifest{GOOS: runtime.GOOS, GOARCH: runtime.GOARCH}, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(manifestPath, append(data, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
