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

## 3. 后续候选（待做，不声称完成）

- 选择 / Checkbox / Radio / Switch / Toggle 的 hover、按下、勾选状态色过渡，以及
  v2 的点击 Wave（v0.11.1 有 DrawOver，但需要按该版本 Painter API 重写验证）。
- 浮层进入/退出（Tooltip/Popover/Modal/Drawer/Select 等）的 antd zoom/slide 曲线；v0.11.1
  DialogBase 关闭即返回 nil，需先验证退出 Transition / ghost 是否可用，不可假设 v2 原样可移。
- 其余控件的动效与交互/无障碍对齐（以 v2 审计 §9.7 起、以及 v2 后续 UI/UX 台账为对照做
  逐控件差距表后才派任务）；ReduceMotion 在 v0.11.1 的 colors 仍补间，沿用 v2 记录的引擎
  边界，不回写为已完成。
