//go:build !js || !wasm

package main

import (
	samples "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/native"
)

// registerNativeSamples 注册依赖系统对话框 / 托盘等桌面能力的原生示例。
func registerNativeSamples() {
	samples.Register(native.Demo())
}
