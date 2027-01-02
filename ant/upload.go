package ant

import (
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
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
func Upload(c *ui.Context, files *[]UploadFile, opts ...UploadOption) ui.Element {
	cfg := &uploadConfig{hint: loc().UploadHint}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	host := ui.Column(c).FillWidth().Gap(t.Space(2))

	host.Children(func() {
		if cfg.picture {
			// 图片卡片：方形格子 + 末尾「+」格。
			grid := ui.Row(c).FillWidth().Gap(t.Space(2)).Wrap()
			grid.Children(func() {
				for i, f := range *files {
					cell := ui.ButtonBase(c).Size(t.Space(26), t.Space(26)).
						Radius(internal.ControlRadius(t, Large)).Border(1, t.Border). // antd 拖放区 / 图片卡片格圆角 borderRadiusLG
						Background(t.Surface).Center().Label(sprintf(loc().UploadRemoveFormat, f.Name))
					cell.Children(func() {
						body := ui.Column(c).AlignItems(ui.Center).Gap(t.Space(1)).Padding(t.Space(1))
						body.Children(func() {
							Icon(c, File, IconSizeDIP(internal.Rem(t, 2.14)), IconColor(t.Accent)) // antd 缩略图图标 30px 主色
							ui.Text(c, trimName(f.Name, 7)).TextColor(t.TextMuted).
								FontSize(internal.FontText(t, 0.86)).SingleLine()
							if cell.Hovered() {
								// antd upload/style/picture.js:171-180：picture-card
								// 悬停出现的动作图标（删除等）cursor:pointer。
								ui.Text(c, loc().UploadRemove).TextColor(t.Danger).
									FontSize(internal.FontText(t, 0.78)).SingleLine().Cursor(ui.CursorPointer)
							}
						})
					})
					if cell.Hovered() {
						cell.Border(1, t.Accent)
					}
					if cell.Clicked() {
						removeFile(files, i)
						fireUpload(cfg, files)
					}
				}
				// antd picture-card 上传格：1px 虚线描边 + colorFillAlter 底、主色上传图标。
				add := ui.ButtonBase(c).Size(t.Space(26), t.Space(26)).
					Radius(internal.ControlRadius(t, Large)).Border(1, t.Border). // antd 拖放区 / 图片卡片格圆角 borderRadiusLGBorderStyle(ui.BorderDashed).
					Background(internal.FillAlter(t)).Center().Label(loc().UploadClick)
				// antd upload/style/picture.js:94-103：picture-card 上传「+」
				// 选择格（.ant-upload-select）cursor:pointer。
				add.Cursor(ui.CursorPointer)
				add.Children(func() {
					body := ui.Column(c).AlignItems(ui.Center).Gap(t.Space(1))
					body.Children(func() {
						Icon(c, IconUpload, IconSizeDIP(t.Space(7.5)), IconColor(t.Accent))
						ui.Text(c, loc().UploadText).TextColor(t.Text).FontSize(internal.FontText(t, 0.86))
					})
				})
				if add.Hovered() {
					add.Border(1, t.Accent)
				}
				if add.Clicked() {
					openDialog(cfg, files)
				}
			})
			return
		}

		// 拖放区：ButtonBase 提供点击，同时是原生拖放目的地。
		zone := ui.ButtonBase(c).FillWidth().
			MinHeight(t.Space(24)).
			Padding(t.Space(6)).
			Radius(internal.ControlRadius(t, Large)). // antd Dragger 圆角 borderRadiusLG
			Justify(ui.Center).AlignItems(ui.Center)
		// antd upload/style/dragger.js:17：整个拖放区（.ant-upload-drag）
		// cursor:pointer；点击打开对话框与文件拖入行为不变。
		zone.Cursor(ui.CursorPointer)
		zone.Children(func() {
			body := ui.Column(c).Gap(t.Space(2)).AlignItems(ui.Center)
			body.Children(func() {
				Icon(c, IconUpload, IconSizeDIP(t.Space(12)), IconColor(t.Accent)) // antd 拖放图标 48px 主色
				ui.Text(c, cfg.hint).TextColor(t.Text).FontSize(internal.ControlFont(t, Large))
				if cfg.accept != "" {
					ui.Text(c, sprintf(loc().UploadAcceptFormat, cfg.accept)).TextColor(internal.TextTertiary(t)).FontSize(t.FontSize)
				}
			})
		})
		// 悬停高亮：文件拖入时边框与底色切换为品牌色。
		if zone.FileDragOver() {
			zone.Background(BgColor(t, t.Accent)).Border(1, t.Accent)
		} else {
			zone.Background(internal.FillAlter(t)).Border(1, t.Border)
			if zone.Hovered() {
				zone.Border(1, t.Accent) // antd Dragger 悬停描边主色
			}
			zone.BorderStyle(ui.BorderDashed)
		}
		// 接受系统文件拖入。
		if drop, ok := ui.DropData(zone, transfer.DropOptions{
			Formats: []transfer.Format{transfer.FileList, transfer.URIList},
		}); ok {
			if paths, err := drop.Data.Files(); err == nil && len(paths) > 0 {
				addPaths(cfg, files, paths)
				fireUpload(cfg, files)
			}
		}
		// 点击打开系统文件对话框（阻塞至对话框关闭）。
		if zone.Clicked() {
			openDialog(cfg, files)
		}

		// 文件列表。
		for i, f := range *files {
			row := ui.Row(c).FillWidth().Gap(t.Space(2)).AlignItems(ui.Center).
				Padding(t.Space(1), t.Space(2)).
				Radius(t.Radius * 0.67)
			if row.Hovered() {
				row.Background(t.SurfaceHover)
			}
			row.Children(func() {
				Icon(c, File, IconSizeDIP(t.Space(4)), IconColor(t.TextMuted))
				// 名称占满剩余宽度，操作按钮靠右（antd .ant-upload-list-item-actions）。
				ui.Text(c, f.Name).TextColor(t.Text).FontSize(t.FontSize).Grow(1).SingleLine()
				// antd 列表项的移除按钮默认隐藏，悬停该行时才出现（opacity 0 → 1）。
				x := ui.ButtonBase(c).Size(t.Space(5), t.Space(5)).Radius(t.Radius * 0.67).Center().Label(sprintf(loc().UploadRemoveFormat, f.Name)).
					Opacity(map[bool]float32{true: 1, false: 0}[row.Hovered()]).Disabled(!row.Hovered())
				// antd UploadList/index.js:103-126：列表项删除动作是
				// Button(type=text)，antd Button 启用时 pointer；v1 的
				// ButtonBase 不自动设 cursor，这里仅移除按钮 pointer。
				x.Cursor(ui.CursorPointer)
				if x.Hovered() {
					x.Background(t.Danger.Mix(t.Surface, 0.86))
				}
				x.Children(func() {
					Icon(c, Close, IconSizeDIP(t.Space(2.5)), IconColor(t.TextMuted))
				})
				if x.Clicked() {
					removeFile(files, i)
					fireUpload(cfg, files)
				}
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
