// Command visualcheck 把示例在指定主题下逐个渲染成 PNG，便于人工核对控件效果。
//
// 用法：
//
//	go run ./tools/visualcheck -group 数据展示 -theme light
//	go run ./tools/visualcheck -theme dark -out .visualcheck/dark
//
// 它复用 Gallery 注册的示例（View 函数），因此看到的就是 Gallery 里的效果；
// 与 computer use 无关，纯 ui.NewTester 无窗口渲染。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	sample "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/alldemos"
)

func demos() []sample.WidgetDemo {
	// 单一真源：复用桌面 Gallery 的全部分组（含 native）。本工具是桌面
	// 工具，native 示例同样可无窗口渲染；此前只取 Common()，-group 原生补充
	// 会静默输出 0 张。
	return alldemos.All()
}

// selectDemos 按 -group 过滤示例分组；group 为空时返回全部。显式指定了
// 不存在的分组必须报错：此前直接 continue 导致「0 张截图、0 张不通过」退出 0。
func selectDemos(all []sample.WidgetDemo, group string) ([]sample.WidgetDemo, error) {
	if group == "" {
		if len(all) == 0 {
			return nil, fmt.Errorf("没有可渲染的示例分组")
		}
		return all, nil
	}
	var out []sample.WidgetDemo
	names := make([]string, 0, len(all))
	for _, d := range all {
		names = append(names, d.Name)
		if d.Name == group {
			out = append(out, d)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("未找到示例分组 %q（可用分组：%s）", group, strings.Join(names, "、"))
	}
	return out, nil
}

// outputName 生成单张截图文件名。分组名 / 标题里的路径分隔符及 Windows
// 非法文件名字符替换为 '-'：如「前置/后置标签」此前会拼出子目录路径，
// os.Create 直接报「系统找不到指定的路径」并终止整批渲染。
func outputName(group string, index int, title, theme string) string {
	replacer := strings.NewReplacer(
		"/", "-", "\\", "-", ":", "-", "*", "-", "?", "-",
		"\"", "-", "<", "-", ">", "-", "|", "-", "\x00", "-",
	)
	safe := func(s string) string { return strings.TrimSpace(replacer.Replace(s)) }
	return fmt.Sprintf("%s-%02d-%s-%s.png", safe(group), index+1, safe(title), theme)
}

// analyzer 对渲染帧做自动校验（生产用 analyze；测试可注入固定结果）。
type analyzer func(image.Image) (blank, edgeClip bool, colors int)

// runOptions 是 run 的全部输入（与 flag 解析解耦，便于测试）。
type runOptions struct {
	out    string
	group  string
	theme  string
	width  int
	height int
}

func token(dark, compact bool) *ant.AntToken {
	var opts []ant.ThemeOption
	// 静态截图没有键盘交互，按 antd :focus-visible 语义禁用焦点环，
	// 否则根容器常驻一圈主色描边，污染整批截图。
	opts = append(opts, ant.WithoutFocusRing())
	if compact {
		opts = append(opts, ant.WithDensity(ant.Compact))
	}
	if dark {
		return ant.Dark(opts...)
	}
	return ant.Light(opts...)
}

// ShotResult 是单张截图的自动校验结果，截图后立即计算。
type ShotResult struct {
	Group        string `json:"group"`
	Title        string `json:"title"`
	Theme        string `json:"theme"`
	File         string `json:"file"`
	Blank        bool   `json:"blank"`        // 画面近乎纯色，疑似渲染失败
	EdgeClip     bool   `json:"edgeClip"`     // 内容顶到画布边缘，疑似被裁切
	UniqueColors int    `json:"uniqueColors"` // 采样后的去重颜色数
	Notes        string `json:"notes,omitempty"`
}

// analyze 对渲染帧做自动校验：空白检测 + 边缘裁切检测。
func analyze(img image.Image) (blank, edgeClip bool, colors int) {
	b := img.Bounds()
	seen := map[string]int{}
	// 采样：每 4 像素取一点，足够判断空白与裁切。
	for y := b.Min.Y; y < b.Max.Y; y += 4 {
		for x := b.Min.X; x < b.Max.X; x += 4 {
			r, g, bl, _ := img.At(x, y).RGBA()
			seen[fmt.Sprintf("%04x%04x%04x", r>>8, g>>8, bl>>8)]++
		}
	}
	colors = len(seen)
	// 纯空白帧只含 1 种颜色；稀疏示例（如分割线）可能有 2~3 种，不算失败。
	blank = colors <= 1

	// 裁切检测：先取最外圈 2 像素的众数颜色作为底色参照，
	// 再统计与底色差异明显的像素占比（众数可避免角落异色环导致误报）。
	type rgb struct{ r, g, b uint32 }
	modeCount := map[rgb]int{}
	mode := rgb{}
	modeN := 0
	for x := b.Min.X; x < b.Max.X; x += 2 {
		for _, y := range []int{b.Min.Y, b.Min.Y + 1, b.Max.Y - 2, b.Max.Y - 1} {
			r, g, bl, _ := img.At(x, y).RGBA()
			k := rgb{r >> 8, g >> 8, bl >> 8}
			modeCount[k]++
			if modeCount[k] > modeN {
				mode, modeN = k, modeCount[k]
			}
		}
	}
	diff := func(r, g, bl uint32) int {
		dr := int(r>>8) - int(mode.r)
		dg := int(g>>8) - int(mode.g)
		db := int(bl>>8) - int(mode.b)
		if dr < 0 {
			dr = -dr
		}
		if dg < 0 {
			dg = -dg
		}
		if db < 0 {
			db = -db
		}
		return dr + dg + db
	}
	border, borderDiff := 0, 0
	for x := b.Min.X; x < b.Max.X; x += 2 {
		for _, y := range []int{b.Min.Y, b.Min.Y + 1, b.Max.Y - 2, b.Max.Y - 1} {
			border++
			r, g, bl, _ := img.At(x, y).RGBA()
			if diff(r, g, bl) > 90 {
				borderDiff++
			}
		}
	}
	for y := b.Min.Y; y < b.Max.Y; y += 2 {
		for _, x := range []int{b.Min.X, b.Min.X + 1, b.Max.X - 2, b.Max.X - 1} {
			border++
			r, g, bl, _ := img.At(x, y).RGBA()
			if diff(r, g, bl) > 90 {
				borderDiff++
			}
		}
	}
	edgeClip = border > 0 && float64(borderDiff)/float64(border) > 0.02
	return
}

func main() {
	out := flag.String("out", ".visualcheck", "输出目录")
	group := flag.String("group", "", "只渲染指定示例分组（按分组名匹配）")
	themeName := flag.String("theme", "light", "light | dark | compact")
	width := flag.Int("w", 800, "画布宽度")
	height := flag.Int("h", 600, "画布高度")
	flag.Parse()
	os.Exit(run(runOptions{out: *out, group: *group, theme: *themeName, width: *width, height: *height}, analyze))
}

// run 执行截图与自动校验并返回进程退出码：主题 / 分组参数错误、无渲染帧、
// 写文件失败，或自动校验存在 Blank / EdgeClip 失败项时返回 1（此前校验失败
// 只打印日志，进程仍以 0 退出，脚本无法感知）。测试可注入 check 替代 analyze。
func run(o runOptions, check analyzer) int {
	dark, compact := false, false
	switch o.theme {
	case "light":
	case "dark":
		dark = true
	case "compact":
		compact = true
	default:
		log.Printf("未知主题 %q（light|dark|compact）", o.theme)
		return 1
	}
	if o.width <= 0 || o.height <= 0 {
		log.Printf("画布尺寸无效：w=%d h=%d（均需为正数）", o.width, o.height)
		return 1
	}
	selected, err := selectDemos(demos(), o.group)
	if err != nil {
		log.Print(err)
		return 1
	}
	tk := token(dark, compact)

	if err := os.MkdirAll(o.out, 0o755); err != nil {
		log.Print(err)
		return 1
	}
	n := 0
	results := []ShotResult{}
	for _, d := range selected {
		for i, s := range d.Samples {
			view := func() {
				ant.Apply(tk)
				// 示例本身不带页面留白（Gallery 由外层补白），截图时包一层
				// 16px 内边距，避免内容顶到画布边缘、被误判为裁切。
				host := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16))
				if s.Fill {
					// 布局型示例：撑满画布而非居中。
					host.Children(func() {
						s.View()
					})
					return
				}
				host = host.Style(style.Align(style.Center), style.Justify(style.Center))
				host.Children(func() {
					s.View()
				})
			}
			tt := ui.NewTester(view, float32(o.width), float32(o.height))
			tt.Frame()
			img := tt.Image()
			if img == nil {
				log.Printf("%s/%s：无渲染帧", d.Name, s.Title)
				return 1
			}
			name := outputName(d.Name, i, s.Title, o.theme)
			path := filepath.Join(o.out, name)
			f, err := os.Create(path)
			if err != nil {
				log.Print(err)
				return 1
			}
			if err := png.Encode(f, img); err != nil {
				_ = f.Close()
				log.Print(err)
				return 1
			}
			if err := f.Close(); err != nil {
				log.Print(err)
				return 1
			}

			// 截图后立即全量校验
			res := ShotResult{Group: d.Name, Title: s.Title, Theme: o.theme, File: name}
			res.Blank, res.EdgeClip, res.UniqueColors = check(img)
			switch {
			case res.Blank:
				res.Notes = "画面近乎纯色，疑似渲染失败"
			case res.EdgeClip:
				res.Notes = "内容顶到画布边缘，疑似被裁切"
			}
			results = append(results, res)
			if res.Blank || res.EdgeClip {
				log.Printf("[校验不通过] %s/%s：%s", d.Name, s.Title, res.Notes)
			}
			n++
		}
	}

	vj, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		log.Print(err)
		return 1
	}
	vpath := filepath.Join(o.out, "validate.json")
	if err := os.WriteFile(vpath, vj, 0o644); err != nil {
		log.Print(err)
		return 1
	}
	failed := 0
	for _, r := range results {
		if r.Blank || r.EdgeClip {
			failed++
		}
	}
	log.Printf("已输出 %d 张截图到 %s；自动校验：%d 张通过，%d 张不通过（明细见 %s）",
		n, o.out, n-failed, failed, vpath)
	if failed > 0 {
		return 1
	}
	return 0
}
