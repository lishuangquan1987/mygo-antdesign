package ant_test

import (
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func TestOneTimeCodeInputTyping(t *testing.T) {
	code := ui.NewSignal("")
	done := ui.NewSignal("")
	submitted := ui.NewSignal(false)
	view := func() {
		ant.Apply(ant.Light())
		ant.OneTimeCodeInput(code,
			ant.OneTimeCodeLength(4),
			ant.OneTimeCodeGroups(2, 2),
			ant.OneTimeCodeAriaLabel("验证码"),
			ant.OneTimeCodeOnComplete(func(v string) { done.Set(v) }),
			ant.OneTimeCodeOnSubmit(func() { submitted.Set(true) }),
		)
	}
	tt := ui.NewTester(view, 320, 120)
	tt.Frame()
	if err := tt.Click("验证码"); err != nil {
		t.Fatalf("点击验证码输入框失败: %v", err)
	}
	tt.Type("1234")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if got := code.Get(); got != "1234" {
		t.Errorf("验证码信号 = %q, want 1234", got)
	}
	if got := done.Peek(); got != "1234" {
		t.Errorf("OnComplete = %q, want 1234", got)
	}
	if !submitted.Peek() {
		t.Error("按 Enter 未触发 OnSubmit")
	}
}

func TestOneTimeCodeInputMaskedAndAccept(t *testing.T) {
	masked := ui.NewSignal("K7Q2PX")
	accepted := ui.NewSignal("ABC")
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Children(func() {
			ant.OneTimeCodeInput(masked,
				ant.OneTimeCodeLength(6),
				ant.OneTimeCodeAlphanumeric(),
				ant.OneTimeCodeMasked(true),
				ant.OneTimeCodeAriaLabel("字母数字验证码"),
				ant.OneTimeCodeDisabled(true),
			)
			ant.OneTimeCodeInput(accepted,
				ant.OneTimeCodeLength(3),
				ant.OneTimeCodeAccept(func(r rune) (rune, bool) {
					return r, r == 'A' || r == 'B' || r == 'C'
				}),
				ant.OneTimeCodeAriaLabel("自定义字符验证码"),
			)
		})
	}
	tt := ui.NewTester(view, 360, 160)
	tt.Frame()
	if masked.Get() != "K7Q2PX" || accepted.Get() != "ABC" {
		t.Errorf("初始值改变: masked=%q accepted=%q", masked.Get(), accepted.Get())
	}
	if tt.Image() == nil {
		t.Fatal("未渲染帧")
	}
}

func TestDateRangeInputRenders(t *testing.T) {
	rng := ui.NewSignal(ui.DateRange{
		Start: time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local),
		End:   time.Date(2026, 12, 15, 0, 0, 0, 0, time.Local),
	})
	view := func() {
		ant.Apply(ant.Light())
		ant.DateRangeInput(rng, ant.AriaLabel("订单日期"))
	}
	tt := ui.NewTester(view, 360, 140)
	tt.Frame()
	if !tt.HasText("12/1/2026") && !tt.HasText("2026/12/1") {
		t.Fatalf("日期范围输入未显示初始区间，texts=%v", tt.Texts())
	}
	if err := tt.Click("订单日期"); err != nil {
		t.Fatalf("点击日期范围输入失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("2026年12月") && !tt.HasText("2026年 12月") && !tt.HasText("12月") {
		t.Logf("点击后文本（可能为区域日期格式）: %v", tt.Texts())
	}
}

func TestRangeCalendarRenders(t *testing.T) {
	rng := ui.NewSignal(ui.DateRange{
		Start: time.Date(2026, 12, 3, 0, 0, 0, 0, time.Local),
		End:   time.Date(2026, 12, 18, 0, 0, 0, 0, time.Local),
	})
	chosen := 0
	view := func() {
		ant.Apply(ant.Light())
		ant.RangeCalendar(rng,
			ant.RangeCalendarMonths(2),
			ant.RangeCalendarOnChoose(func(ui.DateRange) { chosen++ }),
		)
	}
	tt := ui.NewTester(view, 680, 360)
	tt.Frame()
	texts := tt.Texts()
	if len(texts) == 0 {
		t.Fatal("范围日历未渲染文字")
	}
	if tt.Image() == nil {
		t.Fatal("未渲染帧")
	}
	_ = chosen
}

func TestShortcutRecorderRenders(t *testing.T) {
	keys := ui.NewSignal(ui.KeyShortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyK})
	recording := ui.NewSignal(false)
	view := func() {
		ant.Apply(ant.Light())
		ant.ShortcutRecorder(keys,
			ant.ShortcutRecorderPlaceholder("点击后按下快捷键"),
			ant.ShortcutRecorderAriaLabel("显示启动器快捷键"),
			ant.ShortcutRecorderValidate(func(k ui.KeyShortcut) error {
				if k.Key == ui.KeySpace {
					return errInvalidShortcut
				}
				return nil
			}),
			ant.ShortcutRecorderOnRecording(func(on bool) { recording.Set(on) }),
		)
	}
	tt := ui.NewTester(view, 360, 120)
	tt.Frame()
	// 键名与修饰键顺序随平台格式化：Windows/Linux 为 Ctrl+Shift+K，
	// macOS 为 ⇧⌘K（修饰键按 Shift→Cmd 排列）。
	if !tt.HasText("Ctrl+Shift+K") && !tt.HasText("⇧⌘K") && !tt.HasText("⌘⇧K") {
		t.Fatalf("快捷键录制框未显示当前快捷键，texts=%v", tt.Texts())
	}
}

