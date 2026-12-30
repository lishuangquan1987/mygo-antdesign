package ant_test

import (
	"bytes"
	"fmt"
	"reflect"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// DescriptionItem.ValueContent 自定义值节点回归：默认/nil/零值返回与旧
// ui.Text(Value) 路径逐字节一致（四种布局互相对照），有效节点替换值文本且不
// 强制样式/读屏/焦点，覆盖列布局、部分行、长文本、RTL、主题/密度、组合、
// Dynamic/Resize 重建与 Button 命中隔离。
const (
	vcHashHorizontalLight         = "533ba0d1afb47ffaa71e0940f149d0c7a1eaea3d2c31e533805fe6f71c37fbba"
	vcHashHorizontalDark          = "4eb36abecfd9ceac2cb3b806019294951e5c9ec831d5c2cbf6ffb21f36ca767e"
	vcHashBorderedHorizontalLight = "a2a2229016a7f968b817f8e4e73e19aa1a1d608870a79117ccc1edfbc7c17d35"
	vcHashBorderedHorizontalDark  = "d11f0708806674638c1d8cd5df4dcc6f181a1a4fb70aaa257b5cedfbec8af446"
	vcHashVerticalLight           = "5bea02ae2b49022256507cbe2dce8c5a9c27af078326eb98fbee4b6c93fe8b07"
	vcHashVerticalDark            = "0851f295409ded5f8245d1d79fc5bf6c0fb4c065c0a6d9b1bdcda8e23e0b0087"
	vcHashBorderedVerticalLight   = "447aecd37e3e337d167020eb2241833c9498f560a093c14f4d741e43a7076784"
	vcHashBorderedVerticalDark    = "b163498579727aa38a1b2264fdf273521a2d4584070ca7906b61cf2d21314bcd"
)

type vcLayout struct {
	name     string
	bordered bool
	vertical bool
}

func vcLayouts() []vcLayout {
	return []vcLayout{
		{name: "horizontal"},
		{name: "bordered-horizontal", bordered: true},
		{name: "vertical", vertical: true},
		{name: "bordered-vertical", bordered: true, vertical: true},
	}
}

func (l vcLayout) options(cols int) []ant.DescriptionsOption {
	opts := []ant.DescriptionsOption{ant.DescriptionsColumns(cols)}
	if l.bordered {
		opts = append(opts, ant.DescriptionsBordered())
	}
	if l.vertical {
		opts = append(opts, ant.DescriptionsVertical())
	}
	return opts
}

func (l vcLayout) titled(cols int) []ant.DescriptionsOption {
	return append(l.options(cols), ant.DescriptionsTitle("账号信息"))
}

func vcLegacyHash(layout string, dark bool) string {
	switch layout {
	case "horizontal":
		if dark {
			return vcHashHorizontalDark
		}
		return vcHashHorizontalLight
	case "bordered-horizontal":
		if dark {
			return vcHashBorderedHorizontalDark
		}
		return vcHashBorderedHorizontalLight
	case "vertical":
		if dark {
			return vcHashVerticalDark
		}
		return vcHashVerticalLight
	case "bordered-vertical":
		if dark {
			return vcHashBorderedVerticalDark
		}
		return vcHashBorderedVerticalLight
	}
	return ""
}

// vcAccentText 返回用当前主题 Accent 着色的自定义值节点；双主题重建时颜色应
// 跟随新主题（闭包每次构建重新调用）。
func vcAccentText(text string) func() ui.Element {
	return func() ui.Element {
		t := ui.Current().Theme()
		return ui.Text(text).Style(s.TextColor(t.Accent), s.FontSize(t.FontSize))
	}
}

// vcRectHasColor 在 r 内寻找接近 want 的像素（文字抗锯齿允许 tol 容差）。
func vcRectHasColor(tt *ui.Tester, r ui.Rect, want s.Color, tol int) bool {
	img := tt.Image()
	b := img.Bounds()
	x0, y0 := int(r.X), int(r.Y)
	x1, y1 := int(r.X+r.W+0.999), int(r.Y+r.H+0.999)
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c := img.RGBAAt(x, y)
			if dlNearColor([4]uint8{c.R, c.G, c.B, c.A}, want, tol) {
				return true
			}
		}
	}
	return false
}

func vcAccessNames(tt *ui.Tester) []string {
	all := tt.AccessAll()
	out := make([]string, 0, len(all))
	for _, a := range all {
		out = append(out, a.Name)
	}
	return out
}

func vcContains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

func vcAccessStats(tt *ui.Tester) (buttons, focusables int) {
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton {
			buttons++
		}
		if a.Focusable {
			focusables++
		}
	}
	return buttons, focusables
}

// vcAccessSemantic 把节点分配 ID 归一成 AccessAll 中的 1 起位置，并把
// ParentID 映射成父节点位置（0=根，缺失父节点用 max 标记），保留父子结构
// 断言。beta.16 起 AccessInfo 暴露 ID/ParentID，而零值回落会先建临时节点
// 再丢弃，后续节点编号因此出现空号；规范化后只比较真实的名称、角色、状态、
// 边界、描述与树结构。
func vcAccessSemantic(all []ui.AccessInfo) []ui.AccessInfo {
	out := append([]ui.AccessInfo(nil), all...)
	pos := make(map[uint64]uint64, len(all))
	for i := range all {
		if all[i].ID != 0 {
			pos[all[i].ID] = uint64(i + 1)
		}
	}
	for i := range out {
		parent := all[i].ParentID
		out[i].ID = uint64(i + 1)
		if parent == 0 {
			out[i].ParentID = 0
		} else if p, ok := pos[parent]; ok {
			out[i].ParentID = p
		} else {
			out[i].ParentID = ^uint64(0)
		}
	}
	return out
}

// TestDescriptionsValueContentLegacyFallbackHashes 锁定旧 hash：四种布局在亮/
// 暗主题下不传 ValueContent、显式 nil、闭包返回零值 Element、以及闭包先创建临时
// 节点再返回零值，整图均与改动前基线逐字节一致，Texts / AccessAll 也保持旧树。
func TestDescriptionsValueContentLegacyFallbackHashes(t *testing.T) {
	items := dlLegacyItems()[:3]
	for _, lc := range vcLayouts() {
		for _, dark := range []bool{false, true} {
			themeName := "light"
			if dark {
				themeName = "dark"
			}
			t.Run(lc.name+"/"+themeName, func(t *testing.T) {
				token := ant.Light()
				if dark {
					token = ant.Dark()
				}
				want := vcLegacyHash(lc.name, dark)
				ttBase, imgBase := dlShot(t, token, 560, 300, func() {
					ant.Descriptions(items, lc.titled(2)...)
				})
				defer ttBase.Close()
				if got := dlHash(imgBase); got != want {
					t.Errorf("%s %s 默认整图 hash=%s，期望改动前基线 %s", lc.name, themeName, got, want)
				}

				itemsNil := append([]ant.DescriptionItem(nil), items...)
				for i := range itemsNil {
					itemsNil[i].ValueContent = nil
				}
				ttNil, imgNil := dlShot(t, token, 560, 300, func() {
					ant.Descriptions(itemsNil, lc.titled(2)...)
				})
				defer ttNil.Close()
				if !bytes.Equal(imgBase, imgNil) {
					t.Errorf("%s %s 显式 nil 与默认整图不一致", lc.name, themeName)
				}
				if !reflect.DeepEqual(ttBase.Texts(), ttNil.Texts()) {
					t.Errorf("%s %s 显式 nil 改变 Texts", lc.name, themeName)
				}
				if !reflect.DeepEqual(vcAccessSemantic(ttBase.AccessAll()), vcAccessSemantic(ttNil.AccessAll())) {
					t.Errorf("%s %s 显式 nil 改变 AccessAll", lc.name, themeName)
				}

				itemsZero := append([]ant.DescriptionItem(nil), items...)
				for i := range itemsZero {
					itemsZero[i].ValueContent = func() ui.Element { return ui.Element{} }
				}
				ttZero, imgZero := dlShot(t, token, 560, 300, func() {
					ant.Descriptions(itemsZero, lc.titled(2)...)
				})
				defer ttZero.Close()
				if !bytes.Equal(imgBase, imgZero) {
					t.Errorf("%s %s 返回零值 Element 未逐字节回落旧 Value 路径", lc.name, themeName)
				}
				if !reflect.DeepEqual(ttBase.Texts(), ttZero.Texts()) {
					t.Errorf("%s %s 零值回落改变 Texts", lc.name, themeName)
				}
				if !reflect.DeepEqual(vcAccessSemantic(ttBase.AccessAll()), vcAccessSemantic(ttZero.AccessAll())) {
					t.Errorf("%s %s 零值回落改变 AccessAll", lc.name, themeName)
				}

				itemsStray := append([]ant.DescriptionItem(nil), items...)
				for i := range itemsStray {
					itemsStray[i].ValueContent = func() ui.Element {
						ui.Text("临时节点不应显示")
						return ui.Element{}
					}
				}
				ttStray, imgStray := dlShot(t, token, 560, 300, func() {
					ant.Descriptions(itemsStray, lc.titled(2)...)
				})
				defer ttStray.Close()
				if !bytes.Equal(imgBase, imgStray) {
					t.Errorf("%s %s 零值返回前构建的节点未随临时槽移除（整图变化）", lc.name, themeName)
				}
				if ttStray.HasText("临时节点不应显示") {
					t.Errorf("%s %s 零值返回前构建的节点仍显示", lc.name, themeName)
				}
				if !reflect.DeepEqual(ttBase.Texts(), ttStray.Texts()) {
					t.Errorf("%s %s 零值返回前临时节点改变了 Texts", lc.name, themeName)
				}
				if _, ok := ttStray.AccessNamed(items[0].Value); !ok {
					t.Errorf("%s %s 回退旧值 %q 不可访问", lc.name, themeName, items[0].Value)
				}
			})
		}
	}
}

