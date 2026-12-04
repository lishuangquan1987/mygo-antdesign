package ant

import "testing"

// Invalid(true) 在输入类控件上即 error 校验态（原 InputError() 入口已在 1.0
// 定稿时删除，统一走共享的 Invalid 选项）；这里锁定推导逻辑。
func TestInputInvalidSetsErrorStatus(t *testing.T) {
	var a controlConfig
	Invalid(true)(&a)
	if got := a.inputStatus(); got != StatusError {
		t.Errorf("Invalid(true) 的输入校验态 = %q, want %q", got, StatusError)
	}
	var off controlConfig
	Invalid(false)(&off)
	if got := off.inputStatus(); got != "" {
		t.Errorf("Invalid(false) 的输入校验态应为空, got %q", got)
	}
	var none controlConfig
	if got := none.inputStatus(); got != "" {
		t.Errorf("默认校验态应为空, got %q", got)
	}
}
