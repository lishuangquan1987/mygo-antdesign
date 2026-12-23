# 04 · 主题系统设计

> 对应需求 5：所有控件共用主题，可运行时切换主题、颜色、间距等。
>
> 本文描述**当前已实现**的主题层（`ant/`），并标注尚未实现的能力。核对基线：MyGo **v1.0.0-beta.14**（v2 主线 `go.mod` 锁定）、Go **1.27.3**（固定下限）、本库 v2 主线（`v2.0.0-rc.2`），核对日期 2026-12-21；v1.x 线仍基于 MyGo **v0.11.1**（见 `release/v1`）。

## 设计目标

1. **单一真源**：一个 `AntToken` 驱动全部换肤控件与缺口控件，杜绝硬编码。
2. **运行时切换**：可在运行时切换亮/暗、品牌色、密度，无需重启；支持按窗口、按子树。
3. **Ant Design 语义**：用 Ant Design 的 design token 命名与色板，让 familiarity 直接迁移。
4. **可扩展**：允许业务通过 `Option` 追加/覆盖 token，而不破坏内建控件。
5. **可回归**：主题映射有单测、静态检查与截图基线兜底。

> **默认不跟随系统强调色/高对比度/文字缩放**（决策见 [ADR 0002](../decisions/0002-apply-does-not-follow-system-accent-by-default.md)）；需要时给 token 加 `ant.WithFollowSystem()`，`Apply`/`Sub` 构建主题时会读取 `ui.Current().Preferences`（经 `ui.Untrack`）叠加桌面偏好（强调色、高对比、文字缩放）。

## 与 MyGo Theme 的关系

MyGo 的 `ui.Theme` 是颜色与度量的**物理载体**，本库在其上定义 Ant Design 语义的**逻辑层**：

```
AntToken（语义层，antd 风格命名）
        │  toTheme() 映射
        ▼
ui.Theme（物理层，MyGo 原生）
        │  ui.Current().SetTheme(t.build()) / ui.Themed(t.build())
        ▼
全部控件（构建期只读主题取色与度量）
```

**关键原则**：控件永远只读主题（构建期通过 `ui.Current().Theme()` 取得，v1.x 才是 `c.Theme()`），不直接读 `AntToken`。局部主题用 `ui.Themed`（即 `ant.Sub`）自动生效（含菜单/弹层/Tooltip）；v2 视图只构建一次，已按 `t.Space` / `t.Radius` 算好的度量与派生色不会随 `SetTheme` 重算，运行时切换需 `ant.Apply` + 重建根视图（见下文「运行时切换机制」）。

## 主题对象（`ant/token.go`，已实现）

```go
// Density 控件密度。
type Density string

const (
	Comfortable Density = "comfortable" // Spacing 4 / Radius 6 / FontSize 14
	Compact     Density = "compact"     // Spacing 3 / Radius 4 / FontSize 13
)

// AntToken 是 Ant Design 语义 Token 的常用子集。
type AntToken struct {
	Primary       ui.Color // antd colorPrimary
	Success       ui.Color
	Warning       ui.Color
	Error         ui.Color
	Info          ui.Color // 无独立 Theme 槽位，桥接时跟随主色

	Text          ui.Color // colorText
	TextSecondary ui.Color // colorTextSecondary
	TextInverse   ui.Color // 反色文字（Tooltip/Toast）；桥接写入 ui.Theme.InverseText

	BgContainer ui.Color // colorBgContainer（按钮/输入框底色）
	BgLayout    ui.Color // colorBgLayout（页面底色）
	Border      ui.Color // colorBorder

	Radius   float32 // borderRadius
	FontSize float32 // fontSize
	Spacing  float32 // MyGo 的留白单位（4 标准 / 3 紧凑）
	Density  Density

	isDark bool // 私有：选择 ui.LightTheme()/ui.DarkTheme() 基底
}

type Option func(*AntToken)

func WithPrimary(c ui.Color) Option   // 品牌主色（色阶由 WithAccent 派生）
func WithDensity(d Density) Option    // 同时重置 Spacing/Radius/FontSize
func WithFontSize(px float32) Option
func WithRadius(px float32) Option
func WithSpacing(px float32) Option   // 高级用法，常规请用 WithDensity
```

> **Option 顺序**：`WithDensity` 会重置度量，因此应放在 `WithFontSize` / `WithRadius` / `WithSpacing` **之前**传入，否则后传的密度会覆盖前传的细调。

## Token 映射表（`ant/bridge.go`）

### 颜色

