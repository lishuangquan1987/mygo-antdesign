package ant

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// uploadHoverColorMotion 对齐 antd upload/style/dragger.js:18、picture.js:103
// 的 border-color 300ms（未写 timing-function → CSS 默认 ease），以及 list.js:27
// 的 background-color 300ms。悬停 / 拖入 / 状态切换的颜色都按这个曲线过渡。
var uploadHoverColorMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}

// UploadStatus 上传文件在列表中的状态（antd UploadFile.status）。
type UploadStatus int

const (
	// UploadDone 已完成（零值）：列表行只显示文件名。
	UploadDone UploadStatus = iota
	// UploadUploading 上传中：行内显示进度条与百分比；图片卡片显示百分比。
	UploadUploading
	// UploadError 上传失败：行内显示 Error（为空时用 Locale.UploadError），
	// 名称 / 图标 / 图片卡片描边转 Danger 色；移除按钮常显。
	UploadError
)

// UploadFile 已加入上传列表的一个文件。
type UploadFile struct {
	Name string // 文件名（不含目录）
	Path string // 完整路径
	// Status 文件状态（antd file.status）：零值 UploadDone；上传中用
	// UploadUploading 并在 Percent 里给 0–100 的进度；失败用 UploadError。
	Status UploadStatus
	// Percent 上传进度 0–100（超出按 0–100 钳制），仅 UploadUploading 显示。
	Percent int
	// Error 失败原因（仅 UploadError）；留空时显示 Locale.UploadError。
	Error string
}

// UploadOption 定制 Upload。
type UploadOption func(*uploadConfig)

