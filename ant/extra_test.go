package ant_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func TestTreeSelectLeaf(t *testing.T) {
	selected := ui.NewSignal("")
	nodes := []ant.TreeNode{
		{Label: "src", Children: []ant.TreeNode{
			{Label: "main.go", Key: "main"},
			{Label: "go.mod"},
		}},
	}
	view := func() {
		ant.Apply(ant.Light())
		ant.Tree(nodes, ant.TreeOnSelect(func(key string) { selected.Set(key) }))
	}
	tt := ui.NewTester(view, 320, 200)
	tt.Frame()
	if !tt.HasText("src") {
		t.Fatal("树分支未渲染")
	}
	// 聚焦分支后用右方向键展开（点击行是选中语义，箭头才是展开）。
	if err := tt.Click("src"); err != nil {
		t.Fatalf("点击分支失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if !tt.HasText("main.go") {
		t.Fatal("展开后叶子未渲染")
	}
	if err := tt.Click("main.go"); err != nil {
		t.Fatalf("点击叶子失败: %v", err)
	}
	tt.Frame()
	if got := selected.Get(); got != "main" {
		t.Errorf("选中 = %q, want main", got)
	}
}

// TestTreeAllExpanded 受控展开：外部布尔值统一控制全部分支。
func TestTreeAllExpanded(t *testing.T) {
	allOpen := ui.NewSignal(true)
	nodes := []ant.TreeNode{
		{Label: "svc", Children: []ant.TreeNode{
			{Label: "gw", Children: []ant.TreeNode{{Label: "auth"}}},
			{Label: "cache"},
		}},
	}
	view := func() {
		ant.Apply(ant.Light())
		ant.Tree(nodes, ant.TreeAllExpanded(allOpen))
	}
	tt := ui.NewTester(view, 320, 240)
	tt.Frame()
	// 受控为真：深层叶子立即可见。
	if !tt.HasText("auth") {
		t.Fatal("受控展开为真时深层叶子未渲染")
	}
	allOpen.Set(false)
	tt.Frame()
	if tt.HasText("auth") {
		t.Error("受控展开为假时深层叶子仍可见")
	}
}

func TestTransferMoveItems(t *testing.T) {
	right := ui.NewSignalFunc([]string{"b"}, nil)
	items := []ant.TransferItem{
		{Key: "a", Label: "选项 A"},
		{Key: "b", Label: "选项 B"},
		{Key: "c", Label: "选项 C"},
	}
	var saved []string
	view := func() {
		ant.Apply(ant.Light())
		ant.Transfer(right, items, ant.OnChange(func() {
			saved = append([]string(nil), right.Peek()...)
		}))
	}
	tt := ui.NewTester(view, 560, 240)
	tt.Frame()
	if !tt.HasText("选项 B") {
		t.Fatal("右列未渲染")
	}
	// 左列点选「选项 A」，移到右列。
	if err := tt.Click("选项 A"); err != nil {
		t.Fatalf("点击左列行失败: %v", err)
	}
	tt.Frame()
	if err := tt.Click("移到右侧"); err != nil {
		t.Fatalf("点击移动按钮失败: %v", err)
	}
	tt.Frame()
	if len(saved) != 2 {
		t.Fatalf("右列 = %v, want [b a]（含 a）", saved)
	}
	hasA := false
	for _, k := range saved {
		if k == "a" {
			hasA = true
		}
	}
	if !hasA {
		t.Errorf("右列缺少 a：%v", saved)
	}
	// 调用方程序化重置 *right：下一帧应以此为准（此前只在首帧读取，重置被忽略）。
	right.Set(nil)
	tt.Frame()
	if err := tt.Click("选项 A"); err != nil {
		t.Fatalf("重置后点击左列行失败: %v", err)
	}
	tt.Frame()
	if err := tt.Click("移到右侧"); err != nil {
		t.Fatalf("点击移动按钮失败: %v", err)
	}
	tt.Frame()
	if len(saved) != 1 || saved[0] != "a" {
		t.Errorf("重置后再移入 a：右列 = %v, want [a]", saved)
	}
}

func TestCarouselSwitchPage(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		pages := []func(){
			func() { ant.Title("第一页", ant.H3) },
			func() { ant.Title("第二页", ant.H3) },
		}
		ant.Carousel(pages)
	}
	tt := ui.NewTester(view, 360, 200)
	tt.Frame()
	if !tt.HasText("第一页") {
		t.Fatal("首页未渲染")
	}
	// 指示点覆盖在页面底部（不再另占一行），用其读屏名定位点击，
	// 避免依赖旧版“页面下方另起一行”的固定坐标。
	if err := tt.Click("第 2 页"); err != nil {
		t.Fatalf("点击第二页指示点失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("第二页") {
		t.Error("点击指示点未切换到第二页")
	}
}

func TestQRCodeRender(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		col := ui.Column().Style(s.Gap(8))
		col.Children(func() {
			ant.QRCode("https://example.com/mygo-antdesign")
			ant.QRCode("")
		})
	}
	tt := ui.NewTester(view, 320, 320)
	tt.Frame()
	if tt.FrameRequested() {
		t.Error("二维码持续请求帧")
	}
	if !tt.HasText("无内容") {
		t.Error("空内容占位未渲染")
	}
}

