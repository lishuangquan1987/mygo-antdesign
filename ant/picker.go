package ant

import (
	"fmt"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// pickerCellColorMotion 对齐 antd date-picker/style/panel.js:478-497：
// time-panel-cell-inner 的 background-color 200ms（未写 timing-function → CSS
// 默认 ease）。本库 TimeInput 的小时 / 分钟选项在选中底与悬停底间切换；
// 同时复用于时钟后缀按钮的 hover 背景：picker suffix 声明 opacity/color
// motionDurationMid（date-picker/style/index.js:156-164，200ms CSS ease）。
var pickerCellColorMotion = ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}

// DateInput 日期选择框（antd DatePicker）。date 由调用方以信号持有（v2）：
// 选项复用 ControlOption（Size / Disabled / OnChange / AriaLabel / Invalid 与
// Warning 生效；Loading / Placeholder / AllowClear / OnSubmit 不生效）。
// InputReadOnly 半生效：原生外框进入只读（键盘不可改值），但点击仍会弹出的
// 原生选择层不受 ReadOnly 拦截（Enter 不产生 Submitted，占位文字由原生按
// 日期格式绘制）：
//
//	birthday := ui.NewSignal(time.Time{})
//	ant.DateInput(birthday, ant.OnChange(app.validate))
func DateInput(date *ui.Signal[time.Time], opts ...ControlOption) ui.Element {
	return wrapPicker(func() ui.Element { return ui.DateInput(date) }, opts)
}

// TimeInputShowSecond 开启 TimeInput 面板的秒列（默认关闭）：HH/MM/SS 三列，
// 秒列候选 0–59（受 TimeInputSteps 秒步进约束）。只影响 TimeInput 面板，其它
// 控件忽略。关闭时保持旧两列 HH/MM、选小时 / 分钟仍保留 tm 原有秒与纳秒且点
// 分钟提交关闭；开启后点小时 / 分钟保持打开、点秒提交关闭，写回所选秒并保留
// 纳秒（零值仍按当天日期承载、纳秒 0）。与 TimeInputUse12Hours 同用时末列是
// AM/PM：点小时 / 分钟 / 秒都保持打开，点 AM/PM 才提交关闭（NeedConfirm 下
// 仍由「确定」提交）。
func TimeInputShowSecond() ControlOption {
	return func(c *controlConfig) { c.timeShowSecond = true }
}

// TimeInputSteps 设置 TimeInput 时间面板小时 / 分钟 / 秒列的步进（antd
// hourStep / minuteStep / secondStep）。候选为 0, step, 2step… ≤ 23（时）或
// 59（分、秒），不要求整除上限。hour 超过 23、minute / second 超过 59 或任一
// 步长 <= 0 时该列回落 1（整数签名没有 NaN）。秒步进仅在 TimeInputShowSecond
// 开启时生效。不传时三列均为 1，即旧的全集 0..23 / 0..59。
//
// 当前值不在候选集中时按「向下对齐」：该列选中 / 滚动 / 键盘起点取不大于当前
// 值的最大候选（候选含 0，必有结果）；↑ 取前一项、↓ 取后一项并首尾循环。
// 12 小时制（TimeInputUse12Hours）下小时先按当前值的半天筛选候选再对齐
// （不足则取该半天最小候选；半天由当前/目标值决定，不交由全 24h 对齐结果）：
// 初始草稿 / 打开快照（14:30 + Steps(5) → PM 15，而不是落到 AM 10）、普通列
// 点击 / 键盘、Now、AM/PM 跨半天都优先保持当前/目标半天，不会静默翻半天；
// 仅当前半天没有任何可用小时时才回退旧全 24h 禁用对齐。
// 任一次改值（点击或键盘）还会把其它未落候选的列向下对齐，故写回 tm 的时 /
// 分 / 秒（秒仅开启秒列时）都是候选值。只影响 TimeInput 面板，原生分段输入与
// 其它控件不变；默认步长 1 时对齐结果即原值。
func TimeInputSteps(hour, minute, second int) ControlOption {
	return func(c *controlConfig) {
		c.timeHourStep, c.timeMinuteStep, c.timeSecondStep = hour, minute, second
	}
}

// TimeInputShowNow 在 TimeInput 面板底部显示「此刻」按钮（默认关闭）。文案取
// locale.TimeNow（空串回退 DefaultLocale().TimeNow，默认「此刻」），可 Tab
// 聚焦、Enter/Space 触发，不抢面板打开时小时列的初始焦点。点击写入当前时刻并
// 关闭面板：零值以今天日期承载当前时 / 分 / 秒；非零值保留原日期与 location，
// 按该 location 取当前时 / 分 / 秒；纳秒归零。配置了 TimeInputSteps 时同列候选
// 同样向下对齐（秒步进仅在开启秒列时参与）；秒列关闭时仍写入当前秒。tm 已等于
// 目标时不写值、不回调 OnChange（仍关闭面板）；真实变化调用 OnChange 一次。
func TimeInputShowNow() ControlOption {
	return func(c *controlConfig) { c.timeShowNow = true }
}

// TimeInputNeedConfirm 为 TimeInput 启用草稿确认模式（antd TimePicker 的
// needConfirm，默认关＝保持本库旧行为）。上游 antd 6.7.2 依赖的
// @rc-component/picker 1.17.0 在 TimePicker / showTime 上 needConfirm 缺省为
// true（useFilledProps.mjs：needConfirm ?? multipleInteractivePicker）；本库为
// 向后兼容按加法式默认关闭，仅显式传入本选项才开启。只影响 TimeInput，其它
// 控件忽略。
//
// 开启后，面板内点选小时 / 分钟 / 秒以及 ↑↓、Home/End 只更新草稿高亮与各列
// 草稿选中态：不写 tm、不调用 OnChange，面板保持打开，焦点仍由被点击 / 导航的
// 列持有。面板底部出现「取消」/「确定」按钮（文案取 Locale.Cancel / Locale.Ok，
// 空串回退 DefaultLocale 的对应文案）；若同时传入 TimeInputShowNow，则页脚
// 从左到右为 此刻 → 取消 → 确定（对齐 rc-picker Footer 中 Now 在 OK 之前，
// 本地在二者之间插入取消）。按钮可 Tab 聚焦、Enter/Space 触发，不抢面板打开时
// 小时列的初始焦点。
//   - 确定：把草稿按旧写回规则提交（保留既有日期、未开秒列时的原秒与纳秒；
//     零值以今天日期承载；Steps 向下对齐；开启秒列时写回所选秒并保留原纳秒）。
//     真实变化写 tm 并调用 OnChange 一次，无变化仍关闭面板但不回调。草稿仍含
//     禁用时段的值（或目标值本身落在禁用时段）时「确定」为 Disabled，点不提交。
//   - 取消 / Esc / 外部点击 / 再次点击时钟按钮：丢弃草稿、不写不回调；重新打开
//     时草稿重新初始化为当前 tm 按 Steps 向下对齐的列候选。面板打开期间 tm 被
//     外部修改时，草稿也会跟随新 tm 重新初始化。
//   - 键盘：非末列 Enter 仍移到下一列；末列 Enter 不再关闭（旧模式才关闭），
//     而是把焦点移到「确定」按钮（草稿无效时「确定」不可聚焦，焦点留在列上）。
//     任一列 Esc 丢弃草稿并关闭。
//   - 与 TimeInputShowNow 组合：沿用上游行为（rc-picker 1.17.0 SinglePicker 的
//     onNow → onPresetSubmit → triggerSubmitChange + 关闭），「此刻」永远立即按
//     Now 规则写入、调用 OnChange 一次并关闭面板，即使 needConfirm 开启；草稿被
//     丢弃，不经过「确定」按钮（「此刻」与当前 tm 相等时仍关闭、不回调）。
//   - 列切换 / 焦点仍在列上；选项的 AccessSelected、ActiveDescendant 与滚动
//     reveal 都跟随草稿而非 tm。
//
// 不传本选项时（默认）面板结构、几何、像素、键盘与提交行为与旧版完全一致。
func TimeInputNeedConfirm() ControlOption {
	return func(c *controlConfig) { c.timeNeedConfirm = true }
}

// TimeInputDisabledHours 按回调返回的禁用小时列表禁用 TimeInput 小时列
// （对应 antd disabledTime 的 disabledHours；本地适配为无参、直接返回 []int）。
// 只影响 TimeInput 面板，其它控件忽略；fn 为 nil 等价未传（不过滤）。
//
// 语义对齐 antd 6.7.2 / @rc-component/picker 1.17.0（useTimeInfo.generateUnits
// + TimeColumn + findValidateTime）：
//   - 禁用时段在 TimeInputSteps 生成的候选之后应用：候选里命中禁用列表的值仍
//     渲染但 AccessDisabled=true、文字用主题禁用色、不响应 hover / 点击，键盘
//     ↑↓ / Home/End 跳过；不在 Steps 候选里的禁用值无影响。
//   - 回调返回的负数、超出 0..23 的值与重复值忽略。
//   - 默认保持可见并置灰（对齐 antd 默认 hideDisabledOptions=false）；可另传
//     TimeInputHideDisabledOptions() 在禁用回调生效时把禁用项从列中移除（见该
//     选项 godoc）。
//   - 某列全部候选都禁用时，该列仍渲染全部置灰选项，键盘在该列无可用目标
//     （↑↓ / Home/End 不改变草稿），NeedConfirm 下「确定」保持 Disabled；
//     非 NeedConfirm 下点击不会写入非法时间。
//   - 当前 tm 落在禁用小时时保持原样选中显示（AccessSelected=true 且
//     Disabled），但不可点选。NeedConfirm 下「确定」Disable（含未改动草稿），
//     不能把禁用值写回；非 NeedConfirm 下点击任一可用项会先把结果按
//     findValidateTime 的「向下取不大于当前值的最大可用候选，否则取最小可用
//     候选」规则对齐到可用候选再提交；对齐不出合法组合时本次点击不写值、不
//     回调、不关闭、不改草稿。「此刻」也先按同一规则对齐（含 Steps）；某列完全
//     没有可用候选时「此刻」不写值、不回调、不关闭面板。
//   - 回调不缓存：面板构建 / 绘制与每次交互都会重新读取（可能多次调用），便于
//     按当前时间动态禁用；请保持纯函数且开销小。
func TimeInputDisabledHours(fn func() []int) ControlOption {
	return func(c *controlConfig) { c.timeDisabledHours = fn }
}

// TimeInputDisabledMinutes 按回调返回的禁用分钟列表禁用 TimeInput 分钟列
// （对应 antd disabledTime 的 disabledMinutes；本地适配为 func(hour int) []int）。
// 只影响 TimeInput 面板，其它控件忽略；fn 为 nil 等价未传（不过滤）。
//
// fn 收到的 hour 是当前面板的小时：显示 / 判断草稿时为当前草稿（NeedConfirm）
// 或按 Steps 向下对齐后的当前 tm 小时（旧模式）；选中小时并归一化时传对齐后
// 的可用小时。返回值在 TimeInputSteps 的分钟候选之后应用，负数、超出 0..59、
// 重复值忽略。禁用项保持可见、置灰、AccessDisabled=true、不可点击，键盘 ↑↓ /
// Home/End 跳过；列内全部候选禁用时的显示 / 键盘 / 确定规则、当前分钟落在禁用
// 时段的显示与提交策略同 TimeInputDisabledHours（保留当前选中显示但不可选，
// NeedConfirm 下「确定」Disable；非 NeedConfirm 下把结果向下对齐到可用分钟，
// 对齐不出合法组合则不写、不回调、不关闭）。与 ShowSecond / Steps / ShowNow /
// NeedConfirm 全部组合生效；回调不缓存，每次求值重新读取。
func TimeInputDisabledMinutes(fn func(hour int) []int) ControlOption {
	return func(c *controlConfig) { c.timeDisabledMinutes = fn }
}

// TimeInputDisabledSeconds 按回调返回的禁用秒列表禁用 TimeInput 秒列
// （对应 antd disabledTime 的 disabledSeconds；本地适配为
// func(hour, minute int) []int）。只影响 TimeInput 面板，其它控件忽略；fn 为
// nil 等价未传（不过滤）。
//
// fn 收到的 hour / minute 是当前面板的小时与分钟：显示 / 判断草稿时为当前草稿
// （NeedConfirm）或按 Steps 向下对齐后的当前 tm（旧模式）；选中小时 / 分钟并
// 归一化时传对齐后的可用小时与可用分钟。返回值在 TimeInputSteps 的秒候选之后
// 应用，负数、超出 0..59、重复值忽略。禁用项保持可见、置灰、AccessDisabled、
// 不可点击，键盘 ↑↓ / Home/End 跳过；列内全部候选禁用时的显示 / 键盘 / 确定
// 规则、当前秒落在禁用时段的显示与提交策略同 TimeInputDisabledHours。
//
// 秒回调仅在 TimeInputShowSecond 开启时对秒列生效；未开启秒列时秒列不存在，
// 回调不参与（秒保持既有「保留原秒与纳秒」规则，Now 写当前秒原样），即使传入也
// 不影响旧行为。开启秒列时与 ShowNow / Steps / NeedConfirm 全部组合生效；
// 回调不缓存，每次求值重新读取。
func TimeInputDisabledSeconds(fn func(hour, minute int) []int) ControlOption {
	return func(c *controlConfig) { c.timeDisabledSeconds = fn }
}

