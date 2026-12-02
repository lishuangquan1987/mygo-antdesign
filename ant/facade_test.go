package ant_test

import (
	"bytes"
	"go/format"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestFacadeUpToDate 重新生成门面并与 ant/ant.go 比对：widgets 新增/删除导出符号后
// 忘记 go generate 时在 CI 直接失败（重新生成：在仓库根目录 `go generate ./widgets`）。
func TestFacadeUpToDate(t *testing.T) {
	cmd := exec.Command("go", "run", "./scripts/genfacade", "-out", "ant/ant.go.tmp")
	cmd.Dir = ".." // 在仓库根目录运行
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("genfacade 失败: %v\n%s", err, out)
	}
	defer func() { _ = os.Remove("../ant/ant.go.tmp") }()
	got, err := os.ReadFile("../ant/ant.go.tmp")
	if err != nil {
		t.Fatal(err)
	}
	formatted, err := format.Source(got)
	if err != nil {
		t.Fatalf("生成结果无法格式化: %v", err)
	}
	want, err := os.ReadFile("../ant/ant.go")
	if err != nil {
		t.Fatal(err)
	}
	wantFormatted, err := format.Source(want)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(formatted, wantFormatted) {
		path, _ := filepath.Abs("../ant/ant.go")
		t.Fatalf("ant/ant.go 与 widgets 导出符号不一致，请运行 `go generate ./widgets` 更新（%s）", path)
	}
}
