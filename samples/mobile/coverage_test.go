package mobiledemo

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
	sample "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
)

// antMobileImportPath 是示例引用的 ant-mobile 包路径（直接调用统计按它识别
// 导入别名，不依赖写死 antmobile 这个局部名）。
const antMobileImportPath = "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"

// inventoryEntry 是 ant-mobile/inventory_test.go 中 inventory 清单的一项。
type inventoryEntry struct {
	Name  string // antd-mobile 组件名
	Kind  string // component / mechanism / generated
	Alias string // 包内导出符号（空 = 同名构造函数）
}

// loadInventory 用 go/parser 读取 ../../ant-mobile/inventory_test.go 的 inventory
// 清单（单一真源，避免在示例测试里再抄一份可能漂移的列表）。
func loadInventory(t *testing.T) []inventoryEntry {
	t.Helper()
	path := filepath.Join("..", "..", "ant-mobile", "inventory_test.go")
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		t.Fatalf("解析 %s 失败: %v", path, err)
	}
	stringLit := func(e ast.Expr) (string, bool) {
		lit, ok := e.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return "", false
		}
		v, err := strconv.Unquote(lit.Value)
		if err != nil {
			return "", false
		}
		return v, true
	}
	var entries []inventoryEntry
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok || len(vs.Names) != 1 || vs.Names[0].Name != "inventory" || len(vs.Values) != 1 {
				continue
			}
			lit, ok := vs.Values[0].(*ast.CompositeLit)
			if !ok {
				t.Fatalf("%s: inventory 不是复合字面量", path)
			}
			for _, elt := range lit.Elts {
				row, ok := elt.(*ast.CompositeLit)
				if !ok {
					continue
				}
				// 兼容位置式 {"Button", "component", ""} 与带字段名写法。
				fields := map[string]string{}
				var positional []string
				for _, fe := range row.Elts {
					if kv, ok := fe.(*ast.KeyValueExpr); ok {
						if id, ok := kv.Key.(*ast.Ident); ok {
							if v, ok := stringLit(kv.Value); ok {
								fields[id.Name] = v
							}
						}
						continue
					}
					v, _ := stringLit(fe)
					positional = append(positional, v)
				}
				in := inventoryEntry{Name: fields["Name"], Kind: fields["Kind"], Alias: fields["Alias"]}
				if in.Name == "" && len(positional) > 0 {
					in.Name = positional[0]
				}
				if in.Kind == "" && len(positional) > 1 {
					in.Kind = positional[1]
				}
				if in.Alias == "" && len(positional) > 2 {
					in.Alias = positional[2]
				}
				if in.Name != "" {
					entries = append(entries, in)
				}
			}
		}
	}
	if len(entries) == 0 {
		t.Fatalf("%s: 未解析到 inventory 清单条目（清单结构是否已变？）", path)
	}
	return entries
}

// directMobileCalls 解析当前目录全部非测试 Go 文件，返回被直接调用的
// ant-mobile 导出符号名集合（如 antmobile.Divider(...) → "Divider"）。
// 只统计真正的调用表达式，注释 / 字符串里出现不算。
func directMobileCalls(t *testing.T) map[string]bool {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	calls := map[string]bool{}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(".", name), nil, 0)
		if err != nil {
			t.Fatalf("解析 %s 失败: %v", name, err)
		}
		// 找出 ant-mobile 的本地导入名（当前示例均用 antmobile）。
		locals := map[string]bool{}
		for _, imp := range f.Imports {
			p, err := strconv.Unquote(imp.Path.Value)
			if err != nil || p != antMobileImportPath {
				continue
			}
			if imp.Name != nil {
				locals[imp.Name.Name] = true
			} else {
				locals["antmobile"] = true
			}
		}
		if len(locals) == 0 {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			id, ok := sel.X.(*ast.Ident)
			if ok && locals[id.Name] {
				calls[sel.Sel.Name] = true
			}
			return true
		})
	}
	return calls
}

type mobileMarkerBlock struct {
	name string
	file string
	code string
}

// mobileMarkerBlocks 把 samples/mobile 的非测试源码里的 // sample:name …
// // /sample 标记段解析为完整代码块。TestMobileDemoMetadata 用它与 Sample.Code
// 做精确相等比较，而不是在一个全包拼接字符串里做 Contains（注释/复制片段
// 也可能包含同样的子串）。
func mobileMarkerBlocks(t *testing.T) []mobileMarkerBlock {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var out []mobileMarkerBlock
	seen := map[string]string{}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("读取 %s 失败: %v", name, err)
		}
		lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
		open := -1
		marker := ""
		for i, line := range lines {
			if strings.HasPrefix(line, "// sample:") {
				if open >= 0 {
					t.Fatalf("%s:%d：标记段 %q 尚未闭合就开始了下一个标记", name, i+1, marker)
				}
				marker = strings.TrimSpace(strings.TrimPrefix(line, "// sample:"))
				if marker == "" {
					t.Fatalf("%s:%d：空的 sample 标记名", name, i+1)
				}
				if prev, ok := seen[marker]; ok {
					t.Fatalf("%s:%d：sample 标记 %q 与 %s 重复", name, i+1, marker, prev)
				}
				seen[marker] = name
				open = i + 1
				continue
			}
			if strings.TrimSpace(line) != "// /sample" {
				continue
			}
			if open < 0 {
				t.Fatalf("%s:%d：出现未配对的 // /sample", name, i+1)
			}
			out = append(out, mobileMarkerBlock{
				name: marker,
				file: name,
				code: strings.Trim(strings.Join(lines[open:i], "\n"), "\n"),
			})
			open, marker = -1, ""
		}
		if open >= 0 {
			t.Fatalf("%s：标记段 %q 缺少 // /sample", name, marker)
		}
	}
	if len(out) == 0 {
		t.Fatal("samples/mobile 中没有解析到任何 // sample: 标记段")
	}
	return out
}

