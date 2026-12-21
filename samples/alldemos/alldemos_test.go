package alldemos

import (
	"sync"
	"testing"

	sample "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
	mobiledemo "github.com/lishuangquan1987/mygo-antdesign/v2/samples/mobile"
)

// registerMobileOnce 保证本包测试重复运行（go test -count=N）只注册一次：
// sample.Register 对重复分组会 panic，而 sync.Once 在同一个测试进程内持久。
var registerMobileOnce sync.Once

// TestRegisterMobileWithoutWindow 回归：RegisterMobile 只登记示例，不调用
// antmobile.Apply（其内部 ui.Current 在 main/WhenReady 的窗口外会 panic）。
// 它必须能在没有 ui.Context 的启动阶段直接调用。
func TestRegisterMobileWithoutWindow(t *testing.T) {
	registerMobileOnce.Do(RegisterMobile)
	got := sample.All()
	want := mobiledemo.MobileDemos()
	if len(got) != len(want) {
		t.Fatalf("RegisterMobile 注册分组 = %d，期望 %d", len(got), len(want))
	}
	for i := range want {
		if got[i].Name != want[i].Name {
			t.Fatalf("第 %d 个分组 = %q，期望 %q", i, got[i].Name, want[i].Name)
		}
	}
}
