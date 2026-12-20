// Package reminderplugin 把「小步打卡」的已开启提醒交给手机系统调度：
// Android 用 AlarmManager + BroadcastReceiver 发通知，iOS 用
// UNUserNotificationCenter 的本地通知。应用关闭后，系统仍会在到点时提醒。
//
// 在桌面 / WASM 上插件不存在：Available 为 false，Sync 是 no-op。
package reminderplugin

import (
	"context"
	"errors"
	"time"

	"github.com/egoist/mygo"
)

const pluginID = "habitreminders"

// Rule 是交给系统调度的一条提醒（只包含已开启的提醒）。
// Title / Body 已在 Go 侧按主题生成，原生端只负责在到点时展示。
type Rule struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Body    string `json:"body"`
	Kind    string `json:"kind"`
	Hour    int    `json:"hour"`
	Minute  int    `json:"minute"`
	Weekday int    `json:"weekday"`
	Day     int    `json:"day"`
	Enabled bool   `json:"enabled"`
}

// Available 报告当前运行环境是否加载了手机提醒插件。
func Available() bool {
	return mygo.Native(pluginID).Available()
}

// Sync 用 rules 替换系统里的全部「小步打卡」提醒：取消旧的，保存规则，
// 并为每条已开启的提醒安排下一次触发。没有已开启提醒时传空切片即可清空。
// 桌面 / WASM 上直接返回 nil。
func Sync(ctx context.Context, rules []Rule) error {
	if !Available() {
		return nil
	}
	if rules == nil {
		rules = []Rule{}
	}
	return mygo.Native(pluginID).Call(ctx, "sync", map[string]any{"rules": rules}, nil)
}

// ExactAlarmAllowed 报告 Android 是否允许精确闹钟（Android 12+ 可能需要用户
// 在系统设置里开启；其他平台恒为 true）。
func ExactAlarmAllowed(ctx context.Context) (bool, error) {
	if !Available() {
		return true, nil
	}
	var out struct {
		Allowed bool `json:"allowed"`
	}
	if err := mygo.Native(pluginID).Call(ctx, "exactAllowed", nil, &out); err != nil {
		return false, err
	}
	return out.Allowed, nil
}

// OpenExactAlarmSettings 打开 Android「闹钟和提醒」的系统设置页；其他平台为空操作。
func OpenExactAlarmSettings(ctx context.Context) error {
	if !Available() || !NeedsExactAlarmPermission() {
		return nil
	}
	if err := mygo.Native(pluginID).Call(ctx, "openExactSettings", nil, nil); err != nil {
		return err
	}
	return nil
}

// SyncTimeout 给一次系统同步的默认超时；调用方通常通过 SyncContext 使用。
const SyncTimeout = 8 * time.Second

// SyncContext 带默认超时地同步提醒。
func SyncContext(parent context.Context, rules []Rule) error {
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, SyncTimeout)
	defer cancel()
	return Sync(ctx, rules)
}

// ErrUnsupported 在某些平台直接调用原生方法时的错误。
var ErrUnsupported = errors.New("系统后台提醒在当前平台不可用")
