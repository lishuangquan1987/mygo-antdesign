---
name: visual-audit
description: 本仓库（mygo-antdesign）的控件视觉截图与 antd 规范审查工具链。用 tools/statecapture 生成每个控件每种交互状态（默认/悬停/按下/聚焦/禁用/加载中）的 PNG 到 images/，逐状态比对 antd v5 规范并修复违规代码；Gallery 逐页审查按平台分流——Windows 用 computer use MCP 驱动真实 Gallery 窗口，Linux 用无头离屏截图。Use when 用户要求 控件状态截图、视觉审查、截图比对 antd 规范、检查控件样式违规、gallery 页面截图审查、生成控件图片。
---

# visual-audit：控件状态截图 + antd 规范审查

三条工作流，可独立执行，也可按 A→B→C 完整走一遍。**全程遵守 AGENTS.md 第 2 节样式铁律**：颜色只来自主题、间距只用 `t.Space()/t.Rem()`、状态映射集中在 `ant/variant.go`。

## 工作流 A：生成控件状态截图

```bash
go run ./tools/statecapture                # 亮色，输出 images/
go run ./tools/statecapture -dark          # 暗色
go run ./tools/statecapture -out .audit    # 自定义输出目录
```

- 每个变体输出：`<控件>-<变体>.png`（默认态）、`-hover`、`-pressed`、`-focus`（模拟交互）；禁用/加载中只有默认态一张。
- 命名示例：`images/button-primary.png`、`images/button-primary-hover.png`。
- **新增控件后必须在此登记**：编辑 `tools/statecapture/main.go` 的 `specs()`，仿照 `buttonSpecs()` 追加一组 spec（变体构造 + 交互探针文本），见 [REFERENCE.md](REFERENCE.md) 第 1 节。

## 工作流 B：逐状态比对 antd 规范并修复

1. 用图片查看工具逐张审读 `images/` 下的状态截图（默认 vs hover vs pressed 逐张对比，可用像素对比确认色阶方向）。
2. 对照 [REFERENCE.md](REFERENCE.md) 第 3 节的 antd v5 规范检查表逐项核对：颜色、色阶方向（hover 提亮 / pressed 加深）、描边、圆角、尺寸、状态行为。
3. **发现违规立即修代码**，修复路径：
   - 状态颜色映射不对 → 改 `ant/variant.go`（不要在控件里写分支）；
   - 基础 token 值不对 → 改 `theme/` 的 AntToken 映射；
   - 布局/度量不对 → 改对应控件文件。
4. 修复后重新跑工作流 A 复核，直至全部符合规范；再跑基线回归并更新基线（见第 5 节）。

## 工作流 C：Gallery 逐页审查（按平台选工具）

**先判定平台**（Windows：`$env:OS -eq "Windows_NT"`；Linux/macOS：`uname -s`），两条路线二选一：

| 平台 | 手段 | 适用 |
| --- | --- | --- |
| **Windows** | computer use MCP（MCP server `wincu`，工具名 `mcp__wincu__windows_computer_use_*`）驱动真实 Gallery 窗口 | 日常审查：真机 1:1 像素、真实字体栅格化、窗口级滚动状态 |
| **Linux / 无桌面 MCP** | 无头离屏截图（`GALLERY_CAPTURE=1 go test ./gallery -run ...`） | CI、容器、无桌面环境；固定 1280×800 基线 |

**审阅纪律（两种平台都强制）**：**一页一页地看**。一个页面单独打开、按 1:1 原图审读，看完记录结论再换下一页；**禁止把多个页面拼成 2×3 缩略图批量下结论**——缩略图会抹掉 1px 描边缺失、半行文字裁切、小字发虚这些真正的问题。确实需要看清细节时，再用 `crop.py` 把**可疑区域**裁剪放大 4–8 倍单独看，并保留裁剪图作为证据。

### C-1 Windows：computer use MCP（真实窗口）

```powershell
# 0) 清掉残留实例：多实例会让 list_windows 出现同名窗口、截图/点击目标不确定
taskkill /F /IM gallery.exe
go build -trimpath -ldflags "-X main.version=dev" -o bin/gallery.exe ./gallery
```

```text
# 1) 启动并拿窗口句柄（MCP 工具，无需前台焦点）
health()                                        # ok:true 才继续
launch_app(target: <仓库绝对路径>\bin\gallery.exe, desktop: "current", waitMs: 2500)
  → observedNewWindows[class=MyGoWindow] 的 nativeWindowHandle 即 Gallery 窗口句柄
  （同时会出现一个 ConsoleWindowClass 控制台窗口，属控制台子系统；按 HWND 截图不受其遮挡影响）
list_windows()                                   # 兜底：title 含 "mygo-antdesign Gallery"

# 2) 一页一轮：snapshot → 点侧栏条目 → screenshot → 单张审阅
snapshot(nativeWindowHandle: HWND, includeScreenshot: true,
         detailLevel: "compact", maxNodes: 400)
  → tree 里的侧栏条目带 elementId（Button 类型，含 hidden 的 "组件总览" 等）
  → screenshot.path = 本次截图的 PNG 落盘路径（delivery: "file"）
click(nativeWindowHandle: HWND, elementId: <侧栏条目 elementId>)   # 后台 Invoke
screenshot(nativeWindowHandle: HWND, maxWidth: 1600)               # 新页截图，记下 path
```

