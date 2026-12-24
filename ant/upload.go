package ant

import (
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// UploadFile 已加入上传列表的一个文件。
type UploadFile struct {
	Name string // 文件名（不含目录）
	Path string // 完整路径
}

// UploadOption 定制 Upload。
type UploadOption func(*uploadConfig)

type uploadConfig struct {
	accept   string // 提示的文件类型说明
	multiple bool
	onChange func(files []UploadFile)
	hint     string
	exts     []string        // 允许的扩展名（含点，如 ".png"）；空表示不限
	maxCount int             // 最多文件数；0 表示不限
	picture  bool            // 图片卡片样式（antd picture-card）
	picker   func() []string // 自定义文件选择（注入）；nil 时用系统对话框
}

// UploadPictureCard 图片卡片样式（antd listType="picture-card"）：
// 已选文件以方形缩略格平铺，末尾是「+ 上传」格。
func UploadPictureCard() UploadOption { return func(c *uploadConfig) { c.picture = true } }

// UploadMultiple 允许一次选择多个文件。
func UploadMultiple() UploadOption { return func(c *uploadConfig) { c.multiple = true } }

// UploadAcceptHint 文件类型的说明文字（如 "图片或 PDF"，antd accept 的提示
// 形式），显示为拖放区的第二行。真正限制可选类型请用 UploadExtensions；
// UploadPictureCard 样式下不显示本提示。
func UploadAcceptHint(desc string) UploadOption { return func(c *uploadConfig) { c.accept = desc } }

// UploadExtensions 限定可选文件类型（antd accept）：扩展名可带点（".png"）
// 也可不带（"png"），不区分大小写；不在列表中的文件会被忽略。
func UploadExtensions(exts []string) UploadOption {
	return func(c *uploadConfig) { c.exts = append(c.exts, exts...) }
}

// UploadMaxCount 最多文件数（antd maxCount）：达到上限后新增文件被忽略；
// 图片卡片样式下最后的上传格在达到上限时隐藏。
func UploadMaxCount(n int) UploadOption { return func(c *uploadConfig) { c.maxCount = n } }

// UploadHint 拖放区的主提示文字（默认「点击选择或拖拽文件到此处」）；
// 文件类型的第二行说明用 UploadAcceptHint。
func UploadHint(s string) UploadOption { return func(c *uploadConfig) { c.hint = s } }

// UploadOpenDialog 替换「打开系统文件对话框」的注入点：设置后点击拖放区不再
// 打开系统对话框（其调用是同步阻塞的，无窗口的 Tester 环境无法触发），
// 改为调用 fn 并把返回的路径加入列表——测试与自动化场景可注入假路径：
//
//	ant.Upload(files, ant.UploadOpenDialog(func() []string { return []string{"/tmp/a.png"} }))
func UploadOpenDialog(fn func() []string) UploadOption {
	return func(c *uploadConfig) { c.picker = fn }
}

// UploadOnChange 文件列表变化回调（antd onChange）；列表本身由调用方经
// Upload 的 files 信号持有，回调里读取 files.Peek() 亦可。
func UploadOnChange(fn func(files []UploadFile)) UploadOption {
	return func(c *uploadConfig) { c.onChange = fn }
}

// Upload 上传控件（antd Upload）。files 为文件列表信号（antd fileList），由
// 调用方持有：预置初始值直接给信号初值，用户增删文件时控件写回信号。点击
// 拖放区打开系统文件对话框；接受从系统拖入的文件；每项可移除：
//
//	files := ui.NewSignalFunc([]ant.UploadFile(nil), slices.Equal)
//	ant.Upload(files, ant.UploadMultiple(), ant.UploadOnChange(func(fs []ant.UploadFile) { ... }))
//
// 与 v1 的差异：files 绑定由 *[]UploadFile 改为 *ui.Signal[[]UploadFile]
// （切片不可比较，请用 ui.NewSignalFunc 创建；相等函数可用 slices.Equal 或
// nil）。列表用 ui.For 按 uploadKey 键增量渲染（Path 优先，空 Path 回退
// 到 Name，见 uploadKey），文件拖入高亮用 s.When 绑定 OnFileDragOver 写入
// 的信号，不再每帧轮询 Hovered / FileDragOver / DropData。
func Upload(files *ui.Signal[[]UploadFile], opts ...UploadOption) ui.Element {
	c := ui.Current()
	cfg := &uploadConfig{hint: loc().UploadHint}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)

	host := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))

	host.Children(func() {
		if cfg.picture {
			// 图片卡片：方形格子 + 末尾「+」格。
			grid := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Wrap(true))
			grid.Children(func() {
				ui.For(files, uploadKey, func(f UploadFile) {
					// 悬停时显示「移除」文字并把描边转为主色（antd picture-card 的
					// mask 提示）；用行内信号跟随悬停，避免每帧轮询 Hovered()。
					hovered := ui.NewSignal(false)
					cell := ui.ButtonBase().Style(
						s.Width(t.Space(26)),
						s.Height(t.Space(26)),
						s.Radius(internal.ControlRadius(t, Large)),
						s.BorderWidth(1),
						s.BorderColor(s.Palette.Border),
						s.Background(s.Palette.Surface),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Hover(s.BorderColor(s.Palette.Accent)),
					).Label(sprintf(loc().UploadRemoveFormat, f.Name))
					cell.OnHover(func(in bool) { hovered.Set(in) })
					cell.Children(func() {
						body := ui.Column().Style(s.Align(s.Center), s.Gap(t.Space(1)), s.Padding(t.Space(1)))
						body.Children(func() {
							Icon(File, IconSizeDIP(internal.Rem(t, 2.14)), IconColor(s.Palette.Accent)) // antd 缩略图图标 30px 主色
							ui.Text(trimName(f.Name, 7)).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(internal.FontText(t, 0.86)), s.SingleLine(true))
							ui.Show(hovered, func() {
								ui.Text(loc().UploadRemove).Style(s.TextColor(s.Palette.Danger), s.FontSize(internal.FontText(t, 0.78)), s.SingleLine(true))
							})
						})
					})
					cell.OnClick(func() {
						removeUploadFile(files, f)
						fireUpload(cfg, files)
					})
				})
				// antd picture-card 上传格：1px 虚线描边 + colorFillAlter 底、主色上传图标。
				add := ui.ButtonBase().Style(
					s.Width(t.Space(26)),
					s.Height(t.Space(26)),
					s.Radius(internal.ControlRadius(t, Large)),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
					s.BorderStyle(s.Dashed),
					s.Background(internal.FillAlter(t)),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Hover(s.BorderColor(s.Palette.Accent)),
				).Label(loc().UploadClick)
				add.Children(func() {
					body := ui.Column().Style(s.Align(s.Center), s.Gap(t.Space(1)))
					body.Children(func() {
						Icon(IconUpload, IconSizeDIP(t.Space(7.5)), IconColor(s.Palette.Accent))
						ui.Text(loc().UploadText).Style(s.TextColor(s.Palette.Text), s.FontSize(internal.FontText(t, 0.86)))
					})
				})
				add.OnClick(func() {
					openDialog(cfg, files)
				})
				// 达到数量上限后隐藏上传格（antd picture-card 行为）：不再弹出
				// 文件对话框、也不接收拖放新增。
				add.Hidden(func() bool {
					return cfg.maxCount > 0 && len(files.Get()) >= cfg.maxCount
				})
			})
			return
		}

		// 拖放区：ButtonBase 提供点击，同时是原生拖放目的地。
		// 文件拖入时边框与底色切换为品牌色（OnFileDragOver 写入信号，样式响应）。
		dragOver := ui.NewSignal(false)
		zone := ui.ButtonBase().Style(
			s.Width(s.Fill),
			s.MinHeight(t.Space(24)),
			s.Padding(t.Space(6)),
			s.Radius(internal.ControlRadius(t, Large)),
			s.Justify(s.Center),
			s.Align(s.Center),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.BorderStyle(s.Dashed),
			s.Background(internal.FillAlter(t)),
			s.Hover(s.BorderColor(s.Palette.Accent)), // antd Dragger 悬停描边主色
			s.When(dragOver,
				s.Background(BgColor(t, t.Accent)),
				s.BorderColor(s.Palette.Accent),
				s.BorderStyle(s.Solid),
			),
		)
		zone.OnFileDragOver(func(over bool) { dragOver.Set(over) })
		zone.OnFileDrop(func(paths []string) {
			dragOver.Set(false)
			if len(paths) == 0 {
				return
			}
			if addPaths(cfg, files, paths) {
				fireUpload(cfg, files)
			}
		})
		zone.Children(func() {
			body := ui.Column().Style(s.Gap(t.Space(2)), s.Align(s.Center))
			body.Children(func() {
				Icon(IconUpload, IconSizeDIP(t.Space(12)), IconColor(s.Palette.Accent)) // antd 拖放图标 48px 主色
				ui.Text(cfg.hint).Style(s.TextColor(s.Palette.Text), s.FontSize(internal.ControlFont(t, Large)))
				if cfg.accept != "" {
					ui.Text(sprintf(loc().UploadAcceptFormat, cfg.accept)).Style(s.TextColor(internal.TextTertiary(t)), s.FontSize(t.FontSize))
				}
			})
		})
		// 点击打开系统文件对话框（阻塞至对话框关闭）。
		zone.OnClick(func() {
			openDialog(cfg, files)
		})

		// 文件列表：按 uploadKey 键增量渲染（Path 优先，空 Path 回退 Name）。
		ui.For(files, uploadKey, func(f UploadFile) {
			// 行悬停 / 移除按钮聚焦：浅灰底；移除按钮平时 opacity 0（视觉隐藏但
			// 仍可聚焦、可被读屏定位），悬停该行或键盘聚焦到它时显现——不能按
			// 悬停状态把按钮设成 Disabled，否则键盘用户永远 Tab 不到、删不掉文件。
			hovered := ui.NewSignal(false)
			focused := ui.NewSignal(false)
			row := ui.Row().Style(
				s.Width(s.Fill),
				s.Gap(t.Space(2)),
				s.Align(s.Center),
				s.Padding(t.Space(1), t.Space(2)),
				s.Radius(t.Radius*0.67),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			)
			row.OnHover(func(in bool) { hovered.Set(in) })
			row.Children(func() {
				Icon(File, IconSizeDIP(t.Space(4)), IconColor(s.Palette.TextMuted))
				// 名称占满剩余宽度，操作按钮靠右（antd .ant-upload-list-item-actions）。
				ui.Text(f.Name).Style(s.TextColor(s.Palette.Text), s.FontSize(t.FontSize), s.Grow(1), s.SingleLine(true))
				x := ui.ButtonBase().Style(
					s.Width(t.Space(5)),
					s.Height(t.Space(5)),
					s.Radius(t.Radius*0.67),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Opacity(func() float32 {
						if hovered.Get() || focused.Get() {
							return 1
						}
						return 0
					}),
					s.Hover(s.Background(t.Danger.Mix(t.Surface, 0.86))),
				).Label(sprintf(loc().UploadRemoveFormat, f.Name))
				x.OnFocus(func(in bool) { focused.Set(in) })
				x.Children(func() {
					Icon(Close, IconSizeDIP(t.Space(2.5)), IconColor(s.Palette.TextMuted))
				})
				x.OnClick(func() {
					removeUploadFile(files, f)
					fireUpload(cfg, files)
				})
			})
		})
	})
	return host
}