// TimeInputHideDisabledOptions 在禁用时段生效时隐藏被禁用的时段选项（antd
// TimePicker 的 hideDisabledOptions，默认 false；无参开关，默认关＝旧的全量
// 可见行为）。只影响 TimeInput 的**小时 / 分钟 / 秒**列；12 小时制下追加的
// AM/PM 列按上游不参与隐藏（rc-picker 的 meridiemUnits 独立生成，某半天没有
// 可用小时时仍保留该半天并置灰 Disabled）；其它控件忽略。
//
// 语义（对齐 antd 6.7.2 / @rc-component/picker 1.17.0 useTimeInfo.generateUnits：
// `if (!disabled || !hideDisabledOptions) units.push(...)`）：
//   - 仅在至少一个可见列配置了禁用回调时生效（TimeInputDisabledHours /
//     Minutes / Seconds；秒回调还必须开启 TimeInputShowSecond）。未传禁用回调、
//     回调和 nil 等价、或只传了未开启秒列的秒回调时保持旧的全量可见，隐藏选项
//     不改变任何像素。
//   - 候选先生成（小时 0..23、分 / 秒 0..59，受 TimeInputSteps 约束），再按
//     禁用集合过滤：只移除被回调禁用的候选；Steps 造成的步进空缺本来就不在候选
//     里，保持缺席（"只对禁用项生效"）。负数、超范围、重复的禁用值仍忽略。
//   - 被隐藏的项不渲染：列中不存在对应 option 节点，因此不再有 AccessDisabled
//     的禁用项，读屏与遍历只会看到合法组合；↑↓ / Home / End 仍按"可用候选"导
//     航（隐藏与否结果一致，跳过禁用值），滚动 reveal 与 listbox 的
//     ActiveDescendant 也按可见（已过滤）列表定位。
//   - 当前 tm / 草稿落在被隐藏的禁用值时：值本身保持不变（字段仍显示原值，
//     草稿仍持有该值），该列**没有选中行**（值不在可见列表里）；ActiveDescendant
//     与滚动定位落在可见列表中"不大于当前值的最大候选"，没有则取第一个可见候选
//     （与 findValidateTime 的向下对齐 / 回绕规则一致）。合法性判断不变：当前值
//     仍被视为无效，NeedConfirm 下「确定」保持 Disabled；非 NeedConfirm 下点别的
//     可用项、或「此刻」，仍先经 normalize 向下对齐到可用候选，对齐不出合法组合
//     则不写值、不回调、不关闭（点击的列自身保持原草稿）。
//   - 某列**全部候选都被禁用**（隐藏后该列空）：该 listbox 仍渲染且可聚焦，但
//     没有任何 option 行；↑↓ / Home / End 无可用目标（不改变草稿），不会写入
//     非法值，也不会因空列表下标越界 panic。此时该列不设置 ActiveDescendant（无
//     目标可指；若此前曾指向旧选项，旧节点已随过滤移除，不再存在于可访问树），
//     滚动保持 0。NeedConfirm 下「确定」Disabled；「此刻」不写、不回调、不关闭。
//   - 回调不缓存：显示 / 绘制与每次交互重新读取；被隐藏列的交互不会读取/点击
//     已不存在的禁用项（禁用回调仍可能被多次调用，请保持纯函数）。
//
// 与其它选项组合：Steps 候选先于过滤；ShowSecond 决定秒列与秒回调是否参与；
// NeedConfirm 下过滤随草稿（小时决定分钟禁用集、时 + 分决定秒禁用集）动态重建，
// 当前禁用值 / 空列策略同上；ShowNow 立即写入规则不变（对齐失败则 no-op）；
// Use12Hours 下小时列先按当前半天展示、再移除其中被禁用的小时，AM/PM 仍置灰
// 不隐藏。不传本选项时（默认）全部候选保留并置灰，与旧版逐字节一致。
func TimeInputHideDisabledOptions() ControlOption {
	return func(c *controlConfig) { c.timeHideDisabled = true }
}

// TimeInputUse12Hours 启用 TimeInput 的 12 小时制（antd TimePicker 的
// use12Hours，默认 false；无参开关，默认关＝旧的 24 小时制行为与原生
// ui.TimeInput 字段完全不变）。只影响 TimeInput，其它控件忽略。
//
// 上游核实（antd 6.7.2 TimePicker 文档 + @rc-component/picker 1.17.0
// TimePanelBody / useTimeInfo / TimeColumn）：
//   - 面板列顺序：小时 → 分钟 →（开启秒列时）秒 → AM/PM；AM/PM 是**最后**一列
//     （rc-picker TimePanelBody 依次渲染 hour / minute / second / millisecond /
//     meridiem；本地无毫秒列）。小时列标签 `leftPad(h%12||12, 2)`，即
//     "12","01",…,"11"（带两位补零）；面板宽度比 24h 多一列（16 主题单位）。
//   - 小时候选仍由 0..23 按 TimeInputSteps 生成，再只展示当前草稿小时所在的半天
//     （<12 为 AM：0..11；≥12 为 PM：12..23）。Step 候选被半天过滤后可能只剩
//     一两个（如 hourStep 5：AM 为 12/05/10，PM 为 03/08），标签按上面的映射。
//   - 初始草稿 / 打开快照（snapped）：12 小时制先按**当前值的半天**
//     `halfOf(cur.Hour())` 筛选小时 Step 候选，再在该半天候选内按既有规则向下
//     对齐（不大于当前值的最大候选；不足则取该半天最小候选）——半天由用户当前
//     值决定，绝不由全 24h 向下对齐的结果决定。例：Steps(5,1,1) + tm=14:30 →
//     PM 候选 15/20 → 初始草稿 15（面板选中 "03" / 下午；字段仍显示原值
//     "2 下午"），只改分钟 31 提交 15:31 而不是 10:31；tm=08:30 → AM 候选
//     0/5/10 → 05（"05" / 上午），改分钟提交 05:31。NeedConfirm 初始草稿 /
//     重开 / 外部 tm 同步 / 复位用同一快照；当前半天没有任何 Step 候选（防御；
//     有效步长下 AM 恒含 0、PM 恒含 ≥12 候选）时回退旧全 24h 对齐。当前半天
//     候选被禁用 / 隐藏时的"空列 / 无选中 / 确定 Disabled / 当前禁用值"仍沿用
//     既有特殊路径，不在快照阶段跨半天。
//   - TimeInputDisabledHours 返回值仍是 **0..23**（上游 generateUnits(0,23,..)
//     直接比较）；TimeInputDisabledMinutes(hour) / DisabledSeconds(hour, minute)
//     收到的 hour 是**真实 24 小时值 0..23**（不是 1..12 的显示小时），minute
//     仍是 0..59（上游 getMinuteUnits(validHour) / getSecondUnits(validHour,
//     validMinute)，validHour 来自 rowHourUnits 的 unit.value）。显示 / 草稿 /
//     对齐阶段与 24 小时制完全相同，只额外做"当前半天"过滤。
//   - AM/PM 列两个选项的文案取 Locale.TimeAM / TimePM（空串回退
//     DefaultLocale().TimeAM / TimePM，默认「上午 / 下午」，对齐 antd zh_CN 的
//     AM/PM 列：rc-picker 以 9 点 / 15 点生成标签，dayjs zh-cn 返回 上午 / 下午；
//     本地字段复用同一对文案，不细分 dayjs zh-cn 在其它小时可能给出的 凌晨 /
//     早上 / 中午 / 晚上 变体）；AM 的值为半天 0（0..11）、PM 为半天 1（12..23）。某半天
//     在小时候选里没有任何可用（未禁用）选项时，该 AM/PM 选项 Disabled（上游
//     `rowHourUnits.every(h => h.disabled || !isAM(h.value))`），仍在列中（不因
//     TimeInputHideDisabledOptions 隐藏），不可点击、键盘跳过。
//   - 当前值与普通改值：12 小时制的半天与 AM/PM 选中由**当前半天内对齐后的
//     草稿小时**决定（默认步长 1 时即当前 tm 小时；见上条 14:30 → 15 PM /
//     08:30 → 05 AM）。点击小时 / 分钟 / 秒与普通列键盘改值后，normalize12 先
//     在当前草稿半天内按 Steps + 生效禁用对齐小时并级联分 / 秒（保持半天；
//     e.g. 当前 PM 草稿 15 被隐藏禁用而 PM 还有可用 20 → 对齐到 20，不落到
//     AM 的 10）；只有当前半天**没有任何可用小时**时才回退旧的全 24h
//     findValidateTime 禁用路径（可能落到另一半天；全无可用则 valid=false →
//     不写 / 不关 / NeedConfirm 不可确认）。「此刻」同规则：先按当前时刻所在
//     半天对齐小时，再半天内 Steps + 禁用级联；当前半天无可用小时时回退旧全
//     24h 禁用对齐（小时间全禁用仍 no-op）。字段始终显示 tm 原值（如字段
//     "2 下午" 对应面板 PM 15 "03 下午"，不再出现字段下午而面板上午的翻半天）。
//   - 点击 AM/PM：把草稿小时改为"当前草稿小时 % 12 + 12×目标半天"（即 AM→PM 加
//     12、PM→AM 减 12；23:30 点 AM → 11:30），保持分 / 秒；随后**无条件**在
//     **目标半天**的 Step 候选内按 findValidateTime 规则向下对齐并跳过生效的
//     禁用项，再级联对齐分钟 / 秒（Steps 与禁用同时参与；没有禁用回调时 Steps
//     也照样对齐，不会写出 h%12+12×half 这种非候选小时），且不会把目标半天
//     交给全 24h 对齐结果（目标半天有可用候选时必落在该半天内；例如 0 AM 点
//     下午 → 目标 12 → PM 最小候选 15，而非全量向下取到 10 AM），对齐不出合法
//     组合同样 no-op（NeedConfirm 下保留对齐后的草稿；默认步长 1 且无禁用时
//     h%12+12×half 本身就是候选，与旧行为一致）。非 NeedConfirm 下
//     点 AM/PM 是最后一列：写值（真实变化才回调 OnChange）并关闭；NeedConfirm 下
//     只改草稿、面板保持打开，「确定」按草稿提交。键盘上 AM/PM 列 ↑↓ 在可用
//     半天间循环、Home/End 取首个 / 末个可用半天（目标半天 Disabled 则跳过），
//     两条跨半天路径与点击一样在**目标半天内**无条件对齐候选并级联分 / 秒；
//     ←→ 在相邻列间移动，Enter 在最后一列关闭（NeedConfirm 下聚焦「确定」）。
//     AM/PM 列本身的 ↑↓ 不是"小时 ±1"——小时列 ↑↓ 只在当前半天内按候选循环
//     （↑ 取上一项、↓ 取下一项并首尾循环；11 AM ↓ 回到 12 AM，与上游小时列只
//     含当前半天候选一致），跨半天用 AM/PM 列。
//   - 与 TimeInputShowSecond / Steps / ShowNow / NeedConfirm /
//     TimeInputHideDisabledOptions 全部组合生效：秒列插在分钟和 AM/PM 之间；
//     非 NeedConfirm 下点击保持打开的列是小时 / 分钟 / 秒（末列是 AM/PM，只有
//     点 AM/PM 才提交关闭，无秒列时点分钟也不关闭）；Steps 只影响候选；「此刻」
//     照旧按真实当前时刻取 24h 时 / 分 / 秒，先按当前时刻所在半天对齐 Steps
//     候选（不足取该半天最小候选），再在该半天内做禁用对齐；当前半天无可用
//     小时时才回退旧全 24h 禁用对齐（全禁用仍 no-op）；NeedConfirm 下仍立即
//     写值并关闭；隐藏只移除小时 / 分 /
//     秒里被禁用的项，小时列的空列 / 当前禁用值 / ActiveDescendant / reveal 策
//     略同 TimeInputHideDisabledOptions；AM/PM 仍保留置灰。
//   - 字段显示与编辑：MyGo 原生 ui.TimeInput 只能跟随窗口级 Context.Region 的
//     HourCycle，没有按控件切换 12h 的选项（Region 是窗口 / 系统设置，不能为单
//     个控件覆盖），所以开启本选项时 TimeInput 改用本包自绘的 12 小时分段字段
//     （未开启时仍是原生 ui.TimeInput，逐字节不变）：显示 `h:mm` 或开启
//     ShowSecond 时 `h:mm:ss`，后接空格与 TimeAM / TimePM（h 为 1..12、不补零，
//     0→12、12→12、23→11；分钟 / 秒两位补零）。小时段可点击后键入 1–12（键入
//     "12" 在 AM 得到 0 点、在 PM 得到 12 点）、↑↓ 在当前半天内按 12→1…11 循
//     环；分钟 / 秒段键入两位数字、↑↓ 按 60 循环；AM/PM 段点击、↑↓、键入 A/P
//     切换半天；←→ 与 Tab 在小时 → 分钟 →[秒 →] AM/PM → 时钟按钮间移动；键入
//     完两位小时 / 分钟（开启秒列时）/ 秒后自动移到下一段。字段始终读写 tm 的
//     24 小时值：非零值保留原日期、location、未展示的秒与纳秒（开启 ShowSecond
//     时写回所选秒并保留纳秒）；零值首次编辑以当天日期承载（与面板旧规则一致，
//     纳秒 0）；字段编辑不套用 Steps、不检查禁用回调（禁用只约束面板，与旧
//     原生字段一致），不改变面板当前是否打开；每次真实变化写入 tm 并触发
//     OnChange 一次（NeedConfirm 只约束面板选择，字段编辑与旧行为一样直接写
//     tm）；Disabled / InputReadOnly 时字段不可编辑。字段的读屏语义是 RoleGroup
//     （控件标签）+ 若干 RoleStepper，朗读名沿用原生字段的英文 hour/minute/
//     second/AM-PM 词并带当前值（如 "开始时间 hours 3 下午"），AM/PM 文案走
//     Locale；外部 tm 变化时字段文本与朗读名同步。
//
// 不传本选项时（默认）面板与原生字段、像素、键盘、提交与旧版完全一致。
func TimeInputUse12Hours() ControlOption {
	return func(c *controlConfig) { c.timeUse12Hours = true }
}