type uploadConfig struct {
	accept   string // 提示的文件类型说明
	multiple bool
	onChange func(files []UploadFile)
	onReject func(files []UploadFile) // 被扩展名过滤掉的路径
	hint     string
	disabled bool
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
// 也可不带（"png"），不区分大小写；不在列表中的文件会被忽略并报告给
// UploadOnReject。系统文件对话框也按该列表设置 Filters（若平台支持），
// 避免用户先选到不支持的类型再被静默丢弃。
func UploadExtensions(exts []string) UploadOption {
	return func(c *uploadConfig) { c.exts = append(c.exts, exts...) }
}

// UploadMaxCount 最多文件数（antd maxCount）：达到上限后新增文件被忽略，
// 拖放区进入禁用观感（不响应点击 / 悬停高亮、不进入焦点）；图片卡片样式下
// 最后的上传格在达到上限时隐藏。
func UploadMaxCount(n int) UploadOption { return func(c *uploadConfig) { c.maxCount = n } }

// UploadHint 拖放区的主提示文字（默认「点击选择或拖拽文件到此处」）；
// 文件类型的第二行说明用 UploadAcceptHint。
func UploadHint(s string) UploadOption { return func(c *uploadConfig) { c.hint = s } }

// UploadDisabled 禁用整个上传（antd Upload disabled，默认 false）：拖放区 /
// 图片卡片上传格变灰，不可点击、不可拖入、不进入焦点；已选文件的移除按钮
// 与图片卡片的删除点击也一并禁用（文件仍显示）。状态由调用方在构建期决定；
// 需要动态禁用请重建控件。
func UploadDisabled() UploadOption { return func(c *uploadConfig) { c.disabled = true } }

// UploadOnReject 被 UploadExtensions 过滤掉的已选文件回调（antd beforeUpload
// 拒绝的本地化提示需求）：files 是本次被拒绝的文件（Name + Path）。对话框
// 已按扩展名过滤时通常不会触发；拖入 / 注入路径时可用于提示用户。
func UploadOnReject(fn func(files []UploadFile)) UploadOption {
	return func(c *uploadConfig) { c.onReject = fn }
}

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
// 文件状态用 UploadFile.Status / Percent / Error 表达（antd file.status）：
// UploadUploading 在行内显示进度条与百分比，UploadError 显示错误文案与
// Danger 态并常显移除按钮；UploadDisabled 禁用全部交互。这些状态由调用方
// 写入 files 信号（控件不自行推进进度）。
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
				// ForStore 保持同 key 行的身份：Percent 变化只更新行内绑定，
				// 不再把整格/整行重建并重播 Enter（此前 ui.For 会重建行）。
				ui.ForStore(files, uploadKey, func(store *ui.Store[UploadFile]) {
					// 悬停时显示「移除」文字并把描边转为主色（antd picture-card 的
					// mask 提示）；用行内信号跟随悬停，避免每帧轮询 Hovered()。
					// 状态行固定预留一行高度，hover 只改透明度，不再造成内容上移。
					hovered := ui.NewSignal(false)
					attrs := []s.Attr{
						s.Width(t.Space(26)),
						s.Height(t.Space(26)),
						s.Radius(internal.ControlRadius(t, Large)),
						s.BorderWidth(1),
						// 边框颜色/虚线由下面的覆盖层绘制（要有独立的 Colors 过渡，
						// 不能占用本 cell 的 EaseInOutCirc Enter/Exit Transition）。
						s.BorderColor(s.Transparent),
						s.Background(s.Palette.Surface),
						s.Align(s.Center),
						s.Justify(s.Center),
						// antd picture-card 增删：300ms EaseInOutCirc 的 size/opacity
						// （upload/style/motion.js:26-39 的 animate-inline）。
						ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseInOutCirc}, Opacity: true, Size: true}),
						s.Enter(s.Collapse(true), s.Opacity(0)),
						s.Exit(s.Collapse(true), s.Opacity(0)),
					}
					cell := ui.ButtonBase().Style(attrs...).Label(func() string {
						f := store.Get()
						if cfg.disabled {
							return f.Name
						}
						return sprintf(loc().UploadRemoveFormat, f.Name)
					})
					cell.OnHover(func(in bool) { hovered.Set(in) })
					cell.Children(func() {
						ui.Dynamic(func() {
							f := store.Get()
							isErr := f.Status == UploadError
							body := ui.Column().Style(s.Align(s.Center), s.Gap(t.Space(1)), s.Padding(t.Space(1)))
							body.Children(func() {
								iconColor := s.Palette.Accent
								if isErr {
									iconColor = s.Palette.Danger
								}
								Icon(File, IconSizeDIP(internal.Rem(t, 2.14)), IconColor(iconColor)) // antd 缩略图图标 30px 主色
								nameColor := s.Palette.TextMuted
								if isErr {
									nameColor = s.Palette.Danger
								}
								ui.Text(trimName(f.Name, 7)).Style(s.TextColor(nameColor), s.FontSize(internal.FontText(t, 0.86)), s.SingleLine(true))
								switch f.Status {
								case UploadUploading:
									ui.Text(fmt.Sprintf("%d%%", clampPercent(f.Percent))).Style(s.TextColor(s.Palette.Accent), s.FontSize(internal.FontText(t, 0.78)), s.SingleLine(true))
								case UploadError:
									msg := f.Error
									if msg == "" {
										msg = loc().UploadError
									}
									ui.Text(trimName(msg, 9)).Style(s.TextColor(s.Palette.Danger), s.FontSize(internal.FontText(t, 0.78)), s.SingleLine(true))
								default:
									// 永远占位，只切换透明度：hover 不再改变列内容高度。
									ui.Text(loc().UploadRemove).Style(
										s.TextColor(s.Palette.Danger),
										s.FontSize(internal.FontText(t, 0.78)),
										s.SingleLine(true),
										s.Opacity(func() float32 {
											if hovered.Get() {
												return 1
											}
											return 0
										}),
										// antd picture.js:162-170：actions 容器 transition: all 300ms，
										// hover 时 opacity 0→1；文字占位固定、仅透明度渐变。
										ui.Animate(&ui.Transition{Animation: uploadHoverColorMotion, Opacity: true}),
									)
								}
							})
						})
						// 已选 picture-card 文件格的描边：antd picture.js:103
						// border-color 300ms。覆盖层覆盖 cell 的透明 1px 边框，
						// 独立 Colors 过渡不和 cell 的 Enter/Exit Transition 冲突。
						// 状态驱动态：错误红实线、上传中虚线、其余灰实线；
						// 错误行不挂主色 hover，hover 色为 colorPrimary。
						ui.Box().Style(
							s.Position(s.Absolute),
							s.Left(-internal.LineWidth), s.Top(-internal.LineWidth),
							s.Right(-internal.LineWidth), s.Bottom(-internal.LineWidth),
							s.Radius(internal.ControlRadius(t, Large)),
							s.BorderWidth(1),
							s.Dynamic(func() s.Attr {
								f := store.Get()
								bc, bs := s.Palette.Border, s.Solid
								switch f.Status {
								case UploadError:
									bc = s.Palette.Danger
								case UploadUploading:
									bs = s.Dashed
								}
								if !cfg.disabled && f.Status != UploadError && hovered.Get() {
									bc = s.Palette.Accent
								}
								return s.Of(s.BorderColor(bc), s.BorderStyle(bs))
							}),
							ui.Animate(&ui.Transition{Animation: uploadHoverColorMotion, Colors: true}),
						).PassThrough(true)
					})
					if !cfg.disabled {
						cell.OnClick(func() {
							removeUploadFile(files, store.Peek())
							fireUpload(cfg, files)
						})
					}
					cell.Disabled(cfg.disabled)
				})
				// antd picture-card 上传格：1px 虚线描边 + colorFillAlter 底、主色上传图标。
				addAttrs := []s.Attr{
					s.Width(t.Space(26)),
					s.Height(t.Space(26)),
					s.Radius(internal.ControlRadius(t, Large)),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
					s.BorderStyle(s.Dashed),
					s.Background(internal.FillAlter(t)),
					ui.Animate(&ui.Transition{Animation: uploadHoverColorMotion, Colors: true}),
					s.Align(s.Center),
					s.Justify(s.Center),
				}
				if !cfg.disabled {
					addAttrs = append(addAttrs, s.Hover(s.BorderColor(s.Palette.Accent)))
				}
				add := ui.ButtonBase().Style(addAttrs...).Label(loc().UploadClick)
				add.Children(func() {
					body := ui.Column().Style(s.Align(s.Center), s.Gap(t.Space(1)))
					body.Children(func() {
						Icon(IconUpload, IconSizeDIP(t.Space(7.5)), IconColor(s.Palette.Accent))
						ui.Text(loc().UploadText).Style(s.TextColor(s.Palette.Text), s.FontSize(internal.FontText(t, 0.86)))
					})
				})
				add.OnClick(func() {
					if !cfg.disabled {
						openDialog(cfg, files)
					}
				})
				// 达到数量上限后隐藏上传格（antd picture-card 行为）：不再弹出
				// 文件对话框、也不接收拖放新增；禁用态保留置灰的上传格（antd
				// disabled）。
				add.Hidden(func() bool {
					return !cfg.disabled && cfg.maxCount > 0 && len(files.Get()) >= cfg.maxCount
				})
				add.Disabled(cfg.disabled)
			})
			return
		}

		// 拖放区：ButtonBase 提供点击，同时是原生拖放目的地。
		// 文件拖入时边框与底色切换为品牌色（OnFileDragOver 写入信号，样式响应）。
		dragOver := ui.NewSignal(false)
		// locked：禁用，或达到 UploadMaxCount。达到上限后拖放区进入禁用观感
		// （不再响应点击 / 悬停、不进入焦点、读屏报告 disabled），避免“看似还能
		// 上传、点了没反应”。
		locked := func() bool {
			return cfg.disabled || (cfg.maxCount > 0 && len(files.Get()) >= cfg.maxCount)
		}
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
			// antd Dragger 悬停描边 colorPrimaryHover；禁用 / 已满时不应用 hover。
			// border-color 300ms（dragger.js:18），Colors 也会补 dragOver 的背景/描边。
			s.When(func() bool { return !locked() }, s.Hover(s.BorderColor(HoverColor(t, t.Accent)))),
			ui.Animate(&ui.Transition{Animation: uploadHoverColorMotion, Colors: true}),
			s.When(dragOver,
				s.Background(BgColor(t, t.Accent)),
				s.BorderColor(s.Palette.Accent),
				s.BorderStyle(s.Solid),
			),
		)
		zone.OnFileDragOver(func(over bool) {
			if locked() {
				dragOver.Set(false)
				return
			}
			dragOver.Set(over)
		})
		zone.OnFileDrop(func(paths []string) {
			dragOver.Set(false)
			if cfg.disabled || len(paths) == 0 {
				return
			}
			changed, rejected := addPaths(cfg, files, paths)
			if changed {
				fireUpload(cfg, files)
			}
			fireReject(cfg, rejected)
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
			if !cfg.disabled {
				openDialog(cfg, files)
			}
		})
		// 禁用 / 已满：不进入焦点、不接受输入、读屏报告 disabled；用 MyGo 的
		// DisabledOpacity 统一置灰（不再单独画禁用色，避免叠两层）。
		zone.Disabled(locked)

		// 文件列表：按 uploadKey 键增量渲染（Path 优先，空 Path 回退 Name）。
		ui.ForStore(files, uploadKey, func(store *ui.Store[UploadFile]) {
			// 行悬停 / 移除按钮聚焦：浅灰底；移除按钮平时 opacity 0（视觉隐藏但
			// 仍可聚焦、可被读屏定位），悬停该行或键盘聚焦到它时显现——不能按
			// 悬停状态把按钮设成 Disabled，否则键盘用户永远 Tab 不到、删不掉文件。
			hovered := ui.NewSignal(false)
			focused := ui.NewSignal(false)
			// antd upload/style/list.js:49-51/85-89：操作区 icon color
			// actionsColor（colorIcon）→ error 态 colorError，transition all
			// 300ms。Close Icon 位于随 Status 重建的 ui.Dynamic 内，所以把颜色
			// 做成在 ForStore 行作用域里的持久 AnimatedColor，由子 Icon 用
			// TextColor 绑定读取，在重建前后继续同一条补间。
			actionColor := ui.AnimateColorTo(func() s.Color {
				if store.Get().Status == UploadError {
					return s.Palette.Danger
				}
				return s.Palette.TextMuted
			}, uploadHoverColorMotion)
			// 进度条宽度：Percent 变化时保留同一 Animated，300ms EaseInOutCirc
			// 移动（antd Progress 轨道过渡）；初值直接到位，不播入场。
			initialPct := clampPercent(store.Peek().Percent)
			pctAnim := ui.NewAnimated(float32(initialPct), ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseInOutCirc})
			ui.Watch(func() int {
				return clampPercent(store.Get().Percent)
			}, func(next, _ int) {
				pctAnim.Set(float32(next))
			})
			rowAttrs := []s.Attr{
				s.Width(s.Fill),
				s.Gap(t.Space(2)),
				s.Align(s.Center),
				s.Padding(t.Space(1), t.Space(2)),
				s.Radius(t.Radius * 0.67),
				// antd Upload 列表项增删：opacity/height 300ms（upload/style/list.js:95）。
				// antd list.js:27：background-color 300ms；同一行 Enter/Exit 的
				// opacity/height 也是 300ms EaseCSS，Colors 合并进同一条 Transition。
				ui.Animate(&ui.Transition{Animation: uploadHoverColorMotion, Opacity: true, Size: true, Colors: true}),
				s.Enter(s.Collapse(true), s.Opacity(0)),
				s.Exit(s.Collapse(true), s.Opacity(0)),
				// antd upload/style/list.js:37：文件名 `transition: all 300ms`。
				// 文件名由下面的 ui.Dynamic 随 Status 重建，子 Text 无法自己
				// 保留过渡；把颜色放在持久的行上，让新 Text 继承正在补间的
				// 行文字色（Colors 已在上面的 300ms Transition 里）。
				s.TextColor(func() s.Color {
					f := store.Get()
					if f.Status == UploadError {
						return s.Palette.Danger
					}
					if cfg.disabled {
						return internal.TextDisabled(t)
					}
					return s.Palette.Text
				}),
			}
			if !cfg.disabled {
				rowAttrs = append(rowAttrs, s.Hover(s.Background(s.Palette.SurfaceHover)))
			}
			row := ui.Row().Style(rowAttrs...)
			row.OnHover(func(in bool) { hovered.Set(in) })
			row.Children(func() {
				ui.Dynamic(func() {
					f := store.Get()
					isErr := f.Status == UploadError
					iconColor := s.Palette.TextMuted
					if isErr {
						iconColor = s.Palette.Danger
					}
					Icon(File, IconSizeDIP(t.Space(4)), IconColor(iconColor))
					if f.Status == UploadDone {
						// 名称占满剩余宽度，操作按钮靠右（antd .ant-upload-list-item-actions）。
						ui.Text(f.Name).Style(s.FontSize(t.FontSize), s.Grow(1), s.SingleLine(true))
					} else {
						// 上传中 / 失败：名称下方一行进度条（或错误文案），antd 的
						// list-item-progress 位置。
						content := ui.Column().Style(s.Grow(1), s.Gap(t.Space(0.5)), s.Align(s.Start))
						content.Children(func() {
							ui.Text(f.Name).Style(s.FontSize(t.FontSize), s.SingleLine(true))
							if f.Status == UploadUploading {
								pct := clampPercent(f.Percent)
								bar := ui.Row().Style(
									s.Width(s.Fill),
									s.Height(t.Space(0.75)),
									s.Radius(t.Space(0.375)),
									s.Background(internal.FillSecondary(t)),
								)
								bar.Children(func() {
									ui.Box().Style(
										s.Width(func() float32 {
											return bar.Size().Get().Width * pctAnim.Get() / 100
										}),
										s.Height(s.Fill),
										s.Radius(t.Space(0.375)),
										s.Background(s.Palette.Accent),
									).Children(func() {})
								})
								ui.Text(fmt.Sprintf("%d%%", pct)).Style(s.TextColor(internal.TextTertiary(t)), s.FontSize(internal.FontText(t, 0.86)), s.SingleLine(true))
							} else {
								msg := f.Error
								if msg == "" {
									msg = loc().UploadError
								}
								ui.Text(msg).Style(s.TextColor(s.Palette.Danger), s.FontSize(internal.FontText(t, 0.86)), s.SingleLine(true))
							}
						})
					}
					if !cfg.disabled {
						x := ui.ButtonBase().Style(
							s.Width(t.Space(5)),
							s.Height(t.Space(5)),
							s.Radius(t.Radius*0.67),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Opacity(func() float32 {
								if isErr || hovered.Get() || focused.Get() {
									return 1
								}
								return 0
							}),
							s.Hover(s.Background(t.Danger.Mix(t.Surface, 0.86))),
						).Label(sprintf(loc().UploadRemoveFormat, f.Name))
						x.OnFocus(func(in bool) { focused.Set(in) })
						x.Children(func() {
							Icon(Close, IconSizeDIP(t.Space(2.5))).Style(s.TextColor(func() s.Color { return actionColor.Get() }))
						})
						x.OnClick(func() {
							removeUploadFile(files, store.Peek())
							fireUpload(cfg, files)
						})
					}
				})
			})
		})
	})
	return host
}

