//go:build !js || !wasm

package alldemos

import (
	sample "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/native"
)

// All 返回桌面构建注册的全部分组：通用分组后追加 native 示例。
func All() []sample.WidgetDemo {
	return append(Common(), native.Demo())
}
