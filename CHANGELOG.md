# 更新日志

本文件记录 mygo-antdesign 的版本变更。格式参考 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)，版本号遵循 [语义化版本](https://semver.org/lang/zh-CN/)。**当前版本以 [Releases](https://github.com/lishuangquan1987/mygo-antdesign/releases) 为准**，本文件不手写"当前版本号"，避免与 README / `mygo.json` 漂移。

## [Unreleased]

### 动效对齐（2026-12-31，Round 1）：Button 与输入家族状态色过渡

- 新增 `internal/motion.go`：antd 6.7.2 的 `motionEaseInOut` / CSS ease 等曲线与
  100/200/300ms `MotionFast/Mid/Slow`，并移植浮层 zoom/slide 与 Collapse 的后续复用常量。
- `ant.Button` 背景、描边、阴影使用 200ms `motionEaseInOut` 的 `ui.ElementTransition`；文字/图标
  前景色用 `el.AnimateColor` 同步补间。TextInput（含 Password / Search / Buffer）与 NumberInput
  描边/阴影 200ms CSS ease，TextArea / TextAreaBuffer 300ms CSS ease，SearchInput 右侧搜索按钮
  200ms `motionEaseInOut`（图标前景色同步 `AnimateColor`）。默认 / 禁用状态取色不变，默认静态
  渲染与旧 golden 不变。新增 `MotionInput` / `MotionTextArea` 专用时长/曲线 token 复用。
- 新增 `ant/uiux_motion_test.go` 8 个虚拟时钟像素回归（Button 底色/文字、TextInput、TextArea、
  TextAreaBuffer、NumberInput、SearchInput 按钮 hover 及图标 disabled 切换；中间帧 + 到位 +
  无后续帧）。详细台账见
  `docs/design/16-v1-v2-parity.md` §2 Round 1。

### 动效对齐（Round 2）：Checkbox / Radio / Switch 状态色过渡

- 新增 `internal.MotionCheckbox`（300ms CSS ease）、`MotionRadioRing`（200ms CSS ease）与
  `MotionSwitch`（200ms CSS ease；antd 根 Switch 的 `transition: all` 未指定 timing-function）
  token；Checkbox 方块背景/描边、Radio 外环/圆底、Switch 轨道接入 `ui.ElementTransition`
  颜色过渡。勾/半选中心点颜色及 scale/opacity、Switch 滑块位移/阴影仍为后续几何动效，
  未在本次声称完成。
- `ant/uiux_motion_test.go` 追加 3 个虚拟时钟像素回归（文件累计 11 个）：Checkbox 选中、
  Radio 选中、Switch 打开的首帧/`Advance(80ms)` 末帧实测中间色（±2）/到位色/无挂起帧
  （默认 60Hz 末帧约 66.7ms）；新增
  `internal/motion_test.go` 固定全部 Motion token 的时长与曲线归属。默认静态颜色与旧 golden
  不变。详细范围与边界见 `docs/design/16-v1-v2-parity.md` §2 Round 2。

### 动效对齐（Round 3）：Checkbox 勾/半选点与 Radio 内点几何动效

- Checkbox 勾入场 200ms `EaseOutBack` + 100ms 延迟（Scale 0→1、透明度 0→1），退场
  Scale 100ms `EaseInBack`、透明度的 antd 基础规则 `opacity 100ms` 为默认 ease；半选
  8×8 点缩放 100ms `EaseInBack`、透明度 100ms 默认 ease。v1 用 `AnimateTo→Scale` /
  `AnimateTo→Opacity` 分管理两条曲线（Opacity 自带钳制，避免 `Motion.Opacity` 的超调
  暗帧）；勾/点在状态切换时从当前值补间；勾退场途中重新勾选会先冻结当前值再走
  100ms Delay（CSS transition-delay 语义，避免“先消失再入场”）。静态居中与旧 golden 不变。
- Radio 内点由 `DrawOver` 改为常驻子节点，接 300ms `EaseInOutCirc` 的 Scale/Fade；
  `v0.11.1` 的 Scale 0 为默认 1，隐藏态用 0.01 近似 antd 的 `scale(0)`，退场同为 300ms。
- CheckboxGroup 首次由子项同步主框状态时（上一帧 items 为空 → 第二帧得到初始值）用
  `Jump` 让勾/半选点立即落位；方框仍注册颜色 Transition 但同步帧 `Duration: -1`，
  立即显示又保留记录，避免首帧停在未选和固定时钟空转，同时同步后下一帧立即改状态
  仍走第一次真实颜色补间。
- 新增 `MotionCheckboxCheck/CheckboxCheckExit/CheckboxMixed/CheckboxMarkFade/RadioDot`
  token 及 17 个 token
  时长/延迟/曲线子测；`ant/uiux_motion_test.go` 追加 5 个虚拟时钟像素回归（累计 16 个），
  覆盖 Checkbox 勾入口延迟/中间帧/到位/退场、退场中重勾冻结、半选点入/出、Radio
  内点入/出、组首次同步（mixed / all selected）立即落位及无挂起帧，并修正 Radio
  颜色用例的 settle 时刻（内点 300ms）。范围与边界见
  `docs/design/16-v1-v2-parity.md` §2 Round 3。

### 动效对齐（Round 4）：Switch 滑块位移、阴影与禁用透明度过渡

- 新增 `MotionSwitchHandle` token（200ms `EaseInOutCSS`）；Switch 滑块挂
  `ElementTransition` 的 Position+Shadows（antd handle/`::before` 的 all 200ms
  ease-in-out），并用 `Key` 保持 checked/unchecked children 顺序互换时的节点身份。
  根轨道底色仍是 Round 2 的 200ms CSS ease。带文字选项的滑块位移也有过渡。
- 更正 disabled/loading：antd 的 `.ant-switch-disabled *` 不命中 handle 的
  `::before`，阴影始终保留（v1 之前与 v2 注释误去掉）。恢复所有状态绘制
  handle 阴影；root opacity 的 1↔0.65 改走 200ms CSS ease 的
  `AnimateTo→Opacity`（原静态 `.Opacity(0.65)` 瞬变），禁用/重启用时都补间。
- `ant/uiux_motion_test.go` 追加 2 个虚拟时钟像素回归（累计 18 个）：滑块
  位移/反向/带文字选项，以及 disabled 的 root opacity 渐变与 handle 阴影保留
  （禁用终点 213 顶边 / 200 阴影点）、重启用恢复；Round 2 颜色用例的采样点
  改到轨道顶边内沿避开运动中的滑块。已更新 12 张禁用/加载 Switch 截图基线
  （select-14/15/25 × 四种主题组合）。新增 default / with children / Small
  三子测（Small 实跑）。
  inner 文字滑动、按下 handle 拉伸仍未做（§3 待办）；`internal/motion_test.go`
  升至 18 子测。
  详细范围与边界见 `docs/design/16-v1-v2-parity.md` §2 Round 4。

### 动效对齐（Round 5）：Segmented 状态色、文字过渡与滑动选中 thumb

- 新增 `MotionSegmentedItem`（200ms `EaseCSS`）与
  `MotionSegmentedThumb`（300ms `EaseAntdInOut`）token；`ant.Segmented`
  的非禁用 item 从首帧起接 200ms `ElementTransition` Colors，未选中项 hover
  `FillSecondary`、按下 `Fill`，并排除选中项。默认未选中文字按 antd
  `itemColor=colorTextLabel` 改为 `t.TextMuted`（0.65），hover/pressed/选中
  为 `t.Text`（0.88），用 `AnimateColor` 走 200ms CSS ease（旧实现一律 Text，
  本轮纠正并更新基线）。
- 选中 thumb 改为 `group.Draw` 的独立层（文字之下），用 keyed item 的上一帧
  bounds：首选 `Jump` 落位、选中变化才 `AnimateTo` 300ms `motionEaseInOut`
  滑动（正反向与不同宽度 x+w）；同选中下 Size/密度/labels 宽度变化用几何
  signature + `AnimationFrame` 下一帧 `Jump` 即时重排，不会停旧几何或误播
  300ms。首帧无 bounds 时 `item.Draw` 回退（首两帧逐像素相同）。
- 默认未选中文字色变化的可见结果是 12 张 Segmented 控件截图
  （select-05/29/34 × 4 主题组合）和 4 张 Gallery 组合基线；逐像素核对只有
  标签文字区域变化，已重生成并通过。
- 新增 `ant/uiux_segmented_motion_test.go` 4 个顶层虚拟时钟像素回归
  （`TestUIUXMotion*` 累计 22 个）：hover/pressed 中间色、文字 86→47→29 与
  取消按下恢复；thumb 宽度 50→57→64 及反向、无挂起帧；仅 1 帧启动后立即
  hover/改 selected 仍补间且首两帧相同；Size/密度/labels 单帧即时重排。
  `internal/motion_test.go` 升至 20 个 token 子测。禁用态旧分支、
  Toggle/ToggleGroup 留在 §3 待办；范围见
  `docs/design/16-v1-v2-parity.md` §2 Round 5。

### 动效对齐（Round 6）：Toggle / ToggleGroup 状态色与 200ms 过渡

- 新增 `MotionRadioButton`（200ms `EaseCSS`，antd Radio.Button wrapper 的
  color / background-color / box-shadow 过渡）；`internal/motion_test.go`
  升至 21 个 token 子测。按 antd `transition-property` 严格只补
  color / background-color：Toggle 背景与文字、ToggleGroup 文字用
  `AnimateColor` 走 200ms CSS ease；border-color 与 `::before` 接缝不在
  该属性中，直接取目标色（不沿用 v2 `Colors: true, Shadow: true` 连描边也补间的
  近似）。
- Toggle：选中实底 hover→`HoverColor`、按下→`ActiveColor`；未选中
  hover/pressed 只把文字变主色，修正旧实现误改描边；点击关↔开均补间。
  ToggleGroup（outline）：未选中 hover/pressed 主色文字；选中文字
  `Accent → HoverColor → ActiveColor`，描边与非首项左接缝即时换到同一
  目标色；切换选中时旧描边退灰、新描边即时、新文字淡入。禁用态不改，
  静态默认色与全部 golden 不变。
- 新增 `ant/uiux_toggle_motion_test.go` 2 个顶层、8 个子测的虚拟时钟像素
 回归（`TestUIUXMotion*` 累计 24 个）：Toggle 选中 hover/按下/取消、
  未选中文字 hover/描边保持、点击关→开→关；ToggleGroup 未选中 hover、
  未选中直接按下、选中 hover/pressed/取消、接缝即时取色、真实点击切选的
  文字 80ms CSS ease 中间色与最终色/无挂起帧。v2 的 `ToggleGroupSolid` 与既有 ToggleGroup
  键盘/ARIA/重复点击 OnChange 缺口留 §3。
  详细范围见 `docs/design/16-v1-v2-parity.md` §2 Round 6。

### 交互对齐（Round 7）：ToggleGroup 的 radiogroup / 键盘 / OnChange

- `ant.ToggleGroup` 内部由 `Row + 多项 ToggleBase` 改为 MyGo
  `ui.SegmentedBase(c, selected, n)`：Track 是 role=radiogroup、单一 Tab
  停留点 + 方向键/Home/End roving、`Segment(i)` 为 radio；`OnChange` 改由
  `applyControl` 读取 Changed，仅在实际换项时回调，重复点击当前项不再触发。
  原 outline 外观、颜色过渡、禁用渲染不变。v0.11.1 SegmentedBase 会夹取
  越界 `*selected`，但 v2 不夹、旧 v1 也不夹；ToggleGroup 在 Segment
  构造前恢复原值，保留旧 v1“越界→无选中项”、不改写调用方状态、不回调。
- 新增 `ant/uiux_togglegroup_a11y_test.go` 2 个顶层测试：Tab 顺序
  前→选中项→后→前、Shift+Tab 回选中项；Right 循环/Left/Home/End 改值并
  移动焦点、每步 OnChange +1、ARIA radiogroup/radio Checked 同步、无
  togglebutton role；禁用组跳过 Tab/点击且 Disabled 标志正确；启用/禁用
  组越界 selected 都保持原值、ARIA 全未选、不回调（启用组再点击可恢复
  合法选中并回调）。`TestUIUXMotion*`/token 计数不变；静态 golden 无变化。
- v2 的 `ToggleGroupSolid` 仍未在 v1 暴露；本轮新探到 `ant.Segmented` 仍为
  普通 ButtonBase（role=button、3 个 Tab 点、方向键不改值），登记 §3 留
  独立切片。详细范围见 `docs/design/16-v1-v2-parity.md` §2 Round 7。

### 交互对齐（Round 8）：Segmented 的 radiogroup / 键盘 / OnChange

- `ant.Segmented` 内部由 `ui.ButtonBase` 改为
  `ui.SegmentedBase(c, selected, len(labels))`：整组是 radiogroup、子项是
  radio（Checked 跟随），单一 Tab 停留 + 方向键/Home/End roving；`OnChange`
  改由 Track 的 Changed 触发，仅在实际换值时回调，重复点击已选项不回调，
  Space/Enter 可激活焦点项。原 antd 灰轨道/白 thumb 外观与 Round 5 的
  200ms 颜色/文字过渡、300ms 位移、布局重排全部保留（构造 Segment 前先
  `c.Key` 保持 keyed bounds）。v0.11.1 SegmentedBase 会夹取越界
  `*selected`，但 v2 与旧 v1 都不夹；保存原值并在 Segment 构造前恢复，
  保持“越界 → 无选中项”、不改写调用方状态、不回调。
- 禁用整组的 Disabled/DimDisabled 提前到子项构建前，子 radio 现在正确
  继承 Disabled，显式禁用配色仍照旧（末尾调用幂等保留）。
- 新增 `ant/uiux_segmented_a11y_test.go` 3 个顶层测试：真实点击换值
  +1 且 thumb t=0/150/300ms 仍滑动；radiogroup/radio、Tab/Shift+Tab、
  Right 循环/Left/Home/End、每步 OnChange +1、焦点跟随、重复点击不回调、
  越界保持与点击/Enter/Space 恢复、禁用组三项 Disabled/Tab 跳过/点击无效/
  越界保持。
  `TestUIUXMotion*` 24 个 / token 21 子测不变；静态 golden 无变化。
- 禁用态 item 静态绘制分支等 §3 候选取舍见
  `docs/design/16-v1-v2-parity.md` §2 Round 8 与 §3。

### 动效对齐（Round 9）：Switch 按下 handle 的 -30% 拉伸

- `ant/switch.go::knobEl` 把 handle 拆成固定滑块尺寸的 keyed 外框 + 内层
  face 白底/阴影：`track.Pressed()` 时用既有 `MotionSwitchHandle` 的
  200ms ease-in-out 分别驱动左右 inset 的 `AnimateTo`：关态 inline-end、
  开态 inline-start 目标 knob×30%，faceW=knob+两 inset，逻辑
  `MarginStart(-insetStart)` 实现 LTR/RTL 镜像扩展；
  外层宽/Position 位移不变，不挤轨道文字或布局。disabled/loading（antd
  mergedDisabled）不启动；t0 仍原宽、80ms 中间、200ms 到 1.3×，松开按
  同一曲线 200ms 收回。两 inset 独立补间使松开真实点击时 t0 保持按下末帧、
  不因 on 翻转跳边。face 宽度由 AnimateTo 驱动，不叠 Width Transition，
  只保留 Colors/Shadows 的 200ms 过渡。
- 新增 `ant/uiux_switch_stretch_test.go` 1 个顶层、11 子测：off/on 默认、
  off/on 小号、文字 80ms/200ms bounds 不变、RTL off/on、双向按住→松开
  点击、disabled 不拉伸、loading 不启动帧；
  `TestUIUXMotion*` 24→25，token 子测仍 21，控件截图与 Gallery 基线无变化。
- Switch inner 的 padding/margin 文字滑动仍未做（§3），本轮只补 handle
  按下拉伸。详细范围见 `docs/design/16-v1-v2-parity.md` §2 Round 9。

### 动效对齐（Round 10）：Select 触发器 hover / focus 的 300ms 状态色过渡

- 新增 `internal.MotionSelectTrigger`（300ms `EaseCSS`，antd
  `select/style/select-input.js:104` 的 `.ant-select` 根 `transition: all
  300ms`）；token 子测 21→22。
- `ant/select.go::selectCore` 给触发器挂 300ms
  `ElementTransition{Colors: true, Shadows: true}`：hover 描边
  `#d9d9d9→#4096ff`，focus 主色描边与 2px 10% 焦点阴影 300ms 起落，blur
  同样回基色；同时纠正 focus 原用 `inputStatusColor` hover helper 的
  错色为 `inputStatusBase` active 色（默认 #1677ff），Select /
  SelectGrouped / SelectOf 共享 core 一并生效。默认/禁用/加载静态像素不变；
  修复 focus 色后更新 16 张焦点态截图基线（select-06/32/38/40 × 四主题，
  仅描边/焦点环由旧 hover 色改主色，形状/布局/文字不变），其余不变。
- 新增 `ant/uiux_select_trigger_motion_test.go` 2 个顶层：hover 首帧基色、
  80ms 精确中间色 `149,187,234`→320ms `#4096ff`→移出 80ms
  `132,180,238`→320ms 回 `#d9d9d9`；Tab focus 关自动 FocusRing 后
  80ms `130,173,234`/阴影`244,249,255`→300ms `#1677ff`/阴影
  `231,241,255`→blur 80ms `109,163,238`/阴影`242,248,255`→300ms 回白。
  `TestUIUXMotion*` 25→27。
- 边界：SelectMulti / SelectSearch / Cascader / TreeSelect 触发器仍未做
  （§3）；另记 v1 Select hover 箭头发色与 antd 6.7.2 恒定
  `colorTextQuaternary` 的静态差异未改。详细范围见
  `docs/design/16-v1-v2-parity.md` §2 Round 10。

### 动效对齐（Round 11）：SelectMulti / SelectSearch 触发器 300ms 状态色与焦点光环

- 复用的 `internal.MotionSelectTrigger`（300ms EaseCSS）扩展到
  `SelectMulti` 与 `SelectSearch` 触发器：均挂 `Colors+Shadows`
  `ElementTransition`，不新增 token。
- `SelectMulti` 补 v2 的 `Focused() || open` 状态：主色
  `inputStatusBase` 描边 + 2px 10% 焦点环，hover 用 `inputStatusColor`，
  优先级 focus/open > hover；状态移到 subchildren 之前，`controlStatus`
  纳入 FormItem error。
- `SelectSearch` 外框接入同一 300ms 过渡；focus 改用 `controlStatus` 的
  base 色，hover 覆盖整个 frame（含箭头/内边距），invalid 分支也纳入
  FormItem 状态。
- 新增 `ant/uiux_select_multi_search_motion_test.go` 2 个顶层
  （`TestUIUXMotion*` 27→29、token 22）：SelectMulti hover/focus/blur/open
  （Tab 移走焦点 open 仍保持主色环）与 SelectSearch hover/focus/blur 的
  精确中间色、终点、停帧。两个测试各内含 `status_colors_and_disabled`
  子测：Invalid / Warning / FormItem error（含 Warning 升级 Error）focus
  状态色与光环、FormItem error hover、disabled 不响应、Search 箭头区
  hover。golden 无变化；Cascader / TreeSelect 触发器仍留 §3。详细范围见
  `docs/design/16-v1-v2-parity.md` §2 Round 11。

### 动效对齐（Round 12）：Cascader / TreeSelect 触发器 300ms、focus/open 光环与键盘开合

- 共享 `ant/trigger.go::triggerBox` 挂 300ms `MotionSelectTrigger`
  `ElementTransition{Colors, Shadows}`；状态优先级
  `disabled > FocusWithin() || open > Hovered > 默认`，focus/open 用
  `controlStatus` 主色描边 + 2px 10% 光环，hover 也纳入 FormItem error。
- 触发器加 `RolePopUpButton`、`HasPopup(PopupListBox)`、`Expanded(open)`、
  `Value(text)`；无 AriaLabel 时 `Label(text)`，有 AriaLabel 时 Value 仍保留
  选中值。非禁用 `Focusable().FocusRing(false)`；clear 子按钮移出 Tab 顺序
  （`TabStop(false)`，leaf role 下读屏不可见的子按钮不再被 Tab 落到），指针
  清值仍可用（清值后卸载失焦为旧行为，§3）。`FocusWithin() || open` 维持环；
  Cascader / TreeSelect 传 open
  状态，既有 toggle 对接 Enter/Space 开合；Tab 进浮层后 open 环保持，Esc
  收起并归还焦点。完整方向键导航与打开时文字淡化仍未做。
- 新增 `ant/uiux_cascader_treeselect_trigger_motion_test.go` 2 个顶层
  （`TestUIUXMotion*` 29→31、token 22），每项含 hover/focus/blur/open
  像素时序、keyboard_toggle、status_colors_and_disabled 与
  accessibility_state_and_clear 子测；默认主题新增 top-2/top-3 断言，
  临时移除 FocusRing(false) 会以 `145,202,255` FAIL。8 张
  打开态截图基线（extra-02/04 ×4 主题）由旧 hover 色更新为主色和 10%
  光环，逐像素仅描边/环带变化，其余 golden/gallery 不变。
  详见 `docs/design/16-v1-v2-parity.md` §2 Round 12。

### 静态样式对齐（Round 13）：Select 家族 suffix 箭头色

- antd 6.7.2 `.ant-select-suffix` 启用恒 `colorTextQuaternary`，无
  hover/focus 变色。v1 `Select` / `SelectSearch` 去掉 hover 升成
  `TextTertiary` 的分支；`Cascader` / `TreeSelect` 共享 `triggerBox` 的
  arrow 从 `TextMuted` 改为 `internal.TextQuaternary`；SelectMulti 启用态
  本已正确。
- 独立审查发现禁用 SelectMulti 仍被 `Disabled(true)` 的 MyGo 自动 50%
  整树淡化（箭头 227、底白），与其余四控件的 191 / #f5f5f5 不一。补
  `Disabled(true).DimDisabled(false)`、`FillDisabled` 底、`t.Border` 与
  tag 文字 `TextDisabled`；修后五控件 disabled 一致。
- 新增 `ant/uiux_select_suffix_color_test.go` 顶层 `TestUIUXMotionSelectSuffixStaticColor`
  （`TestUIUXMotion*` 31→32、token 22），5 个启用于测采样标准亮色箭头区最深
  像素：初始 / hover 320ms / Tab focus 320ms 均为 199,199,199；另 5 个
  disabled 子测在 #f5f5f5 禁用底上均为 191。
- 12 张打开态箭头截图基线更新（select-07 与 extra-02/04 ×4 主题），逐像素
  仅右端箭头字形变化（extra 标准29px/紧凑20px，select-07 标准26px/紧凑20px），
  另 4 张 select-22（多选禁用 ×4 主题）随禁用样式改为 #f5f5f5 底、
  FillSecondary tag 与 TextDisabled 文字，箭头解除自动淡化后回到同值；
  标签位置/框体几何不变。Select 系 clear 图标/悬停背景差异仍未改，已记 §3。
  详见 `docs/design/16-v1-v2-parity.md` §2 Round 13。

### 静态/交互对齐（Round 14）：SelectSearch 打开态 SearchOutlined

- antd 6.7.2 `select/useIcons.js` 在 `open && showSearch` 时把 suffix 从
  Down 换 SearchOutlined。`ant/select_search.go` 在 clear 分支后按
  `!disabled && cb.Open()` 画同 12px、同 quaternary 的 Search 图标，
  关闭/禁用仍 Down。独立审查的两条旧边界一并修：allowClear 可见条件
  补非空搜索词（点击只清搜索词不误报 OnChange）；disabled 时
  `cb.SetOpen(false)` 关闭已打开 popup，重新启用不自动重开；AllowClear
  注释同步。复核又发现并修关闭态 query 残留：`!cb.Open()` 时把 query
  同步回 selected（空即 ""），Esc/失焦/禁用后 clear 不再残留、suffix
  回 Down，重开显示全部候选而非旧过滤词。
- 新增 `ant/uiux_select_search_open_icon_test.go` 顶层
  `TestUIUXMotionSelectSearchOpenIcon`（`TestUIUXMotion*` 32→33、token
  22）：关闭 Down 簇约24像素/高6、打开 Search 约42/高10、最深均199；
  Esc 关闭回 Down；另含 `allowclear_search_text` 与
  `disabled_closes_open_popup` 两个子测，覆盖 Esc 清词/回 Down、禁用后
  重开旧查询已清。4 张 `select-07`×4 主题基线
  随之更新（标准57px、
  紧凑36px，仅 suffix 字形区）。其余 golden/gallery 不变；clear 图标
  颜色等待办仍留 §3。独立审查最终 P1/P2/P3=0（两轮补漏 allowClear 搜索
  词、动态禁用关 popup、关闭态 query 同步，并把主测 Esc 前输入纳入）。
  详见 `docs/design/16-v1-v2-parity.md` §2 Round 14。

### 静态/交互对齐（Round 15）：Select 家族 CloseCircleFilled clear 与同槽互斥

- antd 6.7.2 `useAllowClear.js:4,28` 的默认 clear 图标是 12px
  `CloseCircleFilled`（Select/Cascader/TreeSelect 共用；`useIcons.js` 不返回
  clearIcon）；`select/style/index.js:48-87` 给 `.ant-select-clear`
  colorTextQuaternary、hover colorIcon（TextTertiary）、透明背景；clear 可见
  时 `suffix:not(:last-child)` 隐藏。v1 Round14 后仍有：SelectSearch/
  Combobox/Autocomplete 实心圆叉正确但 hover 用 `t.Text`；SelectMulti 无
  hover 色；triggerBox 用 `TextMuted`+`SurfaceHover` 背景；Select clear
  显示时仍画 Down。v2 的 10px 线形 Close 属既有误读，v1 本轮按 antd 对齐，
  未改 v2。
- 修复：`ant/variant.go` 新增 `selectClearIconColor`（Quaternary → hover/
  FocusVisible 的 Tertiary）；7 控件统一用 `clearIcon` 画 12px
  CloseCircleFilled，输入类 `clearControl` 不改；`select.go` clear 分支
  return 隐藏 suffix；triggerBox 去 hover 背景。未新增 token；外框仍流内
  16×16（Select 系 radius2，triggerBox `t.Radius`），Select 隐藏 12px 箭头
  会改文本宽度，几何差记 §3。SelectClearDemo 文案改“清除时隐藏箭头”。
- 审查补漏：`trigger.go` clear 条件补 `!disabled`（旧 HEAD 下
  Cascader/TreeSelect 禁用悬停/触屏仍显示且可清值/OnChange 1；点击处理
  再防御）；7 个 `disabled_` × hover/no_hover 子测。5 个可 Tab 到 clear
  的控件接入 `x.FocusVisible()`，加 5 个 `focus_` 子测。另纠正形状前提：
  初版按 v2 改成线形是错的，核对 antd useAllowClear 后全 7 恢复/改为
  CloseCircleFilled，expected/golden 据实重算。
- 新增 `ant/uiux_select_clear_icon_test.go` 顶层
  `TestUIUXMotionSelectFamilyClearIcon`（`TestUIUXMotion*` 33→34、token
  22）：7 基础 + 7 disabled(×hover/no_hover) + 5 focus；静态最深 191、
  hover/focus-visible 140、内角白底；Select 右侧零箭头暗像素；点击 clear
  清值、OnChange 恰 1 次、clear 消失。最终仅 select-38×4 golden 变化：
  标准 165(亮)/164(暗)、紧凑96，bbox27×12/20×9；select-31 已与 HEAD
  一致，不计 diff；其余 golden/Gallery 不变。
- 边界：clear color/opacity 200ms 过渡、出现/消失/后缀淡入淡出仍未做
  （v1 瞬时）；antd absolute 12×12/insetEnd vs v1 流内16×16几何、全部7
  控件点 clear 后失焦、Select/SelectMulti clear 可 Tab 但不在 AccessAll、
  v2 仍线形均记 §3。clear 显示条件仍按 antd hover/focus/触屏。详见
  `docs/design/16-v1-v2-parity.md` §2 Round 15。

### 静态/交互对齐（Round 16）：Select / Cascader / TreeSelect 打开时已选文字 opacity .25

- antd 6.7.2 `select/style/select-input.js:260-266` 对共享 `.ant-select-content`
  规定打开（`.ant-select-open`）且 `has-value` 时 opacity .25；v2 的
  `select.go` 与 `trigger.go` 已有 `sel.Open()/open → t.Text.Alpha(0.25)`。
  v1 单个 Select 与共享 triggerBox 此前都没有该分支（§3 只登记了
  Cascader/TreeSelect）；本轮补全三项，未改 v2。
- 修复：`ant/select.go` 已选文字色在 disabled 后加 `*selected != "" &&
  sel.Open() → t.Text.Alpha(0.25)`（空值仍 placeholder）；
  `ant/trigger.go` triggerBox 文本色 switch 在 disabled/placeholder 后加
  `case open: color = t.Text.Alpha(0.25)`。`open` 复用既有 openFns 状态，
  占位/禁用优先，关闭回 t.Text；未新增 token、不是新过渡（antd content
  该规则本身无 opacity transition）。
- 新增 `ant/uiux_select_family_open_text_test.go` 顶层
  `TestUIUXMotionSelectOpenText`（`TestUIUXMotion*` 34→35、token22）：
  select/cascader/treeselect 三子测，有值时初始最深31→点击后
  Expanded=true 且 199（300ms 稳定停帧）→ Esc 关回31；旧实现打开仍31
  会 FAIL（无障碍焦点可能落在活动选项上，不断言 Focused）。
- 纳入单 Select 后 16 张打开态 golden 变化：select-06（下拉选择）/32
  （下拉尺寸）/38（可清除下拉）/40（泛型下拉）×4 主题，仅已选文字区；
  select-06/38 标准167/紧凑148、select-32 173、select-40 标准255/紧凑225。
  `TestControlScreenshots` PASS 21.433s、Gallery PASS 1.334s，其余不变。
- 边界：仅补 Select/Cascader/TreeSelect 的 open 已选文字淡化；完整方向键
  导航、选项 200ms 状态色与列面板动效仍未做；该规则只在 single 作用域，
  SelectMulti/multiple 不适用，SelectSearch 的 has-search-value opacity 1
  不淡化；clear 读屏/焦点/200ms 边界见 §3。另记既有观察：Select 打开时
  首次点 clear 只关弹层不清值。详见
  `docs/design/16-v1-v2-parity.md` §2 Round 16。

### 静态/交互对齐（Round 17）：Select 家族 clear 点击后焦点保持/归还

- antd 6.7.2 的 `@rc-component/select@1.12.0` clear 按钮 onMouseDown
  `preventDefault()` 保持输入焦点（同文件 `_select_lazy && triggerOpen &&
  !multiple` 还先收起 single 弹层），onClick 的 `onClearMouseDown` 再调
  `containerRef.current?.focus()`；键盘 Enter/Space 激活也走该 onClick。
  v1 Round 15 后 7 个 Select 家族控件仍是指针点 clear → ButtonBase 获焦
  → 清值后按钮卸载 → 焦点 0（临时探针 7 项均复现）。
- 修复：5 个 clear 渲染点的 `ui.ButtonBase` 加 `KeepFocus()` 阻止
  pointerDown 换焦（`ant/select.go` / `select_multi.go` /
  `select_search.go` / `combobox.go` 含 Autocomplete / `trigger.go` 含
  Cascader 与 TreeSelect）；`x.Clicked()` 清值后分别
  `sel.Trigger.Focus()` / `trigger.Focus()` / `cb.Input.Focus()` /
  `el.Focus()` 把焦点交回控件；triggerBox 改为先 `el.Focus()` 再
  `onClear()`（其内 onChg），对齐 antd 的 `containerRef.focus()` 早于
  `onDisplayValuesChange`。未新增 token、未改 v2、未改 clear 样式。
- 新增 `ant/uiux_select_clear_focus_test.go` 顶层
  `TestUIUXMotionSelectFamilyClearFocus`（`TestUIUXMotion*` 35→36、token
  22、golden diff 0）：19 个子测 = 已聚焦点 clear×7 + 未聚焦悬停点
  clear×7（两组都先在 Press 未 Release 时断焦点未动、值未清，再 Release
  后断值清空、OnChange 恰 1、控件仍/重新聚焦、clear 消失）+
  Tab 聚焦 clear 后 Enter×5（仅 v1 可 Tab 的 5 个；triggerBox 的
  Cascader/TreeSelect 沿用既有 TabStop(false)，antd 6.7.2 原生 clear
  button 默认可 Tab 是 §3 既有差异）；旧 HEAD 的 19 子测全失败
  （14 pointer 先在 Press 未 Release 焦点断言失败、5 keyboard 在
  after-clear 失败）；只删 KeepFocus 时 14 pointer FAIL、只删 Focus 时
  12 子测 FAIL。目标测试单次 PASS 2.31s、`-count=3` PASS 6.331s；
  `TestControlScreenshots` PASS 24.968s、Gallery PASS 0.959s。
- 边界：只补 clear 点击后焦点保持/归还；clear 的 200ms 过渡、12/16px
  几何、AccessAll/Tab 边界仍在 §3。Select 打开时首次点 clear 只收弹层
  不清值仍未修：MyGo `SelectBase.Popup` 的 modal backdrop 抢占命中，且
  `Dismissed()+PointerPosition` 无法区分 pointer 压在 clear 上的 Esc，
  未采用会误清值的取巧实现。详见
  `docs/design/16-v1-v2-parity.md` §2 Round 17。

### 静态/交互对齐（Round 18）：ToggleGroupSolid 实底按钮组

- antd 6.7.2 `radio/style/index.js:421-435` 的
  `.ant-radio-group-solid ...-checked` 选中项主色实底（colorPrimary）、
  反色文字（colorTextLightSolid），hover/active 背景与描边取
  colorPrimaryHover / colorPrimaryActive；wrapper transition 只含
  color / background-color / box-shadow（200ms），border-color 立切。
  v2 已有 `ToggleGroupSolid() ControlOption` 与「按钮组实底」示例，v1
  此前未暴露/实现（§3）。
- 修复：`ant/control.go` 的 controlConfig 加 ToggleGroup 专属
  `toggleGroupSolid bool`；`ant/segmented.go` 导出
  `ToggleGroupSolid() ControlOption`，并在 ToggleGroup 选中项分支加
  solid 底色/反色文字/hover/active 与 200ms `AnimateColor` 背景补间
  （描边即时、未选中/outline/disabled 不变）。使用专属字段，避免
  ButtonVariant/Primary 等此前被 ToggleGroup 忽略的共享选项意外生效；
  未改 v2、未新增 token。
- 新增 `ant/uiux_togglegroup_solid_test.go` 顶层
  `TestUIUXMotionToggleGroupSolid`（`TestUIUXMotion*` 36→37、token 22
  不变）4 子测（最后 1 个含 2 嵌套）：selected hover/pressed/cancel 的
  初始、80ms、到位及停帧，Pressed/CancelPress 后文字仍白；选中切换
  t=0/80ms/320ms 的背景 ease 与描边即时，80ms 新文字不直接跳白；
  未选中 hover 文字 ease、底/边框不变；Primary() / ButtonVariant(Solid)
  不会误启用 solid（选中底仍白）。另做 overlay 变异：跳过 solid 新
  选中文字 AnimateColor 时 80ms 已纯白断言 FAIL。
- 示例/基线：`samples/selectdemo/demo.go` 末尾新增「按钮组实底」
  （RadioButtonSolidDemo，选中「周」，Page ToggleGroup）；新增
  `select-43` ×4 golden，1412→1416（354 示例×4），既有 1412 与 Gallery
  不变；同步 AGENTS.md、README / docs 的 354 示例、1416 基线计数。
  目标测试 `-count=3` PASS 1.828s、截图 PASS 17.217s、Gallery PASS
  1.381s、docsite PASS 5.046s。
- 边界：ToggleGroup 的点击 Wave 仍未做；disabled solid 沿用既有
  disabled 分支（未新增像素子测）；其它控件忽略 ToggleGroupSolid。
  详见 `docs/design/16-v1-v2-parity.md` §2 Round 18。

### 静态/交互对齐（Round 19）：Segmented 禁用态统一 thumb 层

- antd 6.7.2 的 `@rc-component/segmented@1.4.0` 无条件渲染
  MotionThumb（禁用只作用于 item/root）；`segmented/style/index.js`
  disabled 只覆盖 `color:colorTextDisabled`/cursor，不取消 selected
  thumb 的浅色底（light 白、dark #1f1f1f）+ 轻阴影，也不加 border。
  v1 旧 disabled 分支是静态 t.Surface 底 + colorBorder 1px + 选中字
  Text.Alpha(.45)（最深 light154/dark110）并跳过 thumb；v2 已用统一
  thumb + TextDisabled（对齐映射见 `docs/design/16-v1-v2-parity.md`
  §2 Round 19）。
- 修复：`ant/segmented.go` 的 thumb 几何/`thumbReady` 计算去掉
  `!cfg.disabled`；抽 `drawThumbFallback` 供首帧；disabled 分支只设
  `TextDisabled` 与透明底，不再手写 Surface/border/深 alpha；统一
  thumb 继续用 300ms 过渡，outline / 非禁用路径与 token 不动。
- 新增 `ant/uiux_segmented_disabled_test.go` 顶层
  `TestUIUXMotionSegmentedDisabledThumb`（`TestUIUXMotion*` 37→38、
  token22、无新增/减少 golden 总数）：`first_frame_fallback` 子测断
  首帧与第2帧逐像素一致；标准亮色断 thumb 宽64、选中白底、选中
  文字191/未选中184、顶边无旧217 border、左缘阴影242<245，以及
  程序改选中 t0 旧段白/新段非白、300ms 后交换且停帧。旧 HEAD 在新
  测试主文本断言 FAIL（154≠191）。
- 截图：仅 `select-18` ×4 主题变化（standard 1745/3025 changed，
  compact 1327/2058，light/dark，差异在禁用 Segmented 控件内）；
  其余 golden 与 Gallery 不变；`TestControlScreenshots` PASS 17.672s、
  `TestGalleryBaselines` PASS 1.050s；旧 HEAD 红；详见
  `docs/design/16-v1-v2-parity.md` §2 Round 19。
- 边界：disabled 改选只验端点（同机制 150ms 已由启用态 thumb 测试
  覆盖）；dark 由 golden 覆盖无单独像素子测；ToggleGroup Wave/
  Switch inner 等仍留 §3。

### 静态/交互对齐（Round 20）：Segmented 禁用态 cursor 与文字色过渡

- antd `segmented/style/index.js:5-10` disabled item `cursor:not-allowed`，
  `:76-80` 的 item `transition: color 200ms` 在禁用时仍存在。Round 19
  的 v1 disabled 分支提前 `continue`，`tt.Cursor()` 为 0（default），
  运行中切 Disabled 时文字色直接跳，未走 Transition/AnimateColor。
- 修复：`ant/segmented.go` 把 `it.Transition({Colors:true, Duration:
  itemMotion.Duration, Ease:itemMotion.Ease})` 移到 disabled 分支前；
  disabled item 加 `it.Cursor(ui.CursorNotAllowed)`，文字用
  `it.AnimateColor("ant.segmented.item.fg", internal.TextDisabled(t),
  itemMotion)`。提前的 Transition 仍负责 item 背景/边框（antd ::after
  的代理）：悬停中切 Disabled 时背景淡回轨底、回启用再淡入。非禁用路径
  不变、无 token/v2 改动、无 golden 变化。
- 扩展 `ant/uiux_segmented_disabled_test.go` 同一顶层
  `TestUIUXMotionSegmentedDisabledThumb`（顶层数仍 38、token22）：断言
  禁用选中项 hover 的 CursorNotAllowed、hover/press 像素与静止一致且
  selected 不变、CancelPress 后保持，未选禁用项 hover 也 cursor
  not-allowed；`disabled_color_transition`（light/默认 middle）双向
  Toggle 的 191↔31、80ms≈82/140（CSS ease）、240ms 到位停帧（钉住
  200ms）；新增 `disabled_background_transition`：hover 240 →禁用
  240→中间→245、回启用 245→中间→240（钉住 Transition 提前）。
  旧 HEAD 在 cursor 断言 FAIL（0≠CursorNotAllowed）；最终截图
  PASS31.450s、Gallery0.719s、golden diff0。
- 独立审查两轮：首轮发现提前 Transition/200ms 时长/未选 cursor/缓动
  测试缺口及文档口径，修订后两名只读复核 P1/P2=0；去 hoist、300ms、
  cursor 只设选中项三个旧漏网 mutation 均 FAIL。最终全量全绿（ant
  78.524s/samples58.847s/docs33.169s/docsite14.014s/gallery9.012s）、
  目标-count3 PASS33.295s；gofmt/vet/lint/internal-check/diff-check
  全过；motion 顶层38/token22/golden diff0 总数1416 不变。
- 边界：只对齐 Segmented disabled cursor 与文字色 transition；其它控件
  的 disabled cursor 仍未逐一处理，v2 的 cursor 未改；启用 item 的
  antd `cursor:pointer` 仍未对齐（v1 CursorDefault，留 §3）；disabled
  的 `::after` hover 变色被 antd 排除，但过渡仍在，切 Disabled 的
  背景淡出/淡入已测；新状态断言仅 light/默认 middle，无 dark 运行中
  切换像素断言。详见
  `docs/design/16-v1-v2-parity.md` §2 Round 20。

### 静态/交互对齐（Round 21）：Segmented 启用 item cursor:pointer

- antd `segmented/style/index.js:79` 的 `.ant-segmented-item { cursor:
  pointer }` 是基础规则，disabled 才覆盖 not-allowed；v1 启用项仍为
  CursorDefault（Round20 只加 disabled CursorNotAllowed），v2 也未设。
- `ant/segmented.go` 在每个 item 的 Transition 后、disabled 分支前无条件
  `it.Cursor(ui.CursorPointer)`；disabled 的 CursorNotAllowed 继续覆盖，
  回启用自然恢复 pointer，不残留。不改布局/token/v2，无 golden 变化。
- 现有 hover 过渡测试（light、默认 middle/标准密度）断启用未选与选中项
  hover cursor pointer；disabled 背景过渡子测增加 pointer→Disabled
  not-allowed→重新启用 pointer。旧 HEAD 1ea53d0d 两测试均 FAIL
  （cursor=0 want CursorPointer）。顶层仍38、token22。
- 两名只读审查首轮 P1=0；A P2（选中启用项 pointer 无断言）已补断言并
  令“仅未选 pointer” mutation FAIL（行200）；B 的 light/middle 口径已改。
  delta 复核最终 P1/P2=0。最终全量全绿（ant73.459s/samples56.974s/
  docs36.598s/docsite19.662s/gallery10.037s）、目标-count3 PASS40.084s；
  截图33.061s/Gallery0.856s、gofmt/vet/lint/internal-check/diff-check
  全过、motion38/token22/golden diff0 总数1416 不变。详见
  `docs/design/16-v1-v2-parity.md` §2 Round 21。

### 静态/交互对齐（Round 22）：Switch inner padding/margin 文字滑动

- antd 6.7.2 `switch/style` 的 inner 两 span + `padding-inline-*` /
  `margin-inline-*` 200ms ease-in-out 滑动与 inline-block 根宽；v1 旧
  实现只画当前 label，切换时旧字消失、新字瞬移，带字根宽 44（antd45）。
  v2 仍简化布局，本轮只按 antd 补齐 v1。
- `ant/switch.go` 按 antd 公式算 innerMin/Max、标签宽、trackW、contentW、
  shift；root 用自然宽（有字45、小号36、长字69），inner 为 Clip 绝对层
  始终容纳两 label；checked/unchecked x 用两条 `AnimateTo` 200ms
  `MotionSwitchHandle`（EaseInOutCSS）从当前值滑动，knob 加 ZIndex(1)
  盖在文字上；另补 :active 文字微移（默认4、小号2，disabled/loading
  不触发）、点击松开与中段反转换向。无文字开关仍 44/28，未改 token/v2。
- 新增顶层 `TestUIUXMotionSwitchInnerTextSlide`（38→39、token22）11 子测：
  default/small/long/narrow 几何与 80ms 补间、active off/on/small/
  disabled/loading、mixed 不等宽标签、点击松开连续性、中段反转、RTL 镜像。Round9
  `label_stays_put` 改名 `label_active_nudge` 并断 antd 4px 微移。
- golden 仅 `select-26` ×4（light-standard 980 像素 bbox (20,16)-(113,41)；
  dark-standard 811；light-compact 781；dark-compact 683），其余 1412
  与 Gallery 不变，总数1416。旧 HEAD 6956bab8 在新根宽与 active 断言 FAIL。
- 两名只读审查：A 发现 labelW 只取 checked 的 mutant 存活→补
  mixed_length_labels（现 FAIL 45≠69），并指出 CSS reversing-shortening
  未模拟、ZIndex/guard 未锁→按已知边界/防御性写法如实记入 docs；B
  核对旧 HEAD 全红、golden 像素/bbox 与 mutation，并确认临时 probe
  已清理、status 恰9项。delta 复核均 P1/P2=0，可提交。最终全量全绿
  （ant49.218s/samples33.769s/docs20.247s/docsite10.267s/gallery6.184s）、
  target-count3 PASS0.751s、截图17.811s/Gallery0.597s、gofmt/vet/lint/
  internal-check/diff-check 全过、motion39/token22/golden only
  select-26×4/总数1416 不变。详见 `docs/design/16-v1-v2-parity.md`
  §2 Round 22。

### 静态/交互对齐（Round 23）：Select 家族 clear 颜色 200ms ease 过渡

- antd 6.7.2 `.ant-select-clear`（select/style/index.js:72）的
  `transition: color 200ms ease, opacity 200ms ease`；Round15 已对齐
  静态 Quaternary/TextTertiary 端色，v1 hover/focus-visible 变色仍瞬时。
  本轮只补 color 200ms ease 过渡；opacity、出现/消失与 suffix 淡入淡出、
  clear 绝对定位/12×12 仍留 §3，未声称完成。
- `ant/variant.go::selectClearIconColor` 改接持久 host 的
  `AnimateColor("ant.select.clear.color", target, internal.MotionInput())`
  （200ms CSS ease，不新增 token）；7 控件 5 处调用（Select、
  SelectMulti、SelectSearch、Combobox/Autocomplete 共用 comboboxCore、
  Cascader/TreeSelect 共用 triggerBox）在隐藏帧也保持常态目标，所以隐藏
  ≥200ms 停稳后从外部直接移入 clear 仍 191→140（<200ms 从当前中间态
  继续）。门控/点击/焦点/布局不变，未改 opacity/suffix/v2/golden。
- 新增顶层 `TestUIUXMotionSelectFamilyClearColor`（motion 39→40、
  token22）8子测：7 kind hover 进/出 clear t0→80ms≈156/175→200ms
  191↔140 停帧，hover clear 到140后直接移出 root 隐藏400ms、再直接
  移入 clear 同曲线（隐藏帧不喂 baseline 的 mutant 首帧140 FAIL；
  x-host mutant 8子测 PASS、未覆盖，docs 已如实记），Select focus-visible
  同曲线；现有 ClearIcon/ClearFocus 的 Tab 循环等200ms后看140。
- 旧 HEAD d846653e 在7 kind hover t0 即140（应191）与 focus-visible
  t0 FAIL；审查中 B 发现旧 direct-entry 子测不锁隐藏 baseline，已改
  abrupt-leave（隐藏不喂 baseline mutant 现 select 首帧140 FAIL；x-host
  mutant 8子测 PASS、未覆盖）；A/B 复核纠正 x-host 表述、7控件5处调用、
  suffix 行号并补 dynamic AllowClear 边界。最终 P1/P2=0、可提交。
- 最终全量全绿（ant71.225s/samples56.493s/docs28.874s/docsite15.211s/
  gallery7.656s）、三个 Clear 顶层 `-count=3` PASS35.021s、截图22.272s/
  Gallery0.557s、gofmt/vet/lint/internal-check/diff-check全过、
  motion40/token22/golden diff0 总数1416 不变。详见
  `docs/design/16-v1-v2-parity.md` §2 Round 23。

### 静态/交互对齐（Round 24）：Button 与 Switch 交互光标对齐

- antd 6.7.2 Button 根 `.ant-btn` 为 `cursor:pointer`（button/style/index.js:33），
  `.ant-btn-loading` 为 `cursor:default`（:79-82），disabled 的 not-allowed 在
  button/style/variant.js:244-250 后出（index.js:213-223 先 Shared 后 Variant），
  同 specificity 下 disabled+loading 取 not-allowed。Switch 根为 pointer
  （switch/style/index.js:249），loading/disabled（含 * 后代）同为 not-allowed
  （:263-270），所以 Switch loading 不同于 Button loading 的 default。v1 此前
  只有 Segmented/原生链接等设 Cursor，Button/Switch 全落回 CursorDefault。
- `ant/button.go::Button` 在共享 root 上按 disabled→CursorNotAllowed、loading→
  CursorDefault、否则 CursorPointer；`ant/switch.go` 新增包内
  `switchCursor(cfg)`（disabled||loading→not-allowed，否则 pointer），用于
  Switch track root 与 SwitchWithLabel 可点击文字（v1 自有组件；Row Gap 仍
  default）。未改 token/API/颜色/几何/golden/v2，cursor 按帧重设无过渡。
- 新增顶层 `TestUIUXButtonSwitchCursor`（ant/uiux_button_switch_cursor_test.go；
  非 `TestUIUXMotion*`，motion 顶层仍40/token22）4子测覆盖六种外观组合
  （default/primary/dashed/text/link/primary+danger）hover pointer，其中
  default 另验 pressed；Button disabled/loading 与 disabled+loading 优先级；
  Switch 关/开/disabled/loading 及回启用；SwitchWithLabel track/文字/Gap。
- 旧 HEAD 2368397e + 新测 4/4 子测 FAIL cursor=0；Lead 5 个与 A/B 7/9 个
  mutant 全被抓（Button loading 错 pointer/NotAllowed、priority 颠倒；
  Switch loading 错 pointer/default、去 loading 分支；删 label/track Cursor；
  Row pointer→Gap；只 default Button pointer→其它预设等）；独立审查最终
  **P1/P2=0，可提交**，并已补边界（显式 variant/shape/size 未逐一断言、
  pressed 只 default、Switch loading-only 仅 on=true、SwitchWithLabel
  loading-only 只断文字；Switch transition: all 的 cursor 离散性）。最终全量
 全绿（ant92.283s/samples61.452s/docs41.600s/docsite19.685s/gallery7.304s、
  internal1.483s）、目标-count3 PASS 0.700s、截图38.237s/Gallery0.906s、
  gofmt/vet/lint(0 issues)/internal-check/diff-check全过、
  motion40/token22/golden1416 diff0不变。详见
  `docs/design/16-v1-v2-parity.md` §2 Round 24。

### 静态/交互对齐（Round 25）：Checkbox / Radio / Radio.Button 选择族光标

- antd 6.7.2 Checkbox wrapper/内部 checkbox/input（checkbox/style/index.js:33、
  52、95）pointer，wrapper-disabled/checkbox-disabled/input（:180、186）
  not-allowed；Radio wrapper/Radio/input（radio/style/index.js:120、148、180）
  pointer，wrapper-disabled/Radio-disabled+span（:129、205-211、221）
  not-allowed；Radio.Button wrapper pointer（:281）、disabled not-allowed
  （:440）。v1 此前这族全落回 CursorDefault。
- `ant/checkbox.go` 新增包内 `choiceCursor(cfg)`（disabled→not-allowed，否则
  pointer），用于 Checkbox/CheckboxState/CheckboxGroup 主框/Radio 的 root；
  CheckboxGroup 子框沿既有 disabled 传播；`ant/segmented.go` 的 Toggle
  ToggleBase 与 ToggleGroup 每个 item（outline/solid 共用）设之，host Row、
  组容器、空白不设。未改 token/API/颜色/几何/golden/v2，Cursor 按帧重设。
- 新增顶层 `TestUIUXChoiceCursor`（ant/uiux_choice_cursor_test.go；非
  TestUIUXMotion*，motion 顶层仍40/token22）6子测：Checkbox+CheckboxState
  状态/动态 disabled 与互不影响、CheckboxGroup 传播（含 wrap/子列 Gap
  default）、Radio 启用/禁用已选未选及动态切换（含 RadioGroup 行间 Gap）、
  Toggle 选中/未选/disabled、ToggleGroup outline+solid 全 item。旧 HEAD
  04e720b4 + 冻结测试6/6 FAIL cursor=0（:90/176/232/273/322/322）；Lead
  13 个 mutant 全抓；A/B 独立复核（B 15 个中14抓，唯一存活为三项铺满的
  ToggleGroup group.Cursor 等价 mutant）；独立审查最终 P1/P2=0。最终全量
  全绿（ant56.427s/samples42.507s/docs23.447s/docsite12.590s/gallery6.871s/
  internal0.630s）、目标-count3 PASS0.430s、截图20.034s/Gallery2.636s、
  gofmt/vet/lint(0 issues)/internal-check/diff-check全过、
  motion40/token22/golden1416 diff0不变。详见
  `docs/design/16-v1-v2-parity.md` §2 Round 25。

### 静态/交互对齐（Round 26）：Select 家族菜单项与 clear 光标

- antd 6.7.2 `select/style/dropdown.js:86` 的 `.ant-select-item` pointer
  （组标题 :93 default、disabled option :126 not-allowed）；
  `select/style/index.js:70` 的 `.ant-select-clear` pointer。v1 options 无逐项 Disabled
  字段，但 SelectMultiMaxCount 满额未选项是有效 disabled（rc-select 1.12
  OptionList overMaxCount，v1 点击 guard 同条件；已选可移除），所以
  SelectMulti 满额未选 not-allowed、其余选项 pointer。v1 七个
  菜单构造入口（Select/SelectGrouped/SelectOf、SelectMulti、SelectSearch、
  Combobox/Autocomplete，4 处 item 循环）的选项与 5 个 clear 创建点
  （覆盖上述 7 个加 Cascader/TreeSelect，共 9 个公开构造入口）此前均为
  CursorDefault。
- select.go sel.Item 链、select_search.go/combobox.go cb.Item 链各加
  Cursor(ui.CursorPointer)；select_multi.go option 链改接包内
  selectMultiOptionCursor(cfg,*selected,opt)：maxCount>0 且 len>=maxCount
  且未选 → CursorNotAllowed，否则 pointer（已选可移除）；五个 clear 创建点
  （select.go/select_multi.go/select_search.go/combobox.go/trigger.go）x 链
  加同一 Cursor，组标题不设。无 token/Transition/颜色/几何/点击/Access 变更，
  未改 API/golden/v2；trigger 根、show-search text、disabled、multi remove、
  suffix、滚动条 cursor 仍留 §3。
- 新增顶层 `TestUIUXSelectMenuClearCursor`（ant/uiux_select_menu_clear_cursor_test.go；
  非 TestUIUXMotion*，motion顶层仍40/token22）14子测：5 组 menu
  （select/multi/search/combobox/autocomplete，各断两项选项 pointer）+
  menu_multi_max_count（maxCount=1 满额已选 pointer、未选 notallowed、
  点击不新增）+ SelectGrouped 选项 pointer/组标题 default + 7 组 clear
  （7 个 kind）；
  覆盖 7 个菜单构造入口（4 处 item 循环；SelectOf 共用 selectCore 未单独
  直测）与 5 个 clear 创建点/9 个公开构造入口。P3 覆盖备忘见 §2。
- 旧 HEAD 2d1e1947 + 最新 14 子测 14/14 FAIL cursor=0；当前 14/14 PASS。
  A 指出计数 P2（已统一 7 菜单入口/9 clear 构造入口）、B 实测发现
  SelectMultiMaxCount 满额未选 disabled 的 P2（Lead 已修为 notallowed，
  已选仍 pointer）；Lead 14 个与 B 17 个非等价定向 mutant 全抓；独立审查
  最终 P1/P2=0。最终全量全绿（ant92.463s/samples66.515s/docs46.302s/
  docsite28.972s/gallery10.546s/internal2.333s）、目标-count3 PASS0.382s、
  截图18.417s/Gallery0.463s、gofmt/vet/lint(0 issues)/internal-check/
  diff-check全过、motion40/token22/golden1416 diff0不变。详见
  `docs/design/16-v1-v2-parity.md` §2 Round 26。

### 静态/交互对齐（Round 27）：Select 家族触发器根 cursor

- antd 6.7.2 `select-input.js:107` 基础 pointer，`:280-282` show-search
  非 disabled 为 text，`:178-185` disabled 根/input 为 not-allowed；
  Cascader/TreeSelect 也复用 useSelectStyle 的 `.ant-select` 根
  （cascader/index.js:168、tree-select/index.js:125）；AutoComplete 由
  Select combobox mode 渲染（auto-complete/AutoComplete.js:152-159）。
  Select mode="multiple" 默认 showSearch=true（antd select/index.js:183；
  rc-select useSearchConfig.js:24 在 multiple && undefined 返回 true；
  BaseSelect/index.js:457 加 -show-search），所以 SelectMulti root 也为 text。
  v1 此前 Select/SelectMulti root 全为 default；SelectSearch/Combobox/
  Autocomplete 输入区即使 disabled 仍 CursorText、frame 边距/尾为 0，
  Cascader/TreeSelect root 也为 0。
- select.go 新增 `selectTriggerCursor(cfg, searchable)`（disabled→notallowed，
  searchable→text 否则 pointer），用于 9 个公开构造入口的 trigger root：
  selectCore 的 sel.Trigger（Select/SelectGrouped/SelectOf，false）、
  SelectMulti trigger（true，multiple 默认 showSearch）、SelectSearch 与
  Combobox/Autocomplete 的 frame + cb.Input、triggerBox 的 el（Cascader/
  TreeSelect，false）。Clear 子按钮 pointer 仍覆盖；
  suffix 继承根。未改 token/Transition/颜色/几何/点击/Access/API/golden/v2。
- 新增顶层 `TestUIUXSelectTriggerCursor`（ant/uiux_select_trigger_cursor_test.go；
  非 TestUIUXMotion*，motion顶层仍40/token22）21子测：7 kind ×
  enabled/disabled（14）断 root/输入/左右尾 cursor（multi=text，其余非输入
  kind=pointer，search-like=text），7 个 toggle 断动态
  disabled→notallowed→回启用。SelectMulti 标签 remove、滚动条等仍留 §3。
  旧 HEAD 28c7bd9f 源码 + 最新 21 子测 21/21 FAIL（:148×14、:168×4、
  :173×3，cursor=0/disabled 残留 text=2）；最终 21/21 PASS、
  -count=3/-count=20 PASS；两名独立审查最终 P1/P2=0（A 发现并已修
  SelectMulti multiple 默认 showSearch=true → CursorText 的 P1；B
  独立复核测试/mutation 全抓；suffix 未单测等边界见 §2）。全量/静态/
  截图验证见 docs §2 Round 27。详见
  `docs/design/16-v1-v2-parity.md` §2 Round 27。

### 静态/交互对齐（Round 28）：SelectMulti 标签移除按钮 cursor 与禁用可见性

- antd 6.7.2 `select-input-multiple.js:89-97`
  `.ant-select-selection-item-remove { cursor:pointer }`；rc-select
  `MultipleContent.js:109` `closable=!disabled&&!itemDisabled`，:77-83
  仅 closable 时渲染 remove。v1 此前启用/禁用 `移除 北京` 14×14 按钮
  中心 cursor=0（Round27 根 CursorText 被 clickable 断链），禁用仍显示
  无效移除按钮。
- `ant/select_multi.go` 启用移除按钮加 `CursorPointer`，且仅
  `!cfg.disabled` 创建按钮；禁用只保留标签文字。点击移除仍更新 selected
  不打开浮层。未改 API/token/Transition/颜色/v2；禁用标签因移除按钮
  自然收缩（4 张 golden 更新），Dropdown 滚动条仍留 §3。
- 新增顶层 `TestUIUXSelectMultiTagRemove`（ant/uiux_select_multi_tag_remove_test.go；
  非 TestUIUXMotion*，motion顶层40/token22）4子测：enabled pointer（两
  标签中心/左1px、离开 default、trigger 根仍 text）、disabled 移除按钮
  与文案消失且保留标签/selected、启用↔禁用往返、点击移除更新值且
  Expanded=false。更新 `select-22-*` 4 张 disabled golden（其余 1412
  张不变）。旧 HEAD b570d086 源码 + 新测 3 FAIL/1 PASS（:63/:95/:118，
  click 旧版本就通过）；当前 4/4 PASS，-count=3 与两名审查 -count=20
  PASS。Lead 5 个与 A 8 个、B 6 个定向 mutation 全抓；两名独立审查
  最终 P1/P2=0（A 的 CHANGELOG 顺序 P2/几何措辞 P3 已修；B P3 空
  ButtonBase 只由 golden 门禁抓住，已记边界）。全量全绿（ant92.101s/
  samples57.296s/docs33.608s/docsite20.724s/gallery11.339s/
  internal1.317s）、截图20.584s PASS、gofmt/vet/lint(0 issues)/
  internal-check/diff-check 全过、motion40/token22/golden1416（4 张
  select-22 更新）。详见 `docs/design/16-v1-v2-parity.md` §2 Round 28。

### 静态/交互对齐（Round 29）：Pagination cursor 与整器 disabled 传播

- antd 6.7.2 `pagination/style/index.js:326、333、421` 页码项/prev/
  next/jump pointer；`:12-56` 整器 `-disabled` 和 rc-pagination
  `Pagination.js:395-400、419-424` 首末页单边箭头 `-disabled` 为
  not-allowed。v1 此前页码/箭头 cursor 全 default(0)、Access
  Disabled=false；PaginationDisabled 仅 guard 回调，pageSize Select
  仍 pointer、quickJumper 可聚焦并真实改页。TextInput disabled 时
  MyGo editable 自动 text，antd `input/style/variants.js:7-16` 要求
  not-allowed。
- `ant/nav.go` 新增 `paginationCursor(disabled)`；Pagination 页码项与
  prev/next 按钮加 `Disabled(disabled).DimDisabled(false)` 与该 cursor；
  `PaginationPageSize` Select、`PaginationQuickJumper` TextInput 传
  `Disabled(cfg.disabled)`，OnSubmit 加 cfg.disabled guard；
  `ant/input.go` TextInput 禁用分支给内层 `inp.Cursor(ui.CursorNotAllowed)`
  与外框 `el.Cursor(ui.CursorNotAllowed)`（初审仅设内层时外框
  padding 仍 default，已补）；测试加外框 left/right/top padding
  三点断言。未改 token/Transition/颜色/几何/API/v2，golden 1416 张不变。
- 新增顶层 `TestUIUXPaginationCursor`（ant/uiux_pagination_cursor_test.go；
  非 TestUIUXMotion*，motion顶层40/token22）3子测：enabled_pages_and_arrows
  （page1..5/42、prev/next center + Bounds.X+1 pointer）、
  arrow_boundaries（第1页 prev notallowed/Disabled、next pointer；翻到第42页
  反转）、options_enabled_disabled_toggle（total100 + ShowTotal/PageSize(10)/
  QuickJumper：启用 page1 pointer、`10 条/页` pointer、快跳 text；整器disabled
  后可见页/两箭头/Select/输入全 notallowed + Disabled=true、Select 不展开、
  快跳输入3不生效；重新启用 cursor 恢复，仍在第1页 prev 保持 notallowed）。
  静态「•••」非 antd 可点击 jump；普通 TextArea/NumberInput/眼睛按钮
  cursor 未做，均记边界。Select dropdown 滚动条核查（v1 无滚动容器、
  MyGo scrollbar 固定 default）见 §3。旧 HEAD 8c1f9129 + 最新 3 子测
  3/3 FAIL（:73/:84/:109）；当前 3/3 PASS、-count=3 1.445s/-count=20
  6.348s PASS。Lead 13 个定向 mutation（含内/外 cursor 分离）与两名
  审查复跑全抓；A 发现只设内层时外框 padding default 并已补 el
  cursor+padding 断言（delta mutant :138/:118 抓），B 复核；最终
  P1/P2=0。P3 边界（直接 .Disabled(true)/祖先 disabled、动态禁用的
  条件式焦点、.DimDisabled(false) 由28张golden抓、OnSubmit guard
  防御性、TextArea/NumberInput/眼睛未做）已记 §2。全量全绿（ant96.188s/
  samples61.759s/docs31.204s/docsite18.066s/gallery8.801s/
  internal2.115s）、gofmt/vet/lint(0 issues)/internal-check/
  diff-check 全过、motion40/token22/golden1416 不变；回填后 docs 两包
  PASS。详见 `docs/design/16-v1-v2-parity.md` §2 Round 29。

### 静态/交互对齐（Round 30）：文本输入类内部交互 cursor

- antd 6.7.2 `input/style/index.js:307-322` clear-icon pointer；
  `:411-431` password-icon 启用 pointer / disabled wrapper not-allowed；
  Search 按钮（input/Search.js:134-146）沿用 antd Button pointer /
  disabled not-allowed；`input-number/style/index.js:133-137`
  disabled input not-allowed、`:145-165` action pointer / 达上下限
  `*-action-*-disabled` not-allowed。`input/style/variants.js:7-16`
  （outlined 应用点 :60-61；group-addon disabled :114-117；borderless
  :159-162）disabled 根和内部 input/textarea 都 not-allowed。v1 此前探针：
  TextArea/NumberInput disabled 内层 text(2)、外框 padding 0；
  Password 眼睛与 Search 按钮 0/0；输入类 clearControl 0；NumberInput
  steps 0（disabled 时 steps/clear 不渲染）。
- `ant/input.go` 新增 `inputActionCursor(disabled)`；用于 PasswordInput
  眼睛（applyOptions 读取 cfg.disabled）、SearchInput 搜索按钮、
  NumberInput steps（按 exhausted）；`clearControl` 按钮统一
  CursorPointer；TextArea disabled 分支设内层 inp + 外框 el
  CursorNotAllowed；showCount 的禁用列设 `col.Cursor(NotAllowed)`；
  `addonBox` disabled 时设 `Cursor(NotAllowed).Disabled(true).DimDisabled(false)`
  （addon 是 frame 兄弟，不继承）；NumberInput disabled 分支设 inp +
  frame。未改 token/Transition/颜色/几何/API/v2，golden 1416 张不变。
- 新增顶层 `TestUIUXInputFamilyCursor`（ant/uiux_input_family_cursor_test.go；
  非 TestUIUXMotion*，motion顶层40/token22）7 顶层子测（textarea_disabled
  再嵌 enabled/disabled，共9命名子测）：textarea+ShowCount enabled text/
  clear pointer/count cursor Default0 (:92)；disabled center+外框X±1+
  count notallowed/Disabled/无clear，并另建无ShowCount tester查
  el.Cursor 外框 (:127)；password_eye 启用显示→隐藏 pointer、禁用显示
  notallowed；disabled_addons 的 TextInput/Password 前后 addon 节点
  Disabled=true+notallowed、密码眼睛 notallowed；search_button 启用
  pointer+输入 text、禁用都 notallowed；clear_buttons 三输入 clear 中心/
  X+1 pointer（独立Tester，NumberInput先hover取当前bounds）；number_disabled
  内层+外框 notallowed/Disabled/hover无按钮；number_steps value5 上下
  pointer、0 时 up pointer down notallowed、10 反转。边界：steps 无
  aria-label/aria-disabled、未覆盖的启用外框 padding default、Buffer skins
  的 clear 顺带 pointer/disabled 未做、只走 ant.Disabled()选项路径；
  旧 HEAD 215c1dd4 + 终稿346行测试：7顶层全FAIL、textarea嵌套两态
  各FAIL（:87/:95/:147/:179/:220/:272/:285/:333）；当前PASS、-count3
  0.873s/-count20 2.336s；Lead 17 mutation全抓，A/B独立复核。A初审
  P2两项（disabled ShowCount count row、disabled addon cursor/Disabled）
  已修并加断言；B发现两项测试敏感度缺口（col掩蔽el、showCount无条件）
  已补无ShowCount tester(:127)与enabled Default0(:92)后抓回；终稿复核
  最终P1/P2=0。全量全绿（ant88.249s/samples62.033s/docs41.449s/
  docsite23.661s/gallery10.371s/internal3.058s）、gofmt/vet/lint0/
  internal-check/diff-check过、motion40/token22/golden1416不变；回填后
  docs两包PASS。详见 `docs/design/16-v1-v2-parity.md` §2 Round30。

### 静态/交互对齐（Round 31）：Tabs 页签 cursor

- antd 6.7.2 `tabs/style/index.js:526-537` `.ant-tabs-tab` 启用 pointer，
  `:596-598` `&-disabled` not-allowed；rc-tabs 2.0.0 `TabNode.js:74-75`
  禁用页签 `aria-disabled=true`、`tabIndex=null`（点击入口 disabled 时
  return）。v1 此前 line/card/vertical 三 layout 所有页签 cursor 0、
  Disabled 页签 Access.Disabled=false（仅 tabColor 手写禁用色和点击 guard）。
- `ant/tabs.go` 新增 `tabCursor(disabled)`；三个 builder 的 ButtonBase
  都加 `.Disabled(it.Disabled).DimDisabled(false).Cursor(tabCursor(it.Disabled))`；
  保留手工禁用色、hover guard、Clicked guard。未改 token/Transition/
  颜色/几何/API/golden/v2，1416 张 golden 不变。
- 新增顶层 `TestUIUXTabsCursor`（ant/uiux_tabs_cursor_test.go；非
  TestUIUXMotion*，motion顶层40/token22）232行 4 顶层子测：
  line/card/vertical 的启用/选中+图标/禁用页签 Access.Disabled 与
  Access.Focusable、cursor 中心/X+1/右缘/顶底 padding、nav 空隙 Default；
  Tab 四次序「常规→日历→常规→日历」跳过禁用；三layout selected=2 的
  「选中本身禁用」tester（cursor NotAllowed/Disabled/Focusable=false，
  中央 1/2×1/2 最暗 R<=200；line/vertical 191、card 187，去掉
  DimDisabled(false) 为 220–223）；dynamic_and_click 运行中翻转 Disabled、
  点禁用不改 selected/onChange、重新启用后点击切换，选中/静态禁用 cursor
  保持。边界：v1 无 overflow dropdown/removable/add，antd
  :187/:203/:215/:582/:797 未对应；TabsSize/TabsCentered 共用 builder；
  只走 TabItem.Disabled 路径（链式/祖先 Disabled 未接入，祖先下 cursor
  pointer 未对齐；禁用页签退出 Tab 序/不可 focus 是预期传播）。
  旧 HEAD ff7fa249 + 终稿 232 行测试 4 顶层全 FAIL（:117×3/:202）；当前
  PASS、-count3 0.383s/-count20 0.634s；Lead 21 定向 mutation 全抓
  （三 builder no-cursor/no-disabled/always-pointer/no-dimdisabled、
  helper 双错向、nav/vertical 根 pointer；B 初审 P2 3 项测试敏感度：
  all-AccessDisabled、active-disabled-else-pointer、DimDisabled(active)、
  反向 DimDisabled(!active)、line inner-col cursor 全部抓回）；A 初审
  P1/P2=0，B 初审 P2=3、只补测试后 A/B 终稿复核 P1/P2=0。全量全绿
  （ant98.904s/samples66.084s/docs22.139s/docsite18.225s/gallery7.735s/
  internal1.929s）、gofmt/vet/lint0/internal-check/diff-check过、
  motion40/token22/golden1416不变；回填后 docs 两包 PASS。
  详见 `docs/design/16-v1-v2-parity.md` §2 Round 31。

### 静态/交互对齐（Round 32）：Dropdown / ContextMenu / Breadcrumbs 菜单项 cursor

- antd 6.7.2 `menu/style/index.js:23-64` 的 `.ant-menu-item, .ant-menu-submenu-title`
  启用 pointer、`-item-disabled / -submenu-disabled` not-allowed；
  `dropdown/style/index.js:201-234` 的 `.ant-dropdown-menu-item` pointer、
  `&-disabled` not-allowed（hover 也）。v1 此前 Dropdown 的 MenuItem row
  cursor 全 0、Disabled 行 Access.Disabled=false/Focusable=true；
  ContextMenu 的 m.Item() 行 cursor 全 0；Breadcrumbs Menu 自绘项普通/禁用
  cursor 均 0。Dropdown 触发 Button 已在 Round24 对齐，本轮未改。
- `ant/nav.go` 新增 `menuItemCursor(disabled)`；Dropdown row 加
  `.Disabled(it.Disabled).DimDisabled(false).Cursor(menuItemCursor(it.Disabled))`，
  保留手工禁用色/hover/Clicked guard。Breadcrumbs 传
  `ui.PopoverMenuOptions{Item: func(item ui.Element)}`：MyGo 只把菜单禁用
  标成 AccessDisabled/unavailable（item.IsDisabled() 也 false），按 MyGo
  0.11.1 popovermenu.go:1357-1359 对每个非分隔菜单行按构建顺序调用一次的
  回调，用非分隔 MenuItem.Disabled 列表+本帧 seen 映射后设 cursor。
  `ant/overlay.go` ContextMenu 的 m.Item() 行加 `.Cursor(ui.CursorPointer)`。
  未改 token/Transition/颜色/几何/API/golden/v2，1416 张 golden 不变。
- 新增顶层 `TestUIUXMenuItemCursor`（ant/uiux_menu_item_cursor_test.go；非
  TestUIUXMotion*，motion40/token22）264 行 4 顶层子测：dropdown_items
  （编辑 pointer/Disabled=false/Focusable=true、归档 notallowed/Disabled=true/
  Focusable=false、删除 Danger pointer；cursor center/X+1/右缘/顶底；
  禁用中央最暗 R 180–200：基线191、缺 DimDisabled(false) 223、删禁用 fg 31；
  separator gap Default；禁用点击不选不关）；context_menu_items（RightClick；
  重命名/删除 pointer、panel padding Default、点击仍选择）；breadcrumb_menu_items
  （RightClick「入口」Menu：普通/Danger pointer、选项乙 notallowed/
  Disabled=true/Focusable=false、separator Default、禁用不选、启用选择）；
  dropdown_dynamic（运行中 Disabled 翻转 cursor/Access/点击，重新启用后
  选择并关闭，固定禁用 notallowed）。边界：Breadcrumb 顺序映射依赖 MyGo
  0.11.1 popovermenu.go:1357-1359 的 Item 回调顺序（当前平铺 MenuItem
  无 submenu；升级须重测）；ContextMenuItem 无 Disabled API；
  Dropdown 无 submenu；禁用点击 guard 保留，启用行键盘语义未改、禁用行
  按 Disabled 传播变 Access.Disabled=true/Focusable=false 是有意对齐；
  B 发现既有 out-of-scope：BreadcrumbItem godoc 写「悬停弹出菜单」而实际
  悬停不打开、RightClick 才打开（旧 HEAD 同），未改后续另案。
  旧 HEAD 0fdc35eb + 终稿 264 行测试 4 顶层全 FAIL（:100/:141/:185/:230）；
  当前 PASS、-count3 1.373s/-count20 6.162s；Lead 23 个最终源码 mutation
  全抓（helper 2、Dropdown 10、ContextMenu 4、Breadcrumb 7）；A 初审 P2
  指出 Breadcrumb 可按公开 Item 回调顺序映射实现，Lead 实现并加子测；B
  初审指出删禁用 fg 的 mutant 存活，改像素阈值 180–200 后抓回；A/B 终稿
  复核 P1/P2=0（A 独立 10 mutation、B 独立 29 mutation 全抓）。全量全绿
  （ant98.938s/samples67.071s/docs48.497s/docsite34.792s/gallery7.380s/
  internal0.812s）、gofmt/vet/lint0/internal-check/diff-check 过、
  motion40/token22/golden1416 不变；回填后 docs 两包 PASS。
  详见 `docs/design/16-v1-v2-parity.md` §2 Round 32。

### 静态/交互对齐（Round 33）：Carousel arrows / dots cursor

- antd 6.7.2 `carousel/style/index.js:97-110` 的 `.slick-prev/.slick-next`
  pointer；`:203-217` 的 slick-dots `li::after` 与 `:218-230` 的 `li button`
  pointer（裸 li 无）。v1 Carousel 的 arrows 是 page 两侧 32×32 ButtonBase
  （CarouselArrows、len(pages)>1）；dots 默认开启（CarouselDots(false)
  可关）是外层 16×12 命中区 ButtonBase、内层视觉 16×3 胶囊；改前 cursor
  全 default(0)、Disabled=false/Focusable=true。v1 无 disabled API /
  slick-disabled；arrows 循环切页。
- `ant/carousel.go` 的 arrow ButtonBase 链在 `.Label(label)` 后加
  `.Cursor(ui.CursorPointer)`，dot ButtonBase 链在 Label 后同样加
  `.Cursor(ui.CursorPointer)`；根 pointer 覆盖整个命中区。未改动画/点击/
  样式/API/几何/token/Transition/golden/v2，1416 张 golden 不变。
- 新增顶层 `TestUIUXCarouselCursor`（ant/uiux_carousel_cursor_test.go；非
  TestUIUXMotion*，motion40/token22）174 行 3 顶层子测：arrows_and_dots
  （默认 dots+arrows 的五个节点 Disabled=false/Focusable=true + center/
  X+1/右缘/顶底 pointer；dots 间隙 Default；page 内容区 bounds.X-20 与
  文字中心 Default；点下一页→index1/页二内容，点第3页→index2，点上一页
  →index1，每次 checkAll 五节点仍 pointer）；dots_only（无 arrows 默认
  dots 三点 pointer、无箭头节点）；arrows_only（Dots(false) 两箭头
  pointer、无 dot）。边界：无 Carousel disabled API/slick-disabled；
  arrows/dots 仅 len>1；dots gap Default 是 v1 本地不可点几何，antd
  button::after 负 inset 会扩进 gap 并继承 pointer，非同构（未改几何）；
  其它控件仍见 §3。
- 旧 HEAD 704af3e1 + 终稿 174 行测试 3 顶层全 FAIL（:85/:147/:168）；当前
  PASS、-count3 1.296s/-count20 4.424s；Lead 15 个最终源 mutation 全为
  断言抓（arrows/dots no-cursor/恒notallowed、仅 label、仅 inner、仅
  active、仅一侧、dots row/host pointer、page/content/content 文字子包裹
  pointer、dots i>=index、最后一页撤 next）；A 初审 P1/P2=0（P3 文字中心
  未测、li/button 措辞不精确、gap 属本地几何），B 初审 P1/P2=0（P3 条件式
  mutants 存活），Lead 补 assertion/措辞后 A/B 新 hash 终稿 P1/P2=0
  （B 独立 15 mutation 全抓、A 独立4 key mutant全抓）。全量全绿（ant97.492s/
  samples68.929s/docs80.442s/docsite37.304s/gallery7.169s/internal1.052s）、
  gofmt/vet/lint0/internal-check/diff-check 过、motion40/token22/golden1416
  不变；回填后 docs 两包 PASS。详见 `docs/design/16-v1-v2-parity.md`
  §2 Round 33。

### 静态/交互对齐（Round 34）：Collapse 家族 header cursor

- antd 6.7.2 `collapse/style/index.js:62-73` 的 `.ant-collapse >
  .ant-collapse-item > .ant-collapse-header` cursor:pointer。v1 Collapse 的
  head 是整块 ButtonBase（arrow Icon + Header Text + padding），点击展开/
  收起；改前 normal/ghost/accordion header cursor 全 default(0)、
  Disabled=false/Focusable=true，内容区 cursor 0。v1 另有独立单项
  `ant.Collapsible` 与 `ant.Accordion/AccordionItem`（native.go:200/268/291），
  共享 `collapsibleHead`（native.go:222-238），改前同为 default，本轮一起
  覆盖。边界：v1 CollapseItem 没有 Disabled 属性，v1 没有 antd Collapse
  的 collapsible 选项；antd :114-129 collapsible-header 与 :179-183
  item-disabled 规则无对应节点。
- `ant/collapse.go` head ButtonBase 链在 `Background(internal.FillAlter(t))`
  后加 `.Cursor(ui.CursorPointer)`；`ant/native.go` 共享 collapsibleHead 在
  `AlignItems(ui.Center)` 后加同样 cursor。根 pointer 覆盖标题/箭头/整块
  padding。未改展开/手风琴/ghost/动画/颜色/几何/API/token/Transition/golden/
  v2；1416 张 golden 不变。
- 新增顶层 `TestUIUXCollapseCursor`（ant/uiux_collapse_cursor_test.go；非
  TestUIUXMotion*，motion40/token22）259 行 6 顶层子测：
  normal_toggle_and_content（normal 两 header Disabled=false/Focusable=true +
  center/X+1/右缘/顶/底五点 pointer、基础内容中心/X-10 Default；收起后
  checkHeader；展开高级 header pointer + 内容 Default）；ghost（两 header
  pointer、内容 Default）；accordion（两 header pointer、内容一 Default；
  点第二项 40 帧内 FramePending=false、仅内容二可见，两 header pointer、
  内容二 Default）；collapsible_native（CollapsibleDefaultOpen 的 header
  五点 pointer/内容 Default，点 + Advance 600ms + Frame 收起、header 仍
  pointer，再点展开并检查内容 Default——重开后未再 checkHeader，docs
  已明示）；accordion_native（甲 DefaultOpen、乙初始隐藏，两 header
  pointer、甲内容 Default；点乙 + Advance 600ms + Frame 两者可见、乙
  内容 Default）；controlled_and_nil_content（CollapseActiveKeys(&keys)
  受控 + Content:nil 无内容项：两 header pointer、基础内容 Default；点后
  header 仍 pointer 且 keys 含它）。
- 旧 HEAD 3d4c760a + 259 行 test 6 顶层全 FAIL（:86/:124/:140/:171/:209/:240）；
  当前 PASS、-count3 0.880s/-count20 1.521s；Lead 22 个最终源 mutation 全
  为断言抓（Collapse 13 个 + native 9 个；含 Content nil :241、
  activeKeys nil :240、ghost/defaultOpen-only 形态等）。A 独立：6 子测
  PASS、-count20 2.518s、ant 114.496s、只回退 native 只红 :171/:209；
  B 独立：6 子测 PASS、-count20 3.964s、ant 44.655s、20/20 mutant 全抓。
  B 指出 docs 原稿“重开后 header 仍 pointer”不实，已改为如实披露并复核
  关闭；A/B 259 终稿 **P1/P2=0**（P3 仅可选加固：重开补 checkHeader、
  40 帧 loop 未 t.Fatal FramePending、Advance 只断言内容切换）。
- 最终验证：259 行 test `08853803...1175`、collapse `C7DC2B78...588A`、
  native `432E31D0...DE8B`。最终 `go test -count=1 ./...` 全绿
  （ant111.616s/samples68.441s/docs/tutorial32.243s/tools/docsite17.022s/
  gallery8.617s/internal1.487s）；gofmt/vet/lint0/internal-check/diff-check
  过、motion40/token22/golden1416 不变、v2 clean@9dbf0bc2；回填后 docs
  两包复跑 PASS。详见 `docs/design/16-v1-v2-parity.md` §2 Round 34。

### 静态/交互对齐（Round 35）：Alert / Modal / Drawer / Tag 关闭按钮 cursor

- antd 6.7.2 `alert/style/index.js:160-168` 的 `.ant-alert-close-icon`、
  `modal/style/index.js:129-146` 的 `.ant-modal-close`、
  `drawer/style/index.js:145-163` 的 `.ant-drawer-close`、
  `tag/style/index.js:42-46` 的 `.ant-tag-close-icon` 均显式 cursor:pointer。
  v1 四处都是 ui.ButtonBase（Label(loc().Close)，朗读名「关闭」）：
  feedback.go 的 Alert x/Modal x、drawer.go 的 closeBtn、display.go 的
  Tag x；改前中心 cursor default(0)、Disabled=false/Focusable=true，
  标题/文本/内容 Default。边界：v1 四处无禁用关闭 API、v1 Tag 无 checkable
  tag；antd Alert/Tag disabled close not-allowed 与 Modal/Drawer `:disabled`
  pointer-events:none 无对应状态；Notification/Image preview 等其它关闭
  形态未覆盖。
- 四处链尾加 `.Cursor(ui.CursorPointer)`；根覆盖 MyGo 矩形命中区（Radius
  只绘制裁剪、不参与命中，四角透明仍 pointer/可点击，不声称 antd 圆角
  裁剪）。未改打开/关闭、回调、动画、颜色、几何、API/token/Transition/
  golden/v2；1416 张 golden 不变。
- 新增顶层 `TestUIUXCloseButtonCursor`（ant/uiux_close_button_cursor_test.go；
  非 TestUIUXMotion*，motion40/token22）472 行 12 顶层子测（嵌套：Alert
  4 类型、Tag 9 配色、Alert banner×showIcon 4 配置、theme_density_matrix
  4 主题×4 组件）：前 6 子测覆盖 Alert/带描述/banner+无图标/Tag/Modal/
  Drawer 的五点 pointer、Default、点击与回调；后 6 子测加 Alert 4 类型、
  Tag 7 语义色+preset+custom、4 布尔配置（含无回调）、Modal no cancel+
  ModalWidth60+无 OnCancel、DrawerWidth60、Light/Dark×standard/compact
  四组件。Modal 首帧 0ms/100ms（pending true）与 600ms；Drawer 107ms
  早期可见（W≈8.78）/150ms 中段/600ms 稳定均 pointer；Alert 标题 X-16
  图标区/描述 Default、Alert/Modal/Drawer 关闭后原关闭点复位 Default。
- 旧 HEAD 02819e4a + 472 行 test 12 顶层全 FAIL（85,121,142,164,186,228,
  275,306,351,379,405,429,440,452,465）；当前 -count3 1.781s/-count20
  10.749s；Lead 40 个最终源 mutation overlay 全部断言抓（四组件
  no/notallowed/icon-only/host/head/content、dark×4、Alert type、Tag 色、
  Modal scale>0.995、Drawer slide<0.5 与 slide<50 107ms、callback、
  width、showCancel、Alert 布尔门控、description/badge 纯泄漏
  :123/:95）。A 初审 466 版 3 项 P2 均扩测关闭，补 107ms 后
  **P1/P2/P3=0**；B 466 版 **P1/P2=0**、472 增量独立复跑 **P1/P2=0**
  （余 8 个组合维度门控为可选 P3）。
- 最终验证：test `5B088F1F...1ECE`、display `2CBD6416...30AE`、
  drawer `0254DA04...14BC`、feedback `3A951FDF...46DB`。最终
  `go test -count=1 ./...` 全绿（ant75.648s/samples51.900s/
  docs/tutorial30.035s/tools/docsite18.668s/gallery7.351s/internal0.325s）；
  gofmt/vet/lint0/internal-check/diff-check 过、motion40/token22/
  golden1416 不变、v2 clean@9dbf0bc2；回填后 docs 两包复跑 PASS。
  详见 `docs/design/16-v1-v2-parity.md` §2 Round 35。

### 静态/交互对齐（Round 36）：Rating 星标 cursor

- antd 6.7.2 `rate/style/index.js:9-13` 的 `.ant-rate-star` cursor:pointer；
  :80-84 的 `.ant-rate-disabled .ant-rate-star` cursor:default（不是
  not-allowed）。v1 ant/slider.go Rating 每颗星是 ui.ButtonBase
  Size(size,size)，整行 RoleSlider/朗读名「评分」，星不单独进 AccessAll；
  改前启用/禁用星中心 cursor 全 default(0)、禁用行
  Access.Disabled=true/Focusable=false；standard 行132×20、星20×20/gap8，
  冷采样 gap 中点 Default。边界：v1 无 antd allowHalf/tooltips/character
  API；整行/gap 不设 pointer；hover 1.1 缩放使命中外扩约1px、按下拖动
  gap/行外 pointer 为 MyGo `rt.pressed.cursor` 通则；disabled cursor 只覆盖
  `ant.Disabled(true)` option，链式 `.Disabled(true)` 或禁用祖先为既存
  通用边界（行禁用但星内部仍 pointer，Round34 Tabs 先例）。直接依据 antd，
  不称 v2 当前实现已一致。
- `ant/slider.go` Rating 星：禁用分支加 `.Cursor(ui.CursorDefault)`；else
  分支加 `star.Cursor(ui.CursorPointer)`，hover 1.1 缩放在 else 内保持。
  未改点击/清零/OnChange/几何/颜色/动画/API/token/golden/v2；1416 张
  golden 不变。
- 新增顶层 `TestUIUXRatingCursor`（ant/uiux_rating_cursor_test.go；非
  TestUIUXMotion*，motion40/token22）297 行 5 顶层子测（theme_density_matrix
  含 4 主题×enabled_no_callback/disabled 嵌套）：enabled（5星五点pointer、
  gap中点Default、点4→4/fired1且pointer、再点→0/fired2且星1 pointer）；
  disabled（行Disabled=true、5星五点Default非not-allowed、gap中点Default、
  点击score/fired不变）；hover_preview_and_scale（初始1-3实星250,219,20/
  4-5空星240,240,240，冷边0.5px Default；hover5→5星实+pointer+score/fired
  不变；暖边pointer；回gap中点→Default并恢复；hover2仅1-2实；移出恢复）；
  max_count（RatingMax3/score0：3星pointer、gap中点/第4外点Default，点3→3/
  fired1）；theme_density_matrix（Light/Dark×standard/Compact
  enabled_no_callback/disabled 各5星五点+gap中点）。星矩形由行bounds反推
  starW=row.H/gap=(W−nH)/(n−1)。
- 旧 HEAD 1f960afe + 297 行test 4顶层FAIL（enabled :108、hover :176、
  max_count :250、theme :277；disabled旧PASS属预期旧默认=antd default）；
  当前PASS、-count3 .349s/-count20 .890s；既有Rating测试PASS。Lead 16个
  有效mutation全断言抓（含enabled/disabled、row/gap、filled/value/max、
  callback/theme/spacing、no-hover-block :180、no-scale :186、hover-index
  :180）；初版密度gate用不存在的 t.Density 编译失败后用 t.Spacing==4
  重跑。A初审205给出P1=0/P2=1（本轮重构hover块但无断言），补
  hover_preview_and_scale 与297后 A/B 新hash复核均 **P1/P2=0**；A另做
  无条件Scale :171、B做10个hover/无可视化等mutant全抓；余P3可选（hover
  断言仅Light standard、1.05/1.2幅度未钉、test头shorthand）。链式/祖先
  disabled与pressed-drag边界已写入docs。
- 最终验证：test `19C90472...43D2`、slider `867F4F3B...2A73`。最终
  `go test -count=1 ./...` 全绿（ant54.183s/samples34.788s/
  docs/tutorial21.650s/tools/docsite12.673s/gallery5.859s/internal.329s）；
  gofmt/vet/lint0/internal-check/diff-check过、motion40/token22/
  golden1416不变、v2 clean@9dbf0bc2；回填后 docs两包复跑PASS。
  详见 `docs/design/16-v1-v2-parity.md` §2 Round 36。

### 静态/交互对齐（Round 37）：Slider / RangeSlider 根与手柄 cursor

- antd 6.7.2 `slider/style/index.js:34-41` 的 `.ant-slider` pointer；
  :109-116 `.ant-slider-handle` pointer；:145-151 mark-text pointer；
  :162-169 `.ant-slider-dot` pointer；:176-200 disabled 根/handle/dot/
  mark-text not-allowed。v1 ant/slider.go 的 Slider 根是 MyGo SliderBase
  （RoleSlider、默认空名，AriaLabel 可命名）；RangeSlider 根 RoleGroup，
  两个子 RoleSlider 手柄为 minimum/maximum（AriaLabel 时 nameJoin 成
  「价格区间 minimum/maximum」）。改前根/手柄 cursor 全 default(0)、
  Access.Disabled 准确。MyGo updateCursor 遇 flagClickable 才停止；
  knob 是 flagDraggable|flagHover 非 clickable，因此根 cursor 覆盖手柄。
  边界：SliderMarks 标注是根外纯文本（v1 无 antd mark 点击），
  `.ant-slider-mark-text` pointer 不在本切片；dot 在根内随根 cursor；
  disabled 为 not-allowed（不是 Rating default）。disabled cursor 仅覆盖
  `ant.Disabled(true)` option；链式 `.Disabled(true)` 或禁用祖先为 MyGo
  通用既存边界（Access.Disabled/点击阻断生效但 cursor 仍 pointer；带
  marks 返回 Column 上链式 Disabled 不生效等，Round36 同口径，本轮未改）；
  按下后拖出根外仍 pointer、松手 default 属 `rt.pressed.cursor` 通用语义
  （Round24 Button 同口径），不声称 antd rc-slider 根外 default。直接
  依据 antd（不称 v2 当前实现已一致）。
- `ant/slider.go` 两处 disabled 分支
  `el.DimDisabled(false).Cursor(ui.CursorNotAllowed)`，else
  `el.Cursor(ui.CursorPointer)`（Slider 约58-65、Range 约217-222）。未改
  拖拽/步长/OnChange/几何/颜色/动画/API/token/golden/v2；1416 张 golden 不变。
- 新增顶层 `TestUIUXSliderCursor`（ant/uiux_slider_cursor_test.go；非
  TestUIUXMotion*，motion40/token22）355 行 7 顶层子测（range_default_
  and_overlap 4例与 theme_density_matrix 4主题×enabled/disabled 嵌套）：
  slider_enabled（value20/AriaLabel音量/OnChange，根五点pointer、根外
  Default、点击75%→fired>0/value>20、value0/100端点pointer、Press/Release
  pointer）；slider_disabled（NumberRange0-100+SliderMarks+Disabled；根
  五点NotAllowed、点击不变、value0/100端点仍NotAllowed）；range_enabled
  （low20/high80+NumberRange+价格区间AriaLabel+marks+OnChange；根+两knob
  五点pointer、点击0.9→high>80/移动后maximum pointer、low0/high100端点
  pointer、Press/Release pointer）；range_disabled（AriaLabel禁用价格区间+
  marks+Disabled；根/两knob五点NotAllowed、点击不变、端点仍NotAllowed）；
  slider_with_marks（range0-3 marks低中高极高+AriaLabel+value1）；新增
  range_default_and_overlap（无NumberRange默认区间：enabled/disabled×
  normal20/80/overlap40/40，RoleGroup根与min/max手柄Access.Disabled及
  五点pointer/NotAllowed）；theme_density_matrix（Light/Dark×standard/
  Compact×enabled/disabled，Slider根、Range根、两knob）。
- 旧 HEAD `0a586aff` + 355 行 test 7 顶层全 FAIL（76,125,159,214,259,299,
  337）；当前 PASS、-count3 .561s/-count20 1.303s；既有 Slider 三测 PASS。
  Lead 30 个有效 mutation 全断言抓（含 marks/label/callback/theme/compact/
  numRange/low<high gates、pressed-default、disabled 值端点及仅无 marks/
  label/numRange 门控）。A/B 初审 271 版：B P1/P2=0，A 提链式/祖先 disabled
  P3 边界并确认 355 的 16 mutants 15 抓（余 m11 DimDisabled(false) 视觉
  淡出为 P3）；B 对 355 终审独立 PASS、-count20 2.463s，唯一 P3 low<high
  mutant 已被 :299 抓，最终 **A/B P1/P2=0**。
- 最终验证：slider `A6CA9FAC...BFF5`、test `9D67F1BB...6304`。最终
  `go test -count=1 ./...` 全绿（ant65.417s/samples43.327s/
  docs/tutorial29.038s/tools/docsite19.756s/gallery6.570s/internal0.534s）；
  gofmt/vet/lint0/internal-check/diff-check过、motion40/token22/
  golden1416不变、v2 clean@9dbf0bc2；回填后 docs 两包复跑PASS。
  详见 `docs/design/16-v1-v2-parity.md` §2 Round 37。

### 静态/交互对齐（Round 38）：Steps 可点击步骤 cursor

- antd 6.7.2 `steps/style/index.js:90-94` 只给
  `.ant-steps-item[role='button']:not(.ant-steps-item-active):hover` 设
  pointer；`steps/style/inline.js:46` inline 变体 wrapper 另设 pointer。
  antd `es/steps/index.js:239-243` 的 Wave disabled 为
  `item.disabled || !onChange`，:295 仅 onChange 存在时传入 RcSteps；
  `@rc-component/steps ~1.2.3`（查 npm 1.2.5 Step.js）仅
  `clickable = !!(onClick || onItemClick) && !disabled` 才赋 role=button/
  tabIndex=0/Enter/Space 激活。所以可点击非当前步骤 pointer，当前步骤
  （active 被排除）、StepItem.Disabled（无 role）与不可点击 Steps 都
  default；Steps 无 disabled not-allowed 规则。v1 ant/steps.go 的
  stepsClickable 用 `cfg.onChange != nil && !it.Disabled` 与 el.Clicked()
  轮询，改前 normal/titleBelow/dot/vertical/StepsClickable 全 default(0)；
  本轮只在 guard 后对 `*current != i` 设 pointer，active 保留 Clicked()
  以免改变点击消费/hit。仅 StepItem.Disabled 是组件语义；祖先/链式
  `.Disabled(true)` 下非当前 pointer 但点击阻断，属 MyGo 既有通用边界
  （Round37 同口径）；v1 无 inline，clickable 的 role=button/tabIndex/
  Enter/Space 键盘未覆盖。均不称已对齐。
- `ant/steps.go` stepsClickable（约352-370）新增
  `if *current != i { el.Cursor(ui.CursorPointer) }`，紧接 onChange/disabled
  guard。未改点击/current/OnChange、Disabled 视觉/操作语义、颜色、几何、
  动画、API/token/golden/v2；controls golden 1416 不变。
- 新增顶层 TestUIUXStepsCursor（ant/uiux_steps_cursor_test.go；非
  TestUIUXMotion*，motion40/token22）526 行、11 顶层 +13 嵌套
  （no_clickable_defaults2、option_order2、size5、theme4）：
  horizontal_states_and_click（甲/乙/丙 Disabled/丁，SubTitle+Content+
  标题外根内+content上沿 y=53 的 2px 间隙，当前/Disabled 点击不变，点甲/
  丁/乙后 pointer/default 随 current 互换，每次点击立即 cursor default）；
  clickable_option；no_clickable_defaults；title_below；dot；vertical
  （含整行右端 x=572）；size_variant_matrix（middle/small/large/outlined/
  small_outlined）；explicit_status（StepsStatus(Error) 当前 default，
  StepItem.Status Error/Process/Finish/Wait 非当前 pointer，点丙 cur2/
  fired1）；option_order（StepsClickable→OnChange(nil) default/不可点；
  OnChange(nil)→StepsClickable pointer/可点）；active_click_consumption
  （当前点击 build delta 4>Disabled 3，钉 Clicked 消费不变量）；
  theme_density_matrix（Light/Dark×standard/Compact）。
- 旧 HEAD `b229984b` + 526 行 test **9 顶层 FAIL/2 guard PASS**（首败
  96,161,239,268,296,343,379,433,510；no_clickable_defaults 与
  active_click_consumption PASS）；当前 -count3 1.186s/-count20 3.163s，
  既有 TestStepsStates PASS。Lead 32 个 overlay：**31 个有效全断言抓**
  （no-pointer/wrong cursor/includes-active/disabled pointer/clicked-only/
  方向/skip-next/without-onChange/titleBelow/dot/vertical/size/outline/
  light/standard/content/subtitle 门控，以及 status-process :379、
  onChange忽略nil :412、active短路 :481、head/content-only 间隙 :100），
  余 steps-click-active-pointer 经引擎日志证实无观测效果（等价 mutant）。
  A/B 初审 389 版 P1/P2=0，A 4 个 P3（active 消费、显式 Status、option
  后传顺序、祖先/链式 Disabled 文档）与 B 2 个 P3（显式 Status、root
  间隙）均在 526 版补测/文档关闭并终审 **P1/P2=0**。
- 最终验证：steps `FDAE5F88...2AC2`、test `D2C234B1...C68D`（526 行）。
  最终 `go test -count=1 ./...` 全绿（ant65.955s/samples47.544s/
  docs/tutorial29.519s/tools/docsite15.322s/gallery6.845s/internal0.753s）；
  gofmt/vet/lint0/internal-check/diff-check过、motion40/token22/
  golden1416不变、v2 clean@9dbf0bc2；回填后 docs 两包复跑 PASS。
  详见 `docs/design/16-v1-v2-parity.md` §2 Round 38。

### 静态/交互对齐（Round 39）：Table 可排序表头 cursor

- antd 6.7.2 `table/style/sorter.js:11-13` 的
  `.ant-table-wrapper .ant-table-thead th.ant-table-column-has-sorters`
  `cursor:pointer` 覆盖整个可排序 th（标题、排序箭头、空白），不限于当前
  排序列；同库 filter.js:53（filter）、selection.js:61（selection-extra
  自定义触发）、virtual.js:17 另有 pointer，但 v1 无 filter/expand/
  selection-extra API，本切片只做 sorter。v1 ant/table.go 的表头格是
  ui.ButtonBase（所有列），改前 Sortable 与非排序 cursor 全 default(0)，
  排序点击/TableOnSort 已工作；本轮只在 col.Sortable 的 header cell 设
  pointer，覆盖整个 th（Access bounds 五点 + 标题中心 + 标题右8 箭头
  区），非排序表头 default。TableOf 直接调 Table 共享 header。
- 边界：TableSelection 的表头全选/行首 checkbox/整行点击 cursor 未做（仍
  default，不声称覆盖）；未改排序逻辑/Comparator/OnSort、表头 Role/焦点、
  几何/颜色/动画/API/token/golden/v2。既有 a11y 缺口（改前改后相同）：
  表头 RoleButton/Focusable、Space 也触发排序（antd useSorter 仅 Enter）、
  无 aria-sort/RoleColumnHeader；TableSelection checkbox Access 仍
  RoleButton/Checked=false；不称 a11y 已对齐。
- `ant/table.go` 表头列循环 applyCellAlign 后新增
  `if col.Sortable { cell.Cursor(ui.CursorPointer) }`（约339-344）。
- 新增顶层 TestUIUXTableSorterCursor（ant/uiux_table_sorter_cursor_test.go；
  非 TestUIUXMotion*，motion40/token22）455 行、8 顶层+15 嵌套
  （extra_options_matrix5、theme_density_matrix4、size_bordered_matrix6）：
  mixed_headers_and_sort_click（编号Sortable/字母非/备注Sortable ID=note
  Width150 AlignCenter Comparator；整 th 多点 pointer、非排序default、
  数据格3与c default；th左内角+标题中心+右缘点击排序/OnSort方向/行序；
  非排序点击不增事件不改序）；empty_title_sortable（空Title+空ID仍
  pointer，点击OnSort col=""）；empty_table_header；extra_options_matrix
  （TablePageSize2/TableRender/TableSummary/自定义TableEmpty/
  TableSelection int，TableRender 的3/c数据格 default）；theme×density；
  size×bordered；TableOf+TableSelectionOf；TableVirtualHeightDIP100虚拟。
- 旧 HEAD `9f1288b7` +455行 test **8顶层全 FAIL**（首败 mixed:103、
  empty_title:208、empty_table:231、extra:250（nested render265/summary285/
  empty_text301/int_selection315）、theme:350、size:392、tableof:416、
  virtual:446）；当前8顶层PASS、-count3 .609s/-count20 4.735s，既有
  Table 测试 PASS。Lead 43 个 overlay **43/43 全断言抓**（31原 +
  P3定向12：align-start/width-zero :105、no-pageSize :250、no-render :265、
  no-summary :285、default-emptyText :301、no-intSelection :315、
  nonempty-title/id :208、title-hover-click :123、non-sort default data
  :109、non-sort render data :269）。
- A2/B2 均 P1/P2=0；A2 P3（仅title hover点击、render缺cursor、int选择、
  Align!=Start）与 B2 P3（Align/Width、PageSize/Render/Summary/Empty、
  非排序数据格、int选择、空Title/ID）已由455版补测全关；既有a11y旧缺口
  仅登记。最终验证：table `CE5770F9...364F`、test `E9D35B51...59F1`。
  全量 go test -count=1 ./... 全绿（ant81.061s/samples52.450s/
  docs/tutorial33.476s/tools/docsite19.297s/gallery6.333s/internal0.916s）；
  gofmt/vet/lint0/internal-check/diff-check过、motion40/token22/
  golden1416不变、v2 clean@9dbf0bc2；回填后 docs 两包 PASS。
  详见 `docs/design/16-v1-v2-parity.md` §2 Round 39。

### 静态/交互对齐（Round 40）：Tree title content-wrapper / branch switcher cursor

- antd 6.7.2 `tree/style/index.js:285-292` 的
  `.ant-tree-node-content-wrapper` 恒 `cursor:pointer`（选中/叶子/branch
  title 皆然）；:222-234 `.ant-tree-switcher` pointer、leaf `&-noop`
  cursor:unset（default）；:137-151 disabled/unselectable not-allowed、
  :177 起 draggable grab 需对应 API。v1 `ant/tree.go` 的 TreeNode 只有
  Label/Key/Children，无 Disabled/selectable=false/checkable/draggable；
  节点整行是 ui.ButtonBase（row.Clicked），改前 branch switcher、leaf
  占位、title、选中项全 default(0)。本轮只在 branch switcher Box 与
  title Row（node-content-wrapper）设 pointer；MyGo v0.11.1
  `ui/runtime.go:2055-2092` 沿 rt.hover 由内到外取首个非零 cursor、遇
  clickable 且 cursor==0 截断 default，所以 child pointer 盖过父 row
  clickable，row 空白/缩进/leaf 占位仍 default。未改 Tree 点击/选中/
  展开/几何/颜色/动画/API/token/golden/v2。
- 边界：branch switcher Box 仍是 standard 24×12 / compact 18×9（仅图标
  高；row 28/21、title 24/18），不为 antd `align-self:stretch` 改几何；
  上下各 8px（compact 6px）switcher 列 default，cursor 命中区不完整。
  leaf switcher 占位高0，加 Cursor 无观测效果。plain Tree 仍整行
  ButtonBase（旧语义，未改）：title 点击对 branch 折叠+选中、switcher
  展开+也选中、row 空白/缩进/右缘也选中并切换展开；rc-tree 默认
  expandAction=false 是 title 只选不展、switcher 只展不选，antd 仅
  content-wrapper 命中。既有 a11y 缺口仅登记：AccessAll 树节点仍
  RoleButton/Focusable、Selected=false、Expandable/Expanded=false、
  Level=0，无 Tree/TreeItem 或 aria 状态，键盘逐行 Tab+Space 而非树
  方向键；不称 a11y/点击已对齐。
- `ant/tree.go` 两处：branch switcher 的
  `.Width(t.Space(6)).Cursor(ui.CursorPointer)`（约121）、title Row 的
  `title.Cursor(ui.CursorPointer)`（约134-137）。其它行未改；controls
  golden 1416 不变。
- 新增顶层 `TestUIUXTreeCursor`（`ant/uiux_tree_cursor_test.go`；非
  TestUIUXMotion*，motion40/token22）**423 行、5 顶层+4 嵌套**
  （expanded_branch_leaf_and_click / collapsed_default /
  all_expanded_controlled / empty_label_and_key / theme_density_matrix
  四主题密度）：七节点到 depth4（项目→源码→main.go→go.mod→go.sum，
  含文档/叶根叶），逐像素扫 row 中心线 pointer spans（branch 两段
  switcher+title、leaf 仅 title），锁 row 高 7*unit、title 高 6*unit
  及外1px、switcher 水平宽 6*unit 与垂直 span 3*unit、leaf 占位/gap/
  缩进/row右缘 default；title 右缘取实测不锁宽度。pressed title/
  switcher 仍 pointer、CancelPress 不改 sel/回调；点 title 折叠+选 root、
  点 switcher 再展+选、点文档选 doc；默认无 options 折叠；受控
  TreeAllExpanded 到 depth4；空 Label/空 Key 及两种混合组合三叶节点。
- 旧 HEAD `bd644e85` +423行 test **5顶层全 FAIL**（首败 :193/:265/:292/
  :378/:413，theme 四个嵌套同 :413）；当前全 PASS，-count3 10.295s/
  -count20 64.587s，既有 5 个 Tree 测试 PASS。Lead 40 overlay **37 抓/
  3 存活**：仅零高 leaf 占位加 Cursor（等价）、title padding Space(3)
  与 title FillWidth（仅几何宽度，cursor 测试不锁；实际未改，B 独立
  实跑树形 golden 抓 padding extra-01/04 四组合、全量
  TestControlScreenshots 抓 FillWidth extra-25 四组合）。A/B 的 switcher
  高、row 高、depth<3、空 Label/Key、两混合组合、padding zero 等 P3 已
  由 423 版补测关闭；A/B 初审与对最终 423 版的复核均 P1/P2=0 终签
  （B 终稿快照 417 行，423 版仅增两混合空值节点；A 独立复核三处 P3
  关闭）。最终验证：tree `F5FC6956...FBCA`、test
  `F5C74E0F...0165`；全量 go test -count=1 ./... 全绿（ant82.804s/
  samples53.840s/docs/tutorial32.723s/tools/docsite16.060s/
  gallery9.439s/internal0.643s）；gofmt/vet/lint0/internal-check/
  diff-check 过、motion40/token22/golden1416 不变、v2 clean@9dbf0bc2。
  详见 `docs/design/16-v1-v2-parity.md` §2 Round 40。

### 静态/交互对齐（Round 41）：TableSelection checkbox cursor

- antd 6.7.2 `checkbox/style/index.js:29-33/47-52/88-96` 的 checkbox
  wrapper/方块/input 均 cursor:pointer，:179-190 disabled wrapper/
  checkbox 为 not-allowed；antd `table/style` cursor 只有 sorter:13、
  filter:53、selection:61（selection-extra 自定义触发）、virtual:17
  （滚动条），rowSelection 的 tr 自身不设 pointer。`table/hooks/
  useSelection.js:393-404` 空表（flattedData.length===0）把表头全选
  Checkbox 设 disabled，按 checkbox/style:179-190 其 wrapper/checkbox/
  input 为 not-allowed。v1 `ant/table.go` TableSelection/TableSelectionOf
  自绘 checkboxFace（不是 Checkbox 控件），表头全选 hc 与行首 cb 是
  ButtonBase，改前 cursor 全 default。本轮给非空表头/行首 16×16
  checkbox 面设 `Cursor(ui.CursorPointer)`（命中区边界：antd 无文字
  Checkbox wrapper 因 checkbox/style:29-40 的 ::after NBSP 行高，
  dist/antd.css + headless Chrome 实测标准主题 wrapper 16×22、span/
  input 16×16 居中，面上下各3px也 pointer；v1 仍仅 16×16 面 pointer、
  上下各3px default，为保几何不扩 wrapper，不称 wrapper 区域对齐）；
  空表表头全选面设
  `Cursor(ui.CursorNotAllowed)`（v1 点击无数据可选、不改变选择）：
  中心 pointer 盖过父 ButtonBase clickable，选择列空白（8*unit 区内）、
  行数据格、整行右缘仍 default。未改选择逻辑/TableOnSort/TableRender/
  Role/焦点/Checked、几何/颜色/动画/API/token/golden/v2。
- 边界：TableSelection 无调用方 Disabled API，仅空表自动禁用表头全选
  （not-allowed）；行首 checkbox 无禁用 API，不称通用 disabled 对齐。
  既有 a11y 缺口（选择 checkbox Access 仍 RoleButton/Checked=false、
  Disabled=false/Focusable=true，空表 cursor NotAllowed 也未把 Access
  disabled 化；行首 checkbox 不单独暴露 Access、整行 RoleButton 名合并「全选」+
  行首单元格）未改；整行 ButtonBase 点击选择、页内全选所有数据行等
  v1 旧语义未改；selection-extra v1 无 API。面外仍可点击（父 ButtonBase
  32×ControlHeight 大于 16×16 面，cursor 只在面），不称 Access/选中态
  已对齐；命中区不完整（antd 标准主题 wrapper 实测 16×22，上下各3px
  antd pointer 而 v1 default；compact 也不称 wrapper 高度对齐）。
  MyGo pressed 期间 rehover 冻结 hover 链（v0.11.1
  ui/input.go:324-328），按住拖到面外可能仍显示按下时 pointer，释放/
  CancelPress 回 default；静止/hover 面外 default 断言不含按住拖动。
- `ant/table.go` 两处 checkboxFace：表头 all-select 非空
  `.Cursor(ui.CursorPointer)`、len(rows)==0 为 `Cursor(ui.CursorNotAllowed)`
  （约305-317）；行首 selected checkbox 面 `.Cursor(ui.CursorPointer)`
  （约518-521）。几何/颜色/动画未改，controls golden 1416 不变。
- 新增顶层 `TestUIUXTableSelectionCursor`
  （`ant/uiux_table_selection_cursor_test.go`；非 TestUIUXMotion*，
  motion40/token22）**581 行、6 顶层+10 嵌套（size×bordered6、
  theme×density4）**：helper 由表头全选 Access（8*unit×4*unit）与全宽
  数据行 RoleButton 定位，从面中心向左右逐像素找连续 pointer 边界，
  锁只有中心 4*unit×4*unit checkbox 面（16×16/compact 12×12）；面中心
  竖扫高恰 4*unit、中心对行中心≤0.75px；面外左右余白、选择列 8*unit
  区右端、行右缘及每行至少一个数据文字中心 default。子测：
  int_selection_states_and_click（选中/未选/半选/全选 pointer；按表头/
  行首 pressed pointer、CancelPress 不改 chosen/不排序；点全选/行 checkbox/
  行数据格/全选清空/复选，sorts0；Sortable/非排序表头不变）、
  table_of_key_selection（TableSelectionOf+TableRender，key r1/r2/r3，
  再点表头 all→3、再点 none→0，均验表头 pointer）、
  empty_and_pagination（四主题空表与空 TableOf+TableSelectionOf 的 header
  面均 not-allowed、点击后仍 not-allowed 且 chosen0，v1 无数据可选；
  PageSize2 两页各2行、第2页加选保留第1页 idx0、回页选中不变；页1再
  全选5行验表头 pointer，再清空0验 none 表头 pointer）、
  size_bordered_render_matrix（Small/Middle/Large×plain/bordered+
  TableRender，各组合全选→all 验 header pointer、清空→none 验 header/
  行 pointer）、
  extra_options_selection（OnPageChange+VirtualHeightDIP120+Summary+
  TableEmpty 合法组合，验初始/全选后 header/行 pointer、数据 default、
  Sortable/非排序表头），theme_density_matrix（Light/Dark×standard/
  Compact 各例 all→2 与 none→0 验表头 pointer）。
- 旧 HEAD `81f7a370` +581行 test **6顶层全 FAIL**（14条断言失败；首败
  :215/:312/:368/:481/:526/:563）；当前 6顶层+10嵌套 PASS，-count3
  24.880s/-count20 171.375s，既有 10 个 Table 测试 PASS。最终 54
  overlay **51 抓/3 存活**：抓 no-header/no-row/no-pointer、Default/
  NotAllowed/Text、cursor 移到整个 hc/cb ButtonBase（水平 span 21..52
  vs 面29..44）、整行 pointer（行右缘 cursor=1）、header 仅 all/mixed/
  none/some、render/非render、Light/Dark/standard、Small/Large/Middle、
  bordered/unbordered、int/key 互斥、分页/首行门控、空表 pointer/
  Default/无 cursor/仅标准/仅int、key all/none、paged all/none、sized
  all/none、theme all/none、extra options（:215/:249/:278/:312/:335/
  :342/:368/:389/:413/:434/:441/:481/:490/:526/:563/:570 等）。3 存活：
  header/row hover-only（hc.Hovered()/cb.Hovered() 条件包住 Cursor；
  A 扩展行为 probe 含 pressed 拖动 0 行差异，观察等价）与
  header-only-rowsnonempty（新基线 pointer 分支仅 len(rows)!=0 到达，
  恒真等价）。A 独立找到的 9 个非等价交叉覆盖 P3 分两轮全部补测关闭
  （4个→526：key all/none、paged none、none×配置、extra options；
  5个→581：theme all/none、paged all、sized all、四主题空表、空 TableOf
  key）；空表 P2 已修；antd wrapper 16×22 明示登记为接受边界，A 复核
  代码/测试签收。最终验证：table `C5313512...35D5`、test
  `74F3713F...74D8`；全量 go test -count=1 ./... 全绿
  （ant117.856s/samples62.502s/docs/tutorial44.170s/tools/docsite38.861s/
  gallery8.809s/internal1.932s）；gofmt/vet/lint0/internal-check/
  diff-check 过、motion40/token22/golden1416 不变、v2 clean@9dbf0bc2。详见
  `docs/design/16-v1-v2-parity.md` §2 Round 41。

### 静态/交互对齐（Round 48）：CardHoverable root cursor

- antd 6.7.2 `card/style/index.js:253-260` 的 `.ant-card-hoverable` 根设
  cursor:pointer；`card/Card.js:176-185` 的 classString 仅在 hoverable 时
  加 `ant-card-hoverable` 根类（:179）。v1 `ant/display.go` 的 Card 根
  Column 原只做 `cfg.hoverable && el.Hovered()` 的 hover 阴影，未设
   cursor。本轮仅 `if cfg.hoverable { el.Cursor(ui.CursorPointer) }`
  （display.go:442-446，Cursor :445；diff +6=函数内2行注释+if/Cursor/}
  3行+CardHoverable godoc 新增1行(:521)）；
  普通 Card 保持 default，既有阴影条件/值逐字未动；不改边框/圆角/颜色/
  布局/几何/动画/API/token/golden/v2，也未新增 antd hover 的过渡或
  borderColor 变化。