// TestDescriptionsValueContentPlainTextMatchesLegacyPixels 验证有效自定义节点
// 替换 Value 文本：返回普通 ui.Text(旧值) 时四种布局的整图与旧 Value 文本逐字节
// 相同（列宽/标签/冒号/边框/标题/行距全不变），旧 Value 不再绘制与朗读。
func TestDescriptionsValueContentPlainTextMatchesLegacyPixels(t *testing.T) {
	baseItems := dlLegacyItems()[:3]
	oldVals := []string{"旧值甲", "旧值乙", "旧值丙"}
	for _, lc := range vcLayouts() {
		t.Run(lc.name, func(t *testing.T) {
			baseTT, baseImg := dlShot(t, ant.Light(), 560, 300, func() {
				ant.Descriptions(baseItems, lc.titled(2)...)
			})
			defer baseTT.Close()
			customItems := make([]ant.DescriptionItem, len(baseItems))
			for i, it := range baseItems {
				text := it.Value
				it.ValueContent = func() ui.Element { return ui.Text(text) }
				it.Value = oldVals[i]
				customItems[i] = it
			}
			tt, img := dlShot(t, ant.Light(), 560, 300, func() {
				ant.Descriptions(customItems, lc.titled(2)...)
			})
			defer tt.Close()
			if !bytes.Equal(baseImg, img) {
				t.Errorf("%s 普通 Text 自定义值整图与旧 Value 文本不同（布局/样式被改变）", lc.name)
			}
			for _, old := range oldVals {
				if tt.HasText(old) {
					t.Errorf("%s 有效自定义节点下仍显示旧 Value %q", lc.name, old)
				}
			}
			for _, it := range baseItems {
				if !tt.HasExactText(it.Value) {
					t.Errorf("%s 旧值文本 %q 未由自定义节点显示", lc.name, it.Value)
				}
			}
			if !reflect.DeepEqual(baseTT.Texts(), tt.Texts()) {
				t.Errorf("%s Texts 与旧路径不同: base=%v custom=%v", lc.name, baseTT.Texts(), tt.Texts())
			}
		})
	}
}

// TestDescriptionsValueContentColoredTextReplacesValue 覆盖四种布局中彩色自定义
// 文本替换：旧 Value 不绘制/不可访问，调用方颜色不被覆盖，Label/Title/冒号/
// bordered 网格与标签底色保持不变，未提供节点的条目仍回退 Value 文本。
func TestDescriptionsValueContentColoredTextReplacesValue(t *testing.T) {
	for _, lc := range vcLayouts() {
		t.Run(lc.name, func(t *testing.T) {
			baseItems := []ant.DescriptionItem{
				{Label: "用户名", Value: "张三"},
				{Label: "手机号", Value: "13800000000"},
				{Label: "状态", Value: "已启用"},
			}
			customItems := []ant.DescriptionItem{
				{Label: "用户名", Value: "旧值甲", ValueContent: vcAccentText("自定义甲")},
				{Label: "手机号", Value: "旧值乙", ValueContent: vcAccentText("自定义乙")},
				{Label: "状态", Value: "已启用"},
			}
			var th *ui.Theme
			tt, _ := dlShot(t, ant.Light(), 560, 320, func() {
				th = ui.Current().Theme()
				ant.Descriptions(customItems, lc.titled(2)...)
			})
			defer tt.Close()
			baseTT, _ := dlShot(t, ant.Light(), 560, 320, func() {
				ant.Descriptions(baseItems, lc.titled(2)...)
			})
			defer baseTT.Close()

			for _, old := range []string{"旧值甲", "旧值乙"} {
				if tt.HasText(old) {
					t.Errorf("%s 有效节点下仍显示旧 Value %q", lc.name, old)
				}
				if _, ok := tt.AccessNamed(old); ok {
					t.Errorf("%s 旧 Value %q 仍进入可访问树", lc.name, old)
				}
			}
			for _, want := range []string{"自定义甲", "自定义乙", "已启用"} {
				if !tt.HasExactText(want) {
					t.Errorf("%s 缺少自定义/回退文本 %q: texts=%v", lc.name, want, tt.Texts())
				}
			}
			for _, want := range []string{"自定义甲", "自定义乙"} {
				r := dlRect(t, tt, want)
				if !vcRectHasColor(tt, r, th.Accent, 45) {
					t.Errorf("%s %q 未保留调用方 Accent 颜色（被强制正文色？）rect=%+v", lc.name, want, r)
				}
			}

			titleName := "账号信息"
			baseTitle, title := dlRect(t, baseTT, titleName), dlRect(t, tt, titleName)
			dlMustNear(t, lc.name+" 标题 X", title.X, baseTitle.X, 0.6)
			dlMustNear(t, lc.name+" 标题 Y", title.Y, baseTitle.Y, 0.6)
			dlMustNear(t, lc.name+" 标题宽", title.W, baseTitle.W, 0.6)

			labelName := "用户名"
			if !lc.bordered && !lc.vertical {
				labelName = "用户名:"
			}
			baseLab, lab := dlRect(t, baseTT, labelName), dlRect(t, tt, labelName)
			dlMustNear(t, lc.name+" 标签 X", lab.X, baseLab.X, 0.6)
			dlMustNear(t, lc.name+" 标签 Y", lab.Y, baseLab.Y, 0.6)
			dlMustNear(t, lc.name+" 标签宽", lab.W, baseLab.W, 0.6)
			// 未提供 ValueContent 的条目保持旧文本槽几何。
			baseFallback := dlRect(t, baseTT, "已启用")
			fallback := dlRect(t, tt, "已启用")
			dlMustNear(t, lc.name+" 回退值 X", fallback.X, baseFallback.X, 0.8)
			dlMustNear(t, lc.name+" 回退值 Y", fallback.Y, baseFallback.Y, 0.8)
			dlMustNear(t, lc.name+" 回退值宽", fallback.W, baseFallback.W, 0.8)

			if lc.bordered || lc.vertical {
				if tt.HasExactText("用户名:") || tt.HasText("用户名:") {
					t.Errorf("%s bordered/vertical 不应显示冒号", lc.name)
				}
			} else if !tt.HasExactText("用户名:") {
				t.Errorf("%s 非边框水平默认应保留冒号", lc.name)
			}
			if lc.bordered {
				alter := internal.FillAlter(th)
				split := dlOver(th.Surface, internal.SplitColor(th))
				dlMustPixel(t, tt, dlPad, lab.Y+4, split, lc.name+" 外框左边线")
				dlMustPixel(t, tt, lab.X+40, lab.Y-8, alter, lc.name+" 标签底色")
			}
		})
	}
}

// TestDescriptionsValueContentEmptyFieldsAndFallback 覆盖空值语义：有效节点即使
// Value 为空也视为有内容并占据值槽；ValueContent 返回零值时回落旧 Value（含
// 空串旧空值布局）；空 Label 与旧值/自定义节点组合正常。用普通 Text 自定义节点
// 与旧 Value 非空参考整图逐字节对照。
func TestDescriptionsValueContentEmptyFieldsAndFallback(t *testing.T) {
	baseItems := []ant.DescriptionItem{
		{Label: "有效节点空值", Value: "仅节点内容A"},
		{Label: "回落旧值", Value: "旧回落B"},
		{Label: "空值回落", Value: ""},
		{Label: "", Value: "空标签旧值C"},
		{Label: "空标签节点", Value: "空标签节点D"},
	}
	customItems := []ant.DescriptionItem{
		{Label: "有效节点空值", Value: "", ValueContent: func() ui.Element { return ui.Text("仅节点内容A") }},
		{Label: "回落旧值", Value: "旧回落B", ValueContent: func() ui.Element { return ui.Element{} }},
		{Label: "空值回落", Value: "", ValueContent: func() ui.Element { return ui.Element{} }},
		{Label: "", Value: "空标签旧值C"},
		{Label: "空标签节点", Value: "旧值D", ValueContent: func() ui.Element { return ui.Text("空标签节点D") }},
	}
	for _, lc := range vcLayouts() {
		t.Run(lc.name, func(t *testing.T) {
			baseTT, baseImg := dlShot(t, ant.Light(), 560, 420, func() {
				ant.Descriptions(baseItems, lc.options(2)...)
			})
			defer baseTT.Close()
			tt, img := dlShot(t, ant.Light(), 560, 420, func() {
				ant.Descriptions(customItems, lc.options(2)...)
			})
			defer tt.Close()
			if !bytes.Equal(baseImg, img) {
				t.Errorf("%s 空值/空标签/回退语义整图与旧文本参考不同", lc.name)
			}
			for _, want := range []string{"仅节点内容A", "旧回落B", "空标签旧值C", "空标签节点D"} {
				if !tt.HasExactText(want) {
					t.Errorf("%s 缺少文本 %q: texts=%v", lc.name, want, tt.Texts())
				}
			}
			if tt.HasText("旧值D") {
				t.Errorf("%s 有效节点下旧 Value %q 仍显示", lc.name, "旧值D")
			}
			if _, ok := tt.AccessNamed("旧值D"); ok {
				t.Errorf("%s 有效节点下旧 Value %q 仍可访问", lc.name, "旧值D")
			}
			if lc.bordered || lc.vertical {
				if tt.HasExactText(":") || tt.HasText(":") {
					t.Errorf("%s 空 Label/空字段出现了冒号: texts=%v", lc.name, tt.Texts())
				}
			}
			// 有效节点在空 Value 下确实占据值槽、有非零几何。
			r := dlRect(t, tt, "仅节点内容A")
			if r.W <= 0 || r.H <= 0 {
				t.Errorf("%s 空 Value + 有效节点几何异常: %+v", lc.name, r)
			}
			dlInside(t, r, 560, 420, lc.name+" 空值有效节点")
		})
	}
}

