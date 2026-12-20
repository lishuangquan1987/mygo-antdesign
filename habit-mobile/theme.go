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
		case "yellow":
			return s.Hex("#ffd166")
		case "pink":
			return s.Hex("#ff8ad1")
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
	case "yellow":
		return s.Hex("#b7791f")
	case "pink":
		return s.Hex("#c42b86")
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
	case "star":
		return antmobile.IconStarOutline
	case "heart":
		return antmobile.IconHeartOutline
	case "flag":
		return antmobile.IconFlagOutline
	case "camera":
		return antmobile.IconCameraOutline
	case "gift":
		return antmobile.IconGiftOutline
	case "sound":
		return antmobile.IconSoundOutline
	}
	return antmobile.IconStarOutline
}

// 自定义主题可选的图标与颜色（顺序即主题编辑器里的展示顺序）。
type themeIconChoice struct {
	Key   string
	Label string
}

var themeIconChoices = []themeIconChoice{
	{"edit", "学习"},
	{"fire", "热量"},
	{"run", "运动"},
	{"book", "阅读"},
	{"drop", "喝水"},
	{"calm", "冥想"},
	{"star", "星星"},
	{"heart", "心愿"},
	{"flag", "目标"},
	{"camera", "记录"},
	{"gift", "礼物"},
	{"sound", "音乐"},
}

type themeColorChoice struct {
	Key   string
	Label string
}

var themeColorChoices = []themeColorChoice{
	{"blue", "蓝色"},
	{"orange", "橙色"},
	{"red", "红色"},
	{"green", "绿色"},
	{"cyan", "青色"},
	{"violet", "紫色"},
	{"yellow", "金色"},
	{"pink", "粉色"},
}

func isThemeIconKey(key string) bool {
	for _, c := range themeIconChoices {
		if c.Key == key {
			return true
		}
	}
	return false
}

func isThemeColorKey(key string) bool {
	for _, c := range themeColorChoices {
		if c.Key == key {
			return true
		}
	}
	return false
}
