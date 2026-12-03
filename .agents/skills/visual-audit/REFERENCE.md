# visual-audit REFERENCE：工具详解、antd v5 检查表、坑位

## 1. tools/statecapture 详解与扩展方法

### 运行

```bash
go run ./tools/statecapture [-dark] [-out images]
```

每个 spec 渲染一块 480×240 画布：`theme.Apply` 后用 `ui.Row.Padding(48).AlignItems(ui.Center)` 居中放置控件。

- 默认态：`Frame()` 后直接保存 `<file>.png`。
- hover：`tt.Find(label)` 定位探针文本 → 取包围盒中心 → `tt.Move(x, y)` → `Frame()` → `<file>-hover.png`。
- pressed：`tt.Press(x, y)`（按下不释放）→ `Frame()` → `<file>-pressed.png` → `tt.CancelPress()`。
- focus：`tt.ClickAt(x, y)` 点击后聚焦 → `Frame()` → `<file>-focus.png`。
- `label` 为空串的 spec（禁用/加载中）只出默认态。

### 新增控件 spec（模板）

编辑 `tools/statecapture/main.go`，追加一个 `xxxSpecs()` 并在 `specs()` 中 append：

```go
func checkboxSpecs() []spec {
	label := "同意协议"
	return []spec{
		{file: "checkbox-default", label: label,
			view: func(c *ui.Context) { widgets.Checkbox(c, label) }},
		{file: "checkbox-checked", label: label,
			view: func(c *ui.Context) { v := true; widgets.Checkbox(c, label, widgets.Checked(&v)) }},
		{file: "checkbox-disabled", label: "",
			view: func(c *ui.Context) { widgets.Checkbox(c, label, widgets.CheckboxDisabled(true)) }},
	}
}
```

要点：
- `view` 创建即挂载（与 samples 写法一致），带状态的控件用局部变量/`ui.Local`。
- 探针 `label` 必须是控件内**静态渲染的文本**；placeholder 等非文本节点 `Find` 不到（见第 5 节坑位）。
- 变体清单应覆盖 antd 该控件的全部 type + danger + 主要状态（禁用/加载中/选中态）。

### 像素级对比（确认色阶方向）

```bash
go run /tmp/cmp.go a.png b.png   # 或临时写脚本：输出差异包围盒与中心像素颜色
```

示例结论（已验证）：`button-primary` 默认中心 #1677FF，hover #1369E0（加深）、pressed 更深 —— 是否违规见第 3 节 B-1。

## 2. Gallery 逐页审查：按平台分流

两种手段二选一：

- **Windows**：computer use MCP（MCP server `wincu`，工具名 `mcp__wincu__windows_computer_use_*`）驱动真实 Gallery 窗口。真机 1:1 像素、真实字体栅格化、真实滚动状态。
- **Linux / 无桌面 MCP**：无头离屏截图（`GALLERY_CAPTURE=1 go test ./gallery -run ...`）。固定 1280×800、CI/容器可用。

**审阅纪律（强制）**：**一页一页地看**。一个页面单独打开、按 1:1 原图审读，看完记录结论再换下一页；**不允许把多个页面拼成缩略图版再下结论**——缩略图会抹掉 1px 描边缺失、半行文字裁切、小字发虚这类真正的问题。需要看清细节时用 2.8 的 `crop.py` 把可疑区域裁剪放大 4–8 倍，裁剪图要留作证据。

### 2.1 Windows：启动与取窗口句柄

```powershell
taskkill /F /IM gallery.exe      # 清残留：多实例会让 list_windows 出现同名窗口
go build -trimpath -ldflags "-X main.version=dev" -o bin/gallery.exe ./gallery
```

```text
health()                                          # ok:true 才继续；false 则退回 2.7 无头截图
launch_app(target: "<仓库绝对路径>\bin\gallery.exe", desktop: "current", waitMs: 2500)
  → observedNewWindows 里 className=MyGoWindow 的窗口即 Gallery 窗口，nativeWindowHandle = 句柄
list_windows()                                    # 兜底：title 含 "mygo-antdesign Gallery"
```

- `launch_app` 走 explorer-shell，**会附带一个 `ConsoleWindowClass` 控制台窗口**（gallery 是控制台子系统）。按 HWND 截图只截 Gallery 窗口，不受它遮挡影响；但别按 title 去猜窗口，只认 `className=MyGoWindow`。
- 窗口尺寸由用户拖动决定（默认 1600×1000），坐标与 `bounds` 都是屏幕物理像素；`screenshot` 结果里的 `bounds`/`imageScale` 给出实际尺寸。需要**固定尺寸基线**时走 2.7，不要依赖真机窗口尺寸。

