//go:build js && wasm

package main

import (
	"strings"
	"syscall/js"
)

// readHashPage 读 URL hash 里的控件页名（如 #/Button → "Button"，
// #/ 或空 → "" 表示总览）。wasm 在线预览的深链支持：分享链接直达
// 某控件页。
func readHashPage() string {
	h := js.Global().Get("location").Get("hash").String()
	h = strings.TrimPrefix(h, "#")
	h = strings.TrimPrefix(h, "/")
	return h
}

// writeHashPage 把当前控件页写回 URL hash（不产生历史记录）。
func writeHashPage(page string) {
	loc := js.Global().Get("location")
	h := "/组件总览"
	if page != "" {
		h = "/" + page
	}
	loc.Set("hash", h)
}
