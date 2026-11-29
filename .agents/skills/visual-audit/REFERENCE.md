# visual-audit REFERENCE：工具详解、antd v5 检查表、坑位

## 1. scripts/statecapture 详解与扩展方法

### 运行

```bash
go run ./scripts/statecapture [-dark] [-out images]
```

每个 spec 渲染一块 480×240 画布：`theme.Apply` 后用 `ui.Row.Padding(48).AlignItems(ui.Center)` 居中放置控件。

- 默认态：`Frame()` 后直接保存 `<file>.png`。
- hover：`tt.Find(label)` 定位探针文本 → 取包围盒中心 → `tt.Move(x, y)` → `Frame()` → `<file>-hover.png`。
- pressed：`tt.Press(x, y)`（按下不释放）→ `Frame()` → `<file>-pressed.png` → `tt.CancelPress()`。
- focus：`tt.ClickAt(x, y)` 点击后聚焦 → `Frame()` → `<file>-focus.png`。
- `label` 为空串的 spec（禁用/加载中）只出默认态。

### 新增控件 spec（模板）

编辑 `scripts/statecapture/main.go`，追加一个 `xxxSpecs()` 并在 `specs()` 中 append：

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

## 2. Gallery 真机逐页审查（agent-desktop）

配合 `agent-desktop-windows` 技能使用。目标：一次驱动真实窗口跑完全部控件页，批量截图后拼图审阅。

### 2.1 启动

```bash
go build -o bin/gallery.exe ./gallery
```

然后以**仅此一条命令**的方式把 `bin/gallery.exe` 作为后台任务运行（Bash 工具的 `run_in_background`）。

- 禁止 `cmd start`、`nohup`、结尾 `&`、与 `sleep` 混写：这些方式下进程会随 shell/任务结束被回收（症状：`list-windows` 里窗口一闪而过或 `APP_NOT_FOUND`）。
- 启动前先 `taskkill //F //IM gallery.exe` 清残留实例，否则 `screenshot --app gallery.exe` 报 `AMBIGUOUS_TARGET`（多实例同名）。

### 2.2 首次导航（唯一需要物理输入的一步）

首页上侧栏每个条目与首页卡片栅格的组件卡**同名**（UIA 孪生，`find` 会返回 2 个同 path 的 button），无头 `click` 一律被拒：

```text
AMBIGUOUS_TARGET  identity_not_unique / saved_ref_ambiguous
```

按技能指引用一次**有头坐标点击**进入任意内容页；此后每个侧栏条目在内容页上唯一，全部可无头操作。

```bash
agent-desktop list-windows --app gallery.exe          # 取 bounds: x/y（每次都要重取——用户可能挪窗）
agent-desktop mouse-click --xy "420,360" --headed     # 参数是一个逗号分隔串；= window(x+100, y+240)
```

侧栏行几何（1280×800、标准密度）：首条目「组件总览」中心 y≈168，其后每行间距 42px；y≈240 为「通用」分类下第一个控件行，y≈204 是分类头。

### 2.3 逐页循环（全无头）

```bash
agent-desktop snapshot --app gallery.exe -i --timeout-ms 20000   # 必须每页重拍
agent-desktop scroll-to '@<sid>:eN'                              # 条目折叠在视口外时先滚入
agent-desktop click '@<sid>:eN'
agent-desktop screenshot --app gallery.exe /tmp/shots/pages/NNN_<名>.png
```

- **导航后旧 ref 全部失效**（`STALE_REF`），所以顺序必须是：snapshot → scroll-to → click → screenshot，每页一轮。
- 侧栏/内容按钮分界：按快照**树序**，第一个「复制代码」按钮之前属于侧栏。不要用名字正则区分（「IDE 风格」「Masonry Masonry」这类名字会漏掉或误判）。
- **工具条按钮黑名单**（误点会改主题/密度/字号/品牌色，污染后续全部截图）：
  `亮 暗 标准 紧凑 小 中 大 12 14 16 无 亮暗对比 密度对比`，以及 `品牌色·*`。