// mobileViewFuncName 返回 Sample.View 的顶层函数名（当前所有示例 View 都是
// 具名函数；若以后改成闭包，守卫会明确报出无法对应）。
func mobileViewFuncName(view func()) string {
	if view == nil {
		return ""
	}
	fn := runtime.FuncForPC(reflect.ValueOf(view).Pointer())
	if fn == nil {
		return ""
	}
	name := fn.Name()
	if i := strings.LastIndexByte(name, '.'); i >= 0 {
		name = name[i+1:]
	}
	return strings.TrimSuffix(name, "-fm")
}

// TestInventoryComponentsDirectlyCalled 守卫：ant-mobile 清单（84 项）中除
// ConfigProvider（机制映射，由 antmobile.Apply 等承担）外的每个组件都必须
// 在 samples/mobile 中被直接调用（`antmobile.<导出符号>(`），从而在
// gallery-mobile 拥有真实示例；别名按清单映射（Avatar → AvatarText 等）。
func TestInventoryComponentsDirectlyCalled(t *testing.T) {
	inv := loadInventory(t)
	if len(inv) != 84 {
		t.Errorf("inventory 条目 = %d, want 84（与 ant-mobile/inventory_test.go 同步；新增/删除组件时同步更新本断言）", len(inv))
	}
	calls := directMobileCalls(t)
	seen := map[string]bool{}
	var missing []string
	checked := 0
	for _, e := range inv {
		if seen[e.Name] {
			t.Errorf("inventory 重复项: %s", e.Name)
		}
		seen[e.Name] = true
		if e.Kind == "mechanism" {
			continue // ConfigProvider：机制映射，无独立构造函数
		}
		sym := e.Alias
		if sym == "" {
			sym = e.Name
		}
		if i := strings.LastIndexByte(sym, '.'); i >= 0 {
			sym = sym[i+1:]
		}
		checked++
		if !calls[sym] {
			missing = append(missing, e.Name+" -> antmobile."+sym+"(")
		}
	}
	if checked != 83 {
		t.Errorf("参与直接调用断言的组件 = %d, want 83（84 项 - ConfigProvider 机制）", checked)
	}
	if len(missing) > 0 {
		t.Errorf("以下 antd-mobile v5.43 组件未在 samples/mobile 中直接调用（缺少 gallery 示例）：\n  %s",
			strings.Join(missing, "\n  "))
	}
}

