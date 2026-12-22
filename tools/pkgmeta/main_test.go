package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sampleSums = `1111111111111111111111111111111111111111111111111111111111111111 *mygo-ant-design-gallery-0.6.1-linux-amd64.tar.gz
2222222222222222222222222222222222222222222222222222222222222222 *mygo-ant-design-gallery-0.6.1-linux-arm64.tar.gz
3333333333333333333333333333333333333333333333333333333333333333 *mygo-ant-design-gallery-0.6.1-windows-amd64.zip
4444444444444444444444444444444444444444444444444444444444444444 *mygo-ant-design-gallery-0.6.1-darwin-amd64.zip
5555555555555555555555555555555555555555555555555555555555555555 *mygo-ant-design-gallery-0.6.1-darwin-arm64.zip
`

func writeSums(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "SHA256SUMS")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestReadSums(t *testing.T) {
	sums, err := readSums(writeSums(t, sampleSums), "0.6.1")
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"linux-amd64", "linux-arm64", "windows-amd64", "darwin-amd64", "darwin-arm64"} {
		if sums[key] == "" {
			t.Errorf("缺少 %s", key)
		}
	}
}

func TestReadSumsRejectsUnknown(t *testing.T) {
	if _, err := readSums(writeSums(t, "abc *README.md\n"), "0.6.1"); err == nil {
		t.Fatal("没有归档时应报错")
	}
}

// sumsForVersion 生成指定版本 5 个平台归档的 SHA256SUMS 文本；hash 由
// fmt.Sprintf("%064x", seed+i) 生成，确保是 64 位十六进制且各平台互不相同。
func sumsForVersion(version string, seed int) string {
	archives := []struct{ goos, goarch, ext string }{
		{"linux", "amd64", "tar.gz"},
		{"linux", "arm64", "tar.gz"},
		{"darwin", "amd64", "zip"},
		{"darwin", "arm64", "zip"},
		{"windows", "amd64", "zip"},
	}
	var b strings.Builder
	for i, a := range archives {
		fmt.Fprintf(&b, "%064x *mygo-ant-design-gallery-%s-%s-%s.%s\n", seed+i, version, a.goos, a.goarch, a.ext)
	}
	return b.String()
}

// 多版本共存的 SHA256SUMS：只取 -version 对应条目，旧版本（此处 0.9.0 排在
// 0.10.0 之后，词法序上更靠后）不能覆盖新版本的摘要。
func TestReadSumsFiltersRequestedVersion(t *testing.T) {
	*flagBrew = filepath.Join("..", "..", "packaging", "homebrew", "mygo-ant-design-gallery.rb.tmpl")
	*flagScoop = filepath.Join("..", "..", "packaging", "scoop", "mygo-ant-design-gallery.json.tmpl")
	newSums := sumsForVersion("0.10.0", 0x100)
	oldSums := sumsForVersion("0.9.0", 0x200)
	sums, err := readSums(writeSums(t, oldSums+newSums), "0.10.0")
	if err != nil {
		t.Fatal(err)
	}
	for i, key := range []string{"linux-amd64", "linux-arm64", "darwin-amd64", "darwin-arm64", "windows-amd64"} {
		want := fmt.Sprintf("%064x", 0x100+i)
		if got := sums[key]; got != want {
			t.Errorf("sums[%s] = %s, want %s（不应取到旧版本摘要）", key, got, want)
		}
	}
	files, err := render("0.10.0", "https://example.com/repo", sums)
	if err != nil {
		t.Fatal(err)
	}
	formula := string(files["mygo-ant-design-gallery.rb"])
	if strings.Contains(formula, fmt.Sprintf("%064x", 0x200)) || strings.Contains(formula, fmt.Sprintf("%064x", 0x204)) {
		t.Error("formula 混入了 0.9.0 的 SHA256")
	}
	if !strings.Contains(formula, fmt.Sprintf("%064x", 0x100)) {
		t.Error("formula 缺少 0.10.0 的 SHA256")
	}
	if _, err := readSums(writeSums(t, sampleSums), "0.7.0"); err == nil {
		t.Error("SHA256SUMS 只有其它版本时应报错")
	}
}

func TestReadSumsValidatesHashShape(t *testing.T) {
	for _, bad := range []string{
		"abc",
		strings.Repeat("1", 63),
		strings.Repeat("1", 65),
		strings.Repeat("g", 64),
	} {
		body := bad + " *mygo-ant-design-gallery-0.6.1-linux-amd64.tar.gz\n"
		if _, err := readSums(writeSums(t, body), "0.6.1"); err == nil {
			t.Errorf("非法 SHA256 %q 应报错", bad)
		}
	}
}

func TestReadSumsRejectsDuplicateArchive(t *testing.T) {
	h1 := strings.Repeat("1", 64)
	h2 := strings.Repeat("2", 64)
	body := h1 + " *mygo-ant-design-gallery-0.6.1-linux-amd64.tar.gz\n" +
		h2 + " *mygo-ant-design-gallery-0.6.1-linux-amd64.zip\n"
	if _, err := readSums(writeSums(t, body), "0.6.1"); err == nil {
		t.Error("同一版本同一 os-arch 多个归档应报错，不能静默后者覆盖")
	}
}

func TestRender(t *testing.T) {
	*flagBrew = filepath.Join("..", "..", "packaging", "homebrew", "mygo-ant-design-gallery.rb.tmpl")
	*flagScoop = filepath.Join("..", "..", "packaging", "scoop", "mygo-ant-design-gallery.json.tmpl")
	sums, err := readSums(writeSums(t, sampleSums), "0.6.1")
	if err != nil {
		t.Fatal(err)
	}
	files, err := render("0.6.1", "https://example.com/repo", sums)
	if err != nil {
		t.Fatal(err)
	}
	rb := string(files["mygo-ant-design-gallery.rb"])
	for _, want := range []string{
		`class MygoAntDesignGallery < Formula`,
		`version "0.6.1"`,
		`sha256 "5555555555555555555555555555555555555555555555555555555555555555"`, // darwin-arm64
		`mygo-ant-design-gallery-0.6.1-linux-amd64.tar.gz`,
		`bin.install "mygo-ant-design-gallery"`,
	} {
		if !strings.Contains(rb, want) {
			t.Errorf("formula 缺少 %q", want)
		}
	}
	js := string(files["mygo-ant-design-gallery.json"])
	for _, want := range []string{
		`"version": "0.6.1"`,
		`"hash": "3333333333333333333333333333333333333333333333333333333333333333"`, // windows-amd64
		`"bin": "mygo-ant-design-gallery.exe"`,
		`"extract_dir": "mygo-ant-design-gallery-0.6.1-windows-amd64"`,
	} {
		if !strings.Contains(js, want) {
			t.Errorf("Scoop manifest 缺少 %q", want)
		}
	}
}

func TestRenderMissingArchive(t *testing.T) {
	*flagBrew = filepath.Join("..", "..", "packaging", "homebrew", "mygo-ant-design-gallery.rb.tmpl")
	*flagScoop = filepath.Join("..", "..", "packaging", "scoop", "mygo-ant-design-gallery.json.tmpl")
	// 只有 windows 归档：Homebrew formula 应报缺 darwin / linux。
	sums, err := readSums(writeSums(t, strings.Repeat("3", 64)+" *mygo-ant-design-gallery-0.6.1-windows-amd64.zip\n"), "0.6.1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := render("0.6.1", "https://example.com/repo", sums); err == nil {
		t.Fatal("缺少 darwin / linux 归档时应报错")
	}
}