| Ant Design token | 语义 | MyGo `ui.Theme` 字段 | 桥接规则 |
| --- | --- | --- | --- |
| `colorPrimary` | 品牌主色 | `Accent` | 直接写入，再由 `WithAccent` 派生整套色阶 |
| `colorPrimaryHover` | 主色悬浮 | `AccentHover` | `WithAccent` 生成（亮：Mix 黑 12%；暗：Mix 白 20%） |
| `colorPrimaryActive` | 主色按下 | `AccentPressed` | `WithAccent` 生成（亮：Mix 黑 25%；暗：Mix 黑 15%） |
| `colorText` | 主文本 | `Text` | 直接写入 |
| `colorTextSecondary` | 次要文本 | `TextMuted` | 直接写入 |
| `colorTextLightSolid` | 主色上的文本 | `AccentText` | `WithAccent` 生成（浅色主色自动用深字） |
| `colorBgContainer` | 组件容器背景（含浮层面板） | `Background` / `Surface` | 都写 `BgContainer`（亮 `#ffffff` / 暗 `#141414`）：MyGo 用 `Theme.Background` 画浮层面板、窗口底与未选中复选框，映射成页面色会让所有弹层变灰 |
| `colorBgContainerHover` | 容器悬浮 | `SurfaceHover` | `BgContainer.Mix(Text, 0.06)`（≈ antd `colorFillSecondary`） |
| `colorBgContainerPressed` | 容器按下 | `SurfacePressed` | `BgContainer.Mix(Text, 0.12)` |
| `colorBgLayout` | 页面底色 | —（`internal.LayoutBg(t)`） | 亮 `#f5f5f5` / 暗 `#000000`；应用/控件需要页面底色时用 `internal.LayoutBg`（亮 = `Surface.Mix(Text,0.04)`，暗 = 压到纯黑） |
| `colorBorder` | 描边 | `Border` | 亮 `#d9d9d9` / 暗 `rgba(255,255,255,0.15)` |
| `colorError` | 错误 | `Danger` | 亮 `#ff4d4f` / 暗 `#dc4446` |
| `colorWarning` | 警告 | `Warning` | 亮 `#faad14` / 暗 `#d89614` |
| `colorSuccess` | 成功 | `Success` | 亮 `#52c41a` / 暗 `#49aa19` |
| `colorInfo` | 信息 | — | MyGo 无独立 Info 槽；`AntToken.Info` 当前不参与桥接，需要时用主色 |
| `colorTextSelectionBg` | 文本选中 | `Selection` | `WithAccent` 生成（亮：主色 25% 透明） |
| `colorPrimaryBorder` / focus | 焦点环 | `Focus` + `FocusRingWidth/Offset` | `WithAccent` 生成 `Focus`；环宽/偏移沿用基底主题 |
| `colorBgElevated`（弹层） | Tooltip/Toast 反色 | `Inverse` / `InverseText` | ⚠️ MyGo 语义是「反色」，与 antd 浮起色不同；`WithTextInverse` 可显式覆盖反色文字 |
| `colorFillAlter`（弱填充） | 表头/斑马纹 | — | 无独立槽位，控件内用 `Surface` + `Mix`/`Alpha` 表达 |
| 非活动窗口主色 | — | `InactiveAccent` | 未设置，沿用 MyGo 默认派生 |

### 度量

| Ant Design token | MyGo 字段 / 方法 | 换算 |
| --- | --- | --- |
| `borderRadius` | `Theme.Radius` | 直接映射（antd 默认 6，与 MyGo 一致） |
| `fontSize` | `Theme.FontSize` | 直接映射（标准 14 / 紧凑 13） |
| `fontFamily` | `Theme.Font` | 当前留空（走系统字体栈），未开放选项 |
| `sizeUnit` / `controlHeight` | `Theme.Spacing` + `t.Space(n)` / `t.Rem(n)` | 见 [05 紧凑密度](05-compact-density.md) |
| `marginXS/SM/M/L/XL` | `t.Space(n)` | n = 1/2/3/4/6（Spacing=4 时即 4/8/12/16/24） |
| `lineWidth` | `.Style(style.BorderWidth(1), style.BorderColor(t.Border))` | 固定 1px（静态检查豁免） |
| 焦点环宽度/偏移 | `FocusRingWidth` / `FocusRingOffset` | 直接沿用 MyGo 基底 |
| 运动时长/曲线 | `ui.Animation` / `el.AnimateTo` / `ui.Motion` | 由 MyGo 动效系统表达 |

## 对外 API（`ant/theme.go`）

