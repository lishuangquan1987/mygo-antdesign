package ant

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Apply 把 token 转为 ui.Theme 并设为窗口主题：窗口根背景与之后构建的控件
// 全部生效。MyGo 1.0 的视图只执行一次，在构建根视图时调用一次即可；运行时
// 切换主题需要让根视图重建（例如监听主题信号后递增 revision 用 ui.DynamicOn
// 重建根），仅再次调用 Apply 不会重算已构建控件在构建期按 token 算好的度量
// 与派生色。两点说明：窗口根背景是容器色（colorBgContainer），antd 的页面
// 灰底（colorBgLayout）不会自动铺设，需要时由应用自己用 tok.BgLayout 绘制；
// Apply 同时安装 antd 外观的轻提示视口（Message / Notify），不要再调用
// ui.ToastViewport：
//
//	ant.Apply(ant.Light(ant.WithPrimary(...)))
//	// ... 之后构建的控件全部拿到 antd 主题
//
// 默认不跟随桌面强调色与无障碍偏好；需要时创建 token 时传入
// WithFollowSystem()（例如 ant.Light(ant.WithFollowSystem())，见 ADR 0002）。
func Apply(t *AntToken) {
	c := ui.Current()
	th := t.build()
	c.SetTheme(th)
	// 轻提示视口：antd message 外观（与 MyGo 的默认视口互斥）。
	antToastViewport()
}

// Sub 返回一个局部主题容器：Children 内的控件用 t 构建，弹出层、菜单、
// Tooltip 同样跟随；容器之外的控件保持窗口主题。容器本身透明（不铺面板
// 底色），需要底色时由调用方给。适合亮/暗并排预览、独立主题面板等场景：
//
//	ant.Sub(ant.Light()).Children(func() { /* 亮色列 */ })
//	ant.Sub(ant.Dark()).Children(func() { /* 暗色列 */ })
//
// ant.Sub 会继承外侧 Form / CheckboxGroup / Sidebar 的构建作用域（例如
// FormItem 的布局 / 校验态、CheckboxGroup 的登记与 Disabled、Sidebar 的
// 选中信号与缩进），换主题不会切断它们。在 ant 控件的子树里需要局部主题
// 时请使用 Sub；直接套裸 ui.Themed（或别的换主题容器）不会经过这份继承，
// 之后 ui.Show / ui.Dynamic 延迟重建的子项会丢失 ant 上下文；裸 ui.Themed
// 也没有可追踪的局部主题来源，窗口 SetTheme 后其中 Form/Group/Sidebar
// 会回到窗口主题，只有 Sub 保持固定局部主题。
func Sub(t *AntToken) ui.Element {
	// ui.Themed 默认带主题 Background（桥接后为容器白），放在页面灰底上会出现
	// 一条通栏白带；局部主题容器本身透明，需要面板底色时由调用方给。
	th := t.build()
	// 新主题换了指针：继承外层 Form / CheckboxGroup / Sidebar 的构建作用域，
	// 否则子项会看不到外层上下文（见 control.go 的 buildScope）。
	// Sub 也走受控 marker 路径：marker 从复用池取，重复的 Dynamic 重建不会
	// 让 MyGo 的 engine.dims 按新主题指针持续累积。
	sc := inheritScopeTheme(th)
	return scopeThemed(sc).Style(s.Background(s.Transparent))
}

// build 把 token 转成 ui.Theme；followSystem 时叠加桌面偏好。
func (t *AntToken) build() *ui.Theme {
	c := ui.Current()
	th := t.toTheme()
	if t.followSystem {
		th = th.WithPreferences(ui.Untrack(c.Preferences))
	}
	return th
}
