# 11 · antd 6.7.2 一致性审核台账

> **版本说明（v1.0 时期记录）**：本文记录 v1.0（MyGo v0.11.1 即时模式）期间对照 antd 6.7.2 的逐控件审核，
> 视觉/交互结论仍适用；表中「API」列的 `Foo(c, …)`、`&state` 指针绑定为 v1 签名，v2 的构造函数不再接收
> context、状态改为 `*ui.Signal[T]` / `*ui.Set[K]`（见 [15 v2 迁移](15-v2-migration.md)）。
> 移动端控件按 antd-mobile v5.43.0 规范单独规划，见 [16 移动端](16-mobile.md)（不在本文审核范围）。

> **v2 深度审核更正（2026-12-25）**：2026-12-24/25 用 antd 6.7.2 文档 + 源码对 v2 全控件与全示例做了第二轮逐项审核。本文中以下 v1.0 时期的结论**已过时或与实现不符**，一律以 [20 · v2 全控件与 Gallery 深度审核](20-ui-ux-audit-v2.md) 与当前实现为准：
>
> - **ToggleGroup（§4 第 127 行）**：antd 6.7.2 `Radio.Group` 的 `buttonStyle` 默认是 `outline`——`buttonCheckedBg = colorBgContainer`、选中用 `colorPrimary` 文字与描边，不是「主色实底 + 白字」；仅 `-group-solid` 才是实底。本库与示例已按默认 outline 实现 / 更正。`Toggle` 单按钮是主色实底 + 反色文字（单按钮开关，与连体组不同），其 godoc 也已改为实底。
> - **Title（第 83 行）**：H1–H5 行高按 antd `lineHeightHeading1–5` 为 46 / 38 / 32 / 28 / 24px（相对字号 1.2105 / 1.2667 / 1.3333 / 1.4 / 1.5）；不是一档 1.4。旧实现 H1–H3 偏大，v2 已用 `FixedLineHeight` 精确对齐。
> - **Table size（第 148 行）**：`large = 16×16`、不传为默认 `16×16`、`middle = 12×8`、`small = 8×8`；不是「16 / 12 / 8」按档位一一对应。行悬停 / 排序底色 / 汇总行等也在 v2 重新对齐。
> - **Hyperlink / Link（第 147 行）**：v2 的 `ant.Link` 点击一律交系统浏览器（`c.OpenURL`），**不承诺应用内 Router 跳转**——MyGo 1.0 已移除 `c.Router()`；站内导航请用原生 `ui.Link` 或 `OnClick`。示例文案与 godoc 已更正。
> - **Masonry（第 145 行）**：实现是把条目按 `i % cols` 轮流放入各列、顶部对齐，**不是**按最短列均衡；示例文案与独立示例已更正。
> - **Accordion（第 142 行）**：本库 `ant.Accordion` 的各项**独立开合**（与 `Collapsible` 同机制），并非「同一时刻只展开一项」的互斥手风琴；需要互斥请在业务层控制展开 key。
> - **Collapsible / Accordion 动效**：旧示例声称有展开动画但实现硬切；v2 已补 200ms 高度 + 透明度过渡（与 `ant.Collapse` 共用 Show + Enter/Exit 机制），并有中间帧回归测试。
> - **Split / Splitter（第 103 行）**：实际为 MyGo 引擎绘制的 1px `colorBorder` 分隔线，hover / drag 变主色；antd 6.7.2 是 2px 分隔条、hover 走 `controlItemBgHover → controlItemBgActive → controlItemBgActiveHover`。MyGo `ui/split.go` 无宽度/颜色 API，读屏名硬编码 "Divider"，**引擎限制**（已在本库 godoc 登记并加 SKIP 守卫）；并非「颜色行为已与 antd 接近」。
> - **Anchor（第 155 行）**：实际是左侧 2px 轨道 + 22px 墨条、行高 30px，没有「右侧指示条」或缩进层级；当前项用 `AccessCurrent(CurrentLocation)`（aria-current），点击 / 回车都会更新。示例为「概览 / 明细 / 设置」等页面样例，不是「基本 / 宽度」。
> - 其余未清项（如 List 末行 1px 底边、Tree 选中语义、Slider 控件级值气泡、Transfer 全选/反选下拉等）与 P2 backlog 见 20 §6，不把本文旧结论当作当前状态。

> 目标：对每一个控件及其 Gallery 示例做四项审核——① 是否符合 antd 6.7.2 规范；
> ② 示例是否覆盖官网 component 示例的全部状态；③ Go API 是否简单易用；④ 整体样式 / 字号是否一致。
> 本文件是审核的**唯一进度真源**：每审完一个控件就更新对应行，并追加「轮次记录」。

## 1. 规范来源（审核依据）

| 资料 | 用途 | 取用方式 |
| --- | --- | --- |
| antd 6.7.2 组件文档（示例 / API / Token 表） | 示例清单、API 语义、组件 Token 默认值 | `https://ant-design.antgroup.com/components/<name>-cn.md`（ant.design 镜像的 markdown 源） |
| antd 6.7.2 源码（`es/**`） | 状态色 / 度量的精确规则，不再凭记忆 | `https://unpkg.com/antd@6.7.2/es/...`，如 `button/style/variant.js`、`theme/util/alias.js` |
| `@ant-design/colors` `generate(base,{theme})` | 预设色板亮 / 暗各 10 阶 | 本机 `npm i @ant-design/colors` 后 `node -e` 计算，结果固定在 `ant/palette.go` |
| 官网组件总览 | 侧栏分类与控件名 | `https://ant.design/components/overview-cn` |

**v6 相对 v5 的视觉结论**：v6 是技术升级（CSS 变量化、DOM 调整），seed Token 不变
（`borderRadius 6`、`controlHeight 32`、`fontSize 14`、主色 `#1677ff`），因此 v5 的视觉规范在 v6 继续有效。
影响本库的 v6 变化只有：`size` 枚举统一为 `large | medium | small`（6.3）、Tag 去掉尾部外边距、
弹层蒙层默认不模糊（6.3）、以及一批 API 改名（见 §3）。

## 2. 全局 Token 审核（对应目标 ④）

以 `es/theme/themes/{seed,default/colors,dark/colors,shared/genColorMapToken,shared/genRadius}.js`
与 `es/theme/util/alias.js` 为准，逐项核对 `ant/preset.go`、`ant/bridge.go`、`internal/style.go`、`internal/metrics.go`：