- 边界：antd `card/style/index.js:81-133` 的 actions 另在 `li > span`
  （:103-109）设 pointer；v1 CardActions 把闭包直接放进底部 Row
  （display.go:491-500），无逐 action item 包装，本轮不设整个 footer，
  非 hoverable Card 的 actions 普通文本仍 default（登记边界），操作按钮
  保持自身 pointer。hoverable 根 pointer 覆盖 footer padding/普通文本，
  根外/父级/Gap/相邻普通 Card 仍 default。Card 无 Disabled/OnClick/
  AriaLabel/loading/tabs/cover/meta 扩展 API；不声称点击/键盘语义或
  user-select。
- 新增 `TestUIUXCardHoverableCursor`（`ant/uiux_card_hoverable_cursor_test.go`，
  非 TestUIUXMotion*）**463行、6顶层无嵌套**，checkRect 13点 + 根外
  2px 四点；测试临时给根 `Label("卡片根")` 仅为从 Access 取 bounds/
  RoleGroup/Focusable=false/Disabled=false（非产品 API）：
  plain_hoverable_and_action_boundary（两卡均含标题/正文/extra/actions，
  普通根 default、hoverable 根 pointer，标题/正文/普通操作文本继承，
  所有额外/操作 Button 两边仍 pointer）；hover_and_dynamic_toggle
  （运行中 hoverable 无→有→无→有，bounds 不变、悬停处切换即时改变；
  中心 Press/Release/Click pointer；按下后按住移根外 default、CancelPress
  移回 pointer、再次 Press/Release/Click pointer；标题空白区 Press/Release
  仍 pointer）；hoverable_does_not_capture_parent_click（可点击父 Column
  OnClick：卡片整根 pointer，点击后父 OnClick=1次、cursor pointer、
  bounds不变）；pressed_focusable_child_keeps_root_pointer（Focusable 子块
  中心 Press→按住拖根外仍 pointer、释放后 default、移回 pointer）；
  minimal_and_contentless_shapes（4 种空正文形状 ×2=8）；option_cross_matrix
  （4 主题密度 × hoverable2 × bordered2 × size4 × title2 × extra2 ×
  actions2=512 tester）。
