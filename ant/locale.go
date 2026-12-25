package ant

import (
	"fmt"
	"sync/atomic"
)

// Locale 收集所有控件的默认文案（antd ConfigProvider locale 的轻量等价物）。
// 字段值可含 fmt 占位符（如 %d）。默认文案为简体中文，经 SetLocale 整体替换：
//
//	l := DefaultLocale()
//	l.Ok, l.Cancel = "OK", "Cancel"
//	SetLocale(l)
//
// 本类型属于 1.0 冻结面：只增字段，不改名、不改类型。
type Locale struct {
	// Empty 空状态默认描述（Empty / Table / Transfer 共用）。
	Empty string
	// Ok / Cancel 确认类控件（Modal / Confirm / Popconfirm）按钮文字。
	Ok, Cancel string
	// Close 关闭按钮朗读名（Alert / Modal / Drawer / Tag 等的 ×）。
	Close string
	// Copy / CopySuccess 排版复制按钮（antd Typography copyable）。
	Copy, CopySuccess string
	// Clear / ClearSelect 清除按钮朗读名：Clear 用于输入类（antd
	// allowClear 的「清除内容」），ClearSelect 用于选择类（「清空选择」）。
	Clear, ClearSelect string
	// SelectAll 表格行多选的复选框朗读名（antd rowSelection 全选 / 选择行）。
	SelectAll string
	// SelectRow 表格数据行复选框的朗读名（antd rowSelection 选择当前行，
	// fmt：%d = 行序号，从 1 起）。
	SelectRowFormat string // fmt：%d
	// PasswordShow / PasswordHide 密码框「显示 / 隐藏明文」按钮的朗读名。
	PasswordShow, PasswordHide string
	// SelectPlaceholder 选择类控件默认占位（antd selectPlaceholder）。
	SelectPlaceholder string
	// Search 搜索按钮与搜索框占位（antd Search / Transfer 搜索）。
	Search string
	// FindPrevious / FindNext 查找栏（FindBar）上一个 / 下一个匹配的按钮
	// 朗读名（英文：Previous match / Next match）。查找 ≠ 分页，不能复用
	// PaginationPrev / PaginationNext（「上一页 / 下一页」）；antd 无 FindBar，
	// 该语义沿用 MyGo 原生 FindBar 的 Previous() / Next()。
	FindPrevious, FindNext string
	// TransferMoveRight / TransferMoveLeft 穿梭框中间按钮文字。
	TransferMoveRight, TransferMoveLeft string
	// CarouselPageFormat 走马灯指示点朗读文案（fmt：%d = 页码）。
	CarouselPageFormat string
	// Upload 拖放区与文件行：UploadHint 默认拖放区主文案，UploadClick
	// 图片卡片「+」格朗读名，UploadText「+」格文字，UploadRemove 悬停
	// 提示，UploadDialog 系统文件对话框标题，UploadAcceptFormat 类型说明
	// 前缀（fmt：%s = 类型说明），UploadRemoveFormat 文件行移除按钮
	// 朗读文案（fmt：%s = 文件名）。
	UploadHint, UploadClick, UploadText, UploadRemove string
	UploadDialog, UploadAcceptFormat                  string
	UploadRemoveFormat                                string // fmt：%s
	// UploadError 文件行处于 error 状态且未提供 Error 时的默认错误文案。
	UploadError string
	// OneTimeCodeLabelFormat 验证码输入框的默认占位与朗读名（fmt：%d = 位数）。
	OneTimeCodeLabelFormat string
	// ShortcutRecorderPlaceholder 快捷键录制框未录制时的占位文案。
	ShortcutRecorderPlaceholder string
	// Form 校验默认文案。
	FormRequired     string
	FormMinLenFormat string // fmt：%d
	FormMaxLenFormat string // fmt：%d
	FormPattern      string
	FormCheck        string
	// Pagination 文案。PaginationPerPageFormat 每页条数选项（fmt：%d），
	// PaginationJumpTo / PaginationPageUnit 快跳输入框前后可见文字
	// （「跳至 … 页」），PaginationPrev / PaginationNext 箭头朗读名。
	PaginationTotalItemsFormat     string // fmt：%d（条）
	PaginationTotalPagesFormat     string // fmt：%d（页）
	PaginationPerPageFormat        string // fmt：%d
	PaginationJumpLabel            string
	PaginationJumpTo               string
	PaginationPageUnit             string
	PaginationPrev, PaginationNext string
	// Tour 按钮。TourPrev / TourNext 是步骤导航（上一步 / 下一步）。
	TourDone, TourSkip string
	TourPrev, TourNext string
	// Mentions 占位（antd Mention placeholder）。
	MentionPlaceholder string
	// BackTop 回到顶部按钮朗读名。
	BackTop string
	// 图片预览工具条：PreviewLabel 缩略图朗读名，其余为工具按钮朗读名。
	PreviewLabel, PreviewZoomIn, PreviewZoomOut, PreviewRotate, PreviewReset string
	// ColorPicker 触发器朗读名。
	ColorPickerLabel string
	// QRCode 空内容与生成失败的占位文案。
	QRCodeEmpty, QRCodeError string
	// QRCode 过期 / 已扫描覆盖层与刷新按钮文案（antd zh_CN）。
	QRCodeExpired, QRCodeScanned, QRCodeRefresh string
	// 多选下拉触发器朗读名；RemoveTagFormat 移除标签朗读（fmt：%s = 标签）。
	SelectMultiLabel string
	RemoveTagFormat  string // fmt：%s
	// 搜索选择：触发器朗读名与无匹配占位。
	SelectSearchLabel, NoMatches string
	// Rating / Switch 无默认文字时的朗读名。
	RatingLabel, SwitchLabel string
	// NumberIncrease / NumberDecrease 数字输入框上下步进按钮的朗读名。
	NumberIncrease, NumberDecrease string
	// TableExpand / TableCollapse 表格树形展开 / 收起箭头的朗读名
	// （antd zh_CN Table.expand / Table.collapse）。
	TableExpand, TableCollapse string
	// Transfer 标题默认值与条目计数（fmt：%d）。
	TransferLeftTitle, TransferRightTitle string
	ItemCountFormat                       string // fmt：%d
	// TransferSelectAll / TransferDeselectAll / TransferSelectInvert 是列表头
	// 全选下拉菜单的三项（antd Transfer header-dropdown：全选 / 取消全选 / 反选）；
	// TransferSelectMenu 是该下拉箭头的朗读名（默认「全选菜单」）。
	TransferSelectAll, TransferDeselectAll   string
	TransferSelectInvert, TransferSelectMenu string
	// Steps 步骤状态朗读名。
	StepFinish, StepError, StepProcess, StepWait string
}

