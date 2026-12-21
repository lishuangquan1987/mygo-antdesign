package antmobile

import s "github.com/egoist/mygo/style"

// 组件级 CSS 视觉基准（antd-mobile v5.43.0 的像素级 CSS 字面值）。
// 主题间距走 Token.Space；此处集中登记规范中固定的不规则基准值，
// 保持与 antd-mobile 样式表逐像素一致。

// 固定视觉基准色：antd-mobile 组件 CSS 中不随主题色变化的遮罩 / 阴影 /
// 骨架 / 上传遮罩等常量（亮暗主题共用同一套 CSS 值）。
var (
	pureWhite           = s.RGB(255, 255, 255)
	popoverLightShadow  = s.RGB(51, 51, 51).Alpha(0.2)
	skeletonBase        = s.RGB(190, 190, 190).Alpha(0.2)
	skeletonHighlight   = s.RGB(129, 129, 129)
	uploaderFailBorder  = s.RGB(255, 0, 0)
	uploaderLoadingMask = s.RGB(50, 50, 51).Alpha(0.88)
)

// overlayBlack 返回半透明黑色遮罩 / 阴影色（antd-mobile mask / toast / shadow 基准）。
func overlayBlack(alpha float32) s.Color { return s.RGB(0, 0, 0).Alpha(alpha) }

// darken 把主题色按给定量混合黑色，用于 hover / pressed 叠黑（antd-mobile
// :active 的 rgba(0,0,0,…) 叠层等价物）。
func darken(c s.Color, ratio float32) s.Color { return c.Mix(s.RGB(0, 0, 0), ratio) }

const (
	dip10   = float32(10)
	dip100  = float32(100)
	dip105  = float32(105)
	dip11   = float32(11)
	dip11_5 = float32(11.5) // steps.css 水平步骤连接线 top: 11.5px
	dip12   = float32(12)
	dip120  = float32(120) // dropdown.css 弹层面板 min-width: 120px
	dip14   = float32(14)
	dip150  = float32(150) // toast.css 带图标 toast min-width: 150px
	dip16   = float32(16)
	dip17   = float32(17)
	dip18   = float32(18)
	dip19   = float32(19)
	dip2    = float32(2)
	dip20   = float32(20)
	dip204  = float32(204) // toast.css toast max-width: 204px
	dip22   = float32(22)
	dip24   = float32(24)
	dip25   = float32(25) // index-bar.css 索引气泡文字 25px（无对应 MobileToken 字号档）
	dip26   = float32(26)
	dip28   = float32(28)
	dip280  = float32(280) // dialog.css / center-popup 卡片宽度 280px
	dip29   = float32(29)
	dip3    = float32(3)
	dip30   = float32(30)
	dip300  = float32(300)
	dip31   = float32(31)
	dip310  = float32(310)
	dip32   = float32(32)
	dip35   = float32(35)
	dip37   = float32(37)
	dip4    = float32(4)
	dip40   = float32(40)
	dip41   = float32(41)
	dip5    = float32(5)
	dip56   = float32(56)
	dip5_75 = float32(5.75) // steps.css 纵向步骤圆点 top: 5.75px
	dip6    = float32(6)
	dip60   = float32(60)
	dip64   = float32(64)
	dip8    = float32(8)
	dip84   = float32(84) // cascader-view.css tab 标题 max-width: 84px
	dip9    = float32(9)
	dip9_75 = float32(9.75) // steps.css 纵向步骤连接线 top: 9.75px
)
