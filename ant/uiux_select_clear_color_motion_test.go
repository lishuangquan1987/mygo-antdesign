package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestUIUXMotionSelectFamilyClearColor：antd 6.7.2 select/style/index.js:72
// 的 `.ant-select-clear` 是 `transition: color 200ms ease, opacity 200ms
// ease`（select-input.js:159-168 的 suffix 亦然，transition 在:164）。clear 常态 colorTextQuaternary
// （light 实心最深191），hover/:focus-visible 为 colorIcon/TextTertiary（140），
// 无背景。v1 Round15 只做静态色，Round23 改由持久 trigger host 上的
// AnimateColor 通道（MotionInput = 200ms CSS ease）补间 color；clear 隐藏
// 时也保持常态目标，所以隐藏≥200ms停稳后从外部直接移入 clear 仍从191起。
// 隐藏<200ms时 host 会从当前中间态继续（非 bug，是保留过渡状态）。opacity/suffix
// 的200ms淡入淡出仍是 §3 边界，本测只锁 color。
// 值均为 light、默认 middle；7控件共用同一 helper/通道。
func TestUIUXMotionSelectFamilyClearColor(t *testing.T) {
	kinds := []string{"select", "multi", "search", "combobox", "autocomplete", "cascader", "treeselect"}
	for _, kind := range kinds {
		t.Run(kind, func(t *testing.T) {
			f := newSelectClearFixture()
			tt := newSelectClearTester(kind, f)
			tt.Frame()
			tt.Move(2, 2)
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			info, ok := tt.Access(f.aria)
			if !ok {
				t.Fatalf("%s 找不到触发器 %q", kind, f.aria)
			}
			cx, cy := info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2
			clearLabel := selectClearLabel(kind)
			tt.Move(cx, cy)
			tt.Frame()
			tt.Advance(400 * time.Millisecond)
			tt.Frame()
			r, ok := tt.Find(clearLabel)
			if !ok {
				t.Fatalf("%s 悬停触发器后应显示 clear %q", kind, clearLabel)
			}
			if got := selectClearDarkest(tt, r); !uiuxMotionRGB(got, 191, 191, 191) {
				t.Fatalf("%s clear 常态 = %v，want 191", kind, got)
			}
			if tt.FramePending() {
				t.Fatal("clear 常态稳定后不应请求帧")
			}

			// 指针进入 clear：191 → 140，200ms CSS ease。
			tt.Move(r.X+r.W/2, r.Y+r.H/2)
			tt.Frame()
			if got := selectClearDarkest(tt, r); !uiuxMotionRGB(got, 191, 191, 191) {
				t.Fatalf("%s clear hover t=0 已跳到 %v，应仍191", kind, got)
			}
			if !tt.FramePending() {
				t.Fatal("clear hover 未启动 200ms color 过渡")
			}
			tt.Advance(80 * time.Millisecond)
			tt.Frame()
			mid := selectClearDarkest(tt, r)
			if !uiuxMotionNearRGB(mid, 156, 156, 156, 2) {
				t.Fatalf("%s clear hover 80ms = %v，want ≈156（191→140 的 CSS ease(0.4)=0.6825）", kind, mid)
			}
			if !tt.FramePending() {
				t.Fatal("clear hover 80ms 应仍在颜色过渡中")
			}
			tt.Advance(120 * time.Millisecond)
			tt.Frame()
			if got := selectClearDarkest(tt, r); !uiuxMotionRGB(got, 140, 140, 140) {
				t.Fatalf("%s clear hover 200ms = %v，want 140", kind, got)
			}
			if tt.FramePending() {
				t.Fatal("clear hover 200ms 后仍请求帧")
			}

			// 回到触发器中心（仍在 root hover 内，clear 仍显示）：140 → 191。
			tt.Move(cx, cy)
			tt.Frame()
			if got := selectClearDarkest(tt, r); !uiuxMotionRGB(got, 140, 140, 140) {
				t.Fatalf("%s clear 离开 hover t=0 已跳到 %v，应仍140", kind, got)
			}
			if !tt.FramePending() {
				t.Fatal("clear 离开 hover 未启动 200ms 颜色回程")
			}
			tt.Advance(80 * time.Millisecond)
			tt.Frame()
			back := selectClearDarkest(tt, r)
			if !uiuxMotionNearRGB(back, 175, 175, 175, 2) {
				t.Fatalf("%s clear 回程 80ms = %v，want ≈175（140→191 的 CSS ease 中段）", kind, back)
			}
			tt.Advance(120 * time.Millisecond)
			tt.Frame()
			if got := selectClearDarkest(tt, r); !uiuxMotionRGB(got, 191, 191, 191) {
				t.Fatalf("%s clear 回程 200ms = %v，want 191", kind, got)
			}
			if tt.FramePending() {
				t.Fatal("clear 颜色回程结束后仍请求帧")
			}

			// 隐藏期间 host 通道要继续把 140 补回常态：再次 hover clear 到
			// 140后直接移出 root（不经过中心、不在可见态等它回191），隐藏
			// 400ms 停稳，再直接移到原 clear rect。若隐藏帧不调用 baseline，
			// 这里首帧会已是140（persistent-host baseline mutant 复证）。
			// 把通道仅挂 clear x 的变体因新 x 首帧 Hovered=false 会先 seed
			// 191 再补间，本测不能区分；host 额外保留隐藏期间的过渡状态，
			// 是更稳的实现选择。
			tt.Move(r.X+r.W/2, r.Y+r.H/2)
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
			tt.Frame()
			if got := selectClearDarkest(tt, r); !uiuxMotionRGB(got, 140, 140, 140) {
				t.Fatalf("%s 再次 hover clear = %v，want 140", kind, got)
			}
			tt.Move(2, 2)
			tt.Frame()
			if _, ok := tt.Find(clearLabel); ok {
				t.Fatalf("%s 指针离开后 clear 应隐藏", kind)
			}
			tt.Advance(400 * time.Millisecond)
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("clear 隐藏后 400ms 仍请求帧")
			}
			tt.Move(r.X+r.W/2, r.Y+r.H/2)
			tt.Frame()
			if got := selectClearDarkest(tt, r); !uiuxMotionRGB(got, 191, 191, 191) {
				t.Fatalf("%s 直接移入 clear 首帧 = %v，want 191（应连续补间）", kind, got)
			}
			if !tt.FramePending() {
				t.Fatal("直接移入 clear 未启动颜色过渡")
			}
			tt.Advance(80 * time.Millisecond)
			tt.Frame()
			directMid := selectClearDarkest(tt, r)
			if !uiuxMotionNearRGB(directMid, 156, 156, 156, 2) {
				t.Fatalf("%s 直接移入 clear 80ms = %v，want ≈156（从隐藏期常态191起补间）", kind, directMid)
			}
			tt.Advance(120 * time.Millisecond)
			tt.Frame()
			if got := selectClearDarkest(tt, r); !uiuxMotionRGB(got, 140, 140, 140) {
				t.Fatalf("%s 直接移入 clear 200ms = %v，want 140", kind, got)
			}
			// 直接移入 root 同时会启动 trigger 自身的 300ms 边框色；不能只看
			// color 的 200ms 停帧，再过 200ms 待 host 整体静止颜色仍为140。
			tt.Advance(200 * time.Millisecond)
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("直接移入 clear 400ms 后仍请求帧")
			}
			if got := selectClearDarkest(tt, r); !uiuxMotionRGB(got, 140, 140, 140) {
				t.Fatalf("%s 直接移入 clear 400ms = %v，want 140", kind, got)
			}
		})
	}

	t.Run("focus_visible_select", func(t *testing.T) {
		f := newSelectClearFixture()
		tt := newSelectClearTester("select", f)
		tt.Frame()
		tt.Move(2, 2)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		clearLabel := selectClearLabel("select")
		var r ui.Rect
		var ok bool
		for i := 0; i < 10; i++ {
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			if r, ok = tt.Find(clearLabel); ok {
				break
			}
		}
		if !ok {
			t.Fatal("连续 Tab 未让 Select 的 clear 出现")
		}
		// 第一处焦点（trigger）只让 clear 以常态 191 出现；再 Tab 才落到
		// clear 的 focus-visible（140），仍从 191 起做 200ms ease 补间。
		if got := selectClearDarkest(tt, r); !uiuxMotionRGB(got, 191, 191, 191) {
			t.Fatalf("clear 初现 = %v，want 191", got)
		}
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		r, ok = tt.Find(clearLabel)
		if !ok {
			t.Fatal("Tab 到 clear 后它不应消失")
		}
		if got := selectClearDarkest(tt, r); !uiuxMotionRGB(got, 191, 191, 191) {
			t.Fatalf("focus-visible t0 颜色已跳到 %v，应仍191", got)
		}
		if !tt.FramePending() {
			t.Fatal("focus-visible 未启动 200ms clear 颜色过渡")
		}
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		if got := selectClearDarkest(tt, r); !uiuxMotionNearRGB(got, 156, 156, 156, 2) {
			t.Fatalf("focus-visible 80ms = %v，want ≈156", got)
		}
		tt.Advance(120 * time.Millisecond)
		tt.Frame()
		if got := selectClearDarkest(tt, r); !uiuxMotionRGB(got, 140, 140, 140) {
			t.Fatalf("focus-visible 200ms = %v，want 140", got)
		}
		// 同一时刻 trigger 自己的 300ms 焦点描边/阴影还在走；等它结束再断
		// 静止，clear 颜色仍保持140。
		tt.Advance(200 * time.Millisecond)
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("focus-visible 400ms 后仍请求帧")
		}
		if got := selectClearDarkest(tt, r); !uiuxMotionRGB(got, 140, 140, 140) {
			t.Fatalf("focus-visible 400ms = %v，want 140", got)
		}
	})
}
