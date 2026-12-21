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
