package sample_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal/golden"
	sample "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/native"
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

// 基线画布（DIP）。宽从 controlW 起、高最小 controlH；内容放不下时按内容
// 加宽（步长 controlStepW，上限 controlMaxW）/ 加高（上限 controlMaxH），
// 见 controlCanvas。
const (
	controlW      = 480
	controlH      = 360
	controlPad    = 16 // 标准密度下 Padding(Space(4)) 的像素值
	controlStepW  = 160
	controlMaxW   = 1200
	controlMaxH   = 1600
	controlProbeH = 2400 // 量内容自然高度用的画布高度
)

// controlNow 是基线的固定时钟：加载指示器、骨架呼吸这类逐帧动画在固定时刻
// 的像素是确定的，含动画的示例也能进逐字节基线（此前只能整段排除）。
var controlNow = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

// animated 记录含逐帧动画（加载指示器、骨架呼吸）或网络依赖的示例：冒烟测试
// （animated_test.go）对它们推进时间多帧渲染。基线用固定时钟 controlNow 截
// 确定的一帧，动画示例不再排除；网络图片在无头渲染的首帧只会画出占位圆
// （下载不会在渲染完成前结束），同样确定。
var animated = map[string]bool{
	"Button/加载中状态":          true, // 加载态 spinner 逐帧不同
	"反馈/加载中":                true,
	"原生补充/RemoteImage 网络图片": true,
	"反馈/居中加载":               true, // Spinner 旋转逐帧不同
	"选择控件/开关加载中":            true, // 加载态内含旋转指示
	"数据展示/骨架动画":             true, // SkeletonActive 呼吸动画逐帧不同
}