// TestMobileDemoMetadata 守卫：分组 Name 唯一且非空、每页有示例、每片段的
// Title/Description/Page/View/Code 完整；Code 必须来自真实 // sample: 标记段
// （非空、非 Extract 占位、包含真实的 antmobile 调用）；同一控件页内示例
// 标题唯一（gallery-mobile 的展开/代码 key 为 Page|Title）。
func TestMobileDemoMetadata(t *testing.T) {
	demos := mobileDemos()
	if len(demos) == 0 {
		t.Fatal("mobileDemos() 为空")
	}
	blocks := mobileMarkerBlocks(t)
	byCode := map[string][]mobileMarkerBlock{}
	for _, b := range blocks {
		code := strings.TrimSpace(b.code)
		byCode[code] = append(byCode[code], b)
	}
	groupNames := map[string]bool{}
	pages := map[string]int{}
	pageTitles := map[string]bool{}
	allowedCats := map[sample.Category]bool{
		sample.CatGeneral: true, sample.CatLayout: true, sample.CatNav: true,
		sample.CatInput: true, sample.CatDisplay: true, sample.CatFeedback: true,
		sample.CatGuide: true, sample.CatOther: true, sample.CatExperimental: true,
	}
	pageCat := map[string]sample.Category{}
	total := 0
	for _, d := range demos {
		if strings.TrimSpace(d.Name) == "" {
			t.Errorf("存在空的分组 Name：%+v", d)
		}
		if groupNames[d.Name] {
			t.Errorf("示例分组 Name 重复：%q（sample.Register 会 panic）", d.Name)
		}
		groupNames[d.Name] = true
		if strings.TrimSpace(d.Summary) == "" {
			t.Errorf("分组 %s 缺少 Summary", d.Name)
		}
		if d.Category == "" {
			t.Errorf("分组 %s 缺少 Category", d.Name)
		}
		if len(d.Samples) == 0 {
			t.Errorf("分组 %s 没有示例", d.Name)
			continue
		}
		for _, smp := range d.Samples {
			total++
			label := d.Name + " / " + smp.Title
			if strings.TrimSpace(smp.Title) == "" {
				t.Errorf("分组 %s 存在空 Title 的示例", d.Name)
				continue
			}
			if strings.TrimSpace(smp.Description) == "" {
				t.Errorf("%s：Description 为空", label)
			}
			if strings.TrimSpace(smp.Page) == "" {
				t.Errorf("%s：Page 为空（gallery-mobile 无法归入控件页）", label)
			} else {
				if !strings.HasPrefix(smp.Page, "M-") {
					t.Errorf("%s：Page = %q，应形如 \"M-<控件名>\"", label, smp.Page)
				}
				pages[smp.Page]++
				key := smp.Page + "|" + smp.Title
				if pageTitles[key] {
					t.Errorf("%s：同一控件页内示例标题重复（展开代码 key 冲突）", label)
				}
				pageTitles[key] = true
				cat := sample.CategoryOr(smp, d.Category)
				if !allowedCats[cat] {
					t.Errorf("%s：有效分类 %q 不在 antd-mobile 官网 9 组分类中", label, cat)
				}
				if prev, ok := pageCat[smp.Page]; ok && prev != cat {
					t.Errorf("%s：同一控件页 %s 的分类不一致（%q vs %q），请统一用 Sample.Category 覆写", label, smp.Page, prev, cat)
				}
				pageCat[smp.Page] = cat
			}
			if smp.View == nil {
				t.Errorf("%s：View 为 nil", label)
			}
			code := strings.TrimSpace(smp.Code)
			if code == "" {
				t.Errorf("%s：Code 为空", label)
				continue
			}
			if strings.HasPrefix(code, "// 未找到标记段") || strings.HasPrefix(code, "// 标记段") {
				t.Errorf("%s：Code 是 sample.Extract 的占位提示，不是真实源码：%s", label, strings.SplitN(code, "\n", 2)[0])
				continue
			}
			if !strings.Contains(code, "antmobile.") || !strings.Contains(code, "(") {
				t.Errorf("%s：Code 未包含真实的 antmobile 调用", label)
			}
			if matches := byCode[code]; len(matches) == 0 {
				t.Errorf("%s：Code 不与任何一个完整的 // sample: 标记段精确相等（必须同源且不含前后截断）", label)
			} else {
				viewName := mobileViewFuncName(smp.View)
				ok := false
				for _, b := range matches {
					if viewName != "" && strings.Contains(b.code, "func "+viewName+"(") {
						ok = true
						break
					}
				}
				if !ok {
					t.Errorf("%s：精确匹配的 sample 标记 %q 不对应 View 函数 %q", label, matches[0].name, viewName)
				}
			}
		}
	}
	if total == 0 {
		t.Fatal("移动端示例总数为 0")
	}
	t.Logf("移动端示例：%d 个分组，%d 个控件页，%d 个示例片段", len(demos), len(pages), total)
}

// TestNewControlsHaveOwnGalleryPage 守卫：本轮补齐的 24 个此前没有直接示例
// 的控件各自拥有独立控件页（Tabs 也单独成页），且该页确有示例。gallery-mobile
// 的页面清单正是从 Sample.Page 推导的，因此这些断言即「示例 = 页面」。
func TestNewControlsHaveOwnGalleryPage(t *testing.T) {
	pages := map[string]bool{}
	for _, d := range mobileDemos() {
		for _, smp := range d.Samples {
			if smp.Page != "" {
				pages[smp.Page] = true
			}
		}
	}
	want := []struct{ control, page string }{
		{"AutoCenter", "M-AutoCenter"},
		{"Divider", "M-Divider"},
		{"Grid", "M-Grid"},
		{"SafeArea", "M-SafeArea"},
		{"Space", "M-Space"},
		{"JumboTabs", "M-JumboTabs"},
		{"Tabs", "M-Tabs"},
		{"PageIndicator", "M-PageIndicator"},
		{"Swiper", "M-Swiper"},
		{"Cascader", "M-Cascader"},
		{"Radio", "M-Radio"},
		{"DatePickerView", "M-DatePickerView"},
		{"ErrorBlock", "M-ErrorBlock"},
		{"Loading", "M-Loading"},
		{"Mask", "M-Mask"},
		{"Modal", "M-Modal"},
		{"PullToRefresh", "M-PullToRefresh"},
		{"SwipeAction", "M-SwipeAction"},
		{"CalendarPicker", "M-CalendarPicker"},
		{"CalendarPickerView", "M-CalendarPickerView"},
		{"Dropdown", "M-Dropdown"},
		{"ImageUploader", "M-ImageUploader"},
		{"NumberKeyboard", "M-NumberKeyboard"},
		{"ResultPage", "M-ResultPage"},
		{"VirtualInput", "M-VirtualInput"},
	}
	for _, w := range want {
		if !pages[w.page] {
			t.Errorf("%s 缺少独立控件页 %s（由 samples/mobile 的 Sample.Page 推导）", w.control, w.page)
		}
	}
}