// TestDescriptionsValueContentColumnsAndPartialRows 覆盖四种布局 × Columns 1/2/3
// × 5 项部分行：交替使用自定义节点（旧 Value 隐藏）与旧文本回退；普通 Text
// 自定义节点与旧 Value 参考整图逐字节一致，列位/末行最后一项留在正确列。
func TestDescriptionsValueContentColumnsAndPartialRows(t *testing.T) {
	const width, height float32 = 640, 760
	baseItems := dlItems(5)
	for _, lc := range vcLayouts() {
		for _, cols := range []int{1, 2, 3} {
			name := fmt.Sprintf("%s/columns=%d", lc.name, cols)
			t.Run(name, func(t *testing.T) {
				customItems := make([]ant.DescriptionItem, len(baseItems))
				for i, it := range baseItems {
					if i%2 == 0 {
						text := it.Value
						it.ValueContent = func() ui.Element { return ui.Text(text) }
						it.Value = fmt.Sprintf("旧值%d", i)
					}
					customItems[i] = it
				}
				var th *ui.Theme
				tt, img := dlShot(t, ant.Light(), width, height, func() {
					th = ui.Current().Theme()
					ant.Descriptions(customItems, lc.options(cols)...)
				})
				defer tt.Close()
				baseTT, baseImg := dlShot(t, ant.Light(), width, height, func() {
					ant.Descriptions(baseItems, lc.options(cols)...)
				})
				defer baseTT.Close()
				if !bytes.Equal(baseImg, img) {
					t.Errorf("%s 列 %d 混合自定义/回退整图与旧路径不同", lc.name, cols)
				}
				for i := 0; i < len(baseItems); i += 2 {
					if tt.HasText(fmt.Sprintf("旧值%d", i)) {
						t.Errorf("%s 列 %d 旧 Value 旧值%d 仍显示", lc.name, cols, i)
					}
				}
				gap := th.Space(4)
				rects := make([]ui.Rect, len(baseItems))
				values := make([]ui.Rect, len(baseItems))
				for i, it := range baseItems {
					label := it.Label
					if !lc.bordered && !lc.vertical {
						label += ":"
					}
					rects[i] = dlRect(t, tt, label)
					values[i] = dlRect(t, tt, it.Value)
					dlInside(t, rects[i], width, height, lc.name+" 列标签")
					dlInside(t, values[i], width, height, lc.name+" 列值")
					col := i % cols
					var wantX float32
					if lc.bordered {
						cellW := (width - 2*dlPad - 2) / float32(cols)
						wantX = dlPad + 1 + float32(col)*cellW + th.Space(6)
					} else {
						colW := (width - 2*dlPad - float32(cols-1)*gap) / float32(cols)
						wantX = dlPad + float32(col)*(colW+gap)
					}
					dlMustNear(t, fmt.Sprintf("%s 列%d 第%d项标签 X", lc.name, cols, i), rects[i].X, wantX, 1.5)
					if lc.vertical {
						dlMustNear(t, fmt.Sprintf("%s 列%d 第%d项值 X", lc.name, cols, i), values[i].X, wantX, 1.5)
					} else if values[i].X < wantX-0.5 {
						t.Errorf("%s 列%d 第%d项值 X=%v 在标签 X=%v 左侧", lc.name, cols, i, values[i].X, wantX)
					}
				}
				// 末行只有 (len%cols) 项（5 % cols），最后一项仍落在其列，不被挤到前面的列。
				lastCol := (len(baseItems) - 1) % cols
				var wantLastX float32
				if lc.bordered {
					cellW := (width - 2*dlPad - 2) / float32(cols)
					wantLastX = dlPad + 1 + float32(lastCol)*cellW + th.Space(6)
				} else {
					colW := (width - 2*dlPad - float32(cols-1)*gap) / float32(cols)
					wantLastX = dlPad + float32(lastCol)*(colW+gap)
				}
				dlMustNear(t, fmt.Sprintf("%s 列%d 末行最后一项 X", lc.name, cols), rects[len(baseItems)-1].X, wantLastX, 1.5)
				if lc.vertical {
					labelH := rects[0].H
					valueH := values[0].H
					lastRow := (len(baseItems) - 1) / cols
					if lc.bordered {
						// bordered 纵向每个条目占 label/content 两格，格高 = 上下内边距 + 行高 + 1px 底边线。
						cellH := 2*th.Space(4) + labelH + 1
						firstLabelY := float32(dlPad+1) + th.Space(4)
						wantLastY := firstLabelY + float32(lastRow)*2*cellH
						dlMustNear(t, fmt.Sprintf("%s 列%d 末行标签 Y", lc.name, cols), rects[len(baseItems)-1].Y, wantLastY, 1.5)
						dlMustNear(t, fmt.Sprintf("%s 列%d 末行值 Y", lc.name, cols), values[len(baseItems)-1].Y, wantLastY+cellH, 1.5)
					} else {
						// 纵向末行 Y 由排数累计，且所有标签/内容行对齐。
						wantLastY := dlPad + float32(lastRow)*(labelH+gap+valueH+gap)
						dlMustNear(t, fmt.Sprintf("%s 列%d 末行标签 Y", lc.name, cols), rects[len(baseItems)-1].Y, wantLastY, 1.0)
						dlMustNear(t, fmt.Sprintf("%s 列%d 末行值 Y", lc.name, cols), values[len(baseItems)-1].Y, rects[len(baseItems)-1].Y+labelH+gap, 1.0)
					}
				} else {
					// 横向末行 Y：非边框行距 Space(4)；bordered 行为单元格高（上下内边距+行高+1px 线）。
					lastRow := (len(baseItems) - 1) / cols
					if lc.bordered {
						cellH := 2*th.Space(4) + rects[0].H + 1
						wantLastY := dlPad + 1 + th.Space(4) + float32(lastRow)*cellH
						dlMustNear(t, fmt.Sprintf("%s 列%d bordered 末行标签 Y", lc.name, cols), rects[len(baseItems)-1].Y, wantLastY, 1.5)
					} else {
						wantLastY := dlPad + float32(lastRow)*(rects[0].H+th.Space(4))
						dlMustNear(t, fmt.Sprintf("%s 列%d 末行标签 Y", lc.name, cols), rects[len(baseItems)-1].Y, wantLastY, 1.0)
					}
				}
				if tt.FrameRequested() {
					t.Errorf("%s 列 %d 静态 Descriptions 不应请求帧", lc.name, cols)
				}
			})
		}
	}
}

// TestDescriptionsValueContentLongTextNarrow320 覆盖 320 窄窗长自定义文本在四种
// 布局（水平非边框 2 列、bordered 水平 1 列、纵向 2 列、bordered 纵向 2 列）的
// 折行、宽度约束、不横向溢出、不与同排/下一行重叠；普通 Text 与旧 Value 长文
// 整图像素一致。
func TestDescriptionsValueContentLongTextNarrow320(t *testing.T) {
	long := "很长很长的自定义值文本需要换行显示并且不能横向溢出窗口"
	ls := vcLayouts()
	cases := []struct {
		name     string
		opts     []ant.DescriptionsOption
		bordered bool
		vertical bool
		twoCols  bool
	}{
		{"horizontal", ls[0].options(2), false, false, true},
		{"bordered-horizontal", ls[1].options(1), true, false, false},
		{"vertical", ls[2].options(2), false, true, true},
		{"bordered-vertical", ls[3].options(2), true, true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			baseItems := []ant.DescriptionItem{
				{Label: "长文本", Value: long},
				{Label: "同行", Value: "同行值"},
				{Label: "下一行", Value: "下一行值"},
			}
			customItems := []ant.DescriptionItem{
				{Label: "长文本", Value: "旧长值不应显示", ValueContent: func() ui.Element { return ui.Text(long) }},
				{Label: "同行", Value: "同行值"},
				{Label: "下一行", Value: "下一行值"},
			}
			var th *ui.Theme
			tt, img := dlShot(t, ant.Light(), 320, 520, func() {
				th = ui.Current().Theme()
				ant.Descriptions(customItems, tc.opts...)
			})
			defer tt.Close()
			baseTT, baseImg := dlShot(t, ant.Light(), 320, 520, func() {
				ant.Descriptions(baseItems, tc.opts...)
			})
			defer baseTT.Close()
			if !bytes.Equal(baseImg, img) {
				t.Errorf("%s 普通 Text 长自定义值与旧 Value 长文整图不同", tc.name)
			}
			r := dlRect(t, tt, long)
			lineH := dlRect(t, tt, "同行值").H
			if r.H < 1.8*lineH {
				t.Errorf("%s 长自定义文本未换行: H=%v 行高=%v", tc.name, r.H, lineH)
			}
			dlInside(t, r, 320, 520, tc.name+" 长自定义文本")
			if r.X < dlPad-0.5 || r.X+r.W > 320-dlPad+0.5 {
				t.Errorf("%s 长自定义文本横向溢出内容区: %+v", tc.name, r)
			}
			nextLabel := "下一行"
			if !tc.bordered && !tc.vertical {
				nextLabel = "下一行:"
			}
			next := dlRect(t, tt, nextLabel)
			minGap := float32(1)
			if !tc.bordered {
				minGap = th.Space(4) - 0.5
			}
			if next.Y < r.Y+r.H+minGap {
				t.Errorf("%s 下一行标签与长自定义内容重叠: content=%+v next=%+v", tc.name, r, next)
			}
			if tc.twoCols {
				peerLabel := "同行"
				if !tc.bordered && !tc.vertical {
					peerLabel = "同行:"
				}
				peer := dlRect(t, tt, peerLabel)
				if r.X+r.W > peer.X+0.5 {
					t.Errorf("%s 长自定义内容侵入右列标签: content=%+v peer=%+v", tc.name, r, peer)
				}
			}
			if tt.HasText("旧长值不应显示") {
				t.Errorf("%s 有效长自定义节点下旧 Value 仍显示", tc.name)
			}
			if !tt.HasExactText("同行值") || !tt.HasExactText("下一行值") {
				t.Errorf("%s 同排/下一行回退值缺失", tc.name)
			}
			if tt.FrameRequested() {
				t.Errorf("%s 静态 Descriptions 不应请求帧", tc.name)
			}
		})
	}
}

