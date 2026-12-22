package mobiledemo

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	sample "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
)

// officialHasTextPrefix 报告窗口中是否有以 prefix 开头的文本 / 标签（Tester 只有
// 子串匹配；用于「位置：x=…」这类带数值的实时回显）。
func officialHasTextPrefix(tt *ui.Tester, prefix string) bool {
	for _, text := range tt.Texts() {
		if strings.HasPrefix(text, prefix) {
			return true
		}
	}
	return false
}

// officialMustShow 断言界面回显了 want 文案。
func officialMustShow(t *testing.T, tt *ui.Tester, want string) {
	t.Helper()
	if !tt.HasText(want) {
		t.Fatalf("未回显 %q；当前文本：%q", want, tt.Texts())
	}
}

// officialMustHide 断言界面不再显示 want 文案。
func officialMustHide(t *testing.T, tt *ui.Tester, want string) {
	t.Helper()
	if tt.HasText(want) {
		t.Fatalf("不应再显示 %q；当前文本：%q", want, tt.Texts())
	}
}

// officialChecked 经可访问性树读取指定复选框当前是否选中（Tester.Checked 按
// 命中的节点读 checked 状态，文字节点本身不带该状态，需要读 checkbox 行）。
func officialChecked(t *testing.T, tt *ui.Tester, name string) bool {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleCheckBox, name)
	if !ok {
		t.Fatalf("可访问性树中找不到复选框 %q", name)
	}
	return info.Checked
}

// TestOfficialDemoGroups 守卫：六个官方分类分组、17 个控件页均存在且分类正确；
// 按任务约定每个控件页一个示例，图标页示例标题为「图标」。页面总数由
// coverage_test.go 的 TestOfficialComponentPages 统一守卫：官方 77 页 + 本地
// 扩展 5 页（M-Extensions，归 CatOther）= 82 页。
func TestOfficialDemoGroups(t *testing.T) {
	want := []struct {
		group    string
		category sample.Category
		pages    []string
	}{
		{"M-OfficialGeneral", sample.CatGeneral, []string{"M-Icon"}},
		{"M-OfficialNav", sample.CatNav, []string{"M-CapsuleTabs", "M-IndexBar"}},
		{"M-OfficialDisplay", sample.CatDisplay, []string{"M-Steps", "M-ImageViewer"}},
		{"M-OfficialInput", sample.CatInput, []string{
			"M-TextArea", "M-Checkbox", "M-Selector", "M-Slider", "M-Stepper",
			"M-Rate", "M-PickerView", "M-CascadePickerView",
		}},
		{"M-OfficialFeedback", sample.CatFeedback, []string{"M-Empty", "M-Result"}},
		{"M-OfficialExperimental", sample.CatExperimental, []string{"M-PasscodeInput", "M-FloatingBubble"}},
	}
	demos := mobileDemos()
	byName := make(map[string]sample.WidgetDemo, len(demos))
	for _, d := range demos {
		byName[d.Name] = d
	}
	officialPageGroup := map[string]string{}
	officialPages, officialSamples := 0, 0
	for _, w := range want {
		d, ok := byName[w.group]
		if !ok {
			t.Errorf("缺少官方分类分组 %s", w.group)
			continue
		}
		if d.Category != w.category {
			t.Errorf("分组 %s 分类 = %q，want %q", w.group, d.Category, w.category)
		}
		if d.Package != "ant-mobile" {
			t.Errorf("分组 %s Package = %q，want ant-mobile", w.group, d.Package)
		}
		if strings.TrimSpace(d.Summary) == "" {
			t.Errorf("分组 %s 缺少 Summary", w.group)
		}
		groupPages := map[string]int{}
		for _, smp := range d.Samples {
			officialSamples++
			if cat := sample.CategoryOr(smp, d.Category); cat != w.category {
				t.Errorf("分组 %s 示例 %q 有效分类 = %q，want %q", w.group, smp.Title, cat, w.category)
			}
			if smp.Page == "" {
				t.Errorf("分组 %s 示例 %q 缺少 Page", w.group, smp.Title)
				continue
			}
			if prev, exists := officialPageGroup[smp.Page]; exists && prev != w.group {
				t.Errorf("官方页面 %s 同时出现在 %s 与 %s", smp.Page, prev, w.group)
			}
			officialPageGroup[smp.Page] = w.group
			groupPages[smp.Page]++
		}
		for _, page := range w.pages {
			n := groupPages[page]
			if n == 0 {
				t.Errorf("分组 %s 缺少控件页 %s 的示例", w.group, page)
				continue
			}
			if n != 1 {
				t.Errorf("控件页 %s 有 %d 个示例，按本任务约定应恰为 1 个", page, n)
			}
			officialPages++
			delete(groupPages, page)
		}
		for page := range groupPages {
			t.Errorf("分组 %s 含任务清单之外的控件页 %s", w.group, page)
		}
	}
	if officialPages != 17 || officialSamples != 17 {
		t.Errorf("官方补充页 / 示例 = %d / %d，want 17 / 17", officialPages, officialSamples)
	}
	// 这些页面由本任务的 M-Official 分组独占，其他分组不得复用（防止同一页
	// 混入非官方分类或重复示例）。
	for _, d := range demos {
		if strings.HasPrefix(d.Name, "M-Official") {
			continue
		}
		for _, smp := range d.Samples {
			if _, ours := officialPageGroup[smp.Page]; ours {
				t.Errorf("分组 %s 的示例 %q 复用了官方补充页 %s，应归入对应 M-Official 分组",
					d.Name, smp.Title, smp.Page)
			}
		}
	}
	// 图标页示例标题必须是「图标」，且源码片段确实调用 antmobile.Icon。
	foundIcon := false
	for _, d := range demos {
		if d.Name != "M-OfficialGeneral" {
			continue
		}
		for _, smp := range d.Samples {
			if smp.Page == "M-Icon" && smp.Title == "图标" {
				foundIcon = true
				if !strings.Contains(smp.Code, "antmobile.Icon(") {
					t.Error("图标示例的源码片段未调用 antmobile.Icon")
				}
			}
		}
	}
	if !foundIcon {
		t.Error("M-Icon 页缺少标题为「图标」的示例")
	}
}