| 项目 | antd 6.7.2 | 审核前 | 结论 / 修复 |
| --- | --- | --- | --- |
| colorPrimary / Success / Warning / Error（亮 / 暗） | `#1677ff`/`#1668dc`、`#52c41a`/`#49aa19`、`#faad14`/`#d89614`、`#ff4d4f`/`#dc4446` | 一致 | ✅ |
| colorText / Secondary / Tertiary / Quaternary | 0.88 / 0.65 / 0.45 / 0.25（暗色白系同比例） | 0.88 / 0.65 有；Tertiary 缺；禁用色用 `Text.Alpha(0.25)`（暗色偏暗） | 🔧 新增 `internal.TextTertiary/TextQuaternary`，禁用 / 占位色改为按 Ink 叠层 |
| colorFill 四级 | 0.15 / 0.06 / 0.04 / 0.02（暗 0.18 / 0.12 / 0.08 / 0.04） | `SurfaceHover` 0.06、`SurfacePressed` 0.12，偏重 | 🔧 `SurfaceHover = FillTertiary`、`SurfacePressed = FillSecondary`；新增 `internal.Fill*` 四级 |
| colorBgContainerDisabled | = colorFillTertiary | 亮 0.04 / 暗 0.04 | 🔧 暗色改 0.08 |
| colorBorder（暗） | `#424242` 实色 | `rgba(255,255,255,0.15)`（叠底后 ≈ #343434） | 🔧 改 `#424242` |
| colorBgElevated（暗） | `#1f1f1f` | 无槽位，浮层用容器色 | 🔧 新增 `internal.BgElevated`（待各浮层控件采用） |
| colorSplit | 亮 `rgba(5,5,5,0.06)` / 暗 `rgba(253,253,253,0.12)` | 各控件自算 | 🔧 新增 `internal.SplitColor`（待 Divider / Table 采用） |
| 主色 hover / active 阶 | 亮 hover = 色板 5（提亮）、active = 7；暗 hover = 7（更亮）、active = 5 | MyGo `WithAccent` 亮色 hover **加深**（相反） | 🔧 `bridge.go` 覆盖 `AccentHover/AccentPressed` 为色板值 |
| Success / Warning 的 Hover | 色板 4（非 5） | 色板 5 | 🔧 `HoverColor` 对绿 / 金取色板 4 |
| 浅底 / 描边色阶（colorXxxBg / BgHover / Border） | 色板 1 / 2 / 3；暗色主色 Bg = Border | 各控件用 Mix 估算 | 🔧 新增 `ant/palette.go`（7 色亮暗两套精确色板 + `BgColor/BgHoverColor/BorderColor/SelectionBg`） |
| 选中项底色 controlItemBgActive | colorPrimaryBg（亮 `#e6f4ff` / 暗 `#15325b`） | 主色 10% 混合（暗色过暗） | 🔧 `ant.SelectionBg` 取色板 1 号，7 处调用点迁移 |
| 键盘焦点环 | `outline: 3px solid colorPrimaryBorder`，offset 1 | 2px、55% 主色 | 🔧 `Focus = colorPrimaryBorder`，宽 3、偏移 1 |
| 圆角 | middle 6 / small 4（borderRadiusSM）/ large 8（borderRadiusLG） | 三档都用全局 6 | 🔧 新增 `internal.ControlRadius`（完整复刻 genRadius） |
| 控件高度 | 32 / 24 / 40 | 一致 | ✅ |
| 按钮横向内边距 | medium / large 16、small 8（含 1px 描边） | 16 / 12 | 🔧 `internal.ButtonPaddingX`（15 / 7 + 描边） |
| 输入类横向内边距 | medium / large 12、small 8 | 16 / 12 | 🔧 `internal.InputPaddingX`（11 / 7 + 描边），Input / Select / Combobox / DatePicker 迁移 |
| 字号 | 基准 14，LG 16，SM 12；最小 12 | 一致（`FontText` 下限 12） | ✅ |
| 预设色暗色基色 | purple `#642ab5`、geekblue `#2b4acb`、cyan `#13a8a8` | 亮暗同值 | 🔧 `ant.PresetColor(t, Preset)` 按主题取值 |

## 3. v6 API 命名对照（对应目标 ③）

Go API 的命名尽量贴 antd 6.7.2 的属性名，减少熟悉 antd 的使用者的心智负担。
审核每个控件时核对此表：

| antd 6.7.2 | 旧名（已废弃） | 本库约定 |
| --- | --- | --- |
| `size="medium"` | `middle` / `default` | 常量 `Middle`（保留），新增 `Medium` 别名；文档写 medium |
| Alert `title` / `closable` | `message` / `closeText` / `onClose` | `AlertTitle` / `AlertClosable` |
| Notification / Message `title` | `message` | 选项名 `Title` |
| Space / Flex / Splitter `orientation` | `direction` | 选项名 `Vertical()` 保持（Go 惯例），文档注明 orientation |
| Steps `orientation` / `titlePlacement` / `type="dot"` | `direction` / `labelPlacement` / `progressDot` | 按新义命名 |
| Timeline `mode=start\|end`、`placement`、`content` | `left\|right`、`position`、`children` | 按新义命名 |
| Divider `orientation` | `type` | `Vertical()` 保持，文档注明 |
| Progress `size` / `railColor` | `strokeWidth` / `trailColor` | 选项名 `Size` / `RailColor` |
| Spin `description` | `tip` | `SpinTip` → 增加 `SpinDescription` 别名 |
| Drawer `size` | `width` / `height` | `DrawerWidth` → 增加 `Size` 别名 |
| Statistic.Timer | Statistic.Countdown | — | 📝 不单独提供：调用方随计时更新绑定的显示值即为倒计时（v2 用信号），`Statistic` 保持纯展示 |
| FloatButton `description` | `content` | 选项名 `FloatDescription`（原 `FloatContent`，1.0 定稿时按 v6 改名） | ✅ |
| Transfer `actions` | `operations` | 内置 ▶ / ◀ 移动按钮，不提供自定义操作列（需要时后续以 `TransferActions` 追加） | 📝 |

## 4. 逐控件台账

状态：⏳ 待审核 · 🔧 已修复（本轮）· ✅ 审核通过 · 📝 有记录的差异（不修或待后续）

> 行内「发现 / 修复」列记录的是**审核当时**（1.0 定稿改名前）的控件页名与选项名
> （如 `Splitter*`、`Hyperlink`、`AvatarEl`、`MenuItemData`、`WithIcon`）；现行名对照见
> `docs/design/08-migration.md` §6，已删除的控件（`SearchField` / `Stepper`）见对应 ❌ 行。