### 2.2 一页一轮：snapshot → click → screenshot

```text
snapshot(nativeWindowHandle: HWND, includeScreenshot: true,
         detailLevel: "compact", maxNodes: 400)
click(nativeWindowHandle: HWND, elementId: <侧栏条目 elementId>)
screenshot(nativeWindowHandle: HWND, maxWidth: 1600)
```

- `snapshot` 一次给两样东西：UIA 树（侧栏条目/内容区元素的 elementId）与截图（`screenshot.path` 是已落盘的 PNG 路径，`delivery:"file"`）。**直接 `read_image` 这个路径**，不要另外做全屏截图。
- 侧栏 = 窗口左侧宽约 32% 的 `Pane`；其中 `controlType=Button` 的子节点是「组件总览」、分类头（名字形如 `通用 6`）和控件条目（名字形如 `按钮 Button`）。
- **必须用 elementId 点击**：首页上控件名同时出现在侧栏与卡片栅格里，按键名匹配会命中错误目标。
- **不要点分类头**（通用 6 / 布局 9 …）：只会折叠/展开目录。
- **每页重新 snapshot**：导航后旧 elementId 全部失效（树重建）。
- 点击默认后台 Invoke，不需要把窗口拉到前台；不要点 TitleBar 的最小化/最大化/关闭。

### 2.3 页面滚动（滚到底再检查一遍）

```text
scroll(nativeWindowHandle: HWND, x: 内容区右侧留白X, y: 内容区中心Y, deltaY: 6000)
screenshot(nativeWindowHandle: HWND, maxWidth: 1600)
```

- **滚动坐标必须落在页面留白上**（窗口右侧 gutter，例如窗口 x+1500 / y+500）。指向卡片中部时，若该处是
  Table/List/CodeEditor/Splitter 这类自带滚动条的控件，滚轮会被它吃掉，页面不动（表现为"滚到底"其实
  只是把内部列表滚了一格）。
- 每页先截顶部，再滚到底截一张：检查最后一张卡片是否被裁、页脚是否正常。
- 侧栏条目超出视口时，先对侧栏 Pane 区域 `scroll`，再 `snapshot` 取新 elementId。

### 2.4 工具条（会改全局状态，按需再点）

`亮 / 暗`、`小 / 中 / 大`、`品牌色·*` 会分别改主题、密度/字号、品牌色（点错会污染后续所有截图）。
只在明确要对比时才点，点完立刻重截，并在文件名标注（如 `-dark`、`-compact`）。默认只用「亮 + 中」。

### 2.4.1 批量跑页的节奏（实测有效的参数）

- **先 `SetForegroundWindow` 把 Gallery 窗口拉到前台**，再开始点击/滚动：窗口在后台时 MCP 的「接管桌面」
  会超时并抛出 `COMPUTER_USE_PAUSED`，之后整轮都不能再发鼠标输入（只能截图）。
  可用 pwsh 调 Win32：`[Win.User32]::ShowWindow(hwnd,9)` + `SetForegroundWindow(hwnd)`。
- 每批 **≤10 页**（30 次调用：click → scroll → screenshot）。一批里塞 50+ 次调用或窗口被最小化时，容易出现
  `Element ... is stale`（树重建）或水印/焦点异常。
- **elementId 会失效**：导航若干页或窗口失焦重建树之后，先前 snapshot 得到的侧栏 id 全部变 `stale`。
  正确节奏是「一批 = 先 summary snapshot 取 id，再跑 8–10 页」；整轮只 snapshot 一次会在中途失效。
- 截图优先取 `method: "printwindow"` 的结果（不含桌面覆盖层）；`screen-region` 会把 Windows 未激活水印
  「激活 Windows」一起截进来，压在右下角最后一张卡的操作条上，审阅时要忽略它。

### 2.5 审阅（逐页）

1. 一个页面单独看：先看顶部截图，再看滚到底的截图（两个主题各一遍），按第 4 节清单逐项看。
2. 有疑点 → `crop.py` 裁剪放大 4–8 倍复验 → 确认后记录「页名 + 区域 + 现象 + 证据裁剪图路径」。
3. 修代码 → 重新 `go build` → 重跑**同一页**复验；不要只重跑首页。

### 2.6 清场

