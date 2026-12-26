# 交接文档：v2 Round 3 收尾 + Round 4 点击 Wave 对齐

> 初次交接时间：2026-12-25 07:45（Asia/Shanghai）；**续作更新：2026-12-25 10:35**。
> 仓库：`E:\Project2026\mygo-antdesign`；分支 `main`。下文 §0–§11 是 07:45 的交接快照，其中“未完成”的 golden/API/docs/门禁已由续作完成；**当前状态以本“续作完成记录”为准，最终提交见 `git log -1`**。
> Round 3 历史 goal：`goal-f23c357e-e227-4f02-97c2-4eb58e4d8ca8`（已结束）。
> 当前 goal：`goal-2488f7bb-d878-44c4-a064-da35ca649b67`（Round 4 点击 Wave 对齐，active；终点仍是用户“逐控件视觉 / 动画审查并对齐”的完整目标，§9.8 的保留项未完成前不得 `complete`）。
> **目标 rev.2 补充**：在视觉/动画外还要求“交互”与“有一种精致感”；下一轮除了 §11.3 的动效剩余，还要做交互/微文案/对齐/密度细节的精致感审查（不能只以动效补齐结项）。
> Resuming fresh context: read this file first, then `.audit/round3/<domain>/…` receipts and `docs/design/20-ui-ux-audit-v2.md` §9.

### 续作完成记录（2026-12-25 10:35）

- **动效已落地**（`audit-motion` 重激活后实际修改 11 个文件 + 新增 `ant/uiux_motion_test.go`）：补齐 `EaseOutCirc/EaseInBack/EaseInQuint` 与 motion 组合；Popup/Tooltip/Modal/Confirm/Drawer 区分 enter/exit 曲线；TimeInput 面板改 slide；Checkbox/Radio、Collapse/Collapsible 箭头 300ms、Upload 列表/图片卡片增删过渡。详见 `docs/design/20-ui-ux-audit-v2.md` §9.7–§9.8。未做项：Progress 轨道（静态 value 无信号 API）、placement 感知 slide、Upload 进度条、Carousel/Tour/Notification/Message/Tabs 换行/Rating 颜色过渡。
- **API 基线已重生成**：`api/ant.txt`（456381 bytes）、`api/internal.txt`（230439 bytes；包含 motion 新导出）、`api/ant-mobile.txt` 无变化；不带 `-w` 比对无输出（无 Incompatible）。
- **Golden 已全量重拍**：`samples/testdata/golden/controls/` = **1556 PNG + manifest**（临时目录 `.audit/golden-r3-final`，生成耗时 99.8s）；Gallery 4 张重拍并二次比对 PASS。`TestControlScreenshots` 校验 PASS。
- **文档已收尾**：`docs/20` 追加 §9（Round 3 全量结果、API、动效、验证、证据；旧 §4–§8 标注历史）；CHANGELOG 新增 Round 3 段；`docs/06:266`、`docs/16` 计数修复；README/AGENTS/docs/01/02/07/15/articles/FAQ/antd-demo-plan 计数已统一。
- **计数纠正**：最终为 **147 构造 / 105 控件页 / 389 示例 / 1556 基线 / Web 86 页 356 示例**。07:45 交接时写的“106 页 / 87 Web 页”有误：`pageOverrides` 里 stale key「反馈|进度条」把改名的「可交互进度条」落进了默认分组「反馈」多出一页；已把 key 改为「反馈|可交互进度条」，并修复了对应 `samples/golden_test.go` 中 5 个 stale sample key + 2 个 stale trigger 文案（`无关闭按钮抽屉`、`下拉关闭延迟` 的 hover label）。`samples/typography/typography_test.go` 的 infiniteMotion allowlist 加入「Display/时间轴待办节点」「Display/骨架动画」；`TestPageOverridesValid` 与 `TestDemoViewsRenderAllThemes` 现已 PASS。
- **新增 Lead 回归**：`ant/uiux_r3_lead_test.go`（SEL-13 SelectSearch 弹层对齐外框、Breadcrumb 末项 OnClick）；`ant/list.go` 修正末行底边（改为非首行顶线）。`gofmt`/lint 修复：`carousel.go`/`media.go` copyloopvar、`tabs.go` 无用 total、`native.go` 无用赋值、`treeselect.go` 声明合并、`uiux_navigation_test.go` Focus errcheck、`uiux_textinput_test.go` QF1001 ×3 等；`golangci-lint run ./...` 已 **0 issues**。
- **最终门禁全部通过**：`go test ./... -count=1` 全绿（`ant 11.4s`、`samples 42.3s`、`gallery 11.1s`、`tools/docsite 19.0s` 等）；`gofmt -l ant internal samples gallery tools` 空；`go vet ./...` 无输出；`go run ./internal/check` 通过；`git diff --check` 无输出；`go test ./tools/docsite -run 'TestDocsStatsUpToDate|TestSamplesCoverExportedAPI'` PASS。
- **当前 / 后续**：本文件随 Round 3 一起提交；提交后应 `git status` clean（忽略 `.audit/`）并确认 `origin/main == HEAD`。**用户要求的 P2 清零与高优先级动效已完成；§8 的 BLOCKED-UPSTREAM 与 §9.8 的动效后续项为下一轮可选工作，不应再误报为“未做”。**

### Round 4 当前接续（2026-12-25 下午）

- **已实现待最终门禁**：`ant/wave.go` + Button / FloatButton / Checkbox 族 / Radio / Switch / Toggle 族 / Steps 点击 Wave，`ant/uiux_wave_test.go` 回归；`tools/statecapture` 的点击后截图等 2.2s 让 Wave 淡完；94 张命中点击瞬态的逐示例基线已重拍，1556 张总数不变。
- **依据 / 记录**：`docs/design/20-ui-ux-audit-v2.md` §10（本轮发现、实现、证据、剩余项）；输入证据在 `.audit/waveprobe/`，输出图在 `.audit/waveprobe-out/`（均 gitignored）。`handoff.md` 中旧的 Round 3 goal 与结论只作历史参考。
- **仍活跃的后续**：§10.4 / §9.8 的 Progress 静态 value、placement 感知 slide、Upload 进度条、Carousel、Tour/Notification/Message、Tabs 换行、Rating 颜色与 ReduceMotion 引擎边界；先完成本轮门禁、提交、推送（一个 Wave 任务提交），再在下一轮从这些项继续，整体目标不要提前标为完成。

### Round 4 后续（goal round 2，2026-12-25 15:xx）

- **已实现**：Rating 星芯 200ms 颜色动画（AnimatedColorTo）；Tabs 换行/卡片/竖向下划线 300ms 过渡；Carousel 点宽 300ms/箭头 300ms；Tour zoom-big 200ms 入退场（遮罩不淡变，对照 rc-tour Mask）。回归 `ant/uiux_motion_r4_test.go` 7 组；`go test ./ant`、`TestControlScreenshots` PASS，静态基线无变。详见 docs/20 §11。
- **仍保留**：Progress 静态 API；placement slide；Upload 进度（`ui.For` 按量重建，需 ForStore）；Notification/Message；ReduceMotion 引擎边界。`git push` 在 round 1 与 round 2 开始时失败（github 443 connection aborted/timeout）；**round 2 收尾时重试已成功**，本地 `d5ff545`（Wave）+ `6b5141a`（本轮）均已推至 `origin/main`，之后核对 HEAD / origin 同步。

### Round 3（goal round 3，2026-12-25 16:xx）

- **已实现**：Upload 列表/图片卡 `ForStore` 行身份 + 进度条 300ms EaseInOutCirc（原 Percent 更新会整行重播 Enter）；Notification 300ms 右侧 slide-in/out + ghost 退场 + stack 300ms Position。回归新增 4 项（motion_r4 文件共 11 个顶层测试），`go test ./ant` 与 samples 1556 张静态基线 PASS；详见 docs/20 §12。
- **仍保留**：Progress 静态 API、placement slide、Notification stack 600ms 列表高度/收拢裁切、Message/Toast、ReduceMotion 引擎边界及“交互/精致感”逐控件审查。`git push` 当前可用（round 2 末推送已成功）。

### Round 4（goal round 4，2026-12-25 16:xx）

- **已实现**：Notification 默认悬停暂停计时（antd `pauseOnHover=true` / rc `useNoticeTimer`）：`notifTimer` 记剩余时长，进入卡片暂停、卡片内移动不恢复、移出按剩余时长继续；每轮打开/重开计满 duration，0 常驻。新增 `TestUIUXNotificationHoverPausesAndResumesTimer`；docs/20 §13。
- **基线**：`feedback-17-light-standard.png`、`feedback-17-dark-standard.png` 两张预期更新（卡片为接收悬停参与指针命中，截图中背后按钮失去 hover 边框），总计仍 1556；完整 `TestControlScreenshots` 重跑 PASS。
- **仍保留**：Progress 静态 API、placement slide、Notification stack 600ms 列表高度/裁切、Message/Toast、ReduceMotion 引擎边界及逐控件“交互/精致感”审查；仅实现默认暂停，无 antd 对应的关闭选项公开 API。整体 goal 保持 active。

### Round 5（goal round 5，2026-12-25 16:xx）

- **已实现**：新增兼容 API `ProgressValue(*ui.Signal[float64]) ProgressOption`；线形宽度/轨道色按 antd 300ms EaseInOutCirc 过渡、目标文字与 success/error 徽标即时；环形弧长/颜色 300ms EaseCSS（`ui.Effect`+`Repaint`）；`samples/feedback/demo.go::ProgressDemo` 改用 `ProgressValue`，不再整块 `ui.Dynamic` 重建。新增 `ant/uiux_progress_motion_test.go` 3 组；`api/ant.txt` 已重生。详见 docs/20 §14。
- **验证**：`go test ./ant`、1556 张 `TestControlScreenshots` PASS（无静态基线变更）。
- **仍保留**：placement slide、Notification stack 600ms 列表高度/裁切、Message/Toast、ReduceMotion 引擎边界、Progress 的 steps/percentPosition/loading 未移植维度及逐控件“交互/精致感”审查。整体 goal 保持 active。

### Round 6（goal round 6，2026-12-25 17:xx）

- **复核并清理 placement slide**：探针证明旧 `originBottom` bool 在 Transition 中不生效，MyGo `AttachedPlacement` 已自动按真实侧别取锚点边；`internal.PopupPanelSlide` 删除 bool 与显式 OriginX/Y，11 处调用去掉 `false`。新增 `ant/uiux_slide_placement_test.go::TestUIUXMotionSlideFollowsAttachedPlacement`（下方内容盒顶边固定、翻上方底边固定、仅纵向缩放、80ms 中间帧、380ms 静止）；`api/internal.txt` 已重生（内部签名清理，公开 API 无变），`api/ant.txt` 未变。
- **仍保留**：Notification stack 600ms/收拢裁切、Message/Toast、ReduceMotion 引擎边界、Progress steps/percentPosition/loading 未移植、逐控件“交互/精致感”审查；退场沿用既有 ghost 路径，本轮只回归入场原点。整体 goal 保持 active。

### Round 7（goal round 7，2026-12-25 17:xx）

- **已实现**：新增兼容 API `NotificationPauseOnHover(bool)`（默认 true）；false 悬停仍计时到点，true/默认保持暂停并续跑，卡片始终参与悬停命中。示例 `samples/feedback/demo.go::GuideDemo` 显式使用 true；新增 `TestUIUXNotificationPauseOnHoverOption`；`api/ant.txt` 已重生；`go test ./ant`、1556 张 `TestControlScreenshots` PASS（静态基线无变）；docs/20 §16。
- **新记录边界（未修）**：真实 Select 按 Esc 关闭后，退场首帧起选项文本已消失、只剩面板壳缩放淡出，动画请求到数秒才停（6380ms false；380/1380ms true）；自绘 PopupPanelSlide 探针关闭 400ms 已静止但内容子树同样丢。这是 MyGo ghost 保留子树的引擎边界，待后续评估。
- **仍保留**：Notification stack 600ms/收拢裁切、Message/Toast、ReduceMotion、Progress 未移植维度及逐控件“交互/精致感”审查；整体 goal 保持 active。

### Round 8（goal round 8，2026-12-25 17:xx）

- **已实现**：新增兼容 API `TagOnClick(func()) TagOption`，只有有回调的 Tag 启用与 antd 一致的点击 Wave（400ms/2s，border→background→primary 波色），关闭 × 独立命中不触发本体回调。示例 Tags 的默认标签可点击并显示已点选；新增 `ant/uiux_wave_tag_test.go` 2 组（Wave 扩散/清除、关闭不冒泡）；`api/ant.txt` 已重生；ant 与 1556 张静态截图 PASS。
- **回退试验**：`PopupPanel/Slide` 内加 Exit(.9999) 内容包装可保住 ghost 退场内容，但 MyGo 按“当前父节点”归属新增节点，直接 `sel.Item(...)` 等会绕过包装，40 张 popup 基线内边距/布局变化；已全部回退未提交。若修 ghost 必须重写各调用点 children 上下文并重拍，详见 docs/20 §17.3。
- **注意**：Round 7 的提交 `9301813` 在上轮推送失败后仍未成功同步（本轮开始时重试仍 443/timeout，origin 仍 `d52aeb1`）；本轮提交后本地将再领先 1 个，需网络恢复后一起推送。整体 goal 保持 active。

### Round 9（goal round 9，2026-12-25 18:xx）

- **已实现**：新增兼容 API `ProgressActive() ProgressOption`（antd 线形 status="active"）：2.4s EaseOutQuint 的容器色高光循环扫过已填充轨道，显式 active 即使 value≥100 也不切 success，ProgressCircle 无条纹，ReduceMotion 不画/不请求帧。`samples/feedback/demo.go::ProgressDemo` 线形启用；新增 `TestUIUXProgressActiveStripe`；`api/ant.txt` 已重生；静态基线无变；docs/20 §18。`samples/typography/typography_test.go` infiniteMotion 白名单登记 `Feedback/可交互进度条`。
- **仍保留**：Notification stack 600ms、Message/Toast、ReduceMotion 引擎边界、Progress steps/percentPosition 等、MyGo ghost 子树边界及逐控件“交互/精致感”审查；整体 goal 保持 active。

### Round 10（goal round 10，2026-12-25 18:xx）

- **已实现**：新增兼容 API `ProgressSteps(n int) ProgressOption`（antd line steps）：每段14×8、gap2、无圆角，round(n×percent/100) 点亮前几段，未点亮 colorFillSecondary；绑 ProgressValue 时每段点亮/熄灭 300ms EaseCSS 过渡；状态色沿用 default/success/error；分段不叠加 ProgressActive 扫光；n≤0 连续线形。`ProgressStatusDemo` 新增 7 段 60%（亮4段），`feedback-05-*` 4 张基线已预期更新（1556不变）；新增 `TestUIUXProgressSteps`。`api/ant.txt` 已重生；docs/20 §19。
- **仍保留**：Notification stack 600ms/裁切、Message/Toast、ReduceMotion 引擎边界、Progress percentPosition 等、MyGo ghost 子树边界及逐控件“交互/精致感”审查；整体 goal 保持 active。

### Round 11（goal round 11，2026-12-25 18:xx）

- **已实现**：对齐 antd 6.7.2 Notification 默认 stack（offset 8、threshold 3）：最新在顶；>3 条且未悬停时 index1/2/≥3 缩放 .94/.88、旧卡只露下半部、超出 threshold 隐藏且 HitTest 不接指针；悬停任一可见卡 300ms 展开，移出收拢。修复隐藏卡 `Opacity(0)` 仍画 boxShadow 的 MyGo 边界（动态 Shadow 归零＋整盒裁切）；退场使用最后布局缓存。既有顺序/回流/Dynamic 重建测试已更新为“最新在顶”；新增 `ant/uiux_notification_stack_test.go::TestUIUXNotificationDefaultStackCollapse`（5 条折叠, 隐藏关闭像素一致, 100ms 中间帧, 全展开, 离开收拢）。静态 1556 基线预期无变；docs/20 §20。未新增公开 API。
- **仍保留**：未暴露 stack=false/custom threshold/offset 配置面、列表内容容器高度下降 600ms delay200 的容器层；Message/Toast、ReduceMotion 引擎边界、Progress percentPosition 等、MyGo ghost 子树边界及逐控件“交互/精致感”审查仍待完成；整体 goal 保持 active。
- **远端**：Round 10 的 `1384e7b` 在第 11 轮开始时仍因 github 443 不可达未能推送；本轮提交是在此基础上再领先 1 个，网络恢复后需一起 push。

### Round 12（goal round 12，2026-12-25 18:xx）

- **已实现**：新增兼容 API `ProgressAlignKind` + `ProgressAlignStart/Center/End`、`ProgressPositionKind` + `ProgressPositionOuter/Inner`、`ProgressPercentPosition(align, placement)`、`ProgressHeight(units)`（主题单位；默认2=8px）。对齐 antd 6.7.2 `percentPosition`：end+outer 默认；start outer 数值在左、center outer 在轨道下方居中 gap4；inner 用白字放进填充轨道，按 start/center/end 对齐并 padding-inline4，MinWidth 用 `ui.ShapeText` 实测文字宽+8，0%/100% 不裁字；inner success/error 也显示百分比；Circle inner success 共享 Text 分支显示100%（布局/高度忽略）；Steps inner 只强制百分比文字。antd 无 Progress `loading` 属性，旧缺口条目移除。`api/ant.txt` 重生；`ProgressDemo` 加 center outer 与 start inner Height5 示例；`feedback-04-*` 4 张基线预期更新；新增 `TestUIUXProgressPercentPosition` / `TestUIUXProgressPercentPositionDynamic`。docs/20 §21。
- **仍保留**：Progress 的 format 自定义模板、success 分段、自定义 stroke/rail 颜色与完整 size 档位；Notification stack 自定义配置/600ms 容器高度；Message/Toast、ReduceMotion 引擎边界、MyGo ghost 子树边界及逐控件“交互/精致感”审查。整体 goal 保持 active。远端仍待同步（本轮开始时 push 仍被连接重置，本地已领先 2 个）。

### Round 13（goal round 13，2026-12-25 18:xx）

- **已实现**：新增兼容 API `ProgressFormat(fn func(int) string)`（antd format 的 Go 简化，fn 收到本库钳制取整后的 0–100 整数）。默认 `%d%%`；传模板时连 success/error 都显示文字（外置线形文字用主题 Success/Danger/Text 色、inner 白字、Steps inner 强制文字、Circle 用模板文字）；inner 最小宽度按实际模板输出 `ui.ShapeText` 实测（长文案 0% 不被裁）；ProgressValue 变化时文案立即用新值重建。旧 `successPercent` 第二参因无 success 分段 API 暂不提供。`api/ant.txt` 已重生。
- **示例与验证**：`ProgressDemo` 加 `68 / 100` 示例；`feedback-04-*` 4 张基线预期更新（1556 不变）。新增 `TestUIUXProgressFormat`（取整、success/danger 文字色像素、inner 0% 长文案、Circle success、ProgressValue 20→70 文案即时更新）。docs/20 §22。整体 goal 保持 active；远端已在 Round 12 收尾同步（origin==HEAD），本轮提交后需推送。

### Round 14（goal round 14，2026-12-25 18:xx）

- **已实现**：`antToastViewport` 的 `ToastParts.Root` 加 antd 6.7.2 Message（复用 rc-notification top）的 200ms `internal.EaseAntdInOut` Pose+Opacity 入退场；Enter/Exit 从 `translateY(-t.Space(16))`（标准64px）+opacity0 到原位/反向。Message 与 Notify 共用 root，MyGo Toast 的 `For` 保留 Exit ghost 至200ms后卸载。无新 API，示例/静态基线不变。
- **测试**：新增 `ant/uiux_message_motion_test.go::TestUIUXMessageMotion` / `TestUIUXNotifyMotion`（首帧 y=-53.7→中帧6→稳态8；中间帧像素不同；300ms 后 Animating=false；2秒后默认3秒 Message 仍显示；Close 后 Animating/中帧/200ms ghost 卸载/提示区域无残留）。既有 Message/Notify 时长、key、描述/操作回归 PASS；`go test ./ant` PASS。docs/20 §23。
- **仍保留**：Notification 自定义 stack 配置/600ms 容器高度、Progress success 分段/自定义色板/完整 size 档、ReduceMotion 引擎边界、MyGo ghost 退场子树、逐控件交互/精致感审查；整体 goal 保持 active。Round 13 提交 e08ad24 已推送，本轮提交后需推送。

### Round 15（goal round 15，2026-12-25 18:xx）

- **已实现**：新增 `ProgressStrokeColor(color)` 与 `ProgressRailColor(color)`。`progressLineColor` 在 strokeSet 时直接返回自定义色，覆盖 default/success/error；连续 fill、Steps 点亮段、Circle 弧线生效；line rail、Steps 未点亮段、Circle 底轨响应 rail。传零值恢复主题色。显式浅色 stroke + line inner 改用黑色45%文字（YIQ 加权阈值128近似 antd indicator-bright）；默认/深色仍白字。`api/ant.txt` 重生。
- **示例与测试**：`ProgressDemo` 的 inner start 示例用 `#B7EB8F/#E6F4FF`；`feedback-04-*` 4 张基线预期更新（1556不变）。新增 `TestUIUXProgressCustomColors`（40% fill/rail 色区间及占比、100自动success仍自定义、Steps/Circle、亮/暗填充文字色）；`go test ./ant` PASS。docs/20 §24。
- **仍保留**：Progress 渐变/数组色、success.strokeColor、success 分段、format 第二参、完整 size 档；Notification stack 配置/600ms 高度；ReduceMotion 引擎边界、MyGo ghost 子树、逐控件交互/精致感；整体 goal 保持 active。Round14 `933f263` 已推送，本轮待提交/推送。

### Round 16（goal round 16，2026-12-25 19:xx）

- **已实现**：新增 `ProgressSuccess(percent float64)`、`ProgressSuccessColor(style.Color)`。按 antd 6.7.2 Line 的嵌套 success track：线形已完成填充内叠加成功色段，宽度=当前填充×success%/100；`Progress(60, ProgressSuccess(30))` 绿段占整轨约18%（当前填充30%）。成功段用 DrawOver 随 ProgressValue 300ms 宽度动画每帧按当前 r.W 伸缩；默认主题 Success，自定义实色；零值隐藏/恢复；Steps 不影响（antd 亦不使用 success）；Circle success 双段弧暂不支持（godoc 写明）。`api/ant.txt` 重生。
- **示例与测试**：`ProgressDemo` 加成功段并显式传 `ProgressSuccessColor(#389e0d)`（满足 API 覆盖守卫）；`feedback-04-*` 4 张基线预期更新（1556不变）。新增 `TestUIUXProgressSuccessSegment`（静态绿/蓝边界占当前填充29.2%、动态60→80绿色69→77→93、自定义色、Steps无成功段）。docs/20 §25。
- **仍保留**：Circle success、Progress 渐变/数组色、format 第二参、完整 size 档；Notification stack 配置/600ms 高度、ReduceMotion 引擎边界、MyGo ghost 子树、逐控件交互/精致感；整体 goal 保持 active。Round15 已推送，本轮待提交/推送。

### Round 17（goal round 17，2026-12-25 19:xx）

- **已实现**：`ProgressCircle` 的 `ProgressSuccess` 双段弧对齐 antd/rc-progress 1.1.0：Circle 与 Line 语义不同，Circle 用 `[success, percent-success]` 的绝对弧（从12点）；先画剩余弧(success→percent)再画成功弧(0→success)，cap 处成功色在上；success 独立于整体 percent（success>percent 时剩余为0仍画成功弧）；`ProgressSuccessColor` 同步用于 Circle；`ProgressValue` pctAnim 只驱动整体 frac，成功弧固定、剩余弧平滑延长。更新 `ProgressSuccess` godoc，无新增公开 API。
- **示例与测试**：`ProgressDemo` 首只动态 Circle 旁新增 `ProgressCircle(0, ProgressValue(value), ProgressSuccess(30))`；`feedback-04-*` 四张基线预期更新（1556不变）。新增 `TestUIUXProgressCircleSuccess`（环角度采样成功/剩余/底轨、60→80主色像素554→824→924、成功577固定、自定义色、success>percent）。docs/20 §26。
- **仍保留**：Progress 渐变/数组色、format 第二参、完整 size 档与 Circle steps；Notification stack 配置/600ms 高度、ReduceMotion 引擎边界、MyGo ghost 子树、逐控件交互/精致感；整体 goal 保持 active。Round16 dcbf861 已推送，本轮待提交/推送。

### Round 18（goal round 18，2026-12-25 20:xx）

- **已实现**：新增 `NotificationShowProgress() NotificationOption`（默认关；antd showProgress 的默认关无参风格）。仅正 duration（timer!=nil）时在卡片底部绝对定位2px圆角条，Left/Right 让出 ControlRadius(Large)；底轨 FillQuaternary + 90° 渐变 HoverColor→Accent，宽度=notifTimer.fraction()×r.W，running 时 p.AnimationFrame 逐帧收缩。timer.fraction 运行减 elapsed、暂停用冻结 remaining。修复 resume 后不重绘：timer.wake=bar.Repaint，start() 调 wake。常驻/负 duration 不画；pauseOnHover=false 继续收缩仍到期。`api/ant.txt` 重生。
- **示例与测试**：`GuideDemo` 5s 通知显式 `NotificationShowProgress()`；通知初始可见，`feedback-17-*` 四张基线随底部倒计时条预期更新（1556 总数不变）。新增 `ant/uiux_notification_progress_test.go` 两顶层测试：ShowProgressCountdown（1.2s条 +400宽231→+700宽129；暂停宽129保持400ms无帧；移出后300ms宽17；到期清除）与 DefaultsAndPauseOff（无选项/常驻无条；pauseOnHover=false 宽226→77仍到期）。抽帧 `.audit/r21-showprogress.png` 视觉正常。docs/20 §27。
- **仍保留**：Notification stack 配置/600ms高度；Progress渐变/数组色、format第二参、完整size/Circle steps；ReduceMotion 引擎边界、MyGo ghost子树、逐控件交互/精致感；整体 goal 保持 active。Round17 3daf713 已推送，本轮待提交/推送。

### Round 19（goal round 19，2026-12-25 20:xx）

- **已实现**：Notification 列表级 stack 配置。新增 `NotificationStack(b bool)` 与 `NotificationStackThreshold(n int)`（NotificationOption）。`notificationConfig`/`notifRegistry` 加 stack(默认true)/threshold(默认3)；`configure` 只让显式选项覆盖当前 Context 列表并触发既有 Post→rev 重排；stack=false 始终线性全宽无缩放/裁切/隐藏且旧卡可点；折叠条件 active>threshold，隐藏 index>=threshold 或 >=3（antd DEFAULT_COLLAPSED_STACK_VISIBLE_COUNT），pointer 限制 min(threshold,3)。更正：antd 6.7.2 公开 stack 配置仅 bool|{threshold?}，offset 固定内部8（本库 t.Space(2)）。`api/ant.txt` 重生。
- **示例与测试**：`NotificationTypeDemo` 加四条常驻通知与「显示4条/关闭全部/关闭堆叠/恢复阈值2」按钮（各自 Dynamic 读 stacked 信号，始终传 Threshold2）；`feedback-18-*` 4张基线更新（960×360，1556总数不变）。新增 `ant/uiux_notification_stack_config_test.go` 四组：Disabled（5条全宽302、y44..634.4、hover不改像素、旧卡动作可点、关闭最新后下张到顶）；ThresholdLower(1)（4条折叠.94/.88、悬停展开全宽302/线性、移出恢复、关闭隐藏卡像素不变）；ThresholdRaised(4)（4条自动全宽；6条折叠、隐藏卡关闭后到4条自动全宽；6条外观与默认threshold3字节一致）；DynamicToggle（true→false→true）。docs/20 §28。
- **仍保留**：列表内容容器600ms delay200高度过渡；Progress 渐变/数组色、format第二参、完整size/Circle steps、ReduceMotion 引擎边界、MyGo ghost 退场子树、逐控件交互/精致感；整体 goal 保持 active。Round18 bf30bc2 已推送，本轮待提交/推送。

### Round 20（goal round 20，2026-12-25 21:xx）

- **已实现**：Table P2-07 排序指示。`icons_gen.go` 加 `CaretDown/CaretUp`（@ant-design/icons-svg 4.4.2 ASN 路径，同 @ant-design/icons 6.3.4，临时 genicons 后补丁加入）；`api/ant.txt` 重生。`table.go` 可排序标题包 `Row Grow(1) cellJustify(col.Align)`（antd column-title flex1 + th 继承 text-align），排序 cell `.Group()`；图标 `CaretUp/CaretDown` 12px、down `MarginTop(-size*0.3)`；idle `TextTertiary(t).Alpha(.65)`、hover `Palette.Text.Alpha(.65)`、active Accent（悬停不覆盖 active，另一端悬停灰），`GroupHover`+`ui.Animate Colors MotionSlow(300ms)`。
- **示例与测试**：新增 `ant/uiux_table_sorter_test.go` 两顶层：SorterCaret（位置中心239.5 vs239.67；实心上下轮廓2→8、8→2；idle #b0→100ms #7f→settled #67；移出逐字节恢复；升序上蓝28灰0/下灰103、降序互换、第三次取消无蓝后恢复初始）与 HeaderAlign（左中右标题 x42..81/274..299/492..531）。`go test ./ant -count=1` PASS。20张静态基线更新：table-01/02/03/05 + extra-17（5示例×4主题），1556总数不变，另1536不变；抽查 light table01/02、dark extra17。docs/20 §29。
- **仍保留**：TableExpandable+TablePageSize 未支持；Notification 容器600ms、Progress 渐变/数组色/format第二参/完整size/Circle steps、ReduceMotion 引擎边界、MyGo ghost 子树、逐控件交互/精致感；整体 goal 保持 active。Round19 7e14be5 本地已提交，截至本轮开始 push 因 github.com:443 不可达仍积压1提交；本轮完成后需一并补推。

### Round 21（goal round 21，2026-12-25 21:xx）

- **已实现**：`TableExpandable + TablePageSize` 对齐 antd tree data 分页：`InternalTable.js` 用顶层 mergedData 计 total/pageCount 并 slice 顶层 `pageData`，子行随根递归渲染。`table.go` 构树时算 `expandRoot` 与 `rootCount`；pageCount/分页条显隐用 rootCount；Dynamic 中树形分页先按 `ord` 选当前页 roots→selectedRoot，再输出 visible 且根选中行；非树形仍按 view 切片。TablePageSize/TableExpandable godoc 更新；无新 API。仍留扁平行排序模型（树形递归排序未做）。
- **示例与测试**：`TableTreeDemo` 9行4根 + `TablePageSize(2)`，描述更新；`extra-38-*` 4张基线更新（1556不变），目检 light-standard/dark-compact（页码1/2）。新增 `uiux_data_test.go::TestTableExpandableWithPagination`：8原始行/3根/2页；p1含 src+孙级util.go+docs+README，p2 assets/logo.svg；收起src只隐藏子行页数不变；page.Set(99)显示末页且Peek仍99。`go test ./ant -run 'Table|Pagination'` PASS。docs/20 §30。
- **仍保留**：树形递归排序未做；Notification 容器600ms、Progress 渐变/数组色/format第二参/完整size/Circle steps、ReduceMotion 引擎边界、MyGo ghost 子树、逐控件交互/精致感；整体 goal 保持 active。Round19 7e14be5、Round20 b69d5a8 本地已有，push 仍因 github.com:443 不可达积压2提交；本轮完成后需一并补推。

### Round 22（goal round 22，2026-12-25 21:xx）

