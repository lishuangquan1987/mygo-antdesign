package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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
	// URL 预览地址：远端 URL，或内联 SVG 标记（`<svg ...>`，由 Image 本地
	// 直接解析，离线示例 / 本地缩略图无需网络）。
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
	const gap = float32(12) // image-uploader.css --gap: 12px

	root := ui.Column().Style(s.Gap(gap), s.AlignSelf(s.Stretch))
	root.Children(func() {
		ui.Dynamic(func() {
			list := items.Get()
			for r := 0; r*cfg.columns < len(list)+1; r++ {
				if (r*cfg.columns) >= len(list) && len(list) >= cfg.maxCount {
					break
				}
				row := ui.Row().Style(s.Gap(gap), s.AlignSelf(s.Stretch))
				row.Children(func() {
					for cc := 0; cc < cfg.columns; cc++ {
						i := r*cfg.columns + cc
						if i < len(list) {
							item := list[i]
							uploaderCellBox(item, cfg, tok)
						} else if i == len(list) && len(list) < cfg.maxCount {
							add := ui.ButtonBase().Style(
								s.Width(uploaderCell), s.Height(uploaderCell),
								s.Background(tok.Box),
								s.Radius(tok.RadiusS),
								s.Align(s.Center),
								s.Justify(s.Center),
								s.Shrink(0),
							)
							add.Label(locOr(loc().ImageUploaderAdd, DefaultLocale().ImageUploaderAdd))
							add.Children(func() {
								Icon(IconAddOutline, IconColor(tok.Weak), IconSizeDIP(32))
							})
							add.OnClick(func() {
								if cfg.source != nil {
									cfg.source(func(url string) {
										current := items.Peek()
										// 选图可能异步返回；点击添加后列表又达到上限时，
										// 迟到的结果不能再追加越过 maxCount。
										if cfg.maxCount <= 0 || len(current) >= cfg.maxCount {
											return
										}
										next := append(append([]ImageUploadItem{}, current...), ImageUploadItem{ID: url, URL: url})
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
func uploaderCellBox(item ImageUploadItem, cfg uploaderConfig, tok *MobileToken) ui.Element {
	el := ui.Box().Style(
		s.Width(uploaderCell), s.Height(uploaderCell),
		s.Radius(tok.RadiusS),
		s.Background(tok.Box),
		s.Position(s.Relative),
		s.Overflow(s.Clip),
		s.Shrink(0),
	)
	if item.Failed {
		// 失败格：1px 纯红描边（image-uploader.css cell-fail）。
		el.Style(s.BorderWidth(1), s.BorderColor(uploaderFailBorder))
	}
	el.Children(func() {
		Image(item.URL, ImageFit(ImageFitCover)).Style(
			s.Width(uploaderCell), s.Height(uploaderCell),
		)
		// 移除角标：右上 14×14 黑 70% 底、左下 12px 圆角。
		rm := ui.ButtonBase().Style(
			s.Position(s.Absolute), s.Right(0), s.Top(0),
			s.Width(dip14), s.Height(dip14),
			s.Radius(0, 0, 0, dip12),
			s.Background(overlayBlack(0.7)),
			s.Align(s.Center), s.Justify(s.Center),
			s.Shrink(0),
		)
		rm.Label(locOr(loc().ImageUploaderDelete, DefaultLocale().ImageUploaderDelete))
		rm.Children(func() {
			Icon(IconCloseOutline, IconColor(tok.TextLightSolid), IconSizeDIP(8))
		})
		rm.OnClick(func() {
			if cfg.onRemove != nil {
				cfg.onRemove(item)
			}
		})
		if item.Uploading {
			// cell-mask：上 8px 内边距纵向居中，32px 白色 SpinLoading + 12px 文案。
			ui.Box().Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
				s.Background(uploaderLoadingMask),
				s.Direction(s.Vertical),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.PaddingTop(dip8),
			).Children(func() {
				SpinLoading(LoadingColor(tok.TextLightSolid), LoadingSizeDIP(32))
				ui.Text(locOr(loc().ImageUploaderUploading, DefaultLocale().ImageUploaderUploading)).Style(
					s.TextColor(tok.TextLightSolid),
					s.FontSize(tok.FontSize4),
					s.Padding(dip6, dip4),
				)
			})
		}
	})
	return el
}
