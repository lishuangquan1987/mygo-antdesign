package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Apply 把 MobileToken 转为 ui.Theme 并设为窗口主题：窗口根背景与之后构建的
// 控件全部生效，同时安装 antd-mobile 外观的 Toast 视口（与 ui.ToastViewport /
// ant.Apply 的 message 视口互斥，一个窗口只能有一个 Toast 视口）。
//
// MyGo 1.0 的视图只执行一次，在构建根视图时调用一次即可；运行时切换主题需要
// 让根视图重建（监听主题信号后递增 revision 用 ui.DynamicOn 重建根），仅再次
// 调用 Apply 不会重算已构建控件在构建期按 Token 算好的度量与派生色。
//
//	antmobile.Apply(antmobile.Light(antmobile.WithPrimary(...)))
//
// 不自动跟随系统亮暗 / 强调色（与 ant 的 ADR 0002 一致）；需要时由应用监听
// 并重建。
func Apply(t *MobileToken) {
	c := ui.Current()
	c.SetTheme(t.build())
	installToastViewport()
}

// Sub 返回一个局部主题容器：Children 内的控件用 t 构建，弹出层同样跟随；
// 容器本身透明（不铺页面底色），需要底色时由调用方给。适合亮 / 暗并排预览：
//
//	antmobile.Sub(antmobile.Light()).Children(func() { /* 亮色列 */ })
func Sub(t *MobileToken) ui.Element {
	return ui.Themed(t.build()).Style(s.Background(s.Transparent))
}
