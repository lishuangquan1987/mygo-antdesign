//go:build js && wasm

package alldemos

import sample "github.com/lishuangquan1987/mygo-antdesign/v2/samples"

// All 在 Web/WASM 构建中不包含 native 示例：它们依赖系统对话框、托盘等
// 桌面能力，wasm 无法运行；示例代码与截图仍保留在静态控件文档页中。
func All() []sample.WidgetDemo { return Common() }
