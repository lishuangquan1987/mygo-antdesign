package ant_test

import (
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// motionDiffRect counts changed pixels between two frames inside r.
func motionDiffRect(a, b *image.RGBA, r image.Rectangle) int {
	r = r.Intersect(a.Bounds()).Intersect(b.Bounds())
	n := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			ar, ag, ab, _ := a.At(x, y).RGBA()
			br, bg, bb, _ := b.At(x, y).RGBA()
			if ar != br || ag != bg || ab != bb {
				n++
			}
		}
	}
	return n
}

// TestUIUXMotionPopoverEnterExit: antd Popover 是 zoom-big（200ms，入场
// EaseOutCirc / 退场 EaseInOutCirc）。打开要有中间帧、200ms 左右 settled；
// 关闭必须走退场（MyGo 1.0 的 Exit + 浮层 ghost layer），不能瞬时消失。
func TestUIUXMotionPopoverEnterExit(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Popover(func() {
				ant.Button("详情")
			}, open, func() { ant.Paragraph("气泡内容") })
		})
	}, 420, 300)
	tt.Frame()
	tt.Frame()
	closed := uiuxCopy(tt.Image())

	open.Set(true)
	tt.Frame()
	t.Logf("open t=0 animating=%v requested=%v", tt.Animating(), tt.FrameRequested())
	entered0 := uiuxCopy(tt.Image())
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	t.Logf("open t=80 animating=%v requested=%v", tt.Animating(), tt.FrameRequested())
	enteredMid := uiuxCopy(tt.Image())
	if !tt.Animating() {
		t.Fatal("Popover 打开 80ms 后已静止（入场动画未播放或过短）")
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	t.Logf("open t=280 animating=%v requested=%v", tt.Animating(), tt.FrameRequested())
	enteredEnd := uiuxCopy(tt.Image())
	if uiuxDiff(entered0, enteredMid) == 0 {
		t.Error("Popover 入场 t=0 与 80ms 帧相同（无中间帧）")
	}
	if uiuxDiff(enteredMid, enteredEnd) == 0 {
		t.Error("Popover 入场 80ms 与结束帧相同（动画未在 200ms 内到位）")
	}

	open.Set(false)
	tt.Frame()
	t.Logf("close t=0 animating=%v requested=%v", tt.Animating(), tt.FrameRequested())
	if !tt.Animating() {
		t.Fatal("Popover 关闭未开始退场动画（MyGo Exit 未生效）")
	}
	exit0 := uiuxCopy(tt.Image())
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	t.Logf("close t=80 animating=%v requested=%v", tt.Animating(), tt.FrameRequested())
	exitMid := uiuxCopy(tt.Image())
	if uiuxDiff(exit0, exitMid) == 0 {
		t.Error("Popover 退场 t=0 与 80ms 帧相同（无退场中间帧）")
	}
	tt.Advance(220 * time.Millisecond)
	tt.Frame()
	t.Logf("close t=300 animating=%v requested=%v", tt.Animating(), tt.FrameRequested())
	exitEnd := uiuxCopy(tt.Image())
	if uiuxDiff(exitEnd, closed) != 0 {
		t.Errorf("Popover 退场 300ms 后画面仍有 %d 个像素与关闭前不同", uiuxDiff(exitEnd, closed))
	}
	tt.Close()
}

