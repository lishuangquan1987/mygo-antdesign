# 16 · 移动端支持：ant-mobile 实现计划

> 状态：**🚧 实施中（M0–M4 已完成，M5 接近收尾）**，最后核对日期 **2026-12-21**。
> 基线：`main`（v2 主线，Go **1.27.3**（固定下限，禁止升级），MyGo **v1.0.0-beta.19**，预发布 `v2.0.0-rc.2`）；
> 移动端设计规范与组件清单对齐 **Ant Design Mobile v5.43.0**（npm 最新版，2026-12-18 核对）。
> MyGo **v1.0.0-beta.14** 于 2026-12-17 发布；2026-12-30 仓库 `go.mod` 已升级至 **v1.0.0-beta.19**（见 [15](15-v2-migration.md) §3.6；M0 的 beta.14 升级记录见 §2.1）。
> 本文只描述计划、边界与验收标准；实施时把各阶段状态改为 ✅ / 🚧 并同步代码与文档。

## 1. 目标与范围

### 1.1 要做什么

在仓库根目录新建独立公开包 **`ant-mobile/`**（Go 包名 `antmobile`，导入路径
`github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile`），为 MyGo 原生 UI 提供
**Ant Design Mobile（antd-mobile）v5 规范**的移动端控件：

1. 以 MyGo `ui` 与 `ui/mobile` 为底座，按 antd-mobile v5.43.0 的视觉与交互规范实现
   全部移动端组件（不是把桌面 `ant` 控件塞进手机，也不是照搬 `ui/mobile` 的
   Cupertino / Material 外观）。
2. 补上 **MyGo 没有、antd-mobile 有** 的组件（如 NavBar / TabBar / Picker / ActionSheet
   风格层、Form、Toast、Skeleton、NoticeBar、IndexBar、PasscodeInput 等），
   清单见 §6。
3. 提供可运行的示例、Gallery 移动端展示区、截图回归基线、用户文档与教程。
4. 与桌面 `ant` 包**并列共存、互不依赖**：桌面库仍是 antd 6.7.2 规范，移动包是
   antd-mobile v5.43.0 规范，二者不能混用来替代彼此。

### 1.2 明确不做

| 不做 | 原因 |
| --- | --- |
| 修改 `ant/` 现有控件或导出 API | 桌面规范与移动规范独立，避免破坏 `ant` 的 105 页 / 390 示例与 1560 张基线口径 |
| 改动 `release/v1`（v1.x 冻结线） | `ant-mobile` 只进 `main`（`/v2` 模块），v1 线不动 |
| 1:1 复刻 antd-mobile 的 CSS 变量级定制 | MyGo 是保留模式 + Token，不存在 CSS 级联；只映射全局 Token 与常用组件级选项，其余用 Go Option 表达 |
| 复刻 `ui/mobile` 的 Cupertino / Material 系统外观 | antd-mobile 是自有设计语言；只复用 `ui/mobile` 的手势/滚轮/分页等能力，不调用 `SetLook` 切系统风格 |
| 小程序 / React Native / 桌面 antd 的移动版皮肤 | 超出范围；Web/WASM 手机浏览器与 iOS / Android 原生构建是支持目标 |
| 还原 antd-mobile 的 JS 运行时静态方法（如 `Toast.show`） | Go 以包级函数 + 视口宿主表达，见 §4.4 |

### 1.3 验收总目标（初版量化）

| 指标 | 目标 |
| --- | --- |
| 组件覆盖 | antd-mobile v5.43.0 的 **83 个默认导出**全部覆盖或有明确的机制映射（82 个组件 + `ConfigProvider`）；`Icon` 来自独立包 `antd-mobile-icons`，单列为生成项；上游无独立文档页的组件（见 §2.2）按父组件文档实现并登记 |
| 清单守卫 | `ant-mobile/inventory_test.go` 固化 83 个默认导出 + Icon 共 84 项清单，导出缺失或未登记即失败 |
| 示例 | 移动端独立注册表；每个组件至少 1 个示例（同族变体可同页），高频组件多个示例；具体页数 / 片段数在 M1 结束时锁定，并由统计守卫固化 |
| 视觉回归 | 亮 / 暗 2 组合逐示例基线（不含紧凑密度，见 §5.3），单独目录与命名，不影响桌面 4 组合基线 |
| 文档 | README 双语、`AGENTS.md`、设计文档、移动指南与教程、FAQ、CHANGELOG 同步 |
| 平台 | iOS / Android 真机或模拟器可运行；Web/WASM 手机浏览器触摸可用；桌面 `ui.Tester` 可交互测试与截图 |

## 2. 事实基线（已核对）

### 2.1 MyGo 1.x 的移动端能力

- **共用底座**：`ui` 包的控件与布局在桌面、iOS、Android、Web/WASM 共用；触摸手势在引擎层
  内置（`ui/touch.go`、`ui/touch_mobile.go`，仅在 `ios || android || js` 启用）：点按 14 DIP
  命中容差、滚动锁轴 / 惯性 / 边缘回弹（iOS bounce、Android stretch）、长按 500ms、双指
  捏合旋转、`PullToRefresh`、软键盘输入类型（`KeyboardEmail` / `ReturnKey` 等）。
- **手机专属包 `ui/mobile`**（构建在 `ui` 公开 API 上，不导入不增加包体）：`Sheet` /
  `ActionSheet`（底部面板 + detents）、`Drawer`、`PageView` / `PageDots`、`SwipeRow`、
  `Wheel` / `DatePicker` / `TimePicker`、`TopBar` / `BottomBar` / `FloatingButton`、
  `ListRow` / `Section`、`Ink`（Material 水波纹）、`Switch`（系统开关）、`Zoomable`。
  外观按 Cupertino / Material，带 `SetLook` / `Current`。
- **系统集成**：`Context.SafeArea()`（刘海 / 状态栏 / 手势条 / 键盘 inset）、`mygo.NewTabs`、
  `Window.Push` / `Pop`、`app.Router.SystemStack = true`（系统导航栏 + 返回手势）、
  `mygo.PresentSheet`、`mygo.Haptics`、`SetOrientations`，以及 `plugins/imagepicker`、
  `plugins/camera` 等设备插件。
- **构建命令**（`docs/mobile/building.md`）：`mygo dev -platform ios`（已启动的 iOS 模拟器）/
  `-platform android`（adb 可达的设备或模拟器）；`mygo build -platform ios`（签名 ipa）/
  `ios/simulator` / `android`（apk + aab）。
- **没有自动响应式**：断点布局仍由应用用 `c.Size()` / `ui.Show` / 信号自己写；桌面窗口
  不产生触摸事件（仅手机与浏览器 WASM）。

**版本提示**：MyGo v1.0.0-beta.14（2026-12-17）已发布。与 beta.13 对比：`ui` 包
`SidebarItem` / `SidebarSection` / `SidebarSectionWith` 改为泛型签名（`ant` 未使用，无影响），
新增 `AfterFrame`；`ui/mobile` 仅有拖拽收尾等小修复。M0 先升级到 beta.14 并复跑全量回归，
再开始写移动包，避免新包绑定旧基线。

**尺寸事实**（用于纠正「统一 44px 触控目标」的误解）：antd-mobile 没有统一最小触控尺寸。
Button 默认约 38px 高（上下 padding 7px + 17px 字号 × 1.4 行高），NavBar 45px，TabBar 48px，
Switch 31px。`ant-mobile` 按各组件规范还原视觉尺寸；命中区不足时可加透明 Padding 扩大，
不改变视觉。

结论：`ant-mobile` 可以直接站在 `ui` + `ui/mobile` 上，不需要 fork MyGo；但 antd-mobile
的视觉与交互细节（圆角、字号档位、弹层位置、滚轮选择、按压态等）需要自己重做皮肤与 API。

### 2.2 antd-mobile v5.43.0 清单结构

`src/index.ts` 共 **83 个默认导出**（82 个组件 + `ConfigProvider`；另有命名导出
`setDefaultConfig` / `useConfig`）。`Icon` **不在**默认导出中，它来自独立包
`antd-mobile-icons`（官网有独立文档页）。

官网菜单分为 9 组（`config/components.ts`）：

- 通用（1 + Icon）：Button；Icon（独立包，有文档页）
- 布局（5）：AutoCenter、Divider、Grid、SafeArea、Space
- 导航（7）：CapsuleTabs、IndexBar、JumboTabs、NavBar、SideBar、TabBar、Tabs
- 数据展示（16）：Avatar、Card、Collapse、Ellipsis、FloatingPanel、Image、ImageViewer、
  InfiniteScroll、List、PageIndicator、Segmented、Steps、Swiper、Tag、WaterMark、Footer
- 数据录入（16 + 4）：Cascader、CascaderView、CheckList、Checkbox、Form、Input、Picker、
  PickerView、Radio、Rate、SearchBar、Selector、Slider、Stepper、Switch、TextArea；
  菜单未列但已导出的同族组件：DatePicker、DatePickerView、CascadePicker、CascadePickerView
- 反馈（16 + 3）：ActionSheet、Dialog、Empty、ErrorBlock、Loading、Mask、Modal、Popover、
  Popup、ProgressBar、ProgressCircle、PullToRefresh、Result、Skeleton、SwipeAction、Toast；
  菜单未列但已导出：CenterPopup、SpinLoading、DotLoading（`Loading` 即 `DotLoading` 的别名）
- 引导（2）：Badge、NoticeBar
- 其他（1）：ConfigProvider
- 实验性（11）：Calendar、CalendarPicker、CalendarPickerView、Dropdown、FloatingBubble、
  ImageUploader、NumberKeyboard、PasscodeInput、ResultPage、TreeSelect、VirtualInput
- 另：ScrollMask 已导出但无文档，菜单配置中已被注释，本计划降为可选

**文档页**：源码内共 76 份组件中文文档（含 ConfigProvider、Footer、ScrollMask），
加上 Icon 文档页为 77。以下 7 个已导出组件**没有独立文档页**，行为以父组件文档与源码
为准：DatePicker、DatePickerView、CascadePicker、CascadePickerView（并入 Picker 文档）、
CenterPopup（并入 Popup）、DotLoading、SpinLoading（并入 Loading）。
`Loading` 与 `DotLoading` 是同一实现，清单守卫按两个导出名分别登记，实现只有一套。

> **Round156 §164 修正**：本地 `antmobile.Loading()` 曾误返 `SpinLoading`；现已按上游 `es/components/loading/index.js` 改回 `DotLoading` 的旧别名（已标 Deprecated），`LoadingSizeDIP` 默认也随之跟随 Dot 的主字号。需要环弧请显式调用 `SpinLoading`。

主题真源（`src/global/theme-default.less` / `theme-dark.less`）：全局颜色变量（primary
`#1677ff`、success `#00b578`、warning `#ff8f1f`、danger `#ff3141`、text `#333`、weak `#999`、
light `#ccc`、border `#eee`、box `#f5f5f5`、background `#fff` 等）、10 档字号（9–18px，主字号
13px）、3 档圆角（4/8/12px）；暗色为独立一套（primary `#3086ff`、background `#1a1a1a` 等），
官方标注深色模式仍为实验性。

## 3. 包与目录设计

### 3.1 导入方式与命名

```go
import antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
```

- 目录名按用户约定为 `ant-mobile/`，Go 包名为 `antmobile`（Go 包名不能含连字符）。
- 与 `ant` 同属 `/v2` 模块；只随 `main` 发布，v1 线不提供。
- **依赖方向**：`ant-mobile` → `ui` + `ui/mobile` + `internal`（仅通用 helper，如度量/静态
  检查无关的部分）；**不导入 `ant`**；`ant` 也不导入 `ant-mobile`。两边各有独立的 Token、
  图标、Locale、variant 样式映射，避免移动包被桌面库拖入或规范互相污染。
- 可以同时在同一个窗口里用 `ant.Sub` 与 `antmobile.Sub` 做并排预览，但同一页面不混排两套
  控件；应用只选其一。

### 3.2 目录与文件组织

```
ant-mobile/                     # package antmobile（独立公开包）
├── doc.go                      # 包文档、版本基线与 nil 契约
├── theme.go token.go           # MobileToken → ui.Theme 桥接，Light/Dark/WithPrimary，Apply/Sub
├── variant.go                  # hover/pressed/disabled/checked 等状态色映射（集中管理）
├── locale.go                   # 可见文案真源（SetLocale / Locale），默认 zh-Hans
├── icon.go icons_gen.go        # 图标渲染 + 由 tools/geniconsmobile 生成的 antd-mobile-icons 子集
├── button.go input.go ...      # 按控件族分文件（对齐 ant/ 的职责拆分方式）
├── list.go picker.go popup.go ...
├── inventory_test.go           # 84 项清单守卫（83 个默认导出 + Icon，与 §6 表对应）
├── golden 相关放 samples/       # 不新增根目录 golden 目录
└── *_test.go                   # 单测、交互测试、选项矩阵
```

新增工具/守卫改造：

| 工具 | 改动 |
| --- | --- |
| `internal/check` | `targets` 增加 `ant-mobile`；目录追加豁免 `theme.go` / `token.go` / `cssbase.go`（全局豁免 `icons_gen.go` / `icon.go` / `variant.go` / `locale.go` 同样适用）；其余控件代码同样禁止裸颜色、裸间距、非 ASCII 字面量 |
| `api/` + `Makefile` | 新增 `api/ant-mobile.txt` 基线；`make api-baseline` / `make api-check` 同时检查 `ant` 与 `ant-mobile`（apidiff 对两个包分别比对） |
| `tools/geniconsmobile` | 从 `antd-mobile-icons` 生成 `ant-mobile/icons_gen.go`；只生成 antd-mobile 组件实际用到的图标，生成脚本与来源版本写入文件头 |
| `tools/docsite` | `coverage_test.go` 扫描 `ant-mobile/`（构造函数与 Option 必须有示例用法，平台型控件走白名单）；`stats_test.go` 单独守卫移动端统计，**不改动**桌面 105 / 390 / 1560 的统计口径 |
| `samples/` | 增加独立移动端注册表与示例包（如 `samples/mobile/...`），不加入 `samples.All()` 的桌面计数；`samples/alldemos` 增加 `RegisterMobile()` / `Mobile()` |
| `gallery/` | 增加移动端入口与 390px 手机视口展示，见 §8 |

## 4. API 设计公约

在 `AGENTS.md` §2.3 的 1.0 公约基础上，移动端补充以下约定；实施时把本节并回 `AGENTS.md`。

### 4.1 构造函数与选项

- 沿用 v2 函数式选项：`func Xxx(...) ui.Element`，配置 `type XxxOption func(*xxxConfig)`，
  nil 选项跳过；状态一律 `*ui.Signal[T]` / `*ui.Set[K]`，**不可为 nil**（包级 godoc 声明）。
- 位置参数 ≤ 3，顺序：状态信号 → 必填数据 → 内容闭包；回调一律走 Option
  （`ButtonOnClick`、`PopupOnClose`、`ToastOnClose`）。
- 与 antd-mobile 属性同名映射：`color` → `Color(ColorKind)`（Default / Primary / Success /
  Warning / Danger）；`fill` → `Fill(FillKind)`（Solid / Outline / None）；`shape` →
  `Shape(ShapeKind)`；`size` → `Size(SizeKind)`（Mini / Small / Middle / Large）。
  这些枚举统一放 `ant-mobile/control.go`，避免各控件各起一套。
- 选项命名 `<控件><属性>`（`PopupPosition`、`PickerColumns`、`DialogCloseOnMaskClick`），
  与构造函数同名禁止；语义开关默认关 → 无参，默认开 → `Xxx(b bool)`。
- 与 `ui` / `ui/mobile` 同名控件语义不同时，godoc 首段显式声明（如 `antmobile.Switch`
  按 antd-mobile 尺寸与配色，而不是 `ui/mobile.Switch` 的系统开关；`antmobile.Popup`
  不是 `mobile.Sheet`）。

### 4.2 原生组件优先复用、但以 antd-mobile 外观为准

- 底层交互能力（滚轮滚动、底部弹层拖动、左右分页、滑动行、图片缩放、SafeArea、下拉刷新、
  软键盘）优先复用 `ui/mobile` 与 `ui`；
- 外观与默认尺寸必须按 antd-mobile v5.43.0 重做：antd-mobile 的控件按 375–390px 手机宽度、
  13px 主字号、S/M/L 三档圆角（4/8/12px）设计，各组件高度按其自身规范（Button 默认约
  38px、NavBar 45px、TabBar 48px，见 §2.1），**没有**统一的 44px 触控目标；不能用桌面
  `ant` 的 32px 控件密度或 `ui/mobile` 的 Cupertino/Material 样式直接顶替。
- `ui/mobile` 的 `Drawer`、`Ink`、`TopBar` 等若外观差异过大，以自建为主、只借鉴其手势实现
  思路（参考源码而不是硬套）。

### 4.3 主题读取

- 控件只从上下文取当前 `ui.Theme`（`ui.Current().Theme()`）及桥接的 `MobileToken`；
  禁止控件内写裸颜色 / 裸像素 / 硬编码字号；字号、圆角、颜色走 `MobileToken` 的
  `Space(n)` / `FontSize(k)` / `RadiusS/M/L` / 语义色字段。
- 例外登记：antd-mobile 组件级固定像素基准集中登记在 `ant-mobile/cssbase.go`，并被
  `internal/check` 整文件豁免（见 §12.6），并已作为正式例外登记在 AGENTS.md §2.1
  （2026-12-21 确认）。当前 `MobileToken.Spacing` 固定为 4，无运行期换肤问题；控件内仍不应
  新增可直接用 Token 替代的裸字号（如 `FontSize(15)` 已改走 `tok.FontSize7`）。
- 详见 §5。

### 4.4 命令式 API（Toast / Dialog / Modal）

antd-mobile 的 `Toast.show()`、`Dialog.alert()`、`Dialog.confirm()`、`Modal.alert()` 是
静态方法；Go 没有静态方法，统一设计为**包级函数 + 视口宿主**（实现参考 `ant.Message`）：

```go
antmobile.Toast("保存成功")
antmobile.Toast("保存成功", antmobile.ToastIcon(antmobile.ToastSuccess))
antmobile.DialogAlert("提示", "确定删除吗？", antmobile.DialogOnConfirm(func() { ... }))
antmobile.DialogConfirm("确认", "继续操作？", antmobile.DialogOnConfirm(func() { ... }))
```

- Toast 视口的宿主由 `antmobile.Apply(t)` 通过 `ui.ToastViewportBase(viewport, toast)` 安装
  （与 `ant.Apply` 安装 message 视口同一机制）；一个窗口只能有一个 Toast 视口，所以不能与
  `ui.ToastViewport` / `ant.Apply` 的 message 视口共存；不调用 `Apply` 时惰性安装默认宿主。
- Dialog / Modal 的命令式 API 另有**窗口级宿主**：`Apply(t)` / `Sub(t)` 会幂等安装一个空
  `ui.Overlay` 的请求队列（按 `ui.Context` 弱引用登记窗口状态）。宿主状态**不随安装它的
  视图 owner 销毁**：owner 走后只把渲染标记置 false；若队列里还有仍打开的请求，下一轮
  handler 会自动补装并重放（`ui.Watch` apply 里主题换代 / `Show`/`Dynamic` 分支卸载时
  正在显示的 Dialog/Modal 不会丢），否则后续命令式调用会惰性补装。`DialogAlert` /
  `DialogConfirm` / `ModalShow` / `ModalAlert` / `ModalConfirm` 压入该窗口队列，由宿主用
  `ui.For` 逐条渲染、关闭后自动移除，因此**可从按钮等事件回调直接调用**（即使此前未
  调用 `Apply` / `Sub`，窗口内也会由命令式 API 惰性安装宿主）。
  `DialogClear` 只清当前窗口的 Dialog（含宿主请求），**不**清 Modal，并丢弃同一回调里已
  `After(0)` 排队但尚未入队的 Dialog 请求（generation 检查）；窗口外调用保持旧语义清理
  所有窗口。`DialogOnClose` / `ModalOnClose` 在任一用户关闭路径（含遮罩）触发，
  `OnCancel` 仍覆盖取消、Esc、遮罩与关闭图标（既有行为）。
  `Sub` 内通过输入（点击 / 键盘，`ObserveInput` capture 阶段）触发的回调调用命令式
  API 时，请求会捕获调用处的局部 `*ui.Theme`，宿主行用 `ui.Themed` 包住 Dialog/Modal，
  弹出层颜色 / `MobileToken` 与调用的 `Sub` 一致。
  窗口级请求不冻结窗口主题：`Apply` 换代后宿主递增主题代次并重建请求行，重放按新
  窗口主题构建；`Sub` 捕获的局部主题仍固定随请求。重放会重新执行 `DialogBody` /
  Modal 内容闭包，闭包内新建的局部 Signal 等输入状态不保留（需跨重放保留的状态应
  提升到页面级）；`ObserveInput` 不覆盖辅助技术的 `AccessPress` 激活，这条路径上
  的 Sub 局部主题捕获仍可能退回窗口主题。
  局部主题只支持 `Sub`：直接套裸 `ui.Themed` 不继承 FormItem / Form 的构建作用域，
  且不提供可追踪的局部主题来源，窗口 `SetTheme` 后其中 FormItem 会回到窗口主题。
- 其余静态方法映射：`Dialog.clear` → `DialogClear`；`Modal.show / alert / confirm` →
  `ModalShow` / `ModalAlert` / `ModalConfirm`；`Toast.config` 的默认配置改走各次 `Toast(...)`
  的 Option。**尚未实现（当前导出面没有对应符号，不应作为可用 API 引用）**：
  `ImageViewer.show / Multi.show / clear` → `ImageViewerShow` / `ImageViewerShowMulti` /
  `ImageViewerClear`、`Toast.config` → `ToastConfig`。`ImageViewer` 目前只提供受控形态，
  登记为后续补齐项。
- 同时保留受控组件形态（`Dialog(open, ...)` / `Modal(open, ...)` / `Popup(open, ...)`），
  方便与信号绑定及测试。

### 4.5 ConfigProvider 的机制映射