- **不要点击分类头**（`通用 6`、`布局 9`、…）：点击只会折叠/展开目录，把待查条目藏起来。识别方式：快照里名字形如 `^\S+ \d+$`。
- 页面内演示按钮（如 Button 页的「保存」）也可能混进列表：点击它是页面内的无害操作，只会多一张重复截图。

### 2.4 批量审阅（替代逐页放大）

```python
# Python + PIL：2×3 拼图，每格 620×388，左上角标文件名
from PIL import Image, ImageDraw
COLS, ROWS, TW, TH = 2, 3, 620, 388
```

- 先按序号取前 N 张（排除混入的工具条截图），每 6 张一版，逐版审读布局与配色。
- **只对可疑区域**用裁剪工具放大 4–8 倍复验；禁止只看整页缩略图就判定合格。
- 缩略图会掩盖 1px 级问题（描边缺失、文字被 1px 裁切）；文字清晰度类判断必须用 1:1 截图放大 6–8 倍（见第 4 节）。
- 审阅用户提供的截图前先量其真实尺寸：截屏工具常缩放整屏（例如 1920×1080 → 1806×783），缩放本身就会让文字发虚，不能据此判断应用渲染质量。

### 2.5 清场

```bash
agent-desktop close-app gallery.exe --force
# 或
taskkill //F //IM gallery.exe
```

### 2.6 备选：离屏全量渲染

```bash
GALLERY_CAPTURE=1 go test ./gallery -run TestGalleryAuditScreenshots
GALLERY_CAPTURE=1 GALLERY_CAPTURE_DIR=/tmp/shots go test ./gallery -run TestGalleryAuditScreenshots
```

- `registerAllDemos()` 的注册清单**必须与 gallery/main.go 保持同步**。
- 输出首页 + 每控件页 1280×800 PNG；页面内容超出视口时只截到视口。
- 与真实窗口的差异：无窗口边框/滚动条真实位置，页面固定停在顶部（真机可滚动查看底部卡片）。需要固定尺寸基线时用它，日常审查用工作流 C。

## 3. antd v5 规范检查表（逐状态核对用）

### A. 全局 token

- [ ] 主色 `colorPrimary` = `#1677FF`（品牌色切换除外）
- [ ] 成功 `#52C41A` / 警告 `#FAAD14` / 错误 `#FF4D4F` / 信息 `#1677FF`
- [ ] 文字主色 rgba(0,0,0,0.88)、次要 rgba(0,0,0,0.65)、禁用 rgba(0,0,0,0.25)；暗色对应白系
- [ ] 圆角 `borderRadius` = 6px（按钮、输入框等）
- [ ] 字号 14px；控件高度 large 40 / middle 32 / small 24（紧凑密度按 docs/05 缩放）

### B. 交互状态规则（重点，逐张对比）

1. **实底按钮（primary/danger 实底）**：antd v5 亮色下 **hover 提亮**（#4096ff）、**pressed 加深**（#0958d9）；暗色主题 hover 同样更亮。若截图显示亮色 hover 加深，属违规 → 修 `internal/variant.go` 的 `ButtonColors`/`AccentHover` 映射或 theme token。
2. **描边按钮（default/dashed）**：hover 时**文字与描边变主色、底色不变**；pressed 同理加深。danger 描边 hover 出浅红底（colorErrorBg）。
3. **text 按钮**：默认透明底主文字（danger 红字）；hover 出浅填充（SurfaceHover）；pressed 更深填充。
4. **link 按钮**：透明底主色文字；hover 加深/提亮主色阶，且应有下划线语义（按现实现为准，记录差异）。
5. **禁用**：antd 灰字 rgba(0,0,0,0.25) + 浅灰底 #f5f5f5 + 描边 #d9d9d9；禁用不响应 hover/pressed（截图不得出现交互色）。
6. **加载中**：Spinner + 主色，文字保留；loading 期间不可点击。
7. **focus 环**：antd 用 2px 主色外扩光环（box-shadow）；核对 focus 截图是否有明显聚焦指示。