// TestUIUXMotionModalEnterExit: Modal 遮罩 200ms linear；面板入场 300ms
// EaseOutCirc、退场 200ms EaseInOutCirc（scale 0.2→1）。探针先记录行为，
// 便于确认原语（DialogBase/Exit）在 Tester 中可观察。
func TestUIUXMotionModalEnterExit(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Background(s.RGB(255, 0, 0)), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ant.Modal(open, "动效标题", func() { ant.Paragraph("动效正文") })
		})
	}, 640, 420)
	tt.Frame()
	tt.Frame()
	base := uiuxCopy(tt.Image())

	open.Set(true)
	tt.Frame()
	t.Logf("modal open t=0 animating=%v requested=%v", tt.Animating(), tt.FrameRequested())
	if !tt.Animating() {
		t.Fatal("Modal 打开后未开始入场动画")
	}
	img0 := uiuxCopy(tt.Image())
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	t.Logf("modal open t=100 animating=%v requested=%v", tt.Animating(), tt.FrameRequested())
	img100 := uiuxCopy(tt.Image())
	if !tt.Animating() {
		t.Error("Modal 入场 100ms 后已静止（面板入场应 300ms）")
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	t.Logf("modal open settled check animating=%v requested=%v", tt.Animating(), tt.FrameRequested())
	imgEnd := uiuxCopy(tt.Image())
	if tt.Animating() {
		t.Error("Modal 入场超过 300ms 仍在动画")
	}
	if uiuxDiff(img0, img100) == 0 || uiuxDiff(img100, imgEnd) == 0 {
		t.Error("Modal 入场缺少可观察的中间帧")
	}

	open.Set(false)
	tt.Frame()
	t.Logf("modal close t=0 animating=%v requested=%v", tt.Animating(), tt.FrameRequested())
	if !tt.Animating() {
		t.Fatal("Modal 关闭未开始退场动画")
	}
	exit0 := uiuxCopy(tt.Image())
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	t.Logf("modal close t=100 animating=%v requested=%v", tt.Animating(), tt.FrameRequested())
	exit100 := uiuxCopy(tt.Image())
	if uiuxDiff(exit0, exit100) == 0 {
		t.Error("Modal 退场缺少中间帧")
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	t.Logf("modal close settled check animating=%v requested=%v", tt.Animating(), tt.FrameRequested())
	exitEnd := uiuxCopy(tt.Image())
	if tt.Animating() {
		t.Error("Modal 退场超过 200ms 仍在动画")
	}
	if uiuxDiff(exitEnd, base) != 0 {
		t.Errorf("Modal 退场结束后画面仍有 %d 个像素与打开前不同", uiuxDiff(exitEnd, base))
	}
	tt.Close()
}

// TestUIUXMotionDrawerSlide: antd Drawer 遮罩 300ms fade，面板 300ms 从右侧
// 滑入且 opacity 0.7→1（不是 0→1）；退场同样滑出并回到 opacity 0.7。中间帧
// 里右侧面板区域应尚未变成最终纯白，遮罩也未到最终深度。
func TestUIUXMotionDrawerSlide(t *testing.T) {
	open := ui.NewSignal(false)
	const w, h = 720, 400
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Background(s.RGB(255, 0, 0)), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ant.Drawer(open, "动效抽屉", func() { ant.Paragraph("抽屉内容") })
		})
	}, w, h)
	tt.Frame()
	tt.Frame()
	base := uiuxCopy(tt.Image())

	open.Set(true)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("Drawer 打开后未开始入场动画")
	}
	tt.Advance(150 * time.Millisecond)
	tt.Frame()
	if !tt.Animating() {
		t.Error("Drawer 入场 150ms 后已静止（应 300ms）")
	}
	mid := uiuxCopy(tt.Image())
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if tt.Animating() {
		t.Error("Drawer 入场 400ms 后仍在动画（应 300ms 内结束）")
	}
	end := uiuxCopy(tt.Image())
	// x=700,y=200 在抽屉最终区域（面板宽 378，窗口宽 720）；150ms 时面板已
	// 滑入右缘，但 opacity 仍从 0.7 过渡，因此颜色尚未到最终纯白。
	px, py := 700, 200
	if got := uiuxPx(end, float32(px), float32(py)); got != 0xffffff {
		t.Fatalf("Drawer 最终面板像素 = %06x，want ffffff", got)
	}
	if got := uiuxPx(mid, float32(px), float32(py)); got == 0xffffff {
		t.Error("Drawer 150ms 中间帧面板已是纯白（panel opacity 0.7→1 或滑入过渡未生效）")
	}
	// 遮罩：最终应比页面底色（纯红）更暗；中间帧尚未到最终深度。
	if uiuxPx(end, 30, 30) == uiuxPx(base, 30, 30) {
		t.Error("Drawer 最终未覆盖遮罩（左侧像素与关闭前相同）")
	}
	if uiuxPx(mid, 30, 30) == uiuxPx(end, 30, 30) {
		t.Error("Drawer 遮罩 150ms 已到最终深度（遮罩应 300ms 过渡）")
	}

	open.Set(false)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("Drawer 关闭未开始退场动画")
	}
	tt.Advance(150 * time.Millisecond)
	tt.Frame()
	if !tt.Animating() {
		t.Error("Drawer 退场 150ms 后已静止（应 300ms）")
	}
	exitMid := uiuxCopy(tt.Image())
	if uiuxDiff(exitMid, end) == 0 {
		t.Error("Drawer 退场缺少中间帧")
	}
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if tt.Animating() {
		t.Error("Drawer 退场 400ms 后仍在动画（应 300ms 内结束）")
	}
	if got := uiuxDiff(tt.Image(), base); got != 0 {
		t.Errorf("Drawer 退场结束后画面仍有 %d 个像素与打开前不同", got)
	}
	tt.Close()
}