// TestOfficialComponentPages 守卫：按 antd-mobile v5.43 官网 9 组菜单，
// 每个官方组件都拥有与其分类一致的独立控件页（跨组控件经 Sample.Category
// 归位）。页面总数 = 官方 77 页 + 5 个本地扩展页（M-Extensions 分组：
// LineChart / Statistic / SectionHeader / ColorSwatchPicker / SurfaceExtras），
// 无临时 M-Number 之类的非官网页。
func TestOfficialComponentPages(t *testing.T) {
	// 约定页面总数（新增 / 合并页面时同步更新；防止残留旧页面）。
	const wantPageCount = 82
	localPages := map[string]bool{
		"M-LineChart": true, "M-Statistic": true, "M-SectionHeader": true,
		"M-ColorSwatchPicker": true, "M-SurfaceExtras": true,
	}
	want := []struct {
		cat   sample.Category
		pages []string
	}{
		{sample.CatGeneral, []string{"M-Button", "M-Icon"}},
		{sample.CatLayout, []string{"M-AutoCenter", "M-Divider", "M-Grid", "M-SafeArea", "M-Space"}},
		{sample.CatNav, []string{"M-CapsuleTabs", "M-IndexBar", "M-JumboTabs", "M-NavBar", "M-SideBar", "M-TabBar", "M-Tabs"}},
		{sample.CatDisplay, []string{
			"M-Avatar", "M-Card", "M-Collapse", "M-Ellipsis", "M-FloatingPanel", "M-Footer",
			"M-Image", "M-ImageViewer", "M-InfiniteScroll", "M-List", "M-PageIndicator",
			"M-Segmented", "M-Steps", "M-Swiper", "M-Tag", "M-WaterMark",
		}},
		{sample.CatInput, []string{
			"M-Cascader", "M-CascadePicker", "M-CascadePickerView", "M-CheckList", "M-Checkbox",
			"M-DatePicker", "M-DatePickerView", "M-Form", "M-Input", "M-Picker", "M-PickerView",
			"M-Radio", "M-Rate", "M-SearchBar", "M-Selector", "M-Slider", "M-Stepper",
			"M-Switch", "M-TextArea",
		}},
		{sample.CatFeedback, []string{
			"M-ActionSheet", "M-Dialog", "M-Empty", "M-ErrorBlock", "M-Loading", "M-Mask",
			"M-Modal", "M-Popover", "M-Popup", "M-Progress", "M-PullToRefresh", "M-Result",
			"M-Skeleton", "M-SwipeAction", "M-Toast",
		}},
		{sample.CatGuide, []string{"M-Badge", "M-NoticeBar"}},
		{sample.CatExperimental, []string{
			"M-Calendar", "M-CalendarPicker", "M-CalendarPickerView", "M-Dropdown", "M-FloatingBubble",
			"M-ImageUploader", "M-NumberKeyboard", "M-PasscodeInput", "M-ResultPage",
			"M-TreeSelect", "M-VirtualInput",
		}},
	}
	actual := map[string]sample.Category{}
	for _, d := range mobileDemos() {
		for _, smp := range d.Samples {
			cat := sample.CategoryOr(smp, d.Category)
			if prev, ok := actual[smp.Page]; ok && prev != cat {
				t.Errorf("页面 %s 分类冲突：%q vs %q", smp.Page, prev, cat)
			}
			actual[smp.Page] = cat
		}
	}
	expected := map[string]bool{}
	for _, gr := range want {
		for _, page := range gr.pages {
			expected[page] = true
			got, ok := actual[page]
			if !ok {
				t.Errorf("缺少官方控件页 %s（应属于「%s」）", page, gr.cat)
			} else if got != gr.cat {
				t.Errorf("控件页 %s 分类 = %q，应属于「%s」", page, got, gr.cat)
			}
		}
	}
	for page, cat := range actual {
		if localPages[page] {
			if cat != sample.CatOther {
				t.Errorf("本地扩展页 %s 分类 = %q，应属于「其他」", page, cat)
			}
			continue
		}
		if !expected[page] {
			t.Errorf("存在官方页面集合之外的控件页 %s（分类 %q）", page, cat)
		}
	}
	if len(actual) != wantPageCount {
		t.Errorf("移动端控件页总数 = %d, want %d（名单见 TestOfficialComponentPages）", len(actual), wantPageCount)
	}
}

// TestMobileSampleViewsRender 冒烟守卫：390×844 手机视口下逐片段渲染，确认
// 每个 View 在 ant-mobile 亮色主题内都能构建并出帧（无 panic / 无空帧）。
// gallery-mobile/render_test.go 会进一步逐页输出截图供目检。
func TestMobileSampleViewsRender(t *testing.T) {
	for _, d := range mobileDemos() {
		for _, smp := range d.Samples {
			t.Run(d.Name+"/"+smp.Title, func(t *testing.T) {
				if smp.View == nil {
					t.Fatal("View 为 nil")
				}
				tt := ui.NewTester(func() {
					antmobile.Apply(antmobile.Light())
					smp.View()
				}, 390, 844)
				tt.Frame()
				if tt.Image() == nil {
					t.Fatal("未渲染出帧")
				}
			})
		}
	}
}