```text
close_window(nativeWindowHandle: HWND)
taskkill /F /IM gallery.exe
```

### 2.7 Linux / 无桌面：无头离屏截图

```bash
# 顶部（亮/暗，1280×800）
GALLERY_CAPTURE=1 GALLERY_CAPTURE_DIR=images/gallery \
  go test ./gallery -run TestGalleryAuditScreenshots

# 底部滚动 + 窄窗口 900×600（亮/暗）
GALLERY_CAPTURE=1 GALLERY_CAPTURE_DIR=images/gallery2 \
  go test ./gallery -run TestGalleryAuditExtra

# 只截指定页（逗号分隔，用页名不是分组名）
GALLERY_CAPTURE=1 GALLERY_CAPTURE_PAGES="Button,Table,Modal" \
  GALLERY_CAPTURE_DIR=images/gallery2 go test ./gallery -run TestGalleryAuditExtra
```

- 输出命名：`gallery-<页名>-<light|dark>.png`（顶部）、`gallery-<页名>-<bottom|narrow>-<light|dark>.png`（底部 / 900×600）。
- `registerAllDemos()` 的注册清单**必须与 gallery/main.go 保持同步**。
- 与真机差异：无窗口边框/滚动条真实位置；页面固定停在顶部（`bottom-*` 用代码把滚动位置夹到上限模拟滚到底）。
- 逐张审阅要求同 2.5。

### 2.8 crop.py（裁剪放大工具）

```powershell
# 参数：src dst x y w h [scale]，scale 默认 4（NEAREST 放大，保留 1px 细节）
& "<python>" .agents\skills\visual-audit\crop.py "images/gallery/gallery-Button-light.png" ".audit\crops\button-footer.png" 260 320 1020 120 6
```

- 脚本随技能入库（与本文件同级）；输出统一放 `.audit/crops/`（已 gitignore）。
- 只有「可疑区域」才裁剪；裁完必须 `read_image` 看过再引用为证据。

## 3. antd 规范检查表（逐状态核对用）

> 规范基线是 **antd 6.7.2**（v6 为技术升级，seed Token 与 v5 相同，下文色值继续有效）。
> 精确规则以源码为准：`https://unpkg.com/antd@6.7.2/es/<组件>/style/*.js`，
> 全局 Token 见 `es/theme/util/alias.js`；本库对应实现 `ant/palette.go`（色板）、`internal/style.go`（中性填充色）。
> 审核进度与结论记录在 `docs/design/11-antd-audit.md`。

### A. 全局 token

- [ ] 主色 `colorPrimary` = `#1677FF`（品牌色切换除外）
- [ ] 成功 `#52C41A` / 警告 `#FAAD14` / 错误 `#FF4D4F` / 信息 `#1677FF`
- [ ] 文字主色 rgba(0,0,0,0.88)、次要 rgba(0,0,0,0.65)、禁用 rgba(0,0,0,0.25)；暗色对应白系
- [ ] 圆角 `borderRadius` = 6px（按钮、输入框等）
- [ ] 字号 14px；控件高度 large 40 / middle 32 / small 24（紧凑密度按 docs/design/05 缩放）

### B. 交互状态规则（重点，逐张对比）

1. **实底按钮（primary/danger 实底）**：antd v5 亮色下 **hover 提亮**（#4096ff）、**pressed 加深**（#0958d9）；暗色主题 hover 同样更亮。若截图显示亮色 hover 加深，属违规 → 修 `ant/variant.go` 的 `ButtonColors`/`AccentHover` 映射或 theme token。
2. **描边按钮（default/dashed）**：hover 时**文字与描边变主色、底色不变**；pressed 同理加深。danger 描边 hover 出浅红底（colorErrorBg）。
3. **text 按钮**：默认透明底主文字（danger 红字）；hover 出浅填充（SurfaceHover）；pressed 更深填充。
4. **link 按钮**：透明底主色文字；hover 加深/提亮主色阶，且应有下划线语义（按现实现为准，记录差异）。
5. **禁用**：antd 灰字 rgba(0,0,0,0.25) + 浅灰底 #f5f5f5 + 描边 #d9d9d9；禁用不响应 hover/pressed（截图不得出现交互色）。
6. **加载中**：Spinner + 主色，文字保留；loading 期间不可点击。
7. **focus 环**：antd 用 2px 主色外扩光环（box-shadow）；核对 focus 截图是否有明显聚焦指示。

### C. 布局度量