```go
// 构造预设（返回可继续复用/追加选项的 token）。
ant.Light(opts ...Option) *AntToken
ant.Dark(opts ...Option)  *AntToken

// 全局主题：在构建根视图时调用；运行时切换需重建根视图再应用（见下方 v2 注意）。
ant.Apply(t *AntToken)                 // 内部 ui.Current().SetTheme(t.build())

// 局部主题：返回 ui.Themed 容器，只影响子树。
ant.Sub(t *AntToken) ui.Element        // 内部 ui.Themed(t.build())
```

`Apply` 内部流程（与 `bridge.go` 一致）：

1. 按 `isDark` 选择 `ui.LightTheme()` / `ui.DarkTheme()` 为基底；
2. 写入 Token 映射表中的颜色（`Accent` / `Danger` / `Warning` / `Success` / `Text` / `TextMuted` / `Background`(=容器色) / `Surface` / `Border`）；
3. 由 `BgContainer.Mix(Text, …)` 派生 `SurfaceHover` / `SurfacePressed`；
4. 写入 `Radius` / `FontSize` / `Spacing`；
5. 调用 `Theme.WithAccent(Primary)` 生成 `AccentHover` / `AccentPressed` / `Selection` / `Focus` / `AccentText`；
6. `ui.Current().SetTheme(built)`（`Apply` 内部）。

> 系统偏好（强调色、高对比、文字缩放）**不在**上述流程内，见 ADR 0002。

> 统一入口包 `ant` 里 `theme` 的导出符号全部可见：`ant.Apply` / `ant.Sub` /
> `ant.Light` / `ant.Dark` / `ant.WithPrimary` … 与 `ant.X` 是同一个函数
> 下文示例统一用 `ant.X`。

## 运行时切换机制

| 场景 | 机制 | 效果 |
| --- | --- | --- |
| **全局换主题** | 用户操作 → 更新 app 状态 → `ant.Apply(next)` + 重建视图（v2 见下） | `Apply` 内部调用 `ui.Current().SetTheme`，使用 `s.Palette` 动态 token 的样式立即跟随；ant 控件自身的度量/派生色在构建期求值，需由 app 重建视图（v2 保留模式，视图只运行一次） |
| **切换品牌色** | `WithPrimary(style.Hex("#7c3aed"))` 重新生成色阶 → `Apply` | 主按钮、选中态、焦点环同步变色 |
| **切换密度** | `WithDensity(ant.Compact)` → `Apply` | `Spacing` / `Radius` / `FontSize` 变化，全部控件 padding/gap/行高同步 |
| **单个子树换主题** | `ant.Sub(t)`（内部 `ui.Themed`） | 只影响该子树，弹层/菜单/Tooltip 同样跟随；可做亮暗并排预览 |
| **跟随系统强调色/高对比/文字缩放** | ✅ `ant.WithFollowSystem()` | 默认关闭以保证 antd 品牌色忠实；开启后 `Apply`/`Sub` 构建主题时叠加 `ui.Current().Preferences` |

> v2 注意：MyGo 1.0 是保留模式，视图只运行一次。`ant.Apply` 内部的 `ui.Current().SetTheme` 能让 `s.Palette` 颜色立即跟随，但 ant 控件在构建期按 `t.Space / t.Rem / t.Radius` 算好的度量、以及 `internal.TextTertiary / FillTertiary / HoverColor` 等派生色都是具体值，不会随 `SetTheme` 重算。因此 v2 的应用主题切换采用「`ui.Watch` 监听主题信号 → `ant.Apply` → 递增 revision → `ui.DynamicOn` 重建根」的最小方案（`gallery/app.go` 的 `View`；滚动位置通过 `ui.ScrollState` 在重建间保留）。
>
> 评估结论（2026-12-17）：MyGo 的 `style.Palette` 只覆盖 20 个主题字段，而 ant 的派生色 helper 在 `ant/` 中有数百处调用（`TextTertiary` 44、`TextDisabled` 44、`SplitColor` 20 等），全部改为动态 token 需要重写几乎每个控件的取色与度量路径，收益（省一次重建）与 v2 正式版冻结前的回归风险不成比例；因此暂保持整树重建，把「完全动态主题」列入后续版本方向。

## 预设主题