- **已实现**：QRCode `QRCodeErrorLevelKind`（Medium零值默认/L/Q/H）+`QRCodeErrorLevel`，`QRCodeIcon(*ui.Bitmap)`+`QRCodeIconSizeDIP(dip)`（默认40、正方形，nil清除）；rc-qrcode 2.0.0 getImageSettings：模块数n、iconModules=iconSize*n/size、x=n/2-iconMods/2，floor/ceil合rect挖空，按精确x/y/w/h叠图；背景alpha时按与白面板合成的不透明色遮旧模块。未知级别回落M、级别入缓存key。`api/ant.txt` 重生（3 option+类型+4常量）。修正 qrEncode 先 DisableBorder 再计模块数（旧先Bitmap()带quiet zone +8导致k偏小；Q例57→49,k6→7，矩阵0..159与finder run23）。type未提供（DOM-only）；iconSize非正方形未支持；icon改*ui.Bitmap。
- **示例与测试**：`QRCodeOptionsDemo`加「纠错H」「图标24·纠错Q」；`extra-08/18/43`×4主题12张基线更新（1556不变）。新增 `ant/uiux_qrcode_options_test.go`：ErrorLevel四矩阵37/41/49/53、run30/27/23/21、默认=显式M=未知99、四图互异；Icon 40px橙色bbox60..100/中心80、n25 excavation9,9 7×7环带逐像素清空、远finder仍暗、size64 bbox48..112、nil/sizeOnly同原图。docs/20 §31。
- **仍保留**：QRCode `type` DOM-only、iconSize非正方形；Notification容器600ms、Progress渐变/数组色/format第二参/完整size/Circle steps、ReduceMotion引擎边界、MyGo ghost子树、逐控件交互/精致感；整体goal active。Round21 d710216 已推送，origin==HEAD（push已恢复）；本轮待提交/推送。

### Round 23（goal round 23，2026-12-25 22:xx）

- **已实现**：新增 `ProgressFormatWithSuccess(func(percent, successPercent int) string) ProgressOption`：`progressConfig.format2`，与 `ProgressFormat` 共用 format 槽（后调用者覆盖，nil恢复默认）；percent/successPercent 按既有整数约定钳制0–100并四舍五入，无 ProgressSuccess 时第二参0；`progressText` 分支优先 format2；新增 `progressHasFormat` 使线形/outer/inner/Steps/Circle 及 success/error 强制文字分支识别 format2。`api/ant.txt` 重生。antd 依据 progress.js97-117 统一传 validProgress(percent),validProgress(successPercent)。
- **示例与测试**：`ProgressDemo` `ProgressSuccess(30)` 后追加 `ProgressFormatWithSuccess("%d%% · 成功 %d%%")`；`feedback-04-*` 4张基线更新（1556不变），目检 light-standard/dark-compact。新增 `ant/uiux_progress_format_success_test.go`：68.4/success30.6→(68,31)并显示68|31；无success→(45,0)；Steps+success20→60/20；ProgressValue 70.6→71/31；Circle100自动success显示完成100/30；line error显示ERR50-0；覆盖顺序/ nil重置。docs/20 §32。
- **仍保留**：Progress 渐变/数组色、完整 size 档、Circle steps；Notification容器600ms、ReduceMotion引擎边界、MyGo ghost子树、逐控件交互/精致感；整体goal active。Round22 cfbb842 本地已提交且开始本轮 push 仍因 github.com:443不可达；本轮 commit 后需一并补推。

### Round 24（goal round 24，2026-12-25 22:xx）

- **已实现**：`ProgressCircle` 消费既有 `ProgressSteps(n)`：n 段等角弧、butt端帽、不画整圈rail；前 `round(n×value/100)` 亮、其余 rail。新增 `ProgressStepsGapDIP(dip float32)`（DIP，负→0；默认按rc gap=2在120px圆折算2.4DIP；只对 Circle steps>0；line/连续 Circle忽略）。`ProgressValue` 动态时每段 `AnimatedColor` 300ms ease，角度固定。Circle+`ProgressSuccess` 对齐 rc `percentArray[1]=value−success`，不画成功弧/成功色。默认未亮段用 `internal.FillSecondary(t)`，有意不复刻 antd 未传 railColor 的 `.circle-path defaultColor` 同色回退。`api/ant.txt` 重生（新 option）。
- **示例与测试**：`ProgressDemo` row 新增动态 `ProgressSteps(8)+ProgressStepsGapDIP(4)` 圆环，`feedback-04-*` 四张基线更新（1556不变）。新增 `ant/uiux_progress_circle_steps_test.go`：几何/取整、默认=GapDIP2.4/0/6DIP像素递减/负值/line与连续忽略、12→75→12 的80ms中间色与300ms终态、60+success30四段亮1且无绿弧/20+30全rail。docs/20 §33。全量门禁待本轮提交前跑。
- **仍保留**：Progress 渐变/数组色、完整size（含 Circle 默认线宽7.2 vs 6）；TableExpandable递归排序；Notification 16px hover桥/列表级pause/600ms容器height；Pagination small；ReduceMotion引擎边界、MyGo ghost子树、逐控件精致感；整体goal active。Round23 201dbdb 已推送，origin==HEAD；本轮待提交/推送。

### Round 25（goal round 25，2026-12-25 23:xx）

- **已实现**：`TableExpandable` 与排序组合对齐 antd `getSortData`：`tableSortLess` 抽出原比较规则（Comparator/数字优先/字符串/降序翻转），`sortTreeIndexes` 用现有 `expandParent` 建 kids/roots，每层 SliceStable 后 DFS 前序（父→子树），父子不互比、同值稳定、取消恢复原序；`order` memo 在树元数据后创建并按 `cfg.expand !=nil` 分支，仍只返回原行下标（展开/选择/渲染/树形分页不变）。排序先于树形分页，保持当前页、后代随根整页。无新 API，apidiff 不变。
- **示例与测试**：`TableTreeDemo` 名称 Sortable true + Description 更新，`extra-38-*` 4张基线更新（1556不变）。新增 `ant/uiux_table_tree_sort_test.go`：3层4根前序升/降/取消；根/子同值稳定，nil/空slice叶子；分页升序页1 assets/docs、页2 src/tests（含3层），页2切降序与取消、page保持2。docs/20 §34。
- **仍保留**：多列 sorter 优先级/完整状态控制未移植；Progress 渐变/数组色/完整size；Notification 16px hover桥/列表级pause/600ms容器height；Pagination small；ReduceMotion引擎边界、MyGo ghost子树、逐控件精致感；整体goal active（新增ant-mobile范围，待并行审查选点）。Round24 fd33e51 已推送已核对（origin==HEAD）；本轮待提交/推送。

### Round 26（goal round 26，2026-12-25 23:xx）

- **已实现**：`ant-mobile/toast.go` Toast 根加 `ui.Animate(Transition{Animation:maskSpring,Opacity:true})` + `Enter/Exit Opacity(0)`。对齐 antd-mobile5.43.0 toast.js Mask+react-spring：mass1/tension250/friction30/precision.01，onRest才destroyOnClose；MyGo For Exit 保留 ghost 到 rest。同时修复视口未填满高度导致 Toast 贴Y=0：viewport 加 Width(Fill)/Height(Fill)，300px下 top/center/bottom centerY=60/150/240；Toast 根 `IgnoreInput(true)` 对齐默认 maskClickable=true，修复居中后卡片挡住背后按钮（habit-mobile主题更新后新建主题曾失败），RoleStatus 读屏仍可见。无 API 变化。
- **测试**：新增 `ant-mobile/toast_motion_test.go`：`TestToastSpringFade`（入场765→714→360→228，退场228→633→765，Animating/ghost/rest卸载/无残留）；`TestToastViewportPositions`（top/center/bottom 20/50/80% ±1.5）；`TestToastMaskClickablePassesPointer`（按钮中心在Toast矩形内仍可点且HasText仍在）。`go test ./ant-mobile -count=1`、habit `TestHabitCustomThemeEditAndSortUI` PASS。未动 golden（Toast 仅在点击出现）。docs/16 §12.20。
- **仍保留**：MyGo SpringOptions 无 clamp（其余同参）；Picker/PickerView loading、Popup closeOnSwipe、PullToRefresh四态仍在；桌面 NumberInput焦点框/步进按钮200ms过渡、Menu 300ms颜色过渡、Alert高度退场仍未做。整体goal active。Round25 06b7f7d 已推送 origin==HEAD；本轮待提交/推送。

### Round 27（goal round 27，2026-12-25 23:xx）

- **已实现**：`ant/input.go` 的 `inputFrame` Transition 从 `internal.MotionMid()`（antd EaseInOut）改为 200ms `internal.EaseCSS`（antd Input `transition: all .2s` 的 CSS ease，colors+shadow）；`NumberInput` frameAttrs 补同样 Transition；步进按钮加 200ms `ui.Linear`+Colors（antd action `.2s linear`）。静态外观/尺寸不变，无 API 改动。边界：步进按钮既有常显/SurfaceHover 配色不在此修，未对齐 antd hover 高度60%与仅主色文字/active fillAlter。
- **测试**：新增 `ant/uiux_input_focus_motion_test.go`：`TestUIUXInputFocusMotionCSSEase`（TextInput/NumberInput 96ms 边框R 217→65→22，归一.779 vs EaseCSS(.48)=.782±.035；外光环255→237→231；192ms animating/208ms停）；`TestUIUXNumberInputHoverMotionCSSEase`（hover .784，移出中间色且回初始）；`TestUIUXNumberInputStepMotionLinear`（hover 96ms .500 vs linear .48）。docs/20 §35。
- **仍保留**：步进按钮状态配色/高度几何；Progress渐变/数组色/完整size；Notification hover桥/列表pause/容器height；Pagination small；Menu 300ms颜色；Alert高度退场；ReduceMotion引擎边界、MyGo ghost子树、逐控件精致感。整体goal active。Round26 b2b7cff 已推送 origin==HEAD；本轮待提交/推送。

### Round 28（goal round 28，2026-12-26 00:xx）

- **已实现**：`ant/nav.go` 新增 `menuColorMotion`（300ms `internal.EaseCSS`）；给 `sidebarItem`、`SidebarSection` 可折叠标题及 `dropdownMenu`（Dropdown/Breadcrumb/Transfer 共用）的行加 `ui.Animate(&ui.Transition{Animation:menuColorMotion, Colors:true})`。对齐 antd Menu item/submenu-title 的 background/border/文字颜色300ms CSS ease；选中切换/hover/pressed/危险项不再硬切。无 API/静态变化，未做 padding/icon margin/展开高度等几何过渡。
- **测试**：新增 `ant/uiux_menu_motion_test.go`：`TestUIUXSidebarMenuColorMotion`（新旧选中项96ms进度.560 vs EaseCSS(.32)=.552±.05，288ms仍动/304ms停，文字minG119→70→31）；`TestUIUXSidebarSectionHoverMotion`（中间色+时长）；`TestUIUXDropdownMenuColorMotion`（普通项R .600±.09，危险项G .551±.04，按下态G .565±.09）。`go test ./ant -count=1` PASS。docs/20 §36。
- **仍保留**：Menu 几何过渡（padding/icon margin/font-size、SubMenu展开高度）；Progress渐变/数组色/完整size；Notification hover桥/列表pause/容器height；Pagination small；Alert高度退场；ant-mobile Picker loading/Popup closeOnSwipe；ReduceMotion引擎边界、MyGo ghost子树、逐控件精致感。整体goal active。Round27 40d5767 已推送 origin==HEAD；本轮待提交/推送。

### Round 29（goal round 29，2026-12-26 01:xx）

- **先纠误**：Alert 关闭的高度+透明度过渡已存在——临时逐帧探针关闭首条后下方项 Y 77.5→77.1(第1帧)→41.3(第18帧仍 Animating)→41.0(第19帧停)，MyGo `Transition.props()`总含 `propCollapse`，`style.Collapse` godoc也说明 Column 内高度裁剪/推兄弟。旧 docs §35.3/§36.3 与 Round27/28 handoff 的“Alert高度退场未做”是误记。仍缺 antd 的 padding-top/bottom、margin-bottom、max-height 同步收束（MyGo 无 padding transition，未冒险改）。
- **已实现**：`ant/pagination.go` 新增 `PaginationSize(s SizeKind) PaginationOption`：Small 24×24/间距4/options MarginStart2/快跳44×24/SizeChanger24；Middle 32/8/16/50×32/32；Large 40/12/16/50×40/40。用 `t.Space` 三类密度缩放，非法值归一Middle；`pagerEllipsis` 加 itemSize 参数，`ant/table.go` footer 传 t.Space(8) 不变。字号、圆角不变。`api/ant.txt` 已重生。顺手修 `ant/input.go`：紧凑 Small TextInput 18高框内容16，Fill 自然行高把上下描边盖住（快跳框例）；仅当 `ControlHeight−2 < FontSize*1.5` 时显式高度=内容高（标准档/紧凑中大都未触发，可访问框旧语义保持）。紧凑 Small 快跳框四边恢复。
- **测试/示例**：新增 `ant/uiux_pagination_size_test.go`（三档 9项按钮几何、间距、Select高、options Margin、快跳像素框、键盘、Middle归一化逐像素、紧凑 Small 18/3/1.5/33×18）；`ant/uiux_textinput_test.go` 加 AllDensities 6组四边描边。`samples/nav/demo.go` PaginationOptionsDemo 加 Small(28页)与Large(4页)含快跳，`nav-06-*`四张golden更新；TextInput修复另更新 `input-04/14/31/60` 的8张紧凑档（diff只落在输入框上下描边带），共12张、基线总数1556不变。目检亮/暗紧凑边框闭合。docs/20 §37。
- **仍保留**：Pagination responsive/simple/goButton/自定义 options/运行期档位；Alert padding/margin collapse；Menu几何；Progress渐变/数组色/full size；Notification hover桥/列表pause/容器height；ant-mobile Picker loading/Popup closeOnSwipe；ReduceMotion引擎、MyGo ghost子树、逐控件精致感。整体goal active。Round28 fe9cd2c 已推送 origin==HEAD；本轮待提交/推送。

### Round 30（goal round 30，2026-12-26 01:xx）

- **已实现**：`ant/feedback_more.go` Notification 悬停桥＋列表级暂停。卡片加透明绝对子节点（Left/Right0, Top/Height -/+`t.Space(4)`，标准16px/紧凑12px，空 OnHover），作为卡片子节点继承 clip/transform/悬停祖先链；默认 stack 下 `setHover`→`refreshListHover` 暂停全部打开且 `pauseOnHover=true` 的 timer；false 方向 `Context.Post` 延迟一帧再续跑避免两张卡间移动瞬时 resume。`stack=false` 仅暂停本卡。`setTimer`记录 timer/pauseOption按fresh+listHover暂停新开通知，不强行暂停 rebuild/action reopen（保留既有2s全轮计时测试）。无API变更。
- **测试**：新增 `ant/uiux_notification_hover_bridge_test.go`：桥中心(350,16)暂停3s、桥上方(350,4)恢复剩余1.2s；两卡3s悬停新卡全保持；PauseOnHover三种组合按卡开关；stack=false悬停仅本卡。既有 Notification 全集与 `go test ./ant -count=1` PASS。docs/20 §38。
- **仍保留**：Notification `600ms+200ms delay` list content 高度过渡仍未做（列表级悬停用打开卡hover聚合近似 Content listHovering；空白列表块不算）；Progress渐变/数组色/full size；Menu几何；ant-mobile Picker loading/Popup closeOnSwipe；ReduceMotion、MyGo ghost、逐控件精致感。整体goal active。Round29 abf6150 已推送 origin==HEAD；本轮待提交/推送。

### Round 31（goal round 31，2026-12-26 01:xx）

- **已实现**：`ant/feedback.go` 新增兼容导出 `ProgressSize(SizeKind)`（antd Progress 的 Small 预设）：Line 高6/文字12；Steps 段2×8（gap2）；Circle 直径60/中心文字15；线形 success/error 徽标14→12；Circle中心图标默认24→Small15（既有默认不变）。Middle/零值/未知/Large 回退默认（antd ProgressSize 类型不含 large），显式 ProgressHeight 覆盖 Small 线高。全用 t.Space/Rem；无默认档像素变化。`api/ant.txt` 重生。
- **测试/示例**：新增 `ant/uiux_progress_size_test.go`：像素量线高8/6、Steps宽14/2且高8、Circle外框120/60、字体 bounds比例、徽标14/12与Circle图标缩小、默认/Middle/Large逐像素一致；`ProgressDemo` 加 Small 圆/线/Steps，`feedback-04-*`四张golden更新(高度424)，基线1556不变。docs/20 §39。
- **仍保留**：数值/数组 size（任意宽高、直径）、strokeColor 渐变/数组/success渐变；Notification 600ms list height；Menu几何；ant-mobile Picker loading/Popup closeOnSwipe；ReduceMotion、MyGo ghost、逐控件精致感。整体goal active。Round30 36d0739 已推送 origin==HEAD；本轮待提交/推送。

### Round 32（goal round 32，2026-12-26 01:xx）

- **已实现**：`ant/feedback.go`新增 `ProgressStrokeColors([]style.Color) ProgressOption`：Steps 第 i 点亮段用 colors[i]（短数组/零值项回退状态色，未点亮 rail），空数组恢复默认；Line/Circle 按 antd strokeColorNotArray 只取首项；与 ProgressStrokeColor 后调用者覆盖、清另一槽；复制输入切片。默认外观不变，`api/ant.txt` 重生。渐变对象仍未做。
- **测试/示例**：新增 `ant/uiux_progress_colors_array_test.go`：Steps 五色段序/包围盒/rail、短数组 Accent 回退、空数组、双向覆盖、切片复制、100自动Success、Line/Circle 与单色首项逐像素一致、零值首项回退。ProgressDemo 加五色5段 Steps，feedback-04四张golden更新(480×440)基线1556不变。docs/20 §40。
- **仍保留**：strokeColor 渐变对象/success渐变、数值/数组 size、success.strokeColor；Notification600ms list height；Menu几何；ant-mobile Picker loading/Popup closeOnSwipe；ReduceMotion、MyGo ghost、逐控件精致感。整体goal active。Round31 429a995 已推送 origin==HEAD；本轮待提交/推送。

### Round 33（goal round 33，2026-12-26 02:xx）

- **已实现**：`ant-mobile/picker.go` 新增 `PickerLoading(bool) PickerOption`。PickerView loading 用 240 高、主题背景、宽填满的 Row 居中 32×32 `SpinLoading()` 替换滚轮；Picker 仍留 header（cancel/title/confirm），confirm `Disabled(true).DimDisabled(false)` + Opacity .4 + CursorNotAllowed，onOK 在 `cfg.loading` 时早退（不写回、不 onSelect/onClose），cancel 正常关闭；无 loading 或 false 原路径不变。内部 `pickerHeader` 加 `okDisabled bool`，DatePicker/cascade 调用传 false。未暴露 loadingContent。
- **测试/示例**：新增 `ant-mobile/uiux_picker_loading_test.go`：PickerView spinner 32×32、中心(195,120)、选项文本消失、selected 不变；Picker spinner 中心(195,173.27)、确认 Disabled 且 cancel 可用、点确定 val/onSelect/onClose 全 0、点取消 onClose=1；PickerLoading(false) 原滚轮与确认回调正常。`samples/mobile/demos_more.go::PickerViewDemo` 加 loading 示例，Description 同步。`api/ant-mobile.txt` 重生；移动 golden 的8张shots独立且不含该示例，故无 golden 变更（1556 不变）。docs/20 §41。
- **仍保留**：loadingContent 自定义节点、DatePicker/CascadePicker 的 loading、Popup closeOnSwipe、ReduceMotion 引擎、MyGo ghost、逐控件精致感；Progress渐变/success渐变、数值size；Notification600ms list height；Menu几何。整体goal active。第33轮 commit `32b6816` 后 push 最终成功，`bc601f9`（Round32）+`32b6816`（Round33）均已在 origin，origin==HEAD。

### Round 34（goal round 34，2026-12-26 02:xx）

- **已实现**：`ant-mobile/popup.go` 新增 `PopupCloseOnSwipe(bool)`（默认 false）。仅 bottom 向下 / top 向上，`layer`（mask+body 共同祖先）挂 `DragAxis(s.Vertical).OnPointer`：Press 记窗口起点与 `Context.Now()`；Release 时 `popupSwipeCloses` 判 elapsed<250ms、|dy|>50 DIP、均速>0.5 DIP/ms，成功后 onClose + open.Set(false)。PointerCancel/反方向/横向/过短/过慢/未启用/左右/Center 不关。OnClose godoc 补轻扫。不改弹层动画、遮罩、焦点。
- **测试/示例**：新增 `ant-mobile/uiux_popup_swipe_test.go`：10 方向表（含默认/显式false、左右/Center）、6 阈值严格边界+PointerCancel、鼠标拖动关闭、启用后按钮点击/ open不关回归。`PopupDemo` 底部弹层加 `PopupCloseOnSwipe(true)` 与“向下轻扫可关闭”，Description 同步；golden不变(1556/mobile8)。`api/ant-mobile.txt` 重生。docs/20 §42。
- **仍保留**：手势用均速近似而非末段 delta；内嵌 ScrollView/子控件按 MyGo 优先级先消费滚动/拖动；loadingContent/DatePicker/Cascade loading、Notification600ms list height、Menu几何、Progress渐变/数值size、ReduceMotion、MyGo ghost、逐控件精致感。整体goal active。第34轮 commit `c861598` push 重试一次后成功，origin==HEAD。

### Round 35（goal round 35，2026-12-26 02:xx）

- **已实现**：`ant/feedback.go` 新增 `ProgressStrokeGradient(ui.LinearGradient)`（`ProgressOption`），配置字段 `strokeGradient`/`gradientSet`。与单色/数组共用槽、后调用者覆盖（清另两者），复制 Stops；`progressLineGradient` 让 Stops 优先、From/To 缺省回退 Accent，inner 用首个有效色判 bright。连续 Line 静态与 ProgressValue 填充都加 `ui.GradientFill`（仍以原 pctAnim 改宽，渐变按填充矩形伸缩）；Angle 90=to right；Steps 忽略、Circle 仍未支持 gradient（回退状态色）。默认无变化，`api/ant.txt` 重生。
- **测试/示例**：新增 `ant/uiux_progress_gradient_test.go` 六组：40%填充173px、左(248,_,7)/中(128,_,128)/右(7,_,248)、Stops绿→黄与复制、25→75动态相对宽、solid/array/gradient互相覆盖、Steps逐像素不变、Circle回退、缺省Accent、浅绿首色inner深字(dark620/white31)。`ProgressDemo`末尾加 `ui.LinearGradient{From:#722ed1,To:#13c2c2,Angle:90}` 68%线；feedback-04四张golden更新480×472，总数1556。目检亮/暗标准与亮紧凑。docs/20 §43。
- **仍保留**：Circle渐变(mask/conic/linear+butt)、渐变数组/Steps渐变、success.strokeColor渐变、数值/数组size；Notification600ms list height、Menu几何、loadingContent/DatePicker/Cascade loading、ReduceMotion、MyGo ghost、逐控件精致感。整体goal active。第35轮 commit `edd3b8a` 已推送，origin==HEAD。

### Round 36（goal round 36，2026-12-26 02:xx）

- **已实现**：`ant/feedback.go` 新增 `progressCircleGradient`，复用 `progressLineGradient` 的 Stops/From-To 缺省规则把 `ProgressStrokeGradient(ui.LinearGradient)` 也用于连续 Circle（无新 API）。`ProgressCircle` 在 `gradientSet && steps<=0 && !successOn` 走 `drawGradientArc`：1°折线弧扩展半线宽后的 bbox → 算整圈圆心 (cx,cy) 在 bbox 内的比例 → `ConicGradient.Center` → `StrokePathConicGradient`；`arcPath` 抽出共用，渐变弧 `.Cap(ui.ButtCap)`，实色 RoundCap 不变。Angle 对圆环忽略、Oklab 传递；Steps 忽略、ProgressSuccess 双弧不接渐变边界。
- **测试/示例**：`ant/uiux_progress_gradient_test.go` 扩展三组：CircleConic（50% M，t.02=(234,21,0)/.25=(0,254,1)/.49=(0,13,242)/.60=bg，minX=84 突变 butt）、CircleFromToDynamic（25→70，.24 取色保持、.60 蓝侧）、CircleSuccessBoundary（Accent 实弧）。删旧的 Circle 忽略断言。ProgressDemo 末行改线形+圆环共用紫→青渐变并加「线形 / 圆环共用同一组渐变色」说明；feedback-04 四张 golden 更新 480×576（1556 不变），目检亮/暗标准与亮紧凑。docs/20 §44。
- **仍保留**：conic+linear 底层/alpha 合成不复刻、无 gapDegree/dashboard、Circle+ProgressSuccess 不接、渐变数组/Steps 不接、success.strokeColor 渐变、数值/数组 size；Notification600ms list height、Menu几何、loadingContent/DatePicker/Cascade loading、ReduceMotion、MyGo ghost、逐控件精致感。整体 goal active。第36轮 commit `f3514f5` 已推送 origin==HEAD。

### Round 37（goal round 37，2026-12-26 03:xx）

- **已实现**：`ant-mobile/picker.go` 抽 `pickerLoadingView(tok)`（宽FILL×240/背景/裁切/居中32×32 SpinLoading）与 `pickerLoadingBody()`（弹层头下居中 loading）供 PickerView/Picker 及新家族复用。`DatePickerLoading(bool) DatePickerOption`（datePickerConfig.loading）：DatePicker header okDisabled + onConfirm早退 + body loading/wheels，DatePickerView 早返回 loading view。`CascadeLoading(bool) CascadeOption`（cascadeConfig.loading）：CascadePickerViewWith loading早返回 spinner；cascadePopup header okDisabled+guard+loading body；Cascade/CascaderView：Cascader 头 confirm 不禁用（上游 cascader.js 如此），`cascaderViewWith` renderList loading 时 Tabs 下 4 个 `skeletonBlock(80/80/90/60,18,true)` + Padding(16,12)/MarginBottom16，否则 CheckList。`api/ant-mobile.txt` 重生。
- **测试/示例**：新增 `ant-mobile/uiux_picker_family_loading_test.go` 八组：DatePicker loading 标题/无「12」/32×32中心(195,173.27)/确定禁用+取消不改值、false 保留滚轮；DatePickerView loading中心(195,120)不改date；CascadePicker loading保留标题/无标签/spinner中心(195,473.27)/确定不提交、取消 open=false+onCancel1+onClose1；CascadePickerView loading中心(195,120)，false轮盘；CascaderView Skeleton 无选项乙/RoleProgress、Advance200ms像素变化；Cascader loading标题/确定仍Enabled/入场后像素续变。samples DatePickerDemo/DatePickerViewDemo/PickerViewDemo/CascadeDemo 增 loading 示例+Description；samples/mobile测试通过；离屏目检 390×320/600/400 loading；gallery-mobile comp-DatePicker/comp-Cascader 描述无裁切；无 golden 变化。docs/20 §45。
- **仍保留**：loadingContent 自定义节点未暴露（已由 Round38 关闭）；loading 是静态 bool（非信号动态）；Cascader confirm loading 可点是上游行为。Notification600ms list height、Menu几何、ReduceMotion、MyGo ghost、success.strokeColor/数值数组size、逐控件精致感。整体 goal active。Round36 f3514f5 已推送；Round37 `fb0add7` 已本地提交，但当轮 push 两次失败（连接中止/443 超时），Round38 开头重试一次仍失败。

### Round 38（goal round 38，2026-12-26 03:xx）

- **已实现**：`ant-mobile/picker.go` 的 `pickerConfig`/`datePickerConfig` 与 `ant-mobile/cascade.go` 的 `cascadeConfig` 新增 `loadingContent func() ui.Element`；新增 `PickerLoadingContent`、`DatePickerLoadingContent`、`CascadeLoadingContent`（均为原 Option 类型）。`pickerLoadingView(tok, content)`/`pickerLoadingBody(content)` 在有内容时把 `content()` 放入原居中容器并取代 SpinLoading，nil 仍默认 SpinLoading；容器尺寸、240 高主题背景、头部/取消/禁用确定/滚轮隐藏语义不变。Cascade 的自定义内容只用于滚轮型 CascadePicker/CascadePickerViewWith；Cascader/CascaderViewWith 上游没有 loadingContent，忽略闭包并继续 Skeleton。`api/ant-mobile.txt` 已重生。仍无新增 golden。
- **测试/示例**：`ant-mobile/uiux_picker_family_loading_test.go` 追加 `TestPickerLoadingContent`、`TestDatePickerLoadingContent`、`TestCascadeLoadingContent`（含 CascaderView 忽略断言）、`TestLoadingContentNotCalledWhenNotLoading`；targeted go test 通过（`.audit/r42-loading-content-tests.log`），ant-mobile 与 samples/mobile 全包通过。PickerViewDemo 的 PickerView/CascadePickerViewWith 加载示例、DatePickerViewDemo 的 DatePickerView 加载示例改用自定义 loadingContent 并同步 Description。docs/20 §46；CHANGELOG 顶部 Round38。`go test ./... -count=1` 与静态门禁/API/文档覆盖见本轮收尾日志。
- **仍保留**：自定义内容只替换居中区、由调用方负责布局，loadingContent 是静态闭包而非信号；loading bool 仍静态切换，Cascader loading 头部确定不禁用是上游行为。Notification600ms list height、Menu几何、ReduceMotion、MyGo ghost、success.strokeColor/数值数组size、逐控件精致感等旧 backlog。整体 goal active。Round37/38 的提交/推送结果以 `git status`、`git rev-list --left-right --count origin/main...HEAD` 与本轮最终汇报为准。

### Round 39（goal round 39，2026-12-26 04:xx）

- **已实现**：`ant/feedback.go` 的 `progressConfig` 新增 `sizeDIP/sizeDIPSet` 与 `sizeWidth/sizeHeight/sizePairSet`。新增兼容导出 `ProgressSizeDIP(dip float32)` 与 `ProgressSizePairDIP(width,height float32)`（ProgressOption）。数值 size：Line 总宽+高、Steps 每段宽+高、Circle 直径；Pair：[width,height] 对 Line 为总宽/轨道高、对 Steps 为每段宽/高，width≤0 默认/填充、height≤0 回退 ProgressHeight，Circle 按上游 warning 忽略。尺寸入口与 ProgressSize 共用槽、后调用覆盖；显式数值 height 优先 ProgressHeight。Circle 改为 `progressCircleDiameter`/`progressCircleStrokeDIP`/`progressCircleFontDIP`：线宽 `max(3,D×.06)`（默认120=7.2，Small60=3.6，旧固定6是 viewBox 单位误读）、字体 round(D×.15+6)（紧凑默认22→20，Small14→13）、≤20 不建中心文字/图标（无 Tooltip）。`api/ant.txt` 重生。
- **测试/示例**：新增 `ant/uiux_progress_size_dip_test.go` 3组：Line 数值44填充22×44、Pair(160,12)80×12、Pair(0,16)==ProgressHeight(4)、高度覆盖/回退；Steps 16→16×16、Pair(20,6)、Pair(0,10)=14×10、尺寸覆盖顺序；Circle 默认==数值120、Small==数值60、默认实红线宽7、D44/200线宽3/12、200字号大于默认、Pair忽略逐像素同默认、D20无文字、紧凑默认==数值90且直径90。ProgressDemo 追加96圆环、220×12线形、六段12 Steps并更新Description；`feedback-04/05/28` 亮暗标准紧凑12张golden重拍逐张目检（04高度576→704，总数1556）；`TestControlScreenshots` PASS。docs/20 §47，纠正§39.1旧线宽结论。`go test ./ant`全包、docs/静态门禁/API见收尾日志。
- **仍保留**：尺寸是构造期静态选项，无响应式或CSS字符串宽度；Circle≤20隐藏文字但未包 Tooltip；中心状态图标沿用本库与文字同尺寸缩放（非 antd 1.1667em）；success.strokeColor 上游仅string、无渐变；gapDegree/dashboard、渐变Success/Steps。Notification600ms list height、Menu几何、ReduceMotion、MyGo ghost、逐控件精致感等旧 backlog。整体goal active。

### Round 40（goal round 40，2026-12-26 05:xx）