- [ ] 按钮内边距、图标-文字间距符合 docs/design/05 数值表
- [ ] hover/pressed 的色阶过渡自然，无突变脏色（裸 #hex 或残留旧色）

## 4. Gallery 截图审查清单

**逐页审（强制）**：一次只打开一个页面的截图、按 1:1 原图看，看完记录结论再看下一页。发现可疑处才裁剪放大 4–8 倍复验。

- [ ] 侧栏：控件列表完整、无截断、选中态高亮清晰、搜索框正常
- [ ] 页头：面包屑 / 标题+中文名 / 简介 / 工具条不拥挤、不折行错位
- [ ] 示例卡片：标题/描述/预览区/代码块排版整齐，无文字溢出或半行截断
- [ ] 同一页内各示例的对齐方式一致（都左对齐或都居中），宽度协调，没有「窄条悬在中间」
- [ ] 预览区留白均衡：没有单边巨白、内容贴边、内容被卡片边缘裁掉
- [ ] 控件显示清楚：对比度足够、尺寸正常、描边可见、禁用态与正常态可区分、图标与文字对齐
- [ ] 暗色页无亮色残留（背景、卡片、边框全部跟随主题）
- [ ] 滚到底：最后一张卡片完整、页脚正常
- [ ] 紧凑密度下无元素重叠（切「小」后补截图核对）
- [ ] 窄窗口 900×600 下无溢出/遮挡/文字挤死
- [ ] 字号下限：antd 最小字号 12px（fontSizeSmall）；低于 12px 的文本在 DirectWrite 下必然发虚，发现即改用 `internal.FontText`
- [ ] 代码区（展开态）语法高亮正常、行号区无错位

**发现问题的修复路径**：布局/排版改 `gallery/`（`app.go` 的 demoCard/header/sidebar、`home.go`）；示例内容改 `samples/<分组>/demo.go` 对应 `XxxDemo`；控件本体视觉改 `ant/`、`ant/`（状态色映射必须在 `ant/variant.go`）。

## 5. 已知坑位

1. **placeholder 不可作为探针**：`ui.Tester.Find` 只匹配文本节点，Input 的 placeholder `Find` 不到 → 用 `InputLabel` 的 label 文本定位，点击坐标取 label 右侧输入区或直接接受跳过（工具会打印 `[跳过交互态]`）。
2. **focus 是点击后聚焦态**：`ClickAt` 会同时触发 hover + active + focus，截图是复合态；键盘 focus-visible（Tab 聚焦）目前无法模拟，记录差异即可。
3. **动画帧不稳定**：Spinner/加载动画逐帧像素不同，不做逐字节对比，也勿纳入 golden 基线（参照 samples/golden_test.go 的 `animated` 排除表）。
4. **字体跨平台差异**：截图逐字节比对只在同平台有效；goldens 带 manifest.json 平台标记（见 docs/design/07 第 8 节）。人工审读不受影响。
5. **不要提交 images/ 与 .audit/**：均已 gitignore；需要留档的结论写进提交说明或 docs。
6. **`head -N` 会杀死长跑脚本**：`python driver.py | head -50` 在缓冲区写满后 SIGPIPE 掉被测脚本，导致只跑了一部分页却看似正常结束。长任务一律 `> log.txt 2>&1` 落盘后再 `tail`。
7. **Windows MCP：只认 `MyGoWindow`**：`launch_app` 会同时产生控制台窗口；按 title 找窗口可能命中控制台。用 `list_windows()` 按 `className` 过滤，或直接用 `launch_app` 返回的 `observedNewWindows`。
8. **Windows MCP：窗口最小化/被挡**：最小化时按 HWND 截图会失败或全黑；先 `list_windows` 看 `minimized`，必要时 `activate_window` 恢复。不要为了截图把窗口置顶（用户可能正在用桌面）。
9. **Windows MCP：截图来源**：一律用 `snapshot`/`screenshot` 返回的 `screenshot.path`（按窗口裁剪、`delivery:"file"`），不要用桌面全屏截图——那会混入其它窗口，且尺寸不稳定。
10. **Windows MCP：MCP 不可用**（`health` 返回 `ok:false`、或纯 headless CI）→ 退回 2.7 的无头离屏截图，并在结论里注明是离屏渲染。
11. **样本插入造成基线孤儿**：在 `Samples` 列表中间插入会让后续索引整体位移，`samples/testdata/golden/controls/` 里的旧索引文件名不再被引用。清理办法见 SKILL.md 第 5 节。