- 旧 HEAD `19dc6568`+463行test：**6顶层FAIL/0PASS、6断言**，首败
  :151/:188/:284/:311/:387/:453。当前 PASS，-count3 12.710s/-count20
  93.364s；既有4个引用Card的测试 PASS(0.799s)。Lead **70 overlay：70个
  全抓 / 0存活 / 0编译错误**（15 base +42 条件/主题门控 +7 错误目标
  +6 state 门控全抓；首败 :149×14/:151×37/:188×3/:209×1/:330×2/:387×2/
  :453×11）。两个 Hovered-only 由新增可聚焦子块 Press→按住拖根外抓在
  :330；!Clicked 由动态拖出 :209 与可点击父 OnClick :289 抓（读取
  Clicked 置根 flagClickable，根成为按压/点击目标、根外仍 pointer并吞
  父点击）；A/B独立probe纠正误判，现0等价存活。矩阵覆盖四内建主题密度，
  未穷举按任意自定义token字面量的人为门控（低可信度残差，未扩矩阵）。
- 独立审查：A/B 两轮独立只读审查均签收 P1=0/P2=0/未关闭 P3=0，最终哈希复核完成。最终验证：display `DE9F8C76...45C9`（+6）、test
  `B264D3E5...9FFB`（463行）；全量 `go test -count=1 ./...` 全绿
  （ant135.278s/samples81.336s/docs/tutorial50.971s/tools/docsite26.586s/
  gallery10.523s/internal2.853s）；gofmt/vet/lint0(v2.15.0)/internal-check/
  diff-check过，GalleryBaselines1.658s PASS，motion40/token22/golden1416
  不变，v2 clean@9dbf0bc2；回填后docs/tutorial 25.352s、tools/docsite 13.935s
  PASS。详见 `docs/design/16-v1-v2-parity.md` §2 Round 48。

