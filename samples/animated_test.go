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

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/native"
)

// TestAnimatedSamplesSmoke 覆盖 animated 表列出的动画/网络示例：推进时间
// 多帧渲染不 panic、有限动画与网络加载收敛（不无限请求重绘）。
// 像素逐字节比对由 golden_test 用固定时钟截取确定的一帧；设计上无限循环
// 的动画（SkeletonActive 呼吸）不要求帧收敛，单独断言它确实在动。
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
				tt := ui.NewTester(func() {
					ant.Apply(ant.Light())
					s.View()
				}, 480, 360)
				tt.Frame()
				// 推进 1.5s：覆盖加载动画/自动播放的时间相关路径。
				for _, d := range []time.Duration{100, 300, 500, 600} {
					tt.Advance(d * time.Millisecond)
				}
				if endlessAnimations[name] {
					// 无限循环动画不等待收敛，只要求它确实在动：v2 的
					// SkeletonActive 在 1200ms 后开始 0.4 ↔ 1.0 的往复呼吸，
					// 持续请求帧是设计行为（v1 里该动画在 Tester 下其实从未启动）。
					if !tt.Animating() || !tt.FrameRequested() {
						t.Errorf("动画示例 %s 应持续呼吸（animating=%v, requested=%v）", name, tt.Animating(), tt.FrameRequested())
					}
					return
				}
				// 网络图片的下载在真实时间里完成，与上面的虚拟时间推进没有
				// 同步关系：1.5s 内没下载完就会仍在「占位 → 淡入」中，帧自然
				// 还在请求。给一个有上限的真实等待，让下载/淡入有机会收敛，
				// 再断言；超时才算真的不收敛。
				settleFrames(t, tt, 3*time.Second)
				if tt.FrameRequested() {
					t.Errorf("动画示例 %s 持续请求帧（未收敛）", name)
				}
			})
		}
	}
}

// endlessAnimations 是设计上持续运行的动画示例（帧请求不会归零）。
var endlessAnimations = map[string]bool{
	"数据展示/骨架动画":        true, // SkeletonActive 呼吸动画每 1200ms 往复
	"数据展示/锚点、瀑布流与边框流光": true, // BorderBeam 3s 无限旋转
	"数据展示/渐变流光描边":      true, // BorderBeam 3s 无限旋转
}

// settleFrames 在真实时间里反复推进/渲染，直到帧不再被请求或超时。
func settleFrames(t *testing.T, tt *ui.Tester, limit time.Duration) {
	t.Helper()
	deadline := time.Now().Add(limit)
	for tt.FrameRequested() && time.Now().Before(deadline) {
		tt.Advance(50 * time.Millisecond)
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
