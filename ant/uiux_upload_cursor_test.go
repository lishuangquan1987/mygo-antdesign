package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXUploadCursor：antd 6.7.2 upload/style/dragger.js:17 整个拖放区
// (.ant-upload-drag) pointer；picture.js:94-103 的 picture-card 上传「+」
// 选择格 (.ant-upload-select) pointer；picture.js:171-180 的 picture-card
// 悬停动作图标（eye/download/delete）pointer；UploadList/index.js:103-126
// 的列表项删除 actionIconRender 用 Button(type=text)，antd Button 启用时
// pointer（button/style）。v1 ant/upload.go 的拖放区、图片「+」格、图片
// 已有格、文本列表删除按钮都是自绘 ui.ButtonBase（不自动设 cursor），
// 图片格悬停「点击移除」文字也未设 cursor，改前全 default(0)。本轮在这
// 四处只补 cursor；不改上传/移除/对话框行为、几何/颜色/动画/API/token/
// golden/v2。边界：Upload 无 Disabled API，故不涉 antd disabled 的
// not-allowed；antd .ant-upload-list-item 容器自身无 cursor，但 url/thumbUrl
// 时 ListItem.js:81-88/133-146 缩略图/文件名为 <a href>（全局 reset pointer；
// picture.js:191-197 缩略图满格）。v1 UploadFile 无 url/preview 链接，只把
// 悬停「点击移除」Text 设 pointer，整格/文件名 default 保留旧移除语义；无动作图标。
func TestUIUXUploadCursor(t *testing.T) {
	checkPoint := func(t *testing.T, tt *ui.Tester, x, y float32, want ui.Cursor, what string) {
		t.Helper()
		tt.Move(x, y)
		tt.Frame()
		if got := tt.Cursor(); got != want {
			t.Fatalf("%s (%.1f,%.1f) cursor = %v，want %v", what, x, y, got, want)
		}
	}
	// checkRect 给 Access 命中的整块按钮/格验四角内点与中心。antd
	// dragger / upload-select / 动作 Button 的 pointer 覆盖整个矩形。
	checkRect := func(t *testing.T, tt *ui.Tester, b ui.Rect, want ui.Cursor, what string) {
		t.Helper()
		for _, p := range []ui.Point{
			{X: b.X + b.W/2, Y: b.Y + b.H/2},
			{X: b.X + 1, Y: b.Y + 1},
			{X: b.X + b.W - 2, Y: b.Y + 1},
			{X: b.X + 1, Y: b.Y + b.H - 2},
			{X: b.X + b.W - 2, Y: b.Y + b.H - 2},
		} {
			checkPoint(t, tt, p.X, p.Y, want, what)
		}
	}
	defaultHint := "点击选择或拖拽文件到此处"

	t.Run("text_list_zone_and_remove", func(t *testing.T) {
		files := []ant.UploadFile{
			{Name: "报告.docx", Path: "/tmp/报告.docx"},
			{Name: "数据.csv", Path: "/tmp/数据.csv"},
		}
		opens, changes := 0, 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Upload(c, &files,
					ant.UploadOpenDialog(func() []string { opens++; return nil }),
					ant.UploadOnChange(func([]ant.UploadFile) { changes++ })).FillWidth()
			})
		}, 600, 360)
		tt.Frame()
		zi, ok := tt.Access(defaultHint)
		if !ok {
			t.Fatalf("找不到拖放区 Access %q", defaultHint)
		}
		if zi.Role != ui.RoleButton || zi.Disabled {
			t.Fatalf("拖放区 Role=%v Disabled=%v，want RoleButton/false", zi.Role, zi.Disabled)
		}
		zb := zi.Bounds
		if zb.W < 500 || zb.H < 80 {
			t.Fatalf("拖放区 bounds=%+v 不像整宽拖放区", zb)
		}
		checkRect(t, tt, zb, ui.CursorPointer, "文本拖放区整块")
		r, ok := tt.Find("报告.docx")
		if !ok {
			t.Fatal("找不到文件名 报告.docx")
		}
		checkPoint(t, tt, r.X+r.W/2, r.Y+r.H/2, ui.CursorDefault, "文本列表文件名")
		checkPoint(t, tt, zb.X+zb.W/2, zb.Y+zb.H+1, ui.CursorDefault, "拖放区下外1px gap")

		// pressed 仍 pointer；CancelPress 不打开对话框不改文件。
		tt.Press(zb.X+zb.W/2, zb.Y+zb.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("按下拖放区时 cursor=%v，want pointer", got)
		}
		tt.CancelPress()
		tt.Frame()
		if opens != 0 || changes != 0 || len(files) != 2 {
			t.Fatalf("取消按下拖放区后 opens=%d changes=%d files=%d，want 0/0/2", opens, changes, len(files))
		}
		tt.ClickAt(zb.X+zb.W/2, zb.Y+zb.H/2)
		tt.Frame()
		if opens != 1 || changes != 0 || len(files) != 2 {
			t.Fatalf("点拖放区后 opens=%d changes=%d files=%d，want 1/0/2", opens, changes, len(files))
		}
		// 系统文件拖入悬停时仍 pointer（antd dragger hover 仅改描边）。
		tt.Move(zb.X+zb.W/2, zb.Y+zb.H/2)
		tt.Frame()
		if !tt.DragFiles(zb.X+zb.W/2, zb.Y+zb.H/2) {
			t.Fatal("拖放区未接收 FileDragOver")
		}
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("文件拖入悬停时 cursor=%v，want pointer", got)
		}
		tt.DragFilesOut()
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("文件拖出后找回 pointer cursor=%v，want pointer", got)
		}
		if opens != 1 || changes != 0 || len(files) != 2 {
			t.Fatalf("文件拖入/拖出不应触发选择：opens=%d changes=%d files=%d，want 1/0/2", opens, changes, len(files))
		}

		xi, ok := tt.Access("移除 报告.docx")
		if !ok {
			t.Fatal("找不到移除 报告.docx 按钮")
		}
		if xi.Role != ui.RoleButton {
			t.Fatalf("移除按钮 Role=%v，want RoleButton", xi.Role)
		}
		xb := xi.Bounds
		// 指针进入后该行 hovered、透明删除按钮变启用；按钮整块 pointer。
		checkRect(t, tt, xb, ui.CursorPointer, "文本列表移除按钮")
		xiB, ok := tt.Access("移除 数据.csv")
		if !ok {
			t.Fatal("找不到第二行 移除 数据.csv 按钮")
		}
		checkRect(t, tt, xiB.Bounds, ui.CursorPointer, "文本列表第二行初始移除按钮")
		checkPoint(t, tt, xb.X+xb.W/2, xb.Y+xb.H/2, ui.CursorPointer, "回到首行移除按钮")
		tt.Press(xb.X+xb.W/2, xb.Y+xb.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("按下移除按钮时 cursor=%v，want pointer", got)
		}
		tt.CancelPress()
		tt.Frame()
		if len(files) != 2 || changes != 0 {
			t.Fatalf("取消按下移除后 files=%d changes=%d，want 2/0", len(files), changes)
		}
		tt.ClickAt(xb.X+xb.W/2, xb.Y+xb.H/2)
		tt.Frame()
		if len(files) != 1 || files[0].Name != "数据.csv" || changes != 1 {
			t.Fatalf("移除首行后 files=%v changes=%d，want 仅 数据.csv/1", files, changes)
		}
		if _, ok := tt.Access("移除 报告.docx"); ok {
			t.Fatal("移除首行后仍有 移除 报告.docx 按钮")
		}
		xi2, ok := tt.Access("移除 数据.csv")
		if !ok {
			t.Fatal("移除首行后找不到 移除 数据.csv 按钮")
		}
		checkRect(t, tt, xi2.Bounds, ui.CursorPointer, "文本列表第二行移除按钮")
		tt.ClickAt(xi2.Bounds.X+xi2.Bounds.W/2, xi2.Bounds.Y+xi2.Bounds.H/2)
		tt.Frame()
		if len(files) != 0 || changes != 2 {
			t.Fatalf("移除第二行后 files=%v changes=%d，want 空/2", files, changes)
		}
		zi2, ok := tt.Access(defaultHint)
		if !ok {
			t.Fatal("文件清空后找不到拖放区")
		}
		checkPoint(t, tt, zi2.Bounds.X+zi2.Bounds.W/2, zi2.Bounds.Y+zi2.Bounds.H/2, ui.CursorPointer, "列表清空后拖放区")
		if opens != 1 {
			t.Fatalf("移除文件不应打开对话框 opens=%d，want 1", opens)
		}
	})

	t.Run("picture_card_add_and_remove", func(t *testing.T) {
		files := []ant.UploadFile{
			{Name: "照片.png", Path: "/tmp/照片.png"},
			{Name: "图纸.jpg", Path: "/tmp/图纸.jpg"},
		}
		opens, changes := 0, 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Upload(c, &files, ant.UploadPictureCard(),
					ant.UploadMultiple(), ant.UploadAcceptHint("图片或 PDF"),
					ant.UploadExtensions([]string{"png", "jpg"}), ant.UploadMaxCount(5),
					ant.UploadHint("自定义提示"),
					ant.UploadOpenDialog(func() []string { opens++; return nil }),
					ant.UploadOnChange(func([]ant.UploadFile) { changes++ })).FillWidth()
			})
		}, 600, 360)
		tt.Frame()
		ai, ok := tt.Access("上传图片")
		if !ok {
			t.Fatal("找不到图片卡上传图片格")
		}
		ab := ai.Bounds
		if ab.W < 80 || ab.H < 80 {
			t.Fatalf("图片卡上传格 bounds=%+v 太小", ab)
		}
		checkRect(t, tt, ab, ui.CursorPointer, "图片卡上传图片格")
		tt.Press(ab.X+ab.W/2, ab.Y+ab.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("按下图片卡上传图片格时 cursor=%v，want pointer", got)
		}
		tt.CancelPress()
		tt.Frame()
		if opens != 0 || changes != 0 || len(files) != 2 {
			t.Fatalf("取消按下图片上传格后 opens=%d changes=%d files=%d，want 0/0/2", opens, changes, len(files))
		}
		tt.ClickAt(ab.X+ab.W/2, ab.Y+ab.H/2)
		tt.Frame()
		if opens != 1 || changes != 0 || len(files) != 2 {
			t.Fatalf("点图片上传格后 opens=%d changes=%d files=%d，want 1/0/2", opens, changes, len(files))
		}

		ci, ok := tt.Access("移除 照片.png")
		if !ok {
			t.Fatal("找不到图片卡 移除 照片.png")
		}
		cb := ci.Bounds
		// antd picture-card item 本体不设 pointer；v1 整格仍 default。
		checkRect(t, tt, cb, ui.CursorDefault, "图片卡已有格本体")
		// 移入格中心后悬停动作文字出现；文字/动作图标处 pointer。
		tt.Move(cb.X+cb.W/2, cb.Y+cb.H/2)
		tt.Frame()
		tr, ok := tt.Find("点击移除")
		if !ok {
			t.Fatal("悬停图片卡后找不到 点击移除 动作文字")
		}
		checkPoint(t, tt, tr.X+tr.W/2, tr.Y+tr.H/2, ui.CursorPointer, "图片卡悬停动作文字")
		checkPoint(t, tt, tr.X+1, tr.Y+tr.H/2, ui.CursorPointer, "图片卡动作文字左内点")
		checkPoint(t, tt, tr.X+tr.W-2, tr.Y+tr.H/2, ui.CursorPointer, "图片卡动作文字右内点")
		checkPoint(t, tt, cb.X+2, cb.Y+cb.H/2, ui.CursorDefault, "图片卡已有格左侧空白")
		ciB, ok := tt.Access("移除 图纸.jpg")
		if !ok {
			t.Fatal("悬停首张图片后找不到 移除 图纸.jpg")
		}
		tt.Move(ciB.Bounds.X+ciB.Bounds.W/2, ciB.Bounds.Y+ciB.Bounds.H/2)
		tt.Frame()
		trB, ok := tt.Find("点击移除")
		if !ok {
			t.Fatal("悬停第二张图片卡后找不到 点击移除")
		}
		checkPoint(t, tt, trB.X+trB.W/2, trB.Y+trB.H/2, ui.CursorPointer, "第二张图片卡初始悬停动作文字")
		checkPoint(t, tt, tr.X+tr.W/2, tr.Y+tr.H/2, ui.CursorPointer, "回到首张图片动作文字")
		tt.Press(tr.X+tr.W/2, tr.Y+tr.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("按下图片卡悬停动作时 cursor=%v，want pointer", got)
		}
		tt.CancelPress()
		tt.Frame()
		if len(files) != 2 || changes != 0 {
			t.Fatalf("取消按下图片卡动作后 files=%d changes=%d，want 2/0", len(files), changes)
		}
		tt.ClickAt(tr.X+tr.W/2, tr.Y+tr.H/2)
		tt.Frame()
		if len(files) != 1 || files[0].Name != "图纸.jpg" || changes != 1 {
			t.Fatalf("点图片卡动作文字后 files=%v changes=%d，want 仅 图纸.jpg/1", files, changes)
		}
		// 剩余图片卡整格本体仍 default，但点击旧语义仍可移除（把指针放在
		// 格中心而不是悬停文字）。
		ci2, ok := tt.Access("移除 图纸.jpg")
		if !ok {
			t.Fatal("点后找不到 移除 图纸.jpg")
		}
		cb2 := ci2.Bounds
		checkRect(t, tt, cb2, ui.CursorDefault, "剩余图片卡本体")
		tt.Move(cb2.X+cb2.W/2, cb2.Y+cb2.H/2)
		tt.Frame()
		tr2, ok := tt.Find("点击移除")
		if !ok {
			t.Fatal("悬停剩余图片卡后找不到 点击移除 动作文字")
		}
		checkPoint(t, tt, tr2.X+tr2.W/2, tr2.Y+tr2.H/2, ui.CursorPointer, "第二张图片卡悬停动作文字")
		checkPoint(t, tt, cb2.X+cb2.W/2, cb2.Y+cb2.H/2, ui.CursorDefault, "第二张图片卡本体中心")
		tt.ClickAt(cb2.X+cb2.W/2, cb2.Y+cb2.H/2)
		tt.Frame()
		if len(files) != 0 || changes != 2 {
			t.Fatalf("点图片卡本体后 files=%v changes=%d，want 空/2", files, changes)
		}
		ai2, ok := tt.Access("上传图片")
		if !ok {
			t.Fatal("图片全移除后找不到上传图片格")
		}
		checkPoint(t, tt, ai2.Bounds.X+ai2.Bounds.W/2, ai2.Bounds.Y+ai2.Bounds.H/2, ui.CursorPointer, "图片清空后上传格")
		if opens != 1 {
			t.Fatalf("移除图片不应打开对话框 opens=%d，want 1", opens)
		}
	})

	t.Run("options_and_empty", func(t *testing.T) {
		var files []ant.UploadFile
		opens, changes := 0, 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Upload(c, &files,
					ant.UploadHint("拖入或点击"),
					ant.UploadAcceptHint("仅文本"),
					ant.UploadMultiple(),
					ant.UploadExtensions([]string{"txt"}),
					ant.UploadMaxCount(2),
					ant.UploadOpenDialog(func() []string {
						opens++
						return []string{"C:\\tmp\\甲.txt"}
					}),
					ant.UploadOnChange(func([]ant.UploadFile) { changes++ })).FillWidth()
			})
		}, 600, 340)
		tt.Frame()
		var zb ui.Rect
		found := false
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleButton && a.Bounds.W > 200 && a.Bounds.H > 60 {
				zb, found = a.Bounds, true
				break
			}
		}
		if !found {
			t.Fatal("找不到带自定义 Hint/AcceptHint 的拖放区")
		}
		checkRect(t, tt, zb, ui.CursorPointer, "自定义 Hint+AcceptHint 拖放区")
		tt.ClickAt(zb.X+zb.W/2, zb.Y+zb.H/2)
		tt.Frame()
		if opens != 1 || changes != 1 || len(files) != 1 || files[0].Name != "甲.txt" {
			t.Fatalf("注入 openDialog 后 opens=%d changes=%d files=%v，want 1/1/[甲.txt]", opens, changes, files)
		}
		xi, ok := tt.Access("移除 甲.txt")
		if !ok {
			t.Fatal("注入添加后找不到 移除 甲.txt")
		}
		checkRect(t, tt, xi.Bounds, ui.CursorPointer, "注入添加后的移除按钮")
		tt.ClickAt(xi.Bounds.X+xi.Bounds.W/2, xi.Bounds.Y+xi.Bounds.H/2)
		tt.Frame()
		if len(files) != 0 || changes != 2 {
			t.Fatalf("移除注入文件后 files=%v changes=%d，want 空/2", files, changes)
		}
		// 空槽无文件名/无移除按钮，只剩 pointer 拖放区。
		if _, ok := tt.Access("移除 甲.txt"); ok {
			t.Fatal("移除后仍有 移除 甲.txt")
		}
		if len(tt.AccessAll()) == 0 {
			t.Fatal("空槽后无 Access")
		}
		checkPoint(t, tt, zb.X+zb.W/2, zb.Y+zb.H/2, ui.CursorPointer, "注入移除后拖放区")
	})

	t.Run("theme_density_matrix", func(t *testing.T) {
		themes := []struct {
			name  string
			apply func(*ui.Context)
		}{
			{"light_standard", func(c *ui.Context) { ant.Apply(c, ant.Light()) }},
			{"light_compact", func(c *ui.Context) { ant.Apply(c, ant.Light(ant.WithDensity(ant.Compact))) }},
			{"dark_standard", func(c *ui.Context) { ant.Apply(c, ant.Dark()) }},
			{"dark_compact", func(c *ui.Context) { ant.Apply(c, ant.Dark(ant.WithDensity(ant.Compact))) }},
		}
		for _, tc := range themes {
			t.Run(tc.name, func(t *testing.T) {
				textFiles := []ant.UploadFile{{Name: "主题.txt", Path: "/tmp/主题.txt"}}
				picFiles := []ant.UploadFile{{Name: "图.png", Path: "/tmp/图.png"}}
				tt := ui.NewTester(func(c *ui.Context) {
					tc.apply(c)
					ui.Column(c).Padding(20).FillWidth().Children(func() {
						ant.Upload(c, &textFiles).FillWidth()
						ui.Box(c).Height(c.Theme().Space(4))
						ant.Upload(c, &picFiles, ant.UploadPictureCard()).FillWidth()
					})
				}, 600, 440)
				tt.Frame()
				zi, ok := tt.Access(defaultHint)
				if !ok {
					t.Fatalf("%s 找不到文本拖放区", tc.name)
				}
				checkRect(t, tt, zi.Bounds, ui.CursorPointer, tc.name+" 文本拖放区整块")
				xi, ok := tt.Access("移除 主题.txt")
				if !ok {
					t.Fatalf("%s 找不到 移除 主题.txt", tc.name)
				}
				checkRect(t, tt, xi.Bounds, ui.CursorPointer, tc.name+" 文本移除按钮整块")
				ai, ok := tt.Access("上传图片")
				if !ok {
					t.Fatalf("%s 找不到 上传图片", tc.name)
				}
				checkRect(t, tt, ai.Bounds, ui.CursorPointer, tc.name+" 图片上传格整块")
				ci, ok := tt.Access("移除 图.png")
				if !ok {
					t.Fatalf("%s 找不到 移除 图.png", tc.name)
				}
				checkRect(t, tt, ci.Bounds, ui.CursorDefault, tc.name+" 图片已有格本体整块")
				r, ok := tt.Find("点击移除")
				if !ok {
					t.Fatalf("%s 悬停图片格后找不到 点击移除", tc.name)
				}
				checkPoint(t, tt, r.X+r.W/2, r.Y+r.H/2, ui.CursorPointer, tc.name+" 图片悬停动作文字")
				// 四主题密度都清空到无文件，空态拖放区与「+」格仍整块 pointer。
				textFiles = nil
				picFiles = nil
				tt.Frame()
				ei, ok := tt.Access(defaultHint)
				if !ok {
					t.Fatalf("%s 清空后找不到文本拖放区", tc.name)
				}
				checkRect(t, tt, ei.Bounds, ui.CursorPointer, tc.name+" 清空后文本拖放区整块")
				ea, ok := tt.Access("上传图片")
				if !ok {
					t.Fatalf("%s 清空后找不到 上传图片", tc.name)
				}
				checkRect(t, tt, ea.Bounds, ui.CursorPointer, tc.name+" 清空后图片上传格整块")
				if _, ok := tt.Access("移除 主题.txt"); ok {
					t.Fatalf("%s 清空后仍有 移除 主题.txt", tc.name)
				}
				if _, ok := tt.Access("移除 图.png"); ok {
					t.Fatalf("%s 清空后仍有 移除 图.png", tc.name)
				}
			})
		}
	})
}
