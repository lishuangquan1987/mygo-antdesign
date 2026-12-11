//go:build !js || !wasm

package main

// 桌面构建：hash 深链是 wasm 在线预览的能力，桌面为 no-op。

// readHashPage 桌面端始终返回空（总览页）。
func readHashPage() string { return "" }

// writeHashPage 桌面端为 no-op。
func writeHashPage(page string) {}

// watchHashPage 桌面端为 no-op（没有 URL hash）。
func watchHashPage(fn func(page string)) {}
