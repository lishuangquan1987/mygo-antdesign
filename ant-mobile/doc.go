// Package antmobile 是 MyGo（github.com/egoist/mygo）原生 UI 的
// Ant Design Mobile 风格移动端控件库，与桌面 ant 包并列共存、互不依赖。
//
//	import antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
//
//	antmobile.Apply(antmobile.Light(antmobile.WithPrimary(...))) // 主题
//	antmobile.Button("主要按钮", antmobile.ButtonColor(antmobile.ColorPrimary), ...)
//
// 设计规范对齐 antd-mobile v5.43.0（文档基线见 docs/design/16-mobile.md）：
// 视觉与交互按 375–390px 手机宽度、13px 主字号设计，亮 / 暗 2 套主题
// （antd-mobile 的深色模式官方标注为实验性）。本包在 MyGo 的 ui 与 ui/mobile
// 之上做「外观与交互」的一层：一套 Token（MobileToken → ui.Theme）驱动全部控件；
// 只复用 ui/mobile 的手势 / 滚轮 / 分页能力，不使用它的 Cupertino / Material 外观。
//
// 约定（在 ant 包 1.0 公约基础上补充，见 docs/design/16 §4）：
//   - 依赖方向：本包不导入 ant，ant 也不导入本包；两套主题不可混用。
//   - 必要状态（*ui.Signal[T] / *ui.Set[K]、label、columns）走位置参数，最多 3 个；
//     可选外观 / 行为走 Option；回调一律走 Option（ButtonOnClick、PopupOnClose）。
//   - nil 契约：选项为 nil 时一律跳过；状态信号不可为 nil，传 nil 会在构建时
//     panic（与 MyGo 原生一致）。
//   - 样式铁律：颜色只读 ui.Current().Theme() 与本包 MobileToken（经 tokenOf
//     取回），间距只用 t.Space / t.Rem（antd-mobile 规范中固定的组件级像素
//     基准集中登记在 cssbase.go）；字号走 FontSize(k)，圆角走 RadiusS/M/L。
//     违规由 go run ./internal/check 在 CI 中报错。
//   - 可见文案走 antmobile.Locale，默认 zh-Hans，SetLocale 整体替换。
//   - 命令式静态方法映射为包级函数：Toast(...)、DialogAlert(...)、DialogConfirm(...)
//     等，宿主视口由 Apply 安装（与 ui.ToastViewport 互斥）；同时保留受控组件
//     形态（Dialog(open, ...)）。
//   - ConfigProvider 映射为 Apply / Sub / SetLocale / SetDefaultConfig，不提供
//     读取函数；组件级配置走 Option。
//   - 稳定性：本包随 v2 模块发布；v2.0.0 正式发布前可调整签名，之后遵循与 ant
//     相同的语义化版本冻结公约。导出面由 api/ant-mobile.txt 基线守卫。
//
// 全部控件都有可运行示例（samples/mobile/，Gallery 移动端展示区）、单元测试与
// 亮 / 暗截图基线（samples/testdata/golden/mobile/，2 组合、不含紧凑密度）。
package antmobile
