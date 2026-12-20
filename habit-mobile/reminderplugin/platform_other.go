//go:build !android

package reminderplugin

// NeedsExactAlarmPermission 在非 Android 平台不需要精确闹钟权限。
func NeedsExactAlarmPermission() bool { return false }