// DefaultLocale 返回默认的简体中文文案副本，供局部修改后 SetLocale。
func DefaultLocale() Locale {
	return Locale{
		Empty:                       "暂无数据",
		Ok:                          "确定",
		Cancel:                      "取消",
		Close:                       "关闭",
		Copy:                        "复制",
		CopySuccess:                 "复制成功",
		Clear:                       "清除内容",
		ClearSelect:                 "清空选择",
		SelectAll:                   "全选",
		SelectRowFormat:             "选择第 %d 行",
		PasswordShow:                "显示密码",
		PasswordHide:                "隐藏密码",
		SelectPlaceholder:           "请选择",
		Search:                      "搜索",
		FindPrevious:                "上一个",
		FindNext:                    "下一个",
		TransferMoveRight:           "移到右侧",
		TransferMoveLeft:            "移回左侧",
		CarouselPageFormat:          "第 %d 页",
		UploadHint:                  "点击选择或拖拽文件到此处",
		UploadClick:                 "上传图片",
		UploadText:                  "上传",
		UploadRemove:                "点击移除",
		UploadDialog:                "选择文件",
		UploadAcceptFormat:          "支持 %s",
		UploadRemoveFormat:          "移除 %s",
		UploadError:                 "上传错误",
		OneTimeCodeLabelFormat:      "%d 位验证码",
		ShortcutRecorderPlaceholder: "录制快捷键",
		FormRequired:                "此项为必填项",
		FormMinLenFormat:            "至少 %d 个字符",
		FormMaxLenFormat:            "最多 %d 个字符",
		FormPattern:                 "格式不正确",
		FormCheck:                   "校验未通过",
		PaginationTotalItemsFormat:  "共 %d 条",
		PaginationTotalPagesFormat:  "共 %d 页",
		PaginationPerPageFormat:     "%d 条/页",
		PaginationJumpLabel:         "跳转到页",
		PaginationJumpTo:            "跳至",
		PaginationPageUnit:          "页",
		PaginationPrev:              "上一页",
		PaginationNext:              "下一页",
		TourDone:                    "完成",
		TourSkip:                    "跳过",
		TourPrev:                    "上一步",
		TourNext:                    "下一步",
		MentionPlaceholder:          "输入 @ 提及成员",
		BackTop:                     "回到顶部",
		PreviewLabel:                "放大预览",
		PreviewZoomIn:               "放大",
		PreviewZoomOut:              "缩小",
		PreviewRotate:               "旋转",
		PreviewReset:                "重置",
		ColorPickerLabel:            "选择颜色",
		QRCodeEmpty:                 "无内容",
		QRCodeError:                 "生成失败",
		QRCodeExpired:               "二维码过期",
		QRCodeScanned:               "已扫描",
		QRCodeRefresh:               "点击刷新",
		SelectMultiLabel:            "多选下拉",
		RemoveTagFormat:             "移除 %s",
		SelectSearchLabel:           "搜索选择",
		NoMatches:                   "无匹配项",
		RatingLabel:                 "评分",
		SwitchLabel:                 "开关",
		NumberIncrease:              "增加数值",
		NumberDecrease:              "减少数值",
		TableExpand:                 "展开行",
		TableCollapse:               "收起行",
		TransferLeftTitle:           "未选",
		TransferRightTitle:          "已选",
		ItemCountFormat:             "%d 项",
		TransferSelectAll:           "全选",
		TransferDeselectAll:         "取消全选",
		TransferSelectInvert:        "反选",
		TransferSelectMenu:          "全选菜单",
		StepFinish:                  "已完成",
		StepError:                   "出错",
		StepProcess:                 "进行中",
		StepWait:                    "等待中",
	}
}