| 预设 | 基底 | 数值 |
| --- | --- | --- |
| `ant.Light()` | antd 默认亮色 | 主色 `#1677ff`，圆角 6，Spacing 4，字号 14，容器白、页面 `#f5f5f5` |
| `ant.Dark()` | antd 暗色算法近似 | 主色 `#1668dc`，容器 `#141414`、页面 `#000000`，文字白 85% |
| `ant.HighContrast()` | 高对比亮色（无障碍） | 纯黑正文、`#4d4d4d` 次要文字、`#8c8c8c` 描边、`#f0f0f0` 页面底；可继续叠加密度/品牌色 |
| `ant.Light(ant.WithDensity(ant.Compact))` | 亮色 + 紧凑 | Spacing 3、圆角 4、字号 13 |
| `ant.Dark(ant.WithDensity(ant.Compact))` | 暗色 + 紧凑 | 同上 |
| 自定义品牌色 | `WithPrimary(...)` | 任意 `ui.Color`，色阶自动派生 |

> 早期草案中的 `PresetLight` / `PresetDark` / `PresetHighContrast` 名称**不存在**；高对比已由 `ant.HighContrast()` 提供，系统偏好叠加需显式 `ant.WithFollowSystem()`（见 ADR 0002）。

## 设计 Token 导出（CSS Variables / JSON）

`ant.ExportTokens` 把 `AntToken` 转成 antd v5 命名的有序键值对，`ant.ExportCSS` 再渲染为 CSS 自定义属性；`tools/tokens` 用它们生成四套预设，供设计与前端直接使用（不必从 Go 代码里抄数值）：

| 文件 | 内容 |
| --- | --- |
| `tokens/light-standard.json` | 亮色标准密度（键名对齐 antd v5：`colorPrimary`、`borderRadius`…） |
| `tokens/dark-standard.json` | 暗色标准密度 |
| `tokens/light-compact.json` / `tokens/dark-compact.json` | 紧凑密度（圆角 4、字号 13、Spacing 3） |
| `tokens/tokens.css` | CSS Variables：`:root` 为亮色标准，另有 `.ant-<预设名>` 四个类 |

```go
// 在 Go 里直接取同一份数据（例如生成设计稿说明或自定义样式表）
for _, e := range ant.ExportTokens(ant.Dark()) {
	fmt.Println(e.Name, "=", e.Value) // colorPrimary = #1668dc
}
```

```bash
make tokens          # 重新生成 tokens/（改主题后必须执行）
make tokens-check    # 校验仓库里的 tokens/ 是否与预设一致（CI 门禁）
```

前端引用 `tokens/tokens.css` 后用 `var(--ant-color-primary)`；设计师用 `light-standard.json` 对齐画板数值。发布时该目录随 Release 打成 `mygo-ant-design-tokens-<版本>.zip`，静态文档站 `/tokens/` 也可直接下载（页脚「设计 Token（CSS）」）。

## 一致性校验（防回归）

1. **单测**：`ant/theme_test.go` 验证 Token→Theme 各字段映射、密度数值与 `Apply`/`Sub` 行为。
2. **静态检查**：`go run ./internal/check` 扫描 `ant/`、`ant-mobile/` 的非测试代码，禁止裸 `style.Hex` / `style.RGB` / `style.RGBA` / `style.Oklch` 与裸间距字面量（0 与 1px 描边豁免）；Token 真源（`preset.go` / `palette.go`、`ant-mobile` 的 `theme.go` / `token.go` / `cssbase.go`）、生成图标、`variant.go`、`locale.go` 与测试文件按 `internal/check` 的豁免清单跳过。
3. **视觉回归**：`gallery` 包用 `ui.NewTester` 无窗口渲染 4 种组合（亮/暗 × 标准/紧凑），与 `samples/testdata/golden/gallery-*.png` 逐字节比对；并排对比含加载动画，由交互测试覆盖。
4. **切换测试**：`TestGalleryInteractions` 运行时切换主题/密度，断言无 panic、示例区不丢失。
5. **Token 导出**：`tokens/` 与四套预设逐字段一致，`make tokens-check`（CI 步骤 + `tools/tokens` 单测）守卫，防止主题改了而导出文件过期。

## 未实现 / TODO

- **主题切换的局部动态更新**：见「运行时切换机制」的评估结论——当前靠重建根视图生效，滚动等状态已用 `ScrollState` 保留；彻底去掉重建需要把派生色/度量改为动态 token，列为 2.x 方向。
- **系统亮暗切换的自动跟随**：MyGo `ui` 尚未暴露系统外观通知/API（上游限制，本库无法完成；见 ADR 0002）。
- 跟随系统强调色与无障碍偏好：已提供 `ant.WithFollowSystem()`（默认关闭，避免覆盖 antd 品牌色），如需默认跟随由应用显式开启。
- `TextInverse` 桥接：✅ 已实现（`ant.WithTextInverse`）。
- 高对比预设：✅ 已实现（`ant.HighContrast()`）。