// TestOfficialDemoInteractions 验证 17 个官方组件页示例的真实交互接线：点按 /
// 拖动 / 键盘输入 / 越界保护 / 弹层关闭，确认示例不是静态摆设且不会把用户
// 困在弹层或异常状态中。组件本身的行为由 ant-mobile 包测试覆盖。
func TestOfficialDemoInteractions(t *testing.T) {
	t.Run("Icon 图标与强调色切换", func(t *testing.T) {
		tt := newDemoTester(IconGallery)
		for _, label := range []string{
			"搜索", "消息", "通知", "收藏", "喜欢", "相机", "位置", "订单", "设置", "邮件", "更多", "礼物",
		} {
			officialMustShow(t, tt, label)
		}
		officialMustShow(t, tt, "当前强调色：品牌蓝")
		for _, want := range []string{"成功绿", "警示橙", "品牌蓝"} {
			clickLabel(t, tt, "切换强调色")
			officialMustShow(t, tt, "当前强调色："+want)
			// Dynamic 重建图标网格后，图标标题仍在。
			officialMustShow(t, tt, "礼物")
			officialMustShow(t, tt, "搜索")
		}
	})

	t.Run("CapsuleTabs 分区切换与回调计数", func(t *testing.T) {
		tt := newDemoTester(CapsuleTabsOfficial)
		officialMustShow(t, tt, "当前分区：推荐")
		officialMustShow(t, tt, "切换次数：0")
		clickLabel(t, tt, "新品")
		officialMustShow(t, tt, "当前分区：新品")
		officialMustShow(t, tt, "本周上新，抢先体验")
		officialMustShow(t, tt, "切换次数：1")
		clickLabel(t, tt, "热销")
		officialMustShow(t, tt, "当前分区：热销")
		officialMustShow(t, tt, "切换次数：2")
		// 再次点击已选中项：不重复触发 onChange。
		clickLabel(t, tt, "热销")
		officialMustShow(t, tt, "切换次数：2")
		officialMustHide(t, tt, "切换次数：3")
		clickLabel(t, tt, "推荐")
		officialMustShow(t, tt, "当前分区：推荐")
		officialMustShow(t, tt, "切换次数：3")
	})

	t.Run("IndexBar 点击与按住拖动", func(t *testing.T) {
		tt := newDemoTester(IndexBarOfficial)
		officialMustShow(t, tt, "当前索引：A")
		officialMustShow(t, tt, "当前分组：A · 安庆 · 鞍山")
		clickLabel(t, tt, "D")
		officialMustShow(t, tt, "当前索引：D")
		officialMustShow(t, tt, "当前分组：D · 大连 · 东莞")

		// 按住 B 即选中 B，再滑到 F：拖动过程实时更新当前索引。
		rectB, ok := tt.Find("B")
		if !ok {
			t.Fatalf("找不到索引 B：%q", tt.Texts())
		}
		rectF, ok := tt.Find("F")
		if !ok {
			t.Fatalf("找不到索引 F：%q", tt.Texts())
		}
		tt.FingerDown(ui.Point{X: rectB.X + rectB.W/2, Y: rectB.Y + rectB.H/2})
		officialMustShow(t, tt, "当前索引：B")
		tt.FingerMove(ui.Point{X: rectF.X + rectF.W/2, Y: rectF.Y + rectF.H/2})
		tt.Frame()
		officialMustShow(t, tt, "当前索引：F")
		tt.FingerUp(ui.Point{X: rectF.X + rectF.W/2, Y: rectF.Y + rectF.H/2})
		tt.Frame()
		officialMustShow(t, tt, "当前索引：F")
		officialMustShow(t, tt, "当前分组：F · 福州 · 佛山")
	})

	t.Run("Steps 上一步 / 下一步与边界禁用", func(t *testing.T) {
		tt := newDemoTester(StepsOfficial)
		officialMustShow(t, tt, "第 2 / 4 步：确认订单")
		clickLabel(t, tt, "下一步")
		officialMustShow(t, tt, "第 3 / 4 步：在线支付")
		clickLabel(t, tt, "下一步")
		officialMustShow(t, tt, "第 4 / 4 步：完成")
		// 末步「下一步」已禁用：点击不应越界（禁用时可能点不中，两种都可）。
		_ = tt.Click("下一步")
		tt.Frame()
		officialMustShow(t, tt, "第 4 / 4 步：完成")
		clickLabel(t, tt, "上一步")
		officialMustShow(t, tt, "第 3 / 4 步：在线支付")
		clickLabel(t, tt, "上一步")
		officialMustShow(t, tt, "第 2 / 4 步：确认订单")
		clickLabel(t, tt, "上一步")
		officialMustShow(t, tt, "第 1 / 4 步：填写信息")
		// 首步「上一步」已禁用。
		_ = tt.Click("上一步")
		tt.Frame()
		officialMustShow(t, tt, "第 1 / 4 步：填写信息")
		// 回到中间后两个方向都可用。
		clickLabel(t, tt, "下一步")
		officialMustShow(t, tt, "第 2 / 4 步：确认订单")
	})

	t.Run("ImageViewer 打开 / 关闭按钮 / 翻页 / 轻点关闭", func(t *testing.T) {
		tt := newDemoTester(ImageViewerOfficial)
		officialMustShow(t, tt, "查看器尚未关闭")
		officialMustHide(t, tt, "1/3")

		clickLabel(t, tt, "查看图片")
		settle(tt)
		officialMustShow(t, tt, "1/3")

		// 页码只是只读状态；点击右上角关闭按钮关闭，回到页面且不再有遮罩层。
		clickLabel(t, tt, "关闭")
		settle(tt)
		officialMustShow(t, tt, "查看器已关闭 1 次")
		officialMustHide(t, tt, "1/3")

		// 重新打开后左滑到第二张，页码同步（信号 0 起算，展示 1 起算 → 1/3、2/3）。
		clickLabel(t, tt, "查看图片")
		settle(tt)
		officialMustShow(t, tt, "1/3")
		tt.FingerDown(ui.Point{X: 320, Y: 200})
		tt.FingerMove(ui.Point{X: 240, Y: 200})
		tt.FingerMove(ui.Point{X: 100, Y: 200})
		tt.FingerUp(ui.Point{X: 100, Y: 200})
		settle(tt)
		officialMustShow(t, tt, "2/3")
		clickLabel(t, tt, "关闭")
		settle(tt)
		officialMustShow(t, tt, "查看器已关闭 2 次")
		officialMustHide(t, tt, "2/3")

		// 再次打开并轻点图片中心：250ms 延迟后关闭，不会永久遮挡页面。
		clickLabel(t, tt, "查看图片")
		settle(tt)
		officialMustShow(t, tt, "2/3")
		tt.ClickAt(ui.Point{X: 195, Y: 430})
		tt.Advance(320 * time.Millisecond)
		tt.Frame()
		officialMustShow(t, tt, "查看器已关闭 3 次")
		officialMustHide(t, tt, "2/3")
		// 关闭后页面按钮重新可点（弹层确实卸载）。
		clickLabel(t, tt, "查看图片")
		settle(tt)
		officialMustShow(t, tt, "2/3")
		clickLabel(t, tt, "关闭")
		settle(tt)
	})

	t.Run("TextArea 字数统计、最大长度与键盘输入", func(t *testing.T) {
		tt := newDemoTester(TextAreaOfficial)
		officialMustShow(t, tt, "已输入 0 字，还可输入 50 字")
		officialMustShow(t, tt, "0/50")
		if err := tt.Focus("反馈内容"); err != nil {
			t.Fatalf("聚焦反馈内容失败: %v", err)
		}
		tt.Type("界面流畅，交互清晰")
		tt.Frame()
		officialMustShow(t, tt, "已输入 9 字，还可输入 41 字")
		officialMustShow(t, tt, "9/50")
		// 继续输入超过上限：MaxLength(50) 截断到 50 字。
		tt.Type(strings.Repeat("好", 50))
		tt.Frame()
		officialMustShow(t, tt, "已输入 50 字，还可输入 0 字")
		officialMustShow(t, tt, "50/50")
	})

	t.Run("Checkbox 全选 / 半选 / 单选与键盘", func(t *testing.T) {
		tt := newDemoTester(CheckboxOfficial)
		officialMustShow(t, tt, "已选 1 / 3 项")
		officialMustShow(t, tt, "全选框：半选（部分子项已选中）")
		if officialChecked(t, tt, "全选") {
			t.Error("初始全选应为未选中")
		}
		if !officialChecked(t, tt, "邮件通知") {
			t.Error("初始应选中「邮件通知」")
		}
		clickLabel(t, tt, "短信通知")
		officialMustShow(t, tt, "已选 2 / 3 项")
		officialMustShow(t, tt, "全选框：半选（部分子项已选中）")
		clickLabel(t, tt, "站内信")
		officialMustShow(t, tt, "已选 3 / 3 项（全选）")
		officialMustShow(t, tt, "全选框：已选中")
		if !officialChecked(t, tt, "全选") {
			t.Error("全部子项选中后全选应为选中")
		}
		// 点全选取消全部子项。
		clickLabel(t, tt, "全选")
		officialMustShow(t, tt, "未选择任何通知方式")
		officialMustShow(t, tt, "全选框：未选中")
		if officialChecked(t, tt, "全选") {
			t.Error("取消全选后全选应为未选中")
		}
		// 再点全选恢复全部选中。
		clickLabel(t, tt, "全选")
		officialMustShow(t, tt, "已选 3 / 3 项（全选）")
		officialMustShow(t, tt, "全选框：已选中")
		// 取消一个子项 → 半选。
		clickLabel(t, tt, "邮件通知")
		officialMustShow(t, tt, "已选 2 / 3 项")
		officialMustShow(t, tt, "全选框：半选（部分子项已选中）")
		if officialChecked(t, tt, "全选") {
			t.Error("部分子项选中时全选应为未选中（半选）")
		}
		// 键盘 Space 在全选框上恢复全选。
		if err := tt.Focus("全选"); err != nil {
			t.Fatalf("聚焦全选失败: %v", err)
		}
		tt.Key(0, ui.KeySpace)
		tt.Frame()
		officialMustShow(t, tt, "已选 3 / 3 项（全选）")
		officialMustShow(t, tt, "全选框：已选中")
	})

	t.Run("Selector 单选取消、多选与键盘", func(t *testing.T) {
		tt := newDemoTester(SelectorOfficial)
		officialMustShow(t, tt, "杯型：中杯")
		officialMustShow(t, tt, "配料：加珍珠")
		clickLabel(t, tt, "大杯")
		officialMustShow(t, tt, "杯型：大杯")
		// 再次点击当前项：取消选中。
		clickLabel(t, tt, "大杯")
		officialMustShow(t, tt, "杯型：未选择")
		clickLabel(t, tt, "中杯")
		officialMustShow(t, tt, "杯型：中杯")
		// 多选按配料原顺序回显。
		clickLabel(t, tt, "加椰果")
		officialMustShow(t, tt, "配料：加珍珠、加椰果")
		clickLabel(t, tt, "少冰")
		officialMustShow(t, tt, "配料：加珍珠、加椰果、少冰")
		clickLabel(t, tt, "加珍珠")
		officialMustShow(t, tt, "配料：加椰果、少冰")
		// 键盘激活卡片。
		if err := tt.Focus("半糖"); err != nil {
			t.Fatalf("聚焦半糖失败: %v", err)
		}
		tt.Key(0, ui.KeySpace)
		tt.Frame()
		officialMustShow(t, tt, "配料：加椰果、少冰、半糖")
		// 取消所有配料。
		clickLabel(t, tt, "加椰果")
		clickLabel(t, tt, "少冰")
		clickLabel(t, tt, "半糖")
		officialMustShow(t, tt, "配料：未选择")
	})

	t.Run("Slider 拖动、键盘与按钮写回", func(t *testing.T) {
		tt := newDemoTester(SliderOfficial)
		officialMustShow(t, tt, "当前音量：40 / 100")
		rect, ok := tt.Find("音量")
		if !ok {
			t.Fatalf("找不到滑块：%q", tt.Texts())
		}
		y := rect.Y + rect.H/2
		// 滑块内容宽 = 外框减左右 14px 内边距；拖到 80% 处吸附到步长 5 → 80。
		x0 := rect.X + 14 + (rect.W-28)*0.4
		x1 := rect.X + 14 + (rect.W-28)*0.8
		tt.Drag(ui.Point{X: x0, Y: y}, ui.Point{X: x1, Y: y})
		tt.Frame()
		officialMustShow(t, tt, "当前音量：80 / 100")
		// 键盘方向键 +5。
		if err := tt.Focus("音量"); err != nil {
			t.Fatalf("聚焦滑块失败: %v", err)
		}
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		officialMustShow(t, tt, "当前音量：85 / 100")
		clickLabel(t, tt, "静音")
		officialMustShow(t, tt, "当前音量：0 / 100")
		clickLabel(t, tt, "重置 40")
		officialMustShow(t, tt, "当前音量：40 / 100")
	})

	t.Run("Stepper 加减、范围钳制与边界提示", func(t *testing.T) {
		tt := newDemoTester(StepperOfficial)
		officialMustShow(t, tt, "购买数量：2")
		officialMustShow(t, tt, "范围 1–5 件")
		clickLabel(t, tt, "增加")
		officialMustShow(t, tt, "购买数量：3")
		clickLabel(t, tt, "增加")
		clickLabel(t, tt, "增加")
		officialMustShow(t, tt, "购买数量：5")
		officialMustShow(t, tt, "已达上限 5 件")
		// 上界再加：被禁用 / 钳制，不超过 5。
		_ = tt.Click("增加")
		tt.Frame()
		officialMustShow(t, tt, "购买数量：5")
		clickLabel(t, tt, "减少")
		officialMustShow(t, tt, "购买数量：4")
		for i := 0; i < 3; i++ {
			clickLabel(t, tt, "减少")
		}
		officialMustShow(t, tt, "购买数量：1")
		officialMustShow(t, tt, "已达下限 1 件")
		_ = tt.Click("减少")
		tt.Frame()
		officialMustShow(t, tt, "购买数量：1")
		clickLabel(t, tt, "增加")
		officialMustShow(t, tt, "购买数量：2")
	})

	t.Run("Rate 整星与半星评分、清零", func(t *testing.T) {
		tt := newDemoTester(RateOfficial)
		officialMustShow(t, tt, "当前评分：3 星")
		officialMustShow(t, tt, "当前评分：3.5 星")
		starW := float32(31.2)

		whole, ok := tt.Find("整星评分")
		if !ok {
			t.Fatalf("找不到整星评分：%q", tt.Texts())
		}
		wholeY := whole.Y + whole.H/2
		// 第 4 颗星中心 → 4 星。
		x4 := whole.X + 3*starW + starW/2
		tt.ClickAt(ui.Point{X: x4, Y: wholeY})
		tt.Frame()
		officialMustShow(t, tt, "当前评分：4 星")
		// 再点当前分值 → 清零。
		tt.ClickAt(ui.Point{X: x4, Y: wholeY})
		tt.Frame()
		officialMustShow(t, tt, "当前评分：未评分")
		// 第 2 颗星中心 → 2 星。
		tt.ClickAt(ui.Point{X: whole.X + starW + starW/2, Y: wholeY})
		tt.Frame()
		officialMustShow(t, tt, "当前评分：2 星")

		half, ok := tt.Find("半星评分")
		if !ok {
			t.Fatalf("找不到半星评分：%q", tt.Texts())
		}
		halfY := half.Y + half.H/2
		// 第 5 颗星左半 → 4.5 星。
		tt.ClickAt(ui.Point{X: half.X + 4*starW + starW*0.25, Y: halfY})
		tt.Frame()
		officialMustShow(t, tt, "当前评分：4.5 星")
		// 第 2 颗星左半 → 1.5 星。
		tt.ClickAt(ui.Point{X: half.X + starW + starW*0.25, Y: halfY})
		tt.Frame()
		officialMustShow(t, tt, "当前评分：1.5 星")
		// 再点同一半星 → 清零。
		tt.ClickAt(ui.Point{X: half.X + starW + starW*0.25, Y: halfY})
		tt.Frame()
		officialMustShow(t, tt, "当前评分：未评分")
	})

	t.Run("PickerView 点选与拖动滚轮", func(t *testing.T) {
		tt := newDemoTester(PickerViewOfficial)
		officialMustShow(t, tt, "当前选择：周二")
		clickLabel(t, tt, "周五")
		settle(tt)
		officialMustShow(t, tt, "当前选择：周五")
		// 在选中行上按住上拖一行（34 DIP）→ 周六。
		rect, ok := tt.Find("周五")
		if !ok {
			t.Fatalf("找不到滚轮选项「周五」：%q", tt.Texts())
		}
		cx, cy := rect.X+rect.W/2, rect.Y+rect.H/2
		tt.FingerDown(ui.Point{X: cx, Y: cy})
		tt.FingerMove(ui.Point{X: cx, Y: cy - 34})
		tt.FingerMove(ui.Point{X: cx, Y: cy - 34})
		tt.FingerUp(ui.Point{X: cx, Y: cy - 34})
		settle(tt)
		officialMustShow(t, tt, "当前选择：周六")
		// 点按可见的「周四」回到它。
		clickLabel(t, tt, "周四")
		settle(tt)
		officialMustShow(t, tt, "当前选择：周四")
	})

	t.Run("CascadePickerView 省份 / 城市 / 区县联动与拖动", func(t *testing.T) {
		tt := newDemoTester(CascadePickerViewOfficial)
		officialMustShow(t, tt, "当前省份：浙江")
		officialMustShow(t, tt, "浙江")
		officialMustShow(t, tt, "杭州")
		officialMustShow(t, tt, "西湖")
		clickLabel(t, tt, "江苏")
		settle(tt)
		officialMustShow(t, tt, "当前省份：江苏")
		officialMustShow(t, tt, "南京")
		officialMustShow(t, tt, "苏州")
		officialMustShow(t, tt, "玄武")
		officialMustHide(t, tt, "杭州")
		officialMustHide(t, tt, "宁波")
		clickLabel(t, tt, "苏州")
		settle(tt)
		officialMustShow(t, tt, "姑苏")
		officialMustHide(t, tt, "玄武")
		// 切回浙江：第二列沿用已选索引 1（宁波），第三列联动为海曙。
		clickLabel(t, tt, "浙江")
		settle(tt)
		officialMustShow(t, tt, "当前省份：浙江")
		officialMustShow(t, tt, "海曙")
		officialMustHide(t, tt, "姑苏")
		// 在省份列按住上拖一行到江苏。
		rect, ok := tt.Find("浙江")
		if !ok {
			t.Fatalf("找不到省份「浙江」：%q", tt.Texts())
		}
		cx, cy := rect.X+rect.W/2, rect.Y+rect.H/2
		tt.FingerDown(ui.Point{X: cx, Y: cy})
		tt.FingerMove(ui.Point{X: cx, Y: cy - 34})
		tt.FingerMove(ui.Point{X: cx, Y: cy - 34})
		tt.FingerUp(ui.Point{X: cx, Y: cy - 34})
		settle(tt)
		officialMustShow(t, tt, "当前省份：江苏")
	})

	t.Run("Empty 描述展示与点击回调", func(t *testing.T) {
		tt := newDemoTester(EmptyOfficial)
		officialMustShow(t, tt, "暂无收藏，点击空状态区域试试")
		officialMustShow(t, tt, "尚未点击空状态")
		clickLabel(t, tt, "暂无收藏，点击空状态区域试试")
		officialMustShow(t, tt, "已点击空状态 1 次")
		clickLabel(t, tt, "暂无收藏，点击空状态区域试试")
		officialMustShow(t, tt, "已点击空状态 2 次")
		officialMustHide(t, tt, "尚未点击空状态")
	})

	t.Run("Result 三态切换与结果区按钮", func(t *testing.T) {
		tt := newDemoTester(ResultOfficial)
		officialMustShow(t, tt, "支付成功")
		officialMustShow(t, tt, "订单已提交，预计明天送达")
		officialMustShow(t, tt, "查看订单")
		officialMustShow(t, tt, "操作按钮尚未点击")

		clickLabel(t, tt, "失败")
		officialMustShow(t, tt, "支付失败")
		officialMustShow(t, tt, "银行卡余额不足，请更换支付方式")
		officialMustShow(t, tt, "重新支付")
		officialMustHide(t, tt, "查看订单")
		officialMustHide(t, tt, "支付成功")

		clickLabel(t, tt, "重新支付")
		officialMustShow(t, tt, "等待支付")
		officialMustShow(t, tt, "订单已创建，请在 30 分钟内完成支付")
		officialMustShow(t, tt, "模拟支付成功")
		officialMustShow(t, tt, "已点击操作按钮 1 次")

		clickLabel(t, tt, "模拟支付成功")
		officialMustShow(t, tt, "支付成功")
		officialMustShow(t, tt, "已点击操作按钮 2 次")
		clickLabel(t, tt, "查看订单")
		officialMustShow(t, tt, "已点击操作按钮 3 次")

		clickLabel(t, tt, "等待")
		officialMustShow(t, tt, "等待支付")
		clickLabel(t, tt, "成功")
		officialMustShow(t, tt, "支付成功")
		officialMustHide(t, tt, "等待支付")
	})

	t.Run("PasscodeInput 密码点 / 明文 / 退格 / 重置", func(t *testing.T) {
		tt := newDemoTester(PasscodeOfficial)
		officialMustShow(t, tt, "密码 0 位 · 明文 2 位")
		officialMustShow(t, tt, "错误态（红色描边 + 抖动）")
		if err := tt.Focus("支付密码"); err != nil {
			t.Fatalf("聚焦支付密码失败: %v", err)
		}
		tt.Type("123456")
		tt.Frame()
		officialMustShow(t, tt, "密码 6 位 · 明文 2 位")
		if err := tt.Focus("明文验证码"); err != nil {
			t.Fatalf("聚焦明文验证码失败: %v", err)
		}
		tt.Type("34")
		tt.Frame()
		officialMustShow(t, tt, "密码 6 位 · 明文 4 位")
		// 重置按钮清空密码与明文信号。
		clickLabel(t, tt, "重置验证码")
		officialMustShow(t, tt, "密码 0 位 · 明文 0 位")
		// 退格路径：输入 12 后退格 → 1 位。
		if err := tt.Focus("支付密码"); err != nil {
			t.Fatalf("重置后聚焦支付密码失败: %v", err)
		}
		tt.Type("12")
		tt.Frame()
		officialMustShow(t, tt, "密码 2 位 · 明文 0 位")
		tt.Key(0, ui.KeyBackspace)
		tt.Frame()
		officialMustShow(t, tt, "密码 1 位 · 明文 0 位")
	})

	t.Run("FloatingBubble 点击与拖拽不误触点击", func(t *testing.T) {
		tt := newDemoTester(FloatingBubbleOfficial)
		officialMustShow(t, tt, "点击次数：0")
		officialMustShow(t, tt, "位置：尚未拖动")
		clickLabel(t, tt, "悬浮气泡")
		officialMustShow(t, tt, "点击次数：1")

		rect, ok := tt.Find("悬浮气泡")
		if !ok {
			t.Fatalf("找不到悬浮气泡：%q", tt.Texts())
		}
		cx, cy := rect.X+rect.W/2, rect.Y+rect.H/2
		tt.FingerDown(ui.Point{X: cx, Y: cy})
		tt.FingerMove(ui.Point{X: cx + 90, Y: cy + 60})
		tt.FingerUp(ui.Point{X: cx + 90, Y: cy + 60})
		tt.Frame()
		tt.Advance(500 * time.Millisecond)
		if !officialHasTextPrefix(tt, "位置：x=") {
			t.Fatalf("拖动后未回显新位置：%q", tt.Texts())
		}
		officialMustHide(t, tt, "位置：尚未拖动")
		// 拖动松手不触发 onClick。
		officialMustShow(t, tt, "点击次数：1")
		// 拖到新位置后仍可点按。
		clickLabel(t, tt, "悬浮气泡")
		officialMustShow(t, tt, "点击次数：2")

		// 拖动过程中触发取消：不产生点击。
		rect, ok = tt.Find("悬浮气泡")
		if !ok {
			t.Fatalf("拖动后找不到悬浮气泡：%q", tt.Texts())
		}
		cx, cy = rect.X+rect.W/2, rect.Y+rect.H/2
		tt.FingerDown(ui.Point{X: cx, Y: cy})
		tt.FingerMove(ui.Point{X: cx - 30, Y: cy + 20})
		tt.FingerCancel()
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		officialMustShow(t, tt, "点击次数：2")
	})
}
