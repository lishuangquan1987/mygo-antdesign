package main

import (
	"os"
	"strings"
	"testing"
)

// TestQuickStartMatchesREADME 断言「快速开始」中 v2/ant 代码块与 README 逐字一致
// （README.md 英文为主、README.zh-CN.md 为中文补充，两处都必须与
// gallery/quickstart.go 同步，避免示例与文档漂移）。
func TestQuickStartMatchesREADME(t *testing.T) {
	cases := []struct {
		file, section string
	}{
		{"../README.md", "### v2/ant"},
		{"../README.zh-CN.md", "### v2/ant"},
	}
	for _, c := range cases {
		data, err := os.ReadFile(c.file)
		if err != nil {
			t.Fatalf("读取 %s 失败: %v", c.file, err)
		}
		s := string(data)
		i := strings.Index(s, c.section)
		if i < 0 {
			t.Fatalf("%s 缺少 %q 章节", c.file, c.section)
		}
		j := strings.Index(s[i:], "```go")
		if j < 0 {
			t.Fatalf("%s 的 %q 缺少 go 代码块", c.file, c.section)
		}
		j += i + len("```go")
		k := strings.Index(s[j:], "```")
		if k < 0 {
			t.Fatalf("%s 的 %q 代码块未闭合", c.file, c.section)
		}
		want := strings.Trim(s[j:j+k], "\n")
		if want == quickStartCode {
			continue
		}
		// 给出首个差异行，便于定位漂移。
		wl := strings.Split(want, "\n")
		gl := strings.Split(quickStartCode, "\n")
		for n := 0; n < len(wl) && n < len(gl); n++ {
			if wl[n] != gl[n] {
				t.Fatalf("%s 与 quickStartCode 不一致（第 %d 行）：\nREADME: %q\nGallery: %q", c.file, n+1, wl[n], gl[n])
			}
		}
		t.Fatalf("%s 与 quickStartCode 行数不一致：README %d 行，Gallery %d 行", c.file, len(wl), len(gl))
	}
}

// TestQuickStartTruncates 首页只展示前 14 行并给出「完整示例见 README」提示。
func TestQuickStartTruncates(t *testing.T) {
	out := truncateCode(quickStartCode, 14, "完整示例见 README 快速开始")
	if !strings.Contains(out, "完整示例见 README 快速开始") {
		t.Fatal("截断后缺少提示文字")
	}
	if n := len(strings.Split(out, "\n")); n > 16 {
		t.Fatalf("截断后 %d 行，超过 14 行 + 提示", n)
	}
}