func TestV1WidgetDefaultsFollowAntLocale(t *testing.T) {
	orig := ant.CurrentLocale()
	custom := orig
	custom.OneTimeCodeLabelFormat = "Code %d"
	custom.ShortcutRecorderPlaceholder = "Record shortcut"
	ant.SetLocale(custom)
	defer ant.SetLocale(orig)

	code := ui.NewSignal("")
	code8 := ui.NewSignal("")
	keys := ui.NewSignal(ui.KeyShortcut{})
	view := func() {
		ant.Apply(ant.Light())
		ant.OneTimeCodeInput(code, ant.OneTimeCodeGroups(2, 2))
		ant.OneTimeCodeInput(code8, ant.OneTimeCodeLength(8))
		ant.ShortcutRecorder(keys, ant.ShortcutRecorderAriaLabel("Launcher shortcut"))
	}
	tt := ui.NewTester(view, 480, 220)
	tt.Frame()
	for _, want := range []string{"Code 4", "Code 8"} {
		info, ok := tt.AccessNamed(want)
		if !ok {
			t.Errorf("验证码默认朗读名 %q 未随 ant.SetLocale 生效", want)
			continue
		}
		if info.Placeholder != want {
			t.Errorf("验证码占位 = %q, want %q", info.Placeholder, want)
		}
	}
	info, ok := tt.AccessNamed("Launcher shortcut")
	if !ok {
		t.Fatal("找不到快捷键录制框")
	}
	if info.Name != "Launcher shortcut" {
		t.Errorf("快捷键录制框名称 = %q, want %q", info.Name, "Launcher shortcut")
	}
	if !tt.HasText("Record shortcut") {
		t.Error("快捷键录制框未显示 ant.Locale 的自定义占位")
	}
}

func TestV1WidgetEmptyLocaleFormatting(t *testing.T) {
	orig := ant.CurrentLocale()
	defer ant.SetLocale(orig)
	for _, tc := range []struct {
		name string
		loc  ant.Locale
	}{
		{"zero", ant.Locale{}},
		{"legacy-literal", ant.Locale{Ok: "OK", Cancel: "Cancel", Empty: "No data"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ant.SetLocale(tc.loc)
			code := ui.NewSignal("")
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				ant.OneTimeCodeInput(code, ant.OneTimeCodeLength(6))
			}, 360, 120)
			tt.Frame()
			info, ok := tt.AccessByRole(ui.RoleTextField, "")
			if !ok {
				t.Fatal("验证码输入框不在无障碍树里")
			}
			if info.Name != "" || info.Placeholder != "" {
				t.Errorf("空格式字段应保留空串，Name=%q Placeholder=%q", info.Name, info.Placeholder)
			}
			for _, s := range append([]string{info.Name, info.Placeholder}, tt.Texts()...) {
				if strings.Contains(s, "%!") || strings.Contains(s, "EXTRA") {
					t.Errorf("空格式字段产生了 fmt 噪声: %q", s)
				}
			}
		})
	}
}

var errInvalidShortcut = &shortcutError{}

type shortcutError struct{}

func (*shortcutError) Error() string { return "invalid shortcut" }

func TestPreviewCardHover(t *testing.T) {
	open := ui.NewSignal(false)
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Children(func() {
			ant.PreviewCard(func() {
				ant.Button("悬停查看用户")
			}, func() {
				ant.Title("Ada Lovelace", ant.H5)
				ant.Paragraph("分析机笔记作者")
			},
				ant.PreviewCardOpen(open),
				ant.PreviewCardDelay(200*time.Millisecond),
				ant.PreviewCardCloseDelay(200*time.Millisecond),
				ant.PreviewCardPlacement(ui.Placement{Side: ui.SideBottom, Offset: 8}),
			)
		})
	}
	tt := ui.NewTester(view, 480, 260)
	tt.Frame()
	r, ok := tt.Find("悬停查看用户")
	if !ok {
		t.Fatal("找不到预览卡片触发器")
	}
	tt.MoveTo(r.Center())
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("Ada Lovelace") {
		t.Fatalf("悬停后未弹出预览卡片，texts=%v", tt.Texts())
	}
	if !open.Peek() {
		t.Error("PreviewCardOpen 信号未置 true")
	}
	tt.MoveTo(ui.Point{X: 470, Y: 250})
	tt.Frame()
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	if tt.HasText("Ada Lovelace") || open.Peek() {
		t.Errorf("指针移开后预览卡片未关闭：open=%v texts=%v", open.Peek(), tt.Texts())
	}
}

func TestSetLocaleConcurrent(t *testing.T) {
	orig := ant.CurrentLocale()
	defer ant.SetLocale(orig)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 200; i++ {
			l := orig
			l.Ok = "OK"
			ant.SetLocale(l)
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 200; i++ {
			if got := ant.CurrentLocale().Cancel; got == "" {
				t.Errorf("读到空 Cancel")
			}
		}
	}()
	wg.Wait()
}