antd-mobile 的 `ConfigProvider` / `setDefaultConfig` / `useConfig` 提供全局与局部配置。
Go 侧**已实现的**映射为：

| antd-mobile | ant-mobile |
| --- | --- |
| `ConfigProvider` 主题 / 主色 | `antmobile.Apply(antmobile.Light(antmobile.WithPrimary(...)))`；局部 `antmobile.Sub(t)` |
| `ConfigProvider` locale | `antmobile.SetLocale(...)`（全局，与 `ant` 一致） |
| `setDefaultConfig` / `useConfig` | **尚未实现**（导出面没有 `SetDefaultConfig` / `useConfig` 类符号，不应作为可用 API 引用）：当前按组件传 Option 调整行为，主题用 `Apply` / `Sub`，文案用 `SetLocale` |

在清单表中 `ConfigProvider` 标记为「机制映射」，不作为控件构造函数，
但 `inventory_test.go` 需登记这一项映射。

### 4.6 实验性组件

antd-mobile 将 Calendar、CalendarPicker、CalendarPickerView、Dropdown、FloatingBubble、
ImageUploader、NumberKeyboard、PasscodeInput、ResultPage、TreeSelect、VirtualInput 标为
Experimental（官方说明实验性 API 可能变化）。计划仍全部实现，但在：

> antd-mobile 官方说明：试验性特性在未来的 minor / major 版本中可能变化、破坏兼容，甚至被移除。

- godoc 顶部标注 `Experimental — 对齐 antd-mobile v5.43.0 实验性接口，后续可能随上游调整`；
- 清单 / 文档中单独分组；
- 排在稳定组件之后（M4），不阻塞首个可用版本；其中实现简单的 PasscodeInput（依赖已有
  `ui.OneTimeCodeInput`）、Dropdown、FloatingBubble 分别提前到 M2 / M3，但仍保留 Experimental 标注。

## 5. 主题、图标与样式系统

### 5.1 MobileToken

定义独立于 `ant.AntToken` 的 `MobileToken`，字段对齐 antd-mobile 全局 CSS 变量与度量：

- 颜色：`Primary` / `Success` / `Warning` / `Danger` / `Yellow` / `Orange` / `Wathet` /
  `Text` / `TextSecondary` / `Weak` / `Light` / `Border` / `Background` / `Box` /
  `FillContent` / `Highlight` / `TextLightSolid` / `TextDarkSolid`；
- 字号：`FontSize1`–`FontSize10`（9–18px，对应 `--adm-font-size-1..10`），`FontSizeMain`
  默认取 `FontSize5`（13px）；
- 圆角：`RadiusS` / `RadiusM` / `RadiusL`（4 / 8 / 12px）；
- 字体：`Font`（系统字体栈字符串，默认空 = 系统字体，与 MyGo `Theme.Font` 一致）；
- 度量：`Spacing`（默认 4，只用标准档；不提供 `Compact` 密度，理由见 §5.3）；
- 组件级变量：antd-mobile 每个组件文档都列有 CSS 变量（如 `--adm-button-border-radius`）。
  Go 侧不实现 CSS 变量覆盖协议，只把**最常用**的组件级变量映射为 Token 字段或控件 Option
  （例如按钮圆角走 `ButtonShape` / 全局 `RadiusM`；需要覆盖的列进 `token.go` 注释清单，
  实施时逐组件登记「已映射 / 用 Option 替代 / 不支持」）。

工厂与切换：

- `Light(opts ...ThemeOption)`、`Dark(opts ...ThemeOption)`，默认值照抄
  `theme-default.less` / `theme-dark.less`；
- `ThemeOption`：`WithPrimary(s.Color)`、`WithFontSize(k, float32)`（谨慎使用）、
  `WithRadius(...)` 等，命名遵守主题级选项约定（`With*`，与 `ant` 一致）；
- `Apply(t)`：把 `MobileToken` 桥接为 `ui.Theme`（`Accent=Primary`、`Success` / `Warning` /
  `Danger` / `Text` / `TextMuted` / `Surface` / `Border` / `Background` / `Radius` / `FontSize` /
  `Spacing` 等）并 `SetTheme`，同时注册完整 `MobileToken`（`ui.Theme` 没有 10 档字号、
  `Weak` / `Light` / `Box` 等字段）供控件构建期取回；安装 Toast 视口；
- `Sub(t)`：返回局部主题容器（`ui.Themed` + 透明底），局部子树与弹出层拿到对应
  `MobileToken`；实现上按 `*ui.Theme` 指针关联 Token（构建期生成并登记，注意弱引用或缓存
  清理，避免长期运行泄漏）；
- `Apply` 不自动跟随系统亮暗 / 强调色（与 `ant` ADR 0002 一致）；需要时由应用监听并重建。

### 5.2 图标

antd-mobile 组件依赖一批线性/面性图标（`antd-mobile-icons`，如 CheckOutline、CloseOutline、
SearchOutline、LeftOutline、RightOutline、DownOutline、EyeOutline、Loading 等）。
计划新增 `tools/geniconsmobile` 从固定版本的 `antd-mobile-icons` 生成
`ant-mobile/icons_gen.go`，命名规则 `IconXxx`（常量 `IconXxx` 挂到 `antmobile.` 命名空间，
与 `ant` 包不冲突）。生成来源与许可证写入文件头，并更新 `NOTICE.md`。图标颜色只接受主题色
或文本色，不写死。

### 5.3 暗色与密度

- **亮 / 暗**：Light、Dark 两套预设，支持运行时切换（重建根视图，同 `ant` 用法）；
  antd-mobile 官方标注深色模式实验性，文档中注明基线版本与限制。
- **不提供紧凑密度**：antd-mobile v5 没有 compact 算法，强行缩小会破坏其控件尺寸与
  字号档位。Gallery 的移动端展示只切换亮/暗与品牌色，不套用桌面「标准/紧凑」开关；
  视觉基线为 2 组合。

### 5.4 动效与减弱动态

弹层滑入/淡出、Toast 淡出、SwipeAction 回弹、Tabs 指示条、Skeleton 闪动、NoticeBar 跑马灯、
Picker 滚轮惯性等用 MyGo `ui.Animate` / `ui.AnimateTo`（配合 `Transition` 配置）实现；
遵循系统 Reduce Motion：绘制期用 `Painter.ReduceMotion()` 读取，测试用
`ui.Tester.SetReduceMotion(true)` 覆盖；减弱模式下直接到位。若某动画只在构建期布局，
无法拿到 Painter，实施时改由控件选项关闭动画并登记到实施台账。截图测试按现有 `animated`
机制避开周期性动画。

## 6. 组件清单与实现映射

说明：阶段代号见 §7；「MyGo 底座」中的 `ui` 表示 `package ui`，`mobile` 表示
`ui/mobile`。实现方式分：**封装**（在 `mobile` 控件上加 antd-mobile 皮肤/API）、
**换肤**（在 `ui` 基础控件上按 antd-mobile 重绘）、**自建**（基于 `ui` 原语从零实现）、
**机制映射**（非控件，映射为包级函数/主题）。

### 6.1 通用

| 组件 | MyGo 底座 | 方式 | 阶段 | 要点 |
| --- | --- | --- | --- | --- |
| Button | `ui.ButtonBase` | 换肤 | M1 | color（default/primary/success/warning/danger）、fill（solid/outline/none）、shape（default/rounded/rectangular）、size（mini/small/middle/large）、block、loading + loadingText、disabled；按压态用 `s.Pressed`，不用 Material ripple |
| Icon | `ui.Icon` + `ui.MustParseSVG` 解析的图标数据 | 生成 | M0 | 来自独立包 `antd-mobile-icons`（不计入 83 个默认导出）；由 `tools/geniconsmobile` 生成；文档含图标列表与用法 |

### 6.2 布局

| 组件 | MyGo 底座 | 方式 | 阶段 | 要点 |
| --- | --- | --- | --- | --- |
| AutoCenter | `ui.Row` / `ui.Column` | 自建 | M1 | 水平/垂直居中包装 |
| Divider | `ui.Divider` | 换肤 | M1 | 横/竖、文案位置（left/center/right）、虚线 |
| Grid | `ui.Row` / `ui.Column` + wrap | 自建 | M1 | columns 2–5、gap、`GridItem` span |
| SafeArea | `Context.SafeArea()` + `ui.Box` | 封装 | M0 | position top/bottom/left/right、占位/固定；无 inset 时零占位 |
| Space | `ui.Row` / `ui.Column` | 自建 | M1 | direction（横/竖）、align、justify、wrap、block、gap 走 token |

### 6.3 导航

| 组件 | MyGo 底座 | 方式 | 阶段 | 要点 |
| --- | --- | --- | --- | --- |
| CapsuleTabs | `ui.ScrollView` + `ui.ButtonBase` | 自建 | M2 | 胶囊页签、横向滚动、受控 activeKey |
| Tabs | `ui.Tabs` / `TabPanels` + `mobile.PageView` | 换肤/自建 | M2 | 滑动切页、指示条动效、横向滚动页签、禁用项；`Tabs` 与内容面板可组合 |
| JumboTabs | 同 Tabs + 描述行 | 自建 | M3 | 大号页签（标题 + 描述） |
| NavBar | `mobile.TopBar` | 封装+换肤 | M1 | 标题、返回箭头/返回文案、左/右内容、SafeArea 顶部、固定/占位 |
| TabBar | `mobile.BottomBar` | 封装+换肤 | M1 | 图标 + 文案 + Badge、SafeArea 底部、受控 activeKey |
| SideBar | `ui.Sidebar` / 自建 | 换肤/自建 | M2 | 垂直侧栏、选中高亮、受控 activeKey |
| IndexBar | `ui.ScrollView` + 手势 | 自建 | M3 | 右侧索引条、触摸定位、索引气泡；长列表虚拟化可选 |

### 6.4 数据展示

| 组件 | MyGo 底座 | 方式 | 阶段 | 要点 |
| --- | --- | --- | --- | --- |
| Avatar | `ui.Avatar` | 换肤 | M1 | 图片/文字/图标、尺寸、圆形/方形 |
| Card | `ui.Box` / `ui.Column` | 自建 | M1 | 标题/副标题/extra/正文/页脚、点击态 |
| Collapse | `ui.Collapsible` / 自建 | 自建 | M2 | 面板、手风琴、受控展开、箭头旋转 |
| Ellipsis | 文本测量 + 裁剪 | 自建 | M2 | 单/多行省略、展开收起、tail |
| FloatingPanel | `ui.Overlay` + 拖拽（参考 `mobile` 的 drag 思路） | 自建 | M3 | 锚点 detents（drag/anchor）、拖动把手、受控高度 |
| Image | `ui.Image` | 换肤 | M1 | 固定宽高/填充、圆角、加载占位、点击预览 |
| ImageViewer | `mobile.Zoomable` + `ui.Overlay` | 封装+自建 | M3 | 多图翻页、捏合缩放、页码、关闭 |
| InfiniteScroll | `ui.ScrollView` 滚动状态 | 自建 | M3 | 触底加载、加载中/完成文案、受控 `hasMore` |
| List | `mobile.ListRow` / `mobile.Section` | 封装+换肤 | M1 | header/列表项（prefix/children/description/extra/arrow）、点击态；长列表可接 `ui.List` 虚拟滚动 |
| PageIndicator | `mobile.PageDots` | 封装 | M2 | 圆点/数字样式、总页数 |
| Segmented | `ui.Segmented` / 自建 | 自建 | M1 | 受控选中、disabled、thumb 平移动画 |
| Steps | 自建 | 自建 | M2 | 水平/垂直、当前步、状态、描述 |
| Swiper | `mobile.PageView` + `mobile.PageDots` | 封装 | M2 | 自动播放/循环/指示器、按需构建页面 |
| Tag | 自建 | 自建 | M1 | color/fill/round、可关闭、尺寸 |
| WaterMark | `ui.Overlay` + `Painter.Text`（同 `ant.Watermark` 的做法，代码独立实现） | 自建 | M3 | 平铺水印、旋转、透明、不拦截输入（独立实现，不导入 `ant`） |
| Footer | `ui.Row` / `ui.Column` | 自建 | M2 | 链接列、版权、SafeArea 底部 |

### 6.5 数据录入与选择

| 组件 | MyGo 底座 | 方式 | 阶段 | 要点 |
| --- | --- | --- | --- | --- |
| Checkbox | `ui.Checkbox` / `CheckboxGroup` | 换肤 | M1 | 单个/组、indeterminate、block、禁用 |
| Radio | `ui.RadioGroup` + 自建圆点 | 换肤 | M1 | 单个/组、横/竖布局 |
| Form | `ui.Form` / `Fieldset` | 换肤+自建 | M2 | `FormItem`：label/help/required/校验规则/错误态；布局与提交事件 |
| Input | `ui.TextInput` | 换肤 | M1 | 前后缀、清除按钮、密码可见切换、禁用/只读/错误 |
| TextArea | `ui.TextArea` | 换肤 | M1 | autoSize、字数统计、清除 |
| SearchBar | `ui.SearchField` | 换肤 | M1 | 搜索图标、取消按钮、清除、占位 |
| Picker | `mobile.Wheel` + `mobile.Sheet` | 封装 | M2 | 单/多列滚轮、确定/取消、受控值、禁用项 |
| PickerView | `mobile.Wheel` | 封装 | M2 | 内嵌滚轮多列、默认值、onChange |
| DatePicker | `mobile.DatePicker` + Popup | 封装 | M2 | 年/月/日/时/分精度、min/max、格式、受控 |
| DatePickerView | `mobile.DatePicker` 拆层 | 封装 | M2 | 内嵌日期滚轮 |
| CascadePicker | `mobile.Wheel` 多列联动 | 自建 | M3 | 级联选项、列联动 |
| CascadePickerView | `mobile.Wheel` | 自建 | M3 | 级联内嵌滚轮 |
| Cascader | Popup + 级联列 | 自建 | M3 | 级联选择弹层 |
| CascaderView | 级联列 | 自建 | M3 | 内嵌级联视图 |
| CheckList | `ui.CheckboxGroup` + List | 自建 | M2 | 复选列表、单选模式、禁用项 |
| Rate | `ui.Rating` | 换肤 | M1 | allowHalf、count、clearable、禁用 |
| Selector | `ui.CheckboxGroup` / 自建 | 自建 | M2 | 可选卡片（单选 `Selector` / 多选 `SelectorMulti`）、流式 / 等宽网格、右下勾选三角 |
| Slider | `ui.Slider` / `ui.RangeSlider` | 换肤 | M1 | 单/双值、步长、刻度、禁用 |
| Stepper | `ui.Stepper` | 换肤 | M1 | 加减按钮、可输入、min/max、步长、禁用 |
| Switch | `mobile.Switch` | 封装 | M1 | 受控信号、禁用/加载（antd-mobile 尺寸与颜色，不跟随系统 Look） |

### 6.6 反馈

| 组件 | MyGo 底座 | 方式 | 阶段 | 要点 |
| --- | --- | --- | --- | --- |
| ActionSheet | `mobile.ActionSheet` | 封装 | M1 | 动作列表、取消按钮、危险项、关闭回调 |
| Dialog | `ui.DialogBase` + 自建 | 换肤/自建 | M1 | 受控 `Dialog(open, ...)`；包级 `DialogAlert` / `DialogConfirm`（§4.4） |
| Modal | `ui.DialogBase` | 自建 | M2 | 居中弹窗、关闭按钮、按钮区、关闭回调 |
| Mask | `ui.Overlay` / `DialogBase` 遮罩 | 自建 | M0 | 遮罩、透明度、点击关闭、禁止穿透滚动 |
| Popup | `ui.Overlay` + 自建动画（底部可复用 `mobile.Sheet` 思路） | 自建 | M1 | top/bottom/left/right/center、圆角、关闭图标、closeOnMaskClick |
| CenterPopup | 同 Popup center | 自建 | M1 | 居中弹出层 |
| Popover | `ui.PopoverBase` | 换肤/自建 | M2 | 浅色气泡（`PopoverDark` 切深色）、8px 箭头、点击外部 / Esc 关闭 |
| Toast | `ui.ToastViewportBase` 自绘视口 | 自建 | M1 | 包级 `Toast(...)` 命令式；位置 top/center/bottom；icon success/fail/loading；自动消失、`ToastClear` |
| Empty | 自建 | 自建 | M1 | 图标/文案/操作 |
| ErrorBlock | 自建 | 自建 | M2 | status（default/disconnected/empty/busy 等）+ 文案 + 操作 |
| Result | 自建 | 自建 | M2 | 状态图标/标题/描述/按钮区 |
| ResultPage | 复用 Result / ErrorBlock | 自建 | M3 | 整页结果布局 |
| SpinLoading / DotLoading / Loading（DotLoading 旧别名） | 自建绘制（SpinLoading 环弧、DotLoading 三点跳动） | 换肤 | M1 | 两套实现 + 已弃用旧别名；尺寸/颜色/包裹文案 |
| ProgressBar | 自建 draw | 自建 | M1 | 进度条、圆角、语义色 |
| ProgressCircle | `ui.Box.Draw` 圆弧 | 自建 | M1 | 环形进度、中心文案 |
| PullToRefresh | `ui.ScrollView().PullToRefresh` | 封装 | M2 | 受控 refreshing 信号、真实下拉手势与状态文案 |
| Skeleton | 自建 | 自建 | M2 | 头像/标题/段落占位、animated（受 Reduce Motion 控制） |
| SwipeAction | `mobile.SwipeRow` | 封装 | M2 | 左右滑操作按钮（图标/文案/背景色）、回弹 |
| ScrollMask | `ui.Overlay` 渐变 | 自建 | M3 | 滚动边缘渐变提示（上游文档已注释，低优先级） |

### 6.7 引导与其他

| 组件 | MyGo 底座 | 方式 | 阶段 | 要点 |
| --- | --- | --- | --- | --- |
| Badge | 自建（`ui` 包没有 Badge 构造函数） | 自建 | M1 | 数字/红点/文本、溢出、颜色 |
| NoticeBar | 自建动画 | 自建 | M2 | 公告栏、图标、关闭、滚动（跑马灯）与静态模式 |
| ConfigProvider | 无控件实体 | 机制映射 | M0 | 见 §4.5（`Apply` / `Sub` / `SetLocale`；不提供 `SetDefaultConfig` / `useConfig`） |

### 6.8 实验性组件

| 组件 | MyGo 底座 | 方式 | 阶段 | 要点 |
| --- | --- | --- | --- | --- |
| Calendar | `ui.Calendar` 参考 + 自建月视图 | 自建 | M4 | 单日/区间选择、月份切换动画、min/max |
| CalendarPicker | Calendar + Popup | 自建 | M4 | 弹层日历选择（单日/区间） |
| CalendarPickerView | Calendar 主体 | 自建 | M4 | 内嵌日历选择视图 |
| Dropdown | `ui.Popover` / `Overlay` | 自建 | M3 | 下拉菜单、遮罩、方向、受控展开 |
| FloatingBubble | 自建 + `ui.Animated` | 自建 | M3 | 默认轴 y、窗口边界约束、可选磁吸与弹簧动画 |
| ImageUploader | 平台能力接口 + `ui.Row` / `ui.Column` | 自建+平台 | M4 | 选图/拍照（`plugins/imagepicker`、桌面回退文件对话框）、预览、删除、上传状态、数量/大小限制；测试用注入桩 |
| NumberKeyboard | 自建按键网格 + SafeArea | 自建 | M4 | 数字/身份证/自定义键盘、随机键、退格/确认 |
| PasscodeInput | `ui.OneTimeCodeInput` | 换肤 | M2 | 验证码格、密码点、受控、聚焦、错误态 |
| TreeSelect | Popup + `ui.Tree` | 自建 | M4 | 树形选择弹层 |
| VirtualInput | `ui.TextInput` + 自定义键盘联动 | 自建 | M4 | 禁用系统键盘、光标/选区同步（与 NumberKeyboard/VirtualInput 配套） |

## 7. 分阶段实施计划（WBS）

估算为粗略人日（熟悉 MyGo 后的量级），阶段边界以可演示、可测试为准；每完成一个组件立即
补示例与测试，不后置补写。

| 阶段 | 内容 | 产出 / 退出标准 | 估算 |
| --- | --- | --- | --- |
| **M0 基础设施** | 评估并升级 MyGo v1.0.0-beta.14，复跑桌面全量回归与基线（§2.1）；包骨架 `ant-mobile/`；`MobileToken` + 桥接（`Apply`/`Sub`/`tokenOf`）；`locale.go`、`variant.go`；图标生成器与图标表；公共原语（`Mask`、Popup 基础/动画、视口宿主）；工具链改造（`internal/check` targets、`api/ant-mobile.txt`、清单守卫、`samples/testdata/golden` 目录约定、docsite 扫描） | `go build ./ant-mobile`、`go test ./ant-mobile`、`internal/check`、`api-check` 通过；`Light`/`Dark`/`WithPrimary` 单元测试；空壳示例可渲染 | 3–4 |
| **M1 基础控件** | 通用、布局、基础导航、轻反馈与输入控件：Button、Icon 用法、Tag、Badge、Avatar、Card、List、Divider、Space、Grid、SafeArea、AutoCenter、NavBar、TabBar、Segmented、Checkbox、Radio、Input、TextArea、SearchBar、Slider、Stepper、Switch、Rate、ActionSheet、Dialog、Popup、CenterPopup、Toast、Empty、Loading 系列、ProgressBar/Circle、Mask | 高频页面（登录、列表、表单、弹层）可用；每控件单测 + 示例 + 亮暗基线；桌面 `ui.Tester` 触摸手势（点击/滑动/输入）测试通过 | 8–10 |
| **M2 常规控件** | Form/FormItem、CheckList、Selector、Picker/PickerView、DatePicker/DatePickerView、PasscodeInput、Tabs/CapsuleTabs、SideBar、Collapse、Ellipsis、Steps、Skeleton、Popover、Modal、ErrorBlock、Result、Footer、NoticeBar、SwipeAction、PullToRefresh、PageIndicator、Swiper | 表单 + 选择器 + 反馈链路完整；手势与键盘交互测试；示例覆盖校验通过 | 9–11 |
| **M3 复杂交互** | JumboTabs、IndexBar、InfiniteScroll、FloatingPanel、ImageViewer、WaterMark、Dropdown、FloatingBubble、ResultPage、ScrollMask、CascadePicker/CascadePickerView、Cascader/CascaderView | 长列表/滚动/拖拽/多图预览性能与手势稳定；虚拟滚动或按需构建不卡顿；补对应交互测试 | 8–10 |
| **M4 实验性与平台能力** | Calendar / CalendarPicker / CalendarPickerView、ImageUploader（含插件与测试桩）、NumberKeyboard、VirtualInput、TreeSelect | 设备能力经接口抽象可注入测试；真机/模拟器验证系统键盘、图片选择、权限拒绝路径；godoc 标注 Experimental | 6–8 |
| **M5 示例、Gallery、文档与发布** | 移动端示例全集与手机视口 Gallery；亮/暗基线生成与两次稳定复跑；wasm 构建与手机浏览器冒烟；iOS/Android 模拟器冒烟；全部文档更新；API 基线、CHANGELOG、发布 tag | §9 文档清单全部完成；§10 门禁全绿；Gallery 手机预览可操作；发布说明与版本号确认 | 5–7 |