- **已实现**：`ant/sidebar.go::SidebarSection` 可折叠/受控子项区新增 antd inline SubMenu 的 `motion-collapse` 高度+透明度动效（200ms `internal.MotionMid` / EaseAntdInOut）。子项持久挂载（不重建、不乱嵌套状态）；外层 `Overflow Clip`。高度用 `ui.NewAnimated(0,motion)` 显式驱动：`ready` 前 `s.Auto`，之后 `s.Px(height.Get())`（不能用 Length(0)=Auto）。`c.Post` 后 ready；初始收起 prime `Jump(0)`，初始展开/首次测得走 `Jump` 不播入场；之后 open↔closed 用 `Set`。`ui.Watch` 跟踪 ready/open/inner.Size；父级已展开且 Settled 时子内容重排改 `Jump`（嵌套即时跟随）；`s.Opacity(open?1:0)+Transition{Opacity:true}`。收起 `c.After(200ms)` 后 `bodyShown=false`→Hidden，重开/清理取消 hideTimer；ReduceMotion 时 delay=0且 Animated 直接终态。无新导出 API；无 golden 变化。
- **测试/证据**：新增 `ant/uiux_menu_submenu_motion_test.go` 四组：主组用底部条目 Y 44↔124 的帧序列证明多个中间高度、S形缓动（首步0.89/峰值16.83）、展开末停稳、收起文本在退场后消失并回44；嵌套可折叠展开状态跨父收起保留（24帧settle）；ReduceMotion 无中间几何即时隐藏；快速重开取消隐藏 timer，`Advance(300ms)` 后仍展开。`go test ./ant`、`go test ./samples -run '^TestControlScreenshots$'`通过；临时离屏预览目检后已删。docs/20 §48；golden=1556不变。本轮先尝试 Transition+Auto 时 nav-08/12/18/22 初始展开误入场导致16张假失败，已通过 ready/Auto+manual Animated/Px(0) 修好并复验。
- **仍保留**：Menu padding/icon margin/font-size 几何过渡与 SubMenu 箭头旋转仍缺；Notification600ms list height、Alert padding/margin/max-height精确退场、ReduceMotion 颜色等引擎边界、MyGo ghost 退场内容子树、逐控件精致感等旧 backlog。整体goal active。

### Round 41（goal round 41，2026-12-26 06:xx）

- **已实现**：`ant/sidebar.go::SidebarSection` 标题箭头不再 `ui.Show` 瞬换 Up/Down：新增 `arrowFlip := ui.NewAnimated(1, internal.MotionSlow())`（300ms EaseAntdInOut）+ `ui.Watch(open.Get)`，open 改变时 `arrowFlip.Jump(-arrowFlip.Peek())` 后再 `Set(1)`，图标切到目标 Up/Down 后以 ScaleY 镜像为上一朝向、向恒等1纵向展开。外层 12×12 Box `s.ScaleY(func(){arrowFlip.Get()})`；不改 Up/Down 终态、颜色、aria、高度/透明度/body状态。ReduceMotion Set 即终态；无新导出 API，无 golden 变化。
- **测试/证据**：`ant/uiux_menu_submenu_motion_test.go` 追加 `TestUIUXSidebarSubmenuArrowFlipMotion`（空子项无hover：初始不 Animating；展开96ms中段不同于收起/展开终态，300ms停稳；收起96ms中段不同，停稳整图逐像素==初始Down图）；既有主测试等待箭头额外100ms后停稳再断言；4组旧测试通过。临时 `.audit/r45-arrow-preview` 帧序列目检（80ms仍向下、160ms横线、240ms向上、opened）；临时测试已删。`go test ./ant`、samples golden 通过（1556）。docs/20 §49。
- **仍保留**：Menu padding/icon margin/font-size 几何过渡；未复刻antd箭头 -2px位移/两伪元素笔画独立transform（ScaleY等价近似）。Notification600ms list height、Alert padding/margin/max-height退场、ReduceMotion引擎边界、MyGo ghost、逐控件精致感等旧 backlog。整体goal active。

### Round 42（goal round 42，2026-12-26 06:xx）

- **已实现**：`ant/feedback_more.go::BorderBeam` 由静态 conic 边框改为持续旋转：新增包内 `borderBeamPeriod=3s`，Stops 提为变量；非 ReduceMotion 时 `turn:=ui.Loop(3s, ui.Linear)` + `style.Dynamic` 返回 `ui.BorderGradient(ui.ConicGradient{Stops:stops, Angle:turn.Get()*360})`，只更新边框角度不重建子内容/布局。ReduceMotion 用原静态 BorderGradient 不创建Loop、不请求帧。`samples/display/demo.go` 两处Description与独立示例正文写“渐变每3秒旋转一圈”。无导出API变化。
- **测试/证据**：`ant/feedback_more_test.go::TestBorderBeamRenders` 更新为 FrameRequested true、750ms后整图变化、再2250ms仍请求帧；新Tester SetReduceMotion(true)后不请求帧且750ms像素静止。samples/typography infiniteMotion（Display/两名）、samples/golden_test animated、samples/animated_test endlessAnimations（数据展示/两名）登记这两个明确无限动效的示例（不放宽其它）；typography 与 animated smoke 通过。临时 `.audit/r46-borderbeam-preview` t750/1500/2250/3000ms 目检色段顺时针绕边、圆角连续（约880边框像素变，内容/布局不变）；临时测试已删。`GOLDEN_OUT` 重拍 `display-15`、`display-58` 亮暗标准紧凑8张（Display15内嵌+Masonry，Display58独立页新正文），`TestControlScreenshots` PASS、总数1556；docs/20 §50。
- **仍保留**：BorderBeam自建非antd，3s线性/方向是自定；只转整圈conic无拖尾/发光/速度方向API；ReduceMotion静态。Notification600ms list height、Menu padding/icon margin/font-size几何、Alert精确退场、ReduceMotion引擎边界、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 43（goal round 43，2026-12-26 07:xx）

- **已实现**：`ant/feedback.go::progressCircleIconSize` 从“与中心文字同字号”改为 antd 6.7.2 `circleIconFontSize = fontSize/fontSizeSM em` 倍率：`font := progressCircleFontDIP(diameter)` 后返回 `font * t.FontSize / internal.MinFont(12)`（t.FontSize<=0回退14）。默认文字24→图标请求28 DIP（实测外接框22×18，旧20×16）；Small 15→17.5（14×12，旧11×10）；紧凑/自定义直径同倍率。中心文字仍D×.15+6，线形 status badge 不受影响。同步 `ProgressSize`/`ProgressSizeDIP` godoc 旧15/24图标说明。无新导出API。
- **测试/基线**：`ant/uiux_progress_size_test.go::TestUIUXProgressSizeStatusIcons` Circle 子测由仅比较大小升级为固定像素外接框（22×18默认 /14×12 Small；线形仍14/12）。`go test ./ant` 全包通过；仅 `feedback-05-{light,dark}-{standard,compact}.png` 4张金图更新，目检成功勾/失败叉放大不挤文字、不越圆轨、无裁切；`TestControlScreenshots` PASS，总1556。docs/20 §51，更新§39/§47旧边界。全量门禁/测试见收尾日志。
- **仍保留**：倍率基准 `internal.MinFont(12)` 非独立fontSizeSM；取整字号后再乘倍率，自定义直径 vs antd 分数em可能<1px差；无Tooltip/gapDegree/dashboard/成功Steps渐变。Notification600ms容器高度、Menu padding/icon margin/font-size几何、Alert精确退场、ReduceMotion引擎边界、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 44（goal round 44，2026-12-26 07:xx）

- **已实现**：`ant/feedback.go::Alert` 关闭退场对齐 antd：旧 `style.Exit(Collapse, Opacity)` 只裁外盒、标题上下内边距不动（探针 33.00 保持到被裁）；先尝试在 Exit 影子中夹带 padding Animated 无效，改为原地 live 动画。新增 `closing` 信号与 `padVAnim := ui.NewAnimated(padV, 300ms EaseInOutCirc)`；Row 两个 `style.Dynamic`（padding `padVAnim.Get()`；closing → `Collapse(true)+Opacity(0)`）、`ui.Animate(Transition{Opacity:true})` 同播 300ms；`el.AccessHidden(closing)` 即刻无障碍隐藏；`c.After(300ms, visible.Set(false))` 才卸载（`ui.OnCleanup` 取消 timer），在途重复点关闭 guard，`AlertOnClose` 点击当刻只调一次；ReduceMotion 分支直接卸载不请求帧。默认 8px / with-description 20px 上内边距收到0，左右不变；antd 基础 Alert 无通用 margin-bottom（8px 仅 title、banner 0），未补假 margin。无新导出 API、初始像素无变化、无 golden 更新（1556）。
- **测试/示例**：新增 `ant/uiux_alert_exit_motion_test.go` 3组（退场帧序列里标题 y≤初始-4 且下方提示 y≤初始-20、仍在绘制并请求帧；description 标题/描述同帧上移≥10；Access 即隐藏；重复关闭单回调；ReduceMotion 立即消失无帧）。旧 `TestAlertVariantsAndClose` 改 300ms 后断言。`samples/feedback/demo.go` 两个示例 `AlertOnClose` 改为 `c.After(300ms, func(){ hidden.Set(true) })`（NoIconClose 补 c:=ui.Current()），否则父级同刻卸载会截断退场；新增 `samples/feedback/alert_close_motion_test.go` 两子测确认示例绘制完整退场并切到「提示已关闭」。`go test ./ant -count=1`、`TestControlScreenshots`（1556，无变化）通过；docs/20 §52，旧 §48–§51 backlog 已标注关闭。临时探针已删，帧图 `.audit/r48-alert-frames2`、日志 `.audit/r48-alert-*`。
- **仍保留**：无 `AlertAfterClose` API（调用方同步卸载 OnClose 仍会截断）；高度用 Collapse比例裁切而不是 max-height 像素；with-description 标题 marginBottom 8 不分帧动画；Menu padding/icon margin/font-size几何、Notification600ms容器高度、ReduceMotion引擎边界、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 45（goal round 45，2026-12-26 07:xx）

- **已实现**：`ant/feedback_more.go::Mentions` 候选行补 antd `mentions/style/index.js:54-68` 的 `background-color 300ms ease`：在候选项 Style 加 `ui.Animate(&ui.Transition{Animation: {300ms, internal.EaseCSS}, Colors: true})`，位于 `style.Dynamic` 之前；原有 active/hover 背景判定、布局/字号/圆角不变。键盘 ↑/↓ 高亮切换与鼠标悬停两条路径都逐帧插值、300ms 后停稳；高亮语义即时更新。无新导出 API、初始候选画面/golden 不变（1556）。
- **测试/证据**：新增 `ant/uiux_mentions_motion_test.go::TestUIUXMentionsOptionColorTransition`：`@张` 打开并入场停稳 → KeyDown 后 `FrameRequested` true、首项背景非起/终态、48ms 仍中间态→300ms 到普通底色且新 active 到选中底→无帧请求；Hover 张三再验证 48ms 中间态/300ms hover 终态。探针像素 `e6f4ff→e9f5ff→f4faff→fefeff→ffffff`，hover `ffffff→fefefe→f4f4f4→f0f0f0`。`go test ./ant -count=1`、`TestControlScreenshots`（无变化）通过；docs/20 §53。临时探针已删，日志 `.audit/r49-mentions-*`。
- **仍保留**：只补候选行背景色；未加 disabled option/loading/onSelect/自定义 option；Menu padding/icon margin/font-size几何、Notification600ms容器高度、ReduceMotion引擎边界、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 46（goal round 46，2026-12-26 07:xx）

- **已实现**：`ant/cascader.go::renderCascaderColumns` 选项补 antd `cascader/style/columns.js:56-68` 的 `transition: all 200ms`（CSS ease）：attrs 加 `ui.Animate(&ui.Transition{Animation: {200ms, internal.EaseCSS}, Colors: true})`（`time` 导入）；悬停背景由硬切变成平滑渐入/渐出，移出同样过渡。其它布局/圆角/文字/active/disabled 逻辑不变，无新导出 API、golden 不变（1556）。
- **测试/证据**：新增 `ant/uiux_cascader_motion_test.go::TestUIUXCascaderOptionHoverColorTransition`：点击展开+停稳→取「广东」行纯背景像素 `#ffffff`→Hover 后 `FrameRequested`、首帧非白、Advance32ms 中间色、再200ms `#f5f5f5` 停帧；MoveTo(4,4) 移出后同样中间态并最终精确回白。探针 `.audit/r50-cascader-probe.log`：`ffffff→fefefe→f9f9f9→f6f6f6→f5f5f5`。`go test ./ant -count=1`、`TestControlScreenshots` 通过；docs/20 §54。
- **仍保留**：**active 路径变色的过渡未做**——`idx` 改变时外层 `ui.Dynamic` 整列重建，旧选中底直接消失/新底直接出现；本轮仅补持久节点的 hover 背景。antd `transition: all` 的 fontWeight 等不补间。Menu几何、Notification600ms容器高度、ReduceMotion引擎边界、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 47（goal round 47，2026-12-26 07:xx）

- **已实现**：关闭 §54 的 active 边界。`ant/cascader.go` 的外层 `ui.Dynamic` 重建改为 `ui.For` 按 `level:prefix` keyed 保留列（新增 `cascadeColumn`、`cascadeColumns`、`renderCascadeColumn`，替换 `renderCascaderColumns`）：同列 ↑/↓ 移动 active 不换列，选项 `style.Dynamic` 读取 idx 驱动 `SelectionBg`/hover 底色，`FontWeight(func() s.Weight)` 动态 600/400；列右 1px 分隔线改用 `style.Dynamic` 随当前 active 是否有 children 切换；下钻/换父分支因 prefix 变化仍换列。悬停200ms颜色过渡保留，点击/disabled/键盘语义与既有测试通过；无导出 API 变化，初始像素/golden 不变。
- **测试/证据**：`ant/uiux_cascader_motion_test.go` 增 `TestUIUXCascaderActivePathColorTransition`（Tab+↓热开高亮浙江→↓广东：旧/新项在首帧与再 Advance32ms 均为中间色，旧=白新=蓝，200ms 停稳无帧请求）；提取 `cascaderOptionPoint` 给 hover 测试复用。探针 `.audit/r51-cascader-active-probe.log`：浙江 `e6f4ff→ebf6ff→f7fcff→ffffff`，广东 `ffffff→fafdff→eef7ff→e6f4ff`。全部 Cascader 既测 + `go test ./ant -count=1`、`TestControlScreenshots` 通过（1556 无变化）；docs/20 §55，并更新 §54.1/§54.4 旧边界。临时探针已删。
- **仍保留**：跨列/下钻的新列选项不继承旧节点过渡（新 DOM 同样无前态）；antd `transition: all` 的 fontWeight 等属性不补间，文字色未随 active 变化（本库保持 t.Text）。Menu几何、Notification600ms容器高度、ReduceMotion引擎边界、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 48（goal round 48，2026-12-26 08:xx）

- **已实现**：`ant/form.go::FormItem` 动态校验说明补 antd `form/style/explain.js` 的 100ms `EaseAntdInOut` 动效。`messages` 前加局部 `explainMotion` 与 `explainHidden()`（`Opacity(0)+Collapse(true)+Pose(Transform{Y:-t.Space(1.25)})`）；动态错误 Text（仍 RoleAlert）与 help Text 加 `ui.Animate(&ui.Transition{Animation: explainMotion, Opacity:true, Pose:true})` + `s.Enter/s.Exit(explainHidden()...)`，MyGo Transition 自带 propCollapse → 高度+透明度+上移同步 100ms。touched/Rules/Depends/Invalid/Description 关联不变，静态错误/帮助不挂动画；`form.go` 加 `time` import，无导出 API 变化，初始画面/golden 不变。
- **测试/证据**：新增 `ant/uiux_form_explain_motion_test.go` 两组。`…EnterExitMotion`（无help）：错误出现 FrameRequested、首帧下方 y90.48→91.19、中间 106.76、终态110.32，errY 80.86→82.48；`name.Set("abc")` 后 err HasText 即 false、下方 110.32→109.60→94.04→90.48，约100ms 停帧。`…SwapMotion`（有help）：错误呈现 help 立即让位，errY 92.93→84.42→82.48，修正 help 回来 84.42→82.48 并回到原 y。全 `ant` 与既有 Form 测试通过；`TestControlScreenshots`（1556 无变化）通过；docs/20 §56（探针 `.audit/r52-form-explain-*` 已删）。
- **仍保留**：静态 explain 文案/同分支文案 A→B 不重进；只动画条目未做 explain 外层 opacity；-5px 用 `t.Space(1.25)` 随密度缩放（紧凑与 antd 固定像素略差）；MyGo ReduceMotion 只直达 Collapse/Pose，opacity 仍平滑（既有引擎边界）。Menu几何、Notification600ms容器高度、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 49（goal round 49，2026-12-26 08:xx）

- **已实现**：`ant/steps.go` 新增包级 `stepColorMotion=ui.Animation{Duration:300ms,Ease:internal.EaseCSS}`（time import）；可点击非当前步 hover：`stepsIcon` 基础 Style 加 `ui.Animate(&ui.Transition{Animation:stepColorMotion, Colors:true})`（GroupHover 背景/描边过渡）、编号 `numAttrs` 悬停分支加同过渡、`stepsTextHover` 另返回同 `Transition Colors` 给所有 title/content 调用点。无新增 API、布局/字重/Wave/适用条件不变；仅 hover 路径，current 变化仍整段 Dynamic 重建即时切换（未对齐边界）。
- **测试/证据**：新增 `ant/uiux_steps_motion_test.go::TestUIUXStepsHoverColorTransition`：三步 StepsClickable current=0，取第二步 item 图标内点和标题最暗像素；初始 `#8c8c8c/#f5f5f5`、无帧；Hover 后 FrameRequested、首帧已离开灰；16/32/100/200ms 样本标题 `8c8c8c→898d90→7c8ea4→6292cc→4495f8→4096ff`、图标 `f5f5f5→e9f1f7→d4e9fb→bde1fe→bae0ff`，中间异于首终、结束后停帧；MoveTo(714,210) 16ms 中间态、300ms 精确回初始色/停帧。既有 `TestUIUXNavigationStepsClickableHover` 通过；`go test ./ant -count=1`、`TestControlScreenshots`（1556 无变化）通过。docs/20 §57。探针日志 `.audit/r53-steps-*`（临时探针已删）。
- **仍保留**：只补 hover 颜色；`current` 变化/其它状态仍由 ui.Dynamic 整段重建，无颜色补间；subtitle/rail/transform/inset 未迁。MyGo ReduceMotion 颜色仍平滑。Menu几何、Notification600ms容器高度、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 50（goal round 50，2026-12-26 08:xx）

- **已实现**：`ant/table.go` 新增包级 `tableColorMotion=ui.Animation{Duration:200ms,Ease:internal.EaseCSS}`（`time` import），对齐 antd `table/style/index.js:114-116` td 的 background-color/border-color 200ms。普通行在 `rowEl.Style(rowStyle...)` 后追加 `ui.Animate(&ui.Transition{Animation:tableColorMotion,Colors:true})`；`ui.List` 限高虚拟行 Style 也加同过渡。行白→FillAlter→selected hover 底色平滑；不改布局/分隔线/选择/排序逻辑，无新导出 API。
- **测试/证据**：新增 `ant/uiux_table_hover_motion_test.go::TestUIUXTableRowHoverColorTransition`：800×340 两行表，x=500 纯行底：初始ffffff 表头fafafa；Hover 平台研发后 requested、首帧 fefefe、中间 fcfcfc、终态 fafafa 停帧；MoveTo(4,330) 后 fbfbfb→fdfdfd→ffffff 停帧。既有 `TestTableRowHoverMatchesHeaderFill` 改为等 `Advance(300ms)+Frame` 后比终态，`TestTableSelectedRowHover` 仍过。`go test ./ant -count=1`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §58。临时像素探针 `.audit/r54-*` 已删。
- **仍保留**：只覆盖数据行 hover 底色（虚拟行同挂属性，未单独像素测试）；Table 表头 th bg、filter all 300ms、expand transform、fixed 阴影等 transition 未迁；ReduceMotion Colors 仍平滑；Steps current 状态过渡仍未做；Menu几何、Notification600ms容器高度、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 51（goal round 51，2026-12-26 08:xx）

- **已实现**：`ant/tree.go` 新增 `treeNodeColorMotion=200ms/EaseCSS` 与 `treeSwitcherColorMotion=300ms/EaseCSS`（time 已有）。节点外层 Row 与标题选中胶囊（When SelectionBg）各挂 `ui.Transition{Colors:true}` 200ms；switcher 基础 Style 挂 Colors 300ms（hover SurfaceHover）。对齐 antd `tree/style/index.js:293` node-content-wrapper all 200ms、`:231` switcher all 300ms（默认 CSS ease）。不改布局/缩进/展开/选择语义，无新导出 API；箭头旋转（Right/Down Dynamic 硬切）与树根 background-color 300ms 未迁。
- **测试/证据**：新增 `ant/uiux_tree_motion_test.go` 两组。`HighlightColorTransitions`：行点 X+W-8 初始 ffffff→悬停首帧 fcfcfc→f5f5f5/f1f1f1/f0f0f0 停帧；移出400ms后 sel.Set(be)，胶囊纯底点 X+56：旧 fe e6f4ff→e8f5ff→f4faff→fbfdff→feffff→ffffff，新 be ffffff→eff0f1→eaf2f8→e8f4fd→e7f4ff→e6f4ff，停帧。`SwitcherHoverColorTransition`：root X+2 中心行，悬停经中间色到 f5f5f5 SurfaceHover，移出回白停帧（探针日志 `.audit/r55-tree-probe*.log`，临时探针已删）。`go test ./ant -count=1`、`TestControlScreenshots`（1556无变化）通过；docs/20 §59。
- **仍保留**：只迁 Colors；树根 background 300ms、箭头 transform/rotation、展开/收起内容布局过渡未做；ReduceMotion Colors 仍平滑；Steps current、Table 表头等其余 transition、Menu几何、Notification600ms容器高度、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 52（goal round 52，2026-12-26 09:xx）

- **已实现**：`ant/transfer.go` 新增 `transferItemColorMotion=300ms/EaseCSS`（time已有），列表行 ButtonBase 的 rowAttrs 挂 `ui.Transition{Colors:true}`，对齐 antd `transfer/style/index.js:170-175` list-content-item all 300ms。并修正选中行 hover 底色：`When(picked)` 内 `Hover(Background(SelectionBg))` → `Hover(Background(BgHoverColor(t,t.Accent)))`（controlItemBgActiveHover，与 Table 一致，亮色 bae0ff）。不改布局/复选框/搜索/移动语义，无新 API。
- **测试/证据**：新增 `ant/uiux_transfer_motion_test.go::TestUIUXTransferListItemColorTransitions`（560×340, right 空, A/B/C；RoleButton 候选 B bounds {1,73,178,32}，纯底点 163,89）。hover ffffff→fefefe→fbfbfb/f8f8f8/f6f6f6/f5f5f5 停帧，移出500ms回白；Focus+Space 勾选 fcfeff→f4faff/edf7ff/e9f5ff/e7f4ff/e6f4ff 停；再Space取消首帧 e9f5ff→f1f9ff/f8fcff/fcfeff/feffff/ffffff 停；再选后 hover e6f4ff→e1f2ff→d2ebff/c6e6ff/bfe2ff/bce1ff/bae0ff 停，移出500ms回 e6f4ff。`go test ./ant -count=1`、`TestControlScreenshots`（1556无变化）通过；docs/20 §60。探针 `.audit/r56-transfer-probe*.log` 已删。
- **仍保留**：只迁 Colors；antd all 布局类属性不迁，搜索过滤行增删无 enter/exit；Transfer 按钮/头部菜单未动；ReduceMotion Colors 仍平滑；Tree箭头/根背景、Steps current、Table 表头其余 transition、Menu几何、Notification600ms容器高度、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 53（goal round 53，2026-12-26 09:xx）

- **已实现**：`ant/tree.go` 新增 `treeSwitcherArrowMotion=300ms/EaseCSS`；删除 switcher 内 `ui.Dynamic` 的 Right/Down 硬换，改为常驻 `Icon(Right)` + `s.Rotate(func()90/0)` + `ui.Animate(Transition{Pose:true})`（折叠0°、展开90°），对齐 antd `tree/style/index.js:18-24` svg transform 300ms、`:252-254` close rotate -90°。与 Collapse 的 Right+Rotate 一致；布局/命中/语义未改，无新API；ReduceMotion Pose 直达。
- **测试/证据**：新增 `ant/uiux_tree_arrow_motion_test.go::TestUIUXTreeSwitcherArrowRotation`：440×260，TreeExpanded(open rd)、sel fe，root bounds {24,24,332,28}，switcher rect(24,24)-(48,52)。open.Toggle 折叠 req=true→Advance100+Frame 仍 req、mid 异初终→Advance400 final req=false、异初始；展开同100ms中间帧、final `motionDiffRect(initial, now)==0`。全 `go test ./ant` 通过。Golden：4 Tree示例×4主题16张仅箭头字形抗锯齿变（extra-01/25/26/45；diff 32–105px，x17–56 各级箭头槽），已目检、复制新图并复跑1556通过；其余1540未变。探针 `.audit/r57-tree-arrow-probe*.log` 已删；docs/20 §61。
- **仍保留**：tree根bg300ms、wrapper其它all属性、展开/收起内容布局过渡未做；展开箭头为 Right旋转90（Collapse先例）非antd默认Down字形，视觉近似；ReduceMotion Colors仍平滑；Steps current、Table表头其余、Menu几何、Notification600ms容器高度、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 54（goal round 54，2026-12-26 09:xx）

