package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"
)

// ImageUploader（antd-mobile v5.43.0 Experimental，docs/design/16 §6.8）。
//
// Experimental — 对齐 antd-mobile v5.43.0 实验性接口，后续可能随上游调整。
// 选图能力经接口抽象（桌面回退文件对话框；移动端接 plugins/imagepicker，
// 由应用注入 UploadSource），测试用注入桩。上传状态（上传中 / 失败重试）
// 由应用信号驱动。

// ImageUploadItem 一个已选图片项。
type ImageUploadItem struct {
	// ID 唯一标识。
	ID string
	// URL 预览地址（本地路径或远端 URL；展示由 ui.Image 承担）。
	URL string
	// Uploading 上传中（遮罩转圈）。
	Uploading bool
	// Failed 失败（可重试）。
	Failed bool
}

// ImageUploadSource 平台选图接口（桌面回退文件对话框；移动端注入插件）。
type ImageUploadSource func(pick func(url string))

// ImageUploaderOption 定制图片上传器。
type ImageUploaderOption func(*uploaderConfig)

type uploaderConfig struct {
	maxCount int
	columns  int
	source   ImageUploadSource
	onRemove func(item ImageUploadItem)
	onChange func(items []ImageUploadItem)
}

// ImageUploaderMaxCount 最大张数（默认 9）。
func ImageUploaderMaxCount(n int) ImageUploaderOption {
	return func(c *uploaderConfig) { c.maxCount = n }
}

// ImageUploaderColumns 每行张数（默认 3）。
func ImageUploaderColumns(n int) ImageUploaderOption {
	return func(c *uploaderConfig) { c.columns = n }
}

// ImageUploaderSource 平台选图接口注入。
func ImageUploaderSource(src ImageUploadSource) ImageUploaderOption {
	return func(c *uploaderConfig) { c.source = src }
}

// ImageUploaderOnRemove 移除回调。
func ImageUploaderOnRemove(fn func(item ImageUploadItem)) ImageUploaderOption {
	return func(c *uploaderConfig) { c.onRemove = fn }
}

// ImageUploaderOnChange 集合变化回调。
func ImageUploaderOnChange(fn func(items []ImageUploadItem)) ImageUploaderOption {
	return func(c *uploaderConfig) { c.onChange = fn }
}

// uploaderCell 图片格边长（组件基准；antd-mobile 约 80px）。
const uploaderCell = float32(80)

// ImageUploader 受控图片上传格（集合由切片信号绑定；切片用
// ui.NewSignalFunc 创建——结构切片 == 不可比较，equal 传 nil 每次 Set
// 都唤醒读取方）：
//
//	items := ui.NewSignalFunc([]ImageUploadItem{}, nil)
//	antmobile.ImageUploader(items)
func ImageUploader(items *ui.Signal[[]ImageUploadItem], opts ...ImageUploaderOption) ui.Element {
	if items == nil {
		panic("antmobile.ImageUploader: items signal must not be nil")
	}
	cfg := uploaderConfig{maxCount: 9, columns: 3}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	if cfg.columns < 1 {
		cfg.columns = 3
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	sp := tok.Spacing

	root := ui.Column().Style(s.Gap(sp), s.AlignSelf(s.Stretch))
	root.Children(func() {
		ui.Dynamic(func() {
			list := items.Get()
			for r := 0; r*cfg.columns < len(list)+1; r++ {
				row := ui.Row().Style(s.Gap(sp), s.AlignSelf(s.Stretch))
				row.Children(func() {
					for cc := 0; cc < cfg.columns; cc++ {
						i := r*cfg.columns + cc
						if i < len(list) {
							item := list[i]
							uploaderCellBox(item, cfg, tok, sp)
						} else if i == len(list) && len(list) < cfg.maxCount {
							// 加号格。
							add := ui.ButtonBase().Style(
								s.Width(uploaderCell), s.Height(uploaderCell),
								s.Background(tok.Box),
								s.Align(s.Center),
								s.Justify(s.Center),
								s.Shrink(0),
								s.Radius(tok.RadiusS),
							)
							add.Children(func() {
								Icon(IconAddOutline, IconColor(tok.Weak), IconSizeDIP(sp*6))
							})
							add.OnClick(func() {
								if cfg.source != nil {
									cfg.source(func(url string) {
										next := append(append([]ImageUploadItem{}, items.Get()...), ImageUploadItem{ID: url, URL: url})
										items.Set(next)
										if cfg.onChange != nil {
											cfg.onChange(next)
										}
									})
								}
							})
						}
					}
				})
			}
		})
	})
	return root
}

// uploaderCellBox 渲染一个已选图片格（预览 + 移除角标 + 状态遮罩）。
func uploaderCellBox(item ImageUploadItem, cfg uploaderConfig, tok *MobileToken, sp float32) ui.Element {
	el := ui.Box().Style(
		s.Width(uploaderCell), s.Height(uploaderCell),
		s.Radius(tok.RadiusS),
		s.Background(tok.Box),
		s.Position(s.Relative),
		s.Shrink(0),
	)
	el.Children(func() {
		netimage.Image(item.URL).Style(
			s.Width(uploaderCell), s.Height(uploaderCell),
		)
		// 移除角标（右上 ×）。
		rm := ui.ButtonBase().Style(
			s.Position(s.Absolute), s.Right(-sp), s.Top(-sp),
			s.Width(sp*4), s.Height(sp*4),
			s.Radius(sp*2),
			s.Background(tok.TextDarkSolid.Alpha(0.6)),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Shrink(0),
		)
		rm.Children(func() {
			Icon(IconCloseOutline, IconColor(tok.TextLightSolid), IconSizeDIP(sp*2))
		})
		rm.OnClick(func() {
			if cfg.onRemove != nil {
				cfg.onRemove(item)
			}
		})
		if item.Uploading {
			ui.Box().Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
				s.Background(s.RGB(0, 0, 0).Alpha(0.4)),
				s.Align(s.Center),
				s.Justify(s.Center),
			).Children(func() {
				ui.Spinner().Style(s.Width(sp*4), s.Height(sp*4), s.TextColor(tok.TextLightSolid))
			})
		}
	})
	return el
}