要点（细节与坑位见 [REFERENCE.md](REFERENCE.md) 第 2 节）：

- **用 elementId 点击，不要按名字匹配**：首页上「按钮 Button」既在侧栏也在卡片栅格里，按键名找会命中错误目标；snapshot 里的 elementId 唯一。
- **每页重新 snapshot**：导航后旧的 elementId 全部失效（树重建）。
- **侧栏条目识别**：侧栏是窗口左侧那个宽约 32% 的 `Pane`，其中 `Button` 类型的子节点 = 「组件总览」+ 分类头（名字形如 `通用 6`）+ 控件条目。分类头只会折叠/展开目录，**不要点**。
- **工具条白名单**：`亮/暗`、`小/中/大`、`品牌色·*` 会改变全局主题/密度/品牌色，只在本轮明确要对比主题时才点，点完要重截。
- **页面滚动**：内容区滚动容器在 snapshot 里是一个覆盖内容区的 `Pane`，用 `scroll` 指向该区域中心的坐标 `deltaY`（正数向下）。每页滚到底再截一张，检查最后一张卡片是否完整、页脚是否正常。
- **审阅**：截图 path 逐张 `read_image`；一张都不跳过。发现问题 → 修代码 → 重新跑本轮复验。
- **清场**：`close_window(nativeWindowHandle: HWND)` 或 `taskkill /F /IM gallery.exe`。

### C-2 Linux / 无桌面：无头离屏截图

```bash
# 顶部（亮/暗，1280×800）
GALLERY_CAPTURE=1 GALLERY_CAPTURE_DIR=images/gallery \
  go test ./gallery -run TestGalleryAuditScreenshots

# 底部滚动 + 窄窗口 900×600（亮/暗）
GALLERY_CAPTURE=1 GALLERY_CAPTURE_DIR=images/gallery2 \
  go test ./gallery -run TestGalleryAuditExtra

# 只要某几页：GALLERY_CAPTURE_PAGES="Button,Table,Modal"
```

- 输出命名：`gallery-<页名>-<light|dark>.png`、`gallery-<页名>-<bottom|narrow>-<light|dark>.png`。
- 逐张按 1:1 审阅（同 C-1 审阅纪律）；需要放大时用 `crop.py`（见 REFERENCE 第 2.7 节）。
- 与真机差异：无窗口边框/真实滚动条，页面固定停在顶部（`bottom-*` 用代码把滚动位置夹到上限模拟滚到底）；字体栅格化与真机一致（同一渲染后端）。

> 离屏渲染同时是**固定尺寸基线**的来源：需要像素级回归时用 `TestGalleryAuditScreenshots` 的 1280×800 输出，而不是真机窗口截图（真机窗口尺寸随用户拖动而变）。

## 5. 收尾（强制，同 AGENTS.md 第 5 节）

```bash
gofmt -l . && go vet ./... && go test ./... && go run ./internal/check
go test ./gallery -run TestGalleryBaselines   # 改了控件/主题/示例时必跑
```

- 截图基线不一致且属预期改动 → 删除 `samples/testdata/golden/` 对应文件重新生成并提交。
- **插入示例会让 `samples/testdata/golden/controls/` 文件名索引位移而产生孤儿基线**：用一次性测试（`package sample_test`，复用 `allDemos/golden.ControlFile/controlCombos/animated`；函数在 `internal/golden`，文件名均为 ASCII）算出合法文件名集合，删除不在集合内的 png。
- 一个任务一个提交：`feat(widgets): ...` / `fix(theme): ...` / `chore(scripts): ...`，提交后立即 `git push origin main`。
- `images/` 已加入 .gitignore，是审查工作产物，**不要提交**。

## 注意事项

- `tools/statecapture` 与 `gallery/audit_test.go`、`gallery/audit2_test.go` 是本 skill 的执行器，属仓库正式代码，随首次提交入库并持续维护。
- 交互态模拟基于 `ui.Tester` 的 `Find/Move/Press/ClickAt`；focus 是「点击后」的聚焦态（非键盘 focus-visible）。
- 含动画的变体（如 loading 中的 Spinner）逐帧像素不稳定，只截默认态即可。
- Windows 上若 computer use MCP 不可用（`health` 返回 `ok:false`），退回 C-2 的无头截图并说明原因。
- 更多细节、antd 检查表全文、坑位说明见 [REFERENCE.md](REFERENCE.md)。
