package reminderplugin

import (
	"context"
	"testing"
	"time"
)

// SyncContext 已经发起 native sync 后，parent 的取消 / 超时不能只结束 Go 等待；
// 必须继续等到原生回调 completion 才返回，避免上层立即重试形成并发 sync。
func TestSyncContextWaitsForNativeCompletionAfterParentDeadline(t *testing.T) {
	for _, tc := range []struct {
		name    string
		timeout bool
	}{
		{name: "timeout", timeout: true},
		{name: "cancel", timeout: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			oldAvailable, oldCall := nativeAvailable, nativeCall
			t.Cleanup(func() {
				nativeAvailable, nativeCall = oldAvailable, oldCall
			})
			nativeAvailable = func() bool { return true }

			started := make(chan struct{}, 1)
			release := make(chan struct{})
			nativeCall = func(ctx context.Context, method string, args, out any) error {
				select {
				case started <- struct{}{}:
				default:
				}
				// 模拟真实 MyGo native Call：传进来的 ctx 到期/取消就提前返回错误；
				// 只有 SyncContext 传 Background（之后等原生 completion）时才会
				// 一直阻塞到 release。
				if err := ctx.Err(); err != nil {
					return err
				}
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-release:
				}
				*(out.(*SyncResult)) = SyncResult{Requests: 1, RulesScheduled: 1, Complete: true}
				return nil
			}

			var cancel context.CancelFunc
			parent := context.Background()
			if tc.timeout {
				parent, cancel = context.WithTimeout(parent, 20*time.Millisecond)
			} else {
				parent, cancel = context.WithCancel(parent)
			}
			defer cancel()

			type completion struct {
				result SyncResult
				err    error
			}
			done := make(chan completion, 1)
			go func() {
				result, err := SyncContext(parent, []Rule{{ID: "r1", Kind: "daily", Hour: 20, Minute: 0, Enabled: true}})
				done <- completion{result: result, err: err}
			}()
			select {
			case <-started:
			case <-time.After(2 * time.Second):
				t.Fatal("native sync 未启动")
			}
			if !tc.timeout {
				cancel()
			}
			deadline := time.Now().Add(2 * time.Second)
			for parent.Err() == nil {
				if time.Now().After(deadline) {
					t.Fatal("parent context 未到期 / 未取消")
				}
				time.Sleep(time.Millisecond)
			}
			select {
			case got := <-done:
				t.Fatalf("parent 已 %v，但 SyncContext 在原生 completion 前提前返回: result=%+v err=%v", parent.Err(), got.result, got.err)
			case <-time.After(60 * time.Millisecond):
			}
			close(release)
			select {
			case got := <-done:
				if got.err != nil {
					t.Fatalf("原生回调成功后 SyncContext 报错: %v", got.err)
				}
				if got.result != (SyncResult{Requests: 1, RulesScheduled: 1, Complete: true}) {
					t.Fatalf("SyncResult 未从原生回调返回: %+v", got.result)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("原生回调后 SyncContext 未返回")
			}
		})
	}
}