### 静态/交互对齐（Round 47）：ColorPicker trigger cursor

- antd 6.7.2 `color-picker/style/index.js:203-212` 的
  `.ant-color-picker-trigger` cursor:pointer，`:236-243` 的
  `.ant-color-picker-trigger-disabled` 覆盖为 not-allowed。v1
  `ant/media.go` 的 `ColorPicker` 自绘 ButtonBase 触发器（小/中/大
  24/32/40、Compact 18/24/30）改前启用与禁用全 default；本轮按
  cfg.disabled 二选一 `CursorNotAllowed/CursorPointer`（`media.go:185-189`，
  Cursor :186/:188；diff +8=3行注释+if/else/Cursor 5行），不改色块/圆角/
  hover描边/弹层开合/布局/几何/动画/API/token/golden/v2。
- 边界：只覆盖 `ant.ColorPicker` trigger 根（含内部色块/边角）；不覆盖
  弹层/`ColorPanel`：v1 用 MyGo 原生 ui.ColorPicker，无 antd 取色手柄 DOM，
  antd `color-picker/style/picker.js:37` handler pointer、presets/clear 等
  面板内cursor不在本轮；v1无showText/allowClear/presets扩展API。旧 Access
  保持：启用 RoleButton/Focusable=true/Disabled=false，Disabled 后
  RoleButton/Focusable=false/Disabled=true；默认名「选择颜色」可 AriaLabel
  替换；Invalid/Warning 只影响状态色不改cursor。未声称 user-select。
- 新增 `TestUIUXColorPickerCursor`（`ant/uiux_color_picker_cursor_test.go`，
  非 TestUIUXMotion*）**437行、6顶层无嵌套**，checkRect13点：
  default_pointer_press_and_popup（32×32 pointer、外2px default、Press/
  CancelPress、点击展开 AccessAll增加）；size_theme_state_matrix（4主题
  密度×3尺寸×2状态=24，尺寸精确、cursor/outer、Access旧值）；
  aria_label_and_options（8 case×4主题=32：AriaLabel/默认名×Invalid/
  Warning/有效×启/禁+OnChange；自定义名替换、启用点击打开/禁用点击不打开）；
  option_cross_matrix（4主题×3尺寸×2启禁×2名称×4状态=有效/Invalid/
  Warning/Invalid+Warning同传×2 OnChange=384 tester，覆盖合法选项交叉的
  笛卡尔积）；disabled_click_does_not_open_or_change_cursor；disabled_
  toggle_roundtrip（pointer→not-allowed→pointer、bounds不变）。
- 旧 HEAD `a2452135`+437行test：**6顶层FAIL/0PASS、6断言**，首败
  :112/:179/:281/:373/:393/:422。当前 PASS，-count3 4.708s/-count20
  17.771s，既有4个媒体/图片相关测试 PASS(0.546s)。Lead **72个有效overlay=
  72抓/0等价存活/0编译错误**：无cursor/all-default/all-pointer/all-not-
  allowed/text/启禁默认/交换、swatch-only错误目标、disabled与enabled的
  尺寸/名称/主题/Invalid/never门控、13个合取及8+4+4补集；B指出的
  disabled+Warning+默认名、enabled+Invalid+默认名+Small、enabled+Warning+
  默认名、enabled+OnChange+默认名、disabled+Warning+Invalid同传均由384格
  矩阵关闭（新增aria补集首败:281、Invalid+Warning补集首败:373）。
- 独立审查：A/B 两轮独立只读审查均签收 P1=0/P2=0/未关闭 P3=0，最终哈希复核完成。最终验证：media `53A417EE...1C2F`、test
  `F81A6895...E76660`（437行）；全量 `go test -count=1 ./...` 全绿
  （ant89.690s/samples44.111s/docs/tutorial23.096s/tools/docsite12.787s/
  gallery7.293s/internal0.500s）；gofmt/vet/lint0(v2.15.0)/internal-check/
  diff-check过，GalleryBaselines0.906s PASS，motion40/token22/golden1416
  不变，v2 clean@9dbf0bc2；回填后docs/tutorial 26.003s、tools/docsite 12.661s
  PASS。详见 `docs/design/16-v1-v2-parity.md` §2 Round 47。

### 静态/交互对齐（Round 46）：Typography disabled root cursor

- antd 6.7.2 `typography/style/index.js:32-35` 的 `.ant-typography-disabled`
  根设 cursor:not-allowed（并 userSelect:none）；`typography/Base/index.js:
  369-371` 按 disabled 加根类，Paragraph.js:5-14、Text.js:24-29、
  Title.js:18-22 透传；disabled link `typography/style/mixins.js:49-64`
  仍让 actions pointer-events:auto；copy 操作 `style/index.js:52-63`
  套 operationUnit（根 `es/style/index.js:145-170`，:151 pointer）。
  v1 `ant/typography.go` 的 typographyBox 按分支返回纯文本/mark Row/
  copy Row，改前 TextDisabled 的根全 default。本轮把返回值统一到 root
  并在末尾 `if cfg.typ == TextKindDisabled { root.Cursor(ui.CursorNotAllowed) }`
  （`typography.go:183-184`，Cursor:184；diff +14/-3=净+11，1 行 Cursor+
  5 行注释+根变量/default 分支/return 重构）；withCopyAction 的
  `btn.Cursor(ui.CursorPointer)`（`:274`）仍覆盖，不改 disabled 色/字体/
  装饰/省略/user-select/复制成功3s复位/布局/几何/动画/API/token/golden/v2。
- 边界：v1 公开入口仍只有 Paragraph/Title，无 editable/expandable/link；
  Access/a11y 旧值未改（disabled 文本 RoleText/Focusable=false/
  Disabled=false，copy RoleButton/Focusable=true/Disabled=false/名
  「复制」成功「复制成功」）。TextKind 单值后设覆盖前值，仅最终 typ ==
  disabled 才 not-allowed（disabled→Danger/Secondary 回 default 等）；
  Paragraph/Title 的根 Row（含 mark/copy 区域）横跨 600px 容器，整个
  根区（含 actions 左间隙）not-allowed；复制按钮标准档 16×16、左间隙
  4px，Compact 档 12×12、左间隙 3px（随 t.Space 缩放，Light/Dark 同），
  仅按钮自身 pointer、根外 default；未声称 user-select 对齐。
- 更新 Round45 `uiux_typography_copy_cursor_test.go` 381→391 行（8 顶层+
  4 嵌套）：disabled_text_still_copyable 正文/间隙改 not-allowed；24 变体
  的 allflags_disabled/strong_marked_disabled 文本与间隙改 not-allowed；
  主题矩阵禁用正文与第二按钮间隙加 not-allowed；hash B537...F2CD。
- 新增顶层 `TestUIUXTypographyDisabledCursor`
  (`ant/uiux_typography_disabled_cursor_test.go`) **681 行、14 顶层+4 嵌套**，
  checkRect 13 点：paragraph_plain_root；paragraph_decorated_variants
  （10 变体×4 主题=40）；paragraph_copyable_state（正文 not-allowed、按钮
  pointer、-1..-4px 间隙 not-allowed、点击/成功/4s 复位）；
  copy_content_variants（自定义内容、空源+自定义、空原文、Disable+Copy+
  Strong 非 marked「禁用强复制」）；新
  empty_paragraph_disabled_root（空原文 600px 根三处 not-allowed）；
  empty_paragraph_decorated_roots（空原文全装饰无复制/带 marked+copy+
  custom 两 tester）；empty_title_disabled_root（空 H4 禁用根 + 空 H4
  Disabled+Copyable 按钮/根/点击清空）；新
  title_levels_default_and_disabled（H1–H5×四主题=20，启用 default/禁用
  not-allowed）；title_copyable_levels（H1–H5×四主题=20，启/禁两按钮
  pointer、gap、逐一点击与成功）；
  title_copyable_disabled（H3 Strong+Marked+Copy）；title_decorated_variants
  （加 strong 共 10 装饰×5 级别×4 主题=200）；title_decorated_copy_variants
  （加 strong_copy/custom_copy/allflags_e1_copy 共 11 带复制装饰×5×4=
  220，后两者及 custom 含自定义复制内容）；type_alias_and_option_order
  （8 案含 TextType(TextKindDisabled) 与后值覆盖）；theme_density_matrix
  （4 主题密度放启用/禁用正文、标记与 Title，3 个 copy 含启用 Title，逐一
  点击/成功）。根区采样 x=320/400/500（marked/copy Row 处为文字外空余）
  与根外 18/622 区分“整根 not-allowed”与“仅文字/按钮”；Title 五级、
  Title 装饰与主题组合均覆盖。
- 旧 HEAD `62c43c92`：更新后的 Round45 套件 3 顶层 FAIL/5 PASS、6 断言
  （:250/:330/:361×4）；新套件 14 顶层 FAIL/0 PASS、17 断言
  （:128/:163/:182/:237/:266/:287/:331/:378/:401/:453/:506/:553/:618/:643×4）；
  合计 **17 顶层 FAIL/5 PASS、23 断言**。当前 PASS，-count3 15.038s/-count20
  133.491s，既有 5 个 Typography 相关测试 PASS(0.511s)。
- mutation：前 48 个（无 cursor/default/pointer/text、全量错误、错误类型、
  inner-text-only/row-only/copyable-only/marked-only/plain-only/title-only/
  paragraph-only、空/非空原文、copyText、ellipsis、strong/delete/underline/
  italic 门控、light/dark/standard/compact、主题×装饰组合、假阳性门控、
  disabled-button-notallowed）全抓；补 13 个 Title 级别/主题/装饰定向
  mutant，9 抓/4 非等价存活（marked 非复制 Title 禁用、启用 marked Title、
  启用 marked+copy Title、禁用 delete+copy Title），由新增 Title 装饰矩阵
  关闭（最终 :506/:505/:552/:553）。B 的报告又促补 Title 级别/复制级别四主题、
  strong/custom_copy/strong_copy/allflags_e1_copy 及空原文装饰/空 Title
  交叉，新加 14 个定向 mutant 全部被抓（最终首败 :237/:287/:306/:331/
  :347/:377/:378/:400/:401/:505/:506/:552/:553 等）。B 最终候选另留 2 个
  极窄非阻塞 P3 交叉（Paragraph disabled+copy+strong 非 marked、空 Title+
  copyable）已补 strong_copy_nonmarked 与空 Title+Copyable 两例并加 2 个
  mutant，首败 :237/:347。最终 **77 个有效 overlay=77 抓/0 等价存活/
  0 编译错误**；inner-text-only 由旧测试 :253 根间隙抓到。
- 独立审查：A/B 两轮独立只读审查均签收 P1=0/P2=0/未关闭 P3=0，最终哈希复核完成。最终验证：typography `9F1AD319...14B9`、old test
  `B5371322...F2CD`（391行）、new test `6366E348...DEFB`（681行）；
  全量 `go test -count=1 ./...` 全绿（ant114.669s/samples61.404s/
  docs/tutorial31.007s/tools/docsite16.281s/gallery7.261s/internal0.624s）；
  gofmt/vet/lint0(v2.15.0)/internal-check/diff-check过，GalleryBaselines
  0.933s PASS，motion40/token22/golden1416不变，v2 clean@9dbf0bc2；
  回填后 docs/tutorial 19.046s、tools/docsite 11.164s PASS。详见
  `docs/design/16-v1-v2-parity.md` §2 Round 46。

### 静态/交互对齐（Round 45）：Typography copy action cursor

- antd 6.7.2 `typography/style/index.js:52-63` 的 `.ant-typography-copy`
  等操作统一套 `operationUnit(token)`（根 `es/style/index.js:145-170` 的 :151
  cursor:pointer）；`typography/Base/CopyBtn.js:35-45` 是原生 button
  （copy 成功切 `-copy-success`），`Base/index.js:310-325` renderCopy
  只看 enableCopy、不因 disabled 隐藏；disabled link
  typography/style/mixins.js:49-64
  也保持 actions 互动。v1 `ant/typography.go` 的 withCopyAction 自绘
  ui.ButtonBase（改前复制/复制成功态全 default），本轮只加
  `btn.Cursor(ui.CursorPointer)`（`typography.go:263`；diff +5=1行
  Cursor+4行注释）；不改复制/成功/3s复位/颜色/悬停/字号/省略/标记/
  布局/几何/动画/API/token/golden/v2。
- 边界：v1 Typography 只有 Paragraph（兼 antd Paragraph/Text 属性）与
  Title，没有 editable/expandable/link 变体及 pointer；TextDisabled
  文本元素既有 default 与 antd `typography/style/index.js:32-35`
  `.ant-typography-disabled` not-allowed 的差距保留为已登记边界（测试
  显式保留文本 default，仅断言其 copy pointer）；复制按钮无 Disabled
  API，Access/a11y 旧状态未改（copy RoleButton/Focusable=true/
  Disabled=false，名「复制」/成功后「复制成功」；文本 RoleText/
  Focusable=false/Disabled=false）；未改 operationUnit 的 link 色/
  装饰/过渡等其它属性。
- 新增顶层 `TestUIUXTypographyCopyCursor`（
  `ant/uiux_typography_copy_cursor_test.go`；非 TestUIUXMotion*，
  motion40/token22）**381 行、8 顶层+4 嵌套**；整块 checkRect 为
  13 点（中心+四角内缩1px+四角贴边0.5px+四边中点贴边0.5px）：
  paragraph_copy_and_success（Paragraph 订单号 + TextCopyable：文本
  整块 default；copy 16×16 RoleButton 整块 pointer、四周外2px default；
  Press pointer/CancelPress clipboard不变且按钮仍「复制」；点击后
  clipboard=文案、变「复制成功」整块 pointer；Advance4s复位「复制」
  仍整块pointer）、custom_copy_content（TextCopyContent
  202411260001：指针/成功态/剪贴板自定义）、empty_copyable_text
  （空文本仍有copy pointer；点击清空sentinel、成功态pointer）、
  empty_source_custom_copy_content（空文本+TextCopyContent「显式内容」：
  copy整块pointer；点击clipboard=显式内容、成功态pointer）、
  title_copy（H4 发布说明文本default、copy整块pointer、点击复制标题、
  成功态pointer）、disabled_text_still_copyable（TextDisabled文本
  整块default边界；copy pointer、左间隙default、点击剪贴板正确、
  成功态pointer）、typography_option_variants（24样式变体×四主题
  密度=96 tester：secondary/success/warning/danger/strong/delete/
  underline/italic/marked/ellipsis1/2，加 allflags_e1/default/
  secondary/success/warning/danger/disabled 各含Strong+Delete+
  Underline+Italic+Marked+Ellipsis(1/2)+TextCopyContent「组合复制
  内容」；strong_marked六种（仅Strong+Marked、ellipsis0、copyText空，
  default/secondary/success/warning/danger/disabled）；各验文本default、
  copy整块pointer+左间隙default、点击剪贴板
  =原文/自定义、成功态pointer）、theme_density_matrix（Light/Dark×
  standard/Compact：常规+TextDisabled两copy段落；常规文本default，
  恰2个copy按钮逐块pointer/左间隙default，依次点击各得对应文案，
  成功态整块pointer）。
- 旧 HEAD `b739a308` +381行 test：**8 顶层 FAIL/0 PASS、11断言**，首败
  :113/:169/:188/:208/:228/:252/:327/:367×4；当前 PASS，-count3 3.029s/
  -count20 17.321s，既有5个Typography相关测试（TitleTypographyOptions/
  CopyableButtonInlineWithText/TitleRendersAllLevels/ParagraphVariants/
  TypographyThemeAndDensity）PASS(0.375s)。48 Lead overlay **46抓/2
  等价存活**（typo-hovered-only/typo-hovered-or-pressed）：抓到
  all-default/notallowed/text、no-pointer-all、copied-only/not-copied-
  only/tip-copy-only/tip-success-only、copyText空/非空（:169）、
  default/secondary/success/warning/danger/disabled各类型、strong/
  delete/underline/italic/marked、strong∧underline、strong∨underline、
  ellipsis0/1/2（:327）、nonempty-source-only(:188)、hovered-not-
  pressed(:123)、pressed-only/not-hovered-only、target-row(:108)、
  target-icon-only(贴边环点:113抓到，仅图标pointer)、
  light/dark/standard/compact-only、dark×marked、compact×allflags、
  secondary×allflags、allflags-required、custom+strong、
  disabled+custom、strong_marked-only(:327)、empty-source-custom(:208)
  （多为:327）等。2存活等价：Press中心拖出仍pointer
  （实测pressed-drag-out=1、松开在外回0；MyGo v0.11.1 Hovered按住
  自身冻结/pressed.cursor维持pointer，与无条件pointer实际实现一致），
  未按住时按钮外才default。
- 独立审查：A 的 P3（来源路径根 es/style/index.js、mixins 全名
  typography/style/mixins.js）已修；B 的 P2/P3（icon-only 只给14×14
  图标pointer、strong+marked-only、empty-source-custom）已用13点贴边
  环带、各type的strong_marked组合与空文本+自定义内容子测关闭；48
  overlay=46抓/2等价存活。A/B两轮独立审查最终签收 P1=0/P2=0/未关闭P3=0，
  最终哈希复核完成。最终验证：
  typography `9C40098F...0FC9`、test `83BCF1EF...0945`（381行、8顶层+
  4嵌套）；全量 `go test -count=1 ./...` 全绿（ant119.993s/samples54.822s/
  docs/tutorial24.568s/tools/docsite11.752s/gallery6.873s/internal0.492s）；
  gofmt/vet/lint0(v2.15.0)/internal-check/diff-check过，motion40/token22/
  golden1416不变，v2 clean@9dbf0bc2；回填后docs两包 21.262s/11.680s
  PASS。
  详见 `docs/design/16-v1-v2-parity.md` §2 Round 45。

### 静态/交互对齐（Round 44）：FloatButton / BackTop cursor

