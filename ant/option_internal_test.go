package ant

import "testing"

// Invalid(true) 在输入类控件上与 InputError() 等价（同为 error 校验态）；
// 统一 Option 后两个入口共用一份配置，这里锁定推导逻辑。
func TestInputInvalidEquivalentToInputError(t *testing.T) {
	var a, b controlConfig
	Invalid(true)(&a)
	InputError()(&b)
	if got := a.inputStatus(); got != StatusError {
		t.Errorf("Invalid(true) 的输入校验态 = %q, want %q", got, StatusError)
	}
	if a.inputStatus() != b.inputStatus() {
		t.Errorf("Invalid(true) 与 InputError() 应等价: %q vs %q", a.inputStatus(), b.inputStatus())
	}
	var none controlConfig
	if got := none.inputStatus(); got != "" {
		t.Errorf("默认校验态应为空, got %q", got)
	}
}