func TestUploadRender(t *testing.T) {
	var listed []string
	files := ui.NewSignalFunc([]ant.UploadFile(nil), nil)
	view := func() {
		ant.Apply(ant.Light())
		ant.Upload(files, ant.UploadMultiple(),
			ant.UploadOnChange(func(files []ant.UploadFile) {
				listed = nil
				for _, f := range files {
					listed = append(listed, f.Name)
				}
			}))
	}
	tt := ui.NewTester(view, 400, 240)
	tt.Frame()
	if tt.FrameRequested() {
		t.Error("上传控件持续请求帧")
	}
	if !tt.HasText("点击选择或拖拽文件到此处") {
		t.Error("拖放区提示未渲染")
	}
	// 无窗口环境不触发系统对话框点击；列表由拖放/对话框路径驱动，
	// 这里只验证渲染与状态稳定。
	_ = listed
}

func TestExtraFollowsThemeAndDensity(t *testing.T) {
	for _, tk := range []*ant.AntToken{
		ant.Light(),
		ant.Dark(),
		ant.Light(ant.WithDensity(ant.Compact)),
		ant.Dark(ant.WithDensity(ant.Compact), ant.WithPrimary(s.Hex("#7c3aed"))),
	} {
		token := tk
		right := ui.NewSignalFunc([]string{}, nil)
		files := ui.NewSignalFunc([]ant.UploadFile{}, nil)
		view := func() {
			ant.Apply(token)
			col := ui.Column().Style(s.Gap(8))
			col.Children(func() {
				ant.Tree([]ant.TreeNode{{Label: "根", Children: []ant.TreeNode{{Label: "叶"}}}})
				ant.Carousel([]func(){func() { ant.Title("页", ant.H4) }})
				ant.QRCode("hello")
				ant.Upload(files)
				ant.Transfer(right, []ant.TransferItem{{Key: "a", Label: "A"}})
			})
		}
		tt := ui.NewTester(view, 560, 620)
		tt.Frame()
		if tt.FrameRequested() {
			t.Errorf("密度 %v 下缺口控件持续请求帧", token.Density)
		}
	}
}