// timeInputStep 归一化时间列步长：<=0 或超过列上限（23 / 59）都回落 1。上限即
// 列最大取值（步长大于上限只会留下候选 0，无意义），整数签名不存在 NaN。
func timeInputStep(step, max int) int {
	if step <= 0 || step > max {
		return 1
	}
	return step
}

// timeInputCandidates 生成 0, step, 2step… ≤ max 的候选值，不要求整除上限。
func timeInputCandidates(max, step int) []int {
	step = timeInputStep(step, max)
	out := make([]int, 0, max/step+1)
	for v := 0; v <= max; v += step {
		out = append(out, v)
	}
	return out
}

// timeInputFloorIndex 当前值不在候选集中时的「向下对齐」规则：取不大于当前值
// 的最大候选下标。候选必含 0 且取值非负，故总能命中某一项。
func timeInputFloorIndex(cands []int, v int) int {
	lo, hi := 0, len(cands)-1
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if cands[mid] <= v {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return lo
}

// timeInputActive 当前值向下对齐后的候选值（列表选中 / 滚动 / 键盘起点）。
func timeInputActive(cands []int, v int) int {
	return cands[timeInputFloorIndex(cands, v)]
}

// timeInputDisabledSets 是一次求值得到的三列禁用集合（时 0..23、分 0..59、
// 秒 0..59）。定长数组可比较，供 Memo 判断重算结果是否变化。
type timeInputDisabledSets [3][60]bool

// timeInputDisabledValues 把回调返回值写入集合：只接受 0..max 的值，负数、
// 超范围与重复值忽略（重复写入同一个布尔位自然幂等）。
func timeInputDisabledValues(max int, values []int, dst *[60]bool) {
	for _, v := range values {
		if v >= 0 && v <= max {
			dst[v] = true
		}
	}
}

// timeInputDisabledNow 判断单个值是否被回调禁用；越界 / 负数返回值按忽略处理。
func timeInputDisabledNow(max int, values []int, v int) bool {
	if v < 0 || v > max {
		return false
	}
	for _, x := range values {
		if x == v {
			return true
		}
	}
	return false
}

// timeInputHasCandidate 判断 v 是否属于升序候选集。
func timeInputHasCandidate(cands []int, v int) bool {
	lo, hi := 0, len(cands)-1
	for lo <= hi {
		mid := (lo + hi) / 2
		switch {
		case cands[mid] == v:
			return true
		case cands[mid] < v:
			lo = mid + 1
		default:
			hi = mid - 1
		}
	}
	return false
}

// timeInputAlignEnabled 把值向下对齐到不大于 v 的最大可用候选；没有这样的
// 候选时回绕到最小可用候选；整列没有可用候选时 ok=false（值原样返回）。与
// rc-picker findValidateTime 的 alignValidate 规则一致。
func timeInputAlignEnabled(cands []int, disabled map[int]bool, v int) (int, bool) {
	first, best := -1, -1
	for _, c := range cands {
		if disabled[c] {
			continue
		}
		if first < 0 {
			first = c
		}
		if c <= v {
			best = c
		}
	}
	if first < 0 {
		return v, false
	}
	if best >= 0 {
		return best, true
	}
	return first, true
}

// timeInputNextEnabled 返回 v 的前一个（dir<0）/后一个（dir>0）可用候选并跳过
// 禁用项：取严格小于 / 大于 v 的最近可用候选，越界时首尾循环；v 本身是禁用
// 候选或不在候选集时同样按大小关系处理。整列没有可用候选时 ok=false。
func timeInputNextEnabled(cands []int, disabled map[int]bool, v, dir int) (int, bool) {
	first, last := -1, -1
	prev, next := -1, -1
	for _, c := range cands {
		if disabled[c] {
			continue
		}
		if first < 0 {
			first = c
		}
		last = c
		if c < v {
			prev = c
		}
		if c > v && next < 0 {
			next = c
		}
	}
	if first < 0 {
		return v, false
	}
	if dir < 0 {
		if prev >= 0 {
			return prev, true
		}
		return last, true
	}
	if next >= 0 {
		return next, true
	}
	return first, true
}

// timeInputEdgeEnabled 取列里最小（last=false）或最大（last=true）的可用候选。
func timeInputEdgeEnabled(cands []int, disabled map[int]bool, last bool) (int, bool) {
	if last {
		for i := len(cands) - 1; i >= 0; i-- {
			if !disabled[cands[i]] {
				return cands[i], true
			}
		}
		return 0, false
	}
	for _, c := range cands {
		if !disabled[c] {
			return c, true
		}
	}
	return 0, false
}

// TimeInput 时间选择框（antd TimePicker）：MyGo 原生 ui.TimeInput 的分段输入
// 之上增加 antd 式下拉时间面板。tm 由调用方以信号持有；共享选项的生效范围
// 同 DateInput（Size / Disabled / OnChange / AriaLabel / Invalid 与 Warning）：
//
//	start := ui.NewSignal(time.Time{})
//	ant.TimeInput(start, ant.Disabled(true))
//
// 默认交互（不传下列新选项时与旧版完全一致）：
//   - 分段输入保持原生行为：点小时 / 分钟段后键入数字、↑↓ 步进、←→ 换段；
//   - 字段右侧的时钟按钮（可 Tab 聚焦，Enter/Space 打开）展开下拉面板：
//     左侧小时 00–23、右侧分钟 00–59 两列可滚动列表；
//   - 点小时更新小时并保持面板打开；点分钟更新分钟、提交并关闭；
//   - 面板打开时焦点在小时列表：↑↓ 调小时（保持打开），→ 或 Enter 移到分钟
//     列表，↑↓ 调分钟，Enter 或 Esc 关闭；← 从分钟列回到小时列；
//   - 面板为 listbox + option（含选中态）语义；时钟按钮对读屏报 expanded。
//
// 可选增强（加法式，仅 TimeInput 读取，其它控件忽略）：
//   - TimeInputShowSecond()：显示 HH/MM/SS 三列（秒 0–59）。默认关闭；关闭时
//     选小时 / 分钟沿用旧规则保留 tm 原有秒与纳秒。开启后可选秒：写回所选秒并
//     保留原纳秒（零值仍以当天日期承载，纳秒为 0）。三列时点小时 / 分钟更新并
//     保持打开，点秒提交并关闭；键盘 ←→ 在 HH→MM→SS 间移动，Enter 在非末列
//     移到下一列、在末列（SS）关闭。↑↓ 始终在候选间循环且不改关闭状态。与
//     TimeInputUse12Hours 同用时末列是 AM/PM：点小时 / 分钟 / 秒都保持打开，
//     点 AM/PM 才提交关闭（NeedConfirm 下仍由「确定」提交）。
//   - TimeInputSteps(hour, minute, second int)：各列候选为 0, step, 2step… ≤
//     23（时）/ 59（分、秒），不要求整除上限；默认 (1,1,1) 即旧的全集 0..23 /
//     0..59。<=0 或超过列上限的步长回落 1（整数签名不存在 NaN）；秒步进仅在
//     TimeInputShowSecond 开启时生效。当前值不在候选集中时按「向下对齐」：该列
//     选中 / 滚动 / 键盘起点取不大于当前值的最大候选（候选含 0，必命中）；↑ 取
//     前一项、↓ 取后一项并首尾循环。任一次改值（点击或键盘）都把未落候选的其它
//     列向下对齐到候选，因此写回 tm 的时 / 分 / 秒（秒仅开启秒列时）都是候选值。
//     步进只影响面板选择与键盘，不改原生分段输入的行为。
//   - TimeInputShowNow()：在面板底部显示 locale.TimeNow（默认「此刻」）按钮，
//     顶部 1px colorSplit 分隔线、右对齐的主题主色链接样式；可 Tab 聚焦、
//     Enter/Space 触发，不抢面板打开时小时列的初始焦点。点击写入当前时刻并
//     关闭面板：零值以今天日期承载当前时 / 分 / 秒，非零值保留原日期与 location
//     并按该 location 取当前时 / 分 / 秒，纳秒一律归零；配置了步进时同列候选同样
//     向下对齐（秒步进仅在秒列开启时参与）。tm 已等于目标时不写值、不调用
//     OnChange（仍关闭面板）；真实变化调用 OnChange 一次。秒列关闭时 Now 仍写入
//     当前秒（只是面板不显示秒列）。
//   - TimeInputNeedConfirm()：开启草稿确认模式（默认关＝旧行为）；面板点选 /
//     ↑↓ 只改草稿，底部「取消」/「确定」决定丢弃或写回，详见该选项 godoc。
//   - TimeInputDisabledHours / TimeInputDisabledMinutes / TimeInputDisabledSeconds：
//     按回调返回的禁用值置灰三列候选并让键盘跳过；禁用项仍可见；当前值落在
//     禁用时段时保留显示但不可选、NeedConfirm 下「确定」Disable，点击 / Now 按
//     findValidateTime 向下对齐到可用候选（详见各选项 godoc）。秒回调仅
//     TimeInputShowSecond 开启时生效。
//   - TimeInputHideDisabledOptions()：在禁用回调生效时把小时 / 分钟 / 秒列里被
//     禁用的选项从列中移除（而非置灰）；Steps 空缺仍保留，当前禁用值 / 全列禁
//     用 / 键盘 / reveal / ARIA 策略见该选项 godoc。默认关＝旧的全量可见。
//   - TimeInputUse12Hours()：启用 12 小时制——面板小时列显示 1–12 并多一列末尾
//     AM/PM（上午 / 下午，文案取 Locale.TimeAM / TimePM）；字段切到本包自绘的
//     12 小时分段输入（h:mm[:ss] AM/PM），tm 始终是 24 小时值，禁用回调小时参
//     数仍是 0..23；12h 的初始草稿 / 打开快照先按当前值的半天筛时候选再对齐
//     （14:30 + Steps(5) → PM 15，不落到 AM 10），Now / 普通改值 / AM-PM 切换
//     也优先保持当前 / 目标半天；Steps / ShowSecond / ShowNow / NeedConfirm /
//     隐藏选项全组合生效；详见该选项 godoc。默认关＝旧 24 小时面板与原生字段
//     逐字节不变。
//
// 默认模式下数值每次真实变化（包括面板选择、键盘与「此刻」）触发 OnChange 一次；
// NeedConfirm 下仅「确定」与「此刻」提交时触发。Disabled / InputReadOnly 时不提供
// 时钟按钮，也不修改值。零值 tm 首次选择时刻时以当天日期承载时分（不再停留在
// 0001-01-01），保持原始时区与秒；非零值保留日期、秒（未开启秒列或选择小时 /
// 分钟时）与位置。每列选项的选中态 / AccessSelected、listbox 的
// ActiveDescendant 与滚动定位（reveal）随当前 tm（NeedConfirm 下为草稿）同步。
func TimeInput(tm *ui.Signal[time.Time], opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{size: internal.SizeMiddle}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	open := ui.NewSignal(false)
	height := internal.ControlHeight(t, cfg.size)
	widthAttr := s.Width(t.Space(56))
	if sc := buildScopeOf(t); sc != nil && sc.form != nil && sc.form.layout == FormLayoutInline {
		widthAttr = s.Width(s.Fill)
	}
	// 外层盒子作为 Popover 的锚点（与字段同宽同高）；原生分段输入填满它，
	// 时钟按钮绝对定位叠在右端空白处，不挤占小时 / 分钟 / AM-PM 分段。
	outer := ui.Box().Style(widthAttr, s.Height(height))
	var clock ui.Element
	var fieldFocus func()
	// onClockClick 在候选 / 草稿状态声明后赋值（点击回调只会在构建完成后触发）。
	var onClockClick func()
	outer.Children(func() {
		// TimeInput 的每个分段自带原生焦点 pill/ring（键盘 Tab 可见），
		// 这里只接 outlined 边框的 hover/focus 过渡，不再叠加外框 2px halo。
		// 12 小时制必须同时改字段显示 / 输入；MyGo 原生 ui.TimeInput 的 12h 只跟
		// 窗口 Region，不能按控件覆盖，所以开启 Use12Hours 时用本包自绘的 12h
		// 分段字段。默认（不传）仍是原生 ui.TimeInput，逐字节不变。
		buildField := func() ui.Element {
			if cfg.timeUse12Hours {
				el, focus := timeInput12Field(t, cfg, tm)
				fieldFocus = focus
				return el
			}
			// beta.19 起 ui.TimeInput 返回带 SegmentStyle / SeparatorStyle / Focus 的
			// *ui.TimeInputElement；其 Style 覆盖了 Element.Style（返回自身类型）。
			// 外框包装仍用嵌入的根元素，但保留元素以在浮层关闭后把焦点还给首个
			// 分段（Element.Focus 不能定位到 TimeInput 的分段上）。
			nativeTime := ui.TimeInput(tm)
			fieldFocus = func() { nativeTime.Focus() }
			return nativeTime.Element
		}
		pick := wrapPickerWidth(buildField, opts, 56, false)
		pick.Style(s.Width(s.Fill), s.Height(s.Fill))
		if cfg.disabled || cfg.readonly {
			return
		}
		clock = ui.ButtonBase().Style(
			s.Width(t.Space(7)),
			s.Height(t.Space(7)),
			s.Padding(0),
			s.Radius(t.Radius),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Attach(s.AnchorRight, s.AnchorRight),
			s.Margin(0, t.Space(1), 0, 0),
			s.Hover(s.Background(internal.FillSecondary(t))),
			ui.Animate(&ui.Transition{Animation: pickerCellColorMotion, Colors: true}),
		).Label(timePickerTriggerLabel(cfg))
		clock.Children(func() {
			Icon(iconClockCircle, IconSizeDIP(t.Space(4)), IconColor(internal.TextTertiary(t)))
		})
		clock.Expanded(open.Get)
		clock.OnClick(func() { onClockClick() })
	})
	if cfg.disabled || cfg.readonly {
		return outer
	}
	refocusField := func() {
		if fieldFocus != nil {
			fieldFocus()
		}
	}

	// 候选列表只由步长决定（默认 1 即旧的全集）。showSecond 关闭时忽略秒步进。
	showSecond := cfg.timeShowSecond
	showNow := cfg.timeShowNow
	needConfirm := cfg.timeNeedConfirm
	use12 := cfg.timeUse12Hours
	disabledHoursFn := cfg.timeDisabledHours
	disabledMinutesFn := cfg.timeDisabledMinutes
	disabledSecondsFn := cfg.timeDisabledSeconds
	// 可见列里是否有生效的禁用回调：未开秒列时秒回调不参与，保持旧行为。
	hasDisabledVisible := disabledHoursFn != nil || disabledMinutesFn != nil ||
		(showSecond && disabledSecondsFn != nil)
	// 隐藏只在禁用回调实际生效时启用；否则保持旧的全量可见路径（零变化）。
	hideDisabled := cfg.timeHideDisabled && hasDisabledVisible
	hourCands := timeInputCandidates(23, cfg.timeHourStep)
	minuteCands := timeInputCandidates(59, cfg.timeMinuteStep)
	var secondCands []int
	if showSecond {
		secondCands = timeInputCandidates(59, cfg.timeSecondStep)
	}
	labels := []string{"HH", "MM"}
	cands := [][]int{hourCands, minuteCands}
	if showSecond {
		labels = append(labels, "SS")
		cands = append(cands, secondCands)
	}
	// 12 小时制在末尾追加 AM/PM 列（上游 TimePanelBody 的 hour → minute →
	// second → meridiem 顺序）。meridiemCol 是特殊列下标（值不是 0..59 的候选，
	// 而是半天 0=AM / 1=PM）；columnCount 是渲染的列数。
	meridiemCol := len(cands)
	columnCount := len(cands)
	if use12 {
		columnCount++
	}

	// halfOf 把 24 小时值映射到半天：0=AM（0..11）、1=PM（12..23）。
	halfOf := func(h int) int {
		if h >= 12 {
			return 1
		}
		return 0
	}
	// halfCandidates 返回 hourCands 中属于某半天的那部分候选（保持升序）。
	// 12 小时制的初始快照 / 半天内对齐都只看这一半：不能先按全 24h 候选按
	// 数值向下对齐，否则 14:30 + Steps(5) 会落到 10（AM），打开面板即静默把
	// 下午翻成上午、只改分钟就提交 10:xx（R13-01）。有效步长（1..23）下 AM 必
	// 含 0、PM 必含一个 ≥12 的候选；万一为空由调用方回退旧全量对齐。
	halfCandidates := func(half int) []int {
		out := make([]int, 0, len(hourCands))
		for _, v := range hourCands {
			if halfOf(v) == half {
				out = append(out, v)
			}
		}
		return out
	}
	// activeHour 返回 h 在候选中的向下对齐值（显示选中 / 滚动 / 键盘起点）。
	// 12 小时制下先在 h 所在半天的候选里对齐（向下取不大于 h 的最大候选，不足
	// 则取该半天最小候选）；当前半天没有任何 Step 候选时（防御；有效步长下不会
	// 发生）回退旧的全 24h 对齐。
	activeHour := func(h int) int {
		if use12 {
			if hc := halfCandidates(halfOf(h)); len(hc) > 0 {
				return timeInputActive(hc, h)
			}
		}
		return timeInputActive(hourCands, h)
	}
	// snapped 把当前 tm 的三列按候选向下对齐；未落候选的列取不大于当前值的
	// 最大候选（显示选中 / 滚动 / 键盘起点），写回时也用它把其它列落到候选。
	// 12 小时制的小时先按**当前值的半天**筛选候选再对齐（activeHour）：初始
	// 草稿 / 打开快照 / 重开快照 / NeedConfirm 初始 memo 都保持当前半天（14:30
	// + Steps(5) → PM 候选 15/20 → 15，而不是全量向下落 10/AM）；半天完全无
	// 候选的特殊路径与禁用 / 隐藏的"无可用项"仍由后面的空列 / 禁用 / OK
	// Disabled 规则处理，这里不跨半天。
	snapped := func(cur time.Time) (h, m, sec int) {
		h = activeHour(cur.Hour())
		m = timeInputActive(minuteCands, cur.Minute())
		if showSecond {
			sec = timeInputActive(secondCands, cur.Second())
		} else {
			sec = cur.Second()
		}
		return
	}
	snapCols := func(cur time.Time) [3]int {
		h, m, sec := snapped(cur)
		return [3]int{h, m, sec}
	}

	// 草稿：NeedConfirm 下是可写的派生态（Memo）。它读取 tm，默认等于当前 tm
	// 按 Steps 向下对齐的三列；点选 / 键盘用 Set 覆盖草稿，tm 变化（确定提交或
	// 外部修改）时自动重算回当前 tm 的候选，重新打开时则由 resetDraft 显式归位。
	var draft *ui.Memo[[3]int]
	if needConfirm {
		draft = ui.NewMemo(func() [3]int { return snapCols(tm.Get()) })
	}
	// draftDisplay 参与响应式绑定（读取时订阅草稿或 tm）；draftPeek 供事件处理
	// 函数取当前值，不产生订阅。
	draftDisplay := func() [3]int {
		if needConfirm {
			return draft.Get()
		}
		return snapCols(tm.Get())
	}
	draftPeek := func() [3]int {
		if needConfirm {
			return draft.Peek()
		}
		return snapCols(tm.Peek())
	}
	resetDraft := func() {
		if needConfirm {
			draft.Set(snapCols(tm.Peek()))
		}
	}

	// 禁用时段回调包装：nil 回调返回 nil（不过滤）；秒回调只在开启秒列时生效。
	callDisabledHours := func() []int {
		if disabledHoursFn == nil {
			return nil
		}
		return disabledHoursFn()
	}
	callDisabledMinutes := func(hour int) []int {
		if disabledMinutesFn == nil {
			return nil
		}
		return disabledMinutesFn(hour)
	}
	callDisabledSeconds := func(hour, minute int) []int {
		if disabledSecondsFn == nil || !showSecond {
			return nil
		}
		return disabledSecondsFn(hour, minute)
	}
	// 归一化成 map 供对齐 / 跳过算法使用；越界、负数、重复值自然被忽略。
	hourDisabledMap := func() map[int]bool {
		values := callDisabledHours()
		if len(values) == 0 {
			return nil
		}
		m := make(map[int]bool, len(values))
		for _, v := range values {
			if v >= 0 && v <= 23 {
				m[v] = true
			}
		}
		return m
	}
	minuteDisabledMap := func(hour int) map[int]bool {
		values := callDisabledMinutes(hour)
		if len(values) == 0 {
			return nil
		}
		m := make(map[int]bool, len(values))
		for _, v := range values {
			if v >= 0 && v <= 59 {
				m[v] = true
			}
		}
		return m
	}
	secondDisabledMap := func(hour, minute int) map[int]bool {
		values := callDisabledSeconds(hour, minute)
		if len(values) == 0 {
			return nil
		}
		m := make(map[int]bool, len(values))
		for _, v := range values {
			if v >= 0 && v <= 59 {
				m[v] = true
			}
		}
		return m
	}
	disabledColMap := func(col int, d [3]int) map[int]bool {
		switch col {
		case 0:
			return hourDisabledMap()
		case 1:
			return minuteDisabledMap(d[0])
		default:
			return secondDisabledMap(d[0], d[1])
		}
	}

	// disabled 是当前显示草稿的三列禁用快照，供选项置灰 / AccessDisabled 与
	// hover 抑制响应式读取；依赖草稿 / tm 与 disableRev，交互时 bump 刷新回调
	// 读取（回调本身不缓存，便于按当前时间动态禁用）。默认无禁用回调时不创建。
	var disabled *ui.Memo[timeInputDisabledSets]
	var disableRev *ui.Signal[int]
	if hasDisabledVisible {
		disableRev = ui.NewSignal(0)
		disabled = ui.NewMemo(func() (ds timeInputDisabledSets) {
			_ = disableRev.Get()
			d := draftDisplay()
			if disabledHoursFn != nil {
				timeInputDisabledValues(23, disabledHoursFn(), &ds[0])
			}
			if disabledMinutesFn != nil {
				timeInputDisabledValues(59, disabledMinutesFn(d[0]), &ds[1])
			}
			if showSecond && disabledSecondsFn != nil {
				timeInputDisabledValues(59, disabledSecondsFn(d[0], d[1]), &ds[2])
			}
			return
		})
	}
	bumpDisabled := func() {
		if disableRev != nil {
			disableRev.Set(disableRev.Peek() + 1)
		}
	}

	// 12 小时制的 AM / PM 文案（Locale 为空时回退 DefaultLocale，对齐 antd
	// zh_CN 的「上午 / 下午」）。只在 use12 时被读取，24h 默认路径不改变任何
	// 构建结果。
	timeAM, timePM := loc().TimeAM, loc().TimePM
	if timeAM == "" {
		timeAM = DefaultLocale().TimeAM
	}
	if timePM == "" {
		timePM = DefaultLocale().TimePM
	}
	// visibleValues 返回某值列（小时 / 分 / 秒）当前应渲染的候选：12 小时制的
	// 小时列只留当前草稿半天；hideDisabled 时再移除禁用集合里的值（Steps 空缺
	// 本来就不在候选里，保持缺席）。ds 仅在 hideDisabled 时被读取。
	visibleValues := func(col int, d [3]int, ds timeInputDisabledSets) []int {
		src := cands[col]
		out := make([]int, 0, len(src))
		for _, v := range src {
			if use12 && col == 0 && halfOf(v) != halfOf(d[0]) {
				continue
			}
			if hideDisabled && ds[col][v] {
				continue
			}
			out = append(out, v)
		}
		return out
	}
	// meridiemEnabled 判断某半天在小时候选里是否还有可用项（上游
	// `rowHourUnits.every(h => h.disabled || !isAM(h.value))` 的反面）。无禁用
	// 回调时恒为 true。只在 use12 且渲染 / 交互 AM/PM 时调用。
	meridiemEnabled := func(half int) bool {
		if !hasDisabledVisible {
			return true
		}
		ds := disabled.Get()
		for _, h := range hourCands {
			if halfOf(h) == half && !ds[0][h] {
				return true
			}
		}
		return false
	}
	// meridiemDisabledMap 供键盘 ↑↓ / Home/End 跳过被整半天禁用的 AM/PM。
	meridiemDisabledMap := func() map[int]bool {
		if !hasDisabledVisible {
			return nil
		}
		m := make(map[int]bool, 2)
		if !meridiemEnabled(0) {
			m[0] = true
		}
		if !meridiemEnabled(1) {
			m[1] = true
		}
		if len(m) == 0 {
			return nil
		}
		return m
	}

	// alignColumns 把三列按 findValidateTime 规则向下对齐到"可用候选"：候选
	// 始终受 Steps 约束（hourCands / minuteCands / secondCands），存在生效的
	// 禁用回调时再跳过禁用项（按对齐后的 hour / hour+minute 级联求值），必要时
	// 回绕到最小可用候选；任一步整列无候选 / 无可用项时返回已对齐的前几列与
	// valid=false（该列及之后保持原值）。与 rc-picker alignValidate 一致。
	//
	// 它不因"没有禁用回调"短路——12 小时制的 AM/PM 跨半天入口（点击 / ↑↓ /
	// Home/End）把小时改成 h%12+12×half 后不再天然落在 Step 候选里，三条路径
	// 都无条件经 alignColumnsInHalf（目标半天候选，底层同为 alignColumnsWithHours）
	// 把小时（及级联的分 / 秒）对齐回候选。默认 24 小时制的旧调用点仍只经
	// normalize（保留 !hasDisabledVisible 短路），行为不变。
	alignColumnsWithHours := func(d [3]int, hourSrc []int) ([3]int, bool) {
		out := d
		var hourDis map[int]bool
		if hasDisabledVisible {
			hourDis = hourDisabledMap()
		}
		h, ok := timeInputAlignEnabled(hourSrc, hourDis, d[0])
		if !ok {
			return out, false
		}
		out[0] = h
		var minuteDis map[int]bool
		if hasDisabledVisible {
			minuteDis = minuteDisabledMap(h)
		}
		m, ok := timeInputAlignEnabled(minuteCands, minuteDis, d[1])
		if !ok {
			return out, false
		}
		out[1] = m
		if showSecond {
			var secondDis map[int]bool
			if hasDisabledVisible {
				secondDis = secondDisabledMap(h, m)
			}
			s, ok := timeInputAlignEnabled(secondCands, secondDis, d[2])
			if !ok {
				return out, false
			}
			out[2] = s
		}
		return out, true
	}
	// alignColumns 把小时对齐到全 24h 候选（旧 24h / 禁用回退语义）。
	alignColumns := func(d [3]int) ([3]int, bool) {
		return alignColumnsWithHours(d, hourCands)
	}
	// alignColumnsInHalf 是 12 小时制专用的"目标半天内对齐"：小时只在 half
	// 对应的 Step 候选里向下 / 回绕对齐（Steps 与生效的禁用集合都参与），再按
	// 对齐后的小时级联分钟 / 秒。AM/PM 点击 / ↑↓ / Home/End 用目标半天调用它，
	// 这样点击 下午 不会被全 24h 对齐拉回上午（例如 0 AM 点 下午 → 目标 12：
	// 全量向下会取到 10 AM，半天内取 PM 最小 15）；目标半天没有 Step 候选
	// （防御；有效步长下不会发生）时回退全 24h 对齐。
	alignColumnsInHalf := func(d [3]int, half int) ([3]int, bool) {
		if hc := halfCandidates(half); len(hc) > 0 {
			return alignColumnsWithHours(d, hc)
		}
		return alignColumns(d)
	}
	// normalize 在 24 小时制点击 / 键盘 / 此刻后按 findValidateTime 规则把三列
	// 向下对齐到可用候选：无生效禁用回调时直接返回（旧默认路径的候选值本身来
	// 自候选列表，无需再对齐；保持旧语义与调用点不变），有禁用回调时等同
	// alignColumns。
	normalize := func(d [3]int) ([3]int, bool) {
		if !hasDisabledVisible {
			return d, true
		}
		return alignColumns(d)
	}
	// normalize12 是 12 小时制下普通列点击 / 键盘 / Now 的规范化：先在**当前
	// 草稿半天**的候选内按 Steps + 生效禁用对齐小时与级联分 / 秒（保持半天，
	// 不会因全 24h 向下对齐静默翻半天）；只有当前半天没有任何可用小时时，才
	// 回退 alignColumns 的旧全 24h 禁用对齐路径（可能落到另一半天；全无可用则
	// valid=false → 不写 / 不关 / NeedConfirm 不可确认）。无禁用回调时只按
	// Steps 对齐（默认步长 1 即原值）。
	normalize12 := func(d [3]int) ([3]int, bool) {
		half := halfOf(d[0])
		if hc := halfCandidates(half); len(hc) > 0 {
			var hourDis map[int]bool
			if hasDisabledVisible {
				hourDis = hourDisabledMap()
			}
			if _, ok := timeInputAlignEnabled(hc, hourDis, d[0]); ok {
				return alignColumnsWithHours(d, hc)
			}
		}
		return alignColumns(d)
	}
	// normalizeForTime：24 小时制仍走旧 normalize（保留 !hasDisabledVisible 短路
	// 与全部旧调用语义）；12 小时制走半天优先的 normalize12。
	normalizeForTime := func(d [3]int) ([3]int, bool) {
		if use12 {
			return normalize12(d)
		}
		return normalize(d)
	}
	// isValid 判断三列是否都是候选且不在禁用列表中（未开秒列时秒列不参与）。
	isValid := func(d [3]int) bool {
		if !timeInputHasCandidate(hourCands, d[0]) || !timeInputHasCandidate(minuteCands, d[1]) {
			return false
		}
		if showSecond && !timeInputHasCandidate(secondCands, d[2]) {
			return false
		}
		if !hasDisabledVisible {
			return true
		}
		if timeInputDisabledNow(23, callDisabledHours(), d[0]) {
			return false
		}
		if timeInputDisabledNow(59, callDisabledMinutes(d[0]), d[1]) {
			return false
		}
		if showSecond && timeInputDisabledNow(59, callDisabledSeconds(d[0], d[1]), d[2]) {
			return false
		}
		return true
	}

	onClockClick = func() {
		if open.Peek() {
			open.Set(false)
			refocusField()
			resetDraft()
			return
		}
		resetDraft()
		bumpDisabled()
		open.Set(true)
	}

	// setTime 修改时分（可选秒）并保持/提交：真实变化才写信号、回调 OnChange
	// （选中同一时刻不重复回调，但提交列点击仍会关闭面板）。零值以当天日期承载
	// 时刻；useSecond 关闭时保留原秒与纳秒，开启时写回所选秒并保留原纳秒。
	setTime := func(hour, minute, second int, useSecond, close bool) {
		cur := tm.Peek()
		sec, nsec := cur.Second(), cur.Nanosecond()
		if cur.IsZero() {
			sec, nsec = 0, 0
		}
		if useSecond {
			sec = second
		}
		base := cur
		if base.IsZero() {
			base = time.Now()
		}
		next := time.Date(base.Year(), base.Month(), base.Day(), hour, minute, sec, nsec, base.Location())
		if next.Equal(cur) {
			if close {
				open.Set(false)
				refocusField()
			}
			return
		}
		tm.Set(next)
		if close {
			open.Set(false)
			refocusField()
		}
		if cfg.onChg != nil {
			cfg.onChg()
		}
	}

	// setNow 写入当前时刻并提交关闭（TimeInputShowNow）。零值用今天日期承载当前
	// H:M:S；非零值保留原日期与 location，按该 location 取当前 H:M:S；纳秒归零。
	// 配置了步进时同列候选向下对齐（秒步进仅在秒列开启时参与）；12 小时制下
	// 小时先按当前时刻所在半天筛选候选再对齐（activeHour），随后 normalizeForTime
	// 优先在当前半天内按 Steps + 禁用级联对齐分钟 / 秒，只有当前半天完全无可用
	// 小时时才回退旧的全 24h 禁用对齐；任一步无可用候选则不写、不回调、也不
	// 关闭（对齐 rc-picker onPresetSubmit 只有提交成功才关面板）。
	// 已有值等于目标时不写值、不回调 OnChange，但仍关闭面板。与 NeedConfirm 同用
	// 时仍立即写值并关闭（上游 onNow 直接提交，不经过草稿确认）。
	setNow := func() {
		cur := tm.Peek()
		now := time.Now()
		if !cur.IsZero() {
			now = now.In(cur.Location())
		}
		hour := activeHour(now.Hour())
		minute := timeInputActive(minuteCands, now.Minute())
		second := now.Second()
		if showSecond {
			second = timeInputActive(secondCands, second)
		}
		d := [3]int{hour, minute, second}
		nd, ok := normalizeForTime(d)
		if !ok {
			return
		}
		d = nd
		base := cur
		if cur.IsZero() {
			base = now
		}
		next := time.Date(base.Year(), base.Month(), base.Day(), d[0], d[1], d[2], 0, base.Location())
		if next.Equal(cur) {
			open.Set(false)
			refocusField()
			resetDraft()
			return
		}
		tm.Set(next)
		open.Set(false)
		refocusField()
		resetDraft()
		if cfg.onChg != nil {
			cfg.onChg()
		}
	}

	// confirmDraft 提交草稿（确定按钮）：草稿非法（含禁用时段或非候选）时不提交；
	// 否则沿用 setTime 的旧写回规则并关闭；resetDraft 把草稿归位到新 tm。
	confirmDraft := func() {
		d := draftDisplay()
		if !isValid(d) {
			return
		}
		setTime(d[0], d[1], d[2], showSecond, true)
		resetDraft()
	}
	// cancelDraft 丢弃草稿并关闭（取消按钮）：不写值、不回调 OnChange。
	cancelDraft := func() {
		resetDraft()
		open.Set(false)
		refocusField()
	}
	// NeedConfirm 下任何关闭（取消 / Esc / 外部点击 / 再次点击时钟按钮）都丢弃
	// 未确认草稿；打开时不重置，由 onClockClick 在打开前归位。
	if needConfirm {
		ui.Watch(open.Get, func(on bool, _ bool) {
			if !on {
				resetDraft()
			}
		})
	}

	ui.PopoverBase(outer, open, func(panel ui.Element) {
		// 列内的 Escape 由各列的 OnKey 处理；焦点在页脚「此刻 / 取消 / 确定」
		// 时也会走层的默认 dismiss，必须同样先把焦点还给时间分段再关闭。
		panel.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 || k.Key != ui.KeyEscape || !open.Peek() {
				return false
			}
			if needConfirm {
				resetDraft()
			}
			refocusField()
			open.Set(false)
			return true
		})
		// antd TimePicker 面板走 slide-up/slide-down（200ms，入场 EaseOutQuint /
		// 退场 EaseInQuint），不是 zoom-big（date-picker/style/index.js:445）。
		internal.PopupPanelSlide(t, panel)
		// 面板内容：默认两列（小时 / 分钟），ShowSecond 加第三列秒，Use12Hours
		// 在末尾再加一列 AM/PM。每列是可聚焦的 listbox，选项为 RoleOption + 选中
		// 态；选项本身不占 Tab 位（键盘在列内用 ↑↓ 调整）。多一列宽 15 + 列间距
		// 1 = 16 主题单位，默认 38 不变。
		panelWidth := float32(38)
		if showSecond {
			panelWidth += 16
		}
		if use12 {
			panelWidth += 16
		}
		// syncActive / reveal 在列构建前声明为变量，在 buildRow 之前赋值：隐藏
		// 选项 / 12 小时制的小时列会在 ui.Dynamic 中按草稿重新生成候选，动态回调
		// 需要能调用它们（此时 boxes 可能只建好前几列，函数内自行跳过未建列）。
		var syncActive func()
		var reveal func()
		// okBtn 供 NeedConfirm 的末列 Enter 聚焦「确定」；页脚构建时赋值。
		var okBtn ui.Element
		var boxes []ui.Element
		var opts [][]ui.Element
		var optVals [][]int
		// buildColumn 按候选值建一列；col=0 时、1 分、2 秒。use12 的小时列标签
		// 是 h%12（0→12，两位补零），值仍是 24 小时值；隐藏选项 / use12 的小时
		// 列用 ui.Dynamic 随草稿重建选项（只重建列表内的 option，listbox 本身保
		// 持稳定以保留焦点），每次重建后更新 opts[col] / optVals[col] 并同步
		// ActiveDescendant。默认（无隐藏、非 12h）仍是静态全量列表，与旧版一致。
		buildColumn := func(label string, values []int, col int) (ui.Element, []ui.Element) {
			var curOpts []ui.Element
			scroll := ui.ScrollView().Style(
				s.Width(t.Space(15)),
				s.MaxHeight(t.Space(40)),
				s.Shrink(1),
			).Role(ui.RoleListBox).Label(label).Focusable()
			buildItems := func(vals []int) {
				curOpts = make([]ui.Element, 0, len(vals))
				list := ui.Column().Style(s.Width(s.Fill), s.Gap(0))
				list.Children(func() {
					for _, value := range vals {
						val := value
						shown := val
						if use12 && col == 0 {
							shown = val % 12
							if shown == 0 {
								shown = 12
							}
						}
						optionName := fmt.Sprintf("%02d", shown)
						item := ui.Box().Style(
							s.Width(s.Fill),
							s.Height(internal.ControlHeight(t, cfg.size)),
							s.Padding(0, t.Space(2)),
							s.Radius(internal.ControlRadius(t, cfg.size)),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Dynamic(func() s.Attr {
								d := draftDisplay()
								if d[col] == val {
									return s.Of(s.Background(SelectionBg(t)))
								}
								if hasDisabledVisible && disabled.Get()[col][val] {
									// 禁用项保留位置但抑制 hover 底色（只禁用置灰）。
									return s.Of(s.Background(s.Transparent))
								}
								// antd time cell hoverBg = controlItemBgHover =
								// colorFillTertiary（SurfaceHover #f5f5f5），不是 FillSecondary。
								return s.Of(s.Hover(s.Background(t.SurfaceHover)))
							}),
							ui.Animate(&ui.Transition{Animation: pickerCellColorMotion, Colors: true}),
						).Role(ui.RoleOption).Label(optionName).AccessSelected(func() bool {
							return draftDisplay()[col] == val
						})
						if hasDisabledVisible {
							item.AccessDisabled(func() bool {
								return disabled.Get()[col][val]
							})
						}
						item.Children(func() {
							text := ui.Text(optionName)
							if hasDisabledVisible {
								text.Style(
									s.TextColor(func() s.Color {
										if disabled.Get()[col][val] {
											return internal.TextDisabled(t)
										}
										return t.Text
									}),
									s.FontSize(internal.ControlFont(t, cfg.size)),
									s.SingleLine(true),
								)
							} else {
								text.Style(
									s.TextColor(t.Text),
									s.FontSize(internal.ControlFont(t, cfg.size)),
									s.SingleLine(true),
								)
							}
						})
						item.OnClick(func() {
							bumpDisabled()
							cur := draftPeek()
							if hasDisabledVisible {
								switch col {
								case 0:
									if timeInputDisabledNow(23, callDisabledHours(), val) {
										return
									}
								case 1:
									if timeInputDisabledNow(59, callDisabledMinutes(cur[0]), val) {
										return
									}
								default:
									if timeInputDisabledNow(59, callDisabledSeconds(cur[0], cur[1]), val) {
										return
									}
								}
							}
							nd := cur
							nd[col] = val
							// 12h：优先在当前半天内对齐（Steps + 禁用级联，保持半天）；
							// 24h：仍走旧 normalize（无禁用回调时直接返回 d,true）。
							nd, valid := normalizeForTime(nd)
							if needConfirm {
								// 草稿模式：只改草稿，不写 tm、不回调、不关闭；
								// 对齐不出合法组合时也保留已点选列（确定保持禁用）。
								draft.Set(nd)
								syncActive()
								reveal()
								return
							}
							if !valid {
								// 禁用时段对齐不出合法组合：不写、不回调、不关闭。
								syncActive()
								return
							}
							// 末列（24h 为分钟或秒；12h 为 AM/PM）点击提交并关闭；
							// 其余列保持打开。每次改值都同步其它列候选。
							setTime(nd[0], nd[1], nd[2], showSecond, col == columnCount-1)
							syncActive()
							// 默认 24h（无隐藏、非 12h）点击后不主动滚列，保持旧滚动
							// 位置与旧测试；隐藏过滤 / 12h 小时列的可见列表随草稿变
							// 化，重建后需要把新活动项滚入视野。
							if hideDisabled || use12 {
								reveal()
							}
						})
						curOpts = append(curOpts, item)
					}
				})
				opts[col] = curOpts
				optVals[col] = append(optVals[col][:0], vals...)
			}
			dynamic := hideDisabled || (use12 && col == 0)
			scroll.Children(func() {
				if dynamic {
					ui.Dynamic(func() {
						d := draftDisplay()
						var ds timeInputDisabledSets
						if hideDisabled {
							ds = disabled.Get()
						}
						buildItems(visibleValues(col, d, ds))
						syncActive()
					})
					return
				}
				buildItems(values)
			})
			return scroll, curOpts
		}
		// buildMeridiemColumn 建 12 小时制末尾的 AM/PM 列（上游最后一列）：两个
		// 选项的值是半天 0/1，文案取 Locale.TimeAM / TimePM；选中按当前草稿小时
		// 的半天，禁用按"该半天没有任何可用小时候选"（上游 meridiemUnits）；
		// hideDisabledOptions 不隐藏 AM/PM（两只仍渲染，禁用者置灰）。
		buildMeridiemColumn := func() (ui.Element, []ui.Element) {
			var curOpts []ui.Element
			scroll := ui.ScrollView().Style(
				s.Width(t.Space(15)),
				s.MaxHeight(t.Space(40)),
				s.Shrink(1),
			).Role(ui.RoleListBox).Label("AM/PM").Focusable()
			scroll.Children(func() {
				list := ui.Column().Style(s.Width(s.Fill), s.Gap(0))
				list.Children(func() {
					for half := 0; half < 2; half++ {
						halfVal := half
						name := timeAM
						if halfVal == 1 {
							name = timePM
						}
						item := ui.Box().Style(
							s.Width(s.Fill),
							s.Height(internal.ControlHeight(t, cfg.size)),
							s.Padding(0, t.Space(2)),
							s.Radius(internal.ControlRadius(t, cfg.size)),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Dynamic(func() s.Attr {
								d := draftDisplay()
								if halfOf(d[0]) == halfVal {
									return s.Of(s.Background(SelectionBg(t)))
								}
								if hasDisabledVisible && !meridiemEnabled(halfVal) {
									return s.Of(s.Background(s.Transparent))
								}
								return s.Of(s.Hover(s.Background(t.SurfaceHover)))
							}),
							ui.Animate(&ui.Transition{Animation: pickerCellColorMotion, Colors: true}),
						).Role(ui.RoleOption).Label(name).AccessSelected(func() bool {
							return halfOf(draftDisplay()[0]) == halfVal
						})
						if hasDisabledVisible {
							item.AccessDisabled(func() bool {
								return !meridiemEnabled(halfVal)
							})
						}
						item.Children(func() {
							text := ui.Text(name)
							if hasDisabledVisible {
								text.Style(
									s.TextColor(func() s.Color {
										if !meridiemEnabled(halfVal) {
											return internal.TextDisabled(t)
										}
										return t.Text
									}),
									s.FontSize(internal.ControlFont(t, cfg.size)),
									s.SingleLine(true),
								)
							} else {
								text.Style(
									s.TextColor(t.Text),
									s.FontSize(internal.ControlFont(t, cfg.size)),
									s.SingleLine(true),
								)
							}
						})
						item.OnClick(func() {
							bumpDisabled()
							cur := draftPeek()
							if hasDisabledVisible && !meridiemEnabled(halfVal) {
								return
							}
							nd := cur
							nd[0] = nd[0]%12 + halfVal*12
							// 跨半天后的小时（h%12+12×half）不再天然落在 Step 候选里：
							// 在**目标半天**候选内无条件向下对齐（Steps + 生效的禁用集
							// 合）并级联分 / 秒；没有禁用回调时也必须对齐 Steps
							// （R12-01），且不得被全 24h 对齐拉回另一半天。
							nd, valid := alignColumnsInHalf(nd, halfVal)
							if needConfirm {
								draft.Set(nd)
								syncActive()
								reveal()
								return
							}
							if !valid {
								syncActive()
								return
							}
							// AM/PM 是 12 小时制的最后一列：非 NeedConfirm 下点击提交
							// 并关闭（同旧的末列规则）；同半天点击不改值也关闭。
							setTime(nd[0], nd[1], nd[2], showSecond, true)
							syncActive()
							reveal()
						})
						curOpts = append(curOpts, item)
					}
				})
			})
			opts[meridiemCol] = curOpts
			optVals[meridiemCol] = []int{0, 1}
			return scroll, curOpts
		}
		opts = make([][]ui.Element, columnCount)
		optVals = make([][]int, columnCount)
		// syncActive 让各列 listbox 的 ActiveDescendant 指向可见列表里当前草稿
		// （对齐后）候选所在位置：隐藏 / 12h 下用过滤后的可见候选列表；当前草稿
		// 值不在可见列表（落在被隐藏的禁用时段）时指向"不大于它的最大可见候选"
		// （没有则第一个），该列没有选中行；空列不设置（无目标可指）。默认路径
		// 可见列表就是全部候选，结果与旧版一致。
		syncActive = func() {
			d := draftPeek()
			var ds timeInputDisabledSets
			if hideDisabled {
				ds = disabled.Get()
			}
			for col := range boxes {
				if col >= len(opts) || col >= len(optVals) {
					continue
				}
				if col == meridiemCol {
					idx := halfOf(d[0])
					if idx < len(opts[col]) && idx < len(optVals[col]) && optVals[col][idx] == idx {
						boxes[col].ActiveDescendant(opts[col][idx])
					}
					continue
				}
				vis := visibleValues(col, d, ds)
				if len(vis) == 0 {
					continue
				}
				idx := timeInputFloorIndex(vis, d[col])
				if idx < 0 || idx >= len(opts[col]) || idx >= len(optVals[col]) || optVals[col][idx] != vis[idx] {
					continue
				}
				boxes[col].ActiveDescendant(opts[col][idx])
			}
		}
		// reveal 让各列可见列表的当前候选滚到列中可见处（面板打开时即定位；
		// 键盘改值后跟随，只滚列不带动外层页面）。隐藏 / 12h 下按过滤后的候选
		// 数与下标计算；空列滚回 0，不滚动不 panic。
		reveal = func() {
			d := draftPeek()
			var ds timeInputDisabledSets
			if hideDisabled {
				ds = disabled.Get()
			}
			rowH := internal.ControlHeight(t, cfg.size)
			viewH := t.Space(40)
			scrollTo := func(box ui.Element, idx, count int) {
				if count <= 0 {
					box.ScrollTo(0, 0)
					return
				}
				off := float32(idx)*rowH - (viewH-rowH)/2
				if maxOff := float32(count)*rowH - viewH; off > maxOff {
					off = maxOff
				}
				if off < 0 {
					off = 0
				}
				box.ScrollTo(0, off)
			}
			for col := range boxes {
				if col == meridiemCol {
					scrollTo(boxes[col], halfOf(d[0]), 2)
					continue
				}
				vis := visibleValues(col, d, ds)
				if len(vis) == 0 {
					boxes[col].ScrollTo(0, 0)
					continue
				}
				idx := timeInputFloorIndex(vis, d[col])
				scrollTo(boxes[col], idx, len(vis))
			}
		}
		buildRow := func() {
			row := ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Start))
			row.Children(func() {
				for col := 0; col < columnCount; col++ {
					var b ui.Element
					if col == meridiemCol {
						b, _ = buildMeridiemColumn()
					} else {
						b, _ = buildColumn(labels[col], cands[col], col)
					}
					boxes = append(boxes, b)
				}
			})
		}
		buildFooter := func() {
			nowLabel := loc().TimeNow
			if nowLabel == "" {
				nowLabel = DefaultLocale().TimeNow
			}
			okLabel := loc().Ok
			if okLabel == "" {
				okLabel = DefaultLocale().Ok
			}
			cancelLabel := loc().Cancel
			if cancelLabel == "" {
				cancelLabel = DefaultLocale().Cancel
			}
			// antd Footer：顶部 1px colorSplit；.ant-picker-ranges paddingInline
			// paddingSM（12px）、行高 textHeight（controlHeightLG 40）减去描边；
			// .ant-picker-now 是主色链接（hover colorLinkHover / active
			// colorLinkActive）。本库按任务要求右对齐。NeedConfirm 时在其后追加
			// 「取消」「确定」（顺序 此刻 → 取消 → 确定，对齐 rc-picker Footer
			// 中 Now 在 OK 之前的排列）；不传 NeedConfirm 时结构与像素保持不变。
			footer := ui.Row().Style(
				s.Width(s.Fill),
				s.Height(internal.ControlHeight(t, internal.SizeLarge)),
				s.Padding(0, t.Space(3)),
				s.Align(s.Center),
				s.Justify(s.End),
				s.BorderWidth(1, 0, 0, 0),
				s.BorderColor(internal.SplitColor(t)),
			)
			if needConfirm {
				// 两列面板宽 38 主题单位：收紧按钮内边距与间距，保证「此刻 →
				// 取消 → 确定」在标准 / 紧凑档都不溢出面板，标准档右缘仍与旧
				// ShowNow 页脚一致（面板右边 12px）。
				footer.Style(s.Gap(t.Space(1)))
			}
			footer.Children(func() {
				if showNow {
					ui.ButtonBase().Style(
						s.Padding(0),
						s.Radius(t.Radius),
						s.TextColor(t.Accent),
						s.Hover(s.TextColor(t.AccentHover)),
						s.Pressed(s.TextColor(t.AccentPressed)),
					).Label(nowLabel).OnClick(setNow).Children(func() {
						ui.Text(nowLabel).Style(
							s.TextColor(t.Accent),
							s.FontSize(internal.ControlFont(t, cfg.size)),
							s.SingleLine(true),
						)
					})
				}
				if needConfirm {
					cancelBtn := ui.ButtonBase().Style(
						s.Padding(0, t.Space(1)),
						s.Height(t.Space(5)),
						s.Radius(t.Radius),
						s.TextColor(t.Text),
						s.Hover(s.Background(t.SurfaceHover)),
						s.Pressed(s.Background(internal.FillSecondary(t))),
					).Label(cancelLabel).OnClick(cancelDraft)
					cancelBtn.Children(func() {
						ui.Text(cancelLabel).Style(
							s.TextColor(t.Text),
							s.FontSize(internal.ControlFont(t, cfg.size)),
							s.SingleLine(true),
						)
					})
					okBtn = ui.ButtonBase().Style(
						s.Padding(0, t.Space(1)),
						s.Height(t.Space(5)),
						s.Radius(t.Radius),
						s.Background(t.Accent),
						s.Hover(s.Background(t.AccentHover)),
						s.Pressed(s.Background(t.AccentPressed)),
						s.TextColor(t.Inverse),
					).Label(okLabel).Disabled(func() bool {
						return !isValid(draftDisplay())
					}).OnClick(confirmDraft)
					okBtn.Children(func() {
						ui.Text(okLabel).Style(
							s.TextColor(t.Inverse),
							s.FontSize(internal.ControlFont(t, cfg.size)),
							s.SingleLine(true),
						)
					})
				}
			})
		}
		// 带页脚（此刻 / 取消 / 确定）时，页脚要在内边距之外横跨整个面板宽度
		// （边框分隔），所以外层包一个与内容等宽的列：上面是带内边距的列表盒，
		// 下面是页脚。默认（不显示页脚）保持原来「列 → 行」结构与所有几何不变。
		if showNow || needConfirm {
			wrap := ui.Column().Style(s.Width(t.Space(panelWidth)))
			wrap.Children(func() {
				body := ui.Column().Style(s.Width(t.Space(panelWidth)), s.Padding(t.Space(2)), s.Gap(t.Space(1)))
				body.Children(buildRow)
				buildFooter()
			})
		} else {
			body := ui.Column().Style(s.Width(t.Space(panelWidth)), s.Padding(t.Space(2)), s.Gap(t.Space(1)))
			body.Children(buildRow)
		}
		// 各列共用同一套按键规则：↑↓ 在可用候选间循环并跳过禁用项（无禁用回调
		// 时即旧的全候选循环），保持打开；←→ 在相邻列间移动（首列 ← / 末列 →
		// 不动）；Home/End 在配置了禁用时段或 NeedConfirm 模式下跳到第一个 / 最后
		// 一个可用候选（默认不传新选项时保持旧键盘行为，不处理这两个键；12 小时
		// 制下额外启用——小时列限于当前半天，AM/PM 列取首个 / 末个可用半天）；
		// Enter 在非末列移到下一列，末列在旧模式关闭、NeedConfirm 下改为聚焦「确
		// 定」（不关闭、不提交）；任一列 Esc 关闭，NeedConfirm 下丢弃草稿。按键只
		// 在本列 listbox 聚焦时到达。12h 下 ↑↓ 在小时列只于当前半天候选内循环，
		// 跨半天用末尾的 AM/PM 列（同上游小时列只含当前半天候选）。
		keyFn := func(col int) func(ui.KeyEvent) bool {
			return func(k ui.KeyEvent) bool {
				if k.Mods != 0 {
					return false
				}
				applyDraft := func(nd [3]int, valid bool) {
					if needConfirm {
						draft.Set(nd)
					} else if valid {
						setTime(nd[0], nd[1], nd[2], showSecond, false)
					}
					syncActive()
					reveal()
				}
				if col == meridiemCol {
					// AM/PM 列：↑↓ 在可用半天间循环（两个半天都可用时即切换），
					// Home/End 取首个 / 末个可用半天；目标半天无可用小时则跳过。
					switch k.Key {
					case ui.KeyUp, ui.KeyDown:
						bumpDisabled()
						d := draftPeek()
						dir := -1
						if k.Key == ui.KeyDown {
							dir = 1
						}
						next, ok := timeInputNextEnabled([]int{0, 1}, meridiemDisabledMap(), halfOf(d[0]), dir)
						if !ok || next == halfOf(d[0]) {
							return true
						}
						nd := d
						nd[0] = nd[0]%12 + next*12
						// 与点击相同：跨半天后无条件对齐候选（Steps + 禁用）并级联
						// 分 / 秒（R12-01），且限定在目标半天内（不跨回另一半天）。
						nd, valid := alignColumnsInHalf(nd, next)
						applyDraft(nd, valid)
						return true
					case ui.KeyHome, ui.KeyEnd:
						bumpDisabled()
						d := draftPeek()
						next, ok := timeInputEdgeEnabled([]int{0, 1}, meridiemDisabledMap(), k.Key == ui.KeyEnd)
						if !ok || next == halfOf(d[0]) {
							return true
						}
						nd := d
						nd[0] = nd[0]%12 + next*12
						// 与点击 / ↑↓ 相同：跨半天后无条件对齐候选（Steps + 禁用）
						// 并级联分 / 秒（R12-01），且限定在目标半天内。
						nd, valid := alignColumnsInHalf(nd, next)
						applyDraft(nd, valid)
						return true
					case ui.KeyLeft:
						if col > 0 {
							boxes[col-1].Focus(ui.FocusOptions{PreventScroll: true})
						}
						return true
					case ui.KeyRight:
						return true
					case ui.KeyEnter:
						if needConfirm {
							okBtn.Focus(ui.FocusOptions{PreventScroll: true})
						} else {
							open.Set(false)
							refocusField()
						}
						return true
					case ui.KeyEscape:
						if needConfirm {
							resetDraft()
						}
						open.Set(false)
						refocusField()
						return true
					}
					return false
				}
				// 当前列的可见候选（12h 小时列只含当前半天；隐藏时排除禁用项），
				// 导航在这个列表上按启用项跳过；与 24h 默认全候选行为一致。
				nav := func(d [3]int) []int {
					var ds timeInputDisabledSets
					if hideDisabled {
						ds = disabled.Get()
					}
					return visibleValues(col, d, ds)
				}
				switch k.Key {
				case ui.KeyUp, ui.KeyDown:
					bumpDisabled()
					d := draftPeek()
					dir := -1
					if k.Key == ui.KeyDown {
						dir = 1
					}
					var dis map[int]bool
					if hasDisabledVisible {
						dis = disabledColMap(col, d)
					}
					next, ok := timeInputNextEnabled(nav(d), dis, d[col], dir)
					if !ok {
						return true
					}
					nd := d
					nd[col] = next
					nd, valid := normalizeForTime(nd)
					applyDraft(nd, valid)
					return true
				case ui.KeyHome, ui.KeyEnd:
					if !hasDisabledVisible && !needConfirm && !use12 {
						return false
					}
					bumpDisabled()
					d := draftPeek()
					next, ok := timeInputEdgeEnabled(nav(d), disabledColMap(col, d), k.Key == ui.KeyEnd)
					if !ok {
						return true
					}
					nd := d
					nd[col] = next
					nd, valid := normalizeForTime(nd)
					applyDraft(nd, valid)
					return true
				case ui.KeyLeft:
					if col > 0 {
						boxes[col-1].Focus(ui.FocusOptions{PreventScroll: true})
					}
					return true
				case ui.KeyRight:
					if col < len(boxes)-1 {
						boxes[col+1].Focus(ui.FocusOptions{PreventScroll: true})
					}
					return true
				case ui.KeyEnter:
					if col < len(boxes)-1 {
						boxes[col+1].Focus(ui.FocusOptions{PreventScroll: true})
					} else if needConfirm {
						okBtn.Focus(ui.FocusOptions{PreventScroll: true})
					} else {
						open.Set(false)
						refocusField()
					}
					return true
				case ui.KeyEscape:
					if needConfirm {
						resetDraft()
					}
					open.Set(false)
					refocusField()
					return true
				}
				return false
			}
		}
		for col := range boxes {
			if col == 0 {
				boxes[col].OnKey(keyFn(col)).AutoFocus()
			} else {
				boxes[col].OnKey(keyFn(col))
			}
		}
		syncActive()
		if needConfirm {
			// 面板打开期间草稿变化（点选 / 键盘 / 外部改 tm 后的重新初始化）
			// 都同步 ActiveDescendant 与滚动位置；Watch 属于当前 popover layer，
			// 面板关闭时随 layer 释放。
			ui.Watch(draftDisplay, func(_, _ [3]int) {
				syncActive()
				reveal()
			})
		}
		// 首帧构建时列表还没布局，直接 ScrollTo 会被夹到 0；排到一两帧之后
		// （第一次让列表完成布局，第二次按已确定的滚动范围滚到当前选中项）。
		// 不依赖弹层入场缩放的中间几何，面板打开后随即定位到当前时分。
		c.After(16*time.Millisecond, func() {
			c.After(16*time.Millisecond, reveal)
		})
	})
	return outer
}