// newDemoTester 在 390×844 手机视口内构建单个示例并切到简体中文文案。
func newDemoTester(view func()) *ui.Tester {
	tt := ui.NewTester(func() {
		antmobile.Apply(antmobile.Light())
		view()
	}, 390, 844)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	return tt
}

// clickLabel 点击带指定文案 / 朗读名的控件，失败即终止当前子测试。
func clickLabel(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatalf("点击 %q 失败: %v", label, err)
	}
}

// settle 推进测试时钟，等待弹层 / 手势弹簧动画结束。
func settle(tt *ui.Tester) { tt.Advance(650 * time.Millisecond) }

// TestExtraDemoInteractions 验证新增的交互型示例确实可用：按钮 → 状态变化 /
// 弹层开关 / 键盘输入 / 下拉刷新 / 左滑操作 / 遮罩关闭。这不是组件单测（组件
// 自身由 ant-mobile 包测试覆盖），而是保证示例接线（信号、回调、关闭路径）
// 没有把用户困住或让演示失效。
func TestExtraDemoInteractions(t *testing.T) {
	t.Run("Grid 点选", func(t *testing.T) {
		tt := newDemoTester(GridButtons)
		clickLabel(t, tt, "格 2")
		if !tt.HasText("已选中：格 2") {
			t.Fatalf("点按格子未回显：%q", tt.Texts())
		}
	})

	t.Run("PageIndicator 翻页", func(t *testing.T) {
		tt := newDemoTester(PageIndicatorDemo)
		clickLabel(t, tt, "下一页")
		if !tt.HasText("第 2 / 5 页 · 热门") {
			t.Fatalf("下一页未回显：%q", tt.Texts())
		}
		clickLabel(t, tt, "上一页")
		if !tt.HasText("第 1 / 5 页 · 推荐") {
			t.Fatalf("上一页未回显：%q", tt.Texts())
		}
	})

	t.Run("Swiper 按钮翻页", func(t *testing.T) {
		tt := newDemoTester(SwiperDemo)
		clickLabel(t, tt, "下一页")
		if !tt.HasText("当前：限时活动") {
			t.Fatalf("下一页未回显：%q", tt.Texts())
		}
		clickLabel(t, tt, "下一页")
		if !tt.HasText("当前：新品上架") {
			t.Fatalf("再次下一页未回显：%q", tt.Texts())
		}
		clickLabel(t, tt, "上一页")
		if !tt.HasText("当前：限时活动") {
			t.Fatalf("上一页未回显：%q", tt.Texts())
		}
	})

	t.Run("NumberKeyboard 输入 / 退格 / 确认", func(t *testing.T) {
		tt := newDemoTester(NumberKeyboardDemo)
		clickLabel(t, tt, "7")
		clickLabel(t, tt, ".")
		clickLabel(t, tt, "5")
		if !tt.HasText("输入中：7.5") {
			t.Fatalf("按键未写入 VirtualInput：%q", tt.Texts())
		}
		clickLabel(t, tt, "确定")
		if !tt.HasText("已确认金额：7.5") {
			t.Fatalf("确认未回显：%q", tt.Texts())
		}
		clickLabel(t, tt, "删除")
		if !tt.HasText("输入中：7.") {
			t.Fatalf("退格未生效：%q", tt.Texts())
		}
	})

	t.Run("VirtualInput 唤起 / 提交 / 收起键盘", func(t *testing.T) {
		tt := newDemoTester(VirtualInputDemo)
		clickLabel(t, tt, "请输入取件码（6 位数字）")
		clickLabel(t, tt, "1")
		clickLabel(t, tt, "2")
		if !tt.HasText("输入中：12") {
			t.Fatalf("虚拟键盘输入未回显：%q", tt.Texts())
		}
		clickLabel(t, tt, "确定")
		if !tt.HasText("已提交取件码：12") {
			t.Fatalf("确认提交未回显：%q", tt.Texts())
		}
		if err := tt.Click("3"); err == nil {
			t.Error("确认后 NumberKeyboard 应已收起")
		}
	})

	t.Run("PullToRefresh 模拟刷新", func(t *testing.T) {
		tt := newDemoTester(PullToRefreshDemo)
		clickLabel(t, tt, "模拟刷新")
		if !tt.HasText("刷新中…") {
			t.Fatalf("刷新中状态未显示：%q", tt.Texts())
		}
		tt.Advance(1300 * time.Millisecond)
		if !tt.HasText("已完成刷新 1 次") {
			t.Fatalf("刷新完成后未回显：%q", tt.Texts())
		}
	})

	t.Run("ErrorBlock 状态切换与按钮回调", func(t *testing.T) {
		tt := newDemoTester(ErrorBlockStatuses)
		clickLabel(t, tt, "断网")
		if !tt.HasText("网络有点忙") {
			t.Fatalf("断网状态未显示：%q", tt.Texts())
		}
		clickLabel(t, tt, "重新加载")
		if !tt.HasText("已触发重试回调 1 次") {
			t.Fatalf("重试回调未计数：%q", tt.Texts())
		}
	})

	t.Run("SwipeAction 左滑删除", func(t *testing.T) {
		tt := newDemoTester(SwipeActionDemo)
		rect, ok := tt.Find("整理需求文档")
		if !ok {
			t.Fatalf("找不到待办首行：%q", tt.Texts())
		}
		y := rect.Y + rect.H/2
		tt.FingerDown(ui.Point{X: rect.X + rect.W - 12, Y: y})
		tt.FingerMove(ui.Point{X: rect.X + rect.W*0.65, Y: y})
		tt.FingerMove(ui.Point{X: rect.X + rect.W*0.3, Y: y})
		tt.FingerUp(ui.Point{X: rect.X + rect.W*0.3, Y: y})
		settle(tt)
		clickLabel(t, tt, "删除")
		if !tt.HasText("已删除：整理需求文档") {
			t.Fatalf("删除操作未回显：%q", tt.Texts())
		}
	})

	t.Run("Mask 按钮与遮罩点击关闭", func(t *testing.T) {
		tt := newDemoTester(MaskDemo)
		clickLabel(t, tt, "显示遮罩")
		if !tt.HasText("遮罩已显示") {
			t.Fatalf("遮罩未打开：%q", tt.Texts())
		}
		clickLabel(t, tt, "关闭遮罩")
		if tt.HasText("遮罩已显示") {
			t.Errorf("关闭按钮未关闭遮罩：%q", tt.Texts())
		}
		clickLabel(t, tt, "显示遮罩")
		if !tt.HasText("遮罩已显示") {
			t.Fatalf("遮罩第二次未打开：%q", tt.Texts())
		}
		tt.ClickAt(ui.Point{X: 20, Y: 120})
		if tt.HasText("遮罩已显示") {
			t.Errorf("点击遮罩空白处未关闭：%q", tt.Texts())
		}
	})

	t.Run("Modal 确认 / 取消 / 关闭图标", func(t *testing.T) {
		tt := newDemoTester(ModalDemo)
		clickLabel(t, tt, "打开模态框")
		settle(tt)
		if !tt.HasText("确认删除") || !tt.HasText("删除后无法恢复，确定要继续吗？") {
			t.Fatalf("模态框未打开：%q", tt.Texts())
		}
		clickLabel(t, tt, "取消")
		settle(tt)
		if !tt.HasText("操作结果：已取消") {
			t.Fatalf("取消未回显：%q", tt.Texts())
		}
		clickLabel(t, tt, "打开模态框")
		settle(tt)
		clickLabel(t, tt, "删除")
		settle(tt)
		if !tt.HasText("操作结果：已确认删除") {
			t.Fatalf("确认未回显：%q", tt.Texts())
		}
		clickLabel(t, tt, "打开模态框")
		settle(tt)
		clickLabel(t, tt, "关闭")
		settle(tt)
		if tt.HasText("确认删除") {
			t.Errorf("关闭图标未关闭模态框：%q", tt.Texts())
		}
	})

	t.Run("Dropdown 选择与遮罩关闭", func(t *testing.T) {
		tt := newDemoTester(DropdownDemo)
		clickLabel(t, tt, "筛选")
		settle(tt)
		if !tt.HasText("全部订单") || !tt.HasText("已取消") {
			t.Fatalf("下拉菜单未打开：%q", tt.Texts())
		}
		clickLabel(t, tt, "已完成")
		settle(tt)
		if !tt.HasText("当前筛选：已完成") {
			t.Fatalf("选择未回显：%q", tt.Texts())
		}
		if tt.HasText("全部订单") {
			t.Errorf("选择后下拉菜单应收起：%q", tt.Texts())
		}
		clickLabel(t, tt, "筛选")
		settle(tt)
		tt.ClickAt(ui.Point{X: 20, Y: 700})
		settle(tt)
		if tt.HasText("全部订单") {
			t.Errorf("点击遮罩未关闭下拉菜单：%q", tt.Texts())
		}
	})

	t.Run("Popup 关闭图标与遮罩关闭", func(t *testing.T) {
		tt := newDemoTester(PopupDemo)
		clickLabel(t, tt, "底部弹出")
		settle(tt)
		if !tt.HasText("弹出内容") {
			t.Fatalf("底部弹出未打开：%q", tt.Texts())
		}
		clickLabel(t, tt, "关闭")
		settle(tt)
		if tt.HasText("弹出内容") {
			t.Errorf("底部弹层关闭图标无效：%q", tt.Texts())
		}
		clickLabel(t, tt, "底部弹出")
		settle(tt)
		tt.ClickAt(ui.Point{X: 20, Y: 120})
		settle(tt)
		if tt.HasText("弹出内容") {
			t.Errorf("底部弹层点击遮罩无效：%q", tt.Texts())
		}
		clickLabel(t, tt, "居中弹出")
		settle(tt)
		if !tt.HasText("居中内容") {
			t.Fatalf("居中弹出未打开：%q", tt.Texts())
		}
		clickLabel(t, tt, "关闭")
		settle(tt)
		if tt.HasText("居中内容") {
			t.Errorf("居中弹层关闭图标无效：%q", tt.Texts())
		}
		clickLabel(t, tt, "居中弹出")
		settle(tt)
		tt.ClickAt(ui.Point{X: 20, Y: 120})
		settle(tt)
		if tt.HasText("居中内容") {
			t.Errorf("居中弹层点击遮罩无效：%q", tt.Texts())
		}
	})
}