- antd 6.7.2 `float-button/FloatButton.js:12,93-111` 的 FloatButton
  根渲染 Button：继承 `button/style/index.js:33` 的 pointer，禁用由
  `button/style/variant.js:244-246` 的 `&:disabled` / `.ant-btn-disabled`
  覆盖为 not-allowed；`float-button/BackTop.js:84-90` 的 FloatButton.BackTop
  复用 FloatButton（旧 `back-top/style/index.js:21` 也 pointer）。v1
  `ant/feedback_more.go` 的 FloatButton 是自绘 ButtonBase（无 cursor），
  BackTop 直接复用 `FloatIcon(Up)` + `FloatTooltip(loc().BackTop)` +
  FloatButton，改前启用/禁用全 default。本轮只在根按钮按
  cfg.disabled 设 pointer / not-allowed（`feedback_more.go:455-459`，
  cursor 在 456/458；diff +9 = 5行if/else代码+4行注释）；不改大小/
  圆角/配色/阴影/按压/hover/点击/API/token/golden/v2。
- 边界：v1 无 loading/href/badge/FloatButtonGroup，故不声称 antd
  Button loading 的 default cursor（button/style/index.js:79-82）或
  group；仅根按钮本身 pointer/not-allowed，tooltip 包裹层/图标或描述
  内层不改，按钮外（未按住拖出时）、按钮间 gap、窗口空白仍 default。
  BackTop 只共享
  cursor 的别名封装，不新增 scrollTo/showProgress/visibilityHeight
  行为或动效。Access/a11y 旧状态未改：启用 RoleButton/Focusable=true/
  Disabled=false，FloatDisabled 后 RoleButton/Focusable=false/
  Disabled=true；名字来自 tooltip/description，都没有时为空。顺带核查
  Notification close：antd `notification/style/notification.js:178-201`
  无 cursor 规则，@rc-component/notification Notification.js:164-168 原生 button，
  antd reset 无 button pointer，故 v1 Notification close 保持 default。
- 新增顶层 `TestUIUXFloatButtonCursor`（`ant/uiux_float_button_cursor_test.go`；
  非 TestUIUXMotion*，motion40/token22）**565 行、8 顶层+4 嵌套**：
  circle_tooltip_disabled_toggle（Light std FloatInline+tooltip「帮助」
  40×40 整块 pointer、左右外2px default、Press 仍 pointer、CancelPress
  clicked=0、点击=1；FloatDisabled 后 Disabled=true/Focusable=false、
  整块 not-allowed、点击不增；回启用整块 pointer 点击=2）、
  primary_and_square_description（Row gap12，FloatPrimary circle tooltip
  「主操作」40×40 与无 tooltip square description「帮助」宽40高>40
  逐块 pointer、gap default、各 click1；独立禁用→only that not-allowed、
  other pointer、disabled click不增，回启用 pointer/click1）、
  fixed_placement（非 inline、FloatOffset(6,12)：40×40 整块 pointer、
  左外/窗口空白 default、click1；禁用整块 not-allowed/click不变；回启用
  整块 pointer，换 FloatOffset(1,2) bounds 改变但 pointer、click2，
  自定义位置禁用整块 not-allowed、左外 default；再换 FloatOffset(0,0)
  bounds再变但启用整块pointer/click3、零偏移禁用整块not-allowed/左外
  default/click不增）、
  plain_circle_without_tooltip（Padding20+Row gap12：空 Label 无tooltip
  circle 整块 pointer、左外 default、click1；buttonRect 对空名在
  AccessAll 筛 RoleButton&&Name=="" 并统一断言 Access.Name==name，
  不把 AccessByRole("") 通配当空名；nil OnClick 的 tooltip
  「无回调」circle pointer、gap default、click不变；它禁用→整块
  not-allowed、回启用中心 pointer）、backtop_alias（FloatInline BackTop
  Access 名「回到顶部」整块 pointer、左外 default、click1；禁用
  Disabled/false Focusable、整块 not-allowed、click保持1；回启用整块
  pointer）、initially_disabled（首帧 FloatDisabled inline circle +tooltip
  「初始禁用」、无此前启用/悬停历史：Disabled/Focusable=false、整块
  not-allowed、左外 default、click不增、点击后仍整块not-allowed）、
  field_combinations（四字段组合 + 点击/禁用/回启：primary×square×
  description「主色方形」无tooltip、square无description+tooltip「无
  描述方形」、传入FloatIcon(QuestionCircle)+tooltip「自定义图标」、
  primary无tooltip/description空名；四者启用逐块pointer各click1、全禁
  整块not-allowed clicks不增、回启中心pointer）、
  theme_density_matrix（Light/Dark×standard/Compact：square
  desc+tooltip FloatButton、FloatPrimary circle tooltip「主题主色」与
  inline BackTop三者启用逐块pointer且各click1；禁用三者整块
  not-allowed且click不增；回启用三者中心pointer）。
- 旧 HEAD `0108da62` +565行 test：**8 顶层 FAIL/0 PASS、11断言**，首败
  :101/:182/:250/:341/:382/:416/:458/:527（后者×4）；当前 PASS，
  -count3 0.963s/-count20 5.878s，既有 TestNotificationAndFloatButton/
  TestNotificationTypeRenders PASS(1.575s)。49 Lead overlay **46 抓/3
  等价存活**（enabled-hovered-only/enabled-hovered-or-pressed/
  disabled-hovered-only）：抓到 all default/pointer/notallowed/text、
  swap、enabled/disabled default/text、tooltip/no-tooltip、circle/
  square、default/primary、description/no-description、inline/fixed、
  hovered-not-pressed/pressed-only、callback-required :344/:360、
  default-offset-only :279/:288、target-host、no-pointer-all，以及7个
  组合/空名门控：自定义FloatIcon :458、primary×square :458、
  square无description :458、primary+description :458、primary空名
  :458、非正偏移FloatOffset(0,0) :303、label fallback :340等，示例
  :101/:109/:129/:182/:183/:196/:213/:250/:261/:279/:288/:303/:340/
  :344/:360/:458。
  enabled hovered-only/or-pressed 在按住拖出时 MyGo Hovered 冻结/pressed
  cursor 仍 pointer，与原实现一致；disabled-hovered-only 的 Hovered 在
  btn.Disabled(cfg.disabled) 前求值且指针命中区为真，首帧禁用亦通过。
- 独立审查与最终验证：test `65397CBE...7E60`（565行、8顶层+4嵌套）、
  feedback `9556E4C9...19C2`；全量 `go test -count=1 ./...` 全绿
  （ant137.069s/samples78.520s/docs/tutorial65.491s/tools/docsite44.704s/
  gallery9.152s/internal1.543s）；gofmt/vet/lint0(v2.15.0)/internal-check/
  diff-check过，motion40/token22/golden1416不变，v2 clean@9dbf0bc2；
  回填后 docs两包 12.710s/6.411s PASS。A/B 两轮审查：A 的按拖出
  hovered 等价理由/包名 P3、B 的 AccessByRole 空名通配与 7 个组合门控
  P3 均已改述或补测关闭；49 overlay=46抓/3等价存活。A/B两轮审查最终签收
  P1=0/P2=0/未关闭P3=0，最终哈希复核完成。
  详见 `docs/design/16-v1-v2-parity.md` §2 Round 44。

### 静态/交互对齐（Round 43）：Image preview cursor

- antd 6.7.2 `image/style/index.js:18-29` 的 `.ant-image-cover` 覆盖图片
  整块、`cursor:pointer`（预览触发层）；`:191-210` 的 `singleBtn` pointer，
  `:258-263` 的 `.ant-image-preview-close` 复用 singleBtn；`:299-324` 的
  preview-actions 容器只有布局/底色，`:306-323` 的 `&-action`（antd
  默认缩放/翻转/旋转等）pointer，`:319-322` disabled not-allowed；v1
  既有的 1:1 重置是本地扩展动作，复用同一 actions-action pointer 语义
  （rc-image 1.10.0 Footer.js:117-152 默认 actions 无 reset，仅
  actionsRender 扩展提供）。v1
  `ant/media.go` 的预览触发 `box`、右上关闭 `closeBtn`、工具条 `tool`
  （缩小/放大/旋转）与 `reset`（1:1）都是自绘 ButtonBase（不自动设
  cursor），改前全 default。本轮只在四处补 `Cursor(ui.CursorPointer)`；
  不改打开/缩放/旋转/重置/关闭行为、几何/颜色/动画/API/token/golden/v2。
- 边界：v1 单图预览没有 antd 的 switch prev/next（`:265-274` 的
  switch-disabled not-allowed 不适用）、movable grab/grabbing
  （`:251-256`，图片本体仍 default）、progress；v1 工具按钮无 Disabled
  状态（缩放越界静默钳制 0.25..4），不声称 antd actions-action-disabled
  not-allowed 已对齐；动作 hover 颜色/transition 属旧范围未改；预览
  mask/backdrop 无 cursor 规则保持 default。既有 Access/a11y 未改
  （关闭/工具 RoleButton/Focusable/Disabled=false；非按钮节点只有预览
  Dialog 面板 RoleDialog、name 空、Focusable=false，几何同居中预览图；
  ui.Image 无 Label 按 MyGo access.go:617-618 不进 Access 树，无
  RoleImage/switch/aria）。
- `ant/media.go` 四处（约行）：`box.Cursor(ui.CursorPointer)`（50）、
  `closeBtn.Cursor(ui.CursorPointer)`（82）、工具闭包
  `btn.Cursor(ui.CursorPointer)`（113）、`reset.Cursor(ui.CursorPointer)`
  （139，v1 既有 1:1 扩展重置复用 actions-action pointer 语义）；diff
  +12（四处代码+3行注释），controls golden 1416 不变。
- 新增顶层 `TestUIUXImagePreviewCursor`（`ant/uiux_image_preview_cursor_test.go`；
  非 TestUIUXMotion*，motion40/token22）**288 行、4 顶层+4 嵌套**：
  trigger_and_preview_controls（padding20、ImageWidth(16) 的放大预览
  整块四角+中心 pointer、外1px/padding default；Press pointer/CancelPress
  不打开；点击打开后关闭/缩小/放大/旋转/重置五按钮逐块 checkRect pointer，
  backdrop default，RoleDialog 预览面板（name 空、Focusable=false，五按钮
  外唯一 Access）整块 default，工具间 gap/左内余白 default；
  四工具逐个 Press pointer/CancelPress 不关；依次点击放大/缩小/旋转/
  重置后每次五按钮全部 pointer；关闭 Press pointer/CancelPress 不关，
  点击关闭后触发层 pointer；重开再关）、preview_disabled（无触发/关闭，
  图片中心/角 default）、default_options_preview（`ant.Image(c, src)`
  默认 width=0/preview=true/maxWidth=200：触发层 pointer，右外8px/远端
  x600/外padding default；打开后五按钮 pointer、backdrop/RoleDialog面板
  default、gap/左余白 default）、
  theme_density_matrix（Light/Dark×standard/Compact，
  ImageWidth(16)+ImageMaxWidth(150)+ImagePreview(true)：触发层整块
  pointer→五按钮整块 pointer/backdrop(20,300) default/RoleDialog面板
  与gap/左余白 default→关闭后触发层 pointer）。
- 旧 HEAD `1441bb47` +288行 test **3 顶层 FAIL / 1 顶层 PASS**（6断言，
  首败 :124/:236/:271）；当前 4 顶层+4 嵌套 PASS，-count3 0.770s/
  -count20 3.087s，既有三个 Image 相关测试 PASS(0.443s)。50 个 Lead
  overlay（原46 + 4 个 lowered-level 门控/外溢）**46 抓/4 等价存活**
  （box/btn/close/reset 的 hovered-only）：抓到四处 default/notallowed/
  text、only-box/btn/close/reset、no-pointer-all :124、各自 pressed-
  default :132/:156/:182、icon/text/zoom-rotate 状态 :144/:174、
  tools-container/预览Dialog面板 :148、backdrop :145、width/maxWidth
  条件 :236/:124/:271、Light/Dark/standard/compact/open/closed 等；
  新增 lowered-level：width=0 btn/reset :246、width=0 host 溢出 :238、
  maxWidth=150 panel/tools :276 均被抓。
- 独立审查：A/B 两轮只读审查指出的 3 个测试缺口（default options
  四工具、maxWidth=150 面板/gap、width=0 host 外溢）与 2 个 P3 措辞
  （非按钮节点实为 RoleDialog 而非 RoleImage；1:1 reset 是 v1 本地
  扩展非 antd 默认动作）均已补测/改述；288 版本复审 P1=0/P2=0/
  未关闭 P3=0。B 独立重放 50 overlay=46 抓/4 等价存活并复验角色/
  边界；A 独立复验旧HEAD与源码归属。最终验证：media
  `698462B6...AFD1`、test `3DE89B82...6484`（288行、4顶层+4嵌套）；
  全量 `go test -count=1 ./...` 全绿（ant102.656s/samples42.451s/
  docs/tutorial22.345s/tools/docsite13.378s/gallery6.832s/internal0.617s）；
  gofmt/vet/lint0(v2.15.0)/internal-check/diff-check过，motion40/token22/
  golden1416不变，v2 clean@9dbf0bc2；回填后 docs两包 21.839s/11.425s
  PASS。详见 `docs/design/16-v1-v2-parity.md` §2 Round 43。

### 静态/交互对齐（Round 42）：Upload drag-zone / picture-card / 列表移除 cursor

- antd 6.7.2 `upload/style/dragger.js:17` 整个拖放区 `.ant-upload-drag`
  pointer；`upload/style/picture.js:94-103` picture-card 上传「+」格
  `.ant-upload-select` pointer；`picture.js:171-180` picture-card 悬停
  动作图标（eye/download/delete）pointer；`UploadList/index.js:103-126`
  列表删除动作是 `Button(type=text)`，antd Button 启用时 pointer。v1
  `ant/upload.go` 的拖放区、图片「+」格、图片已有格、文本列表删除按钮
  都是自绘 ButtonBase（不自动设 cursor），图片卡悬停「点击移除」文字
  也未设 cursor，改前全 default。本轮只在四处补 cursor；不改上传/
  移除/对话框行为、几何/颜色/动画/API/token/golden/v2。
- 边界：Upload 无 Disabled API，不涉 antd `upload/style/index.js:29-32`
  的 not-allowed。antd `.ant-upload-list-item` 容器自身无 cursor 规则，
  但 UploadList/ListItem.js:81-88/133-146 在有 url/thumbUrl 时把缩略图/
  文件名渲染为 `<a href>`（picture.js:191-197 缩略图满格），全局 reset
  `a { cursor:pointer }` 使其 pointer；v1 UploadFile 无 url/preview
  链接（该链接 cursor 为已登记边界），v1 只把悬停出现的「点击移除」
  Text 设 pointer，已有图片格整格/文本文件名仍 default 并保留点击移除
  旧语义；v1 无 antd 的 eye/download 动作/状态图标、paint/缩略图焦点
  未改。移除按钮在行悬停时由透明禁用变启用并 pointer（v1
  Disabled(!row.Hovered()) 隐藏/禁用未改，antd 动作 Button 禁用/焦点
  未逐一对齐）；Access/a11y 旧状态未改（拖放区 RoleButton/Focusable、
  移除按钮行未悬停时 Disabled=true/Focusable=false、悬停后 false/true、
  图片格整格 RoleButton）。
- `ant/upload.go` 四处：picture-card 悬停
  `ui.Text(...UploadRemove...).SingleLine().Cursor(ui.CursorPointer)`
  （约109-110）、`add.Cursor(ui.CursorPointer)`（约126-128）、
  `zone.Cursor(ui.CursorPointer)`（约152-154）、`x.Cursor(ui.CursorPointer)`
  （约204-207）。controls golden 1416 不变。
- 新增顶层 `TestUIUXUploadCursor`（`ant/uiux_upload_cursor_test.go`；
  非 TestUIUXMotion*，motion40/token22）**420 行、4 顶层+4 嵌套**：
  text_list_zone_and_remove（拖放区 560×127 整块四角+中心 pointer，文件
  名/下1px gap default；pressed/CancelPress 不打开不改文件；点击
  opens=1/files 不变；DragFiles(zone中心) true→cursor pointer，
  DragFilesOut 后仍 pointer、opens/changes/files 不变；移除按钮 20×20
  四角+中心 pointer、第二行初始也 pointer，CancelPress 不删，点首行只删
  首文件 changes1、Access 消失，次行仍 pointer 点击清空 changes2，空列表
  拖放区 pointer，opens 仍1）、picture_card_add_and_remove（主例传
  Multiple+AcceptHint(图片或PDF)+Extensions(png,jpg)+MaxCount(5)+
  自定义Hint+OpenDialog+OnChange；「+」格 104×104 整块 pointer，Press
  中心仍 pointer、CancelPress 不改 opens/changes/files（0/0/2），再点
  opens1/files不变；已有图片格本体四角+中心 default（antd item 容器无
  cursor；v1 无 url 链接）；移入后「点击移除」Text 中心/左右内点 pointer、
  格左空白 default；第二张动作文字初始也 pointer；pressed/CancelPress
  不删；点动作删首图 changes1；剩余格本体仍 default、其动作文字 pointer，
  点格中心(default)仍能删 changes2；图片清空后「+」格 pointer，opens
  仍1）、options_and_empty（Hint/AcceptHint/Multiple/Extensions/
  MaxCount/OpenDialog 返回甲.txt/OnChange 全传：自定义拖放区 pointer、
  点开 opens1 changes1 files甲.txt，移除 pointer 点击清空 changes2
  Access 消失，拖放区仍 pointer）、theme_density_matrix（Light/Dark×
  standard/Compact；文本区/移除按钮、图片上传格逐块 checkRect 四角+中心
  pointer，图片已有格本体整块 default，悬停文字 pointer；再把 textFiles/
  picFiles 清空后 Frame，空态拖放区/图片上传格仍整块 pointer，旧移除
  文件/pic Access 消失）。
- 旧 HEAD `696d7e78` +420行 test **4顶层全 FAIL**（7条断言失败，首败
  :76/:199/:323/:376）；当前 4顶层+4嵌套 PASS，-count3 0.864s/
  -count20 3.607s，既有 5 个相关测试（TestUploadExtensions/
  TestUploadOpenDialog/TestUploadRender/TestImagePreviewToolbar/
  TestImageAndColorPickerRender）PASS。Lead 70 overlay **65 抓/5 存活**
  （原54 + B 的13个 add-only 选项负向门控 + A 的 zone drag-over/add
  pressed + B 的 compact-inner 子块 pointer）：抓 no-pointer-all、单面/
  全 default/notallowed/text、only-hover/x/add/zone、files 空/非空、
  Light/Dark/standard、picture/nonpicture、picker/onChange/multiple/
  accept/custom-options 全局门控、add-only multiple/accept/exts/maxCount/
  默认 hint/picker/onChange 正负门控、host/row/cell pointer、zone body-
  only/add icon-only/x icon-only、hover/x 首/次项、add 文件空/非空、zone
  maxCount、x/hover onChange/picker、zone FileDragOver default、add
  Pressed default、compact-inner 等（如 :76/:81/:108/:128/:133/:167/:199/
  :203/:222/:230/:244/:286/:323/:376/:381/:386/:396 等）。5 存活均
  等价：zone/add/x/hover 的 hovered-only（hover 条件包住 Cursor，只在
  指针位于区域时可观测）与 add-picture-option（add 仅 cfg.picture 分支
  存在，恒真）。B 对不可变 420 快照重放原54 overlay 仍49抓/5存活并独立
  复验 compact-inner 被抓/边界采样；A 最终 P1=0/P2=0，其 antd url/
  thumbUrl `<a href>` pointer 文档措辞已并入边界；B 确认 420 快照无
  未关闭实现/测试 P1/P2/P3。最终验证：upload `72E78BCD...A8B7`、test
  `200DDDF2...09D92`；全量 `go test -count=1 ./...` 全绿
  （ant153.599s/samples79.088s/docs/tutorial90.759s/tools/docsite25.416s/
  gallery6.836s/internal0.829s）；gofmt/vet/lint0/internal-check/
  diff-check 过、motion40/token22/golden1416 不变、v2 clean@9dbf0bc2；
  回填后 docs 两包复跑 PASS（20.781s/11.389s）。详见
  `docs/design/16-v1-v2-parity.md` §2 Round 42。

## [1.0.2] - 2026-12-17

### 修复（v1.0.2）

- **修复 `go get .../ant@v1.0.1` 无法通过模块代理下载**：`samples/testdata/golden/controls/`
  下 1412 张逐示例截图基线原文件名含中文与全角标点，Go 模块 zip 规则拒绝非 ASCII 路径
  （`malformed file path ... invalid char`），`proxy.golang.org` 打包失败。现全部改为
  ASCII 文件名 `<分组标识>-<序号>-<组合>.png`（`internal/golden.ControlFile`，示例测试与
  `tools/docsite` 共用）；`internal/check` 新增模块路径校验，禁止再引入非 ASCII 文件名 /
  Windows 保留名 / 段尾点。
- **修复 Linux / macOS 视觉回归跨平台「尺寸不同」误报**：逐示例画布按内容自适应高度，
  不同平台字体度量会让部分示例高度差 8–72px。`internal/golden` 新增
  `CrossPlatformAutoHeight`（固定宽度、允许高度差 ≤128px，超出区域按画布底色补齐后
  计入像素占比），逐示例测试改用 `FromEnvAutoHeight()`；`Exact` 与固定尺寸的 Gallery
  比对语义不变。

## [1.0.1] - 2026-12-16

### 修复（v1.0.1）

- **Markdown 示例的 emoji 基线跨机器不稳定**：「Markdown 语法扩展」示例用系统 emoji
  字体渲染 `✅`，不同 Windows 机器的 Segoe UI Emoji 字体会产出不同字形（白边绿底方框 vs
  彩色勾选），导致 4 张逐示例基线在基线平台也会失配。示例表格状态改用稳定文字「完成」，
  并重生成 4 张基线（此前 v1.0.0 的基线提交在本地也复现不一致）。
- **清理 148 个孤儿截图基线**：`samples/testdata/golden/controls/` 里残留着
  「输入框」分组序号整体后移前的 37 个旧标题 × 4 组合文件（如 `输入框-20-时间禁用`、
  `输入框-44-数字带单位` 等）；它们不被任何示例引用。已按当前注册表实际渲染出的
  文件名集合删除，基线目录从 1560 张回到 **1412 张（353 示例 × 4 组合）**。
  文档中误写的 1560 / 352 同步改为 1412 / 353。
- **发版文档口径对齐**：`docs/design/06`、`07` 的 Go 版本 1.27.4 → 1.27.3、版本状态
  改为 v1.0.0 已发布（2026-12-16）、过期「尚未实现」说明修正。

## [1.0.0] - 2026-12-16

### 新增（wasm 窄屏适配）

- Gallery 编译为 wasm 后在窄于 768px（antd `md` 断点）的浏览器窗口自动切换
  到手机布局：隐藏固定侧栏，顶栏汉堡按钮唤出 `ant.Drawer` 承载导航（点项自动
  关闭）；工具条在窄屏改为每组独占一行；总览卡片不再预留侧栏宽度。桌面因
  `MinWidth=960` 永远走原布局，视觉零变化。详见 `docs/design/07-samples-gallery.md` §12。
- 窄屏下超宽示例（Transfer 双栏、宽表格等固有宽度超出屏宽的内容）不再被卡片
  右缘裁切：示例预览套双向滚动容器（antd 文档 demo 预览区同为 overflow: auto），
  手指左右拖动可见全部内容；竖向拖动仍由页面滚动接管；滚动位置按页保存。
- 总览卡片点击进入控件页时同步 wasm 深链的 URL hash（此前分享链接落在总览）。

### 优化（Gallery 手机端体验）

- **触控目标全部达标**（Apple HIG / Material 44px 标准）：汉堡按钮 44×44；
  抽屉导航项 44px、分类头 36px（仅触屏抽屉，桌面侧栏不变）；工具条分段
  控件 Large 档（36px）；品牌色色板 20→36px 且间距拉开；卡片操作按钮
  24→32px。此前 20–28px 的目标在手机上几乎点不中。
- **总览页两列卡片**：窄屏列宽下限 210→160px 走两列、卡片高度 120→72px
  （宽屏不变）。此前单列 120px 高，7 张「通用」卡片就占满一整屏。
- **亮暗切换收进顶栏**：手机上最常用的操作一键直达，同时工具条纵向占用从
  每组一行（约 265px）压缩到两行（约 100px），首屏多出约 150px 展示内容。
- **安全区**：窄屏根容器读取 `c.SafeArea()` 做内边距，内容不再被刘海 /
  状态栏（顶）与手势条（底）遮挡。
- **卡片内边距收紧**：窄屏把标题区 / 预览区 / 操作条 / 代码区 / 总览页的
  水平内边距从 32px 收紧到 16px，预览视口宽度多出 32px。
- **浏览器返回键 / 返回手势可用**：新增 `hashchange` 监听（`watchHashPage`
  + `applyHashPage`），手机上返回手势、桌面返回键切换控件页立即生效。此前
  返回只改 URL hash、界面不动，看起来「没反应」；深链 `#/页名` 首帧直达不受影响。
- 新增 5 个回归测试：触控目标尺寸阈值（44/36/32px）、顶栏亮暗切换、
  工具条两行紧凑排布、卡片内边距收紧、hash 页名解析（合法 / 未知 / 未变化）。
- 已在真实浏览器以 390×844 视口核对：总览两列卡片、内容页两行工具条、
  Transfer 横向滚动、`#/Table` 深链与 hash 切换均正确，右内缘无裁切。

### 修复（触屏与键盘可达性）

- `AllowClear` 的清除按钮不再依赖悬停：输入类（TextInput / TextArea /
  NumberInput / 大文本缓冲输入）有值即显示（对齐 antd 6.7.2 genAllowClearStyle，
  本就没有悬停门控）；选择类（Select / SelectMulti / SelectSearch / Combobox /
  Autocomplete / Cascader / TreeSelect）改为「悬停或持有焦点或设备不能悬停」
  三条件之一（对齐 antd Select 样式的 `&:hover, &:focus-within` +
  `@media(hover:none)`）。此前手机（触屏无悬停态）上清除按钮永远无法出现，
  键盘 Tab 聚焦时也不显示。新增 `ant/allowclear_test.go` 三个回归测试。

### 新增（第九轮 API 终检，打 tag 前）

- `PresetMagenta` / `ColorMagenta`：官方洋红色板（`generate("#EB2F96")` 亮暗
  两套，先用官方算法逐值验证既有色板后同法生成）；`TagMagenta` 从「紫 + 红」
  混色近似改为官方色板。`ButtonColorKind` 补齐 antd 6.7.2 Button color 枚举
  中的 magenta（其余 9 个取值因本库色板未收录暂不导出，godoc 已注明）。
- godoc 示例守卫 `TestGodocExamplesRun`：解析 example_test.go，断言每个
  Example 的函数体内带 `// Output:` 注释（go/doc 识别的正是这个位置）。

### 变更（破坏性）

- **`SplitSize(*float32)` → `SplitSizeDIP(*float32)`**：分隔面板首栏尺寸是裸
  DIP，按 R5 补 `DIP` 后缀（同 `AffixTopDIP` / `IconSizeDIP`）；初始值改用
  主题单位（50 / 25 单位），紧凑密度下自动缩小。台账见
  `docs/design/14-api-review-1.0.md` §5.15。

### 修复

- Gallery 两个独立的步骤条示例（当前步状态 / 条目状态）此前共用同一个
  `ui.Local` 状态键，点击其中一个会同步改动另一个的当前步；已改用各自的键。
  同时新增 `TestUncontrolledStateIsolation`，固化「库内自管状态在多实例间隔离」这一契约。

### 变更（破坏性，API 易用性第七轮）

- **`PaginationPageSize(*int)` → `PaginationPageSize(n int)`**：每页条数改为调用方
  只给初值、之后由控件自己保存（与 `TablePageSize` 同一约定），常规用法不再需要
  为页码大小声明一个状态变量。台账见 `docs/design/14-api-review-1.0.md` §5.13。

### 新增（API 易用性第七轮）

- `Title(c, s, level, opts ...TypographyOption)`：标题与 `Paragraph` 共用文本属性
  （`TextCopyable` / `TextEllipsis` / 语义色等，antd 的 Title 同样继承 Text 的属性）。
- `PopoverTitle(s)`：气泡标题（600 字重 + 1px 分隔线），不必在内容里手写加粗标题。
- `TagPreset(ant.PresetPurple)`：一行取色板预设色标签（`TagColor` 继续用于任意色值）。
- `BadgeDot(c, fn, opts ...BadgeOption)`：红点颜色可用 `BadgeColor` 覆盖（如「在线」
  用成功色）。
- `SidebarItem` 的 `id` 留空时回退 `label`（与 `AnchorItem.ID` / `TransferItem.Key` /
  `TreeNode.Key` 同一约定）。

### 变更（破坏性，冗余选项移除）

- **移除 `StepsError(i)`**：它只在「第 i 步恰好是当前步」时生效，等于
  `StepsStatus(ant.StepError)` 的一个更弱、更容易踩空的重复写法。步骤状态统一为
  两种表达——当前步用 `StepsStatus(...)`，任意一步用 `StepItem{Status: ...}`。
  台账见 `docs/design/14-api-review-1.0.md` §5.12。

### 补齐（共享选项不再被静默忽略）

以下选项此前传给对应控件会被静默忽略，现已生效（`ControlOption` 的「同一语义、
处处同名」承诺又少了 19 个例外）：

- `AriaLabel`：Link / Checkbox / CheckboxState / CheckboxGroup / Radio / Segmented /
  Toggle / ToggleGroup；并修复 ColorPanel（godoc 一直声明可用，实现漏接）。
- `AllowClear`：SelectSearch / Combobox / Autocomplete（悬停时出现清除按钮，
  SelectSearch 按 antd 以清除按钮替代下拉箭头）、TextInputBuffer / TextAreaBuffer。
- `Placeholder`：TokenField（显示在标签后的输入位）。
- `Invalid` / `Warning`：DateInput / TimeInput / DateRangePicker 显示语义色描边。
- `TablePageSize(n)` 单独传入即分页：页码默认由控件自己保存，不再要求与
  `TableCurrent` 成对使用（此前只传它会被静默忽略）。

### 新增

- `TagColor(ui.Color)`：自定义实底标签（antd `color` 传任意色值），预设色仍用
  `TagSuccess` / `TagPrimary` 等。

### 修复（Gallery）

- 两个写了却从未注册的示例片段（`timelinepending`、`stepperrange`）已清理；
  「指定出错步骤」示例改用 `StepItem.Status`；新增「日期校验态」示例；
  标签 / 标签输入 / 缓冲输入 / 表格分页 / 自定义候选示例展示上述新行为。
  适用矩阵与各控件 godoc 的生效范围声明已逐格对账。

### 变更（破坏性，打 tag 前可选参数降为 Option）

- **可选参数不再要求调用方提供，未指定即用默认值**（用户反馈：API 要对调用者
  简洁，特殊需求用 Option 定制；台账见 `docs/design/14-api-review-1.0.md` §5.11）：
  - `Slider(c, value, lo, hi, opts...)` → `Slider(c, value, opts...)`：取值区间默认
    0–100，用共享选项 `NumberRange(lo, hi)` 调整。
  - `Rating(c, value, max, opts...)` → `Rating(c, value, opts...)`：满分默认 5，
    用 `RatingMax(n)` 调整。
  - `Collapsible(c, label, open, fn)` → `Collapsible(c, label, fn, opts...)`；
    `AccordionItem(c, title, open, fn)` → `AccordionItem(c, title, fn, opts...)`：
    展开状态默认由控件自己保存，调用方不必再声明状态字段；初始展开用
    `CollapsibleDefaultOpen()`，需要程序控制时用 `CollapsibleOpen(*bool)`。
  - `SidebarSection(c, title, open, fn)` → `SidebarSection(c, title, fn, opts...)`：
    默认是不可折叠的分组（原 `open` 传 `nil` 的含义）；可折叠用
    `SidebarSectionCollapsible()`（状态由控件保存）或 `SidebarSectionOpen(*bool)`
    （受控）。
  - `Split` / `SplitVertical` / `SplitPercent` / `SplitVerticalPercent` 的位置指针
    从第二个位置参数移除：分隔条位置默认由控件自己保存；需要程序控制时用
    `SplitSizeDIP(*float32)`（尺寸，裸 DIP）或 `SplitRatio(*float32)`（百分比）绑定。
- **修复 `NumberStep` 对 Slider 不生效**：此前该选项被静默忽略（Gallery 的
  「固定步长」示例声称吸附但实际连续），现在取值按步长吸附。

### 变更（全量 API 终检：简洁性与可定制性）

- **数据条目 Key/ID 留空回退 Label**：`TransferItem.Key` 与 `AnchorItem.ID` 不再
  必填——`Transfer` / `Anchor` 入口把留空的 Key/ID 回退为 Label（不改调用方切片），
  与 `TreeNode.Key` / `CollapseItem.Key` / `ContextMenuItem.ID` / `TableColumn.ID`
  的既有约定对齐；最简用法 `ant.Anchor(c, active, []ant.AnchorItem{{Label: "介绍"}})`。
- **Modal 补齐 antd 可定制项**：新增 `ModalWidth(units)`（面板宽度，默认 130 单位
  = antd 520px，传大宽度不会被默认上限钳回）；新增 `ConfirmDanger()`（确认框的
  确定按钮转危险色，删除类操作用；与 `PopconfirmDanger()` 命名一致）。
  台账见 `docs/design/14-api-review-1.0.md` §5.10。
- 受视觉变化影响的 8 张逐示例基线（反馈-02 / 反馈-19）需在基线平台（Windows）
  `make baselines` 重新生成；非基线平台按 manifest 跳过比对。

### 变更（破坏性，打 tag 前提示类 API 一行化）

- **提示类构造函数的可选文案从位置参数降为 Option**（用户反馈：弹提示应一行
  调用，不应把细节暴露给调用者拼凑；台账见 `docs/design/14-api-review-1.0.md` §5.9）：
  - `Notify(c, title, description string, opts...)` → `Notify(c, title string, opts...)`，
    新增 `NotifyDescription(s)`；一行错误提示即 `ant.Notify(c, "这是一个错误", ant.NotifyType(ant.StatusError))`。
  - `Notification(c, open, title, description string, opts...)` → `Notification(c, open, title string, opts...)`，
    新增 `NotificationDescription(s)`。
  - `Confirm(c, open, title, message string, opts...)` → `Confirm(c, open, title string, opts...)`，
    新增 `ConfirmContent(s)`；只给标题即可弹出确认框。
  - 形态与 `Alert(c, title, opts...) + AlertDescription` 统一，符合 AGENTS.md 2.3
    「可选数据一律走 Option」公约。迁移：第二个文案参数包一层对应 `XxxDescription` /
    `ConfirmContent` 即可；samples、godoc 示例与迁移文档已同步，API 基线已重生成。

### 修复