// trimName 截断过长的文件名：保留前 max-1 个字符并以省略号结尾
// （如「报告-2026-v2.docx」→「报告-2026-…」）。缩略格空间有限，
// 扩展名不保证保留。
func trimName(name string, max int) string {
	r := []rune(name)
	if len(r) <= max {
		return name
	}
	return string(r[:max-1]) + "…"
}

// openDialog 打开系统文件选择对话框并合并结果。已达 UploadMaxCount 上限时
// 直接返回（非 picture-card 模式的点击入口也受门控，与 picture-card 的
// 隐藏「+」格行为一致）。
func openDialog(cfg *uploadConfig, files *ui.Signal[[]UploadFile]) {
	if cfg.maxCount > 0 && len(files.Peek()) >= cfg.maxCount {
		return
	}
	var paths []string
	if cfg.picker != nil {
		paths = cfg.picker()
	} else {
		var err error
		paths, err = mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:    loc().UploadDialog,
			Multiple: cfg.multiple,
		})
		if err != nil {
			return
		}
	}
	if len(paths) == 0 {
		return
	}
	if addPaths(cfg, files, paths) {
		fireUpload(cfg, files)
	}
}

// addPaths 把路径加入列表（按路径去重，按扩展名与数量上限过滤），写回 files 信号；
// 返回列表是否实际发生变化（用于决定是否触发 UploadOnChange）。
func addPaths(cfg *uploadConfig, files *ui.Signal[[]UploadFile], paths []string) bool {
	cur := files.Peek()
	next := append([]UploadFile(nil), cur...)
	changed := false
	for _, p := range paths {
		if cfg.maxCount > 0 && len(next) >= cfg.maxCount {
			break
		}
		if !allowedExt(cfg, p) {
			continue
		}
		f := UploadFile{Name: filepath.Base(p), Path: p}
		dup := false
		for _, existing := range next {
			if existing.Path == f.Path {
				dup = true
				break
			}
		}
		if !dup {
			next = append(next, f)
			changed = true
		}
	}
	if changed {
		files.Set(next)
	}
	return changed
}

