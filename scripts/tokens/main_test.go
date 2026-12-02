package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// TestCommittedTokensUpToDate 仓库里的 tokens/ 必须与 theme 预设一致：
// 改了主题色或度量却忘记重跑脚本时，CI 在这里失败。
func TestCommittedTokensUpToDate(t *testing.T) {
	files, err := render()
	if err != nil {
		t.Fatal(err)
	}
	stale, err := staleFiles(filepath.Join("..", "..", "tokens"), files)
	if err != nil {
		t.Fatal(err)
	}
	if len(stale) > 0 {
		t.Fatalf("tokens/ 已过期（%v）：请运行 go run ./scripts/tokens -out tokens", stale)
	}
}

func TestRenderShape(t *testing.T) {
	files, err := render()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"light-standard.json", "dark-standard.json",
		"light-compact.json", "dark-compact.json",
		"tokens.css", "README.md",
	} {
		if _, ok := files[name]; !ok {
			t.Errorf("缺少输出文件 %s", name)
		}
	}

	var p jsonPreset
	if err := json.Unmarshal(files["dark-compact.json"], &p); err != nil {
		t.Fatalf("JSON 无法解析: %v", err)
	}
	if p.Name != "dark-compact" || p.Theme != "dark" || p.Density != "compact" {
		t.Errorf("元信息错误: %+v", p)
	}
	if got := p.Tokens["colorPrimary"]; got != "#1668dc" {
		t.Errorf("dark-compact colorPrimary = %q, want #1668dc", got)
	}
	if got := p.Tokens["fontSize"]; got != "13" {
		t.Errorf("compact fontSize = %q, want 13", got)
	}
}

// TestCheckMode 不写文件，只报告差异。
func TestCheckMode(t *testing.T) {
	dir := t.TempDir()
	if _, err := os.Stat(filepath.Join(dir, "tokens.css")); !os.IsNotExist(err) {
		t.Fatal("临时目录不应已有文件")
	}
	files, _ := render()
	stale, err := staleFiles(dir, files)
	if err != nil {
		t.Fatal(err)
	}
	if len(stale) != len(files) {
		t.Errorf("空目录应报告 %d 个缺失文件，实际 %d", len(files), len(stale))
	}
}
