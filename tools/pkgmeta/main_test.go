package main

import (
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
	sums, err := readSums(writeSums(t, sampleSums))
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
	if _, err := readSums(writeSums(t, "abc *README.md\n")); err == nil {
		t.Fatal("没有归档时应报错")
	}
}

func TestRender(t *testing.T) {
	*flagBrew = filepath.Join("..", "..", "packaging", "homebrew", "mygo-ant-design-gallery.rb.tmpl")
	*flagScoop = filepath.Join("..", "..", "packaging", "scoop", "mygo-ant-design-gallery.json.tmpl")
	sums, err := readSums(writeSums(t, sampleSums))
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
	sums, err := readSums(writeSums(t, "3333 *mygo-ant-design-gallery-0.6.1-windows-amd64.zip\n"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := render("0.6.1", "https://example.com/repo", sums); err == nil {
		t.Fatal("缺少 darwin / linux 归档时应报错")
	}
}
