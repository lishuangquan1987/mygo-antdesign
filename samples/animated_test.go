package sample_test

import (
	"bytes"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"

	"github.com/lishuangquan1987/mygo-antdesign/internal/theme"
	"github.com/lishuangquan1987/mygo-antdesign/samples/native"
)

// TestAnimatedSamplesSmoke 纳入基线排除（animated）的动画/网络示例的
// 冒烟回归：推进时间多帧渲染不 panic、帧收敛（不无限请求重绘）。
// 像素逐字节比对仍按 golden_test 的 animated 排除表跳过。
//
// 网络图片示例不能真的访问外网（CI 无外网/限流时下载会一直重试、
// 帧永不收敛），这里用本地 httptest 服务替它准备一张图，并把缓存目录
// 指到临时目录，不污染机器上的共享缓存。
func TestAnimatedSamplesSmoke(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(smokePNG(t))
	}))
	t.Cleanup(srv.Close)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	prev := http.DefaultClient
	http.DefaultClient = &http.Client{Timeout: 10 * time.Second}
	netimage.SetClient(http.DefaultClient)
	t.Cleanup(func() {
		netimage.SetClient(prev)
		netimage.Clear()
	})
	native.RemoteImageURL = srv.URL

	for _, demo := range allDemos() {
		for _, s := range demo.Samples {
			if !animated[demo.Name+"/"+s.Title] {
				continue
			}
			name := demo.Name + "/" + s.Title
			t.Run(name, func(t *testing.T) {
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Apply(c, theme.Light())
					s.View(c)
				}, 480, 360)
				tt.Frame()
				// 推进 1.5s：覆盖加载动画/自动播放的时间相关路径。
				for _, d := range []time.Duration{100, 300, 500, 600} {
					tt.Advance(d * time.Millisecond)
					tt.Frame()
				}
				// 网络图片的下载在真实时间里完成，与上面的虚拟时间推进没有
				// 同步关系：1.5s 内没下载完就会仍在「占位 → 淡入」中，帧自然
				// 还在请求。给一个有上限的真实等待，让下载/淡入有机会收敛，
				// 再断言；超时才算真的不收敛。
				settleFrames(t, tt, 3*time.Second)
				if tt.FramePending() {
					t.Errorf("动画示例 %s 持续请求帧（未收敛）", name)
				}
			})
		}
	}
}

// settleFrames 在真实时间里反复推进/渲染，直到帧不再被请求或超时。
func settleFrames(t *testing.T, tt *ui.Tester, limit time.Duration) {
	t.Helper()
	deadline := time.Now().Add(limit)
	for tt.FramePending() && time.Now().Before(deadline) {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
		time.Sleep(5 * time.Millisecond)
	}
}

// smokePNG 生成一张 8×8 的 PNG 图片，供网络图片示例在测试里加载。
func smokePNG(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for i := 0; i < 64; i++ {
		img.Pix[i*4+0] = 0x16
		img.Pix[i*4+1] = 0x77
		img.Pix[i*4+2] = 0xff
		img.Pix[i*4+3] = 0xff
	}
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