// TestDescriptionsValueContentRTL 覆盖构建期 RTL 的水平/纵向与 bordered 自定义
// 内容：标签/值镜像、长自定义文本在剩余槽内换行不越界、不与相邻列/下一行重叠；
// 运行期 SetDirection LTR↔RTL 重排自定义节点并在切回后恢复原像素。
func TestDescriptionsValueContentRTL(t *testing.T) {
	ls := vcLayouts()
	long := "很长很长的自定义值文本需要换行显示并且不能横向溢出窗口"

	t.Run("horizontal-rtl-narrow", func(t *testing.T) {
		items := []ant.DescriptionItem{
			{Label: "长文本", Value: "旧长值不应显示", ValueContent: func() ui.Element { return ui.Text(long) }},
			{Label: "同行", Value: "同行值"},
			{Label: "下一行", Value: "下一行值"},
		}
		var th *ui.Theme
		tt, _ := dlShotDir(t, ant.Light(), ui.RightToLeft, 320, 520, func() {
			th = ui.Current().Theme()
			ant.Descriptions(items, ls[0].options(2)...)
		})
		defer tt.Close()
		gap := th.Space(4)
		gapX := th.Space(2)
		colW := (320 - 2*dlPad - gap) / 2
		rightX := float32(dlPad + colW + gap)
		label := dlRect(t, tt, "长文本:")
		r := dlRect(t, tt, long)
		peer := dlRect(t, tt, "同行:")
		next := dlRect(t, tt, "下一行:")
		dlMustNear(t, "RTL 首列标签右缘贴内容区右缘", label.X+label.W, 320-dlPad, 0.8)
		dlMustNear(t, "RTL 首列标签在右列", label.X, rightX+colW-label.W, 1.5)
		dlMustNear(t, "RTL 次列标签右缘贴左列右缘", peer.X+peer.W, dlPad+colW, 0.8)
		dlMustNear(t, "RTL 长值右缘与标签间距 8", label.X-(r.X+r.W), gapX, 1.0)
		if r.X < rightX-0.5 || r.X+r.W > 320-dlPad+0.5 {
			t.Errorf("RTL 长自定义值横向溢出右列: %+v", r)
		}
		lineH := dlRect(t, tt, "同行值").H
		if r.H < 1.8*lineH {
			t.Errorf("RTL 长自定义值未换行: H=%v 行高=%v", r.H, lineH)
		}
		if next.Y < r.Y+r.H+gap-0.5 {
			t.Errorf("RTL 下一行与长自定义值重叠: content=%+v next=%+v", r, next)
		}
		dlMustNear(t, "RTL 末行仍在首列", next.X+next.W, 320-dlPad, 0.8)
		if tt.HasText("旧长值不应显示") {
			t.Error("RTL 水平下旧 Value 仍显示")
		}
	})

	t.Run("bordered-horizontal-rtl-narrow", func(t *testing.T) {
		items := []ant.DescriptionItem{
			{Label: "长文本", Value: "旧长值不应显示", ValueContent: func() ui.Element { return ui.Text(long) }},
			{Label: "下一行", Value: "下一行值"},
		}
		tt, _ := dlShotDir(t, ant.Light(), ui.RightToLeft, 320, 520, func() {
			ant.Descriptions(items, ls[1].options(1)...)
		})
		defer tt.Close()
		label := dlRect(t, tt, "长文本")
		r := dlRect(t, tt, long)
		next := dlRect(t, tt, "下一行")
		lineH := dlRect(t, tt, "下一行值").H
		if r.H < 1.8*lineH {
			t.Errorf("RTL bordered 长自定义值未换行: H=%v 行高=%v", r.H, lineH)
		}
		dlInside(t, r, 320, 520, "RTL bordered 长自定义值")
		if label.X <= r.X || label.X >= r.X+r.W+0.5 {
			if label.X < r.X+r.W-0.5 {
				t.Errorf("RTL bordered 标签与自定义值重叠: label=%+v value=%+v", label, r)
			}
		}
		if label.X+label.W > 320-dlPad+0.5 {
			t.Errorf("RTL bordered 标签横向溢出: %+v", label)
		}
		if next.Y < r.Y+r.H+1 {
			t.Errorf("RTL bordered 下一行与长自定义值重叠: content=%+v next=%+v", r, next)
		}
		if tt.HasText("旧长值不应显示") {
			t.Error("RTL bordered 水平下旧 Value 仍显示")
		}
	})

	t.Run("vertical-rtl", func(t *testing.T) {
		items := []ant.DescriptionItem{
			{Label: "长文本", Value: "旧长值不应显示", ValueContent: func() ui.Element { return ui.Text(long) }},
			{Label: "同行", Value: "同行值"},
			{Label: "下一行", Value: "下一行值"},
		}
		var th *ui.Theme
		tt, _ := dlShotDir(t, ant.Light(), ui.RightToLeft, 320, 520, func() {
			th = ui.Current().Theme()
			ant.Descriptions(items, ls[2].options(2)...)
		})
		defer tt.Close()
		gap := th.Space(4)
		rightX := float32(dlPad + 128 + gap)
		label := dlRect(t, tt, "长文本")
		r := dlRect(t, tt, long)
		peer := dlRect(t, tt, "同行")
		peerVal := dlRect(t, tt, "同行值")
		next := dlRect(t, tt, "下一行")
		dlMustNear(t, "RTL 纵向首列（逻辑）在物理右列", label.X, rightX, 1.5)
		dlMustNear(t, "RTL 纵向次列在物理左列", peer.X, dlPad, 1.5)
		dlMustNear(t, "RTL 纵向次列值同列", peerVal.X, dlPad, 1.5)
		if r.X < rightX-0.5 || r.X+r.W > 320-dlPad+0.5 {
			t.Errorf("RTL 纵向长自定义值横向溢出右列: %+v", r)
		}
		lineH := dlRect(t, tt, "同行值").H
		if r.H < 1.8*lineH {
			t.Errorf("RTL 纵向长自定义值未换行: H=%v 行高=%v", r.H, lineH)
		}
		if r.Y < label.Y+label.H {
			t.Errorf("RTL 纵向自定义内容未位于标签下方: label=%+v value=%+v", label, r)
		}
		if next.Y < r.Y+r.H+gap-0.5 {
			t.Errorf("RTL 纵向下一行与长自定义值重叠: content=%+v next=%+v", r, next)
		}
		dlMustNear(t, "RTL 纵向末行回到逻辑首列（物理右列）", next.X, rightX, 1.5)
		if tt.HasText("旧长值不应显示") {
			t.Error("RTL 纵向旧 Value 仍显示")
		}
	})

	t.Run("bordered-vertical-rtl", func(t *testing.T) {
		items := []ant.DescriptionItem{
			{Label: "用户名", Value: "旧值", ValueContent: func() ui.Element { return ui.Text("自定义节点") }},
			{Label: "状态", Value: "已启用"},
		}
		var th *ui.Theme
		tt, _ := dlShotDir(t, ant.Light(), ui.RightToLeft, 320, 300, func() {
			th = ui.Current().Theme()
			ant.Descriptions(items, ls[3].options(2)...)
		})
		defer tt.Close()
		label := dlRect(t, tt, "用户名")
		r := dlRect(t, tt, "自定义节点")
		val := dlRect(t, tt, "已启用")
		cellW := float32(320-2*dlPad-2) / 2
		rightTextX := float32(dlPad+1) + cellW + th.Space(6)
		dlMustNear(t, "RTL bordered vertical 标签在右格", label.X, rightTextX, 1.5)
		dlMustNear(t, "RTL bordered vertical 自定义值右缘对齐内容区右缘", r.X+r.W, label.X+label.W, 1.0)
		dlMustNear(t, "RTL bordered vertical 左格值", val.X, float32(dlPad+1)+th.Space(6), 1.5)
		dlMustNear(t, "RTL bordered vertical 自定义值位于标签下方", r.Y, label.Y+label.H+th.Space(4)+1+th.Space(4), 1.5)
		dlInside(t, r, 320, 300, "RTL bordered vertical 自定义值")
		if tt.HasExactText("用户名:") || tt.HasText("用户名:") {
			t.Error("RTL bordered vertical 不应显示冒号")
		}
		split := dlOver(th.Surface, internal.SplitColor(th))
		alter := internal.FillAlter(th)
		dlMustPixel(t, tt, dlPad, label.Y+4, split, "RTL bordered vertical 外框左边线")
		dlMustPixel(t, tt, label.X+40, label.Y-8, alter, "RTL bordered vertical 标签底色")
	})

	t.Run("runtime-set-direction", func(t *testing.T) {
		items := []ant.DescriptionItem{
			{Label: "用户名", Value: "旧值", ValueContent: func() ui.Element { return ui.Text("自定义节点") }},
			{Label: "状态", Value: "已启用"},
		}
		tt, imgL := dlShot(t, ant.Light(), 560, 300, func() {
			ant.Descriptions(items, ls[0].options(2)...)
		})
		defer tt.Close()
		rL := dlRect(t, tt, "自定义节点")
		labL := dlRect(t, tt, "用户名:")
		if !(rL.X > labL.X+labL.W) {
			t.Fatalf("LTR 水平自定义值应在标签右侧: label=%+v value=%+v", labL, rL)
		}
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		rR := dlRect(t, tt, "自定义节点")
		labR := dlRect(t, tt, "用户名:")
		if !(rR.X > rL.X) {
			t.Errorf("运行期切 RTL 后自定义值未移到右侧槽: LTR=%+v RTL=%+v", rL, rR)
		}
		if rR.X+rR.W > labR.X+0.5 {
			t.Errorf("运行期切 RTL 后自定义值与标签重叠: label=%+v value=%+v", labR, rR)
		}
		if labR.X+labR.W > 560-dlPad+0.5 || rR.X < dlPad-0.5 {
			t.Errorf("运行期切 RTL 后自定义值/标签溢出内容区: label=%+v value=%+v", labR, rR)
		}
		if tt.HasText("旧值") {
			t.Error("运行期 RTL 下旧 Value 仍显示")
		}
		tt.SetDirection(ui.LeftToRight)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if !bytes.Equal(imgL, tt.Image().Pix) {
			t.Error("运行期切回 LTR 后自定义值布局未恢复初始像素")
		}
		if rBack := dlRect(t, tt, "自定义节点"); !dlNear(rBack.X, rL.X, 1.0) || !dlNear(rBack.Y, rL.Y, 1.0) {
			t.Errorf("切回 LTR 后自定义值节点位置未恢复: got=%+v want=%+v", rBack, rL)
		}
	})
}