// current 当前生效文案（进程级单例）。用原子指针整份替换：SetLocale 写入新
// 副本、构建期读取快照，二者即使跨线程也不会读到撕裂的 Locale 值。
var current atomic.Pointer[Locale]

func init() {
	l := DefaultLocale()
	current.Store(&l)
}

// SetLocale 更换全局默认文案（antd ConfigProvider 的 locale 等价物）。
// 整体替换而非逐字段合并——传 Locale{} 会把文案清空，因此请先取
// DefaultLocale 再局部修改：
//
//	l := ant.DefaultLocale()
//	l.Ok, l.Cancel = "OK", "Cancel"
//	ant.SetLocale(l)
//
// v2 视图只在构建期读取一次文案快照：切换后须重建根视图（重新运行视图函数）
// 才对已构建的控件生效；可在任意线程调用（整份原子替换，读方拿到完整副本）。
func SetLocale(l Locale) {
	lc := l
	current.Store(&lc)
}

// CurrentLocale 返回当前生效的文案副本。
func CurrentLocale() Locale { return *current.Load() }

// loc 返回当前文案（包内使用；调用方请用 CurrentLocale 取副本、SetLocale 整体替换）。
func loc() *Locale { return current.Load() }

// sprintf 按当前文案格式化带占位符的字段（包内使用）。
func sprintf(format string, args ...any) string {
	if len(args) == 0 {
		return format
	}
	return fmt.Sprintf(format, args...)
}