合计估算约 **39–50 人日**（含文档与回归；不含真机商店签名发布流程）。实施顺序允许 M2/M3
内部按示例需求交叉，但 M0 必须先完成，M1 是所有后续控件的基础。

## 8. 示例、Gallery 与视觉回归

### 8.1 示例注册与统计隔离

- 新增独立注册表（`samples/mobile` 或 `samples/mobilealldemos`），`Gallery` 通过
  `RegisterMobile()` 单独加载，**不加入 `samples.All()`**：现有 `tools/docsite/stats_test.go`
  守卫的桌面 105 页 / 390 片段 / 1560 张基线保持不变。
- 新增移动端统计守卫（独立测试）：移动控件页数、示例片段数、基线张数，要求 README 与
  `docs/design/16`（或后续拆出的移动设计文档）口径一致。
- `samples/mobile/` 按 antd-mobile 官方 9 组分类组织；每个组件一个控件页（变体如
  `PickerView` 可独立成页或与 `Picker` 同页，实施时按覆盖清单确定）。

### 8.2 Gallery 展示

- Gallery 顶部或侧栏增加「桌面控件 / 移动端控件」切换（或独立入口 `gallery` 的
  `?mobile` / 侧栏分区），移动端页面在 **390×844 手机视口** 中渲染：
  - 视口容器模拟手机尺寸与圆角外框，内部可选模拟 SafeArea（演示刘海/底部手势条避让）；
  - 背景、字体、主题只跟 `antmobile.Apply/Sub` 的亮/暗与品牌色，**不显示桌面密度切换与
    字号缩放**（与桌面工具条区分）；
  - 示例卡片仍保留标题、说明、真实源码代码视图、复制代码、展开/收起；代码区复用现有
    `ui/editor` 只读视图；
  - 手机视口内可滚动（`ui.ScrollView`），Gallery 外层页面不横向溢出；窄屏浏览 Gallery
    与桌面一致。
- 对比模式：移动端支持亮/暗并排（复用 `antmobile.Sub`），暂不做密度对比。
- 交互示例要能演示真实手势（如 SwipeAction 左滑、Swiper 翻页、Picker 滚轮、PullToRefresh、
  Toast/Dialog 弹出），并配交互回归测试（`ui.Tester` 的 `FingerDown/Move/Up`、`SetInsets`）。

### 8.3 截图基线

- 目录：`samples/testdata/golden/mobile/`；文件名沿用 ASCII 规则（分组 slug + 序号 + 组合），
  由 `internal/golden` 增加移动端命名函数，禁止非 ASCII 路径（`internal/check` 已守卫）。
- 组合：**2 组合（light / dark）**；不做紧凑组合。基线平台沿用仓库约定（windows/amd64
  生成与逐字节比对；其他平台默认渲染不比对，容差模式 `GOLDEN_TOLERANCE=1` 沿用）。
- 归档：按示例 1:1 生成（每个示例 × 2 组合），批次号与数量写入统计文档。
- `TestControlScreenshots` 的桌面流程保持不变；移动端新增独立测试（如
  `TestMobileScreenshots`）与交互步骤表。

### 8.4 设备冒烟

- `gallery` 移动端入口支持编译到 Web/WASM（手机浏览器触摸验证）与 iOS / Android：
  新增轻量 `gallery-mobile`（或 Gallery 的 mobile 模式）示例 App，按 MyGo 文档用
  `mygo dev -platform ios/android` 在模拟器/真机跑通；把「可构建 + 关键手势冒烟清单」
  写进 `docs/guides/mobile.md`，并记录结果到本文实施台账。

## 9. 文档更新清单

实施时逐项完成（本计划文档本身先落地）：

| 文档 | 更新内容 | 时机 |
| --- | --- | --- |
| `docs/design/16-mobile.md`（本文） | 计划 + 实施台账（阶段状态、组件完成清单、与 antd-mobile 偏差记录） | 现在（计划）；实施中持续更新 |
| `AGENTS.md` | 项目结构加入 `ant-mobile/`；依赖规则（不导入 `ant`）；样式铁律扩展到 `ant-mobile`（独立 Token、`internal/check` 扫描范围）；移动端 API 公约（枚举、命令式 API、ConfigProvider 映射、实验性标注）；v2-only 说明；发版与守卫流程加入 `api/ant-mobile.txt` 与移动基线 | M0 起，随实现补充 |
| `README.md` / `README.zh-CN.md` | 新增「移动端（ant-mobile）」章节：安装命令、最小可运行示例（`Apply` + `NavBar` + `Button` + `List`）、与桌面 `ant` 的关系与不可混用说明、平台与构建命令（`mygo build -platform ios/android`、WASM）、文档入口；**保持桌面既有统计数字不变** | M5（首个可运行版本后） |
| `docs/README.md` | 设计文档表加入 16；指南/教程加入移动指南与移动教程 | ✅ 索引行已加（计划提交）；指南链接 M5 补 |
| `docs/design/06-development-plan.md` | §1.2 范围边界把「移动端适配（后续版本）」改为由独立包 `ant-mobile` 承担（见 16）；版本表与 §7 加入移动里程碑；不动桌面 WBS 现状 | ✅ 范围边界已改（计划提交）；里程碑 M0 / 发布时补 |
| `docs/design/02-widget-mapping.md` | 平台/子包范围表 `ui/mobile` 行由「桌面库不包装」改为「由独立包 `ant-mobile` 封装（见 16）」 | ✅ 已改（计划提交） |
| `docs/design/03-gap-widgets.md` / `10-checklist.md` | 同上口径提示（移动端组件不在 `ant` 包内，见 16） | ✅ 10 已改（计划提交）；03 按需 |
| `docs/design/07-samples-gallery.md` | 新增移动端示例/Gallery 章节（独立注册表、手机视口、2 组合基线、统计口径不混）；注明与桌面统计分开守卫 | M5 |
| `docs/design/15-v2-migration.md` | 发布检查清单加入 `ant-mobile` 的 apidiff、基线、文档统计；说明新包只随 `main` 发布 | M5 |
| `docs/guides/mobile.md`（新） | 面向用户：安装、`Apply`/`Sub` 主题、亮暗/主色、SafeArea 与键盘、平台构建（`mygo dev/build -platform ios/android`）、ImageUploader 权限/插件、桌面预览与 `ui.Tester`、与 antd-mobile CSS 变量的差异、故障排查 | M5 |
| `docs/tutorial/02-mobile.md`（新） | 渐进式移动端教程（从 NavBar+List 到 Form 校验、Picker、Toast），代码块纳入 `tutorial_test.go` 逐块编译 | M5 |
| `docs/guides/faq.md` | 移动端 FAQ：为何不能 `import ant-mobile` 当 `ant` 用；WASM 触摸；iOS/Android 工具链；ImageUploader 无插件时的降级；实验性组件说明 | M5 |
| `docs/design/11-antd-audit.md` | 顶部补一句：移动端视觉以 antd-mobile v5.43.0 为准，见 16（不改桌面审核记录） | ✅ 已补（计划提交） |
| `NOTICE.md` | 若图标数据/样式数值来自 antd-mobile 或 antd-mobile-icons，补 MIT 许可与来源版本声明 | M0 |
| `CHANGELOG.md` / `mygo.json` | 发布时写移动端条目与版本号；`mygo.json` 只在 Gallery 版本真正变更时调整 | M5 |
| `docs/articles/ant-design-for-go.md` | 可选：稳定后补一段移动端介绍与链接 | 可选 |

同时更新工具/守卫，让文档不漂移：

- `tools/docsite/stats_test.go`：桌面统计守卫不变；新增移动统计守卫（移动页数 / 片段数 /
  基线数 / 版本引用）；
- `tools/docsite/coverage_test.go`：新增 `ant-mobile` 构造函数与 Option 覆盖扫描；
- `internal/check`：`targets` 包含 `ant-mobile`；文件名 ASCII 规则不变；
- `Makefile` / CI：`api-check` 同时比对 `api/ant.txt`、`api/internal.txt`、
  `api/ant-mobile.txt`；CI 增加 `go test ./ant-mobile ./samples ./gallery ./tools/docsite`。

## 10. 测试与门禁

每个控件 DoD（完成定义）：

1. 导出 API 与 godoc 完整，默认值、禁用/加载/错误态、nil 信号约束写清；
2. 单测覆盖受控状态、回调、禁用拦截、选项组合；交互测试使用 `ui.Tester`（含
   `FingerDown/FingerMove/FingerUp`、`SetInsets`、`Scroll` 等）；
3. 颜色/间距/文案全部走 token 与 `Locale`，`go run ./internal/check` 通过；
4. 可点区域按 antd-mobile 组件规范取尺寸（无统一 44px，见 §2.1）；视觉尺寸不变的前提下，
   命中区过小的控件用透明 Padding 扩大；无障碍 `Role`/`Label`/`Checked` 等属性补齐；
5. 至少 1 个真实示例（高频控件 3–5 个），截图基线亮/暗 2 组合稳定（连续两次生成一致）；
6. 与 `antd-mobile` 5.43.0 文档行为差异记录到本文实施台账（如 CSS 变量不支持的项）。

全量门禁（M5 与每次合并前）：

- `gofmt -l .`、`go vet ./...`、`go run ./internal/check`、`mygo vet .`；
- `go test ./... -count=1`（含 `./ant-mobile`、`./samples`、`./gallery`、`./tools/docsite`、
  `./internal/...`）；`go test -race ./ant-mobile -count=1`；
- `make api-check`（`ant` 不兼容变更 = 0；`ant-mobile` 基线已生成）；
- 移动基线：两次稳定复跑 + 与已提交基线比对（在基线平台）；
- 平台构建：`GOOS=js GOARCH=wasm go build ./ant-mobile`（或项目实际 wasm 构建命令）；
  `mygo build -platform ios/simulator` / `-platform android` 冒烟 App 可构建；
- 文档守卫：`go test ./tools/docsite -count=1`、`docs/tutorial/tutorial_test.go`（含新教程）。

## 11. 风险、待决与偏差登记

| 风险 / 待决 | 影响 | 应对 |
| --- | --- | --- |
| antd-mobile 与 `ui/mobile` 外观差异大（Cupertino / Material vs antd-mobile） | 不能简单包装 `ui/mobile`，很多控件要重绘 | 只复用其手势/滚轮/分页能力；`ui/mobile` 的 `TopBar`/`BottomBar`/`Switch`/`ListRow` 若差异大则重写皮肤；M1 前先做视觉对照 |
| 主题 Token 超出 `ui.Theme` 字段（10 档字号、3 档圆角、Weak/Light/Box 等） | 控件可能取不到完整 Token | `MobileToken` 独立承载，按 `*ui.Theme` 指针注册查找（注意并发与生命周期）；`Apply`/`Sub` 都走同一机制；写测试断言局部主题生效 |
| CSS 变量级定制无法 1:1 复刻 | 依赖特定 `--adm-xxx` 覆盖的使用习惯在 Go 不适用 | 文档声明边界；把常用组件级变量映射为 Token 字段或 Option，并在实施台账登记不支持项 |
| 手势与滚动冲突（SwipeAction、Swiper、IndexBar、PullToRefresh、FloatingPanel 同时存在） | 手势抢占、误触 | 依赖 MyGo 的滚动锁轴/方向锁定；每个组件写 `ui.Tester` 手势测试；页面级组合示例验证 |
| 字体与文本度量跨平台差异 | Windows 基线与其他平台/手机实际渲染不同 | 沿用基线平台约定；文本换行/省略测试覆盖 CJK；避免依赖固定图片像素做逻辑判断 |
| ImageUploader / VirtualInput / NumberKeyboard 依赖设备插件与系统键盘 | 无头环境无法完整验证 | 能力接口抽象 + 测试桩；真机/模拟器冒烟清单；无插件时回退桌面文件对话框/普通输入 |
| antd-mobile 实验性组件 API 可能变化 | 维护成本 | 标注 Experimental，M4 实施；锁定 5.43.0 基线；升级时先跑清单守卫与差异记录 |
| MyGo 仍为 beta（beta.19 已发布，1.0 正式版未到） | 底层 API 可能在升级时变化 | 锁定依赖版本；每次升级先跑 `go build ./...`、`go test ./...` 与 `api-check`；破坏性变更单独提交并更新本文基线 |
| 新增示例/基线破坏现有统计守卫 | 桌面 105 页 / 390 片段 / 1560 张守卫失败 | 移动端使用独立注册表与独立基线目录；统计测试分口径守卫 |
| `ant` 与 `ant-mobile` 被误混用 | 样式与交互不通融 | README/AGENTS/godoc 明确不可混用；依赖规则禁止互相导入；FAQ 说明 |
| 发布版本节奏（`v2.0.0` 尚未正式发布） | 新包何时对外可见 | `ant-mobile` 随 `main` 下一个 tag 发布（`v2.0.0` 或后续 `v2.x`），完成 M0–M5 前不打移动端相关 tag；`v1.x` 永不包含 |

实现时在本文末尾追加「实施台账」章节：每完成一个阶段记录日期、实际示例/基线数量、与
antd-mobile 5.43.0 的行为偏差、真机验证结果。

## 12. 实施台账

### 12.1 M0 基础设施（2026-12-18 完成）

- MyGo 升级至 v1.0.0-beta.14（commit db99e4b），160 张桌面基线重新生成。
- 包骨架：doc / token / bridge（MobileToken → ui.Theme 按 `*ui.Theme` 指针注册查找）/ theme
  （Apply / Sub）/ locale / variant / control（antd-mobile 共享枚举 ColorKind / FillKind /
  ShapeKind / SizeKind）。
- 公共原语：SafeArea（Context.SafeArea 封装）、Mask（主题反相 45%）、Toast 视口宿主
  （深色胶囊、自绘 success/fail 图标）。
- 图标：tools/geniconsmobile 从 antd-mobile-icons@0.3.0（npm tgz）React 源码转译 SVG，
  生成 151 个常量；NOTICE.md 补 MIT 声明。
- internal/check 扫描 ant-mobile；豁免：theme.go / token.go（Token 真源）；规则补充：
  ant-mobile 字号档位豁免（antd-mobile 体系含 9–11px 档）、Radius 视觉基准（0/100/1000）、
  1px 基准线宽、排版符号 "•"（PasscodeInput 密码点）。

### 12.2 M1–M4 控件（2026-12-18 完成，共 55+ 构造函数）

按 antd-mobile v5.43.0 的 less / tsx 源码逐控件核对规格后实现（gh-proxy 拉取 raw 源）：

- 通用/布局：Button、Tag、Badge（独立 / BadgeOn / BadgeCount）、Avatar、Divider、Space、
  Grid、AutoCenter、SafeArea
- 导航：NavBar、TabBar、SideBar、Tabs、CapsuleTabs、JumboTabs、IndexBar、Dropdown
- 数据展示：List、Card 行形态、Collapse、Skeleton、Steps（水平/纵向/错误态）、WaterMark、
  PageIndicator、Swiper、Footer、Ellipsis（ui.Text SingleLine 基础形态）
- 数据录入：Input、TextArea、SearchBar、Form/FormItem、Checkbox、Radio/RadioGroup、
  Switch、Slider、Stepper、Rate、CheckList、Selector、Picker/PickerView、DatePicker/
  DatePickerView、CascadePickerView、Cascader、PasscodeInput、VirtualInput、ImageUploader
  （平台接口抽象 + 注入桩）
- 反馈：ActionSheet、Dialog（+ DialogAlert/DialogConfirm）、Modal（+ ModalShow/Alert/
  Confirm）、Popup/CenterPopup、Toast（命令式）、Empty、ErrorBlock（四态）、Result、
  ResultPage、ProgressBar、ProgressCircle、InfiniteScroll、NoticeBar、SwipeAction、
  PullToRefresh、ImageViewer、FloatingPanel、FloatingBubble
- 实验性：CalendarPickerView、CalendarPicker、TreeSelect、NumberKeyboard（全部按 §4.6
  标注 Experimental）

与 antd-mobile 的已知偏差（2026-12-18 建包时的初始台账）：

> 状态提示（2026-12-26）：下列为历史快照，§12.4 及后续各轮已关闭其中多项。
> 已关闭项直接在条目里标注；本文旧标记不作当前完成状态，当前进度与边界以
> [20-ui-ux-audit-v2.md](20-ui-ux-audit-v2.md) 各轮记录和当前代码为准。

1. CSS 变量级定制不复刻——组件级变量映射为 Token 字段或 Option（§5.1）。
2. Swiper 按当前页驱动单页重建（MyGo 保留模式），翻页手势随 PageView 后续接入。
3. Picker 为受控形态（滚轮常驻 + 按钮行），「点开即选」的命令式形态由应用包 Popup 组合。
4. NumberKeyboard 为 3×4 网格基础形态；右侧竖排删除/确认列随 §6.8 后续细化。**已关闭**——§12.4 已补右侧退格/确认列。
5. ImageViewer 提供遮罩/页码/关闭骨架，捏合缩放由应用配 mobile.Zoomable。**已关闭**——§12.4 改用 `mobile.PageView` + `mobile.Zoomable`。
6. Toast 视口与 ui.ToastViewport / ant.Apply 互斥（一个窗口一个视口）。
7. Ellipsis 为单行截断基础形态；多行省略/展开收起待后续扩展。
8. Stepper：建包初期直接包装 `ui.Stepper`（MyGo 原生加减外观），未换肤。**已关闭**——§12.4 已重写为 antd-mobile「− 值 +」1px 描边圆角框（`ant-mobile/numeric.go`）。
9. WaterMark：建包初期 `WaterMarkRotation` 不生效（`Painter` 无旋转变换）。**已关闭**——§12.4 已用 `p.Transform` 旋转绘制，旋转选项生效；平铺水印与透明度语义一致。
10. PickerView / CascadePickerView：建包初期沿用 `mobile.Wheel` 原生外观，无中间行选中高亮与上下分割线。**已关闭**——§12.4 已自绘滚轮选中行上下 1px 线及中间高亮。

### 12.3 M5（2026-12-18 部分完成）

- 清单守卫：ant-mobile/inventory_test.go 固化 84 项（83 默认导出 + Icon），机制映射
  （ConfigProvider→Apply/Sub/SetLocale）与别名（CenterPopup→Popup 等）已登记。
- 亮暗截图基线：ant-mobile/golden_test.go（TestMobileScreenshots），8 例 × 2 组合
  （light/dark），目录 samples/testdata/golden/mobile/，windows/amd64 基线逐字节比对，
  连续两次运行一致。
- 示例：samples/mobile 独立注册表（M-* 页名前缀；2026-12-18 时为 7 分组 / 24 片段，
  2026-12-20 已扩充至 13 分组 / 61 控件页 / 73 片段，见 §12.8），桌面统计守卫
  （105 页 / 390 片段）不受影响；alldemos.Mobile() / RegisterMobile() 提供 Gallery 接入。
- Gallery 移动端展示区：gallery-mobile 独立入口（左列分组导航 + 390×844 手机外框视口），
  antmobile.Apply 在根视图构建期调用（MyGo 主题接口需要窗口上下文）。
- 待完成：docs/README 与指南教程、WASM / iOS / Android 构建冒烟、Gallery 真实窗口
  逐控件人工测试（computer use 授权等待中）。
- api/ant-mobile.txt 基线已生成并接入 make api-baseline / api-check；
  apidiff 对当时包的比对无变更（2026-12-18；后续兼容新增见各轮记录）。

### 12.4 移动端全面审核（2026-12-19）

审核方式：全量门禁 + 代码审读 + `gallery-mobile` 7 分组 × 亮 / 暗 14 张渲染截图
逐组目检 + 修复前后同平台像素比对（8 例基线初始渲染逐像素一致，基线无需更新）。
发现并修复：

1. **Makefile 损坏**（db99e4b 起引入）：中文注释写入时丢失换行，`SHELL := bash`、
   `APIDIFF :=`、`MYGO_VERSION :=` 三个变量被吞进注释，`make api-check` / `api-baseline`
   / `web` / `mygo-vet` 全部隐性失效（`go run -w ...` 把 `-w` 当 go build flag）。
   以 517ea19 的完好版本为基础重建，补回 ant-mobile 基线行。
2. **`mygo vet` 13 个问题清零**（此前 `make check` 未跑 mygo-vet 所以未暴露）：
   - 主题回退读取：`c.Theme()` → `ui.Untrack(c.Theme)`（bridge.go `tokenOf` 新增
     `themeOf` helper；avatar / button / tag / progress 共 7 处，与 ant 写法对齐）；
   - PasscodeInput 格子文字在构建期读信号一次，输入后不刷新 → `ui.Text(func() string)`；
   - ImageViewer 图片区不随翻页信号重建 → `ui.Dynamic`；
   - Switch 滑块位置构建期读信号一次，切换后不动 → `s.Left(func() float32)`；
   - Steps 水平 / 纵向的圆点连线标题色不随当前步刷新 → 每步包 `ui.Dynamic`；
   - SafeArea 只订阅 inset 不设尺寸，**完全不占位** → inset 尺寸改 `s.Dynamic`；
   - gallery-mobile 手机视口不随分组切换刷新 → `ui.Dynamic`。
