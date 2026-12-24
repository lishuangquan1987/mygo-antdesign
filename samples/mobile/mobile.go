// Package mobiledemo 收集 ant-mobile 控件的示例分组（docs/design/16 §8）。
// 独立于桌面示例的注册清单：gallery-mobile 经 alldemos.RegisterMobile()
// 加载（该函数委托本包的 RegisterMobile，另提供 MobileDemos 给工具），桌面
// 统计守卫（105 页 / 365 片段）不受影响。
package mobiledemo

import (
	sample "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
)

// mobileDemos 返回移动端示例分组（顺序即 Gallery 移动端侧栏顺序）。
func mobileDemos() []sample.WidgetDemo {
	demos := []sample.WidgetDemo{
		buttonDemo(), feedbackDemo(), inputDemo(), displayDemo(),
		navDemo(), selectDemo(), miscDemo(),
		// 补充控件示例（AutoCenter / Divider / Grid / … / VirtualInput）。
		layoutExtraDemo(), navExtraDemo(), displayExtraDemo(),
		inputExtraDemo(), feedbackExtraDemo(), otherExtraDemo(), extensionDemo(),
	}
	// 官方组件页补充示例（按 antd-mobile 官网分类）。
	return append(demos, officialDemos()...)
}

// MobileDemos 是 mobileDemos 的导出形态（alldemos.Mobile 调用）。
func MobileDemos() []sample.WidgetDemo { return mobileDemos() }

// RegisterMobile 把移动端示例分组注册进 sample 注册表（Gallery 启动时调用）。
func RegisterMobile() {
	for _, d := range mobileDemos() {
		sample.Register(d)
	}
}
