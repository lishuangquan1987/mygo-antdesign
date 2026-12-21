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

// 包内 seam：默认直接透传 mygo.Native；测试可替换以模拟不能取消的原生 Call。
var (
	nativeAvailable = func() bool {
		return mygo.Native(pluginID).Available()
	}
	nativeCall = func(ctx context.Context, method string, args, out any) error {
		return mygo.Native(pluginID).Call(ctx, method, args, out)
	}
)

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

// SyncResult 是原生端回报的实际排入结果。Requests 是实际写入的本地通知 /
// 闹钟请求数；RulesScheduled 是至少排入一个请求的来源规则数；Complete 表示
// 原生端确认所有传入规则都已完整排入（未因容量或调度失败截断）。
type SyncResult struct {
	Requests       int  `json:"requests"`
	RulesScheduled int  `json:"rulesScheduled"`
	Complete       bool `json:"complete"`
}

// Available 报告当前运行环境是否加载了手机提醒插件。
func Available() bool {
	return nativeAvailable()
}

// Sync 用 rules 替换系统里的全部「小步打卡」提醒：取消旧的，保存规则，
// 并为每条已开启的提醒安排下一次触发。没有已开启提醒时传空切片即可清空。
// 返回原生端实际排入的数量；桌面 / WASM 上直接返回空成功结果。
func Sync(ctx context.Context, rules []Rule) (SyncResult, error) {
	if !Available() {
		return SyncResult{Complete: true}, nil
	}
	if rules == nil {
		rules = []Rule{}
	}
	var result SyncResult
	if err := nativeCall(ctx, "sync", map[string]any{"rules": rules}, &result); err != nil {
		return SyncResult{}, err
	}
	return result, nil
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
	if err := nativeCall(ctx, "exactAllowed", nil, &out); err != nil {
		return false, err
	}
	return out.Allowed, nil
}

// OpenExactAlarmSettings 打开 Android「闹钟和提醒」的系统设置页；其他平台为空操作。
func OpenExactAlarmSettings(ctx context.Context) error {
	if !Available() || !NeedsExactAlarmPermission() {
		return nil
	}
	if err := nativeCall(ctx, "openExactSettings", nil, nil); err != nil {
		return err
	}
	return nil
}

// SyncTimeout 是 App 等待原生同步回报的时间阈值（用于提示“仍在等待”）。
// 原生同步不可取消，不能把它当作 Go 等待超时后安全重试的依据。
const SyncTimeout = 8 * time.Second

// SyncContext 在调用方尚未取消时发起同步，并等待原生端真正 completion 才返回。
// 不能只结束 Go 侧等待：那会让后续重试与仍在执行的原生 sync 并发。原生调用不可
// 取消，因此 parent 的 deadline 只用于发起前检查，不用于中途放弃等待。
func SyncContext(parent context.Context, rules []Rule) (SyncResult, error) {
	if parent == nil {
		parent = context.Background()
	}
	select {
	case <-parent.Done():
		return SyncResult{}, parent.Err()
	default:
	}
	return Sync(context.Background(), rules)
}

// ErrUnsupported 在某些平台直接调用原生方法时的错误。
var ErrUnsupported = errors.New("系统后台提醒在当前平台不可用")