| 分类 | 控件页 | 片段 | 状态 | 发现（规范 / 示例 / API / 样式） | 修复 |
| --- | --- | --- | --- | --- | --- |
| 通用 | Title | 2 | 🔧 | 规范：H2 字号 29（antd fontSizeHeading2 = 30）；无行高（MyGo 默认 1.33，antd 标题 1.4 / H5 1.5）。示例：与 Paragraph 页重复的「标题」「标题级别」两卡内容相同。API：`Title(c, s, level)` 简洁 ✅ | H2 → 2.14rem（30px）；按级别设行高；示例去重，标题页改为 antd「标题组件」（h1–h5 Ant Design） |
| 通用 | Paragraph | 3 | 🔧 | 规范：正文行高用 MyGo 默认 1.33（antd 1.5715）；secondary 用 0.65 文字色（antd colorTextDescription = 0.45）；mark 底色用 Warning 24% 透明度（antd gold-2 #ffe58f）；缺 success / warning / danger / disabled 类型。示例：缺 文本类型、可复制、省略号（antd 三个独立 demo）。API：缺 copyable / ellipsis / type | 行高 1.5715；secondary → TextTertiary；mark → `BgHoverColor(Warning)`（gold-2）；新增 `TextSuccess/TextWarning/TextDanger/TextDisabled/Type`、`Copyable/CopyText`（悬停出现复制按钮，3 秒「复制成功」）、`Ellipsis(rows)`；示例按 antd 重排为 基本 / 文本与超链接组件 / 可复制 / 省略号 |
| 通用 | Code | 1 | 🔧 | 规范：底色 / 描边 / 圆角 / 内边距为估算值（antd 字面量 rgba(150,150,150,0.1) / rgba(100,100,100,0.2) / 3px / 0.2em 0.4em），字号 0.86（antd 85%）；非等宽字体（antd fontFamilyCode）。示例：缺键盘样式（kbd）与代码块（pre）。API：缺 `Keyboard` / `CodeBlock` | 精确复刻 code / kbd / pre 三种重置样式（`internal.CodeBg/KeyboardBg/CodeBorder`，Consolas 等宽）；新增 `Keyboard`、`CodeBlock`；示例改为「行内代码与代码块」 |
| 通用 | Button | 12 | 🔧 | 规范：① 禁用态用 MyGo 半透明置灰，非 antd 配色；② loading 态未降透明度（antd 0.65）且 spinner 恒为主色（实底上蓝底蓝图）；③ 彩色描边按钮 hover 出浅底（antd 底色不变）；④ 文字按钮 hover 用灰底（antd 彩色文字按钮出对应浅底）；⑤ 默认实底是灰（antd `colorBgSolid` 黑 / 暗）；⑥ 小号圆角 6（antd 4）、大号 6（antd 8）；⑦ 小号内边距 12（antd 8）；⑧ 两个汉字未插空隙（antd autoInsertSpace）；⑨ 链接 hover 用色板 5（antd colorLinkHover = 色板 4）。示例：缺 按钮图标 / 图标位置 / 不可用（全类型）/ 加载中（点击进入）/ 危险按钮 / 幽灵 / Block / 自动插入空格；状态示例把危险 / 禁用 / 加载混在一张卡片。API：缺 icon / shape / ghost / iconPlacement / autoInsertSpace。样式：见规范项 | `ant/button.go` 重写：禁用配色 `buttonDisabled` + `DimDisabled(false)`；loading `Opacity(0.65)` + 同色 spinner；`buttonPalette2` 按 6.7.2 `variant.js` 逐条复刻；`ButtonPaddingX` / `ControlRadius`；autoInsertSpace（letter-spacing 0.34em + 负外边距，文本节点完整）；新增 `WithIcon` / `Shape` / `Ghost` / `IconPlacement` / `AutoInsertSpace`；示例扩至 12 个 |
| 布局 | Divider | 6 | 🔧 | 规范：线色用 colorBorder #d9d9d9（antd colorSplit，亮 ≈ #f0f0f0，浅一档）；带文字时上下留白 24（antd 16）、文字 14px（antd 16px / 500 / 标题色，plain 才是正文样式）、线与文字用 Gap 12（antd 文字左右 1em 内边距）、靠左 / 靠右近端线占 10%（antd 5%）；垂直线撑满行高（antd 0.9em 垂直居中）；缺点线变体与 size 档。示例：缺 间距大小 / plain / 变体，与 antd 六个 demo 不对应。API：`DashedDivider` / `WithText` / `TextLeft…` 尚可，缺 `Plain` / `DividerSize` / dotted | 线色改 `internal.SplitColor`；按 antd 重排度量；新增 `Plain`、`DividerSize(Small/Middle/Large)`、`DottedDivider` / `DividerVariantOf`（点线用 Draw 逐点绘制，MyGo 无 dotted 描边）、`DottedVerticalDivider`；垂直线 0.9em 居中；示例改为 antd 六个 demo |
| 布局 | Space | 8 | 🔧 | 规范：三档间距 8 / 16 / 24 与默认 center 对齐 ✅。示例：缺 换行（wrap）与 紧密组合（Space.Compact，antd 多个 demo 依赖它）；「大间距 / 撑满」两张与基础重复。API：`Gap(SpaceSize)` 与 `FlexGap(units)` 取值类型不一致（一个枚举一个单位数），`SpaceVertical` 等 ✅ | 新增 `SpaceWrap`、`SpaceCompact(c, items...)`（首尾圆角 + -1px 重叠描边）；示例补 基础间距 / 自动换行 / 紧密组合 |
| 布局 | Flex | 5 | ✅ | 规范：vertical / justify / align / gap / wrap / flex 均已覆盖，度量随密度 ✅。示例覆盖 antd 的 排列方向 / 对齐 / 间距 / 换行 / 占比 📝 antd `gap` 预设 small/middle/large 未提供（用 FlexGap 单位数表达） | — |
| 布局 | Grid | 7 | 🔧 | 规范：原 `Grid(c, cols)` 只是等宽网格，antd Grid 是 24 栅格 Row/Col（span / offset / gutter / justify / align / wrap）。示例：缺 基础栅格 / 区块间隔 / 左右偏移。API：缺 Row / Col | 新增 `Row`（RowGutter / RowJustify / RowAlign / RowWrap）与 `Col(c, span)`（ColOffset）；`Grid` 保留为等宽简化版并在注释中指引用法；示例补 基础栅格 / 区块间隔 / 左右偏移。📝 响应式断点（xs/sm/md/lg/xl）无对应物（MyGo 无媒体查询） |
| 通用 | FloatButton | 2 | 🔧 | 规范：原实现是 48px 主色圆钮 + 文字；antd 是 40px（controlHeightLG）、默认白底描边 + 二级阴影（type=default）、primary 才是主色，图标 18px，文字仅 square 可带且 12px，位置右 24 / 下 48。示例：缺 类型 / 形状 / 描述 / tooltip / BackTop。API：`FloatButton(c, label, onClick)` 用文字当图标，与 antd 的 icon/content 模型不符 | 重写：`FloatButton(c, opts...)` + `FloatIcon / FloatDescription / FloatPrimary / FloatShape / FloatTooltip / FloatOnClick / FloatOffset / FloatDisabled`，复用 Button 色板与禁用配色；新增 `BackTop`；示例改为 基本 + 类型 + 形状 + tooltip、回到顶部。📝 菜单模式 Group（trigger/placement）与 badge 待后续 |
| 布局 | Splitter | 2 | ✅ | 规范：基于 MyGo 原生 Split——1px colorBorder 分隔线，悬停 / 拖拽变主色（antd Splitter 为 2px colorSplit 分隔条、悬停 colorPrimaryHover，并带可折叠图标）；分隔线由引擎绘制，宽度不可配，颜色行为已与 antd 接近。示例 ✅（基本 / 三栏）。API ✅ | — |
| 其他 | Affix | 3 | ✅ | 规范：纯定位控件（Sticky Top / Bottom），无视觉样式；原仅提供吸顶。示例：缺吸底。API：`Affix(c, top, fn)` ✅ | 新增 `AffixBottom`（antd offsetBottom）与「固定底部」示例 |
| 布局 | SplitterPercent | 1 | ✅ | 同 Splitter。示例 ✅。API ✅ | — |
| 布局 | SplitterVerticalPercent | 1 | ✅ | 同 Splitter。示例 ✅。API ✅ | — |
| 布局 | SplitterVertical | 1 | ✅ | 同 Splitter。示例 ✅。API ✅ | — |
| 导航 | Breadcrumb | 4 | 🔧 | 规范：原实现直接用 MyGo `ui.Breadcrumbs`：「>」箭头分隔符、末项加粗、项带内边距；antd 是「/」文字分隔符（两侧 8px）、项 45% 文字色、末项正文色常规字重、链接悬停变正文色并出 4px 圆角浅底。示例：缺 图标 / 分隔符 / 下拉菜单。API：`Breadcrumb(c, []string, chosen)` 无法表达图标、链接、菜单 | 按 antd 重写：`BreadcrumbItem{Title, Icon, Href, Menu, OnClick}` + `BreadcrumbSeparator` / `BreadcrumbOnClick`；`Breadcrumbs(c, []string, chosen)` 保留旧签名作为兼容入口（字符串项 + 点击设置下标）；示例改为 基本 / 带有图标的 / 分隔符与下拉菜单 |
| 导航 | Tabs | 8 | 🔧 | 规范：线型页签只有上内边距 12（antd 上下各 12，小 8 / 大 16），导航底线用 colorBorder（antd colorBorderSecondary），无按下态；卡片页签高 32（antd 40，小 32 / 大 48）、圆角 6（antd 8）、页签间无缝（antd 2px）、描边色同上。示例：缺 图标 / 禁用 / 竖向 / 大尺寸。API：`[]string` 无法表达图标与禁用项，无竖向页签 | 按 antd tabs/style 重写（新文件 tabs.go）：线型 / 卡片度量与色阶（悬停 colorPrimaryHover、按下 colorPrimaryActive、禁用 colorTextDisabled）；新增 `TabItem{Label, Icon, Disabled}` + `TabsItems`（`Tabs` 保留字符串签名）、`TabsVertical`（左侧竖向页签，右缘 2px 指示条）；新增 `internal.BorderSecondary`；示例补 图标与禁用 / 竖向页签 / 大尺寸页签 |
| 导航 | Dropdown | 3 | 🔧 | 规范：原实现直接用 MyGo `ui.MenuButton`（系统原生按钮 + 原生菜单），与 antd 的「default 按钮 + 下拉箭头 / 悬停弹出 / 32px 菜单项 / 危险项红字浅红悬停底 / 禁用项 25%」均不一致。示例：基本 / 禁用 / 禁用菜单项 ✅。API：无触发方式、无自定义触发按钮、菜单项无图标 | 自绘：触发器为 `Button` + `Down` 箭头，`PopoverBase` 浮层内自绘菜单（`internal.PopupPanel`），默认悬停触发（移开 150ms 关闭），`DropdownTrigger("click")` / `DropdownButton(opts...)` / `MenuItemData.Icon` 新增；测试改用浮层元素点击 |
| 导航 | Pagination | 6 | 🔧 | 规范：选中页为主色实底白字（antd 6.7.2 为容器底色 + 主色描边 + 主色文字 + 600 字重，悬停取 hover 阶）；非选中项悬停出主色描边（antd 为 colorBgTextHover 灰底、按下 colorBgTextActive，无描边）；箭头页悬停出主色描边（antd 同样是灰底）；省略号「…」次要色（antd「•••」禁用色）；禁用态文字用 0.65（antd colorTextDisabled 0.25，选中页描边 colorBorder + 底色 colorFill）。示例：基本 / 选项 / 禁用 / 快跳 / 大总数 ✅ 齐全。API：`Pagination(c, &page, total, opts...)` ✅ | 页码项 / 箭头页 / 省略号 / 禁用态全部按 antd pagination/style 重做 |
| 导航 | Sidebar | 5 | 🔧 | 规范：原实现包装 MyGo 原生 Sidebar（28px 条目、无圆角选中底、选中底为主色 12% 混合）；antd Menu inline 为 40px 条目、左右 4px 外边距、圆角 8、内边距 16（分组内 28）、选中 colorPrimaryBg + 主色字、悬停 colorBgTextHover、分组标题 14px/45%、右缘 1px colorSplit。示例：覆盖基本 / 宽度 / 图标 / 折叠分组 / 双分组 ✅。API：`Sidebar(c, &sel, fn)` + `SidebarItem / SidebarItemWithIcon / SidebarSection` ✅ | 自绘为 antd Menu inline 度量与配色；`SidebarSection` 的 open 可折叠分组（箭头随开合切换）。📝 自绘版不提供上下方向键在条目间移动（MyGo Sidebar 原生行为），条目仍可 Tab 聚焦、Enter 选择 |
| 导航 | Steps | 8 | 🔧 | 规范：原实现是 antd v5 样式——标题在图标下方、完成态为实心主色圆 + 白勾、当前态浅底加描边；antd 6.7.2 默认标题在图标右侧（titlePlacement="horizontal"）、详情在标题下方、标题 16px/600；完成 / 当前态图标为 colorPrimaryBg 浅底 + 主色字（outlined 变体白底主色描边），等待态 colorFillTertiary 底 + 0.65 文字、标题 0.45；连接线等待态用 colorBorder（antd colorTextDisabled）、点状 2px；错误态浅红底红叉、标题红。示例：缺 详情 / 副标题 / 自定义图标 / 可点击 / 进度 / outlined；API：`[]string` 无法表达详情、图标、显式状态 | 按 steps/style 重写（新文件 steps.go）：`StepItem{Title, Content, SubTitle, Icon, Status, Disabled}` + `StepsItems`（`Steps` 保留字符串签名）；新增 `StepsOnChange`（可点击）、`StepsTitleVertical`、`StepsStatusError`、`StepsOutlined`、`StepsPercent`；点状 / 竖向按 antd 度量重做；示例改为 基本用法 / 可点击 / 竖直方向 / 步骤运行错误 / 带图标 / 标签放置位置与进度 / 点状步骤条。📝 导航式（navigation）与内联（inline）步骤条待后续 |
| 数据录入 | Input | 12 | 🔧 | 规范：无悬停描边（antd 悬停 colorPrimaryHover）；聚焦描边用 colorPrimary + 12% 光环（antd colorPrimaryHover + controlOutline 10%）；禁用态靠 MyGo 半透明置灰（antd 为 colorBgContainerDisabled 底 + colorTextDisabled 字 + colorBorder，且描边不应被淡化）；清除图标用 0.65 文字色且悬停出灰底（antd colorIcon 0.45，悬停 colorIconHover，无底色）；无前置 / 后置标签、无校验状态。示例：缺 前置/后置标签、校验状态。API：缺 AddonBefore/After、InputError/Warning | 悬停描边、聚焦 1px 状态色 + 2px 10% 光环、禁用配色自绘（`DimDisabled(false)`）、清除图标色阶；新增 `AddonBefore / AddonAfter`（经 SpaceCompact 首尾相接）、`InputError / InputWarning`；示例补 前置/后置标签、校验状态 |
| 数据录入 | TextArea | 6 | 🔧 | 规范：聚焦为 2px 粗描边（antd 1px colorPrimaryHover + 2px 光环）；无悬停 / 状态描边；禁用靠置灰；无字数统计。示例：缺 showCount。API：缺 `ShowCount` | 复用 inputFrame 的状态 / 焦点逻辑；新增 `ShowCount`（右下角「当前 / 上限」，45% 文字色）；示例补 字数统计 |
| 数据录入 | SearchInput | 2 | 🔧 | 规范：搜索按钮为裸 ButtonBase（无悬停 / 按下色阶、无禁用配色），与输入框的拼接靠手工去边框。示例 ✅。API ✅ | 改为 SpaceCompact + 按钮复用 Button solid 色板（悬停 / 按下 / 禁用） |
| 数据录入 | NumberInput | 4 | 🔧 | 规范：聚焦描边 12% 光环（antd 10%）且无悬停描边、禁用靠置灰。示例 ✅ | 与 Input 的悬停 / 聚焦 / 禁用逻辑统一 |
| 数据录入 | DateInput | 4 | ✅ | 规范：包装 MyGo 原生 DateInput（32px、白底、日历图标、弹出日历面板），面板观感与 antd 日期面板一致（周头次要色、选中主色实底）；日期格式跟随 `mygo.App.Region` / `Locale`（系统区域，zh-CN 下为 2026/11/27），非控件本身决定。示例 ✅。API ✅ | — |
| 数据录入 | TimeInput | 3 | ✅ | 同 DateInput：时间格式跟随系统区域（zh-CN 为 24 小时制）。示例 ✅。API ✅ | — |
| 数据录入 | Form | 10 | 🔧 | 规范：帮助文字用 0.65 文字色（antd extra / help 为 12px colorTextDescription 0.45）；FormItem 校验失败不会把错误描边传递给内部控件（antd validateStatus="error" 传递）。示例 ✅（基本 / 布局 / 校验 / 依赖 / 动态增删）。API：`Form / FormItem / FormItemRequired / FormItemValue / FormItemRules / FormItemDepends` ✅ | 帮助文字改 0.45；新增 FormItem → 控件的错误态传递（Input / TextArea / Select / NumberInput 在失败的 FormItem 内自动显示错误描边） |
| 数据录入 | Autocomplete | 3 | ✅ | 规范：触发器复用 inputFrame（悬停 / 聚焦 / 禁用已随 Input 对齐），候选浮层为 antd 菜单样式。示例 ✅（基本 / 过滤 / 禁用）。API ✅ | — |
| 数据录入 | SearchField | 0 | ❌ 已删除 | 1.0 定稿：与 SearchInput 重复，一个概念只留一个入口 | — |
| 数据录入 | Stepper | 0 | ❌ 已删除 | 1.0 定稿：与 NumberInput 重复，数值步进统一用 NumberInput + NumberStep | — |
| 数据录入 | Mentions | 2 | ✅ | 规范：@ 触发的候选浮层为 antd 菜单样式，输入框复用 inputFrame。示例 ✅（基本 / 候选）。API ✅ | — |
| 数据展示 | Calendar | 2 | ✅ | 规范：MyGo 原生月历（周头 12px 次要色、选中日主色实底、上下月切换），与 antd Calendar 的日期面板观感一致；antd Card 模式的年 / 月选择头与单元格内容插槽未提供。示例 ✅（基本 / 禁用）。API ✅ | — |
| 数据录入 | TokenField | 1 | ✅ | 规范：标签式输入（回车添加、删除），外框与 Input 一致。示例 ✅。API ✅ | — |
| 数据录入 | EditableText | 1 | ✅ | 规范：就地编辑（Typography.Editable 观感：点击进入编辑、Esc 取消）。示例 ✅。API ✅ | — |
| 数据录入 | DecimalInput | 2 | ✅ | 规范：精确金额输入，外框 / 聚焦已随 Input 对齐。示例 ✅。API ✅ | — |
| 数据录入 | Checkbox | 4 | 🔧 | 规范：原实现直接用 MyGo 原生 `ui.Checkbox`（圆角 6、系统勾形）；antd 为 16px 方块、圆角 4、白勾、悬停未选中描边主色 / 选中底色取 hover 阶、半选为白底灰描边 + 8px 主色方块点（原生为「–」横线）、禁用浅灰底 + 灰描边 + 25% 勾与文字。示例：基本 / 禁用 / 分组 / 半选 ✅。API：`Checkbox(c, &v, label, opts...)` ✅ | 自绘方块（`CheckboxBase` 保留点击 / 空格与 Changed），`CheckboxAll` 同步自绘半选态 |
| 数据录入 | Radio | 3 | 🔧 | 规范：禁用未选中为白底（antd colorBgContainerDisabled 灰底）、禁用选中内点 0.30（antd colorTextDisabled 0.25）、选中悬停不变色（antd 取 hover 阶）、文字禁用色用 0.65（antd colorTextDisabled）。示例 ✅。API：`Radio[T]` 泛型 ✅ | 禁用配色与悬停色阶对齐 |
| 数据录入 | Switch | 5 | 🔧 | 规范：关闭态用 Text 25%（Text 自带 0.88，实际 22%；antd colorTextQuaternary 25%）；无悬停态（antd 关 → colorTextTertiary、开 → colorPrimaryHover）；禁用 / 加载靠 MyGo 50% 置灰（antd opacity 0.65）；滑块无阴影（antd 0 2px 4px #00230b 20%）；无小号尺寸、无轨道内文字。示例：缺 尺寸、文字。API：缺 `SwitchCheckedChildren / SwitchUncheckedChildren`，小号需用 `Size(Small)` | 悬停色阶、0.65 不透明度、滑块阴影；新增 `SwitchCheckedChildren / SwitchUncheckedChildren`（12px 反色文字，关时在滑块右、开时在左）；`Size(Small)` 为 28×16 小号；示例补 轨道文字与尺寸 |
| 数据录入 | Slider | 4 | 🔧 | 规范：手柄 14px（antd 10px，悬停 12px）、已填充段为主色（antd colorPrimaryBorder 浅蓝）、轨道 0.06（antd colorFillTertiary 0.04）、无悬停 / 按下态、禁用手柄用半透明灰。示例 ✅（基本 / 刻度 / 禁用 / 范围）。API ✅ | 按 slider/style token 重做：浅蓝轨道与描边、悬停放大 + colorPrimaryBorderHover、按下 colorPrimary + 20% 光环、禁用实色灰手柄 |
| 数据录入 | Rating | 3 | 🔧 | 规范：原实现直接用 MyGo 原生 Rating（17.5px 星、Warning 橙金色、悬停 60% 透明）；antd 为 20px 星、yellow-6 实心、未选中 colorFillContent 浅灰描边、悬停放大 1.1。示例 ✅。API：`Rating / Rate(c, &v, max, opts...)` ✅ | 自绘（`rateStarPath` + FillPath），`YellowColor` 作为 Token 真源加入 preset.go；📝 自绘版按 slider 语义支持方向键 / Home / End 调节（`role=slider`），星标不各自进入 Tab 顺序 |
| 数据展示 | Segmented | 4 | 🔧 | 规范：选中项带 1px 描边（antd 无描边、仅轻阴影 boxShadowTertiary）、未选中文字 0.65（antd colorText）、项内边距 12（antd 11）。示例 ✅。API ✅ | 选中项去描边改轻阴影、文字色统一、内边距 11 |
| 数据录入 | Select | 13 | 🔧 | 规范：触发器内边距 8（antd 11）、无悬停 / 聚焦描边（antd hover colorPrimaryHover、聚焦 colorPrimary + 2px controlOutline）、箭头 0.65 文字色（antd colorTextQuaternary，悬停 colorTextTertiary）、清除图标悬停出灰底（antd 只变色）；下拉项内边距 8（antd 12）、分组标题 0.65（antd 0.45）、选中项不加粗（antd colorText + 600）。示例 ✅ 齐全（基本 / 多选 / 搜索 / 分组 / 可清除 / 尺寸 / 禁用）。API：`Select(c, &v, options, opts...)` ✅ | 触发器与浮层按 select/style token 对齐（展开态用探针程序核对） |
| 数据录入 | Toggle | 2 | 🔧 | 规范：选中态为主色浅底 + 主色文字（antd Radio.Button 选中态为主色实底 + 白字），未选中无悬停态。示例 ✅（基本 / 禁用）。API ✅ | 选中态改实底 + 白字，悬停取 colorPrimaryHover，未选中悬停主色描边 |
| 数据录入 | RangeSlider | 2 | 🔧 | 规范：原为 MyGo 原生外观（20×16 白色胶囊手柄、主色粗轨）；antd 为 10px 白底 + colorPrimaryBorder 描边手柄、4px colorFillTertiary 轨道 + 浅蓝已选段。示例 ✅（基本 / 禁用）。API ✅ | 拖拽仍由 MyGo RangeSlider 提供，外观用 DrawOver 按 antd 重绘（盖住原生绘制） |
| 数据录入 | ToggleGroup | 2 | 🔧 | 规范：选中项白底主色描边（antd Radio.Button 组选中项为实底 + 白字）。示例 ✅（基本 / 禁用）。API ✅ | 选中项改实底 + 白字 |
| 数据展示 | Tag | 5 | 🔧 | 规范：彩色标签底 / 描边用语义色与容器色按 85% / 60% 混合（antd 为色板 1 号浅底 + 3 号描边，如 success #f6ffed / #b7eb8f），偏深偏饱和；默认底色用 Text 4% 混合（antd colorFillTertiary）；内边距 7（antd 6，含描边 7）；关闭图标随标签色且悬停出底色（antd colorIcon，悬停 colorTextHeading，无底色）。示例 ✅（基本 / 可关闭 / 动态 / 图标）。API ✅ | 底 / 描边改用 palette.go 精确色阶；内边距 6；关闭图标色阶 |
| 数据展示 | Badge | 5 | 🔧 | 规范：计数徽标内边距 6（antd paddingInline 8）、文字用 Surface（antd colorTextLightSolid，暗色主题下应为白）、无 1px 容器色描边；红点 8px（antd 6px）。示例 ✅。API：无 color / overflowCount | 内边距 8、白字、1px 容器色描边；红点 6px；新增 `BadgeColor / BadgeOverflow` |
| 数据展示 | Avatar | 1 | 🔧 | 规范：原实现直接用 MyGo 原生 Avatar（随机淡彩底）；antd 默认为 colorTextQuaternary 灰底 + 白色首字、圆形，三档尺寸 24 / 32 / 40，可方形（圆角 4）与自定义底色。示例：仅三个文字头像，缺尺寸 / 形状 / 颜色。API：`AvatarEl(c, name, img...)` 无尺寸 / 形状选项 | 自绘（`avatarBuild`）；新增 `AvatarStyled(c, name, opts...)` + `AvatarSize / AvatarSquare / AvatarColor`，`AvatarEl` 复用同一实现；示例补 尺寸 / 方形 / 自定义色 |
| 数据展示 | Card | 6 | 🔧 | 规范：默认带 4% 阴影（antd 默认无阴影，仅 hoverable 悬停出 boxShadowCard）、描边 colorBorder（antd colorBorderSecondary）、圆角 6+2（antd borderRadiusLG）、标题 16px 但行高不足（头部应 56px = 16×1.5 + 16×2）、底部操作栏有额外水平内边距（antd 每项上下 12px 外边距、均分）。示例 ✅（基本 / extra / actions / 无边框 / 小号 / 悬停）。API ✅ | 去默认阴影、描边 / 分隔线改 colorBorderSecondary、圆角 8、头部 16px 24px 内边距、操作栏均分 + 12px 外边距 |
| 数据展示 | Empty | 3 | 🔧 | 规范：描述用 0.65 文字色（antd colorTextDescription），插画 40px（antd 简约插画约 64px）。示例 ✅。API ✅ | 插画 64px、描述 0.45 |
| 反馈 | Result | 2 | 🔧 | 规范：状态图标为浅色圆盘 + 彩色勾（antd 为 72px 实心语义色圆 + 白色字形），标题加粗 600（antd 常规字重）、副标题 0.65（antd colorTextDescription）。示例 ✅（四态 / 带 extra）。API ✅ | 图标改实心圆 + 白字形、标题常规字重、副标题 0.45、图标下 16px 间距 |
| 反馈 | Skeleton | 4 | 🔧 | 规范：占位条颜色随 SurfaceHover（已变为 0.04），antd 为 colorFillSecondary→colorFillTertiary 渐变；条高 12、圆角 6、标题 / 头像 / 段落形态已有，呼吸动画已有。示例 ✅（基本 / 头像 / 组合 / 动画）。API ✅ | 占位色改 colorFillSecondary |
| 数据展示 | Statistic | 5 | 🔧 | 规范：标题 12.6px 0.65（antd 14px colorTextDescription）、数值 26px（antd 24px）、前缀 16px / 后缀 12.6px（antd 均为 14px colorText）。示例 ✅（基本 / 前后缀 / 格式化 / 趋势）。API ✅ | 标题 14px/0.45、数值 24px/600、前后缀 14px colorText |
| 数据展示 | Descriptions | 7 | 🔧 | 规范：单元格内边距 8px 12px（antd 8px 16px）、标签 0.65 文字色（antd colorTextTertiary）、值加粗 500（antd 常规字重）、标签列固定 72px 导致三字标签折行、圆角 6+2。示例 ✅（基本 / 多列 / 带边框 / 标题）。API ✅ | 内边距 16、标签 0.45、值常规字重、标签列最小宽随内容、圆角 8 |
| 数据展示 | Timeline | 4 | 🔧 | 规范：节点为 10px 实心色点（antd 6 为 10px 白底 + 2px 语义色描边的空心点）、连接线 1px colorBorder（antd 2px colorSplit）、描述 0.65（antd colorTextDescription）、待办点描边 colorBorder；antd 6 的 Timeline 是 type="dot" 的 Steps，未指定 color 的节点一律主色（此前误把非末项画成灰色）。示例 ✅（基本 / 颜色 / 待办 / 自定义）。API ✅ | 节点改空心描边、连接线 2px colorSplit、描述 0.45；默认色统一主色 |
| 数据展示 | Collapse | 4 | 🔧 | 规范：头部固定 44px 高、文字 500 字重、箭头 16px 次要色（antd 内边距 12px 16px、常规字重、箭头 12px 正文色）、无悬停底色。示例 ✅（基本 / 手风琴 / 幽灵 / 默认展开）。API ✅ | 头部内边距制、常规字重、箭头 12px 正文色、悬停 colorBgTextHover |
| 数据展示 | List | 3 | 🔧 | 规范：行分隔线 colorBorder（antd colorSplit）。示例 ✅（基本 / 选中 / 多选）。API ✅ | 分隔线改 colorSplit |
| 数据展示 | Image | 2 | ✅ | 规范：图片 / 占位 / 预览（点击放大模态）已有。示例 ✅（基本 / 预览开关）。API ✅ | — |
| 数据展示 | Collapsible | 1 | ✅ | 规范：折叠块（无卡片外框的 Collapse），已有展开 / 收起动效。示例 ✅。API ✅ | — |
| 数据展示 | Accordion | 1 | ✅ | 规范：手风琴（同一时刻只展开一项）。示例 ✅。API ✅ | — |
| 数据展示 | Meter | 1 | ✅ | 规范：电平条（MyGo 原生 Meter，Success → Warning → Danger 分段），非 antd 控件，保留原生。示例 ✅。API ✅ | — |
| 导航 | Anchor | 2 | ✅ | 规范：锚点目录（当前项主色 + 右侧指示条、缩进层级），与 antd Anchor 观感一致。示例 ✅（基本 / 宽度）。API ✅ | — |
| 布局 | Masonry | 1 | ✅ | 规范：瀑布流为 MyGo 原生布局，非 antd 控件；卡片样式已随 Card 对齐。示例 ✅。API ✅ | — |
| 其他 | BorderBeam | 1 | ✅ | 规范：边框流光为装饰效果（非 antd 组件），主题色跟随。示例 ✅。API ✅ | — |
| 通用 | Hyperlink | 1 | 🔧 | 规范：原实现直接用 `ui.Link`：悬停出下划线（antd 6.7.2 `linkHoverDecoration: none`，无下划线）且悬停 / 按下不变色（antd 悬停 colorLinkHover 色板 4、按下 colorLinkActive 色板 7）。示例：仅一条链接，缺禁用态与行内用法。API：无禁用选项 | 改为 Text + RoleLink 自绘：悬停 / 按下色阶、无下划线、保留 Router 内路径跳转与系统浏览器打开；新增 `LinkDisabled`；示例补 行内链接 + 垂直分割线 + 禁用 |
| 数据展示 | Table | 14 | 🔧 | 规范：表头 colorFillAlter + 600 字重、单元格内边距 16 / 12 / 8、选中行 colorPrimaryBg 均已对齐；行分隔线 colorBorder（antd colorSplit）、行悬停 0.02（antd colorBgTextHover 0.06）、非多选表格无行悬停。示例 ✅（14 个：基本 / 排序 / 多选 / 固定列 / 虚拟滚动 / 自定义单元格…）。API ✅ | 行分隔线 colorSplit、行悬停 colorBgTextHover（所有表格） |
| 数据展示 | Tree | 3 | ✅ | 规范：原实现直接用 MyGo 原生 Tree（系统缩进与箭头、无选中态）；antd 6.7.2 为 28px 节点、每层缩进 24、标题胶囊 minHeight 24 / 内边距 0 8 / 圆角 6、悬停 colorBgTextHover、选中 colorPrimaryBg + **colorText**（`nodeSelectedColor: token.colorText`，12-09 全检时按源码更正，旧结论「主色文字」为 antd 4 样式）。示例 ✅。API ✅（`TreeSelected`） | — |
| 数据录入 | Cascader | 2 | 🔧 | 规范：触发器悬停描边 colorPrimary（antd colorPrimaryHover）。示例 ✅（基本 / 禁用）。API ✅ | 悬停描边色阶（triggerBox，同时作用于 DateRangePicker 等） |
| 数据录入 | TreeSelect | 2 | ✅ | 规范：基于 selectCore 触发器，已随 Select 对齐。示例 ✅。API ✅ | — |
| 数据录入 | Upload | 5 | 🔧 | 规范：拖放区白底（antd colorFillAlter 底 + 虚线 colorBorder，悬停描边主色）、拖入态底色用主色混合（antd colorPrimaryBg）、图标 40px（antd 48px）、说明文字 16px ✓ 但提示文字 0.65（antd colorTextDescription）。示例 ✅（基本 / 多文件 / 提示 / 已有文件 / 图片卡片）。API ✅ | 底色 / 悬停 / 拖入态色阶、图标 48px、提示 0.45 |
| 数据录入 | Transfer | 4 | 🔧 | 规范：行首复选框为手绘 16px 圆角 2 方块（antd 圆角 4、悬停主色描边，与 Checkbox 一致）。示例 ✅（基本 / 空 / 可搜索 / 自定义标题）。API ✅ | 行首复选框复用 `checkboxFace` |
| 数据录入 | ColorPicker | 2 | 🔧 | 规范：触发器原为 MyGo 原生 ColorWell（40×24 色块）；antd 为 32px 描边触发器 + 24px 内色块，悬停描边 colorPrimaryHover。示例 ✅。API ✅ | 触发器自绘（PopoverBase 承载 MyGo 取色面板，展开态用探针核对）；📝 面板预设色 / 输入行的精确 antd 度量待后续 |
| 数据展示 | Carousel | 2 | 🔧 | 规范：指示点为 8px 圆点、非当前 colorBorder（antd 16×3 圆角胶囊、非当前 colorTextQuaternary）。示例 ✅（基本 / 两页）。API ✅ | 指示点改胶囊 |
| 数据展示 | QRCode | 2 | ✅ | 规范：码色随主题、留白 16、前景文字与状态（过期 / 刷新）已有。示例 ✅（基本 / 长文本）。API ✅ | — |
| 数据展示 | ColorWell | 2 | ✅ | 规范：取色块为 MyGo 原生（ColorPicker 简化形态），非 antd 独立控件；需要 antd 触发器时用 ColorPicker。示例 ✅。API ✅ | — |
| 反馈 | Alert | 6 | 🔧 | 规范：图标为实心圆底白字（antd 默认为 outlined 图标：语义色圆环 + 勾 / 叉 / 感叹号 / i）、底 / 描边用语义色混合（antd 为色板 1 号 / 3 号）、标题 500 字重（antd 常规）、描述 12px 0.65（antd 14px colorTextDescription）、关闭图标 10px 次要色（antd colorIcon / 悬停 colorTextHeading）。示例 ✅（四级别 / 可关闭 / 描述 / 无图标 / 横幅）。API ✅ | 底 / 描边改色板精确值、outlined 图标、标题常规字重、描述 14px 0.45、关闭图标色阶 |
| 反馈 | Modal | 4 | 🔧 | 规范：内容区上下内边距 8 / 16（antd 内容区统一 20px 24px、头部下 16、底部操作区上 12 下 20）、关闭按钮 20px 无悬停态、图标 10px 次要色（antd 32px、悬停浅底、图标 colorTextTertiary）、标题行高不足。示例 ✅（基本 / 自定义按钮 / 确认对话 / 表单）。API ✅ | 内边距与关闭按钮对齐 antd |
| 反馈 | Message | 2 | 🔧 | 规范：原实现走 MyGo 默认 toast 视口（系统样式、底部）；antd message 为顶部居中白底胶囊（圆角 8、二级阴影、内边距 9px 12px、16px 语义色图标 + 14px 文字）。示例 ✅（基本 / 类型）。API：`Message(c, text, opts...)` ✅ | `Apply` 时安装 antd 样式的 `ToastViewportBase`（与 MyGo 默认视口互斥），所有 ant 应用自动获得；探针程序核对 |
| 反馈 | Progress | 4 | 🔧 | 规范：线形 8px、圆角 100、轨道 colorFillSecondary、文字 14px colorText 均已对齐；status=success / error 时仍显示百分比（antd 以勾 / 叉图标代替）。示例 ✅（线形 / 环形 / 状态）。API ✅ | 状态为 success / error 时显示语义色图标 |
| 反馈 | Drawer | 3 | 🔧 | 规范：标题栏底线 colorBorder（antd colorSplit）、关闭按钮 24px 无悬停态、图标 0.65（antd 32px、悬停浅底、图标 colorTextTertiary）。示例 ✅（基本 / 宽度 / 表单）。API ✅ | 底线 colorSplit、关闭按钮对齐 antd |
| 数据展示 | Tour | 2 | ✅ | 规范：引导卡片为 antd 样式（指示器、标题 / 描述、上一步 / 下一步 / 完成、跳过），遮罩高亮已有。示例 ✅（基本 / 自定义文案）。API ✅ | — |
| 反馈 | Popconfirm | 2 | 🔧 | 规范：标题 13.3px（antd 14px/600）、描述 12.6px 0.65（antd 14px colorTextDescription）、固定宽 224（antd 最小宽 150、随内容）。示例 ✅（基本 / 自定义按钮）。API ✅ | 标题 / 描述字号与色阶、宽度随内容 |
| 反馈 | Spin | 2 | ✅ | 规范：指示器主色、容器加载态与提示文字已有（antd Spin 的四叶指示器用 MyGo Spinner 代替，形态不同但语义一致）。示例 ✅（基本 / 容器）。API ✅ | — |
| 数据展示 | Tooltip | 3 | 🔧 | 规范：内边距 4px 8px、圆角 4（antd 6px 8px、圆角 6）；反色底 / 反色文字已对齐。示例 ✅（基本 / 延迟 / 自定义色）。API ✅ | 内边距 6px 8px、圆角 6。📝 无箭头（MyGo 无头测试无法稳定绘制，见 docs/09） |
| 数据展示 | Popover | 2 | 🔧 | 规范：固定宽 224（antd 最小宽 177、随内容）；标题 / 描述字号同 Popconfirm。示例 ✅（基本 / 嵌套）。API ✅ | 最小宽 177 随内容；标题 / 描述对齐 |
| 其他 | ContextMenu | 1 | ✅ | 规范：右键菜单复用 antd 样式菜单项（悬停浅底、危险项红字）。示例 ✅。API ✅ | — |
| 反馈 | Watermark | 1 | ✅ | 规范：平铺旋转水印、颜色随主题。示例 ✅。API ✅ | — |
| 反馈 | Notification | 4 | 🔧 | 规范：卡片宽 280、内边距 12、圆角 6、带描边（antd 宽 384、内边距 16px 24px、圆角 8、二级阴影、无描边）、标题 13.3px / 描述 12px 0.65（antd 14px/600 与 14px colorTextDescription）、类型图标实心圆底（antd outlined）、关闭图标 0.65。示例 ✅（四类型 / 时长 / 操作）。API ✅ | 度量 / 色阶 / 图标全部对齐 antd |
| 反馈 | Confirm | 1 | ✅ | 规范：Modal.confirm 观感（取消 / 确认按钮、语义图标），已随 Modal 对齐。示例 ✅。API ✅ | — |
| 其他 | Toolbar | 1 | ✅ | 规范：工具条内的按钮为文字按钮（antd 工具条惯例），容器随主题。示例 ✅。API ✅ | — |
| 其他 | SplitButton | 1 | ✅ | 规范：分裂按钮（主操作 + 下拉箭头两段），primary 两段实底 + 1px 分隔，default 描边；非 antd 独立控件，按 antd 按钮规范对齐。示例 ✅。API ✅ | — |
| 其他 | GridView | 1 | ✅ | 规范：网格视图为 MyGo 原生控件，随主题（选中行 colorPrimaryBg）。示例 ✅。API ✅ | — |
| 其他 | CheckboxGroup | 1 | 🔧 | 规范：原实现用 MyGo 原生 CheckboxGroup（系统复选框）；改为自绘——主框为三态自绘复选框（由子项状态推导全选 / 半选 / 未选，点击整组切换），子项用 Checkbox 构建。示例 ✅。API：`CheckboxGroup(c, label, fn)` 不变 | 自绘主框 + 子项登记 |
| 其他 | Markdown | 1 | ✅ | 规范：Markdown 渲染为 MyGo 原生，随主题（文字 / 代码块色阶）。示例 ✅。API ✅ | — |
| 其他 | CodeEditor | 1 | ✅ | 规范：代码编辑器为 MyGo 原生，随主题。示例 ✅。API ✅ | — |
| 其他 | ChartPlot | 1 | ✅ | 规范：坐标图为 MyGo 原生，配色取主题语义色。示例 ✅。API ✅ | — |
| 其他 | RichTextEditor | 1 | ✅ | 规范：富文本编辑器为 MyGo 原生，随主题。示例 ✅。API ✅ | — |
| 其他 | RemoteImage | 1 | ✅ | 规范：网络图片为 MyGo 原生（占位 / 加载态随主题）。示例 ✅。API ✅ | — |
| 其他 | IDE 风格 | 1 | ✅ | 规范：IDE 布局组合示例（侧栏 + 页签 + 编辑器），各组成部分已分别对齐。示例 ✅。API ✅ | — |

