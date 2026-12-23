package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckMygoVersionDetectsDrift(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.MkdirAll(filepath.Join(".github", "workflows"), 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/x\n\ngo 1.27.3\n\nrequire github.com/egoist/mygo v1.0.0\n")
	write("Makefile", "MYGO_VERSION := v1.0.0\n")
	write(filepath.Join(".github", "workflows", "ci.yml"), "run: go run github.com/egoist/mygo/cmd/mygo@v1.0.0 vet .\n")
	if got := checkMygoVersion(); len(got) != 0 {
		t.Fatalf("版本一致时不应报错，实际: %v", got)
	}

	// 某个 workflow 漏改：应报出该文件。
	write(filepath.Join(".github", "workflows", "ci.yml"), "run: go run github.com/egoist/mygo/cmd/mygo@v0.11.1 vet .\n")
	got := checkMygoVersion()
	if len(got) != 1 || !strings.Contains(got[0], "ci.yml") || !strings.Contains(got[0], "v0.11.1") {
		t.Fatalf("未检测到 workflow 版本漂移: %v", got)
	}

	// Makefile 漏改：同样报出。
	write(filepath.Join(".github", "workflows", "ci.yml"), "run: go run github.com/egoist/mygo/cmd/mygo@v1.0.0 vet .\n")
	write("Makefile", "MYGO_VERSION := v0.11.1\n")
	got = checkMygoVersion()
	if len(got) != 1 || !strings.Contains(got[0], "Makefile") {
		t.Fatalf("未检测到 Makefile 版本漂移: %v", got)
	}
}

func TestCheckGoVersionPin(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.MkdirAll(filepath.Join(".github", "workflows"), 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ci := "strategy:\n  matrix:\n    go: [\"1.27.3\", \"stable\"]\n    if: matrix.go == '1.27.3'\n"

	write("go.mod", "module example.com/x\n\ngo 1.27.3\n")
	write(filepath.Join(".github", "workflows", "ci.yml"), ci)
	if got := checkGoVersionPin(); len(got) != 0 {
		t.Fatalf("go 1.27.3 固定版本不应报错，实际: %v", got)
	}

	write("go.mod", "module example.com/x\n\ngo 1.27.5\n")
	if got := checkGoVersionPin(); len(got) != 1 || !strings.Contains(got[0], "go.mod") {
		t.Fatalf("未拦截 go.mod 抬高版本: %v", got)
	}

	write("go.mod", "module example.com/x\n\ngo 1.27.3\n")
	write(filepath.Join(".github", "workflows", "ci.yml"), strings.ReplaceAll(ci, "1.27.3", "1.27.5"))
	got := checkGoVersionPin()
	if len(got) != 2 {
		t.Fatalf("应同时拦截 CI 矩阵与 matrix.go 条件抬高: %v", got)
	}
}
