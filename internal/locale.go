// Package internal 的 Locale：控件默认文案的单一来源（antd ConfigProvider
// locale 的轻量等价物）。widgets（包 ant）通过 SetLocale / CurrentLocale
// 再导出；extra 直接读取。默认文案为简体中文，与历史行为一致。
package internal

import "fmt"

// Locale 收集所有控件的默认文案。字段值可含 fmt 占位符（如 %d）。
type Locale struct {
	// Empty 空状态默认描述（Empty / Table / Transfer 共用）。
	Empty string
	// Ok / Cancel 确认类控件（Modal / Confirm / Popconfirm）按钮文字。
	Ok, Cancel string
	// TransferMoveRight / TransferMoveLeft 穿梭框中间按钮文字。
	TransferMoveRight, TransferMoveLeft string
	// CarouselPageFormat 走马灯指示点朗读文案（fmt：%d = 页码）。
	CarouselPageFormat string
	// UploadClick 上传拖放区主文案；UploadRemoveFormat 文件行移除按钮
	// 朗读文案（fmt：%s = 文件名）。
	UploadClick, UploadRemoveFormat string
	// Form 校验默认文案。
	FormRequired     string
	FormMinLenFormat string // fmt：%d
	FormMaxLenFormat string // fmt：%d
	FormPattern      string
	FormCheck        string
	// Pagination 文案。
	PaginationTotalItemsFormat string // fmt：%d（条）
	PaginationTotalPagesFormat string // fmt：%d（页）
	PaginationPerPageFormat    string // fmt：%d
	PaginationJumpLabel        string
	// Tour 按钮。
	TourDone, TourSkip string
}

// DefaultLocale 返回默认的简体中文文案。
func DefaultLocale() Locale {
	return Locale{
		Empty:                      "暂无数据",
		Ok:                         "确定",
		Cancel:                     "取消",
		TransferMoveRight:          "移到右侧",
		TransferMoveLeft:           "移回左侧",
		CarouselPageFormat:         "第 %d 页",
		UploadClick:                "上传图片",
		UploadRemoveFormat:         "移除 %s",
		FormRequired:               "此项为必填项",
		FormMinLenFormat:           "至少 %d 个字符",
		FormMaxLenFormat:           "最多 %d 个字符",
		FormPattern:                "格式不正确",
		FormCheck:                  "校验未通过",
		PaginationTotalItemsFormat: "共 %d 条",
		PaginationTotalPagesFormat: "共 %d 页",
		PaginationPerPageFormat:    "%d 条/页",
		PaginationJumpLabel:        "跳转到页",
		TourDone:                   "完成",
		TourSkip:                   "跳过",
	}
}

// current 当前生效文案（包级可变，进程级单例；控件库在 UI 线程使用，
// 无需并发保护）。
var current = DefaultLocale()

// SetLocale 更换全局默认文案（antd ConfigProvider 的 locale 等价物）。
// 只覆盖传入前与默认值不同的字段语义——传 Locale{} 会把文案清空，
// 因此导出 DefaultLocale 供先取默认再局部修改：
//
//	l := ant.DefaultLocale()
//	l.Ok, l.Cancel = "OK", "Cancel"
//	ant.SetLocale(l)
func SetLocale(l Locale) { current = l }

// CurrentLocale 返回当前生效的文案副本。
func CurrentLocale() Locale { return current }

// Loc 返回当前文案（内部使用）。
func Loc() *Locale { return &current }

// Sprintf 按当前文案格式化带占位符的字段。
func Sprintf(format string, args ...any) string {
	if len(args) == 0 {
		return format
	}
	return fmt.Sprintf(format, args...)
}