## 5. 已记录的全局差异（暂不处理）

- **点击波纹（Wave）**：antd 实心 / 描边按钮点击有扩散波纹；MyGo 无对应动效原语，桌面端 antd（如 Ant Design Avalonia）同样省略，不实现。
- **`href` 按钮**：antd 的 `href` 使按钮成为链接；桌面端用 `ant.Link`，Button 不提供 `Href`。
- **字体族**：antd `-apple-system, Segoe UI, Roboto…`；本库 Windows 显式 `Microsoft YaHei`（避免 DirectWrite 回退宋体），其余平台取系统默认。
- **正文行高**：antd `lineHeight` 1.5715（14px → 22px）、标题 1.4；MyGo `ui.Text` 默认约 1.33 且 Theme 无行高槽位。`ant.Title` / `ant.Paragraph` 已按 antd 设行高，控件内部的 `ui.Text`（按钮、标签等单行文本）保持 MyGo 默认——单行居中文本不受影响。
- **Typography 的 ellipsis 可展开 / 可编辑 / shimmer**：可展开需要「文本是否溢出」的测量接口、shimmer 需要渐变文字动画，MyGo 暂无对应原语；可编辑见独立的 `EditableText` 控件页。

## 6. 轮次记录

- **第 1 轮**：建立台账；完成全局 Token 审核（§2，全部修复项已落地）；审核并修复 Button、Title、Paragraph、Code、Divider（§4）。
  全部截图基线按新 Token / 行高重新生成（暗色描边 / 填充色 / 选中底色 / 焦点环 / 文本行高变化属预期）。
  提交：060f851（Token + Button）、cba54e6（Typography）、771e64e（Divider）。
