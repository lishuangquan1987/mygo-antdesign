package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// goodIconJS 模拟 antd-mobile-icons 的 es 输出：根 svg 用 React.createElement，
// 带 width/height（应被剥）与 className/style/id（应被剥）及嵌套子元素。
const goodIconJS = `import * as React from "react";
function Demo(props) {
  return /*#__PURE__*/React.createElement("svg", {
    width: "1em",
    height: "1em",
    viewBox: "0 0 48 48",
    xmlns: "http://www.w3.org/2000/svg",
    xmlnsXlink: "http://www.w3.org/1999/xlink",
    className: ["antd-mobile-icon", props.className].filter(Boolean).join(" ")
  }, React.createElement("g", {
    id: "Demo-Demo",
    stroke: "none",
    strokeWidth: 1,
    fill: "none",
    fillRule: "evenodd"
  }, React.createElement("path", { d: "M1 1h2" })));
}
`

func TestRenderConvertsReactTreeToSVG(t *testing.T) {
	got, ok := render(goodIconJS)
	if !ok {
		t.Fatal("render 应识别 React.createElement(\"svg\") 树")
	}
	want := `<svg fill="currentColor" viewBox="0 0 48 48" xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink">` +
		`<g stroke="none" stroke-width="1" fill="none" fill-rule="evenodd"><path d="M1 1h2"/></g></svg>`
	if got != want {
		t.Errorf("render() =\n%s\n期望\n%s", got, want)
	}
}

func TestRenderRejectsSourcesWithoutSVGTree(t *testing.T) {
	for _, src := range []string{
		`React.createElement("div", null);`,
		`React.createElement("svg", { viewBox: "0 0 16 16" }`,
		``,
	} {
		if _, ok := render(src); ok {
			t.Errorf("不应把非法源码判为成功: %q", src)
		}
	}
}

