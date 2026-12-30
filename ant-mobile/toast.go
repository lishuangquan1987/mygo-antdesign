package antmobile

import (
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Toast 视口宿主（docs/design/16 §4.4）：antd-mobile 的 Toast.show() 是静态
// 方法，Go 侧映射为包级函数 + 由 Apply 安装的自绘视口（ui.ToastViewportBase，
// 与 ant.Apply 的 message 视口同一机制，一个窗口只能有一个 Toast 视口）。
// antd-mobile Toast 的外观（toast.css）：黑色 70% 圆角 8 卡片、白字 15px/
// 1.5、max-width 204；纯文字内边距 12；带图标时内边距 35px 12px、min-width
// 150、图标 36px（成功 CheckOutline / 失败 CloseOutline）居中下距 8；加载
// SpinLoading 48px 居中下距 8；位置 top 20% / center 50% / bottom 80%。

// ToastKind 提示的图标类型。
type ToastKind string

const (
	ToastNone    ToastKind = "" // 纯文字
	ToastSuccess ToastKind = "success"
	ToastFail    ToastKind = "fail"
	ToastLoading ToastKind = "loading"
)

// ToastPosition 提示在窗口中的位置。
type ToastPosition string

const (
	ToastPositionTop    ToastPosition = "top"
	ToastPositionCenter ToastPosition = "center"
	ToastPositionBottom ToastPosition = "bottom"
)

// ToastOption 定制一条 Toast。
type ToastOption func(*toastConfig)

type toastConfig struct {
	kind          ToastKind
	maskClickable bool
	position      ToastPosition
	duration      time.Duration // 默认 2s；显式 0 表示不自动关闭（antd-mobile duration: 0）
	durationSet   bool
	key           string
	// hooks 用指针承载回调：toastConfig 是 ToastOption 签名里出现的非导出
	// 类型，必须保持可比（apidiff 对旧基线不能报 toastConfig incompatible）。
	hooks *toastHooks
}

type toastHooks struct {
	onClose func()
}

// 编译期守卫：toastConfig 出现在导出 ToastOption 的签名里，旧 API 基线依赖
// 它保持可比（回调只能放在指针承载的 hooks 里）。
var _ = toastConfig{} == toastConfig{}

// ToastOnClose 关闭回调：到时自动消失或 ToastClear 关闭时触发。
func ToastOnClose(fn func()) ToastOption {
	return func(c *toastConfig) {
		if c.hooks == nil {
			c.hooks = &toastHooks{}
		}
		c.hooks.onClose = fn
	}
}

// ToastIcon 设置图标类型（success / fail / loading）。
func ToastIcon(k ToastKind) ToastOption { return func(c *toastConfig) { c.kind = k } }

// ToastMaskClickable 设置 Toast 显示期间背后指针是否可点击穿透（对应
// antd-mobile maskClickable，默认 true）。true 保持现有默认：整张提示不拦截
// 背后指针；false 时显示透明全屏遮罩，提示存在期间拦截背后点击，消失后恢复。
// 不改变提示外观、位置、动画与读屏 RoleStatus。
func ToastMaskClickable(b bool) ToastOption {
	return func(c *toastConfig) { c.maskClickable = b }
}

// ToastPositionOf 设置显示位置（top / center / bottom，默认 center）。
func ToastPositionOf(p ToastPosition) ToastOption { return func(c *toastConfig) { c.position = p } }

// ToastDuration 设置显示时长；不设置默认 2 秒，0 表示常驻直到 ToastClear
// （antd-mobile duration: 0 的行为）。
func ToastDuration(d time.Duration) ToastOption {
	return func(c *toastConfig) { c.duration, c.durationSet = d, true }
}

const toastMaskBlockedSuffix = "|block"

// toastTypeEncode / toastTypeDecode 把位置与图标类型打包进 MyGo
// ui.Toast.Type 字符串传递（"position|kind"）：MyGo 的 Toast 只有一个自由
// 字符串字段，视口渲染时需要同时拿到两者。编码格式只在本包内成对使用，
// 改动时两处必须同步。
func toastTypeEncode(pos ToastPosition, kind ToastKind) string {
	return string(pos) + "|" + string(kind)
}

// toastTypeEncodeWithMask 在默认两段编码后追加 "|block" 表示 maskClickable=false；
// true 时保持原编码不变，旧 UI.Toast.Type 只写 kind 的兼容路径不变。
func toastTypeEncodeWithMask(pos ToastPosition, kind ToastKind, maskClickable bool) string {
	s := toastTypeEncode(pos, kind)
	if !maskClickable {
		return s + toastMaskBlockedSuffix
	}
	return s
}

func toastMaskClickableFromType(typ string) bool {
	return !strings.HasSuffix(typ, toastMaskBlockedSuffix)
}

func toastTypeDecode(typ string) (ToastPosition, ToastKind) {
	typ = strings.TrimSuffix(typ, toastMaskBlockedSuffix)
	if i := strings.IndexByte(typ, '|'); i >= 0 {
		return ToastPosition(typ[:i]), ToastKind(typ[i+1:])
	}
	// 无分隔符：兼容只写 kind 的旧调用方。
	return ToastPositionCenter, ToastKind(typ)
}

// toastState 是一条 Toast 当前的内容/外观。信号驱动视口行在原地更新：同一
// key 存活期间再次 Toast 只改这里，行根（带 Animate/Enter/Exit）保持同一个
// 元素，不产生旧条目退场 ghost，也不重播入场 spring（对齐 antd-mobile
// Toast.show 对 currentHandler.replace 的原地换内容语义）。
type toastState struct {
	key string
	// title/desc/kind/pos/maskClickable 是渲染读的信号。
	title         *ui.Signal[string]
	desc          *ui.Signal[string]
	kind          *ui.Signal[ToastKind]
	pos           *ui.Signal[ToastPosition]
	maskClickable *ui.Signal[bool]
	// overflow 由行内 ui.Watch 按实测卡片高度写入：内容达到 70% 限高时卡片
	// 成为滚动容器并接管输入（Round257 的短提示穿透/长文案滚动动态切换）。
	overflow *ui.Signal[bool]

	// timerCancel 是 MyGo 计时器的取消函数；时长由本层自管（见 arm），
	// 替换时先取消旧计时再按新 duration 重排。
	timerCancel func()
	onClose     func()
}

// toastHost 是一个窗口的命令式 Toast 状态：按 key 保存当前条目状态。条目
// 本身仍由 MyGo toaster 的 For 管理（不同 key 的进出/退场 ghost、3 条显示
// 上限沿用引擎语义）；同 key 替换不再调用 AddToast。
type toastHost struct {
	mu     sync.Mutex
	states map[string]*toastState
}

// toastViewports 按窗口（ui.Context）记录已安装的视口与其 Toast 状态：MyGo
// 的 Toast 视口属于单个窗口的 engine，进程内多窗口 / 多 Tester 必须各自安装
// 一次，不能用进程级布尔去重。键为弱引用，窗口释放后下次安装时顺带清理，
// 不随窗口数量增长（清理搭车在安装路径上，触发频率与窗口创建同频——窗口
// 场景下远高于条目堆积速度；主题注册表 bridge.go 采用同一模式）。
var (
	toastViewportMu       sync.Mutex
	toastViewports        = map[weak.Pointer[ui.Context]]*toastHost{}
	toastViewportInstalls atomic.Int64 // 实际安装次数（测试观测多窗口各装一次）
)

func toastHostFor(c *ui.Context) *toastHost {
	key := weak.Make(c)
	toastViewportMu.Lock()
	defer toastViewportMu.Unlock()
	return toastViewports[key]
}

func (h *toastHost) stateFor(key string) *toastState {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.states[key]
}

func (h *toastHost) putState(key string, st *toastState) {
	h.mu.Lock()
	h.states[key] = st
	h.mu.Unlock()
}

func newToastState(key, title string, cfg toastConfig) *toastState {
	return &toastState{
		key: key,
		// 这些是命令式 Toast 模型在视口中的镜像，Toast 替换时同步写入；属于
		// 控件自己的内部状态，故 OwnedWrite（不改变事件处理器中的普通写入语义）。
		title:         ui.NewSignal(title).OwnedWrite(),
		desc:          ui.NewSignal("").OwnedWrite(),
		kind:          ui.NewSignal(cfg.kind).OwnedWrite(),
		pos:           ui.NewSignal(cfg.position).OwnedWrite(),
		maskClickable: ui.NewSignal(cfg.maskClickable).OwnedWrite(),
		overflow:      ui.NewSignal(false),
	}
}

func (st *toastState) cancelTimer() {
	if st.timerCancel != nil {
		st.timerCancel()
		st.timerCancel = nil
	}
}

// arm 按 timeout 重排自动关闭：timeout<0（duration=0）常驻；否则到点经
// MyGo CloseToast 关闭（仍走退场 ghost），与首次显示走同一条关闭路径。
func (st *toastState) arm(c *ui.Context, timeout time.Duration) {
	st.cancelTimer()
	if timeout < 0 {
		return
	}
	st.timerCancel = c.After(timeout, func() {
		st.timerCancel = nil
		c.CloseToast(st.key)
	})
}

func (st *toastState) announce(c *ui.Context) {
	say := st.title.Peek()
	if d := st.desc.Peek(); d != "" {
		say += ". " + d
	}
	c.Announce(say)
}

// replace 是同一 key 存活时的原地替换：只写变化的信号并重排计时/朗读，
// 不触碰 MyGo 条目（不产生 Exit ghost，也不重播入场 spring）。OnClose 跟随
// 最新一次 Toast 的配置，因此替换本身不会误触发旧回调。
func (st *toastState) replace(c *ui.Context, title string, cfg toastConfig, timeout time.Duration, onClose func()) {
	st.cancelTimer()
	if st.title.Peek() != title {
		st.title.Set(title)
	}
	if st.desc.Peek() != "" {
		st.desc.Set("")
	}
	if st.kind.Peek() != cfg.kind {
		st.kind.Set(cfg.kind)
	}
	if st.pos.Peek() != cfg.position {
		st.pos.Set(cfg.position)
	}
	if st.maskClickable.Peek() != cfg.maskClickable {
		st.maskClickable.Set(cfg.maskClickable)
	}
	st.onClose = onClose
	st.arm(c, timeout)
	st.announce(c)
}

// entryClosed 由 MyGo toaster 关闭条目时调用（到时、ToastClear 或 Escape）。
// 清理本窗口状态、取消计时并调用当前 OnClose。
func (h *toastHost) entryClosed(key string, st *toastState) {
	h.mu.Lock()
	if h.states[key] == st {
		delete(h.states, key)
	}
	h.mu.Unlock()
	st.cancelTimer()
	fn := st.onClose
	st.onClose = nil
	if fn != nil {
		fn()
	}
}

// installToastViewport 安装 antd-mobile 外观的 Toast 视口。由 Apply 调用。
func installToastViewport() {
	c := ui.Current()
	key := weak.Make(c)
	toastViewportMu.Lock()
	for k := range toastViewports {
		if k.Value() == nil {
			delete(toastViewports, k)
		}
	}
	if _, ok := toastViewports[key]; ok {
		toastViewportMu.Unlock()
		return
	}
	host := &toastHost{states: map[string]*toastState{}}
	toastViewports[key] = host
	toastViewportInstalls.Add(1)
	toastViewportMu.Unlock()
	ui.ToastViewportBase(func(viewport ui.Element) {
		// 视口铺满窗口，Align/Justify(Center) 才能让根按中心定位（antd
		// top 20% / center 50% / bottom 80% 的 translateY(-50%) 语义）；
		// 透传指针（与 ant 同理）：没有 toast 时不能挡住页面，有 toast 时
		// 也要能点击其后的按钮。
		viewport.Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Align(s.Center),
			s.Justify(s.Center),
		).PassThrough(true)
		// 本地 Toast 无 ActionButton/CloseButton；默认卡片 IgnoreInput(true)
		// 下本来不会产生 hover。maskClickable=false 的全屏拦截根会出现在
		// 指针下，触发 MyGo 视口内建的 hover 暂停计时；antd-mobile Toast 的
		// duration 是固定 setTimeout，不会因悬停暂停。这里把视口暂停回调
		// 替换为无操作，保持自动关闭语义（默认穿透路径不变）。
		viewport.OnHover(func(bool) {})
	}, func(msg ui.ToastParts) {
		c := ui.Current()
		tok := tokenOf(c)
		if tok == nil {
			tok = fallbackToken
		}
		st := host.stateFor(msg.ID)
		if st == nil {
			// 非 ant-mobile Toast（同窗口别的调用方直接 AddToast）：按 msg 静态
			// 构建一份临时状态，保持原有渲染/读屏行为。
			pos, kind := toastTypeDecode(msg.Type)
			st = &toastState{
				key:           msg.ID,
				title:         ui.NewSignal(msg.Title),
				desc:          ui.NewSignal(msg.Description),
				kind:          ui.NewSignal(kind),
				pos:           ui.NewSignal(pos),
				maskClickable: ui.NewSignal(toastMaskClickableFromType(msg.Type)),
				overflow:      ui.NewSignal(false),
			}
		}
		renderToastRow(msg.Root, st, tok)
	})
}