3. **选中态文字颜色全部失效（系统性）**：Tabs、CapsuleTabs、TabBar、SideBar、
   Segmented、IndexBar 把动态文字色放在容器上，而 MyGo 的 `ui.Text`
   不继承容器文字色（默认取 `Palette.Text`）——选中项文字永远不变主色。
   已全部改为把动态 `s.TextColor` 放在 `ui.Text` 自身的 Style 上（含禁用态文字色）。
4. **Rate 星形不可见**：空内容 ButtonBase 尺寸为 0。补 24px 星格
   （rate.less --star-size: 24px）与 4px 星距。
5. **WaterMark 水印不渲染**：构建期预排的 TextLayout 在绘制期无效。改为与
   `ant.Watermark` 同约定——DrawOver 回调内 `p.ShapeText` 排版并先 Clip 宿主矩形。
6. **示例修复**：FloatingPanel 示例宿主无高度（只剩把手）→ 补 220px 宿主；
   水印示例宿主无内容高度 → 补 140px；CheckList 示例默认选中一项（官网 demo 同）；
   Switch 默认对齐由居中改行首（antd-mobile inline 语义）。
7. **lint 清零**：删除 15 个未用字段 / helper（variant.go 预留 helper、control.go
   预留字段、cascadeDepth、propRe 等）、2 个 ineffassign、6 个 staticcheck 建议；
   `golangci-lint run ./...` 0 issues。
8. **gallery-mobile 补亮 / 暗切换**（§8.2 要求，原实现写死 Light）：dark 信号 +
   `ui.Watch` 重新 Apply + `ui.DynamicOn` 重建根，与桌面 Gallery 同机制。

门禁结果：`gofmt`、`go vet`、`internal/check`、`mygo vet`（0 问题）、
`go test ./...`、`make api-check`、`golangci-lint`（0 issues）全部通过；
8 例移动基线修复前后同平台渲染逐像素一致。

遗留（不影响可用性）：Stepper / PickerView 换肤与 WaterMark 旋转见偏差台账
8–10；WASM / iOS / Android 构建冒烟与逐控件真机测试仍属 M5 待办。

### 12.5 控件按文档补全与真实交互（2026-12-19）

对照 §6 清单与 `ant-mobile/inventory_test.go` 的 84 项（83 默认导出 + Icon）逐项核查，
补齐此前「仅骨架 / 简版 / 未导出」的控件与交互（此前 §12.2 / §12.4 的偏差 2–10 随本次落地）：

- **新增导出**：`Card`（标题 / 副标题 / extra / 正文 / 页脚 / 点击态）、`Ellipsis`
  （单行 / 多行 + expandable 展开收起）、`ScrollMask`（四向边缘渐变、纯绘制不拦截输入）、
  `SpinLoading` / `DotLoading` / `Loading`（DotLoading 旧别名、Deprecated；`Painter.RepaintAfter` 驱动、Reduce
  Motion 静止）、`Popover`（`ui.AttachTo` 定位、深色气泡与箭头、点击外部关闭）、`Image`
  （`netimage.Image` 包装：fit / 宽高 / 圆角 / 占位 / 点击 / 无障碍名）、`CheckboxGroup`、
  `Calendar`（独立月视图，`CalendarPickerView` 复用）、`CascaderView`、`CascadePicker`、
  `CenterPopup`。`inventory_test.go` 清理别名错配并新增 `TestInventorySymbolsExist`：
  用 `go/parser` 断言清单每一项的符号在包内真实导出（清单与代码不可再漂移）。
- **Picker / 级联**：Picker / PickerView 支持 `PickerColumns` 多列（第一列绑定信号，其余
  列内部持有；每列滚轮叠加中间选中行上下 1px 分割线）；`CascadePickerView` 按数据树
  最大深度生成任意层级联动列并随父级选择重建；`Cascader` / `CascadePicker` 均为底部弹层
  （标题 + 联动列 + 取消 / 确定），确定回调返回完整 label 路径。
- **Stepper 换肤**（原偏差 8）：重写为 antd-mobile「− 数值 +」1px 描边圆角框；加减按钮
  图标 `IconMinusOutline` / `IconAddOutline`，到边界变 `Light` 色；中间 `TextInput` 与
  float 信号双向同步（`min/max/step` 规范化钳制）；`StepperDisabled` 整体 40%。
- **NumberKeyboard**（原偏差 4）：3×4 主键区（`NumberKeyboardRandom` 打乱 1–9，
  `NumberKeyboardExtra` 占 0 左侧），右侧竖排退格（`IconDeleteOutline`）/ 确认（主色底）
  两键，分别触发 `NumberKeyboardOnDelete` / `NumberKeyboardOnConfirm`。
- **TreeSelect**：`TreeSelectMultiple` 多选逐项勾选 / 取消（行尾主色对勾、不关闭弹层），
  单选点击叶子回调并关闭；分支标题 + 缩进子级。
- **Swiper / SwipeAction**（原偏差 2）：Swiper 改由 `mobile.PageView` 承担横滑翻页并按需
  构建页面，信号驱动 `SwiperOnChange`；`SwiperAutoplay` 经 `c.After` 定时（约 3s），
  `SwiperLoop` 循环，Reduce Motion 停止自动播放。SwipeAction 改用 `mobile.SwipeRow`
  （真实横滑露出按钮、松手吸附、点击内容收起）；`SwipeActionAction.Icon` 经 `parseSVG`
  转为 `*ui.SVG`，`SwipeActionOnClose` 在按钮点击后回调。
- **FloatingPanel / FloatingBubble**：FloatingPanel 把手支持上下拖拽（`OnPointer` 按宿主
  高度换算百分比，松手吸附最近档位并回写 anchor 信号、触发 `FloatingPanelOnAnchor`）；
  FloatingBubble 支持按住拖拽与松手磁吸到窗口左右边缘（留 8 DIP）。
- **IndexBar**：整条索引与每个字母项均接入 `OnPointer` + `DragAxis(Vertical)`，按
  `Window.Y` 相对索引条顶部的偏移实时定位（按下 / 滑动更新选中与回调），按压期间在索引条
  左侧显示当前索引气泡。
- **InfiniteScroll**：经 `InView`（底部 60 DIP 提前量）触发 `OnLoad`；新增
  `InfiniteScrollLoading` / `InfiniteScrollFailed` 信号，呈现加载中 / 失败 + 重试 /
  没有更多三态；`InfiniteScrollHasMore` 为非响应式回调（沿用原语义，需信号变化驱动重算）。
- **WaterMark**（原偏差 9）：用 `p.Transform(ui.Rotation(deg).Around(cx, cy))` 绕平铺
  单元中心旋转绘制，`WaterMarkRotation` 生效。
- **ImageViewer**（原偏差 5）：图片区改 `mobile.PageView` 横滑翻页，每页独立
  `mobile.Zoomable`（双指捏合 / 双击放大 / 放大后拖动，翻页后缩放复位）；页码以只读
  `RoleStatus` 置于图片区之上的 z 序，翻页后按 `loc().ImagePreviewPageFormat` 更新；右上角
  另有可聚焦的关闭按钮（读屏名 `Locale.Close`）与 Esc 关闭（Round 7 起，见 §12.19）。
- **CenterPopup / PopupCenter**：修正居中形态为「全屏透明居中容器 + 白色圆角内容卡片」，
  不再整屏白底遮住遮罩；Dialog / Modal / CalendarPicker 复用居中形态保持不变。
- **测试与示例**：新增 `ant-mobile/complete_test.go`（Card / Ellipsis / ScrollMask /
  Loading / Popover / Image / CheckboxGroup / Calendar / CenterPopup / 多列 Picker /
  深度级联 / CascadePicker / Stepper / NumberKeyboard / TreeSelect 多选 / WaterMark 旋转 /
  IndexBar 触摸 / FloatingPanel 拖拽 / FloatingBubble 拖拽 / InfiniteScroll 三态 /
  Swiper 自动播放 / ImageViewer 横滑翻页）；更新 `swipe_test.go`（PageView 过渡需
  `Advance` 等待、SwipeAction 先横滑再点击）；`samples/mobile` 补对应分组示例。

**复盘修正**（对上述改动的二次审查）：

- `IndexBar` 轻点一项时指针按下与 click 不再重复触发 `onSelect`（回调只在索引变化时发出一次）；
- `SwipeAction` 操作按钮底色零值改为取主题主色 `tok.Primary`（避免透出
  `style.Palette.Accent`，与文档「零值 = 主题主色」一致）；
- `Popover` 箭头的贴边位置按方位（上 / 下 / 左 / 右）落到朝向锚点的一侧；
- `Card` 页脚分隔线改为仅顶部 1px（原 `BorderWidth(1)` 会带出左右 / 底部边框）；
- `CalendarPicker` 的 `CalendarTitle` 选项生效（弹层顶部显示标题），不再静默忽略；
- 测试补强：`Calendar` 断言点选日期回写信号与回调、`CalendarPicker` 标题、
  `IndexBar` 单击只回调一次。

**二次复查修正**（对整套移动端控件的 bug 排查）：

- `PasscodeInput` 原先把真实 `TextInput` 建在树外（不可聚焦、无法输入），改为基于
  `ui.OneTimeCodeInput`：点击 / Tab 聚焦、逐格键入 / 退格 / 方向键 / 粘贴、密码点、
  `OnChange` 与信号同步（新增键盘输入测试）；
- `FormOnSubmit` 原先被忽略：经 `ObserveInput` 捕获 footer 内的按下 / 释放，底部提交
  按钮点击时触发（子按钮点击不冒泡，`OnClick` 接不到；新增测试）；
- 行分隔线误用四周 `BorderWidth(1)`（把每行画成四边框）：`List`、`Form`、`Selector`、
  `Collapse`、`ActionSheet`、`Tabs`、`TabBar` 改为仅对应单边（顶 / 底）1px；
- `Popover` 注释声明「点击外部或 Esc 关闭」但未实现 Esc：面板挂
  `OverlayShortcut(0, ui.KeyEscape, …)`（新增测试）；
- `TreeSelect` 分支子级没有缩进：按深度增加左内边距（新增几何断言）；
- 清理 `Segmented` 未使用的 `cur` / `sel` 死代码；更新 `ImageViewer` 过期注释。

**三轮补全**（消除上一轮登记的偏差）：

- `Calendar` 改为自建月视图（`ui.Calendar` 参考）：周日起始 7 列网格、头部
  「‹ 上个月 / 月份标题 / 下个月 ›」翻月、外部改值自动跟随到对应月份、
  `CalendarMinDate` / `CalendarMaxDate`（范围外日期置灰且不可选）、选中日主色圆形背景、
  区间内浅主色底；单日 `Calendar` 与区间 `CalendarRange`（起止两个 `time.Time` 信号：
  第一次点击设起点、第二次设终点并按先后排序后触发 `CalendarOnRange`，完成后再次
  点击开启新一轮）；`Locale` 新增 `CalendarMonthFormat` / `CalendarPrevMonth` /
  `CalendarNextMonth` / `CalendarWeekdays`。`CalendarPickerView` / `CalendarPicker`
  复用单日视图。
- InfiniteScroll 新增 `InfiniteScrollHasMoreSignal(*ui.Signal[bool])`：信号驱动三态
  （`false` 显示「没有更多了」并停止触底加载，改回 `true` 后若仍在视口内重新触发
  `OnLoad`）；原 `InfiniteScrollHasMore` 回调保留（非响应式），两者同时提供时以信号为准。
- `TreeSelect` 新增 `TreeSelectOnCheck(func(path []string, checked bool))`：多选时区分
  勾选（`true`）/ 取消（`false`），先于 `TreeSelectOnChange` 触发。
- 测试新增 `TestCalendarRange`、`TestCalendarMonthNav`、`TestCalendarBounds`、
  `TestTreeSelectOnCheck`、`TestInfiniteScrollHasMoreSignal`；`samples/mobile` 更新
  日历（单日 + 区间）、树形多选勾选回调与信号驱动无限滚动示例。

本次后仍存在的行为偏差（如实保留）：

- PickerView / CascadePickerView 沿用 `mobile.Wheel` 原生绘制（文字按距选中行的距离
  透明度渐隐、系统 Surface 选中带），仅叠加中间选中行上下分割线；未实现 antd-mobile
  的独立渐隐遮罩与选中行放大字号（受上游 Wheel 原生绘制限制）；
- `Calendar` 月份切换无过渡动画、前后月补位留空（不显示邻月日期）；区间模式只提供
  内嵌 `CalendarRange`，未提供区间弹层形态；
- InfiniteScroll 的 `InfiniteScrollHasMore` 回调版本仍为非响应式（需其它信号触发重算），
  新代码建议使用 `InfiniteScrollHasMoreSignal`；
- CenterPopup 修正为「遮罩 + 居中白色卡片」后，`samples/testdata/golden/mobile/` 中
  `mobile-dialog` 两张基线（原为整屏白底）需在基线平台（windows/amd64）重新生成；
- WASM / iOS / Android 构建冒烟与逐控件真机 / 模拟器人工测试仍属 M5 待办。

门禁：`gofmt -l .`、`go vet ./...`、`go run ./internal/check`、
`go run mygo@v1.0.0-beta.14 vet .`、`go test ./... -count=1`、`golangci-lint run ./...`
（0 issues）、`make api-check`（基线已按新增导出更新 `api/ant-mobile.txt`）全部通过。

### 12.6 像素级 / 交互级对齐（2026-12-19 第二轮）

以 antd-mobile v5.43.0 的 `es/components/*` CSS / JS 真源为唯一基准，逐控件核对
几何、颜色、状态与动画；用无头 Chromium 实测 antd CSS 关键尺寸（如 Tabs 头 44、
Segmented 32、Selector 项 37×77、Card 头部 46、Form prefix 127.6、List 行 64、
Dialog 标题 25/正文 20/按钮 45、Modal 主按钮 49、NoticeBar 40 等）校准 MyGo 布局。
主要落地：

- **表单与列表**：`Form` 改为 List 结构（左 16 / 右 12、body 仅上下 1px、label
  TextSecondary 6.8em+12px、必填星号绝对定位 -0.6em Danger、必填粗体 / 纵向布局
  `FormVertical`、footer 20/12、错误 Danger、帮助 Weak 13）；`List` 仅上下 1px 边、
  content 顶线、main 12/0、title 17 / description 13 Weak、extra 15 Weak 70%、
  arrow 19 Light 距 4、禁用仅内容 40%、按压 Border + 底线；`CheckList` 复用同结构，
  选中 extra 18px 主色 CheckOutline；`Collapse` 同 List 行结构，箭头 19px 0.3s 旋转。
- **选择与输入**：`Checkbox` / `Radio` 选中统一为主色圆底 + antd 原生 CheckIcon SVG，
  半选为白底主色 IndeterminateIcon，禁用图标 Light/FillContent、文字 40%；组间距 8。
  `Switch` 51×31 + inset 2px 白色层缩放到 0、把手 27px 三层阴影右移 20、200ms 过渡、
  轨道文字随状态左右切换、loading 40% + 14px 旋转弧；`Rate` 原生 42×40 星形 SVG
  (24px/31.2×30 盒)、半星左半裁切、整控件拖动/点击定位、默认可清除、`RateFloat`
  支持半星 float 信号；`Slider` 自绘 antd 轨道/填充/28px 白圆 thumb/12px 三竖条图标、
  默认 step 1、禁用叠白 60%；`Stepper` 100×28 无边框、FillContent 按钮/输入、
  2px 透明中隔、边界/禁用 Weak、输入聚焦不改写、失焦格式化；`Input` / `TextArea` /
  `SearchBar` 对齐字体 17/行高 1.5、清除按钮（Input 聚焦显现 / SearchBar 只要非空）、
  取消按钮 17px padding 3/12、聚焦主色描边与占位色变化。
- **选择器**：`Selector` 重写为 antd 小卡片（8/16、圆角 2、15px、Wathet 选中 +
  主色字 + 右下 20×16 勾选三角、默认横向流式 12px 间距 / `SelectorColumns` 8px
  等宽网格、单选可取消、`SelectorMulti` 多选 Set）；`Segmented` 2px padding、2px 圆角、
  28px 行高、三层阴影、0.3s 颜色/阴影过渡；`Tabs` 头 44px（17px 行高 25、padding 8/10/12）、
  绝对定位 2px 指示条、禁用仅 50%、横向滚动；`CapsuleTabs` 12/6 header、胶囊 8/20
  圆角 20 灰底主色选中、底部 1px；`JumboTabs` 标题 17/24、描述 13 灰底胶囊、
  选中主色；`SideBar` 宽 105、padding 16/12、选中白底主色 + 2px 指示条；`IndexBar`
  右侧 16px 项、选中 16px 主色圆、47px Light 气泡右 60 居中；`PageIndicator` 3px
  圆点/13×3 主色激活、gap3。
- **反馈与展示**：`Mask` 黑 55%、Popup 四向弹簧滑入 / CenterPopup 缩放 0.8→1、
  默认不点遮罩关闭（`PopupCloseOnMaskClick`）；`Dialog` / `Modal` 内容直入 CenterPopup
  卡片（去掉双层卡片），标题 18/25 粗体居中、正文 15/1.4、Dialog 按钮 45px 平分 +
  0.5px 分隔 + 主色 + 确认粗体、Modal 主按钮 49px 圆角 4 + 次按钮 25px 无底 + 20px
  间距；`ActionSheet` 改用 Popup 弹簧上滑 + 顶部 8px 圆角裁切、extra 18/12 居中、
  项 16px 内边距、取消区 FillContent 8px 上间隙白按钮 + SafeArea；`Modal` 关闭图标
  18px Weak 距角 8 padding4；`Toast` 黑 70% 圆角 8 max-width204、文字 12 内边距 /
  图标 35px 12 + 36px CheckOutline/CloseOutline / 48px SpinLoading、top20% / bottom80%
  定位；`NoticeBar` 默认 Weak 底白字、40px 高、SoundOutline 18px、关闭 24×24、
  左 8 / 右 12 间距；`Empty` 用 antd 64×41 原形插图、文字 14 Light 上距 8；`ErrorBlock`
  嵌入 antd 四态原形 SVG（100px）、标题 15 / 描述 12 Weak；`Result` 图标盒 64
  padding6 图标 52 mb20、标题 18、描述 13 Weak 上距 8、状态配色对齐 result.css；
  `Skeleton` 45%×32 标题与 18 行 / 末行 65%、rgba(190,190,190,.2) 与 1.4s 扫光；
  `Steps` 8px 状态圆点、水平 24px 指示器 / 纵向 1px 连线、标题 13 状态色、描述 12 Weak；
  `Card` 头部 46（15/1.4 粗体 + 13 extra）、0.5px 分隔；`Badge` 14px 高胶囊 / 10px
  圆点、`Tag` 17px 高；`Divider` 16px 外边距；`SpinLoading` 2px 呼吸弧 / `DotLoading`
  三点 2s 跳动；`ProgressBar` 8px 轨道 Border 底 + 主色填充 + 0.3s 宽度过渡 +
  56px 文本区，`ProgressCircle` 50px/3px 线宽 Border 轨；`Popover` 默认浅色（白底
  + 阴影）并新增 `PopoverDark`；`FloatingPanel` 28px 把手 20×3 横条 + 8px 上圆角；
  `ImageUploader` 12px 间距、80 格、14px 右上切角删除、失败红框、上传遮罩；`Image`
  占位默认 FillContent；`NumberKeyboard` 48px 键 / 22px 字 / 1px 网格线 / 25% 确认列 144px
  主色；`PasscodeInput` 40px 格 + 外框 8px 圆角 + 格间 1px 线；`VirtualInput` 去外框、
  17px 文本与 14px 清除；`SwipeAction` 自绘 track 弹簧 200/30 回弹与 20px 内边距动作键。
- **API**：保持 v2 已发布签名兼容——新增 `RateFloat` / `SelectorMulti` /
  `CascaderViewWith` / `FormVertical` / `SwitchCheckedText` / `SwitchUncheckedText` /
  `NoticeBarWrap` / `PopoverDark`、`CascaderOptionData.Disabled`、`CascadeOnChange` /
  `CascadeOnCancel` 与 Calendar 区间相关选项（均为兼容新增）。
- **样式铁律**：antd-mobile CSS 中不规则的组件级像素基准集中登记到
  `ant-mobile/cssbase.go`（`dip2`…`dip310`，含 IndexBar 气泡 25px 字号 `dip25`），其余间距走 `Token.Space`；`go run
  ./internal/check`、`go vet`、`mygo vet`、`golangci-lint` 全绿。
- **已知边界**：MyGo 文本排版的最小行框略高于部分 antd CSS 的小 line-height
  （如 15px 文本在 MyGo 为 22px 高），对高度有硬约束的控件（Tag 17 / Badge 14 /
  Selector 37 / Tabs 25 行高等）以显式容器尺寸补齐；跨平台字体度量差异仍属 §11 风险。

#### 12.6.1 全控件复核补漏（2026-12-19 第三轮）

逐控件再核对 antd-mobile v5.43.0 的 `*.css` / `*.js`，补齐上一轮遗漏：

- **布局 / 基础**：`AutoCenter` 内容包 `flex: 0 1 auto` 内层；`Grid` 格子
  `flex-basis:0; min-width:0`；`Footer` 去掉额外 padding、链接行 margin 8px 0、
  竖分隔线高 0.9em、左右 16px、页面底色；`WaterMark` 默认 rotate -22、gap
  24×48、tile 120×64、`rgba(0,0,0,.15)` 并按 `gap+tile` 步进居中排布；`Ellipsis`
  行高 1.5、overflow hidden、展开链接 13px；`Avatar` 底色对齐 Fallback 的
  #EEEEEE（`Border`）且图片按圆角裁剪；`Button` 补 mini+rounded 左右 9px、
  loading 包装 1.4em 行高；`Image` 默认 `fit: fill`（新增 `ImageFitFill`，保留
  `ImageFitCover`）；`Popover` 默认真正为浅色（白底 + 30px 阴影）并启用
  `PopoverDark`。
