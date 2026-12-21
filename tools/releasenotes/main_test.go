package main

import "testing"

func TestSectionForBracketedAndUnbracketedHeadings(t *testing.T) {
	data := []byte("## [Unreleased]\n\n" +
		"## [0.5.4] - 2026-12-02\n- 方括号修复 A\n\n" +
		"## [0.5.40] - 2026-12-01\n- 不应误吞 A\n\n" +
		"## 0.5.3 - 2026-11-30\n- 无方括号修复 B\n\n" +
		"### 子标题\n- 仍在正文内\n\n" +
		"## 0.5.2\n- 无尾文 C\n\n" +
		"## 0.5.20\n- 不应误吞 B\n")

	tests := []struct {
		version string
		want    string
	}{
		{"0.5.4", "- 方括号修复 A\n\n"},
		{"0.5.3", "- 无方括号修复 B\n\n### 子标题\n- 仍在正文内\n\n"},
		{"0.5.2", "- 无尾文 C\n\n"},
		{"0.5.40", "- 不应误吞 A\n\n"},
		{"0.5.20", "- 不应误吞 B\n"},
		{"9.9.9", ""},
	}
	for _, tt := range tests {
		t.Run(tt.version, func(t *testing.T) {
			got := sectionFor(data, tt.version)
			if tt.want == "" {
				if got != nil {
					t.Fatalf("未找到的版本应返回 nil，实际 %q", got)
				}
				return
			}
			if string(got) != tt.want {
				t.Errorf("sectionFor(%s) =\n%q\n期望\n%q", tt.version, got, tt.want)
			}
		})
	}
}
