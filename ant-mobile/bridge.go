package antmobile

import (
	"runtime"
	"sync"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MobileToken → ui.Theme 桥接（docs/design/16 §5.1）：Accent=Primary，
// 语义色与度量对齐 antd-mobile 的全局变量。ui.Theme 没有 10 档字号与
// Weak / Light / Box 等字段，完整 MobileToken 按 *ui.Theme 指针注册，
// 控件构建期经 tokenOf 取回；Apply / Sub 都走同一机制。
//
// 注册表只在 Apply / Sub（或 Sub 的 build）时写入；键为 ui.Theme 的弱引用，
// 主题被回收后其条目在下次 register 时清理，不随重建主题次数无限增长。

var (
	tokenMu   sync.RWMutex
	tokenOfTh = map[weak.Pointer[ui.Theme]]*MobileToken{}
)

// register 记录主题指针 → MobileToken。
func register(th *ui.Theme, t *MobileToken) {
	if th == nil {
		return
	}
	key := weak.Make(th)
	tokenMu.Lock()
	for k := range tokenOfTh {
		if k.Value() == nil {
			delete(tokenOfTh, k)
		}
	}
	tokenOfTh[key] = t
	tokenMu.Unlock()
}

// tokenOf 返回当前上下文主题对应的 MobileToken；未注册（应用没走 Apply / Sub，
// 或在纯 ui 主题下嵌用 antmobile 控件）时由 ui.Theme 合成 MobileToken，使控件
// 跟随该 ui.Theme 的亮暗与语义色。只有 ui.Theme 也为 nil 时才返回 nil。
func tokenOf(c *ui.Context) *MobileToken {
	// 主题指针按「应用重建根视图」的约定一次性读取（与 ant 同；见 ui.Untrack）。
	th := ui.Untrack(c.Theme)
	if th == nil {
		return nil
	}
	tokenMu.RLock()
	t := tokenOfTh[weak.Make(th)]
	tokenMu.RUnlock()
	if t == nil {
		// FormItem 的 marker 主题不写 tokenOfTh（避免动态重建留下弱表项），
		// 其继承的 MobileToken 随作用域状态保存。
		if st := formItemScopeForTheme(th); st != nil && st.tok != nil {
			return st.tok
		}
		return tokenForTheme(th)
	}
	return t
}

// tokenForTheme derives a MobileToken from an arbitrary MyGo theme. It is the
// fallback for embedding antmobile controls under a plain ui.Theme (or a themed
// subtree that was not built through Apply / Sub): the semantic colors and
// measurements follow that theme instead of a hard-coded light palette.
func tokenForTheme(th *ui.Theme) *MobileToken {
	if th == nil {
		return nil
	}
	fs := th.FontSize
	if fs <= 0 {
		fs = 13
	}
	sp := th.Spacing
	if sp <= 0 {
		sp = 4
	}
	// Radius 0 is a legal square-corner theme: keep it instead of replacing
	// it with a default. RadiusS/L scale proportionally (0 stays 0).
	radius := th.Radius
	bg := th.Surface
	if bg == (s.Color{}) {
		bg = th.Background
	}
	fill := th.SurfaceHover
	if fill == (s.Color{}) {
		fill = bg
	}
	textLight := th.AccentText
	if textLight == (s.Color{}) {
		textLight = pureWhite
	}
	scale := fs / 13
	rscale := radius / 8
	return &MobileToken{
		Primary:        th.Accent,
		Success:        th.Success,
		Warning:        th.Warning,
		Danger:         th.Danger,
		Yellow:         th.Warning,
		Orange:         th.Warning,
		Wathet:         th.Selection,
		Text:           th.Text,
		TextSecondary:  th.TextMuted,
		Weak:           th.TextMuted,
		Light:          th.Border,
		Border:         th.Border,
		Background:     bg,
		Box:            fill,
		FillContent:    fill,
		TextLightSolid: textLight,
		TextDarkSolid:  th.Inverse,
		Highlight:      th.Danger,
		FontSize1:      9 * scale,
		FontSize2:      10 * scale,
		FontSize3:      11 * scale,
		FontSize4:      12 * scale,
		FontSize5:      13 * scale,
		FontSize6:      14 * scale,
		FontSize7:      15 * scale,
		FontSize8:      16 * scale,
		FontSize9:      17 * scale,
		FontSize10:     18 * scale,
		FontSizeMain:   fs,
		RadiusS:        4 * rscale,
		RadiusM:        radius,
		RadiusL:        12 * rscale,
		Font:           th.Font,
		Spacing:        sp,
		isDark:         th.Dark,
		noFocusRing:    th.Focus == s.Transparent,
	}
}

// themeOf 返回当前上下文的 ui.Theme（按约定一次性读取，与 ant 的
// `ui.Untrack(c.Theme)` 写法一致；主题切换由应用重建根视图生效）。
func themeOf(c *ui.Context) *ui.Theme {
	return ui.Untrack(c.Theme)
}

// toTheme 把 MobileToken 映射为 ui.Theme。accent 相关色阶由 WithAccent 派生，
// 保证 hover / pressed / 焦点环与品牌色成套；antd-mobile 没有独立的 hover
// 色变量（交互态用透明度叠加），这里用 MyGo 派生即可。
func (t *MobileToken) toTheme() *ui.Theme {
	base := ui.LightTheme()
	if t.isDark {
		base = ui.DarkTheme()
	}
	th := *base

	th.Accent = t.Primary
	th.Danger = t.Danger
	th.Warning = t.Warning
	th.Success = t.Success
	th.Text = t.Text
	th.TextMuted = t.TextSecondary
	// antd-mobile 的反色文字是 TextLightSolid / TextDarkSolid：亮色主题下
	// 深底（toast / tooltip）配浅色文字，暗色主题下相反。
	if t.isDark {
		th.Inverse = t.TextLightSolid
		th.InverseText = t.TextDarkSolid
	} else {
		th.Inverse = t.TextDarkSolid
		th.InverseText = t.TextLightSolid
	}
	// Background 在 MyGo 里是浮层面板底；antd-mobile 的弹层（Popup / Dialog）
	// 用 Background（白），页面灰底是 Box（--adm-color-box）。MyGo 语义里
	// Background 同时是窗口底与容器底——移动端页面直接以 Background 铺底，
	// 灰底场景（List 分组背景）由控件用 Box 自绘。
	th.Background = t.Background
	th.Surface = t.Background
	th.Border = t.Border

	// 度量：antd-mobile 主字号 13px、圆角以 M 档为全局基准（按钮 4px 等组件级
	// 圆角走各控件的 RadiusS/M/L）。
	th.Radius = t.RadiusM
	th.FontSize = t.FontSizeMain
	th.Spacing = t.Spacing
	// Windows 默认字族缺中文字形时回退宋体，与 ant 包同一处理。
	if t.Font != "" {
		th.Font = t.Font
	} else if runtime.GOOS == "windows" {
		th.Font = "Microsoft YaHei"
	}

	out := th.WithAccent(t.Primary)
	if t.noFocusRing {
		out.Focus = s.Transparent
	}
	return out
}

// build 生成 ui.Theme 并登记 Token 查找。
func (t *MobileToken) build() *ui.Theme {
	th := t.toTheme()
	register(th, t)
	return th
}