- **表单 / 列表 / 选择**：`List` 标题/描述/extra 显式 1.5 行高、可点击行默认显示
  右箭头（antd `showArrow = arrow ?? clickable`）；`CheckList` 未选中不预留 extra
  间距；`Form` label 文本显式 TextSecondary + 15/17px + 1.5 行高、child 区按
  flex 撑满；`Checkbox` / `Radio` 维持原生 SVG 与禁用规则；`Switch` loading 环
  按 spin-icon.js 的 1px 环弧比例；`ProgressCircle` 补 0.35s 弧长过渡；
  `SpinLoading` 补 0.8s 匀速旋转 + dashoffset 80↔30/1.2s + square 端点。
- **列表滚动 / 布局细节**：`Skeleton` 按块级 margin 折叠等效设置间距（行间 12、
  title 上下 16、末行后 12）；`Footer`/`WaterMark` 等同步 §12.6 数值。
- **反馈 / 输入**：`DialogAlert` 仅确认按钮（Dialog.alert）；`Modal` 正文
  下边距 12；`ActionSheet` 默认不显示取消区且 `closeOnAction=false`（新增
  `ActionSheetCloseOnAction` / `ActionSheetSafeArea`，示例显式开启）；
  `Toast` 纯文字 min-width 0；`NoticeBar` 实现 antd 跑马灯（2s 延迟、50px/s 循环）
  并新增 `NoticeBarOnClose`（关闭按钮不再触发整条 onClick）；`ImageUploader`
  上传中遮罩补 12px 文案（`Locale.ImageUploaderUploading`）；`PasscodeInput`
  默认密码点（新增 `PasscodePlain`）并修正格间分隔线 1px 位置；
  `NumberKeyboard` 按 number-keyboard.css 重写键区（0 占 2/3 + 自定义键 1/3、
  边框规则、25% 确认列退格 48/确认 144，移除错误「.」占位键）；
  `SwipeAction` 默认动作底色改为 Light；`FloatingBubble` 拖动 opacity 0.8、
  吸附边距 0；`ScrollMask` 默认 30px。
- **弹层高度**：`Cascader` 弹层不再裁掉列表底部 310px 内容区（高度由 Tabs +
  310 列表自然撑开）。
- **API**：兼容新增 `NoticeBarOnClose` / `ActionSheetCloseOnAction` /
  `ActionSheetSafeArea` / `PasscodePlain` / `PopoverDark` / `ImageFitFill`；同步
  `api/ant-mobile.txt`。
- **复核补丁（2026-12-19）**：`DialogAlert` 的 `hideCancel` 生效（仅确认按钮）；
  `CenterPopup` 的 `PopupShowCloseIcon` 真正关闭弹层；`CheckList` 对勾移入行尾
  extra 并常驻 12px 间距、禁用仅淡化内容子项；`Selector` 网格末行占位补齐列宽；
  `Avatar` 默认圆角 4px 不再被零值哨兵覆盖；`Button` 无边框高度按 border-width 0；
  示例弹层补关闭入口。- **已知边界**：`ResultPage` 仍为简单整页包装（保留既有 `func(func())` 签名），
  `TreeSelect` / `Dropdown` 维持本地简化交互形态；`Segmented` / `Tabs` 指示块在原记录
  为静态重排，**已在 §12.7 补齐滑动动画**；`ResultPage` 完整 antd 头部布局已在
  Round182（docs20 §190）通过兼容新增 `ResultPageWith(content, opts...)` 补齐，旧
  `ResultPage(content)` 仍保留为简单包装，调用方需迁到 With 才有完整形态。


### 12.7 交互状态与动效逐控件复核（2026-12-19 第四轮）

以 antd-mobile v5.43.0 每个组件的 CSS（`:active` / `transition` / `@keyframes`）
与 JS（`useSpring` / `useDrag` / `onFocus` / `onKeyDown`）为对照，逐控件核查交互
状态与动画，本轮修正与新增：

- **手势 / 物理动画**
  - `PullToRefresh`：接入 `ui.ScrollView().PullToRefresh` 真实下拉手势（阈值 60px），
    刷新期间显示 60px 状态文案（`PullLoading` 对齐 `加载中...`）；此前只有静态状态行。
  - `FloatingBubble`：改为 antd-mobile 默认行为——`axis="y"` 仅纵向拖动、窗口
    `bounds` 约束、`useDrop` 松手磁吸可选（`FloatingBubbleAxis/Magnetic/Offset/OnOffsetChange`）、
    默认 spring（mass 1 / tension 170 / friction 26）与拖动 opacity 0.8（150ms 过渡）。
  - `FloatingPanel`：高度改为 spring（tension 300 / friction 26）动画，拖拽时显示阻尼
    边界，松手按 `inertiaFactor`（默认 50）速度惯性预测并吸附最近锚点（新增
    `FloatingPanelInertiaFactor`）。
  - `SideBar` / `IndexBar` / `SwipeAction` / `Swiper` 复核触摸、回弹、气泡与翻转手势均已一致。
- **展开 / 切换动画**
  - `Collapse`：内容展开 / 收起改为 antd-mobile 的 spring（mass 1 / tension 200 /
    friction 25 / precision .01）+ `Collapse` 高度动画；箭头维持 0.3s ease 旋转。
  - `Tabs`：单个墨条随选中项以 spring（tension 300）滑动，页签自动滚动居中、
    左右 30px 滚动遮罩透明度 spring 淡入淡出，并支持 ←/→ 方向键切换（跳过禁用项）；
    `CapsuleTabs` / `JumboTabs` 补自动滚动与 `ScrollMask` 渐变遮罩。
  - `Segmented`：新增独立 thumb 元素以 0.3s `cubic-bezier(0.645,0.045,0.355,1)`
    平移 / 宽度过渡；禁用态仍保留选中 thumb、文字统一 Weak；文字色同曲线过渡。
  - `Switch`：轨道颜色、把手位置 / 阴影、内部文字留白 200ms `ease-in-out`；
    loading 旋转弧 1s linear。
  - `ProgressBar` 0.3s / `ProgressCircle` 0.35s 过渡曲线改为 CSS 默认 `ease`；
    `Rate` 0.3s、`Skeleton` 1.4s、`SpinLoading` 0.8s 旋转 + 1.2s 呼吸、
    `DotLoading` 2s 三点跳动、`NoticeBar` 2s 延迟 + 50px/s 线性循环复核一致。

> **Round157 §165 回归补齐**：为 ant-mobile `SpinLoading` / `DotLoading` 增正式逐帧回归（Light standard、220×160、`Painter.RepaintAfter`）：SpinLoading 2400ms、DotLoading 2000ms 后整图逐字节回初态，中段分别变化375/96字节，ReduceMotion 下500ms完全静止；不改绘制/动画实现。
- **按压 / 聚焦 / 显隐交互**
  - `Input` / `SearchBar` 清除按钮改为不可聚焦 div（`RoleButton`）+ 失焦后回焦，
    点击清除不丢焦点（仅按下前已聚焦时回焦）；清除图标 `:active` 变 Weak；
    `SearchBar` 清除按钮默认 `clearable=true`、`onlyShowClearWhenFocus=false`
    （有内容即显示，与 antd-mobile SearchBar 一致；显式 `SearchBarOnlyShowClearWhenFocus(true)`
    才随焦点显隐）；取消按钮 17px / 3×12 / 按压 8% 背景。
  - `Dropdown` 遮罩淡入；面板改由 `ui.AttachTo` 挂在锚点下方（空间不足自动翻面），
    修正此前在 Overlay 中绝对定位到窗口 (8,32) 的问题；面板自锚点方向弹簧滑入。
  - `PasscodeInput`：聚焦主色描边 + 2px 光晕、当前格 2px 光标 1s 线性闪烁、
    `PasscodeError(true)` 红色描边 + 光晕 + 3×100ms 左右抖动（新增选项）。
  - `VirtualInput`：可聚焦（`RoleTextField`、无焦点环）、聚焦后显示 2px 光标 1s
    闪烁、清除按钮仅聚焦且非空显示、清除不触发整框 onClick。
  - `ImageViewer`：轻点图片触发 `onClose`；75% 遮罩与图片/页码/关闭按钮作为
    整层从 0 淡入、关闭时整层淡出（Mask spring precision .01 / tension 250，
    Round257 补两拍生命周期使 Enter/Exit 真正生效）；捏合 / 双击缩放 / 横滑翻页经
    `Zoomable` + `PageView`。
  - `InfiniteScroll`：触底提前量由 60 改为 antd-mobile 默认 `threshold: 250`；
    失败 / 重试 / 无更多三态与文案保持。
  - `Toast`：`ToastDuration(0)` 改为常驻到 `ToastClear`（antd-mobile `duration:0`），
    负值尽快关闭，缺省仍 2s。
  - `Button` opacity 150ms 过渡；`Checkbox` / `Radio` 状态配色、禁用规则、
    `Switch` 禁用 / 加载拦截、`Stepper` 边界禁用与输入失焦格式化复核通过；
    `ActionSheet` / `List` / `CheckList` / `Collapse` 按压底色、`Input` 清除、
    `Selector` 选中三角、`Calendar` 日期点击 / 清空复核一致。
  - `SwipeAction`：展开到位后内容之上盖透明点击层（`settled` 信号），点击内容只
    收起并拦截内容自身点击；操作按钮点击收起状态同步复位。
  - `NoticeBar`：默认开启超宽跑马灯（真实 `ui.Text` 经 `LivePose` 线性位移，
    2s 延迟 / 50px/s 循环）；`NoticeBarScroll(false)` 可关闭退化为单行裁切。
  - 复核修正：`FloatingBubble` 3px 拖动手势阈值、拖动松手不触发 `OnClick`、拖动中
    持续回调 `onOffsetChange`；`IndexBar` 拖动松手点击不覆盖已选索引；`ImageViewer`
    单击延迟 250ms 以区分 `Zoomable` 双击缩放；`CenterPopup` 卡片裁切圆角；
    `Switch` 加载弧改用主题主色、轨道文字改用 `AnimateTo` 表达 200ms margin 位移。
- **已知边界**：`TreeSelect` 仍为本地简化树选择形态；`Picker` 未提供 `loading`
  头按钮禁用态（API 无此选项）；静止截图基线仅比较 Windows 平台。

### 12.8 Gallery 专业化与控件行为补齐（2026-12-20）

本轮以「每个控件都有真实可用示例 + 关键交互 / 可访问性接近 antd-mobile v5.43」为目标，
对 `gallery-mobile`、`samples/mobile` 与 `ant-mobile` 做了一次贯穿式补强。以下条目覆盖
此前 §12.5 / §12.6 中与之冲突的旧说明。

#### 12.8.1 示例与 Gallery 覆盖

- **控件页从 37 个补到 61 个，片段从 41 个补到 73 个**（13 个示例分组）：新增
  `samples/mobile/demos_extra.go`，补齐布局类（Divider / Space / Grid / AutoCenter /
  SafeArea）、导航类（Tabs / JumboTabs）、展示类（PageIndicator / Swiper）、录入类
  （Radio / DatePickerView / Cascader / CalendarPicker / CalendarPickerView /
  NumberKeyboard / VirtualInput / ImageUploader）、反馈类（ErrorBlock / Loading /
  Mask / Modal / PullToRefresh / SwipeAction / ResultPage）与其他（Dropdown），并支持
  真实交互（选图桩、下拉刷新、左滑更新列表、键盘联动、弹层关闭路径等）。
- **新增 `samples/mobile/coverage_test.go` 守卫**：解析 `ant-mobile/inventory_test.go`
  的 84 项清单（跳过 ConfigProvider 机制项），断言 83 个 component 均在示例源码中被
  `antmobile.<导出符号>(` 直接调用；并校验 Sample 元数据、`// sample:` 同源代码非占位、
  390×844 逐片段渲染、交互回归与新增 25 个控件页存在（Tabs 单独成页）。
- **修复 4 处占位源码**：`dialogDemo`、`actionSheetDemo`、`inputBasic`、`searchBarDemo`
  全部改为与 View 同源的导出函数并由 `sample.Extract` 提取；`Collapse` / `CheckSelector` /
  `SideTabsDemo` 的 View 改用提取的同名函数，消除「预览与复制代码不一致」。
- **修复 4 个严重示例缺陷**：`PopupDemo` 两个弹层补齐关闭图标与点击遮罩关闭（此前打开即困住）；
  `ModalDemo` 暴露次按钮（配合 Modal max-height 修复）；`SegmentedDemo` 拆分 Segmented
  与 CapsuleTabs 的独立信号（此前互相联动）；`DatePickerDemo` 改为按钮唤起底部弹层并回显
  当前日期（取消不改值、确认才写回）。`CascadeDemo` 的多列 Picker 改由 Popup 包裹、确定后
  回显选择并自动关闭；`CascadePicker` 与 `CascaderView` 使用独立信号。
- **示例矩阵补全**：Button 覆盖五色 × 实底 / 描边 / 朴素与 mini–large 四档，Tag 补默认色
  与五色，List / Card 示例有真实点击结果回显；Form 示例补 placeholder / value / Help，
  新增 `FormSubmitDemo`（垂直布局、重置 + 显式 submit、空值校验与结果回显）；CheckList
  示例显式传 `CheckListMultiple(true)`；`FloatingPanelDemo` 更新为 DIP 锚点（150 / 320，
  宿主 360px）；NavBar 示例补右侧内容。
- **Gallery 导航一致性**：新增 `openPage` / `openComponent` / `tabForPage`，从总览或分类页
  进入控件 / 状态矩阵时底部 TabBar 同步高亮；`back()` 返回上一级时同步复位页签（修掉
  「返回总览但页签仍停在状态 / 分类」）。总览与分类页卡片统一左对齐（修掉状态矩阵入口与
  分类卡被 ButtonBase 居中连排）；NavBar 启用 `NavBarSafeAreaTop(true)`、TabBar 启用
  `TabBarSafeAreaBottom(true)`，主题切换按钮扩大到 44px 高并带朗读名；`复制代码`
  改走 `antmobile.Toast` 宿主。补充 `gallery-mobile/main_test.go`：总览 / 页签 / 返回同步、
  主题切换、代码展开复制收起、安全区 inset 等测试。
- **状态矩阵补漏与纠偏**：补 ErrorBlock、Modal、SwipeAction；Radio 改用
  `RadioGroupHorizontal` + 分组禁用；Badge 补 `Badge("")` / `BadgeOn`；NumberKeyboard
  展示默认 4×3 与带确认列两种形态；CheckList 明确「多选 / 默认单选」；Form 状态补
  placeholder 与 Help；标题补 heading 语义。
- **可访问性**：Gallery 主内容区 `RoleMain`、页面 / 分组 / 卡片标题 `RoleHeading`；
  控件侧 Checkbox / Radio / CheckList 行补 `RoleCheckBox` / `RoleRadio`、实时 checked、
  focusable 与 Enter/Space；Switch 补 `RoleSwitch` + checked + 默认「已开启 / 已关闭」
  朗读名；Selector 改为 list/listitem + selected；List 可点击行、Card 可点击、NavBar
  返回区补 button 语义与 Enter/Space；NavBar / TabBar 根补 navigation，NavBar 标题补
  heading。

#### 12.8.2 控件行为与 API

以下均先有失败用例（瞬时点击 / 旧布局测不出的真实按住、键盘、取消路径等）再修复；
全部补了回归测试。

- **Avatar**：`AvatarIcon(Icon(...))` / `AvatarImage(...)` 的内联参数在调用方求值时就已
  挂到外层父节点，包装器只 `Style` 未重新挂载，出现「裸图标 + 空灰头像框」。改用
  `ReparentTo` 移入框内；新增头像框内深浅像素断言。
- **NavBar**：标题按 antd CSS `flex:auto` 显式设 `Basis(Auto)`，修复 FloatingPanel /
  CascadePicker 等较长英文名在 390px 上被过早省略的问题；返回区改 ButtonBase。
- **Input / SearchBar**：清除按钮（以及 SearchBar 取消按钮）加 `KeepFocus`，让按下 → 停留
  50ms → 释放的真实触摸不再因输入框失焦触发 Dynamic 卸载按钮而丢点击；补 hold-click 测试。
- **Form**：去掉 footer 级 `ObserveInput` 捕获（会把重置按钮 / 空白区点击也算提交，且漏掉
  键盘 Enter）。新增 `FormFooterSubmit(func(submit func()))` 显式传递提交动作；旧
  `FormFooter` 中无自身 OnClick 的 Button 在构建期自动继承提交回调，自带回调的按钮不触发；
  键盘 Enter 走 Button OnClick。保留旧测试并新增显式 / 旧式隔离与键盘提交测试。
- **CheckList**：对齐 antd `multiple:false` 默认单选（此前默认多选）；新增
  `CheckListMultiple(bool)`，保留 `CheckListSingle` 兼容（`true` 等同默认，`false` 变多选）。
  示例与状态矩阵显式传多选；补默认单选取消 / 多选叠加测试。
- **Selector**：`SelectorMulti` 默认改为多选（与名字一致），`SelectorMultiple(false)` 可回退；
  补选择列表 / selected 语义测试。
- **CascaderView / CascadePicker**：`CascaderView` 页签头从 `root.Children` 外移到内，修复
  「列表在上、页签在下」错位；`CascadePicker` 头部的取消 / 确定补 `open.Set(false)`
  （此前只调回调不关弹层），遮罩关闭不再重复触发 onCancel；补头序与关闭回调测试。
- **Picker / DatePicker**：滚轮改为草稿信号：滚动 / 点击仅改草稿，取消不改外部信号，确定才
  写回 selected / value 并触发回调；DatePicker 同样提供取消回滚。补取消回滚 + 确认提交测试。
- **CalendarPicker / CalendarPickerView**：`CalendarPicker` / `CalendarPickerRange` 弹层
  用草稿信号渲染视图，确认时才写回并只触发一次 OnChoose / OnRange（修复点选当天 / 区间
  第二击提前触发、关闭仍触发、确认再触发）；`CalendarPickerView` 的月份范围改为显式
  `CalendarMinDate/MaxDate` 优先，未设边界才用当前月..+6 月并按选中值扩展；CalendarRange
  中间日改实底主色 + 白字（仅 begin/end 圆角），与旧 Calendar CSS 一致。
- **NumberKeyboard**：默认改为 antd 4×3 等宽网格（1–9、最后一行自定义键 / 0 / 退格，无
  右侧列）；新增 `NumberKeyboardConfirmText(text)`，非空时渲染 25% 右侧列（退格 48 + 确认
  144）且 0 占 2/3；退格支持按住 700ms 后每 150ms 连续删除，松手停止；补默认 / 确认布局
  几何、长按与确认回调测试。
- **FloatingPanel**：`FloatingPanelAnchors` 从「宿主高度比例」改为 **DIP 高度**（对齐
  antd-mobile `anchors: number[]`，如 `{150, 320}`）；内部高度动画直接用 DIP，松手按
  速度 × inertiaFactor 预测吸附最近档位；示例宿主改 360px 并更新说明；补 DIP 档位断言。
- **SwipeAction**：点内容收起、点行外收起、点动作按钮统一走 `closeSwipe` 并触发
  `SwipeActionOnClose`；新增 `SwipeActionCloseOnTouchOutside(bool)`（默认开，用
  `OnPressOutside` 实现）；补关闭回调矩阵测试。
- **CenterPopup**：关闭图标从占布局流的首行改为绝对定位右上 `right/top 8px`；外层不裁切
  负责背景 + 动画 + 命中，内层负责圆角裁切内容，既不把内容下压 26px，又保留图标命中。
- **Modal**：body 的 `MaxHeight(Percent(70))` 相对自动内容高度计算会把次按钮「取消」裁掉；
  改为 `c.Size().Get().Height * 0.7`（70vh）；补取消按钮可见可点测试。
- **Button**：非 default 的 outline 边框改用语义色（antd `--border-color: var(--color)`）；
  outline / none 透明底按压态改为 8% 黑色覆盖层，修掉无按压反馈；补边框像素与按压态测试。
- **TabBar**：带 Badge 的图标 wrapper 覆盖为 `AlignSelf(Center)`，修复徽标图标相对标题
  左偏；无图标项居中仍保持 spec。
- **新增导出（兼容新增，无签名破坏）**：`CheckListMultiple`、`FormFooterSubmit`、
  `NumberKeyboardConfirmText`、`SwipeActionCloseOnTouchOutside`；`api-check` 报告均为
  Compatible changes，无需重生成基线。

#### 12.8.3 本轮门禁与遗留

门禁：`gofmt -l ant-mobile gallery-mobile samples ant gallery internal tools` 为空；
`go vet ./...`、`go run ./internal/check`、`mygo vet .` 通过；`golangci-lint run` 0 issues；
`go test ./... -count=1` 全绿；`apidiff api/ant-mobile.txt ./ant-mobile` 仅报告上述 4 个
Compatible changes；`go test ./ant-mobile -count=1`（含新增 a11y / 交互回归）通过，移动端
亮暗静态截图基线无变化（8 例 × 2）。

仍保留的边界（下一轮候选）：

- 示例分类仍是 7 个简化分类（缺 antd-mobile 官网的「引导」「实验性」独立分类；部分组件
  沿用历史分组，如 Segmented 在导航、Footer 在其他），未做 9 组 menu 级重排
  （已在 §12.9 完成：9 组 + 按控件归位）；
- 网络图片示例（Image / ImageUploader / ImageViewer）依赖 dummyimage，在断网 /
  无头静态渲染时显示占位底色（已在 §12.12 用内联 SVG 解决）；
- `TabsContentPadding` 仍是 header 后的 12px 占位（不是真正的内容面板 padding）；
  `CapsuleTabs` / `JumboTabs` / `SideBar` 尚不支持逐项 disabled；`Stepper` / `PickerView` /
  `Calendar` 的读屏细节仍可继续补；`Item` 级键盘导航（方向键）未完整覆盖；
