package main

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
)

func stateRowContaining(t *testing.T, control string) stateRow {
	t.Helper()
	for _, sec := range statesPage() {
		for _, row := range sec.rows {
			if row.control == control || strings.Contains(row.control, control) {
				return row
			}
		}
	}
	t.Fatalf("状态矩阵找不到控件行 %q", control)
	return stateRow{}
}

// TestStateMatrixImageViewerOffline 回归：状态矩阵的 ImageViewer
// 加载内联 SVG，并可正常打开 / 关闭；不能再依赖网络图片。
func TestStateMatrixImageViewerOffline(t *testing.T) {
	row := stateRowContaining(t, "ImageViewer")
	tt := ui.NewTester(func() {
		antmobile.Apply(antmobile.Light())
		row.build()
	}, 390, 844)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if err := tt.Click("打开图片查看器"); err != nil {
		t.Fatalf("点击打开图片查看器失败: %v", err)
	}
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("1/2") {
		t.Fatalf("离线 ImageViewer 未打开（缺页码 1/2）：%q", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleImage, "状态矩阵图片 1"); !ok {
		t.Errorf("打开的 ImageViewer 没有带朗读名的内联 SVG 图片：%+v", tt.AccessAll())
	}
}

// TestStateMatrixImageUploaderSource 回归：状态矩阵里的 ImageUploader
// 必须接上选图桩，点 + 后能追加一张图并更新数量；不再是无响应的空壳。
func TestStateMatrixImageUploaderSource(t *testing.T) {
	row := stateRowContaining(t, "ImageUploader")
	tt := ui.NewTester(func() {
		antmobile.Apply(antmobile.Light())
		row.build()
	}, 390, 844)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if !tt.HasText("已选 0 / 4 张") {
		t.Fatalf("上传格初始数量未显示：%q", tt.Texts())
	}
	var add ui.AccessInfo
	found := false
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && a.Name == "添加图片" && a.Bounds.W > 20 && a.Bounds.H > 20 {
			add, found = a, true
			break
		}
	}
	if !found {
		t.Fatalf("找不到 ImageUploader 的 + 按钮：%+v", tt.AccessAll())
	}
	tt.ClickAt(ui.Point{X: add.Bounds.X + add.Bounds.W/2, Y: add.Bounds.Y + add.Bounds.H/2})
	tt.Frame()
	tt.Frame()
	if !tt.HasText("已选 1 / 4 张") {
		t.Fatalf("点 + 后未追加图片：%q", tt.Texts())
	}
}