- **第 2 轮**：审核并修复 Hyperlink、Space、Grid、FloatButton、Affix（Flex 审核通过）；新增 `SpaceWrap / SpaceCompact / Row / Col / AffixBottom / BackTop`，
  FloatButton 改为 antd 的 icon/content 模型。随后审核并修复导航组的 Breadcrumb（按 antd 重写，`BreadcrumbItem` API）、Tabs（度量 / 色阶 / 卡片型 / `TabItem` /
  `TabsItems` / `TabsVertical`）、Pagination（选中页改描边式、灰底悬停、禁用配色）。
- **第 3 轮**：导航组收尾——Steps 按 antd 6 重做（标题在图标右侧、`StepItem` API、outlined / 进度 / 可点击）、
  Dropdown 自绘（悬停触发、浮层菜单、图标 / 危险 / 禁用项）、Sidebar 自绘为 antd Menu inline 度量与配色；
  数据录入组开始：Input / TextArea（悬停与聚焦描边、禁用配色、前置/后置标签、校验状态、字数统计）。
- **第 4 轮**：选择控件——Checkbox 自绘（方块 / 半选 / 禁用）、Radio 禁用配色、Switch（悬停 / 0.65 透明度 / 阴影 /
  轨道文字 / 小号）、Select 触发器与浮层度量、Slider 手柄与轨道色、SearchInput 紧凑组合、NumberInput 描边、Segmented 选中态。