// TestUIUXMotionCollapseArrow: antd Collapse 的箭头始终是 RightOutlined，展开时
// rotate 90°、transform 300ms；内容高度 200ms。展开 220ms 后内容已到位，但箭头
// 仍在旋转（300ms）→ 头部左侧箭头区域应与最终帧不同；settled 后完全一致。
func TestUIUXMotionCollapseArrow(t *testing.T) {
	for _, tc := range []struct {
		name string
		view func(open *ui.Signal[bool]) func()
	}{
		{"collapse", func(open *ui.Signal[bool]) func() {
			return func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Children(func() {
					ant.Collapse([]ant.CollapseItem{
						{Header: "基础设置", Content: func() { ant.Paragraph("基础内容") }},
						{Header: "高级设置", Content: func() { ant.Paragraph("高级内容") }},
					})
				})
			}
		}},
		{"collapsible", func(open *ui.Signal[bool]) func() {
			return func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Children(func() {
					ant.Collapsible("基础设置", func() { ant.Paragraph("基础内容") }, ant.CollapsibleOpen(open))
				})
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			tt := ui.NewTester(tc.view(open), 520, 320)
			tt.Frame()
			tt.Frame()
			text, ok := tt.Find("基础设置")
			if !ok {
				t.Fatal("未找到折叠头部文字")
			}
			// 箭头位于文字左侧：header 左内边距 16 + 图标 12 + gap 8；取图标附近的
			// 小块区域（避开文字与内容高度变化）。
			rect := image.Rect(int(text.X)-22, int(text.Y)-4, int(text.X)-6, int(text.Y+text.H)+4)
			initial := uiuxCopy(tt.Image())
			t.Logf("%s before click animating=%v requested=%v", tc.name, tt.Animating(), tt.FrameRequested())

			if tc.name == "collapse" {
				if err := tt.Click("基础设置"); err != nil {
					t.Fatalf("点击折叠头部失败: %v", err)
				}
			} else {
				open.Set(true)
			}
			tt.Frame()
			tt.Advance(220 * time.Millisecond)
			tt.Frame()
			mid := uiuxCopy(tt.Image())
			if tt.Animating() == false {
				t.Error("展开 220ms 后已静止（箭头旋转应 300ms）")
			}
			// 等箭头旋转结束（300ms）。ant.Collapse 的头部在点击后另有既有
			// 状态动画，Animating 可能仍为 true；这里只按时间推进，按像素比较。
			t.Logf("%s after 220ms animating=%v requested=%v", tc.name, tt.Animating(), tt.FrameRequested())
			tt.Advance(400 * time.Millisecond)
			tt.Frame()
			finalFrame := uiuxCopy(tt.Image())
			t.Logf("%s after settle animating=%v requested=%v", tc.name, tt.Animating(), tt.FrameRequested())
			if motionDiffRect(mid, finalFrame, rect) == 0 {
				t.Error("展开 220ms 时箭头区域已与最终帧相同（箭头没有 300ms 旋转过渡）")
			}
			if motionDiffRect(initial, mid, rect) == 0 {
				t.Error("展开 220ms 时箭头区域仍与初始帧相同（箭头未开始旋转）")
			}
			if d := motionDiffRect(initial, finalFrame, rect); d == 0 {
				t.Error("展开完成后箭头区域与初始相同（未旋转到 90°）")
			}
			tt.Close()
		})
	}
}

// TestUIUXMotionUploadAddRemove: Upload 列表增删走 300ms 入场/退场（列表项
// opacity+height；picture-card size+opacity），不是硬切。先确认新增有中间帧，
// 移除期间旧项仍在退场、结束后与初始空列表画面一致。
func TestUIUXMotionUploadAddRemove(t *testing.T) {
	for _, tc := range []struct {
		name    string
		picture bool
	}{
		{"list", false},
		{"picture", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := ui.NewSignalFunc([]ant.UploadFile(nil), nil)
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
					if tc.picture {
						ant.Upload(files, ant.UploadPictureCard())
					} else {
						ant.Upload(files)
					}
				})
			}, 700, 420)
			tt.Frame()
			tt.Frame()
			empty := uiuxCopy(tt.Image())

			files.Set([]ant.UploadFile{{Name: "motion.txt", Path: "/tmp/motion.txt"}})
			tt.Frame()
			if !tt.Animating() {
				t.Fatal("新增文件未开始入场动画（ui.For 插入未触发 Enter）")
			}
			enter0 := uiuxCopy(tt.Image())
			tt.Advance(100 * time.Millisecond)
			tt.Frame()
			enterMid := uiuxCopy(tt.Image())
			if uiuxDiff(enter0, enterMid) == 0 {
				t.Error("Upload 新增缺少入场中间帧")
			}
			tt.Advance(300 * time.Millisecond)
			tt.Frame()
			enterEnd := uiuxCopy(tt.Image())
			if uiuxDiff(enterMid, enterEnd) == 0 {
				t.Error("Upload 入场 100ms 与结束帧相同（应 300ms 过渡）")
			}

			files.Set(nil)
			tt.Frame()
			if !tt.Animating() {
				t.Fatal("移除文件未开始退场动画（ui.For 删除未触发 Exit）")
			}
			exit0 := uiuxCopy(tt.Image())
			tt.Advance(100 * time.Millisecond)
			tt.Frame()
			exitMid := uiuxCopy(tt.Image())
			if uiuxDiff(exit0, exitMid) == 0 {
				t.Error("Upload 移除缺少退场中间帧")
			}
			tt.Advance(300 * time.Millisecond)
			tt.Frame()
			if tt.HasText("motion.txt") {
				t.Error("Upload 退场结束后旧文件名仍显示")
			}
			if d := uiuxDiff(tt.Image(), empty); d != 0 {
				t.Errorf("Upload 退场结束后与空列表有 %d 个像素差异", d)
			}
			tt.Close()
		})
	}
}
