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
	c.SetTheme(t.build())
	// 轻提示视口：antd message 外观（与 MyGo 的默认视口互斥）。
	antToastViewport()
}

// Sub 返回一个局部主题容器：Children 内的控件用 t 构建，弹出层、菜单、
// Tooltip 同样跟随；容器之外的控件保持窗口主题。容器本身透明（不铺面板
// 底色），需要底色时由调用方给。适合亮/暗并排预览、独立主题面板等场景：
//
//	ant.Sub(ant.Light()).Children(func() { /* 亮色列 */ })
//	ant.Sub(ant.Dark()).Children(func() { /* 暗色列 */ })
func Sub(t *AntToken) ui.Element {
	// ui.Themed 默认带主题 Background（桥接后为容器白），放在页面灰底上会出现
	// 一条通栏白带；局部主题容器本身透明，需要面板底色时由调用方给。
	return ui.Themed(t.build()).Style(s.Background(s.Transparent))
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