// timeInput12Field 建 TimeInput 12 小时制（TimeInputUse12Hours）的字段：本包
// 自绘的分段输入（MyGo 原生 ui.TimeInput 的 12 小时制只跟随窗口级
// Context.Region，不能按控件开关）。显示 `h:mm` / 开启 ShowSecond 时
// `h:mm:ss`，后接空格与 Locale.TimeAM / TimePM（h 为 1..12、不补零，0→12、
// 12→12、23→11；分 / 秒两位补零）。各段 Focusable + RoleStepper：点击或 Tab
// 聚焦后可键入数字、↑↓ 步进、←→ 换段；小时 ↑↓ 只在当前半天内 12→1…11 循环
// （跨半天用 AM/PM 段：点击、↑↓ 或键入 A / P 切换），分钟 / 秒 ↑↓ 按 60 循
// 环；键入两位（小时首位 >=2 时一位）会自动移到下一段。读屏朗读名沿用原生字
// 段的英文词（hours / minutes / seconds / AM/PM），加控件标签前缀与当前显示
// 值（如 "开始时间 hours 3 下午"）。字段始终读写 tm 的 24 小时值：非零值保留
// 日期、location、未展示的秒与纳秒；零值首次编辑以当天日期承载（同面板旧规
// 则）；字段编辑不套用 Steps、不检查禁用回调（禁用只约束面板）；每次真实变化
// 写 tm 并 SetChanged 触发一次 OnChange（NeedConfirm 只约束面板）。Disabled /
// InputReadOnly 时不可编辑。默认 24 小时制不经此函数（仍为原生 ui.TimeInput）。
// 第二个返回值在面板提交 / 取消关闭后把焦点还给首段（自绘 Row 没有
// TimeInputElement.Focus 那种“聚焦首个分段”的语义）。
func timeInput12Field(t *ui.Theme, cfg *controlConfig, tm *ui.Signal[time.Time]) (ui.Element, func()) {
	c := ui.Current()
	showSecond := cfg.timeShowSecond
	amLabel, pmLabel := loc().TimeAM, loc().TimePM
	if amLabel == "" {
		amLabel = DefaultLocale().TimeAM
	}
	if pmLabel == "" {
		pmLabel = DefaultLocale().TimePM
	}
	period := func(h int) string {
		if h < 12 {
			return amLabel
		}
		return pmLabel
	}
	// 段 kind：0 小时、1 分钟、2 秒、3 AM/PM。视觉顺序固定为 时 → 分 → [秒 →]
	// 上午/下午（对齐 antd zh_CN 12 小时制 h:mm[:ss] a 的排列）。
	order := []int{0, 1}
	if showSecond {
		order = append(order, 2)
	}
	order = append(order, 3)
	var segs [4]ui.Element
	var typed [4]string
	var typedAt [4]time.Time
	// 12 小时字段的时钟按钮占右端 28 + 4px；保留右侧内边距避免分段文字与时钟
	// 图标重叠（禁用 / 只读时没有时钟，退回对称的 8px）。
	padRight := float32(2)
	if !cfg.disabled && !cfg.readonly {
		padRight = 8
	}
	row := ui.Row().Style(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Padding(t.Space(1.5), t.Space(padRight), t.Space(1.5), t.Space(2)),
		s.MinHeight(t.Space(7)),
		s.NoShrink(true),
	).Role(ui.RoleGroup)
	root := row
	// write 把 24 小时值写回 tm：非零值保留日期与 location；零值以当天日期承载
	// （纳秒 0）。writeSecond=false 时保留当前秒与纳秒（ShowSecond 关闭的分段
	// 编辑旧规则）；true 时写回所选秒并保留纳秒。真实变化才写并触发 OnChange。
	write := func(h, m, sec int, writeSecond bool) {
		if cfg.disabled || cfg.readonly {
			return
		}
		cur := tm.Peek()
		secVal, nsec := cur.Second(), cur.Nanosecond()
		if cur.IsZero() {
			secVal, nsec = 0, 0
		}
		if writeSecond {
			secVal = sec
		}
		base := cur
		if base.IsZero() {
			base = time.Now()
		}
		next := time.Date(base.Year(), base.Month(), base.Day(), h, m, secVal, nsec, base.Location())
		if next.Equal(cur) {
			return
		}
		tm.Set(next)
		root.SetChanged()
	}
	posOf := func(kind int) int {
		for i, k := range order {
			if k == kind {
				return i
			}
		}
		return -1
	}
	focusKind := func(kind int) {
		if e := segs[kind]; e.ID() != 0 {
			e.Focus(ui.FocusOptions{PreventScroll: true})
		}
	}
	// segLabel 构造当前段的朗读名：控件标签（AriaLabel / FormItem）优先前缀，
	// 后接原生字段的英文段名与当前显示值（读屏可听到实际时间与 AM/PM）。
	segBase := func(kind int) string {
		cur := tm.Get()
		switch kind {
		case 0:
			h := cur.Hour() % 12
			if h == 0 {
				h = 12
			}
			return fmt.Sprintf("hours %d %s", h, period(cur.Hour()))
		case 1:
			return fmt.Sprintf("minutes %02d", cur.Minute())
		case 2:
			return fmt.Sprintf("seconds %02d", cur.Second())
		default:
			return "AM/PM " + period(cur.Hour())
		}
	}
	segLabel := func(kind int) func() string {
		return func() string {
			name := segBase(kind)
			if cfg.label != "" {
				return cfg.label + " " + name
			}
			return name
		}
	}
	// segKey 为小时 / 分 / 秒 / AM-PM 段的键盘处理（镜像原生 ui.TimeInput 的
	// 核心规则，额外支持 60 循环的秒段与 AM/PM 的 A/P / 点击切换）。
	segKey := func(kind int) func(ui.KeyEvent) bool {
		return func(ev ui.KeyEvent) bool {
			if cfg.disabled {
				return false
			}
			if ev.Mods&^ui.Shift != 0 {
				return false
			}
			cur := tm.Peek()
			h, m, sec := cur.Hour(), cur.Minute(), cur.Second()
			switch ev.Key {
			case ui.KeyLeft:
				if p := posOf(kind); p > 0 {
					focusKind(order[p-1])
				}
				return true
			case ui.KeyRight:
				if p := posOf(kind); p >= 0 && p+1 < len(order) {
					focusKind(order[p+1])
				}
				return true
			}
			if kind == 3 {
				switch ev.Key {
				case ui.KeyUp, ui.KeyDown:
					if cfg.readonly {
						return true
					}
					nh := h + 12
					if h >= 12 {
						nh = h - 12
					}
					write(nh, m, sec, false)
					return true
				case ui.KeyA:
					if cfg.readonly {
						return true
					}
					write(h%12, m, sec, false)
					return true
				case ui.KeyP:
					if cfg.readonly {
						return true
					}
					write(h%12+12, m, sec, false)
					return true
				}
				return false
			}
			step := 0
			switch ev.Key {
			case ui.KeyUp:
				step = 1
			case ui.KeyDown:
				step = -1
			}
			digit := -1
			if ev.Key >= ui.Key0 && ev.Key <= ui.Key9 {
				digit = int(ev.Key - ui.Key0)
			}
			if step == 0 && digit < 0 {
				return false
			}
			if cfg.readonly {
				return true
			}
			now := c.Now()
			if now.Sub(typedAt[kind]) > time.Second {
				typed[kind] = ""
			}
			typedAt[kind] = now
			if step != 0 {
				typed[kind] = ""
				switch kind {
				case 0:
					// 12 小时制的小时只在本半天内循环（11 AM ↑ → 12 AM，同原生
					// 与上游只含当前半天候选的小时列）。
					half := h / 12 * 12
					write(half+(h%12+step+12)%12, m, sec, false)
				case 1:
					write(h, (m+step+60)%60, sec, false)
				default:
					write(h, m, (sec+step+60)%60, true)
				}
				return true
			}
			// 数字输入：首位可等待第二位；超过段上限（时 13、分 / 秒 60）重置为
			// 单个数字；小时的 0 等第二位（"01" → 1，"00" 不改并换段）。
			top := 60
			if kind == 0 {
				top = 13
			}
			d := string(rune('0' + digit))
			nextTyped := typed[kind] + d
			n, err := strconv.Atoi(nextTyped)
			if err != nil || len(nextTyped) > 2 || n >= top {
				nextTyped = d
				n = digit
			}
			typed[kind] = nextTyped
			switch kind {
			case 0:
				if n != 0 {
					half := h / 12 * 12
					write(half+n%12, m, sec, false)
				}
			case 1:
				write(h, n, sec, false)
			default:
				write(h, m, n, true)
			}
			// 自动换段：小时两位（或首位 >=2）→ 分钟；分钟两位且开启秒列 → 秒；
			// 秒两位 → AM/PM。未开秒列的分钟不自动跳 AM/PM（同原生小时→分钟的
			// 行为，留给用户继续改或按 →）。
			var advance bool
			switch kind {
			case 0:
				advance = len(nextTyped) == 2 || n*10 >= top
				if advance {
					typed[0] = ""
				}
			case 1:
				advance = showSecond && len(nextTyped) == 2
				if advance {
					typed[1] = ""
				}
			default:
				advance = len(nextTyped) == 2
				if advance {
					typed[2] = ""
				}
			}
			if advance {
				switch kind {
				case 0:
					focusKind(1)
				case 1:
					focusKind(2)
				default:
					focusKind(3)
				}
			}
			return true
		}
	}
	row.Children(func() {
		for i, kind := range order {
			if i > 0 {
				if kind == 3 {
					ui.Box().Style(s.Width(t.Space(1)))
				} else {
					ui.Text(":").Style(s.TextColor(t.TextMuted), s.Padding(0, t.Space(0.25)))
				}
			}
			seg := ui.Box().Style(
				s.Padding(0, t.Space(0.5)),
				s.Radius(t.Radius),
				s.Focused(s.Background(t.Accent), s.TextColor(t.AccentText)),
			).Role(ui.RoleStepper).Label(segLabel(kind)).Focusable()
			if kind != 3 {
				seg.Step(1)
			}
			seg.Children(func() {
				ui.Text(func() string {
					cur := tm.Get()
					switch kind {
					case 0:
						h := cur.Hour() % 12
						if h == 0 {
							h = 12
						}
						return fmt.Sprintf("%d", h)
					case 1:
						return fmt.Sprintf("%02d", cur.Minute())
					case 2:
						return fmt.Sprintf("%02d", cur.Second())
					default:
						return period(cur.Hour())
					}
				})
			})
			seg.OnFocus(func(in bool) {
				if in {
					typed[kind] = ""
					typedAt[kind] = time.Time{}
				}
			})
			seg.OnKey(segKey(kind))
			if kind == 3 {
				// 点击 AM/PM 切换半天（原生触屏点按的语义，桌面鼠标同样可点；↑↓ /
				// A / P 也可切换）。点击已聚焦的段仍会切换——它是开关不是输入槽。
				seg.OnClick(func() {
					if cfg.disabled || cfg.readonly {
						return
					}
					cur := tm.Peek()
					h := cur.Hour()
					nh := h + 12
					if h >= 12 {
						nh = h - 12
					}
					write(nh, cur.Minute(), cur.Second(), false)
				})
			}
			segs[kind] = seg
		}
	})
	return row, func() {
		if segs[0].ID() != 0 {
			segs[0].Focus(ui.FocusOptions{PreventScroll: true})
		}
	}
}

