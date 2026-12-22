package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// prepare 构造一个打包目录，返回其路径与输出目录。
func prepare(t *testing.T) (pkgDir, outDir string) {
	t.Helper()
	root := t.TempDir()
	pkgDir = filepath.Join(root, "mygo-ant-design-gallery-0.3.0-linux-amd64")
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkgDir, "mygo-ant-design-gallery"), []byte("binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkgDir, "RUN.txt"), []byte("run"), 0o644); err != nil {
		t.Fatal(err)
	}
	return pkgDir, root
}

func TestWriteZip(t *testing.T) {
	pkgDir, outDir := prepare(t)
	out := filepath.Join(outDir, "app.zip")
	if err := writeZip(pkgDir, out); err != nil {
		t.Fatal(err)
	}
	r, err := zip.OpenReader(out)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()
	want := map[string]bool{
		"mygo-ant-design-gallery-0.3.0-linux-amd64/mygo-ant-design-gallery": false,
		"mygo-ant-design-gallery-0.3.0-linux-amd64/RUN.txt":                 false,
	}
	for _, f := range r.File {
		if _, ok := want[f.Name]; ok {
			want[f.Name] = true
		}
	}
	for name, found := range want {
		if !found {
			t.Errorf("zip 缺少 %s", name)
		}
	}
}

func TestWriteTarGz(t *testing.T) {
	pkgDir, outDir := prepare(t)
	out := filepath.Join(outDir, "app.tar.gz")
	if err := writeTarGz(pkgDir, out); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = gz.Close() }()
	tr := tar.NewReader(gz)
	names := map[string]bool{}
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		names[hdr.Name] = true
	}
	for _, want := range []string{
		"mygo-ant-design-gallery-0.3.0-linux-amd64/mygo-ant-design-gallery",
		"mygo-ant-design-gallery-0.3.0-linux-amd64/RUN.txt",
	} {
		if !names[want] {
			t.Errorf("tar.gz 缺少 %s", want)
		}
	}
}

var errTestWrite = errors.New("injected write error")

// failAfterWriter 在写出 remaining 字节后返回错误，用于模拟底层写入失败。
type failAfterWriter struct{ remaining int }

func (w *failAfterWriter) Write(p []byte) (int, error) {
	if w.remaining <= 0 {
		return 0, errTestWrite
	}
	if len(p) > w.remaining {
		n := w.remaining
		w.remaining = 0
		return n, errTestWrite
	}
	w.remaining -= len(p)
	return len(p), nil
}

func TestWriteZipToPropagatesWriteErrors(t *testing.T) {
	pkgDir, _ := prepare(t)
	// 0 字节可写：CreateHeader/数据/Close 任一阶段的写入失败都必须返回。
	if err := writeZipTo(pkgDir, &failAfterWriter{}); err == nil {
		t.Fatal("writeZipTo 应传播底层写入错误")
	} else if !errors.Is(err, errTestWrite) {
		t.Errorf("错误应可 errors.Is(errTestWrite)，实际: %v", err)
	}
}

func TestWriteTarGzToPropagatesWriteErrors(t *testing.T) {
	pkgDir, _ := prepare(t)
	if err := writeTarGzTo(pkgDir, &failAfterWriter{}); err == nil {
		t.Fatal("writeTarGzTo 应传播底层写入错误（含 tar/gzip Close 的尾部写入）")
	} else if !errors.Is(err, errTestWrite) {
		t.Errorf("错误应可 errors.Is(errTestWrite)，实际: %v", err)
	}
}

func archiveNames(t *testing.T, path string) map[string]bool {
	t.Helper()
	names := map[string]bool{}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if filepath.Ext(path) == ".zip" {
		info, err := f.Stat()
		if err != nil {
			t.Fatal(err)
		}
		zr, err := zip.NewReader(f, info.Size())
		if err != nil {
			t.Fatal(err)
		}
		for _, zf := range zr.File {
			names[zf.Name] = true
		}
		return names
	}
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = gz.Close() }()
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return names
		}
		if err != nil {
			t.Fatal(err)
		}
		names[hdr.Name] = true
	}
}

func TestBuildPackageUsesFreshStagingAndCleansUp(t *testing.T) {
	for _, mode := range []string{"zip", "tar.gz"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			bin := filepath.Join(root, "gallery")
			if err := os.WriteFile(bin, []byte("binary-v1"), 0o755); err != nil {
				t.Fatal(err)
			}
			readme := filepath.Join(root, "README.md")
			if err := os.WriteFile(readme, []byte("readme v1"), 0o644); err != nil {
				t.Fatal(err)
			}
			license := filepath.Join(root, "LICENSE")
			if err := os.WriteFile(license, []byte("license v1"), 0o644); err != nil {
				t.Fatal(err)
			}
			outDir := filepath.Join(root, "dist")
			out := filepath.Join(outDir, "app-1.0.0-linux-amd64."+mode)
			spec := packageSpec{
				bin: bin, out: out, app: "app", version: "1.0.0", goos: "linux", goarch: "amd64",
				mode: mode, readme: readme, license: license,
			}
			if err := buildPackage(spec); err != nil {
				t.Fatalf("首次打包失败: %v", err)
			}
			prefix := "app-1.0.0-linux-amd64/"
			names := archiveNames(t, out)
			for _, want := range []string{prefix + "app", prefix + "README.md", prefix + "LICENSE", prefix + "RUN.txt"} {
				if !names[want] {
					t.Errorf("首次归档缺少 %s，实际: %v", want, names)
				}
			}

			// 删除 README 后重新打包同一路径：新归档不得残留上一次暂存的 README。
			if err := os.Remove(readme); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(bin, []byte("binary-v2"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := buildPackage(spec); err != nil {
				t.Fatalf("二次打包失败: %v", err)
			}
			names = archiveNames(t, out)
			if names[prefix+"README.md"] {
				t.Errorf("二次归档残留了已删除的 README.md（暂存目录未隔离）: %v", names)
			}
			if !names[prefix+"app"] || !names[prefix+"LICENSE"] || !names[prefix+"RUN.txt"] {
				t.Errorf("二次归档缺少预期文件: %v", names)
			}
			entries, err := os.ReadDir(outDir)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 1 || entries[0].Name() != filepath.Base(out) {
				var got []string
				for _, e := range entries {
					got = append(got, e.Name())
				}
				t.Errorf("输出目录应只保留最终归档（无暂存目录/临时文件残留），实际: %v", got)
			}
		})
	}
}

func TestBuildPackageValidatesArguments(t *testing.T) {
	if err := buildPackage(packageSpec{}); err == nil {
		t.Error("缺少必填参数时应返回错误")
	}
	spec := packageSpec{bin: "x", out: "y", goos: "linux", goarch: "amd64", mode: "rar"}
	if err := buildPackage(spec); err == nil {
		t.Error("未知 mode 应返回错误")
	}
}