// TestRepairedLegacyDemos 回归：原占位的 4 个旧示例改为导出函数后交互与
// 提取源码一致；SegmentedDemo 两个控件各自独立信号。
func TestRepairedLegacyDemos(t *testing.T) {
	t.Run("DialogDemo", func(t *testing.T) {
		tt := newDemoTester(DialogDemo)
		clickLabel(t, tt, "打开对话框")
		settle(tt)
		if !tt.HasText("确认提交当前内容吗？") {
			t.Fatalf("对话框未打开：%q", tt.Texts())
		}
		clickLabel(t, tt, "确定")
		settle(tt)
		if tt.HasText("确认提交当前内容吗？") {
			t.Errorf("确认后对话框未关闭：%q", tt.Texts())
		}
		if !tt.HasText("结果：已确认") {
			t.Errorf("确认结果未回显：%q", tt.Texts())
		}
		// 取消路径也要回显结果。
		clickLabel(t, tt, "打开对话框")
		settle(tt)
		clickLabel(t, tt, "取消")
		settle(tt)
		if !tt.HasText("结果：已取消") {
			t.Errorf("取消结果未回显：%q", tt.Texts())
		}
	})
	t.Run("ActionSheetDemo", func(t *testing.T) {
		tt := newDemoTester(ActionSheetDemo)
		clickLabel(t, tt, "打开动作面板")
		settle(tt)
		if !tt.HasText("请选择操作") || !tt.HasText("拍照") {
			t.Fatalf("动作面板未打开：%q", tt.Texts())
		}
		clickLabel(t, tt, "取消")
		settle(tt)
		if tt.HasText("请选择操作") {
			t.Errorf("取消后动作面板未关闭：%q", tt.Texts())
		}
	})
	t.Run("SegmentedDemo 常规与整组禁用", func(t *testing.T) {
		tt := newDemoTester(SegmentedDemo)
		clickLabel(t, tt, "周")
		if !tt.HasText("日") || !tt.HasText("月") || !tt.HasText("禁用甲") || !tt.HasText("禁用乙") {
			t.Fatalf("分段控件文案丢失：%q", tt.Texts())
		}
	})
}