- **已实现**：`ant/picker.go` 新增 `pickerCellColorMotion=200ms/EaseCSS`，TimeInput HH/MM 选项 Box 挂 `ui.Transition{Colors:true}`，对齐 antd `date-picker/style/panel.js:478-497` time-panel-cell-inner background-color 200ms；hover 改 `t.SurfaceHover`（controlItemBgHover #f5f5f5，原 FillSecondary 错）。**静态色更正**：antd alias 证 `controlItemBgHover=colorFillTertiary`、`colorBgTextHover=colorFillSecondary`；Tree 节点行 hover 改 `t.SurfaceHover` #f5f5f5、switcher hover 改 `internal.FillSecondary` #f0f0f0（Round51 对调），`uiux_tree_motion_test` 增精确终态断言并修正注释；docs §59 加更正注记。
- **测试/证据**：新增 `ant/uiux_time_cell_motion_test.go::TestUIUXTimeInputCellColorTransitions`：640×580, TimeInput 14:30，打开等 slide，hour option 60×32 右 x+W-10 纯底；↓ 后 reveal 滚 32px（14 y129→97,15 y161→129，按新 bounds 取点）：14 e6f4ff→e8f5ff→f4faff→fbfdff→feffff→ffffff；15 ffffff→fdfeff→f1f9ff→eaf6ff→e7f4ff→e6f4ff；未选16 hover ffffff→fdfdfd→f8f8f8→f6f6f6→f5f5f5，移出500ms回白。Tree 复测行 ffffff→f8f8f8→f6f6f6→f5f5f5、switcher ffffff→f4f4f4→f1f1f1→f0f0f0。`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过。探针 `.audit/r58-*` 已删；docs/20 §62。
- **仍保留**：只迁 TimeInput HH/MM Colors；antd 时间面板其它 transition/DateInput 原生层未做；TimeInput 输入区原生焦点会让 FrameRequested 持续但 Animating=false，测试只判过渡段。Steps current 状态重建过渡仍未做（候选）；Tree token 已更正。ReduceMotion Colors 后平滑；Menu几何、Notification600ms/200ms高度、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 55（goal round 55，2026-12-26 09:xx）

- **已实现**：`ant/upload.go` 新增 `uploadHoverColorMotion=300ms/EaseCSS`。Dragger zone Style 与 picture-card「+上传」格 Style 追加 `ui.Animate{Colors:true}`；列表行既有 `Animate{300ms EaseCSS,Opacity,Size}` 合入 `Colors:true`（MyGo 单槽不能叠两条，list.js:95 与 hover bg 同 300ms CSS ease）。对齐 antd `dragger.js:18` border-color、`picture.js:103` border-color、`list.js:27` background-color。Dragger hover 描边由 Accent 改为 `HoverColor(t,t.Accent)`（colorPrimaryHover #4096ff；picture add 保持 colorPrimary #1677ff）。无布局/语义/API 变化。
- **测试/证据**：新增 `ant/uiux_upload_hover_motion_test.go::TestUIUXUploadHoverColorTransitions`（800×420, Column width700）三段。Dragger bounds {24,24,652,127.1} 顶边最深像素(32,24) d9d9d9→c9d2dd→95bbea→6ba9f4→539efa→4699fd→4196ff→4096ff 停帧，移出500ms回 d9d9d9。List file 完成.pdf 文本宽584，x=540 行中心：ffffff→fefefe→fbfbfb→f8f8f8→f6f6f6→f5f5f5 停，移出回白。Picture add bounds {24,24,104,104} 顶边(36,24)：d9d9d9→c4cfdd→82adea→4d93f4→2e83fa→1e7bfd→1777ff→1677ff 停，移出回 d9d9d9。`go test ./ant -count=1`、`TestControlScreenshots`（1556无变化）通过。探针 `.audit/r59-*` 已删；docs/20 §63。
- **仍保留**：已选 picture-card 文件格 hover 描边仍硬切（既有 EaseInOutCirc Enter/Exit Transition 单槽，不能再叠 Colors）；文件名/操作图标 `all 300ms` 未迁；Dragger 的 Colors 也额外补间 dragOver 背景。ReduceMotion Colors 仍平滑；Steps current、Table表头其余、Menu几何、Notification600ms/200ms高度、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 56（goal round 56，2026-12-26 09:xx）

- **已实现**：`ant/media.go` 导入 `time`，ColorPicker trigger attrs 追加 `ui.Animate{Animation: 200ms/EaseCSS, Colors:true, Shadow:true}`，对齐 antd `color-picker/style/index.js:203-213` trigger `transition: all 200ms`。覆盖 hover 描边（colorPrimaryHover #4096ff）、open 展开描边（colorPrimary #1677ff）+2px 10% 光环 Shadow 淡入、展开态指针移出 hover 后描边渐变。不改 trigger 32px 尺寸/圆角/色块/点击/面板，无新 API。
- **测试/证据**：新增 `ant/uiux_colorpicker_motion_test.go::TestUIUXColorPickerTriggerColorTransitions`（480×320, Column padding24 width240, ColorPicker signal #1677ff）。RoleButton “选择颜色” bounds {24,24,32,32}，顶边最深像素(30,24) 初始 d9d9d9。hover：b9cbe1→71abf3→4e9cfc→4197ff→4096ff 停帧；展开（指针仍在 trigger，border 保持 4096ff）halo (40,22)：ffffff→e9f2ff→e7f1ff 停；MoveTo(4,310) 后 border：3790ff→2381ff→1a7aff→1677ff 停。`go test ./ant -count=1`、`TestControlScreenshots`（1556无变化）通过。探针 `.audit/r60-colorpicker-probe*.log` 已删；docs/20 §64。
- **仍保留**：只迁 trigger；内部色块换色、清除按钮 50ms、presets 色块/transform、Popup 内 MyGo 原生 ColorPicker 面板等过渡未做；ColorPanel 未改。ReduceMotion Colors/Shadow 仍平滑；Steps current、已选 picture-card 文件格 hover、Table表头其余、Menu几何、Notification600ms/200ms高度、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 57（goal round 57，2026-12-26 09:xx）

- **已实现**：关闭 §63.4 已选 picture-card 文件格 hover 描边边界。`ant/upload.go` cell：保留 BorderWidth(1) 但 BorderColor(Transparent)，删除硬切 Dynamic 描边；cell.Children 增 absolute 覆盖 Box（Left/Top/Right/Bottom -1、同 Radius、BorderWidth1、PassThrough(true)），挂 uploadHoverColorMotion Colors 300ms + Dynamic（状态：Error Danger 实线/Uploading Dashed/其余 Border 实线；!disabled && !Error && hovered → Accent #1677ff）。cell 原 300ms EaseInOutCirc Opacity+Size Enter/Exit 不动；复用既有 hovered 信号。无新 API；静态像素/布局不变（golden 通过）。
- **测试/证据**：`uiux_upload_hover_motion_test` 第四段 picture_file_border：RoleButton `移除 封面.png` bounds {24,24,104,104}，顶边 (32,24) d9d9d9→c4cfdd→82adea→4d93f4→2e83fa→1e7bfd→1777ff→1677ff 停帧，移出500ms回 d9d9d9。`TestUIUXMotionUploadPictureKeepsRow` 改为错误态立即 bounds 不变，Advance(400)+Frame 后 !Animating 且 bounds 仍不变（描边合法动画非重播 Enter）。`go test ./ant -count=1`、`TestControlScreenshots`（1556 无变化）通过。探针 `.audit/r61-picture-border-probe.log` 已删；docs/20 §65。
- **仍保留**：Upload 列表文件名/操作图标 all 300ms（list.js:37/51）未做；Dragger dragOver 背景额外补间（§63.4）；状态描边色现也平滑 300ms（border-style 离散切换即时）。ReduceMotion Colors 仍平滑；Steps current、Table表头其余、Menu几何、Notification600ms/200ms高度、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 58（goal round 58，2026-12-26 10:xx）

- **已实现**：`ant/upload.go` picture-card 已选文件格的固定占位「移除」Text（`ui.Text(loc().UploadRemove)`）在 `s.Opacity(hovered ?1:0)` 后追加 `ui.Animate{Animation: uploadHoverColorMotion, Opacity:true}`（300ms EaseCSS）。对齐 antd `upload/style/picture.js:157-170` actions hover `opacity 0→1` + actions `transition: all 300ms`。只改透明度，行高/占位/字号/Danger 色不变，无新API；列表行移除按钮 opacity 在 antd 无 transition，未加。
- **测试/证据**：`uiux_upload_hover_motion_test` 第五段 `picture_file_remove_text_fade`：800×420, 封面.png picture card；`tt.Find(dl.UploadRemove)` bounds {52,95,48,15.84}，矩形内最深像素 RGB 和：初始765（白/透明）、hover首帧727→608→511→455→425→413→411（#ff4d4f全显）停，移出 req 后中间值回765。`go test ./ant -count=1`、`TestControlScreenshots`（1556无变化）通过。探针 `.audit/r62-upload-fade-probe.log` 已删；docs/20 §66。
- **仍保留**：list.js:37 filename all 300ms、list.js:51 action icon color、picture.js:181 icon hover color 未迁；Upload列表移除按钮 opacity 故意保持瞬时（antd 无transition）。ReduceMotion Opacity/Colors 仍平滑；Steps current、Table表头其余、Menu几何、Notification600ms/200ms高度、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 59（goal round 59，2026-12-26 10:xx）

- **已实现**：`ant/select.go` 新增 `selectOptionColorMotion=300ms/EaseCSS`（antd select/style/dropdown.js:87 option background-color 300ms ease）。Select 单选项、SelectMulti 项、SelectSearch ui.For 项、Combobox/Autocomplete 候选四处 option Style 各追加 `ui.Animate{Colors:true}`，让 Focused/Checked/Dynamic 的 hover/选定背景走 300ms。不改 option 高/padding/字重/选中逻辑/键盘，无新API。
- **测试/证据**：新增 `ant/uiux_select_option_motion_test.go::TestUIUXSelectOptionColorTransitions` 六段。单 option bounds {29,65,182,32}，x=199 sample；hover 北京 ffffff→fefefe→fbfbfb→f8f8f8→f6f6f6→f5f5f5；hover移 active 后 city.Set 广州：旧 上海 e6f4ff→e7f4ff→eef8ff→f6fbff→fbfdff→fdfeff→ffffff；新广州 ffffff→feffff→f7fbff→eff8ff→eaf6ff→e8f5ff→e6f4ff。Multi bounds W216 hover前端同序列，tags.Set 设计旧/新同序列淡出淡入。Search/Autocomplete/Combobox hover 上海/北海/重启网关均 ffffff→fefefe→…→f5f5f5。Auto 三示例 golden 因 wait200 截到新过渡中间帧：`samples/golden_test.go:142-144` wait 200→400，重渲染后12张与旧PNG字节一致；全1556通过。`go test ./ant`通过；docs/20 §67。探针 `.audit/r63-*` 已删。
- **仍保留**：只改 background-color 过渡；未修 selected+active 静态色（antd controlItemBgActiveHover #bae0ff，本库 Checked 仍压 Focused 成 SelectionBg e6f4ff），菜单项 font-weight没有过渡；active 离开后保持高亮为antd行为未改。Steps current、Upload list.js 文本/icon、Table表头其余、Menu几何、Notification600ms/200ms高度、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 60（goal round 60，2026-12-26 10:xx）

- **已实现**：`ant/feedback_more.go::FloatButton` attrs 追加 `ui.Animate{Animation: internal.MotionMid(), Colors:true, Shadow:true}`（与 Button 相同，antd FloatButton 以 ant-btn 外观渲染、继承 button/style/index.js:34 的 200ms easeInOut color/background/border/box-shadow transition）。Hover/Pressed Background/TextColor/BorderColor 与 Shadow 平滑；BackTop 包装自动继承。不改 40px 尺寸/布局/目标色/点击语义，无新API。
- **测试/证据**：新增 `ant/uiux_floatbutton_motion_test.go::TestUIUXFloatButtonHoverColorTransition` 两段（FloatButton、BackTop，FloatInline+FloatPrimary，300×220, Column padding24）。Access bounds {24,24,40,40}，纯背景点(56,44)：初始1677ff；hover首帧1878ff→2280ff→3890ff→3f96ff→4096ff 停帧；移出请求帧、中间值平滑回1677ff（两段均过）。探针日志 `.audit/r64-floatbutton-probe*.log` 已删；`go test ./ant -count=1`、`TestControlScreenshots`（1556无变化）通过；docs/20 §68。
- **仍保留**：仅 FloatButton/BackTop Colors+Shadow 200ms；FloatButton Group/进度组动效、Badge 叠加、tooltip 未改；BackTop 显隐 API 未改。ReduceMotion Colors 仍平滑；Steps current、Select selected+active 静态色（§67.4）、Table表头其余、Menu几何、Notification600ms/200ms高度、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 61（goal round 61，2026-12-26 11:xx）

- **已实现**：关闭 §67.4。`ant/select.go` 新增 `selectOptionBackground(t, chosen, active bool, activeBg s.Color) s.Attr`：selected+active → `s.Background(BgHoverColor(t,t.Accent))`（antd select/style/dropdown.js option-selected + option-active = controlItemBgActiveHover；亮 bae0ff/暗 15417e），selected → SelectionBg e6f4ff，仅 active → 传入 activeBg f5f5f5。Select 单选（SelectGrouped/SelectOf 共用）与 SelectMulti 用 `item.Focused()`；SelectSearch 与 comboboxCore（Combobox/Autocomplete）在已选分支把 ComboboxBase 的逐项 `s.Checked`（active 高亮）覆盖为 BgHoverColor。四 option Style 的 Focused/Checked 静态底替换为 Dynamic/状态色，保留 300ms selectOptionColorMotion Colors、高度/字重/CheckOutlined/键盘/AccessSelected/回调，无新 API。
- **测试/证据**：`ant/uiux_select_option_motion_test.go::TestUIUXSelectOptionSelectedActiveColor` 五段：Select 打开上海 bae0ff，移北京上海 e6f4ff/北京 f5f5f5，移回上海首帧 e1f2ff 经中间色→bae0ff；SelectMulti 同理（后端 bae0ff→e6f4ff→bae0ff）；SelectSearch city 上海打开 e6f4ff 按↓→首帧 e1f2ff→bae0ff；Combobox q 重启网关打开网关 e6f4ff，↓服务 f5f5f5，再↓网关 e6f4ff→bae0ff，指针移服务网关 bae0ff→bfe2ff→…→e6f4ff；Autocomplete q 北海按↓ e6f4ff→e1f2ff→bae0ff。Golden：select-06/07/33/39/41 各 4 主题共 20 张，主差异亮 e6f4ff→bae0ff、暗 15325b→15417e（其余抗锯齿）；删除后重生成，全 1556 张 `TestControlScreenshots` 通过。`go test ./ant -count=1` 过；探针 r65 已删。docs/20 §69。
- **仍保留**：仅修 selected+active 静态色，不改 ComboboxBase 打开时不自动高亮已有值（需键入/↓/悬停）；入位/键盘/选中语义不变；font-weight 600 仍离散。Steps current、Upload list.js 文本/icon、Table表头其余、Menu几何、Notification600ms/200ms高度、MyGo ghost、ReduceMotion Colors 仍平滑等旧 backlog；整体 goal active。

### Round 62（goal round 62，2026-12-26 11:xx）

- **已实现**：`ant/feedback.go::Alert` 的关闭 ButtonBase Style 追加 `ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true})`（antd 6.7.2 alert/style/index.js:170-175 关闭图标 `transition: color 200ms`，缺省 CSS ease；hover colorIcon→colorIconHover）。子 Icon(Close) 继承按钮 TextColor；不改命中区/Label/点击/退场 300ms alertMotion/布局，无新 API。
- **测试/证据**：`ant/uiux_alert_exit_motion_test.go::TestUIUXAlertCloseIconHoverColorTransition`（480×140，Column padding24，AlertClosable）。Access 关闭按钮 RoleButton bounds {427,34.23877,16,16}；用 uploadMinRGBSum 扫矩形最深像素 RGB 和：初始 434；MoveTo 后请求帧首帧 377→243→180→158→155 停帧；移出请求帧 212→343→409→431→434 回初始（去/回都有中间值，断言初始约 434/hover 约155）。既有 Alert 退场/描述/ReduceMotion 测试过；全 ant 与 TestControlScreenshots（1556 无变化）过；探针 r66 已删；docs/20 §70。
- **仍保留**：只补 Alert 关闭图标 hover 文字色过渡；Alert 退场/静态色/布局不变；Alert 无 Disabled 选项（antd close-icon disabled 不适用）。ReduceMotion Colors 仍平滑；Steps current、Upload list.js 文本/icon、Table 表头其余、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 63（goal round 63，2026-12-26 11:xx）

- **已实现**：`ant/input.go::clearIcon()` 圆底 Box Style 追加 `ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true})`（antd 6.7.2 input/style/index.js:307-337 genAllowClearStyle 清除图标 `transition: color 300ms`，缺省 CSS ease；colorTextQuaternary→hover colorIcon→active colorText）。本库用圆底 Box Background 模拟 currentColor 圆叉，故挂 Colors；clearControl 共享 7 处（TextInput/TextArea/NumberInput/Combobox/SelectSearch/native_skins）均受益。不改命中区/Label/点击/门控，无新 API。
- **测试/证据**：`ant/uiux_input_focus_motion_test.go::TestUIUXAllowClearIconHoverColorTransition`（360×160，Column padding24 width240，TextInput "abc"+AllowClear）。Access 清除按钮 RoleButton 名“清除内容” bounds {188,32,16,16}；uploadMinRGBSum 扫矩形最深像素和：初始 573；MoveTo 后请求帧首帧 558→504→462→438→426→420 停帧；移出 435→489→531→555→567→573 回初始，输入值未变。断言初始约573/hover约420/中间值/回程精确；既有 input focus/hover/step 测试过；全 ant 与 TestControlScreenshots（1556 无变化）过；探针 r67 已删；docs/20 §71。
- **仍保留**：只补 AllowClear 共享圆叉颜色过渡；PasswordInput 眼睛图标 antd `all 300ms` 路径未做；其他 Input transition/旧 backlog（Steps current、Upload list.js 文本/icon、Table 表头、Menu 几何、Notification 高度、MyGo ghost、ReduceMotion Colors 仍平滑）不变；整体 goal active。

### Round 64（goal round 64，2026-12-26 11:xx）

- **已实现**：`ant/input.go::PasswordInput` 的 eye 闭包加 `hover := ui.NewSignal(false)` + `btn.OnHover(hover.Set)`；eye Icon 的 `s.TextColor(func())` 改为 hover→`s.Palette.Text`（antd colorIconHover=colorText）、否则 shown→Accent、否则 `internal.TextTertiary(t)`（colorIcon），并加 `ui.Animate{Animation: 300ms EaseCSS, Colors:true}`。保留显示态 Accent + Eye 斜线二态强化；不改点击/读屏 Label/几何，无新 API。
- **测试/证据**：`ant/uiux_input_focus_motion_test.go::TestUIUXPasswordEyeHoverColorTransition`（480×100，Column padding20，PasswordInput "secret" AriaLabel 密码）。Access 眼睛 RoleButton PasswordShow bounds {432,28,16,16}；uploadMinRGBSum：初始 459；hover 首帧 429→330→249→204→177→168 停帧；移出 195→294→375→420→447→456→459 回初始（断言初始约459/hover约168/中间值/回程精确）。既有 PasswordToggle 与所有输入 motion 测试过；全 ant 与 TestControlScreenshots（1556 无变化）过；探针 r68 已删；docs/20 §72。
- **仍保留**：眼睛斜线 Draw 固定 Accent、不随 hover 变 colorIconHover；显示态静止色仍 Accent 而非 antd colorIcon（保留原有二态强化）；其他 Input transition/旧 backlog（Steps current、Upload list.js 文本/icon、Table 表头、Menu 几何、Notification 高度、MyGo ghost、ReduceMotion Colors 仍平滑）不变；整体 goal active。

### Round 65（goal round 65，2026-12-26 11:xx）

- **已实现**：`ant/table.go` 的 `col.Sortable` header cellStyle（已有 When(sorted→FillSecondary)/Hover(FillContent)）追加 `ui.Animate(&ui.Transition{Animation: tableColorMotion, Colors:true})`（200ms EaseCSS，对齐 antd table/style/index.js:91 thead th / :142 tbody th 的 background-color 200ms ease）；tableColorMotion 注释补记 thead。普通非排序列头无状态色变化；不动高度/列宽/排序箭头/排序语义/Access role，无新 API。
- **测试/证据**：`ant/uiux_table_hover_motion_test.go::TestUIUXTableHeaderHoverColorTransition`（760×260；三列 部门/人数/备注 前两可排序）。RoleColumnHeader「部门」bounds {25,25,236.66669,52.4}；采样 (29,29) 初始 #fafafa；MoveTo cell 中心后请求帧首帧 #f8f8f8→#f3f3f3→#f1f1f1→#f0f0f0 停帧；移出 #f2f2f2→#f7f7f7→#f9f9f9→#fafafa 回初始。既有 Table row hover/sorter caret 测试过；全 ant 与 TestControlScreenshots（1556 无变化）过；探针 r69 已删；docs/20 §73。
- **仍保留**：只补可排序表头背景过渡；普通表头无状态变化未加动画；Table filter 下拉 all300ms、expand transform、fixed 阴影、自定义列/行 transition 未做（§58.4）。Steps current、Upload list.js 文本/icon、Menu 几何、Notification 高度、MyGo ghost、ReduceMotion Colors 仍平滑等旧 backlog；整体 goal active。

### Round 66（goal round 66，2026-12-26 11:xx）

- **已实现**：`ant/nav.go::Breadcrumbs` 链接精确只过渡文字色：链接 hover 的 `s.TextColor` 从 link 移到 content Row，link `.Group()` 且 `Hover(Background)` 保留；content Row Style = Align/Justify Center + `s.TextColor(baseColor)` + `s.GroupHover(s.TextColor(s.Palette.Text))` + `ui.Animate{Animation: 200ms EaseCSS, Colors:true}`。baseColor 末项可交互→Palette.Text、否则 TextTertiary（沿用原静态色）。bcItem/菜单箭头移入 content.Children。背景即时（对齐 antd 只 transition color）；无新 API，布局/菜单 OnHover/点击不变。
- **测试/证据**：新增 `ant/uiux_breadcrumb_motion_test.go::TestUIUXBreadcrumbLinkColorTransition`（480×100，Column padding24 Fill；Breadcrumbs 首页/组件 OnClick + 按钮）。tt.Find("首页") rect {24,24,28,18.47754}，link RoleButton bounds {20,24,36,18.47754}，纯背景点(22,26)。初始文字 minSum 420、背景白；MoveTo 文本中心后：文字 333→186→117→90→87 停帧，背景首帧即 #f0f0f0 且全程保持；移出文字159→315→390→417→420，背景首帧回白并保持。现有 BreadcrumbAndTabs、BreadcrumbLastItemInteractive 过；全 ant 与 TestControlScreenshots（1556 无变化）过；探针 r70 已删；docs/20 §74。
- **仍保留**：只补 Breadcrumb 链接文字色过渡；静态色沿用原实现；背景即时（符合 antd）。ReduceMotion Colors 仍平滑；Steps current、Upload list.js 文本/icon、Table expand transform/其余 Table transition、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 67（goal round 67，2026-12-26 12:xx）

- **已实现**：`ant/upload.go` Upload 列表行 `rowAttrs` 追加 `s.TextColor(func() s.Color { f:=store.Get(); Error→s.Palette.Danger; disabled→internal.TextDisabled(t); else s.Palette.Text })`；删除 `ui.Dynamic` 内的 `nameColor` 和三处文件名 `s.TextColor(nameColor)`，让 Done/Uploading/Error 的 name Text 继承持久行文字色，借行已有 300ms `uploadHoverColorMotion Colors` 完成 `transition: all 300ms`（antd upload/style/list.js:37 + error color list.js:82-87）。不改结构/布局/进度/删除/无障碍，无新 API。
- **测试/证据**：新增 `ant/uiux_upload_filename_motion_test.go::TestUIUXUploadFilenameStatusColorTransition`（600×260，Column padding20，Upload a.zip Done）。tt.Find("a.zip") 初始 rect {52,159.87842,492,18.47754}（Error 后变 {52,150.95947,30.65918,18.47754}）；采样初始 rect 的 uploadMinRGBSum：初始 93；Set Error("网络中断") 后请求帧首帧 105→197→298→359→391→406→411 停帧；Set Done 400→307→208→146→112→99→93 回初始。所有 Upload 测试过；全 ant 与 TestControlScreenshots（1556 无变化）过；探针 r71 已删；docs/20 §75。
- **仍保留**：list.js:51 action icon color transition、picture.js:181 图标 color hover 未做；文件图标 Error 色过渡未加（antd 该 icon 无 transition）。ReduceMotion Colors 仍平滑；Steps current、Table expand transform/其余、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 68（goal round 68，2026-12-26 12:xx）

- **已实现**：`ant/media.go` 新增 `imagePreviewMotion = ui.Animation{300ms, internal.EaseCSS}`；Image preview 关闭按钮 + `ui.Animate{Colors:true}`；上一个/下一个切换按钮 + `ui.Animate{Colors:true, Opacity:true}`（hover 背景 + atEnd opacity）；底部 tool Icon 与 Reset 1:1 Text 加 `ui.Animate{Opacity:true}`，对齐 antd image/style/index.js:191-224 singleBtn 与 :306-323 actions-action 的 all 300ms。Layout/labels/切换/缩放/键盘/读屏不变，无新 API。
- **测试/证据**：新增 `ant/uiux_image_preview_motion_test.go::TestUIUXImagePreviewControlTransitions`（480×360，ImageGroup 两图 + 先「放大预览」并等打开动画停稳）。关闭按钮 bounds {436,12,32,32} 采样(452,17) 初始 #858585：hover #838383→#818181→#808080→#7f7f7f 停帧，移出 #828282→#848484→#858585（背景同序列）；下一个按钮 {428,160,40,40} 采样(433,180) 同序列；放大工具 {202.10498,296,32,32} 中心(218,312) 初始 #c7c7c7 → #c9c9c9→#d0d0d0→#d6d6d6→#d9d9d9→#dbdbdb→#dcdcdc 停帧，移出 #d3d3d3→#cdcdcd→#cacaca→#c8c8c8→#c7c7c7。既有 Image 测试过；全 ant 与 TestControlScreenshots（1556 无变化）过；docs/20 §76；探针 r72 已删。
- **仍保留**：只补 preview 控制 background/opacity 路径；preview mask backdrop-filter blur、入场/落场 mask 等未做；缩略图 cover 已有。ReduceMotion Colors/Opacity 仍平滑；Steps current、Upload list.js 操作/文件 icon、Table expand transform/其余、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 69（goal round 69，2026-12-26 12:xx）

- **已实现**：`ant/upload.go` Upload 列表 ForStore 闭包中新增持久 `actionColor := ui.AnimateColorTo(func() s.Color { if store.Get().Status==UploadError { return s.Palette.Danger }; return s.Palette.TextMuted }, uploadHoverColorMotion)`（300ms EaseCSS）；移除 Close Icon 从 `IconColor(TextMuted)` 改为 `.Style(s.TextColor(func() s.Color { return actionColor.Get() }))`。对齐 antd upload/style/list.js:49-51 action icon all 300ms 与 :85-89 error colorError；造型/20px 按钮/Label/点击/disabled 不变，无新 API。
- **测试/证据**：新增 `ant/uiux_upload_action_motion_test.go::TestUIUXUploadActionIconStatusColorTransition`（600×260，Column padding20，Upload a.zip；先 hover 行显示移除按钮并等行背景停稳）。移除按钮 bounds {552,159.11719,20,20}；uploadMinRGBSum 初始 345 → Set Error 首帧 350→387→428→453→464→471→472 停帧；回 Done 432→389→369→351→346→345 停帧。golden：extra-29（缺口控件/上传状态）四主题变化 21–40px（bbox 5–8px 灰→红），删除重生成后全 1556 张 TestControlScreenshots 通过；全 Upload 测试过；探针 r73 已删；docs/20 §77。
- **仍保留**：只补 action icon error 色；picture.js:181 图标 color hover 未做；文件图标 Error 色过渡未加（antd 无 transition 声明）；动作按钮 opacity 仍瞬时（antd 无 transition）。ReduceMotion Colors 仍平滑；Steps current、Table expand transform/其余、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 70（goal round 70，2026-12-26 12:xx）

- **已实现**：`ant/typography.go` 新增 `typographyActionMotion = ui.Animation{300ms, internal.EaseCSS}`，并在 `withCopyAction` 的 `copyBtn` ButtonBase Style 追加 `ui.Animate{Animation: typographyActionMotion, Colors:true}`，对齐 antd 6.7.2 `style/index.js:145-165` operationUnit 的 `all 300ms`（Typography 复制/展开/编辑操作共用；本库只实现复制）。Copy / Check 同经 `copyBtn` 构造；三态色值、Label、点击/剪贴板、3 秒成功计时、尺寸不变，无新 API。
- **测试/证据**：新增 `ant/uiux_typography_action_motion_test.go::TestUIUXTypographyCopyHoverColorTransition`（480×120，Row padding20，Paragraph “订单号 202411260001” + TextCopyable）。RoleButton「复制」bounds {168.66211,23.0005,16,16}；`uploadMinRGBSum` 初始 402（colorLink）→ hover 首帧 417→464→502→524→535→540（colorLinkHover）停帧→移出 525→479→440→418→407→402 回初始停帧。全 Typography/Copy 测试、全 ant、1556 golden（无变化）过；探针 r74 已删；docs/20 §78。
- **仍保留**：只补 operationUnit 复制按钮 hover 颜色 300ms；本库无 Typography 展开/折叠/编辑按钮；复制成功 `ui.Show` 仍节点切换且 Success 三态一致。ReduceMotion Colors 仍平滑；Steps current、Upload list.js 文件图标/picture.js:181 图标 hover、Table expand transform/其余、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 71（goal round 71，2026-12-26 12:xx）

- **已实现**：`ant/feedback.go` Modal 关闭按钮 Style 加 `TextColor(internal.TextTertiary(t))`、`Hover(Background(FillSecondary), TextColor(Palette.Text))`、`Pressed(Background(internal.Fill(t)))`，并挂 200ms EaseCSS `ui.Animate{Colors:true}`；Close Icon 去掉固定 IconColor，继承按钮色。对齐 antd 6.7.2 modal/style/index.js:129-166 的 color/background-color 200ms、colorIcon/colorIconHover、colorBgTextHover/Active。尺寸/位置/圆角/Label/点击关闭不变，无新 API。
- **测试/证据**：新增 `ant/uiux_modal_close_motion_test.go::TestUIUXModalCloseHoverColorTransitions`（640×420，open=true，等入场停稳）。RoleButton「关闭」bounds {536,112,32,32}；背景点 `(b.X+3,cy)`，图标色 uploadMinRGBSum：初始 423/#ffffff → hover 首帧 354/#fcfcfc→192/#f5f5f5→123/#f1f1f1→96/#f0f0f0→93/#f0f0f0 停帧；Pressed bg #ebebeb→#e0e0e0→#dbdbdb→#d9d9d9 停帧；CancelPress #e2e2e2→#ebebeb→#efefef→#f0f0f0；移出 312/#fafafa→390/#fefefe→420/#ffffff→423/#ffffff 回初始停帧。全 Modal/Feedback、ant、1556 golden（无变化）过；探针 r75/r75b 已删；docs/20 §79。
- **仍保留**：只补 Modal 自身关闭按钮 hover/active 颜色与背景 200ms；无 Confirm/Tour 关闭策略/按钮改动（Drawer 已于 Round 72 补齐）；active 图标未单独采样（antd active 只改背景，图标沿 hover）。ReduceMotion Colors 仍平滑；Steps current、Upload list.js 文件图标/picture.js:181 图标 hover、Table expand transform/其余、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 72（goal round 72，2026-12-26 13:xx）

- **已实现**：`ant/drawer.go` Drawer 关闭按钮 Style 加 `TextColor(internal.TextTertiary(t))`、`Hover(Background(FillSecondary), TextColor(Palette.Text))`、`Pressed(Background(internal.Fill(t)))`，并挂 200ms EaseCSS `ui.Animate{Colors:true}`；Close Icon 去掉固定 IconColor，继承按钮色。对齐 antd 6.7.2 drawer/style/index.js:145-183 的 all 200ms、colorIcon/colorIconHover、colorBgTextHover/Active。保留项目口径 36×36（antd 24）/圆角/图标 16px/Label/点击关闭，无新 API。
- **测试/证据**：新增 `ant/uiux_drawer_close_motion_test.go::TestUIUXDrawerCloseHoverColorTransitions`（720×400，open=false→true 等入场停稳）。RoleButton「关闭」bounds {660,9.5,36,36}；背景点 `(b.X+3,cy)`，图标色 uploadMinRGBSum：初始 423/#ffffff → hover 首帧 354/#fcfcfc→192/#f5f5f5→123/#f1f1f1→96/#f0f0f0→93/#f0f0f0 停帧；Pressed bg #ebebeb→#e0e0e0→#dbdbdb→#d9d9d9 停帧；CancelPress #e2e2e2→#ebebeb→#efefef→#f0f0f0；移出 312/#fafafa→390/#fefefe→420/#ffffff→423/#ffffff 回初始停帧。全 Drawer、ant、1556 golden（无变化）过；探针 r76 已删；docs/20 §80。
- **仍保留**：只补 Drawer 关闭按钮 hover/active 颜色与背景 200ms；保留 36×36 项目触控口径（antd 24）；未改 Confirm/Tour 等其它关闭按钮、宽度/布局/关闭策略；active 图标未单独采样。ReduceMotion Colors 仍平滑；Steps current、Upload list.js 文件图标/picture.js:181 图标 hover、Table expand transform/其余、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 73（goal round 73，2026-12-26 13:xx）

- **已实现**：`ant/feedback_more.go` 新增 `anchorTitleMotion = ui.Animation{300ms, internal.EaseCSS}`；在 Anchor 条目循环持久作用域创建 `titleColor := ui.AnimateColorTo(func() style.Color { if it.ID == active.Get() { return style.Palette.Accent }; return style.Palette.Text }, anchorTitleMotion)`，`ui.Dynamic` 内新建 Text 用 `style.TextColor(func() style.Color { return titleColor.Get() })`，删除静态 fg 分支。对齐 antd 6.7.2 anchor/style/index.js:29-42 `.ant-anchor-link-title` all 300ms、colorText→colorPrimary（active）；current/Current 语义、墨水条与几何不变，无新 API。
- **测试/证据**：新增 `ant/uiux_anchor_title_motion_test.go::TestUIUXAnchorTitleColorTransitions`（500×240，Column padding16，a1 概览a2 明细a3 设置）。概览 rect {32,21.76123,28,18.47754}、设置 {32,81.76123,28,18.47754}；uploadMinRGBSum 初始激活 396/未激活 93 → 点击设置首帧 概览364/设置126 → 262/227 → 178/311 → 130/359 → 106/384 → 95/394 → 93/396 停帧；切回概览也经过中间色并精确回 396/93。全 Anchor 测试、ant、1556 golden（无变化）过；探针 r77 已删；docs/20 §81。
- **仍保留**：只补 antd `.ant-anchor-link-title` active 颜色 300ms；本地额外非激活 hover 浅底仍硬切（antd 无此规则）。ReduceMotion Colors 仍平滑；Steps current、Upload list.js 文件图标/picture.js:181 图标 hover、Table expand transform/其余、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 74（goal round 74，2026-12-26 13:xx）

- **已实现**：`ant/input.go` NumberInput 步进按钮 battrs 在 Hover 后加 `s.Pressed(s.Background(internal.FillAlter(t)))`，对齐 antd 6.7.2 input-number/style/index.js:146-166 `all 200ms linear` 与 token.js:12 `handleActiveBg=colorFillAlter`；复用按钮已有 200ms Linear Colors，pressed `#fafafa` ↔ hover `#f5f5f5`。保留发现性简化（常显、hover SurfaceHover+Text、高度 50%→60% 未做）/Disabled/步进语义，无新 API。已更新 §35.4 旧边界。
- **测试/证据**：新增 `ant/uiux_numberinput_pressed_motion_test.go::TestUIUXNumberInputStepPressedBackgroundTransition`（360×180，padding24，NumberInput 值12/Range0–99/AriaLabel数量）。RoleButton「增加数值」bounds {92,25,21,15}；采样 `(b.X+4,b.Y+b.H/2)`。初始 #ffffff → hover #f5f5f5 → Press 首帧 #f6f6f6→#f7f7f7→#f8f8f8→#f9f9f9→#fafafa 停帧 → CancelPress #f9f9f9→#f8f8f8→#f6f6f6→#f5f5f5 停帧；value 一直12。全 NumberInput、ant、1556 golden（无变化）过；探针 r78 已删；docs/20 §82。
- **仍保留**：只补 step active 背景 colorFillAlter；hover 发现性简化（SurfaceHover 背景+Text 而非 colorPrimary）与 hover 高度 50%→60% 几何仍保留；Disabled/exhausted 不变。ReduceMotion Colors 仍平滑；Steps current、Upload list.js 文件图标/picture.js:181 图标 hover、Table expand transform/其余、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 75（goal round 75，2026-12-26 13:xx）

- **已实现**：`internal/motion.go` 新增 `EaseOutCSS=cubicBezier(0,0,0.58,1)`；`ant/table.go` 新增 `tableExpandArrowMotion{300ms,EaseOutCSS}`，在 cfg.expand 的 hasChild 循环后（Dynamic 外）为分支行预建 `expandAngles[i] = ui.AnimateTo(expanded?90:0, motion)`；buildCells 的 toggle 箭头统一 `Icon(Right,...).Style(style.Rotate(func(){return angle.Get()}))`，删除 Down/Right 条件分支。对齐 antd table/style/expand.js:62-87 transform 300ms ease-out；label/展开收起/子行/列宽/缩进不变，无新公开 API。
- **测试/证据**：新增 `ant/uiux_table_expand_arrow_motion_test.go::TestUIUXTableExpandArrowRotation`（600×320，Column padding16 1父2子）。RoleButton「展开行」bounds {17,77.71631,32,32}；按钮内16×16 ink bbox 初始 5×8（高>宽）→ 展开首帧 6×8→6×7→7×7→8×7→8×6 停（宽>高）→ 「收起行」反向 8×7→7×7→6×7→7×7→6×8 回高>宽；子行出现/隐藏、label 语义不变。全 Table 测试、ant、1556 golden（无变化）过；探针 r79 已删；docs/20 §83；更新 §58.4 与旧边界行。
- **仍保留**：只用 Right chevron 旋转90°近似 antd 方框 +/− 双线（未复刻双线/边框几何）；未改行高/列宽/展开子行出现时机；Table filter/fixed 等其余 transition 未迁。ReduceMotion Colors 仍平滑；Steps current、Upload list.js 文件图标/picture.js:181 图标 hover、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 76（goal round 76，2026-12-26 13:xx）

