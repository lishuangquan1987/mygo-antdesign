# 15 · v2 迁移到 MyGo 1.0（工作台账）

> 目标：`next/v2` 分支把 `ant` 从 MyGo **v0.11.1（立即模式）** 迁移到 **MyGo v1.0
> （保留模式 + 信号）**；v1 线继续留在 `release/v1`（依赖 MyGo v0.11.1）。
> 本文记录迁移约定、进度与遗留项，状态必须与代码一致。

## 1. 基线与工具

- 依赖：`github.com/egoist/mygo v1.0.0-beta.13`（目前模块代理上最新的 1.x 预发布；
  v1.0 正式版发布后只需升级 `go.mod` 并复跑全量回归）。
- 模块路径：v2 发布前需改为 `github.com/lishuangquan1987/mygo-antdesign/v2`
  （Go 的语义化版本规则要求）；开发期暂保留旧路径，切换时统一更新仓库内 import 与文档。
- 官方工具：`mygo migrate-ui -write .`（MyGo v1.0.0-beta.13）。
  - 已对全仓 124 个 Go 文件执行，机械改写 1 处，剩余手工 TODO 1858 条（迁移后）。
  - **上游工具 bug（已绕开）**：`Theme.Space(n)` 与项目自有的 `ant.Space(c, …)` 同名，
    beta.13 的迁移器按「函数名」查上下文参数，把 `t.Space(2)` 的 `2` 当成 context 丢掉
    （全仓 680 处）。处理：复制 MyGo 源码到临时目录，仅修改
    `internal/uimigrate/migrate.go`——`own`（本包带 context 的函数）只对直接标识符调用
    生效，方法调用不再按同名函数删参；用该修补副本重新从干净基线迁移（`mygo-fixed.exe`）。
    该修补只影响工具、不改 MyGo 模块依赖。
- 迁移文档：`$(go env GOMODCACHE)/github.com/egoist/mygo@v1.0.0-beta.13/docs-zh/ui/migration.md`。

## 2. v2 代码约定（所有控件改写必须遵守）

1. 构造函数不再接收 `c *ui.Context`（迁移器已完成）；内部需要窗口服务时用
   `c := ui.Current()`，只在该控件函数体（视图创建时）或事件处理器里调用。
2. 所有样式走 `github.com/egoist/mygo/style`（建议别名 `s`）：`el.Style(s.X(...), …)`；
   不再有链式样式方法（`.Background` / `.Border` / `.Padding` …）。
3. 交互状态用样式属性：`s.Hover(s.Background(...))`、`s.Pressed(...)`、
   `s.Disabled(...)`、`s.Focused(...)`；不再轮询 `Hovered()` / `Pressed()`。
4. 事件用 `.OnClick(func(){ … })`、`OnChange`、`OnSubmit`、`OnHover` 等；
   不再轮询 `Clicked()` / `Changed()` / `Submitted()`。`Disabled` / `Loading` 守卫在
   回调内判断（`if !guard { … }`），避免禁用态仍触发回调。
5. 有状态绑定（输入、勾选、选择、开关、滑块、分页、当前步、侧栏选中……）改为
   `*ui.Signal[T]`（`ui.NewSignal(initial)` 由调用方创建并持有）。控件内部自管状态
   （折叠展开、分页页码、分隔条位置、轮播当前页等）用控件函数内创建的
   `ui.NewSignal` 代替 `ui.Local`；不能在绑定/事件处理器的再次执行路径中创建信号。
6. 旧 `ui.Selection` / `ListState` / `GridState` / `ui.List(c, &state, n, row)` 等
   使用 MyGo 1.0 的数据驱动签名（`ui.List(items, key, row)`，`.Select(sig)` /
   `.SelectMany(set)`）；按需改写控件 API 并在 godoc 记录。
7. 颜色、间距仍遵守 AGENTS.md 2.1 样式铁律：只能来自主题 / `internal` helper / 色板；
   用 `s.` 的属性函数写。主题切换的完整动态性（`s.Palette` / `s.Dynamic`）在基础
   可运行后再统一推进，当前先保持与 v1 相同的取值。
8. 中文注释保留；删掉迁移器留下的 `// TODO(mygo 1.0): …` 注释并真正实现或用 v2 文档
   说明替代；不再保留批量 TODO。
9. 不改 MyGo 依赖源码；不改 `release/v1` 分支；不修改自己负责范围外的文件。

## 3. 进度（非测试源码）

- [x] `internal/popup.go`（`PopupPanel` 改为 `Style(s.Padding… s.Shadow…)`）
- [x] `ant/icon.go`、`ant/control.go`（静态配置部分与 `applyControl`）、`ant/trigger.go`
- [ ] `ant/theme.go` / `ant/button.go`（lead 负责）
- [ ] 其余 `ant/*.go`（分组并行改写，见下）
- [ ] `ant/*_test.go`、`samples/`、`gallery/`、`tools/`、`docs/tutorial/` 的编译与交互适配
- [ ] 模块路径 `/v2` 切换、API 基线 v2、CI / 发布 / Pages 双线改造
- [ ] README（英/中）v1/v2 使用说明与 MyGo 版本对照
- [ ] 全量视觉基线重生成与两次稳定复跑