// renderToastRow 建一条 Toast 的稳定行结构。行根（msg.Root -> RoleNone）始终
// 是同一个带 Animate/Enter/Exit 的元素：首次出现/退场照旧走 maskSpring 淡入
// 淡出；同一 key 的 replace 只更新 toastState 的信号，行根不重建，因此不会
// 出现旧 ghost 与新行叠影或背景中转亮。
//
// 行根下是稳定的卡片（RoleStatus + 动态标题）：
//   - maskClickable=true：行根自然尺寸，卡片内容按需成为滚动容器 / 穿透；
//   - maskClickable=false：行根铺满窗口，额外一层 ui.Show 的透明全屏拦截层
//     （带空 OnClick 吃指针）挡住背后，卡片仍保持原视觉与 RoleStatus 边界。
func renderToastRow(root ui.Element, st *toastState, tok *MobileToken) {
	c := ui.Current()
	sizeReader := c.Size()
	bg := overlayBlack(0.7)
	fg := pureWhite
	// 卡片 70% 限高（上游 max-height:70%）。有内容溢出时才成为滚动容器并
	// 接管输入；短提示保持穿透（Round257）。
	toastMaxHeight := func() float32 {
		h := sizeReader.Get().Height
		if h <= 0 {
			return 420
		}
		return h * 0.7
	}
	hasIcon := func(kind ToastKind) bool {
		return kind == ToastSuccess || kind == ToastFail || kind == ToastLoading
	}

	// 行根：读屏把它当普通容器，真正的 RoleStatus 是下面的卡片（旧路径在
	// maskClickable=false 时也这样做）。本行不直接响应指针；false 模式由
	// 透明拦截层吃指针，true 模式整层穿透。
	root.Role(ui.RoleNone).Label("")
	root.Style(
		// antd-mobile 5.43.0 toast.js 经 Mask 的 react-spring opacity
		// （mass 1 / tension 250 / friction 30 / precision .01）淡入淡出，
		// rest 后才 destroyOnClose。maskSpring 与 Mask/Popup 同参；
		// MyGo 的 ui.For Exit 会保留退场 ghost 至动画完成再卸载。
		ui.Animate(&ui.Transition{Animation: maskSpring, Opacity: true}),
		s.Enter(s.Opacity(0)),
		s.Exit(s.Opacity(0)),
		s.Dynamic(func() s.Attr {
			if st.maskClickable.Get() {
				return s.Attr{}
			}
			return s.Of(
				s.Position(s.Relative),
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.Align(s.Center),
				s.Justify(s.Center),
			)
		}),
	)
	// true 模式且未溢出时整层（包括承载行根）不参与命中，滚轮/点击都穿到背后
	// 页面（Round257）；溢出后放开让卡片作为滚动容器接管输入。false 模式
	// 需要内层透明拦截层吃指针，不能忽略。
	root.IgnoreInput(func() bool { return st.maskClickable.Get() && !st.overflow.Get() })
	root.Children(func() {
		// maskClickable=false：上游 Mask 为全屏透明 pointer-events:auto 拦截层
		// （toast.js:51-62）。MyGo 只把带交互属性的元素当作命中目标；空 OnClick
		// 让透明层吃掉背后指针。它随信号出现/消失，不保存额外全局状态。
		ui.Show(func() bool { return !st.maskClickable.Get() }, func() {
			ui.Box().Style(
				s.Position(s.Absolute),
				s.Left(0),
				s.Top(0),
				s.Width(s.Fill),
				s.Height(s.Fill),
			).OnClick(func() {})
		})
		card := ui.Column().Role(ui.RoleStatus).Label(st.title)
		card.Style(
			s.Position(s.Relative),
			s.Background(bg),
			s.Radius(dip8),
			s.MaxWidth(dip204),
			// toast.css:15-17 .adm-toast-main { max-height:70%; overflow:auto }：
			// 70% 相对窗口高度（不是固定 DIP），长文案卡片不越出窗口且可滚动；
			// 卡片自身作为滚动容器，padding / 圆角 / 居中结构保持原样。
			s.MaxHeight(toastMaxHeight),
			s.Shrink(0),
			s.Dynamic(func() s.Attr {
				kind := st.kind.Get()
				var parts []s.Attr
				if hasIcon(kind) {
					parts = append(parts,
						s.Direction(s.Vertical),
						s.Align(s.Center),
						s.Padding(dip35, dip12),
						s.MinWidth(dip150),
					)
				} else {
					parts = append(parts, s.Padding(dip12), s.MinWidth(0))
				}
				// 位置：视口垂直居中，按 20% / 80% 相对偏移（antd top 20% / 80%
				// + translateY(-50%)）。
				h := sizeReader.Get().Height
				switch st.pos.Get() {
				case ToastPositionTop:
					parts = append(parts, s.Top(-0.3*h))
				case ToastPositionBottom:
					parts = append(parts, s.Top(0.3*h))
				default:
					parts = append(parts, s.Top(0))
				}
				// 70% 限高溢出时（或 maskClickable=false 时）成为滚动容器。
				if !st.maskClickable.Get() || st.overflow.Get() {
					parts = append(parts, s.Overflow(s.Scroll))
				}
				return s.Of(parts...)
			}),
		)
		// antd-mobile Toast 默认 maskClickable=true：遮罩 pointer-events:none，
		// 提示不拦截背后点击（仍保留 RoleStatus 给读屏朗读）。不能对卡片始终用
		// IgnoreInput(true)，否则短提示也会截获页面滚轮/点击；只有实测高度达到
		// 70% 上限（内容溢出）时才切换为可滚动并接管输入。
		card.IgnoreInput(func() bool { return st.maskClickable.Get() && !st.overflow.Get() })
		card.Children(func() {
			ui.Dynamic(func() {
				kind := st.kind.Get()
				switch kind {
				case ToastSuccess:
					iconBox := ui.Box().Style(s.MarginBottom(dip8), s.Align(s.Center), s.Justify(s.Center))
					iconBox.Children(func() {
						Icon(IconCheckOutline, IconColor(fg), IconSizeDIP(36))
					})
				case ToastFail:
					iconBox := ui.Box().Style(s.MarginBottom(dip8), s.Align(s.Center), s.Justify(s.Center))
					iconBox.Children(func() {
						Icon(IconCloseOutline, IconColor(fg), IconSizeDIP(36))
					})
				case ToastLoading:
					loadBox := ui.Box().Style(s.MarginBottom(dip8), s.Align(s.Center), s.Justify(s.Center))
					loadBox.Children(func() {
						SpinLoading(LoadingColor(fg), LoadingSizeDIP(48))
					})
				}
				// toast.css:26 .adm-toast-main { text-align: initial }：块（卡片）
				// 居中，块内多行文本行内左对齐；单行时与居中逐像素等价。
				if title := st.title.Get(); title != "" {
					ui.Text(title).Style(
						s.TextColor(fg),
						s.FontSize(tok.FontSize7),
						s.LineHeight(1.5),
					)
				}
				if desc := st.desc.Get(); desc != "" {
					ui.Text(desc).Style(
						s.TextColor(fg),
						s.FontSize(tok.FontSize7),
						s.LineHeight(1.5),
					)
				}
			})
		})
		ui.Watch(func() bool {
			rh := card.Size().Get().Height
			return rh > 0 && rh >= toastMaxHeight()-0.5
		}, func(v, _ bool) { st.overflow.Set(v) })
	})
}