// timePickerTriggerLabel 时钟按钮的可访问名：显式标签（AriaLabel / FormItem
// 标签）优先，没有时用通用的「请选择」。新增的 Locale.TimeNow 只用于页脚
// 「此刻」按钮，不改变时钟按钮原有的可访问名。
func timePickerTriggerLabel(cfg *controlConfig) string {
	if cfg.label != "" {
		return cfg.label
	}
	return loc().SelectPlaceholder
}

// iconClockCircle 时钟图标（antd ClockCircleOutlined），仅用于 TimeInput 的
// 面板触发按钮；随 IconColor 取主题色，不另生成图标基线。
const iconClockCircle = `<?xml version="1.0" standalone="no"?><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1024 1024" fill="currentColor"><path d="M512 64C264.6 64 64 264.6 64 512s200.6 448 448 448 448-200.6 448-448S759.4 64 512 64zm0 820c-205.4 0-372-166.6-372-372s166.6-372 372-372 372 166.6 372 372-166.6 372-372 372z"/><path d="M686.7 638.6L544.1 535.5V288c0-4.4-3.6-8-8-8h-48c-4.4 0-8 3.6-8 8v275.3c0 2.6 1.2 5 3.3 6.5l165.4 120.6c3.6 2.6 8.6 1.9 11.2-1.7l28.6-39c2.6-3.6 1.9-8.6-1.7-11.2z"/></svg>`

