package main

import (
	s "github.com/egoist/mygo/style"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
)

// 应用级视觉常量：主题强调色（亮 / 暗分别给值，保证深色下仍够亮）与图标。
// 控件包（ant-mobile）继续遵守主题 Token 铁律；这里属于演示应用层。

func appToken(dark bool) *antmobile.MobileToken {
	if dark {
		return antmobile.Dark()
	}
	return antmobile.Light()
}

func accentColor(dark bool, key string) s.Color {
	if dark {
		switch key {
		case "blue":
			return s.Hex("#6aaeff")
		case "orange":
			return s.Hex("#ff9560")
		case "red":
			return s.Hex("#ff7080")
		case "green":
			return s.Hex("#4bd6a1")
		case "cyan":
			return s.Hex("#55cfe8")
		case "violet":
			return s.Hex("#b2a3ff")
		}
		return s.Hex("#6aaeff")
	}
	switch key {
	case "blue":
		return s.Hex("#1668e3")
	case "orange":
		return s.Hex("#e85d04")
	case "red":
		return s.Hex("#e5383b")
	case "green":
		return s.Hex("#008f5a")
	case "cyan":
		return s.Hex("#0a7c99")
	case "violet":
		return s.Hex("#6346e8")
	}
	return s.Hex("#1668e3")
}

// themeAccent 取主题强调色。
func themeAccent(dark bool, th Theme) s.Color { return accentColor(dark, th.ColorKey) }

// 水杯图标（ant-mobile 图标集没有水滴 / 杯子，使用应用内自绘 SVG）。
const iconWaterDrop = `<svg viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg"><path fill="currentColor" d="M12 2.4c-.3 0-.6.2-.8.5C8.6 6.8 5 12.1 5 15.6 5 19.4 8.1 22.5 12 22.5s7-3.1 7-6.9c0-3.5-3.6-8.8-6.2-12.7-.2-.3-.5-.5-.8-.5Zm0 3.4c1.6 2.3 5 6.8 5 9.8 0 2.8-2.2 4.9-5 4.9s-5-2.1-5-4.9c0-3 3.4-7.5 5-9.8Z"/></svg>`

// themeIcon 返回主题图标对应的 ant-mobile 内置 SVG 常量。
func themeIcon(th Theme) string {
	switch th.IconKey {
	case "edit":
		return antmobile.IconEditSOutline
	case "fire":
		return antmobile.IconFireFill
	case "run":
		return antmobile.IconPlayOutline
	case "book":
		return antmobile.IconFileOutline
	case "drop":
		return iconWaterDrop
	case "calm":
		return antmobile.IconSmileOutline
	}
	return antmobile.IconStarOutline
}