// Toast 显示一条命令式轻提示（antd-mobile Toast.show）。在窗口已构建后调用：
//
//	antmobile.Toast("保存成功")
//	antmobile.Toast("加载中…", antmobile.ToastIcon(antmobile.ToastLoading))
//
// duration 到时自动消失；ToastClear 关闭全部。未调用 Apply 时惰性安装默认
// 宿主（首次 Toast 前补装）。
func Toast(title string, opts ...ToastOption) {
	cfg := toastConfig{duration: 2 * time.Second, position: ToastPositionCenter, maskClickable: true}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	timeout := cfg.duration
	if !cfg.durationSet {
		timeout = 2 * time.Second
	} else if cfg.duration == 0 {
		timeout = -1 // MyGo Toast：负值表示直到 CloseToast 才关闭（常驻）
	} else if cfg.duration < 0 {
		timeout = time.Millisecond // antd-mobile：负值 setTimeout 立即触发；映射为尽快关闭
	}
	installToastViewport()
	c := ui.Current()
	key := cfg.key
	if key == "" {
		key = "antmobile-toast"
	}
	var onClose func()
	if cfg.hooks != nil {
		onClose = cfg.hooks.onClose
	}
	host := toastHostFor(c)
	if host == nil {
		// 视口宿主缺失（正常路径不会发生）：退回 MyGo 原生条目。
		c.AddToast(ui.Toast{
			ID:      key,
			Title:   title,
			Type:    toastTypeEncodeWithMask(cfg.position, cfg.kind, cfg.maskClickable),
			Timeout: timeout,
			OnClose: onClose,
		})
		return
	}
	if live := host.stateFor(key); live != nil {
		// 同一 key 的 Toast 仍存活：原地更新内容/位置/类型/时长，不新增条目，
		// 不重播入场 spring、不留下旧退场 ghost。
		live.replace(c, title, cfg, timeout, onClose)
		return
	}
	st := newToastState(key, title, cfg)
	st.onClose = onClose
	host.putState(key, st)
	c.AddToast(ui.Toast{
		ID:    key,
		Title: title,
		Type:  toastTypeEncodeWithMask(cfg.position, cfg.kind, cfg.maskClickable),
		// 计时由本层自管（st.arm）：同 key 替换时先取消旧计时再按新 duration
		// 重排；交给 MyGo 的条目常驻，关闭仍经 CloseToast 走退场 ghost。
		Timeout: -1,
		OnClose: func() { host.entryClosed(key, st) },
	})
	st.arm(c, timeout)
}

// ToastClear 关闭全部 Toast。
func ToastClear() { c := ui.Current(); c.CloseToast("") }