- **已实现**：`ant/steps.go` 新增 `stepMotion`（每 StepItem：`hovered *ui.Signal[bool]` + `bg,border,fg,numFg,title,content,rail,dot *ui.AnimatedColor`），`stepsMotionSet` 在 Steps 顶部 Dynamic 外创建；target 用 `stepsClampCurrent(current.Get(), len(items))` + `stepsStatusOf` 推导状态，hover 条件与色阶沿用旧 GroupHover（`HoverColor(Accent)`/`BgHoverColor`/error 对应 helper）。提取 `stepsIconPalette` 共用 filled/outlined 配色；`stepsIcon`/`stepsTitle`/`stepsSection`/`stepsRail`/inline content 改用持久颜色，删除 `stepsTextHover` 与旧 GroupHover/ui.Animate hover 分支；`stepsClickable` 挂 `OnHover` 写 hovered。颜色用既有 300ms EaseCSS `stepColorMotion`；无新公开 API，静态色/布局不变。
- **测试/证据**：新增 `ant/uiux_steps_current_motion_test.go::TestUIUXStepsCurrentColorTransitions`（720×240，Column padding24 width680，三步 current0→1→0）：title/content minSum 420→408→312→210→147→114→96→93；icon min 258→262→302→345→373→387→394→396，bg `#f5f5f5→#f4f5f5→#f0f5f8→#ebf4fb→#e8f4fd→#e7f4fe→#e6f4ff`，rail `#bfbfbf→#b9bcc1→#88a8d4→#5290e8→#3283f5→#217bfb→#1878fe→#1677ff`；回程精确回初始。另有 `TestUIUXStepsOutlinedCurrentColorTransition` iconMin 573→566→516→458→426→407→398→396。既有 hover 像素序列不变（title 8c8c8c→…→4096ff，icon f5f5f5→…→bae0ff）。全 Steps、ant、1556 golden（无变化）过；探针 r80 已删；docs/20 §84。
- **仍保留**：titleBelow/dot 横向 overlay Draw rail 仍即时（默认横/竖 rail 已补）；dot 8→10 直径/icon transform/inset 几何未补；subtitle 无 current 变色；glyph 数字↔Check↔Close 离散替换；Progress 百分比环未包含。ReduceMotion Colors 仍平滑；Upload list.js 文件图标/picture.js:181 hover、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 77（goal round 77，2026-12-26 14:xx）

- **已实现**：`ant/steps.go::stepsHorizontal` 的 titleBelow/dot overlay.Draw 颜色从构建期 `stepsRailColor(t, stepsRailStatus(items,current,cfg,i))` 改为 `stepMotions[i].rail.Get()`；Draw 后加 `ui.Effect(func(){ for i:=0;i+1<len(items);i++ { stepMotions[i].rail.Get() }; overlay.Repaint() })` 订阅持久 rail AnimatedColor 并每帧重绘。dot 因 cfg.dot 强制 titleBelow=true 走同一路径。补 `item-rail` 300ms EaseCSS 过渡；几何/布局/无新 API。
- **测试/证据**：在 `ant/uiux_steps_current_motion_test.go` 新增 `TestUIUXStepsTitleBelowRailColorTransition`（720×240，padding24 Fill，StepsTitleVertical；StepProcess 图标 {120,24,32,32}，最长 #bfbfbf 段 x=155 len185，采样(247,40)）：初始 #bfbfbf → cur.Set(1) `#b9bcc1→#88a8d4→#5290e8→#3283f5→#217bfb→#1878fe→#1677ff` 停帧 → Set(0) 回中间色并精确回 #bfbfbf。全 Steps/ant、1556 golden（无变化）过；探针 r81 已删；docs/20 §85。
- **仍保留**：只补 titleBelow/dot 横向 overlay rail 颜色；dot 8→10直径/icon transform/inset/ subtitle 静态色/ glyph 离散/Progress环 等 §84.4 边界仍留。ReduceMotion Colors 仍平滑；Upload list.js 文件图标/picture.js:181 hover、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 78（goal round 78，2026-12-26 14:xx）

- **已实现**：`ant/display.go` 新增包级 `tagColorMotion = ui.Animation{200ms, internal.EaseCSS}`，把 Tag 本体（Colors+Opacity）与关闭图标（Colors）的 `ui.Animate{internal.MotionMid()}` 换成 `tagColorMotion`。对齐 antd 6.7.2 tag/style/index.js:32,42-50 `transition: all 200ms` 未写 timing-function（CSS 默认 ease）。颜色/尺寸/GroupHover/Wave/回调不变，无新 API。
- **测试/证据**：新增 `ant/uiux_tag_close_motion_test.go::TestUIUXTagCloseHoverColorCSSEase`（360×120 Row padding24 Tag 可关闭；RoleButton 关闭 bounds {71,26.5,16,16}，最暗像素(76,32)）。旧探针：R 156→86(mid)/70(final), progress .814≈EaseAntdInOut(.64)；改后 156→78/70, progress .907 vs EaseCSS(.64)=.910，300ms 停帧。全 Tag/Display1、ant、1556 golden（无变化）过；探针 r82 已删；docs/20 §86。
- **边界更正（重要）**：antd Steps dot active 8→10 只改 `--icon-size`，icon.js:32 transition-property 不含 width/height 且 CSS 变量未注册；status.js 无 transform/inset 状态改动。dot 直径/geometry 在 antd 也是瞬时，不应新增；§84.4/§85.4 已更正（§86.4）。
- **仍保留**：只改 Tag 两处过渡曲线（Tag 本体无状态色切换，像素验证针对关闭图标 hover）；其余旧 backlog（Upload list.js 文件图标/picture.js:181 hover、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感）不变；整体 goal active。

### Round 79（goal round 79，2026-12-26 14:xx）

- **已实现**：`ant/feedback_more.go` 新增 `tourCloseColorMotion = ui.Animation{200ms, internal.EaseCSS}`；Tour 关闭按钮由 `Button("", ButtonText(), ButtonIcon(Close), Size(Small), …)` 改为赋给 `closeBtn` 后 `.Style(...)` 覆盖：Width/Height=`t.FontSize*bodyLineHeight`（22.001）、TextColor=TextTertiary、Hover Background=FillSecondary + Text=Palette.Text、Pressed Background=Fill、`ui.Animate{Colors:true}` 改用 tourCloseColorMotion。对齐 antd 6.7.2 tour/style/index.js:65-87,197-199（closeBtnSize=fontSize×lineHeight、colorIcon/colorIconHover、colorBgTextHover/Active、color/bg 200ms 默认 CSS ease）；保留 RoleButton/焦点/键盘/点击关闭/Wave，无新 API。
- **测试/证据**：新增 `ant/uiux_tour_close_motion_test.go::TestUIUXTourCloseColorAndGeometry`（800×500，open=false→true 停稳）。关闭 bounds `{732.999,340.998,22.000977,22.001007}`（旧 24×24），初始 minSum 435/白（旧 123）；hover 96ms 背景 #ffffff→#f1f1f1→#f0f0f0、minSum 435→141→117，R progress .933 vs EaseCSS(.64)=.910（±.04；旧 easeInOut 理论 .821），300ms 停帧；Press #ebebeb→#e0e0e0→#dbdbdb→#d9d9d9 停，CancelPress #e2e2e2→#ebebeb→#efefef→#f0f0f0 停。全 Tour/ant 通过；1556 golden 只有 4 张 feedback-12（引导文案 Tour）因 24→22 与初色变化，审过 bbox 后重建并 SHA 一致，再跑全套过；探针 r83 已删；docs/20 §87。旧 Modal/Drawer 边界已注明 Tour 已补。
- **仍保留**：只对齐关闭按钮自身；仍在 header Row 流式布局（非 antd absolute top/right + header width calc），head/卡片高度收 2px（4 张 golden 更新）。不改 Tour 定位/目标镂空/其它按钮。ReduceMotion Colors 仍平滑；Upload list.js 文件图标/picture.js:181 hover、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 80（goal round 80，2026-12-26 14:xx）

- **已实现**：`ant/feedback_more.go::Tour` 对齐 antd 6.7.2 tour/style/index.js:65-79,96-102。算 `closeSize := t.FontSize*bodyLineHeight`（22.000977）；header Row 改 `Width(Fill), Align(Center), MinHeight(closeSize), Padding(0, closeSize, 0, 0)` 并去掉 close 子级与 Gap；close Button 成为 panel 直接子级（head 后、Description 前），Style 加 `Position(Absolute), Top(t.Space(5)), Right(t.Space(5))`，保留 Round79 尺寸/三态/ tourCloseColorMotion、RoleButton/焦点/键盘/点击关闭/Wave，无新 API。MyGo padding-box + panel 1px 边框使距上/右仍 21。
- **测试/证据**：新增 `ant/uiux_tour_close_motion_test.go::TestUIUXTourCloseAbsolutePositionAndHeaderWidth`（short「欢迎」/long 31字，800×500）：panel RoleDialog 520，close 距上/右 21.000；标题宽 448→455.999（=panel.W−42−button.W），长标题 H42.234 换行后标题 Y=close Y 320.765；panel H 仍 156.00201/176.23538。全 Tour/ant 通过；1556 golden 无变化；探针 r84 已删（日志 `.audit/r84-*`）；docs/20 §88。
- **仍保留**：只补 absolute + header calc；未重写 antd inner/header/description/footer padding 结构（本地仍统一 panel padding20）；Tour 定位/目标镂空/其它按钮、Notify 高度等旧 backlog 不变；整体 goal active。

### Round 81（goal round 81，2026-12-26 14:xx）

- **已实现**：`ant/display.go` 新增 `cardHoverMotion = ui.Animation{200ms, internal.EaseCSS}`；CardHoverable 的 `ui.Animate(&ui.Transition{Animation: internal.MotionMid(), Shadow:true, Colors:true})` 换为 cardHoverMotion。对齐 antd 6.7.2 card/style/index.js:253-259（hoverable 的 box-shadow/border-color 200ms 未写 timing-function → CSS ease）；同一时长/阴影目标/布局/语义，无新 API。
- **测试/证据**：新增 `ant/uiux_card_hover_motion_test.go::TestUIUXCardHoverBorderCSSEase`（300×200，Column padding16 Card 悬停查看/CardHoverable）。扫描初始底边框 #f0f0f0 横线中点；Hover→96ms 底边框 `240→254→255` progress .933 vs EaseCSS(.64)=.910（旧 .80），300ms 停帧，终态白。全 Card/ant 通过；1556 golden 无变化；探针 r85 已删；docs/20 §89。
- **仍保留**：只修 CardHoverable 曲线；CardGrid transition、actions/meta hover color 等未动；ReduceMotion Colors/Shadow 仍平滑；其余旧 backlog 不变；整体 goal active。

### Round 82（goal round 82，2026-12-26 15:xx）

- **已实现**：`ant/checkbox.go` 新增 `radioRingColorMotion = ui.Animation{200ms, internal.EaseCSS}`；Radio 外环 dot 的 `ui.Animate{Animation: internal.MotionMid(), Colors:true, Shadow:true}` 换为 `radioRingColorMotion`。对齐 antd 6.7.2 radio/style/index.js:143-158 的 `.ant-radio` 外环 `transition: all 200ms`（默认 CSS ease）；内点 300ms EaseInOutCirc 原样，几何/目标/焦点/Wave/点击不变，无新 API。
- **测试/证据**：新增 `ant/uiux_radio_ring_motion_test.go::TestUIUXRadioRingHoverCSSEase`（360×140，Column padding24，val="b"，RadioGroup 甲/乙/丙）。未选「甲」hover→96ms 在 RoleRadio bounds 内取最大变化像素 `(31,25)`：R `218→43→26`，progress .911 vs `EaseCSS(.64)=.910`（旧 EaseAntdInOut .821），300ms 停帧、终态主色、静止不请求帧。全 Radio/Checkbox、ant、1556 golden（无变化）过；探针 r86 已删；docs/20 §90。
- **仍保留**：只改 Radio 外环曲线；内点/时长/目标色不动；另记 antd 选中 hover border transparent 的静态差仍未改；ReduceMotion Colors 仍平滑；其余旧 backlog 不变；整体 goal active。

### Round 83（goal round 83，2026-12-26 15:xx）

- **已实现**：`ant/segmented.go` 新增 `segmentedItemColorMotion = ui.Animation{200ms, internal.EaseCSS}`；Segmented item base 的 `ui.Animate{Animation: internal.MotionMid(), Colors:true}` 换为它。对齐 antd 6.7.2 segmented/style/index.js:76-107（item color 与 ::after opacity/bg 200ms 未写 timing-function → CSS ease）；thumb transform/width 300ms EaseAntdInOut 未动；尺寸/状态色/选中/焦点/Wave 不变，无新 API。
- **测试/证据**：新增 `ant/uiux_segmented_item_motion_test.go::TestUIUXSegmentedItemPressedCSSEase`（420×180，val=1，Segmented 一/二/三）；hover 停稳后 Press→96ms 背景 R `240→219→217`，progress .913 vs EaseCSS(.64)=.910（旧 EaseAntdInOut .826），300ms 停帧、终态 #d9d9d9。全 Segmented/ant、1556 golden（无变化）过；探针 r87 已删；docs/20 §91。
- **仍保留**：只改 Segmented item Colors 曲线；thumb 300ms EaseInOut/container 等未动；Slider 200/300ms 曲线审查仍待做；其它旧 backlog 不变；整体 goal active。

### Round 84（goal round 84，2026-12-26 15:xx）

- **已实现**：`ant/slider.go` 新增 `sliderStateMotion = ui.Animation{200ms, internal.EaseCSS}`、`sliderDotStateMotion = ui.Animation{300ms, internal.EaseCSS}`；7 处 AnimateTo 全换：单值 Slider 的 hoverP/activeP/dotP 与 RangeSlider 的 hoverP/act0P/act1P/dotP。对齐 antd 6.7.2 slider/style/index.js:49-57,85-133,162-170（rail/track bg 200ms、handle inset/size/box-shadow/outline 200ms、dot border 300ms，均默认 CSS ease）；插值/时长/几何/语义不变，无新 API。
- **测试/证据**：新增 `ant/uiux_slider_state_motion_test.go` 三测：hover track `(201,30)` mid109 progress .900（旧 .825）；handle halo `(213,34)` mid201 R progress .886（旧 .818）；dot `(378,30)` mid224 progress .739 vs EaseCSS(128/300)=.719（旧 .348）。300ms 停帧。全 Slider/RangeSlider、ant、1556 golden（无变化）过；探针 r88 已删；docs/20 §92。
- **仍保留**：只改曲线；RangeSlider 仅既有测试覆盖、未加像素曲线断言；Slider marks text 等旁路未动；其余旧 backlog 不变；整体 goal active。

### Round 85（goal round 85，2026-12-26 15:xx）

- **已实现**：`ant/table.go` 新增 `tableSorterColorMotion = ui.Animation{300ms, internal.EaseCSS}`；两枚 CaretUp/CaretDown 的 ui.Animate 从 internal.MotionSlow() 换成它。对齐 antd 6.7.2 table/style/sorter.js:67-88 `.ant-table-column-sorter` color 300ms 无 easing → CSS 默认 ease；颜色目标/几何/排序/aria/表头背景200ms不变，无新API。
- **测试/证据**：新增 `ant/uiux_table_sorter_motion_test.go::TestUIUXTableSorterColorCSSEase`（760×260，Table 部门/人数/备注，Column padding24）：MoveTo header Center→96ms darkestGray `176→122→103` progress .740 vs EaseCSS(128/300)=.719（旧 .384），300ms 停帧。全 Table/ant、1556 golden（无变化）过；探针 r89 已删；docs/20 §93。
- **仍保留**：只改 sorter caret 颜色曲线；`sorter.js:16` other transition / tableColorMotion etc 与其它旧 backlog 不变；整体 goal active。

### Round 86（goal round 86，2026-12-26 15:xx）

- **已实现**：`ant/tabs.go` 新增 `tabsLineColorMotion = ui.Animation{300ms, internal.EaseCSS}`；`tabsLineTab` 的 Colors `ui.Animate` 从 `internal.MotionSlow()` 换为它，并更正旧 easeInOut 注释。对齐 antd 6.7.2 tabs/style/index.js:544-546 线型 `.ant-tabs-tab-btn { transition: all 300ms }`（未写 timing-function → CSS 默认 ease）；card tabs 显式 easeInOut 两处 MotionSlow 保留，几何/颜色目标/选中/键盘/aria/Wave 不变，无新 API。
- **测试/证据**：新增 `ant/uiux_tabs_line_motion_test.go::TestUIUXTabsLineItemHoverCSSEase`（560×120，val=0，Tabs 概览/明细/设置）：未选「明细」最暗像素 `(92,40)`，Hover 96ms B `31→192→255`，progress .719 vs EaseCSS(.4267)=.719（旧 .330），300ms 停帧。全 Tabs/ant、1556 golden（无变化）过；探针 r90 已删；docs/20 §94。
- **仍保留**：只改线型 Tabs Colors 曲线；卡片/竖向/墨条/其它 transition 未动；Image 遮罩、Sidebar 箭头等剩余 Motion 项待后续核对；旧 backlog 不变；整体 goal active。

### Round 87（goal round 87，2026-12-26 15:xx）

- **已实现**：`ant/media.go` 新增 `imageHoverCoverMotion = ui.Animation{300ms, internal.EaseCSS}`；imageThumb cover 的 `ui.Animate{Opacity:true}` 从 internal.MotionSlow() 换为它。对齐 antd 6.7.2 image/style/index.js:18-33 `.ant-image-cover` opacity 300ms 无 easing → CSS 默认 ease；hover/focus-visible 共用，遮罩/图标/尺寸/点击语义不变，无新API。
- **测试/证据**：新增 `ant/uiux_image_cover_motion_test.go::TestUIUXImageCoverHoverCSSEase`（240×160白bitmap，中心(16,32) R）：旧 255→243→220 progress .343（EaseAntd .329）；新 255→230→220 progress .714 vs EaseCSS(128/300)=.719。全Image/ant、1556 golden（无变化）过；探针 r91 已删；docs/20 §95。
- **仍保留**：只改 Image 缩略图 cover opacity 曲线；preview 层/背板 blur/img transform 等未动；Sidebar arrow 与 SidebarSection Motion root 待后续核对；旧 backlog 不变；整体 goal active。

### Round 88（goal round 88，2026-12-26 15:xx）

- **已实现**：`ant/feedback_more.go::Anchor` 的 inkY AnimateTo 从 `ui.EaseInOut`（MyGo 三次方）改为 `internal.EaseInOutCSS`，注释更正为 antd 6.7.2 anchor/style/index.js:59-64 `.ant-anchor-ink { transition: top 300ms ease-in-out }`（CSS ease-in-out）。只改墨条 top 曲线；几何/标题色/点击/语义不变，无新 API。
- **测试/证据**：新增 `ant/uiux_anchor_ink_motion_test.go::TestUIUXAnchorInkCSSEaseInOut`（500×240，padding16）：点「设置」96ms top `20→43→80`，progress .383 vs EaseInOutCSS(128/300)=.375（旧 .317 / 三次方 .311），300ms 停帧。全 Anchor/ant、1556 golden（无变化）过；探针 r92 已删；docs/20 §96。
- **本轮核对（未改）**：Sidebar arrow antd 伪元素 300ms motionEaseInOut；SidebarSection collapse 200ms easeInOut；Segmented thumb 300ms easeInOut；Upload picture-card 300ms easeInOutCirc；Progress path easeInOutCirc、steps item 默认 ease。均有 antd 依据。
- **仍保留**：只改 Anchor 墨条 top 曲线；其它 MyGo 通用缓动（Carousel `ui.EaseOut` 等）未审计；旧 backlog 不变；整体 goal active。

### Round 89（goal round 89，2026-12-26 15:xx）

- **已实现**：`ant/display.go::BadgeStatus` 的 processing 脉冲 scale/fade 两个 `ui.Keyframes` 从 MyGo 三次方 `ui.EaseInOut` 改为 `internal.EaseInOutCSS`，注释补准 antd badge/style/index.js:188-191 `animationTimingFunction: 'ease-in-out'`。1200ms 循环/0.8→2.4/.5→0/环几何/ReduceMotion 行为不变，无新 API。
- **测试/证据**：新增 `ant/uiux_badge_ring_motion_test.go::TestUIUXBadgeProcessingRingCSSEaseInOut`（240×40，x<21 纯 dot/环区域）: t0/288/384ms `changed/sumDef` = `32/10090→44/10826→60/12336`（旧 cubic `32/10264→52/11568`）；需用三次 96ms Advance 才能与探针帧时点一致。`display-03` 4 张 golden 重生成并通过（light-standard 旧/新只差 12px，x16–21,y50–54）；全 Badge/ant、1556 golden 过；探针 r93 已删；docs/20 §97。
- **仍保留**：只改 processing 圆环 keyframe 曲线；其它 Badge 状态/几何未动；Carousel `ui.EaseOut` 等 MyGo 通用缓动仍未审计；旧 backlog 不变；整体 goal active。

### Round 90（goal round 90，2026-12-26 15:xx）

- **已实现**：`ant/carousel.go` 新增 `carouselSlideMotion = ui.Animation{500ms, internal.EaseCSS}` 并替换 slide（原 250ms ui.EaseOut），依据 antd 所用 @ant-design/react-slick@2.0.0 默认 speed=500/cssEase="ease" 与 getTrackAnimateCSS `transform 500ms ease`；`dotProgress` 的 Ease 从 ui.EaseOut 改 internal.EaseOutCSS（antd carousel/style/index.js:253 animationTimingFunction:'ease-out'）。注释 250→500ms；几何/方向/API/其它过渡不变。
- **测试/证据**：新增 `ant/uiux_carousel_motion_test.go::TestUIUXCarouselSlide500msCSSEase`（600×300）：Click 后 t16→EaseCSS(.032)，Advance96 t128 X610.99 progress .422=EaseCSS(.256)（旧 .884），+48 t192 .659=EaseCSS(.384)，累计 ~512ms 停帧（旧 ~320）；`TestUIUXCarouselDotProgressCSSEaseOut`（autoplay2s）t128/548ms width16.234/17.600（旧 16.406/18.521）。全 Carousel/ant、1556 golden（无变化）过；探针 r94 已删；docs/20 §98。
- **时计注意**：Tester Click 结束在 t=16ms，Advance(d) 末尾还会 Frame(+16ms)；所以 Advance96 后 t=128ms。
- **仍保留**：只对齐 slide 500ms/EaseCSS 与 dotProgress EaseOutCSS；仍是当前页滑入近似（非整条 track 双页同移）与 dot 宽度 16→24 近似；未新增 speed/cssEase API；旧 backlog 不变；整体 goal active。

### Round 91（goal round 91，2026-12-26 16:xx）

- **已实现**：`ant/pagination.go` 新增 `paginationJumpMotion = ui.Animation{200ms, internal.EaseCSS}`；`pagerEllipsis` 的 `ui.Dynamic` 硬切改为常驻双层（••• Box + 双箭头 Row，absolute inset0 居中）用 hover 信号驱动 Opacity 1↔0；PassThrough 保持点击，AccessHidden 只暴露当前层；disabled 仍只显示省略号。对齐 antd pagination/style/index.js:264-301 的 `item-link-icon`/`item-ellipsis` 均 `transition: all 200ms` 默认 ease；几何/点击/label/API 不变。
- **测试/证据**：新增 `ant/uiux_pagination_jump_motion_test.go::TestUIUXPaginationEllipsisHoverCrossfade`（800×120，Pagination(1,42)）：按钮 rect `{240,0,32,32}`，accent 蓝墨量 `base310 → MoveTo 仍310（旧硬切3028）→ Frame400 → Advance96 后2874 → 终态3028 停帧`，移出 Advance240 淡回310。既有 `TestPaginationEllipsisHoverAndJump` 的 `!tt.HasText("•••")` 改为 hover200ms 后 accent 像素≥20（文本层现在常驻 opacity0），后续点击跳5页断言不变。全 Pagination/ant、1556 golden（无变化）过；探针 r95 已删；docs/20 §99。
- **核实无缺口**：Upload list.js icon hover 不改色且 action opacity 无 transition；picture.js:181 icon hover 同色；ant-mobile v5.43 Calendar CSS/JS 无月份切换过渡；本地无 Menu/TableFilter API。未改。
- **仍保留**：只改省略号 hover 交叉过渡；其它过渡/旧 backlog 不变；整体 goal active。

### Round 92（goal round 92，2026-12-26 16:xx）

- **已实现**：`ant/nav.go` 新增 `dropdownMenuMotion = ui.Animation{200ms, internal.EaseCSS}`；`dropdownMenu` 菜单项（Dropdown / BreadcrumbItem.Menu / Transfer 表头共用）的 `ui.Animate{Colors:true}` 从 300ms `menuColorMotion` 换成它，并更正注释。依据 antd 6.7.2 dropdown/dropdown.js:191-192 经 OverrideProvider 把 prefixCls 换为 `ant-dropdown-menu`，生效 dropdown/style/index.js:201-214 `transition: all 200ms` 默认 ease；Sidebar 的 antd Menu 仍 300ms，颜色目标/几何/API 不变。
- **测试/证据**：更新 `ant/uiux_menu_motion_test.go::TestUIUXDropdownMenuColorMotion`：96ms want `EaseCSS(96/200=.48)=.782`，改 12→6 帧循环使 192ms 仍 Animating、208ms 停（普通/危险 hover/危险 pressed）。实测 96ms R `.800`、G `.781`、按下 G `.783`（旧 300ms 为 `.600/.551/.565`）。全 Menu/Dropdown/ant、1556 golden（无变化）过；无临时探针，日志 `.audit/r96-*`；docs/20 §100。
- **仍保留**：只改 Dropdown 共享菜单项的 200ms Colors；Sidebar `menuColorMotion` 300ms 与其它过渡/旧 backlog 不变；整体 goal active。

### Round 93（goal round 93，2026-12-26 16:xx）

- **已实现**：`ant/checkbox.go` 的 Radio 选中分支 `s.Hover`/`s.GroupHover` 的 BorderColor 从 `HoverColor(t,t.Accent)` 改为 `s.Transparent`（背景仍 hover），对齐 antd 6.7.2 radio/style/index.js:188-193 选中 hover `backgroundColor: colorPrimaryHover` + `borderColor: transparent`；补注释。未选中 hover/禁用/内点 300ms EaseInOutCirc/外环 200ms/焦点/Wave/几何/API 不变。
- **测试/证据**：新增 `ant/uiux_radio_checked_hover_test.go::TestUIUXRadioCheckedHoverTransparentBorder`（360×140，val=b，Radio 甲乙丙）：AccessByRole 乙 bounds `{70,24,38,18.47754}`；Hover 后稳定 16px 面内 edge=`(67,152,255)`、fill=`(64,150,255)`，旧 edge=(64,150,255)==fill（差异仅 1px 抗锯齿 R64→67）；断言 edge.R>fill.R。既有 Radio 测试（外环 96ms .911 vs .910 等）全过；全 Radio/ant、1556 golden（无变化）过；探针 r97 已删；docs/20 §101。
- **仍保留**：只改选中 Radio hover border 目标（视觉差极微）；其它 Radio 过渡/旧 backlog 不变；整体 goal active。

### Round 94（goal round 94，2026-12-26 17:xx）

- **已实现**：`ant/select.go` 新增 `selectClearColorMotion = ui.Animation{200ms, internal.EaseCSS}`；Select core 的清除按钮 Style 追加 `ui.Animate{Colors:true}`，并更正注释（antd select/style/index.js:48-82 `.ant-select-clear` color/opacity 200ms ease，hover/focus-visible→colorIcon，无 active）。只改颜色过渡；`ui.Show` 显隐/opacity、点击清空/OnChange、几何/label/disabled/其它样式不变。
- **测试/证据**：新增 `ant/uiux_select_clear_motion_test.go::TestUIUXSelectClearHoverColorCSSEase`（320×120，Select 北京+AllowClear，`tt.Find("清空选择")` rect `{292,8,16,16}`）：`minSum` base609 → Hover603 → Advance96 mid498 → Advance104 final486（停帧），progress `.902` vs `EaseCSS(.64)=.910`（旧 Hover 立即 486 硬切）；移出淡回基线。全 Select/ant、1556 golden（无变化）过；探针 r99 已删；docs/20 §102。
- **仍保留**：只补 Select core clear 的 hover Colors 200ms；`opacity` 显隐未做；SelectMulti/Search/Cascader/TreeSelect clear 未统一；旧 backlog 不变；整体 goal active。

### Round 95（goal round 95，2026-12-26 17:xx）

- **已实现**：`ant/select_multi.go` 的主清除按钮 Style 增加 `s.TextColor(internal.TextQuaternary(t))`、`s.Hover(s.TextColor(internal.TextTertiary(t)))` 与 `ui.Animate(&ui.Transition{Animation: selectClearColorMotion, Colors: true})`（复用 §102 的 200ms `EaseCSS` motion）；子 Close 图标去掉常量 `IconColor`，改为继承父按钮的 TextColor。Aligned antd `.ant-select-clear` 对 mode="multiple" 同样适用。标签内小 ×、`ui.Show` 显隐、点击清空、尺寸/圆角/label/disabled/API 不变。
- **测试/证据**：新增 `ant/uiux_select_multi_clear_motion_test.go::TestUIUXSelectMultiClearHoverColorCSSEase`（360×140，`tags=[]string{"北京"}` + AllowClear，rect `{335,8,16,16}`）：`minSum` base609 → Hover603 → Advance96 mid498 → Advance104 final486 停帧，progress `.902` vs `EaseCSS(.64)=.910`（旧实现恒 609、FrameRequested=false）；移出淡回基线。Select 全族/全 ant、1556 golden（无变化）过；探针 r100 已删；docs/20 §103。
- **仍保留**：只补 SelectMulti 主清除按钮的 hover Colors 200ms；`opacity` 显隐未做；SelectSearch/Cascader/TreeSelect clear 未统一，标签内小 × 未改；旧 backlog 不变；整体 goal active。

### Round 96（goal round 96，2026-12-26 17:xx）

- **已实现**：`ant/trigger.go::triggerBox`（Cascader/TreeSelect 共用）的清除按钮移除 `Hover(s.Background(t.SurfaceHover))`，改为 `TextColor(internal.TextQuaternary(t))`、`Hover(TextColor(internal.TextTertiary(t)))` 与复用 §102 的 `selectClearColorMotion`（200ms `EaseCSS`）Colors 过渡；子 Close 图标去掉常量 `IconColor(t.TextMuted)` 改为继承父按钮 TextColor。依据 antd cascader/index.js:25,168 与 tree-select/index.js:23,125 都调用 useSelectStyle，共享 .ant-select-clear。几何/label/显隐/点击/API 不变。
- **测试/证据**：新增 `ant/uiux_trigger_clear_motion_test.go::TestUIUXCascaderTreeSelectClearHoverColorCSSEase`（360×160，双子测，rect `{192,28,16,16}`）：旧 `minSum` 360 → hover 灰底 345 → 无帧请求；新 base609 → Hover603 → Advance96 mid498 → final486 停帧，progress `.902` vs `EaseCSS(.64)=.910`，移出淡回基线。全 ant、1556 golden（无变化）过；探针 r101 已删；docs/20 §104。
- **仍保留**：只补 triggerBox clear 的 hover Colors 200ms；`opacity` 显隐未做；SelectSearch 的输入类 clearControl 清除按钮已由 Round 97 §105 对齐 Select 线形 clear；标签内小 × / 旧 backlog 不变；整体 goal active。

### Round 97（goal round 97，2026-12-26 17:xx）

- **已实现**：`ant/select_search.go` 的 overlay 清除按钮替换 `clearControl` 为自绘 `ui.ButtonBase`（16×16，Radius Space(2)）：`TextColor(internal.TextQuaternary(t))`、`Hover(TextColor(internal.TextTertiary(t)))`、复用 §102 的 `selectClearColorMotion`（200ms `EaseCSS`）Colors 过渡，子 `Icon(Close, IconSizeDIP(t.Space(2.5)))` 继承父色；保留 Label `loc().Clear` 与原点击清空/OnChange。依据 antd Select showSearch 仍走 `.ant-select-clear`；只改视觉与过渡，输入/弹层/箭头/布局/API 不变。
- **测试/证据**：新增 `ant/uiux_select_search_clear_motion_test.go::TestUIUXSelectSearchClearHoverColorCSSEase`（360×160，rect `{317,28,16,16}`）：旧探针 dark=120 实心圆、minSum 573→567→462→423→420（300ms）；新 dark=12、base609→603→498→486 停帧，progress `.902` vs `.910`，移出淡回基线。SelectSearch/AllowClear/Select 全族、全 ant、1556 golden（无变化）过；探针 r102 已删；docs/20 §105。
- **仍保留**：只改 SelectSearch clear 视觉/过渡；保留 `Clear` 朗读名；`opacity` 显隐未做；SelectMulti 标签内小 × / 旧 backlog 不变；整体 goal active。

### Round 98（goal round 98，2026-12-26 17:xx）

