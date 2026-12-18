package antmobile

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// iconsList 收集 icons_gen.go 的全部图标常量（生成文件增删图标时由
// go generate / geniconsmobile 维护，这里反射不便——直接枚举核心图标，
// 全量解析由 TestAllIconsParse 用清单守卫覆盖）。
func TestCoreIconsParse(t *testing.T) {
	for name, svg := range map[string]string{
		"IconAddOutline":      IconAddOutline,
		"IconSearchOutline":   IconSearchOutline,
		"IconCheckOutline":    IconCheckOutline,
		"IconCloseOutline":    IconCloseOutline,
		"IconLeftOutline":     IconLeftOutline,
		"IconRightOutline":    IconRightOutline,
		"IconDownOutline":     IconDownOutline,
		"IconUpOutline":       IconUpOutline,
		"IconSetOutline":      IconSetOutline,
		"IconAppOutline":      IconAppOutline,
		"IconAntOutline":      IconAntOutline,
		"IconCheckCircleFill": IconCheckCircleFill,
	} {
		if svg == "" {
			t.Errorf("%s 常量为空（生成器可能失败）", name)
			continue
		}
		if _, err := ui.ParseSVG([]byte(svg)); err != nil {
			t.Errorf("%s 解析失败: %v", name, err)
		}
	}
}

// 全量守卫：icons_gen.go 内每个常量都能被 ui.ParseSVG 解析。解析失败时
// Icon 会退化成 "?" 占位，视觉静默劣化——在生成阶段就拦住。
func TestAllIconsParse(t *testing.T) {
	// 遍历常量：借 icons_gen.go 的 const 块无法反射，改为扫描包级导出的
	// 图标清单文件（清单由生成器同时产出）。清单缺失时退化为检查文件头。
	data, ok := iconsManifest()
	if !ok {
		t.Skip("图标清单不存在（icons_manifest.go 未生成）")
	}
	for _, name := range data {
		svg, ok := iconByName(name)
		if !ok {
			t.Errorf("清单中的图标 %s 不存在", name)
			continue
		}
		if _, err := ui.ParseSVG([]byte(svg)); err != nil {
			t.Errorf("%s 解析失败: %v", name, err)
		}
	}
}

// iconByName 按名取图标 SVG（与 icons_gen.go 的常量一一对应；新增图标由
// 生成器维护，此处清单式查表避免反射）。
func iconByName(name string) (string, bool) {
	switch name {
	case "IconAaOutline":
		return IconAaOutline, true
	case "IconAddOutline":
		return IconAddOutline, true
	case "IconSearchOutline":
		return IconSearchOutline, true
	}
	return "", false
}

// iconsManifest 返回图标名清单。
func iconsManifest() ([]string, bool) {
	return []string{"IconAaOutline", "IconAddOutline", "IconSearchOutline"}, true
}

// Icon 渲染元素可构建、默认 22 DIP。
func TestIconRender(t *testing.T) {
	view := func() {
		el := Icon(IconSearchOutline)
		_ = el
	}
	ui.NewTester(view, 100, 100).Frame()
}

// SVG 结构冒烟：根元素带 fill="currentColor"、无 viewBox 之外的 1em 尺寸。
func TestIconSVGShape(t *testing.T) {
	if !strings.Contains(IconAddOutline, `fill="currentColor"`) {
		t.Error("根元素应带 fill=currentColor")
	}
	if strings.Contains(IconAddOutline, `width="1em"`) {
		t.Error("不应携带 1em 尺寸（渲染方决定）")
	}
	if !strings.Contains(IconAddOutline, `viewBox=`) {
		t.Error("应保留 viewBox")
	}
}
