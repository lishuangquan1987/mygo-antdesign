package tutorial_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// goBlock 匹配教程正文里的 ```go 围栏代码块；「v1.x 对照」小节的旧写法用
// ```go-v1 围栏，不在这里编译（v1.x 依赖 MyGo v0.11.1，与 v2 的 MyGo 1.x 不兼容）。
var goBlock = regexp.MustCompile("(?s)```go\n(.*?)```")

// tutorials 参与编译校验的教程文件（01 桌面入门、02 移动端）。
var tutorials = []string{"01-getting-started.md", "02-mobile.md"}

// TestCodeBlocksCompile 把教程里每个 go 代码块放进独立的临时 module 编译，
// 用 replace 指向本仓库，保证教程代码不过期。
func TestCodeBlocksCompile(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	for _, doc := range tutorials {
		src, err := os.ReadFile(doc)
		if err != nil {
			t.Fatal(err)
		}
		blocks := goBlock.FindAllStringSubmatch(string(src), -1)
		if len(blocks) == 0 {
			t.Fatalf("%s 没有 go 代码块", doc)
		}
		for i, b := range blocks {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(b[1]), 0o644); err != nil {
				t.Fatal(err)
			}
			mod := "module tutorial\n\ngo 1.27\n\nrequire github.com/lishuangquan1987/mygo-antdesign/v2 v2.0.0\n\nreplace github.com/lishuangquan1987/mygo-antdesign/v2 => " + root + "\n"
			if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(mod), 0o644); err != nil {
				t.Fatal(err)
			}
			run := func(args ...string) {
				cmd := exec.Command("go", args...)
				cmd.Dir = dir
				cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod")
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("%s 第 %d 个代码块 `%s` 失败:\n%s", doc, i+1, strings.Join(args, " "), out)
				}
			}
			run("mod", "tidy")
			run("build", "-o", "app", ".")
		}
	}
}