// clampPercent 把上传进度钳到 0–100。
func clampPercent(p int) int {
	if p < 0 {
		return 0
	}
	if p > 100 {
		return 100
	}
	return p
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

// uploadDialogFilters 把 UploadExtensions 的扩展名列表变成系统对话框的
// FileFilter（去掉前导点；MyGo 的 FileFilter.Extensions 两者都接受）。
// 返回 nil 表示不限类型。
func uploadDialogFilters(cfg *uploadConfig) []mygo.FileFilter {
	exts := make([]string, 0, len(cfg.exts))
	for _, e := range cfg.exts {
		e = strings.TrimSpace(strings.ToLower(e))
		e = strings.TrimPrefix(e, ".")
		if e != "" {
			exts = append(exts, e)
		}
	}
	if len(exts) == 0 {
		return nil
	}
	return []mygo.FileFilter{{Name: loc().UploadDialog, Extensions: exts}}
}

// openDialog 打开系统文件选择对话框并合并结果。禁用或已达 UploadMaxCount
// 上限时直接返回（非 picture-card 模式的点击入口受拖放区 Disabled 门控，
// 与 picture-card 的隐藏「+」格行为一致）。
func openDialog(cfg *uploadConfig, files *ui.Signal[[]UploadFile]) {
	if cfg.disabled {
		return
	}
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
			Filters:  uploadDialogFilters(cfg),
		})
		if err != nil {
			return
		}
	}
	if len(paths) == 0 {
		return
	}
	changed, rejected := addPaths(cfg, files, paths)
	if changed {
		fireUpload(cfg, files)
	}
	fireReject(cfg, rejected)
}

// addPaths 把路径加入列表（按路径去重，按扩展名与数量上限过滤），写回 files
// 信号；返回列表是否实际发生变化（用于决定是否触发 UploadOnChange），以及
// 因扩展名不符被拒的文件（供 UploadOnReject 报告；数量超限的按 antd maxCount
// 截断，不计入 rejected）。
func addPaths(cfg *uploadConfig, files *ui.Signal[[]UploadFile], paths []string) (bool, []UploadFile) {
	cur := files.Peek()
	next := append([]UploadFile(nil), cur...)
	changed := false
	var rejected []UploadFile
	for _, p := range paths {
		if cfg.maxCount > 0 && len(next) >= cfg.maxCount {
			break
		}
		if !allowedExt(cfg, p) {
			rejected = append(rejected, UploadFile{Name: filepath.Base(p), Path: p})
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
	return changed, rejected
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

// fireReject 被扩展名拒绝的文件回调。
func fireReject(cfg *uploadConfig, rejected []UploadFile) {
	if cfg.onReject != nil && len(rejected) > 0 {
		cfg.onReject(rejected)
	}
}
