package golden

import (
	"fmt"
	"hash/crc32"
)

// controlGroupSlugs 把 samples 的示例分组名映射为 ASCII 文件名片段。
// Go 模块 zip 只接受 ASCII 可打印字符，基线文件名不能直接含中文标点。
var controlGroupSlugs = map[string]string{
	"Button":     "button",
	"Typography": "typography",
	"Divider":    "divider",
	"输入框":        "input",
	"选择控件":       "select",
	"数据展示":       "display",
	"反馈":         "feedback",
	"导航":         "nav",
	"布局":         "layout",
	"IDE 风格":     "ide",
	"主题与本地化":     "theme",
	"表格":         "table",
	"缺口控件":       "extra",
	"原生补充":       "native",
}

// ControlFile 返回逐示例截图的基线文件名：<分组 ASCII 标识>-<示例序号>-<组合>.png。
// 示例序号（从 1 开始）与分组内顺序绑定；同一分组内序号唯一，因此不需要把
// 标题写进文件名（标题是中文且可能变化，放进去会破坏模块 zip 的路径约束）。
func ControlFile(group string, index int, combo string) string {
	slug, ok := controlGroupSlugs[group]
	if !ok {
		// 未登记的新分组用分组名的短哈希保证 ASCII 且不与其他分组撞名。
		slug = fmt.Sprintf("group-%04x", crc32.ChecksumIEEE([]byte(group))&0xffff)
	}
	return fmt.Sprintf("%s-%02d-%s.png", slug, index+1, combo)
}
