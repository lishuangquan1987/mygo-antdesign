# 16 · v1 / v2 UI/UX 对齐台账

> 目标（2026-12-31）：v1 像 v2 那样对齐 Ant Design 6.7.2 的设计规范，包含动画、交互等
> 所有方面。v1 基于 MyGo v0.11.1 的立即模式（`c *ui.Context`、`*T` 绑定、链式样式），
> API 自 1.0 冻结；本台账记录可独立验收、可回退的对齐切片，不把尚未实现的项目写成完成。
>
> 规范真源：antd 6.7.2（桌面 `antd`）视觉/交互/动效字段与源码。v2 的已完成审计（`main`
> 分支 `docs/design/20-ui-ux-audit-v2.md`，尤其 §9.7–§11）作为同规范的实现参照，不把 v2
> 的保留模式/信号 API 带入 release/v1。

## 1. 首轮基线盘点（2026-12-31）

- v1 `ant/`：`ElementTransition` / `.Transition(` 使用数为 0；仅 Carousel slide、Skeleton
  pulse、Modal / Drawer 入场共 5 处 `AnimateTo`。状态色（Button / Input / Select /
  Checkbox / Switch 等）在 v1 里逐帧根据 `Hovered()` / `Pressed()` / `Focused()` 计算并
  **直接换色**，没有 antd 的 CSS transition 补间。
- MyGo v0.11.1 已提供 `ui.ElementTransition`（`Transition`，Colors / Shadows / Position /
  Size / Enter / Exit）与 `Element.AnimateColor`。本分支不需要升级 MyGo 或使用 v2 的
  `style` / `ui.Animate` / 信号 API 即可实现同类效果。
- 首轮范围：先建立 antd 6.7.2 的公共缓动/时长（`internal/motion.go`），落地
  Button 与输入家族的状态色过渡；不宣称浮层进出场、Wave 或其余控件的完整动效已对齐。

## 2. 已落地切片

### Round 1（2026-12-31）：动效基础 + Button / 输入家族状态色过渡

- **公共曲线**：新增 `internal/motion.go`（移植 v2 已验证的数值）——CSS ease /
  ease-in-out / ease-out、antd `motionEaseInOut`、`EaseOutCirc`、`EaseInBack`、
  `EaseInQuint`、`EaseOutQuint`、`EaseOutBack`、`EaseInOutCirc`；`MotionFast/Mid/Slow`
  = 100/200/300ms `motionEaseInOut`，`MotionInput` / `MotionTextArea` = 复用
  `MotionMid` / `MotionSlow` 时长的 200 / 300ms CSS ease（Input 与 textarea 的
  `transition: all .2s / .3s`），以及浮层 zoom / slide 的入场曲线与 Collapse 的
  300ms CSS ease 常量。后续控件过渡直接复用这些 token。
- **Button**：`ant/button.go` 根节点挂
  `ui.ElementTransition{Duration: 200ms, Ease: EaseAntdInOut, Colors: true, Shadows: true}`
  补间背景、描边、阴影；v0.11.1 的 ElementTransition 不补间文字色，因此用
  `el.AnimateColor("ant.button.fg", fg, 200ms EaseAntdInOut)` 给文字与图标共用的前景色
  补间（默认描边按钮 hover 从 `colorText` 到 `colorPrimaryHover`，浅色主题实测
  `#1f1f1f → #4096ff`，80ms 有中间帧）。同一过渡/前景色也作用于按下（Pressed）
  与输入聚焦（Focused）状态；本轮像素回归直接断言的是 hover，pressed / focus 走同一
  实现路径但未另起子测。disabled / loading 的既有守卫不变；本轮未新增 ReduceMotion
  分支，按 MyGo v0.11.1 引擎行为 ReduceMotion 下颜色仍补间（见 §3）。
- **输入家族**：`ant/input.go` 给 `inputFrame`（TextInput / PasswordInput / SearchInput /
  TextInputBuffer 共用）与 NumberInput 挂 200ms `EaseCSS` 的描边/阴影过渡；TextArea
  与复用其外观的 TextAreaBuffer 按 textarea 源规则挂 300ms `EaseCSS`；
  SearchInput 右侧搜索按钮的背景/描边/阴影沿用 Button 的 200ms `EaseAntdInOut`，
  其图标前景色用 `btn.AnimateColor("ant.input.search.fg", fg, MotionMid())` 同步补间。
  默认 / 禁用 / 焦点颜色取值不改。
- **回归**：新增 `ant/uiux_motion_test.go` 8 个顶层测试，使用 v0.11.1 `ui.NewTester`
  的虚拟时钟 `Advance` 检查真实像素：
  - `TestUIUXMotionButtonHoverTransition`：主按钮底色 `#1677ff`，hover 首帧仍基色，
    80ms 中间帧（非端点），280ms 后 `#4096ff`，随后 `FramePending()==false`；
  - `TestUIUXMotionButtonTextHoverTransition`：默认按钮文字最深像素 80ms 为中间色、
    280ms 到 `#4096ff`（AnimateColor）；
  - `TestUIUXMotionInputHoverBorderTransition`：TextInput 外框 `#d9d9d9 → #4096ff`，
    80ms 中间帧、320ms 到位且不再请求帧；
  - `TestUIUXMotionTextAreaHoverTransition`：TextArea 300ms CSS ease，80ms 中间帧、
    320ms 到位；
  - `TestUIUXMotionTextAreaBufferHoverTransition`：TextAreaBuffer 同 300ms CSS ease，
    80ms 中间帧、320ms 到位；
  - `TestUIUXMotionNumberInputHoverTransition`：NumberInput 200ms CSS ease，80ms 中间帧、
    240ms 到位；
  - `TestUIUXMotionSearchInputButtonTransition`：SearchInput 实底搜索按钮 `#1677ff →
    #4096ff` 背景，80ms 中间帧、320ms 到位。
  - `TestUIUXMotionSearchInputButtonIconTransition`：SearchInput 搜索图标前景色在
    disabled 切换时首帧不变、80ms 中间色、240ms 到 `#b9b9b9`，随后不再请求帧。
  默认静态渲染不变（旧截图 golden 未改）。
- **独立审查**：首轮只读子智能体发现 1 条 P2（TextAreaBuffer 未接 textarea
  300ms 过渡，已补并加第 5 个独立测试）与 4 条 P3（SearchInput 图标 fg 未补间、
  pressed/focus 的文档口径、测试未钉时长/曲线、时长 token 未复用）。已用
  `btn.AnimateColor("ant.input.search.fg", …)`、`MotionInput` / `MotionTextArea`、
  文档范围校正与文字用例 settle 断言逐条修正；搜索图标另补 disabled 切换回归。
  复核确认无 P1/P2，最后一条可选 P3（图标测试覆盖）也已补上并复跑通过。
- **最终验证**：`gofmt -l .` 无输出；`go vet ./...`、`go run ./internal/check`、
  `golangci-lint run ./...`（0 issues）、`git diff --check` 通过；`go test -count=1 ./...`
  全绿（ant 8.991s、samples 52.046s、docs/tutorial 26.934s、gallery 8.650s、
  tools/docsite 13.892s 等）；`go test -count=1 ./gallery -run '^TestGalleryBaselines$'`
  通过，旧基线无改动。无头 Tester 未做真实桌面窗口人工验收（既有边界）。

### Round 2（2026-12-31）：Checkbox / Radio / Switch 状态色过渡

- **Checkbox**：`ant/checkbox.go::checkboxFace` 给 16px 方块挂
  `MotionCheckbox` 的 300ms `EaseCSS` Colors 过渡（antd checkbox/style index
  `transition: all 300ms`）。`Checkbox` / `CheckboxState` / `CheckboxGroup` 主框
  共用此 helper，方块背景/描边的 hover、选中、取消、半选（含配置切换）路径走
  过渡。半选中心 8px 子块与勾图标的出现/颜色（含 disabled 图标/点色）仍是硬切；
  勾/半选点的 scale/opacity 入场（antd 200ms EaseOutBack + 100ms delay）尚未做，
  继续列在 §3。
- **Radio**：`ant/checkbox.go::Radio` 外环/圆底挂 `MotionRadioRing` 的 200ms
  `EaseCSS` Colors+Shadows 过渡（antd radio/style/ index 外环 `transition: all
  200ms`）。内点 300ms EaseInOutCirc 的 scale/opacity 与 DrawOver 几何尚未做，
  继续列在 §3。
- **Switch**：`ant/switch.go::switchControl` 轨道挂 `MotionSwitch` 的 200ms
  `EaseCSS` Colors 过渡（已对照 `antd-6.7.2/package/es/switch/style/index.js:250`
  `transition: all ${motionDurationMid}` 未写 timing-function → CSS 默认 ease；
  ease-in-out 只用于 handle/inner 几何）；开启/关闭与 off hover 走同一轨道颜色目标。
  滑块位移、阴影变化（v2 的 Position/Shadow 项）尚未做，继续列在 §3。
- **回归**：`ant/uiux_motion_test.go` 追加 3 个顶层测试（文件累计 11 个）：
  - `TestUIUXMotionCheckboxStateColorTransition`：方块内部像素白 → `Advance(80ms)`
    后实测中间色
    ≈ `rgb(174 208 255)`（容差 ±2）→ 380ms `#1677ff`，最后无挂起帧；
  - `TestUIUXMotionRadioStateColorTransition`：外环内部像素白 → `Advance(80ms)`
    后实测中间色
    ≈ `rgb(121 177 255)`（容差 ±2）→ 280ms `#1677ff` 主色，最后无挂起帧；
  - `TestUIUXMotionSwitchStateColorTransition`：取打开前被滑块盖住、打开后露出的
    轨道像素，打开首帧 `#bfbfbf`、`Advance(80ms)` 后实测中间色 ≈
    `rgb(94 149 228)`（容差 ±2）、280ms `#1677ff`，最后无挂起帧（Round 4
    滑块开始运动后，采样点改到轨道顶边内沿 `y+1` 避开滑块遮挡，时序值不变）。
  三者均用 v0.11.1 虚拟时钟 `Advance`。中间色断言能抓住曲线或时长错配；新增
  `internal/motion_test.go` 固定全部时长/曲线 token 的归属（尤其 Switch = EaseCSS
  而非 EaseInOutCSS）。本轮像素回归直接断言的是 Checkbox 未选→选中、Radio
  未选→选中、Switch 关闭→打开；hover、反向取消、半选与 disabled 只由同一实现
  路径覆盖，未另设像素子测。这里的 `Advance(80ms)` 中值取自 Tester 该次推进的末帧
  （默认 60Hz 下约 66.7ms），不是 80ms 的理论进度值。默认静态帧与旧 golden 不变。
- **独立审查**：只读子智能体确认 P1=0，提出 1 条 P2（`MotionSwitch` 错用了
  `EaseInOutCSS`，antd 6.7.2 根规则缺省为 CSS ease）与 4 条 P3（测试未钉曲线、
  台账漏掉 Select 待办、Checkbox/测试覆盖措辞偏宽）。已改 `EaseCSS`、新增 token
  单测与 80ms 末帧中间色断言、恢复 Select 待办并收窄覆盖口径；复核确认 P1/P2=0，
  最后的采样时刻措辞修正也复跑通过。
- **最终验证**：`go test -count=1 ./...` 全绿（ant 6.592s、samples 58.709s、
  docs/tutorial 38.838s、gallery 7.089s、tools/docsite 18.473s 等）；
  `go test -count=1 ./gallery -run '^TestGalleryBaselines$'` 通过；`gofmt -l .`
  无输出，`go vet ./...`、`golangci-lint run ./...`（0 issues）、
  `go run ./internal/check`、`git diff --check` 通过。无头 Tester 未做真实桌面
  窗口人工验收（既有边界）。

### Round 3（2026-12-31）：Checkbox 勾 / 半选点与 Radio 内点的几何动效

- **Checkbox 勾**：`ant/checkbox.go::checkboxFace` 常驻勾图标。入场缩放
  `Scale 0→1`（200ms `EaseOutBack` + 100ms 延迟）、退场缩放 `1→0`
  （100ms `EaseInBack`），均走 `AnimateTo→Scale`；透明度另走
  `AnimateTo→Opacity`：入场与缩放同为 `MotionCheckboxCheck`，退场为 antd
 基础规则单独声明的 `opacity 100ms`（未写 timing-function → CSS 默认 ease，
  `MotionCheckboxMarkFade`）。`checkbox/style/index.js:84,137` 的 `all` 与
  `opacity` 两条 transition 因此都对齐。未用 `ElementTransition.Enter/Exit`：
  v0.11.1 的 `Motion.Opacity` 超调不钳制，实测半选退场 20ms 会出现更暗的
  `rgb(0,106,255)` 帧；`AnimateTo→Opacity` 则自带 0..1 钳制。Scale 也不用
  `Pose`：Pose 只有一条 Easing，且 `CheckboxGroup` 首次同步需要用 `Jump`
  立即落位（见下）。
- **Checkbox 半选点**：8×8 中心点入场/退场，缩放 `0↔1` 为 100ms
  `EaseInBack`（`AnimateTo→Scale`，隐藏态精确为 antd 的 `scale(0)`），透明度为 100ms CSS 默认 ease
  （`AnimateTo→Opacity`），与基础 `::after` 规则一致。常驻点放在覆盖内容盒的
  绝对层里（内容盒 `t.Space(4)-2`），避免常驻勾与点同时参与流式布局时把勾
  挤偏。勾仍是 Box 的流式居中子节点，静态位置与旧 golden 一致。
- **Radio 内点**：由外环的 `DrawOver` 手绘改为 `dot.Children` 内 6px 圆点，
  走 `300ms EaseInOutCirc` 的 Scale/Fade；`v0.11.1` 把 `Scale 0` 当作默认 1，
  以 `0.01` 近似 antd 的 `scale(0)`。退场同样 300ms；未选/禁用时圆点处于
  `Fade 1`，禁用点色始终用 `colorTextDisabled`。外环颜色仍是 Round 2 的
  200ms CSS ease。
- **CheckboxGroup 首次同步**：主框状态由上一帧子项列表推导（首帧 `items`
  为空 → 先按未选画，第二帧才拿到初始 true/false）。本轮在组内加
  `motionReady` Local：第一次拿到非空 items 的那帧对两个标记用 `Jump` 立即
  落位、不补间；方框仍注册 Round 2 的 Colors Transition，但同步帧传
  `Duration: -1`（立即显示）。这样首帧仍不补间，又保留 transition 记录，
  “同步后下一帧立刻改状态”不会被 v0.11.1 当 fresh 直接跳色，第一次真实
  状态变化仍有 300ms 补间。否则固定时钟截图会停在 off 且持续请求帧（全量
  发现的 `select-20`/`select-42` golden 回归即此）。回归新增全选初始分支
  （内部底色点 x+4,y+2 立即 `#1677ff`）及“同步后不加空帧、立即 mixed→on”
  的 80ms 非端点色断言。
- **退场中重新勾选**：v0.11.1 `AnimateTo` 的 `Delay` 会让旧退场在延迟期间
  继续走完；antd/CSS 的 `transition-delay` 冻结切换瞬间值。`checkboxMarkMotion`
  用上一帧勾/半选目标的 Local 检测“刚变为带 Delay 的入场”，先 `Jump` 刚
  读到的当前 scale/opacity，再挂带回 100ms Delay 的 `AnimateTo`，使快速
  双击不出现“先消失再入场”。
- **回归**：`ant/uiux_motion_test.go` 追加 5 个顶层测试（文件累计 16 个：
  Round 1 8 + Round 2 3 + Round 3 5），全部用虚拟时钟像素：
  - `TestUIUXMotionCheckboxCheckTransition`：入场 `Advance(80ms)` 时勾仍与
    底色同色（100ms 延迟未开始）；130ms 为 `rgb(116 174 255)`；280ms 仍在
    中间态；380ms `rgb(208 228 255)`、底色 `#1677ff`、`FramePending=false`。
    退场首帧保留勾、20ms `rgb(140 188 255)`、100ms 与底色同色、400ms
    双白且无挂起帧。
  - `TestUIUXMotionCheckboxMixedTransition`：半选点 70ms
    `rgb(228 239 255)`、100ms `#1677ff` 且 settle；退场 50ms
    `rgb(209 228 255)`、100ms 白且无挂起帧。
  - `TestUIUXMotionRadioDotTransition`：选中 140ms 中心 `rgb(138 187 255)`
    （环底 `rgb(36 127 255)`）、320ms 中心白且环主色、无挂起帧；改选 80ms
    中心 `rgb(248 251 255)`（环底 `rgb(181 212 255)`）、320ms 双白、无挂起帧。
  - `TestUIUXMotionCheckboxGroupStartupSettled`：初始 `a=true,b=false` 的组
    首次 `tt.Frame()` 后 `FramePending=false`、主框中心立即 `#1677ff`；
    `a=true,b=true` 的全选组同样立即落位底色 `#1677ff`（取 x+4,y+2 内部点）；
    两者再 `Frame()` 均无挂起帧。第三子测在同步后不插空帧立刻把 b 改为
    true，`Advance(80ms)` 底色为非端点中间色（验证首次真实变色仍补间）。
  - `TestUIUXMotionCheckboxRetoggleDuringExit`：退场 60ms 时重新勾选，再过
    50ms 勾仍可见（不被旧退场走完）；settle 后回到 `rgb(208 228 255)` /
    底色 `#1677ff` 且无挂起帧。
  `TestUIUXMotionRadioStateColorTransition` 中 280ms 只保证外环颜色到位；
  新增内点后把 `FramePending` 断言移到 380ms。`internal/motion_test.go`
  现为 17 个时长/延迟/曲线 token 子测（含 `MotionCheckboxMarkFade`）。像素
  回归直接断言 Checkbox 未选→选中、半选入/出、Radio 选中/改选与
  CheckboxGroup 首次同步；Checkbox `CheckboxState` 的其他入/出方向仍由同一
  Scale/透明度实现路径覆盖，未逐一另设像素子测。默认静态帧与旧 golden 不变。
- **独立审查**：只读子智能体多轮复核。全量样例先暴露 CheckboxGroup 首次同步
  请求帧（`select-20`/`select-42` 基线回归）；审查随后指出 2 条 P2（全选初始
  的方框颜色仍补间、退场中 100ms 内重勾会让旧退场先走完）与 3 条 P3（测试旧
  注释、隐藏 Scale 0.3 近似、Wave 待办 bullet）。已改为同步帧负 Duration 的
  Transition 注册 + Local 目标变化冻结，并把隐藏 Scale 精确为 0；最终复核
  P1/P2/P3 均清零。
- **最终验证**：`go test -count=1 ./...` 全绿（ant 10.525s、samples 60.263s、
  docs/tutorial 27.839s、gallery 13.106s、tools/docsite 17.751s 等）；
  `go test -count=1 ./gallery -run '^TestGalleryBaselines$'` 通过；`gofmt -l .`
  无输出，`go vet ./...`、`golangci-lint run ./...`（0 issues）、
   `go run ./internal/check`、`git diff --check` 通过。无头 Tester 未做真实
  桌面窗口人工验收（既有边界）。

### Round 4（2026-12-31）：Switch 滑块位移、阴影与禁用透明度过渡

- **handle 几何/阴影**：antd 6.7.2 Switch 根轨道是 `transition: all 200ms`
  （缺省 CSS ease，Round 2 已做），而 `.ant-switch-handle` 及其 `::before`
  是 `transition: all 200ms ease-in-out`（`switch/style/index.js:123,134,140`）：
  左右位移与阴影都随 200ms 几何曲线。新增 `MotionSwitchHandle`（200ms
  `EaseInOutCSS`）；`ant/switch.go::knobEl` 给滑块挂 `ElementTransition`
  `Position+Shadows`，`Key("ant.switch.handle")` 保持节点身份——checked /
  unchecked children 使子元素顺序互换时，若按位置匹配会变成“新滑块直接到终点”。
- **disabled/loading 与阴影**：antd 的 `&.ant-switch-loading, &.ant-switch-disabled`
  规则里 `'*': { boxShadow: 'none' }` 编译为 `.ant-switch-disabled *`，不匹配
  handle 的 `::before`；实测 Chrome computed style 在 disabled/loading 仍是
  `0 2px 4px 0 rgba(0,35,11,.2)`。v1 之前与 v2 注释都误把禁用把手阴影去掉，
  本轮恢复所有状态都画 `internal.HandleShadow(t)`。真正变化的是 root
  opacity 1→0.65，它属于 root 的 `transition: all 200ms`（CSS ease）：
  `AnimateTo("ant.switch.root.opacity", 0.65|1, MotionSwitch)` 得到 `faded`，
  仅当 `faded < 1` 时 `track.Opacity(faded)`（启用态保持默认 1，不额外套层，
  避免无关像素取整），取代原来的静态 `.Opacity(0.65)`。
- **回归**：`ant/uiux_motion_test.go` 追加 2 个顶层测试（Round 4 2 个，文件
  累计 18 个 = 8+3+5+2）：
  - `TestUIUXMotionSwitchHandleTransition`（default / with children / small
    三子测）：取轨道中心上方 1px 行最长的近白连续段作滑块左右缘（中心行在
    带 children 反向 80ms 会与“关”字白笔画合并为 41..62；上移 1px 同一
    时刻是干净圆段 41..57）。off 左缘 26 → 打开首帧仍在 26 → `Advance(80ms)`
    在 26→48 中间 → 200ms 到 48 且无挂起帧；带
    `SwitchCheckedChildren("开")/SwitchUncheckedChildren("关")` 时同样。关闭
    反向 80ms 中间、200ms 回 26；`Size(Small)` 子测实跑同一路径。
  - `TestUIUXMotionSwitchDisabledTransition`：禁用首帧 root opacity 仍未变；
    +100ms 顶边底色 `rgb(209 209 209)`、阴影点 `rgb(194 197 195)`；+200ms
    顶边 `rgb(213 213 213)`、阴影点 `rgb(200 202 200)`（若阴影被去掉会是
    213）且 settle；重新启用 +100ms `rgb(195 195 195)` / `rgb(176 180 177)`；
    +200ms 回到 `#bfbfbf` / `rgb(170 174 171)`、无挂起帧。
  - Round 2 的 `TestUIUXMotionSwitchStateColorTransition` 仍断言轨道底色
    200ms CSS ease 的 94→22 中间色；采样点改为顶边内沿。
- **边界**：本次只做 handle 位移与阴影、disabled/loading 的 root opacity；
  antd 的 inner 文字 padding/margin 滑动、按下时 `::before` 的 `-30%` 拉伸
  仍未做，留在 §3。`internal/motion_test.go` 升至 18 个 token 子测（新增
  `MotionSwitchHandle`）。禁用态恢复 handle 阴影会改变相关示例截图，基线
  已更新 12 张（select-14/15/25 × 四主题；详见以下验证节）。
- **独立审查**：只读子智能体核对 antd 6.7.2 的真实 SSR CSS / Chrome computed
  style，纠正了 disabled/loading handle 阴影的旧误配：`.ant-switch-disabled *`
  不命中 `::before`，阴影始终保留；root opacity 1↔0.65 才属 root 的
  `all 200ms` ease。本轮恢复 handle 阴影、给 root opacity 加
  `AnimateTo→Opacity`，并更新 12 张禁用/加载 Switch 截图基线。其余复核指出
  且已修：旧 Switch 注释、opacity 守卫文档、带文字时中心行白段与文字合并的
  采样 helper（改为中心上方 1px）、Small 实跑子测、验证节。最终 P1/P2/P3
  清零。
- **最终验证**：`go test -count=1 ./...` 全绿（ant 10.936s、samples 73.277s、
  gallery 10.193s、docs/tutorial 64.782s、tools/docsite 29.775s 等）；
  `go test -count=1 ./gallery -run '^TestGalleryBaselines$'` 通过；`gofmt -l .`
  无输出，`go vet ./...`、`golangci-lint run ./...`（0 issues）、
  `go run ./internal/check`、`git diff --check` 通过。12 张禁用/加载 Switch
  截图基线（`samples/testdata/golden/controls/select-14/15/25-*`）已更新并全量
  通过。无头 Tester 未做真实桌面窗口人工验收（既有边界）。

### Round 5（2026-12-31）：Segmented 状态色、文字过渡与滑动选中 thumb

- **规范依据**：antd 6.7.2 `segmented/style/index.js:76-121` 给
  `.ant-segmented-item` 声明 `transition: color 200ms`，给 `::after` 声明
  `opacity/background-color 200ms`（都未写 timing-function → CSS 默认 ease）；
  未选中默认文字色 `itemColor = colorTextLabel = colorTextSecondary`（0.65），
  hover / active 的 `itemHoverColor` 与选中 `itemSelectedColor` 是
  `colorText`（0.88）；
  未选中项 hover 的 `::after` 底色是 `itemHoverBg = colorFillSecondary`，按下是
  `itemActiveBg = colorFill`，选中项不参与该底色规则（`:not(selected)`）。
  选中 thumb 的 `transform / width` 才是 300ms `motionEaseInOut`
  （`:198-201`），底为 `itemSelectedBg = colorBgElevated`。
- **状态色**：新增 `MotionSegmentedItem`（200ms `EaseCSS`）；`ant/segmented.go`
  从首帧起给非禁用 item 无条件接 `ui.ElementTransition{Colors: true}`（否则
  启动仅 1 帧后的首次 hover 没有前帧可补间）；未选中项按
  `Hovered()/Pressed()` 写 `FillSecondary` / `Fill`（Pressed 优先），选中项
  不铺 hover 底色。文字色另用 `it.AnimateColor` 走同一条 200ms CSS ease：
  未选中默认 `t.TextMuted`（0.65），hover / pressed / 选中为 `t.Text`（0.88）。
  之前 v1 非禁用项一律 `t.Text`，把默认未选中文字画成了 0.88；v2 审计也把它
  登记为遗留边界，本轮补齐并有意更新相关静态基线（见下）。
- **滑动 thumb**：选中底不再直接画在 item 上，而是 `group.Draw`（在容器背景
  之上、子项文字之下）按选中项的真实 bounds 画 `p.Shadow` + `p.Fill`；
  `group.AnimateTo("ant.segmented.thumb.x"/".w", ...)` 用新增
  `MotionSegmentedThumb`（300ms `EaseAntdInOut`）从旧几何滑到新几何。item
  用 `Key("ant.segmented.item.N")` 保持身份，第 2 帧起可读到上一帧 bounds。
  首帧尚无 bounds 时用 `item.Draw` 画同样的阴影+底色作回退（不写 item
  Background，避免与颜色 Transition 的初始目标冲突）；下一帧由 group.Draw
  thumb 接管，首两帧逐像素相同。选中变化才 `AnimateTo` 补间（含反向、不同
  标签宽度的 x+w）；若真实首帧后立即改选中（此前尚无 bounds/通道），先用
  上一帧旧选中项 bounds `Jump` 建立旧 thumb 起点，再补向新目标。同一选中下
  用 `ui.Local` 记下 Size/密度/字号/行高/字体/
  内边距/labels 等几何输入，变化时 `Context.AnimationFrame()` 请求下一帧，
  选中未变而目标变化用 `group.Jump` 即时重排（不误播 300ms 手势）。
- **回归**：新增 `ant/uiux_segmented_motion_test.go` 4 个顶层测试
  （`TestUIUXMotion*` 累计 22 个）：
  - `TestUIUXMotionSegmentedHoverPressedTransition`：未选中项 hover 底
    245→中间色→240；按下 80ms 实测 224（±2，CSS ease(0.4)=0.6825；若误用
    `motionEaseInOut` 约为 234）→240ms `#d9d9d9`；取消按下补回 240；
    选中项 hover 仍为白 thumb 且不请求帧；按下/取消不改变选中值；文字最深
    像素 86（TextMuted）→ hover 80ms 中间色 47 → 再 240ms 后（总 320ms）
    29（Text）；各过渡结束无挂起帧。
  - `TestUIUXMotionSegmentedThumbTransition`：初始 thumb 在「二零」→ 选到较宽
    「三百三」t=0 仍在旧段、150ms 未到新段右缘、300ms 旧段清空且新段白色；
    最宽行实测宽 50→57→64，断言 150ms 确在宽度的中间态；再反向选到较短的
    「一」t=0 仍在旧段、150ms 途中、300ms 落到新段，宽 64→约50→36；结束无
    挂起帧。
  - `TestUIUXMotionSegmentedStartupInteraction`（3 子测）：`NewTester` 构造
    时已 build/paint 首帧，测试不再额外 `tt.Frame()` 预热；首两帧逐像素相同；
    真首帧后直接 hover 也走 245→中间→240 并持续请求帧；真首帧后直接改
    selected 也从旧 thumb 出发（宽 36→51→64）用 300ms 到位。
  - `TestUIUXMotionSegmentedLayoutReflow`（3 子测）：选中不变，只改 Size /
    密度 / labels 宽度时，单次 rebuild 后 thumb 宽分别即时 50→54 / 50→42 /
    50→78，且不请求 300ms 补间（Jump 新几何，不停旧位置）。
  - `internal/motion_test.go` 新增 2 个 token 子测（累计 20 个），锁定
    Segmented item = 200ms CSS ease、thumb = 300ms motionEaseInOut。
- **截图基线**：默认未选中文字 0.88→0.65（colorTextLabel）是可见变化；只
  改文字像素的差异已逐项核实（bbox 全落在标签文字行，无几何/背景变化）。
  有意更新 12 张 Segmented 控件截图（select-05/29/34 × 4 主题组合）和 4 张
  Gallery 组合基线（light-standard / dark-standard / light-compact /
  dark-compact-largefont）；其余基线不变。
- **边界**：本轮不改 Segmented 禁用态的既有静态 item 底色/描边分支，也尚未
  补 Toggle / ToggleGroup 状态色；它们留 §3，不声称完成。
- **独立审查**：只读子智能体对照 antd 6.7.2 源码与外部探针，首轮指出 3 个
  P2：启动首帧后才注册颜色 Transition（首次 hover 无补间）、同选中布局
  变化只读上一帧 bounds（可能停旧几何）、默认未选中文字色及 200ms color
  过渡缺失；另有 2 个 P3：width 中间态断言不足、文档“首次落位/无需补间”
  过强。已全部修正：无条件从首帧挂颜色 Transition、文字用 AnimateColor
  从 TextMuted 0.65→Text 0.88；几何 signature + `AnimationFrame` 下一帧
  Jump（选中未变）或 AnimateTo（选中变化，真首帧无通道时先用旧选中项
  bounds Jump 建起点）；width 正反向中间值断言；文档口径重写。最终复核
  P1/P2=0，仅剩补本验证/审查节的 P3，现已补齐；16 张 golden 经独立逐像素
  核实差异只在标签文字带（alpha 均不变），无几何/背景变化。
- **最终验证**：`go test -count=1 ./...` 全绿（ant 14.492s、samples 76.495s、
  gallery 15.723s、docs/tutorial 36.053s、internal 3.932s、tools/docsite
  20.165s 等）；控件截图与 Gallery 基线测试通过；`gofmt -l .` 无输出，
  `go vet ./...`、`golangci-lint run ./...`（0 issues）、
  `go run ./internal/check`、`git diff --check` 通过。16 张预期基线已更新
  （12 control + 4 Gallery），其余 1400 张控件基线未变。无头 Tester 未做真实
  桌面窗口人工验收（既有边界）。

### Round 6（2026-12-31）：Toggle / ToggleGroup 状态色与 200ms 过渡

- **规范依据**：antd 6.7.2 `radio/style/index.js:282` 给
  `.ant-radio-button-wrapper` 声明 `transition: color, background-color,
  box-shadow 200ms`（未写 timing-function → CSS 默认 ease）；**只有这三项**，
  `border-color` 不在 transition-property，checked 的 `::before` 主色接缝
  也没有自身 transition，应即时取目标色。`:384-387`
  的 `&:hover { color: colorPrimary }` 对未选中项只改文字；`:395-419` 的
  checked 项为 `colorPrimary` / `borderColor: colorPrimary` /
  `background: buttonCheckedBg = colorBgContainer`，其 hover / active 的
  文字、描边与 `::before` 主色接缝分别为 `colorPrimaryHover` /
  `colorPrimaryActive`。v2 把单个 Toggle 映射为 solid checked（主色实底 +
  反白字，hover / active 换底色），ToggleGroup 当前只暴露 outline 形态；
  v1 按 antd 的 transition-property 严格拆分（v1 没有 ToggleGroupSolid
  API，见边界）；v2 的 `Colors: true, Shadow: true` 会把描边/接缝也补间，是它的
  既有近似，本轮 v1 不沿用该近似。
- **公共 token**：新增 `MotionRadioButton`（200ms `EaseCSS`）；
  `internal/motion_test.go` 新增 1 个子测（累计 21 个）。
- **Toggle**：非禁用态用 `AnimateColor` 分别补间背景（`ant.toggle.bg`）与
  文字（`ant.toggle.fg`），各 200ms CSS ease；描边不算过渡属性，直接取目标
  色。选中实底当前主色 → hover `HoverColor`（#4096ff）→ 按下
  `ActiveColor`（#0958d9），按下覆盖 hover；描边目标跟底色同色但立即切换；
  未选中 hover/pressed 只把文字变主色，描边保持 `t.Border`（修掉旧实现
  hover 时把描边误改成主色）。点击从关到开也先保持旧白底再过渡，再点关回
  白底同样补间。禁用分支保持既有静态绘制，不接过渡。
- **ToggleGroup（outline）**：未选中保持 `Surface` / `Border` / `Text`，
  hover 或 pressed 只把文字变 `Accent`（200ms）；选中项底色仍 `Surface`，
  文字默认 `Accent`，hover → `HoverColor`，按下 → `ActiveColor`，文字由
  `AnimateColor` 走 200ms CSS ease。描边与非首项左侧
  `Shadow(-1, 0, 0, 0, seam)` 接缝按 antd 直接切到目标色（`Accent` /
  `HoverColor` / `ActiveColor`，不补间）。选中切到另一项时旧描边直接回
  `t.Border`、新描边直接到主色，新选中文字从 `Text` 用 200ms 淡入主色。
- **回归**：新增 `ant/uiux_toggle_motion_test.go` 2 个顶层测试、8 个子测
  （`TestUIUXMotion*` 累计 24 个），都从 NewTester 构造首帧直接交互：
  - `TestUIUXMotionToggleStateColorTransition`（3 子测）：选中实底
    `22,119,255 → 51,140,255@80ms → 64,150,255`；按下
    `26,108,229@80ms → 9,88,217`；取消 `47,130,243@80ms → 64,150,255`；
    未选中文字 `31,31,31 → 25,91,184@80ms → 22,119,255` 且底为白、描边
    保持 217；点击关→开 `255,255,255 → 125,183,255@80ms → 64,150,255`
    （仍 hover），再点开→关 `64,150,255 → 194,222,255@80ms → 255`；每段
    检查选中值、结束无挂起帧。
  - `TestUIUXMotionToggleGroupStateColorTransition`（5 子测）：未选中
    hover / direct pressed 文字同上且底保持白；选中文字
    `22,119,255 → 51,140,255@80ms → 64,150,255`，按下
    `26,108,229@80ms → 9,88,217`，取消 `47,130,243@80ms → 64`；描边在
    hover/pressed 直接是 `64,150,255` / `9,88,217`（不补间）；选中中间项
    左侧接缝也直接取这些目标色；真实点击「中」并移开指针后，旧描边直接
    217、新描边直接主色，新文字 `31→25,91,184@80ms→22,119,255`，结束无
    挂起帧。
- **独立审查**：两轮只读复核最终 P1/P2=0。首轮指出 3 条 P3：最初用 v2 的
  `Colors: true, Shadow: true` 误把描边/接缝也补间（已按 antd
  transition-property 改为只补背景/文字，描边/接缝即时）；ToggleGroup
  既有 `ToggleBase` 键盘/ARIA/重复点击 OnChange 缺口未登记（已补 §3）；
  取消按下、未选中 pressed 与真实点击选择缺断言（已补 Toggle 开↔关、
  ToggleGroup cancel、未选中直接按下及真实点击切换断言）。第二轮确认
  strict 实现/断言/计数通过，仅剩二处文字 P3（v2 字段名应为 `Shadow`、
  CHANGELOG 点击顺序应为关→开→关），已修。审查外部探针另确认选中 1→2
  旧接缝清除、hover 退出颜色/FramePending 正确（未另设子测）。
- **边界**：v1 1.x API 冻结只增不删，`ToggleGroup` 仍只有 outline，未新增
  v2 的 `ToggleGroupSolid`；禁用/焦点等其他既有分支本轮不改。静态默认色
  未变，1412 张控件截图与 Gallery 基线全部保持原样，本轮没有 golden 更新。
- **最终验证**：`go test -count=1 ./...` 全绿（ant 10.286s、samples 67.718s、
  gallery 8.432s、docs/tutorial 40.759s、internal 0.956s、tools/docsite
  20.790s 等）；
  `gofmt -l .` 无输出，`go vet ./...`、`golangci-lint run ./...`（0 issues）、
  `go run ./internal/check`、`git diff --check` 通过；1412 张控件截图与
   Gallery 基线全部保持原样。无头 Tester 未做真实桌面窗口人工验收（既有边界）。

### Round 7（2026-12-31）：ToggleGroup 的 radiogroup / 键盘 roving / OnChange 语义

- **背景**：Round 6 独立审查发现 ToggleGroup 仍是普通 `Row` + 逐项
  `ToggleBase`：三项 role 都是 togglebutton、三个 Tab 停留点、Right 无效；
  再次点击已选中项仍触发 OnChange（v2 只在真正换项时回调）。v2 用
  `ui.SegmentedBase`，v0.11.1 同样提供该原语（`ui/toggle.go:104-141`）：
  `Track` 是 `RoleRadioGroup` + `FocusGroup(Horizontal|Vertical)` +
  `groupSelects`，`Segment(i)` 是 `RadioBase`（`RoleRadio`，Checked 跟
  `*selected`），`Track.Changed()` 只在真正换值时置位。
- **实现**：`ant/segmented.go::ToggleGroup` 改为
  `parts := ui.SegmentedBase(c, selected, len(labels))`，
  `group := parts.Track` 后应用原有 outline 外观；每项用
  `parts.Segment(i)` 替代 `ui.ToggleBase(c, new(bool))`，删除逐项
  `Clicked()` 手动写值/回调，末尾统一 `applyControl(group, cfg)` 读取
  Changed 并在实际换值时触发 `OnChange`。原 200ms 文字过渡、即时描边/
  接缝配色、disabled 静态绘制不变。v0.11.1 `SegmentedBase` 会把越界
  `*selected` 夹到 `[0,n-1]`，但 v2 main 不夹、旧 v1 ToggleGroup 也不夹；
  ToggleGroup 在调用后、`parts.Segment(i)` 前恢复原值，保留旧 v1 的
  无效下标 → 无选中项语义，不静默改写调用方状态、不触发 OnChange。
- **回归**：新增 `ant/uiux_togglegroup_a11y_test.go` 2 个顶层测试（不属于
  动效计数，`TestUIUXMotion*` 仍 24、token 仍 21）：
  - `TestUIUXToggleGroupKeyboardAndAria`：`RoleRadioGroup "对齐"` +
    三项 `RoleRadio` Checked 正确，不存在 `RoleToggleButton`；Tab 顺序
    前 → 选中「左」 → 后 → 前，Shift+Tab 回「左」；Right 1→2→0（循环）、
    Left→2、Home→0、End→2，每一步 focus 跟随选中且 OnChange 恰 +1；
    End 后 Tab 离开，Shift+Tab 回「右」；重复点击「右」不改值/不回调，
    点击「中」改为 1 且回调恰 +1、ARIA Checked 更新；随后设 `selected=-1`
    仍保持 -1、三个 radio 全未选且不回调，再点击「右」恢复为 2 并回调 +1。
  - `TestUIUXToggleGroupDisabledAndOutOfRange`：禁用组仍有 Disabled
    radiogroup 与 Disabled 选中 radio，Tab 直接 前→后→前，点击不改变
    selected/calls；`selected=-1`/`99` 被保持原值、全部 radio 未选、
    不触发 OnChange。
- **边界**：`ToggleGroupSolid` 仍未在 v1 暴露（见 §3）。本轮新确认
  `ant.Segmented` 也仍是普通 `ButtonBase`：role=button、三个 Tab 停留点、
  Right 不换值（探针实测）；与 v2 用 SegmentedBase 的 radiogroup/方向键
  仍不同，登记 §3 留独立切片（它带 Keyed bounds 与自绘 thumb 动画，不与
  本轮 ToggleGroup 混做）。静态截图/Gallery 基线全部未变。
- **独立审查**：只读子智能体核实唯一 P3——我最初据 v0.11.1
  `SegmentedBase` 的夹取行为误写成“v2 同语义”，而 v2 main 与旧 v1
  `ToggleGroup` 都不夹越界 `*selected`。已修：保存原值并在
  `SegmentedBase` 返回后、`parts.Segment(i)` 之前恢复，保留旧 v1
  “越界→无选中项”且不改写调用方、不回调；测试覆盖启用/禁用组 -1/99
  与启用组再点击恢复。审查另实测 Space/Enter、Tab roving、Changed
  单次回调（含 Fieldset/Collapsible 构建中）、disabled、Segmented 新
  §3 缺口结论均正确，最终 **P1/P2/P3=0**。
- **最终验证**：`go test -count=1 ./...` 全绿（ant 8.079s、samples 84.702s、
  gallery 11.099s、docs/tutorial 44.816s、tools/docsite 29.191s、internal
  1.702s 等）；
  `gofmt -l .` 无输出，`go vet ./...`、`golangci-lint run ./...`（0 issues）、
  `go run ./internal/check`、`git diff --check` 通过；1412 控件截图与 Gallery
  基线不变。无头 Tester 未做真实桌面窗口人工验收（既有边界）。

### Round 8（2026-12-31）：Segmented 的 radiogroup / 键盘 roving / OnChange 语义

- **背景**：Round 7 新探到 `ant.Segmented` 仍是普通 `ButtonBase`：每项
  role=button、三个 Tab 停留点、Right 不换值、每次点击都已选项也会
  OnChange。v2 的 Segmented 用 `ui.SegmentedBase`，v0.11.1 也提供该原语
  （`ui/toggle.go:104-141`）：Track 是 `RoleRadioGroup` + `FocusGroup` +
  `groupSelects`，`Segment(i)` 是 `RadioBase`（`RoleRadio`、Checked 跟
  `*selected`），`Track.Changed()` 只在真正换值时置位。
- **实现**：`ant/segmented.go::Segmented` 改用
  `parts := ui.SegmentedBase(c, selected, len(labels))`，`group` 取
  `parts.Track` 后施加原有 antd 轨道样式；每项用 `parts.Segment(i)` 替代
  `ui.ButtonBase(c)`，删除逐项 `Clicked()` 手动回写 `*selected`/`cfg.onChg()`，
  末尾统一 `applyControl(group, cfg)` 读取 Changed。`parts.Segment(i)` 的
  RadioBase 已初始化 widget，不能再 `.Key`，因此在构造前调用同一构建上下文的
  `c.Key("ant.segmented.item."+fmt.Sprint(i))`，由 coreRadioBase 消费；
  Round 5 的 keyed bounds/thumb 通道与原有 200ms 颜色/文字过渡、300ms thumb
  位移及布局重排全部保持。v0.11.1 `SegmentedBase` 会夹取越界 `*selected`，但
  v2 main 与旧 v1 Segmented 都不夹：保存原值，在 `SegmentedBase` 返回后、
  `parts.Segment(i)` 之前恢复，保持旧 v1“无效下标 → 无选中项”、不改写调用方、
  不回调。`group.Disabled(true).DimDisabled(false)` 提前到构建子项之前，让子
  radio 继承 Disabled 并保留既有显式禁用配色（末尾调用仍幂等保留）。
- **回归**：新增 `ant/uiux_segmented_a11y_test.go` 3 个顶层测试（不属于动效计数，
  `TestUIUXMotion*` 仍 24、token 仍 21）：
  - `TestUIUXSegmentedClickOnChangeAndThumbTransition`：真实点击「三百三」
    写入 selected=2、OnChange 恰 +1，启动 300ms thumb；t=0 仍在旧段、
    150ms 处于新旧之间、300ms 落到新段且无挂起帧（确认真实 RadioBase
    输入路径仍保留 Round 5 动画）。
  - `TestUIUXSegmentedKeyboardAndAria`：`RoleRadioGroup "视图"` + 三项
    `RoleRadio` Checked 正确，无普通 button/togglebutton；Tab 前 → 选中
    「左」→ 后 → 前，Shift+Tab 回「左」；Right 1→2→0（循环）、Left→2、
    Home→0、End→2，每步 focus 跟随且 OnChange 恰 +1；End 后 Tab 离开、
    Shift+Tab 回「右」；重复点击「右」不改值/不回调，点击「中」改 1 且
    回调 +1、ARIA Checked 更新；启用组 selected=-1 保持原值、全部未选、
    不回调，点击「右」恢复为 2 并回调 +1；启用组 selected=99 连续两帧
    保持原值、全部未选、不回调。初始越界时第 2 个 Tab 落「左」，Enter
    激活并回调一次、Right 换值、Enter 对已选项不重复回调、Left 换回；
    重置越界后焦点仍在「左」，Space 同样能激活并回调一次。
  - `TestUIUXSegmentedDisabledAndOutOfRange`：禁用组仍有 Disabled radiogroup
    与三项全 Disabled 的 radio（仅选中「左」Checked），Tab 前→后→前 跳过
    整组，点击不改值/不回调；`selected=-1`/`99` 保持原值、全部 radio
    未选、不触发 OnChange。
- **边界**：`ToggleGroupSolid` 等 §3 候选未做；Segmented 禁用态仍沿用既有
  item 静态底色/描边分支，本轮不把它改成统一 thumb 绘制，也不声称已对齐。
  静态截图/Gallery 基线保持原样，无 golden 更新。
- **独立审查**：只读子智能体核对 v0.11.1 `SegmentedBase`/`RadioBase` 的
  Changed→afterInput→Track 单次回调、`c.Key` 由首个 `coreRadioBase` 的
  `coreRow` 消费、越界恢复与 Disabled 继承；临时探针验证 Enter/Space
  激活未选项、启用组 99、三项 Disabled 与连续点击只在换值时回调，也确认
  旧的键盘/禁用测试在 HEAD 实现上失败（非假过）。首轮唯一 2 条 P3 为测试
  覆盖建议（未断言 Enter 激活未选项；未查非选中 radio Disabled/启用 99），
  已补断言并复核关闭；最终 **P1/P2/P3=0**。
- **最终验证**：`go test -count=1 ./...` 全绿（ant 13.714s、samples 56.904s、
  gallery 11.207s、docs/tutorial 30.571s、tools/docsite 18.345s、internal
  0.666s 等），
  `go test -count=1 ./gallery -run '^TestGalleryBaselines$'` PASS；
  `gofmt -l .` 无输出，`go vet ./...`、`golangci-lint run ./...`（0 issues）、
  `go run ./internal/check`、`git diff --check` 通过；`samples/testdata/golden`
  与 `gallery` 基线文件无 diff。新增 3 个顶层测试、`TestUIUXMotion*` 24 个、
  token 子测 21 个。无头 Tester 未做真实桌面窗口人工验收（既有边界）。

### Round 9（2026-12-31）：Switch 按下 handle 的 -30% 拉伸

- **背景**：antd 6.7.2 `switch/style/index.js` 的 `switchHandleActiveInset`
  为 `'-30%'`；非禁用态 `:active` 把 `.ant-switch-handle::before` 的
  `inset-inline-end/start` 从 0 改到 -30%，只向轨道内侧拉长白底，且
  `handle`/`::before` 的 `all 200ms ease-in-out` 与 Round 4 共用
  `MotionSwitchHandle`。loading 在 antd Switch 中并入 mergedDisabled，也不
  触发 active。Round 4 已登记此缺口（§3），本轮只做这项 handle 按下动效。
- **实现**：`ant/switch.go::knobEl` 把原来直接画白底/阴影的 `k` 拆成固定
  滑块尺寸的外框（仍 `Key("ant.switch.handle")`、200ms Position 位移）与
  内层 `face`。`track.Pressed()` 且非禁用/加载时：关态令右 inset 目标
  `knob*0.30`、开态令左 inset 目标 `knob*0.30`，否则两侧均为 0。左右
  inset 分别走 `track.AnimateTo("ant.switch.handle.insetStart"/"insetEnd",
  target, MotionSwitchHandle)`（200ms ease-in-out）；`faceW = knob +
  insetStart + insetEnd`，外层固定逻辑 `AlignItems(Start)`，face 用逻辑
  `MarginStart(-insetStart)`（不是物理左 margin）同时实现扩展，LTR/RTL
  都与 antd 各自补间的两个逻辑 CSS inset 属性镜像一致：关态固定 inline
  start 边、开态固定 inline end 边。松开点击时 `on` 翻转、target 归 0，但
  两个 inset 从
  当前值各自收回：t0 保持按下末帧，不再因新 on 立刻翻锚点跳边（也覆盖
  按住期间换态的平滑换边）；到 200ms 回到新开关态的静止滑块。
  外层宽度始终是 knob，face 只是视觉溢出，不会改变轨道排版或文字位置。
  face 的宽度已由 `AnimateTo` 驱动，所以不再挂 `ElementTransition.Width`
  （实测二次插值会滞后，200ms 只到 18.7px）；face 保留 200ms Colors/Shadows
  Transition，disabled/loading 下 target=0 且不启动拉伸帧。移动白底/阴影到
  face 后，默认/禁用/加载静态像素与旧 golden 完全一致。
- **回归**：新增 `ant/uiux_switch_stretch_test.go` 1 个顶层
  `TestUIUXMotionSwitchPressedHandleStretch`、11 个子测：
  - `off_default`/`on_default`：按下 t0 仍 18px，80ms 中间宽，200ms 约
    1.3×（像素 18→20→23）；关态左缘固定、开态右缘固定；取消按下 t0 仍
    23px、80ms 中间、200ms 回到 18px 且无挂起帧；按下/取消都不改 on、不回调。
  - `off_small`/`on_small`：12px knob 同样 12→13→16、锚定方向与收回报真。
  - `label_active_nudge`（Round 9 原名 `label_stays_put`；Round 22 按 antd
    `:active` margin 改为默认 4px 微移）：handle 拉伸本身不把文字当静态
    内容挤动；新版断言按下 80ms 右移 1.3275、200ms 4、取消后回原。
  - `rtl_off_default`/`rtl_on_default`：RTL 下关态 handle 在右、固定右缘
    向物理左扩，开态在左、固定左缘向物理右扩；原宽→80ms 中间→200ms
    1.3×，再用取消按下收回（修掉物理左 margin 在 RTL 向外越界的问题）。
  - `release_click_off_to_on`/`release_click_on_to_off`：按住拉长 200ms
    后 `Release`（真实点击）：on 翻转、OnChange 恰 +1；t0 白底与按下末帧
    完全一致（不跳边/不瞬回），80ms 位移与收回均在中间，200ms 到新开关态
    静止位置且无挂起帧。
  - `disabled`/`loading`：按下不拉伸白底（disabled）、不启动挂起帧，on/calls
    不变。
- **边界**：Switch inner 的 padding/margin 文字滑动截至 Round 9 仍未实现，
  继续在 §3（Round 22 已对齐）；本轮不声称 inner 已对齐。`ToggleGroupSolid`、
  其他 §3 候选未做。
- **独立审查**：只读子智能体对照 antd 6.7.2 `switch/style/index.js` 的
  `-30%` inset、`:active`/disabled/loading 与 200ms ease-in-out；探针覆盖
  LTR/RTL、按压/取消、双向松开点击、按住中改 on/disabled、短按后松开与
  回程中再按，确认从当前值继续补间、无跳边、OnChange 恰一次。首轮实测
  1 条 P2：face 的物理左 margin 配合逻辑 AlignItems(Start) 在 RTL 开态
  按下时向轨道外侧扩展；已改逻辑 `MarginStart(-insetStart)`，新增 RTL
  两态与 label 80ms 中段断言（1 顶层/11 子测），复核 RTL 开态
  `254..271→254..276`、关态 `276..293→271..293`，LTR 逐字节不变；把
  新 RTL 测试放回物理 margin 快照会 FAIL。新测试在原 9 子测中有 7 个在
  HEAD 旧实现上 FAIL（disabled/loading 只保护既有 guard，非假过）。最终
  **P1/P2/P3=0**。
- **最终验证**：`go test -count=1 ./...` 全绿（ant 14.012s、samples 67.914s、
  gallery 12.694s、docs/tutorial 30.718s、tools/docsite 23.035s、internal
  1.803s 等）；`go test -count=1 ./samples -run '^TestControlScreenshots$'`
  PASS 39.122s、`go test -count=1 ./gallery -run '^TestGalleryBaselines$'`
  PASS 0.671s；`gofmt -l .` 无输出，`go vet ./...`、`golangci-lint run ./...`
  （0 issues）、`go run ./internal/check`、`git diff --check` 通过；
  `samples/testdata/golden` 与 `gallery` 基线文件无 diff。`TestUIUXMotion*`
  24→25 个、token 子测 21 个。无头 Tester 未做真实桌面窗口人工验收
  （既有边界）。

### Round 10（2026-12-31）：Select 触发器 hover / focus 的 300ms 状态色过渡

- **背景**：antd 6.7.2 `select/style/select-input.js:104` 给 `.ant-select`
  根节点 `transition: all 300ms`（未写 timing-function → CSS 默认 ease）；
  v2 已用 `selectTriggerMotion{300ms, EaseCSS}` + `Colors: true, Shadow: true`
  覆盖 Select 家族。v1 的 `ant/select.go::selectCore` 仍逐帧按 Hovered/Focused
  直接换描边与焦点阴影。本轮只补共享 `selectCore` 的
  `Select` / `SelectGrouped` / `SelectOf`，Multi/Search/Cascader/TreeSelect
  等其他触发器仍留 §3。
- **实现**：`internal/motion.go` 新增 `MotionSelectTrigger`
  （300ms `EaseCSS`），`internal/motion_test.go` 新增 1 个 token 子测
  （21→22）。`selectCore` 在原有描边/焦点光环代码之前给 `sel.Trigger`
  挂 300ms `ElementTransition{Colors: true, Shadows: true}`；状态优先级
  不变，hover 仍 `#4096ff`。独立审查实测发现 focus 原用
  `inputStatusColor`（hover 色阶，默认 #4096ff）而非 antd
  `activeBorderColor`/v2 的 `inputStatusBase` 主色：本轮顺带改为
  `inputStatusBase(t, controlStatus(cfg))`（默认 #1677ff，error/warning
  取各自 base），焦点 2px 10% 光环也取该主色。原有 `SelectOf`/
  `SelectGrouped` 都复用 `selectCore` 因而一并生效。静态默认/禁用/加载
  像素不变；修复 focus 主色后仅 16 张焦点态示例基线更新：
  `select-06/32/38/40`（下拉选择 / 下拉尺寸 / 可清除下拉 / 泛型下拉）×4
  主题组合；旧→新逐像素 diff 约 1990–2016px，都是旧 hover 色及其 10% 阴影
  变为主色及其 10% 阴影，形状/布局/文字不变；其余控件截图与 Gallery 不变。
  测试用 `WithoutFocusRing` 关掉 MyGo 自身自动 `FocusRing`，才可独立观察
  antd 的焦点 `box-shadow`。
- **回归**：新增 `ant/uiux_select_trigger_motion_test.go` 2 个顶层
  （`TestUIUXMotion*` 25→27）：
  - `TestUIUXMotionSelectTriggerHoverTransition`：描边 `#d9d9d9` → hover
    首帧仍基色 → 80ms 精确 CSS ease 中间色 `rgb(149 187 234)`（从
    217,217,217 → 64,150,255）→ 320ms `#4096ff` 且停帧；移出首帧仍终态、
    80ms `rgb(132 180 238)`、320ms 回 `#d9d9d9` 且停帧。
  - `TestUIUXMotionSelectTriggerFocusTransition`：Tab 聚焦后首帧描边仍
    `#d9d9d9`、焦点阴影仍白；80ms 描边 `rgb(130 173 234)`、阴影
    `≈rgb(244 249 255)`；300ms 描边 `#1677ff`、阴影
    `≈rgb(231 241 255)` 且停帧；Tab 到后置按钮离开后首帧保持终态，80ms
    描边 `rgb(109 163 238)`、阴影 `≈rgb(242 248 255)`，300ms 回基色/白
    且停帧。
- **边界**：只覆盖 v1 `selectCore` 的触发器，SelectMulti / SelectSearch /
  Cascader / TreeSelect 等的触发器状态色过渡仍未做（§3）。新观察到但本轮
  不顺手改的静态差异：v1 Select hover 把箭头从 `TextQuaternary` 改成
  `TextTertiary`，而 antd 6.7.2 `.ant-select-suffix` 恒为
  `colorTextQuaternary`；已记 §3。focus 的 `inputStatusColor →
  inputStatusBase` 色差已在上面修复，不属于遗留。
- **独立审查**：只读子智能体对照 antd
  `select/style/select-input.js:104` 的 `all 300ms`、`token.js` 的
  `hoverBorderColor=colorPrimaryHover` / `activeBorderColor=colorPrimary`
  与 v2 `selectTriggerMotion` 核对：300ms `EaseCSS` + Colors/Shadows 的
  实际变化属性覆盖正确，状态优先级与 disabled 守卫未变；临时中途反向/
  部分 hover 后聚焦/移出探针无丢帧或跳变。首轮实测 1 条 P2：focus 分支
  原先误用 hover helper `inputStatusColor`（默认 #4096ff），且新测试/
  文档把错色钉成预期；已改 `inputStatusBase`（默认 #1677ff，error/warning
  取各自 base），更新测试与文档后的 focus 中间/终点、blur 均独立复测。
  修复后仅 16 张焦点态 golden 更新，独立逐像素核对确认只是边框/焦点环
  旧 hover 蓝→主色（浅色 64,150,255→22,119,255，阴影
  236,244,255→231,241,255；暗色同规律），内容区零改动，形状/布局/文字
  不变；其余 golden 无 diff。另指出 1 条 P3 文档病句并已修。最终
  **P1/P2/P3=0**。
- **最终验证**：`go test -count=1 ./...` 全绿（ant 11.969s、samples 55.512s、
  gallery 9.106s、docs/tutorial 27.230s、tools/docsite 17.149s、internal
  0.604s 等）；`go test -count=1 ./samples -run '^TestControlScreenshots$'`
  PASS 43.114s、`go test -count=1 ./gallery -run '^TestGalleryBaselines$'`
  PASS 1.017s；`gofmt -l .` 无输出，`go vet ./...`、`golangci-lint run ./...`
  （0 issues）、`go run ./internal/check`、`git diff --check` 通过；
  `samples/testdata/golden` 恰有上述 16 张焦点态截图更新，其余 golden 与
  `gallery` 基线无 diff。`TestUIUXMotion*` 25→27 个、token 子测 22 个。
  无头 Tester 未做真实桌面窗口人工验收（既有边界）。

### Round 11（2026-12-31）：SelectMulti / SelectSearch 触发器 300ms 状态色与焦点光环

- **背景**：Round 10 只补了共享 `selectCore` 的 Select 触发器；§3 剩下的
  SelectMulti / SelectSearch 仍用瞬变色。antd 6.7.2 的 `.ant-select` 根
  `transition: all 300ms`（select-input.js:104，CSS ease）同样覆盖多选与
  搜索选择；v2 对两者也用 `selectTriggerMotion{300ms, EaseCSS}` +
  `Colors: true, Shadow: true`。v1 SelectSearch 已有 hover 描边与 focus
  焦点环，SelectMulti 旧实现只有 hover 描边、完全没有 focus/open 主色
  描边与 2px 10% 光环。
- **实现**：两者复用已有 `MotionSelectTrigger`，不新增 token。
  - `SelectMulti`：触发器挂 300ms `ElementTransition{Colors, Shadows}`；
    状态优先级 `disabled > Focused() || *open > Hovered > 默认`，focus/open
    用 `inputStatusBase(t, controlStatus(cfg))` 主色描边 + 2px 10% 光环，
    hover 用 `inputStatusColor(t, controlStatus(cfg))`；把旧 hover 分支从
    `trigger.Children` 内移到子项构建前，避免覆盖 focus，并让
    FormItem 的 error 也参与状态色。
  - `SelectSearch`：外框挂同一 300ms Transition；focus 改用
    `inputStatusBase(t, controlStatus(cfg))` + 自身 2px 10% 光环，hover
    条件扩为 `cb.Input.Hovered() || frame.Hovered()`（覆盖右箭头/内边距），
    invalid 分支从 `cfg.inputStatus()` 改为含 FormItem 的 `controlStatus(cfg)`。
- **回归**：新增 `ant/uiux_select_multi_search_motion_test.go` 2 个顶层
  （`TestUIUXMotion*` 27→29、token 22 不变），均用
  `WithoutFocusRing` 隔离 MyGo 自动环，采样外框 top/top-1：
  - `TestUIUXMotionSelectMultiTriggerTransition`：hover 首帧基色、80ms
    `149,187,234`、320ms `#4096ff`、移出 80ms `132,180,238`、320ms 回
    `#d9d9d9`；Tab focus 80ms 描边/阴影 `130,173,234`/`244,249,255`，
    300ms `#1677ff`/`231,241,255` 停帧；blur 80ms
    `109,163,238`/`242,248,255`，300ms 回 `#d9d9d9`/白；点击打开面板后
    主色/光环保持，Tab 把焦点移走后 open 仍 true 也保持，停帧。
  - `TestUIUXMotionSelectSearchTriggerTransition`：从内层输入框 bounds 上方
    扫描外框 top（`#d9d9d9`）定位像素；hover/focus/blur 中间值、终点、停帧
    与核心 Select 完全相同；focus 期间输入框可访问 Focused=true，blur 后
    false，且焦点环独立于 MyGo 自动环。
  - 两个顶层测试各加 `status_colors_and_disabled` 子测（顶层计数仍 29）：
    Invalid / Warning / FormItem error / Warning+FormItem error 的 focus
    终点分别锁错误色 `255,77,79`/光环 `255,237,237`、警告色
    `250,173,20`/光环 `254,247,231`，Warning 被 FormItem error 升级为
    Error；FormItem error hover 为 `255,120,117`；disabled 不响应 hover/Tab
    （当时 Multi 描边 `#ececec`、Search 描边 `#d9d9d9`；Round13 已把 Multi
    对齐为 `#d9d9d9` + FillDisabled）；验证 Search
    右箭头区 hover 300ms 到 `#4096ff`。
- **边界**：本轮仅完成 Select 核心 + SelectMulti + SelectSearch；
  Cascader / TreeSelect 触发器仍未做（§3）。v1 Select/SelectSearch hover
  把箭头改 `TextTertiary` 的静态差异仍未改，§3 登记。静态 golden 无变化：
  `选择控件/多选与可搜索` 的 `combo:0` 只枚举 ComboBox/PopUpButton，点到
  的是 SelectSearch 输入框；该图本来就包含展开且聚焦的 SelectSearch
  （select-07），`wait:300` 后新 Transition 已到达旧 `inputFocusRing` 的
  相同终点（描边/光环同色、选区与布局不变），故逐字节不变。SelectMulti
  新 focus/open 态未出现在控件截图的交互步骤里。
- **独立审查**：只读子智能体对照 antd `.ant-select` `all 300ms`、v2
  `selectTriggerMotion` 与 MyGo v0.11.1 Transition / Hover / Focused /
  PopoverBase 语义，核对状态优先级、FormItem `controlStatus` 取色、hover
  命中范围、快速反转无跳变/挂起；并把两条新测放 HEAD 旧实现临时副本，
  分别因 hover 首帧已跳到 `#4096ff`/瞬变而 FAIL，旧 SelectMulti focus
  确实无主色环，确认测试非假过。首轮无 P1/P2，指出 1 条 P3 文档事实错误
  （golden 无变化原因误写为 Search focus 不在截图中）与 1 条可选测试
  覆盖不足（新增的 Invalid/Warning/FormItem error/disabled 分支无断言），
  并提示 §3 箭头差异措辞仍只写 Round 10。三项均已修正：改写为 select-07
  已是打开的 focused SelectSearch、wait:300 到同一终点所以逐字节不变；
  新增上述 `status_colors_and_disabled` 子测；§3 改 Round 10/11。复核后
  **P1/P2/P3=0**，目标子测 `-count=3`、`./ant` 与静态检查独立复跑 PASS。
- **最终验证**：`go test -count=1 ./...` 全绿（ant 14.656s、samples 53.107s、
  gallery 8.571s、docs/tutorial 32.417s、tools/docsite 20.122s、internal
  1.059s 等）；`go test -count=1 ./samples -run '^TestControlScreenshots$'`
  PASS 36.041s、`go test -count=1 ./gallery -run '^TestGalleryBaselines$'`
  PASS 0.529s；`gofmt -l .` 无输出，`go vet ./...`、`golangci-lint run ./...`
  （0 issues）、`go run ./internal/check`、`git diff --check` 通过；
  `samples/testdata/golden` 与 `gallery` 基线无 diff。`TestUIUXMotion*`
  27→29 个、token 子测 22 个；新增状态子测 Multi 6 / Search 7 个叶用例
  全过。无头 Tester 未做真实桌面窗口人工验收（既有边界）。

### Round 12（2027-01-01）：Cascader / TreeSelect 触发器 300ms、focus/open 光环与键盘开合

- **背景**：Round 10/11 补齐 Select 核心与 Multi/Search 后，剩下 Cascader /
  TreeSelect 共用 v1 `ant/trigger.go::triggerBox`：此前只有 hover 描边，且
  取 `cfg.inputStatus()` 会漏 FormItem error；没有 Focused/open 主色描边与
  2px 10% 光环，也不可 Tab 聚焦。antd 6.7.2 `.ant-select` 根
  `transition: all 300ms`（CSS ease）同样覆盖这两个触发器；v2 共享
  `triggerBox` 已对两者用 `selectTriggerMotion` + `Colors+Shadow`、
  `Hover` / `Focused` / `When(open)` 主色环，调用方设 PopUpButton Role、
  `Focusable().FocusRing(false)`。
- **实现**：只改共享 `ant/trigger.go::triggerBox` 与两个调用点。
  - `triggerBox` 加可选 `openFns ...func() bool`；Cascader / TreeSelect 传入
    `func() bool { return *open }`。加 `Role(ui.RolePopUpButton)`、
    `HasPopup(ui.PopupListBox)`、`Expanded(open)`、`Value(text)`：MyGo 的
    `RolePopUpButton` 是 leaf role，子文本不再有独立无障碍节点，故用 Value
    暴露当前显示值（如 `浙江 / 杭州`）、Expanded 随 open 更新。无 `cfg.label`
    时 `Label(text)` 用当前显示值作 Name（v2 同款）；显式 `AriaLabel` 时
    仍用自定义 Name，并用 Value 保留选中值。
  - 非禁用设 `Focusable().FocusRing(false)`，用 antd 的描边/光环而不是
    MyGo 自动 FocusRing，禁用不获焦。clear 子按钮加
    `TabStop(false).FocusRing(false)`（像 MyGo combobox 的 clear 一样不占
    Tab 位，避免 leaf role 下读屏不可见的子按钮被键盘聚焦）；指针点击
    仍可清值。焦点环条件从 `Focused()` 扩为 `FocusWithin() || open`，
    触发器自身、子级焦点期间与打开中均保持主色环。指针点 clear 清值后
    子节点卸载，焦点随旧实现丢失、环回落 hover（旧 HEAD 同，§3）。
  - 触发器挂既有 `MotionSelectTrigger`（300ms `EaseCSS`）的
    `ElementTransition{Colors: true, Shadows: true}`；状态优先级
    `disabled > FocusWithin() || open > Hovered > 默认`。focus/open 用
    `inputStatusBase(t, controlStatus(cfg))` 描边 + 2px 10% 光环；hover 用
    `inputStatusColor(t, controlStatus(cfg))`，纳入 FormItem error；默认与
    禁用取色不变。
  - 既有 `trigger.Clicked()` toggle 与 MyGo 的 focusable+clickable
    Enter/Space 激活对接，两个控件现在可 Tab 聚焦、Enter/Space 开合；
    浮层内 Tab 后 open 环保持，Esc 走既有关闭路径并归还焦点。
- **回归**：新增 `ant/uiux_cascader_treeselect_trigger_motion_test.go`
  2 个顶层（`TestUIUXMotion*` 29→31、token 22 不变），均用默认
  `ant.Light()`（不靠 `WithoutFocusRing`）验证 `triggerBox` 自己的
  FocusRing(false) 不会叠出 MyGo 自动环：focus 300ms 时断言 top-2 为 antd
  10% 主色环 `231,241,255`、top-3 为白（top-4 实测也白）；临时拿掉 `FocusRing(false)`
  后两控件在该断言实测 `145,202,255` 而 FAIL。辅助点名在找不到
  PopUpButton role 时兜底按名查找，便于旧实现继续走到 hover/focus 断言
  （Role 本身由下面的 accessibility 子测硬断言）：
  - 每个顶层含 `hover_focus_blur_open`：初始 `#d9d9d9`/白；hover 首帧
    基色→80ms `149,187,234`→320ms `#4096ff`→移出 80ms
    `132,180,238`→320ms 回基色；Tab focus 80ms 描边/阴影
    `130,173,234`/`244,249,255`→300ms `#1677ff`/`231,241,255` 停帧；
    blur 80ms `109,163,238`/`242,248,255`→300ms 回基色/白；点击打开
    320ms 主色/光环（Access 报 `Expanded=true`、`HasPopup=PopupListBox`），
    Tab 把焦点移入浮层选项（断言 Focused 的 Access 名为 浙江/北京）后
    open 环保持且停帧，Esc 收起、Expanded=false 并归还焦点。
  - `keyboard_toggle`：Tab 聚焦并 320ms 到主色环；Enter 与 Space 各按一次
    开、再按一次收，焦点留在触发器。
  - `status_colors_and_disabled`：Invalid / Warning / FormItem error /
    Warning 被 FormItem error 升级为 Error 的 focus 终点
    `255,77,79`/`255,237,237` 与 `250,173,20`/`254,247,231`；FormItem
    error hover `255,120,117`；disabled 不响应 hover/Tab（`#d9d9d9`/白
    不变）。Cascader 与 TreeSelect 两份各自覆盖。
  - `accessibility_state_and_clear`：带选中值 + AllowClear 时初始
    `Name=AriaLabel`、`Value=浙江 / 杭州`、`HasPopup=PopupListBox`、
    Expanded=false、Focusable=true；Tab 聚焦后 clear 显示但不在 leaf 的
    `AccessAll` 中，再 Tab 直接到后置按钮（clear `TabStop(false)`）；
    Shift+Tab 回触发器、Enter 打开后 Expanded=true 且 Value 仍保留；Esc
    后 Expanded=false 焦点归还；指针点 clear 后 path/selected 清空、Value
    更新为 placeholder。另测无 AriaLabel 时 Name 为当前显示值且聚焦显示
    clear 后也不混入「清空选择」。
- **截图基线**：只有 `缺口控件/级联选择`（extra-02）与
  `缺口控件/树形下拉选择`（extra-04）×4 主题共 8 张打开态截图变化。
  候选逐像素核对：标准档 1018–1026px（diff bbox 204×36）、紧凑档
  762–770px（154×28），差异全在触发框外 1–2px 环带与 1px 描边内；
  标准档另有 4 个框内 2px 的圆角抗锯齿像素（如浅色
  `169,208,255`→`150,194,255`；坐标 (18,18)/(213,18)/(18,45)/(213,45)），
  不是阴影，也无其他正文/面板/布局变化。浅色旧 hover `64,150,255`→主色
  `22,119,255`、环底白→`231,241,255`；暗色 `60,137,232`→`22,104,220`、
  `20,20,20`→`20,29,40`。其余 golden 与 `gallery` 基线无 diff。
- **边界**：本轮只做 Cascader / TreeSelect 触发器。v2 的完整方向键
  （列/树高亮移动、左右下钻）导航、打开时已选文字 opacity .25、选项
  200ms 颜色/列面板动效仍未做；`RolePopUpButton` leaf 下 clear 子按钮
  仍在 `AccessAll` 外，本轮已从 Tab 顺序移除并保留指针清除，未提供
  读屏可独立调用的 clear 节点；指针点 clear 后失焦（旧 HEAD 同）亦未改。
  §3 登记，不声称二者所有交互已对齐。
- **独立审查**：独立只读子智能体对照 antd / v2 `triggerBox` / MyGo
  `RolePopUpButton` leaf 及 FocusRing 语义。首轮 P1=0、2 个 P2：① 只采
  top/top-1 不能证明 `FocusRing(false)` 无叠加（移掉后测试仍绿）；② 新
  `RolePopUpButton` 把 selected text 与 clear 从无障碍树吞掉，且未设
  Value/Expanded/HasPopup。另有 2 个 P3：截图 diff 描述精度、Tab 进浮层
  选项无断言。已逐项修：新增 top-2/top-3 采样，反向探针移掉
  FocusRing(false) 得 `145,202,255` FAIL；补 Value/Expanded/HasPopup、
  动态 Label、FocusWithin、clear TabStop(false) 与 Accessibility 子测；
  按实测改截图 diff/bounding box 文案；Tab 后断 AccessAll 的 Focused 名
  为 浙江/北京，并给 Role 缺失旧树加按名兜底。复核后 **P1/P2/P3=0**；
  仅余 1 条可选 P3（指针 clear 清值后失焦，旧 HEAD 同）已改精确文案并
  登记 §3。审查员独立复跑全量、目标 `-count=3`、旧 HEAD 红灯（现在到
  hover/focus 断言）与 8 张 golden 逐像素均通过。
- **最终验证**：`go test -count=1 ./...` 全绿（ant 14.175s、samples 61.525s、
  gallery 11.382s、docs/tutorial 31.347s、tools/docsite 20.704s、internal
  2.067s 等）；`go test -count=1 ./samples -run '^TestControlScreenshots$'`
  PASS 37.203s、`go test -count=1 ./gallery -run '^TestGalleryBaselines$'`
  PASS 0.794s；`gofmt -l .` 无输出，`go vet ./...`、`golangci-lint run ./...`
  （0 issues）、`go run ./internal/check`、`git diff --check` 通过；
  `samples/testdata/golden` 恰有上述 8 张打开态截图变化（gallery 不变）。
  `TestUIUXMotion*` 29→31 个、token 子测 22 个；新增
  accessibility_state_and_clear 及 top-2/top-3 环断言全过。无头 Tester
  未做真实桌面窗口人工验收（既有边界）。

### Round 13（2027-01-01）：Select 家族 suffix 箭头静态色对齐

- **背景**：antd 6.7.2 `.ant-select-suffix` 启用时恒为
  `colorTextQuaternary`，没有 hover/focus 变色；v2 `Select` 与共享
  `triggerBox` 已按此实现，`SelectMulti` 启用态也已是 quaternary。v1 仍有三处
  偏差：`Select` / `SelectSearch` 在 hover 时把箭头升成 `TextTertiary`；
  `Cascader` / `TreeSelect` 的共享 `triggerBox` 默认用了 `TextMuted`
  （0.65，应 0.25）。这是 §3 Round 10 以来登记的静态差异。
- **实现**：`ant/select.go` 与 `ant/select_search.go` 去掉 hover
  `arrowColor = TextTertiary` 分支，启用统一 `TextQuaternary`（禁用仍
  `TextDisabled`，本库同为 0.25）；`ant/trigger.go` 的 arrow 从
  `t.TextMuted` 改为 `internal.TextQuaternary(t)`。不改布局/尺寸/其他
  clear 样式，也不新增 token。
- **审查补漏（禁用 SelectMulti）**：独立审查实测禁用时 Select /
  SelectSearch / Cascader / TreeSelect 箭头最深 191、禁用底 245，而
  SelectMulti 虽也是 TextQuaternary 却被旧 `Disabled(true)` 触发 MyGo
  自动 50% 整树淡化，箭头 227、底仍白，且文档仅凭启用态称其“已正确”。
  本轮补 `Disabled(true).DimDisabled(false)`、`Background(FillDisabled)`、
  `Border(1, t.Border)`，并把已选 tag 文字改为 `TextDisabled`（placeholder
  本已如此）。修后禁用箭头/底与其余四控件一致（191 / 245）。
- **回归**：新增 `ant/uiux_select_suffix_color_test.go`
  `TestUIUXMotionSelectSuffixStaticColor` 顶层（`TestUIUXMotion*`
  31→32、token 22 不变）：5 个启用于测 Select / SelectSearch /
  SelectMulti / Cascader / TreeSelect 采样外框右端箭头区最深像素，
  初始、hover 320ms、Tab focus 320ms 都必须是白底 quaternary 的
  `199,199,199`；另 5 个 disabled 子测在 #f5f5f5 禁用底上断 **191**。
  hover/Tab 还分别断过渡请求/Focused，确保状态确实进入（SelectSearch
  按其内部输入框 bounds 向右找箭头区；采样避开边框）。
  反向探针：回退三处箭头改动后 Select/Search hover 得 154、Cascader/
  TreeSelect initial 得 109；修 SelectMulti disabled 前其箭头为 227，
  修后为 191。
- **截图基线**：12 张变化——`select-07`（SelectSearch 打开）与
  `extra-02`（Cascader）/ `extra-04`（TreeSelect）开启 ×4 主题。逐像素
  diff：extra 标准 29px、紧凑 20px；select-07 标准 26px、紧凑 20px。
  diff bbox 仅 10×6（标准）/7×5（紧凑，含外接框），全部落在右端箭头
  字形，其余边框/正文/面板/布局像素零变化。亮色标准箭头最深像素
  extra 109→199、SelectSearch 154→199（紧凑 132→208 / 170→208）；
  暗色标准 extra 155→72、select-07 113→72（紧凑 133→63 / 98→63）。
  另有 4 张 `select-22`（多选禁用）随 SelectMulti 禁用修复变化：标准
  15211px、紧凑 11852px：旧白底→#f5f5f5（暗色 20→39），旧边框 236→217；
  取消自动 50% 淡化后 tag 底回到 internal.FillSecondary（亮色 247→240），
  tag 文字改 TextDisabled；箭头源码仍是 TextQuaternary，只是解除淡化后
  视觉从 227 回到同值 TextDisabled 的 191。整个触发器底色重新着色，
  标签位置/框体几何不变。
  其余 golden 与 `gallery` 不变（共 16 张）。
- **边界**：只对齐 suffix 箭头静态色；Select 系 clear 图标的静态色/
  hover 背景仍有差异（SelectSearch 共享 `clearControl` hover 用
  `t.Text`、SelectMulti clear 无 hover 色、triggerBox clear 用
  `TextMuted` + `SurfaceHover`，v2 为 quaternary→tertiary 且无 hover 背景），
  已记 §3；不改动 Cascader/TreeSelect 完整键盘导航等待办。
- **独立审查**：只读子智能体对照 antd 6.7.2 `.ant-select-suffix` / v2
  Select/triggerBox / MyGo v0.11.1 语义。首轮 P1=0；发现 P2：禁用
  SelectMulti 仍被自动 50% 淡化（箭头 227、底白）而非其他四控件的
  191/#f5f5f5，且旧文档把它写为“已正确”，§3 未登记；P3：暗色紧凑档
  数字只写了标准档（应 extra 133→63、select-07 98→63）、测试注释把
  antd suffix 禁用说成 TextDisabled（实际 suffix 显式仍 Quaternary）、
  Tab 后未断 Focused、antd open+showSearch 的 SearchOutlined 差异未登记。
  已逐项修：SelectMulti disabled 显式 `DimDisabled(false)` + FillDisabled
  + `t.Border`, tag 文字 TextDisabled；加 5 个 disabled 子测（191/245）；
  更新旧 Round11 multi disabled 期望为 #d9d9d9；数字/注释/断言/§3
  SearchOutlined 全部改正，并新增 4 张 select-22 禁用基线。复核确认
  **P1/P2/P3=0**：在临时副本只回退 select_multi.go 到 HEAD 时
  `disabled_multi` 报箭头 227（want 191）；回退三处箭头源文件时
  select/search hover 154、cascader/treeselect initial 109 仍被抓；
  独立复跑全量、目标 -count=3、截图/Gallery、lint 与改动后 docs 测试均过。
- **最终验证**：`go test -count=1 ./...` 全绿（ant 19.114s、samples 51.730s、
  gallery 9.021s、docs/tutorial 25.099s、tools/docsite 13.483s、internal
  0.564s 等）；`go test -count=1 ./samples -run '^TestControlScreenshots$'`
  PASS 34.743s、`go test -count=1 ./gallery -run '^TestGalleryBaselines$'`
  PASS 0.839s；`gofmt -l .` 无输出，`go vet ./...`、`golangci-lint run ./...`
  （0 issues）、`go run ./internal/check`、`git diff --check` 通过；
  `samples/testdata/golden` 恰有上述 16 张变化（12 箭头 + 4 多选禁用；
  gallery 不变）。`TestUIUXMotion*` 31→32 个、token 子测 22 个；最终 docs
  文案改动后复跑 `docs/tutorial` 19.105s、`tools/docsite` 10.350s PASS。
  无头 Tester 未做真实桌面窗口人工验收（既有边界）。

### Round 14（2027-01-01）：SelectSearch 打开态 suffix 换 SearchOutlined

- **背景**：antd 6.7.2 `select/useIcons.js:48-61` 在 `open && showSearch` 时把
  suffix 从 DownOutlined 换成 SearchOutlined（同 12px、同箭头
  `colorTextQuaternary`），关闭后再回 Down。v1 SelectSearch 此前打开仍画
  Down（v2 也未实现），Round 13 已把它记入 §3；本轮按 antd 先补 v1。
- **实现**：`ant/select_search.go` 在既有 clear 分支（allowClear 可见时
  clear 占据 suffix 槽，二者互斥）之后，若非禁用且 `cb.Open()`，画
  `Icon(c, Search, IconSizeDIP(t.Space(3)), IconColor(arrowColor))` 并
  返回；关闭仍画 Down。`arrowColor` 沿用 Round 13 的 quaternary，
  不新增 token。antd DOM 同时渲染 suffix 与 clear，但 select CSS 在
  hover / focus / 触屏且 clear 可见时把 suffix 的 opacity 置 0；v1 的
  clear 分支 return 实现同一槽位互斥，并非并排显示两个图标。
- **审查补漏（allowClear 搜索词 + 动态禁用）**：独立审查指出两条旧边界，
  都直接落在新图标分支语义上，本轮一并小幅修：
  1. antd rc-select `useAllowClear` 的 clear 可见条件是
     `displayValues.length || mergedSearchValue`。v1 clear 条件原只看
     `*selected`，空选中但键入搜索词时仍画 Search 而没有 clear。现改为
     `cfg.allowClear && (*selected != "" || *query != "") && !disabled &&
     selectClearVisible`：点击 clear 清 `selected`/`query`/`lastSel`，
     只有原 `selected != ""` 才触发 OnChange（仅清搜索词时值未变）。
     `control.go` 的 `AllowClear` 注释同步说明 SelectSearch 还看非空
     搜索词。
  2. antd `BaseSelect` 在 disabled 时 `nextOpen=false` 并
     `triggerOpen(false)`；MyGo combobox 的 disabled 分支跳过 afterInput，
     不会自行关闭已开的 popup。v1 在 disabled 分支开始先
     `cb.SetOpen(false)`，再禁用输入框；重新启用不会自动重开。图标仍因
     `!cfg.disabled` 回到 Down。
- **复核补漏（关闭态 query 残留）**：修上面两条后，独立复核在临时副本发现
  AllowClear + 空选中 + 输入「上」+ Esc 时：popup 关了，但 MyGo combobox
  只置 open=false、不清 `*query`，v1 的 clear 因非空 query 仍占着 suffix
  槽，不回到 Down；重新打开也只显示旧过滤结果，与 antd `BaseSelect`
  rawOpen=false 时清 `searchValue` 不符。现于 `frame.Children` 内
  `cb = ui.ComboboxBase(c, query)` 后：`!cb.Open() && *query != *selected`
  时把 `*query` 同步为 `*selected`（空则 `""`）；统一覆盖 Esc、失焦与
  disabled 触发的关闭（选择候选取值路径本身已写 chosen）。关闭态过滤
  显示、allowClear 可见性与 suffix 图标都由该同步后的 query 重算。
- **回归**：新增 `ant/uiux_select_search_open_icon_test.go` 顶层
  `TestUIUXMotionSelectSearchOpenIcon`（`TestUIUXMotion*` 32→33、token
  22 不变）。空值 SelectSearch 标准亮色：关闭态箭头深色像素簇约 24 个、
  y 高 6（Down 10×6）；点击打开（HasText 上海）后为约 42 个、高 10
  （SearchOutlined 10×10），最深色开合均 `199,199,199`；320ms 后仍
  Search；Esc 关闭后回 Down 24 且停帧。旧的“始终 Down”实现会在此失败。
  顶层内另含两个 `t.Run`：`allowclear_search_text`（初始/仅聚焦且空
  选中、无搜索词时无 clear；键入「上」后 city 空、HasText 上海、clear
  出现；点 clear 后 city 仍空、changed=0、clear 消失）与
  `disabled_closes_open_popup`（点击打开 HasText 上海；置 disabled 后
  下一帧 popup 关闭、再 2 帧仍关；恢复 enabled 两帧不自动重开）。
  复核追加关闭清理断言：主测 Esc 前先键入「上」断只匹配 上海，Esc 后重开
  显示全部候选（可抓新增关闭同步的回退）；`allowclear_search_text`
  在清词后再次输入「上」→ Esc 后 clear 消失、无上海候选、suffix 像素簇回
  Down 约 24/高 6、changed 仍 0，点击重开显示北京与广州；`disabled_closes_open_popup`
  先输入「上」只显示上海，禁用关闭后重新启用点击可看到北京与上海（旧
  搜索词已清）。
- **截图基线**：仅 `select-07`（多选与可搜索，SelectSearch 打开）×4
  主题变化。diff：标准 57px、紧凑 36px，bbox 标准 10×10、紧凑 7×7，全
  在右端 suffix 字形区；旧 Down → 新 SearchOutlined，其余像素（含上方
  SelectMulti 箭头）零改动。其余 golden 与 gallery 不变。
- **边界**：本轮只改 SelectSearch 的打开态图标，以及审查补漏涉及的
  搜索词驱动 clear、动态禁用关闭 popup、关闭态 query 同步；没有逐控件
  复核其他控件的 disabled-open 行为。Select 系 clear 图标颜色/hover
  背景（clear 图标颜色/hover 背景已于 Round15 对齐，剩余边界见 §3）、
  Cascader / TreeSelect 完整方向键导航以及打开文字淡化等待办仍按 §3。
- **独立审查**：只读子智能体对照 antd 6.7.2 `select/useIcons.js` / rc-select
  `useAllowClear` / `BaseSelect` 与 MyGo v0.11.1。确认核心图标、测试、
  4 张 golden 属实：回退 `select_search.go` 到 HEAD 后 `go test -a` 主测
  报“打开态 suffix 簇 count 24 y=37..42，want SearchOutlined(约42,高10)”；
  `-count=20` PASS；全图 XOR 恰在 bbox。首轮 P1=0，提出 2 个旧边界 P2：
  allowClear 的 mergedSearchValue 条件与 disabled 关闭已开 popup，均已修。
  复核确认原 P2 关闭后又发现本次 query 条件引入的新 P2：AllowClear 输入
  后 Esc，query 未清，clear 残留抢 suffix 槽，重开仍按旧过滤；已修（关闭
  态 query 同步）。再复核确认关闭，并指出 P3：主测未输入搜索词时 Esc
  重开断言不依赖同步；随即在主测 Esc 前加 `Type("上")`（只匹配上海）。
  审查员确认 P3 关闭，最终 **P1/P2/P3=0**；独立回退探针（去 query 条件 /
  hadValue 门控 / `SetOpen(false)` / 关闭态同步）分别被对应子测或主测
  抓到；独立 `-count=3`、全量、lint、截图/Gallery 均通过，4 golden
  SHA256 不变。只读审查未改工作树。
- **最终验证**：`go test -count=1 ./...` 全绿（ant 28.562s、samples 74.615s、
  gallery 10.510s、docs/tutorial 40.896s、tools/docsite 30.194s、internal
  0.802s 等）；`TestControlScreenshots` PASS 41.002s、`TestGalleryBaselines`
  PASS 1.019s；`gofmt -l .` 无输出，`go vet ./...`、`golangci-lint run ./...`
  （0 issues）、`go run ./internal/check`、`git diff --check` 通过；
  `TestUIUXMotion*` 32→33 个、token 子测 22 个、golden diff 恰 4 张
  `select-07`；目标测试 `-count=3` PASS。最终文案改动后复跑
  `docs/tutorial` 21.689s、`tools/docsite` 12.560s PASS。无头 Tester 未做真实桌面窗口
  人工验收（既有边界）。

### Round 15（2027-01-01）：Select 家族 clear 图标形状/色/悬停与 Select 同槽互斥

- **背景**：antd 6.7.2 `_util/hooks/useAllowClear.js:4,28` 的默认 clear 图标
  是 12px `CloseCircleFilled`（`es/select/index.js:174-181,271` 把它交给
  rc-select；Cascader/TreeSelect 也走同一 hook；`select/useIcons.js:67-70`
  不返回 clearIcon）；`select/style/index.js:48-87` 只给
  `.ant-select-clear` 设 `colorTextQuaternary`、`:hover { color: colorIcon }`、
  transparent 背景，`es/theme/util/alias.js:62` 的 `colorIcon =
  colorTextTertiary`。同文件 `:15-24` 的 hoverShowClearStyle 在 clear 显示
  时让 `suffix:not(:last-child)` opacity 0。Round14 后 v1 仍有：选择类三
  键入控件沿用输入类实心圆叉但有 hover 用 `t.Text`；SelectMulti 无 hover
  色；triggerBox 用 `TextMuted` + hover `SurfaceHover`；Select 静态/hover
  色已对但 clear 显示时仍画 Down。另有 v2 既有误读：v2 的 clear 是 10px
  线形 Close，不是 antd 默认；v1 本轮按 antd 对齐为实心圆叉，不改 v2。
- **实现**：`ant/variant.go` 新增集中映射 `selectClearIconColor(t, active)`
  = `TextQuaternary` → hover 或 `:focus-visible` 的 `TextTertiary`（无
  背景）；`select.go` 用它，并在 clear 分支末尾 `return` 使 suffix 与
  clear 同槽互斥。7 个控件都改用共用的 `clearIcon(c, iconColor)` 画 12px
  CloseCircleFilled（`input.go` 的实心圆叉 helper；输入类自己的
  `clearControl` 不变），标签仍 `Clear` / `ClearSelect`。SelectMulti 和
  triggerBox 改颜色，triggerBox 去掉 hover `SurfaceHover` 背景并保留
  `TabStop(false)` / `FocusRing(false)`。未新增 token。外框仍是流内
  16×16 按钮（Select 系 5 个 radius 2；triggerBox 用 `t.Radius`）；
  Select clear `return` 会从 flex 行移除 12px 箭头并改变文本可用宽度。
- **审查补漏（disabled + focus-visible）**：独立审查在临时副本实测：
  1. `triggerBox` 的 clear 条件漏 `!disabled`：Disabled + AllowClear 且
     Cascader / TreeSelect 有值时，桌面悬停与 `NoHover:true` 触屏仍显示
     clear，点击后 `path`/`dept` 被清、OnChange 1 次（旧 HEAD 已有，非本
     轮引入）。条件补 `&& !disabled`，点击处理再防御 `!disabled`；新增
     7 个 `disabled_<kind>` 子测，各含 hover / no_hover 两种输入。
  2. 新 helper 原只接 `Hovered()`，缺 antd `select/style/index.js:83-87`
     的 `:focus-visible { color: colorIcon }`。现 5 个可 Tab 到 clear 的
     控件把 `x.FocusVisible()` 一并传入；MyGo bridge 的 3px
     `colorPrimaryBorder` 外扩 1px 焦点环本已是 antd genFocusOutline。
     新增 focus_select / focus_multi / focus_search / focus_combobox /
     focus_autocomplete 子测：指针保持 (2,2) 远离，逐次 Tab（SelectMulti
     的两个标签删除按钮先占 Tab 位），确认 clear 像素从静态 191 变 140。
     triggerBox clear 已 `TabStop(false)`，不在 Tab 顺序，不在此 5 个内。
  3. 第二轮审查纠正图标形状前提：初版误把 v2 的 10px 线形 Close 当
     antd 默认，把 Search/Combobox/Autocomplete 改成线形；核对
     `useAllowClear.js:4,28` 后恢复并把 7 控件统一为 antd 的
     `CloseCircleFilled` 12px（v2 不改）。测试像素据实改为静态 191 /
     hover·focus 140，golden 从 8 张缩为 select-38×4（见下）。
- **回归**：新增 `ant/uiux_select_clear_icon_test.go` 顶层
  `TestUIUXMotionSelectFamilyClearIcon`（`TestUIUXMotion*` 33→34、token
  22 不变）：7 个基础子测覆盖 Select / SelectMulti / SelectSearch /
  Combobox / Autocomplete / Cascader / TreeSelect，另有 7 个 `disabled_`
  （各含 hover/no_hover）与 5 个 `focus_` 子测。标准亮色、指针在触发器
  （clear 刚出现）：clear 盒内 12px 实心圆叉最深 = 191（colorTextQuaternary
  满覆盖）、内角白底；指针移到 clear 上：最深 = 140（colorIcon/TextTertiary
  满覆盖），内角仍白（无 SurfaceHover 背景）。Select 另断 clear 右侧
  （排除 1px 边框及抗锯齿的最后 2px）零暗像素，旧实现多 24 个 Down 箭头
  像素。逐控件点击 clear，断值清空、OnChange 恰 1 次、clear 消失（7 控件
  均通过）。旧 HEAD 的 hover 全部到不了 140：Select 162、SelectMulti
  203、Search/Combobox/Autocomplete 31、Cascader/TreeSelect 115（旧
  triggerBox 另带 245 hover 背景）；旧线形 Select/Multi 静态 203、
  Cascader/Tree 120 也会被静态断言抓到，3 个旧实心圆叉 static 本已 191，
  只错在 hover 色。5 个 focus 子测要静态 191 的 clear 进入键盘焦点后变
  140；未接入 FocusVisible 的对照会停在 191。disabled 7×2 子测中旧 HEAD
  只有 Cascader/TreeSelect 的 4 个 hover/no_hover 叶子会失败，其余为守护。
- **截图基线**：最终仅 `select-38`（可清除下拉，Select 点击打开）×4 主题
  与 HEAD 不同：标准 165px(亮)/164px(暗)、紧凑 96px，bbox 27×12 / 20×9，
  旧 HEAD 的 10px 线形 Close + Down 变为 antd 默认的 12px 实心圆叉且不再
  画箭头。`select-31`（自定义候选，Combobox 输入后）恢复为 HEAD 的
  `CloseCircleFilled` 后与 HEAD 原始基线逐字节一致，不计 diff；此前线形
  试验的 8 张已随形状纠正缩回 4 张。其余 golden 与 Gallery 不变。
- **边界**：本轮对齐 7 控件的 12px CloseCircleFilled、静态色、hover/
  focus-visible 色、无背景、disabled 隐藏与 Select suffix 隐藏。仍未做：
  antd `.ant-select-clear` 的 color/opacity 200ms 过渡及出现/消失与 suffix
  的 200ms 淡入淡出（v1 当前瞬时）；antd clear 是绝对定位 12×12（
  insetInlineEnd = inputPaddingHorizontalBase），v1 用流内 16×16 点击区
  （5 个 Select 系按钮 radius 2；triggerBox 用 `t.Radius`），Select clear
  `return` 移除 12px 箭头还会改变文本可用宽度；全部 7 控件的指针点击
  clear 清值后焦点随按钮卸载丢失（antd rc-select `onMouseDown`
  `preventDefault()` 保持输入焦点）；Select / SelectMulti 的 clear 可 Tab
  聚焦但不在 `AccessAll`（Search / Combobox / Autocomplete 的 clear 在
  AccessAll；triggerBox clear 仍 TabStop(false)）；v2 仍用 10px 线形
  Close（与 antd 默认不符，本轮按 antd 改 v1，未改 v2）。Cascader /
  TreeSelect 完整键盘导航、打开文字淡化不在本轮。
- **独立审查**：两名只读子智能体并行对照 antd 6.7.2 / rc-select /
  MyGo v0.11.1 / v2 并做临时副本探针。修了 triggerBox 漏 `!disabled`
  （旧 HEAD 下 Cascader/TreeSelect 禁用 hover/no_hover 仍可清值；点击再
  防御，7×2 子测中旧条件 4 叶必挂）、5 个可 Tab clear 缺
  `:focus-visible` 色（接 `FocusVisible()`，新增 5 子测；3px
  `colorPrimaryBorder`/offset1 焦点环已由 bridge 对齐 antd）。第二轮
  纠正图标形状前提：`useAllowClear.js:4,28` 默认是 `CloseCircleFilled`
  12px，不是 v2 的 10px 线形；已统一 7 控件并把测试 191/140 与 golden
  重算（v2 仍线形误读记录于 §3）。另按意见补 OnChange=1 断言与
  disabled/focus 子测、把“未动几何”改写为真实几何残余、修正 disabled
  旧叶范围/focus 旧值/alias 路径/排除最后2px 等文档精度。独立复跑
  `-count=10`、全量、lint、截图/Gallery 均过；mutation 探针显示旧
  disabled 条件 4 叶、去 FocusVisible 5 叶、回退形状/Select return 均
  被对应测试抓到。最终双方确认 **P1/P2/P3=0**，只读审查未改工作树。
- **最终验证**：`go test -count=1 ./...` 全绿（ant 40.678s、samples 77.394s、
  docs/tutorial 47.463s、tools/docsite 25.683s、gallery 10.839s、internal
  2.430s 等）；`TestControlScreenshots` PASS 39.215s、`TestGalleryBaselines`
  PASS 1.655s；`gofmt -l .` 无输出，`go vet ./...`、`golangci-lint run ./...`
  （0 issues）、`go run ./internal/check`、`git diff --check` 通过；
  `TestUIUXMotion*` 33→34 个、token 子测 22 个、golden diff 恰 4 张；
  新 clear 目标测试 `-count=10` PASS；最终文案改动后复跑
  `docs/tutorial` / `tools/docsite` PASS。无头 Tester 未做真实桌面窗口
  人工验收（既有边界）。

### Round 16（2027-01-01）：Select / Cascader / TreeSelect 打开时已选文字 opacity 0.25

- **背景**：antd 6.7.2 `select/style/select-input.js:260-266` 对共享
  `.ant-select-content` 的 single 选择类规定：打开（`.ant-select-open`）
  且 `has-value` 时 `opacity: .25`（Select / Cascader / TreeSelect 共用）；
  v2 的 `select.go` 与 `trigger.go` 均已有 `open → t.Text.Alpha(0.25)`。
  v1 的单选 Select 与共享 triggerBox 此前都没有该分支（§3 只登记了
  Cascader / TreeSelect），仍在 `t.Text`。本轮补 v1，未改 v2。
- **实现**：`ant/select.go` 的已选文字色在 disabled 之后加
  `*selected != "" && sel.Open() → t.Text.Alpha(0.25)`（若为空仍走
  placeholder）；`ant/trigger.go` 的 triggerBox 文本色 switch 在
  disabled / placeholder 之后新增 `case open: color = t.Text.Alpha(0.25)`。
  `sel.Open()` / triggerBox 的 `open` 均为既有状态，占位与禁用优先；
  关闭回到 `t.Text`。未新增 token、未改 v2；不是新增过渡，对应 antd
  CSS 规则本身没有 opacity transition。
- **回归**：新增 `ant/uiux_select_family_open_text_test.go` 顶层
  `TestUIUXMotionSelectOpenText`（`TestUIUXMotion*` 34→35、token 22
  不变）含 select / cascader / treeselect 子测。标准亮色有值视图（单选
  北京、路径 zj/hz、部门 hz）：初始关闭文字最深 31；点击触发器后
  Expanded=true，文字变 199（0.25 ink 满覆盖；无障碍焦点可能落在活动
  选项上，不把 Focused 当打开前提）；300ms 后仍 199 且停帧；Esc 关闭
  Expanded=false，文字恢复 31，320ms 后停帧。旧实现打开仍 31，会在此
  失败。
- **截图基线**：纳入单 Select 后 16 张打开态截图变化：`select-06`（下拉
  选择）、`select-32`（下拉尺寸）、`select-38`（可清除下拉）、`select-40`
  （泛型下拉）×4 主题。逐像素核对仅已选文字区：select-06/38 标准 167px、
  紧凑 148px；select-32 均 173px；select-40 标准 255px、紧凑 225px；bbox
  均在文字区域（约 26–29×12），亮色主字 31→199、暗色 220→70，其他像素/
  布局零变化。`TestControlScreenshots` PASS 21.433s、Gallery PASS 1.334s；
  其余 golden 与 Gallery 不变。
- **边界**：本轮只补 Select / Cascader / TreeSelect 打开时已选文字
  opacity；v2 的完整方向键导航（列/树高亮移动、左右下钻）、选项 200ms
  状态色与列面板动效仍未做；clear 的读屏/焦点与 200ms 过渡边界见上条
  §3。未把 open 文字淡化接到 200ms 动画，也不声称 antd content 有该
  过渡；该 CSS 规则在 single 作用域内，SelectMulti/multiple 不适用
  （rc-select MultipleContent 无 `content-has-value`）；SelectSearch 属
  `has-search-value` 路径（antd opacity 1），同样不淡化。
- **独立审查**：两名只读子智能体并行核对 antd `select-input.js:260-266`
  的 single 作用域、v2 两处与 v1 两处分支、测试与 16 张 golden。确认该
  content 自身无 opacity transition，SelectGrouped / SelectOf 都走
  selectCore，SelectSearch 属 has-search-value（opacity 1），SelectMulti
  不适用该 single 规则。分别只回退 `select.go` 时仅 select 子测 31≠199
  FAIL、只回退 `trigger.go` 时仅 cascader/treeselect FAIL；独立
  `-count=3` PASS；16 张像素统计/bbox 均为纯文字抗锯齿变化，截图/Gallery
  通过。最终确认 P1/P2=0；可选 P3 的 SelectMulti/SelectSearch 措辞已改为
  准确事实，并把“Select 打开时首次点 clear 只关弹层不清值”的旧 HEAD
  既有观察记入 §3；“补 placeholder/禁用/重开后正式测试”的覆盖建议保留
  （测试注释已明确本测试只覆盖有值，不再声称已断言优先级）。
- **最终验证**：`go test -count=1 ./...` 全绿（ant 76.985s、samples 68.183s、
  docs/tutorial 45.148s、tools/docsite 20.666s、gallery 9.791s、internal
  2.041s 等）；`TestControlScreenshots` PASS 21.433s、
  `TestGalleryBaselines` PASS 1.334s；`gofmt -l .` 无输出、
  `go vet ./...`、`golangci-lint run ./...`（0 issues）、
  `go run ./internal/check`、`git diff --check` 通过；`TestUIUXMotion*`
  34→35 个、token 子测 22 个、golden diff 16；新目标测试 `-count=3`
  PASS。最终文案改动后复跑 `docs/tutorial` / `tools/docsite` PASS。

### Round 17（2027-01-01）：Select 家族 clear 点击后焦点保持/归还

- **背景**：antd 6.7.2 实际依赖 `@rc-component/select@1.12.0`。其
  `es/SelectInput/index.js:224-236` 的 clear `<button>` 在 onMouseDown
  中 `preventDefault()` 并标 `_select_lazy=true`，onKeyDown 阻断
  点击的 Enter/Space 向外冒泡，onClick 调 `onClearMouseDown`；同文件
  `:128-138` 在 `_select_lazy && triggerOpen && !multiple` 时
  `toggleOpen(false)`（single 打开态点 clear 先收起）；`es/BaseSelect/index.js:425-433`
  的 `onClearMouseDown` 依次 `onClear?.()`、`containerRef.current?.focus()`、
  `onDisplayValuesChange`、`onInternalSearch`。所以指针/键盘 clear 清值
  后，焦点应保持在控件（原已聚焦）或回到控件（原本未聚焦）。v1
  Round 15 后 7 个控件仍是指针点 clear → ButtonBase 自身获焦 → 清值
  分支卸载 → 焦点 0：临时探针 7 项均为 after clear `focused=false`
  `names=[]`、值已清且 OnChange=1。
- **实现**：5 个 clear 渲染点的 `ui.ButtonBase` 加 `KeepFocus()` 阻止
  pointerDown 换焦：`ant/select.go`、`ant/select_multi.go`、
  `ant/select_search.go`、`ant/combobox.go`（同时覆盖 Autocomplete）、
  `ant/trigger.go`（Cascader / TreeSelect 共用）。`x.Clicked()` 清值分支
  再显式 `Focus()` 回控件：Select → `sel.Trigger.Focus()`；SelectMulti →
  `trigger.Focus()`；SelectSearch / Combobox / Autocomplete →
  `cb.Input.Focus()`；triggerBox → `el.Focus()`。`KeepFocus()` 是 MyGo
  v0.11.1 既有的 pointerDown 规则（`flagKeepFocus` 时不改 focused），
  使按住 clear 未释放期间原焦点不先跳到按钮；`Focus()` 在 pointer 与
  键盘 Enter 激活的同一 `Clicked` 分支中都会执行。除 triggerBox 外，
  Focus 均在值变化后、OnChange 前；triggerBox 改为先 `el.Focus()` 再
  `onClear()`（onClear 内含 onChg），对齐 antd 的 `container.focus()`
  早于 `onDisplayValuesChange`。未新增 token、未改 v2、未改 clear
  颜色/图标/显示门控；Round 15/16 的 clear 样式与 open 文字淡化不变。
  `trigger.go` 两处旧注释“清值后失焦仍是旧行为（§3）”已改为本轮语义，
  其中“antd clear 不是 Tab 停靠点”的旧说法也按 antd 源码纠正（见
  边界）。
- **回归**：新增 `ant/uiux_select_clear_focus_test.go` 顶层
  `TestUIUXMotionSelectFamilyClearFocus`（`TestUIUXMotion*` 35→36、
  token 22 不变），19 个子测：
  `pointer_while_focused` 7 控件（点击打开 → Esc → 断 Access
  Focused=true → 悬停后 `Press` 不 `Release`：断
  `tt.Focused(f.aria)` 仍 true 且值未清（KeepFocus / pointerDown 语义）
  → Release 后等 2 帧值清空、OnChange 恰 1、值变化函数
  `tt.Focused(f.aria)` 与 Access `info.Focused` 均 true、clear 已
  消失）；`pointer_from_unfocused_hover` 7 控件（未聚焦时悬停显示
  clear → `Press` 不 Release：断 `tt.Focused(clearLabel)` 仍 false 且
  值未清 → Release → 值清空/OnChange=1/Focused true、clear 消失）；
  `keyboard_enter_*` 5 控件（Select / SelectMulti / SelectSearch /
  Combobox / Autocomplete：Tab 到 clear、focus-visible 像素 140 确认焦点
  → Enter → 同上；v1 的 triggerBox Cascader / TreeSelect 沿用既有的
  `TabStop(false)`，不在 Tab 序，未纳入）。旧 HEAD（2635e7cd）上该新
  测试 19 子测全失败：14 个 pointer 子测先在 Press 未 Release 的焦点
  断言失败，5 个 keyboard 在 after-clear 失败；仅删 5 处 Focus（留
  KeepFocus）时 12 子测 FAIL（7 unfocused pointer + 5 keyboard）、
  7 focused pointer PASS；仅删 5 处 KeepFocus（留 Focus）时 14 pointer
  FAIL、5 keyboard PASS。最终 19 子测全部 PASS，单次 2.31s，
  `-count=3` PASS 6.331s。
- **截图基线**：`TestControlScreenshots` PASS 24.968s、
  `TestGalleryBaselines` PASS 0.959s；golden diff 0、Gallery 无改动。
  当前示例截图步骤均未点击 clear，焦点归还理论上只在点击后的交互帧
  出现；其余像素/布局/基线不变。
- **边界**：本轮只补 Select 家族 clear 点击后的焦点保持/归还（及
  focus 归位）；clear 的 12px/流内 16×16、200ms 过渡、AccessAll 缺失/
  Tab 边界仍在 §3。注意 antd 6.7.2 `SelectInput/index.js:218-221` 的
  clear 是原生 `<button>`，`clearTabIndex` 默认 undefined（antd
  `_util/hooks/useAllowClear.js:30`）→ 默认可 Tab 聚焦；v1 的
  triggerBox（Cascader / TreeSelect）仍 `TabStop(false)`，是既有差异
  而非 antd 语义，本轮未改，只纠正旧注释。Select 使用
  `SelectBase.Popup`（MyGo
  `popover(..., modal=true)`）时全屏 backdrop 会抢走首次落在 clear 的
  pointer 命中，正文只 `back.Clicked()` 置 open=false、clear 未点击；
  实测 pointer 恰停在 clear 上按 Esc 时 `panel.Dismissed()` 与
  `PointerPosition` 同样为 true，`PressedOutside/PressedInside` 均为
  false，无法区分“点击 backdrop”与 Esc，不能用该信号取巧补清值。该
  旧观察本轮仍未修，保留 §3；需查询/调整 MyGo modal popup 命中或重构
  popup 后再做。
- **独立审查**：两名只读子智能体分别在新临时副本上核对 antd
  `SelectInput` / `BaseSelect` 的 clear 流程与实现、复跑测试/golden/
  文档；未改工作树。首轮指出并已修：① 初版只断最终焦点，删掉 5 处
  `KeepFocus()` 后仍全绿（P3）——本轮补 `Press`/`Release` 按住断言，
  复核“仅删 KeepFocus”14 pointer FAIL、“仅删 Focus”12 子测 FAIL；
  ② trigger.go 旧注释/新测试把 `TabStop(false)` 写成 antd 语义，实际
  antd 6.7.2 clear 为默认 tabIndex undefined 的原生 button，已改为
  v1 既有边界并登记 §3；③ triggerBox `onClear()` 早于 Focus 与 antd
  的 focus→onDisplayValuesChange 顺序不同，已改先 `el.Focus()` 再
  `onClear()`。复核另做临时探针：从“后”按钮聚焦时点 7 控件 clear 均
  归位成功、SelectOf/SelectGrouped 共用 selectCore 无需单改（未加永久
  断言，属可选覆盖建议）。两位最终均确认 **P1/P2=0**，无阻塞 P3。
- **最终验证**：`go test -count=1 ./...` 全绿（ant 76.343s、samples
  68.264s、docs/tutorial 47.833s、tools/docsite 29.626s、gallery
  8.014s、internal 1.833s 等）；`TestControlScreenshots` PASS 24.968s、
  `TestGalleryBaselines` PASS 0.959s；`gofmt -l .` 无输出、`go vet ./...`、
  `golangci-lint run ./...`（0 issues）、`go run ./internal/check`、
  `git diff --check` 通过；`TestUIUXMotion*` 35→36、token 子测 22、
  golden diff 0；新目标测试 `-count=3` PASS 6.331s。最终文案改动后
  复跑 `docs/tutorial` / `tools/docsite` PASS。

### Round 18（2027-01-01）：ToggleGroupSolid 实底按钮组与示例

- **背景**：antd 6.7.2 `radio/style/index.js:282` 的 Radio.Button
  wrapper `transition` 只含 `color`、`background-color`、`box-shadow`
  （200ms；不含 `border-color`）；`:421-435` 的
  `.ant-radio-group-solid ...-checked:not(...disabled)` 规定选中项
  `color: buttonSolidCheckedColor`（`colorTextLightSolid`）、
  `background / borderColor: buttonSolidCheckedBg`（`colorPrimary`），
  hover / active 分别取 `buttonSolidCheckedHoverBg`（colorPrimaryHover）/
  `buttonSolidCheckedActiveBg`（colorPrimaryActive，`:487-493`）。v2
  `ant/segmented.go:300-322,332-435` 已导出 `ToggleGroupSolid()` 并实现，
  `samples/selectdemo/demo.go:1069-1078` 有「按钮组实底」示例；v1 尚未
  暴露/实现，§3 已登记。本轮补 v1，未改 v2。
- **实现**：`ant/control.go` 的 controlConfig 新增专属
  `toggleGroupSolid bool`；`ant/segmented.go` 新增导出
  `ToggleGroupSolid() ControlOption`。`ToggleGroup` 在 solid 时仅对
  选中项：底色 `t.Accent`、文字 `t.AccentText`、描边 `t.Accent`；
  hover → 底/描边 `HoverColor(t,t.Accent)`、文字保持 AccentText；
  pressed → 底/描边 `ActiveColor(t,t.Accent)`。未选中态、outline
  默认路径与 disabled 分支保持原样（antd group-solid 规则也排除
  disabled）。背景 `background-color` 用
  `AnimateColor("ant.togglegroup.bg", bg, radioMotion)` 做 200ms CSS
  ease；border-color 不在 transition-property，立即取目标色；文字仍走
  既有 `ant.togglegroup.fg` AnimateColor。v1 没有复用共享
  `cfg.variant`（v2 的内部做法），避免此前被文档标为“不生效”的
  `ButtonVariant(VariantSolid)` / `Primary()` 意外改变 ToggleGroup；
  `ToggleGroupSolid` 只被 ToggleGroup 读取，其它控件忽略。未新增 token。
- **回归**：新增 `ant/uiux_togglegroup_solid_test.go` 顶层
  `TestUIUXMotionToggleGroupSolid`（`TestUIUXMotion*` 36→37、token 22
  不变），4 个子测（最后 1 个含 2 条嵌套）：
  `selected_hover_pressed` 断初始选中底/描边 #1677ff、选中文字最亮
  像素白；hover t=0 不跳色、80ms 底 ≈ rgb(51 140 255)（CSS ease）、
  320ms #4096ff，描边立即 #4096ff；Press 80ms 底 ≈ rgb(26 108 229)、
  240ms #0958d9、描边立即；CancelPress 80ms 底 ≈ rgb(47 130 243)、
  320ms 回 #4096ff，并在各到位后断停帧；Pressed 240ms、CancelPress
  后、selection 320ms 后均再断文字最亮像素保持 AccentText 白（防按下
  误把字改成 active 色）。
  `selection_change_transitions` 断 t=0 旧底还 #1677ff、新底仍白，但
  描边立即变 colorBorder / 主色；80ms 旧底 ≈ rgb(181 212 255)、
  新底 ≈ rgb(96 162 255)，且新选中文字最亮像素未到纯白（不锁 AA 混色
  精确值，只断“文字未直接跳白”；临时 overlay 变异跳过 solid 选中
  AnimateColor 会报已纯白并 FAIL）；320ms 旧白 / 新 #1677ff、文字白且
  停帧。
  `unselected_hover_keeps_surface` 断未选中 hover 文字 31→≈(25 91 184)
  →#1677ff，同时底保持白、顶部描边保持 colorBorder #d9d9d9。
  `unrelated_shared_options_do_not_enable_solid`（primary /
  button_variant_solid 两嵌套）断传 `ant.Primary()` /
  `ant.ButtonVariant(ant.VariantSolid)` 时选中底仍为白，守住 v1
  ToggleGroup godoc“其它共享选项不生效”，防未来改用共享 cfg.variant
  时让 Primary 等意外启用 solid。
- **示例与基线**：在 `samples/selectdemo/demo.go` 末尾追加示例
  「按钮组实底」（`RadioButtonSolidDemo`，`ToggleGroupSolid()`，
  选中「周」；`Page: "ToggleGroup"` 重复用既有控件页，不增加页面）。
  新增 `select-43` ×4 主题 golden（1416 = 354 示例 ×4）；既有 1412 张
  golden 不变，Gallery 不变。示例总数 353→354、控件页仍 100；
  README.md / README.zh-CN.md、docs/articles/ant-design-for-go.md、
  docs/design/01-feasibility.md、docs/design/06-development-plan.md、
  docs/design/07-samples-gallery.md 的当前计数同步为 354 / 1416。
  `TestControlScreenshots` PASS 17.217s、`TestGalleryBaselines` PASS
  1.381s；`tools/docsite` PASS 5.046s（统计守卫通过）。
- **边界**：本轮只补 ToggleGroupSolid 的视觉态、200ms 颜色动效与示例；
  ToggleGroup 的点击 Wave 仍未做（§3 全局候选）、disabled solid 由
  既有 disabled 分支处理（本轮未新增其像素子测；antd 的 solid 规则
  本身排除 disabled）；example 只覆盖 light/dark × standard/compact
  的静态 selected 状态，hover/press/selection 过渡由像素测试覆盖。
  其它控件忽略 ToggleGroupSolid 的行为沿用既有共享选项约定。
- **独立审查**：两名只读子智能体在临时副本复核 antd 6.7.2
  `radio/style/index.js:282,421-435,487-493`、v2 实现/示例与 v1
  4 子测/示例/golden，未改工作树。首轮指出并已修：
  ① A 发现 Press/CancelPress 后未断白字，给 Pressed 分支误加
  `fg=activeFg` 的变异会漏过 → 已补 Pressed/CancelPress/selection
  到位后的 AccentText 白字断言（变异现 FAIL）；并补 80ms 新选中文字
  补间与 `unrelated_shared_options_do_not_enable_solid` 守卫（A 实测
  “solid 选中跳 AnimateColor”“误用 cfg.variant” 的变异均 FAIL，干净
  `-count=10` PASS）。
  ② B 发现 AGENTS.md 仍写 353 示例片段 → 已改 354；文档/CHANGELOG
  仍写 3 子测 → 已按最新 4 子测（2 嵌套）回填，并补述新增断言。
  ③ B 指出精确 155/170 AA 混色可能受跨平台栅格差异影响 → 改为“80ms
  新选中文字最亮像素未到纯白”的稳健断言（临时 overlay 跳过 solid
  选中文字 AnimateColor 时得到纯白 255,255,255，实测 FAIL）。
  复核确认 v2 用 cfg.variant 与 v1 用专属 bool 的差异说明准确、旧
  golden 未改且 4 张新图 light/dark/standard/compact 像素合理、apis
  仅 Compatible added。两位最终 **P1/P2=0**，无可提交前文档漂移；
  可选的 dark hover/pressed 单测覆盖、disabled solid 像素与点击 Wave
  留作边界。
- **最终验证**：`go test -count=1 ./...` 全绿（ant 43.749s、samples
  40.776s、docs/tutorial 21.788s、tools/docsite 11.631s、gallery
  7.277s、internal 1.000s 等）；`TestControlScreenshots` PASS 17.217s、
  `TestGalleryBaselines` PASS 1.381s；`gofmt -l .` 无输出、`go vet ./...`、
  `golangci-lint run ./...`（0 issues）、`go run ./internal/check`、
  `git diff --check` 通过；`make api-check` 的 shell 在 Windows 不可用，
  直接跑同版本 pinned apidiff：`Compatible changes: ToggleGroupSolid:
  added`，无 Incompatible；`TestUIUXMotion*` 36→37、token 子测 22、
  新增 golden 4（总 1416）。`TestUIUXMotionToggleGroupSolid`
  `-count=3` PASS 1.828s；最终文案改动后复跑 `docs/tutorial` /
  `tools/docsite` PASS。

### Round 19（2027-01-01）：Segmented 禁用态并入统一 thumb 层

- **背景**：antd 6.7.2 的 `@rc-component/segmented@1.4.0`
  `es/index.js:210-226` 无条件渲染 `MotionThumb` 与每个 radio item
  （`disabled` 只传给 item / root，不移除 thumb）；antd
  `segmented/style/index.js:5-10,195-197` 的 disabled 规则只覆盖
  `color: colorTextDisabled` / cursor，不取消 selected item 的
  `itemSelectedBg`、`boxShadowTertiary` 或 thumb 的 300ms 过渡（旧 v1
  的 disabled 分支把 item 自绘成静态 `t.Surface` 底 + `colorBorder` 1px 边框 +
  `t.Text.Alpha(.45)` 的选中文字，且完全跳过 thumb）。v2
  `ant/segmented.go:106-123,131-170` 已是“透明 item + 统一 thumb +
  统一 TextDisabled”。本轮按此对齐 v1，未改 v2。
- **实现**：`ant/segmented.go` 的 thumb 几何计算去掉 `!cfg.disabled`
  限制（合法 selected 的禁用组也建立同一 `AnimateTo` 通道与
  `thumbReady`）；抽出的 `drawThumbFallback` 仍供首帧无上一帧 bounds
  时使用。disabled 分支改为 `TextColor(internal.TextDisabled(t))`、
  `Background(ui.Transparent)`，仅在 `!thumbReady` 时调用统一 fallback
  （不再手写 `t.Surface`、`it.Border(1, t.Border)` 或选中的深一档
  alpha）。原有 outline / 非禁用过渡路径、hover/pressed 与 token
  未动；默认 light/dark 和 standard/compact 下禁用组现在都由
  `thumb` 画 `BgElevated(t)` 底 + 轻阴影（light 白、dark #1f1f1f）。
- **回归**：新增 `ant/uiux_segmented_disabled_test.go` 顶层
  `TestUIUXMotionSegmentedDisabledThumb`（`TestUIUXMotion*` 37→38、
  token 22 不变）。`first_frame_fallback` 子测断 NewTester 首帧与第 2
  帧逐像素一致且无 pending（overlay 删 disabled 的
  `drawThumbFallback(it)` 调用会 FAIL：“会闪烁”）。标准亮色下 3 个
  `tt.Frame` 后断：无 pending；
  thumb 宽度 55–80（实测 64）；选中项空白处 255 白底；
  `uiuxToggleDarkest` 选中文字最深 191（旧 HEAD 154，旧该子测在
  首个文本断言即 FAIL）、未选中 184（同一 TextDisabled 在 #f5 上的
  混色）；选中 item 顶边内沿 >230（旧 `colorBorder` 217）；thumb
  左下缘阴影 242 <245（旧白块处 245）。随后程序改 `selected=2`：
  t=0 旧段仍白、新段不白且 `FramePending`；`Advance(300ms)` 后旧段
  不白、新段白、停帧（rc-segmented MotionThumb 不看 disabled）。
- **截图基线**：仅 `select-18`（分段禁用）×4 主题（light/dark ×
  standard/compact）变化：standard bbox (63,15)-(199,52)、137×38、
  1745/3025 changed（light/dark）；compact (52,12)-(168,39)、117×28、
  1327/2058 changed。差异全在禁用 Segmented 控件内；以下为 light：
  selected 由白底+1px border 转为白底 thumb + 轻阴影；unselected 的
  245 轨底不变；选中文字由 154 浅为 191、未选中 184 保持；top edge
  217→白/244。dark 选中 thumb 是 `BgElevated` #1f1f1f，仍无旧 border。
  未选中项因由 LayoutBg 底改为透明，个别亚像素 AA fringe 也随底色
  微变（例如 light-standard (165,35) 245→210,184,210），最深 184 与
  轨底/几何不变；并非未选中区域逐像素未动。
  其余 golden 与 Gallery 不变。`TestControlScreenshots` PASS 17.672s、
  `TestGalleryBaselines` PASS 1.050s。
- **边界**：本轮只对齐 disabled Segmented 的统一 thumb/文字/阴影；
  ToggleGroup 点击 Wave、Switch inner 文字滑动等仍留 §3。disabled
  改选只断言 t=0 与 300ms 端点（150ms 中间态已有同机制的启用
  `TestUIUXMotionSegmentedThumbTransition` 覆盖）；dark 只由 4 张
  新 golden 覆盖，未新增 dark 像素子测；disabled hover/pressed 不变
  仅临时探针验证未加永久断言；disabled cursor 仍 default（antd CSS
  `cursor:not-allowed`，v1/v2 同样未做）；disabled 分支未注册 200ms
  color Transition（静态色不变无差异，运行中切 Disabled 无过渡）。
- **独立审查**：两名只读子智能体在临时副本核对 antd/rc-segmented、
  v2 映射、测试/golden/文档并做 mutation；未改工作树。首轮指出并已
  修：① A 发现当前 3 帧后才验，删 disabled `drawThumbFallback(it)`
  调用仍会漏过（首帧会从白变 #f5 闪烁）；补 `first_frame_fallback`
  子测“首帧与第2帧逐像素一致”（overlay 删 fallback 已实测 FAIL）。
  ② B 指出文档把 light 的 154/191/184/217/245 等值泛化到 dark；
  已限定这些为 light，并写 dark thumb `BgElevated` #1f1f1f（golden
  实测 dark 选中底 #1f1f1f、旧选中字 110→新 87、旧 border 66）；
  另补“未选中 AA fringe 也因透明底微变，最深 184/轨底/几何不变”。
  ③ 文档初验/待复跑与 CHANGELOG 悬空 §3 引用已回填；测试错误文案把
  184 的底改为 #f5。复核 mutations 均被抓住：旧 disabled 分支+
  `!cfg.disabled`→154≠191；仅加回 Border→217 非硬边；去 shadow→245
  非<245；Text.Alpha(.45)→154；仅恢复 gate 或去 300ms transition→
  programmatic change FAIL；删 disabled fallback→首帧逐像素不一致。
  A 确认 disabled 静态白/阴影来自 antd item-selected、MotionThumb
  只在位移过渡期间可见，v1/v2 “统一 thumb” 是实现映射、视觉结论
  正确；disabled hover/press 不响应、越界保护、v2 未改均核对。两位
  最终 **P1/P2=0**，可提交；disabled cursor default、disabled 分支
  Transition 未注册、dark hover/pressed 无单独像素断言、hover/press
  不变量无永久断言作为边界保留。
- **最终验证**：`go test -count=1 ./...` 全绿（ant 48.423s、samples
  43.314s、docs/tutorial 22.196s、tools/docsite 12.608s、gallery
  6.045s、internal 0.173s 等）；`TestControlScreenshots` PASS 17.672s、
  `TestGalleryBaselines` PASS 1.050s；`gofmt -l .` 无输出、`go vet ./...`、
  `golangci-lint run ./...`（0 issues）、`go run ./internal/check`、
  `git diff --check` 通过；`TestUIUXMotion*` 37→38、token 子测 22、
  golden diff 4（select-18 ×4）、总数不变 1416；新目标测试
  `-count=3` PASS 3.228s。旧 HEAD + 最新测试在 154≠191 FAIL。最终
  文案改动后复跑 `docs/tutorial` / `tools/docsite` PASS（11.368s /
  5.598s）。

### Round 20（2027-01-01）：Segmented 禁用态 cursor 与文字色过渡

- **背景**：Round 19 已把 Segmented disabled 并入统一 thumb / TextDisabled，
  但边界还留两项：antd `segmented/style/index.js:5-10` 对 disabled
  item（含 :hover / :focus）设置 `cursor: not-allowed`，且 `:76-80`
  的 `.ant-segmented-item { transition: color 200ms }` 在段禁用时仍存在。
  v1 Round 19 的 disabled 分支在 Transition / AnimateColor 前直接
  `continue`：`tt.Cursor()` 为 0（CursorDefault），运行中切换
  `Disabled()` 时文字色直接跳变。v2 原有的 `ui.Animate` 已接颜色，
  但 cursor 同样未设置（属 antd 侧补全，不改 v2）。
- **实现**：`ant/segmented.go` 把 `it.Transition({Duration:
  itemMotion.Duration, Ease: itemMotion.Ease, Colors:true})` 提到
  `if cfg.disabled` 之前、对 item 每帧无条件注册；disabled 分支加
  `it.Cursor(ui.CursorNotAllowed)`，文字改为
  `it.AnimateColor("ant.segmented.item.fg", internal.TextDisabled(t),
  itemMotion)`。非禁用 outline 路径同一 transition 不变，初始 disabled
  的 AnimateColor 只落种子目标，不新增 pending；未改 token / v2，不新增
  golden。提前的 Transition 也有可观察作用：v0.11.1 的 `Colors` 不补间
  文字（disabled 文字由 AnimateColor 独立驱动），但 item 元素背景/边框
  仍由它补间；悬停未选项时切 Disabled，背景应从当前 hover 色淡回轨底，
  回启用时再淡入。
- **回归**：扩展现有 `ant/uiux_segmented_disabled_test.go` 的同一顶层
  `TestUIUXMotionSegmentedDisabledThumb`（顶层数仍 38、token22）：
  主断言内新增鼠标停在禁用选中项上 `tt.Cursor()==ui.CursorNotAllowed`；
  `Move` 后 / `Press` 后与静止帧逐字节一致、无 pending、selected 仍 1、
  CancelPress 后 cursor/像素保持；再停在未选禁用项「全部」也断
  cursor=not-allowed 且不改变像素/不请求帧（锁住 cursor 只设选中项的
  mutation）。`disabled_color_transition`（light、默认 middle / 标准
  密度）断初始禁用选中文字 191 → `Disabled(false)` 后 pending 且 t=0
  191 → 80ms ≈82（CSS ease，191→31）→ 240ms 31 且停帧；回
  `Disabled(true)` 依次 31 → 80ms ≈140 → 240ms 191 且停帧。用 240ms
  已到位（非 320ms）钉住 200ms 时长：disabled 的 AnimateColor 改用
  thumbMotion（300ms/EaseAntdInOut）时 80ms ≈47，或只把 token 的
  duration 从 200ms 改为 300ms（保留 CSS ease）时 80ms ≈120，均 FAIL。
  新增 `disabled_background_transition`：hover 未选「全部」稳定 240 →
  `Disabled(true)` t=0 仍 240 且 pending → 80ms 严格 240..245 → 240ms
  245 且停帧；回 `Disabled(false)`（指针仍在该项）t=0 245 → 80ms 中间
  → 240ms 240 且停帧。它锁住 Transition 提前：去 hoist 的 mutant t=0
  直接跳 245，FAIL。
- **截图基线**：初始 disabled 静态像素、旧 4 张 golden 与 Gallery 全部
  不变（最终 `TestControlScreenshots` PASS 31.450s、Gallery PASS
  0.719s，golden diff 0）。新增的 cursor/运行中过渡断言为状态测试。
- **边界**：本轮只补 Segmented disabled cursor 与文字颜色切换过渡；
   disabled 的 `::after` hover 规则在 antd 本就排除禁用 item（hover 不变
  色），但 `::after` 的 200ms opacity/background-color 过渡在禁用态仍
  定义，悬停中切换 Disabled 仍有背景淡出/淡入（上面已补断言；未加
  pressed 中切换的永久断言）。
  新颜色/背景数值断言仅覆盖 light、默认 middle / 标准密度；dark / compact
  的禁用静态由 Round 19 golden 覆盖，运行中切换无 dark 像素断言。
  cursor 只设 item 而非 group（rc-segmented 给每个禁用 option 自身
  item-disabled class）；它只补 antd 的 disabled 规则，同一 CSS :79 的
  启用 item `cursor:pointer` 仍未对齐（v1 启用项当前 CursorDefault，
  v2 也未设），留 §3；其它控件 disabled cursor 仍未逐一对齐，v2 cursor
  未改。
- **独立审查与修订**：两名只读子智能体核对 antd / rc-segmented、测试、
  golden 与文档并做 mutation。首轮核心实现 P1=0，但均指出测试缺口：
  A 发现仅提前 Transition 的改动无断言（去 hoist mutant 存活），B 发现
  80ms 区间无法区分 200ms/300ms（300ms mutant 存活）；另指出 cursor
  只测选中项（只设选中项的 mutant 存活）、缓动值未锁、light 限定和启用
  pointer 边界。修订补上背景过渡/240ms 停帧/82/140 CSS ease/未选 cursor
  断言并回填文档（hover-only 文案、300ms mutant 两种口径亦按实测写准）。
  两名在独立临时副本 delta 复核均给出 **P1/P2=0，可提交**：去 hoist→
  t0 245 FAIL；300ms（AnimateColor 改用 thumbMotion→80ms 47≠140；
  token duration 改 slow→80ms 120≠82）FAIL；cursor 只设选中项→未选项
  cursor 0 FAIL。复核未发现新 flake（逻辑时钟、count3 通过），原工作树
  未改，临时副本已清理。
- **最终验证**：修订后 `go test -count=1 ./...` 全绿（ant 78.524s、
  samples 58.847s、docs/tutorial 33.169s、tools/docsite 14.014s、
  gallery 9.012s、internal 0.724s 等）；目标
  `TestUIUXMotionSegmentedDisabledThumb` `-count=3` PASS 33.295s；
  `TestControlScreenshots` PASS 31.450s、`TestGalleryBaselines` PASS
  0.719s；`gofmt -l .` 空、`go vet ./...`、`golangci-lint run ./...`
  （0 issues）、`go run ./internal/check`、`git diff --check` 全过。
  `TestUIUXMotion*` 顶层 38、motion token 22、golden diff 0（总数仍
  1416）。旧 HEAD（1d47cd4d）+最新测试在首个 cursor 断言 FAIL（got 0）。
  最终文档回填后复跑 `docs/tutorial` / `tools/docsite` PASS。

### Round 21（2027-01-01）：Segmented 启用 item cursor:pointer

- **背景**：Round 20 已给 disabled Segmented item 设 `CursorNotAllowed`，但
  antd `segmented/style/index.js:79` 的 `.ant-segmented-item { cursor:
  pointer }` 是基础规则，disabled 才覆盖 not-allowed；v1 启用路径未调
  Cursor，Round 20 后启用项 `tt.Cursor()` 仍为 0（CursorDefault）。v2
  同样未设（本轮 v1 按 antd 补全，不改 v2）。
- **实现**：`ant/segmented.go` 在每个 item 的 Transition 之后、
  `if cfg.disabled` 之前无条件 `it.Cursor(ui.CursorPointer)`；disabled
  分支继续用 `it.Cursor(ui.CursorNotAllowed)` 覆盖，回启用时逐帧重建
  自然恢复 pointer，不残留 not-allowed。不改 Transition / AnimateColor、
  布局、token，无 golden 变化。
- **回归**：现有 `TestUIUXMotionSegmentedHoverPressedTransition`（light、
  默认 middle / 标准密度）在未选与选中项 hover 处均断
  `tt.Cursor()==ui.CursorPointer`；扩展
  `TestUIUXMotionSegmentedDisabledThumb` 的 `disabled_background_transition`
  （light、默认 middle）：启用未选 hover pointer → `Disabled(true)` 同帧 not-allowed
  → `Disabled(false)` 同帧恢复 pointer，原 not-allowed/像素断言保持。
  顶层仍 38、token22。旧 HEAD（1ea53d0d）+最新测试两测试均 FAIL：
  `cursor=0 want CursorPointer`。
- **独立审查与修订**：两名只读子智能体核对 antd CSS、回启用/禁用往返、
  测试、golden 与文档并做 mutation。首轮均 P1=0；A 报唯一 P2：只断言未选
  启用项 pointer，把实现改成“仅未选设 pointer”的 mutant 仍 PASS；B 列
  同一测试缺口与 light/middle/“未选”口径。已补现有选中项 hover 的
  `tt.Cursor()==ui.CursorPointer` 断言（overlay 只给未选设 pointer 现在
  `uiux_segmented_motion_test.go:200` FAIL cursor=0）；文档限定 light、
  默认 middle/标准密度并写清未选与选中。另实测 disabled not-allowed 后
  再写 pointer 会被现有断言抓（cursor=1 want CursorNotAllowed）。两名
  delta 复核最终 **P1/P2=0，可提交**（B P3=0）；small/large 与点击后
  pointer 仅临时探针验证正确，未加永久断言，列边界。
- **最终验证**：修订后 `go test -count=1 ./...` 全绿（ant 73.459s、
  samples 56.974s、docs/tutorial 36.598s、tools/docsite 19.662s、
  gallery 10.037s、internal 1.013s 等）；两条目标测试 `-count=3` PASS
  40.084s；`TestControlScreenshots` PASS 33.061s、`TestGalleryBaselines`
  PASS 0.856s；`gofmt -l .` 空、`go vet ./...`、`golangci-lint run ./...`
  （0 issues）、`go run ./internal/check`、`git diff --check` 全过。
  `TestUIUXMotion*` 顶层 38、motion token 22、golden diff 0（总数仍
  1416）。最终文档回填后复跑 `docs/tutorial` / `tools/docsite` PASS。

### Round 22（2027-01-01）：Switch inner padding/margin 文字滑动

- **背景**：antd 6.7.2 `switch/style/index.js:155-229` 的
  `.ant-switch-inner` 总是渲染 checked / unchecked 两个 span
  （`@rc-component/switch@1.0.3 es/index.js:58-66`），并用 inner 的
  `padding-inline-start/end` 与 span 的 `margin-inline-start/end`
  四条 200ms `ease-in-out` 过渡合成滑动；根宽是 inline-block 自然宽
  = max(minWidth, innerMax+innerMin+最宽标签)。v1 旧实现只渲染当前
  一个 label，并用 Gap+Justify 在两组子元素间换位：off→on 时旧「关」
  立即消失、新「开」直接出现在终点，且带字根宽 44（antd 45）。v2
  的 Switch 仍是简化布局，本轮按 antd 补齐 v1，不改 v2。
- **对照实测**：用 antd 6.7.2 SSR + 本机 Chrome 无头实测（light、
  默认 middle）：默认「开/关」45×22，off checked xrel −14、unchecked
  24；on checked 9、unchecked 47；小号 36×16 为 −14/18 → 6/38；
  「已开启/已关闭」69×22 为 −38/24 → 9/71（两个 span 宽 36、文字
  居中）；窄标签「I/1」minWidth 占优，根 44、span 宽 11、居中；
  80ms CSS ease-in-out(0.4)=0.3319 的中点也与下面断言吻合。
- **实现**：`ant/switch.go` 按 antd 公式计算 `pad=t.Space(.5)`、
  `innerMin=knob/2`、`innerMax=knob+3*pad`；用
  `c.MeasureText`（`FontText(t,.86)`）取两个标签的最大宽，
  `trackW=max(minW,innerMax+innerMin+labelW)`、
  `contentW=trackW-innerMax-innerMin`、
  `shift=contentW+2*innerMax-(knob+2*pad)`。root 用 `Width(trackW)`
  并去掉 Gap；inner 是 root 内 `Absolute().Start(0).Top(0).Size(...)`、
  `Radius(h/2).Clip()` 的裁剪层，两个 label 各为同宽 `contentW`、居中
  的绝对定位 Box，始终都在树中。checked/unchecked 逻辑 x 目标按
  off (`innerMax-shift`, `innerMax`) / on (`innerMin`, `innerMin+shift`)
  用两条 `AnimateTo("ant.switch.inner.checkedX/...uncheckedX",
  target, MotionSwitchHandle())`（200ms EaseInOutCSS，与 handle 共用
  token）逐帧从当前值补到新目标；knob 继续以 Key+Position 做 200ms
  位移并加 `ZIndex(1)` 盖在 inner 之上（对应 antd positioned handle）。
  :active 时可见 span 目标再按 antd margin 微移：默认 `2*pad=4`、
  小号 `pad=2`，disabled/loading guard；RTL 走同一个逻辑 Start。
  无文字 Switch 仍 44/28、布局不变；未改 token / v2。
- **回归**：新增 `ant/uiux_switch_inner_motion_test.go` 顶层
  `TestUIUXMotionSwitchInnerTextSlide`（`TestUIUXMotion*` 38→39、
  token 22 不变），11 子测：`default_slide`（45×22；off 关 x=+24 →
  on 开 x=+9；t0 旧字不动、80ms 开可见宽 5.633/关 x=+31.633、200ms
  到位停帧；反向 80ms 开 x=+1.36/关可见宽 5.633，200ms 回 off）、
  `small_geometry`（36×16，18→6，80ms 4.638/11.362）、`long_labels`
  （69×22，24→9，宽 36）、`narrow_labels_min_width`（44×22、11px
  span 内文字居中）、`mixed_length_labels`（checked「开」/unchecked
  「已关闭」根 69×22，
  off 已关闭 x=+24 W36、on 开居中 x=+21 W12；labelW 只取 checked 会
  FAIL 45≠69）、`active_nudge_off/on`（80ms ±1.3275、200ms
  ±4，取消 200ms 回原）、`active_nudge_small_and_guards`（小号 2px，
  disabled/loading 不动）、`click_release_continues_from_nudged`
  （按下 200ms 后松开：on+calls=1，t0 仍 28→80ms→200ms 到 on，
  无跳回）、`reversal_continues_from_current`（80ms 中段反向 t0
  保持当前可见 bounds，回程后回到 off）、`rtl_mirror`（RTL on
  开 X=+24、80ms +31.633/开+关 5.633、200ms 关 +9）。旧 Round9
  `TestUIUXMotionSwitchPressedHandleStretch` 的 `label_stays_put`
  按 antd :active 改名 `label_active_nudge`，断按下 80ms 右移 1.3275、
  200ms 右移 4、取消 200ms 回原；handle 拉伸其余 10 子测继续通过。
- **截图基线**：仅 `select-26`（轨道文字与尺寸）×4 改变：light-
  standard 980 像素 bbox (20,16)-(113,41)；dark-standard 811、
  (19,16)-(113,39)；light-compact 781、(13,12)-(91,31)；
  dark-compact 683、(13,12)-(91,30)。全部差异在两个带字 Switch
  控件内，其余 1412 张及 Gallery 4 张不变，总数仍 1416。
- **边界**：v1 的 `AnimateTo` 重定目标时总是完整 200ms，不模拟 CSS
  `reversing-shortening`：真实 antd 6.7.2 在 t=80ms 撤销时新的
  padding/margin transition duration≈66ms（200×easeInOut(.4)），rev+66
  已到端点；v1 要到 rev+200ms。`reversal_continues_from_current` 只保证
  from-current 连续、无跳变，不声称时序与 antd 等价；padding 过渡中按下
  active margin 的独立重定目标也有同类单通道合成近似。这是既有
  `AnimateTo` 全局语义（handle inset 等相同），本轮不改动效引擎。
  knob 的 `ZIndex(1)` 是防御性层序（常规几何下文字与 knob 留 4px 间距；
  mutation 仅少量抗锯齿像素差，无专门断言）；disabled/loading 的 active
  guard 与既有 handle 保守写法一致（MyGo Pressed 对 disabled 已返 false）。
  :active 与 mid 数值仅 light / 默认 middle（dark/compact 只有静态 golden）；
  未单独断言 padding 过渡进行中按下的 active。旧 HEAD（6956bab8）+最新测试：
  `TestUIUXMotionSwitch` `InnerTextSlide` 11 子测全 FAIL（首断言默认根宽
  44≠45）、`SwitchPressedHandleStretch` 在 `label_active_nudge` 80ms
  文字未移 FAIL。
- **独立审查与修订**：两名只读子智能体核对 antd/rc-switch、真实 SSR
  几何、源码、测试与 golden 并做 mutation。A 在进展中发现 `labelW`
  只取 checked 的 mutant 仍存活（原 long 是等宽标签）；已补
  `mixed_length_labels`（根 69×22，on「开」居中 x=+21），overlay
  mutant 现 FAIL 45≠69。A 还指出 CSS `reversing-shortening` 的真实
  时序差（列入上面的已知边界）及 ZIndex/guard 未锁（保留为防御性
  写法并如实记录）；B 独立核对旧 HEAD 全红、golden 像素/bbox、mutation
  与 11 子测/计数，并指出 lead 的临时 z-probe 文件须删除（已删、status
  恰 9 项）。最终两名复核均 **P1/P2=0，可提交**；无未处理 blocker。
- **最终验证**：`go test -count=1 ./...` 全绿（ant 49.218s、samples
  33.769s、docs/tutorial 20.247s、tools/docsite 10.267s、gallery
  6.184s、internal 0.236s 等）；两条目标测试 `-count=3` PASS 0.751s；
  `TestControlScreenshots` PASS 17.811s、`TestGalleryBaselines` PASS
  0.597s；`gofmt -l .` 空、`go vet ./...`、`golangci-lint run ./...`
  （0 issues）、`go run ./internal/check`、`git diff --check` 全过。
  `TestUIUXMotion*` 顶层 39、motion token 22、golden diff 4（仅
  select-26 ×4）、总数 1416。最终文档回填后复跑 `docs/tutorial` /
  `tools/docsite` PASS。

### Round 23（2027-01-01）：Select 家族 clear 颜色 200ms ease 过渡

- **背景**：antd 6.7.2 `select/style/index.js:48-90` 的 `.ant-select-clear`
  在 :hover 或 :focus-visible 从 `colorTextQuaternary` 变到 `colorIcon`
  （默认映射 `TextTertiary`），并明确有 `transition: color 200ms ease,
  opacity 200ms ease`（:72）；`select-input.js:159-168`（transition :164）
  的 suffix 同样有
  opacity/color 200ms ease。Round 15 只对齐了静态端点色，v1 的 hover /
  focus-visible 变色仍瞬时；本轮只补 color 过渡，opacity 与 clear 出现/
  消失、suffix 淡入淡出和 clear 绝对定位/尺寸仍列 §3，未声称已对齐。
- **实现**：`ant/variant.go::selectClearIconColor` 改为
  `(t, host ui.Element, active bool)`：端点色仍 Quaternary → Tertiary，
  返回 `host.AnimateColor("ant.select.clear.color", target,
  internal.MotionInput())`（MotionInput 是 200ms CSS 默认 ease，和 antd
  clear 的 color 时长/曲线一致，不新增 token）。7 个控件、5 处调用点
  （Select、SelectMulti、SelectSearch、Combobox/Autocomplete 共用
  comboboxCore、Cascader/TreeSelect 共用 triggerBox）都在持久 trigger
  host（sel.Trigger / trigger / frame / el）上建通道；clear 隐藏的帧也
  以 active=false 调 helper 保持常态目标，因此隐藏≥200ms 停稳后从外部
  直接移入 clear 所在位置仍从 191 开始补间（隐藏<200ms 则 host 从当前
  中间态继续，这是保留过渡状态而非错误）。showClear 门控、点击清值、焦点/KeepFocus、
  Access/TabStop、布局都不变；未改 opacity/suffix/token/v2/golden。
- **回归**：新增 `ant/uiux_select_clear_color_motion_test.go` 顶层
  `TestUIUXMotionSelectFamilyClearColor`（`TestUIUXMotion*` 39→40、
  token22 不变）：7 个 kind 子测 hover 进 clear 时 t0=191/pending →
  80ms≈156（191→140 的 CSS ease(0.4)=0.6825）→200ms=140 停帧；移回
  触发器中心 t0=140 →80ms≈175 →200ms=191 停帧；再次 hover clear 到
  140 后直接移出 root、隐藏 400ms 停稳，再直接移到原 clear rect，
  t0=191 →80ms≈156 →200ms=140（root trigger 的 300ms 边框动效还在，
  故 400ms 再断停帧且仍140）。这条 abrupt-leave 路径能区分“隐藏帧是否
  调用 baseline”：只跳过隐藏帧调用的 mutant 在 select 首帧 140≠191
  FAIL。把通道仅挂 clear x 的变体因新 x 首帧 `Hovered=false` 会先
  seed 191 再补间，8 子测仍 PASS；本测不区分 host 与 x（host 额外保留
  隐藏期间 <200ms 的过渡状态，是更稳、贴近 antd 持久节点的选择），
  记为未覆盖写法。
  `focus_visible_select` 子测：Tab 到 trigger 时 clear 191；再 Tab 到
  clear 的 focus-visible t0=191/pending →80ms≈156 →200ms=140，400ms
  后停帧。现有 `TestUIUXMotionSelectFamilyClearIcon` 与
  `TestUIUXMotionSelectFamilyClearFocus` 的 Tab 搜索 clear 循环改为
  等 200ms 颜色到位后再看 140（不是削弱，是过渡后不应再即时）；回退
  这一等待会让两个旧测的 5 组 focus/keyboard_enter 全 FAIL。
  `select-input.js` 的 suffix 引用为 159-168（transition:164）。
- **边界**：仅做 clear 的 color；opacity / clear 出现消失 / suffix 淡入
  淡出与绝对定位 12×12 仍列 §3。把通道仅挂 `clear x` 的 mutant 8子测
  PASS、现有用例不能区分，记为未覆盖；host 额外保留隐藏期<200ms 中间
  态，是更稳的选择。动态把 `AllowClear()` 跨帧 true→false→true 切换
  未测（false 帧不喂 helper，可能保留旧 target，在 temp 探针复现了
  140 停留的陈旧回程）。
- **独立审查与修订**：两名只读子智能体核对 antd CSS/端点色/曲线、
  7 个控件、测试与 docs 并做 mutation。首轮核心 **P1=0**；B 发现旧
  direct-entry 子测先经中心把颜色回191才隐藏，不能锁隐藏 baseline
  （x-host 与“隐藏不喂 baseline”两 mutant 都存活）——已改
  abrupt-leave 路径，后者现 select 首帧 140≠191 FAIL；前者在当前
  MyGo 新 x 首帧 Hovered=false 会先 seed191 再补间，8子测仍 PASS，
  故删去不实论证并记为未覆盖。A/B 另核对：立即色 8子测全FAIL、单改
  SelectMulti 只 multi FAIL、错曲线/时长/180ms 均被156±2抓；删除旧
  Tab 等待使5组 focus/keyboard_enter 全FAIL，等待必要。`select-input.js`
  引用改159-168（transition:164），“7控件5处调用”已写准，边界补
  dynamic AllowClear。最终复核 **P1=0、P2=0，可提交**。
- **最终验证**：`go test -count=1 ./...` 全绿（ant 71.225s、samples
  56.493s、docs/tutorial 28.874s、tools/docsite 15.211s、gallery
  7.656s、internal 0.659s 等）；三个 Clear 顶层测试 `-count=3` PASS
  35.021s；`TestControlScreenshots` PASS 22.272s、`TestGalleryBaselines`
  PASS 0.557s；`gofmt -l .` 空、`go vet ./...`、`golangci-lint run ./...`
  （0 issues）、`go run ./internal/check`、`git diff --check` 全过。
  `TestUIUXMotion*` 顶层 40、motion token 22、golden diff 0（总数仍
  1416）。旧 HEAD（d846653e）+最新测试：新顶层 7 kind hover t0=140
  （应191）与 focus-visible t0 全 FAIL；现有 ClearIcon/ClearFocus 端色
  测试通过。最终文档回填后复跑 `docs/tutorial` / `tools/docsite` PASS。

### Round 24（2027-01-01）：Button / Switch 状态光标对齐

- **背景**：antd 6.7.2 `button/style/index.js:33` 根 `.ant-btn{cursor:pointer}`；
  `:79-82` 的 `&-loading{cursor:default}`；`button/style/variant.js:244-250`
  disabled `cursor:not-allowed`。Button 的样式输出在 `index.js:213-223` 先
  Shared 后 Variant，同 specificity 的 disabled 规则后出，所以 disabled+loading
  为 not-allowed 而非 default。Switch `switch/style/index.js:249` 根
  `cursor:pointer`，`:263-270` 的 `&-loading, &-disabled`（含 `*` 后代）为
  not-allowed；Switch 的 loading 并入 mergedDisabled，与 Button 的
  loading=default 不同。v1 此前只有 Segmented（Round 20/21）与原生链接等显式
  Cursor，Button/Switch 的 default/disabled/loading 实测都落回
  CursorDefault(0)；本轮只补这些小切片。
- **实现**：`ant/button.go::Button` 在共享 root 上按 `cfg.disabled`→
  CursorNotAllowed、`cfg.loading`→CursorDefault、否则 CursorPointer；全部
  variant/shape/size 共用 root，不改既有过渡、点击 guard、
  Disabled/DimDisabled(false) 或布局。`ant/switch.go` 新增包内
  `switchCursor(cfg)`：`cfg.disabled || cfg.loading` → CursorNotAllowed，否则
  CursorPointer；Switch track root 与 SwitchWithLabel 的可点击文字都设它。
  SwitchWithLabel 是 v1 自有的「轨道+可点击文字」包装（antd 没有对应组件），
  文字与轨道同步 pointer/not-allowed，Row 的 Gap 仍 CursorDefault。v1 未给
  cursor 加过渡，每帧按状态重设（Button 的 transition 属性列表本就不含
  cursor；按钮按下不改变 cursor）。未改 token、导出 API、颜色、几何、golden 或 v2。
- **回归**：新增 `ant/uiux_button_switch_cursor_test.go` 顶层
  `TestUIUXButtonSwitchCursor`（不属于 `TestUIUXMotion*`，motion 顶层仍 40、
  token 22 不变）4 个子测：
  - button_variants_pointer：default、primary、dashed、text、link 与
    primary+danger 六种外观组合 hover 均 CursorPointer（danger 是 antd
    独立标志、不是 variant）；其中 default 另验 :active 按下期间仍 pointer。
  - button_state_sequence：pointer → disabled not-allowed（切换当帧）→ 加
    loading 仍 not-allowed（disabled 优先）→ 只 loading 为 CursorDefault →
    回启用 pointer → 移出范围 default。
  - switch_state_sequence：关/开 pointer → disabled not-allowed → 加 loading
    仍 not-allowed → 只 loading 也 not-allowed → 回启用 pointer → 移出范围 default。
  - switch_with_label_cursor：track/文字 pointer、两者间 Gap 为 default → 文字
    disabled not-allowed、track disabled not-allowed → 只 loading 文字
    not-allowed → 回启用文字 pointer → 移出范围 default。
- **边界**：Button 显式 variant/其它 color/Ghost/Circle·Round/Size/Block/
  仅图标与上述六种外观共享同一 root，未逐一断言；:active 仅 default，
  Switch loading-only 仅 on=true，SwitchWithLabel loading-only 只断文字
  （与轨道共用 helper）且回启用只断文字。antd Switch 根
  `transition: all 200ms` 虽含 cursor 名，但 cursor 是 discrete，不随颜色
  连续补间；v1 未设 cursor 过渡，只对齐端点值。其它控件 cursor 仍在 §3。
- **旧 HEAD 与独立审查**：旧 HEAD 2368397e + 本次新测试 4/4 子测 FAIL
  （各子测首项 pointer 断言 cursor=0，test:84/112/153/203）；当前 4/4
  PASS、`-count=3` PASS 0.700s。两名只读审查核对 antd es 行号、specificity
  与生成顺序、MyGo Cursor/Disabled 继承及 mutation；最终 **P1=0、P2=0，可
  提交**。Lead 5 个 mutant 全抓：Button loading→pointer（loading-only
  1≠0）、loading 先判（disabled+loading 0≠8）、Switch 去 loading 分支
  （loading-only 1≠8 且文字 loading 1≠8）、删 lbl.Cursor（文字启用
  0≠1）、Row 设 pointer（Gap 1≠0）；A/B 另分别 7/9 个 mutant 全抓（含
  Button loading→NotAllowed 8≠0、Switch loading→default 0≠8、只 default
  Button pointer→其它预设 0≠1、删 track.Cursor→轨道 0≠1），B 另复跑全量
  PASS 与 `-count=20` PASS。A/B 的 P3 措辞（六项是外观组合、覆盖边界、
  Switch `transition: all` 的 cursor 离散性）已并入上文；无未处理 P1/P2。
- **最终验证**：`go test -count=1 ./...` 全绿（ant 92.283s、samples
  61.452s、docs/tutorial 41.600s、tools/docsite 19.685s、gallery 7.304s、
  internal 1.483s 等）；目标 `-count=3` PASS 0.700s；`TestControlScreenshots`
  PASS 38.237s、`TestGalleryBaselines` PASS 0.906s；`gofmt -l .` 空、
  `go vet ./...`、`golangci-lint run ./...`（0 issues）、
  `go run ./internal/check`、`git diff --check` 全过。`TestUIUXMotion*`
  顶层 40、motion token 22、golden diff 0（controls 1416 张）。最终文档
  回填后复跑 `docs/tutorial` / `tools/docsite` PASS。

### Round 25（2027-01-01）：Checkbox / Radio / Radio.Button 选择族光标对齐

- **背景**：antd 6.7.2 `checkbox/style/index.js` 的 wrapper（:33）与内部
  checkbox（:52）、input（:95）均 `cursor:pointer`；wrapper-disabled
  （:180）与 checkbox-disabled/input（:186）均 `not-allowed`。
  `radio/style/index.js` 的 wrapper（:120）、Radio（:148）、input（:180）
  为 pointer；wrapper-disabled（:129）、Radio-disabled/input（:205-211）、
  disabled+span（:221）为 not-allowed。Radio.Button wrapper（:281）为
  pointer、其 disabled（:440）为 not-allowed。本轮之前 v1 仅 Button/Switch/
  Segmented/原生链接设置过 cursor；Checkbox、CheckboxState、
  CheckboxGroup、Radio、Toggle、ToggleGroup（antd Radio.Button 语义）
  探针全部落回 CursorDefault(0)。本轮补这些选择族控件的 cursor。
- **实现**：`ant/checkbox.go` 新增包内 `choiceCursor(cfg)`：`cfg.disabled`
  → CursorNotAllowed，否则 CursorPointer；`Checkbox`、`CheckboxState`、
  `Radio` 的 `CheckboxBase`/`CheckboxStateBase`/`RadioBase` 整行 root 设它，
  `CheckboxGroup` 主框（CheckboxStateBase）也设；子框沿既有原子计数把
  `cfg.disabled` 置 true，经 Checkbox 同一 helper 生效。`ant/segmented.go`
  的 `Toggle` 只在可点击的 `ToggleBase` `el` 设（host Row 的空白保持
  default），`ToggleGroup` 对每个 `parts.Segment(i)` item 设（组容器本身
  不设，outline/solid 共用）；全部回启用逐帧重设回 pointer。没有新增
  loading 规则（这些控件不支持 Loading），也没有 Cursor Transition；
  未改 token、导出 API、颜色、几何、golden 或 v2。
- **回归**：新增 `ant/uiux_choice_cursor_test.go` 顶层
  `TestUIUXChoiceCursor`（非 `TestUIUXMotion*`，motion 顶层仍 40、token
  22 不变）6 个子测：
  - checkbox_and_state：Checkbox 已选根/文字 pointer；CheckboxState 初始
    CheckMixed 根/文字 pointer，切 CheckOff/CheckMixed/CheckOn 后文字仍
    pointer；hover 文字中切 disabled 当帧 not-allowed，回启用 pointer；
    禁用 Checkbox 时 CheckboxState 仍 pointer、禁用 CheckboxState 时
    Checkbox 仍 pointer；移出区域 default。
  - checkbox_group_propagates：CheckboxGroup 主框与两个子框的根/文字
    pointer；组 disabled 当帧传播到全部三者 not-allowed；回启用 pointer，
    区域外 default；主框↔首子框 Outer wrap Gap 与邮件↔短信子列 Gap
    均 default（锁住 wrap/子列过度设 pointer）。
  - radio_states：Radio 启用且已选/未选的根与文字 pointer；禁用已选/
    未选均 not-allowed；未选启用→disabled 当帧 not-allowed，禁用中改选中
    仍 not-allowed，回启用 pointer，区域外 default；RadioGroup 行间 Gap
    为 default（锁住组容器过度设 pointer）。
  - toggle_states：Toggle 选中根/文字 pointer→未选中 pointer→disabled
    当帧 not-allowed→回启用 pointer；Toggle host 外侧空白 default。
  - toggle_group_outline / toggle_group_solid：两个 Option 下三个 item 的
    根/文字 pointer；整组 disabled 当帧全部 item not-allowed；回启用
    pointer，组外侧空白 default。
- **边界**：v1 Checkbox/Radio 的根行在 Column 中被交叉轴拉伸成整列宽
  （既有可点击范围与布局），cursor 跟随该可点击 root；antd wrapper 是
  inline-flex 内容宽，本轮不改布局。CheckboxGroup 外层 wrap/内层子列、
  RadioGroup、Toggle host Row、ToggleGroup 组容器本身都不设 cursor；
  RadioGroup 没有组级 Disabled 选项（既有 API），本轮不扩 API。Loading
  对选择族不生效。未逐一断言的组合：Checkbox checked+disabled、Toggle
  选中+disabled（A 探针均得 not-allowed）、CheckboxState
  CheckOff/CheckMixed 的 disabled、CheckboxGroup 子框单独 Disabled(true)
  （组启用）；实现 `choiceCursor` 只看 cfg.disabled，checked/on 不参与
  （A 另探针组禁用+子 Disabled(false) 仍 not-allowed）。ToggleGroup 三项
  无缝铺满 48+47+47=142，给 group 容器加 pointer 也不可观测，属等价
  mutant，未断言；只断组外空白 default。
- **旧 HEAD 与独立审查**：旧 HEAD 04e720b4 源码 + 冻结测试 6/6 子测
  FAIL，各首项 pointer 断言 cursor=0（test:90/176/232/273/322/322）；
  当前 6/6 PASS、`-count=3` PASS0.430s（B 独立 `-count=3` PASS0.987s、
  `-count=20` PASS1.547s）。两名只读审查核对 antd es 行号、实现、坐标与
  测试，最终 **P1=0、P2=0，可提交**。Lead 13 个 mutant 全抓（删
  Checkbox/CheckboxState/CheckboxGroup 主框/Radio 各自 root、choiceCursor
  恒 pointer、wrap/子列/RadioGroup/host 空白设 pointer、删 Toggle el、
  ToggleGroup 无 cursor/只首项/仅 outline）；A 独立核出删 CheckboxGroup
  disabled 传播、Toggle 移到 host 等全抓；B 15 个 mutant 14 抓，唯一
  存活为 ToggleGroup group.Cursor 等价 mutant（三项无缝铺满，未断言/
  不可观测）。A 指出并已补抓的两个容器过覆盖 mutant 即子列、RadioGroup
  行间 Gap；B 的 P3 覆盖备忘（未逐一断言的组合、等价 mutant）已并入
  边界。
- **最终验证**：`go test -count=1 ./...` 全绿（ant 56.427s、samples
  42.507s、docs/tutorial 23.447s、tools/docsite 12.590s、gallery 6.871s、
  internal 0.630s 等）；目标 `-count=3` PASS0.430s；`TestControlScreenshots`
  PASS20.034s、`TestGalleryBaselines` PASS2.636s；`gofmt -l .` 空、
  `go vet ./...`、`golangci-lint run ./...`（0 issues）、
  `go run ./internal/check`、`git diff --check` 全过；`TestUIUXMotion*`
  顶层 40、motion token 22、controls golden 1416 diff 0。最终文档回填后
  复跑 `docs/tutorial` / `tools/docsite` PASS。

### Round 26（2027-01-01）：Select 家族下拉菜单项与 clear 光标

- **背景**：antd 6.7.2 `select/style/dropdown.js:86` 的 `.ant-select-item`
  `cursor:pointer`、`:93` 组标题 default、`:126` disabled option
  not-allowed。v1 的 Select 家族 options 是 `[]string` / `SelectGroup`，没有
  按项禁用字段，但 `SelectMultiMaxCount(n)` 满额时未选项会进入有效 disabled
  （`@rc-component/select` 1.12 OptionList:60/391 的 `overMaxCount` /
  `mergedDisabled`；v1 既有点击 guard 同条件，已选项仍可点移除），所以
  SelectMulti 满额未选项用 not-allowed、其余普通选项 pointer、组标题 default。
  `select/style/index.js:70` 的 `.ant-select-clear` 为 `cursor:pointer`，
  clear 仅在未禁用且 hover/focus/触屏时出现，无 disabled 变体。菜单项来自
  7 个公开构造入口（Select/SelectGrouped/SelectOf 共用 selectCore、
  SelectMulti、SelectSearch、Combobox/Autocomplete 共用 comboboxCore；
  4 处 item 循环）；clear 由 5 个创建点覆盖 9 个公开构造入口（上述 7 个
  加 Cascader/TreeSelect 的 triggerBox）。此前探针均落回 CursorDefault(0)。
  本轮只补这两块。
- **实现**：`ant/select.go` 的 `sel.Item(opt)` 链、`ant/select_search.go` /
  `ant/combobox.go` 的 `cb.Item(opt)` 链各接 `Cursor(ui.CursorPointer)`；
  `ant/select_multi.go` 的 `ui.ButtonBase` 选项链改接包内
  `selectMultiOptionCursor(cfg, *selected, opt)`：
  `cfg.maxCount > 0 && len(*selected) >= cfg.maxCount && !slices.Contains(*selected, opt)`
  → CursorNotAllowed，否则 CursorPointer（与既有 maxCount 点击 guard 同条件，
  已选仍可移除）；组标题不设。
  select.go / select_multi.go / select_search.go / combobox.go / trigger.go
  （Cascader·TreeSelect 的 triggerBox）五个 clear 创建点的 `x` 链加
  `Cursor(ui.CursorPointer)`，共覆盖 9 个公开构造入口。无新增 token、Transition、颜色、
  几何、点击/Access/键盘变化；Round15 静态色、Round17 焦点、Round23 color
  过渡都不变，未改导出 API、golden 或 v2。
- **回归**：新增 `ant/uiux_select_menu_clear_cursor_test.go` 顶层
  `TestUIUXSelectMenuClearCursor`（非 `TestUIUXMotion*`，motion 顶层仍 40、
  token 22 不变）14 个子测：
  - menu_select / menu_multi / menu_search / menu_combobox /
    menu_autocomplete：以空值点击 trigger 打开后，分别 hover「北京」「上海」
    两项都 CursorPointer（5 个直接 kind 子测；与 menu_grouped 一起覆盖
    4 处 item 循环和 7 个公开构造入口，SelectOf 共用 selectCore 未单独
    直测；Autocomplete 共用 comboboxCore）。
  - menu_multi_max_count：tags=["北京"] + SelectMultiMaxCount(1) 打开后，
    `AccessByRole(ui.RoleButton,"北京")` 已选项 pointer（可移除）、未选
    「上海」not-allowed；点击上海后 tags 仍 ["北京"]（disabled 不新增）。
  - menu_grouped_header_default：SelectGrouped 选项 pointer，组标题「华东」
    default（锁住不把面板整块设 pointer）。
  - clear_select / clear_multi / clear_search / clear_combobox /
    clear_autocomplete / clear_cascader / clear_treeselect：移动 trigger 让
    clear 出现后，把指针移到 clear 中心，cursor=pointer（7 组 kind 子测，
    对应 5 个 clear 创建点 / 9 个公开构造入口）。
- **边界**：本轮只补选项与 clear 的 cursor 端点。Select/SelectMulti 根
  trigger（antd `select-input.js:107` pointer）、SelectSearch/Combobox/
  Autocomplete 的 show-search 根 `cursor:text`（:280-282）、disabled 根/input
  `not-allowed`（:178-185）、SelectMulti 标签 remove pointer
  （select-input-multiple.js:97）、suffix `cursor:inherit`（:154）、滚动条
  （dropdown.js:79）等都仍未做并留 §3。options API 没有按项 Disabled
  字段；唯一能由现有 API 触发的 disabled option 即 SelectMulti 满额未选项，
  已由 menu_multi_max_count 覆盖（antd dropdown.js:121-126）。普通选项 hover
  的 pointer 已覆盖（未另断 Highlighted/键盘高亮状态）；单选 chosen 已选
  pointer 未另断（实现无条件 pointer），SelectMulti 满额已选 pointer 已断。
  覆盖备忘：SelectOf 未直接
  子测（共用 selectCore），
  SelectGrouped/SelectOf 的 clear 也未单独 kind（共用 selectCore）；
  非分组 SelectMulti/SelectSearch/Combobox 的面板空白/内部 Gap 保持
  default 未单独断言（SelectGrouped 组标题 default 会间接抓 selectCore
  整面板 pointer）；单选仅 !chosen 才设 pointer 这类变体在空值菜单测试下
  存活（当前实现无条件设 pointer）。
- **旧 HEAD 与独立审查**：旧 HEAD 2d1e1947 源码 + 冻结的 14 子测
  14/14 FAIL（cursor=0：test:75 五菜单、:104 maxCount 已选、:147 分组、
  :186 七个 clear）；当前 14/14 PASS、`-count=3` PASS0.382s（B 独立
  `-count=3` / `-count=20` PASS）。两名只读审查核对 antd es / rc-select
  1.12 行号、7 菜单入口/4 处循环、5 clear 创建点/9 公开构造入口、坐标与
  测试。A 首轮 P1=0，指出计数 P2（已统一 7 菜单入口/9 clear 构造入口，
  并明确 SelectOf 未直测）；B 实测发现 P2：SelectMultiMaxCount 满额未选项
  属有效 disabled（rc-select OptionList:60/391、antd dropdown.js:121-126），
  初版无条件 pointer 错误。已改 `selectMultiOptionCursor`（满额未选
  NotAllowed、已选仍 Pointer）并新增 menu_multi_max_count；B 复验最终
  **P1=0、P2=0，可提交**。Lead 14 个与 A/B 独立定向 mutant 全抓（B 17 个
  非等价 mutant 全抓；含 head/panel pointer、各 option/clear site、maxCount
  always-pointer/ignore-selected/wrong-boundary）。P3 覆盖备忘已入边界。
- **最终验证**：`go test -count=1 ./...` 全绿（ant 92.463s、samples
  66.515s、docs/tutorial 46.302s、tools/docsite 28.972s、gallery 10.546s、
  internal 2.333s 等）；目标 `-count=3` PASS0.382s；`TestControlScreenshots`
  PASS18.417s、`TestGalleryBaselines` PASS0.463s；`gofmt -l .` 空、
  `go vet ./...`、`golangci-lint run ./...`（0 issues）、
  `go run ./internal/check`、`git diff --check` 全过；`TestUIUXMotion*`
  顶层 40、motion token 22、controls golden 1416 diff 0。最终文档回填后
  复跑 `docs/tutorial` / `tools/docsite` PASS。

### Round 27（2027-01-01）：Select 家族触发器根 cursor

- **背景**：antd 6.7.2 `select-input.js:107` 根 `.ant-select`
  `cursor:pointer`；`:280-282` show-search 非 disabled 为 `cursor:text`；
  `:178-185` disabled 根与 input 均 `not-allowed`。Cascader/TreeSelect 也
  用 `useSelectStyle` 复用 `.ant-select` 根（cascader/index.js:168、
  tree-select/index.js:125）；AutoComplete 由 Select 的 combobox mode
  渲染（auto-complete/AutoComplete.js:152-159），show-search 根同样
  `cursor:text`，v1 的 Combobox/Autocomplete 也是可编辑 input 形态。
  且 Select mode="multiple" 默认 showSearch=true：antd `select/index.js:183`
  `mergedShowSearch=showSearch??contextShowSearch` 把 undefined 传给 rc-select；
  rc-select `useSearchConfig.js:24` 在 `mode==='multiple' && showSearch===undefined`
  时返回 true，`BaseSelect/index.js:457` 加 `-show-search` 类，所以
  SelectMulti 的 root 也应 text（单个 Select 默认无 show-search 为 pointer；
  Cascader/TreeSelect 无默认 show-search 为 pointer）。v1 此前探针：
  Select/SelectMulti root 的所有位置 cursor=0（启用/禁用都错）；
  SelectSearch/Combobox/Autocomplete 输入区就算 disabled 也是 MyGo 运行期
  CursorText(2)，frame 左内边距/右尾为 0；Cascader/TreeSelect root 也是 0。
- **实现**：`ant/select.go` 新增 `selectTriggerCursor(cfg, searchable)`：
  disabled→CursorNotAllowed，否则 searchable→CursorText / 其余
  CursorPointer。用于 9 个公开构造入口的 trigger 根：selectCore 的
  `sel.Trigger`（Select/SelectGrouped/SelectOf，searchable=false）、
  SelectMulti `trigger`（searchable=true，multiple 默认 showSearch）、
  SelectSearch 与 Combobox/Autocomplete 的 `frame` root + `cb.Input`
  （searchable=true）、triggerBox 的 `el`（Cascader/TreeSelect，false）。
  Clear 子按钮 Round26 的 pointer 仍覆盖继承；suffix 继承根 cursor。
  未改 token、Transition、颜色、几何、点击/Access、API、golden 或 v2。
- **回归**：新增 `ant/uiux_select_trigger_cursor_test.go` 顶层
  `TestUIUXSelectTriggerCursor`（非 `TestUIUXMotion*`，motion 顶层仍 40、
  token 22 不变）21 个子测：
  - 7 kind × enabled/disabled（14）：select/cascader/treeselect 的 Access
    是整个 root，断 center + 左内边距 + 右尾内边距三点 pointer /
    not-allowed；multi 的 Access 也是整个 root，但默认 multiple showSearch
    → 三点 text / not-allowed（suffix 由继承同理，未单独命名断言）；
    search/combobox/autocomplete 的 Access 是
    中间 input（Grow 1），断 center 输入区 + input 左右之外的 frame root
    两点 text / not-allowed。
  - toggle_select / multi / search / combobox / autocomplete / cascader /
    treeselect（7）：启用中心 cursor → set disabled 当帧 not-allowed →
    回启用恢复 pointer/text。
- **边界**：本轮只补 trigger 根/搜索输入 cursor。SelectMulti 标签 remove
  pointer（select-input-multiple.js:97）与 dropdown 滚动条
  （dropdown.js:79）仍留 §3；suffix 已继承根但未单独命名断言；
  SelectGrouped/SelectOf root 共用 selectCore 未单独子测；Cascader/
  TreeSelect v1 无 show-search，只断 pointer/not-allowed；v1 SelectMulti
  本身没有搜索输入/筛选功能，但 antd 默认 multiple showSearch 的 root
  cursor:text 端点仍对齐，未引入搜索行为；未扩大到普通 Input/TextArea。
  Round26 Clear 相关测试本轮回跑仍 PASS（pointer 保留）。B 探针另确认：
  Search 的右尾会间接命中断言 suffix icon（强设 arrow pointer 会 FAIL）；
  Select/Multi/Cascader/TreeSelect 的 suffix 继承未被本测直接抓住
  （已单列边界，不是本轮改动）。
- **旧 HEAD 与独立审查**：旧 HEAD `28c7bd9f` 源码 + 最新 21 子测
  21/21 FAIL（`test:148`×14、`:168`×4、`:173`×3；cursor=0，search-like
  disabled 残留 text=2）；当前 21/21 PASS，`-count=3`、`-count=20` PASS
  （test SHA256 `72163F2...`）。审查员 A 发现 P1：antd Select
  mode="multiple" 默认 showSearch=true 应 text（select/index.js:183；
  rc-select useSearchConfig.js:24；BaseSelect:457 `-show-search`），
  已修 `select_multi.go` 用 true、测试期望 text，并补证据到注释/docs/
  CHANGELOG；A 指出的 helper 注释矛盾与 “suffix” 过强表述两处 P3 也已修，
  最终 P1/P2=0。B 独立复核 antd 行号/测试/12 个定向 mutation 全抓，最终
  P1/P2=0。Lead 12 个定向 mutation 全抓（删 selectCore/SelectMulti/
  triggerBox 根，删/错设 search、combobox frame/input，SelectMulti 回
  false，错设 searchable，disabled 优先级反转等）；两名审查均未改原
  工作树、临时副本已清，签收仅以回填本文档并复跑 docs 测试为条件。
- **最终验证**：SelectMulti 修正后 `go test -count=1 ./...` 全绿（ant
  122.618s、samples 81.245s、docs/tutorial 49.339s、tools/docsite
  21.664s、gallery 11.838s、internal 1.828s）；最终目标 `-count=3` PASS
  0.474s、审查员 B `-count=20` PASS 0.981s；Round26 clear 回归 PASS
  0.295s；`TestControlScreenshots` PASS 32.279s、`TestGalleryBaselines`
  PASS 1.527s。gofmt/vet/golangci-lint 2.15.0（0 issues）/internal-check/
  diff-check 全过；motion 顶层 40、token 22、controls golden 1416 无
  diff。回填后复跑 `go test -count=1 ./docs/tutorial ./tools/docsite`
  PASS。

### Round 28（2027-01-01）：SelectMulti 标签移除按钮 cursor 与 disabled 可见性

- **背景**：antd 6.7.2 `select/style/select-input-multiple.js:89-97`
  `.ant-select-selection-item-remove { cursor:pointer }`；同包 rc-select
  `MultipleContent.js:109`（`dist/antd.js.map` sourcesContent）
  `closable = !disabled && !itemDisabled`，`:77-83` 只在 `closable` 时
  渲染 remove。v1 探针：启用/禁用时 `移除 北京` / `移除 上海` 的
  14×14 ButtonBase 中心 cursor=0；Round27 的 trigger 根 `CursorText`
  被自身 cursor 0 的 clickable 断链。禁用时 v1 仍渲染移除按钮，只靠
  点击回调的 `!cfg.disabled` 阻止删除。
- **实现**：`ant/select_multi.go` 的标签移除按钮启用时加
  `CursorPointer`；仅在 `!cfg.disabled` 时创建该按钮，禁用只保留标签
  文字（无移除图标/无障碍名）。启用点击移除仍更新 selected 且不打开
  浮层。未改 token/Transition/颜色/API/v2；禁用标签因移除按钮自然
  收缩（4 张 golden 更新），其余控件几何不变；Dropdown 滚动条
  （dropdown.js:79）仍留 §3。
- **回归**：新增 `ant/uiux_select_multi_tag_remove_test.go` 顶层
  `TestUIUXSelectMultiTagRemove`（非 `TestUIUXMotion*`，motion 顶层仍
  40、token 22）4 子测：
  - enabled_pointer：北京/上海的移除按钮中心与左 1px 均 pointer；
    离开控件 default；移除按钮外的 trigger 根仍 CursorText（Round27）。
  - disabled_remove_absent：禁用两移除按钮及文案消失，标签文字保留，
    selected 不变。
  - toggle_disabled：启用 pointer → disabled 移除按钮消失 → 恢复 pointer。
  - click_remove_enabled：点击移除北京后 selected=[上海]，北京移除按钮
    消失、上海保留，浮层未打开（Expanded=false）。
  4 张 golden 更新（`samples/testdata/golden/controls/select-22-{dark,light}-
  {compact,standard}.png`）反映禁用标签不再有 ×；其余 1412 张不变。
- **边界（审查 P3）**：禁用态若只留下无 Label/无图标的空 ButtonBase，
  目标 4 子测无法识别（Find/HasText 看不到它），但完整
  `TestControlScreenshots` 的 4 张 golden 会 FAIL，门禁仍能抓住；已如实
  记为 P3 盲点。`click_remove_enabled` 只点首个标签北京（删除实现本轮
  未改，保留作行为回归）；新测硬编码默认中文 RemoveTagFormat，当前无
  并行测试稳定，未来本地化重构可换 Locale 字段。
- **旧 HEAD 与独立审查**：旧 HEAD `b570d086` 源码 + 新测 3 FAIL/1 PASS
  （`:63` enabled pointer 0≠1、`:95` disabled 仍渲染、`:118` toggle
  0≠1；`click_remove_enabled` 旧版本就通过，保留作行为回归）；当前
  4/4 PASS，`-count=3`、两名审查 `-count=20` PASS。Lead 5 个 overlay
  mutation 全抓；审查员 A 独立 8 个、B 独立 6 个定向 mutation 全抓。
  A 发现 CHANGELOG Round28 误插在 Round27 前（P2，已移到升序末尾）及
  “未改几何”措辞（P3，已改为禁用标签自然收缩、其余控件几何不变）；
  B 复核 antd 源、golden、docs 并确认两项已修。两名审查最终 P1/P2=0。
- **最终验证**：`go test -count=1 ./...` 全绿（ant 92.101s、samples
  57.296s、docs/tutorial 33.608s、tools/docsite 20.724s、gallery
  11.339s、internal 1.317s）；目标 `-count=3` PASS 0.389s、两名审查
  `-count=20` PASS（2.055s / 2.034s）；Round26/27 clear/trigger 回归
  PASS；全量 `TestControlScreenshots` PASS 20.584s（仅 4 张 select-22
  更新，其余 1412 不变）；gofmt/vet/golangci-lint 0 issues/
  internal-check/diff-check 全过；motion 顶层 40、token 22、controls
  golden 1416。回填后复跑 `go test -count=1 ./docs/tutorial ./tools/docsite`
  PASS。

### Round 29（2027-01-01）：Pagination cursor 与整器 disabled 传播

- **背景**：antd 6.7.2 `pagination/style/index.js:326、333、421` 的页码项、
  prev/next、jump 为 pointer；`:12-56` 的整器 `-disabled` 与
  rc-pagination `Pagination.js:395-400、419-424` 给首末页单边箭头加的
  `-disabled`（`Pager` 也传 `disabled`）为 not-allowed。v1 探针此前：
  页码、箭头在启用/禁用/首末页边界 cursor 全 default(0)，Access
  `Disabled` 也 false；`PaginationDisabled` 只 guard 页码/箭头回调，
  未设按钮 Disabled 状态，pageSize Select 仍 disabled=false/pointer，
  quickJumper 输入仍可聚焦并实际改页（输入 3 会跳到第 3 页）。另
  `ant/input.go` 的 TextInput 禁用时内层由 MyGo 自动 CursorText(2)，
  antd `input/style/variants.js:7-16、159-162` disabled 根与内部
  `input[disabled]` 均 not-allowed（Pagination 快跳输入依赖它）。
- **实现**：`ant/nav.go` 新增 `paginationCursor(disabled)`（disabled
  → CursorNotAllowed，否则 CursorPointer）；Pagination 的 `item()` 与
  `itemIcon()` 按钮设 `Disabled(disabled).DimDisabled(false)` 与
  `Cursor(paginationCursor(disabled))`（disabled 已含 `cfg.disabled`
  与箭头首末页边界）。`PaginationPageSize` 的 Select 传
  `Disabled(cfg.disabled)`；`PaginationQuickJumper` 的 TextInput 传
  `Disabled(cfg.disabled)`，OnSubmit 再加 `cfg.disabled` guard。
  `ant/input.go` 的 TextInput `cfg.disabled` 分支对内层 `inp` 显式
  `Cursor(ui.CursorNotAllowed)`，覆盖 MyGo editable 自动 text；同一
  分支还给外框 `el.Cursor(ui.CursorNotAllowed)`（antd genDisabledStyle
  根也 not-allowed；初审发现只设内层时外框 padding 仍 default，已补）。
  未改
  token/Transition/颜色/几何/API/golden/v2；全量截图 1416 张无变化。
- **回归**：新增 `ant/uiux_pagination_cursor_test.go` 顶层
  `TestUIUXPaginationCursor`（非 `TestUIUXMotion*`，motion 顶层仍 40、
  token 22）3 子测：
  - enabled_pages_and_arrows：current=3/total=42，可见页 1/2/3/4/5/42
    与上一页/下一页的 Access 中心及 Bounds.X+1 都 pointer、Disabled=false。
  - arrow_boundaries：第 1 页上一页 Disabled=true/not-allowed、下一页
    pointer；直接改 current=42 并 Frame 后上一页 pointer/下一页
    Disabled=true/not-allowed、第 42 页 pointer。
  - options_enabled_disabled_toggle：total=100 加 ShowTotal/PageSize(10)/
    QuickJumper。启用时第 1 页 pointer、`10 条/页` pointer、`跳转到页`
    text；disabled 后可见页 1/2/3/4/5/10、两箭头、`10 条/页` Select、
    `跳转到页` TextInput 全部 not-allowed（含外框左右/上方 padding 三点）
    且 Access Disabled=true；
    点 pageSize Select 不展开（Expanded=false），点快跳输入 3 回车后
    current 仍 1。重新启用后第 1 页/`10 条/页` pointer、快跳 text，
    上一页（仍在第 1 页）仍 not-allowed、下一页 pointer。
- **边界**：p==0 的「•••」仍是 v1 静态 Box（antd 的 jump-prev/next
  可点击且 pointer；v1 未实现跳转，本轮不硬设 pointer）。本轮只补
  Pagination 页码/箭头和 quickJumper 依赖的 TextInput 内层 disabled
  cursor；普通 TextArea、NumberInput 内层输入及其 steps actions、
  PasswordInput 眼睛按钮（PasswordInput/SearchInput 复用 TextInput，
  其输入内层已自动获得 disabled cursor，未单独测）、Select 下拉滚动条
  等仍留 §3/边界。TextInput 外框+内层 notallowed 只覆盖 `ant.Disabled()`
  选项路径（Pagination 所用）：直接 `ui.TextInput(...).Disabled(true)`
  或祖先 disabled 不经 `cfg.disabled` 分支时仍 CursorText(2)。快跳
  已聚焦后动态置 disabled，MyGo v0.11.1 不自动 blur（Access 会
  Disabled=true/Focusable=false 但 Focused=true），输入与 Enter 仍被
  引擎阻止；Tab 可移往下一个可聚焦控件（若有），无其它可用目标时
  Focused 仍 true（独立探针确认）；这是动态禁用既存边界。全量截图 1416 张
  未变，说明按钮加 Disabled 状态不改变既有外观；删除这里的
  `.DimDisabled(false)` 新 3 子测仍会过，但 28 张 Pagination 相关
  golden 会 FAIL（独立审查确认），属截图门禁职责。OnSubmit 的
  `cfg.disabled` guard 是防御性代码：MyGo v0.11.1 的 Disabled 已阻止
  键鼠提交（独立审查确认删 guard 的 mutant 仍 3/3 PASS），保留但不
  单独断言。
- **旧 HEAD 与独立审查**：旧 HEAD `8c1f9129` + 最新 3 子测 3/3
  FAIL（`:73` 第 1 页 cursor=0≠1、`:84` 上一页 Disabled=false
  want true、`:109` options 第 1 页 cursor=0≠1）；当前 3/3 PASS，
  Lead `-count=3` PASS 1.445s、`-count=20` PASS 6.348s，两名审查
  独立 `-count=20` PASS。Lead 13 个定向 mutation（含只删内层/外框
  cursor、只设 pointer/not-allowed、分别删各 Disabled 传播和
  helper 错向）全抓；A/B 独立复跑确认。A 初审判出 disabled
  TextInput 只设内层时外框 padding cursor 仍 default，Lead 随即补
  `el.Cursor(ui.CursorNotAllowed)` 并加 left/right/top padding 三点
  断言：delta mutant 只删 el→`:138 leftPadding 0≠8`，只删 inp→
  `:118` cursor 2≠8，均被抓。B 复核外框修复与条件式 Tab 措辞；
  两名最终 **P1/P2=0**。P3 已记边界（正文）：直接
  `ui.TextInput(...).Disabled(true)`/祖先 disabled 仍 text 2；动态
  禁用不 blur；删 `.DimDisabled(false)` 新子测不杀但 28 张 golden
  FAIL；删 OnSubmit guard 3/3 仍 PASS（防御性死代码）；静态「•••」
  非可点击；TextArea/NumberInput/眼睛等未做；滚动条 blocker 见 §3。
- **最终验证**：最新（外框修复后）`go test -count=1 ./...` 全绿
  （ant 96.188s、samples 61.759s、docs/tutorial 31.204s、
  tools/docsite 18.066s、gallery 8.801s、internal 2.115s）；目标
  `-count=3` PASS 1.445s、`-count=20` PASS 6.348s；旧 Pagination/
  Select 回归 PASS；全量 TestControlScreenshots/Gallery PASS，
  controls golden 1416 未变；gofmt/vet/golangci-lint（0 issues）/
  internal-check/diff-check 全过；motion 顶层 40、token 22。A 独立
  ant 92.243s、samples 46.172s、gallery 8.243s；B 独立 ant
  94.028s、TestControlScreenshots 39.955s、Gallery 4.286s。回填后
  复跑 `go test -count=1 ./docs/tutorial ./tools/docsite` PASS。

### Round 30（2027-01-01）：文本输入类内部交互 cursor

- **背景**：antd 6.7.2 `input/style/index.js:307-322` 的
  `.ant-input-clear-icon { cursor:pointer }`；`:411-431` 的
  password-icon 启用 pointer、affix-wrapper-disabled 时 not-allowed；
  Search 按钮是 antd Button（`input/Search.js:134-146`），pointer /
  disabled not-allowed。`input-number/style/index.js:133-137`
  disabled input not-allowed，`:145-165` action 启用 pointer、达上下限
  `*-action-*-disabled` not-allowed（rc StepHandler aria-disabled）。
  `input/style/variants.js:7-16`（outlined 应用点 :60-61；group-wrapper
  disabled 的 group-addon :114-117；borderless :159-162）disabled 根
  与内部 input/textarea 都 not-allowed。Round29 后 v1 `input.go` 仅有
  TextInput 的两行 cursor：v1 探针 TextArea/NumberInput disabled 内层
  CursorText(2)、外框 padding default(0)；Password 眼睛启用/禁用 0；
  Search 按钮启用/禁用 0；输入类共用 clearControl 的清除按钮
  （TextInput/TextArea/NumberInput 三输入）中心 0；
  NumberInput hover 后的 steps 0、达上下限也未设 not-allowed（disabled
  时 steps/clear 原本不渲染）。
- **实现**：`ant/input.go` 新增 `inputActionCursor(disabled)`
  （disabled→CursorNotAllowed，否则 CursorPointer）。用于 PasswordInput
  眼睛（PasswordInput 用 applyOptions 读 cfg.disabled，未改变选项语义）、
  SearchInput 搜索按钮、NumberInput steps（按 exhausted 判 up/down）。
  `clearControl` 的按钮统一 `.Cursor(ui.CursorPointer)`（TextInput /
  TextArea / NumberInput 共用；TextInputBuffer/TextAreaBuffer 皮肤也
  调用，clear 顺带 pointer 但未测、其 disabled 未处理）。TextArea disabled
  分支加
  `inp.Cursor(ui.CursorNotAllowed)` + `el.Cursor(ui.CursorNotAllowed)`；
  showCount 列与输入 frame 是兄弟，disabled 时对 `col.Cursor(NotAllowed)`
  覆盖右下计数行；`addonBox` 在 disabled 时加
  `Cursor(NotAllowed).Disabled(true).DimDisabled(false)`（addon 也
  不是 frame 子节点，antd group-addon 随 wrapper disabled）。NumberInput
  disabled 分支加 `inp.Cursor(NotAllowed)` +
  `frame.Cursor(NotAllowed)`（TextInput 已 Round29 做同样内+外）。
  未改 token/Transition/颜色/几何/API/golden/v2；截图 1416 张不变。
- **回归**：新增 `ant/uiux_input_family_cursor_test.go` 顶层
  `TestUIUXInputFamilyCursor`（非 `TestUIUXMotion*`，motion 顶层仍 40、
  token 22）7 顶层子测（textarea_disabled 下再嵌 enabled/disabled，
  共 9 个命名子测）：
  - textarea_disabled/enabled：带 TextAreaShowCount，输入区 text、清除
    按钮 pointer、计数节点 cursor=Default(0)（`:92`，防 col cursor
    无条件误伤 enabled）；/disabled：输入区 + 外框 X±1 两点
    not-allowed、Access Disabled=true、清除按钮消失，showCount 计数节点
    中心/X+1 都 not-allowed（`:110`，计数行是 frame 兄弟，独立验证）。
    为防 showCount 的 col.Cursor 掩蔽 el.Cursor，disabled 分支另建无
    ShowCount 的 TextArea tester 断输入区+外框 X±1（`:127`）。
  - password_eye：启用 `显示密码` pointer，点击切到 `隐藏密码` 仍
    pointer；disabled 的 `显示密码` Disabled=true/not-allowed。
  - search_button：启用搜索按钮 pointer、输入区 text；禁用两者
    not-allowed 且 Disabled=true（search_button 循环两态）。
  - disabled_addons：TextInput disabled + 前后 addon 的输入区
    not-allowed/Disabled=true，两 addon 节点 Disabled=true 且
    not-allowed；PasswordInput disabled + 前后 addon 的眼睛与两 addon
    节点同样 Disabled=true/not-allowed（addon 是 frame 兄弟，不能只靠继承）。
  - clear_buttons：TextInput/TextArea/NumberInput 的三个 `清除内容`
    中心与 Bounds.X+1 都 pointer。
  - number_disabled：输入区中心/X+1 与外框 X±1 均 not-allowed，
    Access Disabled=true；hover 后无任何 RoleButton（steps/clear 不渲染）。
  - number_steps：value=5 时上下 steps center/X+1 都 pointer；
    value=0 时 up pointer / down not-allowed；value=10 反转
    （up not-allowed / down pointer）。
- **边界**：NumberInput 的 steps 仍没有 antd StepHandler 的
  aria-label（Increase/Decrease Value）与 aria-disabled，本轮只做按
  exhausted 的 cursor（既有 a11y 缺口）；未覆盖的启用外框 padding
  区域 cursor 仍 default(0)（antd 借原生 input/textarea 覆盖整块文本区；
  本轮只做 disabled 的内层+外框与交互按钮 endpoints；NumberInput
  hover 后 steps/clear 所在右区已 pointer，不是 padding）。同 Round29，
  本轮新增 disabled cursor 都走
  `ant.Disabled()` 选项的 `cfg.disabled` 路径，不覆盖返回 Element 后
  链式 `.Disabled(true)` 或祖先 disabled（未另测）。TextInputBuffer/
  TextAreaBuffer 的 disabled 内层/外框 cursor 仍待做（既有；clear
  pointer 因共用 clearControl 顺带获得，未单独测）。Select dropdown
  滚动条 blocker、TextArea/NumberInput 之外的其余控件仍见 §3。
- **旧 HEAD 与独立审查**：旧 HEAD `215c1dd4` + 终稿 346 行测试 7 顶层
  全 FAIL、textarea 嵌套 enabled/disabled 也各自 FAIL：`:87` 清除内容
  0≠1、`:95` 文本域 2≠8、`:147` 显示密码 0≠1、`:179` addon
  Disabled=false、`:220` 搜索 0≠1、`:272` TextInput clear 0≠1、`:285`
  数字 disabled 2≠8、`:333` steps 0≠1。当前 7 顶层（9 命名）PASS，
  Lead `-count=3` 0.873s / `-count=20` 2.336s；A 独立 `-count=3`
  0.664s，B 独立 `-count=20` 2.897s。Lead 从最终源码重新生成 17 个
  定向 mutation 全抓（clear/eye/search、textarea 内层/外框无
  ShowCount、number 内层/外框、steps 三向/边界、helper 双错向、
  addon cursor/Disabled、showCount 删除/无条件）。A 初审 P1=0，P2
  2 项（TextArea disabled ShowCount 的计数行 default；disabled addon
  cursor default 且 Disabled=false），Lead 修 `col.Cursor(NotAllowed)`
  + `addonBox.Cursor(...).Disabled(true).DimDisabled(false)` 并加断言；
  B 又发现两项测试敏感度缺口（col 掩蔽 el、showCount 无条件），Lead
  加无 ShowCount 第二 tester 与 enabled count Default0 断言后均被
  mutation 抓回（`:127`/`:92`）。两名终稿复核最终 **P1/P2=0**，
  P3 仅余本回填（已清零）。
- **最终验证**：终稿 test `29EBE987...`（input `5FC3C32D...`）。
  最新 `go test -count=1 ./...` 全绿（ant 88.249s、samples 62.033s、
  docs/tutorial 41.449s、tools/docsite 23.661s、gallery 10.371s、
  internal 3.058s）；目标 `-count=3` PASS 0.873s、`-count=20` PASS
  2.336s；旧 Input/Number/Pwd/Search/AllowClear/Pagination/Select 回归
  PASS；全量截图/Gallery PASS，controls golden 1416 未变；gofmt/vet/
  golangci-lint（0 issues）/internal-check/diff-check 全过；motion 顶层
  40、token 22。A 独立 ant 70.536s、Gallery 2.167s、screenshots 36.217s；
  B 独立 screenshots 40.605s、Gallery 1.911s、`-count=20` 2.897s。回填
  后复跑 `go test -count=1 ./docs/tutorial ./tools/docsite` PASS。

### Round 31（2027-01-01）：Tabs 页签 cursor

- **背景**：antd 6.7.2 `tabs/style/index.js:526-537` 的 `.ant-tabs-tab`
  启用 cursor:pointer，`:596-598` 的 `&-disabled` cursor:not-allowed；
  rc-tabs 2.0.0 `TabNode.js:74-75` 的禁用页签
  `aria-disabled=true`、`tabIndex=null`，`:36-38` 的 `onInternalClick` 在
  disabled 时直接 return。v1 三种 layout（line/card/vertical）页签都是 ButtonBase，
  改前探针：常规 / 选中含图标 / Disabled 的 cursor 全 default(0)、
  Disabled 页签 Access.Disabled=false（原有 tabColor 手写禁用色和点击
  guard，只缺 cursor 与语义状态）。`TabsSize`/`TabsCentered` 共用同一批
  builder。
- **实现**：`ant/tabs.go` 新增 `tabCursor(disabled)`（disabled→
  CursorNotAllowed，否则 CursorPointer）。`tabsLineTab`、`tabsCardTab`、
  `tabsVertical` 三处页签 ButtonBase 都加
  `.Disabled(it.Disabled).DimDisabled(false).Cursor(tabCursor(it.Disabled))`。
  保留既有手工 `tabColor` 禁用色、hover guard 与 `Clicked` guard；
  `DimDisabled(false)` 关闭 MyGo 的 50% 自动淡化，避免新 Disabled 状态
  二次压淡禁用文字。未改 token/Transition/颜色/几何/API/golden/v2；
  1416 张 golden 不变。
- **回归**：新增 `ant/uiux_tabs_cursor_test.go` 顶层
  `TestUIUXTabsCursor`（非 TestUIUXMotion*，motion 顶层仍 40、token 22）
  232 行、4 顶层子测（无嵌套）：
  - line / card / vertical：均为 selected=「日历」(active+icon)，普通
    「常规」和 Disabled「禁用」；逐个 Access.Disabled 与 Access.Focusable
    （启用 true / 禁用 false）+ cursor 中心、X+1、右缘、顶/底 padding
    均 pointer（启用）/not-allowed（禁用）。nav 页签间空隙仍
    CursorDefault，防整 Row/Column 误设 pointer；Tab 四次顺序
    「常规→日历→常规→日历」跳过禁用（rc-tabs `tabIndex=null`，防用
    `.AccessDisabled` 替代 `.Disabled`）。
  - 三 layout 的禁用标签中央 1/2×1/2 最暗 R 断言（避开选中项主色墨条）：
    full coverage 应为 line/vertical 191、card 187；若漏
    `DimDisabled(false)` 会变 220–223，断言 R<=200 抓回（Light headless
    像素）。
  - 选中项本身禁用：每 layout 另建 selected=2 的 tester，active Disabled
    仍 cursor not-allowed、Access.Disabled=true/Focusable=false、像素
    R<=200（防 `DimDisabled(active)` 漏淡化）、点击不换 selected。
  - dynamic_and_click：运行中把「待切换」Disabled 翻转 true→false，
    同步 Access/cursor；点禁用不改变 selected/不触发 onChange；
    重新启用点「待切换」后 selected=1/changes=1，选中态仍 pointer，
    静态禁用仍 not-allowed。
- **边界**：v1 无 antd Tabs 的 overflow dropdown/更多菜单、可关闭
  （removable/closeable）与新增按钮，因此 tabs/style :187/:203/:215
  （dropdown item/remove/disabled）与 :582（remove）、:797（nav-add）
  等 cursor 规则没有对应节点，本轮不做。TabsSize/TabsCentered 共用
  上述 builder，不另加 cursor 单测；TabsCard+TabsVertical 同传仍按既有
  card 优先（A/B 独立探针实测这些组合 cursor/Access 正确）。新增 disabled
  cursor/Disabled 传播只走 `TabItem.Disabled` 字段路径；返回 Element 后
  链式 `.Disabled(true)` 或祖先 disabled 未接入 tabCursor：A 探针
  Access.Disabled=true/Focusable=false，视觉仍随祖先整体淡化一次
  （line/vertical minR 223、card 220、启用 138，同旧 HEAD），但 cursor
  仍 pointer（旧 HEAD default，本轮变 1 而非 not-allowed），属未对齐边界。
  `TabItem.Disabled` 经 `.Disabled(true)` 后禁用页签不再 focus、从 Tab 序
  移除是预期的传播变化（rc-tabs `TabNode.js:75`）；新测试直接断言
  Focusable 与 Tab 序。本轮未做方向键/roving 与 RoleTab/AccessSelected
  等既有角色/键盘语义（既有边界）。
- **旧 HEAD 与独立审查**：旧 HEAD `ff7fa249` + 终稿 232 行测试 4 顶层
  全 FAIL：`:117` ×3（line/card/vertical「常规」cursor=0≠1）、`:202`
  （dynamic「待切换」0≠1）。当前 4/4 PASS，Lead `-count=3` 0.383s /
  `-count=20` 0.634s；A 独立 `-count=20` 0.508s，B 0.865s。Lead 从
  最终源码生成 21 个 mutation 全抓：三 builder 的 no-cursor / no-Disabled /
  cursor 恒 pointer / 去掉 DimDisabled(false)（:117/:138；12 个）、helper
  双错向、nav 根/vertical 根 pointer（:159）、all-AccessDisabled
  （:117 Focusable=true）、禁用且选中时 cursor 错（:181）、
  `DimDisabled(active)`（:182 R=223）、line 仅 inner col cursor
  （:134 上下 padding 0）、反向 `DimDisabled(!active)`（:138）。A 初审
  P1=0/P2=0，独立 7 mutation 全抓，探针覆盖 centered/small/large/
  card+vertical 的 Access/Focusable、Tab 跳过禁用、Enter 切换与动态
  翻转、hover、祖先 disabled；B 初审 P1=0、P2=3 均为测试敏感度：
  `.AccessDisabled` 可替代 `.Disabled` 全绿（Focusable 未断、Tab 序
  未断）、选中项禁用未覆盖（cursor 与 `DimDisabled(active)` 可存活）、
  line 内容区外上下 padding 未测（cursor 移到 inner col 可存活）。
  Lead 只补测试：`Focusable==!wantDisabled`、Tab 四次序
  「常规→日历→常规→日历」、每项顶底 padding、每 layout selected=2
  禁用 tester、像素扫中央 1/2×1/2；新 hash `DCABFAEE…CA2E5`（232 行），
  A/B 终稿复核 **P1/P2=0**。A 留 P3：选中禁用 tester 点击后
  selected 仍 2 属弱断言（未计 onChange）；禁用点击 guard 已由 dynamic
  的非选中禁用 + 静态禁用 onChange 断言覆盖，保留不改（再改测试需
  重审 hash）。
- **最终验证**：终稿 test `DCABFAEE...`（232 行；tabs `051A723B...`）。
  最新 `go test -count=1 ./...` 全绿（ant 98.904s、samples 66.084s、
  docs/tutorial 22.139s、tools/docsite 18.225s、gallery 7.735s、
  internal 1.929s）；目标 `-count=3` PASS 0.383s、`-count=20` PASS
  0.634s；旧 Tabs 回归 PASS；全量截图/Gallery PASS，controls golden 1416
  未变；gofmt/vet/golangci-lint（0 issues）/internal-check/diff-check
  全过；motion 顶层 40、token 22。A 独立 `-count=20` 0.508s；B 独立
  `-count=20` 0.865s、TestControlScreenshots 37.542s。回填后复跑
  `go test -count=1 ./docs/tutorial ./tools/docsite` PASS。

### Round 32（2027-01-01）：Dropdown / ContextMenu 菜单项 cursor

- **背景**：antd 6.7.2 `menu/style/index.js:23-64` 的
  `.ant-menu-item, .ant-menu-submenu-title` 启用 cursor:pointer，
  `-item-disabled, -submenu-disabled` 为 not-allowed（含 a /
  > submenu-title）；`dropdown/style/index.js:201-234` 的
  `.ant-dropdown-menu-item` 同样 pointer、`&-disabled` not-allowed
  （hover 也 not-allowed）。v1 Dropdown 的 MenuItem row（ui.ButtonBase）
  此前 cursor 全 default(0)、Disabled 行 Access.Disabled=false/
  Focusable=true；ContextMenu 的 m.Item() 行 cursor 全 0（Focusable=false）；
  Breadcrumbs 的 `BreadcrumbItem.Menu []MenuItem` 用 MyGo PopoverMenu
  自绘，普通 / 禁用项 cursor 也全 0（禁用行 Access.Disabled=true、
  Focusable=false）。Dropdown 触发 Button 已在 Round24 对齐，本轮未改。
- **实现**：`ant/nav.go` 新增 `menuItemCursor(disabled)`；Dropdown 的 row
  ButtonBase 链加 `.Disabled(it.Disabled).DimDisabled(false).Cursor(menuItemCursor(it.Disabled))`，
  保留原手工 fg 禁用色、hover guard 与 Clicked guard。Breadcrumbs 的
  PopoverMenu 传 `ui.PopoverMenuOptions{Item: func(item ui.Element) { … }}`：
  MyGo 只把菜单禁用标成 AccessDisabled/unavailable，item.IsDisabled()
  对普通 / 禁用行都 false，不能直接读取；按 MyGo 0.11.1
  popovermenu.go:1357-1359 对每个非分隔菜单行按构建顺序调用一次的公开
  回调顺序，把构建前收集的 `disabledItems` 与本帧 `seen` 索引映射回
  `MenuItem.Disabled`，再 `item.Cursor(menuItemCursor(disabled))`
  （Danger 启用行也 pointer）。`ant/overlay.go` ContextMenu 的
  `m.Item()` 行加 `.Cursor(ui.CursorPointer)`。未改 token/Transition/
  颜色/几何/API/golden/v2；1416 张 golden 不变。
- **回归**：新增 `ant/uiux_menu_item_cursor_test.go` 顶层
  `TestUIUXMenuItemCursor`（非 TestUIUXMotion*，motion 顶层仍 40、token 22）
  264 行、4 顶层子测（无嵌套）：
  - dropdown_items：TriggerClick 打开；编辑 pointer / Disabled=false /
    Focusable=true；归档（Disabled）not-allowed / Disabled=true /
    Focusable=false；删除（Danger）pointer。每项 cursor 点 center/X+1/
    右缘/顶/底均过；禁用标签中央 1/2×1/2 最暗 R 须在 180–200（基线
    191；缺 `DimDisabled(false)` 变 223，删手工禁用 fg 分支变 31）；
    Separator 空隙 CursorDefault；ClickAt 禁用不触发 OnSelect、不关菜单。
  - context_menu_items：RightClick 打开；重命名 / 删除 pointer、
    Disabled=false / Focusable=false；面板 padding X-2 为 Default；
    点击重命名仍 chosen=rename。
  - breadcrumb_menu_items：RightClick 打开「入口」Menu（选项甲、
    Separator、选项乙 Disabled、删除 Danger）；普通 / Danger pointer、
    选项乙 not-allowed / Disabled=true / Focusable=false；Separator
    空隙 Default；ClickAt 禁用不选、点击选项甲 picked=选项甲（每项
    5 个 cursor 点与多次 Frame 也验证本帧顺序映射没有错位）。
  - dropdown_dynamic：运行中把「待切换」Disabled true→false，
    not-allowed/Disabled/Focusable 翻转，ClickAt 禁用不选不关；
    false→pointer 后点击 picked=待切换/calls=1 并关闭；固定禁用仍
    not-allowed。
- **边界**：Breadcrumbs 的 cursor 依赖 MyGo 0.11.1 PopoverMenuOptions.Item
  对每个非分隔菜单行按构建顺序调用一次的公开回调行为（popovermenu.go:
  1357-1359）；当前 `BreadcrumbItem.Menu []MenuItem` 只支持平铺项（无
  Submenu），若未来支持子菜单或 MyGo 改变回调顺序须重测。ContextMenuItem
  无 Disabled API，所以 ContextMenu 只做启用 pointer；Dropdown 无 submenu，
  menu/style:191 cursor:initial 与 :265-269 submenu disabled 无对应节点。
  新增 Dropdown disabled cursor/Disabled 传播只走 MenuItem.Disabled
  路径；返回的 Dropdown Element 后链式/祖先 disabled 未接入。未改 Dropdown
  禁用点击 guard；启用行的既有键盘语义未改，禁用行按 Disabled 传播
  变为 Access.Disabled=true、Focusable=false 是有意对齐。
- **旧 HEAD 与独立审查**：旧 HEAD `0fdc35eb` + 终稿 264 行测试 4 顶层
  全 FAIL：`:100`（Dropdown 编辑 cursor 0≠1）、`:141`（ContextMenu 重命名
  0≠1）、`:185`（Breadcrumb 选项甲 0≠1）、`:230`（dynamic 常规 0≠1）。
  当前 4/4 PASS，Lead `-count=3` 1.373s / `-count=20` 6.162s；A 独立
  `-count=20` 3.015s，B 独立 `-count=3` 1.029s / `-count=20` 4.657s。
  Lead 23 个最终源码 mutation 全抓：helper pointer/notallowed 2；
  Dropdown no-cursor / no-Disabled / AccessDisabled / 去 DimDisabled(false) /
  `DimDisabled(true)` / cursor 恒 pointer/notallowed / 仅 label cursor /
  menu 根 pointer / 删手工禁用 fg 10；ContextMenu no-cursor / notallowed /
  panel pointer / 仅 label cursor 4；Breadcrumb cursor default /
  恒 pointer / 恒 notallowed / includes separators / ignore disabled /
  no seen++ / panel pointer 7（B 自己从新源独立重生成 29 个、A 10 个也全抓）。
  A 初审发现 Breadcrumb“无法逐行区分”的边界不成立：可用公开
  `PopoverMenuOptions.Item` 的逐行回调顺序映射已知的 `MenuItem.Disabled`
  （A 的 PoC 普通=1、禁用=8、Danger=1、separator 未误设）；Lead 按此实现
  Breadcrumb cursor 并加 `breadcrumb_menu_items` 子测后 A 复核通过
  （A 另验证动态翻转/多帧）。B 初审找出存活 mutant：删 Dropdown 手工
  禁用 fg 分支后文字变深 31，旧 R<=200 断言仍 PASS；Lead 把断言改为
  180–200（基线 191；过淡 223、过深 31 都抓）后 B 复核通过。A 的 P3
  “文档键盘措辞”已改精确：启用行键盘语义未改，禁用行按 Disabled 传播
  变 Access.Disabled=true/Focusable=false 是有意对齐。两名终稿复核
  **P1/P2=0**。B 另发现既有 out-of-scope：BreadcrumbItem godoc 写
  “悬停弹出菜单”，实际（旧 HEAD 同）悬停不打开、RightClick 才打开；
  非本轮 cursor 改动，未改，后续另案。
- **最终验证**：终稿 test `C7B59307...`（264 行；nav `8DB1F9DF...`、
  overlay `C09BD9BB...`）。最新 `go test -count=1 ./...` 全绿（ant
  98.938s、samples 67.071s、docs/tutorial 48.497s、tools/docsite
  34.792s、gallery 7.380s、internal 0.812s）；目标 `-count=3` PASS
  1.373s、`-count=20` PASS 6.162s；既有 Dropdown / ContextMenu /
  Breadcrumb / Tabs 回归 PASS；全量截图/Gallery PASS，controls golden
  1416 未变；gofmt/vet/golangci-lint（0 issues）/internal-check/
  diff-check 全过；motion 顶层 40、token 22。A 独立全量全绿并跑 10
  mutation，B 独立全量全绿并跑 29 mutation。回填后复跑
  `go test -count=1 ./docs/tutorial ./tools/docsite` PASS。

### Round 33（2027-01-01）：Carousel arrows / dots cursor

- **背景**：antd 6.7.2 `carousel/style/index.js:97-110` 的
  `.slick-prev, .slick-next` cursor:pointer；`:203-217` 的 slick-dots
  `li::after` 与 `:218-230` 的 `li button` 是 pointer（裸 li 没有）。
  v1 Carousel 的 arrows 是 page 两侧 32×32 的
  ButtonBase（CarouselArrows，len(pages)>1 时），dots 默认开启
  （CarouselDots(false) 可关）是外层 16×12 命中区 ButtonBase、内层
  16×3 视觉胶囊；改前探针：上一页/下一页/第1/2/3页 cursor 全
  default(0)、Access.Disabled=false/Focusable=true。v1 无 disabled API，
  也无 antd 的 slick-disabled 节点；arrows 循环切页。
- **实现**：`ant/carousel.go` 的 arrow ButtonBase 链在 `.Label(label)`
  后加 `.Cursor(ui.CursorPointer)`；dot ButtonBase 链在
  `.Label(sprintf(...))` 后加同样 cursor。根节点 pointer 覆盖整个
  命中区（含内层胶囊以外 padding）。未改 token/Transition/颜色/几何/
  API/golden/v2；1416 张 golden 不变。
- **回归**：新增 `ant/uiux_carousel_cursor_test.go` 顶层
  `TestUIUXCarouselCursor`（非 TestUIUXMotion*，motion 顶层仍 40、
  token 22）174 行、3 顶层子测（无嵌套）：
  - arrows_and_dots：默认 dots + CarouselArrows，CarouselCurrent 初始
    0；上一页、下一页、第1/2/3页的 Access.Disabled=false/Focusable=true
    与 center/X+1/右缘/顶/底五点均 pointer；dots 间隙 CursorDefault；
    page 内容区两个点（页一内容 bounds.X-20 与文字中心）CursorDefault；
    点击下一页→index=1/页二内容并 checkAll 五节点仍 pointer；点击第3页
    →index=2/页三内容并 checkAll；点击上一页→index=1 并 checkAll。
  - dots_only：不传 CarouselArrows（默认 dots）：第1/2/3页都 pointer；
    确认不存在上一页/下一页节点。
  - arrows_only：CarouselArrows + CarouselDots(false)：上一页/下一页
    pointer；确认不存在第1页节点。
- **边界**：v1 无 Carousel disabled API；arrows/dots 仅 len(pages)>1 时
  创建（既有逻辑未改）；无 slick-disabled 节点；CarouselAutoplay、切页
  动效、hover 与点击/焦点语义未改。dots 间隙 Default 是 v1 本地不可点
  命中几何（v1 gap 点击无效）；antd 的 button::after 以负 inset 扩进
  gap 并继承 pointer，因此该断言不表示与 antd 的 gap 严格同构（本轮未
  改几何）。其它未完成控件仍见 §3。
- **旧 HEAD 与独立审查**：旧 HEAD `704af3e1` + 终稿 174 行测试 3 顶层
  全 FAIL：`:85`（arrows_and_dots 上一页 cursor 0≠1）、`:147`（dots_only
  第1页 0≠1）、`:168`（arrows_only 上一页 0≠1）。当前 3/3 PASS，Lead
  `-count=3` 1.296s / `-count=20` 4.424s；A 独立新 hash `-count=20`
  4.763s，B `-count=20` 3.036s。Lead 15 个最终源 mutation 全被断言抓：
  arrows/dots 各 no-cursor（:85）、各恒 notallowed（:85）、arrows 仅
  label cursor（:85）、dots 仅 inner cursor（:85）、dots 仅 active
  （:85）、arrow 仅一侧（:85）、dots row pointer（:92）、carousel host
  pointer（:92）、page pointer（:107）、content pointer（:107）、content
  文字子包裹 pointer（:107 文字中心）、dots 仅 i>=index（:118）、最后
  一页撤 next pointer（:126）。A 初审 P1/P2=0，P3 两项：文字中心未测
  （content 子包裹 pointer 可存活）、`slick-dots li/button` 措辞不精确
  且 gap Default 属 v1 本地几何；Lead 补文字中心 + 把注释/docs 改成
  `li::after`（:203-217）+ button（:218-230）、注明 antd button::after
  负 inset 可扩进 gap 继承 pointer，不是同构。B 初审 P1/P2=0，P3
  条件式 mutant：dots 仅 i>=index、next 在最后一页撤 pointer 可存活；
  Lead 每次切页 checkAll 五节点并在文字中心也断言 Default 后均抓
  （:118/:126/:107），A/B 终稿新 hash **P1/P2=0**（B 独立 15 mutation
  全抓）。B 终稿余 P3：负向 gap/content 默认只初始 index0 查、变量仅
  3 页 Light 受控状态；既有 2 页/默认/autoplay/hover 测试 PASS，属可选
  加固未改。
- **最终验证**：终稿 test `821E3392...`（174 行；carousel `417F4E4E...`）。
  最新 `go test -count=1 ./...` 全绿（ant 97.492s、samples 68.929s、
  docs/tutorial 80.442s、tools/docsite 37.304s、gallery 7.169s、
  internal 1.052s）；目标 `-count=3` PASS 1.296s、`-count=20` PASS
  4.424s；既有 Carousel/Example 回归 PASS；全量截图/Gallery PASS，
  controls golden 1416 未变；gofmt/vet/golangci-lint（0 issues）/
  internal-check/diff-check 全过；motion 顶层 40、token 22。A/B 独立
  复核（A `-count=20` 4.763s、B 3.036s；B 独立 15 mutation 全抓，A 4
  key mutant 全抓）。回填后复跑 docs/tutorial 与 tools/docsite PASS。

### Round 34（2027-01-01）：Collapse header cursor

- **背景**：antd 6.7.2 `collapse/style/index.js:62-73` 的
  `.ant-collapse > .ant-collapse-item > .ant-collapse-header` cursor:pointer。
  v1 Collapse 的 head 是整块 ui.ButtonBase（内含 arrow Icon 与 Header
  Text，点击切换展开）；改前探针 normal/ghost/accordion 的 header cursor
  全 default(0)、Access.Disabled=false/Focusable=true；展开内容区 cursor 0。
  v1 支持 CollapseGhost/CollapseAccordion/CollapseDefaultOpen/
  CollapseActiveKeys/CollapseOnChange；另有独立的单项 ant.Collapsible 与
  ant.Accordion/AccordionItem（native.go:200/268/291），共享
  collapsibleHead（native.go:222-238）构建 header，改前 cursor 也是 0。
  边界：v1 CollapseItem 没有 Disabled 属性，v1 没有 antd Collapse 的
  collapsible 选项（v1 的 Collapsible/Accordion 是同族独立控件，不是该
  选项）；所以 antd :114-129 的 collapsible-header（header default、
  title/expand-icon pointer）与 :179-183 的 item-disabled header/arrow
  not-allowed 无对应节点。
- **实现**：`ant/collapse.go` 的 head ButtonBase 链在
  `Background(internal.FillAlter(t))` 后加 `.Cursor(ui.CursorPointer)`；
  `ant/native.go` 的共享 collapsibleHead 在 `AlignItems(ui.Center)` 后也加
  `.Cursor(ui.CursorPointer)`，同时覆盖 Collapsible 与 AccordionItem。
  header 根 pointer 覆盖标题、展开箭头与整块 padding。未改展开/手风琴/
  ghost/动画/颜色/几何/API/token/Transition/golden/v2；1416 张 golden 不变。
- **回归**：新增 `ant/uiux_collapse_cursor_test.go` 顶层
  `TestUIUXCollapseCursor`（非 TestUIUXMotion*，motion 顶层仍 40、token 22）
  259 行、6 顶层子测（无嵌套）：
  - normal_toggle_and_content：默认展开「基础设置」；两 header 检查
    Access.Disabled=false/Focusable=true 与 center/X+1/右缘/顶/底五点
    pointer；「基础内容」中心与 bounds.X-10 为 CursorDefault；点基础设置
    收起并 checkHeader；点高级设置展开，checkHeader 高级 + 内容 Default。
  - ghost：CollapseGhost + 默认展开：两 header 五点 pointer、基础内容
    两点 Default。
  - accordion：CollapseAccordion + DefaultOpen 第一项：两 header pointer、
    内容一 Default；点第二项最多 40 帧等 FramePending=false，只显示内容二；
    两 header pointer、内容二 Default。
  - collapsible_native：ant.Collapsible（CollapsibleDefaultOpen）的
    header 五点 pointer、折叠内容中心/X-10 Default；点 header + Advance
    600ms + Frame 收起，header 仍 pointer；再点 + Advance/Frame 展开并
    检查内容 Default（重开后未再 checkHeader；header 在初始展开与收起后
    均已检查 pointer）。
  - accordion_native：ant.Accordion 的甲（DefaultOpen）/乙两 header
    pointer、甲内容 Default、乙初始隐藏；点乙 + Advance 600ms + Frame
    后两者可见，两 header pointer、乙内容 Default。
  - controlled_and_nil_content：CollapseActiveKeys(&keys) 受控 + 一项
    Content:nil 的「无内容项」：两 header 五点 pointer、基础内容
    Default；点无内容项 + Frame 后 header 仍 pointer 且 keys 包含它。
- **边界**：v1 CollapseItem 没有 Disabled 属性，v1 没有 antd Collapse
  的 collapsible 选项（v1 的 Collapsible/Accordion 是同族独立控件，已由
  共享 collapsibleHead 覆盖）；antd collapsible-header 与 item-disabled
  相关 cursor 规则无对应节点；未改 Collapse 无障碍/键盘/展开语义；其它
  未完成控件见 §3。
- **旧 HEAD 与独立审查**：旧 HEAD `3d4c760a` + 259 行终稿 test 6 顶层
  全 FAIL：`:86`（normal 基础设置）、`:124`（ghost 基础设置）、`:140`
  （accordion 第一项）、`:171`（collapsible_native 高级设置）、`:209`
  （accordion_native 甲）、`:240`（controlled 基础设置）。当前 6/6 PASS；
  Lead `-count=3` 0.880s / `-count=20` 1.521s。Lead 22 个最终源 mutation
  全为断言抓：Collapse 13 个（no-cursor :86、notallowed :86、text :86、
  label-only :86、arrow-only :86、row-only :86、expanded-only :87、
  collapsed-only :86、ghost-no-cursor :124、host-pointer :88、body-pointer
  :88、cursor-only-content :241、cursor-only-uncontrolled :240）＋native
  9 个（no-cursor :171、notallowed :171、text :171、label-only :171、
  arrow-only :171、row-only :171、collapsible-host-pointer :172、
  accordion-host-pointer :211、panel-pointer :172）。A 独立复核：6 子测
  PASS、`-count=20` 2.518s、ant 全包 114.496s；旧 HEAD 两文件 + 新测试
  6 顶层按上述行号 FAIL；只回退 native 只红 `:171/:209`；其初始两项 P3
  （`Content != nil`、`activeKeys == nil` 才设 pointer）被新增
  controlled_and_nil_content 抓于 `:241/:240`，终稿 **P1/P2/P3=0**（另有
  非阻塞观察：v2 启用 header 实际未显式 pointer，本轮依据 antd :71，
  不称“与 v2 当前实现一致”）。B 独立复核：6 子测 PASS、`-count=20`
  3.964s、ant 44.655s；旧 HEAD 两文件 + 测试 6 顶层同六行 FAIL；20/20
  独立 mutant 全抓（其 157/227 版曾存活的 defaultOpen-only 已被
  controlled 无 DefaultOpen 杀于 `:240`；Collapsible-only 只红 `:209`、
  Accordion-only 只红 `:171`）；终稿 **P1/P2=0**。B 指出
  collapsible_native 原稿误称重开后检查 header 仍 pointer（测试只检查
  内容 Default、重开未 checkHeader）——已把 docs 改为如实披露，B 复核
  关闭。终稿 P3 仅可选加固：重开补 checkHeader、40 帧循环未显式
  `t.Fatal` FramePending、Advance 600ms 只断言内容切换。
- **最终验证**：终稿 `ant/collapse.go` `C7DC2B78...588A`、`ant/native.go`
  `432E31D0...DE8B`、`ant/uiux_collapse_cursor_test.go` `08853803...1175`
  （259 行、6 顶层子测）。最新 `go test -count=1 ./...` 全绿（ant
  111.616s、samples 68.441s、docs/tutorial 32.243s、tools/docsite 17.022s、
  gallery 8.617s、internal 1.487s）；目标 `-count=3/-count=20` PASS
  0.880s/1.521s；既有 Collapse/Accordion/Collapsible 测试 PASS；全量截图/
  Gallery PASS、controls golden 1416 未变；gofmt 0、vet、golangci-lint
  0 issues、internal-check、diff-check 全过；motion 顶层 40、token 22；
  v2 clean @9dbf0bc2，无 API/几何/动画/样式改动。回填后复跑
  docs/tutorial 与 tools/docsite PASS。

### Round 35（2027-01-02）：Alert / Modal / Drawer / Tag 关闭按钮 cursor

- **背景**：antd 6.7.2 对四类关闭按钮显式 cursor:pointer：
  `alert/style/index.js:160-168` 的 `.ant-alert-close-icon`；
  `modal/style/index.js:129-146` 的 `.ant-modal-close`；
  `drawer/style/index.js:145-163` 的 `.ant-drawer-close`；
  `tag/style/index.js:42-46` 的 `.ant-tag-close-icon`。v1 四处都是
  ui.ButtonBase（Label(loc().Close)，朗读名「关闭」）：feedback.go 的
  Alert x 与 Modal x、drawer.go 的 closeBtn、display.go 的 Tag x。改前
  探针四处中心 cursor default(0)、Access.Disabled=false/Focusable=true；
  Alert 标题/Tag 文本/Modal 与 Drawer 标题/内容均 CursorDefault。
  边界：v1 四处没有禁用关闭按钮选项，v1 Tag 也没有 antd checkable tag；
  antd Alert/Tag disabled close 的 not-allowed 与 Modal/Drawer `:disabled`
  的 pointer-events:none 均无对应状态。Notification/Image preview 等其它
  关闭形态不在本切片。
- **实现**：四处 close ButtonBase 链尾加 `.Cursor(ui.CursorPointer)`：
  `feedback.go` 的 Alert 与 Modal、`drawer.go` 的 Drawer、`display.go` 的
  Tag。根 pointer 覆盖整个关闭按钮矩形命中区（MyGo 的 Radius 只负责绘制
  裁剪、不参与命中，四角透明处仍 pointer/可点击，不声称 antd 圆角命中
  裁剪）；未改打开/关闭、回调、动画、颜色/几何/API/token/Transition/
  golden/v2；1416 张 golden 不变。
- **回归**：新增 `ant/uiux_close_button_cursor_test.go` 顶层
  `TestUIUXCloseButtonCursor`（非 TestUIUXMotion*，motion 顶层仍 40、token
  22）472 行、12 顶层子测（alert_types 的 4 类型、tag_variants 的 9 配色、
  alert_config_matrix 的 4 配置与 theme_density_matrix 的 4 主题×4 组件
  为嵌套，其余顶层）：
  - alert：AlertClosable 的关闭按钮 Access.Disabled=false/Focusable=true
    与 center/X+1/右缘/顶/底五点 pointer；标题中心与图标区（标题 X-16、
    同 Y 中心）Default；点关闭后 OnClose=1 且标题消失，原关闭点复位 Default。
  - alert_description：AlertDescription + closable 同样五点 pointer、
    标题与「附带说明」Default；点关闭后 OnClose=1 且说明消失。
  - tag：TagClosable 关闭五点 pointer、标签文本中心 Default；点关闭后
    OnClose=1、标签仍在且再 checkClose 仍 pointer。
  - alert_banner_no_icon：AlertBanner + AlertShowIcon(false) + closable 的
    关闭五点 pointer、标题 Default；点击后 OnClose=1 且横幅消失。
  - modal：open=true 首帧 0ms 与 Advance 100ms 时均 FramePending=true，
    两阶段关闭五点 pointer；再 Advance 500ms 到 600ms FramePending=false，
    关闭 pointer、「确认操作」与「弹窗内容」Default；点关闭后 OnCancel=1、
    open=false、内容消失，原关闭点复位 Default。
  - drawer：open=true 首帧；Advance 107ms 时 FramePending=true 且关闭按钮
    处于早期可见阶段（约 W≈8.78）checkClose 五点 pointer；Advance 43ms 到 150ms
    动画中段（pending=true）再 checkClose；再 Advance 450ms 到 600ms
    FramePending=false，关闭五点 pointer、「设置」与「抽屉内容」Default；
    点关闭后 open=false、内容消失，原关闭点复位 Default。
  - alert_types：StatusInfo/Success/Warning/Error 四种 Alert 均 checkClose
    五点 pointer + 标题 Default。
  - tag_variants：Tag success/warning/error/primary/magenta/cyan/gold、
    TagPreset(PresetPurple)、TagColor("#87d068") 九种均五点 pointer、文本
    Default，点击后 OnClose=1、Tag 保留并再 checkClose。
  - alert_config_matrix：banner×showIcon 四组合全部五点 pointer + 标题
    Default；no_icon_no_callback 不传 OnClose，点击后关闭且 OnClose 0。
  - modal_no_cancel_and_width：ModalShowCancel(false) + ModalWidth(60) 且
    无 ModalOnCancel；关闭五点 pointer、标题/内容 Default、无「取消」按钮，
    点击关闭 open=false。
  - drawer_custom_width：DrawerWidth(60) 的关闭五点 pointer、标题/内容
    Default、点击关闭 open=false。
  - theme_density_matrix：light_standard、light_compact、dark_standard、
    dark_compact 四种主题/密度下分别对 alert、tag、modal（等 600ms）、
    drawer（等 600ms）跑 checkClose 五点 pointer 与 Default 文本断言。
- **边界**：同背景；未改关闭/回调/打开动画/对齐/无障碍/Access/几何；
  其它控件未逐一处理见 §3。
- **旧 HEAD 与独立审查**：旧 HEAD `02819e4a` + 472 行终稿 12 顶层全 FAIL
  （首失败 `:85/:121/:142/:164/:186/:228/:275/:306/:351/:379/:405/:429`；
  theme 矩阵内另 `:440/:452/:465`；均 cursor 0 want 1）。当前 12 顶层 PASS
  （含嵌套），Lead `-count=3` 1.781s / `-count=20` 10.749s；既有 Alert/Tag/
  Modal/Drawer 测试 PASS。Lead 40 个最终源 mutation overlay 全被断言抓：
  原始 22（四组件 no-cursor/notallowed/icon-only，Alert host-pointer 与
  description/no-description/!banner/showIcon 门控，Modal head/content，
  Drawer head/inner，Tag host）＋15 个 P2/P3 条件门控（dark×4、Alert
  status、Tag 三条件配色、Modal `scale > 0.995`、Drawer `slide < 0.5`、
  callback、width、showCancel、两条 Alert 布尔门控、泄漏初版）＋2 个保留
  正确关闭 pointer 的纯泄漏补验（description `:123`、badge `:95`）＋
  Drawer `slide < 50` 的 107ms 早期可见门控（`:228`）。A 初审 466 版给
  3 项 P2（主题/密度未断言；Alert 状态/Tag 调色板只测默认；弹层只测
  动画稳定后），扩到 472 后均关闭：A 独立对 472 跑 PASS、`-count10`
  7.834s、ant 38.084s，旧 HEAD 同 15 个失败点、上一轮 10 个 survivor
  全抓，并指出 101–107ms 首见片段漏检；加 107ms 后 `slide < 50`
  在 `:228` 被抓。A 复核 docs 措辞后 **P1/P2/P3=0**。B 466 版
  **P1/P2=0**（上轮 11 个 survivor 全抓，纯泄漏 `:123/:95` 验证）；
  472 增量独立复跑 PASS、`-count3` 1.613s，旧 HEAD 同 15 点，
  `slide < 50` 在 `:228`（107ms W≈8.78）被抓，docs 一致；
  终稿 **P1/P2=0**（余 8 个组合维度门控为可选 P3，当前实现 probe 均正确）。
- **最终验证**：终稿 `ant/display.go` `2CBD6416...30AE`、`ant/drawer.go`
  `0254DA04...14BC`、`ant/feedback.go` `3A951FDF...46DB`、
  `ant/uiux_close_button_cursor_test.go` `5B088F1F...1ECE`（472 行、12
  顶层子测）。最新 `go test -count=1 ./...` 全绿（ant 75.648s、samples
  51.900s、docs/tutorial 30.035s、tools/docsite 18.668s、gallery 7.351s、
  internal 0.325s）；目标 `-count=3/-count=20` PASS 1.781s/10.749s；
  既有 Alert/Tag/Modal/Drawer 测试 PASS；全量截图/Gallery PASS、controls
  golden 1416 未变；gofmt 0、vet、golangci-lint 0 issues、internal-check、
  diff-check 全过；motion 顶层 40、token 22；v2 clean @9dbf0bc2，无
  API/几何/动画/样式改动。回填后复跑 docs/tutorial 与 tools/docsite PASS。

### Round 36（2027-01-02）：Rating 星标 cursor

- **背景**：antd 6.7.2 `rate/style/index.js:9-13` 的 `.ant-rate-star`
  cursor:pointer；:80-84 的 `.ant-rate-disabled .ant-rate-star` cursor:default
  （不是 not-allowed）。v1 ant/slider.go 的 Rating 每颗星是 ui.ButtonBase
  Size(size,size)，整行 RoleSlider/朗读名「评分」，星不单独进 AccessAll；
  改前探针启用/禁用星中心 cursor 全 default(0)、禁用行
  Access.Disabled=true/Focusable=false；standard 行 132×20，星20×20、
  gap8、冷采样星间 gap 中点 Default。边界：v1 Rating 无 antd allowHalf/
  tooltips/character 等 API；不设置整行 pointer。hover 1.1 缩放使原星框
  命中向外约 1px（antd 缩放子节点同理），且按下星后拖到 gap/行外仍
  pointer 是 MyGo `rt.pressed.cursor` 对可点击元素通则（Round24 Button
  同口径）；本轮只声明冷采样/未 hover 的 gap 中点 Default。disabled cursor
  只覆盖 `ant.Disabled(true)` option；链式 `.Disabled(true)` 或禁用祖先为
  既存通用边界（行禁用但星内部仍 pointer，Round34 Tabs 先例），本轮未改。
  直接依据 antd（不称 v2 当前实现已一致）。
- **实现**：`ant/slider.go` Rating 星：禁用分支在 Disabled/DimDisabled 后加
  `.Cursor(ui.CursorDefault)`（antd 禁用为 default 非 not-allowed）；else
  分支加 `star.Cursor(ui.CursorPointer)`，hover 1.1 缩放仍在 else 内（行为
  保持）。未改点击/清零/OnChange/几何/颜色/动画/API/token/golden/v2；
  1416 张 golden 不变。
- **回归**：新增 `ant/uiux_rating_cursor_test.go` 顶层 `TestUIUXRatingCursor`
  （非 TestUIUXMotion*，motion 顶层仍 40、token 22）297 行、5 顶层子测
  （theme_density_matrix 含 4 主题× enabled_no_callback/disabled 嵌套）：
  - enabled：score=3、OnChange；行 Disabled=false；5 颗星各五点 pointer；
    星间 gap 中点 Default；点第 4 颗→4/fired=1 且该星仍 pointer；再点清零
    →0/fired=2 且星1仍 pointer。
  - disabled：行 Access.Disabled=true；5 星各五点 CursorDefault（不是
    not-allowed）、gap 中点 Default；点击星2 score仍3/fired0。
  - hover_preview_and_scale：初始 1-3 星中心实星(250,219,20)、4-5 空星
    (240,240,240)；星5左外0.5px冷采样 Default；hover 第5颗→5星中心全实、
    cursor pointer、score/fired仍3/0；再采星5左外0.5px为 pointer（1.1
    缩放外扩）；移回 gap 中点→Default并恢复1-3实/4-5空；hover 第2颗→仅
    1-2星实且 pointer；移出→Default并恢复1-3实。
  - max_count：RatingMax(3)/score0：3 星五点 pointer、gap 中点 Default、第 4
    颗位置 Default；点第3→3/fired1。
  - theme_density_matrix：Light/Dark × standard/Compact ×
    enabled_no_callback/disabled，各 5 星五点 pointer/Default 与 gap 中点 Default。
  星矩形由行 bounds 反推 starW=row.H、gap=(W−n×H)/(n−1)，不写死密度像素。
- **边界**：同背景；未改 Rating 无障碍角色/键盘/点击/清零/回调/hover/几何；
  其它控件未逐一处理见 §3。
- **旧 HEAD 与独立审查**：旧 HEAD `1f960afe` + 297 行终稿 4 顶层 FAIL
  （enabled `:108`、hover_preview_and_scale `:176`、max_count `:250`、
  theme_density_matrix `:277`；disabled 在旧 HEAD PASS 属预期：旧默认就是
  antd default）。当前 5 顶层 PASS（含嵌套），Lead `-count=3` 0.349s /
  `-count=20` 0.890s；既有 Rating 测试 PASS。Lead 16 个有效 mutation 全为
  断言抓：enabled no-pointer/notallowed/text `:108`、filled-only `:108`、
  first-star-only `:108`、value-positive-only `:124`、disabled pointer/
  notallowed `:138`、row-pointer/gap `:109`、max5-only `:250`、callback/
  theme-light/spacing-comfortable gate `:277`、no-hover-block `:180`、
  no-scale `:186`、hover-no-index `:180`；初版密度 gate 用不存在的
  t.Density 编译失败后以 `t.Spacing==4` 重跑。A/B 初审 205 版：B
  P1/P2=0（P3 含 hover 覆盖等），A P1=0/P2=1（hover 预览/1.1 缩放无断言，
  本轮重构了该块）。补 hover_preview_and_scale 后 A 独立复核 297：5 顶层
  PASS、`-count=20` 0.757s，hover 块整删 `:180`、只删 Scale `:186`、只删
  hover=i `:180`，另构造无条件 Scale 被冷采样 `:171` 抓，最终 **P1/P2=0**
  （余 P3：hover 预览只在 Light standard；test 头 shorthand 仍略写 gap）。
  B 对 297 增量独立全绿（ant 41.196s、samples 31.139s、docs/tutorial
  20.233s、tools/docsite 10.948s、gallery 6.088s、internal 0.793s），新增
  10 个 hover/无可视化等 mutant 全抓、旧 HEAD 同 4 失败点，最终 **P1/P2=0**
  （余 P3：精确 1.1 缩放幅度未钉，1.05/1.2 可存活）。两份复核均确认
  disabled 仅 `ant.Disabled(true)` option 路径正确；链式/祖先 disabled
  与 pressed-drag 为已登记通用边界（不声称修复）。
- **最终验证**：终稿 `ant/slider.go` `867F4F3B...2A73`、
  `ant/uiux_rating_cursor_test.go` `19C90472...43D2`（297 行、5 顶层子测）。
  最新 `go test -count=1 ./...` 全绿（ant 54.183s、samples 34.788s、
  docs/tutorial 21.650s、tools/docsite 12.673s、gallery 5.859s、internal
  0.329s）；目标 `-count=3/-count=20` PASS 0.349s/0.890s；既有 Rating
  测试 PASS；全量截图/Gallery PASS、controls golden 1416 未变；gofmt 0、
  vet、golangci-lint 0 issues、internal-check、diff-check 全过；motion
  顶层 40、token 22；v2 clean @9dbf0bc2，无 API/几何/动画/样式改动。
  回填后复跑 docs/tutorial 与 tools/docsite PASS。

### Round 37（2027-01-02）：Slider / RangeSlider 根与手柄 cursor

- **背景**：antd 6.7.2 `slider/style/index.js:34-41` 的 `.ant-slider`
  pointer；:109-116 的 `.ant-slider-handle` pointer；:145-151 的
  mark-text pointer；:162-169 的 `.ant-slider-dot` pointer；:176-200 的
  disabled 根/handle/dot/mark-text not-allowed。v1 ant/slider.go 的
  Slider 根是 MyGo SliderBase（RoleSlider、默认空名，AriaLabel 可命名）；
  RangeSlider 根 RoleGroup，两个子 RoleSlider 手柄为 minimum/maximum
  （AriaLabel 时 nameJoin 成「价格区间 minimum/maximum」）。改前根/手柄
  cursor 全 default(0)、Access.Disabled 准确。MyGo updateCursor 遇
  flagClickable 才停止；knob 是 flagDraggable|flagHover 非 clickable，因此
  根 cursor 覆盖手柄。边界：SliderMarks 标注是根外纯文本（v1 无 antd
  mark 点击），`.ant-slider-mark-text` pointer 不在本切片；dot 在根内由根
  cursor 覆盖；disabled 为 not-allowed（不是 Rating 的 default）。disabled
  cursor 仅覆盖 `ant.Disabled(true)` option；链式 `.Disabled(true)` 或禁用
  祖先为 MyGo 通用既存边界（Access.Disabled/点击阻断生效但 cursor 仍
  pointer；带 marks 返回 Column 上链式 Disabled 不生效等，Round36 同口径，
  本轮未改）；按下后拖出根外仍 pointer、松手 default 属 `rt.pressed.cursor`
  通用语义（Round24 Button 同口径），不声称 antd rc-slider 根外 default。
  直接依据 antd（不称 v2 当前实现已一致）。
- **实现**：`ant/slider.go` 两处 disabled 分支
  `el.DimDisabled(false).Cursor(ui.CursorNotAllowed)`，else
  `el.Cursor(ui.CursorPointer)`（Slider 约58-65、Range 约217-222）。未改
  拖拽/步长/OnChange/几何/颜色/动画/API/token/golden/v2；1416 张 golden 不变。
- **回归**：新增 `ant/uiux_slider_cursor_test.go` 顶层 `TestUIUXSliderCursor`
  （非 TestUIUXMotion*，motion 顶层仍40、token22）355行、7顶层子测
  （range_default_and_overlap 4例与 theme_density_matrix 4主题×
  enabled/disabled 为嵌套）：
  - slider_enabled：value20/AriaLabel音量/OnChange；Access RoleSlider
    Disabled=false；根五点 pointer、根外点 Default；点击75%后 fired>0/
    value>20 且根仍 pointer；程序设 value=0/100 端点仍 pointer；
    Press/Release 期间仍 pointer。
  - slider_disabled：AriaLabel 禁用音量/Disabled(true)/NumberRange0-100/
    SliderMarks/OnChange；Access.Disabled=true；根五点 CursorNotAllowed
    （非 default）、根外 Default；点击后 value/fired不变；value0/100端点仍
    CursorNotAllowed。
  - range_enabled：low20/high80/NumberRange0-100/AriaLabel 价格区间/
    SliderMarks 0,50,100/OnChange；RoleGroup根 Disabled=false；根五点
    pointer；两knob（价格区间 minimum/maximum）五点 pointer；点击0.9后
    high>80/fired>0/low=20 并重查移动后的 maximum pointer；low0/high100
    两端点 knob 五点 pointer；Press/Release 期间 pointer。
  - range_disabled：AriaLabel 禁用价格区间/SliderMarks/Disabled(true)；
    根/两 knobs Access.Disabled=true 且五点 CursorNotAllowed；点击后
    low/high/fired 不变；low0/high100 两端点 knob 仍 CursorNotAllowed。
  - slider_with_marks：NumberRange0-3+SliderMarks低中高极高+AriaLabel带刻度
    音量+value1；标注文本渲染；根五点 pointer；点击后 value>1/fired>0。
  - range_default_and_overlap：不传 NumberRange 的默认区间，enabled/disabled ×
    normal(20/80)/overlap(40/40) 四例：RoleGroup根与 minimum/maximum 手柄的
    Access.Disabled 匹配配置、五点 pointer/NotAllowed。
  - theme_density_matrix：Light/Dark×standard/Compact × enabled/disabled，
    每例检查 Slider根、Range Group根、minimum/maximum手柄 Access.Disabled
    与五点 cursor（pointer 或 notallowed）。
- **边界**：同背景；未改 Slider/RangeSlider 拖拽/步长/点击/OnChange/几何/
  颜色/无障碍；其它控件见 §3。
- **旧 HEAD 与独立审查**：旧 HEAD `0a586aff` + 355行终稿 7顶层全 FAIL
  （`:76` slider_enabled、`:125` slider_disabled、`:159` range_enabled、
  `:214` range_disabled、`:259` slider_with_marks、`:299`
  range_default_and_overlap、`:337` theme_density_matrix；首败点均在
  checkRect/根检查，overlap 4例与主题8例含嵌套失败）。当前7顶层 PASS
  （含嵌套），Lead `-count=3` 0.561s/`-count=20` 1.303s；既有 Slider三测
  PASS。Lead 30个有效 mutation 全断言抓：Slider启用/禁用 no-pointer/
  notallowed/text/default `:76/:125`，Range同 `:159/:214`；Slider
  marks-only `:76`/no-marks `:259`/label/callback/light-only/compact-only
  `:337`/value>0端点 `:95`；Range label/marks/numRange/low<high 默认选项
  `:299`；value-inside端点 `:184`；pressed 时 default `:100/:189`；
  disabled value端点 `:139/:234`；disabled 仅无 marks/label/NumberRange
  `:125/:214/:299`。A/B 初审 271 版：B P1/P2=0；A 起初倾向把链式/祖先
  disabled 报 P2，核实为既存通用边界并确认范围后定为 P3（本切片仅
  `ant.Disabled(true)` option），另提出 disabled 值端点、disabled×marks/label、numRange、
  `low==high` 等覆盖缺口——均已在 355 版补测关闭。A 对 355 的
  16 mutants 15 抓、余 m11 删 DimDisabled(false) 为既有视觉淡出 P3，
  确认无 P1/P2 产品缺陷。B 对 355 终审独立复跑 PASS、`-count=20`
  2.463s，旧 HEAD 同组 7 首败点；此前唯一 P3 `low<high` mutant 已被
  `:299` 抓，最终 **P1/P2=0**，无需再改源/测试（余 P3：m11 既有
  DimDisabled(false) 视觉淡出无防回退断言、marks 文本边界未钉；链式/
  祖先 disabled 与 pressed-drag 已登记为不阻塞通用边界）。
- **最终验证**：终稿 `ant/slider.go` `A6CA9FAC...BFF5`、
  `ant/uiux_slider_cursor_test.go` `9D67F1BB...6304`（355 行、7 顶层子测）。
  最新 `go test -count=1 ./...` 全绿（ant 65.417s、samples 43.327s、
  docs/tutorial 29.038s、tools/docsite 19.756s、gallery 6.570s、internal
  0.534s）；目标 `-count=3/-count=20` PASS 0.561s/1.303s；既有 Slider
  三测 PASS；全量截图/Gallery PASS、controls golden 1416 未变；gofmt 0、
  vet、golangci-lint 0 issues、internal-check、diff-check 全过；motion
  顶层 40、token 22；v2 clean @9dbf0bc2，无 API/几何/动画/样式改动。
  回填后复跑 docs/tutorial 与 tools/docsite PASS。

### Round 38（2027-01-02）：Steps 可点击步骤 cursor

- **背景**：antd 6.7.2 `steps/style/index.js:90-94` 只给
  `.ant-steps-item[role='button']:not(.ant-steps-item-active):hover` 设
  `cursor:pointer`；`steps/style/inline.js:46` 的 inline 变体 wrapper 另设
  pointer。antd `es/steps/index.js:239-243` 的 Wave disabled 为
  `item.disabled || !onChange`，:295 仅在有 onChange 时把 onChange 传给
  RcSteps；antd 依赖 `@rc-component/steps ~1.2.3`（查 npm 1.2.5 `Step.js`）
  仅 `clickable = !!(onClick || onItemClick) && !disabled` 才赋
  `role="button"`、`tabIndex=0` 与 Enter/Space 激活。所以可点击的非当前
  步骤 pointer，当前步骤（active 被排除）、`StepItem.Disabled`（无 role）
  与不可点击 Steps 都 default；Steps 无 disabled not-allowed 规则。
  v1 `ant/steps.go` 的 stepsClickable 用 `cfg.onChange != nil && !it.Disabled`
  与 `el.Clicked()` 轮询（Clicked 给 item 根置 flagClickable），改前
  normal/titleBelow/dot/vertical/StepsClickable 全部项 cursor 为 default(0)，
  点击切换与回调正常；改后只在既有 guard 后对 `*current != i` 设 pointer，
  active 仍保留 Clicked() 调用以避免改变点击消费/hit，当前/禁用/不可点击
  保持 default。仅 `StepItem.Disabled` 是组件 disabled 语义；祖先/链式
  `.Disabled(true)` 下非当前项仍 pointer 但点击被阻断（Access.Disabled=true），
  属 MyGo 既存通用边界（Round37 同口径），本轮未改，不声称完整 disabled
  cursor。v1 无 inline type/API；antd clickable 项的 role=button/tabIndex=0
  与 Enter/Space 键盘激活尚未提供（v1 只有 Clicked() 轮询），这些 a11y
  不在本轮 cursor 切片。
- **实现**：`ant/steps.go` 的 `stepsClickable`（约352-370）新增
  `if *current != i { el.Cursor(ui.CursorPointer) }`（紧接 onChange/disabled
  guard 之后）。未改点击/current/OnChange、拖拽、Disabled 视觉/操作语义、
  颜色、几何、动画、API/token/golden/v2；controls golden 1416 不变。
- **回归**：新增 `ant/uiux_steps_cursor_test.go` 顶层
  `TestUIUXStepsCursor`（非 TestUIUXMotion*，motion 顶层仍40、token22）
  526 行、11 顶层子测，另有 13 嵌套（no_clickable_defaults 2、
  option_order 2、size_variant_matrix 5、theme_density_matrix 4）：
  - horizontal_states_and_click：4 步（甲非当前 pointer，乙当前 default，
    丙 Disabled default，丁非当前 pointer），甲带 SubTitle+Content 验证
    描述/副标题/标题外 item 根内均 pointer，并在 content 上沿 1px 的 2px
    间隙（content.Y-1=53）验 pointer（防只设 head 行+content 文本），乙/丙
    同区 default；
    StepsOnChange 点当前乙与 Disabled 丙不变（cur1/fired0），点甲后
    cur0/fired1、甲 default 且副标题/描述 default、乙 pointer 且副标题/
    描述 pointer、丙 default、丁 pointer；再点丁 cur3/fired2，甲/乙仍
    pointer、丁 default；返回乙 cur1/fired3。每次点击后立即断言
    `tt.Cursor()==CursorDefault`（点击目标必为当前/禁用项），再重查
    pointer/default 随 current 互换；Steps 左侧 padding 外 default。
  - clickable_option：仅 StepsClickable（空回调）无 onChange 参数路径；
    非当前 pointer/当前 default/Disabled default，点乙 cur=1、点丁 cur=3、
    点 Disabled 丙仍 cur=3（无回调也能切换）。
  - no_clickable_defaults：无 options 与 `StepsOnChange(nil)` 两例，全部
    项（含标题外根内）default，点击甲乙均不改 cur（negative guard）。
  - title_below：StepsTitleVertical + StepsOnChange，cur=1；甲 pointer、
    乙 default、Disabled 丙 default（含标题外 item 内），点甲后 cur0/fired1
    再检甲 default、乙 pointer、丙 default。
  - dot：StepsDot（强制 titleBelow），cur=0；甲 default/乙 pointer/丙
    Disabled default 含标题外 item 内，点乙后 cur1/fired1 且 pointer/default
    对调。
  - vertical：cur=0 四步；甲 default、乙/丁 pointer、Disabled 丙 default；
    另在每行右侧空白（x=572，行根内）验 pointer/default，点丁 cur3/fired1
    后甲/乙 pointer、丙 default、丁 default（含整行右端）。
  - size_variant_matrix：middle/small/large/outlined/small_outlined 五例，
    每例当前 default、非当前 pointer（含标题外根内）、Disabled default，
    点乙后 cur1/fired1 并验甲 pointer/乙 default。
  - explicit_status：cur0 当前甲 + `StepsStatus(StepError)` 仍 default（active
    按 index）；非当前显式 `StepItem.Status` Error(乙)/Process(丙)/Finish(丁)/
    Wait(戊) 全部 pointer（含标题外根内），点丙后 cur2/fired1、丙 default、
    其余 pointer。
  - option_order：`StepsClickable()` 后传 `StepsOnChange(nil)` → 全部 default，
    点击甲/丁 cur 不变（nil 覆盖空回调）；`StepsOnChange(nil)` 后传
    `StepsClickable()` → 非当前 pointer、当前/Disabled default，点甲
    cur=0 后甲 default/乙 pointer（后传覆盖顺序两向都测）。
  - active_click_consumption：当前乙点击后 cur1/fired0/cursor default，但
    view build delta（4）必须大于 Disabled 丙点击（3）；active 仍经
    `el.Clicked()` 消费，条件短路改序会让两者同为 3，用于钉住消费不变量。
  - theme_density_matrix：Light/Dark × standard/Compact 四例（套用对应
    主题），每例当前 default/非当前 pointer/Disabled default（含标题外根内），
    点乙后 cur1/fired1 并验 pointer/default 对调。
  - 旧 HEAD `b229984b` + 526行终稿 **9 顶层 FAIL / 2 PASS**（首败
    `:96` horizontal_states_and_click、`:161` clickable_option、`:239`
    title_below、`:268` dot、`:296` vertical、`:343` size_variant_matrix、
    `:379` explicit_status、`:433` option_order、`:510` theme_density_matrix；
    `no_clickable_defaults`、`active_click_consumption` negative/invariant
    guard PASS）。当前 11 顶层 PASS，`-count=3` 1.186s/`-count=20` 3.163s；
    既有 `TestStepsStates` PASS。
- **Mutation 与 P3 关闭**：Lead 32 个 overlay mutation 中 **31 个有效全断言抓**：
  no-pointer/Default/NotAllowed/Text `:96`，includes-active/unconditional
  `:101`，disabled pointer `:106`，clicked-only/before/after/skip-next
  `:96/:96/:110/:126`，without-onChange `:209`，layout 门控 titleBelow/
  dot/vertical `:239/:268/:296`，only-vertical/dot `:96`，size/outline
  `:343`，light-only/standard-only/light-standard `:510`，content-only/
  no-content/no-subtitle `:96`；追加 P3-targeted 4 个：status-process gate
  `:379`、onChange 忽略 nil `:412`、Clicked 短路 `:481`（build delta 3=3）、
  root head/content-only 间隙 `:100`，均断言抓。第 32 个
  steps-click-active-pointer（Clicked 分支改完 current 后再 Cursor(pointer)）
  在终稿与全 ant 皆 PASS；B 给引擎日志证实 baseline/mutant host cursor
  逐项 diff=0（插入标记触发 17 次），属无观测效果等价 mutant，剔除不计
  缺口。
- **A/B 独立审查与签收**：A/B 389 版均 **P1/P2=0**；A P3：active 点击消费
  不变量、显式 Status、option 后传顺序未覆盖、祖先/链式 Disabled 文档
  边界；B P3：显式 Status 未覆盖、横向 root 只证 head/content 未证间隙。
  已用 526 版 explicit_status/option_order/active_click_consumption/
  content 上沿间隙断言与上述文档边界全部关闭；A/B 对 526 快照复核后
  最终均 **P1/P2=0**、无剩余 P3 或存活 mutant，未要求再改源/测试。
- **最终验证**：终稿 `ant/steps.go` `FDAE5F88...2AC2`、
  `ant/uiux_steps_cursor_test.go` `D2C234B1...C68D`（526 行、11 顶层
  子测 +13 嵌套）。最新 `go test -count=1 ./...` 全绿（ant 65.955s、
  samples 47.544s、docs/tutorial 29.519s、tools/docsite 15.322s、
  gallery 6.845s、internal 0.753s）；目标 `-count=3/-count=20` PASS
  1.186s/3.163s；既有 TestStepsStates PASS；全量截图/Gallery PASS、
  controls golden 1416 未变；gofmt 0、vet、golangci-lint 0 issues、
  internal-check、diff-check 全过；motion 顶层 40、token 22；v2 clean
  @9dbf0bc2，无 API/几何/动画/样式改动。回填后复跑 docs/tutorial 与
  tools/docsite PASS。

### Round 39（2027-01-02）：Table 可排序表头 cursor

- **背景**：antd 6.7.2 `table/style/sorter.js:11-13` 的
  `.ant-table-wrapper .ant-table-thead th.ant-table-column-has-sorters`
  `cursor:pointer` 覆盖整个可排序 th（标题、排序箭头与空白），不论该列
  当前是否已激活排序。同库 filter.js:53（filter 触发）、selection.js:61
  （selection-extra 自定义触发）、virtual.js:17 另有 pointer；v1 无
  filter/expand/selection-extra API，本切片只做 sorter。v1 `ant/table.go`
  的表头格是 `ui.ButtonBase`（所有列都是），改前 Sortable 与非排序
  表头 cursor 全 default(0)，但可排序表头点击已能切换排序/触发
  TableOnSort；Access bounds 显示 sortable th 约 175×54、非排序约
  175×50。新 cursor 只设于 col.Sortable 的 header cell，覆盖整个 th
  （Access bounds 五点 + 标题中心 + 标题右侧 8px 箭头/空白均 pointer）；
  非排序表头保持 default。TableOf 直接调用 Table，共享同一 header。
  边界：TableSelection 的表头全选/行首 checkbox/整行点击仍非本切片，
  未改其 cursor；未改排序逻辑/Comparator/OnSort、表头 Role/焦点、
  几何、颜色、动画、API/token/golden/v2。既有 a11y 缺口（改前改后相同，
  非本轮引入、未修）：表头 Access RoleButton/Focusable=true，Tab+Enter
  能排序且 Space 也触发（antd useSorter 仅 Enter），排序后 AccessInfo.Sort
  仍 SortNone=0、无 aria-sort/RoleColumnHeader；TableSelection checkbox
  Access 仍 RoleButton/Checked=false；不称表头 a11y 已对齐。
- **实现**：`ant/table.go` 表头列循环中在 `applyCellAlign(cell, col.Align)`
  后新增 `if col.Sortable { cell.Cursor(ui.CursorPointer) }`（约339-344）；
  其余行未动；controls golden 1416 不变。
- **回归**：新增 `ant/uiux_table_sorter_cursor_test.go` 顶层
  `TestUIUXTableSorterCursor`（非 TestUIUXMotion*，motion 顶层仍40、
  token22）455 行、8 顶层子测 +15 嵌套（extra_options_matrix 5、
  theme_density_matrix 4、size_bordered_matrix 6）：
  - mixed_headers_and_sort_click：3 列（编号 Sortable、字母非排序、备注
    Sortable ID=note Width=150 Align=Center Comparator）+TableOnSort；
    初始编号/备注每个 th 的 Access 五点、标题中心、标题右侧箭头点全
    pointer，字母同区 default；排序列数据格 "3" 与非排序数据格 "c" 都
    default，外层 padding default。先点编号 th 左上内角 (b.X+4,b.Y+4)
    触发 onSort `编号,false`、行序1<2<3；再点标题中心切换 `编号,true`、
    行序3<2<1；点字母 default、不增 OnSort、不改行序；点备注回调
    `note,false`，编号/备注仍 pointer、字母 default；再点编号 th 右缘
    (rb.X+rb.W-4,rb.Y+rb.H/2) 切回 `编号,false`。排序状态/自定义 ID/
    Comparator/固定宽与 Center align 下光标都不被错误门控，点非标题
    边缘也能排序。
  - empty_title_sortable：Title=""、ID=""、Sortable、Width=120 表头
    RoleButton 空名 Access bounds 五点 pointer（空 Title/空 id 也 pointer），
    字母 default；点击空标题表头 OnSort 一次且 col=""。
  - empty_table_header：rows=nil 时编号/备注 th 仍 pointer、字母 default
    （空态不丢 sorter pointer）。
  - extra_options_matrix：五例分别 TablePageSize(2)/TableRender(自定义
    渲染)/TableSummary(合计)/TableEmpty("自定义空态")/TableSelection(&int)，
    每例 sortable th pointer、非排序 default；TableRender 下排序列 "3"
    与非排序列 "c" 数据格都 default；summary/empty 文本渲染；整型选择点
    排序表头后 chosen.Len()=0。
  - theme_density_matrix：Light/Dark×standard/Compact 四例，列甲/列丙
    Sortable pointer、列乙 default（五点+文本+箭头区），点列甲后 pointer
    保持/default 不变。
  - size_bordered_matrix：middle/small/large/bordered/small_bordered/
    large_bordered 六例，sortable pointer、非排序 default、标题/箭头区 pointer。
  - table_of_with_selection：TableOf+TableSelectionOf 泛型路径，编号 pointer
    字母 default；点编号 OnSort 一次、chosen.Len() 仍0、pointer 保持。
  - virtual_scroll：TableVirtualHeightDIP(100)+12行，编号/备注 pointer、
    字母 default；点击编号排序后 pointer 保持。
- **旧 HEAD 与独立审查**：旧 HEAD `9f1288b7` + 455行终稿 **8顶层全 FAIL**，
  首败 `:103` mixed_headers_and_sort_click、`:208` empty_title_sortable、
  `:231` empty_table_header、`:250` extra_options_matrix 的 page_size 嵌套
  （另 render `:265`、summary `:285`、empty_text `:301`、int_selection
  `:315`）、`:350` theme_density_matrix、`:392` size_bordered_matrix、
  `:416` table_of_with_selection、`:446` virtual_scroll；当前8顶层 PASS，
  `-count=3` 0.609s/`-count=20` 4.735s，既有 Table 测试
  `^(TestTable.*|TestTableOfKeySelection)$` PASS。Lead 43 个 overlay
  **43/43 全断言抓**：前31个（no-pointer/default/notallowed/text/title-only
  `:103`、unconditional 非排序 `:104`、state active/not-active
  `:103/:137`、first/last、ID/empty ID、OnSort、selection、rows、virtual、
  middle/small/large/bordered `:392`、light/standard `:350`、Comparator）
  均抓；追加 P3 定向 12 个：align-start/width-zero `:105`、no-pageSize
  `:250`、no-render `:265`、no-summary `:285`、default-emptyText `:301`、
  no-intSelection `:315`、nonempty-title/nonempty-id `:208`、
  title-hover-click `:123`、non-sort default data `:109`、non-sort render
  data `:269`，全部断言抓。
- **A/B 独立审查与 P3 关闭**：A2/B2 均 **P1/P2=0**；A2 P3：仅标题 hover
  才可点、TableRender 下缺 cursor、整型 TableSelection 未测、Align!=Start
  未测；B2 P3：Align/Width、PageSize/Render/Summary/自定义Empty、非排序
  数据格、整型 TableSelection、空Title/ID 边界。已用 455 版 th 内角/
  右缘点击、empty_title_sortable、extra_options_matrix、Width150+
  AlignCenter、非排序数据格 default（默认+TableRender）全部关闭；A/B
  对 455 快照数字与边界核对后终审签收。既有 a11y 缺口（RoleButton/
  Focusable、Space 也触发排序、无 aria-sort）只登记未改，不称对齐。
- **最终验证**：终稿 `ant/table.go` `CE5770F9...364F`、
  `ant/uiux_table_sorter_cursor_test.go` `E9D35B51...59F1`（455 行、
  8 顶层 +15 嵌套）。最新 `go test -count=1 ./...` 全绿（ant 81.061s、
  samples 52.450s、docs/tutorial 33.476s、tools/docsite 19.297s、
  gallery 6.333s、internal 0.916s）；目标 `-count=3/-count=20` PASS
  0.609s/4.735s；既有 Table 测试 PASS；全量截图/Gallery PASS、controls
  golden 1416 未变；gofmt 0、vet、golangci-lint 0 issues、internal-check、
  diff-check 全过；motion 顶层 40、token 22；v2 clean @9dbf0bc2，无 API/
  几何/动画/样式改动。回填后复跑 docs/tutorial 与 tools/docsite PASS。

### Round 40（2027-01-02）：Tree title content-wrapper / branch switcher cursor

- **背景**：antd 6.7.2 `tree/style/index.js:285-292` 的
  `.ant-tree-node-content-wrapper` 恒 `cursor:pointer`（含选中/叶子/
  分支 title）；:222-234 的 `.ant-tree-switcher` pointer、leaf 的
  `&-noop` 为 `cursor:unset`（default）；:137-151 disabled/unselectable
  的 not-allowed 与 :177 起 draggable 的 grab 需要对应 API。v1
  `ant/tree.go` 的 TreeNode 只有 Label/Key/Children，无 Disabled/
  selectable=false/checkable/draggable；节点整行是 ui.ButtonBase
  （row.Clicked 轮询），改前 branch switcher、leaf 占位、title wrapper、
  选中项全 default(0)。本轮只在 branch switcher Box 与 title Row
  （node-content-wrapper）设 pointer。MyGo v0.11.1 `ui/runtime.go:2055-2092`
  `updateCursor` 沿 `rt.hover` 由内到外取首个非零 cursor，遇 clickable
  且 cursor==0 则截断为 default；child title/switcher 的 pointer 盖过父
  row clickable，所以 row 空白/缩进/leaf 占位仍 default。未改 Tree 点击/
  选中/展开/几何/颜色/动画/API/token/golden/v2。
- **边界（仅 cursor，不是完整 align）**：v1 branch switcher Box 实际几何
  standard 24×12 / compact 18×9（t.Space(6)×t.Space(3)，仅图标高；row
  28/21、title 24/18），不为仿 antd switcher `align-self:stretch` 改几何；
  switcher 列在 row 上下各 8px（compact 6px）仍 default，cursor 命中区
  不完整，v1 现有几何保持。leaf switcher 占位 Box 无 Height/子（高0），
  给它加 Cursor 无观测效果（等价 mutant）。plain Tree 仍是整行
  ButtonBase（旧点击语义，不是 antd）：点 title 对 branch 折叠+选中、
  点 switcher 展开+也选中、点 row 空白/缩进/右缘也选中并切换展开；
  rc-tree 1.5.3 默认 expandAction=false 的 title 只选不展、switcher 只展
  不选，antd 只有 content-wrapper 命中；本轮未改，只以回归固化 v1
  既有行为。无 Disabled/not-allowed 或 grab API。
- **既有 a11y 缺口（本轮未改，不称对齐）**：AccessAll 树节点仍是
  RoleButton(Role=4)/Focusable=true，Selected=false（即使 TreeSelected
  生效）、Expandable/Expanded=false、Level=0；无 Tree/TreeItem 角色与
  aria-expanded/aria-selected；键盘逐行 Tab+Space 而非树方向键。
- **实现**：`ant/tree.go` 两处：branch switcher 的
  `ui.Box(...).Width(t.Space(6)).Cursor(ui.CursorPointer)`（约121），
  title Row 的 `title.Cursor(ui.CursorPointer)`（约134-137）。其它行未改；
  controls golden 1416 不变。
- **回归**：新增 `ant/uiux_tree_cursor_test.go` 顶层 `TestUIUXTreeCursor`
  （非 TestUIUXMotion*，motion 顶层仍40、token22）**423 行、5 顶层子测
  +4 嵌套（theme_density_matrix 4）**：
  - expanded_branch_leaf_and_click：七个节点（项目 branch d0→文档 leaf d1、
    源码 branch d1→main.go branch d2→go.mod branch d3→go.sum leaf d4，
    叶根 leaf d0），初始选中源码；对每节点 row 中心线逐像素扫描 pointer
    spans：branch 恰为 [switcher]+[title wrapper] 两段、leaf 恰为 title
    一段，起止按 depth/unit 计算；锁 row 高=7*unit、title 高=6*unit 及
    上下外1px、switcher 水平宽 6*unit 与垂直 pointer span 3*unit（锁现状
    24×12，non-stretch）、leaf switcher 占位、switcher后 gap、depth>0
    缩进、row右缘空白。title pointer 右缘取实测（不锁宽度/内边距）。
    再验 pressed 时 title/switcher 仍 pointer、CancelPress 不改 sel/回调；
    点项目 title 折叠并选 root 回调计数1；点项目 switcher 再展开并回调2；
    点文档 title 选 doc（计数3），选中/未选中行 pointer 均正确。
  - collapsed_default：完全无 options（selected 内部本地/无 OnSelect）；
    初始只根/叶可见、子隐藏，pointer spans 仍对；点 project switcher
    展开后文档/源码可见且 pointer 正确（覆盖默认折叠路径与零配置）。
  - all_expanded_controlled：TreeAllExpanded(&open=false) + TreeSelected/
    TreeOnSelect；点项目 title 只选中不展开，open保持false；open=true
    后释放子树并验到 depth4 pointer；受控展开点 switcher 仍 open=true/
    选中回调；open=false 再次隐藏并验 root pointer。
  - empty_label_and_key：三叶节点 {Label:"",Key:""}、{Label:"keyless",
    Key:""}、{Label:"",Key:"explicit-key"}；按 AccessAll 的 3 个 RoleButton
    行逐行扫中心线，各只有 title 一段、起点 b.X+7*unit，switcher占位与
    右侧空白 default；点 title 依次 selects=1/2/3，锁空 Label/空 Key 及
    两混合回退组合的 pointer。
  - theme_density_matrix：Light/Dark×standard/Compact 四例（单位由
    c.Theme().Space(1) 取，不同间距下 title/switcher/缩进 spans 重新计算），
    每例选中源码并扫七个节点（含 depth4）pointer spans 与空白 default。
- **旧 HEAD 与独立审查**：旧 HEAD `bd644e85` + 423行终稿 **5顶层全 FAIL**，
  首败 `:193` expanded_branch_leaf_and_click、`:265` collapsed_default、
  `:292` all_expanded_controlled、`:378` empty_label_and_key、`:413`
  theme_density_matrix（4嵌套同 :413）。当前5顶层+4嵌套 PASS，
  `-count=3` 10.295s/`-count=20` 64.587s；既有 Tree 测试
  (`TestTreeSelectLeaf/TestTreeAllExpanded/TestTreeSelectChoose/
  TestTreeSelectBranchExpandsWithoutSelecting/TestTreeSelectTriggerTogglesPanel`)
  PASS。Lead 40 overlay：**37个断言抓**：no-pointer/switcher-only/title-only
  `:193`，cursor Default/NotAllowed/Text `:193`，title-text-only `:193`、
  switcher-icon-only `:193`，row整行 pointer `:193`，visible leaf switcher
  pointer `:194`；selected/unselected/branch/leaf/depth0/light/standard/
  defaultExpand/onSelect/controlled 对 switcher 与 title 的门控均抓，
  open-state switcher-only `:231`，row高=32 `:193`、switcher垂直高 half/full
  `:193`、title-only-depthlt3/switcher-only-depthlt3 `:197`、空Label/Key
  门控与两混合组合 `:373/:378`、title padding zero `:378`。余 **3 存活**：
  tree-leaf-switcher-pointer（零高度 leaf 占位加 Cursor 无观测效果，等价）、
  title padding Space(3)（+4px）与 title FillWidth：cursor 测试不锁宽度，
  实际未改；B 独立实跑树形 golden 抓 padding（extra-01/04 四组合），全量
  TestControlScreenshots 抓 FillWidth（extra-25 四组合）。A 独立初审的
  switcher 高、row 高与 B 的 depth/空值/padding-zero P3 已由 423 行补测
  关闭；旧点击语义/a11y/命中不完整只在本文登记。A/B 初审均 **P1/P2=0**，
  对最终 423 版复核后均 **P1/P2=0 终签**（A 独立复核 row 高/switcher高/
  padding zero 三处关闭；B 独立复跑三混合空值节点与目标 PASS）。
- **最终验证**：tree `F5FC6956...FBCA`、test `F5C74E0F...0165`（423行、
  5顶层+4嵌套）；全量 `go test -count=1 ./...` 全绿（ant82.804s/
  samples53.840s/docs/tutorial32.723s/tools/docsite16.060s/gallery9.439s/
  internal0.643s）；gofmt/vet/lint0/internal-check/diff-check 过，
  motion40/token22/golden1416 不变，v2 clean@9dbf0bc2；回填后
  docs/tutorial 15.777s、tools/docsite 8.612s PASS。

### Round 41（2027-01-02）：TableSelection checkbox cursor

- **背景**：antd 6.7.2 `checkbox/style/index.js:29-33` 的 checkbox
  wrapper、:47-52 的 checkbox 方块、:88-96 的 input 均 `cursor:pointer`；
  :179-190 disabled wrapper/checkbox 为 `not-allowed`。antd
  `table/style` 的 cursor 只有 `sorter.js:13`、`filter.js:53`、
  `selection.js:61`（selection-extra 自定义触发）与 `virtual.js:17`
  （滚动条），rowSelection 的 tr 本身不设 pointer。`table/hooks/
  useSelection.js:393-404` 在 `flattedData.length===0`（空表）把表头
  全选 Checkbox 设 `disabled`，按 `checkbox/style/index.js:179-190`
  该 wrapper/checkbox/input 为 not-allowed。v1 `ant/table.go` 的
  TableSelection/TableSelectionOf 自绘 `checkboxFace`（不是 Checkbox
  控件），表头全选 `hc` 与行首复选框 `cb` 挂在 `ui.ButtonBase` 上，
  改前 cursor 全 default(0)。本轮给非空表头/行首的 16×16 checkbox 面
  设 `Cursor(ui.CursorPointer)`；命中区不完整（antd 无文字 Checkbox
  wrapper 因 :29-40 的 `::after` NBSP 行高实测标准主题 16×22、span/input
  16×16 居中，面上下各3px也 pointer；v1 仍仅面 pointer、上下各3px
  default，为保几何不改 wrapper，不称 wrapper 区域对齐）。空表表头全选
  面设 `Cursor(ui.CursorNotAllowed)`（v1 点击仍无数据可选、
  不改变任何选择）。面中心 pointer 盖过父 ButtonBase 的 clickable，
  选择列空白（8*unit 区内）、行数据格、整行右缘仍 default。未改选择
  逻辑/TableOnSort、TableRender、Role/焦点/Checked、几何/颜色/动画/
  API/token/golden/v2。
- **边界**：TableSelection 无调用方 Disabled API；仅空表自动禁用表头
  全选（antd useSelection disabled→checkbox not-allowed），行首 checkbox
  无禁用 API，不声称通用 disabled 对齐。既有 a11y 缺口未改（选择
  checkbox Access 仍 RoleButton/Checked=false、Disabled=false/
  Focusable=true，空表 cursor NotAllowed 也未把 Access disabled 化；
  行首 checkbox 不单独暴露 Access，整行 RoleButton 的朗读名合并
  「全选」+行首单元格文字）；
  整行 ButtonBase 点击选择、页内全选所有数据行等 v1 旧语义未改。antd
  selection-extra 自定义触发 v1 无 API，不声称覆盖。面外仍可点击
  （父 ButtonBase 32×ControlHeight 命中区更大，但 cursor 只在 16×16
  面），不称选中态/Access 已对齐。命中区：antd 6.7.2 无文字 Checkbox
  wrapper 仍有 `checkbox/style/index.js:29-40` 的 `::after` NBSP 行高；
  `dist/antd.css` + headless Chrome 实测标准主题 wrapper 16×22（span/
  input 16×16 居中，面上下各3px也 pointer）；v1 只把 16×16 面设
  pointer，上下各3px default，为保几何不扩 wrapper/透明命中层，明确
  登记命中区不完整（compact 也不声称 antd wrapper 高度对齐）。MyGo 在
  pressed 期间 rehover 冻结
  hover 链（v0.11.1 `ui/input.go:324-328`），按住拖到面外可能仍显示
  按下时的 pointer，释放/CancelPress 后回 default；这是 v1 引擎边界，
  静止/hover 移动时面外 default 的断言不含按住拖动状态。
- **实现**：`ant/table.go` 两处 checkboxFace：表头 all-select 面非空
  `Cursor(ui.CursorPointer)`、`len(rows)==0` 时 `Cursor(ui.CursorNotAllowed)`
  （约305-317，含注释）；行首 selected checkbox 面 `Cursor(ui.CursorPointer)`
  （约518-521）。选择列宽度、行高、控件几何、颜色/勾动画未改；
  controls golden 1416 不变。
- **回归**：新增 `ant/uiux_table_selection_cursor_test.go` 顶层
  `TestUIUXTableSelectionCursor`（非 TestUIUXMotion*）**581 行、6 顶层
  子测 + 10 嵌套（size×bordered 6 + theme×density 4）**。公共 helper
  从表头全选 Access（8*unit×4*unit）与全宽数据行 RoleButton 定位；对
  每表头/行扫选择列中心线，从面中心向左右逐像素找 pointer 边界，断言
  只有中心 4*unit×4*unit checkbox 面（16×16；compact 12×12），并在
  面中心竖扫：恰为连续 4*unit 高、中心对齐行中心（≤0.75px）；面外
  左/右余白、选择列 8*unit 区右端、行右缘及每行至少一个数据文字中心
  均 default。这是锁 v1 当前 16×16/12×12 面，不把 exact face 当 antd
  wrapper（antd 16×22 的上下 overhang 在 v1 是已登记 default 边界）。
  `checkFace` 的期望 cursor 显式传参（常规 Pointer、空表表头 NotAllowed）。
  每行验证一段独立 pointer，不依赖全表像素扫描。
  - int_selection_states_and_click：TableSelection(&chosen) 初始选中
    第2行（半选），Sortable「编号」/非排序「名称」+3行；初始 header/3行
    面 pointer、数据文字 default。pressed 表头/行首 checkbox cursor 仍
    pointer、CancelPress 不改 chosen（len1）不触发表头排序（sorts0）。
    点半选表头→全选3行（全选/选中/半选/未选状态均 pointer）；点第1行
    checkbox 只移除该行（{1,2}，不被整行 replace 覆盖）；点丙数据文字
    中心（default）→整行只选2；再点表头→全选3，再点表头（全选）→清空0；
    从空点第1行 checkbox→{0}。末尾可排序表头仍 pointer、非排序 default，
    期间 sorts 仍0。
  - table_of_key_selection：TableOf+TableSelectionOf（选中 r2）+
    TableRender 用 Value.label；表头/3行 checkbox 面 pointer、数据文字
    default；点首行 checkbox 加选 r1（{r1,r2}），点丙数据格后 Key 选择
    只余 r3；再点表头→全选 r1,r2,r3，再点→清空 none，均验表头 face
    pointer（补 key×{all,none}，不只 half）。
  - empty_and_pagination：空表在 Light/Dark×standard/Compact 四主题
    （unit 4/3）各渲染表头全选 8*unit×4*unit，其 checkbox 面均
    **not-allowed**、面外 default、无数据行；点全选后 chosen 仍0 且面中心
    仍 not-allowed（v1 点击无数据可选）；空 TableOf+TableSelectionOf 也验
    face NotAllowed/点击无变化（补空表主题与空 key×TableOf）。TablePageSize(2)
    +TableCurrent 的5行表在第1/2页各2个可见行 checkbox 都 pointer、数据
    文字 default；第2页点首行 checkbox → chosen 为 {0,2}（第1页已选的0
    保留），回第1页选中集不变；页1点半选表头→全5行，此时 checkFace 表头
    pointer（补分页×all），再点→清空0，checkFace 表头仍 pointer。
  - size_bordered_render_matrix（嵌套6）：Small/Middle/Large×plain/
    bordered，TableRender 自定义文本；每例选中第2行，验 header+2行
    面几何/pointer、Sortable表头 pointer/非排序 default、2行数据文字
    default；点首行 checkbox→{0,1}，点后两行 checkbox 仍 pointer 并验
    全选后 header face pointer（补 bordered/render/size×all）；再点表头
    清空→0（none），验 header face pointer 与两行 checkbox 面中心
    pointer（补 bordered/render/size×none）。
  - extra_options_selection：3行选择表同时传合法 Options
    TableOnPageChange+TableVirtualHeightDIP(120)+TableSummary（「合计」）+
    TableEmpty（「自定义空态」）；验初始 header+3行 pointer、数据格
    default、Sortable/非排序表头不变；点表头→全选3行（pageEvents 仍0），
    验全选后 header face pointer（补这组有效 Options 组合）。
  - theme_density_matrix（嵌套4）：Light/Dark×standard/Compact，unit
    由 c.Theme().Space(1) 取（4/3），每例选中第2行并验 header+2行
    checkbox 面 16×16/12×12 pointer 与空白 default、排序/非排序表头；
    再点表头→all2 验表头 pointer，再点→none0 验表头 pointer（补主题
    ×all/none）。
- **旧 HEAD 与独立审查**：旧 HEAD `81f7a370` + 581行终稿 **6顶层全
  FAIL**（14条断言失败）：首败 `:215` int_selection_states_and_click、
  `:312` table_of_key_selection、`:368` empty_and_pagination、`:481`
  size_bordered_render_matrix、`:526` extra_options_selection、`:563`
  theme_density_matrix。current 6顶层+10嵌套 PASS；`-count=3` 24.880s、
  `-count=20` 171.375s；既有 10 个 Table 测试
  （TestTableRenderPagination/TestTablePageSizeAlonePaginates/
  TestTableOfKeySelection/TestTableRendersHeadersAndCells/TestTableSortByHeader/
  TestTableNumericSort/TestTableSelection/TestTableFollowsThemeAndDensity/
  TestTableComparatorSort/TestUIUXTableSorterCursor）PASS。
- **mutation**：最终 54 overlay **51 个断言抓、3 个存活**。抓到的含
  no-header/no-row/no-pointer 与 cursor Default/NotAllowed/Text `:215`；
  cursor 移到整个 hc/cb ButtonBase（水平 span 21..52 vs 面 29..44）
  `:215`；整行 pointer（行右缘 cursor=1）`:215`；header 仅 all/mixed/
  none/some `:215/:249/:278`；render/非render `:215/:312`；Light/Dark/
  standard `:563`；Small/Middle/Large `:215/:481`；bordered/unbordered
  `:215/:481`；int/key 互斥 `:215/:312`；仅分页/仅首行 `:413/:215`；
  仅空表 pointer、空表 Default、空表无 cursor、空表条件 :368；空表仅
  标准主题/空表仅 int `:368/:389`；key all/none `:335/:342`；paged all/
  none `:434/:441`；sized all/none `:490`；theme all/none `:570`；
  extra options `:526`。3 存活：`header-hover-only` / `row-hover-only`
  （`hc.Hovered()`/`cb.Hovered()` 包住 Cursor；A 扩展行为 probe 含 pressed
  拖动/CancelPress 与候选 0 行差异，观察等价，pressed 探针仍 pointer）与
  `header-only-rowsnonempty`（新基线 pointer 分支只在 len(rows)!=0 到达，
  条件恒真，等价）。A 独立找到的 9 个非等价交叉覆盖 P3 分两轮全部补测
  关闭：4 个（key all/none、paged none、none×bordered/render/size、
  extra options）→526，5 个（theme all/none、paged all、sized all、
  空表四主题、空 TableOf key）→581；A 另独立复核多轮 P1=0、空表 P2
  已修、wrapper 16×22 明示登记后接受为边界，代码/测试签收。
- **最终验证**：table `C5313512...35D5`、test `74F3713F...74D8`
  （581行、6顶层+10嵌套）；全量 `go test -count=1 ./...` 全绿
  （ant117.856s/samples62.502s/docs/tutorial44.170s/tools/docsite38.861s/
  gallery8.809s/internal1.932s）；gofmt/vet/lint0/internal-check/
  diff-check 过，motion40/token22/golden1416 不变，v2 clean@9dbf0bc2；
  回填后 docs/tutorial 21.980s、tools/docsite 9.102s PASS。

### Round 42（2027-01-02）：Upload drag-zone / picture-card / 列表移除 cursor

- **背景**：antd 6.7.2 `upload/style/dragger.js:17` 的整个拖放区
  `.ant-upload-drag` pointer；`upload/style/picture.js:94-103` 的
  picture-card 上传「+」选择格 `.ant-upload-select` pointer；
  `picture.js:171-180` 的 picture-card 悬停动作图标（eye/download/
  delete）pointer；`UploadList/index.js:103-126` 的列表项删除动作经
  `actionIconRender` 渲染为 `Button(type=text)`，antd Button 启用时
  pointer。v1 `ant/upload.go` 的拖放区、图片「+」格、图片已有格、文本
  列表删除按钮都是自绘 `ui.ButtonBase`（不自动设 cursor），图片卡悬停
  「点击移除」文字也未设 cursor，改前全 default(0)。本轮只在这四处补
  cursor；不改上传/移除/对话框行为、几何/颜色/动画/API/token/golden/v2。
- **边界**：Upload 无 Disabled API，故不涉 antd `upload/style/index.js:
  29-32` 的 disabled not-allowed。antd `.ant-upload-list-item` 容器自身
  无 cursor 规则，但 UploadList/ListItem.js:81-88/133-146 在有 url/
  thumbUrl 时把缩略图/文件名渲染为 `<a href>`（picture.js:191-197 缩略图
  满格），全局 reset `a { cursor:pointer }` 使其 pointer；v1 UploadFile
  无 url/preview 链接（该链接 cursor 为已登记边界），v1 只把悬停出现的
  「点击移除」Text 设 pointer，已有图片卡整格/文本文件名仍 default 并
  保留点击移除旧语义；v1 Upload 无 antd 的 eye/download 动作/状态图标，
  paint/缩略图焦点等未改。列表移除按钮在行悬停时由透明禁用变为启用并
  pointer（v1 Disabled(!row.Hovered()) 隐藏/禁用状态未改，antd 动作
  Button 的禁用/焦点状态未逐一对齐）。未改 Access/a11y（拖放区
  RoleButton/Focusable、移除按钮在行未悬停时 Disabled=true/Focusable=false、
  悬停后 false/true、图片格整格 RoleButton 等旧状态）。
- **实现**：`ant/upload.go` 四处：picture-card 悬停
  `ui.Text(...UploadRemove...).SingleLine().Cursor(ui.CursorPointer)`
  （约109-110）；picture-card `add.Cursor(ui.CursorPointer)`（约126-128）；
  `zone.Cursor(ui.CursorPointer)`（约152-154）；文件列表
  `x.Cursor(ui.CursorPointer)`（约204-207）。其它行未改；controls
  golden 1416 不变。
- **回归**：新增 `ant/uiux_upload_cursor_test.go` 顶层
  `TestUIUXUploadCursor`（非 TestUIUXMotion*）**420 行、4 顶层子测 +
  4 嵌套（theme_density_matrix 4）**：
  - text_list_zone_and_remove：两个文件；拖放区 Access 整块（560×127）
    四角内点+中心均 pointer，文件名 default、拖放区下1px gap default；
    pressed 拖放区仍 pointer、CancelPress 不打开对话框不改文件；点击
    打开一次对话框（opens=1，files/changes 不变）；移除按钮 20×20 整块
    四角+中心 pointer，第二行移除按钮初始也 pointer；pressed 移除按钮
    CancelPress 不删；点首行只删首文件并 changes=1、其 Access 消失；
    第二行移除按钮仍 pointer，点击后清空 changes=2；空列表拖放区仍
    pointer；opens 仍1（移除不触对话框）；`DragFiles(拖放区中心)` 返回
    true 后 cursor 仍 pointer，`DragFilesOut` 后仍 pointer，opens/
    changes/files 不变（antd drag-hover 仅改描边）。
  - picture_card_add_and_remove：主例同时传 UploadPictureCard+
    UploadMultiple+UploadAcceptHint(图片或 PDF)+UploadExtensions(png,jpg)+
    UploadMaxCount(5)+自定义 UploadHint+OpenDialog+OnChange；两张图片卡+
    「+」格；「+」格 104×104 四角+中心 pointer，Press 中心仍 pointer、
    CancelPress 不改 opens/changes/files（0/0/2），再点击 opens=1/files
    不变；已有图片格本体四角+中心 default（antd item 容器无 cursor；
    v1 UploadFile 无 url 链接）；移入格中心出现「点击移除」Text，
    文字中心/左右内点 pointer，格左空白 default；第二张卡初始悬停
    动作文字也 pointer；pressed 动作文字 pointer、CancelPress 不删；
    点动作文字只删首图 changes=1；剩余图片格本体仍 default、第二张的
    动作文字 pointer（删后只剩单卡仍覆盖）；点剩余格中心（default）
    旧语义仍可删除 changes=2；图片清空后上传「+」格仍 pointer；opens
    仍1。
  - options_and_empty：同时传 UploadHint(自定义)/UploadAcceptHint(仅文本)/
    UploadMultiple/UploadExtensions(txt)/UploadMaxCount(2)/
    UploadOpenDialog(返回 C:\tmp\甲.txt)/UploadOnChange；自定义提示拖放区
    整块 pointer，点击 opens=1 changes=1 files=[甲.txt]；移除按钮整块
    pointer，点击清空 changes=2、Access 消失，拖放区仍 pointer。
  - theme_density_matrix（嵌套4）：Light/Dark×standard/Compact，每例同时
    放文本列表（1 文件）与图片卡（1 文件）；文本拖放区/移除按钮、图片
    上传格逐块 `checkRect` 四角+中心 pointer，图片已有格本体整块 default，
    悬停「点击移除」文字 pointer；再把 textFiles/picFiles 清空后 Frame，
    空态拖放区/图片上传格仍整块 pointer，旧 移除 文件/pic Access 消失
    （覆盖四主题密度全块与清空，不只中心）。
- **旧 HEAD 与独立审查**：旧 HEAD `696d7e78` + 420行终稿 **4顶层全
  FAIL**（7条断言失败）：首败 `:76` text_list_zone_and_remove、`:199`
  picture_card_add_and_remove、`:323` options_and_empty、`:376`
  theme_density_matrix。current 4顶层+4嵌套 PASS；`-count=3` 0.864s、
  `-count=20` 3.607s；既有 5 个相关测试（TestUploadExtensions/
  TestUploadOpenDialog/TestUploadRender/TestImagePreviewToolbar/
  TestImageAndColorPickerRender）PASS。Lead 70 overlay：**65 抓 / 5
  存活**（原54 + B 的 13 个 add-only 选项负向门控 + A 的 zone drag-over/
  add pressed 2 个状态 + B 的 compact-inner 子块 pointer）。抓到的含
  no-pointer-all、单面/全类型 Default/NotAllowed/Text、only-hover/x/
  add/zone、files 空/非空、Light/Dark/standard、picture/nonpicture、
  picker/onChange/multiple/accept/custom-options 全局门控、add-only
  的 multiple/accept/exts/maxCount/默认 hint/picker/onChange 正负门控、
  host/row/cell 整块 pointer、zone body-only、add icon-only、x icon-
  only、hover/x 首/次项、add 文件空/非空、zone maxCount、x/hover
  onChange/picker、zone FileDragOver default、add Pressed default、
  compact-inner 等（例如 `:76/:81/:108/:128/:133/:167/:199/
  :203/:222/:230/:244/:286/:323/:376/:381/:386/:396` 等）。5 存活均为等价：
  `upload-zone-hovered-only`/`upload-add-hovered-only`/
  `upload-x-hovered-only`/`upload-hover-hovered-only`（hover 条件包住
  Cursor，光标只在指针位于该区域时可观测）与 `upload-add-picture-option`
  （add 仅在 cfg.picture 分支存在，条件恒真）。B 对不可变 420 快照重放
  原54 overlay 仍49抓/5存活，并独立复验 compact-inner 被抓；A 最终
  P1=0/P2=0，指出 antd 有 url/thumbUrl 时 ListItem 缩略图/文件名为
  `<a href>` pointer（全局 reset）的文档措辞已并入边界；B 确认 420
  快照无未关闭实现/测试 P1/P2/P3。空表/选项/状态补测后行号/字节见最终
  验证。
- **最终验证**：upload `72E78BCD...A8B7`、test `200DDDF2...09D92`
  （420行、4顶层+4嵌套）。全量 `go test -count=1 ./...` 全绿
  （ant153.599s/samples79.088s/docs/tutorial90.759s/tools/docsite25.416s/
  gallery6.836s/internal0.829s）；gofmt/vet/lint0/internal-check/
  diff-check 过，motion40/token22/golden1416 不变，v2 clean@9dbf0bc2；
  回填后 docs/tutorial 20.781s、tools/docsite 11.389s PASS。

### Round 43（2027-01-02）：Image preview cursor

- **antd 6.7.2 依据**：`image/style/index.js:18-29` 的 `.ant-image-cover`
  覆盖图片整块（absolute inset:0，含悬停/焦点显隐的 opacity 过渡）且
  `cursor:pointer`，是预览触发层；`:191-210` 的 `singleBtn` 设
  `cursor:pointer`，`:258-263` 的 `.ant-image-preview-close` 复用
  `singleBtn`；`:299-324` 的 `.ant-image-preview-actions` 容器只设布局/
  底色（无 cursor），其 `:306-323` 的 `&-action`（antd 默认缩放/翻转/
  旋转等）`cursor:pointer`，`:319-322` 的 `&-disabled` 为 `not-allowed`；
  v1 既有的 1:1 重置是本地扩展动作，复用同一 actions-action pointer
  语义（Ant Design 6.7.2 的 rc-image 1.10.0 Footer.js:117-152 默认
  actions 无 reset，onReset 仅经 actionsRender 扩展提供）。v1
  `ant/media.go` 的 Image 预览触发 `box`、右上关闭 `closeBtn`、工具条
  `tool` 闭包（缩小/放大/旋转）与 `reset`（1:1）都是自绘 `ui.ButtonBase`
  （不自动设 cursor），改前全 default(0)。本轮只在四处补
  `Cursor(ui.CursorPointer)`；不改打开/缩放/旋转/重置/关闭行为、几何/
  颜色/动画/API/token/golden/v2。
- **边界**：v1 的 Image 预览只支持单图，没有 antd 的 preview switch
  prev/next（`:265-274` 的 switch-disabled not-allowed 不适用）；没有
  movable 拖拽/缩放画布，故预览图本体仍 default（antd `:251-256` 的
  grab/grabbing 不声称对齐），也没有 progress。v1 工具按钮没有 Disabled
  状态（缩放越界静默钳制 0.25..4），故不声称 antd `:319-322` 的
  actions-action-disabled not-allowed 已对齐；`:315-317` 的动作 hover
  颜色与 `:200/:313` 的 transition 属旧动画/颜色范围，未改。预览
  mask/backdrop 无 cursor 规则，保持 default。既有 Access/a11y 未改
  （打开后关闭/缩小/放大/旋转/重置为 RoleButton/Focusable/Disabled=false；
  非按钮节点只有预览 Dialog 面板 RoleDialog、name 空、Focusable=false，
  几何与居中预览图一致；实际预览 ui.Image 无 Label，按 MyGo access.go:
  617-618 不进 Access 树，无 RoleImage/switch/aria 等）。
- **实现**：`ant/media.go` 四处（约行）：`box.Cursor(ui.CursorPointer)`
  （50，预览触发层）；`closeBtn.Cursor(ui.CursorPointer)`（82，关闭）；
  工具闭包 `btn.Cursor(ui.CursorPointer)`（113，缩小/放大/旋转三按钮）；
  `reset.Cursor(ui.CursorPointer)`（139，v1 既有 1:1 扩展重置，复用
  actions-action pointer 语义）。diff +12（四处各 1 行代码 + 3 行注释）。
  controls golden 1416 不变。
- **回归**：新增顶层 `TestUIUXImagePreviewCursor`
  （`ant/uiux_image_preview_cursor_test.go`；非 TestUIUXMotion*）**288 行、
  4 顶层子测 + 4 嵌套（theme_density_matrix 4）**：
  - trigger_and_preview_controls（Light standard，padding 20，
    ImageWidth(16) 即 64×64）：触发层「放大预览」Access 整块四角内点+
    中心 pointer，左外 1px 与外 padding default；Press 中心仍 pointer、
     CancelPress 不打开；点击打开预览。打开后「关闭」与「缩小/放大/旋转/
    重置」五个按钮逐块 checkRect pointer；backdrop(300,300) default；
    预览 Dialog 面板（RoleDialog、name 空、Focusable=false，五按钮之外
    唯一 Access 节点）整块 default；工具条按钮间 gap 与左内余白 default。
    四个工具逐个 Press 仍 pointer、CancelPress 不关；
    再依次点击放大/缩小/旋转/重置，每次后预览仍开、五个按钮重新逐块
    pointer（覆盖 zoom/rotate 变更态与 reset 非默认态）。关闭按钮 Press
    pointer、CancelPress 不关；点击关闭后预览消失、触发层整块 pointer；
    再次打开并关闭验证重复路径。
  - preview_disabled：ImagePreview(false) 无「放大预览」/「关闭」，
    图片中心(52,52)与角(21,21) default。
  - default_options_preview：`ant.Image(c, src)` 不传任何 option（默认
    width=0 原图 64px、默认 preview=true、maxWidth=200）时触发层整块
    pointer，触发层右外 8px、远端 x=600 与外 padding(10,10) default；
    点击打开后五个按钮逐块 pointer，backdrop(300,300) 与 RoleDialog 预览
    面板整块 default，工具条 gap/左内余白 default。
  - theme_density_matrix（嵌套 Light/Dark×standard/Compact）：每例
    ImageWidth(16)+ImageMaxWidth(150)+ImagePreview(true)，触发层整块
    pointer → 打开后五个按钮逐块 pointer、backdrop(20,300) default，
    RoleDialog 预览面板整块 default、工具条 gap/左内余白 default →
    点关闭后「关闭」消失、触发层中心 pointer。
- **旧 HEAD、计数与 mutation**：旧 HEAD `1441bb47` + 288 行终稿 **3 顶层
  FAIL / 1 顶层 PASS**（preview_disabled 合理通过），共 6 条断言失败，
  首败行 `:124`（trigger_and_preview_controls）、`:236`
  （default_options_preview）、`:271`（theme_density_matrix）。当前
  4 顶层+4 嵌套 PASS；`-count=3` 0.770s、`-count=20` 3.087s；既有
  TestImageAndColorPickerRender/TestIconImageSourcePreview/
  TestImagePreviewToolbar 三个相关测试 PASS（共 0.443s；墙钟为本机测量，
  缓存/负载会有波动）。50 个 Lead overlay（原 46 + 4 个 lowered-level
  门控/外溢）：**46 抓 / 4 等价存活**。抓到四处 missing/Default/
  NotAllowed/Text、only-box/btn/close/reset、no-pointer-all（`:124`）；
  各面 Pressed default（`:132/:156/:182`）、close-closed-only/icon-only/
  tool-icon-only（`:144`）、reset-text-only/zoomchanged-only（`:144`）、
  reset-zoom1-only/rotate0-only 与 tools 状态门控（`:174`）、
  tools-container pointer 与预览 Dialog 面板 pointer（`:148`）、
  backdrop-pointer（`:145`）、width-positive-only（`:236`）、
  width-zero-only/maxcustom-only/暗与紧凑-only（`:124`）、
  maxdefault-only/light-standard-only（`:271`）、open-only（`:124`）、
  closed-only（`:144`）；新增 4 个 lowered-level 同在 288 版本抓到：
  default width=0 时 btn+reset 仅 width>0（`:246`）、width=0 host 向
  触发层外/远端溢设（`:238`）、maxWidth=150 预览面板（`:276`）与工具
  容器（`:276`）。4 存活均为
  `image-box-hovered-only`/`image-btn-hovered-only`/
  `image-close-hovered-only`/`image-reset-hovered-only`，等价：hover 条件
  包住 Cursor，仅在指针位于该按钮上时可观测，按钮矩形内外采样仍全
  通过。A/B 两轮独立只读审查：首轮指出的 3 个测试缺口（default
  options 四工具、maxWidth=150 预览面板/gap、width=0 host 外溢）与
  2 个 P3 证据措辞（实际非按钮节点为 RoleDialog 而非 RoleImage；1:1
  reset 是 v1 本地扩展而非 antd 默认动作）均已补测/改述；288 版本
  复审 P1=0/P2=0/未关闭 P3=0。B 独立重放 50 overlay=46 抓/4 等价存活，
  A 独立复验旧 HEAD、角色与源码归属，均确认。
- **最终验证**：media `698462B6...AFD1`、test `3DE89B82...6484`
  （288行、4顶层+4嵌套）。全量 `go test -count=1 ./...` 全绿
  （ant102.656s/samples42.451s/docs/tutorial22.345s/tools/docsite13.378s/
  gallery6.832s/internal0.617s）；gofmt/vet/lint0（v2.15.0）/
  internal-check/diff-check 过，motion40/token22/golden1416 不变，
  v2 clean@9dbf0bc2；回填后 docs/tutorial 21.839s、tools/docsite
  11.425s PASS。

### Round 44（2027-01-02）：FloatButton / BackTop cursor

- **antd 6.7.2 依据**：`float-button/FloatButton.js:12` 引入 Button，
  `:93-111` 的 FloatButton 根实际渲染为 Button（size large，带
  float-btn 类）；根 cursor 继承 `button/style/index.js:33` 的
  `cursor:pointer`，禁用由 `button/style/variant.js:244-246` 的
  `&:disabled` / `.ant-btn-disabled` 覆盖为 `cursor:not-allowed`。
  `float-button/BackTop.js:84-90` 的 FloatButton.BackTop 复用
  FloatButton（旧 `back-top/style/index.js:21` 也设 pointer）。v1
  `ant/feedback_more.go` 的 `FloatButton` 用自绘 `ui.ButtonBase`（不
  自动设 cursor），`BackTop` 直接复用它（前置 `FloatIcon(Up)` /
  `FloatTooltip(loc().BackTop)` 后调用 FloatButton）；改前启用/禁用
  全 default(0)。本轮只按 `cfg.disabled` 补根按钮 cursor；不改大小/
  圆角/配色/阴影/按压/hover/点击/API/token/golden/v2。
- **实现**：`ant/feedback_more.go:455-459` 二选一：
  `if cfg.disabled { btn.Cursor(ui.CursorNotAllowed) } else
  { btn.Cursor(ui.CursorPointer) }`（cursor 在 456/458 行）；diff +9
  （5 行 if/else/括号代码 + 4 行注释）。controls golden 1416 不变。
- **边界**：v1 没有 loading/href/badge/FloatButtonGroup API，故不声称
  antd Button loading 的 `cursor:default`（`button/style/index.js:
  79-82`）或 group 已对齐。只有 FloatButton 根按钮本身 pointer/
  not-allowed；tooltip 包裹层/描述或图标内层不改，按钮外（未按住拖出
  时）、根间 gap、窗口空白仍 default，不把 cursor 设给容器。BackTop
  是 FloatButton
  的别名封装，只共享 cursor，不新增 antd BackTop 的 scrollTo/
  showProgress/visibilityHeight 行为或动效。既有 Access/a11y 未改：
  启用时 RoleButton/Focusable=true/Disabled=false，`FloatDisabled()`
  后 RoleButton/Focusable=false/Disabled=true；朗读名仍来自
  FloatTooltip 或 FloatDescription，都没有时为空。顺带核查相邻形态：
  antd `notification/style/notification.js:178-201` 的 close 无
  cursor 规则，@rc-component/notification `Notification.js:164-168` 是
  原生 button，antd reset 也无 button pointer 规则，故 v1 Notification
  close 保持 default，未改。
- **回归**：新增顶层 `TestUIUXFloatButtonCursor`
  （`ant/uiux_float_button_cursor_test.go`；非 TestUIUXMotion*）
  **565 行、8 顶层子测 + 4 嵌套（theme_density_matrix 4）**：
  - circle_tooltip_disabled_toggle（Light standard，FloatInline +
    FloatTooltip「帮助」）：启用 Access 40×40 整块四角内点+中心
    pointer，左/右外 2px default；Press 仍 pointer、CancelPress 后
    clicked=0 且仍 pointer，点击后 clicked=1；切换 FloatDisabled 后
    Disabled=true/Focusable=false、整块 not-allowed、左外 default、
    点击不触发（clicked 仍 1）；回启用后整块 pointer、点击变 2。
  - primary_and_square_description：一行 gap12 的 FloatPrimary circle
    tooltip「主操作」（40×40）与 square + FloatDescription「帮助」
    （无 tooltip，宽 40、高 >40）逐块 pointer，两按钮间 gap default；
    点击各触发一次；只禁用 primary 时其整块 not-allowed、square 仍
    pointer 可点且 click 不变；primary 回启用并只禁用无 tooltip 的
    square description 时 square 整块 not-allowed、primary 仍 pointer、
    disabled 点击不触发；square 回启用后 pointer 并点击成功（计数
    1/1，全程独立）。
  - fixed_placement：非 inline、默认 FloatOffset(6,12) 的 FloatButton
    （40×40，实测 bounds X=576,Y=392）整块 pointer，左外 2px 与
    (100,100) 空白 default，点击 1；FloatDisabled 后整块
    not-allowed、左外 default、点击不增；回启用整块 pointer，再改
    FloatOffset(1,2) 后 bounds 改变而整块仍 pointer、点击=2；该自定义
    位置下禁用仍整块 not-allowed、左外 default、点击不增；再改
    FloatOffset(0,0) 后 bounds 再变、启用整块 pointer、点击=3，零偏移
    禁用也整块 not-allowed、左外 default、点击不增。
  - plain_circle_without_tooltip：Padding20 + Row gap12；无 tooltip 且
    无 description 的 circle 无 Label；buttonRect 对 name=="" 不用
    通配 AccessByRole，而是在 AccessAll 中筛选 RoleButton 且 Name 显式
    为 ""，并统一断言 Access.Name==name。该整块 pointer、左外 default、
    点击=1；无 OnClick（nil 回调）的
    tooltip「无回调」circle 同样整块 pointer、两按钮间 gap default、
    点击不改变 clicked；该 nil 回调按钮禁用后整块 not-allowed、回启用
    中心 pointer。
  - backtop_alias：FloatInline BackTop 的 Access 名
    loc.BackTop「回到顶部」，启用整块四角+中心 pointer、左外 default、
    点击=1；加 FloatDisabled 后 Disabled=true/Focusable=false、整块
    not-allowed、点击保持 1；回启用整块 pointer。
  - initially_disabled：首帧就传 FloatDisabled 的 inline circle +
    tooltip「初始禁用」，无此前启用/悬停历史：Access Disabled=true/
    Focusable=false，整块 not-allowed、左外 2px default、点击不增、
    点击后仍整块 not-allowed。
  - field_combinations：四个字段组合按钮（启用/禁用/回启用及点击）：
    primary×square×description「主色方形」（无 tooltip）、square 无
    description + tooltip「无描述方形」、传入 FloatIcon(QuestionCircle)
    的按钮 + tooltip「自定义图标」、primary 无 tooltip/description（Access 名
    显式空）。启用四者逐块 pointer、逐点各 click=1；全禁四者整块
    not-allowed、点击不增；回启用四者中心 pointer。buttonRect 的
    Name=="" 筛选与统一 Name==name 断言亦覆盖 label fallback。
  - theme_density_matrix（嵌套 Light/Dark×standard/Compact）：每例
    Padding20 下同时放 square+description+tooltip「主题帮助」的
    FloatButton、FloatPrimary circle tooltip「主题主色」与 inline
    BackTop；启用三者逐块 checkRect pointer 且各点击一次；切换禁用后
    三者 Disabled=true/Focusable=false、逐块 checkRect not-allowed、
    点击不增；回启用后三者中心重新 pointer。
- **旧 HEAD、计数与 mutation**：旧 HEAD `0108da62` + 565 行终稿 **8 顶层
  FAIL / 0 PASS**（11 条断言失败行）：首败 `:101`（circle_tooltip_...）、
  `:182`（primary_and_square_description）、`:250`（fixed_placement）、
  `:341`（plain_circle_without_tooltip）、`:382`（backtop_alias）、
  `:416`（initially_disabled）、`:458`（field_combinations）、`:527`
  （theme_density_matrix×4）。当前 8 顶层+4 嵌套 PASS；本机 `-count=3`
  0.963s、`-count=20` 5.878s；既有
  TestNotificationAndFloatButton/TestNotificationTypeRenders 两测试
  PASS（共 1.575s）。49 个 Lead overlay：**46 抓 / 3 等价存活**。抓到
  all-default/all-pointer/all-notallowed/all-text/swap、enabled/
  disabled default/text、tooltip/no-tooltip、circle/square、default/
  primary、description/no-description、inline/fixed、hovered-not-
  pressed/pressed-only、未设 OnClick 门控（`:344/:360`）、默认
  FloatOffset 门控（`:279/:288`）、target-host、no-pointer-all，以及
  7 个组合/空名门控：自定义 FloatIcon（`:458`）、primary×square×
  description（`:458`）、square 无 description（`:458`）、primary+
  description（`:458`）、primary 空名（`:458`）、非正偏移
  FloatOffset(0,0)（`:303`）、label fallback（`:340`）等（首败示例
  `:101/:109/:129/:182/:183/:196/:213/:250/:261/:279/:288/:303/:340/
  :344/:360/:458`）。3 存活均为等价：`float-enabled-hovered-only`、
  `float-enabled-hovered-or-pressed`、`float-disabled-hovered-only`
  ——enabled hovered-only/or-pressed 在中心 Press 后拖出时仍 pointer
  （MyGo v0.11.1 input.go:1862-1890 的 Hovered 对按住自身的元素冻结、
  pressed.cursor 维持 pressed pointer，原实现基线同 pointer），未按住
  时按钮外才是 default；disabled-hovered-only 的 Hovered 在
  `btn.Disabled(cfg.disabled)` 之前求值，新 ButtonBase 默认指针仍在
  命中区为真，`initially_disabled` 首帧禁用路径亦通过；矩形内外采样
  均通过。A/B 两轮独立只读审查：A 的 2 个 P3 措辞（按住拖出的
  hovered-only 等价理由、Notification 来源 @rc-component/notification）
  与 B 的 P3（AccessByRole("") 是通配、未断言空名）及 7 个组合字段/
  非正偏移的非等价存活，均已改述或补测关闭（field_combinations、matrix
  的 FloatPrimary 含 dark、FloatOffset(0,0)、AccessAll Name==""）；
  新增 7 overlay 后共 49=46 抓/3 等价存活。A/B 两轮独立只读审查均签收
  P1=0/P2=0/未关闭 P3=0；最终哈希复核完成。
- **最终验证**：feedback `9556E4C9...19C2`、test `65397CBE...7E60`
  （565行、8顶层+4嵌套）。全量 `go test -count=1 ./...` 全绿
  （ant137.069s/samples78.520s/docs/tutorial65.491s/tools/docsite44.704s/
  gallery9.152s/internal1.543s）；gofmt/vet/lint0（v2.15.0）/
  internal-check/diff-check 过，motion40/token22/golden1416 不变，
  v2 clean@9dbf0bc2；回填后 docs/tutorial 12.710s、tools/docsite
  6.411s PASS。

### Round 45（2027-01-02）：Typography copy action cursor

- **antd 6.7.2 依据**：`typography/style/index.js:52-63` 把
  `.ant-typography-expand/-collapse/-edit/-copy` 统一套
  `operationUnit(token)`（根 `es/style/index.js:145-170`，`:151`
  `cursor:pointer`）；`typography/Base/CopyBtn.js:35-45` 是原生
  `<button type=button>`（class `ant-typography-copy`，复制成功切
  `-copy-success`）；`typography/Base/index.js:310-325` 的 renderCopy
  只看 enableCopy、不因 Typography disabled 隐藏，disabled link 的
  `typography/style/mixins.js:49-64` 也特意让 actions pointer 保持互动。v1
  `ant/typography.go` 的 withCopyAction 自绘 `ui.ButtonBase`（复制
  与「复制成功」态中心/四角改前全 default(0)）；本轮只在该按钮链上
  加 `btn.Cursor(ui.CursorPointer)`（`typography.go:263`）；diff +5
  （1 行 Cursor + 4 行注释）。不改复制/成功/3 秒复位、复制内容、
  颜色/悬停、字号/省略/标记/布局/几何/动画/API/token/golden/v2。
- **边界**：v1 的 Typography 公开入口是 `Paragraph`（同时承担 antd
  Paragraph/Text 的共用文本属性）与 `Title`，没有 antd Typography 的
  editable、expandable（省略展开）或 link 变体／相关 pointer，故不
  声称这些 action 已对齐。`TextDisabled()` 的文本元素既有 cursor
  保持 default：antd `typography/style/index.js:32-35` 的
  `.ant-typography-disabled { cursor:not-allowed }` 是已登记旧边界，
  本轮不声称对齐（测试显式保留该文本 default，仅断言其 copy 按钮
  pointer）。复制按钮没有 Disabled API，既有 Access/a11y 未改：
  copy 按钮 RoleButton/Focusable=true/Disabled=false、朗读名
  「复制」，成功态「复制成功」；文本 RoleText/Focusable=false/
  Disabled=false。未改 antd operationUnit 的 link 色/装饰/过渡等
  其它属性，只补 cursor。
- **回归**：新增顶层 `TestUIUXTypographyCopyCursor`
  （`ant/uiux_typography_copy_cursor_test.go`；非 TestUIUXMotion*）
  **381 行、8 顶层子测 + 4 嵌套（theme_density_matrix 4）**。以下
  「整块 checkRect」是 13 点：中心、四角内缩 1px、四角贴边内 0.5px
  与四边中点贴边内 0.5px（避免只测到 16×16 按钮内 14×14 图标）：
  - paragraph_copy_and_success（Light standard，Padding20 +
    Paragraph「订单号 202411260001」+ TextCopyable）：文本 RoleText
    整块四角+中心 default；「复制」RoleButton/Focusable/Disabled=false
    16×16 整块 pointer，左间隙/右外/上外/下外 2px default；Press
    中心仍 pointer，CancelPress 后 clipboard 仍 sentinel、按钮未变
    成功且仍 pointer；点击后 clipboard=文案、「复制」消失、
    「复制成功」角色/16×16 整块 pointer、左间隙 default；Advance(4s)
    后成功态复位回「复制」且整块 pointer。
  - custom_copy_content：Paragraph「订单号」+ TextCopyContent
    「202411260001」：文本 default、按钮 pointer；点击剪贴板为自定义
    内容、成功态按钮整块 pointer。
  - empty_copyable_text：Paragraph("", TextCopyable) 仍有「复制」
    按钮（用按钮 Access 名找到，不依赖文本 Access），按钮整块
    pointer、左间隙 default；点击把 sentinel 清为空串、成功态按钮
    整块 pointer。
  - empty_source_custom_copy_content：Paragraph("", TextCopyable,
    TextCopyContent「显式内容」) 的 copy 按钮整块 pointer；点击后
    sentinel 变「显式内容」、成功态按钮整块 pointer。
  - title_copy：Title H4「发布说明」文本 default，复制按钮 pointer、
    左间隙 default、点击 clipboard=标题、成功态整块 pointer。
  - disabled_text_still_copyable：Paragraph「禁用文字仍可复制」+
    TextDisabled + TextCopyable：文本 Access 角色/状态旧值，整块
    default（显式边界）；copy 按钮整块 pointer、左间隙 default，
    点击复制成功，成功态按钮整块 pointer。
  - typography_option_variants：24 个样式变体 ×
    Light/Dark×standard/Compact（96 个小 tester，无嵌套 t.Run）：
    secondary/success/warning/danger/strong/delete/underline/italic/
    marked/ellipsis1/ellipsis2，以及 allflags_e1、allflags_default/
    secondary/success/warning/danger/disabled（同时 Strong+Delete+
    Underline+Italic+Marked+Ellipsis(1/2)+TextCopyContent「组合复制
    内容」，disabled 亦包含），以及 strong_marked（仅 Strong+Marked、
    ellipsis0、copyText 空）的 default/secondary/success/warning/
    danger/disabled 六种；每个都验证文本 Access 整块 default、
    copy 按钮整块 pointer+左间隙 default、点击剪贴板=原文或自定义
    内容、成功态按钮整块 pointer。
  - theme_density_matrix（嵌套 4）：每例 Padding20+Gap8 下同时放
    「常规复制」与 TextDisabled「禁用复制」两个 TextCopyable
    段落；常规文本整块 default，AccessAll 找到恰好 2 个「复制」
    按钮，均逐块 pointer+左间隙 default；依次点击两个按钮，剪贴板
    分别得到常规/禁用文案；两次成功后成功态按钮整块 pointer。
- **旧 HEAD、计数与 mutation**：旧 HEAD `b739a308` + 381 行终稿
  **8 顶层 FAIL / 0 PASS**（11 条断言失败行）：各子测首败 `:113`
  （paragraph_copy_and_success）、`:169`（custom_copy_content）、
  `:188`（empty_copyable_text）、`:208`（empty_source_custom_copy_content）、
  `:228`（title_copy）、`:252`（disabled_text_still_copyable）、
  `:327`（typography_option_variants）、`:367`
  （theme_density_matrix×4）。当前 8 顶层+4 嵌套 PASS；本机
  `-count=3` 3.029s、`-count=20` 17.321s；既有 5 个 Typography 相关
  测试（TestTitleTypographyOptions/TestCopyableButtonInlineWithText/
  TestTitleRendersAllLevels/TestParagraphVariants/
  TestTypographyThemeAndDensity）PASS（共 0.375s）。48 个 Lead
  overlay：**46 抓 / 2 等价存活**。抓到 all-default/notallowed/text、
  no-pointer-all、copied-only/not-copied-only/tip-copy-only/
  tip-success-only、copyText 空/非空（首败 `:169`）、
  default/secondary/success/warning/danger/disabled 各类型（`:113`
  或 disabled `:252`）、strong/delete/underline/italic/marked 各布尔
  与 strong∧underline、strong∨underline、ellipsis0/1/2（`:327`）、
  nonempty-source-only（`:188`）、hovered-not-
  pressed（`:123`）、pressed-only、not-hovered-only、target-row
  （文本本体 `:108` 被误设 pointer）、target-icon-only（只给 14×14
  图标设 pointer，贴边环点 `:113` 抓到）及主题/密度/组合门控（light-only/
  dark-only/standard-only/compact-only、dark×marked、compact×
  allflags、secondary×allflags、allflags-required、custom+strong、
  disabled+custom、strong_marked-only（`:327`）、empty-source-custom
  （`:208`），其余多在 `:327`）等。2 存活均为等价：
  `typo-hovered-only`、`typo-hovered-or-pressed`：Press 中心后拖出
  按钮仍 pointer（实测实际实现 pressed-drag-out=1，松开在外回 0；
  MyGo v0.11.1 Hovered 对按住自身冻结、pressed.cursor 维持 pointer，
  与无条件 pointer 的实际实现一致），未按住时按钮外才 default。
  A/B 两轮独立只读审查：A 的 P3（`operationUnit` 来源应写根
  `es/style/index.js`、mixins 写全 `typography/style/mixins.js`）已改述；
  B 的 P2/P3（icon-only 只给 14×14 图标 pointer、strong+marked-only、
  empty-source-custom）已用 13 点贴边环带、各 type 的 strong_marked
  组合与空文本+自定义内容子测关闭；45→48 overlay=46 抓/2 等价存活，
  旧 HEAD/全量/主题组合均复核。A/B 两轮独立只读审查均签收
  P1=0/P2=0/未关闭 P3=0；最终哈希复核完成。
- **最终验证**：typography `9C40098F...0FC9`、test `83BCF1EF...0945`
  （381行、8顶层+4嵌套）。全量 `go test -count=1 ./...` 全绿
  （ant119.993s/samples54.822s/docs/tutorial24.568s/tools/docsite11.752s/
  gallery6.873s/internal0.492s）；gofmt/vet/lint0（v2.15.0）/
  internal-check/diff-check 过，motion40/token22/golden1416 不变，
  v2 clean@9dbf0bc2；回填后 docs/tutorial 21.262s、tools/docsite
  11.680s PASS。

- **Round 46 续**：Round45 登记的 TextDisabled 文本 default 边界已在
  Round46 闭合：排版根（含纯文本、mark/copy 的 Row 与 actions 左间隙）
  not-allowed，复制按钮仍 pointer。本文件的 disabled 断言已按新语义
  更新（381→391 行；原 381 行哈希是 Round45 提交时的快照）。

### Round 46（2027-01-02）：Typography disabled root cursor

- **antd 6.7.2 依据**：`typography/style/index.js:32-35` 对
  `.ant-typography-disabled` 根设 `cursor:not-allowed`（同时
  `userSelect:none`）；`typography/Base/index.js:369-371` 按 `disabled`
  在 Paragraph/Text/Title 的共用根加类，`Paragraph.js:5-14`、
  `Text.js:24-29`、`Title.js:18-22` 均透传；disabled 的 link
  `typography/style/mixins.js:49-64` 仍让 actions `pointer-events:auto`。
  copy 操作 `typography/style/index.js:52-63` 套 operationUnit（根
  `es/style/index.js:145-170`，`:151` pointer）。v1
  `ant/typography.go` 的 `typographyBox` 按分支返回纯文本、mark 的 Row
  或 withCopyAction 的 Row；改前 `TextDisabled`/`TextType(TextKindDisabled)`
  的整块 cursor 为 default。本轮在不改分支内容的前提下把返回值统一到
  `root`，末尾 `if cfg.typ == TextKindDisabled { root.Cursor(ui.CursorNotAllowed) }`
  （`typography.go:183-184`，Cursor 在 `:184`）；diff +14/-3（净 +11：
  1 行 Cursor、5 行注释，其余为根变量/default 分支/return 重构）。
  withCopyAction 按钮自己的 `btn.Cursor(ui.CursorPointer)`（`:274`）
  仍覆盖根 cursor。不改 disabled 色、字体/装饰/省略、user-select、复制/
  成功/3 秒复位、布局/几何/动画/API/token/golden/v2。
- **边界**：v1 Typography 公开入口只有 Paragraph（兼 antd Paragraph/Text
  属性）与 Title，仍没有 antd 的 editable、expandable 或 link；旧
  Access/a11y 未改：TextDisabled 文本仍 RoleText/Focusable=false/
  Disabled=false，copy 仍 RoleButton/Focusable=true/Disabled=false、
  名「复制」/成功后「复制成功」。v1 的 `TextKind` 是单值，选项按序覆盖：
  只有最终 `typ == TextKindDisabled` 才 not-allowed；`TextDisabled()` 后再
  `TextDanger()/TextSecondary()` 等会回其它类型与 default，反之仍
  not-allowed（antd 的 `disabled` 是独立布尔，可和 `type` 共存；v1 不
  新增该 API）。v1 Paragraph/Title 的根（mark/copy 的 Row）横跨 600px
  容器：整个根区（含 actions 左间隙）not-allowed；复制按钮标准档
  16×16、左间隙 4px，Compact 档 12×12、左间隙 3px（随 `t.Space` 缩放，
  Light/Dark 同），仅按钮自身 pointer、根外 default；未声称
  user-select 对齐。
- **回归**：`ant/uiux_typography_copy_cursor_test.go` 从 Round45 的 381
  行更新为 **391 行、8 顶层+4 嵌套**（哈希 `B5371322...F2CD`）：
  disabled_text_still_copyable 的正文与按钮左间隙 default→not-allowed；
  typography_option_variants 中 allflags_disabled、strong_marked_disabled
  两种的首败判定/间隙改为 not-allowed（其余 22 变体仍 default）；
  theme_density_matrix 增加禁用正文 not-allowed 断言、第二个 copy 按钮
  左间隙改为 not-allowed。新增顶层
  `TestUIUXTypographyDisabledCursor`
  （`ant/uiux_typography_disabled_cursor_test.go`；非
  TestUIUXMotion*，motion40/token22）**681 行、14 顶层+4 嵌套
  （theme_density_matrix 4）**；checkRect 仍为 13 点：
  - paragraph_plain_root（Light standard，Padding20+Gap8）：启用
    Paragraph 全块 default；禁用 Paragraph 根区全块 not-allowed，
    左右外 2px 与两段之间 Gap 中点 default。
  - paragraph_decorated_variants：`strong/delete/underline/italic/marked/
    ellipsis1/ellipsis2/strong_marked/allflags_e1/allflags_e2` 10 变体 ×
    4 主题密度 = 40 tester；TextDisabled+各装饰整块 not-allowed，根区
    右侧采样 x=320 仍 not-allowed、x=b.X-2/x=622 根外 default（marked
    Row 在该处为文字外空余；普通 Text 的 Access 本身宽 600，x=320
    仍在其根内，约束 cursor 属于整根）。
  - paragraph_copyable_state：Light standard「禁用复制」TextDisabled+
    TextCopyable 的正文 13 点 not-allowed、按钮 13 点 pointer、按钮左
    -1/-2/-3/-4px 及复制成功后同间隙 not-allowed，根外（左/右/上/下）
    default；点击 clipboard=禁用复制，成功态按钮 pointer，Advance(4s)
    复位后正文仍 not-allowed、按钮仍 pointer。
  - copy_content_variants：4 个单行 tester：禁用原文+
    TextCopyContent「自定义内容」、空原文+TextCopyContent「显式内容」、
    空原文+TextCopyable、禁用强复制（TextDisabled+TextCopyable+
    TextStrong，非 marked）。原非空自定义/强复制正文 not-allowed；四者
    按钮 pointer、左间隙 not-allowed、根区右侧 x=320 not-allowed、根外
    x=18/622 default；点击分别得自定义内容/显式内容/空串/禁用强复制，
    sentinel 被覆盖，成功态按钮 pointer。
  - empty_paragraph_disabled_root：空原文+TextDisabled 的 600px 根
    （无 Access 文本；用启用锚点 bounds 与 8px Gap 求中心）左/中/右
    not-allowed，x=18/622 与上方 Gap default（约束空原文也不能漏根 cursor）。
  - empty_paragraph_decorated_roots：两 tester：空原文+TextDisabled+
    Strong+Delete+Underline+Italic+Marked+Ellipsis(2) 无复制，其 600px 根
    左/中/右 not-allowed、x=18/622 与上方 Gap default；空原文再加
    TextCopyable+TextCopyContent「空标记自定义」，按钮 13 点 pointer、
    左 -1..-4px not-allowed、x=320 根区 not-allowed、x=18/622 default、
    点击得「空标记自定义」、成功态按钮 pointer（约束空原文装饰/复制交叉）。
  - empty_title_disabled_root：H4 启用锚点 + 空原文 H4 TextDisabled，禁用
    600px 根左/中/右 not-allowed、x=18/622 与上方 Gap default；另加空原文
    H4 TextDisabled+TextCopyable：按钮 pointer、左间隙 not-allowed、
    x=320/619.5 根区 not-allowed、x=18/622 default，点击清空 sentinel、
    成功态按钮 pointer（约束空 Title 的 size>0 普通/复制两路径）。
  - title_levels_default_and_disabled：H1–H5 × Light/Dark×standard/Compact
    =20 tester，启用默认 default、同级别禁用 not-allowed 整块；左外/右外
    default、启禁之间 Gap default。
  - title_copyable_levels：H1–H5 ×四主题密度=20 tester，各启/禁两个
    TextCopyable 标题：
    启用正文 default、禁用正文 not-allowed；2 个按钮 pointer、启用按钮
    间隙 default/禁用 not-allowed；根区 x=400 启用 default/禁用
    not-allowed、x=18/622 根外 default；依次点击剪贴板各得原文，成功态
    2 按钮 pointer 且启用间隙 default/禁用 not-allowed。
  - title_copyable_disabled：H3「禁用标题复制」+TextDisabled+
    TextStrong+TextMarked+TextCopyable：正文 not-allowed、按钮 pointer、
    左间隙 not-allowed、x=320 根区空余 not-allowed、x=622 根外 default；
    点击得标题、成功态按钮 pointer/正文 not-allowed/间隙 not-allowed。
  - title_decorated_variants：10 装饰变体（strong、marked、strong_marked、
    delete、underline、italic、ellipsis1/2、allflags_e1/e2）×5 级别×
    4 主题密度=200 tester，各 tester 同放启用/禁用 Title；启用 13 点 default、禁用
    13 点 not-allowed，x=500 启用 default/禁用 not-allowed（验证 Title
    装饰根区），x=622 根外 default、启禁之间 Gap default。
  - title_decorated_copy_variants：11 带复制装饰变体（strong_copy、
    custom_copy、marked_copy、strong_marked_copy、delete_copy、
    underline_copy、italic_copy、ellipsis1_copy、ellipsis2_copy、
    allflags_e1_copy、allflags_copy；后两者及 custom_copy 含
    TextCopyContent「标题自定义复制」） ×5 级别×4 主题密度=220 tester，
    各启用/禁用 Title 对；启用正文
    default、禁用正文 not-allowed 13 点；2 按钮 pointer、启用间隙
    default/禁用 not-allowed；逐一点击得对应原文（allflags 两者均得
    「标题自定义复制」），成功态 2 按钮 pointer+同间隙判定。
  - type_alias_and_option_order：8 个单测：TextType(TextKindDisabled)、
    danger→disabled、secondary→disabled、success→disabled 均
    not-allowed；disabled→danger/secondary/warning/TextKindDefault 均
    default（每案整块 13 点）。
  - theme_density_matrix（嵌套 4）：Light/Dark×standard/Compact，每例
    Padding20+Gap8 放启用正文、禁用正文、禁用标记（Strong+Marked）、
    禁用复制、启用 H4、启用 H4 复制、禁用 H4、禁用 H4 复制；启用正文/
    启用标题/启用标题复制正文 default；五种禁用正文/标题 not-allowed；
    AccessAll 恰 3 个复制按钮均逐块 pointer，索引 0/2 禁用间隙
    not-allowed、索引 1 启用间隙 default；依序点击得「禁用复制」/
    「启用标题复制」/「禁用标题复制」；3 个成功态按钮 pointer，成功
    间隙仍 0/2 not-allowed、1 default。
- **旧 HEAD、计数与 mutation**：旧 HEAD `62c43c92`（已有 Round45 copy
  pointer，无本轮 disabled 根 cursor）跑更新后的两套测试：Round45
  套件 **3 顶层 FAIL/5 PASS、6 条断言**
  （`:250`、`:330`、`:361`×4）；新套件 **14 顶层 FAIL/0 PASS、17 条
  断言**，首败 `:128/:163/:182/:237/:266/:287/:331/:378/:401/:453/:506/:553/:618/:643`×4；
  合计 **17 顶层 FAIL/5 PASS、23 条断言**。当前 PASS；`-count=3`
  15.038s、`-count=20` 133.491s；既有 5 个 Typography 相关测试
  （TitleTypographyOptions/CopyableButtonInlineWithText/
  TitleRendersAllLevels/ParagraphVariants/ThemeAndDensity）PASS
  （0.511s）。Lead mutation 先 48 个（无 cursor、default/pointer/text、
  all-notallowed/all-default/all-pointer、各错误类型及 not-disabled、
  inner-text-only 只设文字、row-only/copyable-only/marked-only/
  not-copyable-only/not-marked-only/plain-only/title-only/paragraph-only、
  空/非空原文、copyText 空/非空、ellipsis0/正、strong/not-strong/
  delete/underline/italic、disabled-button-notallowed、light/dark/
  standard/compact-only、dark×marked、compact×copyable、dark×title、
  compact×strong 及 disabled-or-marked/copyable/ellipsis/strong/title
  假阳性门控）在最终测试上全抓；另补 13 个 Title 级别/主题/装饰定向
  mutant，9 个被抓、4 个非等价存活（只漏 marked 非复制 Title 禁用、
  启用 marked Title、启用 marked+copy Title、禁用 delete+copy Title）
  由新增 title_decorated_variants/title_decorated_copy_variants 关闭
  （最终分别首败 `:506/:505/:552/:553`）。独立审查 B 另报非阻塞 P3 覆盖
  缺口：暗色非 H4 纯标题、空原文+marked、Title 的 strong/copy 与 custom
  copy 无 marked、marked+copy+ellipsis1；已扩 Title 级别/可复制级别至
  四主题（各 20 tester）、Title 装饰/带复制装饰至 200/220 tester，并新增
  empty_paragraph_decorated_roots/empty_title_disabled_root。再补 14 个
  对应定向 mutant（暗色 H1 的 plain/copy 启用与缺失、空原文 marked/全
  装饰/空 Title、Title strong、custom_copy、strong_copy、marked+copy+
  ellipsis1、allflags_e1/e2 copy 等）在最终测试 **14/14 全抓**（首败
  `:237/:287/:306/:331/:347/:377/:378/:400/:401/:505/:506/:552/:553`
  等）。B 最终候选又留 2 个极窄非阻塞 P3 测试交叉（Paragraph 仅
  `size==0 && copyable && strong && !marked && !delete && !underline &&
  !italic && ellipsis==0`；空 Title+copyable）：已补 strong_copy_nonmarked
  与空 Title+Copyable 两例并加 2 个对应 mutant，首败 `:237/:347`。
  **最终 77 个有效 overlay：77 抓 / 0 等价存活 / 0 编译错误**；
  inner-text-only 由旧测试 `:253`
  （标准档根间隙）抓到；新 x=320/400/500 根区采样点用于约束整根覆盖。
  A/B 两轮独立只读审查均签收 P1=0/P2=0/未关闭 P3=0；最终哈希复核完成。
- **最终验证**：typography `9F1AD319...14B9`、old test
  `B5371322...F2CD`（391行、8顶层+4嵌套）、new test `6366E348...DEFB`
  （681行、14顶层+4嵌套）。全量 `go test -count=1 ./...` 全绿
  （ant114.669s/samples61.404s/docs/tutorial31.007s/tools/docsite16.281s/
  gallery7.261s/internal0.624s）；gofmt/vet/lint0（v2.15.0）/
  internal-check/diff-check 过，GalleryBaselines 0.933s PASS，
  motion40/token22/golden1416 不变，v2 clean@9dbf0bc2；回填后
  docs/tutorial 19.046s、tools/docsite 11.164s PASS。

### Round 47（2027-01-02）：ColorPicker trigger cursor

- **antd 6.7.2 依据**：`color-picker/style/index.js:203-212` 的
  `.ant-color-picker-trigger` 设 `cursor:pointer`；同文件 `:236-243`
  的 `.ant-color-picker-trigger-disabled` 覆盖为 `cursor:not-allowed`。
  v1 `ant/media.go` 的 `ColorPicker` 自绘 ButtonBase 触发器
  （`media.go:163`；小/中/大 24/32/40，Compact 18/24/30），改前启用与
  Disabled 全 default。本轮在触发器根上按 `cfg.disabled` 二选一
  `CursorNotAllowed/CursorPointer`（`media.go:185-189`，Cursor 分别在
  `:186/:188`）；diff +8（3 行注释 + if/else/Cursor 共 5 行），不改色块、
  圆角、hover 描边、弹层打开/关闭、布局/几何/动画/API/token/golden/v2。
- **边界**：只覆盖 `ant.ColorPicker` 的 trigger 根（含内部色块区域与
  整个触发器边角），不覆盖弹层或 `ColorPanel` 内部：v1 两者用 MyGo 原生
  `ui.ColorPicker`，没有 antd 的取色手柄 DOM/API，故 antd
  `color-picker/style/picker.js:37` 的 handler `pointer`、presets/clear
  等面板内 cursor 不在本轮；v1 也没有 showText/allowClear/presets 等
  触发器扩展 API。既有 Access/a11y 未改：启用 RoleButton/Focusable=true/
  Disabled=false，`Disabled(true)` 后 RoleButton/Focusable=false/
  Disabled=true；默认名「选择颜色」，AriaLabel 可替换；Invalid/Warning
  只影响状态色，不改 cursor。未声称 user-select 对齐。
- **回归**：新增顶层 `TestUIUXColorPickerCursor`
  （`ant/uiux_color_picker_cursor_test.go`；非 TestUIUXMotion*，motion40/
  token22）**437 行、6 顶层子测（无嵌套）**；checkRect 13 点（中心、四角
  内缩 1px、四角/四边中点贴边 0.5px）：
  - default_pointer_press_and_popup：Light standard Padding20，
    ColorPicker 默认 32×32，Access 仅 trigger（AccessAll=1），全块 pointer、
    左右上下外 2px default；Press 中心仍 pointer、释放到触发器外
    CancelPress 不打开面板且 cursor 回 default；再点击中心 AccessAll
    增加（面板展开）。
  - size_theme_state_matrix：Light/Dark×standard/Compact × 小/中/大
    （默认选项） × 启用/Disabled = 24 tester；尺寸断言标准 24/32/40、
    Compact 18/24/30，矩形 13 点分别 pointer/not-allowed、外 2px default；
    Access 的 Role/Name/Disabled/Focusable 与几何不变。
  - aria_label_and_options：8 case × 4 主题密度 =32 tester：AriaLabel 启用+
    Invalid+Large、禁用+Small、启用+Small（含 OnChange）、禁用+Invalid+
    Large（含 OnChange）、默认名启用/禁用 Invalid、AriaLabel 启用/禁用
    Warning（均含 OnChange）。自定义名时默认名不再存在；全块 cursor 正确、
    outer default；启用点击打开面板、Disabled 点击 AccessAll 不变；
    AriaLabel/Invalid/Warning/OnChange 不改变 cursor 状态。
  - option_cross_matrix：4 主题密度 × 3 尺寸 × 2 启禁 × 2 名称（默认/
    AriaLabel）× 4 状态（有效/Invalid/Warning/Invalid+Warning 同传）×
    2 OnChange（无/有回调）=**384 tester**；每格用对应尺寸的精确几何与
    Role/Name/Disabled/Focusable，矩形 13 点 pointer/not-allowed。完整
    覆盖字段笛卡尔积，包括 B 指出的 Default+Warning、Default+Invalid+
    Small、Default+OnChange、Warning+Invalid 等同传/组合。
  - disabled_click_does_not_open_or_change_cursor：Disabled 默认名标准档
    整块 not-allowed、外部 default；点击后 AccessAll 数不变、bounds 不变、
    整块仍 not-allowed。
  - disabled_toggle_roundtrip：同一 tester 内由启用切 Disabled 再回启用：
    整块 pointer→not-allowed→pointer、bounds 不变、状态外部 default。
- **旧 HEAD、计数与 mutation**：旧 HEAD `a2452135`（无本轮 cursor）+
  437 行 test：**6 顶层 FAIL/0 PASS、6 条断言**，首败
  `:112/:179/:281/:373/:393/:422`（分别默认、尺寸矩阵、Aria/选项、
  option_cross、禁用点击、启禁往返）。当前 PASS，
  `-count=3` 4.708s、`-count=20` 17.771s；既有 4 个媒体/图片相关测试
  （TestImageAndColorPickerRender/TestIconImageSourcePreview/
  TestImagePreviewToolbar/TestUIUXImagePreviewCursor）PASS（0.546s）。
  Lead **72 个有效 overlay：72 抓 / 0 等价存活 / 0 编译错误**：包括无 cursor/
  all-default/all-pointer/all-not-allowed/两种 text/启禁默认/交换；错误目标
  swatch-only（只给内层 Box 设 cursor，外侧边角 `:112` 抓到）；disabled 与
  enabled 分支的尺寸/名称/Light-Dark/standard-Compact/Invalid/never 等门控；
  13 个合取与 8 个补集；新增 14 个中 4 个 Warning/OnChange 补集首败
  `:281`、其余 10 个（含 4 个 `Invalid+Warning` 补集）首败 `:373`。
  包括 B 的 disabled+
  Warning+默认名、enabled+Invalid+默认名+Small、enabled+Warning+默认名、
  enabled+OnChange+默认名、disabled+Warning+Invalid 同传等合法交叉，
  均由 384 格 option_cross_matrix 关闭。A/B 两轮独立只读审查均签收 P1=0/P2=0/未关闭 P3=0；最终哈希复核完成。
- **最终验证**：media `53A417EE...1C2F`、test `F81A6895...E76660`
  （437行、6顶层）。全量 `go test -count=1 ./...` 全绿
  （ant89.690s/samples44.111s/docs/tutorial23.096s/tools/docsite12.787s/
  gallery7.293s/internal0.500s）；gofmt/vet/lint0（v2.15.0）/
  internal-check/diff-check 过，GalleryBaselines 0.906s PASS，
  motion40/token22/golden1416 不变，v2 clean@9dbf0bc2；回填后
  docs/tutorial 26.003s、tools/docsite 12.661s PASS。

### Round 48（2027-01-02）：CardHoverable root cursor

- **antd 6.7.2 依据**：`card/style/index.js:253-260` 的
  `.ant-card-hoverable` 根设 `cursor:pointer`（同块还给 hover 的边框/
  boxShadow 及 box-shadow/border-color 过渡）；`card/Card.js:176-185`
  的 classString 在 `hoverable` 时加 `ant-card-hoverable` 根类（`:179`）。
  v1 `ant/display.go` 的 `Card` 返回根 Column，改前只有
  `cfg.hoverable && el.Hovered()` 的 hover 阴影，从未设 cursor。本轮仅在
  `cfg.hoverable` 时给该根设 `ui.CursorPointer`（`display.go:442-446`，
  Cursor `:445`）；diff +6（函数内 2 行注释 + if/Cursor/右括号 3 行，
  另在 CardHoverable godoc 新增 1 行说明同时设根 pointer，`:521`），普通 Card
  保持 default；既有 hover 阴影条件与值逐字未动，不改边框/圆角/颜色/
  布局/几何/动画/API/token/golden/v2，也未新增 antd hover 的过渡或
  borderColor 变化。
- **边界**：antd `card/style/index.js:81-133` 的 actions 另在
  `& > li > span`（`:103-109`）设 `cursor:pointer`；v1 `CardActions`
  （`display.go:491-500`）把用户闭包直接放进底部 Row，没有逐 action
  item 包装，本轮不把整个 footer/普通文本设为 pointer，也不逐个包装
  闭包内容。非 hoverable Card 的 `CardActions(ui.Text(...))` 普通操作文本
  仍 default（登记边界）；操作按钮保持自身 pointer（既有 Button 行为）。
  hoverable 根的 pointer 自然由 footer padding/普通文本继承，留在根内且
  不泄漏到父级、Gap 或相邻普通 Card。Card 无 Disabled / OnClick /
  AriaLabel / loading / tabs / cover / meta 等扩展 API；不声称点击或键盘
  语义、user-select 对齐。
- **回归**：新增顶层 `TestUIUXCardHoverableCursor`
  （`ant/uiux_card_hoverable_cursor_test.go`；非 TestUIUXMotion*，motion40/
  token22）**463 行、6 顶层子测（无嵌套）**。测试把 `Label("卡片根")`
  临时加在 Card 返回根 Column 上，仅用于从 Access 读整卡 bounds 并核对
  RoleGroup/Focusable=false/Disabled=false（Card 产品本身不设该 Label，
  不改 API/布局/命中/焦点）；`checkRect` 13 点（中心、四角内缩 1px、
  四角/四边中点贴边内 0.5px）+ `checkOutside` 四边外 2px：
  - plain_hoverable_and_action_boundary：Light standard，两张均带
    标题/正文/extra Button/actions 普通文本与 Button。普通 Card 根 13 点
    default、CardHoverable 根 13 点 pointer、两边外 4 点 default；标题/
    正文/操作普通文本分别继承 default/pointer；extra 与 action Button
    两边均保持 pointer；普通卡 footer 的空白仍 default。
  - hover_and_dynamic_toggle：同一 Card 在运行中
    `CardHoverable()` 无→有→无→有，四态 bounds 相等；指针停在同一处时
    切到 hoverable 立即 pointer、切回立即 default。hoverable 后中心
    Press/Release/Click 与标题行中间空白处 Press/Release 的 cursor 持续
    pointer；中心按下后按住移到根外 default，CancelPress 且移回根内恢复
    pointer，再次 Press/Release/Click 仍 pointer，bounds 不变；根外 default。
  - hoverable_does_not_capture_parent_click：CardHoverable 放在可点击
    Column（OnClick 计数）内；整根 pointer，点击卡片后父 OnClick=1 次、
    cursor 仍 pointer、bounds 不变。Card 根只设 cursor，不成为点击目标、
    不吞父级点击。
  - pressed_focusable_child_keeps_root_pointer：Card body 内放
    FillWidth/Height(32)/Focusable 的可聚焦子块；整根 pointer，按子块
    中心 pointer，按住拖到根外仍 pointer（MyGo interactive 子块按压期间
    hover 链冻结，但根 cursor 须无条件保留），根外释放后 default，移回
    子块后 pointer。
  - minimal_and_contentless_shapes：empty_root / header_only / extra_only /
    actions_only 四种空正文形状 × 普通/hoverable = 8 tester；均有有效
    bounds，普通全 default、hoverable 整根 pointer，确认不依赖 title/
    body/actions/extra 存在才生效。
  - option_cross_matrix：4 主题密度（Light/Dark × standard/Compact） ×
    hoverable 2 × bordered 2 × size 4（不传/Middle/Small/Large） × title
    2（空/非空） × extra 2 × actions 2 = **512 tester**；每格读根 Access
    的 13 点矩形/四边外 2px 并核对 cursor，覆盖全部 Card 配置字段笛卡尔积。
- **旧 HEAD、计数与 mutation**：旧 HEAD `19dc6568`（Round 47，无本轮
  cursor）+ 463 行 test：**6 顶层 FAIL / 0 PASS、6 条断言**，首败
  `:151/:188/:284/:311/:387/:453`（分别为 hover 根、动态切到 hoverable、
  可点击父内 hover 根、含可聚焦子块 hover 根、empty_root hoverable、
  矩阵首格）。当前 PASS；`-count=3` 12.710s、`-count=20` 93.364s；
  既有引用 Card 的 4 个测试（TestCardLayout /
  TestDisplayFollowsThemeAndDensity / TestOptionsSmoke /
  TestWatermarkAndMasonryRender）PASS 0.799s。
- **Mutation**：Lead **70 个 overlay：70 个全部抓取 / 0 存活 / 0 编译错误**
  （15 个 base：无 cursor、全 default/pointer/not-allowed/text、互换、
  末尾覆盖等；42 个配置/主题/标题门控：bordered、四 size、title、
  extra/actions、dark/font、与/或/合取等；7 个错误目标：只设
  title/head/content/foot/extra、title+content、全部子孙而非根；6 个
  state 门控：两个 Hovered-only、!Clicked、Clicked、!Hovered、省略
  cfg.hoverable 的 Hovered-only 阴影分支（普通 Card hover 被 pointer））。
  首败行分布 `:149`14（普通根 default）、`:151`37（hover 根）、
  `:188`3（动态切换）、`:209`1（!Clicked 动态拖出）、`:330`2（Hovered-only
  可聚焦子块拖出）、`:387`2（形状）、`:453`11（矩阵）。两个
  Hovered-only 在新增可聚焦子块 Press 后按住拖到根外时偏离（MyGo
  interactive 子块成为按压目标后 root.Hovered=false：mutant default、
  candidate pointer）；`!Clicked()` 在动态拖出 `:209` 与可点击父 OnClick
  `:289` 偏离（读取 Clicked 置根 flagClickable，根成为按压/点击目标，
  根外仍 pointer 并吞父点击）。这些原被误判为观测等价，由 A/B 独立
  probe 指出后补断言全部关闭，0 等价存活。矩阵覆盖四个内建主题密度，
  未穷举任意自定义 token 字面量门控（按默认 Accent 值的人为门控在
  自定义 primary token 下可逃，属低可信度残差，未为此扩矩阵）。
  A/B 两轮独立只读审查均签收 P1=0/P2=0/未关闭 P3=0；最终哈希复核完成。
- **最终验证**：display `DE9F8C76...45C9`（+6）、test `B264D3E5...9FFB`
  （463行、6顶层）。全量 `go test -count=1 ./...` 全绿
  （ant135.278s/samples81.336s/docs/tutorial50.971s/tools/docsite26.586s/
  gallery10.523s/internal2.853s）；gofmt/vet/lint0（v2.15.0）/
  internal-check/diff-check 过，GalleryBaselines 1.658s PASS，
  motion40/token22/golden1416 不变，v2 clean@9dbf0bc2；回填后
  docs/tutorial 25.352s、tools/docsite 13.935s PASS。

## 3. 后续候选（待做，不声称完成）

- Segmented 的 disabled cursor 与禁用↔启用文字/背景过渡已在 Round 20
  对齐；antd `segmented/style/index.js:79` 的启用 item `cursor:pointer`
  已在 Round 21 对齐并验证禁用↔启用往返。antd Button 的 pointer/loading
  default/disabled not-allowed（disabled+loading 取 not-allowed）与 Switch
  的 pointer、loading/disabled not-allowed 及 v1 自有的 SwitchWithLabel
  可点击文字光标已在 Round 24 对齐；antd Checkbox / CheckboxState /
  CheckboxGroup、Radio、Radio.Button（v1 Toggle / ToggleGroup）
  的 Checkbox/Radio wrapper（含 disabled）cursor 已在 Round 25 对齐；
  antd Select 家族 7 个菜单构造入口（4 处 item 循环）的选项与 5 处 clear
  创建点（覆盖 9 个公开构造入口；7 组 clear kind 子测）的 pointer cursor，
  以及 SelectMultiMaxCount 满额未选 not-allowed，已在 Round 26 对齐；
  Select 家族 9 个公开触发器入口的根 cursor（base pointer / show-search
  text（含 multiple 默认）/ disabled not-allowed；Cascader/TreeSelect 复用
  Select root）已在
  Round 27 对齐；SelectMulti 标签 remove pointer 与 disabled 时
  `closable=false` 不渲染 remove 已在 Round 28 对齐（4 张 disabled
  golden 更新）；Pagination 页码/箭头 pointer、首末页边界/整器
  disabled not-allowed 与 PaginationDisabled 对 pageSize Select、
  quickJumper TextInput 的传播（含 TextInput 内层+外框 disabled cursor）
  已在 Round 29 对齐；TextArea/NumberInput disabled 内层+外框、
   addon/showCount disabled、NumberInput steps、PasswordInput 眼睛、
   SearchInput 搜索按钮、输入类 clear 按钮的 cursor 已在 Round 30
   对齐（steps 的 aria-label/aria-disabled、未覆盖的启用外框 padding、
   Buffer 皮肤 disabled 等边界见 §2 Round 30）；Tabs 线型/卡片/竖向
   页签 pointer、禁用 not-allowed 与 `TabItem.Disabled` 的 Disabled/
   DimDisabled 语义已在 Round 31 对齐（v1 无 overflow dropdown/关闭/
   新增节点，详见 §2 Round 31）；Dropdown 菜单项 pointer、禁用
   not-allowed 与 Disabled/Focusable/DimDisabled 传播、ContextMenu 启用项
   pointer、Breadcrumbs Menu 的 pointer/禁用 not-allowed 已在 Round 32
   对齐（Breadcrumbs 用 MyGo PopoverMenuOptions.Item 回调顺序映射；
   ContextMenuItem 无 Disabled API、Dropdown 无 submenu 等边界见
   §2 Round 32）；Carousel arrows/dots 的 pointer cursor 已在 Round 33
   对齐（v1 无 disabled API/slick-disabled，详见 §2 Round 33）；Collapse
   header 的 pointer cursor 已在 Round 34 对齐，并覆盖共享 collapsibleHead
   的 native Collapsible/Accordion header；v1 CollapseItem 没有 Disabled
   属性、v1 没有 antd 的 collapsible 选项（详见 §2 Round 34）；Alert /
   Modal / Drawer / Tag 的关闭按钮 pointer cursor 已在 Round 35 对齐
  （四处均无禁用关闭 API、v1 Tag 无 checkable tag；Notification/Image
  preview 等其它关闭形态不在该切片，其中 Image preview 已在 Round 43
  覆盖，Notification close 经 Round 44 核查 antd 源样式无 cursor 规则
  而保持 default，详见 §2 Round 35/43/44）；Rating 星标
   pointer、禁用 default 已在 Round 36 对齐（v1 无 allowHalf/tooltips/
   character API；未 hover/冷采样 gap 中点 Default，详见 §2 Round 36）；
   Slider / RangeSlider 的根/手柄 pointer、disabled not-allowed 已在
   Round 37 对齐（v1 SliderMarks 文本仍是根外纯文本，antd mark-text
   的 pointer/点击未覆盖，详见 §2 Round 37）；Steps 可点击非当前项
   pointer、当前/Disabled/不可点击 default 已在 Round 38 对齐（v1 无
   antd inline；clickable 的 role=button/tabIndex/Enter/Space 键盘未
   覆盖，详见 §2 Round 38）；Table 可排序表头的整 th pointer 已在
  Round 39 对齐（仅 Sortable 列；v1 无 filter/expand/selection-extra；
   TableSelection 的 checkbox 未覆盖，详见 §2 Round 39）；TableSelection
   表头全选与行首 checkbox 的 16×16 面 pointer 已在 Round 41 对齐（面外
   选择列/行数据 default；v1 无 Disabled API/selection-extra；整行点击
   选择旧语义与 a11y 缺口未改，详见 §2 Round 41）；
   Tree 的 title content-wrapper 与 branch switcher pointer、leaf
   switcher/row 空白/缩进 default 已在 Round 40 对齐（仅 cursor；v1 无
   Disabled/selectable=false/checkable/draggable；switcher 不改几何、
   命中区不完整，整行 ButtonBase 旧点击语义与 a11y 缺口未改，详见 §2
   Round 40）；Upload 的拖放区、picture-card「+」格/悬停动作文字、文本
   列表移除按钮 pointer 已在 Round 42 对齐（v1 无 Disabled API；图片卡
   整格本体仍 default、无 eye/download 动作；antd url/thumbUrl 的
   `<a href>` 缩略图/文件名链接 pointer 属 v1 无 url/preview API 的边界，
   详见 §2 Round 42）；Image 预览触发层、右上关闭、缩小/放大/旋转/1:1
   重置四个动作的 pointer 已在 Round 43 对齐（仅 cursor；v1 单图无
   switch prev/next、无 movable grab/grabbing、无 progress，工具按钮
   无 Disabled 状态故不涉 antd disabled not-allowed，预览 mask 与
   图片本体仍 default，详见 §2 Round 43）；FloatButton 与共享实现的
   BackTop 启用 pointer、FloatDisabled 后 not-allowed 已在 Round 44
   对齐（仅根按钮 cursor；v1 无 loading/href/badge/group，BackTop
   仅别名不改滚动行为；Notification close 已核查 antd 无 pointer 规则
    保持 default，详见 §2 Round 44）；Typography 的复制按钮 pointer
    已在 Round 45 对齐，TextDisabled 的根 cursor（纯文本、mark/copy 的
    Row 及 actions 左间隙）以及 Title 五级/装饰组合的 not-allowed 已在
    Round 46 对齐、复制按钮仍 pointer（v1 无 editable/expandable/link；
    TextKind 后值覆盖语义与旧 Access/a11y 保留，详见 §2 Round 45/46）；
    ColorPicker 的 trigger 根 cursor（启用 pointer/Disabled not-allowed）
    已在 Round 47 对齐（仅 trigger；标准/Compact 三尺寸、AriaLabel/Invalid/
    Warning/OnChange、启用点击打开、禁用点击不打开与启禁往返已验；
    ColorPanel/原生面板内取色手柄与 presets/
    clear 等不在范围，详见 §2 Round 47）；Card 的 CardHoverable 根
    cursor（仅 pointer）已在 Round 48 对齐（普通 Card / 非 hoverable
    CardActions 普通文本仍 default，antd actions li>span 的独立 pointer
    未覆盖；仅设根 cursor，不置可点击/不吞父点击，Focusable 子块按压
    拖出仍 pointer；既有 hover 阴影未改、未新增过渡，详见 §2 Round 48）；其余
   控件仍未逐一处理（v2 的 cursor 仍未改）。
  Select dropdown 滚动条
  （dropdown.js:79）仍待做：Round 29 核查 v1 SelectBase.Popup 无高度
  上限/ui.Scroll，30 项探针在 760×1400 窗口的 ListBox 高 970px
  （30×32+8 padding+2 border）、滚轮不动、无滚动条节点；MyGo
  v0.11.1 runtime.go:2058-2088 滚动条轨道固定 default、
  不继承容器 Cursor，只读 MyGo 下不能单独对齐，需先有滚动列表并
  上游支持条 cursor。
- v2 的点击 Wave（v0.11.1 有 DrawOver，但需要按该版本 Painter API 重写验证）。
- Select 家族 clear 的 12px CloseCircleFilled、静态/hover/focus-visible
  色、disabled 隐藏与 Select clear 显示时隐藏 suffix 已在 Round 15 对齐；
  color 的 200ms ease 过渡已在 Round 23 对齐；仍未做：antd
  `.ant-select-clear` 的 opacity 200ms 过渡、clear 出现/消失与 suffix
  的 200ms 淡入淡出（v1 当前瞬时）；antd clear 为绝对
  定位 12×12（insetInlineEnd）、v1 用流内 16×16 点击区（5 个 Select 系
  radius2，triggerBox 为 t.Radius），Select 移除流内 12px 箭头会改文本
  宽度；Round 17 已对齐全部 7 控件 clear 点击后的焦点保持/归还（见
  Round 17）；Select / SelectMulti 的 clear 可 Tab 聚焦但不在 AccessAll
  （Search / Combobox / Autocomplete 在）；Cascader / TreeSelect 的
  triggerBox clear 仍 `TabStop(false)`，而 antd 6.7.2 的 clear 是原生
  `<button>`、`SelectInput/index.js:218-221` 默认 tabIndex undefined
  可 Tab 聚焦（`_util/hooks/useAllowClear.js:30`）——这是 v1 既有 Tab
  边界，Round 17 只纠正错误注释，未改行为；v2 仍用 10px 线形 Close，
  与 antd 默认不符（本轮 v1 按 antd 对齐，未改 v2）。clear 的出现条件
  仍按 antd hover/focus/触屏（v2 为有选中项即显示，二者语义不同，未改）。
- Select / Cascader / TreeSelect 打开时已选文字 opacity .25 已在 Round 16
  对齐（SelectMulti/multiple 不适用该 single 规则；SelectSearch 的
  `has-search-value` opacity 1 不淡化）；v2 的完整方向键导航（列/树
  高亮移动、左右下钻）、选项 200ms 状态色与列面板动效仍未做；clear 的
  读屏边界见上一条。既有观察：Select 弹层打开时首次点 clear 只会关闭
  弹层、不清值（旧 HEAD 也复现；Round 17 复核根因为 MyGo
  `SelectBase.Popup` 的 modal backdrop 抢占 pointer 命中，且公开信号
  不能区分它与 pointer 压在 clear 上时的 Esc；未取巧修，仍待处理）。
- 浮层进入/退出（Tooltip/Popover/Modal/Drawer/Select 等）的 antd zoom/slide 曲线；v0.11.1
  DialogBase 关闭即返回 nil，需先验证退出 Transition / ghost 是否可用，不可假设 v2 原样可移。
- 其余控件的动效与交互/无障碍对齐（以 v2 审计 §9.7 起、以及 v2 后续 UI/UX 台账为对照做
  逐控件差距表后才派任务）；ReduceMotion 在 v0.11.1 的 colors 仍补间，沿用 v2 记录的引擎
  边界，不回写为已完成。
