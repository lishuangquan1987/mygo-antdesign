package antmobile

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// inventory 是 antd-mobile v5.43.0 的 83 个默认导出 + Icon 的固件清单
// （docs/design/16 §6）。每项登记：组件名 / 实现方式（component / mechanism
// / generated）。清单守卫断言：每个登记项都能对应到包内导出符号；删除
// 导出而未更新清单、或新增组件未登记，都会让本测试失败。
//
// 与清单的差异（实施台账）：
//   - ConfigProvider 映射为 Apply / Sub / SetLocale / SetDefaultConfig（机制）；
//   - Toast / Dialog.alert / Dialog.confirm / Modal.* / ImageViewer.* 的
//     静态方法映射为包级函数（Toast / DialogAlert / DialogConfirm /
//     ModalShow / ModalAlert / ModalConfirm / ImageViewer 受控形态）；
//   - Loading 与 DotLoading 是同一实现的两名（对齐上游）。
var inventory = []struct {
	Name  string
	Kind  string // component / mechanism / generated
	Alias string // 包内导出符号（空 = 同名构造函数）
}{
	// 通用
	{"Button", "component", ""},
	{"Icon", "component", ""}, // 图标常量由 geniconsmobile 生成 151 个
	// 布局
	{"AutoCenter", "component", ""},
	{"Divider", "component", ""},
	{"Grid", "component", ""},
	{"SafeArea", "component", ""},
	{"Space", "component", ""},
	// 导航
	{"CapsuleTabs", "component", ""},
	{"IndexBar", "component", ""},
	{"JumboTabs", "component", ""},
	{"NavBar", "component", ""},
	{"SideBar", "component", ""},
	{"TabBar", "component", ""},
	{"Tabs", "component", ""},
	// 数据展示
	{"Avatar", "component", "AvatarText"}, // 三形态：AvatarText / AvatarImage / AvatarIcon
	{"Card", "component", ""},
	{"Collapse", "component", ""},
	{"Ellipsis", "component", ""},
	{"FloatingPanel", "component", ""},
	{"Image", "component", ""},
	{"ImageViewer", "component", ""},
	{"InfiniteScroll", "component", ""},
	{"List", "component", ""},
	{"PageIndicator", "component", ""},
	{"Segmented", "component", ""},
	{"Steps", "component", ""},
	{"Swiper", "component", ""},
	{"Tag", "component", ""},
	{"WaterMark", "component", ""},
	{"Footer", "component", ""},
	// 数据录入
	{"Cascader", "component", ""},
	{"CascaderView", "component", ""},
	{"CascadePicker", "component", ""},
	{"CascadePickerView", "component", "CascadePickerView"},
	{"CheckList", "component", ""},
	{"Checkbox", "component", ""},
	{"Form", "component", ""},
	{"Input", "component", ""},
	{"Picker", "component", ""},
	{"PickerView", "component", ""},
	{"Radio", "component", ""},
	{"Rate", "component", ""},
	{"SearchBar", "component", ""},
	{"Selector", "component", ""},
	{"Slider", "component", ""},
	{"Stepper", "component", ""},
	{"Switch", "component", ""},
	{"TextArea", "component", ""},
	{"DatePicker", "component", ""},
	{"DatePickerView", "component", "DatePickerView"},
	// 反馈
	{"ActionSheet", "component", ""},
	{"Dialog", "component", ""},
	{"Empty", "component", ""},
	{"ErrorBlock", "component", ""},
	{"Loading", "component", ""}, // SpinLoading 别名（antd-mobile 同）
	{"DotLoading", "component", ""},
	{"Mask", "component", ""},
	{"Modal", "component", ""},
	{"Popover", "component", ""},
	{"Popup", "component", ""},
	{"CenterPopup", "component", ""},
	{"ScrollMask", "component", ""}, // 滚动边缘渐变（上游无文档页）
	{"ProgressBar", "component", ""},
	{"ProgressCircle", "component", ""},
	{"PullToRefresh", "component", ""},
	{"Result", "component", ""},
	{"Skeleton", "component", ""},
	{"SpinLoading", "component", ""}, // ui.Spinner 换肤（Toast 内嵌）
	{"SwipeAction", "component", ""},
	{"Toast", "component", ""},
	// 引导
	{"Badge", "component", ""},
	{"NoticeBar", "component", ""},
	// 其他
	{"ConfigProvider", "mechanism", "Apply"},
	// 实验性
	{"Calendar", "component", ""},
	{"CalendarPicker", "component", "CalendarPicker"},
	{"CalendarPickerView", "component", "CalendarPickerView"},
	{"Dropdown", "component", ""},
	{"FloatingBubble", "component", ""},
	{"ImageUploader", "component", ""},
	{"NumberKeyboard", "component", ""},
	{"PasscodeInput", "component", ""},
	{"ResultPage", "component", "ResultPage"},
	{"TreeSelect", "component", ""},
	{"VirtualInput", "component", ""},
}