// TestUpdatedDemoInteractions 验证本轮改进的示例接线：DatePicker 弹层草稿
// 取消/确认、FormFooterSubmit 校验与提交、CascadeDemo 多列 Picker 弹层。
func TestUpdatedDemoInteractions(t *testing.T) {
	t.Run("DatePicker 取消不改值、确认写回", func(t *testing.T) {
		tt := newDemoTester(DatePickerDemo)
		clickLabel(t, tt, "打开日期选择")
		settle(tt)
		if !tt.HasText("选择日期") {
			t.Fatalf("日期弹层未打开：%q", tt.Texts())
		}
		clickLabel(t, tt, "2027")
		clickLabel(t, tt, "取消")
		settle(tt)
		if tt.HasText("选择日期") {
			t.Error("取消后日期弹层应关闭")
		}
		if !tt.HasText("当前日期：2026-12-20") {
			t.Fatalf("取消不应改写日期：%q", tt.Texts())
		}
		clickLabel(t, tt, "打开日期选择")
		settle(tt)
		clickLabel(t, tt, "2027")
		clickLabel(t, tt, "确定")
		settle(tt)
		if !tt.HasText("当前日期：2027-12-20") {
			t.Fatalf("确认后日期未写回：%q", tt.Texts())
		}
	})

	t.Run("FormSubmit 校验与提交", func(t *testing.T) {
		tt := newDemoTester(FormSubmitDemo)
		clickLabel(t, tt, "提交")
		if !tt.HasText("请先填写姓名") {
			t.Fatalf("空表单提交应提示校验：%q", tt.Texts())
		}
		clickLabel(t, tt, "重置")
		if !tt.HasText("已重置") {
			t.Fatalf("重置结果未回显：%q", tt.Texts())
		}
		if err := tt.Focus("请输入姓名"); err != nil {
			t.Fatalf("聚焦姓名输入框失败: %v", err)
		}
		tt.Type("张三")
		tt.Frame()
		clickLabel(t, tt, "提交")
		if !tt.HasText("已提交：张三") {
			t.Fatalf("提交结果未回显：%q", tt.Texts())
		}
	})

	t.Run("Cascade 多列 Picker 弹层", func(t *testing.T) {
		tt := newDemoTester(CascadeDemo)
		clickLabel(t, tt, "多列 Picker")
		settle(tt)
		if !tt.HasText("选择时段") {
			t.Fatalf("多列 Picker 弹层未打开：%q", tt.Texts())
		}
		clickLabel(t, tt, "周二")
		clickLabel(t, tt, "下午")
		clickLabel(t, tt, "确定")
		settle(tt)
		if !tt.HasText("Picker 已选：周二 下午") {
			t.Fatalf("多列 Picker 结果未回显：%q", tt.Texts())
		}
		if tt.HasText("选择时段") {
			t.Error("确定后多列 Picker 弹层应关闭")
		}
		clickLabel(t, tt, "级联选择弹层")
		settle(tt)
		if !tt.HasText("选择地区") {
			t.Fatalf("级联弹层未打开：%q", tt.Texts())
		}
		clickLabel(t, tt, "取消")
		settle(tt)
		if tt.HasText("选择地区") {
			t.Error("取消后级联弹层应关闭")
		}
	})

	t.Run("PickerDemo 取消回滚、确认写回并关闭", func(t *testing.T) {
		tt := newDemoTester(PickerDemo)
		clickLabel(t, tt, "选择送达时段")
		settle(tt)
		if !tt.HasText("配送时间") || !tt.HasText("今天送达") {
			t.Fatalf("Picker 弹层未打开：%q", tt.Texts())
		}
		clickLabel(t, tt, "明天送达")
		clickLabel(t, tt, "取消")
		settle(tt)
		if tt.HasText("配送时间") {
			t.Error("取消后 Picker 弹层应关闭")
		}
		if !tt.HasText("当前选择：今天送达") {
			t.Fatalf("取消不应改写选择：%q", tt.Texts())
		}
		clickLabel(t, tt, "选择送达时段")
		settle(tt)
		clickLabel(t, tt, "后天送达")
		clickLabel(t, tt, "确定")
		settle(tt)
		if tt.HasText("配送时间") {
			t.Error("确定后 Picker 弹层应关闭")
		}
		if !tt.HasText("当前选择：后天送达") {
			t.Fatalf("确定后选择未写回：%q", tt.Texts())
		}
	})
}