func TestCascaderChoose(t *testing.T) {
	path := ui.NewSignalFunc([]string{}, nil)
	nodes := []ant.CascaderNode{
		{Label: "浙江", Children: []ant.CascaderNode{{Label: "杭州"}, {Label: "宁波"}}},
		{Label: "广东", Children: []ant.CascaderNode{{Label: "广州"}}},
	}
	view := func() {
		ant.Apply(ant.Light())
		ant.Cascader(path, nodes,
			ant.Placeholder("请选择地区"),
			ant.OnChange(func() { t.Logf("选中: %v", path.Get()) }),
		)
	}
	tt := ui.NewTester(view, 400, 240)
	tt.Frame()
	if !tt.HasText("请选择地区") {
		t.Fatal("触发器占位文字未渲染")
	}
	// 打开浮层 → 点第一级 → 点第二级叶子。
	if err := tt.Click("请选择地区"); err != nil {
		t.Fatalf("点击触发器失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("浙江") {
		t.Fatal("浮层第一级未出现")
	}
	if err := tt.Click("浙江"); err != nil {
		t.Fatalf("点击第一级失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("宁波") {
		t.Fatal("浮层第二级未出现")
	}
	if err := tt.Click("杭州"); err != nil {
		t.Fatalf("点击叶子失败: %v", err)
	}
	tt.Frame()
	if got := path.Get(); len(got) != 2 || got[0] != "浙江" || got[1] != "杭州" {
		t.Errorf("path = %v, want [浙江 杭州]", got)
	}
	if !tt.HasText("浙江 / 杭州") {
		t.Error("触发器未显示选中路径")
	}
}

func TestCascaderDisabled(t *testing.T) {
	path := ui.NewSignalFunc([]string{}, nil)
	nodes := []ant.CascaderNode{{Label: "浙江"}}
	view := func() {
		ant.Apply(ant.Light())
		ant.Cascader(path, nodes, ant.Disabled(true))
	}
	tt := ui.NewTester(view, 400, 200)
	tt.Frame()
	if err := tt.Click("请选择"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	tt.Frame()
	if tt.HasText("浙江") {
		t.Error("禁用后浮层仍然打开")
	}
}

func TestTreeSelectChoose(t *testing.T) {
	selected := ui.NewSignal("")
	nodes := []ant.TreeNode{
		{Label: "北京", Key: "bj"},
		{Label: "研发部", Key: "rd", Children: []ant.TreeNode{
			{Label: "前端组", Key: "fe"},
		}},
	}
	view := func() {
		ant.Apply(ant.Light())
		ant.TreeSelect(selected, nodes, ant.Placeholder("选择部门"))
	}
	tt := ui.NewTester(view, 400, 240)
	tt.Frame()
	if err := tt.Click("选择部门"); err != nil {
		t.Fatalf("点击触发器失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("北京") {
		t.Fatal("浮层树未出现")
	}
	// 顶层叶子直接选中。
	if err := tt.Click("北京"); err != nil {
		t.Fatalf("点击节点失败: %v", err)
	}
	tt.Frame()
	if got := selected.Get(); got != "bj" {
		t.Errorf("selected = %q, want bj", got)
	}
	if !tt.HasText("北京") {
		t.Error("触发器未显示选中节点")
	}
}

// TestTreeSelectParentSelectableAndSwitcherExpands 对齐 antd TreeSelect 的默认
// 行为（SEL-21，有意语义变更）：点击分支标题行 = 选中父分支并收起浮层（父分支
// 默认可选）；点击节点前的展开箭头（switcher）只展开 / 折叠、不选中、不收起，
// 展开后仍可继续点叶子。旧实现只有叶子可选、点分支只能展开，已废弃。
func TestTreeSelectParentSelectableAndSwitcherExpands(t *testing.T) {
	selected := ui.NewSignal("")
	nodes := []ant.TreeNode{
		{Label: "研发部", Key: "rd", Children: []ant.TreeNode{
			{Label: "前端组", Key: "fe"},
			{Label: "后端组", Key: "be"},
		}},
	}
	view := func() {
		ant.Apply(ant.Light())
		ant.TreeSelect(selected, nodes, ant.Placeholder("选择部门"))
	}
	tt := ui.NewTester(view, 400, 240)
	tt.Frame()
	if err := tt.Click("选择部门"); err != nil {
		t.Fatalf("点击触发器失败: %v", err)
	}
	tt.Frame()
	if err := tt.Click("研发部"); err != nil {
		t.Fatalf("点击分支失败: %v", err)
	}
	tt.Frame()
	if got := selected.Get(); got != "rd" {
		t.Fatalf("点击分支标题应选中父分支：selected = %q, want rd", got)
	}
	if tt.HasText("前端组") {
		t.Fatal("选中父分支后浮层应收起（前端组不应还可见）")
	}

	// 重开浮层：点分支前的 switcher 箭头只展开，不改选中、不收起浮层。
	trig, ok := tt.AccessByRole(ui.RolePopUpButton, "")
	if !ok {
		t.Fatal("重开时未找到 TreeSelect 触发器")
	}
	tt.ClickAt(trig.Bounds.Center())
	tt.Frame()
	row, ok := tt.AccessByRole(ui.RoleTreeItem, "研发部")
	if !ok {
		t.Fatal("重开后未找到分支行「研发部」")
	}
	// switcher 是行左端 24px 的命中区（x+12 为其中心）。
	tt.ClickAt(ui.Point{X: row.Bounds.X + 12, Y: row.Bounds.Y + row.Bounds.H/2})
	tt.Frame()
	if !tt.HasText("前端组") {
		t.Fatal("点击 switcher 箭头后应展开子节点")
	}
	if got := selected.Get(); got != "rd" {
		t.Fatalf("点击 switcher 箭头不应改选中：selected = %q, want rd", got)
	}

	// 展开后点叶子：选中叶子并收起。
	if err := tt.Click("前端组"); err != nil {
		t.Fatalf("点击子节点失败: %v", err)
	}
	tt.Frame()
	if got := selected.Get(); got != "fe" {
		t.Errorf("selected = %q, want fe", got)
	}
	if tt.HasText("后端组") {
		t.Error("选中叶子后浮层应收起（后端组不应还可见）")
	}
}

func TestCascaderTreeSelectThemes(t *testing.T) {
	for _, tk := range []*ant.AntToken{
		ant.Light(),
		ant.Dark(),
		ant.Light(ant.WithDensity(ant.Compact)),
		ant.Dark(ant.WithDensity(ant.Compact)),
	} {
		token := tk
		path := ui.NewSignalFunc([]string{}, nil)
		selected := ui.NewSignal("")
		nodes := []ant.CascaderNode{
			{Label: "浙江", Children: []ant.CascaderNode{{Label: "杭州"}}},
		}
		tree := []ant.TreeNode{{Label: "北京", Key: "bj"}}
		view := func() {
			ant.Apply(token)
			ant.Cascader(path, nodes)
			ant.TreeSelect(selected, tree, ant.Placeholder("选择节点"))
		}
		tt := ui.NewTester(view, 640, 160)
		tt.Frame()
		if tt.FrameRequested() {
			t.Errorf("密度 %v 下持续请求帧", token.Density)
		}
		// 打开浮层并选中，验证交互在 4 主题下都正常。
		if err := tt.Click("请选择"); err != nil {
			t.Fatalf("密度 %v: 点击 Cascader 失败: %v", token.Density, err)
		}
		tt.Frame()
		if err := tt.Click("浙江"); err != nil {
			t.Fatalf("密度 %v: 点击选项失败: %v", token.Density, err)
		}
		tt.Frame()
		if err := tt.Click("杭州"); err != nil {
			t.Fatalf("密度 %v: 点击叶子失败: %v", token.Density, err)
		}
		tt.Frame()
		if got := path.Get(); len(got) != 2 {
			t.Errorf("密度 %v: path = %v", token.Density, got)
		}
		if err := tt.Click("选择节点"); err != nil {
			t.Fatalf("密度 %v: 点击 TreeSelect 失败: %v", token.Density, err)
		}
		tt.Frame()
		if err := tt.Click("北京"); err != nil {
			t.Fatalf("密度 %v: 点击树节点失败: %v", token.Density, err)
		}
		tt.Frame()
		if got := selected.Get(); got != "bj" {
			t.Errorf("密度 %v: selected = %q", token.Density, got)
		}
	}
}