// DateRangeInput 日期范围输入（MyGo 1.0 新增原生控件 ui.DateRangeInput）：单输入框
// + 双月范围日历弹层，点击框展开日历，依次点两天完成选择，选中区间自动写入 r
// （*ui.Signal[ui.DateRange]）。选项与 DateInput 一致（Size / Disabled / OnChange /
// AriaLabel / Invalid 与 Warning 生效；Placeholder 由 MyGo 按区域文案绘制）：
//
//	range := ui.NewSignal(ui.DateRange{Start: from, End: to})
//	ant.DateRangeInput(range, ant.AriaLabel("订单日期"))
func DateRangeInput(r *ui.Signal[ui.DateRange], opts ...ControlOption) ui.Element {
	return wrapPickerWidth(func() ui.Element { return ui.DateRangeInput(r) }, opts, 76, true)
}

// RangeCalendar 日期范围日历（MyGo 1.0 新增原生控件 ui.RangeCalendar）：常驻展示
// 月历并选择起止两天，写出 r；可选显示月份数（RangeCalendarMonths）与选完回调：
//
//	range := ui.NewSignal(ui.DateRange{})
//	ant.RangeCalendar(range, ant.RangeCalendarMonths(2))
func RangeCalendar(r *ui.Signal[ui.DateRange], opts ...RangeCalendarOption) ui.Element {
	cfg := &rangeCalendarConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	// 与 Calendar 一致：用内容宽度的 Row 收拢原生 RangeCalendar。原生的
	// 翻月箭头是 Left:0 / Right:0 的绝对定位行，直接放进 Fill 父容器会把
	// 下一月箭头撑到卡片最右（远离两个月网格）。Row 不设 Fill 时宽度回到内容宽。
	row := ui.Row()
	row.Children(func() {
		el := ui.RangeCalendar(r)
		if cfg.months > 0 {
			el = el.Months(cfg.months)
		}
		if cfg.onChoose != nil {
			el.OnChoose(cfg.onChoose)
		}
	})
	return row
}