// TestDescriptionsValueContentRichNodesAndButton 覆盖 Tag/彩色文本多节点组合，
// 以及含 Button 的自定义值在四种布局中：按钮保持固有宽度、可访问/可聚焦、点击
// 只触发按钮自身回调而不触发行级 OnClick；Label/标题/列几何保持。
func TestDescriptionsValueContentRichNodesAndButton(t *testing.T) {
	t.Run("buttons-four-layouts", func(t *testing.T) {
		baseItems := []ant.DescriptionItem{
			{Label: "操作", Value: "刷新"},
			{Label: "状态", Value: "正常"},
		}
		for _, lc := range vcLayouts() {
			sub := lc.name
			t.Run(sub, func(t *testing.T) {
				btnClicks, rowClicks := 0, 0
				customItems := []ant.DescriptionItem{
					{Label: "操作", Value: "旧按钮", ValueContent: func() ui.Element {
						return ant.Button("刷新", ant.OnClick(func() { btnClicks++ }))
					}},
					{Label: "状态", Value: "正常"},
				}
				baseTT, _ := dlShot(t, ant.Light(), 560, 320, func() {
					ant.Descriptions(baseItems, lc.options(2)...)
				})
				defer baseTT.Close()
				tt := ui.NewTester(func() {
					ant.Apply(ant.Light())
					ui.Box().Style(s.Width(s.Fill), s.Padding(dlPad)).OnClick(func() { rowClicks++ }).Children(func() {
						ant.Descriptions(customItems, lc.options(2)...)
					})
				}, 560, 320)
				tt.SetLocale("zh-Hans")
				tt.Frame()
				tt.Frame()
				defer tt.Close()

				btn, ok := tt.AccessByRole(ui.RoleButton, "刷新")
				if !ok {
					t.Fatalf("%s 自定义按钮未以 RoleButton/名称「刷新」暴露: access=%+v", sub, tt.AccessAll())
				}
				if !btn.Focusable || btn.Name != "刷新" {
					t.Errorf("%s 自定义按钮可访问属性异常: %+v", sub, btn)
				}
				if btn.Description != "" || len(btn.DescribedBy) != 0 {
					t.Errorf("%s 不应自动给按钮添加 Description/DescribedBy: %+v", sub, btn)
				}
				if btn.Bounds.W < 40 || btn.Bounds.W >= 120 {
					t.Errorf("%s 按钮应保持固有宽度（不被值槽拉满）: %+v", sub, btn.Bounds)
				}
				if btn.Bounds.H < 28 || btn.Bounds.H > 36 {
					t.Errorf("%s 按钮高度异常: %+v", sub, btn.Bounds)
				}
				buttons, focusables := vcAccessStats(tt)
				if buttons != 1 || focusables != 1 {
					t.Errorf("%s Descriptions 不应额外新增按钮/焦点停靠: buttons=%d focusables=%d", sub, buttons, focusables)
				}
				if tt.HasText("旧按钮") {
					t.Errorf("%s 按钮有效时旧 Value 仍显示", sub)
				}
				if _, ok := tt.AccessNamed("旧按钮"); ok {
					t.Errorf("%s 按钮有效时旧 Value 仍可访问", sub)
				}

				labelName := "操作"
				if !lc.bordered && !lc.vertical {
					labelName = "操作:"
				}
				baseLab := dlRect(t, baseTT, labelName)
				lab := dlRect(t, tt, labelName)
				dlMustNear(t, sub+" 标签 X 不变", lab.X, baseLab.X, 0.6)
				dlMustNear(t, sub+" 标签宽不变", lab.W, baseLab.W, 0.6)
				if lc.bordered || lc.vertical {
					dlMustNear(t, sub+" 标签 Y 不变", lab.Y, baseLab.Y, 0.6)
				} else {
					// 非边框水平行以 baseline 对齐：标签在 32px 按钮行内下移对齐按钮文字。
					if lab.Y < btn.Bounds.Y-0.5 || lab.Y+lab.H > btn.Bounds.Y+btn.Bounds.H+0.5 {
						t.Errorf("%s 标签未在按钮行内 baseline 对齐: label=%+v button=%+v", sub, lab, btn.Bounds)
					}
				}
				if err := tt.Focus("刷新"); err != nil {
					t.Errorf("%s 自定义按钮应可聚焦: %v", sub, err)
				}
				if !tt.Focused("刷新") {
					t.Errorf("%s 聚焦后 Focused 应为 true", sub)
				}
				if err := tt.Click("刷新"); err != nil {
					t.Errorf("%s 点击自定义按钮失败: %v", sub, err)
				}
				tt.Frame()
				if btnClicks != 1 || rowClicks != 0 {
					t.Errorf("%s 点击按钮应只触发按钮回调（不触发行）: btn=%d row=%d", sub, btnClicks, rowClicks)
				}
				if err := tt.Click(labelName); err != nil {
					t.Errorf("%s 点击标签失败: %v", sub, err)
				}
				tt.Frame()
				if rowClicks != 1 || btnClicks != 1 {
					t.Errorf("%s 点击标签应触发行而不重复触发按钮: btn=%d row=%d", sub, btnClicks, rowClicks)
				}
			})
		}
	})

	t.Run("tag-and-multinode-row", func(t *testing.T) {
		for _, lc := range []vcLayout{vcLayouts()[2], vcLayouts()[3]} {
			sub := lc.name
			t.Run(sub, func(t *testing.T) {
				var th *ui.Theme
				items := []ant.DescriptionItem{
					{Label: "状态", Value: "旧状态", ValueContent: func() ui.Element {
						return ui.Row().Style(s.Gap(th.Space(1)), s.Align(s.Center)).Children(func() {
							ant.Tag("已完成", ant.TagSuccess())
							ui.Text("附加说明").Style(s.TextColor(th.Accent), s.FontSize(th.FontSize))
						})
					}},
					{Label: "说明", Value: "短值"},
					{Label: "下一行", Value: "下一行值"},
				}
				tt, _ := dlShot(t, ant.Light(), 560, 360, func() {
					th = ui.Current().Theme()
					ant.Descriptions(items, lc.options(2)...)
				})
				defer tt.Close()
				if tt.HasText("旧状态") {
					t.Errorf("%s 富节点有效时旧 Value 仍显示", sub)
				}
				for _, want := range []string{"已完成", "附加说明", "短值", "下一行值"} {
					if !tt.HasExactText(want) {
						t.Errorf("%s 缺少文本 %q: texts=%v", sub, want, tt.Texts())
					}
				}
				tagRect := dlRect(t, tt, "已完成")
				extraRect := dlRect(t, tt, "附加说明")
				if cy := (tagRect.Y + tagRect.H/2) - (extraRect.Y + extraRect.H/2); cy < -1 || cy > 1 {
					t.Errorf("%s Row 对齐中心后 Tag 与附带文本应垂直居中: tag=%+v text=%+v", sub, tagRect, extraRect)
				}
				dlInside(t, tagRect, 560, 360, sub+" Tag")
				dlInside(t, extraRect, 560, 360, sub+" 附带文本")
				if tagRect.X+tagRect.W > extraRect.X+0.5 {
					t.Errorf("%s Tag 与附带文本应同行排列: tag=%+v text=%+v", sub, tagRect, extraRect)
				}
				// 同排右列内容与自定义富节点行对齐；下一行下移避免重叠。
				short := dlRect(t, tt, "短值")
				if !dlNear(short.Y, extraRect.Y, 2.0) {
					t.Errorf("%s 同排内容未与富节点对齐: short=%+v custom=%+v", sub, short, extraRect)
				}
				next := dlRect(t, tt, "下一行")
				bottom := extraRect.Y + extraRect.H
				if tagRect.Y+tagRect.H > bottom {
					bottom = tagRect.Y + tagRect.H
				}
				gap := th.Space(4)
				minGap := gap - 0.5
				if lc.bordered {
					minGap = 1
				}
				if next.Y < bottom+minGap {
					t.Errorf("%s 下一行与富节点行重叠: bottom=%v next=%+v", sub, bottom, next)
				}
				if buttons, focusables := vcAccessStats(tt); buttons != 0 || focusables != 0 {
					t.Errorf("%s 纯展示富节点组合不应新增按钮/焦点停靠: buttons=%d focusables=%d", sub, buttons, focusables)
				}
				if tt.HasExactText("状态:") || tt.HasText("状态:") {
					t.Errorf("%s 纵向不应显示冒号", sub)
				}
			})
		}
	})
}

