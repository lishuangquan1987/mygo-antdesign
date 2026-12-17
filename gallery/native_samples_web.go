//go:build js && wasm

package main

// registerNativeSamples 在 Web/WASM 预览中不注册 native 示例：它们依赖系统
// 对话框、托盘等桌面能力，wasm 无法运行（同时把预览 wasm 缩小约 24%）。
// 这些控件的示例代码与截图仍在静态控件文档页中可查。
func registerNativeSamples() {}