- **已实现**：`ant/combobox.go::comboboxCore`（Combobox/Autocomplete 共用）的 AllowClear 分支把 `clearControl` 换成自绘 `ui.ButtonBase`（16×16，Radius Space(2)）：`TextColor(internal.TextQuaternary(t))`、`Hover(TextColor(internal.TextTertiary(t)))`、复用 §102 的 `selectClearColorMotion`（200ms `EaseCSS`）Colors 过渡，子 `Icon(Close, IconSizeDIP(t.Space(2.5)))` 继承；保留 Label `loc().Clear` 与原清空逻辑（selected/committed/notified/dirty 重置、OnChange）。依据 antd AutoComplete 由 Select 渲染（auto-complete/AutoComplete.js:9,101,152-159），走 `.ant-select-clear`。输入/弹层/布局/API 不变。
- **测试/证据**：新增 `ant/uiux_combobox_clear_motion_test.go::TestUIUXComboboxAutocompleteClearHoverColorCSSEase`（360×160，双子测，rect `{312,28,16,16}`）：旧 dark=120、minSum 573→Hover567→96ms462→200ms423（仍动）→304ms420；新 dark=12、base609→603→498→486 停帧，progress `.902` vs `.910`，移出淡回基线。Combobox/Autocomplete/AllowClear/全 ant 通过；探针 r103 已删；docs/20 §106。Golden 更新 4 张 `samples/testdata/golden/controls/select-32-*`（ComboboxCustomDemo）：RGB diff 仅标准 (438,26)-(450,38) 124px / 紧凑 (449,20)-(458,29) 69px，6× 裁剪确认旧灰圆白叉→新透明底线形 ×；删除验证后重生成、二次重跑通过。
- **仍保留**：只改 comboboxCore clear 视觉/过渡；保留 `Clear` 朗读名；`opacity` 显隐未做；SelectMulti 标签内小 × / 旧 backlog 不变；整体 goal active。

### Round 99（goal round 99，2026-12-26 17:xx）

- **已实现**：`ant/select.go` 新增 `selectTriggerMotion`（300ms `EaseCSS`，对齐 select-input.js:104 `.ant-select { transition: all 300ms }`）；Select core 触发器的 `ui.Animate` 改用它 + Colors/Shadow，并按 `select/style/token.js:59-61` 拆开 `focusCol=inputStatusBaseWith`（colorPrimary）与 `hoverBorder=inputStatusColorWith`（colorPrimaryHover）。`select_multi.go` 新增 `focus` signal + `trigger.OnFocus`、加 300ms 动画与 focused/open 的 primary 描边 + `Shadow(Spread:2, focusCol.Alpha(.1))`；hover 用 primaryHover。`trigger.go` 基础 Style 加 300ms，focus/hover 拆 `focusCol/hoverCol`。`select_search.go`、`combobox.go` 在 `inputFrame` 后覆盖 frame 的 Animate 为 `selectTriggerMotion`（不影响其它 inputFrame 的 200ms）。无新 API。
- **测试/证据**：新增 `ant/uiux_select_trigger_motion_test.go`（第 76 行 hover、第 150 行 focus），7 控件表驱动：hover 7× 全是 `217→211,215,218→96ms 107,169,244→200ms 67,151,254→304ms 64,150,255` 停帧，progress `.719` vs `.719`；focus 全是 `217→210,213,218→77,147,244→26,121,254→22,119,255`（primary）停帧，progress `.718`，光环 `238,245,255→231,241,255`。同步 5 个 clear 测试：clear 200ms 终态后同一 hover 父框 300ms 仍请求帧，补 Advance104 停帧、移出 320ms。Golden 28 张聚焦示例（select-06/07/33/39/41、extra-02/04 ×4）：RGB diff 只在触发器边框/光环（内缩 4px 后仅四角 4 点），验证后删除重生成、二次重跑通过；全 ant/golden 全量通过；探针 r104 已删；docs/20 §107。
- **仍保留**：只改 7 个 Select 家族触发器外框 300ms、focus/hover 目标与 SelectMulti 焦点态；选项/clear 过渡、几何/文案/点击/键盘/弹层/API 不变；其它输入 `inputFrame` 200ms 不受影响；标签小 ×、`opacity` 与旧 backlog 不变；整体 goal active。

### Round 100（goal round 100，2026-12-26 18:xx）

- **已实现**：antd `.ant-select-suffix` 恒 `colorTextQuaternary`（select-input.js:159-164，无 hover/focus 变深）。`ant/select.go` Dynamic focus/hover 的箭头继承色从 TextTertiary 改 TextQuaternary；`ant/select_search.go` frame 启用分支去掉 `Hover(TextColor(Tertiary))` 仅留 TextColor(Quaternary)；`ant/trigger.go` 启用 arrowColor 从 t.TextMuted 改 `internal.TextQuaternary(t)`（disabled 仍 TextDisabled）。Select core value/placeholder 各自颜色不变；SelectMulti 已正确恒 Quaternary 未改；Combobox/Autocomplete 没有箭头（与 AutoComplete 默认一致）。
- **测试/证据**：新增 `ant/uiux_select_arrow_target_test.go::TestUIUXSelectArrowColorNoHoverOrFocusChange`（第 17 行，复用 7 控件表跳过无箭头两项；箭头扫描区 bx+bw-30,by+6,24,bh-12）：旧探针 Select 597→hover/focus 462、SelectSearch 597→hover 462、Cascader/TreeSelect 初始/hover/focus 327、SelectMulti 597 恒；新 5 个有箭头控件初始/hover/focus 全 597（350ms 均停帧）。全 ant 通过。Golden 28 张（select-06/33/41、extra-02/04/46/47 ×4）：RGB diff 只在右侧箭头字形（select-06 standard bbox (441,29)-(451,35)26px、compact 20px；extra-46/47 三档尺寸 87/60px）；验证白名单后删除重生成，二次重跑通过；探针 r105 已删；docs/20 §108。
- **仍保留**：只改启用态箭头静态色（Quaternary）；不改几何/间距、disabled/clear/text/popup、300ms 外框/200ms clear 过渡；标签小 ×、`opacity` 与旧 backlog 不变；整体 goal active。

### Round 101（goal round 101，2026-12-26 18:xx）

- **已实现**：`ant/feedback_more.go` Notification 段新增 `notificationCloseColorMotion`（200ms `EaseCSS`）；关闭 ButtonBase 的 `Hover` 背景从 `t.SurfaceHover` 改 `internal.FillSecondary(t)`，新增 `Pressed(TextColor(Palette.Text), Background(internal.Fill(t)))`，随后挂 `ui.Animate{Colors:true}`。依据 antd notification/style/notification.js:178-200：color/background 200ms 默认 ease，hover colorIconHover+colorBgTextHover（alias FillSecondary），active colorBgTextActive（Fill）。几何22×22、默认 TextTertiary、hover Text、label/点击关闭/其它 Notification 行为不变；无新 API。
- **测试/证据**：新增 `ant/uiux_notification_close_motion_test.go::TestUIUXNotificationCloseColorMotion`（第 21 行；open=true 持久 NotificationDuration(0)+Description，等入场停稳；RoleButton 关闭 bounds `{830,44,22,22}`）：旧探针 bg ffffff/min435 → hover 立即 f5f5f5/min117、FrameRequested=false → Press 仍 f5f5f5；新 hover 96ms bg f1f1f1/min141 → 300ms f0f0f0/min117 停，红通道 progress `.933` vs EaseCSS(.64)=.910；Press 经中间色→d9d9d9 停，CancelPress 经中间色→f0f0f0 停。全 ant、1556 golden（无静态变化）通过；探针 r106 已删；docs/20 §109。
- **仍保留**：只改 Notification 关闭按钮 hover 背景/active 背景与 200ms Colors；不改几何/初始色/hover 文字/点击关闭、Notification stack/hover 暂停/timer/progress/入场动画/列表容器 600ms+200ms 高度 backlog；整体 goal active。

### Round 102（goal round 102，2026-12-26 18:xx）

- **已实现**：`ant/select_multi.go` 的标签小 ×（每个 selected chip 的移除按钮）：删除 `Hover(Background(Palette.Text.Alpha(.08)))`，加 `TextColor(internal.TextTertiary(t))`、`Hover(TextColor(Palette.Text))`，子 `Icon(Close, IconSizeDIP(t.Space(2)))` 去常量 IconColor 继承父色；未加 ui.Animate（antd select-input-multiple.js:88-104 的 remove 无 transition）。依据 antd `.selection-item-remove` 初始 colorIcon/TextTertiary、hover colorIconHover/Palette.Text、无背景。14×14 命中框/圆角/Label/点击/disabled guard 不变。
- **测试/证据**：新增 `ant/uiux_select_multi_tag_remove_test.go::TestUIUXSelectMultiTagRemoveColorTargets`（第 22 行；420×140 Column padding24/Width360，tags 北京/上海；`tt.Find("移除 北京")` rect `{73,33,14,14}`）：旧探针 bg f0f0f0/min594 → MoveTo 立即 bg #dfdfdf/min552、图标未变；新初始 min492、hover 立即 bg 仍 f0f0f0/min276（Palette.Text）、350ms 仍 276（无颜色 transition，父 trigger 300ms 停帧），移出回 492/f0f0f0。全 ant 通过；探针 r107 已删；docs/20 §110。Golden 16 张（select-07/22/34/37 ×4 主题）：RGB diff 只在标签小 ×（compact 单 × 16、standard 28；双标签 32/56；三档尺寸 96/168=3×），验证白名单后删除重生成、二次重跑通过。
- **仍保留**：只改标签 remove 图标初始/hover 色与去灰底；不改 14×14 几何/圆角/Label/点击/disabled guard，不加 remove 过渡；SelectMulti 主 clear 200ms、`opacity` 显隐、Notification 容器高度与旧 backlog 不变；整体 goal active。

### Round 103（goal round 103，2026-12-26 19:xx）

- **目标/缺口**：antd 6.7.2 `select/style/index.js:48-88` 的 `.ant-select-clear` 有 color/opacity 200ms ease 且基础 opacity 0，`:hover,:focus-within` 与 `hoverShowClearStyle` 令 clear opacity1、`.ant-select-suffix:not(:last-child)` opacity0；`select-input.js:159-165` 的 suffix 也有 opacity/color 200ms ease。**但 antd 由 hover/focus 门控，值清空时 rc-select 直接卸载 clear（无值切换淡出）**。本库 v2 沿用有值即显，仍 `ui.Show(clear, arrow)` 硬切。旧探针 Select：clear settled rect `{292,8,16,16}` min609；清空首帧立即 arrow min597、`FrameRequested=false`；重选立即 clear min609 无帧。
- **实现**：`ant/select.go` 新增 `selectClearVisibilityTransition()`（`selectClearColorMotion` 200ms `EaseCSS`，Colors+Opacity）；Select core arrow/clear、SelectMulti arrow/clear、SelectSearch arrow/clear、Combobox·Autocomplete clear、triggerBox（Cascader/TreeSelect）clear/arrow 挂 Enter/Exit `Opacity(0)`，作为 v2 有值即显取舍下对 antd 时长/ease 的**适配扩展（不是 hover 门控原样复刻）**。依赖 MyGo `ui.Show` 退场 ghost/Enter，无需常驻双层；朗读名、点击/OnChange、几何、静态色目标、disabled guard 不变；arrow Colors 同步补 suffix color 200ms；修正 triggerBox 过期 godoc。
- **验证**：新测试 `ant/uiux_select_clear_visibility_motion_test.go::TestUIUXSelectFamilyClearVisibilityOpacityMotion`（七入口/五路径参数化）：Select/SelectMulti/Cascader/TreeSelect exit 609/600/597、enter 600/612/609（arrow 终态 597）；SelectSearch exit 615/609/597、enter 606/618/609；Combobox/Autocomplete 无 arrow 终态白 765，exit 618/750/765、enter 756/624/609，96ms opacity 进度 .904 对 `EaseCSS(.64)=.910`。首帧/96ms 请求帧，200ms 停帧，即时/中间不相等终态，rect 重现不变。全 ant 与 1556 golden（无变化）通过；探针 r108 已删；docs/20 §111。
- **仍保留**：只改 Select 家族 clear/arrow opacity 值驱动显隐与 arrow color 200ms；不改静态色目标、几何/朗读名/点击/过滤/弹层/disabled guard、输入类 clearControl；未复刻 antd hover/focus 门控、suffix pointer-events none、clear 值清即卸载；Notification 容器高度等旧 backlog 不变；整体 goal active。

### Round 104（goal round 104，2026-12-26 19:xx）

- **目标/缺口**：antd-mobile 5.43.0 `es/components/button/button.js:26` 的 `disabled = props.disabled || loading` + `:54` loading 也加 `adm-button-disabled`，`button.css:85-87` opacity .4。本库 `ant-mobile/button.go` 的 `guard := cfg.disabled || cfg.loading` 用于 Disabled/点击拦截，但 `s.Opacity(0.4)` 仅 `if cfg.disabled`，`DimDisabled(false)` 又关掉自动淡化 → loading 主色实底不透明。旧探针（390×260）普通/加载/禁用 primary 采样：普通 22,119,255；loading 也 22,119,255（Access Disabled=true、click=0）；disabled 162,201,255。
- **实现**：`ant-mobile/button.go:186` 改 `if cfg.disabled || cfg.loading` 追加 `s.Opacity(0.4)`（复用 150ms `EaseCSS` opacity 过渡）；godoc 注明 loading 同样 40%。`el.Disabled(guard).DimDisabled(false)`、点击 guard、loader 0.6、loadingText/ButtonContent、布局/配色/几何/API 不变。
- **验证**：新增 `ant-mobile/uiux_button_loading_opacity_test.go:19::TestUIUXButtonLoadingOpacity`：loading==disabled `162,201,255`、普通 `22,119,255` 不变、差量≥50、loading Access Disabled 且点击不回调；旧实现 loading==普通会失败。全 `ant-mobile`（含 TestMobileScreenshots 8×2）通过，16 张 mobile golden 无 loading 示例、无变化；`samples/mobile::BtnLoadDisable` 示例随上游变 40%（不在固定 golden）；探针 r110 已删。docs/20 §112、docs/16 §12.21。
- **仍保留**：只改 ant-mobile Button loading 整体 40% opacity；不改点击语义、内容替换、配色/几何/API、disabled 或其它控件；ant-mobile Picker/Toast backlog 与桌面 Notification 高度等不变；整体 goal active。

### Round 105（goal round 105，2026-12-26 19:xx）

- **目标/缺口**：antd 6.7.2 `checkbox/style/index.js:121-124,142-145` 选中项 hover（wrapper 与自身 :hover）为 background colorPrimaryHover + borderColor transparent；本库 `ant/checkbox.go::checkboxFace` 选中分支 Hover/GroupHover 旧都设 `BorderColor(hover)`。旧探针 360×140 预勾选「同意协议」：初始填充 22,119,255；hover 后填充 64,150,255，顶边 `(26,25)`=82,160,255；直边中心新旧都等于填充，不能判回归。
- **实现**：`ant/checkbox.go:152-153` 两处 `s.BorderColor(hover)` → `s.BorderColor(s.Transparent)`，背景仍 HoverColor，1px BorderWidth 不变；未选中/mixed、disabled、300ms Colors、Wave/焦点/几何/API 不变。共享 checkboxFace 覆盖 Checkbox / CheckboxGroup 子项 / 全选主框。
- **验证**：新增 `ant/uiux_checkbox_checked_hover_border_test.go:21::TestUIUXCheckboxCheckedHoverTransparentBorder`：GroupHover hover 标签 + 直接 Hover 方块均需填充 64,150,255、顶边 `(26,25)` 新 123,182,255（旧 82,160,255）、R≥100 且 border.R−fill.R≥40（旧 18 会失败）；初始/移出回 22,119,255。新旧 PNG：仅 bbox `(24,25)-(40,41)` 28 个外缘像素、初始 0 差异。全 ant、1556 golden 无变化通过；探针 r111 已删；docs/20 §113。
- **仍保留**：只改 Checkbox 选中 hover border transparent；未选中/mixed hover、背景、勾选动画、disabled/焦点/Wave/几何/文字/API 不变；直边中心像素相同，视觉差只在 1px 外缘抗锯齿 28 像素。独立视觉复选框 Table `tableCheckboxFace`、Transfer `transferSelectAllBox`/`transferCheckbox` 的 checked hover 与 300ms Colors 已由 Round 106 §114 补齐；其余旧 backlog 不变；整体 goal active。

### Round 106（goal round 106，2026-12-26 20:xx）

- **目标/缺口**：Table 的 `tableCheckboxFace`、Transfer 的 `transferSelectAllBox` / `transferCheckbox` 是独立视觉复选框；antd Checkbox `checkbox/style/index.js:66,121-124,142-145` 的 checked hover 应为 bg colorPrimaryHover + border transparent，方块 Colors 300ms。旧：Table checked hover 只 Background(Accent)、无 GroupHover；Transfer 全选 hover border 仍 HoverColor；Transfer 行框 checked 无 hover；三处均无 300ms Colors。旧探针：Table 全选 22/44→仍22/44，行22/37→22/37；Transfer 全选 64/82（border 错），行框 22/37→22/37。
- **实现**：`ant/table.go:978` 挂 300ms EaseCSS Colors；`:998-999` checked Hover/GroupHover 改 `Background(HoverColor)+BorderColor(Transparent)`。`ant/transfer.go:544` 全选挂 `transferItemColorMotion` 300ms，`:554` checked Hover border→Transparent；`transferCheckbox :626` 挂同行 transition，`:639-640` 补 checked Hover/GroupHover。未选中/mixed/disabled/行背景/几何/API 不变。
- **验证**：新增 `ant/uiux_table_transfer_checkbox_hover_test.go:57::TestUIUXTableTransferCheckboxCheckedHover` 四路径（Table 全选/行、Transfer 全选/行），wrapper-only GroupHover + face Hover 都覆盖；初始 fill22,119,255；hover fill64,150,255，border R 121/102/123/102（R≥90、差≥25）；96ms fill R52 progress .714 对 EaseCSS(128/300)=.719，首帧/96ms 请求帧、300ms 停帧、移出回初始。全 ant、1556 golden 无变化通过；探针 r112 已删；docs/20 §114。
- **仍保留**：只补三处独立视觉复选框 checked hover 与 300ms Colors；不改未选中/mixed/disabled、勾图标动画、行/列表项 motion、尺寸/点击语义/API；其余旧 backlog 不变；整体 goal active。

### Round 107（goal round 107，2026-12-26 20:xx）

- **目标/缺口**：antd InputNumber action 基础 colorIcon/TextTertiary、hover 只改 colorPrimary、disabled colorTextDisabled，200ms linear；本库 `ant/input.go` 旧 TextMuted 初始/disabled + hover SurfaceHover 灰底+Text。旧探针 360×180：初始 arrow 最暗142、bg白；hover bg f5、最暗98、minSum294；press fafafa；新初始177/白底，hover 96,162,255/白底，移出回177，耗尽 disabled 211 灰。
- **实现**：`ant/input.go:1038-1044` 初始 TextTertiary、hover 改 `s.Palette.Accent` 并删除 SurfaceHover 背景、disabled TextDisabled；沿用 200ms Linear Colors + Pressed(FillAlter)。**未做** hover 高度50%→60% 与 actions 宽度/opacity 展开（§82.4 边界仍保留；hover 高度已由 Round108 §116 补齐，actions 展开仍保留）；几何/步骤/键盘/API 不变。
- **验证**：改写 `uiux_input_focus_motion_test.go:285`（arrow 最暗像素 R 177→125→96，progress .642/.640；hover 白底+蓝；停帧/值不变）与 `uiux_numberinput_pressed_motion_test.go:21`（初始177、hover白底、press fafafa、cancel ffffff、移出177、耗尽211、值不变）；golden 16 张 input-03/11/27/45×4 只变箭头列（compact34、standard32、input-45 68/64）已重生成二次通过；全 ant/1556 golden 通过；探针 r113 已删；docs/20 §115。（Round108 加入高度后线性/按压测试已改写以适配移动 icon，见 §116.3。）
- **仍保留**：只改 initial/hover/disabled 配色目标；常显、hover 高度几何、actions 展开、键盘/点击/API 不变；其它旧 backlog 不变；整体 goal active。（Round108 已补齐 hover 高度几何；常显与 actions 展开仍保留。）

### Round 108（goal round 108，2026-12-26 20:xx）

- **目标/缺口**：antd `input-number/style/index.js:146-166` 的 action 自带 200ms linear transition；`:201-208` input-mode 常态 height50、hover 非 disabled 60%；`.actions` 为 flex 列、两项 `flex:auto`、overflow hidden。Edge159 实测 100px 容器 hover 上项 **54.5469/45.4531**（60/110 与 50/110），不是 60/40；MyGo 仅用 `s.Hover(Height)` 时先声明上项 18/12、hover 下项不增高，故改为两侧 hover 信号等效。
- **实现**：`ant/input.go:1015` Overflow Clip；`:1018,1035,1094` 两 hover 信号，`:1031-1034` `otherExhausted`；`:1044-1057` 动态 Height 以 50/60 basis 比例分配（basis 起始 50，仅非耗尽 hover 升 60，`contentH*self/(self+other)`）：无有效 hover 15/15、单侧 16.36/13.64 对称、双方 15/15；耗尽项仍 50 参与 shrink（v=99 下项 hover 上13.636/下16.363，v0 对称；复核发现 early `exhausted→half` 错给15/16.363 和31.364，已改）。`:1079-1083` 既有 200ms Linear 加 `Height:true`；`:1070` Hover 仍只转文字主色。无新 API/宽度/常显/边框/步骤/键盘变更。
- **验证**：新增 `ant/uiux_numberinput_height_motion_test.go:20::TestUIUXNumberInputStepHoverHeightMotion`：初始 15/15；上 hover 96ms 15.872726/14.127274 progress .640，稳 16.363636/13.636364；移出 15/15；下 hover 14.127274/15.872726 → 稳 13.636364/16.363636；首帧/停帧/和 30/值不变；另含悬停中 v=99 回 15/15、v=12 恢复 16.36/13.64 回归；新增 `uiux_numberinput_height_motion_test.go:175::TestUIUXNumberInputStepExhaustedSiblingHeightMotion`（v=99/v=0 耗尽 sibling→13.636/16.363 对称、恢复值、直接跨项；和恒30）。改写 `uiux_input_focus_motion_test.go:284` 为 v=99 disabled 固定像素 177→196→211（.559/.560）；`uiux_numberinput_pressed_motion_test.go:21` hover/cancel 改当前 bounds `max(B−R)`（0→159，cancel>100），press/cancel 背景 fafafa↔ffffff、离开177、耗尽211、值不变。全 ant、1556 golden（无静态变化）通过；探针 r114（height + exhaust_hover）已删；docs20 §116。
- **仍保留**：只补 hover 高度几何；`.actions` 宽度/opacity 展开、常显、边框/分隔线、步进/键盘/点击/语义/API 不变；其它旧 backlog 不变；整体 goal active。

### Round 109（goal round 109，2026-12-26 21:xx）

- **目标/结果**：本轮不改变行为/API/视觉；核对代码、测试与 antd 6.7.2 类型后，校正互相矛盾的过期注释/初始台账。`ant/feedback.go::ProgressStrokeColor` 的 godoc 原称“success.strokeColor 仍未移植”，实际 `ProgressSuccessColor` 已由 Round16/17 §25/§26 实现（antd `progress.d.ts` 的 `SuccessProps.strokeColor?: string` 仅 string，无渐变）；改为指向 ProgressSuccessColor 并注明类型边界。docs20 §40.1/§38 旧句加注：Round35/36 §43/§44 已补 `ProgressStrokeGradient`。docs16 §12.2 初始偏差清单加状态提示，并标注 §12.4 已关闭的 #4 NumberKeyboard 右侧列、#5 ImageViewer 缩放、#8 Stepper 换肤、#9 WaterMark 旋转、#10 PickerView 选中行高亮/1px 分割线；未确认关闭的 #1/#2/#3/#6/#7 保留。
- **验证**：`go test ./ant -run Progress -count=1`、`go test ./ant-mobile -count=1`（含 Progress success/渐变与 16 张 mobile golden）通过；gofmt、git diff --check 干净。docs20 §117、CHANGELOG Round109。无 golden/API/行为变化。
- **仍保留**：Notification 600ms/200ms 容器高度、Menu 几何（本地无独立 Menu 状态）、ghost 退场内容子树、ReduceMotion 等旧 backlog 不变；整体 goal active。

### Round 129（goal round 129，2026-12-27 02:xx）

- **Tree 焦点环 + 全状态底色缺口**：antd `tree/style/index.js:79-85` 键盘焦点仅 `.ant-tree-treenode-active .ant-tree-node-content-wrapper`（标题胶囊，不含缩进/switcher），`genFocusOutline(token)` 默认3px #91caff offset1；`@rc-component/tree@1.5.3 es/Tree.js:824-844` onFocus activeKey=可见selected否则第一可见行。旧探针440×260 Light Column24宽380 Tree bounds `{24,24,332,112}`，Tab后整树环bbox x20..359/y20..139（2724 px）。旧 MyGo List selected 整行Accent聚焦/ SurfacePressed失焦（Two Down截图整行亮蓝），外层row hover整行；antd hover/selected/active均只染包装器。
- **实现** `ant/tree.go:225-259` `titleWraps`+`keyVisible`(expanded.Has)+`activeTreeKey`(listSel可见否则首root)；`:263,342-367`每行hovered信号，去row整行Hover，titleWrap background func优先级 selected→SelectionBg, FocusVisible&&active→SurfaceHover, hover→SurfaceHover, else透明，保留200ms Colors；`:379`独立 `host.SelectionColor(s.Transparent)` 去List整行Accent/SurfacePressed；`:380-393` `FocusRing(false).DrawOver`仅在FocusVisible时取active胶囊Bounds调`p.FocusRing(b,t.Radius)`。TreeSelect在treeselect.go:176复用Tree继承；API无变。
- **验证** 新 `ant/uiux_tree_focus_ring_test.go:55::TestUIUXTreeFocusRingOnActiveCapsule` 3子测PASS：首行 root capsule `{52,26,72,24}` 4向3px环/active f5/整行其余白/旧整树12点无环；↓↓后 root Selected e6f4ff→child capsule `{76,54,58,24}` 环bbox x72..137/y50..81且old root白；初始可见fe直接active，fe折叠隐藏回退root；Light standard 440×260。更新 `ant/uiux_tree_motion_test.go:34::TestUIUXTreeHighlightColorTransitions` capsule内MoveTo采样hover、farPt行右白；定向Tree焦点/颜色/switcher/箭头全PASS。
- **Golden** 初跑仅 extra-25 4张不同；隔离候选 `.audit/r137-golden-new` vs old `.audit/r137-golden-old`：TreeDefaultDemo初始fe，旧图整行Light #f0f0f0→白、Dark #303030→#141414，胶囊 e6f4ff 不变；标准11208、紧凑8690 diff px，bbox standard x16..463/y44..71 compact x12..467/y33..53；仅删除4张白名单后完整1556 golden PASS；探针 `ant/r137_tree_focus_probe_test.go` 已删，日志 `.audit/r137-*`，docs20 §137，CHANGELOG已记。
- **边界/同步** 只Tree状态视觉/焦点区，不改行高/缩进/方向键语义（local第一下↓选中首行）/aria/API；active仅FocusVisible自绘，hover信号；Dark/Compact无独立焦点环像素测；旧backlog不变，goal active。本轮开头补推Round127/128两次仍失败（origin/main...HEAD 0 2），提交后本轮再试，最终以git sync核实。

### Round 128（goal round 128，2026-12-27 00:xx）

- **缺口/旧探针**：antd tabs/style/index.js:595 `.tab-btn:focus-visible` 同样覆盖竖向；rc-tabs TabNode .tab-btn只包icon/label。旧探针420×220 Light Column padding24 TabsVertical、Tab聚焦概览：ButtonBase bounds `{24,24,371,34.478}`，整列环 y20-22/x20-22/x396-398/底59-61；label bounds `{195.5,32,28,18.478}` 应只围它。
- **实现**：ant/tabs.go:522-528 竖向tab ButtonBase链 FocusRing(false)；tabsLabel返回ui.Row（私有），保存label；:547-556 DrawOver `FocusVisible`时 `lr:=label.Bounds(); p.FocusRing(lr,0)`。权重/颜色/offset同主题，Card/横向未动；不改布局/墨条/键盘/aria/API。
- **验证**：更新 `ant/uiux_tabs_focus_ring_test.go:20::TestUIUXTabsFocusRingGeometry` 新增 `:118 vertical-content`：四向5px带各恰3个91caff（top28-30/left192-194/right225-227/bottom51-53），旧整列边缘无环；3子测PASS。full ant PASS、1556 golden PASS无变化；探针删，docs20 §136，§135追加更正注记，日志 `.audit/r136-*`。
- **同步**：本轮开头补推Round127 `57b1879f` 两次仍失败；本轮提交后再推，最终核实 origin/main...HEAD。
- **边界**：仅竖向Tabs环到label；列宽/布局/Card/横向/其它态未改；旧 backlog 不变；整体 goal active。

### Round 127（goal round 127，2026-12-27 00:xx）

- **更正 Round124 误判/缺口**：antd tabs/style/index.js:595 genFocusOutline 作用于 `.ant-tabs-tab-btn`；rc-tabs@2.0.0 TabNode 证明只包 icon/label，不含外层 tab padding（12px上下）。Round124把整枚ButtonBase外环当正确。旧探针560×180 Light Column padding24 `概览` bounds `{24,24,28,30.478}`，旧环顶y20-22应只是padding外；antd对应内容区 y32-34。
- **实现**：ant/tabs.go:363-370 tabsLineTab ButtonBase链加 `FocusRing(false)`；:394-398 DrawOver 当 FocusVisible 用 `p.FocusRing({X:r.X,Y:r.Y+padY,W:r.W,H:r.H-padY},0)`。共用 builder 普通线型/TabsWrap 生效；Card独立仍内缩-3，竖向不改。
- **验证**：更新 `ant/uiux_tabs_focus_ring_test.go:19::TestUIUXTabsFocusRingGeometry`：`:46 line-content` 顶旧-5..-1白、+8..+10 #91caff、+7/+11白；左-4..-2 #91caff、-5/-1白；`:83 card-inside` 保持。新探针顶 y32-34，旧y20-22白，底y55-57保持。formal/full ant PASS、1556 golden PASS无变化；探针删，docs20 §135（§124追加更正注记），日志 `.audit/r135-*`。
- **边界**：只修横向线型/换行内容区焦点环；竖向 Tabs 仍整项环；不改Card/尺寸/墨条/文字/点击/键盘/aria/API；其它主题尺寸态未另测；旧 backlog 不变；整体 goal active。

### Round 126（goal round 126，2026-12-27 00:xx）

- **缺口/旧探针**：antd table/style/sorter.js:34-39 th.column-sort 底 tableHeaderSortBg 且 ::before transparent !important（独立于:17-21 hover）。Round125本地 target只sortHover，排序后移开指针回BorderSecondary。Dark旧探针 760×260 padding24：idle线2e2e2e/底1d1d1d；Click部门重hover后线底272727；移开停稳底303030但线2e2e2e（Light均f0看不出）。
- **实现**：ant/table.go:680-688 AnimateColorTo条件 `sortHover.Get() || sortOrder.Get().Column == id` → Transparent，否则BorderSecondary；同200ms EaseCSS，取消排序自动淡回；其它不动。
- **验证**：新增 `ant/uiux_table_sorted_separator_motion_test.go:19::TestUIUXTableSortedSeparatorStaysTransparent`：idle线2e2/底1d1d→Click部门→移开停稳底=线303030（旧失败）→再点两次取消+移开停稳底1d1d/线2e2e。formal/full ant PASS、1556 golden PASS无变化；探针删，docs20 §134，日志 `.audit/r133-*`。
- **边界**：只补 column-sort 非hover持久透明+取消回色；未逐帧排序切换曲线、未测键盘排序；旧 backlog 不变；整体 goal active。

### Round 125（goal round 125，2026-12-27 00:xx）