// TestDescriptionsValueContentTitleColonBorderedCombination 覆盖与 Title、Colon(false)、
// Bordered、Vertical 的组合：普通 Text 自定义节点与旧 Value 参考像素/几何一致，
// 标题位置不变，非边框水平 Colon(false) 生效，bordered/vertical 始终无冒号，
// 网格线/标签底色保留。
func TestDescriptionsValueContentTitleColonBorderedCombination(t *testing.T) {
	ls := vcLayouts()
	t.Run("horizontal-title-colon-false", func(t *testing.T) {
		baseItems := []ant.DescriptionItem{
			{Label: "用户名", Value: "自定义甲"},
			{Label: "状态", Value: "已启用"},
		}
		customItems := []ant.DescriptionItem{
			{Label: "用户名", Value: "旧值甲", ValueContent: func() ui.Element { return ui.Text("自定义甲") }},
			{Label: "状态", Value: "已启用"},
		}
		opts := append(ls[0].options(2), ant.DescriptionsTitle("账号信息"), ant.DescriptionsColon(false))
		baseTT, baseImg := dlShot(t, ant.Light(), 560, 300, func() {
			ant.Descriptions(baseItems, opts...)
		})
		defer baseTT.Close()
		tt, img := dlShot(t, ant.Light(), 560, 300, func() {
			ant.Descriptions(customItems, opts...)
		})
		defer tt.Close()
		if !bytes.Equal(baseImg, img) {
			t.Error("Title+Colon(false)+普通 Text 自定义值与旧 Value 参考整图不同")
		}
		if tt.HasText("旧值甲") {
			t.Error("Colon(false)+有效节点下旧 Value 仍显示")
		}
		if tt.HasExactText("用户名:") || tt.HasText("用户名:") {
			t.Error("Colon(false) + Title 下不应显示冒号")
		}
		if !tt.HasExactText("用户名") || !tt.HasExactText("自定义甲") {
			t.Error("Title+Colon(false) 下标签/自定义值缺失")
		}
		title, baseTitle := dlRect(t, tt, "账号信息"), dlRect(t, baseTT, "账号信息")
		dlMustNear(t, "Title X 不变", title.X, baseTitle.X, 0.6)
		dlMustNear(t, "Title Y 不变", title.Y, baseTitle.Y, 0.6)
		dlMustNear(t, "Title 宽不变", title.W, baseTitle.W, 0.6)
		lab, baseLab := dlRect(t, tt, "用户名"), dlRect(t, baseTT, "用户名")
		dlMustNear(t, "无冒号标签 X 不变", lab.X, baseLab.X, 0.6)
		dlMustNear(t, "无冒号标签宽不变", lab.W, baseLab.W, 0.6)
		val, baseVal := dlRect(t, tt, "自定义甲"), dlRect(t, baseTT, "自定义甲")
		dlMustNear(t, "无冒号值槽 X 不变", val.X, baseVal.X, 0.6)
		dlMustNear(t, "无冒号值槽 X 不变", val.X, baseVal.X, 0.6)
		if val.X+val.W > baseVal.X+baseVal.W+0.5 {
			t.Errorf("无冒号自定义值越过旧值槽右缘: custom=%+v base=%+v", val, baseVal)
		}
	})

	t.Run("bordered-title", func(t *testing.T) {
		baseItems := []ant.DescriptionItem{
			{Label: "用户名", Value: "自定义甲"},
			{Label: "状态", Value: "已启用"},
		}
		customItems := []ant.DescriptionItem{
			{Label: "用户名", Value: "旧值甲", ValueContent: vcAccentText("自定义甲")},
			{Label: "状态", Value: "已启用"},
		}
		opts := append(ls[1].options(2), ant.DescriptionsTitle("账号信息"))
		var th *ui.Theme
		baseTT, _ := dlShot(t, ant.Light(), 560, 320, func() {
			ant.Descriptions(baseItems, opts...)
		})
		defer baseTT.Close()
		tt, _ := dlShot(t, ant.Light(), 560, 320, func() {
			th = ui.Current().Theme()
			ant.Descriptions(customItems, opts...)
		})
		defer tt.Close()
		if tt.HasText("旧值甲") {
			t.Error("bordered+Title 有效节点下旧 Value 仍显示")
		}
		if tt.HasExactText("用户名:") || tt.HasText("用户名:") {
			t.Error("bordered+Title 不应显示冒号")
		}
		title, baseTitle := dlRect(t, tt, "账号信息"), dlRect(t, baseTT, "账号信息")
		dlMustNear(t, "bordered Title X 不变", title.X, baseTitle.X, 0.6)
		dlMustNear(t, "bordered Title Y 不变", title.Y, baseTitle.Y, 0.6)
		lab, baseLab := dlRect(t, tt, "用户名"), dlRect(t, baseTT, "用户名")
		dlMustNear(t, "bordered 标签 X 不变", lab.X, baseLab.X, 0.6)
		dlMustNear(t, "bordered 标签 Y 不变", lab.Y, baseLab.Y, 0.6)
		r := dlRect(t, tt, "自定义甲")
		if !vcRectHasColor(tt, r, th.Accent, 45) {
			t.Errorf("bordered+Title 自定义颜色未保留（应同基准位置）: %+v", r)
		}
		split := dlOver(th.Surface, internal.SplitColor(th))
		alter := internal.FillAlter(th)
		dlMustPixel(t, tt, dlPad, lab.Y+4, split, "bordered+Title 外框左边线")
		dlMustPixel(t, tt, lab.X+40, lab.Y-8, alter, "bordered+Title 标签底色")
	})

	t.Run("vertical-bordered-title-colon-false", func(t *testing.T) {
		baseItems := []ant.DescriptionItem{
			{Label: "用户名", Value: "自定义甲"},
			{Label: "状态", Value: "已启用"},
		}
		customItems := []ant.DescriptionItem{
			{Label: "用户名", Value: "旧值甲", ValueContent: func() ui.Element { return ui.Text("自定义甲") }},
			{Label: "状态", Value: "已启用"},
		}
		opts := append(ls[3].options(2), ant.DescriptionsTitle("账号信息"), ant.DescriptionsColon(false))
		optsTrue := append(ls[3].options(2), ant.DescriptionsTitle("账号信息"), ant.DescriptionsColon(true))
		baseTT, baseImg := dlShot(t, ant.Light(), 560, 320, func() {
			ant.Descriptions(baseItems, opts...)
		})
		defer baseTT.Close()
		var th *ui.Theme
		tt, img := dlShot(t, ant.Light(), 560, 320, func() {
			th = ui.Current().Theme()
			ant.Descriptions(customItems, opts...)
		})
		defer tt.Close()
		ttTrue, imgTrue := dlShot(t, ant.Light(), 560, 320, func() {
			ant.Descriptions(customItems, optsTrue...)
		})
		defer ttTrue.Close()
		if !bytes.Equal(baseImg, img) {
			t.Error("vertical+bordered+Title+Colon(false) 普通自定义值与旧参考整图不同")
		}
		if !bytes.Equal(img, imgTrue) {
			t.Error("vertical+bordered 下 Colon(false/true) 整图不同（colon 应无效）")
		}
		if tt.HasText("旧值甲") {
			t.Error("vertical+bordered+Title 下旧 Value 仍显示")
		}
		if tt.HasExactText("用户名:") || tt.HasText("用户名:") {
			t.Error("vertical+bordered+Title 不应显示冒号")
		}
		title, baseTitle := dlRect(t, tt, "账号信息"), dlRect(t, baseTT, "账号信息")
		lab := dlRect(t, tt, "用户名")
		r := dlRect(t, tt, "自定义甲")
		dlMustNear(t, "vertical bordered Title X 不变", title.X, baseTitle.X, 0.6)
		dlMustNear(t, "vertical bordered Title Y 不变", title.Y, baseTitle.Y, 0.6)
		if !dlNear(r.Y, lab.Y+lab.H+2*th.Space(4)+1, 1.5) {
			t.Errorf("vertical bordered 自定义值未位于标签下方正确间距: label=%+v value=%+v", lab, r)
		}
		if !tt.HasExactText("已启用") {
			t.Error("vertical+bordered 回退值缺失")
		}
	})
}

// TestDescriptionsValueContentThemesAndDensity 覆盖亮/暗 × 标准/紧凑 × 四种布局：
// 自定义节点颜色随当前主题（Accent 保留）、vertical 标签/内容间距随密度主题度量
// 变化、bordered 网格/底色跟随主题；亮暗与密度整图互不相同，窄窗不溢出。
func TestDescriptionsValueContentThemesAndDensity(t *testing.T) {
	tokens := []struct {
		name  string
		token *ant.AntToken
	}{
		{"light-standard", ant.Light()},
		{"light-compact", ant.Light(ant.WithDensity(ant.Compact))},
		{"dark-standard", ant.Dark()},
		{"dark-compact", ant.Dark(ant.WithDensity(ant.Compact))},
	}
	hashes := map[string]string{}
	for _, lc := range vcLayouts() {
		for _, tk := range tokens {
			name := lc.name + "/" + tk.name
			t.Run(name, func(t *testing.T) {
				items := []ant.DescriptionItem{
					{Label: "主题值", Value: "旧主题", ValueContent: vcAccentText("主题自定义")},
					{Label: "回退", Value: "回退值"},
				}
				var th *ui.Theme
				tt, img := dlShot(t, tk.token, 560, 320, func() {
					th = ui.Current().Theme()
					ant.Descriptions(items, lc.options(2)...)
				})
				defer tt.Close()
				hashes[name] = dlHash(img)
				if tt.HasText("旧主题") {
					t.Errorf("%s 有效自定义节点下旧主题值仍显示", name)
				}
				if !tt.HasExactText("主题自定义") || !tt.HasExactText("回退值") {
					t.Errorf("%s 自定义/回退文本缺失: texts=%v", name, tt.Texts())
				}
				r := dlRect(t, tt, "主题自定义")
				dlInside(t, r, 560, 320, name+" 自定义节点")
				if !vcRectHasColor(tt, r, th.Accent, 45) {
					t.Errorf("%s 自定义节点 Accent 颜色未随主题保留 rect=%+v", name, r)
				}
				labelName := "主题值"
				if !lc.bordered && !lc.vertical {
					labelName = "主题值:"
				}
				lab := dlRect(t, tt, labelName)
				if lc.vertical {
					wantGap := th.Space(4)
					if lc.bordered {
						wantGap = 2*th.Space(4) + 1
					}
					dlMustNear(t, name+" 标签→自定义内容间距（主题密度）", r.Y-(lab.Y+lab.H), wantGap, 1.5)
					dlMustNear(t, name+" 自定义内容与标签同列 X", r.X, lab.X, 1.5)
				} else {
					dlMustNear(t, name+" 水平自定义内容与标签同行", r.Y, lab.Y, 1.0)
				}
				if lc.bordered {
					split := dlOver(th.Surface, internal.SplitColor(th))
					alter := internal.FillAlter(th)
					dlMustPixel(t, tt, dlPad, lab.Y+4, split, name+" 外框左边线跟随主题")
					dlMustPixel(t, tt, lab.X+40, lab.Y-8, alter, name+" 标签底色跟随主题")
				}
				if tt.FrameRequested() {
					t.Errorf("%s 静态 Descriptions 不应请求帧", name)
				}
			})
		}
	}
	for _, lc := range vcLayouts() {
		if hashes[lc.name+"/light-standard"] == hashes[lc.name+"/dark-standard"] {
			t.Errorf("%s 暗色整图与亮色相同（主题未生效）", lc.name)
		}
		if hashes[lc.name+"/light-standard"] == hashes[lc.name+"/light-compact"] {
			t.Errorf("%s 紧凑档整图与标准档相同（密度未生效）", lc.name)
		}
		if hashes[lc.name+"/dark-standard"] == hashes[lc.name+"/dark-compact"] {
			t.Errorf("%s 暗色紧凑档整图与暗色标准档相同（密度未生效）", lc.name)
		}
	}
}

