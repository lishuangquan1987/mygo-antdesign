package antmobile

import (
	"reflect"
	"sync"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Form / FormItem（antd-mobile v5.43.0 自建，docs/design/16 §6.5）。
//
// 视觉规格（form.css / form-item.css）：Form 内部由 List 承载（行左内边距
// 16px、content 右内边距 12px、body 仅上下 1px 边）；每项 content 顶边为
// 1px 分隔线（首项与 body 上边合并）；主区上下 12px。水平布局 label 作
// prefix：宽 6.8em（17px 字号下 115.6px）、右内边距 12px、上下 12px、
// TextSecondary 色、行高 1.5；必填星号绝对定位 left -0.6em、Danger 色、
// SimSun。垂直布局 label 在主区顶部：15px、下边距 4px。child 区为
// flex 且子项 flex:auto；错误文案 Danger、警告 Warning，均上边距 4px；
// footer 内边距 20px 12px。校验状态由应用侧驱动：静态 Invalid 或响应式
// InvalidSignal（优先）。

// FormItemConfig 描述一个表单项。
type FormItemConfig struct {
	// Label 左侧标签（水平布局作 prefix，垂直布局作标题）。
	Label string
	// Required 必填标记（label 前红色星号）。
	Required bool
	// Invalid 错误态（输入高亮 + 错误文案红字）。
	Invalid bool
	// InvalidSignal 动态错误态（可选）。非 nil 时优先于 Invalid，并随其变化
	// 刷新错误文案以及子控件的 Invalid / Description 无障碍状态。
	InvalidSignal *ui.Signal[bool]
	// InvalidText 错误文案（Invalid 时显示）。
	InvalidText string
	// Help 帮助文案（错误文案优先于它）。
	Help string
	// Child 控件区内容闭包（Input / Picker 行等）。
	Child func()
}

// FormOption 定制表单容器。
type FormOption func(*formConfig)

type formConfig struct {
	header       string
	footer       func()
	footerSubmit func(submit func())
	onSubmit     func()
	vertical     bool
}

// FormHeader 表单头文案。
func FormHeader(text string) FormOption { return func(c *formConfig) { c.header = text } }

// FormFooter 底部区闭包（提交按钮等）。
//
// 旧式用法下，若 footer 内的 Button 没有自己的 ButtonOnClick，Form 会把
// FormOnSubmit 自动接到这个按钮的点击 / 键盘激活上；按钮自带 OnClick 的
// 常规按钮（如「重置」）不会触发提交。footer 内放多个按钮或需要把提交
// 接到自定义控件时，请改用 FormFooterSubmit 显式传入 submit。
func FormFooter(fn func()) FormOption { return func(c *formConfig) { c.footer = fn } }

// FormFooterSubmit 显式构建底部区并把 submit 回调交给闭包：提交按钮直接
// 用 ButtonOnClick(submit)（键盘 Enter 同样有效），重置按钮只绑定自己的
// 回调，互不干扰：
//
//	antmobile.Form(items,
//	    antmobile.FormFooterSubmit(func(submit func()) {
//	        antmobile.Button("重置", antmobile.ButtonOnClick(reset))
//	        antmobile.Button("提交", antmobile.ButtonColor(antmobile.ColorPrimary),
//	            antmobile.ButtonBlock(), antmobile.ButtonOnClick(submit))
//	    }),
//	    antmobile.FormOnSubmit(save))
//
// 同时设置 FormFooterSubmit 与 FormFooter 时以 FormFooterSubmit 为准。
func FormFooterSubmit(build func(submit func())) FormOption {
	return func(c *formConfig) { c.footerSubmit = build }
}

// FormOnSubmit 提交回调：由 FormFooterSubmit 显式传入的 submit 触发；旧式
// FormFooter 中无自身 OnClick 的提交按钮也会自动绑定（见 FormFooter）。
func FormOnSubmit(fn func()) FormOption { return func(c *formConfig) { c.onSubmit = fn } }

// FormVertical 垂直布局（label 在控件上方，15px + 4px 下边距；默认水平
// 布局 label 在左侧作 prefix，宽 6.8em）。
func FormVertical(b bool) FormOption { return func(c *formConfig) { c.vertical = b } }

// Form 表单容器（项切片驱动；提交按钮由 FormFooter 提供）：
//
//	antmobile.Form([]antmobile.FormItemConfig{
//	    {Label: "姓名", Required: true, Child: func() { antmobile.Input(name) }},
//	}, antmobile.FormFooter(func() { antmobile.Button("提交", ...) }))
func Form(items []FormItemConfig, opts ...FormOption) ui.Element {
	cfg := formConfig{}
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
	font15 := tok.FontSize7

	root := ui.Column().Style(s.AlignSelf(s.Stretch), s.Background(tok.Background))
	root.Children(func() {
		if cfg.header != "" {
			ui.Text(cfg.header).Style(
				s.TextColor(tok.Weak),
				s.FontSize(font15),
				s.Padding(dip8, dip12, dip8, dip16),
				s.AlignSelf(s.Stretch),
			)
		}
		if len(items) > 0 {
			// List body：仅上下 1px 边、背景 Background、裁切圆角/内线。
			body := ui.Column().Style(
				s.AlignSelf(s.Stretch),
				s.Background(tok.Background),
				s.BorderWidth(1, 0, 1, 0),
				s.BorderColor(tok.Border),
				s.Overflow(s.Clip),
			)
			body.Children(func() {
				for i := range items {
					formItem(&items[i], tok, cfg.vertical, i > 0)
				}
			})
		}
		if cfg.footer != nil || cfg.footerSubmit != nil {
			footer := ui.Column().Style(
				s.Padding(dip20, dip12),
				s.AlignSelf(s.Stretch),
			)
			submit := func() {
				if cfg.onSubmit != nil {
					cfg.onSubmit()
				}
			}
			footer.Children(func() {
				if cfg.footerSubmit != nil {
					cfg.footerSubmit(submit)
					return
				}
				// 旧式 FormFooter：无自身 OnClick 的 Button 在构建期自动继承
				// 提交回调（Button 优先读取该作用域；多个按钮互不影响，键盘
				// 激活也走 Button 的 OnClick，不再用 footer 级指针监听——那会
				// 把重置按钮和空白区点击也算成提交）。
				if cfg.onSubmit != nil {
					pushFormSubmitScope(c, submit)
					defer popFormSubmitScope(c)
				}
				cfg.footer()
			})
		}
	})
	return root
}

// formSubmitScopes 记录当前正在构建的旧式 Form footer 的提交回调。以
// *ui.Context 分桶（一个窗口一个上下文），构建期同步 push/pop；Button 只在
// 自己的 ButtonOnClick 未设置时继承，避免干扰 footer 内的重置 / 取消按钮。
var formSubmitScopes = struct {
	sync.Mutex
	byContext map[*ui.Context][]func()
}{byContext: map[*ui.Context][]func(){}}

func pushFormSubmitScope(c *ui.Context, submit func()) {
	formSubmitScopes.Lock()
	defer formSubmitScopes.Unlock()
	formSubmitScopes.byContext[c] = append(formSubmitScopes.byContext[c], submit)
}

func popFormSubmitScope(c *ui.Context) {
	formSubmitScopes.Lock()
	defer formSubmitScopes.Unlock()
	stack := formSubmitScopes.byContext[c]
	if len(stack) <= 1 {
		delete(formSubmitScopes.byContext, c)
		return
	}
	formSubmitScopes.byContext[c] = stack[:len(stack)-1]
}

func activeFormSubmit(c *ui.Context) func() {
	formSubmitScopes.Lock()
	defer formSubmitScopes.Unlock()
	stack := formSubmitScopes.byContext[c]
	if len(stack) == 0 {
		return nil
	}
	return stack[len(stack)-1]
}

// formItemScope 是构建 FormItem.Child 时传递给子输入控件的无障碍上下文：
// 未显式给 AriaLabel 的字段继承可见 Label，帮助/错误文案作为 Description；
// invalid 可与 InvalidSignal 绑定，动态刷新输入框状态。
type formItemScope struct {
	label        string
	labelElement ui.Element
	description  func() string
	invalid      func() bool
}

// formItemScopeState 是随局部主题指针继承的构建上下文（与 ant 的 buildScope
// 同思路）：base 返回未淡化的基准主题，markers 把作用域身份挂在基准主题的
// 逐字段拷贝上；item 为 nil 表示只是 Sub 的主题继承锚点。
//
// marker 保留 InactiveAccent，非活动窗口由 MyGo 绘制期淡化（构建期 t.Accent
// 仍是激活色，不会烘焙灰）；销毁/换主题时把 marker 还进按窗口的复用池，
// 下一轮同内容重建复用同一指针，避免 engine.dims 的淡化缓存随动态表单增长。
type formItemScopeState struct {
	item    *formItemScope
	ctx     *ui.Context
	base    func() *ui.Theme
	markers map[*ui.Theme]*ui.Theme
	// local 表示 base 固定为 antmobile.Sub 的局部主题；顶层 FormItem 跟随
	// 窗口主题（base 经 ctx.Theme() 动态读取），裸 ui.Themed 不支持。
	local bool
	// tok 是 marker 继承的 MobileToken；tokenOf 经 formItemScopes 取回，
	// 不再把临时 marker 指针记进弱键 tokenOfTh 表。
	tok *MobileToken
}

type formScopeMarkerPool struct {
	mu        sync.Mutex
	buckets   []*formScopeMarkerBucket
	live      int
	peak      int
	freeCount int
}

// formScopeMarkerPool 与 ant.markerPool 同策略：按可见主题内容分桶；窗口
// 激活时空闲 bucket 上限 2×peak，非活动窗口保留全部主题桶（MyGo engine.dims
// 按 marker 指针缓存淡化副本，淘汰后主题再轮转只会制造新的缓存条目）。
type formScopeMarkerBucket struct {
	theme ui.Theme
	free  []*ui.Theme
}

func markerThemesEqual(a, b *ui.Theme) bool {
	if a == nil || b == nil {
		return a == b
	}
	if *a == *b {
		return true
	}
	va, vb := reflect.ValueOf(a).Elem(), reflect.ValueOf(b).Elem()
	typ := va.Type()
	for i := 0; i < typ.NumField(); i++ {
		if typ.Field(i).PkgPath != "" {
			continue
		}
		x, y := va.Field(i), vb.Field(i)
		if !x.CanInterface() || !y.CanInterface() || x.Interface() != y.Interface() {
			return false
		}
	}
	return true
}

// formScopeMarkerPools 用弱引用窗口 Context 作 key：池里只有 marker 主题，
// 不能强引用窗口/engine 导致多窗口反复创建后 Context 无法回收。
var formScopeMarkerPools sync.Map // map[weak.Pointer[ui.Context]]*formScopeMarkerPool

func formScopeMarkerPoolOf(c *ui.Context) *formScopeMarkerPool {
	key := weak.Make(c)
	if v, ok := formScopeMarkerPools.Load(key); ok {
		return v.(*formScopeMarkerPool)
	}
	p := &formScopeMarkerPool{}
	if v, loaded := formScopeMarkerPools.LoadOrStore(key, p); loaded {
		return v.(*formScopeMarkerPool)
	}
	// 顺带清掉已关闭窗口的死弱键项。
	formScopeMarkerPools.Range(func(k, val any) bool {
		if k.(weak.Pointer[ui.Context]).Value() == nil {
			formScopeMarkerPools.Delete(k)
		}
		return true
	})
	return p
}

func (p *formScopeMarkerPool) bucketIndexLocked(theme *ui.Theme) int {
	for i, b := range p.buckets {
		if markerThemesEqual(&b.theme, theme) {
			return i
		}
	}
	return -1
}

func (p *formScopeMarkerPool) removeBucketLocked(i int) {
	copy(p.buckets[i:], p.buckets[i+1:])
	p.buckets[len(p.buckets)-1] = nil
	p.buckets = p.buckets[:len(p.buckets)-1]
}

func (p *formScopeMarkerPool) moveBucketToEndLocked(i int) {
	if i < 0 || i == len(p.buckets)-1 {
		return
	}
	b := p.buckets[i]
	copy(p.buckets[i:], p.buckets[i+1:])
	p.buckets[len(p.buckets)-1] = b
}

func (p *formScopeMarkerPool) take(base *ui.Theme) *ui.Theme {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.live++
	if p.live > p.peak {
		p.peak = p.live
	}
	i := p.bucketIndexLocked(base)
	if i < 0 {
		return nil
	}
	b := p.buckets[i]
	if len(b.free) == 0 {
		p.moveBucketToEndLocked(i)
		return nil
	}
	m := b.free[len(b.free)-1]
	b.free[len(b.free)-1] = nil
	b.free = b.free[:len(b.free)-1]
	p.freeCount--
	if len(b.free) == 0 {
		p.removeBucketLocked(i)
	} else {
		p.moveBucketToEndLocked(i)
	}
	return m
}

func (p *formScopeMarkerPool) put(m *ui.Theme, active bool) {
	if m == nil {
		return
	}
	p.mu.Lock()
	i := p.bucketIndexLocked(m)
	if i < 0 {
		p.buckets = append(p.buckets, &formScopeMarkerBucket{theme: *m})
		i = len(p.buckets) - 1
	} else {
		p.moveBucketToEndLocked(i)
		i = len(p.buckets) - 1
	}
	p.buckets[i].free = append(p.buckets[i].free, m)
	p.freeCount++
	if p.live > 0 {
		p.live--
	}
	// 窗口激活时 engine.dims 已清空，可把空闲 bucket 淘汰到 2×peak；非活动
	// 窗口里每个可见主题的 marker 指针都进了 engine.dims，淘汰后主题再轮转
	// 回来又会分配新指针并再增一条缓存，因此非活动期间保留全部主题桶（按
	// 可见主题数增长，与 MyGo 缓存同阶；同一组主题重复轮转不再增长）。
	if active {
		for p.freeCount > 2*p.peak && len(p.buckets) > 0 {
			b := p.buckets[0]
			m := b.free[len(b.free)-1]
			b.free[len(b.free)-1] = nil
			b.free = b.free[:len(b.free)-1]
			p.freeCount--
			if len(b.free) == 0 {
				p.removeBucketLocked(0)
			}
			_ = m
		}
	}
	p.mu.Unlock()
}

var formItemScopes sync.Map // map[*ui.Theme]*formItemScopeState

func formItemScopeForTheme(th *ui.Theme) *formItemScopeState {
	if th == nil {
		return nil
	}
	v, ok := formItemScopes.Load(th)
	if !ok {
		return nil
	}
	return v.(*formItemScopeState)
}

func activeFormItemScope(c *ui.Context) (formItemScope, bool) {
	st := formItemScopeForTheme(themeOf(c))
	if st == nil || st.item == nil {
		return formItemScope{}, false
	}
	return *st.item, true
}

// formItemScopeThemed 为 FormItem.Child 建立作用域并用主题函数包住子树。
func formItemScopeThemed(c *ui.Context, scope formItemScope) ui.Element {
	st := &formItemScopeState{
		item:    &scope,
		ctx:     c,
		markers: map[*ui.Theme]*ui.Theme{},
	}
	if p := formItemScopeForTheme(themeOf(c)); p != nil {
		st.ctx, st.base = p.ctx, p.base
		st.local = p.local
	}
	if st.base == nil {
		// 顶层：跟随窗口主题（SetTheme 换指针后函数重算）。构建时位于裸
		// ui.Themed 内的初始读取仍得到外层局部主题，但裸 ui.Themed 不提供
		// 可追踪的局部主题来源，SetTheme 后会回到窗口主题：不受支持，
		// 局部主题请使用 antmobile.Sub（固定 base，不跟随窗口）。
		baseCtx := st.ctx
		st.base = func() *ui.Theme { return baseCtx.Theme() }
	}
	return formItemScopeThemedState(st)
}

// formItemScopeThemedState 把已建立的作用域状态变成 ui.Themed 子树，并在
// 子树移除时注销/归还 marker；主题函数读取的 ctx.Theme() 会随窗口 SetTheme
// 重算，换到新基准主题的 marker。
func formItemScopeThemedState(st *formItemScopeState) ui.Element {
	ui.OnCleanup(func() {
		p := formScopeMarkerPoolOf(st.ctx)
		active := st.ctx == nil || st.ctx.WindowActive().Get()
		for b, m := range st.markers {
			formItemScopes.CompareAndDelete(m, st)
			p.put(m, active)
			delete(st.markers, b)
		}
		st.markers = nil
	})
	return ui.Themed(st.themeNow)
}

// themeNow 返回本作用域此刻应使用的 marker 主题。
func (st *formItemScopeState) themeNow() *ui.Theme {
	if st.base == nil {
		return nil
	}
	base := st.base()
	if base == nil {
		return nil
	}
	if m := st.markers[base]; m != nil {
		return m
	}
	p := formScopeMarkerPoolOf(st.ctx)
	active := st.ctx == nil || st.ctx.WindowActive().Get()
	// 先占新主题的 marker，再归还旧版：切换过渡期旧 marker 仍计入 live，
	// peak 包含「替换期同时在用的 marker」，LRU 淘汰不会立刻清掉刚腾出的
	// 旧主题桶（交替明暗主题时两个指针都能长期复用，dims 不随切换次数增长）。
	m := p.take(base)
	if m == nil {
		nt := *base
		m = &nt
	} else {
		*m = *base
	}
	// 基准主题已经换过（SetTheme 新增了一个 *ui.Theme）：旧 marker 不再有人
	// 用，注销并还回复用池。
	for b, old := range st.markers {
		formItemScopes.CompareAndDelete(old, st)
		p.put(old, active)
		delete(st.markers, b)
	}
	st.markers[base] = m
	st.tok = mobileTokenForTheme(base)
	formItemScopes.Store(m, st)
	return m
}

// inheritFormItemScope 让 antmobile.Sub 新建的主题继承外层 FormItem 的
// scope（MyGo 的 Themed 换了 Theme 指针，不登记会在 Sub 处断链）。即使
// 外层没有 FormItem，也登记一个 item=nil 的锚点，让 Sub 内稍后创建的
// FormItem 继承这层固定局部主题而不是退回窗口主题。返回值随后交给
// formItemScopeThemedState，让 Sub 也走受控 marker 复用路径。
func inheritFormItemScope(t *ui.Theme) *formItemScopeState {
	c := ui.Current()
	st := &formItemScopeState{
		ctx:     c,
		base:    func() *ui.Theme { return t },
		markers: map[*ui.Theme]*ui.Theme{},
		local:   true,
	}
	if p := formItemScopeForTheme(themeOf(c)); p != nil && p.item != nil {
		item := *p.item
		st.item = &item
	}
	return st
}

// mobileTokenForTheme 按 *ui.Theme 指针取回已登记（Sub/build/Apply）的
// MobileToken；未登记裸 ui.Theme 则回退到 tokenForTheme 的派生结果。
func mobileTokenForTheme(th *ui.Theme) *MobileToken {
	if th == nil {
		return nil
	}
	tokenMu.RLock()
	tok := tokenOfTh[weak.Make(th)]
	tokenMu.RUnlock()
	if tok != nil {
		return tok
	}
	return tokenForTheme(th)
}

// formItemLabel 渲染 label 文本与必填星号。
func formItemLabel(text string, required bool, fontSize float32, tok *MobileToken) ui.Element {
	box := ui.Box().Style(
		s.Position(s.Relative),
		s.TextColor(tok.TextSecondary),
		s.FontSize(fontSize),
		s.LineHeight(1.5),
		s.AlignSelf(s.Start),
	)
	// 作为 LabelledBy 的目标：名称取纯 label 文本（不含装饰星号），并
	// 从浏览树隐藏，避免读屏把同一文案读两遍。
	box.Label(text).AccessHidden(true)
	box.Children(func() {
		if required {
			ui.Text("*").Style(
				s.Position(s.Absolute),
				s.Left(-fontSize*0.6),
				s.Top(0),
				s.TextColor(tok.Danger),
				s.FontSize(fontSize),
				s.LineHeight(1.5),
			).AccessHidden(true) // 装饰星号不进入 LabelledBy 计算的朗读名
		}
		ui.Text(text).Style(
			s.TextColor(tok.TextSecondary),
			s.FontSize(fontSize),
			s.LineHeight(1.5),
		)
	})
	return box
}

// formItem 渲染一行表单项（label 列 + 控件列，或垂直布局的 label + 控件）。
func formItem(item *FormItemConfig, tok *MobileToken, vertical bool, withTopBorder bool) {
	c := ui.Current()
	font17, font13, font15 := tok.FontSize9, tok.FontSizeMain, tok.FontSize7
	row := ui.Box().Style(
		s.PaddingStart(dip16),
		s.Background(tok.Background),
		s.LineHeight(1.5),
		s.Position(s.Relative),
		s.AlignSelf(s.Stretch),
	)
	row.Children(func() {
		content := ui.Row().Style(
			s.Align(s.Stretch),
			s.PaddingEnd(dip12),
			s.BorderColor(tok.Border),
		)
		if withTopBorder {
			content.Style(s.BorderWidth(1, 0, 0, 0))
		}
		content.Children(func() {
			var labelEl ui.Element
			if !vertical && item.Label != "" {
				// 水平布局：label 作 prefix，内容宽 6.8em + 右内边距 12px。
				labelCol := ui.Box().Style(
					s.Width(font17*6.8+dip12),
					s.Shrink(0),
					s.Padding(dip12, dip12, dip12, 0),
				)
				labelCol.Children(func() {
					labelEl = formItemLabel(item.Label, item.Required, font17, tok)
				})
			}
			main := ui.Column().Style(
				s.Grow(1), s.Shrink(1),
				s.Padding(dip12, 0),
				s.MinWidth(0),
			)
			main.Children(func() {
				if vertical {
					if item.Label != "" {
						label := formItemLabel(item.Label, item.Required, font15, tok)
						label.Style(s.MarginBottom(dip4))
						labelEl = label
					}
				}
				if item.Child != nil {
					// child 区 display:flex，普通位置子项 flex:auto。
					scope := formItemScope{label: item.Label, labelElement: labelEl}
					if item.InvalidSignal != nil {
						sig := item.InvalidSignal
						scope.invalid = func() bool { return sig.Get() }
						scope.description = func() string {
							if sig.Get() {
								return item.InvalidText
							}
							return item.Help
						}
					} else {
						invalid := item.Invalid
						scope.invalid = func() bool { return invalid }
						scope.description = func() string {
							if invalid {
								return item.InvalidText
							}
							return item.Help
						}
					}
					// Themed 是一个 column；保留原 childWrap 的横向 flex 布局。
					childWrap := formItemScopeThemed(c, scope).Style(
						s.Width(s.Fill),
						s.AlignSelf(s.Stretch),
						s.Align(s.Center),
						s.Direction(s.Horizontal),
						s.Background(s.Transparent),
					)
					childWrap.Children(item.Child)
				}
				renderMessage := func(invalid bool) {
					// 错误文案优先于帮助文案。
					text := item.Help
					helpColor := tok.Weak
					if invalid {
						text = item.InvalidText
						helpColor = tok.Danger
					}
					if text != "" {
						ui.Text(text).Style(
							s.TextColor(helpColor),
							s.FontSize(font13),
							s.LineHeight(1.5),
							s.MarginTop(dip4),
						)
					}
				}
				if item.InvalidSignal != nil {
					sig := item.InvalidSignal
					ui.Dynamic(func() { renderMessage(sig.Get()) })
				} else {
					renderMessage(item.Invalid)
				}
			})
		})
	})
}
