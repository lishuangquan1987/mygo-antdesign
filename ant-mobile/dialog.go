package antmobile

import (
	"sync"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Dialog（antd-mobile v5.43.0 Dialog 自建，docs/design/16 §6.6）。
//
// 视觉规格（dialog.css）：内容直接放进 CenterPopup 卡片（min-width 280 /
// max-width 75vw / 圆角 8，内边距顶部 20px）；标题加粗 18px、行高 25px、
// 居中、左右 12px、下边距 8px；正文 15px 行高 1.4、左右 12px、下 20px
// （无内容时高 12px）；按钮区平分宽、上 0.5px 描边、按钮 10px 内边距、
// 18px/25px 主色文字、右侧 0.5px 分隔、确认粗体。默认不点遮罩关闭。

// DialogOption 定制对话框。
type DialogOption func(*dialogConfig)

type dialogConfig struct {
	content     string
	okText      string
	cancel      string
	onOk        func()
	onCancel    func()
	closeOnMask bool
	hideCancel  bool                  // DialogAlert：仅确认按钮
	body        func(body ui.Element) // 自定义内容区（受控形态）
	onClose     func()                // 用户关闭（确认 / 取消 / Esc / 遮罩）
	afterClose  func()                // 窗口级宿主的内部回收钩子，不对外
}

// DialogContent 正文文案。
func DialogContent(text string) DialogOption { return func(c *dialogConfig) { c.content = text } }

// DialogOkText 确认按钮文字（空 = Locale「确定」）。
func DialogOkText(text string) DialogOption { return func(c *dialogConfig) { c.okText = text } }

// DialogCancelText 取消按钮文字（空 = Locale「取消」；confirm 形态才有）。
func DialogCancelText(text string) DialogOption { return func(c *dialogConfig) { c.cancel = text } }

// DialogOnConfirm 确认回调（点击后自动关闭）。
func DialogOnConfirm(fn func()) DialogOption { return func(c *dialogConfig) { c.onOk = fn } }

// DialogOnCancel 取消回调（点击后自动关闭）。
func DialogOnCancel(fn func()) DialogOption { return func(c *dialogConfig) { c.onCancel = fn } }

// DialogCloseOnMaskClick 点击遮罩关闭（antd-mobile 默认 false）。
func DialogCloseOnMaskClick(b bool) DialogOption { return func(c *dialogConfig) { c.closeOnMask = b } }

// DialogOnClose 用户关闭对话框时回调：确认、取消、Esc、点遮罩均触发
// （应用自己把 open 置 false 不触发）。
func DialogOnClose(fn func()) DialogOption { return func(c *dialogConfig) { c.onClose = fn } }

// dialogAfterClose 窗口级宿主的内部回收钩子（对话框关闭后收回条目）。
func dialogAfterClose(fn func()) DialogOption { return func(c *dialogConfig) { c.afterClose = fn } }

// DialogBody 自定义内容区闭包（受控形态插入正文区）。
func DialogBody(fn func(body ui.Element)) DialogOption {
	return func(c *dialogConfig) { c.body = fn }
}

// dialogWindowRegistry 是一个窗口里仍存活的受控 Dialog open 信号。
// 按 ui.Context 弱引用分桶：DialogClear 只影响调用方所在窗口；Dialog 构建
// 时登记、组件销毁时注销，反复重建不累积，清空后也不会丢失仍存活的登记。
type dialogWindowRegistry struct {
	opens map[*ui.Signal[bool]]int
}

var dialogRegistry struct {
	mu   sync.Mutex
	wins map[weak.Pointer[ui.Context]]*dialogWindowRegistry
}

// Dialog 受控对话框（开合由信号绑定）：
//
//	open := ui.NewSignal(false)
//	antmobile.Dialog(open, "提示", antmobile.DialogContent("确定删除吗？"),
//	    antmobile.DialogOnConfirm(func() {}))
func Dialog(open *ui.Signal[bool], title string, opts ...DialogOption) ui.Element {
	if open == nil {
		panic("antmobile.Dialog: open signal must not be nil")
	}
	cfg := dialogConfig{okText: loc().Ok}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	font18, font15 := tok.FontSize10, tok.FontSize7
	registerDialogOpen(c, open)

	// dismiss 是所有用户关闭路径的唯一出口：先关弹层，再回收宿主条目，
	// 然后才回调应用（与旧实现一样，回调看到的是已关闭的 open）。
	dismiss := func(cancel bool, action func()) {
		open.Set(false)
		if cfg.afterClose != nil {
			cfg.afterClose()
		}
		if cancel && cfg.onCancel != nil {
			cfg.onCancel()
		}
		if action != nil {
			action()
		}
		if cfg.onClose != nil {
			cfg.onClose()
		}
	}

	return Popup(open, func() {
		body := ui.Column().Style(
			s.AlignSelf(s.Stretch),
			s.PaddingTop(dip20),
		).Role(ui.RoleDialog)
		if title != "" {
			body.Label(title)
		}
		if cfg.content != "" {
			body.Description(cfg.content)
		}
		// Esc 关闭（等价取消）：与 Popover 一样挂在 overlay 快捷键上，
		// 不要求焦点在某个按钮上。
		body.OverlayShortcut(0, ui.KeyEscape, func() {
			dismiss(true, nil)
		})
		body.Children(func() {
			if title != "" {
				ui.Text(title).Style(
					s.TextColor(tok.Text),
					s.FontSize(font18),
					s.FontWeight(700),
					s.LineHeight(25.0/18.0),
					s.Padding(0, dip12),
					s.MarginBottom(dip8),
					s.AlignSelf(s.Stretch),
					s.TextAlign(s.Center),
				)
			}
			empty := cfg.content == "" && cfg.body == nil
			content := ui.Column().Style(s.AlignSelf(s.Stretch))
			if empty {
				content.Style(s.Height(dip12))
			} else {
				content.Style(s.Padding(0, dip12, dip20, dip12))
				content.Children(func() {
					if cfg.content != "" {
						row := ui.Row().Style(s.AlignSelf(s.Stretch), s.Justify(s.Center))
						row.Children(func() {
							ui.Text(cfg.content).Style(
								s.TextColor(tok.Text),
								s.FontSize(font15),
								s.LineHeight(1.4),
							)
						})
					}
					if cfg.body != nil {
						cfg.body(content)
					}
				})
			}
			footer := ui.Row().Style(
				s.AlignSelf(s.Stretch),
				s.Align(s.Stretch),
				s.BorderWidth(0.5, 0, 0, 0),
				s.BorderColor(tok.Border),
			)
			footer.Children(func() {
				if !cfg.hideCancel {
					dialogBtn(footerLabel(cfg.cancel, loc().Cancel), tok, font18, false, true, func() {
						dismiss(true, nil)
					})
				}
				dialogBtn(footerLabel(cfg.okText, loc().Ok), tok, font18, true, !cfg.hideCancel, func() {
					dismiss(false, cfg.onOk)
				})
			})
		})
	}, PopupPositionOf(PopupCenter), PopupCloseOnMaskClick(cfg.closeOnMask), PopupOnClose(func() {
		// 遮罩关闭与 Esc / 取消一样属于“用户取消”：既有接口只给了
		// OnCancel，若这里不调它，点遮罩的应用清理会被跳过。
		dismiss(true, nil)
	}))
}

// footerLabel 空文案回退默认。
func footerLabel(text, fallback string) string {
	if text == "" {
		return fallback
	}
	return text
}

// dialogBtn 渲染对话框按钮（平分宽、18px/25px 主色文字、右侧 0.5px 分隔）。
func dialogBtn(label string, tok *MobileToken, font float32, bold, divider bool, fn func()) ui.Element {
	attrs := []s.Attr{
		s.Grow(1),
		s.Shrink(1),
		s.Basis(0),
		s.Padding(dip10),
		s.Radius(0),
		s.Background(tok.Background),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Pressed(s.Background(darken(tok.Background, 0.08))),
	}
	if divider {
		attrs = append(attrs, s.BorderWidth(0, 0.5, 0, 0), s.BorderColor(tok.Border))
	}
	btn := ui.ButtonBase().Style(attrs...)
	btn.Children(func() {
		txt := ui.Text(label).Style(
			s.TextColor(tok.Primary),
			s.FontSize(font),
			s.LineHeight(25.0/18.0),
			s.SingleLine(true),
		)
		if bold {
			txt.Style(s.FontWeight(700))
		}
	})
	btn.OnClick(fn)
	return btn
}

// DialogAlert 命令式确认框（antd-mobile Dialog.alert）：只有确认按钮。
// 窗口内可从按钮等事件回调直接调用：Apply/Sub 会预装窗口级宿主，未预装时
// 首次调用也会惰性安装；弹窗由宿主渲染并在关闭后自动移除。主题取调用处
// 的窗口主题；在 Sub 内由输入事件同步触发的回调里调用会捕获 Sub 的局部主题，
// 但 c.After / goroutine 等异步回调里只有窗口主题。
//
//	antmobile.DialogAlert("提示", "操作成功", antmobile.DialogOnConfirm(func() {}))
func DialogAlert(title, content string, opts ...DialogOption) ui.Element {
	// antd-mobile Dialog.alert 只有确认按钮。
	single := DialogOption(func(c *dialogConfig) { c.hideCancel = true })
	all := append([]DialogOption{DialogContent(content), single}, opts...)
	return imperativeDialog(title, all)
}

// DialogConfirm 命令式确认框（antd-mobile Dialog.confirm）：确认 + 取消。
// 与 DialogAlert 一样可在窗口内的事件回调直接调用（Apply/Sub 预装宿主，
// 未预装时首次调用惰性安装）。
//
//	antmobile.DialogConfirm("确认", "继续操作？",
//	    antmobile.DialogOnConfirm(func() {}), antmobile.DialogOnCancel(func() {}))
func DialogConfirm(title, content string, opts ...DialogOption) ui.Element {
	all := append([]DialogOption{DialogContent(content)}, opts...)
	return imperativeDialog(title, all)
}

// imperativeDialog 是 DialogAlert / DialogConfirm 的窗口级宿主入口：窗口内
// 惰性确保宿主（Apply/Sub 预装，或首次调用补装）并把请求压进队列，随宿主
// 所在层渲染并在关闭后自动移除。窗口上下文意外缺失时保留组件 fallback。
func imperativeDialog(title string, opts []DialogOption) ui.Element {
	c := dialogCurrentContext()
	if c != nil {
		if h := ensureDialogHost(c); h != nil {
			theme := dialogCallTheme(c, h)
			open := ui.NewSignal(true)
			req := &dialogRequest{open: open, theme: theme, epoch: h.dialogEpoch}
			req.mount = func() {
				all := make([]DialogOption, 0, len(opts)+1)
				all = append(all, opts...)
				all = append(all, dialogAfterClose(func() { h.removeRequest(req) }))
				mountDialogRequest(req.theme, func() { Dialog(open, title, all...) })
			}
			// 压入请求队列会写宿主 Signal，不能发生在视图建树体里
			// （mygo vet 会报 writes a signal in a view's body）。放到
			// Context.After(0)：它作为 handler 在下一帧/事件循环里执行，
			// 在按钮回调中调用的表现仍是本次事件后即出现。
			c.After(0, func() {
				if h.dialogEpoch != req.epoch {
					// DialogClear 在这一个 tick 内递增了 generation：
					// 丢弃仍 pending 的过期请求。
					return
				}
				h.addRequest(req)
				// 宿主 owner 刚被销毁（Show/Switch 分支卸载、主题重建）：
				// 在 handler 里惰性补装同窗口宿主，让请求可见。
				if !h.rendering {
					installDialogHost()
				}
			})
			return ui.Element{}
		}
	}
	return Dialog(ui.NewSignal(true), title, opts...)
}

// DialogClear 关闭当前窗口的全部对话框（antd-mobile Dialog.clear）：
// 含受控 Dialog 与窗口宿主里的 DialogAlert / DialogConfirm。离开窗口
// 上下文调用时保持旧语义，清理所有窗口。它不会清 Modal 请求。
func DialogClear() {
	if c := dialogCurrentContext(); c != nil {
		clearDialogsForWindow(c)
		return
	}
	clearAllDialogs()
}

// dialogCurrentContext 取当前窗口上下文；窗口外调用返回 nil。DialogClear
// 在窗口内只清当前窗口，在窗口外（旧代码的调用方式）回退到全清。
func dialogCurrentContext() (c *ui.Context) {
	defer func() {
		if recover() != nil {
			c = nil
		}
	}()
	return ui.Current()
}

// registerDialogOpen 把一个受控 Dialog 的 open 登记到当前窗口，并在它的
// 组件或分支被销毁时注销。同一 open 多次登记用计数保证最后一次注销才移除。
func registerDialogOpen(c *ui.Context, open *ui.Signal[bool]) {
	key := weak.Make(c)
	dialogRegistry.mu.Lock()
	if dialogRegistry.wins == nil {
		dialogRegistry.wins = map[weak.Pointer[ui.Context]]*dialogWindowRegistry{}
	}
	pruneDialogWindowsLocked()
	reg := dialogRegistry.wins[key]
	if reg == nil {
		reg = &dialogWindowRegistry{opens: map[*ui.Signal[bool]]int{}}
		dialogRegistry.wins[key] = reg
	}
	reg.opens[open]++
	dialogRegistry.mu.Unlock()
	ui.OnCleanup(func() {
		dialogRegistry.mu.Lock()
		if r := dialogRegistry.wins[key]; r != nil {
			if n := r.opens[open]; n > 1 {
				r.opens[open] = n - 1
			} else {
				delete(r.opens, open)
			}
			if len(r.opens) == 0 {
				delete(dialogRegistry.wins, key)
			}
		}
		dialogRegistry.mu.Unlock()
	})
}

func pruneDialogWindowsLocked() {
	for k, r := range dialogRegistry.wins {
		if k.Value() == nil || len(r.opens) == 0 {
			delete(dialogRegistry.wins, k)
		}
	}
}

func dialogOpensForWindow(c *ui.Context) []*ui.Signal[bool] {
	key := weak.Make(c)
	dialogRegistry.mu.Lock()
	defer dialogRegistry.mu.Unlock()
	reg := dialogRegistry.wins[key]
	if reg == nil {
		return nil
	}
	opens := make([]*ui.Signal[bool], 0, len(reg.opens))
	for open := range reg.opens {
		opens = append(opens, open)
	}
	return opens
}

func clearDialogsForWindow(c *ui.Context) {
	if h := lookupDialogHost(c); h != nil {
		h.clearDialogs()
	}
	for _, open := range dialogOpensForWindow(c) {
		open.Set(false)
	}
}

func clearAllDialogs() {
	dialogHosts.mu.Lock()
	hosts := make([]*dialogHost, 0, len(dialogHosts.wins))
	for _, h := range dialogHosts.wins {
		hosts = append(hosts, h)
	}
	dialogHosts.mu.Unlock()
	for _, h := range hosts {
		h.clearDialogs()
	}

	dialogRegistry.mu.Lock()
	var opens []*ui.Signal[bool]
	for _, reg := range dialogRegistry.wins {
		for open := range reg.opens {
			opens = append(opens, open)
		}
	}
	dialogRegistry.mu.Unlock()
	for _, open := range opens {
		open.Set(false)
	}
}

// dialogRequest 是一条命令式 Dialog / Modal 请求（窗口宿主里的行）。
type dialogRequest struct {
	open  *ui.Signal[bool]
	modal bool
	theme *ui.Theme
	epoch uint64
	mount func()
}

// dialogHost 是一个窗口的 Dialog/Modal 命令式宿主状态。它跨安装者存活：
// 渲染用的 Overlay 层仍随安装者 owner 销毁，但请求队列（reqs）与仍打开的
// 请求保留在窗口级状态里；owner 走后可以由后续 Apply/Sub 或 DialogAlert
// 的惰性补装继续渲染。行用 ui.For 按请求身份复用，后弹一个不会重建已有 Dialog。
type dialogHost struct {
	reqs *ui.Signal[[]*dialogRequest]
	// themeRev 让已安装宿主在窗口主题换代（Apply）后重建请求行：普通窗口级
	// 请求不冻结主题，必须按新窗口主题重新构建；Sub 局部主题仍由 req.theme 固定。
	themeRev    *ui.Signal[uint64]
	rendering   bool
	renderGen   uint64
	dialogEpoch uint64
	// scopeTheme 是 Sub 局部主题在输入 capture 阶段的暂记值（见 noteDialogInputTheme）。
	scopeTheme *ui.Theme
	scopeGen   uint64
}

var dialogHosts struct {
	mu   sync.Mutex
	wins map[weak.Pointer[ui.Context]]*dialogHost
}

func pruneDialogHostsLocked() {
	for k := range dialogHosts.wins {
		if k.Value() == nil {
			delete(dialogHosts.wins, k)
		}
	}
}

// installDialogHost 由 Apply / Sub（以及命令式 API 的惰性补装）调用。同一
// 窗口已有一个正在渲染的宿主时幂等；安装者 owner 销毁后只把 rendering
// 置 false，不删除窗口状态，所以下一次 install 会复用原请求队列并重放
// 仍打开的 Dialog/Modal，而不是丢掉它们或让后续回调 panic。
func installDialogHost() {
	c := ui.Current()
	key := weak.Make(c)
	dialogHosts.mu.Lock()
	if dialogHosts.wins == nil {
		dialogHosts.wins = map[weak.Pointer[ui.Context]]*dialogHost{}
	}
	pruneDialogHostsLocked()
	h := dialogHosts.wins[key]
	if h == nil {
		h = &dialogHost{
			reqs:     ui.NewSignalFunc[[]*dialogRequest](nil, nil),
			themeRev: ui.NewSignal(uint64(0)),
		}
		dialogHosts.wins[key] = h
	}
	if h.rendering {
		dialogHosts.mu.Unlock()
		return
	}
	h.renderGen++
	gen := h.renderGen
	h.rendering = true
	dialogHosts.mu.Unlock()

	ui.Overlay(func() {
		ui.For(h.reqs, func(r *dialogRequest) dialogRowKey {
			return dialogRowKey{rev: h.themeRev.Get(), req: r}
		}, func(r *dialogRequest) {
			r.mount()
		})
	})
	ui.OnCleanup(func() {
		dialogHosts.mu.Lock()
		if h.renderGen == gen {
			h.rendering = false
		}
		pending := false
		if !h.rendering {
			for _, r := range h.reqs.Peek() {
				if r.open.Peek() {
					pending = true
					break
				}
			}
		}
		dialogHosts.mu.Unlock()
		if pending {
			// 安装它的 owner 被销毁时（Sub 在 Show/Dynamic 分支里、Watch apply
			// 主题换代等），宿主里还有打开的请求：排到下一轮 handler 里重新
			// 安装同窗口宿主并重放。排到 handler 是因为 cleanup 中不能建层。
			c.After(0, func() {
				dialogHosts.mu.Lock()
				need := !h.rendering
				dialogHosts.mu.Unlock()
				if need {
					installDialogHost()
				}
			})
		}
	})
}

// dialogRowKey 把宿主主题代次编入行身份：主题换代（或 handler 惰性安装后的
// 下一次 Apply）时重建请求行，使窗口级 Dialog/Modal 使用新的窗口主题。
type dialogRowKey struct {
	rev uint64
	req *dialogRequest
}

// refreshDialogHostTheme 由 Apply 在 SetTheme 后调用：已有宿主的窗口主题变了，
// 排一轮 handler 重建请求行（不能在视图建树体里直接写信号，mygo vet 要求）。
func refreshDialogHostTheme(c *ui.Context) {
	h := lookupDialogHost(c)
	if h == nil {
		return
	}
	c.After(0, func() {
		h.themeRev.Update(func(n uint64) uint64 { return n + 1 })
	})
}

func lookupDialogHost(c *ui.Context) *dialogHost {
	if c == nil {
		return nil
	}
	key := weak.Make(c)
	dialogHosts.mu.Lock()
	defer dialogHosts.mu.Unlock()
	pruneDialogHostsLocked()
	return dialogHosts.wins[key]
}

// ensureDialogHost 保证当前窗口有可渲染的宿主：没有就建一个；已有窗口状态
// 但安装者 owner 已销毁（rendering=false）就在当前上下文补装 Overlay。
func ensureDialogHost(c *ui.Context) *dialogHost {
	h := lookupDialogHost(c)
	if h == nil || !h.rendering {
		installDialogHost()
		h = lookupDialogHost(c)
	}
	return h
}

// dialogCallTheme 取命令式调用处的**局部**主题：优先 Sub 在输入 capture 阶段
// 暂记的主题（同一 handler 内随后调用 DialogAlert），否则看当前 Context 主题
// 是不是局部固定主题（在 Sub 的构建闭包里直接调用时是，窗口主题则不是）。
//
// 窗口主题不能在这里冻结成快照：请求重放/主题换代后要跟随当时窗口主题。
// 因此窗口级调用返回 nil，mountDialogRequest 直接用宿主所在窗口的当前主题；
// 只有 Sub（含其内 FormItem）的固定局部主题才返回具体指针；裸 ui.Themed
// 不在支持范围内，按窗口主题处理。
func dialogCallTheme(c *ui.Context, h *dialogHost) *ui.Theme {
	dialogHosts.mu.Lock()
	th := h.scopeTheme
	dialogHosts.mu.Unlock()
	if th != nil {
		return th
	}
	cur := ui.Untrack(c.Theme)
	if cur == nil {
		return nil
	}
	if st := formItemScopeForTheme(cur); st != nil {
		if !st.local {
			return nil
		}
		// Sub 的局部主题基（稳定，不随 marker 复用池归还而变）。
		return st.base()
	}
	// 不在 FormItem/Sub 作用域内：窗口主题（要求 event/mount 处直接读当前
	// 窗口而非旧快照）；裸 ui.Themed 的固定局部主题不受支持，请用 Sub。
	return nil
}

// noteDialogInputTheme 是 Sub 的 ObserveInput 钩子。ObserveInput 在目标元素
// 收到输入前的 capture 阶段运行，因此这时记下的主题会被紧随其后的 OnClick
// （DialogAlert / ModalConfirm 的同步调用）捕获。下一帧清掉，避免普通输入
// 之后遗留的局部主题污染无关的定时器对话框。
func noteDialogInputTheme(th *ui.Theme) {
	c := dialogCurrentContext()
	if c == nil {
		return
	}
	h := lookupDialogHost(c)
	if h == nil {
		return
	}
	dialogHosts.mu.Lock()
	h.scopeTheme = th
	h.scopeGen++
	gen := h.scopeGen
	dialogHosts.mu.Unlock()
	c.After(0, func() {
		dialogHosts.mu.Lock()
		if h.scopeGen == gen {
			h.scopeTheme = nil
		}
		dialogHosts.mu.Unlock()
	})
}

// mountDialogRequest 在 For 行里用 ui.Themed 包住 Dialog / Modal。宿主
// Overlay 是窗口里的兄弟层，直接建树会读窗口主题；请求已在调用时捕获局部
// 主题，包一层 ui.Themed 后控件构建与打开的子弹层（Popup layer）都跟随它。
func mountDialogRequest(theme *ui.Theme, build func()) {
	if theme == nil {
		build()
		return
	}
	ui.Themed(theme).Style(s.Background(s.Transparent)).Children(build)
}

func (h *dialogHost) addRequest(req *dialogRequest) {
	list := h.reqs.Peek()
	next := make([]*dialogRequest, len(list)+1)
	copy(next, list)
	next[len(list)] = req
	h.reqs.Set(next)
}

func (h *dialogHost) removeRequest(req *dialogRequest) {
	list := h.reqs.Peek()
	for i, r := range list {
		if r == req {
			next := make([]*dialogRequest, 0, len(list)-1)
			next = append(next, list[:i]...)
			next = append(next, list[i+1:]...)
			h.reqs.Set(next)
			return
		}
	}
}

// clearDialogs 移除宿主里的 Dialog 请求但保留 Modal 请求；不走用户
// 回调（DialogClear 是程序化关闭）。同时递增 dialogEpoch，让仍在
// After(0) 中 pending 的 Dialog 请求在回调里被丢弃（同一回调里
// DialogAlert(); DialogClear() 不应再冒出来）。
func (h *dialogHost) clearDialogs() {
	dialogHosts.mu.Lock()
	h.dialogEpoch++
	dialogHosts.mu.Unlock()
	list := h.reqs.Peek()
	keep := make([]*dialogRequest, 0, len(list))
	var drop []*dialogRequest
	for _, r := range list {
		if r.modal {
			keep = append(keep, r)
		} else {
			drop = append(drop, r)
		}
	}
	if len(drop) == 0 {
		return
	}
	h.reqs.Set(keep)
	for _, r := range drop {
		r.open.Set(false)
	}
}