// controlInteract 列出弹出类示例截图前要做的交互：不点触发器，截图里只有一个
// 「打开对话框」按钮，看不到控件本身。按顺序执行，每步一种：
//
//	click:文案    点击显示该文案的元素
//	hover:文案    把指针移到该元素上（Tooltip / 悬停下拉）
//	right:文案    在该元素上点右键
//	combo:序号    点击第 N 个组合框（下拉 / 自动补全等无 accessible name 的触发器）
//	popup:序号    点击第 N 个弹出按钮（日期等 PopUpButton）
//	field:序号    点击第 N 个文本输入框（提及等多行输入）
//	type:文本     向焦点控件输入文本
//	wait:毫秒     推进虚拟时钟（Advance），等打开动画播完
var controlInteractions = map[string][]string{
	// 对话框 / 确认
	"反馈/模态对话框":           {"click:打开对话框", "wait:300"},
	"反馈/按钮文案":            {"click:打开对话框", "wait:300"},
	"反馈/单按钮对话框":          {"click:打开提示框", "wait:300"},
	"反馈/确认对话":            {"click:删除项目", "wait:300"},
	"反馈/确认回调":            {"click:打开", "wait:300"},
	"反馈/确认文案":            {"click:删除记录", "wait:300"},
	"主题与本地化/Locale 文案替换": {"click:删除", "wait:300"}, // 抽屉
	"反馈/抽屉":              {"click:打开抽屉", "wait:400"},
	"反馈/抽屉宽度":            {"click:默认宽度", "wait:400"},
	"反馈/可关闭抽屉":           {"click:打开可关闭抽屉", "wait:400"},
	// 轻提示 / 通知
	"反馈/轻提示与通知": {"click:成功消息", "click:通知", "wait:300"},
	"反馈/通知类型":   {"click:部署完成", "click:有可用更新", "click:磁盘空间不足", "click:构建失败", "wait:300"},
	"反馈/轻提示类型":  {"click:成功", "click:警告", "click:错误", "click:信息", "wait:300"},
	"反馈/通知时长":   {"click:短时通知", "wait:300"},
	// MyGo 的轻提示最多同屏 3 条（toastLimit）：先点「信息」让它被挤出，保留警告 / 错误 / 成功
	"反馈/Notify 通知样式":  {"click:信息", "click:警告", "click:错误", "click:成功", "wait:300"},
	"反馈/消息 key 与手动关闭": {"click:推进上传状态", "click:推进上传状态", "wait:300"},
	"反馈/通知 key":       {"click:刷新同步状态", "wait:300"},
	"反馈/水印、引导与通知":     {"click:显示通知", "wait:300"},
	// 气泡 / 引导（Tooltip 复用 MyGo TooltipBase：悬停 0.6s 后才显示，wait 要更长）
	"反馈/文字提示与气泡确认":    {"click:删除", "wait:300", "hover:悬停提示", "wait:800"},
	"反馈/气泡卡片":         {"click:显示气泡", "wait:300"},
	"反馈/富内容气泡":        {"click:查看负责人", "wait:300"},
	"反馈/长文提示":         {"hover:悬停查看", "wait:800"},
	"反馈/彩色提示":         {"hover:彩色气泡", "wait:800"},
	"反馈/引导文案":         {"click:开始引导", "wait:300"},
	"主题与本地化/焦点环与反色文字": {"hover:悬停查看提示", "wait:800"},
	// 右键 / 下拉菜单
	"反馈/右键菜单":   {"right:右键这一行打开菜单", "wait:200"},
	"导航/下拉菜单":   {"click:点击触发", "wait:300"},
	"导航/禁用菜单项":  {"click:更多操作", "wait:300"},
	"导航/下拉悬停延迟": {"hover:悬停 600ms 后弹出", "wait:900"},
	// 下拉 / 级联 / 树选择 / 日期时间
	"选择控件/下拉选择":   {"combo:0", "wait:300"},
	"选择控件/多选与可搜索": {"combo:0", "wait:300"},
	"选择控件/下拉尺寸":   {"popup:1", "wait:300"},
	"选择控件/可清除下拉":  {"combo:0", "wait:300"},
	"选择控件/泛型下拉":   {"combo:0", "wait:300"},
	"缺口控件/级联选择":   {"click:请选择地区", "wait:300"},
	"缺口控件/树形下拉选择": {"click:选择部门", "wait:300"},
	"输入框/日期与时间":   {"click:日期", "wait:300"},
	"输入框/日期尺寸":    {"popup:0", "wait:300"},
	"输入框/表单内日期":   {"popup:0", "wait:300"},
	// 取色
	"输入框/取色块":  {"click:选择颜色", "wait:300"},
	"缺口控件/取色块": {"click:选择颜色", "wait:300"},
	// 自动补全 / 提及
	"输入框/自动补全":         {"combo:0", "type:上", "wait:200"},
	"选择控件/自动补全建议":      {"combo:0", "type:上", "wait:200"},
	"选择控件/自定义候选":       {"combo:0", "type:产", "wait:200"},
	"输入框/提及（Mentions）": {"field:0", "type:@", "wait:200"},
	"选择控件/提及候选":        {"field:0", "type:@", "wait:200"},
	// 图片预览
	"数据展示/图片":     {"click:放大预览", "wait:300"},
	"数据展示/图片预览开关": {"click:放大预览", "wait:300"},
	// 折叠 / 树：展开后才能看到内容
	"数据展示/手风琴折叠":    {"click:账号设置", "wait:300"},
	"数据展示/透明折叠":     {"click:为什么没有描边？", "wait:300"},
	"数据展示/折叠面板受控展开": {"click:全部展开", "wait:300"},
	"缺口控件/受控展开树":    {"click:展开全部", "wait:300"},
	// 表格：点表头出现排序箭头
	"表格/排序变化回调": {"click:姓名", "wait:200"},
}