// TestTabsFamilyDemos 验证 Tabs 家族的示例接线：TabsContent 内容切换、
// JumboTabsContent 方案详情、SideBar/Tabs 禁用项与内容联动。
func TestTabsFamilyDemos(t *testing.T) {
	t.Run("TabsDemo 内容面板与禁用项", func(t *testing.T) {
		tt := newDemoTester(TabsDemo)
		if !tt.HasText("订单 #1001") || !tt.HasText("订单 #1003") {
			t.Fatalf("全部页签内容缺失：%q", tt.Texts())
		}
		clickLabel(t, tt, "待付款")
		if !tt.HasText("订单 #1002") || tt.HasText("订单 #1001") {
			t.Fatalf("切到待付款后内容未替换：%q", tt.Texts())
		}
		_ = tt.Click("已完成") // 禁用页签：即使命中也不得切换
		tt.Frame()
		if !tt.HasText("订单 #1002") {
			t.Fatalf("点击禁用页签不应改变内容：%q", tt.Texts())
		}
		clickLabel(t, tt, "已取消")
		if !tt.HasText("订单 #0998") {
			t.Fatalf("切到已取消后内容未更新：%q", tt.Texts())
		}
	})

	t.Run("JumboTabsDemo 内容面板与禁用项", func(t *testing.T) {
		tt := newDemoTester(JumboTabsDemo)
		if !tt.HasText("当前方案：月付") {
			t.Fatalf("初始方案内容缺失：%q", tt.Texts())
		}
		clickLabel(t, tt, "季付")
		if !tt.HasText("当前方案：季付") {
			t.Fatalf("切到季付后内容未更新：%q", tt.Texts())
		}
		_ = tt.Click("年付") // 禁用项
		tt.Frame()
		if !tt.HasText("当前方案：季付") {
			t.Fatalf("点击禁用的年付不应改变方案：%q", tt.Texts())
		}
	})

	t.Run("SideTabsDemo SideBar 禁用项与内容联动", func(t *testing.T) {
		tt := newDemoTester(SideTabsDemo)
		if !tt.HasText("全部订单：订单 #1001、#1003") {
			t.Fatalf("初始页签内容缺失：%q", tt.Texts())
		}
		clickLabel(t, tt, "待付款")
		if !tt.HasText("待付款：订单 #1002") {
			t.Fatalf("切到待付款后内容未更新：%q", tt.Texts())
		}
		_ = tt.Click("下架") // 禁用侧栏项
		tt.Frame()
		if !tt.HasText("待付款：订单 #1002") {
			t.Fatalf("点击禁用侧栏项不应改变内容：%q", tt.Texts())
		}
	})
}
