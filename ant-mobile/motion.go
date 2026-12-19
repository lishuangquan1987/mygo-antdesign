package antmobile

import "math"

// cubicBezier 返回 CSS cubic-bezier(x1,y1,x2,y2) 缓动函数（输入输出 0..1）。
func cubicBezier(x1, y1, x2, y2 float64) func(float32) float32 {
	// 求解 x(s)=t 的 s（牛顿迭代 + 二分兜底），再算 y(s)。
	solveX := func(t float64) float64 {
		lo, hi := 0.0, 1.0
		s := t
		for i := 0; i < 8; i++ {
			// B(s) = 3(1-s)^2 s x1 + 3(1-s)s^2 x2 + s^3
			u := 1 - s
			x := 3*u*u*s*x1 + 3*u*s*s*x2 + s*s*s
			dx := 3*u*u*x1 + 6*u*s*(x2-x1) + 3*s*s*(1-x2)
			if math.Abs(x-t) < 1e-6 {
				return s
			}
			if dx > 1e-6 {
				ns := s - (x-t)/dx
				if ns >= 0 && ns <= 1 {
					s = ns
					continue
				}
			}
			if x < t {
				lo = s
			} else {
				hi = s
			}
			s = (lo + hi) / 2
		}
		return s
	}
	return func(t float32) float32 {
		if t <= 0 {
			return 0
		}
		if t >= 1 {
			return 1
		}
		s := solveX(float64(t))
		u := 1 - s
		y := 3*u*u*s*y1 + 3*u*s*s*y2 + s*s*s
		return float32(y)
	}
}

// antd-mobile 常用动效曲线：
//   - CSS 默认 ease（cubic-bezier(0.25,0.1,0.25,1)）：Switch / Rate / Progress /
//     Collapse 箭头等 transition 未显式指定 timing-function 的样式；
//   - 品牌曲线 cubic-bezier(0.645,0.045,0.355,1)：Segmented 切换。
var (
	easeCSS   = cubicBezier(0.25, 0.1, 0.25, 1)
	easeMdBaz = cubicBezier(0.645, 0.045, 0.355, 1)
)