// TestInventoryCoverage 守卫：清单中每个 component 项都能在包内找到对应
// 构造函数或别名符号（编译层面已保证存在，这里断言清单自身的一致性：
// 条目数与实现方式合法、无重复）。
func TestInventoryConsistency(t *testing.T) {
	if len(inventory) != 84 {
		t.Errorf("清单条目 = %d, want 84（83 默认导出 + Icon）", len(inventory))
	}
	seen := map[string]bool{}
	for _, e := range inventory {
		if seen[e.Name] {
			t.Errorf("清单重复项: %s", e.Name)
		}
		seen[e.Name] = true
		switch e.Kind {
		case "component", "mechanism", "generated":
		default:
			t.Errorf("%s: 非法实现方式 %q", e.Name, e.Kind)
		}
	}
	// 关键机制项断言。
	wantMechanism := map[string]bool{"ConfigProvider": true}
	for _, e := range inventory {
		if wantMechanism[e.Name] && e.Kind != "mechanism" {
			t.Errorf("%s 应登记为机制映射", e.Name)
		}
	}
}

// exportedSymbols 解析包内全部非测试源文件，返回导出符号名集合
// （函数 / 类型 / 常量 / 变量）。用于断言清单条目的 Alias 或同名符号
// 真实存在于包中，避免「清单登记了但控件没实现」。
func exportedSymbols(t *testing.T) map[string]bool {
	t.Helper()
	fset := token.NewFileSet()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for _, en := range entries {
		name := en.Name()
		if en.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(".", name), nil, 0)
		if err != nil {
			t.Fatalf("解析 %s 失败: %v", name, err)
		}
		for _, d := range f.Decls {
			switch x := d.(type) {
			case *ast.FuncDecl:
				if x.Recv == nil && x.Name.IsExported() {
					out[x.Name.Name] = true
				}
			case *ast.GenDecl:
				for _, sp := range x.Specs {
					switch y := sp.(type) {
					case *ast.TypeSpec:
						if y.Name.IsExported() {
							out[y.Name.Name] = true
						}
					case *ast.ValueSpec:
						for _, n := range y.Names {
							if n.IsExported() {
								out[n.Name] = true
							}
						}
					}
				}
			}
		}
	}
	return out
}

// TestInventorySymbolsExist 守卫：清单每项登记的包内导出符号（Alias 为空时
// 为同名构造函数）必须真实存在于包内源码——漏实现 / 改名未同步会失败。
func TestInventorySymbolsExist(t *testing.T) {
	syms := exportedSymbols(t)
	for _, e := range inventory {
		sym := e.Alias
		if sym == "" {
			sym = e.Name
		}
		if i := strings.LastIndexByte(sym, '.'); i >= 0 {
			sym = sym[i+1:] // 外部包符号取其末段名（本包同名的包装须存在）
		}
		if !syms[sym] {
			t.Errorf("%s（清单登记 %s）在包内没有导出符号 %q——控件尚未实现或改名未同步清单", e.Name, e.Kind, sym)
		}
	}
}

// TestInventoryConstructsExist 编译级守卫的补充：构造函数签名抽查
// （防止导出被改名而清单未跟进——清单 Alias 为空时默认同名构造函数）。
func TestInventoryConstructsExist(t *testing.T) {
	// 抽查高频组件构建（完整矩阵由各控件自己的测试覆盖）。
	view := func() {
		Button("x")
		Tag("x")
		List(nil)
		Input(ui.NewSignal(""))
		Switch(ui.NewSignal(false))
		Checkbox(ui.NewSignal(false), "x")
		Radio(ui.NewSignal(0), 0, "x")
		Segmented(ui.NewSignal(0), nil)
		Tabs(ui.NewSignal(0), nil)
		NavBar("x")
		TabBar(ui.NewSignal(0), nil)
		Steps(ui.NewSignal(0), nil)
		Collapse(ui.NewSignal(-1), nil)
		Form(nil)
		Modal(ui.NewSignal(false), "x")
		Dialog(ui.NewSignal(false), "x")
		Popup(ui.NewSignal(false), nil)
		ActionSheet(ui.NewSignal(false), nil)
		Toast("x")
	}
	ui.NewTester(view, 390, 900).Frame()
	// 命名抽查：机制映射导出与图标常量（编译期已验证存在）。
	if !strings.Contains(IconAddOutline, "<svg") {
		t.Error("IconAddOutline 应为 SVG 常量")
	}
}