// RangeCalendarOption 定制 RangeCalendar。
type RangeCalendarOption func(*rangeCalendarConfig)

type rangeCalendarConfig struct {
	months   int
	onChoose func(ui.DateRange)
}

// RangeCalendarMonths 并排显示的月份数（1–3，默认 1）。
func RangeCalendarMonths(n int) RangeCalendarOption {
	return func(c *rangeCalendarConfig) { c.months = n }
}

// RangeCalendarOnChoose 选完一个完整区间后的回调（收到刚写入 r 的范围）。
func RangeCalendarOnChoose(fn func(ui.DateRange)) RangeCalendarOption {
	return func(c *rangeCalendarConfig) { c.onChoose = fn }
}

// DateRangePicker 日期范围选择（antd RangePicker 的轻量实现）：两个日期
// 输入框并排、中缝箭头分隔，start > end 时自动交换起止。opts 同时作用于两端
// （AriaLabel / Size / Disabled / OnChange / Invalid 与 Warning 两端相同，任一端
// 变化都触发 OnChange；Placeholder 暂不生效）：
//
//	from, to := ui.NewSignal(time.Time{}), ui.NewSignal(time.Time{})
//	ant.DateRangePicker(from, to, ant.OnChange(app.query))
//
// 任一端为零值表示尚未选完，调用方用 time.Time.IsZero() 判断；两端都
// 非零时 OnChange 回调里即可拿到完整范围（回调前已完成起止交换）。
func DateRangePicker(start, end *ui.Signal[time.Time], opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{size: internal.SizeMiddle}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	row := ui.Row().Style(s.Align(s.Center), s.Gap(t.Space(1)), s.Height(internal.ControlHeight(t, cfg.size)))
	// 任一端由用户改动后：先保证起止有序，再把（用户传入的）OnChange 包进去。
	// 这里给两端共同追加最后一个选项，覆盖 cc.onChg 为「排序 + 原回调」。
	rangeOpts := make([]ControlOption, 0, len(opts)+1)
	rangeOpts = append(rangeOpts, opts...)
	rangeOpts = append(rangeOpts, func(cc *controlConfig) {
		cc.onChg = func() {
			if cfg.disabled {
				return
			}
			if a, b := start.Peek(), end.Peek(); !a.IsZero() && !b.IsZero() && a.After(b) {
				start.Set(b)
				end.Set(a)
			}
			if cfg.onChg != nil {
				cfg.onChg()
			}
		}
	})
	row.Children(func() {
		wrapPicker(func() ui.Element { return ui.DateInput(start) }, rangeOpts)
		ui.Text("→").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(internal.ControlFont(t, cfg.size)))
		wrapPicker(func() ui.Element { return ui.DateInput(end) }, rangeOpts)
	})
	// 程序写入（含初始值）倒挂时也自动交换：Watch 的 apply 允许写信号；
	// 交换后下一次计算已有序，自然停止。
	ui.Watch(func() [2]time.Time {
		return [2]time.Time{start.Get(), end.Get()}
	}, func(cur, _ [2]time.Time) {
		if !cur[0].IsZero() && !cur[1].IsZero() && cur[0].After(cur[1]) {
			start.Set(cur[1])
			end.Set(cur[0])
		}
	})
	return row
}

