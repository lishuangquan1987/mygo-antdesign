package antmobile

import (
	"bytes"
	"encoding/json"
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
// 基线平台（manifest 记录的 windows/amd64）逐字节比对；其他平台默认只渲染
// 不比对（与桌面 golden 同约定），设置 GOLDEN_TOLERANCE 时改用像素容差比对。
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
	m, hasManifest := readMobileManifest(manifestPath)
	otherPlatform := hasManifest && (m.GOOS != runtime.GOOS || m.GOARCH != runtime.GOARCH)
	crossPlatform := os.Getenv("GOLDEN_TOLERANCE") != ""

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
	wrote := false
	for _, s := range shots {
		if only != "" && !containsFold(s.name, only) {
			continue
		}
		for _, cb := range mobileCombos {
			name := golden.ControlFile("mobile-"+s.name, 0, cb.name)
			path := filepath.Join(dir, name)
			frame := renderMobile(t, s.view, cb.tok, s.w, s.h)
			want, readErr := os.ReadFile(path)
			// 非基线平台：默认只渲染不比对；GOLDEN_TOLERANCE 时做像素容差比对。
			if otherPlatform {
				if !crossPlatform || readErr != nil {
					continue
				}
				rep, err := golden.Compare(want, frame, golden.FromEnvAutoHeight())
				if err != nil {
					t.Fatalf("跨平台比对 %s 失败: %v", path, err)
				}
				if !rep.OK {
					t.Errorf("移动端截图跨平台容差比对未通过：%s（%s；如为预期改动，在基线平台重新生成）", path, rep)
				}
				continue
			}
			if readErr != nil {
				if !os.IsNotExist(readErr) {
					t.Fatalf("读取移动端基线 %s 失败: %v", path, readErr)
				}
				// 基线平台首次生成。
				if err := os.WriteFile(path, frame, 0o644); err != nil {
					t.Fatal(err)
				}
				wrote = true
				continue
			}
			// 基线平台逐字节比对（与桌面 Gallery 基线同一严格度）。
			if !bytes.Equal(want, frame) {
				detail := ""
				if rep, err := golden.Compare(want, frame, golden.Exact); err == nil {
					detail = rep.String()
				}
				t.Errorf("移动端截图与基线不一致：%s（%s；如为预期改动，删除该文件重新生成）", path, detail)
			}
		}
	}
	// 清单只在基线的实际生成/缺失后写入，并记录当前运行平台（不再无条件
	// 写死 windows/amd64）：非基线平台渲染不会污染基线目录与平台来源。
	if wrote || !hasManifest {
		writeMobileManifest(t, manifestPath, len(mobileCombos))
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

// mobileManifest 记录移动端基线生成平台与组合数（字段沿用历史大写键名）。
type mobileManifest struct {
	GOOS   string `json:"GOOS"`
	GOARCH string `json:"GOARCH"`
	Combos int    `json:"combos"`
}

// readMobileManifest 读取平台清单；缺失或损坏时返回 ok=false（按首次生成处理）。
func readMobileManifest(path string) (mobileManifest, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return mobileManifest{}, false
	}
	var m mobileManifest
	if err := json.Unmarshal(data, &m); err != nil || m.GOOS == "" || m.GOARCH == "" {
		return mobileManifest{}, false
	}
	return m, true
}

// writeMobileManifest 以当前运行平台写入清单。
func writeMobileManifest(t *testing.T, path string, combos int) {
	t.Helper()
	data, err := json.Marshal(mobileManifest{GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, Combos: combos})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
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