- **Gallery 101 页逐页 1:1 视觉全检后的修正**（亮 / 暗 / 紧凑 / 窄窗口全覆盖截图，
  对照 antd 6.7.2 源码；台账见 `docs/design/14-api-review-1.0.md` §5.8）：
  - **Badge / BadgeDot** 改画在锚点的 DrawOver 里：此前走窗口级 Overlay，不随
    滚动容器裁剪，滚出视口的徽标会浮在粘性页头上、被边缘避让钳到视口底边叠在一起。
  - **行内表单**的各字段回到同一行（`FormItem` 的字段容器此前建在 inline 分支
    之前，空的 FillWidth 列把每个字段挤成独占一行并多出空行）。
  - **`SidebarItem`** 的选中 / 悬停底色不再越过右侧分割线。
  - 对照 antd 6.7.2 源码对齐：Table 表头内边距随尺寸档、空数据占位居中、带边框线
    色、表头分隔线、排序箭头；QRCode 白底黑码 + 面板样式 + 默认 160 + 整数模块位图；
    Anchor 连续轨道与标题色；Tree 选中文字色与胶囊；Steps 自定义图标、连接线取色
    （按下一步状态）与紧凑档 1px 连接线；Slider 刻度圆点与刻度文字；Rating 星距；
    NumberInput 步进按钮悬停 / 聚焦才显示；禁用态配色（Combobox / Autocomplete /
    SelectSearch / SearchInput / Toggle / Radio）；SelectMulti 标签尺寸与图标色；
    Card 头部高度与小号内边距；Collapse 族内容区顶边线与圆角 8；Descriptions 冒号 /
    标签色 / 线色 / 内边距；Tag 预设色；Pagination 选项间距与快跳宽度；Statistic
    前后缀字号；Spinner 纵向排布；Alert 带描述内边距；Upload 悬停显示移除、圆角与
    缩略图图标；Transfer 操作按钮状态、面板尺寸、头部与空态；Skeleton 度量与
    宽度规则；Tabs 竖向分隔线；Segmented 圆角与选中块；Timeline 待办尾线；
    FloatButton 方形带文字纵排；Switch 禁用把手阴影；Avatar 对齐；Paragraph
    复制图标紧跟文本；ContextMenu 触发行撑满。
  - Gallery：代码区长行自动换行、去掉双层底色；侧栏选中项居中滚入、分类头间距、
    紧凑档最小宽度；底部安全区避免悬浮按钮压住操作条。新增
    `gallery/audit_full_test.go` 全覆盖截图执行器（逐屏滚动扣掉粘性页头）。
  - 示例修正：ColorPicker 硬编码亮色主色、Sidebar 高度与对齐、Tabs / RichText /
    Empty / Accordion / CodeEditor / Collapse 示例内容与描述。
  - 受影响的 549 张逐示例基线与 4 张 Gallery 级基线重生成。

### 变更（破坏性，1.0 冻结前第六轮 API 全检收口）

- **死导出取消导出（apidiff 确认仅此 2 处不兼容）**：`SelectionBgHover`（全仓库
  零调用，色阶映射体系里唯一「只写不读」的导出，选中项悬停底色可由
  `BgHoverColor(t, t.Accent)` 等价取得）；`CodeEditorBuffer`（不出现在任何
  ant 函数签名、无调用场景的别名导出）。api/ant.txt 基线已重生成。
- 其余本轮修复均为行为与文档修正，不触碰导出面；逐条台账见
  `docs/design/14-api-review-1.0.md` §5.7。

### 修复

- **第六轮全检的行为缺陷修复**（8 组并行复核，逐条经主审源码验证）：
  - `Cascader` / `TreeSelect` 触发器再点击可收起浮层（此前只开不关，
    与 SelectMulti / Popconfirm / ColorPicker 的 toggle 不一致）。
  - `ModalOnCancel` 在点遮罩与按 Esc 时也会触发（此前 godoc 声称四条路径、
    实际只有按钮两条生效——原生 Dismissed 边沿此前未被读取）。
  - `TextCopyable` 的复制按钮回到文本同行末尾（此前因 MyGo 元素创建即挂
    父节点，按钮掉到下一行行首；`withCopyAction` 改收构建闭包）。
  - `CarouselAutoplay` 悬停是真暂停（此前截止期挂起，移出立即补翻一页；
    现在移出后重新起算满间隔）。
  - `AllowClear` 的清除按钮统一为「有值且悬停时出现」（godoc 契约；此前
    TextInput / TextArea / Select 家族有值即常显，与 SelectMulti / NumberInput /
    Cascader 的门控分裂）。
  - 禁用态视觉：Checkbox 族 / Slider / RangeSlider / Segmented / ToggleGroup /
    Rating 星级补关 MyGo 的 50% 自动淡出（显式 antd 禁用色不再被再洗一层；
    Rating 此前与自身「不整体淡出」的注释相反）。
  - `TableBordered` 表头单元格间补竖线（此前仅表体画，表头表体列分隔断裂）；
    虚拟滚动路径的行分隔线统一 colorSplit（此前与全量路径不同色）；
    `TableSelectionOf` 误配 `Table` 的校验改为空表也能当场报错（此前
    `len(keys)==len(rows)` 在空表漏网）。
  - `Progress` / `ProgressCircle` 百分比文字钳制到 0–100（此前 150 显示
    「150%」，与 godoc 的截断声称不符）；线形 success / error 徽标的勾叉
    色改固定白（暗色下 t.Surface 是深色，与 alertGlyph 画法不一致）。
  - `SpaceCompact` 单子项保持完整圆角（此前被裁成只有左侧圆角）。
  - `Combobox` / `Autocomplete` / `SelectSearch` 接通 `OnSubmit`（Enter 未
    命中候选时触发；此前静默忽略且无标注）。`TextInputBuffer` 补接
    `Placeholder`（godoc 与矩阵此前已声称生效）。
  - godoc 失实修正约 30 处（StepsPercent 环形进度、SidebarSection 标题色、
    DateInput / TimeInput 的 InputReadOnly / OnSubmit 实为不生效、AlertBanner
    内边距、List 内边距、cellPad 注释、TableColumn.ID 用途、Avatar 字号、
    OnClick 的 v0.10.0 陈述、ButtonAutoInsertSpace 变体清单、MarkdownSyntax
    的默认值与常量名、GridViewHeightDIP 的 0 高语义、cssColor 位数、
    VerticalDivider 生效范围、FormItem 三处前置条件 / 优先级等）。
  - 示例修正：DropdownDelay 示例的标题 / 文案把「关闭延迟」错写成「弹出延迟」
    且标错 antd prop 名；StepsError 示例漏「仅当前步生效」约束。
- 76 张受影响截图基线重生成（禁用态、带边框表格表头、可清除输入悬停门控、
  可复制文本布局、线形进度徽标、下拉延迟示例改名）。

### 变更（破坏性，1.0 冻结前第五轮 API 复核定稿）

- **共享选项适用矩阵补全**（`ant/option_matrix_test.go`）：此前只登记 20 个控件，补齐
  其余 17 个收 `ControlOption` 的构造函数（Checkbox / CheckboxState / CheckboxGroup /
  Radio / Toggle / ToggleGroup / Link / DecimalInput / TextInputBuffer / TextAreaBuffer /
  DateRangePicker / Calendar / ColorPanel / EditableText / TokenField / RangeSlider /
  SwitchWithLabel），新增 `OnClick` 列，并修正 6 个与实现相反的格子（Switch 的
  Loading、SearchInput 的 AllowClear、ColorPicker 的 OnChange 实为生效；Slider 的
  AriaLabel、Rating 的 Size 实为不生效，Rating 的 AriaLabel 实为生效）。新增守卫：
  解析 `ant/` 源码，收 `...ControlOption` 的导出构造函数漏登记即测试失败；每个收
  `ControlOption` 的构造函数 godoc 现在都写明生效 / 不生效的共享选项。
- **改名（R1 / R3 对齐，apidiff 确认仅此 5 处不兼容）**：
  `InputWarning()` → `Warning()`（对 Select / Cascader / TreeSelect 触发器同样生效，
  `Input` 前缀误导，与 `Invalid(true)` 配对）；`SelectMaxCount` → `SelectMultiMaxCount`
  （只对 SelectMulti 生效）；`TourOkText` → `TourFinishText`（antd Tour 最后一步是
  finish 按钮）；`ModalHideCancel()` → `ModalShowCancel(b bool)`、
  `ProgressHideText()` → `ProgressShowText(b bool)`（默认开的属性统一为 bool 形态，
  不再使用倒置的 Hide 形态）。
- 新增导出 `TextKindDisabled`（此前 `TextType` 无法表达禁用态）。

### 修复

- **发版前第五轮 API 全检的行为缺陷修复**（逐控件通读 + Tester 探针复现）：
  - **内存泄漏**：`palette.go` 的 `scaleCache` 以 `*ui.Theme` 指针为键，而 `Apply` /
    `Sub` 每帧经 `toTheme` 生成新的主题指针，缓存每帧新增条目且永不回收。改为按
    亮 / 暗预建的两张静态索引表（同时去掉热路径上的互斥锁）；上一条日志里
    「`scaleCache` 有界」的说法有误，以本条为准。
  - `DecimalInput` 不传 `DecimalBounds` 必然 panic（原生要求步长为正小数）：缺省
    步长改为 1，`lo` / `hi` 空串仍表示不限制。
  - `Select` 的清除按钮在同一帧触发两次 `OnChange`；`SelectOf` 清除后泛型值不归零、
    下一帧触发器回弹旧选项。
  - `TreeSelect` 点击分支节点会「选中分支 + 关闭浮层」，二级节点很难点到：现在点击
    分支只展开 / 折叠，叶子才选中。
  - `SelectSearch` 的 `*selected` 只在首帧读取，程序化改值不生效：现在它是唯一真源；
    `Transfer` 的 `*right` 同样只在首帧读取，调用方的「清空 / 重置」被忽略——现在每帧
    以调用方的值为准。
  - `Dropdown` 在点击触发模式下用内部 `OnClick` 开合菜单，调用方经 `DropdownButtonStyle`
    传入的 `OnClick` 会覆盖它，菜单永远打不开：开合改为直接读取触发器的点击边沿。
  - `Link` 收 `ControlOption` 却忽略 `OnClick`；`SwitchWithLabel` 在 Loading 态点击文字
    仍会切换；`Slider` / `RangeSlider` 忽略 `AriaLabel`；`DecimalInput` / `Calendar` /
    `TokenField` / `EditableText` 忽略 `AriaLabel`；`TextInputBuffer` / `TextAreaBuffer`
    忽略 `Placeholder`。
  - `NumberInput`：清除按钮把值置为 0，`NumberRange` 不含 0 时清出越界值（现在清到
    区间内最近边界）；`Invalid` / `Warning` 只在悬停或聚焦时可见（现在静态可见，与
    TextInput 一致）；补 `OnSubmit`。Buffer 两个输入框同样补齐静态校验描边。
  - `Markdown` 不跳过 nil 选项（违反包级 nil 契约）。
  - `StepsStatus` 的 `StepWait` / `StepProcess` / `StepFinish` 曾是静默空操作，现在都
    作用于当前步；`StepsError(i)` 的 godoc 写明只在该步为当前步时生效。
  - `PasswordInput` 的 godoc 承诺「后传的 InputSuffix 生效」，实际内置眼睛按钮永远
    覆盖调用方的后缀：现在调用方的 `InputSuffix` 可以替换眼睛按钮。
  - `TableBordered` 与 `TableRender` 同用时单元格竖线丢失。
  - 图标 `More` 的子元素带硬编码 `fill="#333"`，暗色主题下几乎不可见：修正常量，
    `tools/genicons` 改为剥离子元素填充色，并修正其写错的 `package icon` 包名；
    新增守卫测试断言所有图标常量不含硬编码填充色。
- **发版前全仓逐文件复核（1.0 冻结前的最后一轮代码质量修复）**：对 `ant/` 全部
  51 个非测试源文件及 `internal/` 逐个通读复核，修复项：
  - 构建期全局状态残留：`ant.Form` 的 `formItemInvalid`、`Accordion` 弹栈、
    `CheckboxGroup` 组栈、`compactJoin` 复位共 4 处改为 `defer` 恢复（用户内容
    闭包 panic 时不再把构建栈/标志泄漏到后续帧）；`checkboxGroupDisabled` 由裸
    `int` 改 `atomic.Int32`，与其他构建期全局态的并发防护公约对齐。
  - 重复实现收敛：TextInput / TextArea / NumberInput 三处清除按钮收敛为共享
    `clearControl`；`Table` 表头全选与行点击两套选择谓词统一为内部 `tableSel`
    （6 个方法）；`Steps` 标题色三处 switch 提取为 `stepsTitleColor`。
  - 冗余代码清理：全仓 26 处 Go 1.22+ 已无必要的循环变量拷贝（`x := x`）
    移除；`Table` 死条件与三重判空收敛；`nav.go` Pagination 冗余嵌套
    `row.Children` 包装移除；`input.go` 一次性 helper `tOf` / `tSpace` 内联、
    数字输入框宽度魔法数提取为命名常量（22.5 / 32 units）；`data.go` 一处
    `wastedassign`。
  - 文档笔误：`divider.go` godoc 示例 `ant.TextLeft()` 更正为
    `ant.DividerTextLeft()`；`stepsSection` 补文档注释；`ant/doc.go` 约定段补记
    `SizeKind` 等类型别名经 internal 转发的已知瑕疵（v1.0 不动，v2 收敛）。
  - `internal/golden`：空图（0×0）比对时 `0/0` 产生 NaN 导致容差比对误判
    失败的边界修复。
  - `.golangci.yml`：在 `standard` 之上启用 `copyloopvar` / `wastedassign` /
    `usestdlibvars` / `misspell` / `nolintlint`；以上修复后全仓 `gcl run`
    0 issues。
  - **视觉变化提示**：NumberInput 的清除图标由裸 `Close` 轮廓统一为实心
    `CloseCircleFilled`（与其余输入类控件一致），对应截图基线需 `make baselines`
    重拍后方可通过像素回归。
  - 记录但未修（避免行为/基线变化，v2 处理）：`qrcode.go` 的 `qrCache` 按
    内容字符串无上限增长，动态内容场景存在内存增长风险（`svgCache` 以进程内
    不可变的图标常量为键，有界）。

### 文档

- **第五轮 API 复核的 godoc 修正**（约 40 处，均为注释与实现不符）：`Card` 示例
  实参顺序错误、`TableRender` / `TableOf` 示例调用了不存在的 `ant.Text`、
  `Popover` / `Drawer` / `Tour` 示例用 view 函数内的局部变量保存 open（即时模式下
  每帧重置）、`ModalOnOk` 的关闭顺序、`TextCopyable` 的出现时机、`BorderBeam` /
  `Masonry` 冒称 antd 组件、`ColorPicker` / `Row` / `Spinner` / `DecimalInput` 补与
  原生同名控件的差异声明、`Combobox` / `Autocomplete` / `SelectSearch` 的分工与
  `OnChange` 触发时机、`Tabs` 不渲染内容面板与互斥选项、`FlexWrap` 纵向无效、
  `Pagination` 的 `total` 随 `PageSize` 改变含义、`TablePageSize` 须与 `TableCurrent`
  成对、`TreeNode.Key` 唯一性、`TreeAllExpanded` 的简化语义、`NumberRange` /
  `NumberStep` 对 Slider 不适用、`Icon` 接收的是常量值而非名字符串、
  `FormItem` 不存在的「三档尺寸」、`SpaceVertical` 重复注释、`FormItemRequired`
  同时是校验规则、`TimelineColor` / `StepStatus` 为何不复用 `ant.Status`、
  `PresetName` 与 `Preset` 无关、`Apply` 的根背景与 toast 视口说明等。
  `ant/doc.go` 约定段补记：事件选项名跟随 antd prop、条目字段跟随 antd、返回值
  可能是包裹容器、枚举常量前缀的例外。
- **逐示例截图补全（1408 张）**：此前固定 480×360 画布，12 个示例被裁掉一部分（「四种结果页」只看得到第一张、「按钮颜色与变体」缺最后几行、「日期范围」「总数与页长」右侧被切），54 个弹出类示例的截图里只有触发按钮（对话框 / 抽屉 / 轻提示 / 通知 / 气泡 / 引导 / 下拉 / 日期 / 取色 / 自动补全 / 提及 / 图片预览 / 折叠展开），5 个含加载动画的示例没有截图。`TestControlScreenshots` 改为：画布按内容自适应（宽 480 起、高 360 起，放不下时加宽 / 加高，铺满与固定定位的示例除外）；弹出类示例按 `controlInteractions` 表先点开触发器（找不到目标直接失败）；用 `ui.TesterOptions{Now}` 固定时钟，动画示例进基线。顺带修正 `animated` 表里 RemoteImage 的分组名笔误（「原生补全」→「原生补充」，此前从未生效，其占位态截图一直在基线里）。`tools/docsite` 改为从 PNG 读实际尺寸写 `<img width height>`；各文档的基线计数同步为 1408。
- **README 截图重拍（2 倍像素密度）**：`docs/images/` 四张图全部按当前 Gallery 重新生成——`home.png`（组件总览）、`gallery.png`（Button 页，亮色，展开第一张卡片的代码）、`gallery-dark.png`（Alert 页，暗色）、`quickstart.png`（最小示例）。此前的截图是旧版 Gallery（99 个控件 / 无工具条），且暗色图出现「内容是 Alert、侧栏高亮 Button」的错位。`TestWriteDocsScreenshots` 改为：每张图独立 `Gallery`（状态不串图）、注册清单复用 `registerAllDemos`（与 `main.go` 一致，含 Theme 分组）、`Tester.SetScale(2)` 以 2 倍像素密度渲染（1280×800 DIP → 2560×1600 PNG，`WRITE_DOCS_SCALE` 可覆盖）、`png.BestCompression` 压缩。英文 README 新增 Screenshots 一节，中英文图注按实际内容改写。

> 本节汇总自 v0.6.0 之后的全部变更：其中 v0.6.1 / v0.7.0 / v0.7.1 三个已发布版本此前未在
> 本文件单独建档，要点见下方对应小节；**1.0 起 `ant` 的公开 API 冻结**（只增不删，破坏性
> 变更只在主版本），0.x → 1.0 的完整改名对照见 `docs/design/08-migration.md` §6，
> 版本基线决策（基于 MyGo v0.11.1）见 `docs/decisions/0003`。

### 变更（破坏性）

- **发版前第四轮复核（导出面逐条重跑 R1 / R3 后的收尾）**：上一轮漏检的 3 个
  默认关的 `bool` 开关改为无参——`InputReadOnly(true)` → `InputReadOnly()`、
  `DropdownDisabled(true)` → `DropdownDisabled()`、`PaginationDisabled(true)` →
  `PaginationDisabled()`（与 `FloatDisabled()` 同形）；输入框前置 / 后置标签选项
  补上控件前缀：`AddonBefore` / `AddonAfter` → `InputAddonBefore` / `InputAddonAfter`
  （与 `InputPrefix` / `InputSuffix` 同族）；取消导出两个 godoc 自述「包内使用」的
  helper `Loc()` / `Sprintf()`（调用方用 `CurrentLocale()` / `DefaultLocale()`）。
  对照表见 `docs/design/08-migration.md` §6 末尾，台账见 `docs/design/14` §5.5。
- **1.0 定稿收尾审核（第三轮，冻结前最后一轮改名）**：按 AGENTS.md 2.3 的 R1–R9
  对导出面做自动化复核（选项命名、位置参数 ≤3、开关选项形态、godoc 完整性与
  同名异义声明），修正 4 处开关型选项形态（R3：默认关的开关应为无参）：
  `FormItemRequired(true)` / `TableBordered(true)` / `PaginationQuickJumper(true)` /
  `TransferSearchable(true)` 改为无参 `FormItemRequired()` / `TableBordered()` /
  `PaginationQuickJumper()` / `TransferSearchable()`（调用方此前全部传 `true`，去掉
  参数即可）；`FloatContent` → `FloatDescription`（对齐 antd 6 的 FloatButton `description`）。
  审核台账见 `docs/design/14-api-review-1.0.md` §5.4。
- **1.0 逐控件审核后的选项定稿（第二轮改名）**：通读 `ant/` 全部控件代码后按
  AGENTS.md 2.3 新增的九条选项规则（控件专属选项必须带控件前缀、禁止
  `With*` / `Opt` 后缀、选项不得像构造函数、语义状态一律 `ant.Status`、默认关
  的开关无参、尺寸统一 `XxxSize(SizeKind)`、内容闭包 `func()`、共享
  `ControlOption` 同名可用、状态指针前置；审核台账见
  `docs/design/14-api-review-1.0.md`）做了一轮改名与收敛，完整迁移表见
  `docs/design/08-migration.md` §6.2。要点：
  - 按钮专属选项加 `Button` 前缀：`Text()` → `ButtonText()`、`Color` / `Variant` /
    `Shape` → `ButtonColor` / `ButtonVariant` / `ButtonShape`（枚举类型改为
    `…Kind`）、`WithIcon` → `ButtonIcon`、`IconPlacement` → `ButtonIconPlacement`；
    `Block(b)` → `Block()`。
  - Modal 专属选项加前缀：`OkText` / `CancelText` / `OnOk` / `OnCancel` / `HideCancel`
    → `ModalOkText` / `ModalCancelText` / `ModalOnOk` / `ModalOnCancel` / `ModalHideCancel`。
  - 排版选项加 `Text` 前缀（`ant.Type` / `ant.Delete` 等裸名不再占用包命名空间）：
    `Secondary` / `Type` / `Delete` / `Strong` / `Underline` / `Italic` / `Marked` /
    `Copyable` / `CopyText` / `Ellipsis` → `TextSecondary` / `TextType` / `TextDelete` /
    `TextStrong` / `TextUnderline` / `TextItalic` / `TextMarked` / `TextCopyable` /
    `TextCopyContent` / `TextEllipsis`；`TextOption` → `TypographyOption`。
    分割线 `Plain` / `TextLeft` / `TextCenter` / `TextRight` → `DividerPlain` /
    `DividerTextLeft` / `DividerTextCenter` / `DividerTextRight`，删除 `DividerVariantOf`。
  - 语义状态枚举统一为 `ant.Status`：删除 `AlertType` 别名与 `AlertInfo…AlertError`、
    `ResultStatus` / `ResultSuccess…`、`ProgressStatus` / `ProgressNormal…`；
    `AlertTypeOpt` → `AlertType(Status)`、`ProgressStatusOpt` → `ProgressStatus(Status)`、
    `Result` / `NotificationType` 改收 `Status`。
  - 名字如实 / 带前缀：`PasswordInput()` 由选项升格为构造函数
    `PasswordInput(c, &v)`；`Rows` / `ShowCount` / `MaxLengthText` → `TextAreaRows` /
    `TextAreaShowCount` / `InputMaxLength`；`MaxCount` → `SelectMaxCount`；
    `OnPageChange` → `PaginationOnChange`；`StepsSizeSmall()` → `StepsSize(SizeKind)`；
    `StepsStatusError()` → `StepsStatus(StepStatus)`；`DropdownButton` → `DropdownButtonStyle`；
    `MenuItemData` → `MenuItem`；`OnTreeNodeSelect` → `TreeOnSelect`；
    `GridMinWidth` / `GridHeight` → `GridViewMinWidth` / `GridViewHeight`；
    `EditorDiffState` → `DiffViewState`；`MarkdownExtensions(e)` → `MarkdownSyntax(e)`；
    `UploadAccept` → `UploadAcceptHint`、`UploadPicker` → `UploadOpenDialog`、
    `UploadExtensions` 改收切片、`FloatButtonOffset` → `FloatOffset`、
    `FloatCircle` / `FloatSquare` → `FloatShapeCircle` / `FloatShapeSquare`。
  - 签名收敛：`Popconfirm(c, message, trigger, opts...)`（必填正文回到位置参数）；
    `ContextMenu` / `Anchor` 的回调与状态指针按公约归位；`Grid(c, GridColumns(n))`；
    `FormLayout(FormLayoutKind)` + `FormLabelWidth` 取代两个 `FormLayoutXxx` 函数；
    `SpaceSize(SizeKind)` / `SpaceGap` 取代 `SpaceSize` 类型与 `Gap` / `GapUnits`；
    `Link` 改收 `ControlOption`（`LinkOption` / `LinkDisabled` 删除）；
    `SidebarIcon` 收图标常量名（`SidebarSVGIcon` 收 `*ui.SVG`）；
    `CollapseDefaultOpen` 改收切片；`AlertClosable` / `TagClosable` 拆成开关 + 回调
    （`AlertOnClose` / `TagOnClose`）；`Confirm` 返回 `ui.Element`；
    `InputError()`、`ProgressShowText()`、`FormRule.PatternHint` 删除。
  - 取消导出：`TagColor` 类型、`BlueHover…GoldActive` / `PurpleColor` / `CyanColor` /
    `YellowColor` 仅亮色常量、`ErrorBgFilledHover`、`CSSVarName` / `CSSColor` / `CSSNumber`。
  - **示例与 Gallery 作为参考**：新增「主题与本地化」示例分组（`Sub` 局部主题、`HighContrast`、
    `WithFollowSystem`、`PresetColor`、`SetLocale`、`WithoutFocusRing` / `WithTextInverse`），其余分组补齐
    1.0 新 API 示例（`MessageKey` / `Dismiss` / `DismissAll`、`NotifyKey`、`FloatType` / `FloatDisabled` /
    `FloatOffset`、`AvatarImage`、`BadgeColor` / `BadgeOverflow`、`SkeletonActive`、`CollapseActiveKeys` /
    `CollapseOnChange`、`SidebarSVGIcon`、`DropdownDelay`、`StepsError`、`CarouselCurrent` /
    `CarouselOnChange`、`TableOf` + `TableSelectionOf`、`TableOnSort`、`RowJustify` / `RowAlign` / `RowWrap`、
    `FlexGrow` / `GridGap`、`DividerTextCenter`、`TextType`、`BackButton` / `ForwardButton`、`DiffView`、
    `ScrollBoth`、`MarkdownSyntax`、`MeterRange`、`SelectOf` 等），控件页 102 → 100、示例 317 → 351。新增示例覆盖守卫
    `tools/docsite/coverage_test.go`：每个导出构造函数与 Option 型导出都必须在示例或 Gallery 中有用法，
    白名单仅平台资源控件（`Video` / `WebView` / `NativeView`）与 `MarkdownLinkMenu`。
  - **删除重复控件（一个概念只留一个入口）**：`SearchField`（原生搜索框薄封装，与 `SearchInput`
    重复）与 `Stepper`（上下箭头步进器，与 `NumberInput` + `NumberStep` 重复）删除，示例改用
    `SearchInput` / `NumberInput`；`Locale` 的 `Increase` / `Decrease` 字段随之删除。
  - **Gallery 逐页视觉审查后的修正（对齐 antd 6.7.2）**：
    - 输入类：禁用态内层此前是白底，现为浅灰底（colorBgContainerDisabled）且占位文字用
      colorTextDisabled；校验态静态 / 聚焦描边改用本色（colorError / colorWarning），仅悬停用
      hover 色阶；`AllowClear` 改为实心圆叉（CloseCircleFilled）；`TextAreaRows(2)` 此前与
      rows=3 同高（内层最小高度 80px），现按行数取高；`NumberInput` 默认宽 90px（antd）且
      带 / 后缀时按内容加宽，禁用 / 只读时隐藏步进按钮；`PasswordInput` 默认带「显示 / 隐藏
      明文」眼睛按钮（`Locale.PasswordShow / PasswordHide`）；`SearchInput` 撑满宽度
      （antd Input.Search `width:100%`），`SpaceCompact` 首个子项占满剩余宽度，前置 / 后置标签组
      的输入框同样撑满；水平表单标签行高 = 控件高度并垂直居中，表单项间距 36 → 24px；
      `Autocomplete` 等选择类在 Column 中不再被拉伸。
    - 按钮与选择类：`Button` 在 Column 中默认按内容宽（antd 行内元素），`Block()` 才撑满；
      禁用实底按钮补 colorBorderDisabled 描边；`ToggleGroup` 连体按钮组去掉按钮间间隙、接缝统一
      1px（选中项四边等宽）；`Switch` / `Tag` / `Segmented` / `Rating` / `Avatar` 在 Column 中不再被
      拉伸；禁用的 `Rating` 保留 yellow-6 实星，禁用的 `Segmented` / `Toggle` 选中项用
      controlItemBgActiveDisabled 保持可辨识。
    - 数据展示：`Badge` 计数 / 红点不再被 MyGo 的窗口边缘避让翻到右下角（`AttachEdgeMargin(0)`）；
      `TagMagenta` 改为红 + 蓝混色；`Timeline` 未指定颜色的节点为灰色、最后一项为主色；
      `Result` 的警告 / 信息图标改为实心圆内的感叹号 / 「i」；ghost 折叠面板不再画分隔线与头部底色；
      `Tree` 选中高亮只包住标题胶囊（antd 非 blockNode）；`Transfer` 两列等高。
    - 导航与反馈：`Steps` 横向连接线移到标题行内并占满剩余宽度、项等宽，竖向连接线贯穿到下一
      图标，自定义图标不再加圆底，`StepsPercent` 改为图标外圈环形进度，当前步 / 错误步描述色按
      antd；线型页签墨条贴导航底线，卡片页签同高（去掉选中项加高 2px 的锯齿），竖向页签分隔线
      改 colorBorder；`Dropdown` 禁用态走按钮禁用样式；分页总数文案不被省略，页码窗口改为
      antd 的 7 项；可折叠侧栏分区标题用 colorText；`Alert` 带描述时图标 / 关闭按钮顶对齐、标题
      16px，横幅无描边且内边距与常规一致；`Progress` 环形描边 6px、轨道 colorFillSecondary、
      文字 24px 常规，`percent ≥ 100` 自动进入 success 态，success / error 以实心圆图标代替百分比；
      水印交错网格；`Carousel` 当前指示点加宽到 24px；`ColorPanel` 套白底面板；`Sub` 局部主题
      容器透明；`SpaceVertical` 子项默认交叉轴拉伸。
    - 表格与上传：行多选（`TableSelection` / `TableSelectionOf`）补表头全选框与行首复选框列
      （`Locale.SelectAll`），`TableSelectionOf` 的行此前不可点击；排序指示改为上下双箭头、激活
      方向高亮；上传图片卡片 104px 虚线上传格，文件列表的删除按钮靠右；
      `CheckboxGroup` 的 `Disabled(true)` 此前只禁用主框，现对组内子项一并生效。
    - 栅格：`ColOffset` 此前被 `FillWidth` 子项挤成 0（偏移不生效），现以最小宽度锁定；示例加
      `RowGutter` 消除相邻列之间的 1px 白缝。
    - 示例与基线：逐示例截图画布改为容器白底 + 16px 内边距（页面灰与 colorFillTertiary /
      colorBgContainerDisabled 同色会让禁用 / 填充态在基线里「隐形」，贴边会裁掉首字）；
      「主题与本地化」分组补齐基线；修正 30 余处示例文案与演示不符、重复的 `sample:` 标记、
      备注复用姓名状态、文件树两条同名同时高亮等问题；分栏示例窗格改为白底面板。
    - **Gallery 真实渲染路径逐页审查后的修正**：紧凑组合（`SpaceCompact` / `SearchInput` /
      前置后置标签 / 选择类触发器）内子项按位置收口接缝侧圆角，不再在接缝处露出两个圆角
      形成的缺口；`Alert` 图标改为 antd 默认的实心圆 + 白色字形；`Anchor` 改为左侧 2px 墨线 +
      主色文字、无整行底色；`Timeline` 未指定颜色的节点此前因零值比较落空仍为主色，现为
      灰色、末项主色；`Steps` 当前步之后的连接线为灰色（已完成步之后才为主色）；`Rating`
      未选中星改为 colorFillContent 实心；环形 `Progress` 的 success / error 态用状态色勾 /
      叉图标；`DateInput` / `TimeInput` / `TokenField` 禁用态补浅灰底与 colorTextDisabled；
      `SplitPercent` / `SplitVerticalPercent` / `SplitVertical` 三个示例页并入「Split 分割面板」；
      Gallery 预览区统一左对齐（对齐 antd demo），切页后侧栏自动滚动到当前项，示例页内专属
      示例排在多控件组合片段之前；修复「经由文本域页再切回输入框页后，输入框文字被画到框外
      一行」——MyGo 按树位置复用节点状态，单行输入与上一页同位置的 TextArea 节点匹配后继承了
      多行编辑器的纵向滚动偏移，现把 `TextInput` / `NumberInput` / 穿梭框搜索框的内层原语包进
      一层 Box 避免匹配，并新增回归测试；`TextAreaBuffer` 内层最小高度清零，不再在限高外框里
      溢出并露出自身的圆角描边（看起来像双边框）；`ContextMenu` 菜单项补悬停浅底；`Modal`
      阴影改为开场缩放动画结束后再绘制（动画期间阴影比面板大一圈，像多出一层边框）；
      含悬浮按钮示例的页面，卡片操作条右侧让出按钮宽度，不再被窗口右下角的悬浮按钮盖住；
      示例排在多控件组合片段之前；Gallery 与截图基线设置 MyGo Locale 为 zh-Hans（原生控件的
      日期 / 时间 / 查找栏文案与格式随之为中文）；修正 30 余处示例文案与编排（基础示例排首位、
      组合示例拆分、重复示例改为演示差异点、过期符号名等）。
  - **文档与契约**：godoc 修正幽灵名（`RadioGroupItem` / `RangeSliderDouble` / `ImageEl`）与
    失实描述（Table「antd v5」、Masonry 分配算法、BackTop 重复段、`Combobox` 误写「输入过滤」、
    `Autocomplete` 重复示例）；`Table` / `Badge` / `Combobox` / `Tree` / `Breadcrumbs` / `RangeSlider` /
    `Tabs` / `Image` 的 godoc 首段声明与原生 `ui.*` 的差异（R9）；`doc.go` 声明 nil 契约
    （nil 选项跳过、状态指针不可为 nil）；`ControlOption` godoc 列全 8 个共享选项；新增
    `ant/option_matrix_test.go` 登记共享选项 × 控件的适用矩阵并逐格构建验证（AriaLabel ✓ 的
    控件按朗读名定位），`Button` 补齐 `AriaLabel` 生效。
  - **行为缺陷修复**：Select / SelectMulti / SelectSearch / Combobox / ColorPicker /
    Mentions 此前忽略 `AriaLabel`，现生效；`InputWarning` 的警告态此前对选择类触发器无效
    （`controlBorder` 只读 `invalid`），现按 `status` 取色；`SelectMulti` 悬停丢错误描边已修；
    `NumberInput` 未传 `NumberRange` 时不再按 0–100 截断（antd InputNumber 无默认上下限）
    并支持 `AllowClear`；`SelectMulti` / Cascader / TreeSelect 支持 `AllowClear`；
    `TablePagination` 删除（统一三个拆分选项，且它会整体覆盖已设的回调）；
    `TableSelectionOf` 误配到 `Table` 时构建期 panic 并提示；只传 `TablePageSize` 不传
    `TableCurrent` 时不再静默只显示首页；`TableOnSort` 只在排序态真正变化时触发（首帧与
    行数变化不触发）；`Mentions` 转发全部共享选项且插入候选后触发 `OnChange`；
    `Upload` 列表模式移除按钮的朗读名带上文件名；全部构造函数统一跳过 nil 选项（R8）。
  - **选择类控件并入 `ControlOption`**：`Cascader` / `TreeSelect` / `Transfer` 改收
    `...ControlOption`，删除复制同义项的 `CascaderDisabled` / `CascaderPlaceholder` /
    `CascaderOnChange`、`TreeSelectDisabled` / `TreeSelectPlaceholder` / `TreeSelectOnSelect`、
    `TransferOnChange`（统一用 `Disabled` / `Placeholder` / `OnChange`，回调里读状态指针）；
    `TransferTitles` / `TransferSearchable` 成为 `ControlOption`；`Transfer(c, &right, items, …)`
    状态指针前置；`CascaderNode` 增加 `Value`（路径存值、显示用 Label）；`TreeSelect` 预设值
    现在在浮层中高亮；三者触发器支持 `Size` / `AriaLabel` / `Invalid` / `AllowClear`。
  - **状态绑定与闭包统一**：`Upload(c, &files, opts...)` 文件列表由调用方持有
    （`UploadInitial` 删除，预置切片初值即回填）；`Collapse` 新增 `CollapseActiveKeys(*[]string)`
    与 `CollapseOnChange(fn)`；`Carousel` 新增 `CarouselCurrent(*int)` / `CarouselOnChange(fn)`，
    `CarouselArrows()` 改无参、`CarouselHeight` 改主题单位。无返回值的子项闭包统一为
    `func()`：`Tooltip` / `Popover` 的 anchor、`ContextMenu` 的 target、`InputPrefix` /
    `InputSuffix`、`CardExtra` / `CardActions`、`EmptyImage` / `EmptyFooter`、`ResultExtra`、
    `TableSummary`、`Masonry` / `Carousel` 的子项（直接使用外层 `c`）。
  - **图标与主题基础 API**：`Icon(c, svg, size, WithColor(col))` →
    `Icon(c, svg, IconSize(size), IconColor(col))`（默认 16 DIP，修正"默认 16 却必填"的
    文档矛盾）；AntToken 的选项类型 `Option` → `ThemeOption`。
  - **`Locale` 迁入 `ant` 包**：`internal.Locale` 别名透传改为 `ant/locale.go` 内定义的
    一等公共类型（`DefaultLocale` / `SetLocale` / `CurrentLocale` 不变），`internal/` 不再
    承载任何公开类型，`api/internal.txt` 基线只剩 `SizeKind` 别名；`SetLocale` godoc 补
    「UI 线程调用、整体替换」契约。`SelectSearchLabel` 的默认朗读名由示例文案「城市选择」
    改为通用的「搜索选择」。
  - Gallery / 示例同步改用新 API，并修正非推荐用法（仅亮色常量、裸字符串状态、
    空回调、合并式分页、示例中的 `internal.*` 引用与裸像素间距）。
  - **第三轮命名收敛（Gallery 审查后）**：按 R1（控件专属选项带控件前缀）、R5（裸 DIP
    的选项带 `DIP` 后缀、参数名 `dip`）、死导出与「状态 / 回调类型一致」再做一轮改名
    （旧名 → 新名；迁移表见 `docs/design/08-migration.md` §6.2 末尾，台账见
    `docs/design/14-api-review-1.0.md` §5.1）：
    - R5 裸 DIP 加后缀：`IconSize(dip)` → `IconSizeDIP(dip)`、`AffixTop` / `AffixBottom` →
      `AffixTopDIP` / `AffixBottomDIP`、`TooltipMaxWidth` → `TooltipMaxWidthDIP`、
      `GridViewMinWidth` / `GridViewHeight` → `GridViewMinWidthDIP` / `GridViewHeightDIP`、
      `TableVirtual(h)` → `TableVirtualHeightDIP(dip)`、`QRCodeSize(px)` → `QRCodeSizeDIP(dip)`。
    - R1 控件前缀：`AutoInsertSpace(b)` → `ButtonAutoInsertSpace(b)`；分割线变体
      `DashedDivider()` / `DottedDivider()` → `DividerDashed()` / `DividerDotted()`。
    - 取消导出：`ButtonType` 类型与 `TypeDefault` / `TypePrimary` / `TypeDashed` / `TypeText` /
      `TypeLink`、`DividerVariant` 类型与 `DividerSolid` / `DividerDashed` / `DividerDotted`
      没有任何公开选项接收（type / variant 只经 `Primary` / `ButtonText` / `DividerDashed` 等
      语法糖设置），改为未导出。
    - 改名：`Dismiss(c, key)` / `DismissAll(c)` → `MessageDismiss(c, key)` / `MessageDismissAll(c)`
      （动词带上作用对象，与 `MessageKey` 同族）；`BreadcrumbCrumb(title)` → `Breadcrumb(title)`
      （与 `Tab(label)` / `Step(title)` 的条目便捷构造一致）；`Export(t)` → `ExportTokens(t)`
      （与 `ExportCSS` / `ThemeName` / `PresetName` 同族，动词带上对象）。
    - Anchor 状态类型与回调一致：`Anchor(c, active *int, …)` → `Anchor(c, active *string, …)`，
      `active` 为当前锚点的 `AnchorItem.ID`（此前是下标，而 `AnchorOnSelect(fn func(id string))`
      回调是 ID）；点击时先写回 `*active` 再回调。