- **第 5 轮**：Form（帮助文字色阶、校验失败 → 控件错误描边传递）、Rating 自绘（20px yellow-6 星）、CheckboxState 与 CheckboxAll 统一；
  DateInput / TimeInput：格式跟随 mygo.App.Region；弹出面板为 MyGo 原生日历（第 14 轮复核为通过）。
- **第 6–7 轮**：Card / Descriptions / Statistic、Avatar（自绘）/ Empty / Result、Timeline / Collapse / List、Alert 均已对齐；
  第 6 轮的两次提交因 GitHub 不可延后到第 7 轮推送成功。
- **第 8–9 轮**：Modal / Drawer / Message（antd 样式 toast 视口）/ Tooltip / Popover / Popconfirm、Table 行色、Tree 自绘（`TreeSelected`）、Upload 拖放区。
- **第 10–13 轮**：Transfer / Cascader / Carousel、Notification / Skeleton、Toggle / ToggleGroup、CheckboxGroup 自绘、ColorPicker 触发器、RangeSlider 重绘；
  其余控件（Stepper / SearchField / DecimalInput / TokenField / EditableText / Calendar / Image / Collapsible / Accordion / Meter / Anchor / Masonry /
  BorderBeam / ColorWell / ContextMenu / Confirm / Splitter 系列 /「其他」组）审核通过并逐行记录。