- WASM / iOS / Android 构建冒烟与真机 / 模拟器逐控件人工测试仍属 M5 待办；
- 未重新运行桌面 Gallery 截图基线（本轮未改 `ant/` 与桌面示例，桌面测试全绿）。

### 12.9 官方 9 组信息架构、官方组件页与 Gallery 搜索（2026-12-20 续）

§12.8 补齐了示例「有无」与交互，但页面仍按 7 个历史分组归类，存在三类不专业之处：
（1）Segmented / Badge / NoticeBar / Calendar / Dropdown 等页面归错分类，且缺少官网的
「引导」「实验性」两组；（2）Icon、CapsuleTabs、IndexBar、Steps、ImageViewer、TextArea、
Checkbox、Selector、Slider、Stepper、Rate、PickerView、CascadePickerView、Empty、Result、
PasscodeInput、FloatingBubble 等官方组件只混在别的页面里，没有独立菜单项；（3）61 个
控件页只能逐组滚动，缺少搜索。本轮按 antd-mobile v5.43 官网菜单结构与信息架构收口。

#### 12.9.1 分类模型：按控件归位，而非按示例分组

- `samples/registry.go`：新增 `CatGuide`（引导）与 `CatExperimental`（实验性）；
  `sample.Sample` 新增可选 `Category Category` 覆写字段，并提供
  `sample.CategoryOr(smp, fallback)`。一个历史分组（如 `M-Display`）可以包含分属展示 /
  反馈 / 引导的控件页，页面归属由每个示例的有效分类决定，而非分组默认分类。
- `samples/pages.go`：`CategoryOrder` 末尾追加引导、实验性，供移动端按官网顺序使用；
  桌面没有这两类示例，Gallery 总览 / 侧栏 / docsite 均按空分类跳过，桌面 105 页 / 390
  片段统计不变。
- `gallery-mobile`：`catOrder` 改为官网 9 组顺序——通用、布局、导航、数据展示、数据录入、
  反馈、引导、其他、实验性；`compCategory` / `catComponents` 统一走 `CategoryOr`。
- 归位结果（按官网）：
  - 数据展示：Tag、Footer、FloatingPanel、WaterMark、InfiniteScroll、Segmented；
  - 引导：Badge、NoticeBar；
  - 实验性：TreeSelect、Calendar、CalendarPicker、CalendarPickerView、ImageUploader、
    NumberKeyboard、VirtualInput、ResultPage、Dropdown；
  - 数据录入：DatePicker、DatePickerView、Radio、Cascader、CascadePicker 等；Picker 保持
    Picker / PickerView / CascadePickerView 同族页。
- 多控件混合页拆分，避免跨分类或跨组件「搭便车」：
  - `SegmentedDemo` 仅保留 Segmented（禁用整组示例），CapsuleTabs 独立成页；
  - NoticeBar / Steps、Skeleton / Empty、Progress / Result、Loading / FloatingBubble、
    Popover / IndexBar、InfiniteScroll / ImageViewer 分别拆成独立控件页；
  - `M-Number` 拆为 Slider / Stepper / Rate / PasscodeInput 四个官网页并删除该临时页；
  - `M-Picker` 新增「底部滚轮选择」真实 Picker 弹层示例（取消回滚、确定写回并关闭），
    原 PickerView / CascadePickerView 示例保留为同族概览，同时另有独立官方页。

#### 12.9.2 官方组件页补齐（新增 17 页）

新增 `samples/mobile/demos_official.go`（6 个官方分类分组 + 17 个 interactive 示例，
`// sample:` 同源）与 `samples/mobile/official_pages_test.go`（17 个子测试覆盖点击 /
拖动 / 键盘 / 退格 / 取消 / 遮罩开关等路径）：

- 通用：`M-Icon`（12 个图标、18–24 DIP、主题语义色、切换强调色）；
- 导航：`M-CapsuleTabs`（受控选中 + 切换计数）、`M-IndexBar`（点按 / 拖动字母，回显城市组）；
- 数据展示：`M-Steps`（上一步 / 下一步、边界禁用、进度回显）、`M-ImageViewer`（打开 /
  横滑翻页 / 页码关闭 / 轻点关闭 / 关闭计数）；
- 数据录入：`M-TextArea`（字数统计 + 50 上限）、`M-Checkbox`（全选 / 半选 / 全选三态 +
  键盘）、`M-Selector`（单选三列 + 多选两列）、`M-Slider`（拖动 / 方向键 / 静音 / 重置）、
  `M-Stepper`（1–5 范围 + 边界钳制）、`M-Rate`（整星 + 半星 + 再点清零）、`M-PickerView`
  （点按 / 拖动滚轮）、`M-CascadePickerView`（省 → 市 → 区联动）；
- 反馈：`M-Empty`（空状态插图 + 点击回调次数）、`M-Result`（成功 / 失败 / 等待三态 +
  按钮计数）；
- 实验性：`M-PasscodeInput`（密码点 / 明文 / 错误态，输入 / 退格 / 重置）、
  `M-FloatingBubble`（拖拽改变位置、松手不触发点击、点按计数）。

当时（§12.9 轮）移动端口径：**19 个示例分组 / 77 个控件页 / 91 个示例片段**；随后 §12.18 增补 5 个本地扩展页与 6 个片段，**当前（2026-12-21 由 `TestMobileDemoMetadata` 日志核对）为 20 个示例分组 / 82 个控件页 / 97 个示例片段**。83 个 inventory
component 仍全部有直接调用示例（`TestInventoryComponentsDirectlyCalled` 通过）。
新增 `TestOfficialComponentPages` 守卫：逐页断言 77 个官方页面的分类归属并拒绝集合外的
临时页面；`TestMobileDemoMetadata` 额外校验有效分类属于 9 组、同一控件页跨分组分类一致。
`M-Other` 类别暂无页面（官网该组只有 ConfigProvider 机制，Gallery 不设页面），因此总览
实际渲染 8 个非空分类；「其他」保留在 `catOrder` 中以便后续有真实控件页时自动出现。

#### 12.9.3 Gallery 搜索与分类页信息

- `gallery-mobile/main.go`：新增 `query *ui.Signal[string]`；总览顶部放 `SearchBar`
  （占位「搜索控件或示例」+ 取消按钮）。`homeBody` 在 `ui.Dynamic` 内按 query 实时筛选，
  匹配控件名（含 `M-` 原名）、分类名、示例标题与说明；结果按官方分类分组展示并给出
  「找到 N 个控件」，无结果时展示带建议的空态卡片；搜索态隐藏状态矩阵入口与无关分类。
- 取消按钮清空 query；点底部「总览」页签清空搜索并恢复完整总览；从搜索结果进入控件页后
  返回仍保留关键词与结果（不丢失搜索上下文）。
- 分类页补分类定位说明、控件数与示例总数头部（如「数据录入 · 共 19 个控件 · 23 个示例」）；
  总览分组标题增加控件数量；保留原有安全区、页签同步与返回层级语义。
- 新增 `gallery-mobile/main_test.go` 用例：`TestGallerySearch`（真实输入聚焦 / 键入 / 空态 /
  取消恢复）、`TestGalleryOfficialCategories`（9 组顺序、跨组控件归位、`compCategory`
  覆写生效）；既有导航 / 返回 / 主题 / 安全区 / 代码操作测试全部继续通过。

#### 12.9.4 本轮发现并修复的组件问题

- **StepsOnChange 死 API**：`StepsOnChange` 只保存配置，从未在步骤点击时调用。现在
  `Steps` 在提供 `onChange` 时，横向 / 纵向步骤均暴露 `RoleButton`、可聚焦、支持点击与
  Enter / Space，并回调索引（受控 `current` 由调用方在回调内更新）；新增
  `TestA11yStepsOnChange`（横纵布局 + 键盘）。
- **ImageViewer 页码 0 起算**：信号 `page` 保持 0 起算，但展示沿用 antd ImageViewer 的
  1 起算页码（第一张显示 `1/3`，不再出现 `0/3`）；内部改 `page.Get()+1` 动态文案；
  更新 `overlay_test.go` / `complete_test.go` / 新示例测试。
- 其余为新示例接入验证，无新增 ant-mobile API 变更（仍为 4 个 Compatible additions）。

#### 12.9.5 验证与遗留

- `gofmt`、`go vet ./...`、`golangci-lint run`（0 issues）、`go test ./... -count=1`、
  `go run ./internal/check`、`mygo vet .` 通过；`apidiff` 仍仅报告 4 个兼容新增。
- `GALLERY_MOBILE_SHOTS` 输出 **87 张** 390×844 页面截图（当时口径）：1 总览 + 1 状态矩阵 +
  8 个非空分类页 + 77 个控件页；新增 17 页与总览 / 分类页已目检，无溢出或遮挡。
- 遗留（下一轮）：
  - 图片类示例（Image / ImageUploader / ImageViewer）当时仍依赖 dummyimage，断网 / 无头
    渲染显示占位底色（已在 §12.12 改用内联 SVG 解决；FloatingBubble 示例本身无远程图）；
  - `TabsContentPadding` 仍是占位而非真实内容面板、`CapsuleTabs` / `JumboTabs` / `SideBar`
    尚无逐项 disabled（均已在 §12.10 补齐）；`Stepper` / `PickerView` / `Calendar` /
    `IndexBar` 的读屏细节仍可补方向键与边界 disabled 语义；
  - WASM / iOS / Android 构建冒烟、真机 / 模拟器人工逐控件测试仍属 M5 待办；
  - 未改 `ant/` 与桌面示例，桌面 Gallery 截图基线保持通过。

### 12.10 Tabs 家族：内容面板、disabled 与读屏（2026-12-20 续 2）

§12.9 的官方页面补齐后，Tabs 家族仍有一处与 antd-mobile 文档不一致的核心能力：
官方 `Tabs` / `CapsuleTabs` / `JumboTabs` 的内容写在各自页签项里、由组件切换展示；
而本库的 `Tabs` 只输出页签行 + `TabsContentPadding` 的 12px 占位，内容必须由应用自己写
`ui.Dynamic` 复制一遍 switch，且 `CapsuleTabs` / `JumboTabs` / `SideBar` 没有 disabled
项、Tabs 页签也没有 tab / selected 语义。本轮补齐这一族的内容面板、禁用与无障碍能力。

#### 12.10.1 内容面板

- **Tabs**：新增 `TabsContent(func(index int)) TabsOption`。提供后 `Tabs` 在页签行下方
  用 `ui.Dynamic` 按 `selected` 切换当前面板（`RoleTabPanel`）；`TabsContentPadding` 默认
  true 时给面板 12px 内边距，传 false 可做通栏面板。**不传 `TabsContent` 时保持旧行为**
  （仅页签行 + 可选 12px 占位），已有 `ui.Dynamic` 用法全部兼容。
- **CapsuleTabs**：新增 `CapsuleTabsContent(func(index int)) CapsuleTabsOption`，在胶囊
  行下方渲染 12px 内边距的当前面板（`RoleTabPanel`）。
- **JumboTabs**：新增 `JumboTabsContent(func(index int)) JumboTabsOption`，在大号页签行
  下方渲染当前面板（`RoleTabPanel`）。
- 三个面板均在 `Dynamic` 内读取 `selected.Get()`，切换页签即换内容；禁用项即使被初始
  `selected` 指向也只决定高亮，不影响面板渲染（由应用保证初始值合法）。

#### 12.10.2 逐项禁用与键盘

- **CapsuleTabs** 新增 `CapsuleTabsDisabled([]bool)`：禁用项 50% 透明度、不可点击 /
  不可聚焦（`Disabled(true)` + `DimDisabled(false)`）；左右方向键切换会跳过禁用项并
  把焦点移到目标页签（与 Tabs 既有行为同规则）。
- **JumboTabs** 新增 `JumboTabsDisabled([]bool)`：同样 50% 透明度 + 不可点击 / 聚焦；
  方向键从末个可选项继续右移时循环回首个可选项、跳过禁用项。
- **SideBar** 新增 `SideBarDisabled([]bool)`：禁用项降透明、不可点击 / 聚焦，不改变
  当前选中项与相邻行的凹角绘制。
- 禁用的页签 / 侧栏项保留在布局中占位（不塌陷），外观与 antd-mobile 的 0.5 透明度一致。

#### 12.10.3 无障碍语义

- **Tabs**：页签行 `ScrollView` 设 `RoleTabList`；每个页签
  `RoleTab` + `Label(页签文案)` + `AccessSelected(func() bool { return selected.Get()==idx })`，
  禁用页签保留 disabled 状态；内容面板 `RoleTabPanel`。
- **CapsuleTabs / JumboTabs**：同样使用 `RoleTabList` / `RoleTab` / `RoleTabPanel`、
  label、selected 与 disabled 状态。
- **SideBar**：列表根 `RoleList`；每个侧栏项 `RoleListItem` + `Label` + `AccessSelected`，
  禁用项暴露 disabled。
- 读屏名称 / 选中态在切换后即时变化，测试以 `AccessByRole(RoleTab/RoleListItem, ...)` 校验。

#### 12.10.4 示例与验证

- 示例更新：
  - `M-Tabs`「页签行与内容联动」改用 `TabsContent` 真实内容面板（全部 / 待付款 / 已取消，
    已完成禁用），不再在示例里重复 `ui.Dynamic` switch；
  - `M-JumboTabs`「大号页签」改用 `JumboTabsDisabled`（年付禁用）+
    `JumboTabsContent`（当前方案详情），文案说明方向键跳过禁用项；
  - `M-SideBar`「侧栏与页签行」SideBar 增加禁用的「下架」，Tabs 用 `TabsContent` 展示
    对应订单内容；
  - 状态矩阵 `Tabs / CapsuleTabs` 与 `SideBar` 行补禁用态。
- 新增测试：
  - `ant-mobile/tabs_test.go`：`TestTabsContentPanels`（内容切换 + RoleTab 选中态）、
    `TestCapsuleTabsDisabledContentKeyboard`、`TestJumboTabsDisabledContentKeyboard`、
    `TestSideBarDisabledA11y`；既有 `TestTabsSelect` / `TestTabsKeyboard` /
    `TestCapsuleTabs` / `TestJumboTabs` / `TestSideBarSelect` / `TestTabsNilSignal` 全部通过；
  - `samples/mobile/coverage_test.go`：`TestTabsFamilyDemos`（Tabs / JumboTabs / SideBar
    三组示例的内容切换与禁用拦截）。
- 新增导出（均 Compatible additions）：`TabsContent`、`CapsuleTabsDisabled`、
  `CapsuleTabsContent`、`JumboTabsDisabled`、`JumboTabsContent`、`SideBarDisabled`；
  `apidiff` 检查通过，无需重生成基线。
- 新渲染 87 张截图复核：Tabs / JumboTabs / SideBar 页面内容面板与禁用态正常、无溢出；
  SideBar 侧栏禁用项灰显，Tabs 内容在窄宽侧栏右侧正常折行。
- 遗留（下一轮）：Stepper / PickerView / Calendar / IndexBar 的读屏与方向键细节、离线图片
  fixture、WASM / iOS / Android 真机冒烟；`Tabs` 采用 builder 选项而非 React children
  列表是 Go 侧的既有 API 形态，已由 `TabsContent(func(index int))` 覆盖同一能力。

### 12.11 数据录入与日期控件的键盘 / 读屏（2026-12-20 续 3）

§12.10 补齐 Tabs 家族后，剩余的主要可访问性缺口集中在数据录入与日期选择：
Stepper 的输入框没有朗读名、上下界按钮仍可聚焦 / 可点（只靠回调里的 if 拦住）；
IndexBar 只有指针手势；PickerView 滚轮虽有 slider 角色与 Up/Down，但没有当前值 / 范围
与列名；Calendar / CalendarPickerView 日期格是纯 `Box`，只能鼠标 / 触摸点选。
本轮把这几类控件的键盘与读屏语义补齐（不改变既有指针交互与视觉）。

#### 12.11.1 Stepper

- `StepperAriaLabel(label)` 绑到内部输入框的 `RoleTextField` 上（此前只挂在外层无角色
  Row，读屏聚焦输入框读不到名字；外层重复 label 会干扰按名聚焦）；去掉外层行 label。
- 减 / 加按钮的 `Disabled` 改为动态判断：整组禁用、到达 `min`（减）或 `max`（加）时
  暴露 disabled，`tt.AccessByRole(RoleButton,"减少").Disabled` 为 true；仍保留灰色图标，
  不进入 ButtonBase 的整块淡化（`DimDisabled(false)`），回调内的 guard 保留为双保险。
- 新增键盘解析（聚焦输入框）：
  - ↑ / ↓ 按 `StepperStep` 增加 / 减少并钳制在 `StepperRange` 内；
  - Home 跳到 `min`，End 跳到 `max`（未设 `StepperRange` 上限时不响应 End）；
  - 按钮点击或键盘步进后主动同步展示文本（修复输入框聚焦时 Watch 不覆盖导致数字未变的问题）。
- 新增 `TestStepperA11yKeyboard`；既有 `TestStepperStep`（边界处继续点加号仍可定位且不改值）
  与 `TestSliderStepper` 保持通过。

#### 12.11.2 IndexBar

- 索引条根 `RoleList`；每个索引项 `RoleListItem` + `Label(字母)` +
  `AccessSelected(selected==idx)`，仍可聚焦。
- 新增键盘：↑ / ↓ 逐项移动并在两端钳制，Home / End 跳首尾；与点击、拖动共用同一
  `selected` / `IndexBarOnSelect` 通路，并把焦点移到目标项。
- 新增 `TestIndexBarA11yKeyboard`；既有触摸、拖动、单击不覆盖已选、nil 契约测试全部通过。

#### 12.11.3 PickerView / 滚轮 / DatePicker 列名与读屏值

- 新增 `PickerAriaLabel(label)`：单列 Picker / PickerView 朗读名直接用该标签；未设置时
  回退 `PickerTitle`；多列从第 2 列起追加 ` 2` / ` 3` 序号。`Picker` 的草稿 / 确认逻辑不变。
- 滚轮（`wheel.go`）之前只设 `RoleSlider` + Focusable + Up/Down；现在：
  - 暴露读屏 `Value`（当前选项文案）与 `Range(0, n-1, 当前索引)`；
  - 增补 Home / End 跳到首 / 尾项（与 Up / Down 共用 clamp，不会越界）；
  - 新内部 `pickerWheelFillLabeled` 供 Picker / PickerView / DatePickerView 传入列名；
    `pickerWheelFill` 保留为无标签 wrapper（Cascader 等既有调用不受影响）。
- `Locale` 新增 `WheelYear / WheelMonth / WheelDay`（默认「年 / 月 / 日」），
  `DatePickerView` 的年 / 月 / 日三列各带本地化朗读名；`DatePicker` 复用同一三列渲染。
- 示例 `M-PickerView` 传 `PickerAriaLabel("星期")` 并在说明 / 底部提示中补充方向键、
  Home / End 操作；既有点击、拖动、回显测试继续通过。
- 新增 `TestPickerViewA11yKeyboard`（slider 名、Value/Now/Max、Down/End/Home/越界钳制）与
  `TestDatePickerViewA11yLabels`（年 / 月 / 日三列名与值）。

#### 12.11.4 Calendar / CalendarPickerView

- 日期格（旧 `Calendar` 与 `CalendarPickerView` / `CalendarPickerViewRange` 共用网格）由纯
  `Box` 改为可聚焦 `RoleButton`：
  - `Label` 为完整 ISO 日期（如 `2026-12-10`），读屏不再只听到「10」；
  - `AccessSelected` 反映单日选中 / 区间开始、结束与中间日；禁用日期（min/max 之外）
    暴露 `AccessDisabled` 且不进入焦点顺序；
  - 视觉、点击选择、区间两击、清除与月份范围逻辑保持不变。
- 旧 `Calendar` 键盘：
  - ← / → 移动 1 天，↑ / ↓ 移动 7 天；Home / End 跳当月首 / 末日；
  - 方向键只移动焦点，不立即改值；Enter / Space 才选中当前焦点日（对齐常见日期网格
    a11y 习惯）；处于相邻月格的焦点日按 Enter 时沿用点击的「翻月并选中」语义；
  - 跨月移动时自动切换月份并聚焦目标格：`pendingFocus` 记录目标日期，`cellsByDate`
    在 `Dynamic` 重建时填充，`Effect` 处理同月聚焦，跨月则由 `Dynamic` 末尾的
    `c.After(0, …)` 在新格挂载后聚焦（避免 Effect 早于重建执行导致焦点丢失）；
  - 到达 `CalendarMinDate` / `CalendarMaxDate` 边界的方向键被拦截、焦点不移动。
- `CalendarPickerView` / `CalendarPickerViewRange` 同样支持 ↑ / ↓ / ← / → / Home / End
  与 Enter / Space；可滚动月列表跨月共享 `pickerCells` 与 `pendingPickerFocus`，
  目标日期仅在已渲染月份范围内移动（越界 / 被 min/max 禁用时拦截）。
- 新增 `TestCalendarA11yKeyboard`（焦点 vs 选中分离、Enter 选择、跨月翻月聚焦、maxDate
  边界、minDate 不可聚焦）与 `TestCalendarPickerViewA11yKeyboard`（选中语义、跨月聚焦、
  Enter 写回）。既有 Calendar / CalendarRange / 月份边界 / CalendarPicker 确认阶段测试全绿。

#### 12.11.5 验证与遗留

- 新增导出（Compatible additions）：`PickerAriaLabel`；`Locale` 新增 `WheelYear` /
  `WheelMonth` / `WheelDay` 字段（旧代码用带字段名或零值构造不受影响）。
- 门禁：`gofmt`、`go vet ./...`、`go run ./internal/check`、`mygo vet .` 通过；
  `golangci-lint run` 0 issues；`go test ./... -count=1` 全绿；`apidiff` 仅报告兼容新增。
