package widgets

import "github.com/lishuangquan1987/mygo-antdesign/internal"

// Locale 控件默认文案集合（antd ConfigProvider locale 的轻量等价物）。
// 字段含义见 internal.Locale。
type Locale = internal.Locale

// DefaultLocale 返回默认的简体中文文案副本，供局部修改后 SetLocale：
//
//	l := ant.DefaultLocale()
//	l.Ok, l.Cancel = "OK", "Cancel"
//	ant.SetLocale(l)
func DefaultLocale() Locale { return internal.DefaultLocale() }

// SetLocale 更换全局默认文案（进程级，UI 线程调用）。
func SetLocale(l Locale) { internal.SetLocale(l) }

// CurrentLocale 返回当前生效的文案副本。
func CurrentLocale() Locale { return internal.CurrentLocale() }
