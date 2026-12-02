// Package extra 提供 Ant Design 有而 MyGo 原语没有的缺口控件
// （基于 ui.Tree / ui.ButtonBase / ui.Row / ui.Overlay 等底座组合，
// 见 docs/03）。
//
// 样式铁律与 widgets 一致：颜色只读 c.Theme()，间距只用 t.Space / t.Rem。
//
// 复杂缺口控件统一放在本包（包名 extra），依赖 widgets 的 Token 与基础控件；
// 示例见 samples/extrademo，文档见 docs/design/03-gap-widgets.md。
package extra