// wrapPicker 统一的日期/时间包装：原语自带边框与弹出交互，这里对齐
// antd 的控件高度、字号与圆角，并接上通用选项。
func wrapPicker(build func() ui.Element, opts []ControlOption) ui.Element {
	return wrapPickerWidth(build, opts, 56, true)
}

// wrapPickerWidth 同 wrapPicker，widthUnits 为自然宽度（主题单位数；默认 56 即
// 224px，日期范围单框更长故用 76 即 304px）；focusHalo 控制聚焦时是否叠加
// 外框 2px shadow（TimeInput 为 false，保留分段原生 pill/ring 避免双环）。
func wrapPickerWidth(build func() ui.Element, opts []ControlOption, widthUnits float32, focusHalo bool) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{size: internal.SizeMiddle}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	// 日期/时间选择器给一个 antd 常用的自然宽度（224px），不再被父容器
	// 拉满整卡；需要满宽时调用方再 .Style(s.Width(s.Fill)) 覆盖。
	// 行内 Form（FormLayoutInline）的控件列固定为 40 单位（160px）：picker 的
	// 224px 自然宽会溢出该列，被后面的按钮盖住。行内布局里改为填满自己的列；
	// 其余布局保留 antd 常见的自然宽度（DateInput/TimeInput 224px）。
	widthAttr := s.Width(t.Space(widthUnits))
	if sc := buildScopeOf(t); sc != nil && sc.form != nil && sc.form.layout == FormLayoutInline {
		widthAttr = s.Width(s.Fill)
	}
	// 日期 / 时间选择器在 antd 6.7.2 与 Input 同为 outlined 变体：
	// date-picker/style/index.js:94 root transition border / box-shadow /
	// background-color 200ms（默认 CSS ease）；input/style/variants.js:25-39
	// hover 只换 border（hoverBorderColor）并保持白底，:focus-within 换
	// activeBorderColor=primary + activeShadow=controlOutline。此前这三个
	// wrapper 只继承 MyGo DateInput 的 buttonStyle：hover 变灰底、DateInput
	// 的原生即时 focus ring 颜色偏深且无过渡，TimeInput 则只有硬切主色边。
	inv := formItemInvalidSnapshot()
	invalid := inv.staticForStyle()
	bg, border, _ := inputFrameColors(t, cfg, invalid)
	attrs := []s.Attr{
		widthAttr,
		s.Height(internal.ControlHeight(t, cfg.size)),
		s.FontSize(internal.ControlFont(t, cfg.size)),
		s.Radius(t.Radius),
		s.Background(bg),
		s.BorderWidth(1),
		s.BorderColor(border),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS},
			Colors:    true,
			Shadow:    true,
		}),
	}
	if !cfg.disabled {
		// MyGo 原生 DateInput 的 buttonStyle 自带 Hover(SurfaceHover)，antd
		// picker hover 背景仍是容器色；只覆盖 Background，边框 hover 交回
		// inputFocusRing 的互斥 When 层（见其注释）。
		attrs = append(attrs, s.Hover(s.Background(bg)))
	}
	if cfg.disabled {
		// antd 禁用：浅灰底（colorBgContainerDisabled）+ colorTextDisabled，与 TextInput 一致。
		attrs = append(attrs, s.TextColor(internal.TextDisabled(t)))
	}
	el := build().Style(attrs...)
	el = el.FocusRing(false)
	if !cfg.disabled {
		if focusHalo {
			inputFocusRing(el, t, cfg)
		} else {
			inputFocusBorder(el, t, cfg)
		}
	}
	el = bindFormInvalidInput(el, t, cfg, inv)
	if cfg.label != "" {
		el.Label(cfg.label)
	}
	if cfg.disabled {
		// 关闭 MyGo 的 50% 自动淡化：禁用配色已在上面按 antd token 显式绘制。
		el = el.Disabled(true).DimDisabled(false)
	}
	if cfg.readonly {
		el = el.ReadOnly(true)
	}
	// 日期 / 时间原语在用户改动后触发 OnChange（userChanged）；guard 后调 cfg.onChg。
	fireInputEvents(el, cfg)
	return el
}