// TestDescriptionsValueContentDynamicRebuildCalls 覆盖 ui.Dynamic 重建：闭包在
// 行构建 / Columns 信号 / 主题信号 / 布局信号重建时都重新调用，旧节点失效、新
// 节点身份不同且不缓存；每次重建旧 Value 不显示，冒号随 vertical 开关。
func TestDescriptionsValueContentDynamicRebuildCalls(t *testing.T) {
	cols := ui.NewSignal(2)
	vertical := ui.NewSignal(true)
	theme := ui.NewSignal(ant.Light())
	items := dlItems(3)
	for i := range items {
		items[i].Value = fmt.Sprintf("旧动态%d", i)
	}
	builds := 0
	var made []ui.Element
	for i := range items {
		items[i].ValueContent = func() ui.Element {
			builds++
			e := ui.Text("动态自定义")
			made = append(made, e)
			return e
		}
	}
	var th *ui.Theme
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(dlPad)).Children(func() {
			ui.Dynamic(func() {
				ant.Apply(theme.Get())
				// 主题读取需 Untrack，否则 Apply 写主题会回头唤醒同一 Dynamic effect。
				th = ui.Untrack(ui.Current().Theme)
				opts := []ant.DescriptionsOption{ant.DescriptionsColumns(cols.Get())}
				if vertical.Get() {
					opts = append(opts, ant.DescriptionsVertical())
				}
				ant.Descriptions(items, opts...)
			})
		})
	}, 560, 560)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	defer tt.Close()

	if builds != 3 || len(made) != 3 {
		t.Fatalf("初始构建应调用闭包 3 次: builds=%d made=%d", builds, len(made))
	}
	for _, e := range made {
		if !e.Valid() {
			t.Fatal("初始自定义节点应有效")
		}
	}
	if !tt.HasExactText("动态自定义") {
		t.Fatalf("初始自定义节点文本缺失: texts=%v", tt.Texts())
	}
	for i := range items {
		if tt.HasText(fmt.Sprintf("旧动态%d", i)) {
			t.Errorf("初始纵向有效节点下旧 Value 旧动态%d 仍显示", i)
		}
	}
	lab1 := dlRect(t, tt, items[1].Label)
	dlMustNear(t, "初始 2 列第二列 X", lab1.X, dlPad+248+16, 1.5)
	if tt.HasExactText(items[0].Label+":") || tt.HasText(items[0].Label+":") {
		t.Error("初始纵向不应显示冒号")
	}
	initialIDs := make([]uint64, len(made))
	for i, e := range made {
		initialIDs[i] = e.ID()
	}

	cols.Set(3)
	tt.Frame()
	tt.Frame()
	if builds != 6 || len(made) != 6 {
		t.Fatalf("Columns 2→3 重建后闭包调用/节点次数错误: builds=%d made=%d", builds, len(made))
	}
	for i := range made[:3] {
		if made[i].Valid() {
			t.Errorf("重建后旧节点 %d 仍有效（缓存了节点身份？）", i)
		}
	}
	for i := 3; i < 6; i++ {
		if !made[i].Valid() {
			t.Errorf("重建后新节点 %d 应有效", i)
		}
		for _, oldID := range initialIDs {
			if made[i].ID() == oldID {
				t.Errorf("重建后新节点 ID 与旧节点相同: %d", oldID)
			}
		}
	}
	cellW3 := float32(560-2*dlPad-2*16) / 3
	lab1 = dlRect(t, tt, items[1].Label)
	dlMustNear(t, "Columns 3 重建后第二列 X", lab1.X, dlPad+cellW3+16, 1.5)
	if tt.HasText("旧动态0") {
		t.Error("重建后旧 Value 仍显示")
	}
	if !tt.HasExactText("动态自定义") {
		t.Error("重建后自定义节点文本缺失")
	}

	lightHash := dlHash(append([]byte(nil), tt.Image().Pix...))
	theme.Set(ant.Dark())
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if builds != 9 || len(made) != 9 {
		t.Fatalf("主题重建后闭包调用/节点次数错误: builds=%d made=%d", builds, len(made))
	}
	if made[3].Valid() {
		t.Errorf("主题重建后旧节点仍有效: made[3]=%v", made[3].Valid())
	}
	for i := 6; i < 9; i++ {
		if !made[i].Valid() {
			t.Errorf("主题重建后新节点 %d 无效", i)
		}
	}
	if !th.Dark {
		t.Error("主题重建后构建期主题不是 Dark")
	}
	if dlHash(tt.Image().Pix) == lightHash {
		t.Error("主题重建后整图像素未变化")
	}
	dlMustPixel(t, tt, 2, 2, th.Background, "主题重建后窗口底色")
	if tt.HasText("旧动态1") {
		t.Error("主题重建后旧 Value 仍显示")
	}

	vertical.Set(false)
	tt.Frame()
	tt.Frame()
	if builds != 12 || len(made) != 12 {
		t.Fatalf("布局重建后闭包调用/节点次数错误: builds=%d made=%d", builds, len(made))
	}
	if made[8].Valid() || !made[11].Valid() {
		t.Errorf("布局重建后节点有效性错误: old=%v new=%v", made[8].Valid(), made[11].Valid())
	}
	if !tt.HasExactText(items[0].Label + ":") {
		t.Errorf("关闭纵向重建后应恢复水平冒号: texts=%v", tt.Texts())
	}
	if !tt.HasExactText("动态自定义") || tt.HasText("旧动态2") {
		t.Error("布局重建后自定义节点文本/旧 Value 状态异常")
	}
	if tt.FrameRequested() {
		t.Error("Dynamic 重建后静态 Descriptions 不应持续请求帧")
	}
}

// TestDescriptionsValueContentResizeReflow 覆盖动态宽度（Tester.Resize 640↔320）：
// 长自定义节点随列宽折行、不溢出、不与同行/下一行重叠；Resize 在 MyGo 是纯重排
// （不重建视图，闭包不重复调用），节点身份保持；回宽后整图像素复原。
func TestDescriptionsValueContentResizeReflow(t *testing.T) {
	long := "很长很长的自定义值文本需要换行显示并且不能横向溢出窗口"
	ls := vcLayouts()
	cases := []struct {
		name string
		opts []ant.DescriptionsOption
	}{
		{"horizontal", ls[0].options(2)},
		{"bordered-horizontal", ls[1].options(1)},
		{"vertical", ls[2].options(2)},
		{"bordered-vertical", ls[3].options(2)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			var node ui.Element
			items := []ant.DescriptionItem{
				{Label: "长文本", Value: "旧长值不应显示", ValueContent: func() ui.Element {
					calls++
					node = ui.Text(long)
					return node
				}},
				{Label: "同行", Value: "同行值"},
			}
			tt, imgWide := dlShot(t, ant.Light(), 640, 560, func() {
				ant.Descriptions(items, tc.opts...)
			})
			defer tt.Close()
			if calls != 1 || !node.Valid() {
				t.Fatalf("初始应调用闭包一次且节点有效: calls=%d valid=%v", calls, node.Valid())
			}
			wide := dlRect(t, tt, long)
			dlInside(t, wide, 640, 560, tc.name+" 宽窗自定义值")
			if tt.HasText("旧长值不应显示") {
				t.Error("宽窗有效节点下旧 Value 仍显示")
			}

			tt.Resize(320, 560)
			tt.Frame()
			tt.Frame()
			if calls != 1 {
				t.Errorf("Resize 纯重排不应重新调用 ValueContent: calls=%d", calls)
			}
			if !node.Valid() {
				t.Error("Resize 后既有自定义节点应保持有效")
			}
			narrow := dlRect(t, tt, long)
			dlInside(t, narrow, 320, 560, tc.name+" 窄窗自定义值")
			if narrow.X < dlPad-0.5 || narrow.X+narrow.W > 320-dlPad+0.5 {
				t.Errorf("%s Resize 后长自定义值横向溢出: %+v", tc.name, narrow)
			}
			lineH := dlRect(t, tt, "同行值").H
			if narrow.H <= wide.H || narrow.H < 1.8*lineH {
				t.Errorf("%s Resize 变窄后长自定义值未重新折行: wideH=%v narrowH=%v lineH=%v", tc.name, wide.H, narrow.H, lineH)
			}
			if tc.name != "bordered-horizontal" {
				peerName := "同行"
				if tc.name == "horizontal" {
					peerName = "同行:"
				}
				peer := dlRect(t, tt, peerName)
				if narrow.X+narrow.W > peer.X+0.5 {
					t.Errorf("%s Resize 后与同行标签重叠: value=%+v peer=%+v", tc.name, narrow, peer)
				}
			}
			if tt.HasText("旧长值不应显示") {
				t.Error("Resize 后旧 Value 仍显示")
			}

			tt.Resize(640, 560)
			tt.Frame()
			tt.Frame()
			if calls != 1 {
				t.Errorf("Resize 回宽不应重新调用 ValueContent: calls=%d", calls)
			}
			if !bytes.Equal(imgWide, tt.Image().Pix) {
				t.Errorf("%s Resize 回原宽后自定义值布局未恢复初始像素（疑似 stale）", tc.name)
			}
			if back := dlRect(t, tt, long); !dlNear(back.X, wide.X, 1.0) || !dlNear(back.Y, wide.Y, 1.0) || !dlNear(back.W, wide.W, 1.0) {
				t.Errorf("%s Resize 回宽后位置/宽度未恢复: got=%+v want=%+v", tc.name, back, wide)
			}
			if tt.FrameRequested() {
				t.Errorf("%s 静态 Descriptions 不应请求帧", tc.name)
			}
		})
	}
}

// TestDescriptionsValueContentAccessibilityContract 覆盖读屏/焦点契约：零值回落
// 不改变 AccessAll；纯自定义文本以节点自身文本可访问（旧 Value 不进入），不加
// Description/LabelledBy/Role，也不新增按钮或焦点停靠；自定义 Button 仅以其自身
// 角色/名称/可聚焦进入，旧 Value 与标签文本行为保持。
func TestDescriptionsValueContentAccessibilityContract(t *testing.T) {
	ls := vcLayouts()
	t.Run("custom-text-natural-a11y", func(t *testing.T) {
		baseItems := []ant.DescriptionItem{
			{Label: "字段", Value: "自定义文本"},
			{Label: "状态", Value: "正常"},
		}
		for _, lc := range ls {
			sub := lc.name
			t.Run(sub, func(t *testing.T) {
				customItems := []ant.DescriptionItem{
					{Label: "字段", Value: "旧值文本", ValueContent: vcAccentText("自定义文本")},
					{Label: "状态", Value: "正常"},
				}
				baseTT, _ := dlShot(t, ant.Light(), 560, 300, func() {
					ant.Descriptions(baseItems, lc.options(2)...)
				})
				defer baseTT.Close()
				tt, _ := dlShot(t, ant.Light(), 560, 300, func() {
					ant.Descriptions(customItems, lc.options(2)...)
				})
				defer tt.Close()
				if len(tt.AccessAll()) != len(baseTT.AccessAll()) {
					t.Errorf("%s 纯文本自定义值改变了 AccessAll 节点数: base=%d custom=%d", sub, len(baseTT.AccessAll()), len(tt.AccessAll()))
				}
				info, ok := tt.AccessNamed("自定义文本")
				if !ok {
					t.Fatalf("%s 自定义文本未按节点自身文本进入可达树: access=%v", sub, tt.AccessAll())
				}
				if info.Description != "" || len(info.DescribedBy) != 0 {
					t.Errorf("%s 不应自动给自定义文本添加 Description/DescribedBy: %+v", sub, info)
				}
				if _, ok := tt.AccessNamed("旧值文本"); ok {
					t.Errorf("%s 被替换的旧 Value 仍进入可达树", sub)
				}
				if vcContains(vcAccessNames(tt), "旧值文本") {
					t.Errorf("%s 被替换的旧 Value 仍在 AccessAll 名称中", sub)
				}
				labelName := "字段"
				if !lc.bordered && !lc.vertical {
					labelName = "字段:"
				}
				if _, ok := tt.AccessNamed(labelName); !ok {
					t.Errorf("%s 标签 %q 仍应可访问", sub, labelName)
				}
				if buttons, focusables := vcAccessStats(tt); buttons != 0 || focusables != 0 {
					t.Errorf("%s 纯文本自定义值不应新增按钮/焦点停靠: buttons=%d focusables=%d", sub, buttons, focusables)
				}
			})
		}
	})

	t.Run("button-is-caller-node-only", func(t *testing.T) {
		var th *ui.Theme
		items := []ant.DescriptionItem{
			{Label: "操作", Value: "旧按钮", ValueContent: func() ui.Element {
				return ant.Button("刷新")
			}},
			{Label: "状态", Value: "正常"},
		}
		tt, _ := dlShot(t, ant.Light(), 560, 300, func() {
			th = ui.Current().Theme()
			ant.Descriptions(items, ls[0].options(2)...)
		})
		defer tt.Close()
		btn, ok := tt.AccessByRole(ui.RoleButton, "刷新")
		if !ok {
			t.Fatalf("自定义按钮未进入可达树: access=%+v", tt.AccessAll())
		}
		if btn.Name != "刷新" || !btn.Focusable {
			t.Errorf("自定义按钮应以自身名称/可聚焦暴露: %+v", btn)
		}
		if btn.Description != "" || len(btn.DescribedBy) != 0 {
			t.Errorf("不应自动为自定义按钮添加 Description/DescribedBy: %+v", btn)
		}
		if buttons, focusables := vcAccessStats(tt); buttons != 1 || focusables != 1 {
			t.Errorf("只应存在调用方按钮与它的焦点停靠: buttons=%d focusables=%d", buttons, focusables)
		}
		if _, ok := tt.AccessNamed("旧按钮"); ok {
			t.Error("被替换的旧 Value 仍进入可达树")
		}
		if vcContains(vcAccessNames(tt), "旧按钮") {
			t.Error("被替换的旧 Value 仍在 AccessAll 名称中")
		}
		if _, ok := tt.AccessNamed("操作:"); !ok {
			t.Errorf("标签「操作:」仍应可访问: access=%v", tt.AccessAll())
		}
		if _, ok := tt.AccessNamed("刷新"); !ok {
			t.Errorf("按名称应能找到自定义按钮: access=%v", tt.AccessAll())
		}
		if err := tt.Focus("刷新"); err != nil || !tt.Focused("刷新") {
			t.Errorf("自定义按钮应可按名称聚焦: err=%v focused=%v", err, tt.Focused("刷新"))
		}
		_ = th
	})
}