- **第 14 轮（收尾）**：Splitter / Calendar / DateInput / TimeInput 复核为通过（观感与 antd 一致，引擎级细节差异已记录在行内）；
  真实 Gallery 窗口（computer use）目视核对首页与侧栏，新 Token 体系生效。台账 99 页全部 ✅ / 🔧，无待审核项。


## 7. 交互状态与动效复核（2026-12-19 · antd 6.7.2）

按 `theme/themes/seed.js` 的 motion token（Fast 0.1s / Mid 0.2s / Slow 0.3s；
easeInOut `cubic-bezier(0.645,0.045,0.355,1)`）与各组件 `style/index.js` 的
`transition` / `motion` 逐项复核交互态，修复如下：

- **全局**：`internal/motion.go` 登记 antd 6 精确缓动（EaseCSS / EaseInOutCSS /
  EaseAntdInOut / EaseAntdOut / EaseOutBack / EaseOutQuint / EaseInOutCirc）与
  Fast / Mid / Slow 动画；所有浮层默认入场改为 antd keyframes 对应动画：
  `PopupPanel`（Popover / Popconfirm / ContextMenu 等）`zoom-big` 0.8→1 + opacity
  200ms，`PopupPanelSlide`（Select / SelectMulti / Combo / Autocomplete / Cascader /
  TreeSelect / Dropdown 等）`scaleY(0.8)→1` + opacity 200ms，Tooltip `zoom-big-fast`
  100ms。
