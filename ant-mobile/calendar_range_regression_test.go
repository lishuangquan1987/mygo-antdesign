package antmobile

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestCalendarPickerViewFarMinDate 覆盖审查发现的月份范围塌缩：仅设置远期
// minDate（未设 maxDate）时，应展示 minDate 起至少一个月且日期可选，而不是
// 只渲染被全部禁用的默认上限月份。
func TestCalendarPickerViewFarMinDate(t *testing.T) {
	now := time.Now()
	minDate := time.Date(now.Year()+2, 1, 1, 0, 0, 0, 0, now.Location())
	day := ui.NewSignal(time.Time{})
	tt := ui.NewTester(func() {
		CalendarPickerView(day, CalendarMinDate(minDate))
	}, 390, 640)
	tt.Frame()
	tt.Frame()
	monthLabel := fmt.Sprintf("%d年1月", minDate.Year())
	if _, ok := tt.Find(monthLabel); !ok {
		t.Fatalf("仅设远期 minDate 时应渲染 %q；实际文本：%v", monthLabel, tt.Texts())
	}
	info, ok := tt.AccessByRole(ui.RoleButton, minDate.Format("2006-01-02"))
	if !ok || info.Disabled {
		t.Fatalf("minDate 当天应可见且可选: ok=%v info=%+v", ok, info)
	}
}
