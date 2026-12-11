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

// hashWatcher 保存 js.Func：被 GC 回收后回调会连同监听一起失效。
var (
	hashWatcher js.Func
	hashWatched bool
)

// watchHashPage 监听 URL hash 变化，把新的页名交给 fn。浏览器返回 / 前进
// （手机上还有返回手势）只改 hash、不重新加载页面，不监听的话看起来「没反应」。
// 自己通过 writeHashPage 写的 hash 也会触发，由调用方按「页面是否变化」过滤。
func watchHashPage(fn func(page string)) {
	if hashWatched {
		return
	}
	hashWatched = true
	hashWatcher = js.FuncOf(func(js.Value, []js.Value) any {
		fn(readHashPage())
		return nil
	})
	js.Global().Call("addEventListener", "hashchange", hashWatcher)
}
