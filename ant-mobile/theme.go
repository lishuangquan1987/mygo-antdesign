package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Apply 把 MobileToken 转为 ui.Theme 并设为窗口主题：窗口根背景与之后构建的
// 控件全部生效，同时安装 antd-mobile 外观的 Toast 视口（与 ui.ToastViewport /
// ant.Apply 的 message 视口互斥，一个窗口只能有一个 Toast 视口）。另一个副作用：
// 按窗口幂等安装一个空的 ui.Overlay 作为 DialogAlert / ModalShow 等命令式 API 的
// 窗口级宿主（不调用 Apply 时首次命令式调用也会惰性安装；见 docs/design/16 §4.4）。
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
	th := t.build()
	c.SetTheme(th)
	refreshDialogHostTheme(c)
	installToastViewport()
	// 窗口级 Dialog/Modal 命令式宿主：安装一次（空 Overlay）后
	// DialogAlert / ModalConfirm 等才能真正从事件回调里弹出。
	installDialogHost()
}

// Sub 返回一个局部主题容器：Children 内的控件用 t 构建，弹出层同样跟随；
// 从其中由输入触发的事件回调调用 DialogAlert / ModalShow 等命令式 API 时，
// 窗口级宿主也会捕获该局部主题（见 dialog.go dialogCallTheme）。捕获范围仅限
// Sub 内由输入（点击 / 键盘）同步触发的回调：在 c.After / goroutine 等异步回调
// 里调用的命令式 API 读到的是窗口主题，不是 Sub 的局部主题。与 Apply 一样，
// Sub 也会按窗口幂等安装命令式宿主（空 Overlay），即使这里只拿它做主题容器。
// 容器本身透明（不铺页面底色），需要底色时由调用方给。适合亮 / 暗并排预览：
//
//	antmobile.Sub(antmobile.Light()).Children(func() { /* 亮色列 */ })
//
// 局部主题请使用 Sub；直接套裸 ui.Themed 不会继承 FormItem / Form 的
// 构建作用域，也不受支持：窗口 SetTheme 后其内部 Form/FormItem 会跟随
// 窗口主题，而不是停在这层局部主题。
func Sub(t *MobileToken) ui.Element {
	// Sub 也可能是不调用 Apply 的应用的唯一入口：同样确保窗口级
	// Dialog/Modal 宿主存在（按窗口幂等）。
	installDialogHost()
	th := t.build()
	// Sub 换了新的 *ui.Theme 指针：继承外层 FormItem 的构建作用域，否则
	// ui.Show / ui.Dynamic 延迟重建的 Input 会在 Sub 这一步断链。即使外层
	// 没有 FormItem，也登记锚点让 Sub 内稍后的 FormItem 跟随这层局部主题。
	// Sub 也走受控 marker 复用路径，避免非活动窗口下 MyGo engine.dims 随
	// 每次动态重建的新主题指针持续累积。
	sc := inheritFormItemScope(th)
	el := formItemScopeThemedState(sc).Style(s.Background(s.Transparent))
	// ObserveInput 在目标元素（或子树）收到输入前的 capture 阶段运行，
	// 先于按钮 OnClick。把本地主题暂记在窗口上，随后同步调用
	// DialogAlert/ModalConfirm 时由 dialogCallTheme 捕获并用 ui.Themed
	// 包住弹窗，否则窗口级 host 层只会读到窗口主题。
	el.ObserveInput(func(ui.InputEvent) { noteDialogInputTheme(th) })
	return el
}