func TestCamelKebab(t *testing.T) {
	tests := map[string]string{
		"strokeWidth":   "stroke-width",
		"fillRule":      "fill-rule",
		"xmlnsXlink":    "xmlns:xlink",
		"viewBox":       "viewBox",
		"clipPath":      "clip-path",
		"already-known": "already-known",
	}
	for in, want := range tests {
		if got := camelKebab(in); got != want {
			t.Errorf("camelKebab(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCollectIconsSortedAndDeterministic(t *testing.T) {
	dir := t.TempDir()
	writeSource(t, dir, "b.js", goodIconJS)
	writeSource(t, dir, "A.js", goodIconJS)
	writeSource(t, dir, "index.js", "export * from './A.js';\n")

	icons, err := collectIcons(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(icons) != 2 {
		t.Fatalf("应跳过 index.js 并收集 2 个图标，实际 %d: %+v", len(icons), icons)
	}
	if icons[0].name != "A" || icons[1].name != "b" {
		t.Errorf("应按名字排序，实际 [%s, %s]", icons[0].name, icons[1].name)
	}
	first := buildSource(icons)
	again, err := collectIcons(dir)
	if err != nil {
		t.Fatal(err)
	}
	if second := buildSource(again); first != second {
		t.Error("同输入连续两次生成的源码应完全一致")
	}
	if !strings.Contains(first, "IconA = `"+icons[0].svg+"`") {
		t.Errorf("buildSource 应输出 Icon<文件名> 常量，实际开头:\n%s", first[:min(len(first), 240)])
	}
}

func TestCollectIconsFailsOnParseError(t *testing.T) {
	dir := t.TempDir()
	writeSource(t, dir, "Good.js", goodIconJS)
	writeSource(t, dir, "Broken.js", "export default function Broken() { return null; }\n")

	if _, err := collectIcons(dir); err == nil {
		t.Fatal("有 .js 解析失败时 collectIcons 必须返回错误，不能静默跳过")
	} else if !strings.Contains(err.Error(), "Broken.js") {
		t.Errorf("错误应指出失败文件名，实际: %v", err)
	}
}

func TestCollectIconsRejectsEmptySet(t *testing.T) {
	dir := t.TempDir()
	writeSource(t, dir, "index.js", "export {};\n")
	if _, err := collectIcons(dir); err == nil {
		t.Fatal("目录里没有图标时应返回错误")
	}
}

func writeSource(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestRenderSkipsComplexPropsWithoutLeaking 验证 style={{...}}、数组与调用
// 值被整体消费，内部属性不会泄漏成当前元素的顶层属性；同时支持带引号属性名。
func TestRenderSkipsComplexPropsWithoutLeaking(t *testing.T) {
	src := `React.createElement("svg", {
		viewBox: "0 0 24 24",
		xmlns: "http://www.w3.org/2000/svg",
		style: { xmlns: "http://evil.invalid", viewBox: "0 0 1 1", strokeWidth: 9 },
		onClick: handler({ xmlns: "http://evil.invalid", fill: "red" }),
		className: ['antd-mobile-icon', props.className].filter(Boolean).join(' '),
		width: "1em",
		height: "1em"
	}, React.createElement("g", {
		"stroke-width": 2,
		'fill-rule': 'evenodd',
		"aria-label": "图标 A",
		"data-kind": 'x',
		fill: "red",
		style: { fill: "blue", display: 'none' },
		className: ['leak', 'nested'].join(' '),
		onMouseDown: fn({ fill: "green", viewBox: "0 0 2 2" })
	}, React.createElement("path", { d: "M1 1h2" })));
`
	got, ok := render(src)
	if !ok {
		t.Fatal("render 应成功解析带对象 / 数组 / 调用属性值的 React 树")
	}
	want := `<svg fill="currentColor" viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg">` +
		`<g stroke-width="2" fill-rule="evenodd" aria-label="图标 A" data-kind="x" fill="red">` +
		`<path d="M1 1h2"/></g></svg>`
	if got != want {
		t.Errorf("render() =\n%s\n期望\n%s", got, want)
	}
	for _, leaked := range []string{"evil.invalid", "blue", "green", "display", "stroke-width=\"9\"", "leak"} {
		if strings.Contains(got, leaked) {
			t.Errorf("输出泄漏了被跳过属性内部的值 %q: %s", leaked, got)
		}
	}
}

func TestRenderSupportsQuotedPropNamesAndSingleQuotedValues(t *testing.T) {
	src := `React.createElement("svg", { viewBox: "0 0 8 8" }, React.createElement("path", {
		"d": 'M0 0h8',
		"strokeWidth": 1.5,
		'stroke-linecap': 'round',
		"fillRule": "evenodd"
	}));`
	got, ok := render(src)
	if !ok {
		t.Fatal("render 应支持带引号属性名与单引号字符串值")
	}
	want := `<svg fill="currentColor" viewBox="0 0 8 8"><path d="M0 0h8" stroke-width="1.5" stroke-linecap="round" fill-rule="evenodd"/></svg>`
	if got != want {
		t.Errorf("render() =\n%s\n期望\n%s", got, want)
	}
}

// TestRenderObjectAssignRoot 覆盖 antd-mobile-icons 正式产物的根属性写法。
func TestRenderObjectAssignRoot(t *testing.T) {
	src := `import * as React from "react";
function Demo(props) {
  return React.createElement("svg", Object.assign({
    width: "1em",
    height: "1em",
    viewBox: "0 0 48 48",
    xmlns: "http://www.w3.org/2000/svg",
    xmlnsXlink: "http://www.w3.org/1999/xlink"
  }, props, {
    style: Object.assign({
      verticalAlign: '-0.125em'
    }, props.style),
    className: ['antd-mobile-icon', props.className].filter(Boolean).join(' ')
  }), React.createElement("g", {
    id: "Demo-Demo",
    stroke: "none",
    strokeWidth: 1,
    fill: "none",
    fillRule: "evenodd"
  }, React.createElement("path", {
    d: "M1 1h2"
  })));
}
`
	got, ok := render(src)
	if !ok {
		t.Fatal("render 应解析 Object.assign({...}, props, {...}) 根属性")
	}
	want := `<svg fill="currentColor" viewBox="0 0 48 48" xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink">` +
		`<g stroke="none" stroke-width="1" fill="none" fill-rule="evenodd"><path d="M1 1h2"/></g></svg>`
	if got != want {
		t.Errorf("render() =\n%s\n期望\n%s", got, want)
	}
}

func TestRenderRejectsUnconsumedTokens(t *testing.T) {
	tests := []struct {
		name string
		src  string
	}{
		{"对象内多余 token", `React.createElement("svg", { viewBox: "0 0 24 24" garbage }, null);`},
		{"字符串值后多余 token", `React.createElement("svg", { viewBox: "0 0 24 24" }, React.createElement("path", { d: "M1" junk }));`},
		{"对象结束后多余 token", `React.createElement("svg", { viewBox: "0 0 24 24" } trailing);`},
		{"嵌套对象未闭合", `React.createElement("svg", { style: { fill: "red" }, viewBox: "0 0 24 24" );`},
		{"缺少冒号", `React.createElement("svg", { viewBox "0 0 24 24" });`},
		{"字符串未闭合", `React.createElement("svg", { viewBox: "0 0 24 24 });`},
		{"子元素属性含多余 token", `React.createElement("svg", null, React.createElement("g", { stroke: "none" oops }));`},
		{"子节点字符串拼接", `React.createElement("svg", { viewBox: "0 0 24 24" }, React.createElement("text", null, "a" + "b"));`},
		{"属性值为纯数组", `React.createElement("svg", { viewBox: "0 0 24 24", points: [1, 2] });`},
		{"属性值为算术表达式", `React.createElement("svg", { viewBox: "0 0 24 24", strokeWidth: 2 * 3 });`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := render(tt.src); ok {
				t.Errorf("非法源码不应解析成功，render 返回 %q", got)
			}
			if _, err := renderStrict(tt.src); err == nil {
				t.Error("renderStrict 应返回具体错误")
			}
		})
	}
}

func TestCollectIconsReportsMalformedProps(t *testing.T) {
	dir := t.TempDir()
	writeSource(t, dir, "Bad.js", `React.createElement("svg", { style: { fill: "red" }, viewBox: "0 0 24 24" garbage });`)
	_, err := collectIcons(dir)
	if err == nil {
		t.Fatal("属性含未消费 token 时 collectIcons 必须返回错误，不能静默生成残缺图标")
	}
	if !strings.Contains(err.Error(), "Bad.js") {
		t.Errorf("错误应指出失败文件 Bad.js，实际: %v", err)
	}
}

func TestObjPropsStrictParsesQuotedNamesAndSkipsWithoutLeaking(t *testing.T) {
	props, err := objPropsStrict(`{
		"stroke-width": 2,
		'fill-rule': 'evenodd',
		style: { fill: "red", nested: { a: 1 } },
		className: ['a', 'b'].filter(Boolean).join(' '),
		onClick: fn({ x: 1, y: [2, 3] }),
		d: "M1 1h2"
	}`)
	if err != nil {
		t.Fatalf("合法对象解析失败: %v", err)
	}
	got := make([][2]string, 0, len(props))
	got = append(got, props...)
	want := [][2]string{{"stroke-width", "2"}, {"fill-rule", "evenodd"}, {"d", "M1 1h2"}}
	if len(got) != len(want) {
		t.Fatalf("解析结果 = %v，期望 %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("props[%d] = %v，期望 %v", i, got[i], want[i])
		}
	}
}

func TestRenderAcceptsSkippedStringConcatAndCallProps(t *testing.T) {
	src := `React.createElement("svg", { viewBox: "0 0 1 1" }, React.createElement("g", {
		className: "icon " + props.className,
		style: makeStyle({ fill: "red", nested: { a: 1 } }),
		d: "M0 0"
	}));`
	got, ok := render(src)
	if !ok {
		t.Fatal("render 应解析带字符串拼接 / 调用值的 skipped 属性")
	}
	want := `<svg fill="currentColor" viewBox="0 0 1 1"><g d="M0 0"/></svg>`
	if got != want {
		t.Errorf("render() =\n%s\n期望\n%s", got, want)
	}
}

// 非字符串属性值：静态值（数字 / 布尔）原样输出，运行期值（标识符 /
// null / undefined）跳过，不得把源码（props.fill、undefined）写进 SVG。
func TestObjPropsStrictHandlesStaticAndDynamicValues(t *testing.T) {
	props, err := objPropsStrict(`{
		d: "M0",
		strokeWidth: 2,
		strokeOpacity: .5,
		fillOpacity: -1.5e-1,
		focusable: false,
		fill: props.fill,
		opacity: undefined,
		strokeLinecap: null
	}`)
	if err != nil {
		t.Fatalf("合法对象解析失败: %v", err)
	}
	got := make([][2]string, 0, len(props))
	got = append(got, props...)
	want := [][2]string{
		{"d", "M0"}, {"stroke-width", "2"}, {"stroke-opacity", ".5"},
		{"fill-opacity", "-1.5e-1"}, {"focusable", "false"},
	}
	if len(got) != len(want) {
		t.Fatalf("解析结果 = %v，期望 %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("props[%d] = %v，期望 %v", i, got[i], want[i])
		}
	}
}

// 纯数组字面量与算术表达式无法静态还原成 SVG 属性文本，必须报错而不是
// 原样输出源码。
func TestObjPropsStrictRejectsUnresolvableValues(t *testing.T) {
	for _, src := range []string{
		`{ d: "M0", points: [1, 2] }`,
		`{ d: "M0", strokeWidth: 2 * 3 }`,
		`{ d: "M0", strokeWidth: 0x10 }`,
	} {
		if _, err := objPropsStrict(src); err == nil {
			t.Errorf("无法静态求值的属性值应报错: %s", src)
		}
	}
}
