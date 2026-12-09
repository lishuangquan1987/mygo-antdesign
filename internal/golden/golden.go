// Package golden 比对截图基线。
//
// 同一平台上，字体栈与光栅化完全一致，基线可以逐字节比对（最严格）。
// 跨平台时（Windows 基线 vs macOS / Linux 运行）系统字体不同，文字区域
// 必然有像素差异，逐字节比对无法通过；这里退化为「像素容差」比对：
// 只有单通道差值超过 ChannelDelta 的像素才算不同，且不同像素占比不超过
// MaxRatio 即视为通过。它的用途是发现**布局坍塌 / 空白渲染 / 控件丢失**
// 这类粗粒度回归，像素级视觉回归仍以基线平台的逐字节比对为准。
//
// 阈值可用环境变量覆盖，便于在不同字体栈上校准：
//
//	GOLDEN_DIFF_DELTA=48   # 单通道容差（0-255）
//	GOLDEN_DIFF_RATIO=0.3  # 不同像素占比上限
package golden

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"strconv"
)

// Options 比对策略。
type Options struct {
	// ChannelDelta 单通道差值超过它才算「不同像素」；0 表示任何差异都算。
	ChannelDelta int
	// MaxRatio 不同像素占比上限（0–1）；0 表示必须逐字节一致。
	MaxRatio float64
}

// Exact 逐字节级严格比对（同一平台使用）。
var Exact = Options{ChannelDelta: 0, MaxRatio: 0}

// CrossPlatform 跨平台容差比对。字体不同导致文字区域成片差异，因此阈值
// 较宽；能拦住「整块空白 / 布局错位 / 控件缺失」这类回归。
var CrossPlatform = Options{ChannelDelta: 32, MaxRatio: 0.25}

// FromEnv 返回带环境变量覆盖的跨平台选项（供测试使用）。
func FromEnv() Options {
	opt := CrossPlatform
	if v := os.Getenv("GOLDEN_DIFF_DELTA"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			opt.ChannelDelta = n
		}
	}
	if v := os.Getenv("GOLDEN_DIFF_RATIO"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f >= 0 && f <= 1 {
			opt.MaxRatio = f
		}
	}
	return opt
}

// Report 比对结果。
type Report struct {
	OK        bool
	Different int // 不同像素数
	Total     int // 总像素数
	Ratio     float64
	Bounds    image.Rectangle // 差异像素的包围盒（无差异时为零值）
	Reason    string
}

// String 便于测试日志直接打印。
func (r Report) String() string {
	if r.Reason != "" {
		return r.Reason
	}
	return fmt.Sprintf("差异像素 %d/%d（%.2f%%），区域 %v", r.Different, r.Total, r.Ratio*100, r.Bounds)
}

// Compare 比对两张 PNG。opt.MaxRatio 为 0 时要求逐像素完全一致。
func Compare(want, got []byte, opt Options) (Report, error) {
	a, err := decode(want)
	if err != nil {
		return Report{}, fmt.Errorf("解码基线失败: %w", err)
	}
	b, err := decode(got)
	if err != nil {
		return Report{}, fmt.Errorf("解码当前帧失败: %w", err)
	}
	if a.Bounds() != b.Bounds() {
		return Report{Reason: fmt.Sprintf("尺寸不同：基线 %v，当前 %v", a.Bounds(), b.Bounds())}, nil
	}

	total := a.Bounds().Dx() * a.Bounds().Dy()
	diff := 0
	var box image.Rectangle
	diffAt := func(x, y int) bool {
		i := y*a.Stride + x*4
		maxDelta := 0
		for c := 0; c < 3; c++ { // 忽略 alpha：两张图都是不透明帧
			d := int(a.Pix[i+c]) - int(b.Pix[i+c])
			if d < 0 {
				d = -d
			}
			if d > maxDelta {
				maxDelta = d
			}
		}
		return maxDelta > opt.ChannelDelta
	}
	for y := 0; y < a.Bounds().Dy(); y++ {
		for x := 0; x < a.Bounds().Dx(); x++ {
			if !diffAt(x, y) {
				continue
			}
			diff++
			px := image.Pt(a.Bounds().Min.X+x, a.Bounds().Min.Y+y)
			if box.Empty() {
				box = image.Rect(px.X, px.Y, px.X+1, px.Y+1)
			} else {
				box = box.Union(image.Rect(px.X, px.Y, px.X+1, px.Y+1))
			}
		}
	}

	// total 为 0（空图）时 ratio 固定为 0，避免 0/0 得 NaN 导致容差比对误判失败。
	ratio := 0.0
	if total > 0 {
		ratio = float64(diff) / float64(total)
	}
	rep := Report{Different: diff, Total: total, Ratio: ratio, Bounds: box}
	if opt.MaxRatio == 0 {
		rep.OK = diff == 0
	} else {
		rep.OK = rep.Ratio <= opt.MaxRatio
	}
	return rep, nil
}

// decode 解码并展平为 NRGBA（统一 stride 与通道顺序，便于逐像素比较）。
func decode(data []byte) (*image.NRGBA, error) {
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Src)
	return dst, nil
}
