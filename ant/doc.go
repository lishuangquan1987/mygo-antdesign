// Package ant 是 MyGo（github.com/egoist/mygo）原生 UI 的 Ant Design 风格控件库，
// 也是整套库唯一的包：目录名与包名一致，一次 import 即可拿到控件、主题、缺口控件与图标。
//
//	import (
//	    s "github.com/egoist/mygo/style"
//	    "github.com/egoist/mygo/ui"
//	    "github.com/lishuangquan1987/mygo-antdesign/v2/ant"
//	)
//
//	ant.Apply(ant.Light(ant.WithPrimary(s.Hex("#1677ff")))) // 主题
//	ant.Button("主要按钮", ant.Primary(), ant.OnClick(func() { ... }))
//	ant.Tree(nodes, ant.TreeDefaultExpand())                // 缺口控件
//	ant.Icon(ant.Close, ant.IconColor(s.Hex("#1677ff")))    // 图标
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
//   - 必要状态（`*ui.Signal[T]` / `*ui.Set[K]`、label、columns）走位置参数，最多 3 个；可选外观/行为走 Option
//     （Primary()、OnClick(func() { ... })、Disabled(true)…），与 antd 的 props 一一对应。
//   - 同一语义的选项在所有输入类 / 选择类 / 按钮控件上同名可用（Size / Disabled /
//     Loading / OnChange / Placeholder / AllowClear / AriaLabel / Invalid 共用一个
//     ControlOption）；控件专属选项带控件前缀（ModalOkText / TextAreaRows / TableOnSort）。
//   - nil 契约：选项为 nil 时一律跳过；状态信号（*ui.Signal / *ui.Set）不可为 nil，
//     传 nil 会在构建时 panic（与 MyGo 原生一致）。
//   - 样式铁律：颜色只读 c.Theme()（或 variant.go 的集中映射），间距只用 t.Space / t.Rem；
//     违规由 go run ./internal/check 在 CI 中报错。
//   - 图标常量与控件同名时加 Icon 前缀（IconCalendar、IconUpload）；接收 *ui.SVG 的图标
//     构造函数名为 SVGIcon，Icon 留给最常用的 antd 内置图标。
//   - 事件选项名跟随 antd 的 prop 名：值切换用 XxxOnChange（Tabs / Steps / Collapse /
//     Carousel）、选中项用 XxxOnSelect（Anchor / Tree / ContextMenu）、点击用 OnClick /
//     XxxOnClick（Button / FloatButton / 面包屑项）、关闭用 XxxOnClose（Alert / Tag）。
//   - 数据驱动条目的字段也跟随 antd：标题按控件分别叫 Title（面包屑 / 步骤）、
//     Label（页签 / 菜单）、Header（折叠面板）；树 / 表格行的标识叫 Key，回调参数叫 id。
//   - 构造函数返回 ui.Element，但部分控件（PasswordInput / SearchInput / SelectMulti /
//     Cascader / TreeSelect / SwitchWithLabel 等）返回的是包裹容器：`.Style(...)`（如
//     `s.Width(s.Fill)`）作用于整体，Focus 等不会落到内部的输入框上。
//   - 枚举常量默认带类型前缀（StatusError / TriggerClick / TextKindDanger），例外是
//     SizeKind（Small / Middle / Large）、Density（Comfortable / Compact）与 TitleLevel
//     （H1–H5）；SizeKind / TextKind 的零值即默认档。
//   - 稳定性：自 v1.0 起导出 API 冻结，遵循语义化版本——只增不删，签名与语义不变；
//     确需废弃的符号以 Deprecated 注释标记并至少保留两个次版本。导出面由
//     api/ant.txt 基线与 apidiff 守卫（make api-check）。
//   - 已知瑕疵：`SizeKind` 等少量类型别名（如 `type SizeKind = internal.SizeKind`）
//     定义落在 internal 包再转发导出；v1.0 已冻结，保持现状不再挪动。
//
// 全部控件都有可运行示例（samples/，Gallery 中展示）、单元测试与截图基线；
// 在线预览与静态文档：https://lishuangquan1987.github.io/mygo-antdesign/
package ant