- **Button / Input / Select / Cascader**：Button 颜色 / 描边 / 阴影 200ms 过渡；
  Input 框架（含 TextArea/NumberInput 等复用）`all 200ms`（悬停描边、聚焦状态色 +
  10% 光环、校验错误恢复均平滑）；Select 触发器颜色 / 阴影 200ms ease。
- **Checkbox / CheckboxState / Radio / Toggle / ToggleGroup / Segmented / Switch**：
  方块 / 圆环颜色 200ms，勾选图标与半选点以 200ms `EaseOutBack` 缩放弹出（0.3→1）；
  Radio 内点 200ms 弹出；Switch 轨道颜色 / 位置 / 阴影 200ms ease-in-out；
  Segmented/Toggle 选中态颜色 + 阴影 200ms。
- **Tabs**：页签颜色 / 边框 / 底色 300ms easeInOut；线型非换行页签新增全局墨条，
  `left / width` 300ms ease 滑动（换行 / 卡片 / 竖向保留逐页签指示）。
- **Alert / Modal / Drawer**：Alert 关闭按 antd 300ms `EaseInOutCirc` 收起高度并淡出；
  Modal 遮罩 200ms 淡入 + 面板缩放淡入改为 300ms `EaseAntdOut`；Drawer 遮罩淡入 +
  面板 300ms 滑入（原 200/220ms）。
- **Pagination / Tag**：页码项与箭头悬停 / 按下颜色 / 边框 / 阴影 200ms；Tag 底色 /
  文字 / 关闭图标悬停颜色 200ms。
- **复核通过（已有按压 / 悬停 / 禁用 / 焦点 / 校验态）**：Breadcrumb、Dropdown、
  Sidebar、Steps（可点击）、Date/TimeInput、Form（实时校验错误描边过渡已按
  200ms 更新回归测试）、Mentions、SearchInput、Upload（拖放 / 悬停 / 禁用）、
  Transfer、Tree / TreeSelect、Table（行悬停 / 排序）、Card hoverable、Progress /
  ProgressCircle 状态图标、Spinner、Empty / Result / Descriptions / Statistic /
  Timeline、Drawer / Modal 关闭按钮、Notification / Message / Tour / FloatButton、
  Carousel、Splitter 等。
- **已知边界**：桌面 `Rating` / `Slider` 的悬停放大与轨道色仍由自绘 `Draw` 按状态
  直接切换（MyGo `Draw` 不等价 CSS transition）；原生 `ui.Collapsible` 的展开身高
  动画为 200ms（antd 300ms），受底座限制未改；`Message` 走 MyGo ToastViewportBase，
  无独立入场曲线；Typography shimmer / 点击波纹按 §5 约定不实现。
