//go:generate go run ../scripts/genfacade -root .. -out ../ant/ant.go

// Package ant 提供 Ant Design 风格的 MyGo 原生 UI 控件（目录名 widgets，
// 包名 ant）。**推荐使用者只导入统一入口包
// "github.com/lishuangquan1987/mygo-antdesign/ant"**（控件、主题、缺口控件、
// 图标都在那里）；本包是它的实现层，直接导入时需起别名：
// ant "github.com/lishuangquan1987/mygo-antdesign/widgets"。
//
// 本包在 MyGo 的 Theme / Base 之上做「外观与交互」的一层：一套 Token 驱动全部控件，
// 支持运行时切换亮/暗、品牌色与标准/紧凑双密度。统一入口包里主题与控件同处
// 一个包：
//
//	ant.Apply(c, ant.Light(ant.WithPrimary(ui.Hex("#1677ff"))))
//	ant.Button(c, "主要按钮", ant.Primary(), ant.OnClick(func() { ... }))
//
// 约定：
//   - 必要状态（&value、label、columns）走位置参数，可选外观/行为走 Option
//     （Primary()、OnClick()、Disabled()…），与 antd 的 props 一一对应。
//   - 样式铁律：颜色只读 c.Theme()（或 internal 的集中映射），间距只用
//     t.Space / t.Rem；违规由 go run ./internal/check 在 CI 中报错。
//   - 同类型控件按 MyGo 命名；antd 有而 MyGo 没有的控件在 extra 包。
//
// 全部控件都有可运行示例（samples/，Gallery 中展示）、单元测试与截图基线；
// 在线预览与静态文档：https://lishuangquan1987.github.io/mygo-antdesign/
package ant