- **控件命名与签名全面对齐 MyGo 原生 `package ui`**（决策与逐控件依据见
  `docs/design/13-api-audit-mygo-alignment.md`，完整迁移表见
  `docs/design/08-migration.md` §6）：
  - 改名对齐原生：`Splitter*` → `Split` / `SplitPercent` / `SplitVertical` /
    `SplitVerticalPercent`；`Input` → `TextInput`（Option 类型见下条「Option
    体系统一」）；`DatePicker` / `TimePicker` → `DateInput` / `TimeInput`；
    `Rate` → `Rating`；`Spin*` → `Spinner*`；`Hyperlink` → `Link`（链接按钮
    变体 `ant.Link()` 同步改 `ant.ButtonLink()`）；`AutoComplete` →
    `Autocomplete`；`CheckboxIndeterminate` → `CheckboxState`；`FormGroup` →
    `Fieldset`；`Breadcrumb*` → `Breadcrumbs*`（`BreadcrumbItem` 不变）。
  - 事件回调进 Option：`Anchor` 的 `onSelect` → `AnchorOnSelect`；`BackTop`
    的 `onClick` → 复用 `FloatOnClick`；`Tour` 的 `current` → `TourCurrent`
    （位置参数 ≤3 公约）。
  - 变体构造函数收敛：删 `SidebarItemWithIcon`（→ `SidebarItem` +
    `SidebarIcon`）、`DashedVerticalDivider` / `DottedVerticalDivider`
    （→ `VerticalDivider(c, ant.DashedDivider())`）、`AffixBottom`
    （→ `Affix` + `AffixBottom` Option，`Affix` 偏移量改 `AffixTop`）、
    `MessageTypeTyped`（→ `Message` + `MessageType(Status)`）。
  - `Markdown` 改 Option 风格：`*MarkdownOptions` 参数 → `opts ...MarkdownOption`
    （`MarkdownOnLink` / `MarkdownLinkMenu` / `MarkdownExtensions`）。
- **`SizeKind` 零值改为 `SizeMiddle`（默认档）**：`internal.SizeOf` 归一化、
  `controlConfig.sizeSet` 标记与构造函数里的 `SizeMiddle` 兜底全部删除。
  修复两个由旧零值（=Small）引发的行为 bug：`TableSize(ant.Small)` 此前被
  归一成中档（单元格内边距 16px 而非 8px）、`AvatarSize(ant.Small)` 同样
  失效；ColorPicker 触发器此前渲染为小号 24px（与其文档「32px」和 antd
  controlHeight 不符），现回归规格。
- **`DropdownTrigger` 收枚举**：`DropdownTrigger("click")` →
  `DropdownTrigger(ant.TriggerClick)`（新增 `ant.Trigger` 类型与
  `TriggerHover` / `TriggerClick` 常量）；悬停关闭延迟经 `DropdownDelay`
  可配（antd mouseLeaveDelay，默认仍 150ms）。
- **`Popconfirm` 签名合规与默认色对齐 antd**：
  `Popconfirm(c, trigger, message, onConfirm, opts...)`（4 个位置参数，违反
  AGENTS.md ≤3 规则）→ `Popconfirm(c, trigger, opts...)`，正文与回调改为
  `PopconfirmMessage` / `PopconfirmOnConfirm`；确认按钮默认改为主色
  （antd okType 默认 primary 非 danger），红色经 `PopconfirmDanger()` 显式开启。
- **语义状态统一为 `ant.Status`**：`MessageType` / `NotifyType` 改收
  `ant.Status`（StatusSuccess / StatusWarning / StatusError / StatusInfo），
  `AlertType` 成为 `Status` 的类型别名（原常量同值保留）；输入校验态
  （`InputError` / `InputWarning`）内部同步收敛到 Status。
- **`TableOnSort` 回调带信息**：`func()` → `func(col string, descending bool)`
  （列标识为 `TableColumn.ID`，留空时为 Title），不再要求调用方读库内私有状态。
- **`WithText` 改名 `DividerText`**：裸名 `With*` 与 AntToken 主题选项
  （WithPrimary / WithDensity）重名易混淆，控件专属选项统一带控件前缀。
- **控件可见文案 / 朗读名全部接入 `internal.Locale`**（新增 Close / Copy /
  CopySuccess / Clear / ClearSelect / SelectPlaceholder / Search / Upload 系 /
  Tour / Steps / Transfer / Steps 状态等约 30 个字段）；`internal/check`
  新增「非 ASCII 字符串字面量」静态检查（排版符号 `•••` / `…` / `→` 豁免），
  CI 门禁防止文案回潮。
- **`SizeOf` / `sizeSet` 删除**：依赖其行为的仓库内代码已同步；外部若有
  引用请改用 `SizeKind` 零值即中档的新语义。

### 新增

- **`FloatInline()`**：`FloatButton` 的新选项，让悬浮按钮在父容器内就地渲染（不固定到
  窗口右下角），供文档站 / Gallery 把按钮放进演示区域（antd 文档站的 demo 同样覆盖了
  固定定位）；实际应用保持默认的固定定位。
- **泛型数据入口 `SelectOf[T]` / `TableOf[T]`**：值与显示文案解耦
  （`SelectItem[T]{Label, Value}`，antd 的 {label, value}）；表格行
  `TableRow[T]{Key, Cells, Value}` 携带稳定行标识与原始数据，
  `TableSelectionOf` 的选中集按 Key（antd rowKey）标识——数据行数变化时
  选中集不再按下标错位，`TableRender` 闭包可直接取回整行。
- **Option 体系统一（`ButtonOption` / `ControlOption` / `TextInputOption` → 一个
  `ControlOption`）**：按钮、选择类、输入类共 50 个构造函数现在接受同一选项类型，
  同一语义的选项在所有控件上同名可用。合并的是配置结构（每个控件只读自己关心的字段），
  不改变任何渲染行为。删除的重复入口与替代：
  - `ControlSize` / `InputSize` → `Size`；`ControlDisabled` / `InputDisabled` → `Disabled`；
    `ControlLoading` → `Loading`；`OnChanged` → `OnChange`
  - `ControlPlaceholder` / `PlaceholderText` → `Placeholder`；
    `ControlAllowClear` / `InputAllowClear` → `AllowClear`
  - `InputNumberRange` / `InputNumberStep` → `NumberRange` / `NumberStep`
  - `ControlLabel` / `InputLabel` → `AriaLabel`（本就是无障碍标签，名字如实）
  - `ControlInvalid` → `Invalid`（在输入框上与 `InputError()` 等价）；`ControlMaxCount` → `MaxCount`
- **`Message` / `Notify` 支持 key 与手动关闭**：新增 `MessageKey` /
  `NotifyKey`（相同 key 就地更新，antd message key）与
  `Dismiss(c, key)`；未指定 key 时改用单调递增序号，修复「两条相同文案
  互相覆盖」。**`Message` / `Notify` 现返回 key**（发送后即可
  `Dismiss(c, key)` 精确关闭）；新增 `DismissAll(c)` 关闭全部提示。
- **Token 导出扩展到派生层**：`Export` 在 13 个基础 token 之外增加交互
  色阶（colorXxxHover/Active/Bg/Border，与控件运行时同一套 palette 派生）、
  度量派生（controlHeight 系 / borderRadius 系 / fontSizeSM/LG）与
  colorFill / colorTextTertiary 等辅助色，`tokens/` 产物已重新生成。
- **Table 分页 Option 拆分**：`TablePageSize` / `TableCurrent` /
  `TableOnPageChange`；`TablePagination` 保留为三者的合并便捷形式。
- **`ant.Default()` 工厂**：`Light` 的别名，替代不可用的零值 `AntToken`；
  **`WithDensity` 不再受选项顺序影响**——只覆盖用户未经 `WithSpacing` /
  `WithRadius` / `WithFontSize` 显式设置的字段。
- **构建期栈并发契约统一**：`formLayouts` / `formItemInvalid` 与
  `sidebarSel` / `sidebarDepth` 一致加锁。
- **感知亮度实现统一**：`internal.Luma`（Rec.709）为唯一实现，IsDark 与
  Tooltip 反差文字共用；`scaleOf` 色板查表改为按主题缓存的 map。
- **等宽字族按平台**：macOS 上 `codeFont` 优先 Menlo / SF Mono。
- **导出 API 兼容守卫（apidiff）**：仓库新增基线 `api/ant.txt`（ant 包）与
  `api/internal.txt`（经 `Locale = internal.Locale` 等别名泄漏进公共面的
  internal 导出符号；实测 ./ant 比对不覆盖 internal 类型字段，须单独建基线）；
  CI 新增 `API compatibility (apidiff)` job（`make api-check`），检出导出 API
  的不兼容变更（删除导出 / 改签名 / 改类型 / 改结构字段）。新增导出不受影响；
  1.0 冻结前有意的破坏性变更经 `make api-baseline` 更新基线并在 PR 说明。

### 修复

- **Gallery 第二轮逐页 1:1 截图审查（100 页 × 亮 / 暗 / 底部 / 窄窗）后的修正**：
  - `Watermark` 的字块越过卡片铺到下一张卡片：`DrawOver` 的画笔在首个绘制调用前没有同步到
    宿主位置，且行末字块会探出宿主右缘；现显式按宿主矩形 `Clip`。
  - 半选复选框（`CheckboxState` / `CheckboxGroup` 主框 / `Table` 行选择表头）描边此前为主色，
    antd 6 为 colorBorder（悬停才变主色）；方块去掉 antd 没有的圆角。
  - `Timeline` 未指定颜色的节点此前「非末项灰色、末项主色」，antd 6 一律主色（灰色需显式
    `TimelineGray`）；「待办节点」示例里已完成的「创建订单」不再显示为灰色。
  - `TagMagenta` 此前混出的是灰紫，改为真正的洋红。
  - 示例：「额外操作与操作栏」把两个按钮包进一个 Row，抵消了 `CardActions` 的均分与分隔线；
    「金色与青色标签」的描述补上实际展示的 `TagMagenta`。
  - 审查工具链：`TestGalleryAuditScreenshots` 漏注册 `theme` 分组（Theme 页从未被截图）、
    截图未设 zh-Hans（日历 / 日期为英文）、只渲染一帧；均已修正。
- **`Notify` 的描述与操作按钮此前不会渲染**：`ant.Apply` 安装的 toast viewport 覆盖了
  MyGo 默认外观，但只画标题，`Notify(c, title, description, NotifyAction(...))` 的
  描述与按钮被静默丢弃（截图基线只含触发按钮，未暴露）。现补画描述（标题加粗、
  描述次要文字色）与文字按钮（点击执行回调并关闭该条），并新增渲染契约测试。
- **Gallery 100 页逐页截图审查（亮 / 暗）后的修正**：
  - `Switch` 暗色主题下滑块把手与深色轨道同为 Surface 色、看起来像「镂空」；antd
    `switch.handleBg` 默认是固定的 `#fff`，现改为白色。
  - `Slider` / `RangeSlider` 的刻度（`SliderMarks`）此前按「首尾贴边、中间均分」排布，
    刻度位置与取值无关（`30` 落在轨道中点）；现按 `(k-lo)/(hi-lo)` 的取值比例定位，
    对齐 antd marks；`RangeSlider` 此前直接忽略 `SliderMarks`，现同样渲染刻度行。
  - `SelectSearch` 触发器没有下拉箭头（被当作纯输入框）；antd `showSearch` 的 Select
    仍是 Select，现改为与 `TextInput` 同款的外框 + 右端箭头，并补齐聚焦光环与校验态描边。
  - `Collapsible` / `Accordion` / `AccordionItem` 此前是 MyGo 原生外观，原生手风琴的
    箭头约定（收起「∨」/ 展开「∧」）与 Collapsible（收起「>」/ 展开「∨」）相反；现基于
    `CollapsibleBase` / `AccordionBase` 自绘 antd Collapse 风格头部（左侧箭头随动画
    旋转、colorFillAlter 底色、项间分隔线），保留原生展开动画与键盘导航。
  - `Descriptions` 非边框模式此前把标签与值上下堆叠（antd 需显式开启的 vertical）；
    现为默认的水平布局（同一行，标签 colorTextTertiary）。
  - `Card` 底部操作栏补上相邻项之间的分隔线（antd actions `li` 的 border-inline-start）。
  - `QRCode` 的位图按内容与配色缓存（`ui.Bitmap` 要求只创建一次），不再每帧重新编码。
  - 示例：悬浮按钮示例改用 `FloatInline()` 在卡片内展示（此前固定在窗口右缘、遮住
    操作条且预览区空白）；「基础水印」的宿主由固定高度改为最小高度，水印不再越出卡片；
    `FindBar` 示例预置查询词以展示「当前 / 匹配数」；「单选禁用」「Notify 通知样式」
    改为如实标题（原「禁用状态」「通知类型」与内容不符 / 重名）；取色器禁用、圆点徽标的
    说明改为与实现一致；上传示例的提示文案不再重复「支持」。
  - 审查中核实为**有意设计**、未改动的项：Slider / RangeSlider 的浅蓝轨道（`colorPrimaryBorder`）
    与 10px 手柄（antd 6 规格）、禁用态 `Rating` 保留黄色实星（antd Rate）、QRCode 暗色
    「白码深底」、`ColorPicker` 禁用态的极浅灰底（antd `colorBgContainerDisabled`）。
- **`Transfer` 的共享选项 `Disabled` / `AriaLabel` 此前声明可用但不生效**（R6）：
  `Disabled(true)` 现禁用整个穿梭框（行、搜索框与移动按钮一并禁用并变灰），
  `AriaLabel` 作用于容器朗读名；适用矩阵同步登记，新增「禁用穿梭框」示例。
- **godoc 缺陷**：`Select` 的注释错挂在 `SelectGroup` 类型上、`SpaceCompact` 无注释、
  `TextInput` 注释首词写成 `Input`；`Icon` / `Modal` / `Segmented` / `Avatar` / `List`
  补写与原生 `ui.*` 的参数映射（R9）；`doc.go` 包注释的稳定性承诺（1.0 起 API 冻结、
  废弃走 `Deprecated:` 并保留两个次版本）与共享选项一览。
- **`TableSize(ant.Small)` / `AvatarSize(ant.Small)` 失效**（SizeKind 零值
  缺陷外溢），见上方破坏性变更条目。
- **Pagination「每页条数」选择器重构**：删除「格式化成 `"10 条/页"` 再用
  `Sscanf` 解析回来」的往返实现，改为整数预设按下标映射——换 Locale /
  改语序不再使选择器失效；当前值不在 10/20/50/100 预设内时（如 25）会
  作为选项列出，显示与实际一致。
- **文档站旧 URL 兼容**：1.0 控件改名后，`controls/rate.html`、
  `breadcrumb.html`、`splitter.html`、`hyperlink.html`、`datepicker.html`、
  `timepicker.html`、`spin.html`、`input.html` 8 个已被收录的旧页面改为
  重定向桩页（meta refresh + canonical 指向新页，不进 sitemap），不再 404；
  画廊里残留的旧名（`Rating` / `Breadcrumbs` godoc、示例描述、页面 ID）同步修正。
- **ColorPicker 触发器高度回归 antd 规格**（24px → 32px，见 SizeKind 条目）。
- **三处注释与实现不符**：`trimName`（「保留末 3 个字符扩展名」→ 实际是
  前缀截断加省略号）、`NumberInput` 文档残留旧名 `NumberInputV`、
  `InputSuffix` / `AllowClear` 文档错位。

### 说明

- **文档跟随 API（发版前复核）**：`docs/design/08-migration.md` §1–5 仍是 v0.1 时代的
  用法（`Text()` / `Block(true)` / `Gap` / `AlertTypeOpt` / `OkText` / `Upload(c, opts...)` /
  `MenuItemData` / `OnPageChange` / 「Confirm 无返回值」等 60 余处），已按 1.0 API 重写；
  `01` / `02` / `06` / `07` / `10` / 文章页 / `antd-demo-*` 的过期计数与旧名
  （`NumberMarks` → `SliderMarks`、`DropdownButton` → `DropdownButtonStyle`、
  「11 个示例分组」「108 页」「324 张基线」等）同步；`docs/README.md` 与两份 README
  的文档索引补齐 11–14。
- **文档跟随 API（第二轮补漏，2026-12-08）**：当面文档仍残留的旧 API 名修正——
  `02` §九覆盖矩阵（`FormGroup` → `Fieldset`、`EditorDiffState` → `DiffViewState`、
  `Icon` 行重复写为 `ant.Icon` / `ant.SVGIcon`）；`03` §一已交付清单
  （`OnPageChange` → `PaginationOnChange` 且页长可配 `PaginationPageSize`、删除
  `MessageTypeTyped` / `DashedVerticalDivider` / `SidebarItemWithIcon` 旧入口、
  `SkeletonActive()` 无参、`Splitter*` → `Split*`、`TreeOnSelect`、二维码内化）；`06`
  §1.3 与 WBS 行（`StepsSizeSmall` / `CardSmall` / `Spin` / 旧包路径 `extra/`+`widgets/`
  / `DatePicker` / `CheckboxIndeterminate` 等）与 §12 已知限制（`UploadPicker` →
  `UploadOpenDialog`）；`10` 清单三行（Divider 变体 / Icon /
  Fieldset）；`09` §4 的 Dropdown 行改为已自绘（早期「原生 `ui.MenuButton` 样式无法
  覆盖」的限制已消除）。历史台账（`11` §4、`antd-demo-plan` / `antd-demo-gap` 头部）
  补「行内控件名为审核 / 编制当时的旧名」声明，现行名对照指向 `08` §6。
- **截图基线**：Popconfirm 默认确认色、Avatar 小档、ColorPicker 触发器
  高度的像素变化需要在基线平台（Windows）重新生成基线；重生成前 CI 的
  跨平台容差比对（GOLDEN_TOLERANCE=1，阈值 32 / 25%）已验证通过。
- **1.0 冻结公约并入 AGENTS.md 2.3**：原生同名同义控件用原生名与参数顺序、
  antd 独有控件用 antd 命名、位置参数 ≤3、事件回调一律 Option（内容闭包除外）、
  列表统一切片、同名不同义须 godoc 声明——新增控件同样遵守。决策记录与实施状态见
  `docs/design/13` §四/§七。
- **契约测试补充**：`Message` / `Notify` 返回 key（指定 / 自动分配）、`Dismiss` /
  `DismissAll`、`Tour` 不设 `TourCurrent` 时的内部状态路径此前无测试覆盖，已补
  （`ant/feedback_key_test.go`）。
- **文档残留修正**：README 控件覆盖表（Rating / Spinner / Breadcrumbs / 补列 Link）、
  `docs/articles/ant-design-for-go.md` 示例（`ant.Input` → `ant.TextInput`）。

### 变更（此前迭代）

- **API 只保留 antd 命名的单一入口，移除全部兼容别名**（项目未到 1.0，兼容不是目标）：
  - `Breadcrumbs(c, []string, chosen)` → `Breadcrumb(c, []BreadcrumbItem, opts...)`（纯文字项 `ant.BreadcrumbCrumb("…")`）；
  - `Tabs(c, &sel, []string)` / `TabsItems` → `Tabs(c, &sel, []TabItem, opts...)`（`ant.Tab("…")`）；
  - `Steps(c, &cur, []string)` / `StepsItems` → `Steps(c, &cur, []StepItem, opts...)`（`ant.Step("…")`）；
  - `AvatarEl` / `AvatarStyled` → `Avatar(c, name, opts...)`（新增 `AvatarImage(img)`）；
  - `CheckboxAll` / `CheckboxState` → `CheckboxIndeterminate`；
  - `NumberInputV` → `NumberInput`，`ProgressLine` → `Progress`，`RangeSliderDouble` → `RangeSlider`，`ImageEl` → `Image`，`Autocomplete` → `AutoComplete`，`Rating` → `Rate`，`Spinner` → `Spin`，`DateInput` / `TimeInput` → `DatePicker` / `TimePicker`，`Split*` → `Splitter*`；
  - 删除无独立必要的入口：`PrimaryButton`（用 `Button(c, label, Primary())`）、`ColorWell`（用 `ColorPicker`）、`MenuButton` / `PopoverMenuButton`（用 `Dropdown` / `DropdownButton`）、`AlertDialog`（用 `Modal` / `Confirm`）、`ToggleBase`、`SplitButton` / `PrimarySplitButton`（用 `Dropdown(c, label, items, DropdownButton(Primary()))`）、`StepSlider`（用 `Slider(c, &v, lo, hi, NumberStep(n))` / `NumberMarks`）。
  - 文档：02-widget-mapping §9.1 命名约定改为「以 antd 命名为准、只保留一个入口」；08-migration / 10-checklist 同步。
- **「原生补充」控件归档**：MyGo 有、antd 没有的控件集中在 `ant/native_skins.go`（原 `mygo_aliases.go`，头注释含分类表与保留理由）与 `ant/subpackages.go`，每个控件注释标明「无 antd 对应物」及原因；示例分组改名「原生补充」，每个示例说明归类理由，并补齐 Scroll / RichText / SVGIcon / TextInputBuffer / FindBar 示例（BackButton / ForwardButton 需 ui.Router，Video / WebView / NativeView 需平台资源，仅在注释中说明用法）。控件页名同步为 antd 命名（DatePicker / TimePicker / AutoComplete / Rate）。

### 新增

- **统一入口包 `ant`（使用者只需一个 import）**：门面现在同时导出 `widgets` / `theme` / `extra` / `icon` 的全部符号（588 个），`go get …/ant@latest` + `import "…/ant"` 即可用控件、主题、缺口控件与图标，不再需要同时 import 四个包。
  - `tools/genfacade` 支持多源包：签名里的自有类型自动加包前缀、泛型函数保留类型参数（`ant.Radio[T]`）、跨包重名显式改名——图标常量与控件同名时加 `Icon` 前缀（`ant.IconCalendar` / `ant.IconUpload` …），`widgets.Icon`（收 `*ui.SVG`）改名 `ant.SVGIcon`。
  - 示例、Gallery、教程、README（中英）全部改为单包引入；`samples` 的 `Package` 标注统一为 `ant`，文档站的 pkg.go.dev 链接指向门面。
  - 门面只做别名 / 转发（该版本四个源包仍可直接导入；v0.7 起已下沉到 `internal/`，见上方“实现包下沉”一条）。
  - 3 个示例的展示代码从 `theme.Apply(...)` 变为 `ant.Apply(...)`，对应 12 张基线已重新生成（纯文案差异）。
- **文档统计守卫**：新增 `tools/docsite/stats_test.go`，用真实注册表对比 README / docs 里手写的「控件页数 / 片段数 / 截图基线张数」，漂移即失败；顺带把过期的 288 片段 / 1132 基线修正为 291 / 1144。
- **覆盖率与选项冒烟测试**：新增 `widgets/options_test.go`、`extra/options_test.go`、`theme/options_test.go`，逐一启用此前未被执行的 Option（按钮色/变体、卡片、折叠、空状态/骨架、表单布局、Tour/Anchor/FloatButton、Transfer/TreeSelect/Upload 等），包覆盖率 79.4% → **85.6%**（达到 awesome-go 的 80% 门槛）。
- **对外推广材料**：新增 `docs/articles/ant-design-for-go.md`（可直接发布的技术文章：架构、三条硬约束、Gallery、Token 导出、与 Fyne/Gio 选型对比）与 `docs/meta/awesome-go.md`（收录门槛逐条对照、当前差距、条目文本与 PR 模板、渠道清单）。
- **包管理器分发**：新增 `packaging/`（Homebrew formula 与 Scoop manifest 模板 + 一次性配置说明）与 `tools/pkgmeta`——读取 Release 的 `SHA256SUMS` 渲染出 `mygo-ant-design-gallery.rb` / `.json`，Release 工作流的 `packaging` 任务自动上传附件；配置 `PACKAGING_PUSH_TOKEN` 后还会把清单推到 `homebrew-tap` / `scoop-bucket`。README「本地运行 Gallery」补 `brew install` 与 `scoop install` 两条命令。
- **在线预览首屏**：加载页改为进度条 + 「已下载 x / y MB」（按 gzip 字节与 `Content-Length` 计算），并跟随系统亮暗；Release 构建默认 `WEB_EXCLUDE_NATIVE=true`，web 产物 gzip 7.0 MB → 5.3 MB（-24%），native 示例的截图与代码仍在静态文档页可查。附实测结论：`-ldflags "-s -w"` 无变化（29.98 MB → 29.98 MB），TinyGo 暂不可行（原因见 FAQ）。
- **截图基线跨平台容差比对**：新增 `internal/golden`（单通道差 > 32 才算不同像素、占比 ≤ 25% 通过，`GOLDEN_DIFF_DELTA` / `GOLDEN_DIFF_RATIO` 可覆盖），并把差异包围盒写进报告；`GOLDEN_TOLERANCE=1` 时 `TestGalleryBaselines` / `TestControlScreenshots` 在非基线平台改走容差比对，CI 新增 `visual` 任务在 Ubuntu（预装 `fonts-noto-cjk`）与 macOS 上运行，macOS / Linux 贡献者也能本地发现布局坍塌类回归。
- **设计 Token 导出（CSS Variables / JSON）**：`theme.Export` / `theme.ExportCSS` / `theme.CSSVarName` 把 `AntToken` 转成 antd v5 命名的键值对与 CSS 自定义属性；新增 `tools/tokens`（`make tokens`）生成 `tokens/light-standard.json`、`dark-standard.json`、`light-compact.json`、`dark-compact.json` 与 `tokens.css`（`:root` + 4 个 `.ant-<预设>` 类）。CI / `make check` 用 `-check` 守卫过期，Release 附带 `mygo-ant-design-tokens-<版本>.zip`，静态文档站 `/tokens/` 与页脚「设计 Token（CSS）」可直接下载。
- **Godoc Example 扩充到 14 个**：新增 `ExampleSelect` / `ExampleSelectMulti` / `ExampleTabs` / `ExampleModal` / `ExampleDrawer` / `ExampleNotification` / `ExampleSteps` / `ExamplePagination`（`widgets`）与 `ExampleTree` / `ExampleUpload` / `ExampleCarousel`（`extra`），全部用 `ui.NewTester` 渲染并带真实 `// Output:`，pkg.go.dev 上可直接运行。

### 变更

- **实现全部并入 `ant/`，不再有生成门面（破坏性：仅影响直接导入 `internal/*` 的仓库内代码，`ant` 的公开 API 不变）**：
  `internal/{widgets,theme,extra,icon}` 四个包的源码与 `internal/variant.go` 直接移入 `ant/`，统一为 `package ant`；删除 `tools/genfacade`、`ant/generate.go` 与 CI 的门面过期检查，**改导出符号后不再需要 `go generate`**。
  - 对外符号与原门面完全一致（含 `SVGIcon`、`IconCalendar` 等改名）；`internal/` 只保留共享 helper（度量、填充色、`SelectionBg`、静态检查、内化二维码、golden）。
  - `internal/check` 改为扫描 `ant/`（豁免 `preset.go`、`icons_gen.go`、`icon.go`、`variant.go`）；CI 的竞态 / 覆盖率口径改为 `./ant` + `./internal`。
  - samples / gallery / tools 中对四个包的直接导入改为 `ant`；README（中英）、AGENTS、CONTRIBUTING、FAQ、设计文档同步。

- **README 改为英文主文档**：`README.md` 重写为英文（定位、架构、安装、快速开始、主题、Token、控件覆盖、目录结构、开发与发版），中文作为补充放在 `README.zh-CN.md` 并在两处互相链接；删除 `README.en.md`。`gallery/quickstart_test.go` 现在同时校验中英两份 README 的「快速开始」代码块。
- **实现包下沉 `internal/`（破坏性）**：`widgets` / `theme` / `extra` / `icon` 移到 `internal/` 下，`ant` 成为**唯一可导入**的包（Go 的 internal 规则在编译期保证）。目录/包名不一致随之消失（`internal/widgets` 的包名就是 `widgets`）。
  - `tools/genfacade` 源目录改为 `internal/*`；`//go:generate` 移到 `ant/generate.go`，命令变为 `go generate ./ant`。
  - 样式铁律检查、CI、Makefile、CONTRIBUTING/AGENTS、中英 README、FAQ、文章与设计文档同步；`internal/check` 扫描目录改为 `internal/widgets` + `internal/extra`。
  - 若你曾直接 import `…/widgets`（包名 ant），请改为 `…/ant`，符号名不变（`widgets.Icon` → `ant.SVGIcon`、图标常量重名项加 `Icon` 前缀的规则不变）。
- **目录结构按开源惯例整理**：
  - `docs/` 分目录：`design/`（01–10 与 antd 差距分析）、`guides/`（FAQ）、`tutorial/`、`articles/`、`decisions/`（ADR）、`meta/`（改进分析、投递材料）；新增 [docs/README.md](docs/README.md) 导航页。
  - 截图基线从 `samples/golden/` 移到 `samples/testdata/golden/`（Go 约定的 `testdata`，不被工具链与 `go list ./...` 当作包）。
  - 开发命令目录 `scripts/` 更名为 `tools/`（genfacade / genicons / tokens / pkgmeta / docsite / package / releasenotes / visualcheck / statecapture），Makefile、CI、`go:generate` 与文档中的路径同步更新。

