// Command releasenotes 从 CHANGELOG.md 中取出某个版本小节，输出为 Markdown，
// 供 `gh release create <tag> --notes-file` 使用，保证 Release notes 与
// CHANGELOG 同源、不再手写两份。
//
//	go run ./tools/releasenotes -tag v0.5.4              # 打印该版本小节
//	go run ./tools/releasenotes -tag v0.6.0 -out notes.md
//
// 找不到对应小节时以非零状态退出，提示先补 CHANGELOG 再发布。
package main

import (
	"flag"
	"fmt"
	"os"
	"regexp"
	"strings"
)

var (
	flagTag = flag.String("tag", "", "版本 tag（如 v0.6.0）")
	flagOut = flag.String("out", "", "输出文件（默认打印到标准输出）")
)

func main() {
	flag.Parse()
	if *flagTag == "" {
		fmt.Fprintln(os.Stderr, "releasenotes: 请用 -tag 指定版本，例如 -tag v0.6.0")
		os.Exit(2)
	}
	data, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		fmt.Fprintln(os.Stderr, "releasenotes:", err)
		os.Exit(1)
	}
	version := strings.TrimPrefix(*flagTag, "v")
	// 匹配 `## [0.6.0] - 日期` 或 `## 0.6.0`，直到下一个二级标题或文件末尾。
	// 版本号后必须有明确边界（`]` 或空白），否则 `0.5.4` 会误吞 `0.5.40` 的小节。
	notesBytes := sectionFor(data, version)
	if notesBytes == nil {
		fmt.Fprintf(os.Stderr, "releasenotes: CHANGELOG.md 中没有 %s 的小节，请先补 CHANGELOG 再发布\n", *flagTag)
		os.Exit(1)
	}
	notes := strings.TrimSpace(string(notesBytes))
	header := fmt.Sprintf("## %s 变更内容\n\n", version)
	out := header + notes + "\n\n---\n\n安装包附 `SHA256SUMS`（`sha256sum -c SHA256SUMS --ignore-missing` 校验）；在线预览与静态文档已同步部署：https://lishuangquan1987.github.io/mygo-antdesign/\n"
	if *flagOut != "" {
		if err := os.WriteFile(*flagOut, []byte(out), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "releasenotes:", err)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "已写入 %s\n", *flagOut)
		return
	}
	fmt.Print(out)
}

// versionHeaderRe 匹配指定版本的二级标题整行（含换行）：
// `## [0.6.0] - 日期` 或 `## 0.6.0`。无方括号的标题要求版本号后是行尾或
// 空白字符，避免 `0.5.4` 前缀误匹配 `0.5.40`；整行必须一起吃掉，不能只
// 匹配版本号后的第一个空格而把 ` - 日期` 留进小节正文。
func versionHeaderRe(version string) *regexp.Regexp {
	q := regexp.QuoteMeta(version)
	return regexp.MustCompile(`(?m)^## \[` + q + `\][^\n]*\n|^## ` + q + `(?:[^\S\n][^\n]*)?\r?\n`)
}

// nextSectionRe 匹配下一个二级标题；有/无方括号两种写法都可能是边界。
var nextSectionRe = regexp.MustCompile(`(?m)^## `)

// sectionFor 返回指定版本标题之后、下一个二级标题之前的正文；找不到返回 nil。
func sectionFor(data []byte, version string) []byte {
	loc := versionHeaderRe(version).FindIndex(data)
	if loc == nil {
		return nil
	}
	rest := data[loc[1]:]
	end := len(rest)
	if next := nextSectionRe.FindIndex(rest); next != nil {
		end = next[0]
	}
	return rest[:end]
}