- **缺口/旧探针**：antd table/style/index.js:95-104 th::before background-color 200ms，sorter.js:17-21 sortable hover `::before transparent !important`；本地 DrawOver 静态 BorderSecondary，只有父背景300到同色后假消失。旧探针760×260 Light padding24 部门可排序：线x261 idle f0/bg fafafa，hover 首帧 f0/bg f9，16ms仍f0/bg f5；暗色 table-05 golden 旧线46,46,46 vs hover底39,39,39。
- **实现**：ant/table.go:663-693：sortable cell `sortHover=ui.NewSignal(false)`、`cell.OnHover` 写入；sepColor 用 `AnimateColorTo`（200ms EaseCSS）hover→Transparent/否则 BorderSecondary；DrawOver 用动态 sepColor；非sortable静态。几何/父背景/排序/点击不动。
- **验证**：新增 `ant/uiux_table_sorter_separator_motion_test.go:21::TestUIUXTableSortableSeparatorHoverFade`：hover首帧线非f0且非底、停稳线=底=f0；移出首帧线与底同色、停稳回f0/fafafa。Golden：light两张一致；仅table-05暗standard8px/compact6px 46→39等于hover底；旧图存 `.audit/r132-golden-old`，白名单删除重生成后完整1556二次通过。full ant PASS；探针删，docs20 §133，日志 `.audit/r132-*`。
- **同步**：本轮开头补推前两commit两次仍网络失败；本轮提交后再一起推，最终以 origin/main...HEAD 核实。
- **边界**：只给sortable表头既有分隔线补hover/移出200ms；其它主题/尺寸中间帧未另测；旧 backlog 不变；整体 goal active。

### Round 124（goal round 124，2026-12-27 00:xx）

- **缺口/旧探针**：antd tabs/style/index.js:6-32 genCardStyle 的 :29 对卡片页签外层 `genFocusOutline(token,-3)`，:595 普通线型用默认 offset1。本地 tabsCardTab 没设 offset→主题外扩。旧探针 560×180 Light padding24，Tab聚焦「概览」：线型 bounds28×30.478 环 y20-22 x20-22 正常；卡片 bounds62×40 旧环 y20-22/x20-22/底65-67 应为内缩。
- **实现**：ant/tabs.go:432-437 仅 tabsCardTab ButtonBase 链 AccessSelected 后加 `FocusRingOffset(-3)`（MyGo 同 CSS outline-offset，保持原圆角）；注释引 genCardStyle:29。线型/换行/竖向 Tabs 不动；不改色/尺寸/点击/aria/API。
- **验证**：新增 `ant/uiux_tabs_focus_ring_test.go:18::TestUIUXTabsFocusRingGeometry`：`:45 line-outside` 外环 offsets-4..-2 #91caff、-5/-1白；`:71 card-inside` 62×40 外侧 -4..-1白，top/left0..2与底H-3..H-1 #91caff，+3白。formal PASS、full ant PASS、1556 golden PASS无变化；探针删，docs20 §132，日志 `.audit/r131-*`。
- **同步**：本轮开头补推 Round123 `33081af0` 两次仍网络失败；本轮提交后再一起推，以最终 origin/main...HEAD 核实。
- **边界**：Light standard 未选中卡像素断言，其它尺寸/暗色/HighContrast/disabled/selected 未各测；旧 backlog 不变；整体 goal active。

### Round 123（goal round 123，2026-12-27 00:xx）