- **API 统一（破坏性，迁移见 [docs/08](docs/design/08-migration.md)）**：把 12 个「位置参数 ≥ 4」的构造函数改为「必要状态 + Option」，规则写入 `AGENTS.md`（位置参数最多 3 个，取值范围/步长/外观/行为一律走 Option）：

  | 旧签名 | 新签名 |
  | --- | --- |
  | `NumberInputV(c, &v, lo, hi, step, opts...)` | `NumberInputV(c, &v, NumberRange(lo, hi), NumberStep(step), opts...)` |
  | `NumberInput(c, &v, lo, hi, step, opts...)` | `NumberInput(c, &v, NumberRange(lo, hi), NumberStep(step), opts...)` |
  | `Stepper(c, &v, lo, hi, step, opts...)` | `Stepper(c, &v, NumberRange(lo, hi), NumberStep(step), opts...)` |
  | `StepSlider(c, &v, lo, hi, step, opts...)` | `StepSlider(c, &v, NumberRange(lo, hi), NumberStep(step), opts...)` |
  | `RangeSlider(c, &lo, &hi, lo, hi, step, opts...)` | `RangeSlider(c, &lo, &hi, NumberRange(lo, hi), NumberStep(step), opts...)` |
  | `RangeSliderDouble(c, &lo, &hi, lo, hi, step, opts...)` | `RangeSliderDouble(c, &lo, &hi, NumberRange(lo, hi), NumberStep(step), opts...)` |
  | `DecimalInput(c, &s, lo, hi, step, opts...)` | `DecimalInput(c, &s, DecimalBounds(lo, hi, step), opts...)`（字符串，空串表示不限制） |
  | `Meter(c, v, lo, hi, levels)` | `Meter(c, v, MeterRange(lo, hi), MeterLevels(levels))` |
  | `Notify(c, title, desc, action, onAction, opts...)` | `Notify(c, title, desc, NotifyAction(action, onAction), opts...)` |
  | `Confirm(c, &open, title, msg, onOk)` | `Confirm(c, &open, title, msg, OnOk(onOk))` |
  | `FindBar(c, &open, &query, matches, &current)` | `FindBar(c, &open, &query, FindBarMatches(n), FindBarCurrent(&current))` |
  | `GridView(c, &st, n, minWidth, height, item)` | `GridView(c, &st, n, item, GridMinWidth(w), GridHeight(h))` |

  不传区间/步长时的默认值与旧行为一致（`0–100`、步长 `1`；金额输入不限制），截图基线与示例像素无变化。`samples/`、`gallery/`、教程与 `docs/08` 均已同步。

### 重构

- **拆分 `widgets/select.go`（1058 行）**：按控件拆为 `control.go`（通用选项与配置）、`checkbox.go`（Checkbox / CheckboxAll / Radio）、`switch.go`、`slider.go`（Slider / RangeSliderDouble / Rate）、`segmented.go`（Segmented / Toggle / ToggleGroup）、`select.go`（单选 + core）、`select_multi.go`、`select_search.go`、`combobox.go`（Combobox / AutoComplete）。纯文件移动，不改任何导出 API 与行为。
- **`tools/genfacade` 按符号名排序输出**：门面内容与「符号写在哪个文件」解耦，拆文件/改名不再产生无意义 diff（`go generate ./ant` 幂等）。

### 修复

- **目录重构后的全面一致性检查**：补齐 `internal/` 迁移遗漏的引用——`.github` 的 Issue/PR 模板、`.gitignore` 注释、视觉审计技能文档、设计文档 01–10/ADR 里的包限定调用（`theme.Apply`→`ant.Apply`、`extra.Tree`→`ant.Tree` 等）、`mygo.json` 版本（0.5.4→0.6.0）、Homebrew 模板注释（`scripts/pkgmeta`→`tools/pkgmeta`，tap 仓库已同步）；`docs/meta` 的分析/总结补了「路径为当时状态」的阅读提示。设计文档中已删的旧文件（`mygo_names.go` 等）保留为历史记录。
- **日历示例的截图随日期漂移**：`ui.Calendar` 会给「今天」描边，示例原先展示 2026 年 11 月且当天正好落在网格的 12 月溢出区，跨过午夜后 8 张基线全部失效。两个日历示例改为固定在过去月份（2026-06），基线重拍并补了说明（docs/design/07 §8）。

- **Scoop 清单缺 `extract_dir`**：Windows 归档内含单层目录（`mygo-ant-design-gallery-<版本>-windows-amd64/`），Scoop 默认在原位解压，`bin` 会找不到 exe。manifest 补 `extract_dir`（含 `autoupdate` 的版本变量），`pkgmeta` 测试同步断言。
- **重跑旧 tag 时新任务报错**：`tokens` / `packaging` 任务改用 `tools/` 下的新脚本，早于 v0.7.0 的 tag 没有它们。现在检测到目录不存在时打印说明并跳过，历史版本重跑不会变红。
- **`release.yml` 被 GitHub 判定为 Invalid workflow file**：`secrets` 上下文不能出现在 `if` 表达式里（`if: ${{ secrets.PACKAGING_PUSH_TOKEN != '' }}`），改为在 shell 内判断变量是否为空；CI 新增 `actionlint` 步骤，工作流语法错误在 PR 阶段即可发现。
- **`theme.WithoutFocusRing()` 无效**：桥接层先置空 `Focus` 再调用 `WithAccent`，后者重算焦点色把它覆盖掉，导致静态截图场景仍画焦点环。改为 `WithAccent` 之后再置空，并由 `theme/options_test.go` 断言 `Focus == ui.Transparent`。

- **tag 触发的 Pages 部署仍被环境策略拒绝**：GitHub 的「部署分支与标签」规则要求分支与 tag **分别配置**（`type: branch|tag`），此前加的 `v*` 是 branch 类型规则，v0.6.0 发布时 Pages 任务依旧 0 步失败。已改为 tag 类型规则 `v*`（保留 branch `main`），v0.6.0 的 Release 工作流重跑后部署成功。
- `tools/genfacade` 输出直接 gofmt 格式化；`go:generate` 在包目录内运行需显式 `-src .`，修复 CI 中「gofmt 检查」步骤门面 diff 误报。
- wasm 首页 canonical / og:url 补末尾斜杠，与 Pages 实际地址一致。

## [0.7.1] - 2026-12-03

### 变更（破坏性）

- `SizeKind` 零值重构：零值即中档（`TableSize(ant.Small)` / `AvatarSize(ant.Small)` 此前失效）；
  控件可见文案全量接入 `Locale`；语义枚举统一与一批 API 易用性改进（完整清单已并入上方 1.0.0 小节）。
- CI：`deploy-pages` 查找 artifact 的已知竞态改为带退避重试；清理 golangci-lint 告警。

## [0.7.0] - 2026-12-03

### 变更（破坏性）

- **API 只保留 antd 命名的单一入口**：移除全部兼容别名（`Breadcrumbs` / `TabsItems` / `StepsItems` /
  `AvatarEl` / `NumberInputV` / `Rate` / `Spin` / `DatePicker` …）与 `SplitButton` / `PrimarySplitButton` /
  `StepSlider` 入口，统一走 `DropdownButtonStyle` 与 `Slider` + `NumberStep` / `NumberMarks`。
- MyGo 有、antd 没有的控件归档为「原生补充」分组（`ant/native_skins.go`），每个控件注明无 antd 对应物。
- 视觉按 antd 6.7.2 逐控件对齐（第 5–14 轮审核，99 页全部通过）：Alert / Timeline / Collapse / List /
  Tag / Badge / Card / Descriptions / Statistic / Avatar / Empty / Result / Progress / Modal / Drawer /
  Tooltip / Popover / Table / Tree / Upload / Transfer / Notification / Skeleton 等；`RangeSlider` /
  `ColorPicker` 触发器 / `CheckboxGroup` 主框 / `Rating` 改为自绘 antd 样式。

## [0.6.1] - 2026-12-03

### 变更（破坏性）

- **统一入口包 `ant`**：一次 `import "…/ant"` 即可用控件、主题、缺口控件与图标；随后实现全部并入
  `ant/`（不再有生成门面与 `go generate` 步骤），旧的四包入口下沉到 `internal/`。
- 位置参数 ≥4 的 12 个构造函数改为 Option（如 `NumberInput(c, &v, ant.NumberRange(…), ant.NumberStep(…))`）。
- 新增 Homebrew / Scoop 清单生成与自动发布、截图基线跨平台像素容差比对、文档统计守卫；
  README 改为英文主文档、中文作为补充；在线预览首屏减重 24% 并显示下载进度。

## [0.6.0] - 2026-12-02

### 新增

- **静态控件文档站**（`tools/docsite`）：复用 `samples` 注册表与截图基线，为 99 个控件页生成可被搜索引擎索引的 HTML（中英文名 / 简介 / 示例代码 / 截图 / 在线体验深链），附控件目录、`sitemap.xml`、`robots.txt`、`llms.txt`、favicon 与 OG 图片；随 Release 的 `pages` 任务一起部署到 <https://lishuangquan1987.github.io/mygo-antdesign/controls/>。wasm 首页补 `lang="zh-CN"`、description / canonical / OG 标签与 `<noscript>` 文档入口。
- **`ant` 门面包**：`import "github.com/lishuangquan1987/mygo-antdesign/ant"` 无需再起别名；由 `tools/genfacade` 从 `widgets` 导出符号生成（`go generate ./ant`），`ant/facade_test.go` 与 CI 守卫保证不过期。
- **文档**：英文 `README.en.md`；`docs/guides/faq.md`（平台依赖 / 字体 / Wayland / Gatekeeper / wasm 浏览器要求 / 状态管理 / 基线平台）；`docs/tutorial/01-getting-started.md` 入门教程（3 个完整程序，`docs/tutorial/tutorial_test.go` 在 CI 中逐块编译）；`widgets/doc.go`、`extra/doc.go` 独立包注释。
- **Godoc Example**：`ExampleButton` / `ExampleInput` / `ExampleForm` / `ExampleTable` / `theme.Example`，pkg.go.dev 可直接运行。
- **发布**：Release 附件附 `SHA256SUMS`（新 `checksums` 任务按实际附件生成）与 SLSA 构建来源证明（`actions/attest-build-provenance`）；`tools/releasenotes` 从 CHANGELOG 生成 Release notes；README 补 `go install`、校验与证明验证说明。
- **社区**：新增 `CODE_OF_CONDUCT.md`（Contributor Covenant 2.1）与 `NOTICE.md`（第三方许可汇总：go-qrcode、@ant-design/icons、依赖许可）；README 增加商标免责声明、「稳定性」小节（0.x API 承诺）、FAQ / 教程入口、Discussions 与 `good first issue` 引导；开启 GitHub Discussions、补齐 16 个 topics、homepage 指向在线预览站、关闭空 Wiki、合并 3 个 Dependabot PR、新建 8 个贡献者 Issue。
- **工程**：`Makefile` 新增 `lint` / `style` / `docsite` 目标，`check` 拆为 fmt-check / vet / lint / test / style；CI 改为 PR + push main 触发，Go 矩阵覆盖最低版本与最新稳定版，gofmt 步骤内校验门面是否过期；`go.mod` 下限由依赖决定为 1.27.3。
- **文档口径**：README 构造函数数 141+7 → 150+7（按 `func X(c *ui.Context…)` 统计），截图基线 manifest 路径修正为 `samples/testdata/golden/controls/manifest.json`，快速开始与 `gallery/quickstart.go` 统一为 `ant` 别名。

- **文件按功能重命名**：`widgets/gaps2.go` → `feedback_more.go`、`mygo_names.go` → `mygo_aliases.go`、`native_packages.go` → `subpackages.go`、`new_features_test.go` → `antd_parity_test.go`、`gallery/audit2_test.go` → `audit_screenshots_test.go`；`mygo.json` 版本 0.1.0 → 与 Release 同步。

### 修复

- **发布后网站仍是旧的**：根因有二——`github-pages` 环境的「部署分支策略」只允许 `main`，tag（v0.5.2 / v0.5.3）触发的 Pages 部署在执行任何步骤前即被拒绝（0 步运行、2 秒失败）；且其后 `175b82c` 直接删除了 Pages 工作流，Release 只上传安装包，预览站彻底不再更新（线上停留在 v0.5.3）。现已修复：环境的部署分支策略放行 `v*` tag；`release.yml` 恢复 Pages 部署为 `pages` 任务，发布 Release 与手动触发（填 tag）两个入口都会「重传安装包 + 重新部署在线预览」，README 恢复在线预览链接与徽章。

### 变更

- **发布入口**：发布 Release 与 Actions 页面手动触发（填 tag）两个入口都会同时「重传安装包 + 重新部署在线预览」，预览站与安装包始终同版本。

## [0.5.4] - 2026-12-02

### 变更

- **MyGo 升级 v0.10.0 → v0.11.1**：`go build/vet/test` 全绿，仅 2 张基线（「表单内日期」紧凑档）有 6×6 像素的文字光标杂色差异、无布局位移，已重生成。
- **发布流程只保留 Release 一个 workflow**：删除 Pages 工作流（当时因 tag 触发的部署被环境策略拒绝而移除；已在 Unreleased 中恢复并修复根因）。

## [0.5.3] - 2026-12-02

### 修复

- **发布收敛为 release 单一入口**：push 不再触发 Actions，Actions 页面只保留 Release 一个按钮；修复 Pages 工作流 heredoc 缩进导致的构建失败（tag 触发的部署被环境策略拒绝这一根因当时未解决，见 Unreleased）。

## [0.5.2] - 2026-12-02

### 新增

- **i18n**：`internal.Locale` + `ant.SetLocale`（antd ConfigProvider locale 的轻量等价物），「确定 / 取消 / 暂无数据 / 共 N 条 / 移到右侧 / 跳转到页…」等全部默认文案可替换，默认仍为简体中文。
- **控件能力**：`DateRangePicker`（起止倒挂自动交换）；`TableColumn.Comparator` 自定义排序比较器；`PaginationQuickJumper` 页码快跳；`FormItemDepends` 跨字段校验；`SkeletonActive` 呼吸动画；`UploadPicker` 可注入文件选择器（绕开阻塞式系统对话框，Tester 可回归）。
- **自绘统一**：`AutoComplete` 不再透传原生，改走自绘触发器 + 候选面板（与 Select 同款观感），按输入过滤候选（antd 默认 filterOption）。
- **动效**：Carousel 切页滑入（250ms，ReduceMotion 直接就位）；Descriptions bordered 真实网格线 + 浅灰标签列；ImageEl 预览工具条（缩小 / 放大 / 旋转 / 重置）。
- **无障碍**：Switch（RoleSwitch + 朗读名）、分页箭头（上一页 / 下一页）、Image 预览按钮补 `Label`；新增 `AriaLabel` 选项与 `TestAccessibilityRoles` 回归。
- **工程**：CI 新增 golangci-lint（`.golangci.yml`，当前 0 告警）、`-race` 竞态检测与覆盖率统计；`skip2/go-qrcode` 内化到 `internal/qrcode`（MIT，保留 LICENSE），本库实现零第三方依赖；新增 `BenchmarkSelect1k` / `BenchmarkInput` / `BenchmarkSkeleton` 渲染基准；动画示例冒烟回归（推进时间多帧渲染 + 帧收敛断言）；Select / Combobox 键盘导航测试；Gallery 基线新增「暗色 × 紧凑 × 大字号」组合（基线平台首跑生成）；wasm 在线预览支持 `#/页名` 深链直达控件页；补 `CONTRIBUTING.md` / `SECURITY.md` 与 API 弃用策略。
- **控件能力补全（对齐 antd）**：`Loading`（Switch 加载态，轨道内旋转指示、期间不可切换）、`SliderMarks`（滑轨刻度标注）、`TreeAllExpanded`（受控展开，外部布尔值统一控制全部分支）。
- **示例补全**：按钮式单选（ToggleGroup 等价 Radio.Button 组）、开关加载中、滑块刻度、受控展开树；示例总数达 291 片段 / 99 控件页。
- **能力补全（对齐 antd v5）**：Table 自定义单元格 `TableRender` + 分页 `TablePagination` + 虚拟滚动 `TableVirtual`；Form 即时校验 `FormItemValue`/`FormItemRules`（必填/长度/正则/自定义）；`SelectMulti` 多选、`SelectSearch` 可搜索下拉；Tabs `TabsOnChange`/`TabsCard`；Pagination `Disabled`/`ShowTotal`/`PageSize`；Carousel `Autoplay`/`Arrows`/`Dots`；Upload `Extensions`/`MaxCount`；Transfer `Searchable`；`BadgeStatus` 状态点；Statistic `Formatter` 与千分位；Timeline `Pending` 待办节点；Message/Notify 类型与时长；Notification 类型图标；选择类控件统一占位 `Placeholder`。
- **Gallery 示例**：为新能力补齐 14 个示例（Tabs 卡片式页签、Pagination 选项、Select 多选与可搜索、Badge 状态徽标、Timeline 待办节点、Statistic 格式化、Form 即时校验、Notification 类型、Table 行多选与自定义单元格、Upload 类型与数量限制、Transfer 搜索、Carousel 箭头与自动播放），全部随页入库、代码即源码。

### 修复

- **列表选中行**：`ListState.Selected` 由 MyGo 用主色实底画整行，行内文字仍是正文色（黑字压主色蓝，几乎不可读）。选中行改为 antd 的浅主色底（`colorPrimaryBg`），正文色保持可读；多选与单选共用同一底色。
- **开关**：关闭态滑块被 `ButtonBase` 的默认主轴居中浮在轨道中间（开启态靠 Margin 侥幸贴边）。轨道改 `Justify(Start)`，滑块贴左 2px；关闭态轨道色从 `Border`(#d9d9d9) 改为 antd 的 25% 正文色(#bfbfbf)，白滑块不再「消失」在轨道里。
- **滑动条**：MyGo 原生手柄是 20×16 白色胶囊、只有一层 8% 阴影勾边，白卡片上几乎看不见。改为自绘 antd 手柄（14px 白圆 + 2px 主色环）与 4px `fillSecondary` 轨道，`OnChange`/禁用语义不变。
- **Tooltip 悬停无提示**：`Theme.Inverse` 留零时由引擎回退到 Text，控件里读到的却是零值（全透明），气泡成了「透明底 + 透明字」。改用 `internal.InverseFill/InverseText` 做同样的回退。
- **Tour 没有遮罩**：引导卡片只是一张浮卡，看不出「在引导」。补 antd 的全屏遮罩（黑 45%）并给卡片加浮层阴影；Drawer 遮罩同步改用 `internal.Mask`（原先暗色下会派生出一层浅灰遮罩）。
- **固定表头示例被裁**：`TableVirtual(40)` 比一行还矮，首行文字被表体视口裁掉半行；改为 `Space(30)`（约 3 行）。
- **菜单类选项居中**：Mentions 候选、SelectMulti 选项用 `ButtonBase` 但没定主轴对齐，复选框 + 文字整块居中在面板里；改 `Justify(Start)` 与菜单项一致。
- **浮层灰底**：MyGo 用 `Theme.Background` 画浮层面板（`stylePanel`）、窗口底与未选中复选框，而桥接层把 `Background` 映射成了页面底色 `colorBgLayout`（亮 `#f5f5f5` / 暗 `#000`），于是 Select 多选、Popconfirm、Popover、Cascader、TreeSelect、Mentions、日期/时间面板、取色板、TokenField 候选、Tour 卡片全部带一层页面灰。现在 `Background` 映射为容器色 `colorBgContainer`，页面底色改由 `internal.LayoutBg` 显式提供（Gallery 内容区、Segmented 承托底、表头/斑马纹、滑轨槽等 20 处派生同步迁移）。
- **浮层尺寸**：`ui.Popover` 默认给面板 `MinWidth(锚点宽)` + 页面灰底；自绘浮层改走 `ui.PopoverBase` + `internal.PopupPanel`，面板按内容宽度、容器色、1px 描边与轻阴影（Select 多选面板从整行宽收回到 224px 内容宽）。
- **字号下限（可读性）**：控件/示例/Gallery 里原本用 `internal.Rem(t, 0.86/0.9/0.95)` 直接设文本字号，紧凑档（基准 12）会算成 10–11px，DirectWrite 下笔画发虚。全部文本字号改走 `internal.FontText`（自带 12px 下限，antd `fontSizeSM`），紧凑档实测小字号节点 173 → 0。
- **静态检查**：`internal/check` 新增「文本字号低于 12px」规则（`FontSize(10)` 与 `FontSize(Rem(…, <1))`），防止再退化。
- **Gallery 工具条**：并排对比入口（docs/06 F2）此前只有 `g.compare` 状态、没有 UI 入口，文档承诺的亮暗/密度并排对比无法触达；工具条补回「对比：单栏 / 亮暗 / 密度」，并让总览页也具备主题 / 尺寸 / 品牌色工具条（原先总览页无法切主题）。
- `samples/divider` 垂直分割线示例改用 `internal.ControlHeight` + `t.Space`：裸 `Height(32)` 在大尺寸（按钮 40）下比控件矮一截。
- README 构造函数数 144→148（与 docs/06 对齐）；CHANGELOG 0.6.0 未打 tag 移入 Unreleased；docs/06 三处过期表述（逐控件示例 / IDE 示例 / 逐控件基线）清理。
- `docs/design/antd-demo-gap.md` 按 `samples.Pages()` 重算：99 页 / 291 片段 / 聚合 308 处，汇总表逐行更新。
- README 截图基线平台声明修正：基线由 Windows 生成（`samples/testdata/golden/controls/manifest.json` 为准），Linux / CI 只渲染不比对。
- Pagination 快跳输入框嵌套在行容器内时 `Submitted()` 不传播的坑：改用 `OnSubmit` 回调（排坑记录见 docs/06 §11.4）。
- **按钮交互态色阶**：outlined/dashed/text/link 变体的 hover 原先用派生色（#1369E0，偏暗）或直接用 active 色，与 antd v5「hover 提亮一档（5 号色 #4096FF）、active 加深一档（7 号色 #0958D9）」不符。`internal.ButtonPalette2` 中四类变体统一改为 `lighten`/`darken` 派生，实底/描边/文字/链接 hover 一致提亮、pressed 一致加深。
- **控件页示例收敛**：删去「更多录入控件」大杂烩片段（同时演示 Hyperlink/DecimalInput/SearchField/Stepper/TokenField/EditableText/Calendar 7 个控件，被复制到 7 个控件页，页面内容与标题不符）。SearchField、Stepper 各自新增专属示例，Calendar 恢复为「基础日历」，`pageOverrides` 同步清理该映射。
- **逐示例截图基线孤儿清理**：示例索引位移后 280 个旧基线文件不再被引用，按合法文件名集合删除；新增 148 个。
- `Watermark` 把水印铺满整个窗口（含侧栏与工具条）：覆盖层改用宿主矩形，只在包裹内容内平铺。
- `FormItemRequired` 只画必填星号、不参与校验（标了必填却放行空值）：星号同时作为「必填」规则，空值即报错。
- `Pagination` 禁用态看不出禁用（选中页码仍是主色实底）：文字与选中底色一并置灰。
- `Select` 触发器右侧下拉箭头被单行文本挤出可视区：文本改 `Grow(1)`，箭头稳定贴右端。
- `UploadExtensions` 需要写「.png」才匹配：改为带点/不带点等价，均不区分大小写。
- Gallery 的 Form 示例用函数内局部变量存值，每帧重建导致输入被清空：改用 `ui.Local` 跨帧保存。
- `TableVirtual` 的 30 行门槛去掉：现在等价于 antd 的 `scroll.y`（任何行数都可限高滚动）。

### 变更

- **性能**：`icon.Icon` 增加解析缓存（mygo 的图片缓存以 `*SVG` 指针为键，此前每帧重复解析且栅格化缓存全程 miss）。
- **视觉统一**：Button loading 走 `ant.Spin`；Alert/Notification 图标改为 SVG + 矢量字形；Stepper/Statistic 趋势/搜索框/表格排序/级联箭头改用 icon 包 SVG。
- **一致性与可维护性**：`Confirm` 改用自绘 Modal（与 Modal 同一观感）；`sample.Register` 重名 panic、`All()` 返回副本、新增 `Sample.Page` 声明式页归属；Gallery 拆分为 app/sidebar/home/codepanel/compare，对比模式补 Scroll 兜底；快速开始与 README 逐字同源（测试守卫）。

## [0.5.1] - 2026-11-27

### 新增

- **Gallery 每控件一页**：`samples/pages.go` 把 13 组 / 84 片段聚合为 **99 个控件示例页**（页名对齐 antd 官网、MyGo 命名优先，同控件多片段合并、一片段多控件展开共享代码）；侧栏「开始」首页入口 + 每控件条目（含示例数）；新增首页（主视觉 / 特性卡片 / 统计 / 快速开始）；新增 `docs/images/home.png`。
- **控件改造清单** `docs/design/10-checklist.md`：MyGo 原生控件（111 个构造函数，含 Base 底座结论）与 antd 缺口控件（35 个）的双清单打勾总览，全部完成；后续新增控件先加 `[ ]` 再打勾。

## [0.5.0] - 2026-11-27

### 变更

- **UI 细节对齐 antd v5**：自绘 Table（表头底色/16px 内边距/行分隔线/悬停选中/排序 caret）、自绘 Tabs（32px 间距/主色下划线）、Input 双边框与焦点环修复、Progress 线形换算与环形 120px、Alert 语义图标、Card/Modal 间距与阴影、Gallery 整体重构（品牌区/搜索/分类目录/工具条/卡片/暗色截图）。详见 [docs/09](docs/design/09-antd-parity.md)。
- **第二批控件校准**：Pagination（32×32 页码 + 翻页箭头 + 悬停主色描边）、Steps（32px 图标/2px 连线）、Empty/Result（64/72px 插画、14/24px 文字）、FormItem（纵向标签 + 红色必填星号 + 24px 项距）、Collapse（44px 头 + `#fafafa` 底）、Checkbox（8px 间距 + 标签可点击）。
- **第三批校准**：Drawer（378px 宽/56px 头/24px 体）、List（12/16 内边距 + 悬停选中）、Descriptions（14px 标签 + 16px 内边距）、Timeline（10px 圆点/2px 连线）、Gallery 默认窗口 1280×800。
- **第四批校准**：Switch 自绘 44×22 轨道 + 18px 滑块（补鼠标悬停单测）；Tooltip 补充悬停交互测试（箭头受原生 tooltip 层限制，记录在 docs/09）。
- **第五批校准**：Tag（22 高/7 内边距/关闭按钮悬停反馈）、Badge（20×20 角标/12px 字号）、Gallery 新增「字号 小/中/大」全局切换与工具条换行；`theme.WithFontSize` 补充单测。
- **第六批校准**：Select 改为 `ui.SelectBase` 自绘（32px 高/11px 内边距/右侧箭头/32px 选项/选中浅底），保留键盘导航与原有点击交互测试。
- **第七批校准**：Drawer 打开时 220ms 从右侧滑入、Modal 打开时 200ms 缩放淡入（`AnimateTo`，尊重 ReduceMotion）；Drawer 测试补充动画帧断言与等待。
- **第八批校准（extra 缺口控件）**：Transfer（方形复选框/32px 行/40px 浅灰表头/箭头按钮）、Upload（96px 拖放区/40px 图标/16px 文案/文件行悬停）、Cascader/TreeSelect 触发器（chevron 图标 + 悬停主色描边）。
- **第九批校准**：Combobox 改为 `ui.ComboboxBase` 自绘（32px 输入框/11px 内边距/32px 候选面板），修复选中项未写回输入框的问题；AutoComplete 维持原生。
- **MyGo 全量覆盖审计**：docs/02 新增 §九 完整覆盖矩阵（111 个 `package ui` 构造函数逐项状态）与「同类型以 MyGo 命名」规则；新增 `widgets/mygo_names.go` 24+ 个 MyGo 命名入口（Breadcrumbs/Avatar/NumberInput/Progress/Rating/Spinner/RangeSlider/StepSlider/CheckboxGroup/Toolbar/GridView/SplitButton 等）；新增 `samples/native` 分组 5 个示例，示例总数 79、逐示例基线 308 张。
- **第十批：子包与 Buffer 输入适配**：`TextInputBuffer` / `TextAreaBuffer` 复用 Input/TextArea 外框；新增 `widgets/native_packages.go` 适配 `ui/markdown`（Markdown）、`ui/editor`（CodeEditor/DiffView）、`ui/chart`（ChartPlot）、`ui/richtext`（RichTextEditor）、`ui/netimage`（RemoteImage）、`ui/video`（OpenVideo）；`samples/native` 增加 Markdown 示例（共 6 个），示例总数 80、基线 312 张。
- **第十一批：子包示例补齐**：`samples/native` 增加 CodeEditor、ChartPlot、RichTextEditor、RemoteImage 示例（共 10 个）；RemoteImage 因网络依赖加入基线排除表；示例总数 84、基线 324 张。
- **第十二批：按文档计划收尾**：Gallery 新增「尺寸 小/中/大」全局切换，代码区改为 `ui/editor` 只读代码视图（语法高亮 + 行号）；主题新增 `theme.HighContrast()` 高对比预设与 `WithTextInverse`（桥接 `InverseText`）；docs/01、03、04、06、07 的状态与 TODO 同步更新。
- **README 截图更新**：`docs/images/gallery.png`（1280×800 亮色）、`gallery-dark.png`、`quickstart.png` 由 `WRITE_DOCS_SCREENSHOTS=1 go test ./gallery -run TestWriteDocsScreenshots` 重新生成。
- **Release 工作流说明**：`release` 事件使用 tag 内 workflow 版本；旧 tag 失败时可在 Actions 手动触发（main 最新 workflow）并填入该 tag 重传。（后续已取消手动入口，改为只认 `release` 事件，见 Unreleased「发布流程收敛为单一入口」。）

- **README 重写**为标准开源项目结构：徽章、特性、Gallery 本地构建/运行、安装、快速开始、控件覆盖表、主题与密度、开发测试、项目结构、文档索引、发布与贡献。
- **CI/Release 工作流重写**：Release 发布自动构建 5 平台 Gallery 安装包并上传附件；`workflow_dispatch` 支持填入已发布 tag 手动构建并上传到对应 Release；补充并发控制、Release 存在性校验与构建摘要。
- 新增 `Makefile`（`run`/`build`/`test`/`check`/`baselines`）与 `.gitattributes`（统一 LF、二进制标记）。
- Gallery 注册缺失的 IDE 示例分组；截图基线按 LF 源码重新生成。

### 计划中

- 系统亮暗自动跟随（MyGo `ui` 暂未暴露系统外观 API，见 ADR 0002）。
- Gallery 全局尺寸切换（各控件尺寸选项无统一注入点）与 `ui/editor` 代码视图。

## [0.4.0] - 2026-11-27

### 变更

- README 与 CI/Release 工作流重写；Release 打包改为纯 Go 工具（`tools/package`），修复跨平台归档；新增 `Makefile` 与 `.gitattributes`。
- 逐示例截图基线扩展为 4 组合（亮/暗 × 标准/紧凑，288 张）；Drawer/Modal 开场动效；Select 自绘对齐 antd；第二至五批 antd 细节校准。

## [0.3.1] - 2026-11-27

### 变更

- antd v5 细节对齐与 Gallery 重构，重拍 README 截图。

## [0.3.0] - 2026-11-27

### 新增

- **antd 缺口控件（P1）**：`Empty`、`Result`、`Skeleton`、`Statistic`、`Descriptions`、`Timeline`、`Spin`。
- **antd 缺口控件（P2）**：`Tooltip`、`Popconfirm`、`Collapse`、`Form` / `FormItem` / `FormGroup`、`List`、`Sidebar` 系列、`Splitter` 系列、`AutoComplete`、`Drawer`、`ImageEl`、`ColorPicker` / `ColorPanel`、`ProgressCircle`、`Toggle` / `ToggleGroup`、`Affix`。
- **antd 缺口控件（P3）**：`Watermark`、`Mentions`、`Tour`、`Notification`、`FloatButton`、`Anchor`、`BorderBeam`、`Masonry`。
- **原生控件补全包装**：`Hyperlink`、`DecimalInput`、`SearchField`、`Stepper`、`Calendar`、`TokenField`、`EditableText`、`Meter`、`Collapsible`、`Accordion` / `AccordionItem`、`Popover`、`ContextMenu`。
- **主题**：`theme.WithFollowSystem()`（跟随系统强调色/高对比/文字缩放，默认关闭，见 ADR 0002）。
- **Gallery**：侧栏分类分组 + 搜索 + 每组示例数、代码复制按钮、亮暗对比与密度对比、按平台生效的截图基线。
- **示例**：新增 `samples/ide`（紧凑型 IDE 布局）；`tools/visualcheck` 可把任意示例分组渲染为 PNG 供人工核对；每个控件均有示例（12 组 / 74 片段）。
- **逐示例截图基线**：`samples/golden_test.go` 按亮/暗 × 标准/紧凑 4 组合渲染 288 张逐示例 PNG（含平台 manifest），含动画的 2 个示例不纳入逐字节比对。

### 变更

- `samples/testdata/golden/` 改为 3 张稳定基线（亮标准、暗标准、亮紧凑）；并排对比含加载动画，逐帧像素不稳定，改由交互测试覆盖。
- 文档全面校对：版本、计数（106 个控件构造函数 / 12 个分组 / 66 个片段）、API 签名与已知限制。

### 修复

- 截图基线在 Linux CI 上因字体栈差异永久失败：改为带平台清单（`manifest.json`），跨平台只渲染不比对。
- `ant.Toggle` / `ant.ColorPicker` 在拉伸容器中被撑满宽度：改为内部 `Row` 包裹，恢复内容宽度。

## [0.2.0] - 2026-11-27

### 新增

- 缺口控件首批：`Tree`、`Upload`、`Transfer`、`Carousel`、`QRCode`、`Cascader`、`TreeSelect`（`extra/` 包）。
- Release 工作流：5 平台交叉编译安装包，release 后自动附加。
- 截图基线按平台生效（`samples/testdata/golden/manifest.json`）。

- README 快速开始与安装说明重写；文档补充 API 勘误表与状态列。

## [0.1.0] - 2026-11-26

### 新增

- 主题层：`AntToken` → `ui.Theme` 桥接，亮/暗、品牌色、标准/紧凑密度。
- 9 组原生控件换肤：Button、Typography、Divider、布局、输入、选择、数据展示、表格、反馈、导航。
- 44 个 antd 图标常量（`icon/`）。
- Gallery 示例应用骨架 + 全部设计文档（`docs/01`–`docs/08`、ADR）。

[Unreleased]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v1.0.2...HEAD
[1.0.2]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v1.0.1...v1.0.2
[1.0.1]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.6.0...v1.0.0
[0.7.1]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.7.0...v0.7.1
[0.7.0]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.6.1...v0.7.0
[0.6.1]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.5.4...v0.6.0
[0.5.4]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.5.3...v0.5.4
[0.5.3]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.5.2...v0.5.3
[0.5.2]: https://github.com/lishuangquan1987/mygo-antdesign/compare/0.5.1...v0.5.2
[0.5.1]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.5.0...0.5.1
[0.5.0]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/lishuangquan1987/mygo-antdesign/releases/tag/v0.1.0
