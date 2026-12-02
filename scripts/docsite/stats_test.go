package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	sample "github.com/lishuangquan1987/mygo-antdesign/samples"
)

// TestDocsStatsUpToDate 守卫文档里手写的统计数字（控件页数 / 示例片段数 /
// 截图基线张数）。这些数字散落在 README 与 docs/07，新增示例后很容易忘记
// 更新；这里用真实注册表比对，漂移时直接指出该改哪一处。
func TestDocsStatsUpToDate(t *testing.T) {
	// 单独运行本测试时注册表是空的（generate() 未跑），按 docsite 的顺序补注册。
	if len(sample.All()) == 0 {
		for _, d := range allDemos() {
			sample.Register(d)
		}
	}

	pages := len(sample.Pages())
	snippets := 0
	for _, d := range sample.All() {
		snippets += len(d.Samples)
	}
	shots := countPNG(t, filepath.Join("..", "..", "samples", "golden", "controls"))

	read := func(path string) string {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	firstNumber := func(text, pattern string) (int, bool) {
		m := regexp.MustCompile(pattern).FindStringSubmatch(text)
		if m == nil {
			return 0, false
		}
		n, err := strconv.Atoi(m[1])
		return n, err == nil
	}

	readme := read(filepath.Join("..", "..", "README.md"))
	docs07 := read(filepath.Join("..", "..", "docs", "07-samples-gallery.md"))

	cases := []struct {
		doc, pattern, what string
		want               int
	}{
		{"README.md", `(\d+) 张逐示例截图基线`, "逐示例截图基线", shots},
		{"README.md", `(\d+) 个控件页`, "控件页", pages},
		{"README.md", `(\d+) 个片段聚合`, "示例片段", snippets},
		{"docs/07-samples-gallery.md", `(\d+) 个片段聚合`, "示例片段", snippets},
		{"docs/07-samples-gallery.md", `(\d+) 张逐示例基线`, "逐示例截图基线", shots},
	}
	for _, c := range cases {
		text := docs07
		if c.doc == "README.md" {
			text = readme
		}
		got, ok := firstNumber(text, c.pattern)
		if !ok {
			t.Errorf("%s 里找不到「%s」的统计数字（模式 %s），请检查措辞是否改动", c.doc, c.what, c.pattern)
			continue
		}
		if got != c.want {
			t.Errorf("%s 的%s为 %d，实际是 %d：请更新文档", c.doc, c.what, got, c.want)
		}
	}
}

func countPNG(t *testing.T, dir string) int {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".png") {
			n++
		}
	}
	return n
}
