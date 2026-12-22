package main

import (
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 标题含 '/' 时此前直接拼进文件名（如「前置/后置标签」），会被 os.Create
// 当成子目录路径而失败；输出名必须替换路径分隔符与 Windows 非法字符。
func TestOutputNameSanitizesPathSeparators(t *testing.T) {
	if got, want := outputName("输入框", 45, "前置/后置标签", "light"), "输入框-46-前置-后置标签-light.png"; got != want {
		t.Errorf("outputName = %q, want %q", got, want)
	}
	got := outputName(`组/名`, 0, `a/b\c:d*e?f"g<h>i|j`, "dark")
	if want := "组-名-01-a-b-c-d-e-f-g-h-i-j-dark.png"; got != want {
		t.Errorf("outputName 非法字符替换 = %q, want %q", got, want)
	}
	if strings.ContainsAny(got, `/\:*?"<>|`) {
		t.Errorf("输出文件名仍含路径分隔符 / 非法字符：%q", got)
	}
}

func TestSelectDemos(t *testing.T) {
	all := demos()
	if len(all) == 0 {
		t.Fatal("demos() 为空")
	}
	if got, err := selectDemos(all, ""); err != nil || len(got) != len(all) {
		t.Errorf("空 group 应返回全部分组：len=%d err=%v", len(got), err)
	}
	if _, err := selectDemos(all, "不存在的分组"); err == nil {
		t.Fatal("不存在的分组应返回错误（不能静默输出 0 张）")
	} else if !strings.Contains(err.Error(), "不存在的分组") {
		t.Errorf("错误应指出缺失分组名：%v", err)
	}
	native, err := selectDemos(all, "原生补充")
	if err != nil {
		t.Fatalf("桌面工具应包含 native 分组：%v", err)
	}
	if len(native) != 1 || native[0].Name != "原生补充" || len(native[0].Samples) == 0 {
		t.Errorf("原生补充分组异常：%+v", native)
	}
}

func TestRunRejectsUnknownGroup(t *testing.T) {
	dir := t.TempDir()
	code := run(runOptions{out: dir, group: "不存在的分组", theme: "light", width: 80, height: 60}, func(image.Image) (bool, bool, int) {
		return false, false, 2
	})
	if code == 0 {
		t.Fatal("未知分组应返回非零退出码")
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("未知分组不应输出截图：%v", entries)
	}
}

// 自动校验失败必须反映到退出码；此前只 log 一行，进程仍以 0 退出。
func TestRunAutoCheckFailureReturnsNonZero(t *testing.T) {
	// 「IDE 风格」分组只有 1 个示例，渲染开销小；注入 analyzer 让退出码逻辑
	// 不依赖具体像素，避免环境相关抖动。
	okAnalyzer := func(image.Image) (bool, bool, int) { return false, false, 3 }
	okDir := t.TempDir()
	if code := run(runOptions{out: okDir, group: "IDE 风格", theme: "light", width: 320, height: 240}, okAnalyzer); code != 0 {
		t.Fatalf("自动校验通过时退出码应为 0，得到 %d", code)
	}
	entries, err := os.ReadDir(okDir)
	if err != nil {
		t.Fatal(err)
	}
	pngs, hasValidate := 0, false
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".png") {
			pngs++
		}
		if e.Name() == "validate.json" {
			hasValidate = true
		}
	}
	if pngs != 1 || !hasValidate {
		t.Errorf("期望 1 张 PNG + validate.json，实际 PNG=%d validate=%v", pngs, hasValidate)
	}

	failAnalyzer := func(image.Image) (bool, bool, int) { return true, false, 1 }
	failDir := t.TempDir()
	if code := run(runOptions{out: failDir, group: "IDE 风格", theme: "dark", width: 320, height: 240}, failAnalyzer); code == 0 {
		t.Fatal("自动校验有 Blank 失败项时退出码必须非零")
	}
	data, err := os.ReadFile(filepath.Join(failDir, "validate.json"))
	if err != nil {
		t.Fatalf("失败时也应写 validate.json：%v", err)
	}
	var results []ShotResult
	if err := json.Unmarshal(data, &results); err != nil {
		t.Fatalf("validate.json 无法解析：%v", err)
	}
	if len(results) != 1 || !results[0].Blank || results[0].Notes == "" {
		t.Errorf("失败结果未按预期记录：%+v", results)
	}
}
