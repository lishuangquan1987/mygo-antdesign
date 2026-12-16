// Command tokens 把 theme 的四套预设（亮/暗 × 标准/紧凑）导出为可供设计与
// 前端使用的 Token 文件：
//
//	tokens/light-standard.json   每套预设一个 JSON（键名对齐 antd design token，v5 起引入、v6 沿用）
//	tokens/tokens.css            CSS Variables（:root 为亮色标准，另有 4 个类）
//
//	go run ./tools/tokens -out tokens          # 生成/覆盖
//	go run ./tools/tokens -out tokens -check   # 校验仓库里的文件是否最新
//
// 生成结果随 Release 作为附件上传，并由 docsite 复制到静态文档站，
// 控件文档页提供「下载 Token」入口。
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func main() {
	out := flag.String("out", "tokens", "输出目录")
	check := flag.Bool("check", false, "只校验输出是否与仓库内容一致，不写文件")
	flag.Parse()

	files, err := render()
	if err != nil {
		fmt.Fprintln(os.Stderr, "tokens:", err)
		os.Exit(1)
	}
	if *check {
		stale, err := staleFiles(*out, files)
		if err != nil {
			fmt.Fprintln(os.Stderr, "tokens:", err)
			os.Exit(1)
		}
		if len(stale) > 0 {
			fmt.Fprintf(os.Stderr, "tokens: 以下文件已过期，请运行 go run ./tools/tokens -out %s：\n  %s\n",
				*out, strings.Join(stale, "\n  "))
			os.Exit(1)
		}
		fmt.Printf("tokens: %d 个文件均为最新\n", len(files))
		return
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "tokens:", err)
		os.Exit(1)
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(*out, name), data, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "tokens:", err)
			os.Exit(1)
		}
	}
	fmt.Printf("tokens: 写入 %s（%d 个文件）\n", *out, len(files))
}

// preset 是一套导出单元。
type preset struct {
	name  string // light-standard
	label string // 亮色 · 标准密度
	token *ant.AntToken
}

func presets() []preset {
	return []preset{
		{"light-standard", "亮色 · 标准密度", ant.Light()},
		{"dark-standard", "暗色 · 标准密度", ant.Dark()},
		{"light-compact", "亮色 · 紧凑密度", ant.Light(ant.WithDensity(ant.Compact))},
		{"dark-compact", "暗色 · 紧凑密度", ant.Dark(ant.WithDensity(ant.Compact))},
	}
}

// jsonPreset 是单个预设文件的形状。
type jsonPreset struct {
	Name    string            `json:"name"`
	Label   string            `json:"label"`
	Theme   string            `json:"theme"`
	Density string            `json:"density"`
	Tokens  map[string]string `json:"tokens"`
}

// render 生成全部文件内容（文件名 → 内容）。纯函数，便于 -check 与测试复用。
func render() (map[string][]byte, error) {
	files := map[string][]byte{}
	var css strings.Builder
	css.WriteString("/* mygo-antdesign design tokens（由 go run ./tools/tokens 生成，勿手改）。\n")
	css.WriteString("   与 Gallery 的 theme.AntToken 逐字段一致；键名对齐 antd design token（v5 起引入、v6 沿用）。 */\n")

	for i, p := range presets() {
		tokens := map[string]string{}
		for _, e := range ant.ExportTokens(p.token) {
			tokens[e.Name] = e.Value
		}
		data, err := json.MarshalIndent(jsonPreset{
			Name:    p.name,
			Label:   p.label,
			Theme:   ant.ThemeName(p.token),
			Density: ant.DensityName(p.token.Density),
			Tokens:  tokens,
		}, "", "  ")
		if err != nil {
			return nil, err
		}
		files[p.name+".json"] = append(data, '\n')

		selector := ":root,\n.ant-" + p.name
		if i > 0 {
			selector = ".ant-" + p.name
		}
		css.WriteString("\n")
		css.WriteString(ant.ExportCSS(selector, p.token))
	}
	files["tokens.css"] = []byte(css.String())

	var index bytes.Buffer
	index.WriteString("# mygo-antdesign design tokens\n\n")
	index.WriteString("由 `go run ./tools/tokens` 生成。CSS Variables 见 `tokens.css`，\n")
	index.WriteString("单套预设见同名 JSON；键名对齐 antd 的 design token（v5 起引入、v6 沿用）。\n\n")
	index.WriteString("| 文件 | 说明 |\n| --- | --- |\n")
	for _, p := range presets() {
		fmt.Fprintf(&index, "| `%s.json` | %s |\n", p.name, p.label)
	}
	files["README.md"] = index.Bytes()
	return files, nil
}

// staleFiles 返回与期望内容不一致（或缺失）的文件名。
func staleFiles(dir string, files map[string][]byte) ([]string, error) {
	var stale []string
	for name, want := range files {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			if os.IsNotExist(err) {
				stale = append(stale, name)
				continue
			}
			return nil, err
		}
		if !bytes.Equal(got, want) {
			stale = append(stale, name)
		}
	}
	return stale, nil
}