- 遗留（下一轮）：离线图片已由 §12.12 的内联 SVG 解决；WASM 构建通过（见 §12.12），
  iOS / Android 真机与模拟器逐控件人工测试仍需对应工具链；Cascader 家族的列级朗读名已由
  §12.13 的 `CascadeAriaLabels` / `CascadePickerViewWith` 补齐；其余细节（如 PickerView 的
  loading 态、Stepper 的长按连续步进）按需再评估。

### 12.12 离线内联 SVG 图片与 WASM 构建冒烟（2026-12-20 续 4）

§12.8–§12.11 一直登记的「断网 / 无头截图下 Image / ImageUploader / ImageViewer 显示占位
底色」本轮解决：不新增控件 / 不引入外部资源管线，让 `Image` 的 `src` 额外接受**内联 SVG
标记**，并让 ImageUploader 缩略图复用同一路径。

#### 12.12.1 Image / ImageUploader 行为

- `antmobile.Image(src, opts...)`：若 `strings.TrimSpace(src)` 以 `<svg` 开头，则用
  `ui.ParseSVG` + `ui.Image(svg).Fit(fit)` 本地同步解析渲染（无网络、无异步占位）；
  `ImageWidthDIP` / `ImageHeightDIP` / `ImageRadiusDIP` / `ImageFit` / `ImageOnClick` /
  `ImageAriaLabel` 照常生效；`ImagePlaceholder` 对本地图忽略。解析失败或普通 URL 仍走
  netimage 原路径，HTTP 缓存 / 淡入 / 占位行为不变。
- 这属于 `Image` 字符串源格式的向后兼容扩展（普通 URL 行为不变），**没有新增导出 API**。
- `uploader.go` 缩略图从 `netimage.Image(item.URL)` 改为
  `Image(item.URL, ImageFit(ImageFitCover))`：`ImageUploadItem.URL` 现在既可传远端 URL，
  也可传内联 SVG 标记；移除 uploader.go 对 netimage 的直接依赖。上传中遮罩、失败红描边、
  移除角标与数量限制保持不变（既有 `TestImageUploader*` / 示例移除测试通过）。

#### 12.12.2 示例离线化（samples/mobile 不再含 dummyimage）

- `M-Image`「滚动遮罩与图片」：图片换为蓝色山景 / 太阳内联 SVG，仍展示圆角与 Cover；
- `M-ImageViewer`：3 张 390×520 内联 SVG 插画（蓝 / 绿 / 橙），打开、横滑、轻点关闭均可；
  页码已改为只读 status、关闭改走右上关闭按钮（Round 7 §12.19；示例文案与交互测试需随之
  更新）；离线打开查看器也能看到插画而非灰块；
- `M-ImageUploader` 两段示例：初始封面、选图桩追加的 4 色图、上传中 / 失败格全部改为
  内联 SVG 预览（上传中深色遮罩内仍可见插画，失败格红色描边 + 红底插画）。
- `samples/mobile/*.go` 中 `dummyimage` 引用清零；真实项目可继续在 `src` / `URL` 填
  `https://...`，离线示例 / 本地插画填 `<svg ...>` 即可。
- 新增 `TestImageInlineSVGOffline`（读屏名可定位、120×60 尺寸、中心像素为 #1677ff）；
  重渲染 87 张截图复核 Image / ImageUploader 已显示彩色插画，无布局变化。

#### 12.12.3 构建冒烟

- **WASM**：`GOOS=js GOARCH=wasm go build -o <temp>/gallery-mobile.wasm ./gallery-mobile`
  成功（约 32.4 MB，未执行浏览器运行；仅编译链接冒烟）。
- **Android**：在无 Android NDK / 未启用 cgo 的 Windows 环境下
  `GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build ./gallery-mobile` 失败于上游
  `purego/dl`（`undefined: cgo.Dlopen/Dlsym/Dlclose`）与 mygo `internal/mobile/native.go`
  （`undefined: onUIThread / hostLog`），属于 Android 原生工具链 / cgo 前置条件缺失，并非
  本仓库代码回归；需在安装 Android NDK 并按其构建指引后重试。
- **iOS**：Windows 无法构建 / 运行，仍留给 macOS + Xcode 环境；真机 / 模拟器逐控件人工
  测试继续作为 M5 待办。

#### 12.12.4 门禁与遗留

- `gofmt`、`go vet ./...`、`go run ./internal/check`、`mygo vet .` 通过；
  `golangci-lint run` 0 issues；`go test ./... -count=1` 全绿；`apidiff` 仍仅报告既有
  Compatible additions（本轮无新导出）。
- 遗留：Cascader 列级显式朗读名已在 §12.13 补齐；PickerView 的 loading 态；Stepper 长按
  连续步进；Android / iOS 真机与模拟器逐控件人工测试（需对应工具链 / 设备）；桌面截图
  基线未受影响。

### 12.13 Cascader 家族列级朗读名与页签语义（2026-12-20 续 5）

§12.11 / §12.12 遗留的最后一项读屏细节：轮盘型级联（`CascadePickerView` / `CascadePicker` /
`Cascader` 的 Picker 变体）各列滚轮虽能读出当前值与范围，但没有「省份 / 城市 / 区县」列名；
`CascaderView` 的页签和列表项也只是普通按钮，没有 tab / selected 语义。本轮补齐。

#### 12.13.1 新增 API（均兼容新增）

- `CascadeAriaLabels([]string)`：按层级给级联各列设置朗读名（如
  `{"省份", "城市", "区县"}`，长度不足的列保持无名）；可用在 `CascadePicker`、
  `CascadePickerViewWith`、`Cascader` / `CascaderViewWith`。
- `CascadePickerViewWith(selected, data, opts ...CascadeOption)`：带选项的内嵌级联滚轮；
  原 `CascadePickerView(selected, data)` 签名保持不变（内部委托 With），避免破坏 API 基线。
- 滚轮列通过 §12.11 的 `pickerWheelFillLabeled` 传入列名，与当前值 / Range 组合；
  `CascadePicker` 弹层与 `CascadePickerViewWith` 均已透传 `CascadeAriaLabels`。
- `CascaderViewWith` 的页签头：
  - 行 `RoleTabList`；每个页签 `RoleTab` + `AccessSelected`；
  - 朗读名为「列名 + 空格 + 当前值」：如 `省份 浙江`、`城市 请选择`（未选层用
    `CascaderPlaceholder` 占位），未提供 `CascadeAriaLabels` 时回退只用当前值；
  - 列表项 `ButtonBase` 增加 `Label(选项文字)`、`AccessSelected(当前选中)`，禁用项暴露
    `AccessDisabled`，保留既有点击选择 / 再点取消 / 自动跳到下一层行为。
- 新增组件测试：`TestCascadeAriaLabels`（三列名 + 值；城市列下移联动区县值与选项）、
  `TestCascadePickerPopupAriaLabels`（弹层内两列名）、`TestCascaderViewA11yTabs`
  （页签朗读名 / 选中态、杭州列表项 label / selected、点击页签切回）。

#### 12.13.2 示例与验证

- `M-CascadePickerView` 官方示例改用 `CascadePickerViewWith(..., CascadeAriaLabels(
  {"省份","城市","区县"}))`；`M-Picker` 的内嵌滚轮示例补 `PickerAriaLabel("日期")` 与
  级联 `省份 / 城市` 列名；`CascadeDemo` 的 `CascadePicker` 弹层传三列名。
- 既有级联测试（深度、路径、确认 / 取消关闭、页签头在列表上方、独立 CascaderView）全部
  保持通过；示例交互测试（点击选项、切换省份联动、弹层确定 / 取消）保持通过。
- `gofmt`、`go vet ./...`、`go run ./internal/check`、`mygo vet .`、`golangci-lint run`
  （0 issues）、`go test ./... -count=1` 全绿；`apidiff` 新增 `CascadeAriaLabels`、
  `CascadePickerViewWith` 均为 Compatible additions。
- 遗留：PickerView loading 态（需先核对上游 v5.43 的 loading 表现与禁用范围）、Stepper
  长按连续步进（非上游默认行为，按需评估是否作为本地扩展）；Android / iOS 真机 / 模拟器
  人工逐控件测试仍需对应工具链与设备；桌面截图基线未受影响。

### 12.14 Rate / RateFloat / Slider 的键盘与读屏收尾（2026-12-20 续 6）

§12.11 逐控件扫读屏时发现：Slider 走 MyGo 原生 `ui.SliderBase`，天然带
`RoleSlider` / Focusable / Range / Step / 方向键；但自建的 **Rate / RateFloat**
只挂了 `Label`，整颗评分行没有角色、不可聚焦、也没有任何键盘路径（只能指针点 / 拖）。
本轮补齐 Rate 的 slider 语义与键盘，并给 Slider 补回归守卫。

#### 12.14.1 Rate / RateFloat

- `root` 暴露 `RoleSlider` + `Range(0, max, get)` + `Step(1 或 0.5)` +
  `Value(当前分值)` + `AccessDisabled(disabled)`；`RateAriaLabel` 仍作为朗读名。
- 非禁用时 `Focusable()`，键盘：
  - `←` / `↓` 减少 1（半星模式 0.5），`→` / `↑` 增加 1（0.5）；
  - `Home` 到 0，`End` 到 `RateCount` 上限；
  - `Backspace` 在 `clearable`（默认开）时清零；
  - 全部经内部 `apply` 钳制并触发 `RateOnChange`，与指针点击 / 拖动共用同一状态通路
    （指针的「再点当前分值清零」行为保持不变）。
- 禁用时整行 `Disabled(true).DimDisabled(false)` + slider `AccessDisabled`，不进入焦点。
- 新增 `TestRateA11yKeyboard`：整星（Value / Now / Max / Step=1；Right→1、End→5、
  Left→4、Backspace→0、onChange 计数）与半星（3.5、Step=0.5；Right→4、Down→3.5、
  Home→0）；`M-Rate` 示例说明 / 底部提示同步补充键盘操作，原有按星位点击、半星与清零
  测试（`RateOfficial` 子测试）保持通过。

#### 12.14.2 Slider 回归守卫

- 未改 Slider 实现；新增 `TestSliderA11yKeyboard`：`SliderAriaLabel("音量")` 下
  `AccessByRole(RoleSlider,"音量")` 应 Focusable 且 `Now=40 / Max=100 / Step=5`；
  Right→45、Home→0、End→100，确保外层样式 / 标签包装没有破坏原生 SliderBase 的语义。

#### 12.14.3 验证与遗留

- 无新增导出（Rate / Slider 仅行为 / 语义增强）。
- `gofmt`、`go vet ./...`、`go run ./internal/check`、`mygo vet .` 通过；
  `golangci-lint run` 0 issues；`go test ./... -count=1` 全绿；`apidiff` 无新增变更。
- 遗留：PickerView loading 态（待核对上游 v5.43 loading 表现）、Stepper 长按连续步进
  （非上游默认行为，按需评估）、Android / iOS 真机 / 模拟器人工逐控件测试（需对应工具链
  与设备）；桌面截图基线未受影响。

### 12.15 Gallery 暗色主题 87 页渲染覆盖（2026-12-20 续 7）

此前 `gallery-mobile` 的逐页截图（`GALLERY_MOBILE_SHOTS`）只渲染亮色；暗色主题只有
总览切换、组件级 golden 与零散交互测试覆盖，当时的 77 个控件页的暗色表现没有逐页目检证据。
本轮补上暗色渲染通道与回归测试。

#### 12.15.1 渲染工具

- `gallery-mobile/render_test.go` 抽出 `galleryRenderPages`（总览 / 状态矩阵 / 分类 /
  控件详情统一清单）与 `renderGalleryPages(t, dir, dark)`；
  `TestRenderPages`（`GALLERY_MOBILE_SHOTS`）保持亮色输出。
- 新增 `TestRenderDarkPages`：环境变量 `GALLERY_MOBILE_SHOTS_DARK=<目录>` 时设置
  `g.dark.Set(true)` + `antmobile.Apply(antmobile.Dark())` 渲染同一份 87 张页面截图
  （`home`、`states`、当时 8 个非空分类页、77 个控件页）。
- 本轮实际执行 `GALLERY_MOBILE_SHOTS_DARK=.mygopreview/gallery-mobile-dark1` 输出
  87 张暗色 PNG，逐页抽查：
  - 总览 / 分类页：卡片底色（`Background`）、页面底 `pageBg`、TabBar / NavBar、
    搜索栏、分类数字与弱文案均随暗色 Token 切换；
  - Button / Form / Tabs / Calendar / DatePicker / Card / Popup / Loading / Skeleton /
    ErrorBlock / Empty / ResultPage / NumberKeyboard / ImageUploader / FloatingPanel：
    边框、输入框填充、选中态、禁用态、描边按钮、键盘网格、插画背景均正常；
  - NoticeBar 保持既定「Weak 底 + 白字」（暗色 Weak=#808080），Swiper 与离线 SVG
    插画本身保留演示色，未出现白底卡片 / 黑字不可读等遗漏覆写。
- 未发现需要修改控件 Token 的暗色缺陷；本项为可重复的目检 / 回归通道，不改默认亮色截图
  口径（仍为 87 张）。

#### 12.15.2 暗色回归测试

- 新增 `TestGalleryDarkThemePages`：通过真实「暗」按钮切换后，在暗色主题下依次打开
  M-Button / M-Form / M-Calendar / M-NumberKeyboard / M-ImageUploader，断言每页
  仍有标题文本并出帧（防暗色重建 panic / 丢页）。
- 环境变量渲染测试默认跳过（不增加普通 `go test ./gallery-mobile` 时长）；手动执行：
  `$env:GALLERY_MOBILE_SHOTS_DARK='<目录>'; go test ./gallery-mobile -run TestRenderDarkPages -count=1`。

#### 12.15.3 验证与遗留

- `gofmt`、`go vet ./...`、`go run ./internal/check`、`mygo vet .` 通过；
  `golangci-lint run` 0 issues；`go test ./... -count=1` 全绿；本轮无导出 / 组件逻辑变更，
  `apidiff` 无新增。
- 遗留：PickerView loading 态（待核对上游 v5.43 行为）、Stepper 长按连续步进（非上游默认，
  按需评估）、Android / iOS 真机 / 模拟器人工逐控件测试（需对应工具链与设备）。

### 12.16 Dialog / Modal / ActionSheet 的对话框语义与 Esc 关闭（2026-12-20 续 8）

逐控件读屏扫查覆盖完表单 / 评分 / 日历后，发现弹层类组件的交互虽完整，但
`Dialog` / `Modal` / `ActionSheet` 的弹层内容没有 `dialog` 语义、标题与正文没有
作为朗读名 / description 暴露，键盘也不能用 Esc 取消（只有 Popover 有 Esc）。
本轮补齐这一组基础无障碍语义。

#### 12.16.1 语义与朗读名

- **Dialog**：卡片内容 `RoleDialog`；`Dialog` 的标题作为 `Label`（朗读名），
  `DialogContent` 作为 `Description`；命令式 `DialogAlert` / `DialogConfirm` 复用同一实现。
- **Modal**：内容 `RoleDialog`；标题作 `Label`（无标题时回退用正文），`ModalContent`
  同时作 `Description`；右上关闭图标保留「关闭」朗读名与按钮语义。
- **ActionSheet**：面板根 `RoleDialog`，`ActionSheetExtra` 作朗读名；每个动作项显式
  `Label(动作文字)`，动作描述 `Description` 作为辅助说明，禁用项暴露 disabled
  （同时保留既有的 40% 透明度、不响应点击）。
- 新增 `TestDialogModalActionSheetA11yRoles`：分别校验三者 `AccessByRole(RoleDialog, …)`
  的标题 / description，ActionSheet 动作项名称、描述与禁用态；点击取消关闭路径保持通过。

#### 12.16.2 Esc 关闭

- `Dialog` / `Modal` / `ActionSheet` 的弹层内容挂 `OverlayShortcut(0, ui.KeyEscape, …)`：
  - Dialog Esc → `open=false` 并触发 `DialogOnCancel`（语义等同取消）；
  - Modal Esc → `open=false` 并触发 `ModalOnCancel`（未设回调时仅关闭）；
  - ActionSheet Esc → 走统一 `close(nil)`：`open=false` 并触发 `ActionSheetOnClose`
    （与点取消 / 遮罩一致，不重复触发）。
- 不要求焦点先落在按钮上；普通 `Popup`（非对话框用途）不自动绑定 Esc，避免与选择器 /
  菜单型弹层的既有键位冲突（Popover 继续保留自己的 Esc）。
- 新增 `TestOverlayEscapeClosesDialogs`（Dialog / Modal / ActionSheet 三个子测试：
  Esc 后 open 信号、回调次数）；既有 Dialog / Modal / ActionSheet 确认、取消、遮罩关闭、
  关闭图标与命令式形态测试全部通过。

#### 12.16.3 验证与遗留

- 无新增导出（仅语义 / Esc 行为增强）；`gofmt`、`go vet ./...`、`go run ./internal/check`、
  `mygo vet .` 通过；`golangci-lint run` 0 issues；`go test ./... -count=1` 全绿；
  `apidiff` 无新增。
- 遗留：PickerView loading 态（待核对上游 v5.43 行为）、Stepper 长按连续步进（非上游默认，
  按需评估）、通用 Popup 的焦点陷阱 / Esc 策略仍可后续评估、Android / iOS 真机 / 模拟器
  人工逐控件测试（需对应工具链与设备）。

### 12.17 Segmented / TabBar / PageIndicator 的选中态与键盘（2026-12-20 续 9）

延续逐控件读屏扫查：导航 / 切换类组件里，Tabs / CapsuleTabs / JumboTabs / SideBar /
IndexBar 已具备 selected + 键盘，但 **Segmented** 只有外层 `SegmentedAriaLabel`，页签项
没有 role / selected 也没有方向键；**TabBar** 只有 navigation landmark，每个导航按钮
没有朗读名与选中态；**PageIndicator** 是纯装饰圆点，读屏完全不知道当前页码。本轮补齐。

#### 12.17.1 Segmented

- 组容器 `RoleTabList` 并承接 `SegmentedAriaLabel`（此前标签挂在无 role 的外层 Box 上）；
  每个分段 `RoleTab` + `Label(分段文字)` + `AccessSelected(selected==idx)`。
- 非整组禁用时支持键盘：`←/→` 循环切换（首项左移回末项、末项右移回首项），`Home/End`
  跳首 / 尾；切换后更新 `selected` / `SegmentedOnChange` 并把焦点移到目标分段；点击路径不变。
  `SegmentedDisabled(true)` 整组禁用时所有分段保持 disabled、无键盘切换。
- 新增 `TestSegmentedA11yKeyboard`：tablist 朗读名、日项 selected / Focusable、Right→周、
  End→月、末尾 Right 循环、首项 Left 循环、Home→日、点击月后 selected 与 onChange。
- 既有 `TestSegmented`（受控点击 / 禁用）、`TestSegmentedNilSignal`、pixel 尺寸测试全通过。

#### 12.17.2 TabBar

- 每个导航项（ButtonBase）补 `Label(TabBarItem.Title)` + `AccessSelected(selected==idx)`：
  带图标 / 徽标的嵌套结构不再依赖子文本自动取名，当前项可被读屏识别；ButtonBase 自带
  Enter / Space 激活与焦点。
- 新增 `TestTabBarA11ySelection`：首页为 selected button、点击「我的」（含徽标）后
  `selected` / `TabBarOnChange` 更新、选中态迁移、首页取消选中。
- Gallery 底部页签与所有既有 TabBar 测试（点击、安全区、徽标位置）保持通过。

#### 12.17.3 PageIndicator

- 圆点行暴露 `RoleStatus` live region；`Label` 用动态函数随 `page` 更新：
  新 `Locale.PageIndicatorFormat`（默认「第 %d / %d 页」）格式化为「第 3 / 5 页」等，
  页码越界时钳制到 0..count-1；`count<=0` 时为空。
- `Swiper` 内嵌的 PageIndicator 自动受益；无额外焦点 / 操作（页码本身是状态展示）。
- 新增 `TestPageIndicatorA11yStatus`：初始 page=2 → status 名「第 3 / 5 页」且角色
  RoleStatus；page→4 后更新为「第 5 / 5 页」。

#### 12.17.4 验证与遗留

- 新增导出（Compatible addition）：`Locale.PageIndicatorFormat`（字段带默认值，旧
  带字段名 / 零值构造不受影响）；其余无新增 API。
- `gofmt`、`go vet ./...`、`go run ./internal/check`、`mygo vet .` 通过；
  `golangci-lint run` 0 issues；`go test ./... -count=1` 全绿；`apidiff` 仅新增
  `Locale.PageIndicatorFormat`。
- 遗留：PickerView loading 态（待核对上游 v5.43 行为）、Stepper 长按连续步进（非上游默认，
  按需评估）、通用 Popup / CenterPopup 的焦点陷阱与 Esc 策略评估、Swiper 内容区域的
  键盘翻页（示例已提供上一页 / 下一页按钮）、Android / iOS 真机 / 模拟器人工逐控件测试。

### 12.18 habit-mobile 严格使用 ant-mobile 引出的库缺口补齐（2026-12-20 续 10）

> 用户要求 habit-mobile 严格使用 ant-mobile：效果达不到时要判断 ant-mobile 是否缺能力。
> 完整审计、改造前后对照、边界与 Android 冒烟见 [19-habit-strict-ant-mobile.md](19-habit-strict-ant-mobile.md)。

#### 12.18.1 本地扩展控件（inventory 仍 84 项，不属于 antd-mobile 上游）

