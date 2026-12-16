package ant

import (
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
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

// UploadMaxCount 最多文件数（antd maxCount）：达到上限后新增文件被忽略。
func UploadMaxCount(n int) UploadOption { return func(c *uploadConfig) { c.maxCount = n } }

// UploadHint 拖放区的主提示文字（默认「点击选择或拖拽文件到此处」）；
// 文件类型的第二行说明用 UploadAcceptHint。
func UploadHint(s string) UploadOption { return func(c *uploadConfig) { c.hint = s } }

// UploadOpenDialog 替换「打开系统文件对话框」的注入点：设置后点击拖放区不再
// 打开系统对话框（其调用是同步阻塞的，无窗口的 Tester 环境无法触发），
// 改为调用 fn 并把返回的路径加入列表——测试与自动化场景可注入假路径：
//
//	ant.Upload(c, &files, ant.UploadOpenDialog(func() []string { return []string{"/tmp/a.png"} }))
func UploadOpenDialog(fn func() []string) UploadOption {
	return func(c *uploadConfig) { c.picker = fn }
}

// UploadOnChange 文件列表变化回调（antd onChange）；列表本身由调用方经
// Upload 的 files 指针持有，回调里读取 *files 亦可。
func UploadOnChange(fn func(files []UploadFile)) UploadOption {
	return func(c *uploadConfig) { c.onChange = fn }
}

// Upload 上传控件（antd Upload）。files 为文件列表（antd fileList），由
// 调用方持有：预置初始值直接写入切片，用户增删文件时库内写回。点击拖放区
// 打开系统文件对话框；接受从系统拖入的文件；每项可移除：
//
//	var files []ant.UploadFile
//	ant.Upload(c, &files, ant.UploadMultiple(), ant.UploadOnChange(func(fs []ant.UploadFile) { ... }))
func Upload(files *[]UploadFile, opts ...UploadOption) ui.Element {
	c := ui.Current()
	cfg := &uploadConfig{hint: loc().UploadHint}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	host := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)))

	host.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if cfg.picture {
			// 图片卡片：方形格子 + 末尾「+」格。
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			grid := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Wrap(true))
			grid.Children(func() {
				for i, f := range *files {
					// TODO(mygo 1.0): .Size(t.Space(26)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					cell := ui.ButtonBase().Style(style.Width(t.Space(26)), style.Height(t.Space(26)), style.Radius(internal.ControlRadius(t, Large)), style.BorderWidth(1), style.BorderColor(style.Palette.
						Border), style.Background(style.Palette.
						Surface), style.Align(style.Center), style.Justify(style.Center)).Label(sprintf(loc().UploadRemoveFormat, f.Name))
					cell.Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						body := ui.Column().Style(style.Align(style.Center), style.Gap(t.Space(1)), style.Padding(t.Space(1)))
						body.Children(func() {
							Icon(File, IconSizeDIP(internal.Rem(t, 2.14)), IconColor(style.Palette.Accent)) // antd 缩略图图标 30px 主色
							ui.Text(trimName(f.Name, 7)).Style(style.TextColor(style.Palette.TextMuted), style.FontSize(internal.FontText(t, 0.86)), style.SingleLine(true))
							// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
							if cell.Hovered() {
								ui.Text(loc().UploadRemove).Style(style.TextColor(style.Palette.Danger), style.FontSize(internal.FontText(t, 0.78)), style.SingleLine(true))
							}
						})
					})
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					if cell.Hovered() {
						// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
						cell.Border(1, style.Palette.Accent)
					}
					cell.OnClick(func() {
						removeFile(files, i)
						fireUpload(cfg, files)
					})
				}
				// antd picture-card 上传格：1px 虚线描边 + colorFillAlter 底、主色上传图标。
				// TODO(mygo 1.0): .Size(t.Space(26)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				add := ui.ButtonBase().Style(style.Width(t.Space(26)), style.Height(t.Space(26)), style.Radius(internal.ControlRadius(t, Large)), style.BorderWidth(1), style.BorderColor(style.Palette.
					Border), style.Background(internal.FillAlter(t)), style.Align(style.Center), style.Justify(style.Center)).Label(loc().UploadClick)
				add.Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					body := ui.Column().Style(style.Align(style.Center), style.Gap(t.Space(1)))
					body.Children(func() {
						Icon(IconUpload, IconSizeDIP(t.Space(7.5)), IconColor(style.Palette.Accent))
						ui.Text(loc().UploadText).Style(style.TextColor(style.Palette.Text), style.FontSize(internal.FontText(t, 0.86)))
					})
				})
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if add.Hovered() {
					// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
					add.Border(1, style.Palette.Accent)
				}
				add.OnClick(func() {
					openDialog(cfg, files)
				})
			})
			return
		}

		// 拖放区：ButtonBase 提供点击，同时是原生拖放目的地。
		// TODO(mygo 1.0): .MinHeight(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		zone := ui.ButtonBase().Style(style.Width(style.Fill), style.MinHeight(t.Space(24)), style.Padding(t.Space(6)), style.Radius(internal.ControlRadius(t, Large)), style.Justify(style.Center), style.Align(style.Center))
		zone.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			body := ui.Column().Style(style.Gap(t.Space(2)), style.Align(style.Center))
			body.Children(func() {
				Icon(IconUpload, IconSizeDIP(t.Space(12)), IconColor(style.Palette.Accent)) // antd 拖放图标 48px 主色
				ui.Text(cfg.hint).Style(style.TextColor(style.Palette.Text), style.FontSize(internal.ControlFont(t, Large)))
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if cfg.accept != "" {
					ui.Text(sprintf(loc().UploadAcceptFormat, cfg.accept)).Style(style.TextColor(internal.TextTertiary(t)), style.FontSize(t.FontSize))
				}
			})
		})
		// 悬停高亮：文件拖入时边框与底色切换为品牌色。
		// TODO(mygo 1.0): FileDragOver() is gone: use .OnFileDragOver(func(over bool) { … })
		if zone.FileDragOver() {
			// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			zone.Background(BgColor(t, style.Palette.Accent)).Border(1, style.Palette.Accent)
		} else {
			// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			zone.Background(internal.FillAlter(t)).Border(1, style.Palette.Border)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if zone.Hovered() {
				// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
				zone.Border(1, style.Palette.Accent) // antd Dragger 悬停描边主色
			}
			// TODO(mygo 1.0): .BorderStyle is an attribute now: put s.BorderStyle(…) in the element's Style, given a signal or a function of the state
			zone.BorderStyle(style.Dashed)
		}
		// 接受系统文件拖入。
		// TODO(mygo 1.0): ui.DropData is gone: use .OnDataDrop(options, func(d transfer.Drop) { … })
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if drop, ok := ui.DropData(zone, transfer.DropOptions{
			Formats: []transfer.Format{transfer.FileList, transfer.URIList},
		}); ok {
			if paths, err := drop.Data.Files(); err == nil && len(paths) > 0 {
				addPaths(cfg, files, paths)
				fireUpload(cfg, files)
			}
		}
		// 点击打开系统文件对话框（阻塞至对话框关闭）。
		zone.OnClick(func() {
			openDialog(cfg, files)
		})

		// 文件列表。
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, f := range *files {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(1), t.Space(2)), style.Radius(t.Radius*0.67))
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if row.Hovered() {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				row.Background(style.Palette.SurfaceHover)
			}
			row.Children(func() {
				Icon(File, IconSizeDIP(t.Space(4)), IconColor(style.Palette.TextMuted))
				// 名称占满剩余宽度，操作按钮靠右（antd .ant-upload-list-item-actions）。
				ui.Text(f.Name).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize), style.Grow(1), style.SingleLine(true))
				// antd 列表项的移除按钮默认隐藏，悬停该行时才出现（opacity 0 → 1）。
				// TODO(mygo 1.0): .Size(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Opacity(map[bool]float32{true: 1, false: 0}[row.Hovered()]) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				x := ui.ButtonBase().Style(style.Width(t.Space(5)), style.Height(t.Space(5)), style.Radius(t.Radius*0.67), style.Align(style.Center), style.Justify(style.Center), style.Opacity(map[bool]float32{true: 1, false: 0}[row.Hovered()])).Label(sprintf(loc().UploadRemoveFormat, f.Name)).
					Disabled(!row.Hovered())
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if x.Hovered() {
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					x.Background(t.Danger.Mix(t.Surface, 0.86))
				}
				x.Children(func() {
					Icon(Close, IconSizeDIP(t.Space(2.5)), IconColor(style.Palette.TextMuted))
				})
				x.OnClick(func() {
					removeFile(files, i)
					fireUpload(cfg, files)
				})
			})
		}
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

// openDialog 打开系统文件选择对话框并合并结果。
func openDialog(cfg *uploadConfig, files *[]UploadFile) {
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
	addPaths(cfg, files, paths)
	fireUpload(cfg, files)
}

// addPaths 把路径加入列表（按路径去重，按扩展名与数量上限过滤）。
func addPaths(cfg *uploadConfig, files *[]UploadFile, paths []string) {
	for _, p := range paths {
		if cfg.maxCount > 0 && len(*files) >= cfg.maxCount {
			break
		}
		if !allowedExt(cfg, p) {
			continue
		}
		f := UploadFile{Name: filepath.Base(p), Path: p}
		dup := false
		for _, existing := range *files {
			if existing.Path == f.Path {
				dup = true
				break
			}
		}
		if !dup {
			*files = append(*files, f)
		}
	}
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

// removeFile 移除第 i 项。
func removeFile(files *[]UploadFile, i int) {
	if i < 0 || i >= len(*files) {
		return
	}
	*files = append((*files)[:i], (*files)[i+1:]...)
}

// fireUpload 变化回调。
func fireUpload(cfg *uploadConfig, files *[]UploadFile) {
	if cfg.onChange != nil {
		cfg.onChange(*files)
	}
}