- **缺口复核**：Button antd focus-visible：`button/style/index.js:63` genFocusStyle→`style/index.js:60-66` outline3px colorPrimaryBorder(#91caff Light)/offset1；`alias.js:74` lineWidthFocus=3。本地 Button 依赖 ButtonBase 默认环，`bridge.go:75-79` 已映射 Focus=BorderColor(primary)、FocusRingWidth3、Offset1。旧探针 420×180 Light padding24 default+primary：idle bounds88×32；Tab后 default 顶部 y20-22/左侧x20-22=91caff、y19/x19白、y23/x23白 gap、y24 d9d9d9；再Tab primary y52-54=91caff。与antd一致，无源码缺口。
- **测试**：新增 `ant/uiux_button_focus_ring_test.go:19::TestUIUXButtonFocusVisibleRing`：idle offsets -5..-2全白；Tab default top+left：-5白、-4..-2 #91caff、-1白gap；第二Tab primary top也3px #91caff、-5白。formal PASS、full ant PASS、1556 golden PASS无变化；探针删，docs20 §131，日志 `.audit/r130-*`。
- **边界**：只固化 Light standard 默认/主色键盘焦点环；无生产源码改动，不覆盖 disabled/HighContrast/Dark/其它变体；旧 backlog 不变；整体 goal active。

### Round 122（goal round 122，2026-12-27 00:xx）

- **复核背景**：Round121 发现 Button 有 Animate 但实际变化 Pressed Background 未带 Colors；本轮按同样标准逐项核对 antd-mobile 其它 transition：Collapse `collapse.css:6`/本地 Pose、Switch `switch.css:45,60,72`/本地 Colors+Pose+textShift、Segmented `segmented.css:13,33,79`/本地 item Colors+thumb、Progress CSS width .3/offset .35/本地 NewAnimated、Rate .3/本地 AnimateColorTo、FloatingBubble opacity/本地 NewAnimated；均一致。
- **探针**：五项（Collapse active-1→0、Switch false→true、Segmented 0→1、Progress bar/circle 10→80、Rate0→3）Set 后 `anim=true/frame=true`，最终 false。无第二个源码缺口、本轮未改生产源码。
- **测试**：新增 `ant-mobile/uiux_motion_activation_test.go:16::runMobileMotionActivation`、`:52::TestUIUXMobileStateMotionActivation`（`:53 Collapse`, `:66 Switch`, `:74 Segmented`, `:84 Progress`, `:99 Rate`）：初态图→trigger 启动→100ms 图已变仍 anim→循环到停帧→终态图不同。formal 5/5 PASS、full ant-mobile PASS、1556 golden PASS无变化；探针删，docs20 §130，日志 `.audit/r129-*`。
- **边界**：只验激活/中间图/停稳，未固定这五项精确曲线/逐毫秒；Button 像素见 §129；FloatingBubble/Toast/Popup/Tabs 等其它动画不在新测试；旧 backlog 不变；整体 goal active。

### Round 121（goal round 121，2026-12-27 00:xx）

- **缺口/旧探针**：antd-mobile 5.43 button.css:23 `.adm-button transition opacity ease .15s`，:40-45 `::before` opacity0→:active .08。本地 ant-mobile/button.go:148-169 用 Pressed Background 模拟该叠层，:171 原 `ui.Animate{150ms, easeCSS, Opacity:true}` 未带 Colors，背景硬切。旧探针 390×160 Light、padding16、ButtonColor(ColorPrimary)「确定」：bounds `{16,16,60,39.8}`、采样 `(22,35)` 初始 1677ff→Press 立即 146deb、无帧/动画→CancelPress 立即回 1677ff。
- **实现**：`ant-mobile/button.go:171-174` 同一 150ms easeCSS Transition 加 `Colors:true`（保留 Opacity），注释说明 antd ::before opacity vs 本地 Pressed Background；Pressed 目标色/几何/文字/回调/disabled/loading 不变。
- **验证**：新增 `ant-mobile/uiux_button_press_motion_test.go:18::TestUIUXButtonPressColorTransitionCSSEase`：rest→Press 启动→中间→stop 146deb；CancelPress 启动→中间→stop 回1677ff。full ant-mobile PASS、1556 golden PASS无变化；探针删，docs20 §129，日志 `.audit/r128-mobile-button-*`。
- **同步**：Round120 本地 commit `63f3dfd0` 在本轮开头补推两次仍网络失败（lowSpeed/timeout、443 connect fail）；本轮提交后会一起再推，需在最终状态核实 origin/main...HEAD。
- **仍保留**：只补移动端主色 Button 按压 Colors（透明/描边共用路径未另测）；不改其它 mobile/桌面或 API；旧 backlog 不变；整体 goal active。

### Round 120（goal round 120，2026-12-27 00:xx）

- **缺口/旧探针**：antd 6.7.2 typography/style/index.js:51-63 edit action → operationUnit(token)，es/style/index.js:145-169 `transition: all motionDurationSlow` 300ms CSS ease；本地 `native.go::EditableText` 展示态整行 ButtonBase（文字+常驻铅笔）启用态 hover FillTertiary 无 Animate。旧探针 420×180 Light，Column padding24：RoleButton bounds `{24,24,372,22.478}`、采样 `(210,26)` 初始 ffffff→MoveTo 立即 f5f5f5 且无帧动画。
- **实现**：`ant/native.go:305-313` 启用态 ButtonBase Style 在既有 Hover(FillTertiary) 后追加 `ui.Animate(typographyActionMotion, Colors:true)`（`typography.go:297` 300ms EaseCSS，与 ant.Link 同）；Disabled 分支无 hover/过渡。只补既有背景，不改几何/编辑/焦点环/文字与图标/aria/API。
- **验证**：`uiux_editable_motion_test.go:22::TestUIUXEditableTextHoverColorTransition`：白→启动帧→96ms 中间色→约200仍 Animating→300停帧 f5f5f5；移出96中间→300回白。full ant PASS、1556 golden PASS无变化；探针删，docs20 §128，日志 `.audit/r128-*`。
- **仍保留**：只补启用态 hover 底色300ms；operationUnit 其它属性/编辑态不改；旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal active。

### Round 119（goal round 119，2026-12-27 00:xx）

- **缺口/旧探针**：antd date-picker/style/index.js:156-171 picker suffix transition opacity/color motionDurationMid 200ms CSS ease；本地 TimeInput 显式可点时钟 ButtonBase（28×28 hover FillSecondary 是既有适配）无 Animate。旧探针 420×180 Light padding24 Width420，RoleButton bounds{216,26,28,28}、采样顶内2px(230,28)：初始ffffff→MoveTo立即f0f0f0 frame/anim=false。
- **实现**：`ant/picker.go:18::pickerCellColorMotion` 200ms EaseCSS 复用到时钟；`:84-85` 时钟 ButtonBase Style Hover 后加 `ui.Animate(Colors:true)`；注释引 suffix 200ms。只给既有 hover 背景加 Colors，不改28×28命中/位置/Icon/面板/点击/键盘/aria/Disabled/ReadOnly/API。
- **验证**：`uiux_timeinput_clock_motion_test.go:20::TestUIUXTimeInputClockHoverColorTransition`：白→首帧fefefe→96 f1f1f1→200停帧f0f0f0→移出200回白。full ant PASS、1556 golden PASS无变化；探针删，docs20 §127，日志 `.audit/r127-*`。
- **额外审计**：下载 antd-mobile 5.43 tgz 到 .audit（非源码），检索全部 CSS transition：button/collapse/dropdown/floating-bubble/progress-bar/progress-circle/rate/segmented/switch；本地对应已各有 Animate（Dropdown 简化无独立箭头节点）；本轮无 mobile 代码改。
- **仍保留**：只补时钟 hover底色200ms；不改其它时间面板/焦点环/Disabled等或 API；旧 backlog 不变；整体 goal active。

### Round 118（goal round 118，2026-12-26 23:xx）

- **缺口/旧探针**：antd `typography/style/mixins.js:40-66 getLinkStyles` 对 Link 展开 `operationUnit(token)`（typography/style/index.js:145-165 transition all motionDurationSlow 300ms CSS ease；colorLink→LinkHover/Active）。本库 Typography 复制按钮 Round70 §78 已用 typographyActionMotion300，但 `native.go::Link`（ant Typography.Link）没有 Animate。旧探针 420×120 Light padding24，RoleLink bounds{24,24,372,22.001}，最深文字和初始396→MoveTo立即537 frame/anim=false。
- **实现**：`ant/native.go:34-40` Link attrs 加 `ui.Animate(&ui.Transition{Animation: typographyActionMotion, Colors:true})`（typography.go:297 为300ms EaseCSS）；同时覆盖 hover/pressed/回程、Disabled仅静态不参与。目标色/下划线/角色/键盘/URL/OnClick/API 不动；不改原生 ui.Link/Breadcrumb/Anchor。
- **验证**：`uiux_link_color_motion_test.go:21::TestUIUXLinkHoverColorTransitionCSSEase`：396→首帧401→96 498→约200仍 Animating→300停帧537；移出300回396。full ant PASS、1556 golden PASS无变化；探针删，docs20 §126；日志 `.audit/r126-*`。
- **仍保留**：只补 ant.Link hover/pressed Colors300ms（pressed共用未另测）；不改其它属性/路径/API；旧 backlog 不变；整体 goal active。

### Round 117（goal round 117，2026-12-26 23:xx）

- **缺口/旧探针**：antd tabs/style/index.js:544-546 `.tab-btn transition: all motionDurationSlow` 300ms CSS ease 是横/竖共享基础；vertical 仅覆写 padding 等布局。本地 tabsVertical 独立实现只给指示条挂 Animate，页签本体（hover FillTertiary/HoverColor、Pressed、selected）硬切。旧探针 420×180 Light padding24，未选中明细 bounds{24,74.47754,371,34.47754}、采样(387,91)/文字min：初始ffffff/93→MoveTo f5f5f5/468 frame/anim=false。
- **实现**：`ant/tabs.go:18::tabsLineColorMotion` 注释补 vertical 共享；`:486` tabsVertical attrs 追加 `ui.Animate(&ui.Transition{Animation:tabsLineColorMotion, Colors:true})`（300ms EaseCSS）。既有的文字/浅底/按下/选中目标色和几何/键盘/指示条不动。
- **验证**：`uiux_tabs_vertical_motion_test.go:20::TestUIUXTabsVerticalHoverColorCSSEase`：hover 首帧/96ms 底 f8/文364→约200仍 Animating→300停帧 f5/文约468；移出300回白/93。全ant PASS（既有VerticalIndicator也过）、1556 golden PASS无变化；探针删，docs20 §125；日志 `.audit/r125-*`。
- **仍保留**：只补竖向页签本体 Colors300ms；不改横/卡/换行、指示条/antd ink几何、几何/键盘/aria/API；悬停浅底是本地额外目标沿用；旧 backlog 不变；整体 goal active。

### Round 116（goal round 116，2026-12-26 23:xx）

- **缺口/旧探针**：antd transfer/style/index.js:267-277 actions 是 antd Button small primary；button/style/index.js:34 transition color,bg,border-color,box-shadow,opacity motionDurationMid motionEaseInOut（200ms EaseAntdInOut）。本地 transfer.go arrow 自绘 ButtonBase hover/pressed颜色缺 Animate。旧探针 560×340 Light 3项、Click候选A 后必须先移指到(4,330)+Advance600等行300ms settle（否则行hover回程干扰）→active右移按钮 bounds{188,74,24,24}、采样(192,86)：初始1677ff，MoveTo直接4096ff frame/anim=false。
- **实现**：`ant/transfer.go:397` arrow ButtonBase Style 加 `ui.Animate(&ui.Transition{Animation: internal.MotionMid(), Colors: true})`（200ms EaseAntdInOut）；left/right 共用一个 arrow。只动画既有 active/inactive hover/pressed 色，不改几何/箭头/active判定/移动/选择/API。
- **验证**：`uiux_transfer_action_motion_test.go:21::TestUIUXTransferActionHoverColorTransition`：初始1677ff→MoveTo首帧未到→96ms3890ff→200停帧4096ff→移出200回1677ff。既有 Transfer 行300ms测试同跑通过；full ant PASS、1556 golden PASS无变化；探针删、docs20 §124；日志 `.audit/r124-*`。
- **仍保留**：只补移动按钮 Colors200ms；hover 有回归、pressed共用Transition未另测；不迁 Button其它属性/其它Transfer或旧 backlog；整体 goal active。

### Round 115（goal round 115，2026-12-26 23:xx）

- **缺口/旧探针**：antd pagination/style/index.js:431-434 非当前页 hover transition all motionDurationMid（200ms CSS ease）+ colorBgTextHover；Table 复用 Pagination。本地独立 Pagination 已有200ms，但 table.go::tablePager 的页码/箭头 ButtonBase 无 Animate。旧探针 640×520 Light，5行×2列，TablePageSize2：按钮2 bounds `{528,167.43262,32,32}`、下一页 `{608,...}`；初始白，MoveTo后立即 f0f0f0 frame/anim=false。
- **实现**：`ant/table.go:48::tablePagerColorMotion` 200ms EaseCSS；`:1122` item ButtonBase / `:1142` itemIcon ButtonBase 各加 `ui.Animate(Colors:true)`。保留 hover/current 目标色、省略号、点击/几何/API。当前页 hover 也同走200ms（沿用本地 Pagination 口径；antd 显式 transition 仅非当前hover）。
- **验证**：`uiux_table_pager_motion_test.go:19::TestUIUXTablePagerHoverColorCSSEase`：页码2 白→首帧 fefefe→96 f1f1f1→200停帧 f0f0f0；下一页箭头同；移出200ms回白。full ant PASS、1556 golden PASS无变化；探针删，docs20 §123；日志 `.audit/r123-*`。
- **仍保留**：只补 Table 内嵌 pager 页码/箭头 hover/pressed/current-hover Colors200ms；不改独立 Pagination/ellipsis/几何/点击/disabled/aria/API；当前页切换 Dynamic 重建不跨项补间；旧 backlog 不变；整体 goal active。

### Round 114（goal round 114，2026-12-26 23:xx）

- **缺口/旧探针**：antd `table/style/expand.js:48` row-expand-icon 复用 `operationUnit`（style/index.js:145-165）的 transition all motionDurationSlow（300ms CSS ease）；本地 expand ButtonBase 的 Hover(Background(FillSecondary)) 没有 Animate。旧探针 600×320 Light TableExpandable，按钮 `{17,77.71631,32,32}`、采样(21,81)：行 hover settle fafafa 后 MoveTo按钮立即 f0f0f0、frame/anim=false（确认与行200ms无关）。
- **实现**：`ant/table.go:41::tableExpandIconColorMotion` 300ms EaseCSS；`:497` 展开按钮 Style 加 `ui.Animate(Colors:true)`。箭头 `tableExpandArrowMotion`（300ms EaseOutCSS）与旋转逻辑不动；不改32×32命中/焦点/点击/API。
- **验证**：`uiux_table_expand_arrow_motion_test.go:158::TestUIUXTableExpandIconHoverColorTransition`：先移同行空白列 Advance400 停帧 fafafa，再移入按钮 f9f9f9→96 f3f3f3→约200仍 Animating→300停帧 f0f0f0；移出但留行内 300 回 fafafa。旧既有 arrow rotation test 同跑 PASS；full ant PASS、1556 golden PASS无变化；探针删，docs20 §122，日志 `.audit/r122-*`。
- **仍保留**：只补展开按钮 hover 底色 Colors300；不改箭头旋转、32×32命中/icon近似/焦点/点击/API；不迁 operationUnit 其它属性/边框目标或其它 Table transition；旧 backlog 不变；整体 goal active。

### Round 113（goal round 113，2026-12-26 23:xx）

- **缺口/旧探针**：antd `table/style/sorter.js:23-25` 可排序 `th.column-has-sorters:focus-visible { color: colorPrimary }`，`:16 transition: all 300ms` 补间；鼠标点击焦点不触发 `:focus-visible`。本地可排序标题显式 TextColor(Text)，未读 `cell.FocusVisible()`。旧探针 760×260 Light：`tt.Find("部门")` rect `{25,25,236.66667,52.4}`，最深 RGB 和初始90；Tab 后 Focused=true 仍90、frame/anim=false。
- **实现**：`ant/table.go:667-681` 可排序 titleStyle 用 `TextColor(func(){ if cell.FocusVisible() return Palette.Accent; return Palette.Text })`，标题追加 `ui.Animate(tableSorterColorMotion, Colors:true)` 300ms CSS ease；非排序列标题仍静态 Text。不改背景/caret/几何/排序/焦点环/API；鼠标点击 FocusVisible=false 时平滑回 Text。
- **验证**：`uiux_table_hover_motion_test.go:292::TestUIUXTableSorterHeaderFocusVisibleColorTransition`：Tab 后和102→96ms 311→约200ms 392仍 Animating→300ms停帧395（primary≈396）；鼠标点击后仍 Focused、和318起回落→正文约90。全ant PASS、1556 golden PASS无变化；探针删、docs20 §121；日志 `.audit/r121-*`。
- **仍保留**：只补可排序头标题 focus-visible 文字色/300ms Colors；背景 hover/已排序300ms、caret、几何/排序/aria/焦点环/API不动；旧 backlog 不变；整体 goal active。

### Round 112（goal round 112，2026-12-26 22:xx）

- **缺口/旧探针**：antd `table/style/index.js:91` 通用 thead th 200ms 被 `table/style/sorter.js:11-16` `.ant-table-wrapper .ant-table-thead th.ant-table-column-has-sorters { transition: all 300ms, left 0s }` 覆盖。Round65 用了 `tableColorMotion` 200ms，Round85 只改 caret 色。旧探针 760×260 Light 可排序表头左上+4：初始 fafafa→MoveTo f8f8f8→Advance96 f1f1f1→Advance104（旧200窗口）f0f0f0 且 Animating/FrameRequested=false。
- **实现**：`ant/table.go:27::tableSorterColorMotion` 300ms EaseCSS 注释补 sorter.js:16 可排序头背景；`:634` col.Sortable cellStyle 的 Colors Animate 从 tableColorMotion 换 tableSorterColorMotion。通用 tbody 行 hover/选中 `:876` 与普通表头仍200ms；无 API/状态/布局改动。
- **验证**：`uiux_table_hover_motion_test.go:213::TestUIUXTableSortableHeaderHoverCSSEase300`：96ms f2f2f2、Advance(96)+Advance(104) 后仍 Animating/FrameRequested（new300 vs old200 分界），最终 f0f0f0 停帧、移出300回 fafafa；旧 TestHeaderHover改为300口径。探针实测新300: MoveTo f9→96 f2→+104仍 Animating（f0量化）→ settle；旧200:+104 已停。full ant PASS、1556 golden PASS无变化，探针已删；docs20 §120 + §73.4校正。日志 `.audit/r120-*`。
- **仍保留**：只改可排序表头背景 Colors 时长；不改通用行/普通头200、sorter caret、排序/布局/aria/API 或 all 其它属性；旧 backlog 不变；整体 goal active。

### Round 111（goal round 111，2026-12-26 22:xx）

- **缺口/旧探针**：antd 6.7.2 `input/style/textarea.js:16` raw textarea `transition: all motionDurationSlow`（300ms CSS ease），覆盖 outlined border/focus shadow；单行 Input 是 200ms。旧探针（420×220 Light，Column padding24/Width420，控件 Width360，topY24 midX204）：TextArea/TextAreaBuffer 初始217/光环白→MoveTo 立即64且无帧；focus 无过渡；TextArea 立即22/光环231，**TextAreaBuffer 悬停中聚焦仍停64**（残留 `style.Hover(BorderColor)` 压过 FocusWithin，Round110 漏网）。
- **实现**：`ant/input.go:72::textAreaMotion`=300ms EaseCSS；TextArea 自建外框（`:544`，`:582` Animate Colors+Shadow）与 TextAreaBuffer 外框（`ant/native_skins.go:412`，`:431`）各挂一个 `ui.Animate`；删 TextAreaBuffer `style.Hover(BorderColor)`，hover/focus 走 `inputFocusRing`（`:514`）互斥 When。TextArea 本身不再说成 inputFrame；无 API。
- **验证**：`ant/uiux_textarea_focus_motion_test.go:19::TestUIUXTextAreaHoverFocusMotion`：hover96 89,161,249→64,150,255；hover 中 focus96 边29,124,255/光环235,243,255→22,119,255/231,241,255；移出保持、失焦96中间态→217/白。全ant PASS、1556 golden PASS无变化；探针已删；docs20 §119（§118.4 加 Round111 更正）。日志 `.audit/r119-*`。
- **仍保留**：只补 TextArea 家族外框 Colors+Shadow 300ms 与 TextAreaBuffer hover/focus 优先级；不改输入行为/几何/校验/clear/API；TextAreaBuffer 无 antd 对应物；Round110 TimeInput 无外框 halo、OnHover 单回调等边界及旧 backlog 不变；整体 goal active。

### Round 110（goal round 110，2026-12-26 22:xx）

- **目标/缺口**：antd `date-picker/style/index.js:94` root 走 input outlined（`input/style/variants.js:25-39`）：border/box-shadow/background-color 200ms CSS ease；hover 只换 border、白底不变，`:focus-within` 为 1px primary 边 + 2px 10% 光环。旧探针（420×180）：DateInput/DateRangeInput 初始边217/光环白/背景白→hover 灰底245、边仍217→聚焦即时深蓝环145,202,255、边仍217、无帧；TimeInput focus 边硬切22,119,255无光环。额外发现 MyGo 状态顺序 FocusWithin→Hover（`style/attr.go:190-199`），TextInput 先 hover 再聚焦边框永久停在64,150,255（旧测试只 Focus 未 hover）。
- **实现**：`input.go:237::inputFocusBorder` 改 OnHover 信号 + 互斥 When：`When(hovered && !FocusWithin)` hoverCol、`When(FocusWithin)` activeCol；`inputFocusRing`（`:227`）在其上叠 FocusWithin 2px halo；移除 inputFrame/TextArea/NumberInput/picker 的 s.Hover(BorderColor)；`picker.go:421::wrapPickerWidth` 接 `inputFrameColors` + 200ms EaseCSS Colors/Shadow、`FocusRing(false)` 关外层原生即时环、Hover Background(bg) 保白底。DateInput/DateRangeInput `focusHalo=true` 调 inputFocusRing；**TimeInput `focusHalo=false` 只调 inputFocusBorder，不叠外框 halo**（MyGo 分段自身在键盘 Tab 有原生 pill/ring，叠加会双环；`FocusRing(false)` 只作用 wrapper，无子节点 API）。无 API/面板行为变更。
- **验证**：新增 `ant/uiux_picker_focus_motion_test.go:23::TestUIUXPickerHoverFocusRingMotion` 四路径 TextInput/DateInput/DateRangeInput/TimeInput：初始217/白/白；hover 96ms中间→终态64,150,255白底；hover中focus 96ms→终态22,119,255/白底，前三者光环231,241,255，TimeInput 外 halo 白；移出但焦点保持时边/环不回落；失焦回217/白。另 `:201::TestUIUXTimeInputKeyboardFocusRing`：Tab 后外框边22,119,255、外 halo 白，分段原生环145,202,255仍在。全ant通过；1556 golden 32张变化（input-05/08/12/29/50、select-21/23/32 ×4），Pillow diff确认只边框/光环与DateInput hover背景245→255（dark39→20）修复，白名单重生成二次通过。探针已删；docs20 §118。
- **仍保留**：只改 outlined 输入/选择器包装层与 inputFocusRing 优先级；不改 picker 面板内部其它 transition、逻辑/API 或 Checkbox/Radio/Select trigger 等独立状态层。TimeInput 不叠外框 halo、保留分段原生 pill/ring（键盘时非 antd 完整外环）；MyGo OnHover 单回调赋值，调用方再 `.OnHover` 会覆盖内部悬停信号，与 Button/Checkbox/Select/Slider 等其它内部占用 OnHover 的控件同一边界，无叠加 API。旧 backlog 不变；整体 goal active。

---

## 0. 用户要求与当前停止点

1. 用户截图指出 **NumberInput**：默认态没有上下箭头、Small 框只剩括号状、箭头在框外。要求把未解决的 P2 “全部解决”。
2. 用户随后补充：**“动画方面可以重点和 ant design 对齐一下，流程的动画也是用户体验很重要的一部分”**。Lead 启动了只读动效审计子代理 `audit-motion`；它只做了源码审计、**0 文件改动**（发现见 §7），用户随即要求停止并写此交接。
3. **本次工作未完成**：功能实现/大部分域回执已落盘，`ant` 测试当前通过；但 **golden 基线、API 基线、完整文档、全量门禁、提交/推送都还没做**。不要对外声称任务完成。

**HEAD `f8963ca` 是 Round 1/2 的提交（已推送）。目前 137 个变更路径（约 93 个 tracked 文件 + 44 个 untracked PNG），全部是 Round 3 工作区改动。**

---

## 1. 恢复后先做的 7 步（推荐顺序）

1. `git status --short`、`git diff --stat`，确认工作区和下面描述一致；`list_agents` 应全部 inactive（`audit-motion` 没有改文件）。
2. 先跑 `go test ./ant -count=1`、`go test ./samples -run 'TestPages|TestSampleCodeExtracted|TestAllDemoSamplesRender|TestAnimatedSamplesSmoke' -count=1`、`go test ./gallery -count=1` 做基线检查（预期 gallery 只有 4 张基线图失败）。
3. 做动效对齐（用户明确说重要）：按 §7 的审计发现修高优先级项；**动效大多只影响中间帧，settled 静态基线应不变**，但改完必须复跑测试再重拍。
4. **重拍 baseline**（§4）、**重生成 API 基线**（§5）。
5. **补文档**（§6；当前文档数字已部分更新到 147/106/389/1556，但 Golden 还是 1504，docs 测试会红，属预期中间态）。
6. 全量门禁：`gofmt -l`、`go vet ./...`、`golangci-lint run ./...`（v2.15.0）、`go test ./... -count=1`、`go run ./internal/check`、`go test ./gallery -run '^TestGalleryBaselines$'`。
7. 全绿后 `git add -A` → 中文 commit（建议 `fix(ant): 清零 v2 审核遗留 P2 并修复 NumberInput`）→ `git push origin main` → 核对 worktree clean / origin/main==HEAD → `update_goal complete`。

---

## 2. 已完成并实测有效的内容

### 2.1 NumberInput 用户截图问题（Lead 初修 + textinput 域收尾）

- 根因：步进列仅 `hovered || Focused()` 时 `ui.Show`；外层 frame 固定 90px，但内层 MyGo `ui.TextInput` 基础样式带 `MinWidth(80)`、`MinHeight(28)`，Row 中不肯收缩 → 输入盖住上下边框，箭头被顶出框外。
- 修复（`ant/input.go`）：
  - enabled 时 **步进列常显**（disabled/readonly 隐藏），onHover 显隐信号删除；步进按钮有 Locale 名 `NumberIncrease/NumberDecrease`，Tab 可达、Enter 步进。
  - `numWrap` + 内层输入加 `MinWidth(0)` / `MinHeight(0)` / `Height(h-2*LineWidth)`；compact 主题小号回归（22 溢出 18）已修，输入区与两半高步进列都在 18px 外框内。
  - 尺寸圆角 small4/middle6/large8。
- 测试：`ant/uiux_textinput_test.go` 新增 4 个 NumberInput 步进回归（常显在框内、禁用/只读隐藏、点击不跳位、Tab/Enter 可达）；`go test ./ant -count=1` 在下一次全跑中通过（约 07:17 `ok 13.7s`）。探针 `.audit/numprobe/`、`.audit/round3/textinput/`。

### 2.2 Round 3 各域 P2 清零（全部 subagent 已 inactive、回执已发）

所有域只改自己的 `ant/*.go`、`ant/uiux_*_test.go`、部分 `samples/*/demo.go`、`gallery/*`；回执/证据在 `.audit/round3/<domain>/`（有的在 `.audit/round3/<domain>/report.md`、`receipt.md`、`verdict.md` 或 `*.log`；gallery/feedback 另有 `.audit/audit-*`）。**写文档/核对残留时以这些回执为准**。

| 域 | 改动摘要（已验证） | 位置 / 回执 |
| --- | --- | --- |
| layout | 新增 `SpaceCompactGrowFirst`（`SpaceCompactBlock` 保留 Deprecated alias，godoc 明示）；Anchor 墨条 300ms 归 feedback；Split 1px/读屏名 BLOCKED-UPSTREAM + SKIP 守卫测试 | `ant/layout.go`；`.audit/round3/layout/` |
| type | Ellipsis 仅在真截断时出 Tooltip（`TooltipTruncated`）；两行省略示例改真溢出；HighContrast 浅自定义主色焦点回退 `out.Text`；Divider 点线 2px period；CodeBlock 行高/内边距；注释清理 | `.audit/round3/type/` |
| textinput | 除 NumberInput：SearchInput 默认白底描边 icon-only（`SearchEnterButton()` 切主色实底）、clear 触发 OnSubmit；`InputShowCount()` 单行；clear hover 色阶；Password 二态（Eye + 斜线）；TextArea 行高 32/54/76/142；status hover 语义色；输入类圆角；DecimalInput −/+ BLOCKED-UPSTREAM。新增 `captureTextInput` 私有 helper 供 Mentions | `.audit/round3/textinput/receipt.md`；`ant/input.go`、`ant/control.go`（`onClear`/`searchEnterButton`/`captureInner`） |
| select | Tree 改接 `ui.TreeBase(...).Select` → aria-selected + 键盘；TreeSelect 父分支可选 + switcher 展开；Cascader 列宽/高/边框/键盘；Trigger open 淡化；旧树测试改名 `TestTreeSelectParentSelectableAndSwitcherExpands` | `.audit/round3/select/`；`ant/tree.go`/`treeselect.go`/`cascader.go`/`select.go`/`trigger.go`/`extra_test.go` |
| forms | AutoComplete/Combobox reset 同步 notified；FormItem touched 提升为 `formConfig.touched` 并复用；静态 FormItemErrorText 的 Invalid；显式 AriaLabel 字段点标签聚焦（label 点击保留 + 隐藏标签命名）；**TimeInput 时钟按钮 + HH/MM 两列面板**（键盘/鼠标、Disabled/ReadOnly、OnChange） | `.audit/round3/forms/`；`ant/form.go`/`control.go`（`ariaLabel *string`）/`combobox.go`/`picker.go`/`uiux_forms_test.go` |
| selection | CheckboxGroup 禁用项独立信号；SwitchLabel 可交互、Loading 开关皆可交互；Toggle/ToggleGroup Size 示例；Segmented 300ms thumb（`EaseAntdInOut`）；Toggle pressed 态；修 **HoverColor(t,s.Palette.Accent) token 传参 bug**；新增 `ToggleGroupSolid()`；Radio 新示例 | `.audit/round3/selection/`；`ant/segmented.go`/`checkbox.go`/`switch.go`/`samples/selectdemo/demo.go` |
| display1 | CardActionsEach 等宽 API；Badge WCAG 对比自适应；Tag 高 21/内边距 7/关闭图标距 3；Avatar image Label；Card 状态组合等 6 新测试 | `.audit/round3/display1/`；`ant/display.go`/`uiux_display1_test.go` |
| display2 | SkeletonActive 1.4s 无限渐变扫光 + 段落间距/圆角；Result 48/32 留白；Timeline 6.x 三列 + pending 主色旋转；Descriptions bordered 无冒号；Image hover/focus 遮罩 + 新 `ImageGroup` 组图 + 预览工具条；Tag 示例去重；新增 `ImageGroupDemo`；`TestSkeletonActiveRenders` 改为持续帧断言 | `.audit/round3/display2/`；`ant/data.go`/`media.go`/`uiux_display2_test.go` |
| data | 新增 `TableOnSortClear`（第三次取消）、`TableExpandable`（树形 self-managed/受控 Set，`TableExpand/TableCollapse` 名）、Table 空态改 Empty；Pagination 省略号 hover 双箭头跳页；Carousel 32 hit 箭头/16 透明 chevron/24 当前点/自动进度/hover 暂停；Upload 状态进度错误 + `UploadDisabled` + `UploadOnReject` + picker Filters；QRCode `Status/Color/BgColor/Bordered/OnRefresh` + 状态；`TablePageSize`+Expandable 组合未做（godoc 注明）；实心 caret 图标缺（icons_gen 无 CaretUp/Down） | `.audit/round3/data/report.md`；`ant/table.go`/`pagination.go`/`upload.go`/`carousel.go`/`qrcode.go` |
| native | **NAT-02 ShortcutRecorder 在 ant 自绘解决**（可聚焦 ButtonBase 命名、Clear/Cancel 走 Locale、组合键校验/Esc/清空/失焦）；EditableText AriaLabel 落可聚焦按钮、Enter 总是退出、未改动不写回；Meter `MeterLabel`；Link disabled 不可聚焦；Scroll 边界提示、ChartPlot Fill、PreviewCard 受控示例、RemoteImage 解码 256、IDE 等宽字体 + 常量 hover；新增 9 例（4 mapped + 5 Page） | `.audit/round3/native/receipt.md`；`ant/v1widgets.go`/`native.go`/`samples/ide/demo.go` |
| feedback + overlay | Tour 末步焦点回到主按钮；Notification registry 引用计数清理 + 高度实测重排；Notification 默认 4.5s；Tooltip 箭头；ContextMenu 度量；Watermark 角度/错位；**Anchor 墨条 300ms**；FloatButton 长 description 固定 40px 换行；Modal bodyMax 动态窗高；Alert 默认图标 14；Drawer 关闭 36×36；Mentions listbox/option 已做但 a11y 接线由 Lead 完成（见 2.3） | `.audit/round3/feedback/` 或 `.audit/audit-feedback/`；`ant/feedback.go`/`feedback_more.go`/`overlay.go`/`drawer.go`/`samples/feedback/demo.go` |
| navigation | Tabs 居中全局墨条 300ms + resize 对齐、roving tabindex、竖向修正；Steps 当前步 hover 不变；Sidebar RoleMenu + FocusGroup + 方向键/Home/End/循环 + 缩进重算；Transfer 头部全选/取消全选/反选下拉（仅可见未禁用项）、行级 `TransferItem.Disabled`、搜索框标准 ant TextInput+prefix+allowClear、24×24 操作按钮、行高/ellipsis/空态；新增 Locale `TransferSelectAll/DeselectAll/Invert/SelectMenu` | `.audit/round3/navigation/verdict.md`；`ant/tabs.go`/`steps.go`/`transfer.go`/`sidebar.go`/`locale.go`/`samples/nav/demo.go` |
| gallery-shell | T-06 390 顶栏 36 高、T-07 搜索清空 24/36、769 工具栏不越界、T-11 对比 pane 同高 174 + 内滚、T-05b 品牌色 Tooltip 名称#HEX、搜索清空回原页、抽屉深页不自动滚、gutter 24/16、面包屑可点、IDE 标题统一、skip link FocusVisible、侧栏翻页滚动、sticky 收起条、GC-08 亮色注释 #57606a 对比 5.86:1 | `.audit/round3/gallery-shell/round3-p2-report.md`；`gallery/app.go`/`home.go`/`sidebar.go`/`uiux_gallery_test.go`/`zz_platform_fixes_test.go` |
| gallery-cards / toolbar | 只读盘点，回执已转给 shell/Lead；未改代码 | `.audit/round3/gallery-cards/`、`gallery-toolbar/` |

### 2.3 Lead 直接做的集成修改

- `ant/locale.go` 加入兼容字段（默认中文，需 API 基线）：`QRCodeExpired/QRCodeScanned/QRCodeRefresh/UploadError`、`NumberIncrease/NumberDecrease`、`TableExpand/Collapse`；navigation 另加 `TransferSelectAll/DeselectAll/Invert/SelectMenu`（已在文件里，默认值在 locale）。
- `ant/control.go`：`onClear func()`、`searchEnterButton bool`、`captureInner *ui.Element`（后两个/上一个由 Lead 或 textinput 加）。`ariaLabel *string` 是 forms 改的。
- `ant/input.go` 私有 `captureTextInput(out *ui.Element) ControlOption`；`ant/feedback_more.go` Mentions 已接线：`inner.Expanded(open)` + `inner.ActiveDescendant(...)`（field 继续做 Popover 锚/OnKey）。
- **SEL-13 ant 层 workaround**（`ant/select_search.go`）：外层 `inputFrame` 去 padding/gap/Position Relative；内层 ComboboxBase 输入撑满外框（Height=h、Padding 顶部居中、左右内边距搬到输入自身，右侧为箭头预留 7 单位）；箭头的清除按钮绝对定位叠加右端。探针 `.audit/sel13probe/main.go`：修前 ComboBox `{12,6.76,292,18.48}`、List `{12,29.24,292,138}`（压 3px 底边）；修后 ComboBox `{1,0,330,32}`、List `{4,36,330,138}`（顶部 gap 4、宽≈框宽、不再压底边，左缘有 ~4px 缩进）。**没有加专门几何回归测试**，如继续此方案请补一条；若发现视觉/交互回归可回退此处并改为接受上游限制。
- **Breadcrumb NAV-P2-08/09**（`ant/nav.go`）：末项若带 Href/OnClick/Menu 也渲染为可交互 link（当前色）；链接加 `s.Margin(0, t.Space(-1))` 抵消 4px 内边距，对齐 antd；未配置交互的末项仍是纯文本。**未加专门回归测试**。
- 修了 selection 报的色阶函数传 token bug：`ant/pagination.go:167` `HoverColor(t,t.Accent)`、`ant/slider.go:199-200` `HoverColor/HoverLightColor(t,t.Accent)`、`ant/nav.go:388` `ActiveColor(t,t.Danger)`。
- 示例/映射：
  - `samples/pages.go` 加大量 pageOverrides（extrademo 的 colorpickersize/cascadersize/treeselectsize、native 4 条、selection 5 条、textinput 3 条）；pageSummary 更新 Paragraph/Divider/Theme/Meter/CodeEditor/RichTextEditor/TimeInput/Search/Number/Mentions/Radio/Rating/ToggleGroup/Table/Pagination/Tree/Cascader/TreeSelect/Upload/Transfer/Carousel/QRCode 等。
  - `samples/display/demo.go`：CardActions 示例两处切 `CardActionsEach`；共享 Meter 示例加 `MeterLabel` + 文字「警告 · 72 / 100」。
  - `samples/selectdemo/demo.go` 新 `RateSizeDemo`「评分尺寸」（Page Rating） + 三档 sizes；`ant/option_matrix_test.go` Rating Size `no→yes`。
  - textinput：`samples/input/demo.go` 的 SearchDemo 加 SearchEnterButton 样例、MaxLenInputDemo 加 InputShowCount、三档尺寸 TextArea/AutoComplete/Mentions、TimeInput 文案更新。
  - data 示例（`samples/extrademo/demo.go`）：TableFixed Space(30)→48；TableTreeDemo 改用 TableExpandable（去前导空格、删自绘树）；TransferDemo 加 Disabled 行；新增上传状态/禁用上传/二维码状态与配色 3 例（均显式 Page）；UploadMultiDemo 加 UploadOnReject；`samples/table/demo.go` 排序回调加 TableOnSortClear；示例计数现为 **389 / 106 页**。
  - `samples/pages_test.go` TextArea 6→7；`tools/docsite/coverage_test.go` allowlist 加 `SpaceCompactBlock`（Deprecated alias）与 `CardActions`（旧单闭包 API；示例用 CardActionsEach）；InputShowCount/SearchEnterButton/UploadOnReject 已在 samples 有调用（覆盖测试之前仅剩这 2 条 allowlist 后通过）。
- 文档（**已部分更新**）：
  - 已改：`README.md`、`README.zh-CN.md`、`AGENTS.md`、`docs/design/01`、`02`、`06`（除第 266 行）、`07`、`15`、`antd-demo-plan.md`、`docs/articles/ant-design-for-go.md`、`docs/guides/faq.md` → 147 构造函数 / 389 示例 / 106 页 / 1556 基线 / Web 87 页 356 示例。
  - 之前已改：`docs/design/11-antd-audit.md` 顶部 note（Splitter/Anchor 更正）、`docs/design/20-ui-ux-audit-v2.md` 的 SpaceCompactGrowFirst 名字、Layout 行（仍需整体重写）。
  - **未改完**：`docs/design/06-development-plan.md:266` 仍写 365；`docs/design/16-mobile.md` 多处 105/365/1460；`docs/design/20` 几乎全旧；CHANGELOG 要加新段；`docs/design/11` 的旧 Select/Toggle 行可选更正。

---

## 3. 实际测试状态（最后一次运行）

- `go test ./ant -count=1`：**PASS**（约 07:17，13.7s；motion 子代理之后复跑仍 ok 8.182s。注意：在这之后只改过 docs/samples，motion 0 改动）。
- `go test ./samples -run 'TestPages|TestSampleCodeExtracted|TestAllDemoSamplesRender|TestAnimatedSamplesSmoke' -count=1`：**PASS**（在 data 示例与 Rating/搜索样例全部落盘后）。
- `go test ./tools/docsite -run 'TestSamplesCoverExportedAPI'`：**PASS**（与 stats 同跑时没有覆盖失败）。
- `go test ./gallery -count=1`（约 07:02）：**仅 `TestGalleryBaselines` 4 张 FAIL**（旧基线），其余 gallery 测试通过（当时尚无后加的 data 样例视觉，但 gallery 代码之后没再改）。
- `go test ./tools/docsite -run TestDocsStatsUpToDate`：**FAIL**（预期中间态）：README/AGENTS/docs07 已写 147/106/389/1556，但 `samples/testdata/golden/controls` 现在只有 **1504** PNG（1504 = 旧 1460 + 某些子代理 07:02 生成的 44 张 untracked）；应改为 1556 后才绿。README etc 不用回退，把 golden 补到 1556 即可。
- `go run ./internal/check`：06:46 时通过（当时尚未有 data 示例/Lead 的 select_search/nav 改动）；**最终需重跑**。
- 未做（最终必须）：`gofmt -l .`、`go vet ./...`、`golangci-lint run ./...`（v2.15.0）、完整 `go test ./... -count=1`、`go test ./gallery` 基线通过、API apidiff 比对。
- 没有做真实桌面 Gallery/读屏器验收；本轮全是 `ui.Tester` + 像素/几何/访问树 + 离屏截图。

---

## 4. 重拍截图基线（必须）

当前 `samples/testdata/golden/controls/` 是 **1504** 张：旧 1460 + 44 张不让提交的半成品新图（`display-59-*`、`extra-43/44-*`、`input-58/59/60-*`、`select-43..46-*` 等，07:02 生成，不可信）。最终应为 **389 示例 × 4 组合 = 1556 张**；且 Round 3 有大量视觉改动（NumberInput/SearchInput/TimeInput、Badge/Tag、Skeleton、Timeline、Result、Button 阴影、Tooltip 箭头、ContextMenu 水印、Watermark、Transfer/Tabs/Sidebar、Upload/QRCode/Carousel、Gallery 壳层…），**必须全量重拍**。

1）全量生成到临时目录（约几分钟，建议别并发其它 go test，且在动效改动完成之后）：

```powershell
$env:GOLDEN_OUT = 'E:\Project2026\mygo-antdesign\.audit\golden-r3-final'
go test ./samples -run '^TestControlScreenshots$' -count=1
```

- 查 `(Get-ChildItem .audit\golden-r3-final -Filter *.png).Count` 应为 **1556**；`manifest.json` 也要生成/核对（按 platform 写的清单）。
- 如 `GOLDEN_OUT` 没生成 manifest，看 `samples/golden_test.go` 的实现，可能需要把 manifest 一并从旧目录/测试输出处理。
- 用 Python `shutil.copy2` 把新 PNG 覆盖到 `samples/testdata/golden/controls/`，删除旧目录中不在新名单的孤儿 PNG；复制 manifest。**不要用 PowerShell 重定向写基线/api 文本**。
- 核对 `(Get-ChildItem samples\testdata\golden\controls -Filter *.png).Count == 1556`。
- 取消 env：`Remove-Item Env:GOLDEN_OUT -ErrorAction SilentlyContinue`，然后 `go test ./samples -run '^TestControlScreenshots$' -count=1` 应 PASS。

2）Gallery 4 张：

```powershell
Remove-Item samples\testdata\golden\gallery-*.png
go test ./gallery -run '^TestGalleryBaselines$' -count=1 -v   # 自动重生成 4 张
go test ./gallery -run '^TestGalleryBaselines$' -count=1      # 二次比对 PASS
```

3）可能有测试对总 PNG 数/manifest 比例断言；`tools/docsite` 的 stats 依赖真实 PNG 数（应为 1556）。

---

## 5. 重新生成 API 基线（必须）

新增导出（兼容新增；没有删除/改签名）至少包括：

- 函数/选项：`SpaceCompactGrowFirst`、`CardActionsEach`、`ImageGroup`、`MeterLabel`、`SearchEnterButton`、`InputShowCount`、`ToggleGroupSolid`、`TableOnSortClear`、`TableExpandable`、`UploadDisabled`、`UploadOnReject`、`QRCodeColor`、`QRCodeBgColor`、`QRCodeBordered`、`QRCodeStatus`、`QRCodeOnRefresh`。
- 类型/枚举：`QRCodeStatusKind` + `QRCodeActive/Loading/Expired/Scanned`；`UploadStatus` + `UploadDone/UploadUploading/UploadError`。
- 字段：`Locale` 上述 11 个字段；`UploadFile.Status/Percent/Error`；`TransferItem.Disabled`。
- 还有可能脚本漏列的（请以实际 apidiff 输出为准）：例如 `SpaceCompactBlock` 的 Deprecated 注释不改变 API；`Locale` 其他 Transfer 字段等。

在 `Makefile` 查 `APIDIFF` 的固定版本（之前成功使用）：

```powershell
$api='golang.org/x/exp/cmd/apidiff@v0.0.0-20261201173642-769317750722'
go run $api -w api/ant.txt ./ant
go run $api -allow-internal -w api/internal.txt ./internal
go run $api -w api/ant-mobile.txt ./ant-mobile
```

- 检查 `api/*.txt` 开头是 `github.com/...` 纯文本、不是二进制（历史 DLP 加密坑：**不要用 PowerShell 重定向 `>` 覆写 api**，只让 `-w` 写）。
- 再跑不带 `-w` 的对照（`go run $api api/ant.txt ./ant` 等），应无 `Incompatible changes`。
- 如果 `internal` 没变化/命令有参数差异，看 `Makefile` 的 `api-baseline` 目标。

---

## 6. 文档剩余工作

1. `docs/design/06-development-plan.md:266` 仍有 `365 示例 × 4 组合` → 改 389。
2. `docs/design/16-mobile.md` 多处 `105 页 / 365 片段 / 1460 张`、`桌面 105` → 106 / 389 / 1556。
3. **`docs/design/20-ui-ux-audit-v2.md` 需要整体改写**（目前仍写 “P2 未全清”，§4/§5/§6/§7/§8 都旧）：
   - §4：补 Round 3 行为/API 变更（上面列表；`TimeInput` 改为有面板、`ShortcutRecorder` 自绘解除上游限制、`SpaceCompactBlock→GrowFirst`、SEL-13 ant workaround、Mentions a11y 接线、Breadcrumb 末项行为）；删/改旧“已知边界”里已解决的项。
   - §5：Button P1-03 值气泡已做；TimeInput 已实现（不再是接受/上游）；Transfer 全选/反选已完成；ShortcutRecorder 已解决；HighContrast 浅主色已修；Collapsible/Accordion 已做。
   - §6：把旧按域剩余表换成 **Round 3 各域关闭情况 + 真正剩余/上游边界**。可写 “Round 3 已完成 P2 清零（各域回执）” 但必须如实列残余（见 §8）。尤其旧 §6 大部分已不成立。
   - §7：换为最终实跑结果（等 §4/§5/门禁完成后填）。
   - §8：加 Round 3 证据索引 `.audit/round3/<domain>/…`（`.audit/` 不入库）。
4. `CHANGELOG.md`：在 `## [Unreleased]` 下新增 Round 3 段（日期 2026-12-25）：NumberInput 修复、P2 清零/剩余上游边界、新 API、计数 145→147 / 105→106 / 365→389 / 1460→1556、测试/基线；原 Round1/2 段的 “未清项” 可注明 Round 3 已处理（保留历史措辞也可以，但不要和当前结论冲突）。
5. `docs/design/11-antd-audit.md`：已加 Splitter/Anchor 更正；可补 Select/Toggle 旧行更正（数字/行为），非必须。
6. 改完跑 `go test ./tools/docsite -run 'TestDocsStatsUpToDate|TestSamplesCoverExportedAPI' -count=1` 应 PASS（前提 golden 1556 已就位）。
7. 若后续增加/改动示例标题/Page，统计要用真实注册表：可复用 `.audit/countweb/main.go`（`go run .audit/countweb/main.go`，当前输出 `web groups=13 pages=87 snippets=356`）；桌面用 docs 测试/`sample.Pages()`。**当前计数**：桌面 147 构造 / 106 页 / 14 组 / 389 片段；Web 87 页 / 356 片段；golden 1556。

---

## 7. 动效对齐审计结果（用户最后重点；尚未实现任何一条）

只读审计针对 antd 6.7.2 源码（`.audit/audit-display1/antd-pkg/package/es`），**0 文件改动**。以下按优先级：

1. **`internal/motion.go` 缺 3 个 antd 缓动**：`motionEaseOutCirc(0.08,0.82,0.17,1)`、`motionEaseInQuint(0.755,0.05,0.855,0.06)`、`motionEaseInBack(0.71,-0.46,0.88,0.6)`（`seed.js:43-49`）。目前浮层全用 `EaseAntdInOut`，入场/退场曲线不对。
2. **浮层只传单一 Animation**：MyGo `ui.Transition` 支持 `ExitDuration/ExitEase/ExitDelay`（`ui/transition.go:61-73`），应拆分 enter/exit：
   - zoom-big（Popover/Popconfirm）：200ms，enter EaseOutCirc，exit EaseInOutCirc；
   - zoom-big-fast（Tooltip）：100ms，同上；
   - slide-up/down（Select/Cascader/TreeSelect/Combobox/Dropdown）：200ms，enter EaseOutQuint，exit EaseInQuint；`PopupPanelSlide` 现只有 `ScaleY 0.8` 的 `OriginY`，**缺 X 原点**且 11 处调用全传 `false`（无 placement 感知）。
3. **Modal/Confirm**（`ant/feedback.go:327-376`）：antd mask 200ms **linear**；面板 enter 300ms EaseOutCirc / exit 200ms EaseInOutCirc，**scale 0.2→1**；当前 300ms EaseAntdOut、scale .92、exit 同 enter。Confirm 共用 modalElement，一处改即可。
4. **Drawer**（`ant/drawer.go:61-81`）：mask 300ms；面板 300ms CSS default ease，`translateX(100%)`、**opacity 0.7→1**（退场回 0.7 而非 0）；当前 mask 200ms EaseInOut、面板 300ms EaseAntdOut、opacity 0→1。
5. **DateInput 面板**（`ant/picker.go:116`）：现在 `PopupPanel`（zoom-big），antd date-picker 是 slide-up/down。ColorPicker（`media.go:417`）用 Zoom 是对的。
6. **Radio 内点**（`ant/checkbox.go:441-443`）：当前 200ms EaseOutBack scale .1 双向；antd 300ms EaseInOutCirc、scale 0→1 + opacity 0→1。圆环当前 200ms EaseInOut；antd 200ms default ease。
7. **Collapse/Collapsible 箭头**：`ant.Collapse`（`collapse.go:224-228`）直接换 Down/Right 图标；`Collapsible`（`native.go:440-446`）有 `s.Rotate` 但无 Pose 动画。antd 始终 RightOutlined、active rotate 90°、transform 300ms、header all 300ms；内容区 200ms 已对齐。
8. **Progress**（`ant/feedback.go:750-780`）：轨道无 Animate；antd track 300ms EaseInOutCirc 全过渡，active 条纹 2.4s EaseOutQuint infinite；环形也静止；未见 indeterminate API。
9. **Checkbox**（`ant/checkbox.go:79-88,110-127`）：box 方块当前 200ms vs antd 300ms；勾 enter 200ms EaseOutBack 缺 delay 100ms；exit 应 100ms EaseInBack。
10. **Carousel**：切页 250ms `ui.EaseOut`（`carousel.go:102`）、dot opacity 200ms（`:214`）；antd dot 300ms、切页 rc-slick speed 未核实。P2/待核实。
11. **Upload**（`upload.go`）无 Animate/Enter/Exit；antd 列表项 opacity+height 300ms、animate-in 300ms EaseInOutCirc；Image 仅 `media.go:153` 一处 opacity，遮罩/工具条/缩放未系统核对。
12. **Tour**（`feedback_more.go:300-480`）与 **Notification** 未见显式动效；antd Notification 卡片 200ms EaseInOut + 高度 600ms；Message/Notify 走 MyGo Toast，受底座限制无独立入场曲线。Rating 缩放 200ms、颜色硬切；Alert 关闭 300ms EaseInOutCirc 但缺 padding/margin 收起。

**已对齐不必动**：Switch 200ms EaseInOutCSS、Segmented 300ms EaseAntdInOut thumb + 200ms item、Tabs 线型全局墨条 300ms EaseCSS、Collapse/Collapsible 内容区 200ms、Skeleton 1.4s 扫光 + ReduceMotion、Slider 200/300ms AnimateTo、Button 200ms EaseInOut（缺 loading/opacity 300ms）、Rating 缩放。

**MyGo 能力/限制证据（重要）**：
- **exit 不是上游限制**：MyGo beta.14 `ui/transition.go:35-41` 有 Exit（离开期间不占位/不接输入/不焦点/AT不可读）、`:61-73` 支持 ExitDuration/ExitEase/ExitDelay、`:1204-1210`、`:1587-1600` 为 Exit 浮层保留 ghost layer。旧文档「关闭即卸载无退场钩子」(`docs/design/06-development-plan.md:369`、`09-antd-parity.md:119`) 已过时。**但 DialogBase/PopoverBase 真实关闭是否播中帧尚未验证**，不要直接声称退场已完成；先写 exit 中帧 + ghost 不拦点击/焦点测试。
- **ReduceMotion 并非全量即时**：`ui/transition.go:43-45` 仅 Pose/Position/Size 到位，**colors/opacity/radius/shadows 仍平滑过渡**；antd `genNoMotionStyle` 禁全部。循环动画需控件自己判断 `Preferences.ReduceMotion`（Skeleton/Badge/Carousel/TimelinePending 已做）。这是可达性差距。
- 建议先做 1–7（浮层/Modal/Drawer/日期面板/Radio/Collapse 箭头），补测试 + 保持 settled 截图不变，再评估 8–12。修改文件主要在 `internal/motion.go`、`internal/popup.go`、`ant/overlay.go`、`ant/feedback.go`、`ant/feedback_more.go`、`ant/drawer.go`、`ant/picker.go`、`ant/checkbox.go`、`ant/collapse.go`、`ant/native.go`、`ant/upload.go`、`ant/carousel.go`。

---

## 8. 真实剩余 / BLOCKED-UPSTREAM（文档要如实写，不要写“全部清零”）

- **Splitter**：1px/颜色走 MyGo engine，读屏名硬编码 "Divider"；无宽度/颜色 API（已在 `ant/layout.go` godoc + SKIP 测试守卫）。
- **DecimalInput −/+**：`ui/number.go:269-272` 原生按钮不读外层 disabled、英文 Decrease/Increase；ant 只能 disabled 时统一 Opacity .55。可考虑 ant 自重写十进制步进作为后续。
- **RangeSlider**：MyGo 在引擎层消费 Tab，`FocusWithin` 只返回 bool，无法区分哪个 knob 聚焦；Tab 到高柄不改值时 active knob 要等首次改值才切。近似已修（只一个 halo/气泡），精确需上游 expose focused 子节点。
- **Tour**：`TourStep` 只有 Title/Description，无 target/anchor/placement，仍是全屏遮罩 + 右下卡片；目标镂空需新增公开 API。
- **Notification hover 暂停计时** 未做（默认 4.5s 已做，显式 0 常驻）。
- **Table**：P2-07 实心 caret 图标缺（`icons_gen.go` 无 CaretUp/Down）；`TableExpandable + TablePageSize` 不支持；QRCode 的 `icon`/`errorLevel`/`type` 未做。
- **Select 残余**：Cascader 选项 popup 内焦点方向键有限（trigger 上键盘完整）；Cascader/TreeSelect AllowClear/Invalid 示例覆盖；SEL-13 是 ant workaround，仍需防回归（见 2.3）。
- **Gallery**：SH-P2-03 固定页头高度（1280 约 185px、769×600 仍高）结构性未改；GC-02 仍存在单示例页（当前 106 页中仍有若干 1 卡页，不要照旧文档写 26/47 旧数字，需重新探针）；GC-06 示例代码无 import 按 docs/07 文档边界关闭（不再声称独立可编译）；placeholder `TextQuaternary = Ink.Alpha(.25)` 对比 1.84:1、Empty 说明 `TextTertiary .45` 在灰底 3.08:1 仍低（Gallery 搜索/空态已绕开；也许值得改 token 但会影响 antd 对齐，需决策）。
- **Native**：RemoteImage loaded 态受无外网环境限制；`ant/Link` 等残余若回执未提可核对 `.audit/round3/native/receipt.md`。
- **其它**：所有视觉/无障碍结论基于 Tester/像素/访问树，未做真实读屏器/触屏/RTL/非 100% 缩放验收。
- 动效：§7 全部未做（用户最后强调）。

---

## 9. 文件/目录速查

- 仓库根：`E:\Project2026\mygo-antdesign`；ignore：`.audit/`（探针/回执/截图，不提交）。
- 文档：`docs/design/20-ui-ux-audit-v2.md`（待重写）、`06`、`07`、`11`、`16`、`01`、`02`、`15`，`README.md`，`README.zh-CN.md`，`AGENTS.md`，`CHANGELOG.md`，`docs/articles/ant-design-for-go.md`，`docs/guides/faq.md`。
- 测试入口：`go test ./ant -count=1`（约 6–14s）；`go test ./samples -run '^TestControlScreenshots$'` 全量较慢；`go test ./gallery -count=1`；`go test ./tools/docsite -count=1`；`go run ./internal/check`；`golangci-lint run ./...`。
- 之前运行产出的日志：`.audit/r3-ant-test2.log`、`.audit/r3-gallery-test.log`、`.audit/r3-ant-test.log`（旧状态，仅参考）。
- 用户截图原路径：`C:\Users\5001494\.dsh\attachments\v1\objects\fa\faca15079dd0e0f6900792faab9ded7121856a2d5156e4dc6f1650d1689a4e37`（无扩展名）；NumberInput 探针图在 `.audit/numprobe/`。
- 代表性子代理回执：`.audit/round3/button/report.md`、`.audit/round3/textinput/receipt.md`、`.audit/round3/native/receipt.md`、`.audit/round3/data/report.md`、`.audit/round3/navigation/verdict.md`、`.audit/round3/gallery-shell/round3-p2-report.md`、`.audit/round3/selection/`、`.audit/round3/forms/`、`.audit/round3/display2/`、`.audit/round3/select/`。

---

## 10. 不要做 / 易踩坑

- **不要用 PowerShell（或 Python）直接改源码/文档**；用 `apply_patch`/`edit`/`write`。只允许 PowerShell 做只读、运行命令、文件复制等。
- 不要改 MyGo 源码，不要升 Go/MyGo 版本；纯 Go、无 cgo；`ant/` 禁裸颜色/间距、文案走 Locale（`internal/check`）。
- 不要用 PowerShell `>` 覆写 `api/*.txt`（DLP 会加密成二进制）；让 apidiff `-w` 自己写。以保证 `api` 文本可读。
- 不要 `git add`/commit/push 直到全量门禁绿；`git add -A` 会包含 untracked 新 PNG（应全部是 1556 基线的一部分）以及本 `handoff.md`。如果不想把 handoff 入库，在最终 commit 前决定是否排除它（用户要求保留此文件供下次阅读，所以大概率保留）。
- 本次有 44 张 **半成品 untracked PNG** 已在 `samples/testdata/golden/controls/`，不要把它们当成新基线；必须按 §4 全量重拍覆盖/清理。
- `git status` 里数字类文件可能因并行工具/字体产生差异，重拍后再看 `git diff --stat`。
- `samples/pages.go` 新增 pageOverrides 均为自然追加；不要再给新示例填显式 Page 导致基础卡排序变化（除非已确认）。当前 106 页/389 片段计数已通过 `TestPagesOnePerControl` / `TestPagesSampleCounts`。
- `samples/input/demo.go` 的 `SearchDemo` 现在有两条 SearchInput（默认 + EnterButton），`MaxLenInputDemo` 有两条 TextInput（含 InputShowCount）；`samples/extrademo` 的 `UploadMultiDemo` 有 `UploadOnReject` 回调调用 `ant.Message`（在 Tester 下只注册不触发）。如果截图/测试受影响，优先看这些新增项。
- 若改 `ant/select_search.go`、`ant/feedback_more.go`、`ant/nav.go`、`ant/pagination.go`、`ant/slider.go` 时，注意 Round 3 已有未提交改动，**千万别 `git checkout`/restore 整个文件**。
- `gofmt -w` 只作用你改的文件；gofmt 输出很可能非空（docs/coverage_test.go 等），最终跑 `gofmt -l .` 确认。

---

## 11. 最后状态快照

- `HEAD`：`f8963ca95acb5530652fd930180854b7085f441d`（`f8963ca`），branch `main`，未 push 任何 Round 3 内容。
- Tracked modified：约 93 个（`ant/` 大量、`gallery/` 5、`samples/` 12、`docs/` 14、`README/AGENTS`、`internal/`、`tools/docsite/coverage_test.go`）。
- Untracked：44 个 PNG + 本 `handoff.md`（另有 `.audit/**` 被 ignore）。
- 所有子代理已 inactive；`audit-motion` 0 文件改动、仅回执（§7）。
- Goal 状态：`pause`（可由接续者 resume）；**任务未完成**。