| 控件 | 文件 | 导出（含选项） | 说明 |
| --- | --- | --- | --- |
| LineChart | `linechart.go` | `LineChartPoint` / `LineChartOption` / `LineChart`；**10 个选项**：`LineChartColor`、`LineChartHeightDIP`、`LineChartAriaLabel`、`LineChartOverview`、`LineChartDescribePoint`、`LineChartDescription`、`LineChartXTicks`、`LineChartShowPeak`、`LineChartUnit`、`LineChartValueFormat` | 交互式平滑面积折线图（自绘在 ant-mobile 内，带网格 / 峰值 / 数据点 / 选点叠加；点按、拖动、悬停、←→ Home End Enter Esc、Mods 守卫、键盘 Announce、RoleImage + 动态 Description）；文案由调用方回调注入，库内无硬编码中文。复核后支持负值 / 清洗 NaN·±Inf / 单点 Count==0 画点 / 显式透明色 |
| Statistic | `statistic.go` | `Statistic(label, value, unit, opts…)`；`StatisticBackground`、`StatisticColor`、`StatisticSecondaryColor` | 统计格（antd 桌面有、antd-mobile 无）；默认 token 底色 / 字号 / 圆角 / 间距；`Grid` 中均分宽度；长数值 / 单位单行省略不溢出 |
| SectionHeader | `sectionheader.go` | `SectionHeader(title, opts…)`；`SectionHeaderSubtitle` | 章节标题 + 可选说明，RoleHeading |
| ColorSwatchPicker | `colorswatch.go` | `ColorSwatch{Color, Label}` / `ColorSwatchOption` / `ColorSwatchPicker`；`ColorSwatchSizeDIP`、`ColorSwatchGapDIP`、`ColorSwatchOnChange`、`ColorSwatchPickerAriaLabel` | 圆形色块单选：`RoleRadioGroup` + 每项 `RoleRadio` / Checked；选中环 + 对勾 + 朗读名；nil 信号 panic；gap 0 合法；重复点当前项不触发 OnChange；单行不换行 |

#### 12.18.2 既有控件的新选项（默认外观保持不变）

- `ButtonContent(func())`（Button）：自定义 children（仅图标 / 图标+文字）；loading 仍优先；
  纯图标内容未设 `ButtonAriaLabel` 时回退用 `label` 参数作可访问名。
- `TagAccent(fg, bg)`（Tag）：自定义强调色前景与浅色底，覆盖语义配色；`TagRound` 继续可用。
- `AvatarBackground(color)`（Avatar）：文字 / 图标头像底色覆写。
- `CardBackground` / `CardRadiusDIP` / `CardBordered` / `CardFlush`（Card）：底色、圆角、1px 描边、
  去默认内边距的全出血正文；flush 时标题 / 页脚仍保留左右 12px、正文裁剪到卡片圆角内；
  自定义底色可点击卡片的按压态按底色压暗 8%。
- `DividerMarginDIP(dip)`（Divider）：横 / 竖分隔线主外边距覆盖，`0` 为无额外间距细线。
- `Calendar`：`CalendarWeekStart`（默认 Sunday，贯通 Calendar / CalendarPickerView / Picker）、
  `CalendarCellHeightDIP`、`CalendarRenderLabel`（月视图 42 格自定义标签，类似 antd-mobile
  renderLabel；标签裁剪在固定格高内）、`CalendarHideHeader`、`CalendarDayAriaLabel`、
  `CalendarMonth`（外部可见月份信号）、`CalendarOnMonthChange`、`CalendarToday(time.Time)`
  （复核新增：固定今天与 PickerView 默认范围，零值为真实 `time.Now`）。默认行为逐字节保持；
  `CalendarPickerView` 列表视图不应用 renderLabel / 格高 / 隐藏头 / 自定义 aria（文档已注明）。

#### 12.18.3 示例、测试与文档

- `samples/mobile/demos_extensions.go`：`M-Extensions` 分组 5 个本地扩展页（`M-LineChart`、
  `M-Statistic`、`M-SectionHeader`、`M-ColorSwatchPicker`、`M-SurfaceExtras`）6 个片段；
  `TestOfficialComponentPages` 明确区分官方 77 页 + 本地扩展 5 页（`CatOther`），总数 82，
  未放宽官方清单。移动端示例统计口径由 77 控件页 → **82 控件页**（+5 本地扩展页）；
  示例片段 +6。
- 实现阶段新增 ant-mobile 测试 27 项（LineChart 9、Calendar 扩展 9、小选项 / 扩展 9），复核
  新增 12 项，包总数 238 → **277**；habit-mobile 原有 40 项全部保留，复核新增 3 项 → **43**
  项（42 常规通过 + 1 截图测试默认跳过）。`M-Extensions` 的 LineChart / ColorSwatchPicker /
  Statistic 等经 `samples/mobile` 逐片段渲染测试；`gallery-mobile` 默认测试通过，逐页渲染在
  `GALLERY_MOBILE_SHOTS` 下覆盖 93 页（1 总览 + 1 状态 + 9 分类 + 82 控件页，其中本地扩展
  5 页归 `CatOther`，分类说明已标注含本地扩展）。
- 验证：`gofmt -l` 空、`go vet ./...`、`golangci-lint run` 0 issues、`go run ./internal/check`、
  `go test ./... -count=1`、`TestGalleryBaselines` 全通过；`apidiff api/ant-mobile.txt ./ant-mobile`
  仅 Compatible additions（新增导出 / 选项）。habit Tester 截图重新生成并目检亮 / 暗；修复了
  `Statistic` 纵向 `Basis(0)` 在 Grid 自动高度格中压扁统计块的布局缺陷（移除纵向伸缩）。
- 复核（Round 6.1，详见文档 19 §8）：修复 `AvatarBackground` 对 `AvatarIcon` 无效、日历跨月
  键盘焦点丢失、相邻月选中日标签白字不可见、自定义底色可点击卡片按压闪灰、`CardFlush` 圆角
  裁剪、LineChart 非有限 / 负值 / 单点 / 透明色、Statistic 长文本溢出、日历标签裁剪与固定
  时钟、图标按钮触控高度等；全部补回归测试，重新生成 Tester 图并重拍 8 张 R6 实拍。
- Android：实现阶段 APK 22:13:49（33,898,225 字节）；**复核修复后的最终 APK 23:32:52
  （33,901,073 字节）**，`adb install -r` 成功、启动正常；模拟器经排查改用
  `-gpu host -no-window -no-snapshot` 冷启动成功；uiautomator 验证今日 / 趋势选点 / 日历点选
  19 日 / 主题 / 打卡面板 / 新建主题面板（ColorSwatchPicker）均正常；8 张 Round 6 Android 实拍
  已重拍（`android-r6-*.png`，共 40 张截图 = Tester 15 + Android R4 9 + R5 8 + R6 8）。
- 遗留：LineChart 单序列（支持负值 / 清洗非有限值）、无 tooltip / 多序列、默认英文 aria 未走
  Locale；Calendar 自定义标签/格高/隐藏头/自定义 aria 仅月视图，`CalendarMonth` 别名与零重置
  为文档约定；ColorSwatchPicker 单行、无 roving tabindex；本地扩展不算上游 antd-mobile 清单；
  habit 仍使用 MyGo 的布局 / 文本 / 绑定 / 滚动原语（无通用 Text/Flex 包装，见文档 19 §7）。

### 12.19 审查修复（Round 7，task-8）

> 来源：ant-mobile 深审（task-1）+ 跨切面并发/健壮性审查（task-5 C1/C2）+ habit 审查
> （task-3 H5）。本轮只改 `ant-mobile/` 源码与测试、`docs/design/16-mobile.md`；不改截图
> 基线 PNG、gallery、habit-mobile。新增回归测试 17 项（`fixes_round7_test.go`，含子测试），
> 修改既有 ImageViewer 测试 2 项以匹配新的关闭语义。

#### 12.19.1 交互与无障碍修复

- **Tabs / CapsuleTabs / Segmented 方向键起点**（M1）：三者 `OnKey` 改为从当前焦点所在项
  `idx` / `item` 出发（`nextEnabled(idx, dir)` / 起始 `cur := item`），不再从 `selected` 出发；
  只有选中值真正变化才触发 `OnChange`；Home/End 在焦点已是目标项时仍会同步选中。
  与 `JumboTabs`（审计 Minor-7）一致；新增 3 项回归测试。
- **TreeSelect 可关闭**（M2）：`TreeSelect` 的 `Popup` 增加 `PopupCloseOnMaskClick(true)` 与
  `PopupShowCloseIcon(true)`；单选 / 多选均可点遮罩或右上「关闭」按钮退出（多选不再是无出口
  弹层）。新增 `TestTreeSelectDismissible`。
- **ImageViewer 模态化与关闭**（M4）：查看层根改为 `Modal()` 全屏层，背景控件从读屏树隐藏、
  Tab 循环留在层内；打开时焦点进入层内；新增右上可见关闭按钮（可聚焦，读屏名
  `Locale.Close`，图标 22px、内边距 8px）；页码改为独立的只读 `RoleStatus`（读屏朗读
  「1/3」），不再兼任唯一关闭按钮；支持 Esc 关闭（`OverlayShortcut`）。视觉变化：查看层
  右上新增 × 关闭图标（不涉及 16 张 mobile 截图基线（8 例 × 亮 / 暗）；gallery 真机/页面截图会变化）。
  更新 `TestImageViewer` / `TestImageViewerSwipe`，新增 `TestImageViewerModalA11yAndEscape`。
- **Calendar 相邻月格 Enter/Space 焦点**（H5）：`legacyCalendar` 键盘激活相邻月格时，在
  `setMonth(dd)` 前先记 `pendingTarget = dd`，复用跨月方向键的延后聚焦路径；切月重建后
  焦点仍留在目标格。habit 的光标刷新路径同步调整后回归通过。新增
  `TestCalendarEnterSpaceAdjacentMonthKeepsFocus`（尾随 / 前导相邻月各验一次）。

#### 12.19.2 选项、数值与健壮性修复

- **WaterMark 平铺步距防死循环**（M3）：非有限 / 非正的 `stepX` / `stepY`（如 `gapX=-120`、
  `gapY=-64`、负数更大或 NaN/±Inf）回退默认步距；`rotation` / `opacity` 非有限值回退默认，
  `opacity` 夹到 0–1；负 gap 仍允许在步距为正时重叠平铺。二轮复核补充：极小的有限正步距
  （如 `-tile+0.02`）会令平铺次数暴涨卡死绘制，现把步距下限钳到半个 tile（最多保留 50%
  负 gap 重叠）。新增带 5 秒上限的 9 子测试（零步距 / 负步距 / 极小正步距 / NaN / ±Inf /
  非有限旋转与透明度）。
- **零值 / 未知枚举归一**（L1）：`control.go` 新增 `normalizeColorKind` / `normalizeFillKind`
  / `normalizeShapeKind` / `normalizeSizeKind`；`Button` 与 `Tag` 应用选项后归一：空串 /
  未知 `ColorKind` → `ColorDefault`，`FillKind` → `FillSolid`，`ShapeKind` → `ShapeDefault`，
  `SizeKind` → `SizeMiddle`（兑现枚举「零值即默认档」文档契约，避免透明/不可见按钮与标签）。
  新增像素等价回归。
- **DatePickerView 不再构建期写回零值信号**（L2）：`datePickerWheels` 的 `Watch(indices)` 首次
  （建树期）apply 在受控值为零时跳过 `push`；滚轮仍以当前日期作初始显示，用户首次滚动后
  才写回（零值用初始本地时区）。`DatePicker` 草稿语义不变。`DatePickerView` godoc 已注明。
  新增 `TestDatePickerViewZeroSignalNotWrittenOnBuild`。
- **Rate int + AllowHalf 不虚报 OnChange**（L3）：`rateOf` 的 `apply` 先按信号元素类型 `T`
  转换（int 截断），再与 `value.Peek()` 比较；值未变不发 `OnChange`。`RateFloat` 半星行为
  不变。新增 `TestRateIntAllowHalfNoPhantomOnChange`（含 `RateFloat` 正向断言）。
- **Result 状态语义与文档**（L4）：新增兼容导出常量 `ResultSuccess` / `ResultError` /
  `ResultInfo` / `ResultWaiting`（`ErrorBlockStatus` 类型，仍兼容旧 `ErrorBlock*` 入参）；
  等待/处理中（`ResultWaiting` 或 `ErrorBlockBusy`）改为时钟图标 + `Warning` 色（原为
  `Success` 绿），成功/信息为主色、失败为 Danger；修复 godoc 中未定义的 `ResultSuccess`。
  新增 `TestResultStatusSemanticsAndDocs`。状态矩阵 / 官方示例中 `ErrorBlockBusy`（等待支付 /
  处理中）视觉由绿色变琥珀色（不涉及 16 张基线；gallery 页面截图会变化）。
- **进度与浮层动画的非有限值清洗**（C1）：
  - `ProgressBar` / `ProgressCircle`：`sanitizePercent` 将 NaN / -Inf / ≤0 归 0、+Inf / ≥100
    归 100 后再进 `NewAnimated` / `Set`；ProgressBar 文本显示归一后的值。
  - `FloatingBubble`：初始 `FloatingBubbleOffset` 非有限值归 0；拖拽 / 磁吸计算出的偏移
    经 `finiteOr` / `clampFinite` 清洗后才 `Jump` / `Set` / 回调。
  - `FloatingPanel`：NaN/±Inf 锚点原位用相邻有效锚点占位（优先前一项，开头无效用后一项），
    负高度夹到 0，全部无效回退 `{120,300}`，因此 anchor 信号 / `OnAnchor` 下标仍对应原数组
    位置（二轮复核：`[150, NaN, 320]` 的 `anchor=2` 仍映射 320，越界夹到末档而非首档）；
    非有限 `inertiaFactor` 回退 50；拖拽高度、速度、预测落点与最终 `Set` 均做有限性兜底。
  新增 `TestProgressNonFiniteValuesSanitized`、`TestFloatingBubbleNonFiniteOffsetsSanitized`、
  `TestFloatingPanelNonFiniteAnchorsAndInertiaSanitized`。
- **Locale 拷贝语义**（C2）：`SetLocale` 深拷贝传入的 `Locale`（含 `CalendarWeekdays` 切片），
  调用方之后修改自己的对象不影响全局；`CurrentLocale` 返回独立深拷贝，修改返回值不影响
  全局；控件内部经 `installedLocale()` 读包内私有副本（不额外分配）。`SetLocale(nil)` 仍恢复
  默认。新增 `TestLocaleSetAndCurrentDoNotAliasCaller`。
- **Locale 字段接线 / 说明**（L5，不删除导出字段）：
  - `CollapseExpand` / `CollapseFold`：接到 `Collapse` 标题行的动态 `Description`（读屏读作
    「展开」/「收起」），不改变可见文本与名称。
  - `RatingStarsFormat`：`Rate` / `RateFloat` 未传 `RateAriaLabel` 时作为默认 slider 名
    （如「5 星」）。
  - `PullDown` / `PullRelease` / `PullDone`、`ToastDefaultOk`、`SelectAll`、`KeyboardConfirm`：
    在 `locale.go` 字段注释中明确标为预留 / 暂不生效（MyGo `PullToRefresh` 仅暴露
    `refreshing` 布尔态，仅 `PullLoading` 已接入；其余入口当前不存在），保留字段兼容。

#### 12.19.3 验证与基线

- `gofmt -l ant-mobile` 为空；`go test ./ant-mobile -count=1` 全绿（含 `TestMobileScreenshots`，
  16 张 mobile 截图基线（8 例 × 亮 / 暗）逐字节一致，无需重生成）；`go vet ./ant-mobile`、`go run ./internal/check`
  通过。
- 预期视觉变化（非 16 张基线）：`TreeSelect` 弹层右上新增关闭按钮；`ImageViewer` 右上新增
  关闭 ×、页码不再可点关闭；`ResultStatus(ErrorBlockBusy/ResultWaiting)` 由绿色改 Warning；
  无其它既有控件默认外观变化。`api/ant-mobile.txt` 未重生成：本轮仅新增兼容导出常量
  （`ResultSuccess` / `ResultError` / `ResultInfo` / `ResultWaiting`），按仓库惯例不强制更新
  基线，`apidiff` 应为 Compatible additions。

### 12.20 Toast spring 淡入淡出与视口居中（2026-12-25，goal round 26）

#### 12.20.1 对照与实现

- antd-mobile 5.43.0 `es/components/toast/toast.js` 用 `<Mask visible destroyOnClose opacity={0}>`
  包住提示（Toast 自己把 Mask 的黑色背景调成透明度0，因此可见的是整张提示淡入淡出）；
  `es/components/mask/mask.js:48-69` 的 `useSpring` 对 opacity 用 `precision:.01, mass:1,
  tension:250, friction:30, clamp:true`，`onRest` 后才 `destroyOnClose`；入场/退场都是
  透明度弹簧，Toast 本身没有位移动画。本库此前 Toast 根一帧硬切，`docs` 早记需淡出但未落地。
- `ant-mobile/toast.go::installToastViewport`：给 `msg.Root` 的样式追加
  `ui.Animate(&ui.Transition{Animation: maskSpring, Opacity: true})` 与
  `s.Enter(s.Opacity(0)) / s.Exit(s.Opacity(0))`；复用 `popup.go` 已有的 `maskSpring`
  （`SpringOptions{Mass:1, Stiffness:250, Damping:30, Precision:.01}`）。MyGo `ui.For`
  的 Exit 会保留 ghost 到弹簧 rest 再卸载，故退场可实际淡出；静态终态未变。
- **顺带修复的定位缺陷**：原 Toast 视口只设 `Align(Center)/Justify(Center)` 却没有
  `Width(Fill)/Height(Fill)`，而 `Column` 高度默认随内容，默认 center Toast 稳定后其实在
  Y=0 而非窗口中央（top/bottom 的 ±0.3H 偏移也错位）。补上视口 Fill 后，300px 高窗口
  实测中心 Y=60（top 20%）/150（center 50%）/240（bottom 80%），各减半高为
  36.8/126.8/216.8 的 top；`PassThrough(true)` 保持视口内可点背后按钮（新测试点击
  “清空提示”成功）。另按 antd-mobile Toast 默认 `maskClickable=true`（Mask 遮罩
  pointer-events:none）给 Toast 根加 `IgnoreInput(true)`：视口只自身 PassThrough
  不足以让卡片子树透传，居中后的「主题已更新」Toast 会挡住背后的「新建主题」按钮
  （habit-mobile 回归）；IgnoreInput 仍把 RoleStatus/标题留给读屏。
- 边界：MyGo `SpringOptions` 没有 `clamp` 字段，配置其余参数与上游一致，ζ≈0.95 的
  极小数过冲不夹紧；`Precision:.01` 不变。未新增/修改导出 API，`api/ant-mobile.txt` 不变。

#### 12.20.2 测试与基线

- 新增 `ant-mobile/toast_motion_test.go`：
  - `TestToastSpringFade`：390×300，点击后 `Animating()` 且首帧背景只从 765（白底）
    降到 714、100ms 为 360、弹簧 rest 终态 228（正好是 70% 黑叠加后的背景）；稳定中心
    Y=126.8→centerY=150±2；清空后 `Animating()` 仍真、首帧 ghost 仍暗（<765）、100ms
    为 633、rest 后 `!HasText("提示文案")` 且采样恢复 765/无残留。验证入场/退场全程
    非硬切，不要求首帧恰好 opacity=0（事件后首帧弹簧已前进极小量）。
  - `TestToastViewportPositions`：top/center/bottom 稳定中心 Y 分别为 60/150/240±1.5。
  - `TestToastMaskClickablePassesPointer`：背景按钮中心落在 Toast 矩形内（实测
    X195,Y169.9 在 X153..237/Y126.75..173.25），Toast 稳定后 `tt.Click("背后按钮")`
    仍成功计数，`HasText("提示文案")` 仍真（IgnoreInput 不隐藏读屏）。
  - 既有 `TestToastShowAndClear`、`TestToastOnCloseOnTimeoutAndClear`、多窗口安装等
    Toast 测试、habit-mobile 的 `TestHabitCustomThemeEditAndSortUI` 与整个
    `go test ./ant-mobile` 回归通过；Toast 示例静态截图无变化（仅点击后出现，无 golden 更新）。

### 12.21 ant-mobile Button loading 态并入 disabled 的 40% 不透明度（2026-12-26，goal round 104）

#### 12.21.1 对照与实现

- antd-mobile 5.43.0 `es/components/button/button.js:26` 定义 `const disabled = props.disabled || loading;`，`:54` 给 loading 也加 `adm-button-disabled` class；`button.css:85-87` 的 `.adm-button-disabled { opacity: 0.4 }`。loading 应与 disabled 一样整颗按钮 40% 不透明（含 loader/loadingText）。
- 本库 `ant-mobile/button.go` 的 `guard := cfg.disabled || cfg.loading` 已用于 Disabled/点击拦截，但 `if cfg.disabled` 旧条件只给 disabled 加 `s.Opacity(0.4)`，且 `DimDisabled(false)` 关闭 ButtonBase 淡化，所以 loading 主色实底保持全不透明。旧探针（390×260，Column padding16/gap12）普通/加载/禁用均 primary：普通 `22,119,255`；loading 同样 `22,119,255`（Access Disabled=true、点击不回调）；disabled 已是 40% 合成 `162,201,255`。
- 修改 `ant-mobile/button.go:186` 为 `if cfg.disabled || cfg.loading` 追加 `s.Opacity(0.4)`，复用已有 150ms `EaseCSS` Opacity 过渡；顶部与 `ButtonLoading` godoc 注明整按钮 40%。点击 guard、`el.Disabled(guard).DimDisabled(false)`、loader 0.6、loadingText/ButtonContent、配色/尺寸/描边/API 不变。

#### 12.21.2 测试与基线

- 新增 `ant-mobile/uiux_button_loading_opacity_test.go:19::TestUIUXButtonLoadingOpacity`（390×260，普通/加载/禁用 primary 实底采样 `(b.X+4,b.Y+b.H/2)`）：普通 `22,119,255`；loading Access Disabled、像素等于 disabled 的 `162,201,255` 且不等于普通，差量 ≥50；loading 点击不回调；普通未受牵连。旧实现会因 loading == 普通而失败。
- 全 `ant-mobile`（含 `TestMobileScreenshots` 8 示例 ×2 主题）通过；16 张移动 golden 的 button 示例不含 loading，无基线变化；`samples/mobile` 的 `BtnLoadDisable` 加载态按上游变 40%（不在 16 张固定截图内）。临时探针 r110 已删；日志 `.audit/r110-*`。
