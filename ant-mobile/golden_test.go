package antmobile

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal/golden"
)

// combo 亮暗组合（移动端只有 2 组合，无紧凑密度——docs/design/16 §5.3）。
type mobileCombo struct {
	name string
	tok  *MobileToken
}

var mobileCombos = []mobileCombo{
	{"light", Light()},
	{"dark", Dark()},
}

// TestMobileScreenshots 生成 / 比对移动端逐示例截图基线（2 组合）。
// 基线目录 samples/testdata/golden/mobile/，命名沿用 ASCII 规则；
// 首次运行生成基线，非基线平台只渲染不比对（与桌面 golden 同约定）。
// 调试：MOBILE_GOLDEN_OUT 换输出目录，MOBILE_GOLDEN_ONLY 过滤用例名。
func TestMobileScreenshots(t *testing.T) {
	if os.Getenv("MOBILE_GOLDEN_SKIP") != "" {
		t.Skip("MOBILE_GOLDEN_SKIP")
	}
	dir := filepath.Join("..", "samples", "testdata", "golden", "mobile")
	if v := os.Getenv("MOBILE_GOLDEN_OUT"); v != "" {
		dir = v
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(dir, "manifest.json")
	if _, err := os.Stat(manifestPath); os.IsNotExist(err) {
		writeMobileManifest(t, manifestPath)
	}

	type shot struct {
		name string
		view func()
		w, h float32
	}
	shots := []shot{
		{"button", func() {
			ui.Column().Style(st.Gap(0)).Children(func() {
				Button("主要按钮", ButtonColor(ColorPrimary))
				Button("次要", ButtonFill(FillOutline))
				Button("禁用", ButtonDisabled(true))
			})
		}, 220, 180},
		{"tag-badge", func() {
			ui.Row().Style(st.Gap(0)).Children(func() {
				Tag("标签", TagColor(ColorPrimary))
				Tag("成功", TagColor(ColorSuccess), TagRound(true))
				Badge("5")
			})
		}, 240, 80},
		{"list", func() {
			List([]ListItem{
				{Title: "订单详情", Extra: "查看", Arrow: true},
				{Title: "收货地址"},
			}, ListHeader("分组"))
		}, 320, 180},
		{"switch-checkbox", func() {
			ui.Column().Style(st.Gap(0)).Children(func() {
				Switch(ui.NewSignal(true))
				Checkbox(ui.NewSignal(true), "选项")
			})
		}, 220, 120},
		{"input", func() {
			Input(ui.NewSignal(""), InputPlaceholder("请输入"))
		}, 240, 60},
		{"dialog", func() {
			Dialog(ui.NewSignal(true), "提示", DialogContent("确定删除吗？"))
		}, 390, 260},
		{"progress", func() {
			ui.Column().Style(st.Gap(0)).Children(func() {
				ProgressBar(ui.NewSignal[float32](72), ProgressBarText(true))
				ProgressCircle(ui.NewSignal[float32](72))
			})
		}, 240, 160},
		{"empty-result", func() {
			ui.Column().Style(st.Gap(0)).Children(func() {
				Empty()
				Result("提交成功")
			})
		}, 300, 380},
	}

	only := os.Getenv("MOBILE_GOLDEN_ONLY")
	for _, s := range shots {
		if only != "" && !containsFold(s.name, only) {
			continue
		}
		for _, cb := range mobileCombos {
			name := golden.ControlFile("mobile-"+s.name, 0, cb.name)
			path := filepath.Join(dir, name)
			frame := renderMobile(t, s.view, cb.tok, s.w, s.h)
			want, err := os.ReadFile(path)
			if err != nil {
				// 首次生成。
				if err := os.WriteFile(path, frame, 0o644); err != nil {
					t.Fatal(err)
				}
				continue
			}
			// 基线平台逐字节比对；其他平台只渲染不比对。
			if !baselinePlatform() {
				continue
			}
			rep, err := golden.Compare(want, frame, golden.FromEnvAutoHeight())
			if err != nil {
				t.Fatalf("比对 %s 失败: %v", path, err)
			}
			if !rep.OK {
				t.Errorf("移动端截图与基线不一致：%s（如为预期改动，删除该文件重新生成）", path)
			}
		}
	}
}

// renderMobile 在 Tester 中按 token 渲染一帧并编码 PNG。
func renderMobile(t *testing.T, view func(), tok *MobileToken, w, h float32) []byte {
	t.Helper()
	sub := func() {
		Sub(tok).Children(view)
	}
	tt := ui.NewTester(sub, w, h)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame() // 第二帧：布局稳定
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

// baselinePlatform 报告当前平台是否为截图基线平台（windows/amd64）。
func baselinePlatform() bool {
	return runtime.GOOS == "windows" && runtime.GOARCH == "amd64"
}

func writeMobileManifest(t *testing.T, path string) {
	t.Helper()
	content := "{\"GOOS\":\"windows\",\"GOARCH\":\"amd64\",\"combos\":2}\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func containsFold(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || indexOfFold(s, sub) >= 0)
}

func indexOfFold(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if eqFold(s[i:i+len(sub)], sub) {
			return i
		}
	}
	return -1
}

func eqFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}