## 4. 并行分组的负责范围（仅非测试源码，写入前同步）

| 分组 | 文件 |
| --- | --- |
| lead | `theme.go` `bridge.go` `control.go` `variant.go` `trigger.go` `icon.go` `button.go` `locale.go` `token.go` `preset.go` `palette.go` `export.go` `qrcode.go` `doc.go` |
| input-picker | `input.go` `picker.go` `native.go` `media.go` `subpackages.go` `typography.go` |
| layout-nav | `layout.go` `nav.go` `steps.go` `tabs.go` `form.go` `collapse.go` `divider.go` |
| data-display | `table.go` `display.go` `data.go` `list.go` `tree.go` `upload.go` `transfer.go` `carousel.go` |
| selection | `checkbox.go` `segmented.go` `switch.go` `select_multi.go` `combobox.go` `select_search.go` `slider.go` `cascader.go` `treeselect.go` `select.go` |
| feedback-overlay | `feedback.go` `feedback_more.go` `overlay.go` `drawer.go` `native_skins.go` |

## 5. 已知跨文件影响（完成后记录）

- `controlConfig` 的选项仍为静态值；`OnChange` 等回调由控件在事件处理器中调用
  `cfg.onChg()`。动态值（信号/函数选项）作为后续增强。
- `selectClearVisible` 改为恒 `true`（有值即显示清除按钮），不再依赖悬停/焦点轮询。
- `triggerBox` 改为动态读取：`triggerBox(t *ui.Theme, text func() string, isPlaceholder func() bool, cfg *controlConfig, onClear func())`，供 Cascader / TreeSelect 传读取选中值信号的闭包；清除按钮用 `ui.Show` 在有值且未禁用时出现。
- 主要绑定签名（v2，`*T` → `*ui.Signal[T]`）：`TextInput / TextArea / PasswordInput / SearchInput / Select / SelectSearch / Autocomplete / Combobox / Cascader / TreeSelect / Mentions` 用 `*ui.Signal[string]`；`SelectMulti / TokenField / Transfer` 用 `*ui.Signal[[]string]`（Transfer 右侧列表）；`Upload` 用 `*ui.Signal[[]UploadFile]`；`Checkbox / Switch` 用 `*ui.Signal[bool]`；`Slider / RangeSlider` 用 `*ui.Signal[float64]`；`Rating / Segmented / ToggleGroup / Tabs / Steps / Pagination / CarouselCurrent` 用 `*ui.Signal[int]`；`Sidebar / TreeSelected / Anchor / CollapseActiveKeys` 用字符串/字符串切片信号；`DateInput / TimeInput / DateRangePicker` 用时间/日期范围信号；`Modal / Drawer / Notification / Tour / Popover / Confirm / FindBar` 的 open 用 `*ui.Signal[bool]`。
- `Table` 保留 `Table(columns, rows, opts...)` 数据参数（内部用信号与 `ui.Dynamic` 重建），`TableCurrent(*ui.Signal[int])`、`TableSelection(*ui.Set[int])`、`TableSelectionOf(*ui.Set[string])`；`TableOf` / `TableRender` 保留。table.go 的私有分页器与行复选框不依赖 nav.go / checkbox.go 私有 helper（避免跨组签名互锁）。
- `List` 改为泛型数据驱动 `List[T, K, V](items V, key func(T) K, row func(T, ui.ListRow), opts ...ListOption) *ui.ListElement[T, K]`；`ListSelected` / `ListSelection` 接受 `*ui.Signal[K]` / `*ui.Set[K]`（泛型选项）。
- `Tree(nodes []TreeNode, opts ...TreeOption)` 保留数据参数，新增 `TreeSelected(*ui.Signal[string])`、`TreeExpanded(*ui.Set[string])`，`TreeOnSelect(func(key string))`、`TreeAllExpanded(*ui.Signal[bool])` 保留并改收信号。
- `Pagination(current *ui.Signal[int], total int, opts...)` 内部用 `Select(curSig, labels)` / `TextInput(jumpSig, ...)`（信号首参），`Tabs / Sidebar / Collapse` 签名见上。
- Breadcrumbs / 链接跳转：`c.Router()` 在 MyGo 1.0 已移除；v2 先以 `c.OpenURL` 打开 Href，条目 `OnClick` 优先；站内路由跳转由调用方自己持有 router 并在 OnClick 里 Push（godoc 注明）。
- `FormItem` 校验错误文案用 `ui.NewMemo` + `ui.Show` 实时更新；创建时 `Invalid` 静态影响直接子控件描边，子控件边框的响应式 invalid 状态作为后续增强（v2 先保持静态）。
