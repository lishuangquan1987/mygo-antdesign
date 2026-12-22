// Command package 把 Gallery 可执行文件与文档打包成发布归档（zip 或 tar.gz）。
//
// 纯 Go 实现（不依赖 zip/tar 等系统命令），因此 Linux CI 与本地 Windows/
// macOS 行为一致。发布工作流用法：
//
//	GOOS= GOARCH= go run ./tools/package \
//	  -bin dist/mygo-ant-design-gallery \
//	  -out dist/mygo-ant-design-gallery-0.3.0-linux-amd64.tar.gz \
//	  -app mygo-ant-design-gallery -version 0.3.0 \
//	  -os linux -arch amd64 -mode tar.gz
package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type packageSpec struct {
	bin, out, app, version, goos, goarch, mode, readme, license string
}

func main() {
	var (
		bin     = flag.String("bin", "", "可执行文件路径")
		out     = flag.String("out", "", "输出归档路径（含扩展名）")
		app     = flag.String("app", "mygo-ant-design-gallery", "应用名（归档内目录与可执行文件名）")
		version = flag.String("version", "dev", "版本号")
		goos    = flag.String("os", "", "目标系统（写进归档名与说明）")
		goarch  = flag.String("arch", "", "目标架构（写进归档名与说明）")
		mode    = flag.String("mode", "zip", "归档格式：zip 或 tar.gz")
		readme  = flag.String("readme", "README.md", "要一并打包的 README 路径（可空）")
		license = flag.String("license", "LICENSE", "要一并打包的 LICENSE 路径（可空）")
	)
	flag.Parse()

	spec := packageSpec{
		bin: *bin, out: *out, app: *app, version: *version, goos: *goos, goarch: *goarch,
		mode: *mode, readme: *readme, license: *license,
	}
	if err := buildPackage(spec); err != nil {
		fatalf("%v", err)
	}
	fmt.Printf("已生成 %s\n", *out)
}