func vcTextCount(tt *ui.Tester, want string) int {
	n := 0
	for _, text := range tt.Texts() {
		if text == want {
			n++
		}
	}
	return n
}

// TestDescriptionsValueContentOwnershipBoundary 锁定 R19-02 的 ValueContent 节点
// 所有权契约（MyGo 无公开 parent 查询，无法在不使用反射/unsafe 的前提下区分
// “本次新建”与“已挂载/共享”节点；行为按 ui.Element.ReparentTo 语义明确文档化）：
//   - 两项返回同一个已挂载共享节点：同边界可搬时节点从原父移入最后一个值槽，
//     只有最后一项保有它；先前值槽为空且不回退旧 Value；原容器文本消失；
//   - 单项返回预挂在兄弟 Row 的节点：节点被搬入值槽，原位置文本消失；
//   - 返回 managed/For 行节点：ReparentTo 失败，节点留在原位、临时槽移除并回落旧 Value；
//   - Dynamic 重建后返回上一次已失效节点：Valid=false，回落当前（新）Value；
//   - 每次调用新建节点的常规用法不受影响。
func TestDescriptionsValueContentOwnershipBoundary(t *testing.T) {
	t.Run("shared-node-two-items", func(t *testing.T) {
		var shared ui.Element
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(16), s.Width(s.Fill)).Children(func() {
				ui.Row().Children(func() { shared = ui.Text("共享节点") })
				ant.Descriptions([]ant.DescriptionItem{
					{Label: "甲", Value: "旧甲", ValueContent: func() ui.Element { return shared }},
					{Label: "乙", Value: "旧乙", ValueContent: func() ui.Element { return shared }},
				}, ant.DescriptionsColumns(2))
			})
		}, 560, 240)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		defer tt.Close()
		if got := tt.Texts(); !reflect.DeepEqual(got, []string{"甲:", "乙:", "共享节点"}) {
			t.Errorf("共享节点两项最终 Texts=%v，want [甲: 乙: 共享节点]（原 Row 应失去节点）", got)
		}
		if n := vcTextCount(tt, "共享节点"); n != 1 {
			t.Errorf("共享节点应只出现一次（最后一项），实际 %d 次: %v", n, tt.Texts())
		}
		if tt.HasText("旧甲") || tt.HasText("旧乙") {
			t.Errorf("共享节点被接受后先前值槽不回退旧 Value: texts=%v", tt.Texts())
		}
		r := dlRect(t, tt, "共享节点")
		lab1, lab2 := dlRect(t, tt, "甲:"), dlRect(t, tt, "乙:")
		// 第二项值槽起点 = 第二列标签 X + 标签宽 + 8；第一项值槽为空。
		dlMustNear(t, "共享节点只留在第二项值槽 X", r.X, lab2.X+lab2.W+8, 1.0)
		if r.X <= lab1.X+lab1.W+8 {
			t.Errorf("共享节点应已从第一项值槽搬到第二项: shared=%+v firstLabel=%+v", r, lab1)
		}
		dlInside(t, r, 560, 240, "共享节点第二项值槽")
	})

	t.Run("premounted-node-moves-from-sibling", func(t *testing.T) {
		var pre ui.Element
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(16), s.Width(s.Fill)).Children(func() {
				ui.Row().Children(func() { pre = ui.Text("原位置文本") })
				ant.Descriptions([]ant.DescriptionItem{
					{Label: "甲", Value: "旧甲", ValueContent: func() ui.Element { return pre }},
				}, ant.DescriptionsColumns(2))
			})
		}, 560, 240)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		defer tt.Close()
		if got := tt.Texts(); !reflect.DeepEqual(got, []string{"甲:", "原位置文本"}) {
			t.Errorf("预挂节点单项 Texts=%v，want [甲: 原位置文本]（原 Row 应失去节点）", got)
		}
		if tt.HasText("旧甲") {
			t.Error("预挂节点被搬入值槽后不应再回退旧 Value")
		}
		if n := vcTextCount(tt, "原位置文本"); n != 1 {
			t.Errorf("预挂节点应只出现一次（值槽），实际 %d 次", n)
		}
		r := dlRect(t, tt, "原位置文本")
		lab := dlRect(t, tt, "甲:")
		dlMustNear(t, "被搬节点位于第一项值槽 X", r.X, lab.X+lab.W+8, 1.0)
	})

	t.Run("managed-for-node-falls-back-in-place", func(t *testing.T) {
		var managed ui.Element
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(16), s.Width(s.Fill)).Children(func() {
				ui.For([]string{"a", "b"}, func(key string) string { return key }, func(key string) {
					if key == "a" {
						managed = ui.Text("受管文本")
					}
				})
				ant.Descriptions([]ant.DescriptionItem{
					{Label: "甲", Value: "旧甲", ValueContent: func() ui.Element { return managed }},
				}, ant.DescriptionsColumns(1))
			})
		}, 560, 300)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		defer tt.Close()
		if !managed.Valid() {
			t.Fatal("managed/For 节点不应被搬走/失效")
		}
		if got := tt.Texts(); !reflect.DeepEqual(got, []string{"受管文本", "甲:", "旧甲"}) {
			t.Errorf("managed/For 节点应回落旧 Value 且原位保留: texts=%v", got)
		}
		if !tt.HasExactText("受管文本") || !tt.HasExactText("旧甲") || !tt.HasExactText("甲:") {
			t.Errorf("managed 回落文案缺失: texts=%v", tt.Texts())
		}
		rManaged := dlRect(t, tt, "受管文本")
		lab := dlRect(t, tt, "甲:")
		oldVal := dlRect(t, tt, "旧甲")
		dlMustNear(t, "managed 回落旧 Value 位于标签后的值槽 X", oldVal.X, lab.X+lab.W+8, 1.0)
		if lab.Y < rManaged.Y+rManaged.H-0.5 {
			t.Errorf("原 managed 行应保留在原位（旧 Value 在其下方）: managed=%+v label=%+v", rManaged, lab)
		}
	})

	t.Run("dynamic-reused-stale-node-falls-back", func(t *testing.T) {
		rev := ui.NewSignal(0)
		var prev ui.Element
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(16), s.Width(s.Fill)).Children(func() {
				ui.Dynamic(func() {
					_ = rev.Get()
					value := "旧甲"
					if rev.Get() == 1 {
						value = "旧乙"
					}
					items := []ant.DescriptionItem{{Label: "甲", Value: value, ValueContent: func() ui.Element {
						if rev.Get() == 0 {
							prev = ui.Text("首次节点")
							return prev
						}
						return prev // 复用上一次已失效节点
					}}}
					ant.Descriptions(items, ant.DescriptionsColumns(1))
				})
			})
		}, 560, 240)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		defer tt.Close()
		if got := tt.Texts(); !reflect.DeepEqual(got, []string{"甲:", "首次节点"}) {
			t.Fatalf("Dynamic 初始 Texts=%v，want [甲: 首次节点]", got)
		}
		if !prev.Valid() {
			t.Fatal("Dynamic 初始节点应有效")
		}
		rev.Set(1)
		tt.Frame()
		tt.Frame()
		if prev.Valid() {
			t.Error("Dynamic 重建后旧节点应失效")
		}
		if got := tt.Texts(); !reflect.DeepEqual(got, []string{"甲:", "旧乙"}) {
			t.Errorf("Dynamic 复用旧失效节点应回落当前 Value 旧乙: texts=%v", got)
		}
		if tt.HasText("旧甲") || tt.HasText("首次节点") {
			t.Errorf("复用旧节点不应显示旧 Value/旧节点文本: texts=%v", tt.Texts())
		}
	})

	t.Run("fresh-node-still-works", func(t *testing.T) {
		items := []ant.DescriptionItem{
			{Label: "甲", Value: "旧甲", ValueContent: func() ui.Element { return ui.Text("新甲") }},
			{Label: "乙", Value: "旧乙", ValueContent: func() ui.Element { return ui.Text("新乙") }},
		}
		tt, _ := dlShot(t, ant.Light(), 560, 240, func() {
			ant.Descriptions(items, ant.DescriptionsColumns(2))
		})
		defer tt.Close()
		if got := tt.Texts(); !reflect.DeepEqual(got, []string{"甲:", "新甲", "乙:", "新乙"}) {
			t.Errorf("每次新建节点的常规用法 Texts=%v", got)
		}
		if tt.HasText("旧甲") || tt.HasText("旧乙") {
			t.Error("常规新建节点不应显示旧 Value")
		}
	})
}
