//go:build android

package reminderplugin

// NeedsExactAlarmPermission 报告是否需要额外处理 Android 的精确闹钟权限。
func NeedsExactAlarmPermission() bool { return true }