### C. 布局度量

- [ ] 按钮内边距、图标-文字间距符合 docs/05 数值表
- [ ] hover/pressed 的色阶过渡自然，无突变脏色（裸 #hex 或残留旧色）

## 4. Gallery 截图审查清单

**两遍过（强制）**：

1. **第一遍——拼图看布局**：把截图按 2×3 拼版（每格 620×388、标注文件名）批量审读。此遍只判断整体布局：卡片流、侧栏、控制条、主题一致性、明显截断或重叠。
2. **第二遍——定点放大**：只对第一遍存疑的区域（或每版抽 1–2 处关键区）裁剪放大 4–8 倍复验 1px 级问题：描边缺失、文字被半行裁切、间隙不齐、图标错位、代码语法高亮异常。
3. **文字清晰度单独验**：必须用 **1:1 像素截图**放大 6–8 倍对比同屏大小字号（如 13px 中文 vs 12px 英文）。模糊判定不得基于缩放过的截图。

逐项检查（亮/暗各一遍）：

- [ ] 侧栏：控件列表完整、无截断、选中态高亮清晰、搜索框正常
- [ ] 示例卡片：标题/描述/预览区/代码块排版整齐，无文字溢出或半行截断
- [ ] 控制条：亮暗/紧凑/尺寸/品牌色切换控件无错位
- [ ] 暗色页无亮色残留（背景、卡片、边框全部跟随主题）
- [ ] 紧凑密度下无元素重叠（改密度切到「紧凑」后补截图核对）
- [ ] 各控件页示例预览中控件本身符合第 3 节规范
- [ ] 无大面积空白、异常留白或元素重叠
- [ ] 字号下限：antd 最小字号 12px（fontSizeSM）；低于 12px 的文本在 DirectWrite 下必然发虚，发现即改 `internal.FontText`

发现问题 → 修代码（布局改控件文件、排版改 gallery/）→ 重新跑工作流 C → 直至合格。

## 5. 已知坑位

1. **placeholder 不可作为探针**：`ui.Tester.Find` 只匹配文本节点，Input 的 placeholder `Find` 不到 → 用 `InputLabel` 的 label 文本定位，点击坐标取 label 右侧输入区或直接接受跳过（工具会打印 `[跳过交互态]`）。
2. **focus 是点击后聚焦态**：`ClickAt` 会同时触发 hover + active + focus，截图是复合态；键盘 focus-visible（Tab 聚焦）目前无法模拟，记录差异即可。
3. **动画帧不稳定**：Spinner/加载动画逐帧像素不同，不做逐字节对比，也勿纳入 golden 基线（参照 samples/golden_test.go 的 `animated` 排除表）。
4. **字体跨平台差异**：截图逐字节比对只在同平台有效；goldens 带 manifest.json 平台标记（见 docs/07 第 8 节）。人工审读不受影响。
5. **不要提交 images/**：已 gitignore；需要留档的结论写进提交说明或 docs。
6. **`head -N` 会杀死长跑脚本**：`python driver.py | head -50` 在缓冲区写满后 SIGPIPE 掉被测脚本，导致只跑了一部分页却看似正常结束。长任务一律 `> log.txt 2>&1` 落盘后再 `tail`。
7. **agent-desktop 命令语法**：`mouse-click --xy "X,Y"`（一个逗号串，不是两个参数）；`mouse-wheel --x X --y Y --dy N`（`--dy` 正数向上、负数向下）；`close-app <app>` 不带 `--app`。
8. **窗口状态会变**：用户可能挪窗或最小化（`bounds` 变 -32000）；每次坐标点击前重新 `list-windows` 取 `bounds`，最小化时 `screenshot --app` 会失败，需先恢复窗口。
9. **样本插入造成基线孤儿**：在 `Samples` 列表中间插入会让后续索引整体位移，`samples/golden/controls/` 里的旧索引文件名不再被引用。清理办法见 SKILL.md 第 5 节。
