// Command statecapture 把控件在各交互状态下渲染成 PNG，输出到 images/，
// 供逐状态与 antd 规范比对（配合 .workbuddy/skills/visual-audit 使用）。
//
// 每个变体输出：默认态（<file>.png），并可模拟交互输出
// hover / pressed / focus 三张（<file>-hover.png 等）。
// 禁用、加载中等静态态不模拟交互，只有默认态一张。
//
// 用法：
//
//	go run ./tools/statecapture                 # 全部控件，亮色主题，输出 images/
//	go run ./tools/statecapture -dark           # 暗色主题
//	go run ./tools/statecapture -out .audit     # 自定义输出目录
//
// 新增控件：在 specs() 中追加一组 spec（仿照 buttonSpecs 的写法），
// 并在本文件头部注释登记，保持与 widgets/ 的控件清单同步。
package main

import (
	"bytes"
	"flag"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// spec 描述一个「控件变体」的截图任务。
type spec struct {
	file  string // 文件名主干，如 button-primary
	label string // 交互定位文本（hover/pressed/focus 用）；空串表示只截默认态
	view  func() // 构造该变体（创建即挂载，与 samples 写法一致）
}

// specs 当前覆盖的控件清单。新增控件时在此追加。
func specs() []spec {
	list := []spec{}
	list = append(list, buttonSpecs()...)
	list = append(list, inputSpecs()...)
	return list
}

// buttonSpecs Button：五种 type × danger，以及加载中/禁用静态态。
func buttonSpecs() []spec {
	label := "保存"
	mk := func(name string, opts ...ant.ControlOption) spec {
		return spec{
			file:  "button-" + name,
			label: label,
			view: func() {
				ant.Button(label, opts...)
			},
		}
	}
	// static 用于禁用/加载中：不模拟 hover/pressed/focus。
	static := func(name string, opts ...ant.ControlOption) spec {
		s := mk(name, opts...)
		s.label = ""
		return s
	}
	return []spec{
		mk("default"),
		mk("primary", ant.Primary()),
		mk("dashed", ant.Dashed()),
		mk("text", ant.ButtonText()),
		mk("link", ant.ButtonLink()),
		mk("danger", ant.Danger()),
		mk("primary-danger", ant.Primary(), ant.Danger()),
		mk("text-danger", ant.ButtonText(), ant.Danger()),
		mk("filled-default", ant.ButtonVariant(ant.VariantFilled)),
		mk("filled-primary", ant.ButtonVariant(ant.VariantFilled), ant.ButtonColor(ant.ColorPrimary)),
		mk("filled-danger", ant.ButtonVariant(ant.VariantFilled), ant.ButtonColor(ant.ColorDanger)),
		mk("solid-default", ant.ButtonVariant(ant.VariantSolid)),
		mk("outlined-primary", ant.ButtonVariant(ant.VariantOutlined), ant.ButtonColor(ant.ColorPrimary)),
		mk("ghost-primary", ant.Primary(), ant.Ghost()),
		mk("ghost-default", ant.Ghost()),
		mk("round", ant.Primary(), ant.ButtonShape(ant.ShapeRound)),
		static("primary-loading", ant.Primary(), ant.Loading(true)),
		static("default-loading", ant.Loading(true)),
		static("primary-disabled", ant.Primary(), ant.Disabled(true)),
		static("default-disabled", ant.Disabled(true)),
		static("text-disabled", ant.ButtonText(), ant.Disabled(true)),
		static("filled-primary-disabled", ant.ButtonVariant(ant.VariantFilled), ant.ButtonColor(ant.ColorPrimary), ant.Disabled(true)),
		static("icon-circle", ant.Primary(), ant.ButtonIcon(ant.Search), ant.ButtonShape(ant.ShapeCircle)),
		{file: "button-icon-only", label: "", view: func() {
			ant.Button("", ant.Primary(), ant.ButtonIcon(ant.Search))
		}},
	}
}

// inputSpecs Input：默认、禁用（label 作为布局锚点，placeholder 作为交互探针）。
func inputSpecs() []spec {
	view := func() {
		v := ui.NewSignal("")
		ant.TextInput(v, ant.AriaLabel("邮箱"), ant.Placeholder("请输入邮箱"))
	}
	disabled := func() {
		v := ui.NewSignal("")
		ant.TextInput(v, ant.AriaLabel("邮箱"), ant.Placeholder("禁用状态"), ant.Disabled(true))
	}
	return []spec{
		// 交互探针用 AriaLabel（控件名）而不是 placeholder：Find 只匹配文本
		// 或 Label，placeholder 是绘制内容，找不到时会把 hover/pressed/focus
		// 全部静默跳过（此前 Input 只剩默认 / 禁用两张）。
		{file: "input-default", label: "邮箱", view: view},
		{file: "input-disabled", label: "", view: disabled},
	}
}

func main() {
	out := flag.String("out", "images", "输出目录")
	dark := flag.Bool("dark", false, "使用暗色主题")
	flag.Parse()

	tk := ant.Light()
	if *dark {
		tk = ant.Dark()
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}

	n := 0
	for _, s := range specs() {
		n += capture(s, tk, *out)
	}
	log.Printf("已输出 %d 张状态截图到 %s（theme=%s）", n, *out, map[bool]string{false: "light", true: "dark"}[*dark])
}

// capture 渲染一个变体：默认态必出；label 非空时模拟 hover/pressed/focus。
func capture(s spec, tk *ant.AntToken, out string) int {
	view := func() {
		ant.Apply(tk)
		ui.Row().Style(style.Padding(48), style.Align(style.Center)).Children(func() {
			s.view()
		})
	}
	tt := ui.NewTester(view, 480, 240)
	tt.Frame()
	if tt.Image() == nil {
		log.Fatalf("%s: 无渲染帧", s.file)
	}
	save(tt, filepath.Join(out, s.file+".png"))
	n := 1

	if s.label == "" {
		return n
	}
	r, ok := tt.Find(s.label)
	if !ok {
		log.Printf("[跳过交互态] %s: 未找到文本 %q", s.file, s.label)
		return n
	}
	p := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}

	tt.MoveTo(p)
	settle(tt)
	save(tt, filepath.Join(out, s.file+"-hover.png"))
	n++

	tt.Press(p, 0)
	settle(tt)
	save(tt, filepath.Join(out, s.file+"-pressed.png"))
	n++
	tt.CancelPress()

	tt.ClickAt(p)
	settleClick(tt)
	save(tt, filepath.Join(out, s.file+"-focus.png"))
	n++

	return n
}

// settle 让交互状态的颜色 / 阴影过渡播放到终点后再截图。ui.Tester 的时钟
// 默认静止：只调用 Frame() 时，带 ui.Transition 的控件会停在这条过渡的起点
// （例如主按钮 hover 仍是默认蓝，而不是 antd 的 #4096ff），据此审图会把
// 正常实现误判成状态色没生效。
func settle(tt *ui.Tester) {
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	tt.Frame()
}

// settleClick additionally lets antd Wave finish (400ms spread, 2s fade,
// quick checkbox/radio 300ms). The focus screenshot must show the settled
// control state, not a transient 6px halo captured while the virtual clock is
// still inside the click animation.
func settleClick(tt *ui.Tester) {
	tt.Advance(2200 * time.Millisecond)
	tt.Frame()
	tt.Frame()
}

func save(tt *ui.Tester, path string) {
	img := tt.Image()
	if img == nil {
		log.Fatalf("%s: 无渲染帧", path)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		log.Fatalf("%s: 编码 PNG 失败: %v", path, err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		log.Fatalf("%s: 写入失败: %v", path, err)
	}
	log.Printf("已输出 %s", path)
}