// allowedExt 判断扩展名是否在允许列表内（不区分大小写；"png" 与 ".png" 等价）。
func allowedExt(cfg *uploadConfig, path string) bool {
	if len(cfg.exts) == 0 {
		return true
	}
	ext := strings.ToLower(filepath.Ext(path))
	for _, want := range cfg.exts {
		w := strings.ToLower(want)
		if !strings.HasPrefix(w, ".") {
			w = "." + w
		}
		if w == ext {
			return true
		}
	}
	return false
}

// uploadKey 返回列表项在 ui.For 中的稳定唯一键：Path 非空用 Path，空 Path
// （只给了 Name 的预置文件，如 antd defaultFileList）回退到 Name。同一 Name
// 的多个空 Path 项没有可区分的信息，按同一项处理（需要区分请提供 Path）。
func uploadKey(f UploadFile) string {
	if f.Path != "" {
		return "path:" + f.Path
	}
	return "name:" + f.Name
}

// removeUploadFile 按 uploadKey 移除匹配的第一项并写回信号（不按行下标，
// 避免列表变化后错位）。空 Path 的预置项必须按 Name 匹配，否则会误删第一条
// 只带 Name 的文件。
func removeUploadFile(files *ui.Signal[[]UploadFile], target UploadFile) {
	cur := files.Peek()
	key := uploadKey(target)
	idx := -1
	for i, f := range cur {
		if uploadKey(f) == key {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	next := make([]UploadFile, 0, len(cur)-1)
	next = append(next, cur[:idx]...)
	next = append(next, cur[idx+1:]...)
	files.Set(next)
}

// fireUpload 变化回调。
func fireUpload(cfg *uploadConfig, files *ui.Signal[[]UploadFile]) {
	if cfg.onChange != nil {
		cfg.onChange(files.Peek())
	}
}