// buildPackage 把可执行文件与文档暂存到隔离的临时目录，生成归档后清理暂存
// 目录。归档先写到输出目录下的临时文件，成功关闭后再原子替换目标路径：失败
// 不会留下半成品归档，也不会把上一次的旧文件带进本次归档。
func buildPackage(spec packageSpec) error {
	if spec.bin == "" || spec.out == "" || spec.goos == "" || spec.goarch == "" {
		return errors.New("-bin、-out、-os、-arch 均为必填")
	}
	if spec.mode != "zip" && spec.mode != "tar.gz" {
		return fmt.Errorf("-mode 仅支持 zip 或 tar.gz，收到 %q", spec.mode)
	}

	name := fmt.Sprintf("%s-%s-%s-%s", spec.app, spec.version, spec.goos, spec.goarch)
	stageRoot, err := os.MkdirTemp("", "mygo-antdesign-package-*")
	if err != nil {
		return fmt.Errorf("创建临时暂存目录失败：%w", err)
	}
	defer func() { _ = os.RemoveAll(stageRoot) }()
	dir := filepath.Join(stageRoot, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("创建目录失败：%w", err)
	}

	exe := spec.app
	if spec.goos == "windows" {
		exe += ".exe"
	}
	if err := copyFile(spec.bin, filepath.Join(dir, exe), 0o755); err != nil {
		return fmt.Errorf("复制可执行文件失败：%w", err)
	}
	for _, doc := range []struct{ src, dst string }{
		{spec.readme, "README.md"},
		{spec.license, "LICENSE"},
	} {
		if doc.src == "" {
			continue
		}
		if _, err := os.Stat(doc.src); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue // 文档缺失不阻断发布
			}
			return fmt.Errorf("检查 %s 失败：%w", doc.dst, err)
		}
		if err := copyFile(doc.src, filepath.Join(dir, doc.dst), 0o644); err != nil {
			return fmt.Errorf("复制 %s 失败：%w", doc.dst, err)
		}
	}

	runText := fmt.Sprintf(`mygo-antdesign Gallery %s
Ant Design 风格的 MyGo 原生 UI 控件库 · 示例程序

运行方式：
  Windows: 双击 %s.exe
  macOS:   chmod +x %s && ./%s
  Linux:   chmod +x %s && ./%s

说明：
  - 纯 Go 构建，无 cgo 依赖；需要桌面环境（Windows 10+/macOS 11+/X11 或 Wayland）。
  - 仓库：https://github.com/lishuangquan1987/mygo-antdesign
  - 文档：https://github.com/lishuangquan1987/mygo-antdesign/tree/main/docs
`, spec.version, spec.app, spec.app, spec.app, spec.app, spec.app)
	if err := os.WriteFile(filepath.Join(dir, "RUN.txt"), []byte(runText), 0o644); err != nil {
		return fmt.Errorf("写入 RUN.txt 失败：%w", err)
	}

	outDir := filepath.Dir(spec.out)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("创建输出目录失败：%w", err)
	}
	tmp, err := os.CreateTemp(outDir, "."+filepath.Base(spec.out)+".tmp-*")
	if err != nil {
		return fmt.Errorf("创建输出临时文件失败：%w", err)
	}
	tmpName := tmp.Name()
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("创建输出临时文件失败：%w", err)
	}
	keepTmp := false
	defer func() {
		if !keepTmp {
			_ = os.Remove(tmpName)
		}
	}()
	if err := os.Chmod(tmpName, 0o644); err != nil {
		return fmt.Errorf("设置输出权限失败：%w", err)
	}
	if spec.mode == "zip" {
		err = writeZip(dir, tmpName)
	} else {
		err = writeTarGz(dir, tmpName)
	}
	if err != nil {
		return fmt.Errorf("打包失败：%w", err)
	}
	if err := os.Rename(tmpName, spec.out); err != nil {
		return fmt.Errorf("写入输出归档失败：%w", err)
	}
	keepTmp = true
	return nil
}

func writeZip(dir, out string) error {
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	err = writeZipTo(dir, f)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}

// writeZipTo 把 zip 写到 w；必须显式检查 zip.Writer.Close 的错误（中央目录
// 在 Close 时写出，这里的写入失败不能丢弃）。
func writeZipTo(dir string, w io.Writer) error {
	zw := zip.NewWriter(w)
	base := filepath.Base(dir)
	walkErr := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		hdr, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		hdr.Name = filepath.ToSlash(filepath.Join(base, rel))
		hdr.Method = zip.Deflate
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			return err
		}
		return copyInto(w, path)
	})
	closeErr := zw.Close()
	if walkErr != nil {
		return walkErr
	}
	return closeErr
}

func writeTarGz(dir, out string) error {
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	err = writeTarGzTo(dir, f)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}

// writeTarGzTo 把 tar.gz 写到 w；tar 与 gzip 的 footer 都在 Close 时写出，
// 必须依次关闭并检查错误（gzip.Close 会把压缩尾写入底层 w）。
func writeTarGzTo(dir string, w io.Writer) error {
	gz := gzip.NewWriter(w)
	tw := tar.NewWriter(gz)
	base := filepath.Base(dir)
	walkErr := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(filepath.Join(base, rel))
		if info.IsDir() {
			return tw.WriteHeader(&tar.Header{
				Name:     name + "/",
				Mode:     0o755,
				Typeflag: tar.TypeDir,
			})
		}
		hdr, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		hdr.Name = name
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		return copyInto(tw, path)
	})
	tarErr := tw.Close()
	gzErr := gz.Close()
	if walkErr != nil {
		return walkErr
	}
	if tarErr != nil {
		return tarErr
	}
	return gzErr
}

func copyInto(w io.Writer, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	_, err = io.Copy(w, f)
	return err
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Chmod(dst, mode)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "package: "+format+"\n", args...)
	os.Exit(1)
}