// controlFile 把示例名与组合转成安全文件名。
func controlFile(group string, index int, title, combo string) string {
	name := fmt.Sprintf("%s-%02d-%s-%s", group, index+1, title, combo)
	repl := strings.NewReplacer("/", "_", `\`, "_", ":", "_", "*", "_", "?", "_", " ", "_")
	return repl.Replace(name) + ".png"
}

// controlForceCanvas 固定个别示例的画布：内容本身 480 宽放得下，但弹出层会盖住
// 后续要点的触发器（通知卡片 384 宽、右上对齐，在 480 宽的画布上压住同一行的
// 其余按钮），加宽后触发器与弹出层才互不遮挡。高度仍按内容量。
var controlForceCanvas = map[string][2]int{
	// 模态对话框宽 520（antd 默认），480 的画布会裁掉右侧按钮
	"反馈/模态对话框":  {640, controlH},
	"反馈/按钮文案":   {640, controlH},
	"反馈/确认对话":   {640, controlH},
	"反馈/确认回调":   {640, controlH},
	"反馈/单按钮对话框": {640, controlH},
	// 通知卡片 / 轻提示盖住同一行其余触发器
	"反馈/通知类型":         {960, controlH},
	"反馈/轻提示类型":        {960, controlH},
	"反馈/Notify 通知样式":  {960, controlH},
	"反馈/消息 key 与手动关闭": {960, controlH},
}

// controlSteps 返回示例的交互步骤（可能为 nil）。
func controlSteps(group, title string) []string {
	return controlInteractions[group+"/"+title]
}

// controlView 包一层与基线画布一致的宿主：内边距 Space(4)，底色 bg。
func controlView(s func(), cb controlCombo, bg style.Color) func() {
	return func() {
		c := ui.Current()
		token := ant.Light(ant.WithDensity(cb.density))
		if cb.dark {
			token = ant.Dark(ant.WithDensity(cb.density))
		}
		ant.Apply(token)
		// 基线画布用容器白底（antd 文档的卡片底）+ 16px 内边距：页面灰 #f5f5f5 与
		// colorFillTertiary / colorBgContainerDisabled 同色，会让禁用态、填充态、
		// 进度轨道在基线里「隐形」；贴边则会让首行 / 首列字形被裁。
		// v2 视图只运行一次：内边距与底色在构建时取自当前主题和固定的基线组合，
		// 组合不切换，无需动态样式。
		page := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(c.Theme().Space(4)), style.Background(bg))
		page.Children(func() { s() })
	}
}

// controlInteract 在 tt 上执行交互步骤；找不到目标时直接失败（文案改名后
// 截图会悄悄退回「只有触发器」，必须暴露）。name 只用于报错。
//
// v2 的 ui.Tester 每个输入步骤（Click / Hover / RightClick / ClickAt / Type）
// 都以一帧结束并把虚拟时钟推进 16ms；wait 用 Advance 推进时钟并运行到期的帧。
func controlInteract(t *testing.T, tt *ui.Tester, name string, steps []string) {
	t.Helper()
	for _, step := range steps {
		kind, arg, _ := strings.Cut(step, ":")
		fail := func(format string, args ...any) {
			t.Helper()
			t.Fatalf("%s：%s 步骤失败："+format, append([]any{name, step}, args...)...)
		}
		switch kind {
		case "click":
			if err := tt.Click(arg); err != nil {
				fail("点击 %q 失败: %v", arg, err)
			}
		case "hover":
			// Hover 等价于 Find 后把指针移到元素中心（MoveTo）。
			if err := tt.Hover(arg); err != nil {
				fail("悬停 %q 失败: %v", arg, err)
			}
		case "right":
			if err := tt.RightClick(arg); err != nil {
				fail("右键 %q 失败: %v", arg, err)
			}
		case "combo", "popup", "field":
			n, err := strconv.Atoi(arg)
			if err != nil {
				fail("序号无效")
			}
			// combo 与 popup 等价：下拉 / 日期等「点击弹出面板」的触发器，
			// 有值时是 PopUpButton、无值时可搜索的是 ComboBox，按出现顺序取第 N 个。
			roles := map[ui.AccessRole]bool{ui.RoleComboBox: true, ui.RolePopUpButton: true}
			if kind == "field" {
				roles = map[ui.AccessRole]bool{ui.RoleTextField: true}
			}
			var boxes []ui.Rect
			for _, a := range tt.AccessAll() {
				if roles[a.Role] {
					boxes = append(boxes, a.Bounds)
				}
			}
			if n >= len(boxes) {
				fail("只有 %d 个可点击的触发器，点不到第 %d 个", len(boxes), n)
			}
			b := boxes[n]
			tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
		case "type":
			tt.Type(arg)
		case "wait":
			ms, err := strconv.Atoi(arg)
			if err != nil {
				t.Fatalf("wait 步骤的毫秒数无效: %q", step)
			}
			tt.Advance(time.Duration(ms) * time.Millisecond)
		default:
			t.Fatalf("未知交互步骤 %q", step)
		}
	}
}

// controlFrame 新建 Tester、渲染并执行交互，返回最后一帧。name 只用于报错。
func controlFrame(t *testing.T, name string, s func(), cb controlCombo, bg style.Color, w, h int, steps []string) *image.RGBA {
	t.Helper()
	tt := ui.NewTesterWith(controlView(s, cb, bg), float32(w), float32(h), ui.TesterOptions{Now: controlNow})
	// 与 Gallery 一致：原生控件文案 / 日期格式随 MyGo 的 zh-Hans。
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame() // 第二帧：滚动容器内的首帧布局在第二帧才稳定
	controlInteract(t, tt, name, steps)
	tt.Frame()
	img := tt.Image()
	if img == nil {
		t.Fatal("无渲染帧")
	}
	return img
}

// controlCanvas 返回示例的基线画布（DIP）。先在 controlW × controlProbeH 的
// 洋红底画布上量内容的外接矩形：宽放不下就加宽再量；高放不下就按内容加高。
// 铺满画布的示例（Fill、窗口固定定位的悬浮按钮、撑满高度的侧栏）在多高的画布
// 上就铺多高，量不出「自然高度」，保持 controlW × controlH。
func controlCanvas(t *testing.T, name string, s sample.Sample, steps []string) (int, int) {
	t.Helper()
	if s.Fill {
		return controlW, controlH
	}
	start := controlW
	if fixed, ok := controlForceCanvas[name]; ok {
		start = fixed[0]
	}
	for w := start; ; w += controlStepW {
		img := controlFrame(t, name, s.View, controlCombos[0], style.RGB(0xff, 0x00, 0xff), w, controlProbeH, steps)
		_, minY, maxX, maxY, ok := contentBounds(img)
		if !ok {
			return controlW, controlH
		}
		if maxY >= controlProbeH-controlPad-2 || (maxY > controlMaxH && pinnedToBottom(t, name, s, steps, w, maxY)) {
			return w, controlH // 铺满 / 固定定位类：量不出自然高度
		}
		// 宽度：内容碰到画布右边缘（留 2px 抗锯齿容差）才算放不下——内边距是
		// 设计留白，走马灯箭头这类刻意压到留白里的内容不算溢出。
		if maxX < w-2 {
			h := controlH
			if ch := maxY - minY + 1; ch > controlH-2*controlPad {
				h = min(controlMaxH, (ch+2*controlPad+7)&^7)
			}
			return w, h
		}
		if w >= controlMaxW {
			return start, controlH // 加到最宽仍放不下：横向固定定位（走马灯箭头贴画布两侧），退回起始宽度
		}
	}
}

// pinnedToBottom 判断贴着窗口底边定位的内容（距底 48 的悬浮按钮、撑满高度的
// 侧栏）：把探针画布减半再量一次，内容底边随画布一起上移同样的距离即为固定
// 定位，而不是内容真的有那么高。
func pinnedToBottom(t *testing.T, name string, s sample.Sample, steps []string, w, maxY int) bool {
	t.Helper()
	half := controlProbeH / 2
	img := controlFrame(t, name, s.View, controlCombos[0], style.RGB(0xff, 0x00, 0xff), w, half, steps)
	_, _, _, maxYHalf, ok := contentBounds(img)
	return ok && maxY-maxYHalf >= controlProbeH-half-2
}

// contentBounds 返回非洋红像素的外接矩形（含），ok 为 false 表示画布为空。
func contentBounds(img *image.RGBA) (minX, minY, maxX, maxY int, ok bool) {
	b := img.Bounds()
	minX, minY, maxX, maxY = b.Max.X, b.Max.Y, -1, -1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		row := img.Pix[y*img.Stride:]
		for x := b.Min.X; x < b.Max.X; x++ {
			p := row[x*4:]
			if p[0] >= 0xf6 && p[2] >= 0xf6 && p[1] <= 0x0a {
				continue // 洋红底（含抗锯齿容差）
			}
			if x < minX {
				minX = x
			}
			if x > maxX {
				maxX = x
			}
			if y < minY {
				minY = y
			}
			if y > maxY {
				maxY = y
			}
		}
	}
	return minX, minY, maxX, maxY, maxX >= 0
}

// TestControlScreenshots 生成/比对「逐示例」截图基线（docs/design/07 §5.2 / F6）：
// 每个示例按 4 种亮暗 × 密度组合渲染（画布按内容自适应，见 controlCanvas；
// 弹出类示例先点触发器，见 controlInteract），与 samples/testdata/golden/controls/
// 逐字节比对；首次运行生成基线。跨平台只渲染不比对（基线带 manifest 平台信息）。
//
// 调试：GOLDEN_OUT 换输出目录，GOLDEN_ONLY 只跑「分组/标题」含该子串的示例。
func TestControlScreenshots(t *testing.T) {
	// RemoteImage 示例的真实地址依赖网络；截图基线固定到不可达的本地端口
	// （下载不会完成，稳定呈现占位图），否则下载完成的时机不同会让基线在
	// 两次渲染间漂移。加载完成的路径由 animated_test 用本地 httptest 覆盖。
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	native.RemoteImageURL = "http://127.0.0.1:1/never.png"

	dir := filepath.Join("testdata", "golden", "controls")
	if v := os.Getenv("GOLDEN_OUT"); v != "" {
		dir = v
	}
	only := os.Getenv("GOLDEN_ONLY")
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

	render := func(name string, s sample.Sample, cb controlCombo, w, h int, steps []string) []byte {
		img := controlFrame(t, name, s.View, cb, cbToken(cb).BgContainer, w, h, steps)
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			t.Fatalf("编码 PNG 失败: %v", err)
		}
		return buf.Bytes()
	}

	wrote := false
	for _, demo := range allDemos() {
		for i, s := range demo.Samples {
			if only != "" && !matchesAny(demo.Name+"/"+s.Title, only) {
				continue
			}
			name := demo.Name + "/" + s.Title
			steps := controlSteps(demo.Name, s.Title)
			w, h := controlCanvas(t, name, s, steps)
			for _, cb := range controlCombos {
				path := filepath.Join(dir, controlFile(demo.Name, i, s.Title, cb.name))
				got := render(name, s, cb, w, h, steps)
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

// matchesAny 报告 name 是否含 filters（逗号分隔）中任一子串。
func matchesAny(name, filters string) bool {
	for _, f := range strings.Split(filters, ",") {
		if strings.Contains(name, strings.TrimSpace(f)) {
			return true
		}
	}
	return false
}

// cbToken 返回组合对应的主题（基线底色取容器色）。
func cbToken(cb controlCombo) *ant.AntToken {
	if cb.dark {
		return ant.Dark(ant.WithDensity(cb.density))
	}
	return ant.Light(ant.WithDensity(cb.density))
}
