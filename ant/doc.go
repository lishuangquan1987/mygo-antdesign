// Package ant 是 MyGo（github.com/egoist/mygo）原生 UI 的 Ant Design 风格控件库，
// 也是整套库唯一的包：目录名与包名一致，一次 import 即可拿到控件、主题、缺口控件与图标。
//
//	import (
//	    "github.com/egoist/mygo/ui"
//	    "github.com/lishuangquan1987/mygo-antdesign/ant"
//	)
//
//	ant.Apply(c, ant.Light(ant.WithPrimary(ui.Hex("#1677ff")))) // 主题
//	ant.Button(c, "主要按钮", ant.Primary(), ant.OnClick(func() { ... }))
//	ant.Tree(c, nodes, ant.TreeDefaultExpand())                 // 缺口控件
//	ant.Icon(c, ant.Close, ant.IconColor(t.Accent))         // 图标；t 为 c.Theme()
//
// 本包在 MyGo 的 Theme / Base 之上做「外观与交互」的一层：一套 Token（AntToken → ui.Theme）
// 驱动全部控件，支持运行时切换亮/暗、品牌色与标准/紧凑双密度。文件按职责分组：
//
//   - 主题与 Token：theme.go / token.go / preset.go / bridge.go / export.go
//   - 与 MyGo 原生控件一一对应的换肤实现：button.go / input.go / table.go / form.go …
//   - antd 有而 MyGo 没有的缺口控件：tree.go / upload.go / transfer.go / carousel.go …
//   - 图标：icon.go / icons_gen.go（由 tools/genicons 从 antd SVG 生成，勿手改）
//   - 状态样式与度量等包内 helper：variant.go 以及 internal/ 下的共享函数
//
// 约定：
//   - 必要状态（&value、label、columns）走位置参数，最多 3 个；可选外观/行为走 Option
//     （Primary()、OnClick()、Disabled()…），与 antd 的 props 一一对应。
//   - nil 契约：选项为 nil 时一律跳过；状态指针（&value / &open / &selected）不可为 nil，
//     传 nil 会在构建时 panic（与 MyGo 原生一致）。
//   - 样式铁律：颜色只读 c.Theme()（或 variant.go 的集中映射），间距只用 t.Space / t.Rem；
//     违规由 go run ./internal/check 在 CI 中报错。
//   - 图标常量与控件同名时加 Icon 前缀（IconCalendar、IconUpload）；接收 *ui.SVG 的图标
//     构造函数名为 SVGIcon，Icon 留给最常用的 antd 内置图标。
//
// 全部控件都有可运行示例（samples/，Gallery 中展示）、单元测试与截图基线；
// 在线预览与静态文档：https://lishuangquan1987.github.io/mygo-antdesign/
package ant
