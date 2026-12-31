# 更新日志

本文件记录 mygo-antdesign 的版本变更。格式参考 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)，版本号遵循 [语义化版本](https://semver.org/lang/zh-CN/)。**当前版本以 [Releases](https://github.com/lishuangquan1987/mygo-antdesign/releases) 为准**，本文件不手写"当前版本号"，避免与 README / `mygo.json` 漂移。

## [Unreleased]

### 修复 #17：输入框占位文字颜色可配置（2026-12-31）

- 新增 `ant.PlaceholderColor(s.Color)` ControlOption，可为 TextInput、PasswordInput、SearchInput、TextArea、NumberInput、TextInputBuffer、TextAreaBuffer、Mentions 及旧单值 TreeSelect 的 ShowSearch 搜索框单独指定占位文字颜色；未指定时仍用 antd `colorTextPlaceholder`，禁用态仍优先用 `colorTextDisabled`，已有输入值不受影响。其它接收 ControlOption 的控件（含 Combobox、Autocomplete、SelectSearch、TokenField、Select、Cascader、日期时间）忽略该选项，详见 godoc。
- 默认 Light / Dark 占位色保持 antd 的 25% 低对比 token（实测 1.84:1 / 2.25:1）；传 `ui.Current().Theme().TextMuted` 后实测达到 7.00:1 / 8.21:1（≥4.5:1 WCAG AA）。`HighContrast` 预设原有 5.74:1 不变。新增 `ant/uiux_placeholder_color_test.go` 覆盖 9 类控件亮/暗空值着色、8 类控件禁用态与 9 类已有值语义，并以 TextInput 真实像素验证默认与新颜色的对比度；示例见 `samples/input/demo.go`。记录见 `docs/design/20-ui-ux-audit-v2.md` §426。

### 移除 WASM 体积预算门禁（2026-12-30）

- 移除 `preview.yml`、`release.yml` 调用 `tools/pages` 时的 `-max-bytes 7340032`（WASM gzip 7 MiB 预算）规则；`tools/pages` 删掉 `-max-bytes` 标志、超预算报错与对应测试，gzip 压缩与加载页生成不变。升级 MyGo beta.19 后体积增长不再使预览/发布构建失败。

### MyGo 依赖升级到 v1.0.0-beta.19（2026-12-30）

- `github.com/egoist/mygo` 由 `v1.0.0-beta.14` 升至 `v1.0.0-beta.19`，同步 `Makefile` / CI / preview / release 版本引用；Go 下限仍为 1.27.3，不改变公开导出 API。
- 适配 beta.15–19 的 `NumberInputElement` / `TimeInputElement`、`MarkdownOptions.OnLink`、Access API 迁移；修复 Select / TreeSelect / TreeSelectShowSearch / Cascader / TimeInput（含 12 小时与 NeedConfirm）选择后失焦校验误触发、移动 Popup 关闭后焦点归还和 VirtualInput 清除按钮在 Enter 前卸载；`EditableText` 展示文本现随外部信号刷新。
- beta.19 `mygo vet` 新增信号检查的 35 条发现已全部修正（内部模型镜像 `OwnedWrite`、Peek / 响应式读取、同步 one-shot Watch apply），`golangci-lint` 0 issues；更新 30 张桌面 + 2 张移动端基线、TimeInput 紧凑 hash，并保留完整语义断言。详见 `docs/design/15-v2-migration.md` §3.6 与 `docs/design/20-ui-ux-audit-v2.md` §425。
- 验证：`go vet ./...`、`go run ./internal/check`、`golangci-lint run`、beta.19 `mygo vet .`、`go test -count=1 ./...`、`TestGalleryBaselines` 与 `TestMobileScreenshots` 全部通过（ant 87.74s、ant-mobile 78.67s、samples 65.00s、docs/tutorial 155.97s、gallery 8.32s、gallery-mobile 1.67s）。

### Round 256：ant-mobile Cascader 补齐 onTabsChange（新 Option CascadeOnTabsChange(func(index int))；对应上游 Cascader/CascaderView onTabsChange；本地只收零起索引、无事件对象；观察 Cascader/CascaderViewWith 的 activeTab，初始/同值不调；点击页签、选中/取消后自动跳至最深可见层、首层外部变化引发索引变化时触发；OnChange 同步先于下帧 tabsChange；滚轮形态 CascadePicker/CascadePickerViewWith 无页签不触发；nil 不挂 Effect）（2026-12-28，goal round 256）

- **对照/发现**：antd-mobile 5.43.0 cascader.d.ts:27 与 cascader-view.d.ts:27 均有 onTabsChange?(index:number):void（零起页签 index）；cascader-view.js:34 useState(0) tabActiveIndex，:59-62 useUpdateEffect(...,[tabActiveIndex]) 调 props.onTabsChange(tabActiveIndex)（跳过初次 mount），:63-65 value/levels变化后 setTabActiveIndex(levels.length-1) 自动跳到最深可见层，:66-71 index超max钳回最大，:83-88 Tabs onChange setTabActiveIndex(parseInt(key))（用户点页签也变index并回调），:72-78 选项选择截断/改写value后由上述effect自动跳。故上游 onTabsChange在有效tabActiveIndex变化后调用、初始/同值不调，用户点Tab与选择/清空导致自动跳层都覆盖，渲染后触发。本地 Cascader/CascaderViewWith列表视图内部 activeTab信号此前无onTabsChange；旧审计未单独登记该边界；滚轮形态无Tabs不走activeTab。
- **实现**：`ant-mobile/cascade.go:33-43` cascadeConfig增 onTabsChange func(index int)(:36)，保留onSelect/onChange等；`:56-65` 新 `CascadeOnTabsChange(fn func(index int)) CascadeOption`（只收零起int、无事件对象；nil不挂观察；不改选择/Tab/回调或其它Option）。`:448-459` 创建activeTab后仅cfg!=nil且cfg.onTabsChange非nil：last:=activeTab.Peek()；ui.Effect读idx:=activeTab.Get()，idx==last return，否则last=idx后cfg.onTabsChange(idx)。Effect首跑/同值不调，索引变化每次一次；点页签同步activeTab.Set(depth)(:545)；选项选中/取消（selectAt）后 :633 activeTab.Set(len-1)由下帧Effect回调；首层Watch(:461起)重置更深层并activeTab.Set(:472)也可触发。未改activeTab写入/渲染/Tab/列表/选择/CascadeOnChange/CascadeOnSelect/滚轮。选项点击先selectAt→activeTab.Set(:633)→同步cfg.onChange(st.path())(:635)；Effect后帧，实测顺序同步OnChange→下帧tabsChange；点页签只改activeTab不调OnChange。滚轮View/Picker不经列表视图activeTab Effect，传Option也不触发（测试验证）。示例 samples/mobile/demos_extra.go:760 原CascadeOnSelect闭包结束行尾加 `CascadeOnTabsChange(nil)`。
- **验证**：`ant-mobile/uiux_cascade_tabs_change_test.go:12 TestUIUXMobileCascadeOnTabsChange` Light390×300、三列地区树（浙江→杭州→西湖/滨江、宁波→海曙；江苏→南京→玄武/鼓楼、苏州→姑苏）、top0、AriaLabels省份/城市/区县、OnChange events change:path、OnTabsChange seen index/events tabs:N；另nil Tester与滚轮CascadePickerViewWith Tester。初始Framex2 seen/events空、RoleTab城市请选择Selected（初始最深index1）。Click杭州（active1）→seen[2]/events[change:浙江/杭州,tabs:2]（OnChange先、自动跳区县），RoleTab区县请选择Selected。Click城市杭州页签→seen[2,1]/events追加tabs:1（无change）、选中城市杭州。Click宁波→seen[2,1,2]/events=[change:浙江/杭州,tabs:2,tabs:1,change:浙江/宁波,tabs:2]。Click省份浙江页签→seen[2,1,2,0]；Click江苏→seen[2,1,2,0,1]/events末尾change:江苏,tabs:1。再Click省份江苏→seen加0；再次Click已激活同值省份江苏→seen不增。nil Tester Click杭州后区县请选择Selected（不阻断自动跳、无panic）。滚轮Tester初始与wheelTop.Set(1)+Frame×2后wheelCalls仍0。新测PASS0.02s（包0.957s）；Cascade回归中新测0.01s（包0.576s）；samples/mobile1.895s、完整ant-mobile23.690s PASS；gofmt/diff-check/vet/internal check/lint0；apidiff134行仅Compatible新增CascadeOnTabsChange（另含前轮未入基线项）无Incompatible；docsite10.496s PASS；golden1556/16、无r256探针；第一次最终全仓全绿（ant23.541s、ant-mobile46.602s、samples56.478s、samples/mobile5.121s、docs/tutorial68.583s、habit-mobile13.774s、gallery7.811s、gallery-mobile2.727s、tools/docsite20.814s等），第二次最终全仓全绿（ant26.924s、ant-mobile46.635s、samples50.622s、samples/mobile9.600s、docs/tutorial57.188s、habit-mobile14.912s、gallery9.412s、gallery-mobile2.594s、tools/docsite18.967s等）。
- **边界**：只新增 CascadeOnTabsChange(func(index int)) 一个Option；无事件对象/info/触发源/动画回调、无activeKey/defaultActiveKey外部受控Tabs/独立Tab配置或其它上游props；本地只映射内部activeTab零起数字索引，不新增tab可点性/键盘/读屏/布局样式；不改既有Tab选择/自动跳转。仅观察activeTab有效索引变化，初始/同值不调；选中/取消后自动跳转只有最深可见索引真变化才回调（activeTab同数值时即使OnChange已触发也不调；选中已处最深层状态未单测）；清空/取消自动跳层未单测；首层外部signal.Set由Watch(:461-472)重设后应观察但未专测；OnChange/CascadeOnSelect其它顺序仅测OnChange先于tabsChange，OnSelect与tabsChange同帧/all顺序未测。Effect后帧非同步，一帧内多次activeTab改动合并/漏中间索引未测；回调内再改信号重入/链式/抛错、多个Option后传覆盖/清空恢复、动态Option/重建/多view共享activeTab未测；nil仅验证默认自动跳转未整图像素对照。仅测CascaderViewWith（非弹层Cascader，虽公用列表view）；滚轮CascadePickerViewWith顶层Set不触发，未单独测CascadePicker弹层/CascadePickerView/loading等形态传Option（预期无页签不触发，仅代码推断/部分测试）；未测CascadeLoading(true)时Tabs点击/骨架与回调组合、disabled option路径。测试仅Light390×300、三列地区树/top0/AriaLabels省份城市区县/点页签与选项/wheelTop Set(1)；未测Dark/Compact/HighContrast/自定义主题、RTL/RM/DPR、真实窗口/触摸/键盘Tab/焦点读屏、窄宽溢出/长标签/空children/动态数据/不同top初值/CascadeOnSelect同设顺序；无新截图/golden；旧backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView其它项、其它未移植API等）保留，整体goal active，审计§264。

### Round 255：ant-mobile Dropdown 补齐 onVisibleChange（新 Option DropdownOnVisibleChange(func(visible bool))；对应上游 Dropdown onVisibleChange 的 visible 部分，本地无 info{key}/事件；观察受控 open 的布尔跃迁，初始/同值不调；锚点打开、外部 Set、遮罩关闭、选项选中关闭触发；选项选中先同步 OnSelect 再 Effect 回调 false；nil 不挂观察；不改 open/选择/遮罩/动画）（2026-12-28，goal round 255）

- **对照/发现**：antd-mobile 5.43.0 dropdown.d.ts:11 onVisibleChange?(visible:boolean, info:{key:string|null})=>void（另有activeKey/defaultActiveKey/closeOnMaskClick/closeOnClickAway/onChange等）；dropdown.js:108-133 把可见性交给Popup：afterShow调onVisibleChange(true,{key:cacheKeyRef.current})，afterClose调false带key（上游在show/close动画结束生命周期回调并带active key）；:93-97 ref.close→setValue(null)，:119-120 mask click→changeActive(null)。本地Dropdown是简化受控单菜单(options []string、按索引OnSelect、无activeKey/key、无ref/子菜单)，此前无onVisibleChange；旧审计未单独登记该边界。本轮只映射visible布尔通知，观察本地open信号跃迁，不复刻上传afterShow/afterClose动画完成时机。
- **实现**：`ant-mobile/float.go:464-468` dropdownConfig增 onVisible func(visible bool)(:467)，保留options/onSelect；`:480-488` 新 DropdownOnVisibleChange(fn func(visible bool)) DropdownOption（只收bool，无info{key}/事件；nil不挂观察）。`:568-578` 仅cfg.onVisible非nil：last:=open.Peek()；ui.Effect读visible:=open.Get()，同值return，否则last=visible后cfg.onVisible(visible)。初始首跑/同值Set不调，true↔false每次只调一次；锚点切换/外部open.Set/遮罩点击/选项选中关闭都经同一open布尔变化。未改open/遮罩/面板/选项渲染/选择/动画/CSS；nil无Effect默认开合整图不变。选项点击原为 open.Set(false)→同步cfg.onSelect(idx)(float.go:556-560)；Effect后续帧评估，本地顺序为OnSelect→下帧visible:false（测试事件验证）。遮罩点击MaskOnClick(func(){open.Set(false)})(float.go:525)只改open不调OnSelect；外部Set也不调OnSelect。示例 samples/mobile/demos_extra.go:1302 原 DropdownOnSelect 闭包结束行尾加 `DropdownOnVisibleChange(nil)`。
- **验证**：`ant-mobile/uiux_dropdown_visible_change_test.go:11 TestUIUXMobileDropdownOnVisibleChange` Light390×300 Column Dropdown open初始false、锚点Button筛选(OnClick toggle open)、Options全部/进行中、OnSelect记chosen/events、OnVisibleChange append seen/events；另初始open=true选中关闭Tester和nil Tester。初始关闭Framex2 seen/events空、chosen-1、无进行中；Click筛选→open true/seen[true]/events[visible:true]/HasText 进行中。外部open.Set(false)+Frame×2→open false/seen[true,false]/events[visible:true,visible:false]/chosen-1（未选择）；再Click筛选（已关闭）→open true/seen[true,false,true]。Click进行中→open false/chosen1/seen[true,false,true,false]/events[visible:true,visible:false,visible:true,select:1,visible:false]（OnSelect先visible后）。再Click筛选→open true/seen追加true；tt.ClickAt(Point{360,280})点遮罩外区→open false/chosen仍1/seen[true,false,true,false,true,false]（遮罩回调false不改选择）。外部Set true→seen追加true/chosen1；外部Set false→追加false/chosen1；同值false不追加。初始true Tester Framex2 seen2空/chosen2-1/HasText进行中；Click进行中→open false/chosen2=1/seen2[false]/events2[select,visible]。nil Tester：plain vs Option(nil)初始整图bytes.Equal；Click筛选→nilOpen true/HasText进行中；Click全部→nilOpen false/nilChosen0/菜单消失（默认正常、无panic）。测试调整：Dropdown打开时全屏遮罩会挡住按标签Click筛选与Click外部区域（Tester报other element covers），关闭路径改用外部open.Set(false)与ClickAt坐标遮罩，非实现bug。新测PASS0.04s（包1.113s）；Dropdown回归中新测0.01s（包0.384s）；samples/mobile2.167s、完整ant-mobile23.542s PASS；gofmt/diff-check/vet/internal check/lint0；apidiff133行仅Compatible新增DropdownOnVisibleChange（另含前轮未入基线项）无Incompatible；docsite9.070s PASS；golden1556/16、无r255探针；第一次最终全仓全绿（ant26.712s、ant-mobile47.555s、samples53.533s、samples/mobile5.823s、docs/tutorial62.826s、habit-mobile12.845s、gallery8.987s、gallery-mobile3.339s、tools/docsite17.972s等），第二次最终全仓全绿（ant27.438s、ant-mobile46.216s、samples48.549s、samples/mobile5.164s、docs/tutorial60.716s、habit-mobile17.247s、gallery8.939s、gallery-mobile3.065s、tools/docsite22.728s等）。
- **边界**：只新增 DropdownOnVisibleChange(func(visible bool)) 一个Option；无info{key}/activeKey/defaultActiveKey/触发来源/事件对象/DOM焦点、无ref.close/show、closeOnMaskClick/closeOnClickAway/onChange等上游props；本地仍简化单菜单无key缓存/多Dropdown.Item导航/子菜单。上游Popup afterShow/afterClose(动画后)触发带cacheKey；本地open信号布尔跃迁后下一布局帧触发，不等待slide动画结束、无key；nil不挂Effect；仅Dropdown，不改Popover/PopoverMenu。观察open初始/同值不调，所有布尔跃迁含锚点打开/外部Set/遮罩/选中关闭都调；Effect非同步，外部Set后需Frame，一帧内多次Set可能只见最终值/漏中间（未专测）；回调内再Set重入/链式/抛错、多个Option后传覆盖/nil后恢复、动态Option/重建/多Dropdown共享open未测。打开态按标签点锚点/外部区域被遮罩覆盖Tester不可达（改用外部Set与ClickAt遮罩）；实际点击锚点toggle关闭未作为独立路径测；遮罩关闭只测坐标(360,280)，未测其它坐标/边缘/外部组件命中。未单独测滑入滑出动画中间帧/关闭动画后回调时机(本地早于after动画)、Esc/键盘关闭/焦点/Tab/读屏、菜单项disabled/重复标签/空或单options/长列表滚动/多列/子菜单、anchor disabled/loading、点菜单内空白不关闭、快速连点/取消。未测Dark/Compact/HighContrast/自定义主题、RTL/RM/DPR、真实窗口/触摸/键盘、不同窗口/窄宽超高/多Dropdown重叠、Form/Dialog/Overlay/滚动容器。测试仅Light390×300、初始false普通+初始true选中关闭、Options全部/进行中、锚点筛选/遮罩坐标(360,280)、nil初始整图对照；无新截图/golden；旧backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView其它项、其它未移植API等）保留，整体goal active，审计§263。

### Round 254：ant-mobile Popover 补齐 onVisibleChange（新 Option PopoverOnVisibleChange(func(visible bool))；对应上游 Popover onVisibleChange；观察受控 open 的布尔跃迁，初始/同值不调；锚点切换/外部 Set/点击外部或 Esc 都触发；Effect 在后续布局帧评估，点击外部/Esc 先同步 OnClose 再回调 false；外部 Set 不触发 OnClose；nil 不挂观察；不改开关/PopoverMenu）（2026-12-28，goal round 254）

- **对照/发现**：antd-mobile 5.43.0 popover.d.ts PopoverProps有 defaultVisible?/visible?/onVisibleChange?(visible:boolean):void；popover.js:28-31 usePropsValue({value:props.visible,defaultValue:props.defaultVisible,onChange:props.onVisibleChange})，setVisible触发onVisibleChange；:41-43 ref show/hide setVisible true/false，:127锚点click setVisible(v=>!v)，:140-144 click-away setVisible(false)（内部可见性切换都经onChange；受控props外部变更本身不走该回调）。本地Popover为受控open信号，此前只有PopoverOnClose且不覆盖锚点切换/外部Set；旧审计未单独登记onVisibleChange边界。本地open是所有可见性路径共同信号，可用Effect观察布尔跃迁。
- **实现**：`ant-mobile/popover.go:40-52` popoverConfig增 onVisible func(visible bool)(:46)，保留onClose；`:73-81` 新 `PopoverOnVisibleChange(fn func(visible bool)) PopoverOption`（只收bool，无事件/info/ref/触发源；nil不挂观察）。`:186-196` 仅cfg.onVisible非nil：last:=open.Peek()；ui.Effect读visible:=open.Get()，visible==last return，否则last=visible后cfg.onVisible(visible)。Effect只读open.Get，初始首跑/同值Set不调，true→false与false→true均只调一次；锚点/外部open.Set/点击外部或Esc的closePop都经同一跃迁。未改open/closePop/PopoverOnClose/PopoverMenu/内容/位置/箭头/深色；nil无Effect、默认开合与整图不变。外部点击/Esc的closePop同步 open.Set(false)→OnClose，Effect后续布局帧评估故本地顺序为同步OnClose再visible:false；外部Set不经closePop不调OnClose。PopoverMenu共用PopoverOption/Popover构建也可传（未单独测菜单回调）。示例 samples/mobile/demos_more.go:787 原PopoverOnClose选项后加 PopoverOnVisibleChange(nil)。
- **验证**：`ant-mobile/uiux_popover_visible_change_test.go:11 TestUIUXMobilePopoverOnVisibleChange` Light390×300 Column、锚点Button更多 OnClick toggle open、Popover content气泡内容、PopoverBottom；OnClose记closed/events加close，OnVisibleChange append seen bool/events加visible:true|false；另有初始open=true Esc Tester和nil Tester。初始false Frame×2 seen空/closed0/无气泡内容；Click更多→open true/seen[true]/events[visible:true]/HasText；再Click更多→open false/seen[true,false]/closed0/events[visible:true,visible:false]；第三次Click→true/seen[true,false,true]。Click外部区域→open false/closed1/seen[true,false,true,false]/events[visible:true,visible:false,visible:true,close,visible:false]（OnClose先、visible false后）。外部Set true→seen追加true/closed仍1；外部Set false→追加false/closed仍1；同值false Set不追加。初始true Tester Framex2 got空/closed0/HasText初始气泡；Key Esc+Frame×2→open false/closed1/got[false]；外部Set true→got[false,true]。nil Tester：plain vs PopoverOnVisibleChange(nil)初始整图bytes.Equal；Click更多→nilOpen true且HasText；Click外部→nilOpen false且内容消失（不阻断开合、无panic）。新测PASS0.02s（包1.002s）；Popover回归中新测0.01s（包20.417s）；samples/mobile2.565s、完整ant-mobile18.670s PASS；gofmt/diff-check/vet/internal check/lint0；apidiff132行仅Compatible新增PopoverOnVisibleChange（另含前轮未入基线项）无Incompatible；docsite7.953s PASS；golden1556/16、无r254探针；第一次最终全仓全绿（ant25.757s、ant-mobile44.435s、samples54.974s、samples/mobile6.154s、docs/tutorial60.423s、habit-mobile10.852s、gallery16.419s、gallery-mobile2.961s、tools/docsite20.847s等），第二次最终全仓全绿（ant26.140s、ant-mobile47.864s、samples52.118s、samples/mobile7.125s、docs/tutorial56.793s、habit-mobile10.474s、gallery9.543s、gallery-mobile5.668s、tools/docsite19.816s等）。
- **边界**：只新增 PopoverOnVisibleChange(func(visible bool)) 一个Option；无事件对象/info/触发来源/DOM焦点；未新增defaultVisible/uncontrolled/visible受控prop语义（本地仍open信号受控）、destroyOnHide、trigger、ref.show/hide/visible、getContainer、stopPropagation、Promise等props。Option共用PopoverOption给PopoverMenu但本轮仅测普通Popover（既有PopoverMenu在全仓回归）。观察open：初始/同值不调，所有布尔跃迁包括外部Set/锚点toggle都调；Effect后续帧评估非同步，外部Set后需Frame、一帧内多次Set可能只见最终值漏中间跃迁（未专测）；回调内再Set重入/链式/抛错、多个Option后传覆盖/nil后恢复、动态Option/重建/多个Popover共享open未测；Effect常驻不依赖open当前值。点击外部/Esc同步open.Set→OnClose再下帧visibleChange(false)（事件序列验证）；锚点切换/外部Set不调OnClose（已验证）；点击气泡内容/内部按钮不关闭旧行为、PopoverMenu选择动作/外部关闭顺序未本轮重测；未测所有回调交错顺序、快速连点、动画中间帧、focus/键盘/读屏。未测Dark/Compact/HighContrast/自定义主题、RTL/RM/DPR、真实窗口/触摸/键盘、不同placement/箭头/深色/内容/空内容、窄宽溢出、多Popover重叠/滚动遮挡/移动端焦点。测试仅Light390×300、初始false(普通)与true(Esc)、Bottom默认箭头、锚点更多/外部区域、nil初始整图对照；无新截图/golden；旧backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView其它项、其它未移植API等）保留，整体goal active，审计§262。

### Round 253：ant-mobile ImageViewer 补齐 onIndexChange（新 Option ImageViewerOnIndexChange(func(index int))；对应上游 MultiImageViewer onIndexChange；观察受控 page 信号并按 0..count-1 钳制，仅有效索引变化时回调一次；初始/同值/钳制同值不调；用户触摸翻页与外部 page.Set 均触发；无事件/Promise；count<=0 或 nil 不挂 Effect；不改翻页/关闭/页码）（2026-12-28，goal round 253）

- **对照/发现**：antd-mobile 5.43.0 image-viewer.d.ts:30 MultiImageViewerProps 有 onIndexChange?(index:number):void（单图 ImageViewer 无）；image-viewer.js:43-60 Multi内部index，onSlideChange(newIndex)在同类索引时return，否则setIndex并调props.onIndexChange(newIndex)，:71-75交给Slides。slides.js:20-27 swipeTo先bound(index,0,count-1)再调props.onIndexChange(i)并api.start；:33-40 useDrag松手swipeTo；image-viewer.js:48-53 ref.swipeTo也经它，所以手势/命令式切页均调且初始/同索引不调。本地 ImageViewer 为受控多图(open/page信号+PageView+count/build)，此前 viewerConfig 只有 onClose；旧审计无单独 onIndexChange 边界（泛 ImageViewer/PageView backlog仍有缩放/动画等其它未做项保留）。MyGo PageView手指释放时 page.Set(clamp),外部也可Set同信号；本地将“手势/ref.swipeTo 改页→onIndexChange”映射为“观察page信号的有效索引变化”。
- **实现**：`ant-mobile/overlay.go:125-128` viewerConfig 增 onIndexChange func(index int)(:127)，保留onClose；`:133-140` 新 ImageViewerOnIndexChange(fn func(index int)) ImageViewerOption（无info/事件/Promise；nil不挂观察）。`:281-300` 仅cfg.onIndexChange非nil且count>0时注册：clamp负值→0、>=count→count-1；last:=clamp(page.Peek())；ui.Effect中 idx:=clamp(page.Get())，若idx==last return，否则 last=idx 后 cfg.onIndexChange(idx)。Effect只读page.Get，故仅有效索引变化调用一次；初始首跑/同值Set/越界Set钳成当前有效值均不调。未改page信号/翻页关闭/PageView/onClose/open/页码/缩放；nil或count<=0无额外观察，nil保持默认翻页。示例 samples/mobile/demos_official.go:381 原 ImageViewerOnClose 闭包后的同一调用行尾加 ImageViewerOnIndexChange(nil)。
- **验证**：`ant-mobile/uiux_imageviewer_index_change_test.go:11 TestUIUXMobileImageViewerOnIndexChange` Light390×400、open=true、page0、count3、build「图片N」、OnClose计数、OnIndexChange append到seen；另nil Tester count2。初始Frame×2 seen空/closed0/HasText1/3/open true；Set0→不调；Set1→seen[1]/2/3；再Set1→不调；Set5→seen[1,2](钳2)；Set2→不调(钳后同2)；Set-3→seen[1,2,0](钳0)。Advance400ms后 FingerDown(330,200)→Move(60,200)→Up(60,200)→page1/seen[1,2,0,1]/2/3；再Advance400ms反向右滑60→330→page0/seen[1,2,0,1,0]/1/3；全程closed0/open true（翻页不关闭）。nil Tester初始1/2；nilPage.Set1→2/2、open true（不阻断翻页/无panic；未做nil与未传整图像素相等）。新测PASS0.02s（包1.611s）；ImageViewer/Image回归中新测0.01s（包0.529s）；samples/mobile4.923s、完整ant-mobile42.555s PASS；gofmt/diff-check/vet/internal check/lint0；apidiff131行仅Compatible新增ImageViewerOnIndexChange（另含前轮未入基线项）无Incompatible；docsite11.403s PASS；golden1556/16、无r253探针；第一次最终全仓全绿（ant26.908s、ant-mobile43.271s、samples60.175s、samples/mobile7.717s、docs/tutorial65.944s、habit-mobile17.699s、gallery14.980s、gallery-mobile8.859s、tools/docsite29.210s等），第二次最终全仓全绿（ant30.170s、ant-mobile49.777s、samples53.606s、samples/mobile3.732s、docs/tutorial76.597s、habit-mobile20.867s、gallery8.064s、gallery-mobile3.678s、tools/docsite30.286s等）。
- **边界**：只新增 ImageViewerOnIndexChange(func(int)) 一个 Option；无上游单独MultiImageViewer类型/导出、无ref/swipeTo/show、无info/事件/Promise/取消；不新增maxZoom/renderFooter/imageRender/mask.onClick/afterClose/classNames等props。只观察有效(clamp后)索引：初始/同值/越界钳成当前值不调；原始page仍保留越界值，既有pageText(overlay.go:180-182)仍page.Get()+1未clamp，越界时回调索引与显示页码可能不一致（未修页码越界/未测期间其他交互）；count<=0或nil不挂Effect；count=1/负count未测。Effect不依赖open：关闭态外部page.Set也会触发观察（未专测）；page.Set后下一帧Effect评估，快速连续Set合并/漏中间索引未测；回调内再改page重入/链式/抛错/改open未测；多个回调后传覆盖/清空/恢复/动态Option/重建/共享page多viewer未测。手势仅Light390×400初始page0、330→60与反向两次触摸翻页，未测慢拖/高速抛掷/取消/边界回弹/loop/多指/缩放后翻页/双击缩放组合/真实鼠标触屏；未测RTL/ReduceMotion/DPR、Dark/Compact/HighContrast/自定义主题、真实窗口/读屏/键盘Esc/焦点、动画中间帧、像素差异（Option不改样式；nil仅功能验证未整图对照）。原有closed回调/开关手势/缩放/页码既有测试与全仓回归通过但本轮未逐个重测全部手势；无新截图/golden；旧backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView其它项、其它未移植API等）保留，整体goal active，审计§261。

### Round 252：ant-mobile Dialog 补齐 actions/onAction/closeOnAction（新增 DialogAction 结构与 DialogActions(rows ...[]DialogAction)/DialogOnAction(func(DialogAction,int))/DialogCloseOnAction(bool)；有效 actions 行替代旧 confirm/cancel footer，2/2/1 等分行+行内 index；OnClick→OnAction→（若 true）close；默认 false；disabled 40%不回调；不调 OnCancel/OnConfirm；旧 footer 无有效行保持）（2026-12-28，goal round 252）

- **对照/发现**：antd-mobile 5.43.0 dialog.d.ts:10-13 有 actions?: (Action|Action[])[]、onAction?(action,index)、onClose?、closeOnAction?；dialog.js:9-14 默认 actions:[]/closeOnAction:false；:31-46 每个 row 单项/数组渲染 DialogActionButton，点击先 Promise.all([action.onClick?.(),props.onAction?.(action,index)])（index 为行内索引），若 closeOnAction 调 props.onClose。dialog-action-button.d.ts:3-10 Action 有 key:string|number/text:ReactNode/disabled?/danger?/bold?/onClick?；实现 Button fill none/shape rectangular/block/color danger|primary/disabled，bold 类。dialog.css:54-77 action-row flex/stretch、上 border 0.5px；按钮 flex1/padding10/font18/line-height25/radius0/右边border0.5（末项无）/bold700。本地此前 Dialog 只有固定确认/取消 footer，无 actions；旧审计 §252/§254/§255 及多轮旧 backlog 的 Dialog actions 缺项已更新清理。
- **实现**：`ant-mobile/dialog.go:27-34` 新导出 DialogAction{Key string;Text string;Disabled/Danger/Bold bool;OnClick func()}（Key不要求唯一、不用于读屏名；无事件对象/Promise）。`:36-47` dialogConfig 增 actions [][]DialogAction/onAction func(DialogAction,int)/closeAction bool(默认false)；`:93-111` 新 DialogActions(rows ...[]DialogAction) 跳过空行/浅拷贝每行/无有效行保持旧footer/再次调用覆盖；`:113-119` 新 DialogOnAction(func(action DialogAction,index int))；`:121-127` 新 DialogCloseOnAction(bool)。`:260-304` len(actions)>0 时 Column footer、每行 Row Stretch+顶部0.5px Border，按钮等分宽；`:272-282` 点击先 action.OnClick→cfg.onAction(action,行内i)→closeAction时 dismiss(false,nil)（open false/afterClose/OnClose，不调 OnCancel/OnConfirm）；无有效行走旧footer不变，actions存在时不渲染旧按钮。`:356-397` dialogActionBtn：Danger→tok.Danger否则Primary；Padding dip10/Radius0/Background tok.Background/Pressed darken .08；非末项右border .5；FontSize18/LineHeight25/18/SingleLine/Bold700；Disabled整体Opacity .4、DimDisabled(false)、不挂OnClick。示例 samples/mobile/demos.go:246 原 DialogOnCancel 行尾加 DialogActions([]antmobile.DialogAction(nil)), DialogOnAction(nil), DialogCloseOnAction(false)（空行/默认等价，无视觉变化）。
- **验证**：`ant-mobile/uiux_dialog_actions_test.go:11 TestUIUXMobileDialogActions` Light390×500。默认等价：普通 Dialog vs 追加 DialogActions()/DialogActions([]DialogAction(nil))/DialogOnAction(nil)/DialogCloseOnAction(false) 整图 bytes.Equal 且旧按钮原确认/原取消仍在。多行 Tester：open=true，旧OkText/CancelText原确认/原取消+旧回调计数；actions 三行2/2/1：稍后(later,OnClick)、处理(go,Bold,OnClick)/删除(del,Danger,OnClick)、禁用动作(blocked,Disabled,OnClick)/仅全局(only,无OnClick)。初始无回调且旧按钮不可定位；Access RoleButton 五动作仅 blocked Disabled；Bounds row1/row2 各半宽约bodyW/2、row3约bodyW，row1同Y、后两行依次下方。Click稍后→hits[later0]/trace[later-click,global:later]；处理→index1/trace加[go-click,global:go]；删除→行内index0；禁用动作→无hit/trace不变/open true；仅全局→无OnClick仍global:only；全程open true、旧确认/取消/close计数0。CloseOnAction=true 第二 Tester：执行(run,OnClick trace click)+禁用动作(blocked,Disabled,OnClick blocked-click)，DialogOnClose trace close、DialogOnAction trace global:Key并记录action/index、旧确认/取消计数。禁用动作→open true/trace空/closes0；执行→open false/trace[click,global:run,close]/closes1/收到Key run Text执行 index0/旧确认取消0。新测PASS0.03s（包1.170s）；Dialog/Modal回归包0.400s、samples/mobile1.768s、完整ant-mobile15.366s PASS；gofmt/diff-check/vet/internal check PASS；初版闭包 action,index:=action,i 被 golangci-lint copyloopvar 判冗余，删除并依赖Go1.27逐轮range后 lint0 issues；apidiff130行仅Compatible新增DialogAction/DialogActions/DialogOnAction/DialogCloseOnAction（另含前轮未入基线项）无Incompatible；docsite7.417s PASS；golden1556/16、无r252探针；第一次最终全仓全绿（ant22.551s、ant-mobile35.333s、samples40.514s、samples/mobile3.151s、docs/tutorial50.740s、habit-mobile17.560s、gallery9.821s、gallery-mobile4.560s、tools/docsite21.751s等），第二次最终全仓全绿（ant24.512s、ant-mobile37.646s、samples40.339s、samples/mobile6.756s、docs/tutorial49.159s、habit-mobile15.628s、gallery8.364s、gallery-mobile1.997s、tools/docsite18.382s等）。
- **边界**：只新增一个导出结构与三个Option；DialogAction Key/Text仅string（无string|number素材、ReactNode/Rich content、NativeProps/className/style/自定义子节点/任意Button配置），OnClick无事件对象/Promise/loading/异步等待；DialogOnAction仅action值副本+行内index（非跨行总序号），DialogCloseOnAction默认false。有效actions整体替代旧footer，不能混用旧确认/取消与actions；DialogAlert/DialogConfirm/命令式宿主/DialogBody+actions/image+actions 组合未测。DialogActions浅拷贝每行忽略空行/无行，重复调用覆盖/清空后回退旧footer/再设actions/共享切片/运行中改结构未测；Key不要求唯一/不校验空Key/不用于渲染或读屏，空Text仍渲染空按钮未测；后传 OnAction 覆盖等未测。测试仅Light390×500、Actions语义/顺序/index/disabled Access/简单bounds；未像素断言 danger/bold/disabled opacity/边框/border-right/pressed背景、未对antd截图、未测长文本折行/截断(SingleLine)/过多超宽/极小窗口/无title+仅actions/header/image/body组合高度滚动/空片段/自动高度间距/RTL/DPR/RM/Dark/Compact/HighContrast/自定义主题/真实窗口。未测键盘Enter/Space/Tab顺序/初始焦点/焦点环/读屏自定义名称（仅AccessByRole用text）/disabled点击返回值（忽略Click error只断言无回调不关闭）/hover pressed动画帧/快速多次点击/回调内改open重入panic/OnAction nil且CloseOnAction=true/OnClick nil且CloseOnAction=true（仅测OnClick非nil+global+close）/afterClose具体顺序（仅OnClose trace）。未改Dialog Header/Image/Content/Title/RoleDialog/Description/焦点/Esc/遮罩/旧footer。无新截图/golden；旧backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等；Dialog actions已补齐）保留，整体goal active，审计§260。

### Round 251：ant-mobile Slider 补齐 onAfterChange（新 Option SliderOnAfterChange(func())；无参数/事件对象；主按钮按下后的 PointerRelease 回调一次，覆盖轨道点击与拖动松手（含触摸），值未变也回调；PointerCancel 不回调；键盘/程序 Set/辅助技术不触发；不改拖动/值/OnChange）（2026-12-28，goal round 251）

- **对照/发现**：antd-mobile 5.43.0 slider.d.ts:18-19 有 onChange 和 onAfterChange?(value: SliderValue)；slider.js:53-56 的 onAfterChange 包装调 props.onAfterChange(reverseValue(value))；:104-127 轨道点击 setSliderValue 后调 onAfterChange(nextSliderValue)（disabled/dragLock 提前 return）；:140-156 onDrag 的 first/last 中 last 调 onAfterChange(next) 并 100ms 后减 dragLock；thumb.js:28-39 useDrag 调 onDrag(prev+diff, state.first, state.last)。slider.js 无键盘 handler，键盘/程序改值不走 afterChange。本地此前只有 SliderOnChange；旧审计 §214 SliderTicks、§218 SliderFillColor 两处边界均写未新增 onAfterChange。
- **实现**：`ant-mobile/numeric.go:332-343` sliderConfig 增 onAfter func()(:339)；`:359-366` 新 SliderOnAfterChange(fn func()) SliderOption（本地无参数/事件对象，值读信号；nil 不挂 OnPointer）。`:493-514` 保留 OnChange；仅 cfg.onAfter 非nil 挂 el.OnPointer：active初始false，ui.PointerPress→active=(ev.Button==0)，ui.PointerRelease→若active清false并调 cfg.onAfter() 一次，ui.PointerCancel→active=false不回调，其它事件不改状态；cfg.disabled 时 handler提前return。handler 不消费事件，MyGo SliderBase 默认拖动/赋值/OnChange 照常；release时可读到该次press/move已写入的信号值；轨道点击/拖动松手，值不变仍回调；程序Set/键盘/辅助技术步进不触发。未设时不挂OnPointer。示例 samples/mobile/demos_official.go:512 原 SliderTicks(false) 后同调用行加 SliderOnAfterChange(nil)。
- **验证**：`ant-mobile/uiux_slider_afterchange_test.go:10 TestUIUXMobileSliderOnAfterChange` Light390×140、单Slider(信号50、Range0–100、Step5、AriaLabel滑块、OnChange计数、OnAfter记录 when sig 到 during)，坐标 x=r.X+14+(r.W−28)*f、y=r.Y+r.H/2。初始 after0/changes0/sig50；Click中心（sig仍50）→after1 during[50]（值不变仍回调）；Drag(.2→.8)→sig80 after2 during[1]80 changes>0；Focus+Right→sig85 after2；sig.Set35→sig35 after2；FingerDown(.3) after2、FingerMove(.7)+Frame、FingerUp(.7)→sig70 after3 during[2]70；FingerDown(.4)+FingerMove(.6)+Frame+FingerCancel→after3不变；Disabled Tester Drag(.2→.8)→after0 sig50；plain vs SliderOnAfterChange(nil) 整图 bytes.Equal；nil Tester Drag(.2→.4)→sig40无panic。新测PASS0.01s（包1.088s）；Slider回归中新测0.00s（包0.373s）；samples/mobile1.804s、完整ant-mobile24.678s PASS；gofmt/diff-check/vet/internal check/lint0；apidiff126行仅Compatible新增SliderOnAfterChange（另含前轮未入基线项）无Incompatible；docsite5.930s PASS；golden1556/16、无r251探针；旧§214/§218已加指针；第一次最终全仓全绿（ant24.680s、ant-mobile37.933s、samples39.136s、samples/mobile4.044s、docs/tutorial55.835s、habit-mobile12.560s、gallery8.637s、gallery-mobile3.251s、tools/docsite15.333s等），第二次最终全仓全绿（ant23.998s、ant-mobile38.096s、samples43.162s、samples/mobile4.620s、docs/tutorial54.456s、habit-mobile17.718s、gallery7.574s、gallery-mobile1.931s、tools/docsite22.606s等）。
- **边界**：只新增 SliderOnAfterChange(func()) 一个 Option；无value/事件对象/坐标/手势参数、无Promise/独立after事件；仅 active 布尔状态机捕获主键按下→同一手势PointerRelease，不区分轨道点击（本地press即赋值无单独onClick）与拖拽松手；两边都在release调用；未按直接release无回调，PointerCancel不调用并清active；未测多pointer、非主键/中键、指针离开后release、双击等。未复刻上游100ms dragLock/专门track click抑制（本地无独立click，松手后立刻再press/release仍回调）；上游传reverseValue后的value，本地不传参。未测回调改信号/重入/抛错、多个后传覆盖/nil清空后重设、Option动态/重建/共享信号多Slider、step=0/非5步长/小数/负或非法范围、ticks/fillColor/disabled同时OnChange计数、读屏/程序化step是否不回调；未测键盘Space/Home/End/PageUp后的after、RTL/ReduceMotion/DPR、Dark/Compact/HighContrast/自定义主题、真实窗口鼠标触摸键盘、窄宽/超高/垂直/Overlay/Form/滚动容器、动画中间帧/读屏焦点环、拖动中禁用/快速连拖/取消后下一手势。测试仅Light390×140单个水平Slider 0–100 step5（另Disabled/nil Tester），用Tester Click/Drag/Finger，无新截图/golden；旧backlog保留，整体goal active，审计§259。

### Round 250：ant-mobile Input 补齐 onEnterPress（新 Option InputOnEnterPress(func())；本地无事件对象/preventDefault；字段聚焦时每次按 Enter（含 Shift/Ctrl）先观察回调，再继续 MyGo 默认编辑/既有 InputOnSubmit；返回 false 不拦键；nil 不挂 OnKey；不改值）（2026-12-28，goal round 250）

- **对照/发现**：antd-mobile 5.43.0 input.d.ts:7,16 的 InputProps 有 onEnterPress?(e: KeyboardEvent<HTMLInputElement>)；input.js:10,27-29,108 import useInputHandleKeyDown，用 mergedProps.onEnterPress/onKeyDown 生成 handleKeydown 挂 onKeyDown；input/useInputHandleKeyDown.js:5-9 当 onEnterPress 存在且 e.code==='Enter'||keyCode===13 调 onEnterPress(e) 再 onKeyDown（不过滤修饰键/组合态，自身不 preventDefault）。本地 Input 此前只有 InputOnSubmit（input.go:58-59，挂 MyGo TextInput OnSubmit），无独立 Enter 观察入口；Round248 §256 已补 TextAreaOnEnterPress，Round231 §239 旧边界列过 Input onEnterPress 未新增。
- **实现**：`ant-mobile/input.go:21-38` inputConfig 增 onEnter func()(:26)，保留既有 onSubmit 等字段；`:61-68` 新 InputOnEnterPress(fn func()) InputOption，本地无事件对象/preventDefault，nil 不挂 handler。`:157-167` 在 field.OnSubmit(cfg.onSubmit)(:157-159) 之后，仅 cfg.onEnter 非nil 时挂 field.OnKey(func(k ui.KeyEvent) bool { if k.Key==ui.KeyEnter { cfg.onEnter() }; return false })；Element.OnKey 在自身按键处理前运行，聚焦时每次 Enter（含 Shift/Ctrl、连按）先观察回调，再交回 MyGo TextInput 默认编辑与既有 InputOnSubmit；始终返回 false，不消费按键/不阻止或替代提交/不改信号、OnChange、InputOnSubmit、清除、焦点、只读、禁用或其它 Option；未设置不额外挂 OnKey。只改 Input，不改 TextArea/SearchBar。示例 samples/mobile/demos_more.go:81 原 Input 的清除图标/AutoFocus/OnFocus/OnBlur 选项行尾加 InputOnEnterPress(nil)。
- **验证**：`ant-mobile/uiux_input_enterpress_test.go:11 TestUIUXMobileInputOnEnterPress` Light300×180 Column Input(placeholder输入、OnChange计数、OnEnterPress计数并记录 q 到 during、InputOnSubmit计数)+Button外部区域。初始 enters0/changes0/submits0、不聚焦、q""；Focus输入 Type ab→q ab/changes>0/enters0/submits0；Enter(0)→enters1 during["ab"](观察时为提交前值)/submits1(既有提交仍触发一次)/q保持ab；Type c→q abc；Shift+Enter→enters2 during[1]abc/q abc；Ctrl+Enter→enters3 during[2]abc/q abc（单行值未改；未单独断言修饰键 Enter 的 submit 次数）。Click外部区域失焦后按 Enter→enters/submits/q均不变。InputOnEnterPress(nil) vs未传整图 bytes.Equal；独立 nil Tester 配 InputOnSubmit：Focus输入 Type z Enter→q z/nilSubmits1（nil 不拦默认提交、无 panic）。新测PASS0.08s（包2.161s）；Input/TextArea/SearchBar回归中新测0.02s（包0.940s）；samples/mobile1.911s、完整ant-mobile18.016s PASS；gofmt/diff-check/vet/internal check/lint0；apidiff125行仅Compatible新增InputOnEnterPress（另含前轮未入基线项）无Incompatible；docsite11.336s PASS；golden1556/16、无r250探针；旧§239已加指针。第一次最终全仓全绿（ant23.712s、ant-mobile37.253s、samples40.842s、samples/mobile4.974s、docs/tutorial55.708s、habit-mobile15.311s、gallery10.727s、gallery-mobile7.217s、tools/docsite16.380s等），第二次最终全仓全绿（ant23.300s、ant-mobile39.629s、samples41.689s、samples/mobile5.343s、docs/tutorial54.017s、habit-mobile16.869s、gallery8.411s、gallery-mobile2.906s、tools/docsite21.263s等）。
- **边界**：只新增 InputOnEnterPress(func()) 一个 Option；无 KeyboardEvent/按键码/修饰键参数、无 preventDefault/stopPropagation，不能取消默认提交或阻止既有 InputOnSubmit；只适用单行 Input，不改 TextArea/SearchBar，不暴露 onKeyDown/onKeyUp、onCompositionStart/End、InputRef 等。InputOnSubmit 继续映射 MyGo OnSubmit，与本 Option 独立可并存；只测纯 Enter 同时有两者均触发，未测 OnSubmit 内改信号/禁用/重入与后续默认编辑的交互。未测按键 repeat/长按、IME 组合态 Enter、Alt/Super 等其余修饰、修饰键 Enter 的 submit 次数、Disabled/ReadOnly 组合（只读可否聚焦按 Enter）、AutoFocus+Enter、Clear/OnlyShowClearWhenFocus/密码/最大长度组合、Form/Dialog/Overlay/窗口键盘、回调内改信号/重入/抛错、多个 OnKey 先后/覆盖、读屏播报/焦点环/动画中间帧。未测动态 Option/重建、多个 OnEnterPress 后传覆盖/nil 清空后再设、Dark/Compact/HighContrast/自定义主题、RTL/RM/DPR、真实窗口触摸鼠标键盘、窄宽溢出/边框布局/可清除图标视觉、其它上游 Input props/DOM 细节；测试仅 Light300×180 初始空值 ab→Enter→c→Shift+Enter→Ctrl+Enter→外部点→再Enter/nil整图与默认提交。无截图/golden；旧 backlog 保留，整体 goal active，审计§258。

### Round 249：ant-mobile Segmented 补齐逐项禁用（新 Option SegmentedDisabledItems([]bool)；与全局 SegmentedDisabled 取 OR；短列表 false/超长忽略；禁用项 Weak 色/Disabled(true)/DimDisabled(false)/无点击与键盘 handler；←/→ 循环、Home/End 跳过）（2026-12-28，goal round 249）

- **对照/发现**：antd-mobile 5.43.0 segmented.d.ts:1,5-15 复用 rc-segmented 的 SegmentedLabeledOption/SegmentedProps，options 为 (SegmentedRawOption|SegmentedLabeledOption)[]；segmented.js 对带 icon 的 option 保留 restOption（去 icon/label）后交 RcSegmented options:extendedOptions；package.json 的 rc-segmented ~2.4.1 的 labeled option 由此带 disabled（仅核对 antd-mobile 声明/转发，未拉 rc 源码实跑）。本地 segmented.go:10-16 既有注释已称“禁用项 Weak 色、不响应点击”，但此前 segmentedConfig 只有全局 disabled bool 与 SegmentedDisabled(bool)，无逐项禁用入口；相邻 Tabs/CapsuleTabs 已有 Disabled([]bool)+nextEnabled 跳过先例。旧审计无 Segmented 逐项禁用边界指针。
- **实现**：`ant-mobile/segmented.go:24-30` segmentedConfig 增 disabledItems []bool(:26)；`:35-42` 新 `SegmentedDisabledItems(disabled []bool) SegmentedOption`，保存切片引用，nil 保持旧行为；原 SegmentedDisabled(:32-33) 不变。`:99-104` disabledAt = cfg.disabled OR 合法索引数组项（短列表 false、超长忽略）；`:107-116` nextEnabled 沿 dir 循环跳过 disabledAt，回退 from。`:171-180` 动态文字色先 disabledAt→tok.Weak，再 selected tok.Text/否则 TextSecondary；`:183-184` 禁用项 Disabled(true).DimDisabled(false)、不挂 OnClick/OnKey；可用项保留原点击(:186-194)与键盘(:199-228)。`:206-217` Left/Right/Home/End 经 nextEnabled 跳过禁用项，`:218-226` 选中变化才 OnChange 并聚焦目标；RoleTab/AccessSelected(:162-164)、thumb/300ms 动画、block 布局不变。示例 samples/mobile/demos_more.go:427 原 Segmented 行尾加 `SegmentedDisabledItems(nil)`。
- **验证**：`ant-mobile/uiux_segmented_disabled_items_test.go:11 TestUIUXMobileSegmentedDisabledItems` Light390×140、AriaLabel周期、OnChange记录。主 Tester selected0 日/周/月/年、DisabledItems {false,true}（短列表）：日可用 Selected、周 Disabled、月/年可用；点周不变，点月→2 changes[2]，点日→0 changes[2,0]；Focus日 Right跳过周→月2、Left→日0、End→年3、年 Right循环回日0，changes=[2,0,2,0,3,0]。边界 Tester selected1 甲乙丙丁 {true,false,false,true}：Focus乙 End→丙2 changes[2]，Home→乙1 changes[2,1]，Left循环跳甲/丁→丙2 changes[2,1,2]，Right跳丁/甲→乙1 changes[2,1,2,1]（初版预期错已修正）。nil 与未传整图 bytes.Equal；逐项全 true 与 SegmentedDisabled(true) 整图 bytes.Equal。新测PASS0.11s（包12.502s）；Segmented|Tabs回归0.01s（包0.864s）；samples/mobile2.334s、完整ant-mobile85.606s PASS；gofmt/diff-check/vet/internal check/lint0；apidiff124行仅Compatible新增SegmentedDisabledItems无Incompatible；docsite23.839s PASS；golden1556/16、无r249探针。第一次最终全仓全绿（ant24.679s、ant-mobile46.034s、samples69.823s、samples/mobile4.928s、docs/tutorial91.278s、habit-mobile16.971s、gallery9.726s、gallery-mobile11.418s、tools/docsite22.598s等），第二次最终全仓全绿（ant38.716s、ant-mobile57.304s、samples65.220s、samples/mobile11.413s、docs/tutorial91.341s、habit-mobile34.583s、gallery14.495s、gallery-mobile7.265s、tools/docsite49.725s等）。
- **边界**：只新增数组 Option SegmentedDisabledItems([]bool)，仍是 []string items + 并行的 bool 数组；无 disabled 函数/原因字符串、label/icon/对象 option 或混合 items、同名重载。与全局 OR 仅实现，未单独测全局 true + 混合数组/后传覆盖/空切片；切片不复制，原地改数组或重建未测。禁用项 Weak 色、Disabled(true)/DimDisabled(false)、无 handler，不提供禁用原因/tooltip/aria-describedby/自定义禁用样式；未测对比度、hover/pressed/focus/动画中间帧、按键 repeat/其它键、空 items/单可用项/全禁用 Access 键盘动画（全禁只比对整图）。selected 指向禁用项或运行中把已选项禁用时的 thumb/文字/ARIA 未测、不做强制改选。未测程序化 Focus 禁用项/Tab 顺序/读屏、动态 disabledItems/多实例、窄宽溢出/block、真实窗口触摸鼠标键盘、全局快捷键/Overlay/Form、RTL/RM/DPR、Dark/Compact/HighContrast/自定义主题、其它上游 props 和 rc DOM 细节。测试仅 Light390×140 两个 Tester 与两对整图，无新截图/golden；旧 backlog 保留，整体 goal active，审计§257。

### Round 248：ant-mobile TextArea 补齐 onEnterPress（新 Option TextAreaOnEnterPress(func())；本地无事件对象/preventDefault；字段聚焦时每次按 Enter（含 Shift/Ctrl）先调回调再让 MyGo 默认换行/编辑继续；返回 false 不拦键；nil 不挂 OnKey）（2026-12-28，goal round 248）

- **对照/发现**：antd-mobile 5.43.0 text-area.d.ts:17 有 onEnterPress?(e:KeyboardEvent<HTMLTextAreaElement>)；text-area.js:34-36 把 props.onEnterPress 传 useInputHandleKeyDown，:132 挂 onKeyDown: handleKeydown；input/useInputHandleKeyDown.js:5-9 当 onEnterPress 存在且 e.code==='Enter'||keyCode===13 调用 onEnterPress(e) 再 onKeyDown（不过滤修饰键，自身不 preventDefault）。本地 TextArea 此前无 Enter 回调；Input 已有 InputOnSubmit 映射 MyGo OnSubmit；旧§231 onEnterPress 边界仅指 Input，Round233边界未列 TextArea onEnterPress。
- **实现**：`ant-mobile/input.go:252-264` textAreaConfig 增 onEnter func()(:259)；`:285-292` 新 TextAreaOnEnterPress(fn func()) TextAreaOption，nil 不挂 handler。`:367-374` 仅 cfg.onEnter 非nil时 field.OnKey(func(k ui.KeyEvent) bool { if k.Key==ui.KeyEnter { cfg.onEnter() }; return false })；Element.OnKey 在自身按键处理前运行，观察所有 Enter（不分 Shift/Ctrl），返回 false 交回 MyGo TextArea 默认换行/编辑；回调先于换行插入，不消费/不阻止默认/不改信号/OnChange/光标/行数/字数/焦点/禁用或其它Option；未设置时不额外挂OnKey。示例 samples/mobile/demos_official.go:397 原TextArea调用行尾追加 TextAreaOnEnterPress(nil)，无新增行/画面变化。
- **验证**：`ant-mobile/uiux_textarea_enterpress_test.go:12 TestUIUXMobileTextAreaOnEnterPress` Light300×180 Column内 TextArea(placeholder描述、OnChange/OnEnterPress计数、during记录q)+Button外部区域。初始 enters0/changes0/不聚焦/q""；Focus描述 Type ab→q ab/enters0/changes>0；Enter→enters1 during["ab"]（回调早于换行）q"ab\n"；Type c→q"ab\nc"；Shift+Enter→enters2 during[1]"ab\nc" q"ab\nc\n"；Ctrl+Enter→enters3 during[2]"ab\nc\n"（Enter观察均触发不消费默认）。Click外部区域失焦后按Enter→enters/q不变。TextAreaOnEnterPress(nil) vs未传整图 bytes.Equal；独立nil Tester Focus描述+Enter→q"\n"无panic。新测单独PASS0.11s（包2.009s）；TextArea/Input回归0.01s（包0.983s）；samples/mobile7.480s、完整ant-mobile46.811s PASS；gofmt/diff-check/vet/internal check/lint0；apidiff123行仅Compatible新增TextAreaOnEnterPress（另含前轮未入基线项）无Incompatible；docsite13.599s PASS；golden1556/16、无r248探针。第一次最终全仓全绿（ant33.676s、ant-mobile62.068s、samples100.505s、samples/mobile5.646s、docs/tutorial234.878s、habit-mobile62.247s、gallery12.755s、gallery-mobile3.091s、tools/docsite60.705s等），第二次首次全仓因 docs/tutorial TestCodeBlocksCompile 环境级挂起超时（.audit/r248-final-all-tests-2.log；其它包ok、无断言失败）；顺序单跑 docs/tutorial PASS136.800s 后再次完整重跑全绿（ant49.534s、ant-mobile92.941s、samples116.205s、samples/mobile3.750s、docs/tutorial163.176s、habit-mobile58.348s、gallery11.897s、gallery-mobile16.436s、tools/docsite87.878s等）。
- **边界**：只新增TextAreaOnEnterPress(func())一个Option；无事件对象/按键码/修饰键参数、无preventDefault/stopPropagation（不能取消默认换行或其它提交）；只适用TextArea不改Input/InputOnSubmit/SearchBar；不暴露onKeyDown/onKeyUp、onCompositionStart/End、TextAreaRef等。用既有Element.OnKey观察不改默认编辑；回调内改信号/禁用与后续默认编辑交互未测。未覆盖按键repeat长按、IME组合态Enter、Alt/Super等修饰、Ctrl+Enter后实际值断言、onEnter与OnChange/OnSubmit同设、Disabled/ReadOnly组合(只读可否聚焦Enter未测)、AutoFocus+Enter、Form/Dialog/Overlay/窗口级键盘、读屏焦点环动画、动态Option/重建；未测Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/真实窗口触摸键盘/窄宽多行滚动与ShowCount/MaxLength组合；测试仅Light300×180初始空值 ab→Enter→c→Shift+Enter→Ctrl+Enter→外部点→再Enter/nil整图换行。无截图/golden；旧backlog保留，整体goal active，审计§256。

### Round 247：ant-mobile Dialog 补齐 image（新 Option DialogImage(func() ui.Element) builder 映射；有效元素置于 header/title 前、强制 Width Fill/底12，此时 body 顶 padding 0，否则保持20；零值/无效回落未传；不新增 actions）（2026-12-28，goal round 247）

- **对照/发现**：antd-mobile 5.43.0 dialog.d.ts:6 有 image?:string；dialog.js:17-22 在header/title前渲染 image-container包裹 Image src width100% alt；:60 有image时body加with-image。dialog.css:22-23 body:not(.with-image) padding-top20；:25-28 image-container margin-bottom12/max-height40vh（后段overflow-y auto）。本地Round246 §254只加DialogHeader，旧边界明确image未支持。
- **实现**：`ant-mobile/dialog.go:22-35` dialogConfig增image func() ui.Element(:24)；`:43-52` 新DialogImage(build func() ui.Element) DialogOption。采用builder：Dialog内容位于Popup的For生命周期边界内，实测跨边界ReparentTo无法移入外部ui.Element，builder在body子构建期直接生成无需迁移；nil/返回零值无效元素回落未传。`:137-139` Popup内容闭包hasImage:=false、body先只AlignSelf Stretch不再无条件PaddingTop；`:151-162` body.Children开头（header/title前）if cfg.image!=nil调用builder，img.Valid()则hasImage=true并img.Style(Width Fill,AlignSelf Stretch,MarginBottom dip12,Shrink0)；`:224-226` Children完成后if !hasImage body.Style(PaddingTop dip20)。有效image→顶 padding0/贴顶+底12；nil/零值→不渲染保旧padding20。未改header/title/content/footer/焦点/Esc/回调/无障碍名。示例 samples/mobile/demos.go:244 原行尾追加 DialogImage(func() ui.Element { return ui.Element{} })，无新增行/画面变化。
- **验证**：`ant-mobile/uiux_dialog_image_test.go:11 TestUIUXMobileDialogImage` Light390×500 open=true Dialog title弹窗标题/Content正文说明/Header头部提示/OkText继续/CancelText返回/OnConfirm计数。默认 vs builder返回零值整图字节相等；有效builder返回Box Width64 Height60 Background#ff0000 RoleImage Label头部图：整图不同，RoleImage头部图与RoleDialog弹窗标题均可找到；image.Bounds Y≈body.Y(±0.1,with-image padding0贴顶)、W≈body.W(±0.1,强制Fill覆盖64)、H≈60；Find头部提示/正文说明存在；header.Y-(img.Y+img.H)≈12(±1.0)；header.Y<content.Y；图片中心像素(255,0,0)；Click继续→open=false/confirmed1。新测PASS0.06s（包1.279s），Dialog/Modal回归0.02s（包0.602s）；samples/mobile1.961s、完整ant-mobile18.052s PASS；gofmt/diff-check/vet/internal check/lint0；apidiff122行仅Compatible新增DialogImage（另含前轮未入基线项）无Incompatible；docsite11.304s PASS；golden1556/16、无r247探针。第一次最终全仓全绿（ant44.456s、ant-mobile97.892s、samples115.217s、samples/mobile6.942s、docs/tutorial147.994s、habit-mobile40.537s、gallery11.900s、gallery-mobile3.709s、tools/docsite67.952s等），第二次最终全仓全绿（ant42.213s、ant-mobile76.106s、samples78.630s、samples/mobile7.153s、docs/tutorial191.731s、habit-mobile36.333s、gallery22.714s、gallery-mobile3.048s、tools/docsite36.248s等）。
- **边界**：只新增一个builder Option，无image string URL重载或ReactNode；已挂载ui.Element不可跨For边界Reparent（非EmptyImage element直传签名）。builder在body子构建期调用非调用方组装期；库只强制Width Fill/AlignSelf Stretch/底12/Shrink0，不自动设高度/填充/role/alt/读屏名（由builder返回元素配置）；未实现max-height40vh/overflow-y auto滚动；不内置网络图片占位/加载/回退（可在builder用antmobile.Image自配但未测URL异步）。无Dialog actions/onAction/closeOnAction/header ReactNode等。未测builder多次/重建/动态有效无效切换/无效部分节点/nil builder显式传/空title或header+image/无content仅image/DialogAlert或DialogConfirm或命令式宿主带image/DialogBody+image/多个image/超40vh长图滚动/窄屏溢出/真实antmobile.Image URL或inline SVG占位淡入/alt读屏/点图/Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/真实窗口键盘触摸/动画帧/多Dialog嵌套；测试仅Light390×500 open=true title弹窗标题/content正文说明/header头部提示、一个64×60红块RoleImage Label头部图、一次确认。无截图/golden；旧backlog(含Dialog actions)保留，整体goal active，审计§255+旧§254指针。

### Round 246：ant-mobile Dialog 补齐 header（新 Option DialogHeader(string)；非空时在标题上方渲染居中主题文本头部，14px/左右12/下8，空串不渲染；不改 title/content/按钮/无障碍名/回调，image 仍未支持）（2026-12-28，goal round 246）

- **对照/发现**：antd-mobile 5.43.0 dialog.d.ts:6-9 有 image?:string、header?:ReactNode、title/content；dialog.js:23-25 `!!props.header` 时在 title 前渲染 `.adm-dialog-header` 包 AutoCenter(props.header)；dialog.css:8-15 body font-size var(--adm-font-size-6)=14，:22-23 非 image 形态 padding-top20，:29-32 header margin-bottom8/padding0 12。本地 Dialog 此前只有 title/content/body/footer，无 header 配置；旧审计未见 header 边界。
- **实现**：`ant-mobile/dialog.go:20-34` dialogConfig 增 header string(:23)；`:36-40` 新 DialogHeader(text string) DialogOption，本地只收 string、空串默认无节点。`:141-151` body.Children 开头、title 前：cfg.header != "" 时 ui.Text(cfg.header) 用主题 Text 色/tok.FontSize(6)默认14px/Padding(0,dip12)/MarginBottom(dip8)/AlignSelf Stretch/TextAlign Center，对齐 dialog.css 与 AutoCenter。未改 body PaddingTop20（仍无 image 形态）、title/content/body/footer/焦点/Esc/回调/无障碍名（RoleDialog 仍 title）。示例 samples/mobile/demos.go:244 原 DialogContent 行尾加 DialogHeader("")，无新增行。
- **验证**：`ant-mobile/uiux_dialog_header_test.go:10 TestUIUXMobileDialogHeader` Apply(Light)390×500 open=true Dialog(open,"弹窗标题",Content"正文说明",OkText继续,CancelText返回,OnConfirm/OnCancel计数)，helper 用可选*string header（nil完全不传，避免空串=默认循环）。默认 vs 显式 DialogHeader("") 整图字节相等；非空「头部提示」与「正文说明」可Find、header.Y<content.Y、整图不同；RoleDialog「弹窗标题」仍可找到且名不是「头部提示」；加header后Click继续→open=false/confirmed1/canceled0；另一Tester DialogHeader("另一头部") Click返回→open=false/confirmed0/canceled1。新测单独PASS0.04s（包1.162s），Dialog/Modal回归0.02s（包0.472s）；samples/mobile1.843s、完整ant-mobile31.850s PASS；gofmt/diff-check/vet/internal check/lint0；apidiff121行仅Compatible新增DialogHeader（另含前轮未入基线项）无Incompatible；docsite8.877s PASS；golden1556/16、无r246探针。第一次最终全仓全绿（ant28.802s、ant-mobile58.152s、samples62.263s、samples/mobile7.005s、docs/tutorial72.405s、habit-mobile43.285s、gallery14.150s、gallery-mobile7.338s、tools/docsite46.716s等），第二次最终全仓全绿（ant24.664s、ant-mobile52.333s、samples61.348s、samples/mobile14.654s、docs/tutorial84.101s、habit-mobile29.132s、gallery9.417s、gallery-mobile3.901s、tools/docsite38.097s等）。
- **边界**：只新增DialogHeader(text string)一个Option，无DialogImage/image/header ReactNode/Rich text；image仍未支持（body始终PaddingTop20）；未新增actions/onAction/closeOnAction/header Style/ClassName/aria等。header只文本显示，不参与RoleDialog名（仍title）、不改Description/正文/Locale/按钮/焦点/关闭。空串忽略（仅测空串）；未测纯空白/多行/超长换行、空title+header、无content/title/仅header、DialogAlert/DialogConfirm带header、DialogBody+header、特殊Unicode/emoji、动态Option/重建/多Dialog嵌套、Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/真实窗口读屏触摸键盘/动画帧；测试仅Light390×500 title弹窗标题/content正文说明/header头部提示或另一头部/OkText继续/CancelText返回/一次确认一次取消。无截图/golden；旧backlog（含Dialog image/actions）保留，整体goal active，审计§254。

### Round 245：ant-mobile Footer 补齐 content 与 chips/onChipClick（新 Option FooterContent(string)、FooterChip{Text,Link}、FooterChips([]FooterChip)、FooterOnChipClick(func(index int))；说明行浅色居中，胶囊12px FillContent/Weak 与 link Wathet/Primary，仅 Link 可点并按索引回调；空值不改旧默认）（2026-12-28，goal round 245）

- **对照/发现**：antd-mobile 5.43.0 footer.d.ts:7-10 ChipItem{text,type?:'plain'|'link'}，:14-16 content?:ReactNode/chips?:ChipItem[]/onChipClick?(item,index)；footer.js:10-11 默认content''/chips[]，:23-27 clickChipItem 仅chips.length且type==='link'调可选onChipClick(item,index)，:49-58 links后渲染content div与chips行；footer.css:23-27 content flex align center/margin8px0/color light，:29-49 chips行白底居中不换行margin8px0，chip右距20/font12/FillContent/Weak/padding4px12/radius100，link为Wathet/Primary末项无右距。本地Footer此前仅Links/OnLink/Label（aria名，不画Divider），无content/chips/onChipClick；旧审计边界未涉及。
- **实现**：`ant-mobile/misc.go:621-628` footerConfig增content/chips/onChip；`:630-638` 新FooterChip{Text string;Link bool}；`:649-652` 新FooterContent(text string)；`:654-660` 新FooterChips(items []FooterChip)；`:662-667` 新FooterOnChipClick(fn func(index int))（只index，无item/事件）。`:731-743` links之后content非空才渲染居中Row(Margin8px0)内Text，色tok.Light/字号font13=FontSizeMain，空串无节点；`:744-791` chips len>0才渲染同margin居中Row，font12=tok.FontSize(4)=12；Link用ButtonBase，其余ui.Box；普通bg FillContent/fg Weak、link bg Wathet/fg Primary；统一Shrink0/Padding(dip4,dip12)/Radius100/Align+Justify Center，除末项MarginEnd(dip20)；Text fg/font12/SingleLine；仅Link挂OnClick调cfg.onChip(idx)。行顺序 links→content→chips；不改旧Links/OnLink/Label或其它控件。示例 samples/mobile/demos_more.go:722 原行尾追加 FooterContent("")+FooterChips([]antmobile.FooterChip{})+FooterOnChipClick(nil)（空默认、无新增行）。
- **验证**：`ant-mobile/uiux_footer_content_chips_test.go:11 TestUIUXMobileFooterContent` 与 :48 `TestUIUXMobileFooterChips`（mathNear :139），Light390×180。Content：默认Links{"官网"} vs 追加FooterContent("") 整图字节相等；非空「版权所有 © 2026」两文案可Find、content.Y>link.Y+link.H/2且在链接下、整图不同。Chips：Links{"官网"}+Content"版权说明"+Chips{{"帮助"普通},{"反馈",Link:true}}+OnChipClick记录+OnLink计数：四文案可Find、纵向links<content<chips、两chip同Y、link.X-plain.X≈plain.W+12+20+12(±0.01)；文字左侧6px垂直中心采样普通chip(245,245,245)=FillContent、link(231,241,255)=Wathet；普通不暴露RoleButton、link暴露；Click帮助后fired/linkClicks=0；Click反馈→fired=[1]/linkClicks0；Click官网→linkClicks1/fired仍[1]；FooterChips(nil)+若触发则t.Fatal的OnChipClick与仅Links整图相等未触发。两新测PASS0.04s/0.01s（包1.371s）；Footer组合回归0.01s/0.00s（包0.388s）；samples/mobile1.687s、完整ant-mobile32.722s PASS；gofmt/diff-check/vet/internal check/lint0；apidiff120行仅Compatible新增FooterChip/FooterChips/FooterContent/FooterOnChipClick（另含前轮未入基线项）无Incompatible；docsite14.506s PASS；golden1556/16、无r245探针。第一次最终全仓全绿（ant27.963s、ant-mobile55.524s、samples58.629s、samples/mobile4.844s、docs/tutorial64.571s、habit-mobile17.339s、gallery6.121s、gallery-mobile3.319s、tools/docsite24.081s等），第二次最终全仓全绿（ant28.393s、ant-mobile55.643s、samples59.421s、samples/mobile6.601s、docs/tutorial54.696s、habit-mobile22.648s、gallery9.302s、gallery-mobile1.567s、tools/docsite27.476s等）。
- **边界**：只新增上述4导出，不改FooterLabel(仍aria名不画Divider)/FooterLinks(仍[]string无href/LinkItem)/FooterOnLink(仅index)。文本只string无ReactNode，Chip Link bool映射plain|link、不支持其它type/逐项样式disabled；onChipClick只传index无item/事件，仅Link挂handler，普通Box Tester.Click可派发但无回调；Link用ButtonBase但只测指针Click未测键盘Enter/Space/焦点环。样式用tok.Light/FillContent/Weak/Wathet/Primary/FontSize(4)=12，content字号沿用本地links FontSizeMain13（未独立对照浏览器行高）；无CSS变量覆盖。未测空/空白content(仅空串正常文本)、长文本换行/窄屏溢出、chips超宽/重复/空Text、Link但nil回调、OnChip与OnLink同时其它顺序、动态Option/重建/多个Footer/Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/真实窗口读屏触摸键盘/动画帧；测试仅Light390×180 FooterLinks{"官网"}、content两文本、普通/链接两枚chip、固定像素/顺序/回调隔离。无截图/golden；旧backlog保留，整体goal active，审计§253。

### Round 244：ant-mobile Stepper 补齐 onFocus/onBlur（新 Option StepperOnFocus/StepperOnBlur(func())；本地无事件对象；内部先更新聚焦状态/显示再回调，仅真实焦点变化触发，nil 无行为；不改值/范围/步长/digits/formatter/parser/OnChange）（2026-12-28，goal round 244）

- **对照/发现**：antd-mobile 5.43.0 stepper.d.ts:16 BaseStepperProps 用 Pick<InputProps,'onFocus'|'onBlur'> 继承两回调（带 FocusEvent，默认未设置）；stepper.js:181-199 Input 的 onFocus 先 triggerFocus(true)（:117-123 原始值）再 props.onFocus(e)（:184-188），onBlur 先 triggerFocus(false) 再 props.onBlur(e)（:194-198）。本地 Stepper 的 field.OnFocus 仅内部聚焦/显示逻辑，无公开回调；旧§230/§250/§251边界记录未新增。
- **实现**：`ant-mobile/numeric.go:494-508` config 增 onFocus/onBlur func()（:502-503）；`:542-552` 新 StepperOnFocus(fn func())（:546）与 StepperOnBlur(fn func())（:552），nil 无行为、不改其它 Option。`:768-786` 既有 field.OnFocus：进入先 focused=true，digits>=0或formatter非nil时切 formatStepper 原值（既有），随后 :775-777 调 cfg.onFocus；离开先 focused=false、text.Set(display(value.Peek())) 回写 formatter/digits/默认格式，随后 :782-784 调 cfg.onBlur。未挂额外 handler；初建/Set/OnChange不触发；不改数值、精度/格式化/解析、范围/步长、只读、视觉或 OnChange。示例 samples/mobile/demos_official.go:537 原行尾加 StepperOnFocus(nil)+StepperOnBlur(nil)，无新增行。
- **验证**：`ant-mobile/uiux_stepper_focus_callbacks_test.go:11 TestUIUXMobileStepperFocusCallbacks` Light320×120 初值1.2 Range0..10 Step0.01 AriaLabel数量 formatter%.2f 计次并记录进出回调时次数 + OnFocus/OnBlur/OnChange计数。初建后 Frame×2：文本1.20、formatter已调用、foci0/blurs0/v1.2/changes0；Focus：foci1/blurs0/Focused true/原值1.2、formatter次数不变且focusAtFormats==该次数、值/changes不变；已聚焦时重复 Focus→foci仍1/blurs0/Focused true/文本仍1.2（引擎过滤）；ClickAt(300,100)失焦：blurs1/foci1/失焦/文本1.20、formatter增加且blurAtFormats==增加后次数、值/changes不变；再点外部不增计数。再Focus：foci2/blurs1/文本1.2；Ctrl+A Type2.5→值2.5/changes1/foci2/blurs1/聚焦文本2.5；失焦→blurs2/文本2.50/值2.5/changes1。非聚焦 v.Set3.0→文本3.00、foci2/blurs2/changes1不变。nil回调Tester仍可Focus/点击外部失焦、无panic。新测单独PASS0.01s（包1.295s），组合回归包0.535s；samples/mobile2.098s、完整ant-mobile38.618s PASS；gofmt/diff-check/vet/internal check/lint0；apidiff116行仅Compatible新增StepperOnFocus/StepperOnBlur（另含前轮未入基线项）无Incompatible；docsite11.962s PASS；golden1556/16、无r244探针。第一次最终全仓全绿（ant30.864s、ant-mobile57.151s、samples61.477s、samples/mobile6.419s、docs/tutorial55.249s、habit-mobile17.702s、gallery9.810s、gallery-mobile4.978s、tools/docsite26.456s等），第二次最终全仓全绿（ant24.431s、ant-mobile57.168s、samples61.503s、samples/mobile4.782s、docs/tutorial59.264s、habit-mobile26.047s、gallery8.712s、gallery-mobile1.923s、tools/docsite28.214s等）。
- **边界**：只新增两个无参回调Option，无事件对象/FocusEvent/坐标/源元素；无AutoFocus/onEnterPress等。回调按既有 field.OnFocus 真实焦点进入/离开触发：进入先原始显示再OnFocus、失焦先格式化再OnBlur；重复Focus同字段未重复回调（引擎按真实切换驱动，无额外去重代码）；初建不自动聚焦、程序Set不触发；不改值/范围/步长/digits/formatter/parser/只读/禁用/OnChange/视觉。未测点击输入框聚焦(用Tester.Focus)/Tab键盘聚焦/两个Stepper直接切换/点加减或键盘步进造成焦点变化的回调/Disabled+ReadOnly/digits-only+回调/parser+回调/回调内改信号/回调内再次Focus/重入抛错/nil与默认整图相等(仅nil可聚焦失焦)/动态Option重建。未测Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/真实窗口读屏触摸键盘/窄宽/动画帧；测试仅Light320×120初值1.2 formatter%.2f+计数 一次Focus/两次外部点/再Focus+Ctrl+A Type2.5/Set3/nil Tester。无截图/golden；旧backlog保留，整体goal active，审计§252+旧§230/§250/§251指针。

### Round 243：ant-mobile Stepper 补齐 formatter/parser（新 Option StepperFormatter(func(float64) string)/StepperParser(func(string) float64)；formatter 优先 digits 显示并控制非聚焦/失焦/步进格式，parser 替代默认输入解析，仍走范围/步长/digits/OnChange；nil 恢复默认）（2026-12-28，goal round 243）

- **对照/发现**：antd-mobile 5.43.0 stepper.d.ts:23-24 有 parser?: (text)=>ValueType、formatter?: (value?)=>string；stepper.js:57-64 parseValue 有 parser 时用 String(parser(text)) 否则 getMiniDecimal，:65-68 formatValue 有 formatter 时用 formatter(value) 否则 fixedValue；结果仍走 setValueWithCheck（:94-97 范围/钳制/digits 取整）；:117-135 聚焦显示原始 String(mergedValue)、非聚焦用 formatValue。本地 Round242 §250 只有 digits，全仓此前无 StepperFormatter/StepperParser 符号；旧 §230/§250 边界记录未新增。
- **实现**：`ant-mobile/numeric.go:494-506` config 增 formatter func(float64) string(:500)/parser func(string) float64(:501)；`:523-538` 新 StepperFormatter(fn func(value float64) string) 与 StepperParser(fn func(text string) float64)，nil 恢复默认。`:578-586` display：formatter 非nil优先(高于digits)，否则 digits>=0 固定小数，否则 formatStepper；初始/Watch/按钮/键盘/失焦均走 display；digit取整仍在 normalize(:588-621)。`:754-765` OnFocus：digits>=0||formatter!=nil 时聚焦显示 formatStepper 原值，失焦回 display；否则旧行为。`:766-785` OnChange：TrimSpace 后空串返回；parser 非nil用 cfg.parser(raw) 替代 strconv.ParseFloat，随后统一拒 NaN/Inf 再 commit(f)（既有范围/step/digits/同值短路/OnChange 保留）。示例 samples/mobile/demos_official.go:537 原行尾加 StepperFormatter(nil)+StepperParser(nil)，无新增行。
- **验证**：`ant-mobile/uiux_stepper_formatter_parser_test.go:14 TestUIUXMobileStepperFormatterParser` Light320×120 Range0..10 Step0.01 AriaLabel数量 OnChange。默认 vs 显式 nil 初值1.2整图字节一致、文本1.2；formatter ￥%.2f 初值→￥1.20，Focus→原始1.2，失焦回￥1.20值1.2/changes0，Click增加→1.21/￥1.21/changes1；digits2+formatter %.1f 初值1.2→「1.2」而非「1.20」；Focus1.2；Ctrl+A Type3.456→值3.46/changes1/聚焦保留3.456；失焦formatter显示3.5/changes仍1（formatter显示优先、digits仍取整）。digits2+parser(剥前缀v=，失败NaN)：初值1.20；Focus1.2；Type v=7.346→7.35/changes1/聚焦保留v=7.346；失焦7.35；再次Focus Type bad→NaN不提交/值7.35/changes1/聚焦保留bad；失焦回7.35。新测单独 PASS0.05s（包1.369s），组合回归0.02s（包0.526s）；samples/mobile2.362s、完整ant-mobile43.528s PASS；gofmt/diff-check/vet/internal check/lint0全过；apidiff114行仅Compatible新增 StepperFormatter/StepperParser（另含前轮未入基线项）、无Incompatible；docsite10.447s PASS；golden1556/16、无r243探针。第一次最终全仓全绿（ant31.683s、ant-mobile64.007s、samples63.298s、samples/mobile3.662s、docs/tutorial69.704s、habit-mobile22.400s、gallery4.133s、gallery-mobile9.665s、tools/docsite25.710s等），第二次最终全仓全绿（ant29.332s、ant-mobile58.507s、samples62.031s、samples/mobile3.731s、docs/tutorial60.779s、habit-mobile9.701s、gallery8.175s、gallery-mobile1.376s、tools/docsite26.793s等）。
- **边界**：只新增两函数Option，无allowEmpty/stringMode/onFocus/onBlur/长按/ref。formatter只收float64（无上游可选undefined参数），可返回空串显示空，无错误分发/模板；仅改非聚焦显示（聚焦统一用本地formatStepper原值，与上游JS String/locale可能不逐字同），不改值/解析/步长/范围/OnChange/键盘步进；聚焦中按钮/键盘步进仍主动display写回格式化文本。parser只对TrimSpace后非空文本调用（收到trim后文本非原始输入），只返回float64，无效用NaN/Inf表达，无stringMode/自定义值类型；nil回落默认ParseFloat。有效结果仍走非有限校验/范围/step/digits/同值短路/OnChange。未测formatter+parser同时设置、空串后再次编辑、parser返回±Inf/极大值/小数逗号/千分位、半值平局、Disabled/InputReadOnly组合、聚焦程序Set、键盘HomeEnd、粘贴IME、连续点击、动态Option/重建、Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/真实窗口读屏触摸/窄宽/动画帧；测试仅Light320×120 Range0..10 Step0.01 初值1.2 digits2与上述formatter/parser文本。无截图/golden；旧backlog保留，整体goal active，审计§251+旧§230/§250指针。

### Round 242：ant-mobile Stepper 补齐 digits（新 Option StepperDigits(int)，默认 -1 未设置；n>=0 固定小数显示、聚焦原始值、失焦/步进格式化、提交与步进按 n 位取整且范围优先；不改几何/步进/只读/禁用）（2026-12-28，goal round 242）

- **对照/发现**：antd-mobile 5.43.0 stepper.d.ts:20-35 有 digits?: number（并列 formatter/parser/allowEmpty/stringMode 等）；stepper.js:53 用 toFixed(...,digits) 定义 fixedValue，:59-68 默认展示 formatValue，:94-97 setValueWithCheck 把已钳制值再按 fixedValue 取整写回，:117-135 聚焦显示原始 String(mergedValue)、非聚焦随 digits 更新格式。本地 Round222 §230 只加 StepperInputReadOnly，旧边界明确不新增 digits 等；formatStepper 目前整数省略小数位/超 int64 用指数/非整数最短小数，无固定小数位。
- **实现**：`ant-mobile/numeric.go:494-503` stepperConfig 增 digits int(:499)；`:514-519` 新 StepperDigits(n int)（n>=0 固定小数，n<0 等价未设置）；`:548` 默认 digits:-1 保持旧行为。`:809-825` formatStepperDigits(strconv.FormatFloat f,digits) 与 roundStepperDigits(同串 ParseFloat；失败保留)；`:559-565` display 闭包；`:586-596` normalize 在既有 clamp/step 归一后取整并再 min/max 钳制（范围优先）；`:618-621` 初始/Watch 用 display；`:696` 按钮后 display；`:732-742` OnFocus：digits>=0 聚焦用 formatStepper 原值、失焦 display 固定小数，未设时旧行为；`:765` 键盘步进后 display。不改输入解析/焦点/只读/步长范围/OnChange/视觉布局。示例 samples/mobile/demos_official.go:537 原行尾加 StepperDigits(-1)，无新增行。
- **验证**：`ant-mobile/uiux_stepper_digits_test.go:11 TestUIUXMobileStepperDigits`，Light320×120 Range0..10 Step0.01 AriaLabel数量+OnChange。默认 vs 显式 -1 初值1.2 整图字节一致、文本「1.2」；digits2 初值1.2→「1.20」信号仍1.2；Click 增加→1.21/「1.21」/changes1，减少→1.2/「1.20」/changes2；聚焦文本原始「1.2」，Ctrl+A Type「3.456」→信号3.46/changes3/聚焦文本保留「3.456」，ClickAt(300,100)失焦→文本「3.46」不改值；程序 Set2.346→显示「2.35」信号仍2.346/changes3。digits0 初值2.6→显示「3」信号仍2.6；聚焦「2.6」，输入2.7→信号3/changes1/聚焦文本「2.7」，失焦「3」/changes仍1。新测单独 PASS0.04s（包1.680s），组合回归0.01s（包0.460s）；samples/mobile 2.957s、完整 ant-mobile 31.058s PASS；gofmt/diff-check/vet/internal check/lint0；apidiff 112行仅Compatible新增 StepperDigits（另含前轮未入基线项）无Incompatible；docsite10.304s PASS；golden1556/16、无r242探针。第一次最终全仓全绿（ant29.445s、ant-mobile65.793s、samples77.500s、samples/mobile9.341s、docs/tutorial75.368s、habit-mobile21.814s、gallery18.914s、gallery-mobile5.633s、tools/docsite25.679s等），第二次最终全仓全绿（ant37.864s、ant-mobile74.550s、samples80.610s、samples/mobile8.098s、docs/tutorial76.945s、habit-mobile30.266s、gallery11.734s、gallery-mobile3.804s、tools/docsite43.830s等）。
- **边界**：只新增一个 Option，无 formatter/parser/allowEmpty/stringMode/onFocus/onBlur/长按/ref。n<0（含-1）仅未设置哨兵、无负小数位语义；固定格式用 Go strconv 十进制格式化/回读取整，未测半值平局/浮点极端/超大digits/负小数/千分位locale。取整在本地既有step归一后并再min/max钳制（可能比n位更精以确保不越界），不改本地step逻辑，与上游mini-decimal不逐位等同。初始/程序Set只改非聚焦显示不反写信号；聚焦仅获得焦点时显示原始值，聚焦中按钮/键盘步进主动写回格式化文本（键盘步进为本地扩展）。未测OnChange同值/Disabled+ReadOnly组合/上下HomeEnd取整/聚焦程序Set/粘贴IME/连续点击/动态Option/重建、Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/真实窗口读屏触摸/窄宽/动画帧；测试仅Light320×120 Range0..10 Step0.01 初值1.2/2.6 digits-1/2/0 一次Type失焦按钮程序Set。无截图/golden；旧backlog保留，整体 goal active，审计§250+旧§230指针。

### Round 241：ant-mobile Swiper 补齐 indicatorProps.color（新 Option SwiperIndicatorColor(s.Color)/SwiperIndicatorWhite(bool) 透传内部 PageIndicator；默认主色/不白；Color 非零优先 White；不改几何/翻页/自动播放）（2026-12-28，goal round 241）

- **对照/发现**：antd-mobile 5.43.0 swiper.d.ts 有 indicatorProps?: Pick<PageIndicatorProps,'color'|'style'|'className'>；swiper.js:329-340 在 indicator!==false 时渲染 PageIndicator 并先展开 props.indicatorProps 再给 total/current/direction；page-indicator.d.ts:6-7 color 类型 'primary'|'white'。本地 Round238 §246 已给 PageIndicator 增 PageIndicatorColor(s.Color)/PageIndicatorWhite(bool)，但 Swiper 仍调用 PageIndicator(page,count) 固定默认主色；旧 §246 边界明确“未改 Swiper 的 indicator 传入（仍无选项默认横/primary）”。
- **实现**：`ant-mobile/swipe.go:131-138` swiperConfig 增 indicatorColor s.Color(:136)/indicatorWhite bool(:137)；`:158-164` 新 SwiperIndicatorColor(c s.Color)：零色回落默认、非零色覆盖 White 预设、同时作用激活点与同色α0.5非激活点；`:166-172` 新 SwiperIndicatorWhite(b bool)：true 激活点 TextLightSolid、非激活点同色α0.5；`:227` 指示器传 PageIndicatorColor(cfg.indicatorColor)+PageIndicatorWhite(cfg.indicatorWhite)。颜色/白均走现有 PageIndicator 判定，Color 非零优先 White（不依赖 Option 顺序）。示例 `samples/mobile/demos_extra.go:659` 原行尾追加两 Option 默认值，无新增行。
- **验证**：`ant-mobile/uiux_swiper_indicator_color_test.go:13 TestUIUXMobileSwiperIndicatorColorOptions`，Light390×120、HeightDIP120+Loop、3 页各铺 #204060。默认 vs 零色+White(false) 整图字节一致、RoleStatus「第 1 / 3 页」Bounds25×3、默认激活点非白非红；White：首激活点纯白、非激活点亮于深底且非纯白，page.Set(1)+Frame 后名「第 2 / 3 页」、第二点 x+17 纯白且原点不再纯白；红 #ff0000：激活点(255,0,0)、非激活点红分量最大、Bounds25×3；White(true)+红：激活点红（Color 优先）。新测单独 PASS 0.08s（包1.871s），组合回归0.02s（包0.779s）；samples/mobile 2.548s、完整 ant-mobile 37.624s PASS；gofmt、diff-check、vet、internal check、golangci-lint 0 issues；apidiff 111 行仅 Compatible（新增 SwiperIndicatorColor/SwiperIndicatorWhite，另含前轮未入基线项）无 Incompatible；docsite 9.570s PASS；golden1556/16、无 r241 探针。第一次最终全仓全绿（ant23.164s、ant-mobile39.520s、samples47.615s、samples/mobile3.693s、docs/tutorial56.810s、habit-mobile16.914s、gallery12.069s、gallery-mobile4.713s、tools/docsite21.583s等），第二次最终全仓全绿（ant24.707s、ant-mobile42.442s、samples48.375s、samples/mobile5.680s、docs/tutorial59.520s、habit-mobile17.438s、gallery10.016s、gallery-mobile3.322s、tools/docsite24.291s等）。
- **边界**：只新增两 Option 无事件对象；SwiperIndicatorColor 接受任意 s.Color 是本地映射（上游 color 类型仅 primary|white），White 为预设。未支持自定义 indicator 函数/render props、indicatorProps.style/className、--dot-color 等 CSS 变量、圆点 DIP/方向，未加 Swiper direction/allowTouchMove/autoplay reverse/slideSize/trackOffset/stuckAtBoundary/rubberband/total/ref；不改 PageIndicator 自身/翻页/自动播放/Loop/OnChange/读屏/位置。颜色仅在 SwiperIndicator(true)且 count>1 可见；White 浅底可能不可见未改背景。未测 Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/count0/1/2/大量/动态页数/重建、动画中间帧、indicator=false 与色组合、透明/alpha/更多颜色、真实触摸读屏窗口、Form/Dialog/Overlay、RM/缩放；测试仅 Light390×120深底3页页0/1颜色组合。无截图/golden；旧 backlog 保留，整体 goal active，审计 §249+旧 §246 指针。

### Round 240：ant-mobile SwipeAction 补齐 closeOnAction 与 onActionsReveal（新 Option SwipeActionCloseOnAction(bool，默认 true)/SwipeActionOnActionsReveal(func(left bool))；false 动作只 OnTap 保持展开不 OnClose；拖拽吸附左/右动作通知，取消/收拢不回调；无事件对象）（2026-12-28，goal round 240）

- **对照/发现**：antd-mobile 5.43.0 swipe-action.d.ts:21-22,25 有 closeOnAction/closeOnTouchOutside/onActionsReveal；swipe-action.js:10-16 默认 closeOnTouchOutside true/closeOnAction true；:161-168 动作点击先 if(closeOnAction)close()再 action.onClick/onAction；:79-88 拖拽结束 targetX!=0 时 onActionsReveal(targetX>0?'left':'right')，:49-61 open(side)/:123-128 ref.show 与 focus open 也调用。本地 SwipeAction 仅 Right/Left/OnClose/CloseOnTouchOutside：动作点击无条件 closeSwipe()，无 closeOnAction；拖拽吸附有 settled 但未 notify。本地 cfg.left= SwipeActionLeft（右滑露出），cfg.right=SwipeActionRight（左滑露出）；target>0=left。closeSwipe 共用动作/内容/行外均调 OnClose，新增 closeOnAction 只收窄动作点击。
- **实现**：`ant-mobile/swipe.go:276-283` swipeActionConfig 增 closeOnAction/onActionsReveal；`:307-312` 新 SwipeActionCloseOnAction(b bool)；`:314-321` 新 SwipeActionOnActionsReveal(fn func(left bool))（无事件对象；true=左侧动作/右滑，false=右侧动作/左滑）。`:329` 默认 {closeOnTouchOutside:true, closeOnAction:true}；`:295-299` 更新 OnClose 注释。`:409-417` PointerRelease 保留取消 early return，吸附后 target!=0 且回调非nil才 `onActionsReveal(target>0)`；未越阈值归0不调用。`:478-486` 动作 guard=`a.OnTap!=nil||(cfg.closeOnAction&&cfg.onClose!=nil)`，点击仅 closeOnAction 时 closeSwipe，随后照旧 a.OnTap；false 只 OnTap 不收起。未改按压/底色/图标/文本/动画/内容遮罩&行外收起/CloseOnTouchOutside。示例 samples/mobile/demos_extra.go:1202 尾部追加 CloseOnAction(true)+OnActionsReveal(nil)，无新增行。
- **验证/门禁/边界**：`uiux_swipeaction_reveal_closeonaction_test.go:12 TestUIUXMobileSwipeActionRevealAndCloseOnAction` Light390×120，60高Row+Right右动作/Left左动作+CloseOnAction(false)+OnClose+OnActionsReveal：取消手势 reveals0；左滑 reveals=[false]，Click右动作两次成功 taps2/closes0保持展开；点行外 closes1；右滑 reveals=[false,true]，Click左动作 taps3/closes1；再次左滑 reveals=[false,true,false]；contentClicks0。默认无CloseOnAction的Tester：取消reveals0；左滑reveals1；Click默认删 taps1/closes1，随后再Click报不可点（已收起）。新测0.03s（包2.214s），组合0.01s、相关回归0.721s；samples/mobile3.595s、完整ant-mobile76.060s PASS；gofmt/diff-check/vet/internal check/lint0过；apidiff109行仅Compatible新增SwipeActionCloseOnAction/SwipeActionOnActionsReveal无Incompatible；docs覆盖7.425s；golden1556/16不变、无r240探针。第一次最终全仓全绿（ant53.214s、ant-mobile84.223s、samples90.887s、samples/mobile3.339s、docs/tutorial124.575s、habit-mobile37.309s、gallery21.494s、gallery-mobile11.220s、tools/docsite57.511s等），第二次最终全仓全绿（ant32.959s、ant-mobile53.994s、samples66.896s、samples/mobile6.523s、docs/tutorial92.104s、habit-mobile26.400s、gallery10.832s、gallery-mobile6.141s、tools/docsite27.972s等）。只加两Option无事件对象/无onAction全局回调/无ref.show/ref.close API；OnActionsReveal仅bool方向无side枚举，仅拖拽松手最终吸附target!=0调用（不含ref.show/open/focus，同侧再吸附仍回调，取消/未越阈值/点内容/行外不回调）；CloseOnAction默认true保持先close再OnTap，false只OnTap不close/不OnClose/保持展开，后续内容/行外仍关；不改OnTap类型/action颜色图标禁用。a.OnTap==nil&&onClose!=nil&&closeOnAction=false无handler（未单测可访问/焦点差异）。未测Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/仅左仅右/无空actions/双动作超宽/多行/OnTap nil组合/小大宽高/滚动嵌套/慢拖速度抛掷/多指/触鼠混用/水平scroll冲突/PopOver Dialog/真实窗口焦点读屏/ReduceMotion DPI缩放/连续开关动画中间帧/重建多实例；测试仅Light390×120 60高Row双动作/取消左右滑/一次行外/默认关闭。无新截图/golden，旧backlog保留，goal active，审计§248。

### Round 239：ant-mobile Popup/ActionSheet 补齐 onMaskClick 与 ActionSheet closeOnMaskClick（新 Option PopupOnMaskClick(func())/ActionSheetOnMaskClick(func()) 与 ActionSheetCloseOnMaskClick(bool，默认 true)；无事件对象；false 仍触发 onMaskClick 不关闭；先 mask 后 OnClose；Popup 图标/隐藏遮罩不触发）（2026-12-28，goal round 239）

- **对照/发现**：antd-mobile 5.43.0 popup-base-props.d.ts:20-21 有 onMaskClick/closeOnMaskClick；popup-base-props.js:4 默认 closeOnMaskClick:false；popup.js:82-88 Mask 点击总是先 props.onMaskClick，再 if(closeOnMaskClick) props.onClose。本地 Popup 只有 PopupOnClose/内部 closeOnMaskFn，且仅 cfg.closeOnMask 时挂 mask.OnClick，无公开 onMaskClick，closeOnMask=false 也不能收通知。ActionSheet d.ts:20-22 有 onMaskClick/closeOnMaskClick；action-sheet.js:9-17 默认 closeOnMaskClick:true，:24-32 把 wrapper 给 Popup：先用户 onMaskClick，再仅按 ActionSheet 自己的 closeOnMaskClick 调 onClose；Popup 自身默认 false，所以 ActionSheet 自己控制且无论开关 onMaskClick 都触发。本地 ActionSheet 硬写 PopupCloseOnMaskClick(true)+PopupOnClose(cfg.onClose)，无这两项且不能禁用遮罩关闭保留回调。本地 ActionSheetOnClose 同时关信号+用户回调；动作/取消/Esc 共用 close，ActionSheetCloseOnAction 独立。
- **实现**：`ant-mobile/popup.go:33-44` popupConfig 增 onMaskClick（:39）；`:78-84` 新 PopupOnMaskClick(fn func()) PopupOption。`:201-217` 遮罩 OnClick 挂载条件改为 cfg.closeOnMask||cfg.onMaskClick!=nil；顺序：onMaskClick 非nil先调；!closeOnMask 即 return 只通知；否则保留 closeOnMaskFn→onClose→open.Set(false)。PopupShowMask(false) 无 mask 不回调；PopupCloseOnMaskClick/PopupOnClose/关闭图标/轻扫不变。`ant-mobile/actionsheet.go:37-45` config 增 onMaskClick/closeOnMaskClick；`:72-77` 新 ActionSheetCloseOnMaskClick(bool)；`:79-85` 新 ActionSheetOnMaskClick(func())；`:99` 默认 {safeArea:true,closeOnMaskClick:true}；`:130-139` popupOpts 用 PopupCloseOnMaskClick(cfg.closeOnMaskClick)+PopupOnClose(cfg.onClose)，仅 cfg.onMaskClick 非nil追加 PopupOnMaskClick(cfg.onMaskClick)。默认 true 遮罩先 ActionSheetOnMaskClick再 ActionSheetOnClose；false 只回调不关不 OnClose；false+nil 不关。示例 samples/mobile/demos.go:266 追加 ActionSheetOnMaskClick(nil)+ActionSheetCloseOnMaskClick(true)；:341 追加 PopupOnMaskClick(nil)，原行无新增行。
- **验证/门禁/边界**：`uiux_popup_actionsheet_mask_click_test.go:16 TestUIUXMobilePopupOnMaskClick` Light390×400 遮罩点击(20,20)：callback-only默认closeOnMask false→open true/trace mask；closeOnMask true→open false/trace mask,close；CenterPopup+ShowCloseIcon点loc().Close→open false/trace close；ShowMask(false)+close true+onMaskClick→open true/trace空。`:88 TestUIUXMobileActionSheetMaskClickOptions`：默认→open false/trace mask,close；CloseOnMaskClick false+CloseOnAction true+两回调→点遮罩两次仍open true/trace mask,mask，再点动作→picked ok/open false/trace mask,mask,close（OnClose一次）；false+nil→open true/closed0。新测0.04s/0.01s（包2.324s）；组合（新测+既有ActionSheet/Popup/Cascade/A11y）3.799s；samples/mobile2.149s、完整ant-mobile67.954s PASS；gofmt/diff-check/vet/internal check/lint0过；apidiff107行仅Compatible新增ActionSheetCloseOnMaskClick/ActionSheetOnMaskClick/PopupOnMaskClick无Incompatible；docs覆盖14.936s；golden1556/16不变、无r239探针。第一次最终全仓全绿（ant50.909s、ant-mobile102.970s、samples112.075s、samples/mobile4.227s、docs/tutorial124.031s、habit-mobile61.620s、gallery5.962s、gallery-mobile3.262s、tools/docsite61.207s等），第二次最终全仓全绿（ant49.494s、ant-mobile98.474s、samples110.170s、samples/mobile16.795s、docs/tutorial110.977s、habit-mobile38.818s、gallery15.265s、gallery-mobile2.951s、tools/docsite51.113s等）。只加三Option无事件对象；真/假语义按上述，动作/取消/Esc不改；未加onAction/遮罩样式/动画/Programmatic/轻扫/关闭图标的mask回调（已验图标与hidden mask不触发）；未测Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/Top Left Right CenterPopup正常遮罩点击/CenterPopup自身onMaskClick/与PopupCloseOnMaskClick/PopupOnClose内部hook组合顺序/隐藏遮罩对背后点击/快速多次/动画中间帧/退场重开/多弹层/ActionSheet Esc取消动作disabled组合/动态Option/共享signal/Form Dialog Overlay/真实窗口触摸键盘读屏/ReduceMotion缩放/重建多实例；测试仅Light390×400遮罩(20,20)与CenterPopup关闭图标一次。无新截图/golden，旧backlog保留，goal active，审计§247+旧§227/§228指针。

### Round 238：ant-mobile PageIndicator 补齐 direction=vertical 与 color=white（新 Option PageIndicatorVertical(bool)/PageIndicatorWhite(bool)，默认 false；纵向切换排列与激活点尺寸轴，白色用 TextLightSolid 实心+α0.5；保留 RoleStatus/动态页码；PageIndicatorColor 优先；无事件对象）（2026-12-28，goal round 238）

- **对照/发现**：antd-mobile 5.43.0 `page-indicator/page-indicator.d.ts:6-7` 有 `direction?: 'horizontal'|'vertical'` 与 `color?: 'primary'|'white'`，`:8` 还有 CSS 变量面；`page-indicator.js:6-9` 默认 primary/horizontal，`:21-23` 根 class 按两者切换；`page-indicator.css:30-47` 横向 active width=13、纵向 active height=13、非激活3×3，gap3；`color-white`（`:26-29`）dot rgba(255,255,255,.5)、active text-light-solid。本地只有 PageIndicatorColor(s.Color)/PageIndicatorDIP(total,current)，swipe.go 用 Row+固定 active Width=currentDIP/Height=totalDIP；无方向/白色 preset 入口。默认 active=tok.Primary/inactive=tok.Light，自定义色时 inactive=activeColor.Alpha(.5)。MyGo s.Direction(s.Vertical) 可把 Row 转纵向；纵向需按上游让 current 作用高度、total 作用宽。
- **实现**：`ant-mobile/swipe.go:18-24` pageIndicatorConfig 增 white/vertical bool；`:31-37` 新 PageIndicatorWhite(b bool) PageIndicatorOption；`:39-45` 新 PageIndicatorVertical(b bool) PageIndicatorOption。`:71-82` 无自定义色且 white 时 active=tok.TextLightSolid/inactive=activeColor.Alpha(.5)，否则旧 primary/tok.Light；有 cfg.color 时自定义色优先（inactive=Alpha(.5)）。`swipe.go:85-94` 保持 Row 的 Gap3/Align(Center)/AlignSelf(Start)/Shrink(0)，仅 vertical 时追加 s.Direction(s.Vertical)；RoleStatus.Label 与动态页码字符串不变。`:105-122` 激活点 Dynamic 按 vertical 设 width/height（横=currentDIP×totalDIP，竖=totalDIP×currentDIP），非激活 totalDIP 见方；Radius1/颜色/gap3不变。示例 samples/mobile/demos_extra.go:614 原行尾追加 Vertical(false)+White(false)，无新增行。
- **验证/门禁/边界**：`uiux_pageindicator_vertical_white_test.go:13 TestUIUXMobilePageIndicatorVerticalWhite` Light100×100 深底#204060 80×80盒、count5、page0：默认vs两个false整图bytes.Equal；默认bounds37×3、vertical3×37；white/vertical整图与默认不同；vertical+white3×37。默认active(6,1)=tok.Primary非白；white active(6,1)纯白255、inactive(18,1)底上α0.5白（probe144,160,176叠#204060）；vertical+white active(1,6)纯白/inactive(1,18)半透明白；RoleStatus“第1/5页”仍可读。DIP(4,16)纵向bounds4×44（宽total4；高16+4*4+4*3=44）；Color(red)+White(true) active纯红、inactive红α0.5自定义优先。动态page0→2→4：Label变第3/5页/第5/5页，bounds保持3×37；page2顶(1,6)非纯白、激活白段中心y=18；page4中心y=30为纯白（扫描激活段长13、其余每段3）。新测0.03s（包1.389s），组合0.01s；目标相关回归1.103s；samples/mobile2.180s、完整ant-mobile44.093s PASS；gofmt/diff-check/vet/internal check/lint0过；apidiff104行仅Compatible新增PageIndicatorVertical/PageIndicatorWhite无Incompatible；docs覆盖7.616s；golden1556/16不变、无r238探针。第一次最终全仓全绿（ant36.619s、ant-mobile91.455s、samples105.568s、samples/mobile10.947s、docs/tutorial134.957s、habit-mobile27.719s、gallery18.019s、gallery-mobile5.353s、tools/docsite54.568s等），第二次最终全仓全绿（ant28.634s、ant-mobile53.478s、samples78.497s、samples/mobile7.317s、docs/tutorial120.449s、habit-mobile44.041s、gallery19.796s、gallery-mobile3.381s、tools/docsite53.941s等）。只加两个bool Option无事件对象、无direction/color枚举类型；默认false仍横向/primary兼容；Color非零优先White preset；未支持--dot-color/--active-dot-color/--dot-border-radius/--dot-spacing CSS变量或圆角间距自定义；DIP纵向仅交换激活点尺寸轴。未测Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/白在浅底可见性（深底测）/不同count/0负越界/长页数/DIP其它0负/各Option顺序/动态count/共享page/Swiper内vertical滑动布局/动画/Form Dialog Overlay/真实指针触摸键盘读屏/ReduceMotion缩放/重建多实例；测试仅Light100×100深底count5 page0/2/4。无新截图/golden，旧backlog保留，goal active，审计§246。

### Round 237：ant-mobile Space 补齐 wrap（新 Option SpaceWrap(bool)，默认 false；仅横向 Space 在受限宽度折行，复用 SpaceGap 间距；纵向/默认/视觉不变；无事件对象）（2026-12-28，goal round 237）

- **对照/发现**：antd-mobile 5.43.0 `space/space.d.ts:8` SpaceProps 有 `wrap?: boolean`；`space/space.js:16-22` props.wrap 加 `adm-space-wrap` 并保留 direction 类；`space/space.css:28-34` 仅 `.adm-space-horizontal.adm-space-wrap` 设 `flex-wrap:wrap`、`margin-bottom:calc(var(--gap-vertical)*-1)`，item `padding-bottom:var(--gap-vertical)`；`:19-27` 默认不换行。水平才换行，行间距取垂直gap、列间距取水平gap。本地 Space 只暴露 Vertical/Gap/Block/Justify/Align/OnClick/AriaLabel，Row 用 `s.Gap(tok.Space(gapMul))`（横纵同值），无 Wrap 入口。MyGo `s.Wrap(true)` 可 flex-wrap；SpaceBlock(true) 横向 AlignSelf(Stretch) 填满父宽。上游负margin抵消末行 padding-bottom，本地 gap 只在行间且无尾随底部，无需负margin。
- **实现**：`ant-mobile/layout.go:15-24` spaceConfig 增 wrap bool；`:35-39` 新 SpaceWrap(b bool) SpaceOption；`:103-105` 横向分支（SpaceJustify/Align/Block 之后）仅 cfg.wrap 时追加 `s.Wrap(true)`；纵向分支 :76-96 不应用 wrap；其它 layout/onClick/AriaLabel/Row/Column/间距不变。示例 samples/mobile/demos_extra.go:378 原行尾追加 SpaceWrap(false)，无新增行。
- **验证/门禁/边界**：`uiux_space_wrap_test.go:12 TestUIUXMobileSpaceWrap` Light300×180，宽190外层 Box 内 SpaceBlock(true)+SpaceGap(2)，3个80×24色块带 Text 项甲/项乙/项丙。默认 vs SpaceWrap(false) 整图 bytes.Equal；默认 X=0/88/176、Y同=0（同排不换）；true 整图不同，甲/乙同第一行、丙 X=0 Y=32（24高+8gap），乙甲X差=88（80宽+8gap）；纵向 SpaceVertical+SpaceGap(1.5) false vs true 整图 bytes.Equal，纵向忽略wrap。新测0.03s（包1.073s）；组合0.01s、目标相关回归0.338s；samples/mobile2.066s、完整ant-mobile14.482s PASS；gofmt/diff-check/vet/internal check/lint0过；apidiff102行仅Compatible新增SpaceWrap无Incompatible；docs覆盖4.501s；golden1556/16不变、无r237探针。第一次最终全仓全绿（ant20.845s、ant-mobile36.257s、samples41.900s、samples/mobile5.380s、docs/tutorial50.544s、habit-mobile12.206s、gallery9.415s、gallery-mobile4.100s、tools/docsite15.565s等），第二次原轮遇到环境级挂起超时（无断言失败），顺序重跑三包全绿（ant-mobile36.939s、samples38.544s、docs/tutorial33.552s），随后重试完整全仓全绿（ant19.316s、ant-mobile34.141s、samples43.353s、samples/mobile5.741s、docs/tutorial78.031s、habit-mobile24.186s、gallery8.369s、gallery-mobile3.736s、tools/docsite29.156s等）。只加SpaceWrap(bool)无事件对象；仅横向加flex-wrap、行列间距同SpaceGap倍率；纵向与false/default不变；未独立horizontal/vertical gap选项。需要可用宽度：仅验证SpaceBlock(true)+有界父宽190；未验证Block(false)窄容器/无父宽/边界/DPI缩放。未测 SpaceJustify每行分配/SpaceAlign多行基线/SpaceGap多值0负/横纵独立gap/垂直wrap/可变宽Tag Button/文字换行/长内容/RTL/Dark Compact HighContrast主题/RM DPR/动态Option/Form Dialog Overlay/真实指针键盘读屏/ReduceMotion/动画中间帧/重建多实例；测试仅Light300×180三固定色块与纵向文本。无新截图/golden，旧backlog保留，goal active，审计§245。

### Round 236：ant-mobile CheckList 补齐 readOnly（新 Option CheckListReadOnly(bool)，默认 false；true 整组不可点击/不可聚焦/不触发 OnChange、不改集合；只读不改视觉/选中 Check 图标，disabled 仍独立；无事件对象）（2026-12-28，goal round 236）

- **对照/发现**：antd-mobile 5.43.0 `check-list/check-list.d.ts:13` CheckListProps 有 `readOnly?: boolean`；`check-list/check-list.js:31-45` 下发 context；`check-list-item.js:15,26-38` readOnly=props.readOnly||context.readOnly，onClick 最前 `if (readOnly) return`（不 uncheck/check、不调 props.onClick），List.Item `clickable:!readOnly`；disabled 独立；`check-list.css:6-8` 只读仅 `cursor:unset`，不淡化/换色，Check 图标仍按 active 显示。本地 CheckList 只有 multiple/disabled/onChange/header，无组级 readOnly；disabled 会40%淡化，不适合只读语义。本地在未 disabled 时挂 OnClick/OnKey+Pressed，且所有行 Focusable/RoleCheckBox/Checked；MyGo ReadOnly 可作独立读屏状态。
- **实现**：`ant-mobile/selector.go:18-24` checkListConfig 加 readOnly bool；`:51-57` 新 CheckListReadOnly(b bool) CheckListOption；`:110-113` 所有行 Role(RoleCheckBox).Checked(...).ReadOnly(cfg.readOnly)，只读时不 Focusable；`:153-159` 只读时不挂 Pressed；`:161` 保留 row.Disabled(disabled).DimDisabled(false)；`:162-190` 只读不进入 toggle/OnClick/OnKey（if !disabled&&!cfg.readOnly）。Check 图标/文字颜色/禁用淡化不变，disabled+readOnly 同时暴露 Disabled/ReadOnly。示例 samples/mobile/demos_more.go:550 原行尾追加 CheckListReadOnly(false)，无新增行。
- **验证/门禁/边界**：`uiux_checklist_readonly_test.go:10 TestUIUXMobileCheckListReadOnly` Light390×200 默认 vs false bytes.Equal、默认 vs true bytes.Equal；只读甲 Checked=true/ReadOnly=true/Focusable=false、乙 false/true/false；Click乙/甲命中不改集合 changed0；Focus甲失败；Space/Enter不改集合。`:67 TestUIUXMobileCheckListReadOnlyModesAndDisabled` 只读 single/multiple 点击都不改 {0}；false 时 Focusable=true 非只读，Focus+Enter选甲 changed1，Click乙单选{1} changed2；只读+Disabled 禁乙 Disabled=true/ReadOnly=true/Focusable=false。新测0.05s/0.02s（包1.416s）；组合目标回归0.706s；samples/mobile2.312s、完整ant-mobile20.666s PASS；gofmt/diff-check/vet/internal check/lint0过；apidiff101行仅Compatible新增CheckListReadOnly无Incompatible；docs覆盖4.374s；golden1556/16不变、无r236探针。第一次最终全仓全绿（ant26.889s、ant-mobile41.268s、samples51.757s、samples/mobile14.731s、docs/tutorial70.064s、habit-mobile21.305s、gallery11.027s、gallery-mobile7.884s、tools/docsite28.852s等），第二次最终全仓全绿（ant22.775s、ant-mobile39.132s、samples45.064s、samples/mobile6.764s、docs/tutorial60.775s、habit-mobile12.896s、gallery10.195s、gallery-mobile3.089s、tools/docsite20.249s等）。只加整组CheckListReadOnly(bool)无事件对象；readOnly不写/重置信号、不改OnChange/集合/Check图标/视觉/行高/disabled；只读不挂点击/键盘/Pressed且不Focusable；读屏保留Checked+ReadOnly；未加item级readOnly/activeIcon/extra/value/mode。未测Pressed/Hover/Focus中间帧、Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/长文案窄宽/0负count/空items/动态items与readOnly切换/混合禁用多行/Form Dialog Overlay/真实指针触屏/Tab读屏/ReduceMotion/动画重建；测试仅Light390×200。无新截图/golden，旧backlog保留，goal active，审计§244。

### Round 235：ant-mobile Toast 补齐 maskClickable（新 Option ToastMaskClickable(bool)，默认 true 保持穿透；false 透明全屏拦截背后点击，保留卡片外观/位置/动画/读屏 RoleStatus，随 Toast 到期/消失恢复；无事件对象）（2026-12-28，goal round 235）

- **对照/发现**：antd-mobile 5.43.0 `toast/toast.d.ts:9,14` ToastProps 有 `maskClickable?: boolean`；`toast/toast.js:9-12` 默认 true，`:51-62` Mask 始终渲染（opacity0），style.pointerEvents=maskClickable?'none':'auto'，disableBodyScroll:!maskClickable；toast.css:9-23 main pointer-events:all。默认 true 点击穿透；false 全屏遮罩拦截。本地 toast.go 之前硬写 IgnoreInput(true) 只注释默认 maskClickable=true，无公开开关。MyGo ui.ToastViewportBase 的 viewport PassThrough(true) 只让自身穿透；MyGo toaster 在视口列 OnHover 设 ts.hover 暂停计时（ui/toast.go:127-129,354-373），本地默认 IgnoreInput(true) 不会触发，但新增全屏命中层会；上游 duration 固定 setTimeout（methods.js:34-40）。本轮替换视口暂停回调为无操作避免 false 下不自动关闭。
- **实现**：`ant-mobile/toast.go:44-54` toastConfig 增 maskClickable bool；`:77-83` 新 ToastMaskClickable(b bool) ToastOption；`:301` Toast() 默认 maskClickable:true（避免零值 false 误阻断）。`:94-125` 保留 toastTypeEncode position|kind，新增 toastTypeEncodeWithMask true同旧编码/false追加|block、toastMaskClickableFromType、decode先TrimSuffix，旧只写kind仍center+kind+true；`:328` Toast写Type。`:155-171` viewport 在PassThrough(true)后 viewport.OnHover(func(bool){}) 覆盖暂停；`:181`解码开关；`:260-267` true走原root card+IgnoreInput(true)；`:269-288` false把msg.Root变透明全屏wrapper（RoleNone/空Label/空OnClick、Width/Height Fill、Align/Justify Center、animAttrs放外层），内层Column RoleStatus Label(title)复用原cardAttrs与content，位置Dynamic Top仍在卡片。每Toast自身根承载全屏层，无额外全局状态，随ghost/卸载消失。示例 samples/mobile/demos.go:278 追加 ToastMaskClickable(true)（原行、无新增行）。
- **验证/门禁/边界**：`uiux_toast_mask_clickable_test.go:12 TestUIUXMobileToastMaskClickableTruePassesPointer` Light390×300 默认duration0中心Toast遮住背后按钮中心仍Click成功clicks1/HasText保留；`:64 TestUIUXMobileToastMaskClickableFalseBlocksPointer` ToastMaskClickable(false)+ToastDuration(2s)+ToastOnClose：Find文案是卡片84×46.5（<390×300）、RoleStatus.Bounds≈rect差<0.01、背后按钮中心在card内、角(5,5)基线==开启（不染色）、卡片左padding采样≠基线（内层深色仍画）；Click背后被挡 err≠nil clicks0；Advance2s后 ToastOnClose=1，再Click成功clicks1（也验证hover下仍到期）。`:154 TestUIUXMobileToastMaskClickableFalsePositions` top/center/bottom Find centerY=60/150/240（tol1.5）且rect非全屏。`:199 TestUIUXMobileToastMaskTypeEncoding` true编码==旧；false=plain+"|block"；decode同pos/kind且flag正确，旧kind-only按true。新测0.02/0.02/0.01/0.00s（包1.269s）；组合（新测+既有Toast/A11y）PASS1.493s；samples/mobile2.609s、完整ant-mobile22.344s PASS；gofmt/diff-check/vet/internal check/lint0过；apidiff100行仅Compatible新增ToastMaskClickable无Incompatible；docs覆盖5.431s；golden1556/16不变、无r235探针。第一次最终全仓全绿（ant26.059s、ant-mobile44.281s、samples55.581s、samples/mobile6.234s、docs/tutorial73.432s、habit-mobile17.288s、gallery10.761s、gallery-mobile4.514s、tools/docsite25.748s等），第二次最终全仓全绿（ant26.576s、ant-mobile43.700s、samples48.151s、samples/mobile3.394s、docs/tutorial67.908s、habit-mobile9.595s、gallery7.549s、gallery-mobile2.775s、tools/docsite24.875s等）。只加 ToastMaskClickable(bool) 默认true无事件对象；false仅透明全屏命中层拦截指针点击，卡片外观/位置/动画/RoleStatus/固定duration不变。未映射完整disableBodyScroll（无DOM body scroll，滚动未测）、maskStyle/maskClassName/stopPropagation；OnHover暂停回调被无操作替换（只antmobile Toast宿主，无ActionButton/CloseButton，旧默认路径不触发暂停）。未测Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/带Icon Loading description false/窄宽长文案换行/maxHeight/多Toast/ToastClear强制关/嵌套ScrollView wheel touch/真实窗口指针触摸/键盘Tab Escape读屏/ReduceMotion/动画中间帧ghost时序；测试仅Light390×300纯文字。无新截图/golden，旧backlog保留，goal active，审计§243。

### Round 234：ant-mobile Checkbox/Radio 补齐有效激活 onClick（新 Option CheckboxOnClick/RadioOnClick(func())；无事件对象；点击与键盘 Enter/Space 激活中最先回调，再执行既有切换/OnChange；Radio 重复点已选项只触发 onClick 不触发 OnChange；disabled 不回调；默认 nil 视觉不变）（2026-12-28，goal round 234）

- **对照/发现**：antd-mobile 5.43.0 `checkbox/checkbox.d.ts:16`、`radio/radio.d.ts:15` 均有独立于 onChange 的 `onClick?: (event)=>void`；`checkbox/checkbox.js:71-72` 把 props.onClick 挂 label，`:82` NativeInput onChange 走 setChecked（切换并调用 props.onChange）；`radio/radio.js:58-59` 同样挂 label，`:68` onChange 走 setChecked。onClick 是标签点击通知，不等于选中变化，所以重复点已选 Radio 仍应 onClick 而 OnChange 不触发。本地此前只有 checkRow 的内部点击 handler，公开只有 CheckboxOnChange/RadioOnChange 无 onClick Option。checkRow（checkbox.go:94-138）对未 disabled 挂 OnClick 与 Enter/Space OnKey 到同一激活闭包（:126-137），disabled 不挂 handler，故本轮将用户回调合并进该闭包最前。
- **实现**：`ant-mobile/checkbox.go:143-151` checkConfig 增 onClick func()；`:159-162` 新 CheckboxOnClick(func()) CheckboxOption；`:210-218` 闭包最前非 nil 调用 cfg.onClick()，随后现有 checked.Set(!checked.Get())、cfg.onChange()。`ant-mobile/radio.go:24-27` 新 RadioOnClick(func()) RadioOption 复用字段；`:80-91` 先调 cfg.onClick 再保留 selected==value early return（已选只 onClick 不 OnChange），否则 Set/OnChange。RadioGroup/RadioGroupHorizontal 复用逐项 opts，组共享。示例 samples/mobile/demos_more.go:537 追加 CheckboxOnClick(nil)，:538 追加 RadioOnClick(nil)，无新增行；默认 nil 不改行为，不新增 Event 对象，不改 OnChange/Role/Checked/Disabled/图标/间距/颜色/动画。
- **验证/门禁/边界**：`uiux_checkbox_radio_click_test.go:12 TestUIUXMobileCheckboxOnClick` Light240×120/150 默认 vs CheckboxOnClick(nil) 整图 bytes.Equal；首点 click:false→change:true/checked true/clicks1/changes1，次点 click:true→change:false/checked false/clicks2/changes2；Focus 后 Enter/Space 各 click旧→change新/翻转 counts3/4；Click禁复选无回调 checked false。`:83 TestUIUXMobileRadioOnClick` Light240×120/180 默认 vs nil bytes.Equal；sel0 Click甲(已选) click:0 clicks1/changes0/sel0；Click乙 click:0→change:1 sel1 clicks2/changes1；再Click乙 click:1 clicks3/changes1；Focus乙后 Enter/Space 只增click（clicks4/5 changes1 sel1）；Click禁单无回调。`:166 TestUIUXMobileRadioGroupOnClick` Light240×150 组共享：甲 clicks1/changes0；乙 clicks2/changes1/sel1；再乙 clicks3/changes1。新测单独0.03/0.01/0.00s（包1.343s）；目标三测+Checkbox/Radio/A11y PASS0.639s；samples/mobile2.804s、完整ant-mobile21.930s PASS；gofmt/diff-check/vet/internal check/lint0过；apidiff完整日志99行仅Compatible新增 CheckboxOnClick/RadioOnClick 无Incompatible；docs覆盖5.848s；golden1556/16不变、无r234探针。第一次最终全仓全绿（ant25.278s、ant-mobile41.567s、samples48.453s、samples/mobile5.920s、docs/tutorial63.106s、habit-mobile16.765s、gallery11.828s、gallery-mobile5.579s、tools/docsite20.111s等），第二次最终全仓全绿（ant23.558s、ant-mobile42.093s、samples47.308s、samples/mobile4.907s、docs/tutorial62.692s、habit-mobile14.580s、gallery8.442s、gallery-mobile2.098s、tools/docsite20.005s等）。只加两个无参无事件回调默认nil不变；本地点击/Enter/Space先用户回调（旧值）再切换/OnChange；Radio重复已选/键盘已选只OnClick；disabled行不挂handler不回调；上游 label onClick 与 native change 的实际浏览器顺序及 disabled click 未实测，本地顺序以测试为准。未测 Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/长标签/Block/Indeterminate/GroupDisabledAll/动态 items/Form/Dialog/Overlay/按住拖出/真实读屏触控/动画中间帧；测试仅 Light。无新截图/golden，旧backlog保留，goal active，审计§242。

### Round 233：ant-mobile Input/TextArea 补齐 onFocus/onBlur（新 Option InputOnFocus/InputOnBlur/TextAreaOnFocus/TextAreaOnBlur(func())；无事件对象；Input 先更新内部焦点再回调、与清除显隐/AutoFocus 兼容；TextArea 透传；默认 nil 不改行为）（2026-12-28，goal round 233）

- **对照/发现**：antd-mobile 5.43.0 input/input.d.ts:7 InputProps 原生 Pick 包含 onFocus/onBlur；input/input.js:77-86 onFocus先setHasFocus(true)再mergedProps.onFocus(e)，onBlur先setHasFocus(false)、checkValue()再mergedProps.onBlur(e)。text-area/text-area.d.ts:4同样Pick onFocus/onBlur；text-area/text-area.js:129-130直接透传props.onFocus/onBlur。本地此前Input的field.OnFocus只在cfg.clear内创建内部focus信号无用户回调Option；TextArea无焦点回调入口。MyGo Element.OnFocus（ui/engine.go:1973-1980）是单槽func(bool)，故Input需把内部清除focus信号与用户回调合并到同一field.OnFocus：先更新内部focus再按in调用户回调，对齐上游顺序。TextArea直接挂接。
- **实现**：`ant-mobile/input.go:33-34` inputConfig增onFocus/onBlur func()；`:48-55` 新InputOnFocus/InputOnBlur(func()) InputOption（无事件对象/参数）。`:184-200` 仅cfg.clear时创建内部focus；cfg.clear或任一回调非nil时设置单一field.OnFocus：先focus.Set(in)（非nil时），in=true调cfg.onFocus否则cfg.onBlur。无回调/无clear的旧Input不挂handler；清除Dynamic仍读同一focus，OnChange/OnClear/KeepFocus/ReadOnly/Password/MaxLength/Disabled/Form不改。`input.go:257-258` textAreaConfig增onFocus/onBlur；`:276-282` 新TextAreaOnFocus/TextAreaOnBlur(func()) TextAreaOption；`:336-346` 任一非nil时field.OnFocus按in调用；AutoFocus/ShowCount/MaxLength/rows/Style/Disabled/Form不变。示例 samples/mobile/demos_more.go:81追加InputOnFocus(nil)/InputOnBlur(nil)，samples/mobile/demos_official.go:397追加TextAreaOnFocus(nil)/TextAreaOnBlur(nil)，覆盖导出且默认不变。
- **验证/门禁/边界**：`uiux_input_textarea_focus_callbacks_test.go:10 TestUIUXMobileInputFocusCallbacks` Light300×100/140：默认vs两nil整图bytes.Equal；qabc+AllowClear+外点初始foci0/blurs0无focus Clear隐藏→Focus输入foci1/blurs0/Focused true/Clear可见→Click Clear q""仍是1/0/Focused true/Clear消失→Type ab qab仍1/0→Click外部foci1/blurs1/Focused false/外部true/qab/Clear隐藏→再Focus foci2/blurs1/Focused true。InputAutoFocus true+qxyz+AllowClear+回调：初始即Focused自动true/af1/ab0，Frame同且Clear可见qxyz，Click外部自动 af1/ab1/Focused false。无AllowClear普通：Focus普通 pf1/pb0/Focused true，Click外部普通 pf1/pb1/Focused false。`:146 TestUIUXMobileTextAreaFocusCallbacks` Light300×140/160：默认vs两nil bytes.Equal；q""+外点初始tf0/tb0→Focus描述 tf1/tb0/Focused true→Type xy qxy仍1/0→Click外部区域 tf1/tb1/Focused false/外部true/qxy→再Focus tf2/tb1。TextAreaAutoFocus true+独立af/ab：初始Focused自动描述true af1/ab0，Frame同，Click外部自动区域 af1/ab1/Focused false。两新测单独0.03s/0.01s（包1.158s）、组合显示0.01s/0.00s；新+既有SearchBar/Input/TextArea相关PASS0.597s `.audit/r233-input-textarea-focus-callbacks-formal.log`；完整ant-mobile19.639s PASS、samples/mobile2.213s PASS、docs覆盖5.609s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志97行仅Compatible新增InputOnFocus/InputOnBlur/TextAreaOnFocus/TextAreaOnBlur无Incompatible；golden1556/16不变、无r233探针。第一次最终全仓全绿（ant25.926s、ant-mobile38.368s、samples45.563s、samples/mobile5.903s、docs/tutorial61.443s、habit-mobile18.451s、gallery11.202s、gallery-mobile3.833s、tools/docsite22.974s等），第二次最终全仓全绿（ant23.277s、ant-mobile39.332s、samples45.206s、samples/mobile4.376s、docs/tutorial60.559s、habit-mobile14.641s、gallery7.998s、gallery-mobile2.253s、tools/docsite19.715s等）。只加四个无参无事件对象回调默认nil不改行为；Input内部focus仅cfg.clear创建，有clear或回调时单handler先内部再用户回调；清除KeepFocus不重复回调，AutoFocus经同路径一次OnFocus，外失焦/再次Focus各一次；无clear用户回调独立；TextArea按in转发无内部状态。未改OnChange/OnClear/OnSubmit/clearable/onlyShowClearWhenFocus/ReadOnly/Password/MaxLength/ShowCount/Disabled/样式布局；未新增onCompositionStart/End/onPaste/onClick/onKeyDown/onKeyUp/InputRef等接口，不改SearchBar焦点回调。未测主题模式RTL RM DPR/disabled或ReadOnly或Password+回调/回调内改信号重聚焦清空抛错/按住清除回调/Form Dialog Overlay窗口焦点/真实IME/多字段Tab/动态Option/键盘读屏/动画中间帧。无新截图/golden；旧backlog保留，goal active，审计§241。

### Round 232：ant-mobile Empty 补齐自定义 image（新 Option EmptyImage(ui.Element)；有效节点替换内置插图并居中保留描述布局，零值/无效回落默认；不改 description/OnClick）（2026-12-28，goal round 232）

- **对照/发现**：antd-mobile 5.43.0 empty/empty.d.ts:3-6 EmptyProps 有 image?:ReactNode、imageStyle?:CSSProperties、description?:ReactNode（虽标 deprecated 仍公开导出）；empty/empty.js:8-27 renderImageNode：undefined渲染内置EmptyIcon并应用imageStyle，string渲染adm-empty-image img/alt空，否则直接返回ReactNode；empty.css:8-15 image-container flex居中，默认图宽64/intrinsic高，description margin-top8弱色字号6。本地此前只EmptyDescription/EmptyOnClick，imgRow无条件内置emptyIconSVG 64×41，无自定义image入口。probe `.audit/r232-empty-image-probe.log` Light300×160：默认vs EmptyImage(ui.Element{})整图相等；自定义64×41红Box整图不同；三者描述矩形{122,73,56,18.47754}；x150 y24/44/64纯红、y65同默认白。
- **实现**：`ant-mobile/progress.go:17-21` emptyConfig增image ui.Element；`:26-29` 新EmptyImage(img ui.Element) EmptyOption（对应上游image节点形态；本地只收MyGo元素）保存cfg.image。`:59-60` Empty的imgRow.Children中若cfg.image.Valid()则cfg.image.ReparentTo(imgRow)后return；零值/无效走原parseSVG(emptyIconSVG)回落和ui.Image(svg).Style(Width64,Height41)。有效自定义图不强制宽高样式（同上游ReactNode直替换，由调用方构造ui.Element决定），description margin-top8/颜色/字号及EmptyOnClick/对齐/内边距不改。示例samples/mobile/demos_official.go:636 EmptyOfficial追加EmptyImage(ui.Element{})覆盖导出且默认不变。
- **验证/门禁/边界**：`uiux_empty_image_test.go:11 TestUIUXMobileEmptyImage` Light300×160 EmptyDescription没有数据：未传vs EmptyImage(ui.Element{})整图bytes.Equal（零值回落内置空图）；EmptyImage(自定义64×41红Box)整图与默认不同；三者描述矩形全等{122,73,56,18.47754}；自定义图x150 y24/44/64纯红{255,0,0,255}、默认同点非纯红、x150 y65两者相等（红块41高居中）。自定义元素在view内构造ui.Box().Style(Width64,Height41,Background红)，验证ReparentTo显示。新测单独0.23s（包1.630s）、组合显示0.01s，新+run Empty命中的TestEmpty/TestRadioGroupNilSignalEvenWhenEmpty/TestLineChartEmptyPoints PASS0.354s `.audit/r232-empty-image-formal.log`；完整ant-mobile17.139s PASS、samples/mobile2.060s PASS、docs覆盖6.188s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志93行仅Compatible新增EmptyImage无Incompatible；golden1556/16不变、无r232探针。第一次最终全仓全绿（ant22.226s、ant-mobile39.865s、samples48.354s、samples/mobile8.913s、docs/tutorial66.953s、habit-mobile7.878s、gallery9.917s、gallery-mobile4.658s、tools/docsite28.302s等），第二次最终全仓全绿（ant24.146s、ant-mobile48.298s、samples64.509s、samples/mobile7.231s、docs/tutorial90.575s、habit-mobile27.451s、gallery9.585s、gallery-mobile4.871s、tools/docsite30.338s等）。只加EmptyImage(ui.Element)：有效元素替换内置空图并居中占位；零值ui.Element{}（值类型不能传nil）/无效回落；自定义图尺寸内容样式由调用方决定不强制64×41，同尺寸description位置不变；不改EmptyDescription空串不显示/EmptyOnClick/默认对齐/内边距24/默认图/颜色字号；未新增imageStyle、string URL img、alt/lazy/onError等其它形态；上游deprecated状态不改。示例用ui.Element{}非nil。未测主题模式RTL RM DPR/不同宽高比大图远程URL损坏图emoji复杂节点/长空无description/窄宽不同对齐/OnClick点击自定义图/多次重建/动态Option/多Empty并存/读屏键盘动画。无新截图/golden；旧backlog保留，goal active，审计§240。

### Round 231：ant-mobile Input/TextArea 补齐 autoFocus（新 Option InputAutoFocus(bool) / TextAreaAutoFocus(bool)，默认 false；true 复用 MyGo 布局前 AutoFocus，未手动 Focus 可直接 Type；禁用时不聚焦；Input 聚焦驱动既有清除显隐；不改旧行为）（2026-12-28，goal round 231）

- **对照/发现**：antd-mobile 5.43.0 input/input.d.ts:7 InputProps Pick 原生 InputHTMLAttributes 继承 autoFocus；text-area/text-area.d.ts:4 TextAreaProps 同样继承 autoFocus（原生默认 false）。本地此前 inputConfig/textAreaConfig 均无该字段，Input/TextArea 构造field后未请求初始焦点；同族 SearchBarAutoFocus Round227已用 MyGo Element.AutoFocus()落地，基础单行/多行仍缺入口。MyGo ui/focus.go:18-32 AutoFocus把beforeLayout回调登记到元素，布局前检查node==0/!shown/disabled/inert后Focus。可复用：true初始布局聚焦并可立即输入，禁用由MyGo跳过。
- **实现**：`ant-mobile/input.go:32` inputConfig增autoFocus bool；`:79-82` 新InputAutoFocus(b bool)（默认false）；`:120-121` field:=ui.TextInputBase(value)后仅cfg.autoFocus真调用field.AutoFocus()，其余Placeholder/Password/ReadOnly/MaxLength/OnChange/OnSubmit/Style/清除/Disabled/Form路径原样。`input.go:231` textAreaConfig增autoFocus bool；`:249-252` 新TextAreaAutoFocus(b bool)（默认false）；`:298-299` field:=ui.TextAreaBase(value)后仅true调用field.AutoFocus()，其余Rows/ShowCount/MaxLength/Style/Disabled/Form原样。两Option只设自身配置、互不联动；默认false保持不聚焦/静态。示例 samples/mobile/demos_more.go:81 InputBasicDemo追加InputAutoFocus(false)，samples/mobile/demos_official.go:397 TextAreaOfficial追加TextAreaAutoFocus(false)，覆盖导出且默认不变。
- **验证/门禁/边界**：`uiux_input_textarea_autofocus_test.go:10 TestUIUXMobileInputAutoFocus` Light300×100 Placeholder输入：默认vs false Frame后整图bytes.Equal、两者Focused false/q空；true初始布局未手动Frame即Focused true，Frame保持，Type abc→qabc/Focused true，再Frame稳定。预填abc+InputAllowClear(true)默认onlyShowClearWhenFocus=true：未AutoFocus对照未聚焦无Clear；true后聚焦且Find(loc().Clear)存在/q仍abc。InputDisabled(true)+AutoFocus true不聚焦q空。`:71 TestUIUXMobileTextAreaAutoFocus` Light300×140 Placeholder描述：默认vs false整图bytes.Equal不聚焦；true初始即Focused true、Frame保持、Type abc→qabc/Focused true、再Frame稳定；TextAreaDisabled+true不聚焦q空。两条新测组合回归各0.01s（单独0.04s/0.00s包1.266s），新+既有SearchBar/Input/TextArea相关PASS0.499s `.audit/r231-input-textarea-autofocus-formal.log`；完整ant-mobile22.035s PASS、samples/mobile2.052s PASS、docs覆盖6.116s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志92行仅Compatible新增InputAutoFocus/TextAreaAutoFocus无Incompatible；golden1556/16不变、无r231探针。第一次最终全仓全绿（ant27.504s、ant-mobile46.473s、samples57.007s、samples/mobile4.902s、docs/tutorial70.005s、habit-mobile17.073s、gallery12.032s、gallery-mobile5.264s、tools/docsite25.588s等），第二次最终全仓全绿（ant31.948s、ant-mobile43.718s、samples55.400s、samples/mobile4.245s、docs/tutorial72.042s、habit-mobile18.414s、gallery9.581s、gallery-mobile1.980s、tools/docsite23.168s等）。只加两bool Option默认false；true构建时调一次MyGo AutoFocus由beforeLayout在显示/可聚焦/非禁用时请求初始焦点，不持续抢焦/每次重聚焦；与SearchBarAutoFocus机制相同但互不影响；Input聚焦驱动既有OnlyShowClearWhenFocus/清除显隐与KeepFocus，不改OnChange/OnSubmit/OnClear/ReadOnly/MaxLength/Password/ShowCount/Disabled/Form/样式布局；TextArea不改rows/count/maxLength等。未新增Input onFocus/onBlur/onCompositionStart/End/min/max/enterKeyHint/onEnterPress等其它属性，也不改SearchBar其它props。未测主题模式RTL RM DPR/初始隐藏重显/多AutoFocus竞争/ReadOnly或Password或MaxLength或ShowCount/rows组合/Form Dialog Overlay真实窗口焦点/真实IME/外部失焦重聚/按住清除/动态Option/disabled下Type/键盘读屏/动画中间帧。无新截图/golden；旧backlog保留，goal active，审计§239。

### Round 230：ant-mobile SearchBar 补齐 input-without-icon 无图标布局（新 Option SearchBarShowSearchIcon(bool)，默认 true；false 隐藏左侧搜索/自定义图标并切换输入框左内边距 4→8，输入域左移16/宽+16；无图标下 Focus/Type/Clear 正常；不改 SearchBarSearchIcon 回落）（2026-12-28，goal round 230）

- **对照/发现**：antd-mobile 5.43.0 search-bar.d.ts:15 searchIcon?:ReactNode；search-bar.js:79-85 有图标时渲染 input-box-icon，无图标时给Input加 adm-search-bar-input-without-icon；search-bar.css:13-22 input-box固定padding-left8，:28-32 输入框padding4px 8px 4px 4px，:41-43 without-icon改padding-left8。故上游无图标分支=不渲染图标+输入框左内边距4→8（外层8不变）。本地Round211约定 SearchBarSearchIcon("")/无效SVG回落默认，不能改用空串隐藏而破坏旧语义；此前input.go:534-538无条件渲染图标且输入框恒Padding(dip4,dip8,dip4,dip4)，无隐藏入口。probe `.audit/r230-searchbar-show-icon-probe.log` Light390×80：默认vs显式true整图相等；default vs false差异n=311/bbox(10,9)-(44,22)，Find搜 default{X25,Y1,W364,H30}/false{X9,Y1,W380,H30}；false Focus/Type abc→q"abc"/Focused true、Clear存在，Click Clear→q""/Focused true。本轮以默认true的bool Option补布局分支，旧SearchBarSearchIcon约定不改。
- **实现**：`ant-mobile/input.go:361` searchBarConfig增showSearchIcon bool；`:499` 初始化clearable true/clearOnCancel true/showSearchIcon true；`:480-486` 新SearchBarShowSearchIcon(b bool)只设开关，true与未传整图一致。`:543-549` 仅showSearchIcon真时执行原searchIcon校验/回落与Icon(searchIcon,Light,FontSize8)，false不创建图标。`:617-624` fieldLeftPad:=dip4，false改dip8传入s.Padding(dip4,dip8,dip4,fieldLeftPad)；box原PaddingLeft(dip8)及高度/间距/字体/焦点色/清除取消/输入/选择/回调不改；false连自定义SVG也隐藏。示例samples/mobile/demos_more.go:101 SearchBarDemo追加SearchBarShowSearchIcon(true)覆盖导出且默认不变。
- **验证/门禁/边界**：`uiux_searchbar_show_icon_test.go:10 TestUIUXMobileSearchBarShowSearchIcon` Light390×80两子测：default vs ShowSearchIcon(true)整图bytes.Equal且Find搜矩形相同；default vs false整图不同、false+SearchBarSearchIcon(IconHeartFill)与false无自定义整图bytes.Equal（false隐藏自定义）；逐像素default vs false n=311/bbox(10,9)-(44,22)，Find搜 default{X25,Y1,W364,H30}/false{X9,Y1,W380,H30}（X提前16/W+16/YH右缘389不变）；false Focus搜可聚焦、Type abc→qabc/Focused true、Clear存在、Click Clear→q""/Focused true。新测在组合回归中显示0.01s，新+既有SearchBar/Input相关PASS0.507s `.audit/r230-searchbar-show-icon-formal.log`；完整ant-mobile21.560s PASS、samples/mobile2.061s PASS、docs覆盖6.058s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志90行仅Compatible新增SearchBarShowSearchIcon无Incompatible；golden1556/16不变、无r230探针。第一次最终全仓全绿（ant28.442s、ant-mobile43.619s、samples49.052s、samples/mobile7.069s、docs/tutorial61.970s、habit-mobile15.373s、gallery12.070s、gallery-mobile6.463s、tools/docsite22.435s等），第二次最终全仓全绿（ant25.939s、ant-mobile38.520s、samples46.243s、samples/mobile6.971s、docs/tutorial56.659s、habit-mobile14.103s、gallery6.611s、gallery-mobile2.844s、tools/docsite20.976s等）。只加bool Option，默认true；false隐藏左侧搜索/自定义图标并切输入框左内边距4→8，输入域左移16/宽+16；box左侧8/高度圆角/字号颜色/输入/清除/取消/焦点/回调/搜索提交不变；SearchBarSearchIcon空串/无效回落仍保留（仅图标开启时渲染）；未新增任意ReactNode图标/自定义颜色尺寸/定位，不改其它SearchBar props（onCompositionStart/End等仍未补）。未测主题模式RTL RM DPR/长空placeholder/不同宽度语言/show=false与ShowCancel或AutoFocus或OnSearch或clearable etc组合/动态Option/disabled/Dialog Overlay Form窗口焦点/真实IME/按住清除取消/焦点输入后像素/键盘读屏/动画中间帧/更多自定义SVG。无新截图/golden；旧backlog保留，goal active，审计§238。

### Round 229：ant-mobile SearchBar 补齐 showCancelButton 函数重载（新 Option SearchBarShowCancelWhen(func(focus bool, value string) bool)；按当前焦点/query 显隐、可未聚焦有值显示；旧 SearchBarShowCancel(bool) 保持且同槽后传者生效；nil 关闭不回退）（2026-12-28，goal round 229）

- **对照/发现**：antd-mobile 5.43.0 search-bar.d.ts:13 `showCancelButton?: boolean | ((focus:boolean,value:string)=>boolean)`；search-bar.js:48-54 renderCancelButton 在函数形态直接以 showCancelButton(hasFocus,value) 决定渲染，否则才 showCancelButton&&hasFocus；函数返 true 未聚焦也可显示，默认 false。本地此前仅 SearchBarShowCancel(bool) → cfg.showCancel&&focus.Get()，无函数重载。本地 focus/query 为响应式信号，取消按钮 ui.Dynamic 在 focus 变化时重求值，可在其中求谓词并复用原按钮/KeepFocus/OnCancel 路径。
- **实现**：`ant-mobile/input.go:357` searchBarConfig 在 showCancel 后增 showCancelWhen func(focus bool,value string) bool；`:432-436` 旧 SearchBarShowCancel(bool) 仍聚焦显示但清 showCancelWhen；`:438-445` 新 SearchBarShowCancelWhen(fn func(focus bool,value string) bool) 设 showCancel=false/showCancelWhen=fn，同槽后传者生效，ShowCancelWhen(nil)关闭不回退。`:662-669` 取消按钮 Dynamic 先 showCancel:=cfg.showCancel&&focus.Get()；showCancelWhen非nil时以 cfg.showCancelWhen(focus.Get(),query.Get()) 覆盖（不额外要求focus真），false则不渲染；之后 suffix/取消按钮/KeepFocus/清空失焦回调不变。仅决定显隐，不改静态/其它选项。示例 samples/mobile/demos_more.go:96 在既有 ShowCancel(true) 前加 ShowCancelWhen(nil)，后传bool true覆盖函数并保持示例默认画面/交互不变。
- **验证/门禁/边界**：`uiux_searchbar_show_cancel_when_test.go:10 TestUIUXMobileSearchBarShowCancelWhen` Light390×80/主流程390×140三子测：initial 默认对照vs ShowCancelWhen(nil)整图bytes.Equal且不聚焦无取消；predicate follows focus/query（Column SearchBar+Button外部，谓词value!=""）初始(false,"")隐藏、Focus空值(true,"")隐藏changes0、Type abc→(true,"abc")显示qabc changes1、Click外部→(false,"abc")仍显示且搜索失焦外部聚焦changes1、未聚焦Click CancelSearch成功→q"" changes2 cancels1/Focused搜false、Frame后隐藏(false,"")；重新Focus空值隐藏(true,"")、Type xy显示changes3、Click Clear q"" changes4 cancels1/Focused搜true且Frame隐藏(true,"")；later wins：ShowCancel(true)后ShowCancelWhen(false)→Focus仍隐藏 calls>0；ShowCancelWhen(false)后ShowCancel(true)→初始隐藏calls2=0/Focus显示calls2仍0；ShowCancel(true)+ShowCancelWhen(true)+ShowCancelWhen(nil)→初始/Focus/Type x均隐藏calls3=0。新测0.01s，新+既有SearchBar/Input相关PASS0.513s `.audit/r229-searchbar-showcancel-formal.log`；完整ant-mobile14.510s PASS、samples/mobile1.721s PASS、docs覆盖3.864s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志89行仅Compatible新增SearchBarShowCancelWhen无Incompatible；golden1556/16不变、无r229探针。第一次最终全仓全绿（ant25.629s、ant-mobile42.678s、samples59.994s、samples/mobile5.026s、docs/tutorial77.234s、habit-mobile10.205s、gallery9.935s、gallery-mobile3.652s、tools/docsite20.423s等），第二次最终全仓全绿（ant29.303s、ant-mobile48.496s、samples57.680s、samples/mobile4.577s、docs/tutorial71.978s、habit-mobile13.548s、gallery9.642s、gallery-mobile3.340s、tools/docsite19.130s等）。只加函数重载Option，与旧bool同槽后传者胜/nil清槽不回退；true可未聚焦显示/false聚焦也隐藏，谓词在Dynamic随focus/query求值不承诺调用次数、应只读；未聚焦点击取消走既有clearOnCancel/OnChange/失焦/OnCancel；不改其它样式/回调/图标/MaxLength；不新增input-without-icon/onCompositionStart/End等其它props。未测主题模式RTL RM DPR/恒true空值、各组合/动态Option/disabled/Dialog Overlay Form窗口焦点/真实IME/多SearchBar/谓词改信号抛错重入/异步/键盘读屏/动画中间帧。无新截图/golden；旧backlog保留，goal active，审计§237。

### Round 228：ant-mobile SearchBar 补齐 onSearch(value)（新 Option SearchBarOnSearch(func(string))；Enter 经既有 FocusBind 真实失焦/OnBlur 后回调原始 query；空值/空白不裁剪；组合输入 Enter 不提交；旧 OnSubmit 保持不失焦；同槽后传者生效）（2026-12-28，goal round 228）

- **对照/发现**：antd-mobile 5.43.0 search-bar.d.ts:21 `onSearch?: (val:string)=>void`；search-bar.js:106-114 onEnterPress 在 !e.nativeEvent.isComposing 时先 inputRef.blur() 再 onSearch(value)，不清空/裁剪/等待 Promise。本地此前只有 SearchBarOnSubmit(func()) 无参提交直挂 field.OnSubmit，无带值入口。probe `.audit/r228-searchbar-submit-probe.log`:旧 OnSubmit+Focus/Type("abc")+Enter→submits1/qabc，但 Focused=true、foci1/blurs0，Frame后仍聚焦。MyGo textedit_input.go:600-604 submit只非组合Enter触发；Round226 FocusBind使focus.Set(false)真正失焦进入OnFocus(false)。首版focus.Set(false)后立即cfg.onSearch实测顺序[search:abc blur]，改为Enter先记提交值、在既有OnFocus(false)先cfg.onBlur后消费，复测[blur search:abc]且只失焦/OnBlur一次。
- **实现**：`ant-mobile/input.go:350` searchBarConfig.onSearch func(string)；`:411-415` SearchBarOnSubmit(func())仍本地旧无参（不失焦）但清onSearch；`:417-424` 新SearchBarOnSearch(func(value string))设onSubmit=nil/onSearch=fn，同槽后传者生效，OnSearch(nil)关闭不回退。`:554-566` field.OnSubmit：cfg.onSearch非nil时 searchValue=query.Peek/searchAfterBlur=true/focus.Set(false)，否则旧onSubmit；`:580-586` field.OnFocus(false)先cfg.onBlur，再消费searchAfterBlur调cfg.onSearch(searchValue)，之后原有1ms延迟隐藏计时器照旧。带值回调仅非组合Enter，先真实失焦/OnBlur再传Enter时原始query快照；query不清空/不改写，不额外OnChange；静态样式、清除/取消/输入路径不变。示例 samples/mobile/demos_more.go:101 SearchBarDemo追加SearchBarOnSearch(nil)覆盖导出且默认不变。
- **验证/门禁/边界**：`uiux_searchbar_onsearch_test.go:12 TestUIUXMobileSearchBarOnSearch` Light390×80四子测：initial option default vs nil整图bytes.Equal且不聚焦；legacy OnSubmit Focus/Type abc+Enter submits1/qabc/Focused true/blurs0且Frame后同（旧无参不失焦）；value callback初始Focus foci1/blurs0/Focused true/cancel存在、Type abc changes1，Enter searches1/got abc/blurs1/foci1/Focused false/q仍abc/changes1/events `blur|search:abc`，Frame cancel消失计数不变，Advance2ms+Frame同；raw "  a b  "提交原值不裁剪 searches2/blurs2/q原值/events `blur|search:  a b  `；empty→got"" searches3/blurs3/q""；失焦后Enter不再增；重新Focus Compose("ご",1)+Enter不搜索/不失焦仍searches3/blurs3/Focused true/q""/无事件，Type("ご")+Enter searches4/gotご/blurs4/Focused false/qご/events `blur|search:ご`。后传OnSearch覆盖旧OnSubmit→old0/new1/got x/blurs1/Focused false/qx；后传OnSubmit覆盖OnSearch→old1/new0/blurs0/Focused true/qx；OnSubmit+OnSearch+OnSearch(nil)→old0/new0/blurs0/Focused true/qy。新测0.01s，新+既有SearchBar/Input相关PASS0.464s `.audit/r228-searchbar-onsearch-formal.log`；完整ant-mobile20.055s PASS、samples/mobile1.404s PASS、docs覆盖5.307s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志88行仅Compatible新增SearchBarOnSearch无Incompatible；golden1556/16不变、无r228探针。第一次最终全仓全绿（ant23.094s、ant-mobile40.452s、samples48.616s、samples/mobile5.414s、docs/tutorial64.354s、habit-mobile23.257s、gallery13.760s、gallery-mobile6.448s、tools/docsite25.398s等），第二次最终全仓全绿（ant31.157s、ant-mobile47.098s、samples58.397s、samples/mobile8.019s、docs/tutorial80.625s、habit-mobile22.801s、gallery9.820s、gallery-mobile2.791s、tools/docsite28.452s等）。只加SearchBarOnSearch(func(string))，与旧SearchBarOnSubmit同槽后传者胜/nil清槽不回退；仅非组合Enter、先既有FocusBind真失焦/OnBlur一次再原始query快照回调（不裁剪/空串可提交/不改query/不额外OnChange）；旧OnSubmit单独不失焦保持；不接事件对象/Promise/loading；不改其它回调/清除取消/图标样式/MaxLength；不新增onCompositionStart/onCompositionEnd/showCancelButton函数/input-without-icon等其它props。未测主题模式RTL RM DPR/AutoFocus true+OnSearch/隐藏后显示/ShowCancel false或clearable false等组合/disabled(无Option)/Dialog Overlay Form真实窗口焦点/真实IME/多SearchBar/回调重入改焦点或信号/异步loading/键盘读屏/动画中间帧。无新截图/golden；旧backlog保留，goal active，审计§236。

### Round 227：ant-mobile SearchBar 补齐 autoFocus（新 Option SearchBarAutoFocus(bool)；true 初始布局即聚焦并触发 OnFocus/取消按钮显示；false/默认不聚焦；可立即输入与外部失焦；沿用 FocusBind）（2026-12-28，goal round 227）

- **对照/发现**：antd-mobile 5.43.0 search-bar.d.ts SearchBarProps Pick<InputProps,onFocus|onBlur|onClear|onCompositionStart|onCompositionEnd|autoFocus>继承autoFocus；search-bar.js:89 `autoFocus: mergedProps.autoFocus` 直传内部Input。本轮前本地SearchBar无autoFocus（Round221 §229、Round225 §233、Round226 §234边界均列未补）。上轮field已FocusBind(focus,true)并接通OnFocus/OnBlur，本轮复用MyGo Element.AutoFocus()（beforeLayout中元素已显示可聚焦时Focus）。
- **实现**：`ant-mobile/input.go:354` searchBarConfig.autoFocus bool；`:395-400` 新 `SearchBarAutoFocus(bool)`（默认false）。`:520-523` 在TextInputBase与FocusBind(focus,true)后仅cfg.autoFocus真时调用field.AutoFocus()，随后仍设Placeholder/OnFocus/OnBlur/OnChange/OnSubmit/Style既有逻辑。仅true请求初始焦点；既有FocusBind/focus驱动取消按钮显隐(ShowCancel true)与聚焦边框并触发既有OnFocus一次；无需手动Focus可键入，外部失焦仍走OnBlur/FocusBind路径；false/未传不聚焦无新增视觉。不改OnChange/OnClear/OnCancel/OnSubmit/clearOnCancel/clearable/onlyShowClearWhenFocus/图标/取消文案/MaxLength/清除取消行为。示例 samples/mobile/demos_more.go:101 SearchBarDemo加SearchBarAutoFocus(false)覆盖导出且默认不变。
- **验证/门禁/边界**：`uiux_searchbar_autofocus_test.go:10 TestUIUXMobileSearchBarAutoFocus` Light390×80 Placeholder搜 ShowCancel(true) OnFocus/OnBlur计数。未传vs显式false Frame后整图bytes.Equal、两者Focused搜false/foci0/blurs0且默认无取消按钮。true: NewTester初始布局未手动Frame即Focused搜true（probe先显示foci已1）；Frame后foci1/blurs0/Focused true、Find CancelSearch存在、再Frame仍1/0；不手动Focus直接Type("abc")→q"abc" foci1/blurs0。带Button外部的auto2初始Focused搜true f2=1 b2=0；Frame后点击外部→f2=1 b2=1/Focused搜false/Focused外部true。新测0.01s，新+既有SearchBar/Input相关PASS1.429s `.audit/r227-searchbar-autofocus-formal.log`；完整ant-mobile14.454s PASS、samples/mobile1.818s PASS、docs覆盖3.437s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增SearchBarAutoFocus；golden1556/16不变、无r227探针。第一次最终全仓全绿（ant20.921s、ant-mobile35.439s、samples39.583s、samples/mobile4.870s、docs/tutorial51.824s、habit-mobile13.270s、gallery9.283s、gallery-mobile2.904s、tools/docsite15.289s等），第二次最终全仓全绿（ant26.875s、ant-mobile43.405s、samples49.601s、samples/mobile5.448s、docs/tutorial62.116s、habit-mobile15.219s、gallery7.654s、gallery-mobile3.381s、tools/docsite20.646s等）。只加SearchBarAutoFocus(bool)：true仅对当前TextInputBase调MyGo AutoFocus（初始布局前请求焦点），默认/false不聚焦；依赖上轮FocusBind与OnFocus/OnBlur。true初始OnFocus一次、ShowCancel(true)取消按钮显示、无需手动Focus可键入、外部点击失焦一次OnBlur；不改其它回调/清除取消/图标/样式。不新增onCompositionStart/onCompositionEnd/onSearch(value)/showCancelButton函数/input-without-icon等其它props。未测主题模式RTL RM DPR/多个SearchBar同时AutoFocus竞争/初始隐藏后显示/AutoFocus+clearable false或showCancel false或clearOnCancel false/onlyShowClearWhenFocus组合/disabled(无Option)/Dialog Modal Overlay Form或窗口失焦/按住取消清除回调/OnFocus内改信号抛错/输入法/动态Option/键盘读屏/动画中间帧。无新截图/golden；旧backlog保留，goal active，审计§235。

### Round 226：ant-mobile SearchBar 补齐 onFocus/onBlur（新 Option SearchBarOnFocus/SearchBarOnBlur(func())；FocusBind 让取消真正失焦并触发 OnBlur；清除 KeepFocus 不额外回调；无事件对象；autoFocus 未补）（2026-12-28，goal round 226）

- **对照/发现**：antd-mobile 5.43.0 search-bar.d.ts SearchBarProps 通过Pick<InputProps,onFocus|onBlur|onClear|onCompositionStart|onCompositionEnd|autoFocus>继承焦点回调；search-bar.js:93-103 Input onFocus先setHasFocus(true)再onFocus，onBlur先setHasFocus(false)再onBlur；:60-66 取消按钮 clearOnCancel时 inputRef.current.clear() 后 inputRef.current.blur() 再onCancel（onMouseDown preventDefault），所以取消真实失焦并应触发onBlur；清除也阻止默认转移不额外blur。本轮前本地field.OnFocus只更新内部focus信号无用户回调；取消OnClick只有focus.Set(false)。只加回调初版probe：取消后cancels1、blurs不增、tt.Focused("搜")仍true；再Focus外部才OnBlur。根因内部focus未绑定实际聚焦。修正field.FocusBind(focus,true)：零值false会setFocus(0,false)真正清焦点；修正后取消blurs增、Focused=false，随后Focus外部不重复。
- **实现**：`ant-mobile/input.go:352-353` searchBarConfig.onFocus/onBlur func()；`:383` 新 `SearchBarOnFocus(func())`、`:390` 新 `SearchBarOnBlur(func())`（无事件对象）；`:512` TextInputBase后 `field.FocusBind(focus,true)` 双向绑定；`:535-551` field.OnFocus：in=true完成取消focusOff定时器、focus.Set(true)后调用cfg.onFocus；in=false先调用cfg.onBlur再保留原1ms延迟视觉focus false计时器（KeepFocus按住路径仍原样）。取消clearOnCancel仍清空/OnChange/OnCancel，且原focus.Set(false)经绑定真正失焦并触发一次OnBlur；清除KeepFocus不额外OnBlur/OnFocus；外部焦点一次OnBlur；取消后再Focus外部不重复。OnChange/OnClear/OnCancel/OnSubmit/clearOnCancel/clearable/onlyShowClearWhenFocus/图标/聚焦边框/取消显示延迟不改。未实现autoFocus/onCompositionStart/onCompositionEnd/onSearch/showCancelButton函数等。示例 samples/mobile/demos_more.go:100 SearchBarDemo加SearchBarOnFocus(nil)/SearchBarOnBlur(nil)覆盖导出且默认不变。
- **验证/门禁/边界**：`uiux_searchbar_focus_callbacks_test.go:10 TestUIUXMobileSearchBarFocusCallbacks` Light390×140 Column内SearchBar(q初"abc"/Placeholder搜/ShowCancel true/Clearable true/OnChange/OnClear/OnCancel/OnFocus/OnBlur计数)与Button外部。Frame两次初始 foci0/blurs0/Focused搜false。Focus搜→foci1/blurs0/Focused true。Click(loc().Clear)→q"" changes1 clears1 cancels0、foci1/blurs0/Focused仍true。Click外部→foci1/blurs1/Focused搜false/Focused外部true；再Focus搜→foci2/blurs1/Focused true。q.Set("xy") Frame后Click CancelSearch→q"" changes前值+1 cancels1、foci2/blurs2/Focused搜false。Advance2ms Frame后foci/blurs仍2/2未聚焦。取消后显式Focus外部→foci2/blurs2不重复、Focused外部true；再Focus搜→foci3/blurs2/Focused true。新测0.00s显示，新+既有SearchBar/Input相关PASS1.049s `.audit/r226-searchbar-focus-formal.log`；完整ant-mobile14.999s PASS、samples/mobile1.508s PASS、docs覆盖6.800s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增SearchBarOnFocus/SearchBarOnBlur；golden1556/16不变、无r226探针。第一次最终全仓全绿（ant25.828s、ant-mobile41.219s、samples44.663s、samples/mobile6.186s、docs/tutorial54.998s、habit-mobile17.144s、gallery10.498s、gallery-mobile6.596s、tools/docsite22.683s等），第二次最终全仓全绿（ant23.691s、ant-mobile37.625s、samples39.837s、samples/mobile3.466s、docs/tutorial49.994s、habit-mobile12.503s、gallery7.748s、gallery-mobile2.226s、tools/docsite18.438s等）。只加两个无参回调（无事件对象）；OnFocus内部focus true后触发，OnBlur实际失焦触发（视觉延迟照旧）。为让取消focus.Set(false)真失焦新增field.FocusBind(focus,true)行为修正；保留KeepFocus按住/清除不blur/外部一次/取消一次不重复。未补autoFocus/onCompositionStart/onCompositionEnd/onSearch(value)/showCancelButton函数/input-without-icon等；不改其它 SearchBar 行为。未测主题模式RTL RM DPR/多SearchBar直接切换或重复Focus同字段/clearOnCancel=false 是否OnBlur/clearable false与onlyShowClearWhenFocus/showCancel false组合/disabled(无Option)/按住取消50ms计数回调(既有hold未开新回调)/输入法窗口失焦OverlayForm/回调内改信号抛错重入/autoFocus/动态Option/键盘读屏焦点语义/动画中间帧。无新截图/golden；旧backlog保留，goal active，审计§234。

### Round 225：ant-mobile SearchBar 补齐 maxLength（新 Option SearchBarMaxLength(n int)；n>0 按字符限制键入/粘贴，<=0 不限制；外部预填不截断；清除/取消/OnChange/OnClear/视觉不变）（2026-12-28，goal round 225）

- **对照/发现**：antd-mobile 5.43.0 search-bar.d.ts SearchBarProps 有 maxLength?:number；search-bar.js:88 将其 maxLength:mergedProps.maxLength 直传内部Input。本地InputMaxLength/TextAreaMaxLength已用field.MaxLength(n)，SearchBar的searchBarConfig此前无maxLength入口（Round211 §219、Round212 §220、Round213 §221、Round221 §229边界均列未补maxLength）。本轮复用既有TextInputElement.MaxLength补上。
- **实现**：`ant-mobile/input.go:358` searchBarConfig.maxLen int；`:366-371` 新 `SearchBarMaxLength(n int)`（对应upstream maxLength）。`:493-500` 在 field:=ui.TextInputBase(query) 的placeholder后若cfg.maxLen>0调用field.MaxLength(cfg.maxLen)；n<=0不调用（不限制，与Input/TextArea >0约定一致）。不改field.Style/清除/取消/焦点/OnChange/OnSubmit/图形布局。只影响输入编辑上限：已有外部/受控query不因构建/键入被截断；超限或正好达上限后键入不改值/不触发OnChange；清除按钮仍可清空之后可再输入。默认/false/0/负值同样不限制静态不变；不改SearchBarOnClear/OnChange/OnCancel/ClearOnCancel/Clearable/焦点延迟等。示例 samples/mobile/demos_more.go:99 SearchBarDemo在OnClear后加SearchBarMaxLength(0)覆盖导出且默认不变。
- **验证/门禁/边界**：`uiux_searchbar_max_length_test.go:10 TestUIUXMobileSearchBarMaxLength` Light390×80 Placeholder搜 ShowCancel(true) OnChange/OnClear计数。空初始未传/0/-2/3四者整图bytes.Equal。max3 Focus后Type("abcd")→q"abc" changes1 clears0；Type("ef")→q"abc" changes1 clears0；清除按钮存在，Click(loc().Clear)→q"" changes2 clears1；再Type("de")→q"de" changes3 clears1。Unicode max3 Type("搜a中文")→q"搜a中" runes3 changes1。max0 Type"abcde"→q"abcde" changes1 clears0；max-2 Type"abcde"→q"abcde"。外部预填max3初值"abcdef"不截断，Focus后Type"x"仍"abcdef" changes0；初值"abc"已上限后Type"d"仍"abc" changes0。新测0.10s，新+既有SearchBar/Input相关PASS1.680s `.audit/r225-searchbar-maxlength-formal.log`；完整ant-mobile25.704s PASS、samples/mobile2.599s PASS、docs覆盖6.435s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增SearchBarMaxLength；golden1556/16不变、无r225探针。第一次最终全仓全绿（ant25.236s、ant-mobile42.318s、samples53.831s、samples/mobile5.731s、docs/tutorial67.616s、habit-mobile18.404s、gallery12.877s、gallery-mobile7.849s、tools/docsite27.055s等），第二次最终全仓全绿（ant24.106s、ant-mobile38.835s、samples46.641s、samples/mobile6.533s、docs/tutorial61.494s、habit-mobile10.873s、gallery10.218s、gallery-mobile3.786s、tools/docsite19.529s等）。只加SearchBarMaxLength(int)：n>0对内部TextInputBase调用MaxLength，<=0不限制；只限编辑不截断程序Set/外部预填，超限后继续键入被拦（需清空回上限以下）；清除/取消/OnChange/OnClear/OnSubmit/焦点/图标/视觉不改。不新增autoFocus/onFocus/onBlur/onCompositionStart/onCompositionEnd/onSearch/showCancelButton函数/input-without-icon等其它props；不改Input/TextArea MaxLength。未测主题模式RTL RM DPR/n=1更大值/emoji组合字素全角零宽计数/粘贴剪切输入法/清除取消失焦多轮边界/外部超限值删回再输入/动态Option/与密码表单集成/长文本窄屏动画。无新截图/golden；旧backlog保留，goal active，审计§233。

### Round 224：ant-mobile List 补齐项级 arrowIcon（新字段 ListItem.ArrowIcon string；非空显示并替换 RightOutline 为自定义 SVG，空串沿用 Arrow/OnClick/默认；无效回落；19DIP Light/槽/禁用不变）（2026-12-28，goal round 224）

- **对照/发现**：antd-mobile 5.43.0 list-item.d.ts ListItemProps 有 arrowIcon?:boolean|ReactNode（arrow已弃用同型）、clickable?:boolean；list-item.js:18-23 计算clickable=props.clickable??!!props.onClick、showArrow=arrow??arrowIcon??clickable，mergeProp(componentConfig.arrowIcon, arrow!==true?arrow:undefined, arrowIcon!==true?arrowIcon:undefined)，showArrow时渲染content-arrow包裹mergedArrowIcon||RightOutline。arrowIcon既控制显隐也可替换图形，默认RightOutline。本轮前本地ListItem已有Title/Description/Extra/Prefix/Arrow/Disabled/OnClick；Arrow||OnClick显示固定IconRightOutline(19DIP Light PaddingStart4 禁用0.4)，无自定义箭头入口。List容器已有ListCard，无列表级全局箭头配置；本轮只补项级图形，不新增clickable prop（本地由OnClick推断）。
- **实现**：`ant-mobile/list.go:30-34` 在Arrow后新增导出字段 `ListItem.ArrowIcon string`（空串未设）；`:189` 显示条件改为 `item.Arrow || item.OnClick != nil || item.ArrowIcon != ""`（非空ArrowIcon本身可显示箭头，对应上游showArrow，invalid非空也显示）；`:194-199` 取arrowIcon:=item.ArrowIcon，parseSVG失败回落IconRightOutline，成功替换，仍Icon(arrowIcon,IconColor(tok.Light),IconSizeDIP(19))；既有Shrink0/PaddingStart(dip4)/禁用0.4不改。不改header/footer/card、行主/描述/extra/prefix几何/颜色、行高/分隔线、按压背景、RoleButton/Focusable/Label/OnClick/EnterSpace/Disabled；不新增ListItem.Clickable或全局arrowIcon Option。示例 samples/mobile/demos_more.go:242 ListDemo首条Arrow:true+OnClick加ArrowIcon:""覆盖新字段且默认右箭头/交互不变。
- **验证/门禁/边界**：`uiux_list_arrow_icon_test.go:10 TestUIUXMobileListArrowIcon` Light360×120 单行Title订单详情 Extra查看 Arrow:true OnClick计数。未传/空串/"not svg"三者整图bytes.Equal；HeartFill不同。默认vs HeartFill差异n=200 bbox(330,17)-(346,33)仅在右侧19DIP箭头槽内；自定义中心(338,25) Light{204,204,204,255}，默认中心{255,255,255,255}空心；槽外(350,20)/(330,50)/(10,5)/(10,20)相等。自定义RoleButton存在，Click("订单详情")成功→OnClick1。仅非空ArrowIcon+Arrow:false+OnClick:nil vs bare整图不同（箭头显形）、Find标题仍found； bare与onlyIcon的AccessByRole RoleButton都false（不自动clickable）。新测0.03s，新+既有List相关PASS1.450s `.audit/r224-list-arrowicon-formal.log`；完整ant-mobile23.009s PASS、samples/mobile2.573s PASS、docs覆盖6.729s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增ListItem.ArrowIcon；golden1556/16不变、无r224探针。第一次最终全仓全绿（ant23.003s、ant-mobile35.657s、samples43.955s、samples/mobile5.408s、docs/tutorial56.836s、habit-mobile9.667s、gallery10.638s、gallery-mobile4.083s、tools/docsite23.418s等），第二次最终全仓全绿（ant24.327s、ant-mobile39.865s、samples49.724s、samples/mobile5.524s、docs/tutorial81.160s、habit-mobile26.407s、gallery6.298s、gallery-mobile2.116s、tools/docsite21.954s等）。只加ListItem.ArrowIcon string（只收SVG源码字符串，不收bool/ReactNode/函数/Element/图片URL）；非空表示用该图形并显示箭头，空串/解析失败回落既有Arrow/OnClick/默认RightOutline。非空ArrowIcon即使Arrow:false OnClick:nil也占箭头槽显示（会挤压Extra布局），但不让行成为RoleButton；不能作arrowIcon=true开关，不能隐藏已有默认箭头。不新增Clickable/arrow别名/全局配置/颜色尺寸位置选项；不改其它字段/交互/keyboard/a11y/CheckList/容器。未测主题模式RTL RM DPR/多行header footer card/禁用行自定义图像素(仅探针看到不同)/invalid+无Arrow无OnClick/长标题Extra截断窄宽/多图非方形SVG/动态字段/Click后状态与键盘激活自定义图/焦点样式/中间帧。无新截图/golden；旧backlog保留，goal active，审计§232。

### Round 223：ant-mobile Rate 补齐 readOnly（新 Option RateReadOnly(bool)；只读时不可点击/拖动/键盘改值但保留 Focusable、ReadOnly 读屏、Range/Value 与正常颜色；disabled 语义不变）（2026-12-28，goal round 223）

- **对照/发现**：antd-mobile 5.43.0 rate.js:15-17 defaultProps readOnly:false/allowClear:true等；:31-32 useDrag回调开头 if(props.readOnly) return 不拖动/点击改值；:66根aria-readonly:props.readOnly（上游根role=radiogroup、星role=radio）；:28-31星加adm-rate-star-readonly类，CSS该规则仅cursor:unset，不改颜色/尺寸/透明。readOnly非颜色/布局变化也非disabled。本地Rate是既有RoleSlider+Range/Value/Step，并扩展OnKey方向键/Home/End/Backspace(clearable)+OnPointer点击拖动；此前只有RateDisabled,无readOnly入口（Round206 RateIcon边界明确未补readOnly）。
- **实现**：`ant-mobile/numeric.go:36` rateConfig.readOnly bool；`:57` 新 `RateReadOnly(bool)`（对应readOnly，默认false）。`:198-199` 仅cfg.readOnly时root.ReadOnly(true)（RoleSlider可访问只读语义）；`:201-203` 非disabled仍root.Focusable()；`:204` 改 `if !cfg.disabled && !cfg.readOnly` 才挂OnKey与OnPointer（点击/拖动/键盘/Backspace清零均不挂）；`:271` 原else改else if cfg.disabled才Disabled(true).DimDisabled(false)。默认false同旧；disabled+readOnly同时ReadOnly/Disabled且不可聚焦。不改颜色/尺寸/半星/图标/Count/AllowHalf/Clearable配置/OnChange/受控信号（程序Set仍更新）；Rate与RateFloat共用rateOf。示例 samples/mobile/demos_official.go:563 RateOfficial整星Rate调用加RateReadOnly(false)覆盖新导出且默认不变。上游Rate根role=radiogroup/星role=radio，本地既有RoleSlider+Focusable/键盘扩展未重构，不声称与radio DOM键盘模型逐项一致。
- **验证/门禁/边界**：`uiux_rate_readonly_test.go:10 TestUIUXMobileRateReadOnly` Light320×120 Count5 AriaLabel评分 整星初值3 Range0..5 Step1 OnChange计数。未传/false/true三者Image.Pix bytes.Equal；默认Access ReadOnly=false Focusable=true Disabled=false Value"3"；true Access ReadOnly=true Focusable=true Disabled=false Value"3" Now3 Max5 Step1。只读Focus成功；Right/Up/Left/Down/Home/End/Backspace逐个后value3 changes0且Access Value/Now仍"3"/3。只读ClickAt(7,15)/(51,15)均不改值；FingerDown(7,15)→FingerMove(95,15)→FingerUp(95,15)仍3 changes0；同拖动默认Rate变4 changes1。只读程序Set(4)后Access Value"4" Now4 changes0。RateFloat 3.5+AllowHalf+readOnly Access ReadOnly=true Focusable=true Disabled=false Value"3.5" Step0.5；Focus成功、Right与点(7,15)后仍3.5 changes0。RateDisabled默认 Access ReadOnly=false Disabled=true Focusable=false；RateDisabled+RateReadOnly Access ReadOnly=true Disabled=true Focusable=false。新测0.01s，新+既有Rate相关PASS1.319s `.audit/r223-rate-readonly-formal.log`；完整ant-mobile22.851s PASS、samples/mobile2.302s PASS、docs覆盖5.470s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增RateReadOnly；golden1556/16不变、无r223探针。第一次最终全仓全绿（ant26.256s、ant-mobile43.862s、samples54.041s、samples/mobile3.975s、docs/tutorial72.197s、habit-mobile20.279s、gallery10.163s、gallery-mobile4.875s、tools/docsite31.094s等），第二次最终全仓全绿（ant27.589s、ant-mobile45.450s、samples49.829s、samples/mobile3.769s、docs/tutorial71.401s、habit-mobile14.941s、gallery8.560s、gallery-mobile3.347s、tools/docsite20.987s等）。只加RateReadOnly(bool)只读交互/读屏开关；true不挂键盘或指针改值（含clearable Backspace/再点清零/拖动），保留ReadOnly语义/Focusable/RangeValueStepNow/当前分值/正常颜色布局/程序Set；不是RateDisabled不设Disabled/不可聚焦。不改RateDisabled路径/RateIcon/半星/Count/AllowHalf/Clearable/OnChange/颜色动画；不新增defaultValue/allowClear别名/inactiveColor/starSize等。未测主题模式RTL RM DPR/Count非5或0/只读AllowHalf更多值拖动Backspace重复点击/clearable false/自定义图只读/焦点悬停过渡/disabled+readOnly点击(仅Access)/动态Option/多实例窄宽/中间帧。无新截图/golden；旧backlog保留，goal active，审计§231。

### Round 222：ant-mobile Stepper 补齐 inputReadOnly（新 Option StepperInputReadOnly(bool)；只读时阻止键入并停用本地键盘步进，+/- 按钮/范围/OnChange/禁用语义保持，静态图不变）（2026-12-28，goal round 222）

- **对照/发现**：antd-mobile 5.43.0 stepper.d.ts BaseStepperProps 有 inputReadOnly?:boolean；stepper.js:197 把它作 readOnly:inputReadOnly 传给内部输入框；上游未绑定方向键步进。本地另有 OnKey ↑/↓/Home/End 步进，inputReadOnly=true 既要真正只读输入框也要停用本地键盘步进。关键实测：ui.TextInput(text) 返回 *ui.TextInputElement（其 ReadOnly 真正设编辑只读并同步辅助技术），先 .Style 后变量静态类型变 ui.Element，其 ReadOnly 只是辅助技术标注、不拦截 Type。初版在 field 上调用 probe 显示 Access.ReadOnly=false 且 Type("9") 使文本"3"→"39"、值→10；保留 TextInputElement 指针并在 .Style 前调用后 Access.ReadOnly=true、Type 无效（值仍3）。最终采用后者。
- **实现**：`ant-mobile/numeric.go:489` stepperConfig.inputReadOnly bool；`:505-510` 新 `StepperInputReadOnly(bool)`（对应 upstream，默认false）。`:672-678` textInput:=ui.TextInput(text)；仅 cfg.inputReadOnly 时 textInput.ReadOnly(true)（真 TextInputElement，阻止编辑/供读屏）；随后 field:=textInput.Style(...)。`:718` OnKey 门禁增 cfg.inputReadOnly（true 不响应↑↓HomeEnd）。仅改输入编辑与本地键盘步进语义：+/- 按钮仍按范围/步长归一 commit、OnChange、同步文本；边界按钮Disabled/整组StepperDisabled淡化不可聚焦/焦点格式/视觉不变。只读静态图不变、仍可聚焦/读屏，与StepperDisabled不同。示例 samples/mobile/demos_official.go:537 StepperOfficial 在Step后加StepperInputReadOnly(false)覆盖新导出且默认不变。
- **验证/门禁/边界**：`uiux_stepper_input_readonly_test.go:10 TestUIUXMobileStepperInputReadOnly` Light320×120 Range(0,10) Step1 AriaLabel数量 初值3 OnChange计数。默认/显式false/true三者Image.Pix bytes.Equal；默认Access.ReadOnly=false；true Access ReadOnly=true Focusable=true Disabled=false Value"3"。只读Focus成功；依次Up/Down/Home/End后value仍3 changes0 text"3"；Type("9")后value3 changes0 fieldValue"3" Access仍ReadOnly=true Value"3"。Click增加3→4 changes1 fieldValue"4"；Click减少4→3 changes2。value.Set(10)后加/减Disabled=true/false；再点增加value10 changes2。readOnly+disabled Access仍找到 ReadOnly=true Disabled=true Focusable=false。新测0.01s，新+既有Stepper相关PASS1.221s `.audit/r222-stepper-readonly-formal.log`；完整ant-mobile22.427s PASS、samples/mobile2.169s PASS、docs覆盖5.619s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增StepperInputReadOnly；golden1556/16不变、无r222探针。第一次最终全仓全绿（ant25.588s、ant-mobile38.869s、samples52.127s、samples/mobile10.686s、docs/tutorial73.978s、habit-mobile24.370s、gallery11.051s、gallery-mobile7.203s、tools/docsite29.655s等），第二次最终全仓全绿（ant29.108s、ant-mobile42.307s、samples50.762s、samples/mobile4.855s、docs/tutorial69.443s、habit-mobile17.528s、gallery7.701s、gallery-mobile2.010s、tools/docsite24.825s等）。只加StepperInputReadOnly(bool)编辑只读开关；true阻止键入/粘贴类文本修改并停用本地↑↓HomeEnd步进，保留+/-按钮/OnChange/范围步长归一/焦点/读屏ReadOnly/静态视觉；不是整组禁用（仍用StepperDisabled）。不新增digits/formatter/parser/allowEmpty/stringMode/onFocus/onBlur/别名等其它props；不改默认false键盘步进、Slider/NumberInput/Rate。未测主题模式RTL RM DPR/不同尺寸宽度/小数负数极大值非有限值/自定义step只读/Set后聚焦显示/粘贴剪切复制输入法长文本/焦点多次切换/readOnly+disabled按钮点击(仅Access)/动态Option/快速点击/窄宽。无新截图/golden；旧backlog保留，goal active，审计§230。

### Round 221：ant-mobile SearchBar 补齐 onClear（新 Option SearchBarOnClear(func())；仅清除按钮点击按 query清空→OnChange→OnClear 触发，取消 clearOnCancel 清空不误触发；默认画面不变）（2026-12-28，goal round 221）

- **对照/发现**：antd-mobile 5.43.0 search-bar.d.ts SearchBarProps Pick<InputProps,...|onClear...> 继承onClear；search-bar.js:103 把 onClear:mergedProps.onClear 直传内部Input。input.js:127-143 清除按钮onClick先setValue('')再onClear（setValue经SearchBar的onChange:setValue触发OnChange），顺序清空→OnChange→OnClear。search-bar.js:60-66 取消按钮 clearOnCancel真时inputRef.current.clear()再blur/onCancel；input.js:31-34 imperative clear只setValue('')不调用onClear。本轮前本地SearchBar配置只有onChange/onSubmit/onCancel，无onClear；Input已Round187 §195补InputOnClear，SearchBar继承入口明确遗漏。本地清除按钮已有，本轮只补回调。
- **实现**：`ant-mobile/input.go:351` searchBarConfig.onClear func()；`:370-376` SearchBarOnChange后新增 `SearchBarOnClear(func())` 无参回调Option。`:567-578` 清除按钮OnClick: query.Set("")→cfg.onChange()→新增if cfg.onClear!=nil调用→既有if wasFocused field.Focus()。OnClear内query.Peek()已空，OnChange先于OnClear；不改清除按钮显示条件/图标/焦点/只读。仅清除按钮点击路径调用：取消clearOnCancel分支不调用；程序Set不调用；clearable=false无按钮无入口。取消仍按clearOnCancel清空/保留+OnChange/OnCancel，nil无回调视觉不变。示例 samples/mobile/demos_more.go:98-99 SearchBarDemo加SearchBarOnClear(nil)覆盖导出且默认画面/交互不变。
- **验证/门禁/边界**：`uiux_searchbar_onclear_test.go:9 TestUIUXMobileSearchBarOnClear` Light390×80 q "abc"/占位"搜"/ShowCancel(true)/OnChange/OnClear/OnCancel计数与顺序，OnClear记录query.Peek。Focus("搜")→Click(loc().Clear)→Frame: query="" changes1 clears1 cancels0 OnClear所见"" 顺序[change clear]、Focused("搜")true、清除按钮消失。q.Set("xy")后clears仍1；再次清除: query="" changes2 clears2 cancels0 顺序长度4仍change→clear。clearOnCancel=true q"abc"→Click CancSearch: query="" changes1 clears0 cancels1；clearOnCancel=false: query"abc" clears0 cancels1。clearable=false: Find Clear不存在、Click错误、程序Set ""再"xyz"、clears0。新测0.01s，新+既有SearchBar/Input相关全部PASS2.479s `.audit/r221-searchbar-onclear-formal.log`；完整ant-mobile28.138s PASS、samples/mobile4.072s PASS、docs覆盖5.620s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增SearchBarOnClear；golden1556/16不变、无r221探针。第一次最终全仓全绿（ant24.152s、ant-mobile35.642s、samples48.614s、samples/mobile4.330s、docs/tutorial65.714s、habit-mobile18.824s、gallery10.683s、gallery-mobile3.849s、tools/docsite23.784s等），第二次最终全仓全绿（ant25.827s、ant-mobile42.311s、samples58.525s、samples/mobile11.162s、docs/tutorial72.086s、habit-mobile18.828s、gallery7.214s、gallery-mobile2.836s、tools/docsite27.850s等）。只加SearchBarOnClear(func())无参回调；只在清除按钮清除点击中且OnChange后触发，此时query已空；不触发于程序Set/取消clearOnCancel清空/clearable=false或按钮不存在。不改OnChange/OnSubmit/OnCancel/clearOnCancel/clearable/onlyShowClearWhenFocus/图标/取消文案/焦点延迟/视觉；不新增onSearch/onFocus/onBlur/onCompositionStart/onCompositionEnd/autoFocus/maxLength/showCancelButton函数等其它SearchBar props；不改InputOnClear/Input清除/TextArea。未测主题模式RTL RM DPR/未聚焦清除/onlyShowClearWhenFocus/ShowCancel(false)两态/禁用/长文本窄宽/输入法/按住清除OnClear时机/快速连续/OnClear内改query异常重入/OnChange nil/不同语言宽度/图标/动画。无新截图/golden；旧backlog保留，goal active，审计§229。

### Round 220：ant-mobile Popup 补齐 closeIcon（新 Option PopupCloseIcon(svg string)；空串/解析失败回落 IconCloseOutline；18DIP Weak、26×26命中区/定位/关闭不变；底部与 Center 生效）（2026-12-28，goal round 220）

- **对照/发现**：antd-mobile 5.43.0 `popup-base-props.d.ts:11` closeIcon?:ReactNode、`:22` showCloseButton?；`popup-base-props.js:2/5/11` 默认 closeIcon=CloseOutline、showCloseButton:false；`popup.js:114-122` 仅 props.showCloseButton 时渲染 anchor.adm-popup-close-icon，子节点 props.closeIcon。本轮前本地已有 PopupShowCloseIcon(bool)，但共享 popupCloseIcon 内固定 Icon(IconCloseOutline,Weak,18DIP)，无自定义入口；helper 被四向 Position 与 CenterPopup 调用。Round219 §227.4 边界列 closeIcon 未新增，本轮补并加指针。
- **实现**：`ant-mobile/popup.go:37` popupConfig.closeIcon string；`:67-71` 新 Option `PopupCloseIcon(svg string)`（只收SVG源码字符串，对应上游 closeIcon）；`:392-396` 共享 helper 的 icon.Children 内 closeIcon:=cfg.closeIcon，parseSVG 校验，空串/解析失败回落IconCloseOutline，仍 `Icon(closeIcon,IconColor(tok.Weak),IconSizeDIP(18))`。仅替换按钮内图形；26×26命中区(18DIP图标+sp4 padding)/距角8DIP(Bottom/Top/Left/Right/Center)/Weak色/Label loc.Close/点击open=false+OnClose不变；仅showCloseIcon真时helper调用，单独设PopupCloseIcon不显示；CenterPopup透传同helper。不改PopupShowMask等。示例 `samples/mobile/demos.go:334` PopupDemo底部Popup在ShowCloseIcon(true)后加 `PopupCloseIcon("")` 覆盖新导出且默认画面/交互不变。
- **验证/门禁/边界**：`uiux_popup_close_icon_test.go:11 TestUIUXMobilePopupCloseIcon` Light390×240 PopupBottom正文Width Fill/Height80居中Text弹层内容，ShowCloseIcon(true)+OnClose计数。默认/空串/"not svg"/HeartFill：前3整图bytes.Equal，HeartFill不同；默认/自定义Find(Close)Rect都{X356 Y168 W26 H26}；差异n193 bbox(361,173)-(376,188)在4px padding后内容区(360..377,172..189)内；自定义中心(370,184){153,153,153,255} Weak、默认同点{255,255,255,255}空心；采样(356,168)/(360,172)/(381,193)/(389,193)/(370,239)相等。自定义RoleButton Close存在、Click成功→open=false OnClose1。未开showCloseIcon默认vs HeartFill整图相等、都无Close角色。CenterPopup默认/HeartFill Rect{X301 Y88 W26 H26}；差异n193 bbox(306,93)-(321,108)；点击→open=false OnClose1。新测0.03s，新+既有Popup相关PASS4.871s `.audit/r220-popup-close-icon-formal.log`；完整ant-mobile21.266s PASS、samples/mobile2.422s PASS、docs覆盖5.693s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增PopupCloseIcon；golden1556/16不变、无r220探针。第一次最终全仓全绿（ant26.130s、ant-mobile42.936s、samples53.605s、samples/mobile8.308s、docs/tutorial71.841s、habit-mobile17.876s、gallery9.714s、gallery-mobile5.177s、tools/docsite27.273s等），第二次最终全仓全绿（ant28.418s、ant-mobile44.007s、samples62.298s、samples/mobile9.084s、docs/tutorial89.286s、habit-mobile25.733s、gallery6.262s、gallery-mobile9.005s、tools/docsite41.517s等）。只加PopupCloseIcon(svg string)替换按钮内图形，只收SVG源码字符串不收任意ReactNode/组件/元素/函数；空串/无效回落；固定Weak/18DIP/既有26×26与位置，不提供颜色尺寸位置或点击回调覆盖；不新增afterClose/afterShow/bodyStyle/bodyClassName/destroyOnClose/disableBodyScroll/forceRender/getContainer/maskStyle/maskClassName/onMaskClick/stopPropagation/onClick等其它props；仅ShowCloseIcon(true)渲染，不改显隐默认或PopupShowMask/Mask/圆角/进场退场/正文/关闭回调。未测主题模式RTL RM DPR/TopLeftRight/其它尺寸高度滚动安全区/图标与内容重叠/与ShowMask false或closeOnSwipe或Dialog组合/动画中间帧退场重开多实例连续点击/键盘读屏焦点/更多解析异常。无新截图/golden；旧backlog保留，goal active，审计§228。

### Round 219：ant-mobile Popup 补齐 mask/showMask（新 Option PopupShowMask(bool)，默认 true；false 不渲染 Mask/遮罩淡入与遮罩点击；本体/位置/圆角/关闭图标/焦点链路不变）（2026-12-28，goal round 219）

- **对照/发现**：antd-mobile 5.43.0 `popup-base-props.d.ts` PopupBaseProps `mask?: boolean`，`popup-base-props.js:10` defaultPopupBaseProps mask:true；`popup.js:78` 用 props.mask && Mask 条件渲染。本轮前本地 popup.go 在 ui.For 当行无条件 `mask := Mask()`，只按 cfg.closeOnMask 决定是否挂点击，无配置/选项关闭遮罩/淡入淡出。CenterPopup 共用 Popup 的 Mask 分支。其它 PopupBase props（afterClose/afterShow/bodyStyle/bodyClassName/destroyOnClose/disableBodyScroll/forceRender/getContainer/maskStyle/maskClassName/onMaskClick/stopPropagation/closeIcon/onClick）不补。
- **实现**：`ant-mobile/popup.go:41` popupConfig.showMask bool；`:50-52` 新 Option `PopupShowMask(bool)`（默认开的开关型，对应上游 mask）；`:117` 初始化 showMask:true；`:176-196` 用 if cfg.showMask 包住整个既有 Mask()/Opacity Animate+Exit/maskSpring/closeOnMask OnClick 块。false 不创建 Mask（无画/淡入淡出/点击）；body 的位置/滑入滑出/圆角/关闭图标/OnClose/closeOnMaskFn/CloseOnSwipe/Modal focus、共享 Mask/MaskColor/MaskOpacity 不改。示例 `samples/mobile/demos.go:333-335` PopupDemo 底部 Popup 加 `PopupShowMask(true)` 覆盖导出，默认画面/交互不变。
- **验证/门禁/边界**：`ant-mobile/uiux_popup_show_mask_test.go:11 TestUIUXMobilePopupShowMask` Light390×240 PopupBottom，正文 Column 宽 Fill 高80 居中 Text弹层内容，三组均 CloseOnMaskClick(true)+OnClose计数。默认 vs 显式true 整图 bytes.Equal；默认 vs false 不同，三者 Find 文本 Rect 全等 `{X:169 Y:191.42114 W:52 H:17.157715}`。默认/false 差异 n=62400 bbox(0,0)-(389,159) 恰上方390×160遮罩区；正文采样(10,160)/(195,160)/(195,200)/(389,239)相等。默认(10,10){115,115,115,255}、false{255,255,255,255}。默认/true 点(20,20)→open=false closed1；false 同点→open=true closed0。false+PopupShowCloseIcon(true) AccessByRole RoleButton loc.Close 找到并点击→open=false closed1；false 正文 ButtonBase弹层按钮点击→contentClicks1 open true；CenterPopup+false→内容显示、(10,10)白底、点(20,20) open true closed0。新测0.05s，新+既有Popup相关PASS5.917s `.audit/r219-popup-show-mask-formal.log`；完整ant-mobile21.873s PASS、samples/mobile2.198s PASS、docs覆盖5.440s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增PopupShowMask；golden1556/16不变、无r219探针。第一次最终全仓全绿（ant24.477s、ant-mobile40.077s、samples53.142s、samples/mobile3.374s、docs/tutorial64.401s、habit-mobile13.199s、gallery11.363s、gallery-mobile5.387s、tools/docsite27.061s等），第二次最终全仓全绿（ant23.986s、ant-mobile37.376s、samples45.587s、samples/mobile3.776s、docs/tutorial61.062s、habit-mobile14.199s、gallery6.414s、gallery-mobile7.038s、tools/docsite23.483s等）。只加遮罩显隐开关；false不创建Mask且非关闭/非切换非模态，Overlay/Modal/焦点管线未改但未测false下焦点陷阱/背景阻断/读屏顺序，仅验原遮罩区点击不关闭、关闭图标/正文按钮可用。未测主题模式RTL RM DPR/其它位置TopLeftRight和尺寸/不同高度滚动安全区/CenterPopup默认与true整图及关闭图标/动画中间帧/退场重开/closeOnSwipe组合/多弹层/MaskColor与false/键盘Esc读屏/背景点击阻断/动态Option。无新截图/golden；旧backlog保留，goal active，审计§227。

### Round 218：ant-mobile Card 补齐 onHeaderClick 与 onBodyClick（新 Option CardOnHeaderClick/CardOnBodyClick；区域回调+手动根回调对齐上游冒泡；footer 只根；旧根行为不变）（2026-12-27，goal round 218）

- **对照/发现**：上游`card.d.ts` onHeaderClick?/onBodyClick?；`card.js` renderHeader div onClick:props.onHeaderClick（title||extra时）、renderBody div onClick:props.onBodyClick（children时）、根div onClick:props.onClick，React 冒泡故 header/body 区域与根都会触发。本轮前本地card.go只支持CardOnClick，header/section无OnClick/区域回调。MyGo OnClick实测不冒泡（probe子Box child=1 root=0），需手动模拟根回调。
- **实现**：`ant-mobile/card.go:25-26` cardConfig.onHeader/onBody func()；`:58-65` 新Option `CardOnHeaderClick(func())`/`CardOnBodyClick(func())`（本地无React event参数）；`:173-180` header.Children后cfg.onHeader非nil挂header.OnClick: cfg.onHeader()再若cfg.onClick非nil调用一次；`:191-198` section.Children(body)后cfg.onBody非nil同样section.OnClick先cfg.onBody()再根cfg.onClick()。根CardOnClick Focusable/RoleButton/OnKey/OnClick/按压态原样；仅区域回调非nil才挂；nil/未传不挂。header按本地title/subtitle/extra任一非空，body仅非nil；footer只走根；不改绘制布局/区域专属焦点键盘role按压；CardIcon/Flush/Background/AriaLabel不改。示例samples/mobile/demos_more.go:314-315 CardDemo加CardOnHeaderClick(nil)/CardOnBodyClick(nil)，nil不挂且视觉交互不变。
- **验证/门禁/边界**：`uiux_card_region_clicks_test.go:9 TestUIUXMobileCardRegionClicks` Light300×180 CardTitle卡片标题/CardFooter页脚文字/body Text卡片正文/CardAriaLabel测试卡；Find可见文字Rect中心ClickAt。区域+根：标题→{header1 root1}、正文→{header1 body1 root2}、页脚→{header1 body1 root3}；区域-only：title header1、body body1、footer不变；root-only：title/body/footer仅root1/2/3。新+既有A11yCardKeyboard/Card/CardExtensions/CardFlushKeepsHeaderFooterPadding/CardFlushClipsFullBleedChild/CardCustomBackgroundPressedDoesNotFlashGray/UIUXMobileCardIcon PASS1.320s `.audit/r218-card-region-clicks-formal.log`；完整ant-mobile14.794s PASS、samples/mobile1.647s PASS、docs覆盖3.558s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增CardOnBodyClick/CardOnHeaderClick；golden1556/16不变、无r218探针。第一次最终全仓全绿（ant25.461s、ant-mobile43.042s、samples51.450s、samples/mobile3.990s、docs/tutorial66.988s、habit-mobile18.002s、gallery9.997s、gallery-mobile4.618s、tools/docsite16.497s等），第二次最终全仓全绿（ant29.362s、ant-mobile45.916s、samples51.369s、samples/mobile6.716s、docs/tutorial60.561s、habit-mobile16.073s、gallery9.908s、gallery-mobile2.601s、tools/docsite21.628s等）。只加两个指针点击回调、不带React事件对象；不新增headerStyle/bodyStyle/className；不改根CardOnClick键盘role按压；未给区域添加焦点/Role/按压；MyGo最近handler不冒泡，body内自有OnClick子控件只命中最内层不调用onBodyClick/根；footer不触发区域。未测主题模式RTL RM DPR/键盘读屏区域/仅subtitle或extra/空body/flush/背景圆角描边组合/长标题换行/连续点击/嵌套交互/事件阻止/pointer按压。无新截图/golden；旧backlog保留，goal active，审计§226。

### Round 217：ant-mobile ImageUploader 补齐 deleteIcon（新 Option ImageUploaderDeleteIcon(svg string)；空串/解析失败回落 IconCloseOutline；仍 TextLightSolid 8DIP 在14×14角标；删除/其它不变）（2026-12-27，goal round 217）

- **对照/发现**：上游`image-uploader.d.ts` deleteIcon?:ReactNode；`image-uploader.js:18-20`默认deleteIcon CloseOutline带cell-delete-icon类，`:176/:202`传props.deleteIcon给PreviewItem，`preview-item.js:45-48`删除角标子节点用之；CSS cell-delete 14×14/rgba(0,0,0,.7)/左下12px圆角/font-size8/白，cell-delete-icon absolute left4 top3。本轮前本地uploader.go rm.Children固定Icon(IconCloseOutline,IconColor(tok.TextLightSolid),IconSizeDIP(8))（旧205行），cfg无deleteIcon入口。
- **实现**：`ant-mobile/uploader.go:43` uploaderConfig.deleteIcon string；`:89-94` 新Option `ImageUploaderDeleteIcon(svg string)`只收SVG字符串；`:212-218` deleteIcon:=cfg.deleteIcon，经parseSVG校验，空串/解析失败回落IconCloseOutline，仍Icon(deleteIcon,IconColor(tok.TextLightSolid),IconSizeDIP(8))。只换角标内图形；不改14×14角标底/黑70%/12px圆角/Label ImageUploaderDelete/OnClick→onRemove/deletable/ImageFit/ShowUpload/遮罩/计数。示例samples/mobile/demos_extra.go:937在ShowUpload(true)后加ImageUploaderDeleteIcon("")且默认画面/行为不变。
- **验证/门禁/边界**：`uiux_imageuploader_delete_icon_test.go:10 TestUIUXMobileImageUploaderDeleteIcon` Light100×100一Item内联SVG80×40上红下蓝：默认vs空串vs"not svg"整图bytes.Equal；HeartFill自定义不同，差异52px bbox(69,3)-(76,10)恰14×14角标内8×8图标区，测试限x69..76/y3..10。默认(73,6)抗锯齿{180,148,148}、自定义纯白{255,255,255}；角标底/缩略图(68,2)/(74,2)/(70,10)/(78,12)/(40,5)/(40,50)相等。AccessByRole delete仍真，Click删除成功OnRemove计数1。新+既有ImageUploader/NilSignal/ButtonAccessibleNames/LatePickCannotExceedMaxCount/Deletable/ImageFit/ShowUpload PASS1.201s `.audit/r217-imageuploader-delete-icon-formal.log`；完整ant-mobile18.286s PASS、samples/mobile1.540s PASS、docs覆盖4.316s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增ImageUploaderDeleteIcon；golden1556/16不变、无r217探针。第一次最终全仓全绿（ant27.601s、ant-mobile42.512s、samples49.013s、samples/mobile2.931s、docs/tutorial67.190s、habit-mobile19.938s、gallery10.994s、gallery-mobile5.673s、tools/docsite21.447s等），第二次最终全仓全绿（ant28.125s、ant-mobile39.886s、samples48.250s、samples/mobile5.160s、docs/tutorial66.264s、habit-mobile19.051s、gallery8.140s、gallery-mobile2.212s、tools/docsite35.970s等）。只加ImageUploaderDeleteIcon(svg string)替换角标图标，只收SVG源码字符串不收任意ReactNode/组件/元素/函数；空串/解析失败回落；固定TextLightSolid/8DIP/既有角标内，不提供颜色尺寸位置覆盖，不改角标底圆角显隐（deletable另见§223）或OnRemove/ImageFit/ShowUpload/上传计数遮罩。未测主题模式RTL RM DPR/其它图标多元素非方形SVG更多解析异常/上传中失败空图叠加/不同角标尺寸/禁用多item/删除后信号更新/网络图。无新截图/golden；旧backlog保留，goal active，审计§225。

### Round 216：ant-mobile ImageUploader 补齐 showUpload（新 Option ImageUploaderShowUpload(bool)；默认 true；false 隐藏未满 maxCount 的添加格/Add 读屏按钮；已选图/删除/遮罩不变）（2026-12-27，goal round 216）

- **对照/发现**：上游`image-uploader.d.ts` showUpload?:boolean；`image-uploader.js:15-29`默认showUpload true等，`:168` showUpload=props.showUpload&&(maxCount===0||value.length+finalTasks.length<maxCount)，`:209-214` upload-button-wrap在false时display none、span role=button aria-label ImageUploader.upload含AddOutline。本轮前本地uploader.go循环固定r*columns<len(list)+1、添加格分支i==len(list)&&len<maxCount（旧128行），无showUpload入口。
- **实现**：`ant-mobile/uploader.go:42` uploaderConfig.showUpload bool；`:82-86` 新Option `ImageUploaderShowUpload(bool)`默认true；`:101` 初始化加showUpload true；`:124-128` Dynamic里slots:=len(list)，仅cfg.showUpload&&len<maxCount时slots++，循环r*columns<slots（旧len+1与maxCount break由slots统一，避免false空行gap）；`:136` 添加格分支加cfg.showUpload门禁。false未满时无添加ButtonBase/IconAddOutline/Add读屏Label/点击Source；满maxCount与默认整图一致；已选图fit/移除Deletable/上传遮罩失败描边/计数删除守卫/source/onChange不改。示例samples/mobile/demos_extra.go:936在Deletable(true)后加ImageUploaderShowUpload(true)且默认画面/行为不变。
- **验证/门禁/边界**：`uiux_imageuploader_show_upload_test.go:10 TestUIUXMobileImageUploaderShowUpload` Light100×100空列表、220×100一图、300×100满maxCount3，内联SVG80×40上红下蓝：空默认vs ShowUpload(true)整图bytes.Equal，false不同；默认添加中心(40,40)非白（探针{153,153,153}）、false白{255,255,255}；Add角色默认有/false无；默认Click Add调Source一次，false Click报错source0。一图：false diff探针6396px bbox(92,0)-(171,79)恰第二格80×80添加格，测试限x92..171/y0..79；默认center(136,40)非白（{153,153,153}）、false白；首图(40,5)/(40,40)/(40,50)、gap(90,40)/(80,40)、空白(200,40)相等；Add角色默认有/false无，false下Delete角色仍在。满maxCount3：默认vs false整图bytes.Equal，Add两者无。新+既有ImageUploader/NilSignal/ButtonAccessibleNames/LatePickCannotExceedMaxCount/Deletable/ImageFit PASS1.241s `.audit/r216-imageuploader-show-upload-formal.log`；完整ant-mobile22.108s PASS、samples/mobile2.129s PASS、docs覆盖5.484s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增ImageUploaderShowUpload；golden1556/16不变、无r216探针。第一次最终全仓全绿（ant20.703s、ant-mobile38.006s、samples44.718s、samples/mobile4.053s、docs/tutorial68.134s、habit-mobile11.915s、gallery6.801s、gallery-mobile2.715s、tools/docsite16.620s等），第二次最终全仓全绿（ant27.673s、ant-mobile42.391s、samples47.197s、samples/mobile4.051s、docs/tutorial65.064s、habit-mobile17.978s、gallery7.679s、gallery-mobile2.515s、tools/docsite23.878s等）。只加ImageUploaderShowUpload(bool)默认true；false仅隐藏未满maxCount时的添加格及其读屏点击，不删已选图、不改maxCount/columns/删除/上传/遮罩/ImageFit；满额与默认同；不加preview/deleteIcon/multiple/accept/capture/beforeUpload/onDelete/onUploadQueueChange/renderItem/showFailed/disableUpload与自定义upload内容。未测主题模式RTL RM DPR/上传中失败格false叠加/多行slots/动态Option/其它入口Source/禁用其它列数尺寸/完整选图追加/网络图。无新截图/golden；旧backlog保留，goal active，审计§224。

### Round 215：ant-mobile ImageUploader 补齐 deletable（新 Option ImageUploaderDeletable(bool)；默认 true；false 不渲染/不可点右上移除角标；onRemove/上传/计数/其它不变）（2026-12-27，goal round 215）

- **对照/发现**：上游`image-uploader.d.ts` deletable?:boolean；`image-uploader.js:15-21`默认deletable true/deleteIcon CloseOutline/showUpload true/multiple false等，`:172-177`PreviewItem接deletable:props.deletable/deleteIcon:props.deleteIcon，`preview-item.js:45-48` return deletable && span.cell-delete。本轮前本地uploader.go uploaderCellBox总渲染rm ButtonBase（旧179行起无cfg门控），uploaderConfig只有maxCount/columns/source/onRemove/onChange/imageFit无deletable入口，行为等始终true。
- **实现**：`ant-mobile/uploader.go:41` uploaderConfig.deletable bool；`:75-79` 新Option `ImageUploaderDeletable(bool)`默认true；`:94` 初始化maxCount9/columns3/imageFit Cover/deletable true；`:185-204` rm ButtonBase/Label/IconCloseOutline/OnClick→onRemove整块包进if cfg.deletable。false不创建移除按钮/图标/读屏节点且无点击路径；true维持原角标、onRemove回调、无障碍名ImageUploaderDelete。缩略图ImageFit/80×80格/add格/上传遮罩/失败描边/守卫/source/onRemove/onChange不改。示例samples/mobile/demos_extra.go:935 ImageUploaderDemo在ImageFitCover后加ImageUploaderDeletable(true)且默认画面/行为不变。
- **验证/门禁/边界**：`uiux_imageuploader_deletable_test.go:10 TestUIUXMobileImageUploaderDeletable` Light100×100一Item内联SVG80×40上红下蓝：未传vs Deletable(true)整图bytes.Equal；false不同，差异172px bbox(66,0)-(79,13)恰为右上14×14角标区，测试限该区。默认(68,2){76,0,0}黑70%压暗红、false纯红{255,0,0}；(40,5)都红、(50,50)都蓝、(90,90)都白。AccessByRole delete默认有/false无、add两者有。默认Click delete removed1；false Click报错（no element labeled 删除图片 among 添加图片）、removed0、items1。新+既有ImageUploader/NilSignal/ButtonAccessibleNames/LatePickCannotExceedMaxCount PASS1.261s `.audit/r215-imageuploader-deletable-formal.log`；完整ant-mobile25.664s PASS、samples/mobile2.294s PASS、docs覆盖6.170s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增ImageUploaderDeletable；golden1556/16不变、无r215探针。第一次最终全仓全绿（ant22.299s、ant-mobile38.666s、samples47.550s、samples/mobile3.576s、docs/tutorial58.194s、habit-mobile15.529s、gallery10.258s、gallery-mobile4.992s、tools/docsite23.499s等），第二次最终全仓全绿（ant25.741s、ant-mobile40.795s、samples45.849s、samples/mobile4.467s、docs/tutorial61.301s、habit-mobile12.426s、gallery8.101s、gallery-mobile3.175s、tools/docsite16.714s等）。只加ImageUploaderDeletable(bool)默认true；false只隐藏角标及点击/读屏，不自动删除item/不回调onRemove onChange；不改上传计数遮罩添加按钮ImageFit几何；不加showUpload/preview/deleteIcon/multiple/accept/capture/beforeUpload/onDelete/onUploadQueueChange/renderItem/showFailed。未测主题模式RTL RM DPR/上传中失败格false叠加/多item隐藏/false下add流程/onRemove改信号/其它状态/网络图。无新截图/golden；旧backlog保留，goal active，审计§223。

### Round 214：ant-mobile ImageUploader 补齐 imageFit（新 Option ImageUploaderImageFit(ImageFitKind)；默认 Cover 保持不变；空串回落 Cover；只改缩略图填充；上传/移除/计数/遮罩不变）（2026-12-27，goal round 214）

- **对照/发现**：上游`image-uploader.d.ts` imageFit?:ImageProps['fit']；`image-uploader.js:23-28`默认imageFit:'cover'（另preview true/showFailed true等），`:170-177`PreviewItem传imageFit:props.imageFit，`preview-item.js:55`Image fit:imageFit。本轮前本地uploader.go uploaderCellBox固定Image(item.URL,ImageFit(ImageFitCover))（旧行165），uploaderConfig仅maxCount/columns/source/onRemove/onChange，无imageFit入口；本地已有五种ImageFitKind。
- **实现**：`ant-mobile/uploader.go:40` uploaderConfig.imageFit ImageFitKind；`:68-72` 新Option `ImageUploaderImageFit(ImageFitKind)`（默认Cover）；`:87` cfg初始化imageFit ImageFitCover；`:96-98` 空串回落Cover；`:175` Image(item.URL,ImageFit(cfg.imageFit))替代常量。只改缩略图fit；80×80格/圆角背景裁切/移除角标/上传遮罩/SpinLoading/文案/maxCount/columns/延迟选图守卫/source/onRemove/onChange不改。示例samples/mobile/demos_extra.go:934 ImageUploaderDemo加ImageUploaderImageFit(ImageFitCover)且默认整图不变。
- **验证/门禁/边界**：`uiux_imageuploader_image_fit_test.go:11 TestUIUXMobileImageUploaderImageFit` Light100×100一Item内联SVG80×40上红下蓝：默认vs空串vs Cover整图bytes.Equal；默认/Cover精确红3019蓝3184铺满80×80，采样(40,5)/(40,35)红、(40,45)/(40,75)蓝；Contain整图不同、红1600蓝1600，y0..19与60..79的(40,5)/(40,15)/(40,65)/(40,75)精确FillContent(245,245,245)，(40,20)/(40,25)/(40,35)红、(40,45)/(40,55)蓝，完整80×40垂直居中；断言计数差>1000。此对称图Fill与Cover同像素未另分；未知枚举走Image fallback未测。新+既有ImageUploader/NilSignal/ButtonAccessibleNames/LatePickCannotExceedMaxCount PASS1.361s `.audit/r214-imageuploader-image-fit-formal.log`；完整ant-mobile22.144s PASS、samples/mobile1.998s PASS、docs覆盖5.193s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增ImageUploaderImageFit；golden1556/16不变、无r214探针。第一次最终全仓全绿（ant22.195s、ant-mobile41.466s、samples49.907s、samples/mobile6.014s、docs/tutorial65.329s、habit-mobile19.362s、gallery8.560s、gallery-mobile3.832s、tools/docsite22.982s等），第二次最终全仓全绿（ant23.114s、ant-mobile38.520s、samples44.677s、samples/mobile5.519s、docs/tutorial59.378s、habit-mobile13.700s、gallery8.626s、gallery-mobile3.955s、tools/docsite18.738s等）。只加ImageUploaderImageFit(kind)缩略图fit；默认Cover/空串回落；不加preview/showUpload/deletable/deleteIcon/multiple/accept/capture/beforeUpload/onDelete/onUploadQueueChange/renderItem/showFailed；不改上传/移除/计数/遮罩/读屏/尺寸布局。未测主题模式RTL RM DPR/其它宽高比及fit差异/上传中失败角标叠加Contain/多列多行不同格尺寸maxCount/远程缓存异步fade/其它SVG。无新截图/golden；旧backlog保留，goal active，审计§222。

### Round 213：ant-mobile SearchBar 补齐 cancelText（新 Option SearchBarCancelText(string)；空串回落当前 Locale 的 CancelSearch；只换取消按钮文案；布局/清空/回调/图标不变）（2026-12-27，goal round 213）

- **对照/发现**：上游`search-bar.d.ts` cancelText?:string；`search-bar.js:23-25`默认cancelText=locale.common.cancel再合并props，`:55-71`取消按钮渲染mergedProps.cancelText，点击仍clearOnCancel→blur→onCancel；`search-bar.css:48-50`取消按钮padding3px12px。本轮前本地input.go取消Children固定ui.Text(loc().CancelSearch)（旧行577），选项无文案入口；与上游默认（本地Locale默认"取消"）一致但不可自定义。
- **实现**：`ant-mobile/input.go:356` searchBarConfig.cancelText string；`:384-388` 新Option `SearchBarCancelText(string)`（空串回落当前Locale CancelSearch）；`:584-588` cancelText:=cfg.cancelText为空取loc().CancelSearch，再ui.Text(cancelText).Style(...)。只换文字：旧TextColor(tok.Text)/FontSize(tok.FontSize9)/LineHeight1.4/SingleLine、ButtonBase padding/按压背景/KeepFocus/焦点延迟/clearOnCancel/清空/回调顺序/搜索图标不改。示例samples/mobile/demos_more.go:97加SearchBarCancelText(DefaultLocale().CancelSearch)（默认"取消"）且默认画面/行为不变。
- **验证/门禁/边界**：`uiux_searchbar_cancel_text_test.go:10 TestUIUXMobileSearchBarCancelText` Light390×80 q="abc" Placeholder搜 ShowCancel(true) Focus搜：DefaultLocale().CancelSearch="取消"；空串==默认、显式默认==默认整图bytes.Equal；"返回"不同（探针差401px bbox(344,9)-(377,24)），测试限x≥300/≤389、y0..31右侧取消按钮区；Click("返回")成功→query ""、OnCancel计数1（默认clearOnCancel true）。新+既有SearchBarClearAndCancelTriggerOnChange/SearchBar/SearchBarHoldClearAndCancel/SearchBarClearVisible/SearchBarSearchIcon/SearchBarClearOnCancel PASS1.479s `.audit/r213-searchbar-cancel-text-formal.log`；完整ant-mobile22.612s PASS、samples/mobile2.290s PASS、docs覆盖5.776s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增SearchBarCancelText；golden1556/16不变、无r213探针。第一次最终全仓全绿（ant25.907s、ant-mobile43.456s、samples51.847s、samples/mobile11.034s、docs/tutorial72.152s、habit-mobile25.400s、gallery10.760s、gallery-mobile7.570s、tools/docsite29.715s等），第二次最终全仓全绿（ant23.772s、ant-mobile39.035s、samples47.131s、samples/mobile5.706s、docs/tutorial59.828s、habit-mobile12.519s、gallery8.081s、gallery-mobile2.696s、tools/docsite21.186s等）。只加SearchBarCancelText(string)可见文案；空串回落Locale不能强制空白；不改颜色字号内边距单行/清空失焦回调时机/clearOnCancel/清除图标；不加maxLength/onSearch/showCancelButton函数；未接入其它控件；构建时取值不跟运行中Locale切换。未测主题模式RTL RM DPR/自定义Locale/长文案窄宽裁切换行/空白/自定义文案下false禁用失焦hold/多次点击/其它宽度语言。无新截图/golden；旧backlog保留，goal active，审计§221。

### Round 212：ant-mobile SearchBar 补齐 clearOnCancel（新 Option SearchBarClearOnCancel(bool)；默认 true 保持取消清空；false 保留 query/不触发清空 OnChange，仍失焦并回调 OnCancel；清除按钮等其它路径不变）（2026-12-27，goal round 212）

- **对照/发现**：上游`search-bar.d.ts` clearOnCancel?:boolean；`search-bar.js:11-17`默认clearable true/onlyShowClearWhenFocus false/showCancelButton false/defaultValue ""/clearOnCancel true，`:60-66`取消onClick若clearOnCancel则inputRef.clear()随后blur再onCancel，`:68-70`mousedown preventDefault。本轮前本地input.go取消OnClick无条件query.Set("")/有内容触发onChange/focus.Set(false)/onCancel，与上游默认一致（既有TestSearchBar/ClearAndCancelTriggerOnChange已断言）但无关闭开关。
- **实现**：`ant-mobile/input.go:355` searchBarConfig.clearOnCancel bool；`:383-388` 新Option `SearchBarClearOnCancel(bool)`（默认true）；`:420` cfg初始化clearable true/clearOnCancel true；`:373`修正OnCancel godoc；`:584-596`取消OnClick仅cfg.clearOnCancel时执行cleared检查/query.Set("")/onChange，之后始终focus.Set(false)+onCancel。false保留query/不触发清空OnChange但仍失焦/OnCancel；清除按钮及query清空/onChange/焦点保留路径不改。示例samples/mobile/demos_more.go:97在SearchBarSearchIcon("")后加SearchBarClearOnCancel(true)且默认画面/行为不变。
- **验证/门禁/边界**：`uiux_searchbar_clear_on_cancel_test.go:9 TestUIUXMobileSearchBarClearOnCancel` 390×80 Light q="abc" Placeholder搜 ShowCancel(true)：显式true Focus搜+Click Cancel→query "" changes1 cancels1；false同场景→query "abc" changes0 cancels1；再Focus搜+Click Clear→query "" changes1 cancels1。新+既有SearchBarClearAndCancelTriggerOnChange/SearchBar/SearchBarHoldClearAndCancel/SearchBarClearVisible/SearchBarSearchIcon PASS1.543s `.audit/r212-searchbar-clear-on-cancel-formal.log`；完整ant-mobile24.495s PASS、samples/mobile3.247s PASS、docs覆盖5.454s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增SearchBarClearOnCancel；golden1556/16不变、无r212探针。本轮不改绘制无像素穿越断言。第一次最终全仓全绿（ant26.830s、ant-mobile44.402s、samples56.891s、samples/mobile6.458s、docs/tutorial76.936s、habit-mobile24.203s、gallery15.198s、gallery-mobile4.470s、tools/docsite27.689s等），第二次最终全仓全绿（ant30.647s、ant-mobile47.560s、samples55.342s、samples/mobile10.063s、docs/tutorial72.021s、habit-mobile14.642s、gallery10.298s、gallery-mobile2.483s、tools/docsite28.209s等）。只加SearchBarClearOnCancel(bool)默认true；不改clearable/onlyShowClearWhenFocus/清除按钮/输入提交/焦点延迟/图标样式；false取消保留query失焦并OnCancel，不触发清空OnChange；不加cancelText/maxLength/onSearch/showCancelButton函数。未测主题模式RTL RM DPR/空查询false/按住false/组合开关/禁用/OnCancel改信号/连续取消/其它宽度语言。无新截图/golden；旧backlog保留，goal active，审计§220。

### Round 211：ant-mobile SearchBar 补齐自定义搜索图标（新 Option SearchBarSearchIcon(svg string)；空串/解析失败回落 IconSearchOutline；仍 Light 色/FontSize(8) 尺寸与左侧位置；清除/取消/输入不变）（2026-12-27，goal round 211）

- **对照/发现**：上游`search-bar.d.ts` searchIcon?:ReactNode（icon为弃用别名）；`search-bar.js:1`默认SearchOutline，`:14-16`showCancelButton false/clearOnCancel true，`:24`cancelText locale.common.cancel，`:26`mergeProp(SearchOutline,componentConfig.searchIcon,props.icon,props.searchIcon)，`:79-81`图标容器input-box-icon包searchIcon，`:84`无图标input-without-icon；`search-bar.css:23-26`容器flex:none/color Light/font-size8。本轮前本地input.go SearchBar固定Icon(IconSearchOutline,IconColor(tok.Light),IconSizeDIP(tok.FontSize(8)))（旧448行），选项无图标入口。
- **实现**：`ant-mobile/input.go:354` searchBarConfig.searchIcon string；`:394-399` 新Option `SearchBarSearchIcon(svg string)`（只收SVG源码字符串）；`:456-460` 取cfg.searchIcon，parseSVG通过才替换，否则（空串/解析失败）回落IconSearchOutline；仍Icon(searchIcon,IconColor(tok.Light),IconSizeDIP(tok.FontSize(8)))。不改32px高/圆角边框焦点/内边距/输入field/清除取消按钮/焦点延迟/query与回调/读屏；空串仍显示内置图标不隐藏。示例samples/mobile/demos_more.go:96-97加SearchBarSearchIcon("")且默认整图不变。
- **验证/门禁/边界**：`uiux_searchbar_search_icon_test.go:11 TestUIUXMobileSearchBarSearchIcon` Light300×60 q="hello" Placeholder搜索商品：默认vs空串vs"not svg"整图bytes.Equal；HeartFill不同，差异161px bbox(10,9)-(23,22)，测试限x≤32/y≤31左侧图标区；(50,16)/(250,16)两图仍FillContent。图标区x0..35/y0..32精确Light：默认1→自定义94；p(16,12)默认FillContent{245,245,245}→Light{204,204,204}；自定义比默认多>60。自定义下Click(loc().Clear)成功查询hello→空且图变。新+既有SearchBarClearAndCancelTriggerOnChange/SearchBar/SearchBarHoldClearAndCancel/SearchBarClearVisible PASS1.264s `.audit/r211-searchbar-search-icon-formal.log`；完整ant-mobile26.257s PASS、samples/mobile2.194s PASS、docs覆盖5.947s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增SearchBarSearchIcon；golden1556/16不变、无r211探针。第一次最终全仓全绿（ant25.931s、ant-mobile43.458s、samples48.444s、samples/mobile6.340s、docs/tutorial73.040s、habit-mobile17.079s、gallery10.297s、gallery-mobile4.667s、tools/docsite25.671s等），第二次最终全仓全绿（ant29.031s、ant-mobile42.929s、samples51.731s、samples/mobile7.168s、docs/tutorial73.637s、habit-mobile19.514s、gallery10.338s、gallery-mobile4.607s、tools/docsite29.122s等）。只加SearchBarSearchIcon(svg string)替换左侧图标，仅SVG字符串不收任意ReactNode/组件/函数，不提供隐藏图标/无图标padding分支/颜色尺寸覆盖/cancelText/clearOnCancel/showCancelButton函数/maxLength/onSearch；未接入控件其它处。未测主题模式RTL RM DPR/不同placeholder与宽度/取消焦点禁用状态/长文本/其它图标动画SVG解析异常。无新截图/golden；旧backlog保留，goal active，审计§219。

### Round 210：ant-mobile Slider 补齐 fill-color（新 Option SliderFillColor(s.Color)；默认 Primary；同步填充/激活刻度/thumb 图标；零色回落；禁用叠层/几何/交互不变）（2026-12-27，goal round 210）

- **对照/发现**：上游`slider.css:2`根--fill-color默认primary；`:23` fill背景、`:41` active tick背景用fill-color，`:52` thumb的color用fill-color，`thumb-icon.js`的g<fill:currentColor>与`thumb.js:48-53`默认ThumbIcon继承它；fill/active tick禁用白.6叠层与thumb-icon禁用opacity.4已有基准。本轮前本地numeric.go fill/激活刻度/thumb icon三处均tok.Primary，无颜色入口（§217边界已记fill-color待补）。
- **实现**：`ant-mobile/numeric.go:330` sliderConfig.fillColor s.Color；`:355-357` 新Option `SliderFillColor(s.Color)`（对应--fill-color，零值回落Primary）；`:378-381` tok回退后零值取tok.Primary，后传生效；`:426` fill用fillColor、`:438` 激活刻度用fillColor、`:455-457` thumb图标用fillColor且disabled为fillColor.Alpha(.4)。轨道/未激活刻度仍tok.FillContent；禁用白.6叠层、几何3px轨道/7px刻度/28px thumb、ticks守卫、SliderBase Step吸附拖动键盘信号读屏不改。示例samples/mobile/demos_official.go:511加SliderFillColor(Light().Primary)（下一行SliderTicks(false)）且默认整图不变。
- **验证/门禁/边界**：`uiux_slider_fill_color_test.go:11 TestUIUXMobileSliderFillColor` Light300×60 Range0..20 Step5 Ticks(true)值10：未传vs SliderFillColor(Light.Primary) vs零值整图bytes.Equal；默认精确Primary426。红s.RGB(255,0,0) Primary0/red426=默认Primary数；fill(30,14)/激活刻度(82,12)/图标(150,10)精确红，未激活刻度(218,12)/(286,12)仍FillContent（探针另(150,12)红，边(150,9)/(150,20){255,53,53}）。无ticks红：Primary0/red393，fill/icon红，p82无红。红后蓝 red0/blue426且fill/tick/icon蓝。禁用红：red0/Primary0，fill/激活刻度/icon均(255,153,153)，未激活刻度FillContent。红色ClickAt(250,18)值10→15，刻度15变红、刻度20仍Fill。新+既有SliderTicks/A11yKeyboard/Stepper/NilSignal PASS1.951s `.audit/r210-slider-fill-color-formal.log`；完整ant-mobile38.267s PASS、samples/mobile3.957s PASS、docs覆盖7.790s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增SliderFillColor；golden1556/16不变、无r210探针。第一次最终全仓全绿（ant29.165s、ant-mobile50.768s、samples77.131s、samples/mobile4.484s、docs/tutorial88.459s、habit-mobile19.065s、gallery13.907s、gallery-mobile7.660s、tools/docsite28.725s等），第二次最终全仓全绿（ant30.726s、ant-mobile45.461s、samples49.168s、samples/mobile4.662s、docs/tutorial75.969s、habit-mobile18.742s、gallery9.335s、gallery-mobile2.834s、tools/docsite29.390s等）。只加SliderFillColor(s.Color)替换填充/激活刻度/thumb图标三处Primary；不加自定义thumb icon/popover/residentPopover/marks文字/onAfterChange/双柄range；不改轨道/未激活刻度/禁用层；零色回落、后传生效；不收CSS字符串/渐变，未单独校验alpha（带alpha与白层/Alpha(.4)叠加未测）。未测主题模式RTL RM DPR/其它颜色带alpha/其它宽度区间步长值/无ticks点击键盘/禁用交互/连续拖动/动态主题。无新截图/golden；旧backlog保留，goal active，审计§218。

### Round 209：ant-mobile Slider 补齐 ticks 刻度点（新 Option SliderTicks(bool)；默认 false；7px 圆点含端点、≤当前值 Primary/其余 FillContent；禁用淡化；交互不变）（2026-12-27，goal round 209）

- **对照/发现**：上游`slider.d.ts` ticks?:boolean；`slider.js:14-19`默认min0/max100/step1/ticks false/range false/disabled false，`:77-89` ticks时min每次加step到≤max含端点，`:91-93`显示刻度时值只能落点上，`:178-183`lowerBound/upperBound传[值0,值1]；`ticks.js`位置abs(point-min)/range、激活point≤upperBound且≥lowerBound（单值即≤当前值）；`slider.css` ticks绝对透明高3，tick top-2宽高7 margin-left-3 FillContent圆角50%，active用fill色，disabled active::after白.6叠层，thumb在上。本轮前本地numeric.go Slider仅Range/Step/Disabled/OnChange/AriaLabel，自绘轨道/填充/手柄无刻度入口。
- **实现**：`ant-mobile/numeric.go:329` sliderConfig.ticks bool；`:352` 新Option `SliderTicks(bool)`默认false；`:377-386` 构建期预计算tick{value,pos}，仅cfg.ticks&&hi>lo&&step>0且lo/hi有限；count=floor((hi-lo)/step+1e-9)且0≤count≤1000时生成lo+i*step至多1001点；无效不显示避免step≤0死循环/爆炸。`:422-435` 在fill+禁用白层之后thumb之前画7×7圆点半径3.5，中心x0+w*pos、y=trackY+trackH/2；未激活FillContent，t.value≤value.Peek()激活Primary，disabled且激活再叠pureWhite.Alpha(.6)。不改轨道/填充/手柄几何阴影/icon/滑块Step吸附拖动键盘信号读屏；本地本按正Step吸附所以仅增可见点。示例demos_official.go:511加SliderTicks(false)覆盖且默认整图不变。
- **验证/门禁/边界**：`uiux_slider_ticks_test.go:11 TestUIUXMobileSliderTicks` Light300×60 Range0..20 Step5：默认vs Ticks(false)整图bytes.Equal，Ticks(true)不同（探针差121px）；中心x=14/82/150/218/286 y12在轨道外。值10刻度0/5精确Primary(22,119,255)、15/20精确FillContent(245,245,245)；值0仅刻度0激活，值20刻度5/15/20激活；值10刻度10位于thumb下未单独断言。禁用精确Primary总数0，激活刻度(82,12){162,201,255}提亮、未激活(218,12)仍FillContent。点击(250,18)10→15且刻度15变Primary/20仍Fill；Focus后Home→0刻度5回Fill，Right→5刻度5变Primary/15仍Fill。新+既有SliderA11yKeyboard/Stepper/NilSignal PASS1.222s `.audit/r209-slider-ticks-formal.log`；完整ant-mobile18.135s PASS、samples/mobile2.864s PASS、docs覆盖4.638s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增SliderTicks；golden1556/16不变、无r209探针。第一次最终全仓全绿（ant27.660s、ant-mobile42.285s、samples50.262s、samples/mobile3.663s、docs/tutorial63.740s、habit-mobile15.573s、gallery11.941s、gallery-mobile6.963s、tools/docsite21.812s等），第二次最终全仓全绿（ant29.372s、ant-mobile45.141s、samples58.125s、samples/mobile6.503s、docs/tutorial69.224s、habit-mobile16.454s、gallery9.214s、gallery-mobile4.833s、tools/docsite23.880s等）。只加SliderTicks(bool)，不加marks/文字/popover/residentPopover/icon/fill-color/onAfterChange，不提供双柄range；仅视觉，本地Step吸附不变；无效step/区间或超1000段静默不显示，未优化极密点性能。未测主题模式RTL RM DPR/其它区间步长小数/非有限越界值/守卫分支/禁用交互/连续拖动/重叠各种位置。无新截图/golden；旧backlog保留，goal active，审计§217。

### Round 208：ant-mobile ProgressCircle 补齐 track-color 与 track-width（新 Option ProgressCircleTrackColor(s.Color) / ProgressCircleTrackWidthDIP(float32)；默认 Border/3；同一线宽调半径/弧；不改颜色动画信号）（2026-12-27，goal round 208）

- **对照/发现**：上游`progress-circle.d.ts` NativeProps公开--size/--track-width/--track-color/--fill-color；CSS `:3-6` track-width默认3px/size50/track-color默认Border/fill主色，`:9` radius=size/2-track-width/2，`:19-21` track/fill stroke-width均用track-width，`:28-33`轨道stroke=track-color/fill=fill-color并保留.35s dashoffset圆头。本轮前本地仅SizeDIP/Color，stroke固定3、轨道固定tok.Border，无入口。
- **实现**：`ant-mobile/progress.go:220-221` progressCircleConfig增trackColor s.Color/trackWidthDIP float32；`:234-236` `ProgressCircleTrackColor(s.Color)`；`:239-242` `ProgressCircleTrackWidthDIP(float32)`（裸DIP默认3）；`:253`默认trackWidthDIP3；`:264` stroke:=cfg.trackWidthDIP替代常量；`:284-288`轨道color零值回落tok.Border否则cfg.trackColor，p.StrokePath(&track,stroke,trackColor)。同stroke用于半径r.W/2-stroke/2、arcPath inset stroke/2与StrokePath宽度，轨道/填充半径宽度同步；cfg.color默认Primary、350ms动画/sanitizePercent/圆头/尺寸/信号不改。示例demos.go:294显式TrackColor(Light.Border)+TrackWidthDIP(3)且默认整图不变。
- **验证/门禁/边界**：`uiux_progress_circle_track_test.go:11 TestUIUXMobileProgressCircleTrackOptions` Light60×60直径50：未传vs显式默认整图bytes.Equal；零值色=默认。默认Border>0无Red；红轨宽3 Border0/Red276。红轨宽3→5 Red276→548>1.5倍，红像素bbox同(1,1)-(48,48)在外边界内；即内半径调整向内加厚。p50红轨宽5+Color蓝=Red252/Blue310且无Border。新+既有ProgressCircle/ProgressBar/Rounded/TextFormat/StateMotionActivation(含Progress动效)PASS formal1.299s `.audit/r208-progresscircle-track-formal.log`；完整ant-mobile23.781s PASS、samples/mobile3.431s PASS、docs覆盖7.594s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增两Option；golden1556/16不变、无r208探针。第一次最终全仓全绿（ant21.176s、ant-mobile42.375s、samples43.844s、samples/mobile4.040s、docs/tutorial55.959s、habit-mobile11.342s、gallery9.196s、gallery-mobile4.154s、tools/docsite15.908s等），第二次最终全仓全绿（ant26.307s、ant-mobile38.629s、samples45.485s、samples/mobile4.633s、docs/tutorial55.528s、habit-mobile16.031s、gallery9.891s、gallery-mobile4.293s、tools/docsite19.094s等）。只增两Option（裸DIP浮点，不收CSS单位/百分比/响应式），无新fill-color入口(已有ProgressCircleColor)，不改SizeDIP/颜色动画信号/默认3；零色回落Border；未保护0/负值/超过半径尺寸的线宽，不提供虚线/条纹/渐变/额外文字。未测主题模式RTL RM DPR/透明轨/其它百分比尺寸线宽/自定义宽动画中间帧/动态重建/极端宽/p100圆头端点；仅Light直径50 p0/p50宽3/5红蓝与色值。无新截图/golden。旧backlog保留，goal active，审计§216。

### Round 207：ant-mobile Rate 补齐自定义 character 图形（新 Option RateIcon(svg string)；空串/无效SVG回落默认星；24×24居中、保留半星/颜色/300ms动效/交互）（2026-12-27，goal round 207）

- **对照/发现**：上游`rate.d.ts` character?:ReactNode；`rate.js:11-14`默认count5/allowHalf false/character Star/defaultValue0，`:22-33`每颗渲染props.character；`rate.css` .adm-rate-star padding .125em、font/line-height24、inactive色、transition all .3s、active黄，half绝对定位width50%左裁剪。本轮前本地numeric.go固定rateStarSVG42×40、Size24/Pad3/内容宽25.2/星盒31.2/半星layer15.6、Option无图形入口。
- **实现**：`ant-mobile/numeric.go:38` rateConfig.icon string；`:63`新Option `RateIcon(svg string)`（对应character，只收SVG字符串）；`:116-122`默认starSVG/starImgW25.2/starPadX3，cfg.icon非空且parseSVG成功则换成该SVG并令内容宽24、starPadX=(31.2-24)/2=3.6；空串/解析失败保持默认。`:281-295`半星layer仍宽15.6左裁剪，Padding(top3,right0,bottom3,left starPadX)，整星Padding(3,starPadX)，Image Width(starImgW)×Height24；默认starPadX3/宽25.2同原，自定义方形24居中（左右3.6），半星15.6-3.6=12即半图。保留Yellow/Border/Colors300ms动画/计数/半星裁剪/156×30布局/点击键盘读屏；未加inactiveIcon或颜色尺寸选项。示例demos_official.go:560整星Rate加RateIcon("")覆盖且默认整图不变。
- **验证/门禁/边界**：`uiux_rate_icon_test.go:11 TestUIUXMobileRateIcon` Light200×60 Count5：默认vs空串、无效"not svg"vs默认均整图bytes.Equal；HeartFill图不同、探针差异1124像素bbox3,3–152,26全在156×30星区。int3 Yellow/Border>0，int0 Yellow0/Border1230，int5 Yellow1230/Border0；RateFloat2.5 AllowHalf第三颗左x66..78/y3..27 Yellow123、右x79..90 Border107且Yellow0；自定义int0 ClickAt(7,15)→1。新+既有TestRate*及TestUIUXMobileStateMotionActivation(含Rate动效) PASS formal0.384s `.audit/r207-rate-icon-formal.log`；完整ant-mobile24.883s PASS、samples/mobile2.283s PASS、docs覆盖5.840s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增RateIcon；golden1556/16不变、无r207探针。第一次最终全仓全绿（ant29.399s、ant-mobile39.812s、samples54.004s、samples/mobile4.024s、docs/tutorial71.983s、habit-mobile19.409s、gallery13.545s、gallery-mobile8.180s、tools/docsite26.466s等），第二次最终全仓全绿（ant24.929s、ant-mobile40.882s、samples45.118s、samples/mobile6.335s、docs/tutorial56.261s、habit-mobile12.491s、gallery9.073s、gallery-mobile3.064s、tools/docsite22.751s等）。只加RateIcon(svg string)，仅SVG源码字符串不收任意ReactNode/Element/文字emoji/多元素，不提供inactiveIcon/颜色尺寸间距/CSS变量，不补readOnly；空串/解析失败回落；固定24×24居中31.2盒并沿用状态色半星动画交互，非方形SVG缩放未验。未测暗色紧凑高对比主题token变化RTL RM DPR/Count非5或0/更多分值/动态换图标（静态）/AllowHalf自定义点击键盘/禁用像素/中间帧/其它图标/非方形/解析异常。无新截图/golden。旧backlog保留，goal active，审计§215。

### Round 206：ant-mobile Mask 补齐自定义遮罩颜色（新 Option MaskColor(s.Color)；默认黑；颜色 alpha×MaskOpacity；保留覆盖/点击/回调）（2026-12-27，goal round 206）

- **对照/发现**：上游`mask.d.ts` color?:'white'|'black'|(string&{})、opacity?:'default'|'thin'|'thick'|number；`mask.js:12-16` opacityRecord default .55/thin .35/thick .75，`:17-20` colorRecord black 0,0,0/white255，`:21-30` default black/default opacity，`:38-43`命中colorRecord则rgba(rgb,opacity)，否则原样color。本轮前本地mask.go仅Opacity/OnClick，Draw固定overlayBlack(op)只能黑遮罩；数值Opacity可表达三档但无颜色入口。
- **实现**：`ant-mobile/mask.go:19` maskConfig.color s.Color（零值未设默认黑）；`:31`新Option `MaskColor(color s.Color)`只写字段后传生效；`:61-63`仍先overlayBlack(op)，cfg.color非零时改cfg.color.Alpha(op)。MyGo Color.Alpha为乘现有alpha，故颜色自身alpha×MaskOpacity（默认.55），MaskOpacity(0)仍全透明。默认黑/覆盖范围/点击拦截/MaskOnClick/opacitySet/其它组件使用不改。示例demos_extra.go:1053 MaskDemo显式MaskColor(s.RGB(0,0,0))与默认同图。
- **验证/门禁/边界**：`uiux_mask_color_test.go:11 TestUIUXMobileMaskColor` 200×200默认白底Overlay：默认/显式黑/零值整图bytes.Equal；红→黑=显式黑。红色中心R≥240且>默认黑R+100，G/B与默认黑±1；s.RGBA(red,.5)中心R≥240、G>默认G+40、G/B与MaskOpacity(.275)黑±1；红+Opacity(.2)的R≥240/>黑R+30/G差≤1；红+Opacity(0)整图=无色Opacity(0)；红+OnClick Press/Release clicked=1。新+既有Mask测试PASS1.290s `.audit/r206-mask-color-formal.log`；既有Mask/Overlay组PASS1.022s `.audit/r206-mask-existing.log`；完整ant-mobile23.048s PASS、samples/mobile1.915s PASS、docs覆盖4.022s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增MaskColor；golden1556/16不变、无r206探针。第一次最终全仓全绿（ant26.320s、ant-mobile40.395s、samples47.126s、samples/mobile3.132s、docs/tutorial63.504s、habit-mobile17.551s、gallery13.511s、gallery-mobile2.377s、tools/docsite22.563s等），第二次最终全仓全绿（ant25.417s、ant-mobile39.505s、samples52.223s、samples/mobile6.610s、docs/tutorial71.546s、habit-mobile19.469s、gallery10.393s、gallery-mobile8.097s、tools/docsite28.262s等）。只加MaskColor(s.Color)，不收任意CSS颜色字符串/渐变滤镜，白可s.RGB(255,255,255)，颜色alpha乘MaskOpacity；不加default/thin/thick命名枚举，不改默认黑/覆盖点击/回调/opacitySet；静态Mask的visible/动画/afterShow afterClose/children/destroyOnClose与Popup Dialog遮罩色集成未做。未测暗色紧凑高对比自定义主题token/Palette未解析色/RTL RM DPR/不同底色图片背景/白遮罩单独/极值alpha/多罩叠加/Popup Dialog内MaskColor/键盘读屏。无新截图/golden。旧backlog保留，goal active，审计§214。

### Round 205：ant-mobile Steps 补齐每步自定义节点图标（新字段 Step.Icon string；空串保留8px圆点；非空18×18沿用 wait/process/finish/error 状态色与水平/纵向布局）（2026-12-27，goal round 205）

- **对照/发现**：上游`steps/step.d.ts` StepProps.icon?:ReactNode；`steps.js` defaultIcon=span.adm-step-icon-dot，按index/current与child.status决定wait/finish/process，`icon=child.icon??defaultIcon`传入Step，自定义图标替换圆点；`step.js`渲染在indicator.icon-container。`steps.css`: icon-container色--icon-color（wait Border/process finish Primary/error Danger，`:27-49`），`.adm-steps` --icon-size:18px（`:55`），水平居中（`:78-82`），纵向上距title-font-size*1.5/2（`:114-118`）。本轮前本地Step仅Title/Description/Status，两方向固定8px圆点，无自定义图标。
- **实现**：`ant-mobile/steps.go:23-25` Step末尾新增导出字段 `Icon string`；横向`:120-129`非空时indicator中心放绝对18×18盒（Left50%、Top3、TranslatePercent(-50,0)、Align/Justify Center）内绘Icon(items[idx].Icon,IconColor(dotColor),IconSizeDIP(18))，空串保留原Top8/Radius4的8px圆点；纵向`:257-266`同盒Left dip12/Top dip9_75-dip18/2=0.75替换原Top5.75圆点。dotColor仍按既有状态wait Border/process finish Primary/error Danger；状态线/标题/current信号/OnChange/读屏/布局不改，不新增Option。示例demos_official.go:318 StepsOfficial第一步显式Icon:""覆盖且默认视觉不变。
- **验证/门禁/边界**：`uiux_steps_icon_test.go:11 TestUIUXMobileStepIcon` Light390×240 current1四步已完成/进行中/待处理/出错了(末项error)：零值Icon与显式空串两方向整图bytes.Equal；全设IconCheckCircleFill后两方向图不同、各标题Rect相等；水平差异仅标题中心x±12且y<标题顶部（四步223/222/203/231，总879 bbox40,11–349,28），纵向x16..39且标题行y±12（223/225/206/231，总885 bbox19,9–36,156）；区域内finish/process有Primary、wait有Border、error有Danger且无Primary、非error无Danger；整图精确色计数增加（水平primary227→459 border219→331 danger111→227；纵向primary175→403 border111→220 danger112→228）。新+既有A11yStepsOnChange/TestSteps/TestStepsNilSignal PASS1.083s `.audit/r205-steps-icon-formal.log`；完整ant-mobile19.949s PASS、samples/mobile2.077s PASS、docs覆盖5.734s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增Step.Icon；golden1556/16不变、无r205探针。第一次最终全仓全绿（ant21.890s、ant-mobile40.331s、samples50.104s、samples/mobile4.889s、docs/tutorial71.220s、habit-mobile14.301s、gallery9.082s、gallery-mobile5.291s、tools/docsite16.741s等），第二次最终全仓全绿（ant30.843s、ant-mobile45.537s、samples55.826s、samples/mobile6.213s、docs/tutorial70.723s、habit-mobile14.521s、gallery9.338s、gallery-mobile2.805s、tools/docsite25.577s等）。只加Step.Icon string，不是Option；仅SVG源码字符串不收任意ReactNode/Element/函数/图片URL；空串默认8px点不能隐藏；固定18×18/水平Top3/纵向0.75/IconSizeDIP(18)/沿状态dotColor，无icon-size/indicator-margin-right/颜色尺寸形状动画选项；无效SVG走Icon自身回退文本。新增字段apidiff Compatible且Step仍可比，本仓字面量全keyed，外部位置字面量需补字段。未测主题模式RTL RM DPR/混合有无图标/显式wait finish process组合（仅index推导+显式error）/多步长文案窄屏/运行时current颜色更新/click OnChange键盘读屏/无效SVG其它图标/纵向描述对齐。无新截图/golden。旧backlog保留，goal active，审计§213。

### Round 204：ant-mobile Collapse 补齐每项自定义箭头（CollapseItem.ArrowIcon string；非空覆盖组级 CollapseArrowIcon，空串沿用组级/默认；保留槽/色/旋转/禁用淡化）（2026-12-27，goal round 204）

- **对照/发现**：上游`collapse.d.ts` CollapsePanelProps的arrow?:ReactNode|((active:boolean)=>ReactNode)与同型arrowIcon仍支持项级；`collapse.js:162` mergeProp(DownOutline, mergedProps.arrow, mergedProps.arrowIcon, panel.props.arrow, panel.props.arrowIcon)，`utils/with-default-props.js:19-25`的mergeProp从末尾向前取第一个非undefined→项级arrowIcon优先，其次项级arrow/组级arrowIcon/组级arrow/默认DownOutline。Round199只补组级CollapseArrowIcon(svg string)，本地CollapseItem只有Title/Content/Disabled，不能面板各异。
- **实现**：`ant-mobile/collapse.go:24-26` CollapseItem末尾新增导出字段 `ArrowIcon string`；`:144-151` 选择顺序 item.ArrowIcon非空→cfg.arrowIcon→IconDownOutline，即项级非空覆盖组级，空串沿用组级再默认。仍19×19槽/Shrink0/MarginStart4/Light色/19px/禁用0.4/展开-180°300ms ease Pose/标题内容高度点击OnChange aria不变；没有新增函数Option。示例demos_more.go:265 CollapseDemo初始active0第一项显式ArrowIcon:IconDownOutline覆盖字段且与默认同图。
- **验证/门禁/边界**：`uiux_collapse_item_arrow_icon_test.go:12 TestUIUXMobileCollapseItemArrowIcon` Light390×200 Column Fill active-1：项级Up vs默认图不同、标题Rect相等、差异仅右端x>=330 y<43（探针93像素bbox360,20–376,29）；空串+组级Up整图=项级Up；项级Right+组级Up整图=纯项级Right；两项组级Up仅第二项Right差异81像素bbox360,68–376,84、标题Rect不变且仅落第二项行范围；项级Right静止tipDelta>1→Click active0→动画停稳tipDelta<-1。新+既有Collapse五测PASS1.383s `.audit/r204-collapse-item-arrow-formal.log`；完整ant-mobile14.077s PASS、samples/mobile1.863s PASS、docs覆盖5.722s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible Added CollapseItem.ArrowIcon；golden1556/16不变、无r204探针。第一次最终全仓全绿（ant24.060s、ant-mobile36.510s、samples48.187s、samples/mobile3.125s、docs/tutorial70.037s、habit-mobile12.226s、gallery15.297s、gallery-mobile4.608s、tools/docsite24.760s等），第二次最终全仓全绿（ant29.336s、ant-mobile44.337s、samples50.649s、samples/mobile7.244s、docs/tutorial72.013s、habit-mobile11.766s、gallery12.013s、gallery-mobile3.321s、tools/docsite30.589s等）。只加CollapseItem.ArrowIcon string，不收func(active)/任意Element/ReactNode，不提供独立arrow与arrowIcon两prop/不区分nil，空串=未设无法隐藏组级箭头；仍固定槽/色/淡化/旋转动画；新增字段apidiff兼容但外部位置字面量需补字段（本仓全keyed）。未测Dark/Compact/高对比/自定义主题RTL RM DPR、disabled自定义淡化、多面板/长标题/窄屏、更多交错、初始active0自定义图/收起中间帧/组级已有§207、运行时重建、畸形SVG、键盘读屏。无新截图/golden。旧backlog保留，goal active，审计§212。

### Round 203：ant-mobile NavBar 补齐自定义返回图标（新 Option NavBarBackIcon(svg string)；空串回落 IconLeftOutline；保留24×24/Text色/返回文字与 OnBack）（2026-12-27，goal round 203）

- **对照/发现**：上游`nav-bar.d.ts`的backIcon?:boolean|ReactNode、backArrow?:boolean|ReactNode；`nav-bar.js:8`默认LeftOutline，`:19`取配置或默认，`:20` mergeProp合并默认/配置/backArrow/backIcon，`:29-32`真值span.back-arrow后放aria-hidden返回文字；`nav-bar.css:28-31`字号24/margin-right4。本轮前本地`ant-mobile/navbar.go:111-115`固定IconLeftOutline/Text色/24px，Option不能替换，缺自定义返回图标。
- **实现**：`ant-mobile/navbar.go:19` config.backIcon string；`:37`新Option `NavBarBackIcon(svg string)`只写字段后传生效；`:111-115`空串回落IconLeftOutline否则传既有Icon(icon,IconColor(tok.Text),IconSizeDIP(24))。24×24槽/对齐/MarginEnd4/Text色/返回Padding/OnBack/默认朗读名/可选BackText/标题左右区SafeArea不改；Back未开不渲染图标。不收bool/任意Element/函数，不支持独立隐藏。示例demos_more.go:394 NavBarDemo在Back(true)后显式NavBarBackIcon("")覆盖且默认视觉不变。
- **验证/门禁/边界**：`uiux_navbar_back_icon_test.go:10 TestUIUXMobileNavBarBackIcon` Light390×60默认字体标题订单详情/BackText返回：不传vs空串整图bytes.Equal；RightOutline图不同、标题Rect与返回Rect相等、全图差异仅x12..39/y<45（探针140像素bbox18,13–29,32）；Click返回OnBack=1；自定义→空串=默认、空串→自定义=直接自定义图；未开Back只传图标整图=无返回栏且Find不到返回按钮。新+既有4项NavBar测试PASS1.235s `.audit/r203-navbar-back-icon-formal.log`；完整ant-mobile27.868s PASS、samples/mobile2.367s PASS、docs覆盖5.451s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增NavBarBackIcon；golden1556/16不变、无r203探针。第一次最终全仓全绿（ant25.518s、ant-mobile41.308s、samples52.195s、samples/mobile3.578s、docs/tutorial70.016s、habit-mobile19.337s、gallery13.568s、gallery-mobile5.481s、tools/docsite25.980s等），第二次最终全仓全绿（ant28.012s、ant-mobile44.790s、samples54.356s、samples/mobile4.837s、docs/tutorial71.220s、habit-mobile19.633s、gallery9.452s、gallery-mobile3.599s、tools/docsite26.010s等）。只加全局NavBarBackIcon(svg string)，仅SVG字符串不收bool/ReactNode/Element/函数，不实现隐藏（空串回落）、独立backArrow/backIcon优先级/ConfigProvider合并；固定24×24槽Text色24px MarginEnd4及返回文案/点击/aria，无颜色尺寸间距动画开关。未测暗色/紧凑/高对比/自定义主题RTL RM DPR/窄屏长标题长BackText/无BackText自定义a11y/LeftRight/SafeArea/自定义键盘激活/动态重建/畸形SVG/其他图标。无新截图/golden。旧backlog保留，goal active，审计§211。

### Round 202：ant-mobile Switch 补齐 onChange(checked) 回调值形态（新 Option SwitchOnChangeValue(func(checked bool))；与无参 SwitchOnChange(func()) 后传者生效；初始/程序化/守卫不回调）（2026-12-27，goal round 202）

- **对照/发现**：上游`switch.d.ts` onChange?:(checked:boolean)=>void|Promise<void>、beforeChange?:(val:boolean)=>Promise<void>；`switch.js:21-25` usePropsValue接value checked/defaultChecked/defaultValue与onChange props，`:28` disabled/loading/changing早期返回，`:31-52` nextChecked取反、beforeChange可选await、setChecked并处理Promise。本地此前仅SwitchOnChange(func())，点击Set后无参回调，只能读信号；旧签名不可改。
- **实现**：`ant-mobile/switch.go:25` switchConfig.onChangeValue func(checked bool)；`:39-40`旧SwitchOnChange写onChange并清onChangeValue；`:47-48`新Option `SwitchOnChangeValue(fn func(checked bool))`写onChangeValue并清onChange，两者同一回调槽、后传生效，后传nil清除此前回调但切换仍正常。`:244-248`点击next:=!on.Get()→on.Set(next)→onChangeValue非nil时以next调用，否则旧无参；disabled/loading guard前置，初始/程序化不触发。视觉/200ms动画/disabled loading40%与转圈/check/读屏/Locale/旧签名不改。示例demos_more.go:529 SwitchCheck显式SwitchOnChangeValue(nil)覆盖且默认像素不变。
- **验证/门禁/边界**：`uiux_switch_change_value_test.go:12 TestUIUXMobileSwitchOnChangeValue` Light100×60默认false中文：新项nil初始整图vs未传bytes.Equal；初始/程序化Set true→false无回调；Click→true回调[true]，Advance250ms再Click→false回调[true,false]，回调内信号同值。disabled/loading点击不切换无回调。旧→新只新收[true,false]/旧0；新→旧计数2/新空；旧→新nil仍切换true/旧0。新+既有Switch测试PASS1.292s `.audit/r202-switch-change-value-formal.log`；既有Switch全组PASS1.272s `.audit/r202-switch-existing.log`；完整ant-mobile24.244s PASS、samples/mobile2.668s PASS、docs覆盖7.264s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增SwitchOnChangeValue；golden1556/16不变、无r202探针。第一次最终全仓全绿（ant23.044s、ant-mobile38.853s、samples56.468s、samples/mobile7.016s、docs/tutorial77.382s、habit-mobile13.325s、gallery12.854s、gallery-mobile8.810s、tools/docsite32.541s等），第二次最终全仓全绿（ant31.568s、ant-mobile46.629s、samples58.150s、samples/mobile7.453s、docs/tutorial86.246s、habit-mobile31.209s、gallery8.673s、gallery-mobile3.023s、tools/docsite49.322s等）。只加同步bool回调，不收事件/Promise、不实现beforeChange异步门禁/changing互斥/受控checked/defaultChecked props/loading延迟；新旧同槽不并存，后传nil清前回调；初始/程序化Set/守卫不触发。未测初始true/回调重入panic/动画中快速连点/异步返回/更多交错/英文Locale/DarkCompactHighContrast主题RTL RM DPR/键盘读屏/重建。无新截图/golden。旧backlog保留，goal active，审计§210。

### Round 201：ant-mobile Image 补齐 fit=none（新常量 ImageFitNone 映射 MyGo ui.NaturalSize；固有尺寸居中裁切；默认 Fill 与其它 fit 不改）（2026-12-27，goal round 201）

- **对照/发现**：上游`image.d.ts` fit?:'contain'|'cover'|'fill'|'none'|'scale-down'；`image.js:12`默认fill，`:66`透传objectFit；`image.css:1-12`外层overflow hidden、img宽高100%；CSS none=不缩放、固有尺寸居中裁切。本轮前本地ImageFitKind只有四值/无none分支。MyGo beta.14 ui/image.go:285-286已有NaturalSize（own size centered cropped），fitIn保scale1后居中，可本地映射无需改MyGo或自绘。
- **实现**：`ant-mobile/image.go:27-28`新导出常量 `ImageFitNone ImageFitKind="none"`；`:93-94` Image fit switch新增 `case ImageFitNone: fit=ui.NaturalSize`。FillBox/Contain/Cover/ScaleDown、默认空值回落FillBox、宽高/圆角/占位/点击/aria/内联SVG与netimage路径不改；不新增独立Option，用既有ImageFit(ImageFitNone)。示例demos_more.go:340-341 ImageDemo在Cover前传ImageFitNone、后传Cover生效，覆盖新常量且保留原示例像素。
- **验证/门禁/边界**：`uiux_image_fit_none_test.go:11 TestUIUXMobileImageFitNone` Light40×100盒/aria裁切图/80×40四色带内联SVG，每条10px红绿蓝黄：Rect40×100；x20的y35红/y45绿/y55蓝/y65黄，x0..39同色铺满=横向居中裁切；y15/y85等于空背景=上下各30留白/未放大。None整图与直接 ui.Image(ParseSVG).Fit(ui.NaturalSize).Style(40×100) bytes.Equal；string(ImageFitNone)="none"；None图与Fill/Contain/Cover/ScaleDown四对照图均不等；None→Cover整图=Cover。新+既有TestImage/InlineSVG PASS formal0.984s `.audit/r201-image-fit-none-formal.log`；既有Image全组PASS1.053s `.audit/r201-image-existing.log`；完整ant-mobile20.405s PASS、samples/mobile2.496s PASS、docs覆盖5.736s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增ImageFitNone；golden1556/16不变、无r201探针。第一次最终全仓全绿（ant26.079s、ant-mobile41.307s、samples51.000s、samples/mobile5.354s、docs/tutorial72.821s、habit-mobile22.546s、gallery11.155s、gallery-mobile4.864s、tools/docsite24.394s等），第二次最终全仓全绿（ant27.854s、ant-mobile48.382s、samples55.105s、samples/mobile4.110s、docs/tutorial77.734s、habit-mobile16.968s、gallery7.511s、gallery-mobile3.852s、tools/docsite25.167s等）。只补枚举→NaturalSize，不实现object-position/其它属性、不改MyGo，不补lazy/draggable/onError/onLoad/onContainerClick/placeholder节点/解析失败；未测固有图小于盒/两轴都超出/非整数DPR/位图/远端netimage异步/placeholder失败/动态src尺寸/未知fit/Radius+OnClick/主题模式RTL RM DPR。无新截图/golden，仅Light无圆角无占位无点击一离线SVG。旧backlog保留，goal active，审计§209。

### Round 200：ant-mobile Ellipsis 补齐 defaultExpanded 与 onExpand（新 Option EllipsisDefaultExpanded(bool) / EllipsisOnExpand(func(expanded bool))；默认 false/nil 不改视觉；初始化不回调）（2026-12-27，goal round 200）

- **对照/发现**：上游`ellipsis.d.ts` defaultExpanded?:boolean 与 onExpand?:(expanded:boolean,info:{event})=>void；`ellipsis.js:8-17`默认false，`:33` useState(defaultExpanded) 初始化，`:34-51`点节点先setExpanded再onExpand(true/false,{event})；`useMeasure.js:79-82` expanded 真直接全文，故不依赖按钮存在。本轮前本地固定 NewSignal(false)，全文分支还被 cfg.expandable 门控，切换只 Set(!Get)，无初始展开或状态回调入口。
- **实现**：`ant-mobile/ellipsis.go:24,26` config.onExpand func(bool)、defaultExpanded bool；`:38` `EllipsisDefaultExpanded(bool)`；`:58` `EllipsisOnExpand(func(expanded bool))`（nil无操作）；`:94` expanded信号用defaultExpanded初始化；`:105`全文分支仅看 expanded.Get()，去掉expandable门控，默认false保持原行为；`:148-154`切换先取反Set再用非nil onExpand(next)回调，初始化不回调。只收bool不带上游事件；行数截断/根Gap/Overflow/LineHeight/按钮文案Locale/文本OnClick/AriaLabel不改。示例demos_more.go:325 EllipsisDemo显式DefaultExpanded(false)+OnExpand(nil)覆盖且视觉不变。
- **验证/门禁/边界**：`uiux_ellipsis_expand_options_test.go:11 TestUIUXMobileEllipsisDefaultExpandedAndOnExpand` Light390×160 Rows2 Expandable长中文：显式false+nil与默认整图bytes.Equal；default true初始回调空、Find收起无展开、图≠默认；点收起后回调[false]、图=默认收起图；再点展开回调[false,true]、图=初始全文副本。DefaultExpanded true→false=收起图、false→true=全文图；OnExpand后传回调覆盖前一个。无Expandable时false=默认、true图不同且无按钮。新+既有TestEllipsisExpand PASS1.399s `.audit/r200-ellipsis-expand-formal.log`；完整ant-mobile24.358s PASS、samples/mobile2.192s PASS、docs覆盖5.965s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增两Option；golden1556/16不变、无r200探针。第一次最终全仓全绿（ant21.458s、ant-mobile38.858s、samples48.366s、samples/mobile7.617s、docs/tutorial69.441s、habit-mobile19.822s、gallery8.291s、gallery-mobile2.875s、tools/docsite21.697s等），第二次最终全仓全绿（ant24.963s、ant-mobile40.250s、samples49.558s、samples/mobile4.432s、docs/tutorial75.036s、habit-mobile14.540s、gallery6.298s、gallery-mobile2.508s、tools/docsite23.383s等）。只加两项，不收event info、不实现stopPropagationForActionButtons/direction/onContentClick事件；onExpand只用户点切换按钮触发一次，初始化/正文点击/内部信号不触发；展开态内部信号非外部受控、运行改默认需重建；default true无Expandable时全文且无收起入口。未测短文/Rows1或0/其它长文窄屏/快速连点回调重入/主题模式RTL RM DPR/键盘读屏。无新截图/golden；仅Light390×160默认字体长中文一项。旧backlog保留，goal active，审计§208。

### Round 199：ant-mobile Collapse 补齐自定义箭头图标（新 Option CollapseArrowIcon(svg string)；空串回落默认；保留19px Light/禁用淡化/300ms ease −180°旋转）（2026-12-27，goal round 199）

- **对照/发现**：上游`collapse/collapse.d.ts` 的 Collapse 与 CollapsePanel 均公开 `arrow?:ReactNode|((active:boolean)=>ReactNode)` 及同型`arrowIcon`；`collapse.js:162` mergeProp在默认DownOutline/全局/项级间合并，`:163-167`函数形态直接arrow(active)不套旋转wrapper，否则adm-collapse-arrow div+active类；`collapse.css:2-10` rotate(0)/transition all ease.3s、active rotate(-180deg)（方向见§181）。本轮前本地collapse.go箭头固定IconDownOutline/Light/19px且只有OnChange，无替换入口。
- **实现**：`ant-mobile/collapse.go:31` collapseConfig.arrowIcon string；`:43`新Option `CollapseArrowIcon(svg string)`仅写该字段，连续传后传生效；`:141-145`空串回落IconDownOutline，否则以该SVG常量作Icon图形。原19×19盒/边距、Light色、禁用40%、展开-180°/300ms ease Pose、高度/内容/点击/OnChange/读屏均不改；只收SVG字符串（对应非函数ReactNode图标），函数形态与每项独立箭头未移植。示例demos_more.go:267 CollapseDemo显式CollapseArrowIcon("")覆盖且默认画面不变。
- **验证/门禁/边界**：`uiux_collapse_arrow_icon_test.go:12 TestUIUXMobileCollapseArrowIcon` Light390×200：不传v空串整图bytes.Equal；IconUpOutline vs默认图不同、标题Rect相同、所有差异仅在右端箭头区x>=330,y<43（探针93像素，bbox360,20–376,29）；自定义→空串=默认图，空串→自定义=直接自定义图。IconRightOutline静止tipDelta+4、点击active0、8×16ms帧停稳后tipDelta−3.5、Find内容可见，证明仍-180°旋转。新+既有Collapse测试PASS1.430s `.audit/r199-collapse-arrow-formal.log`；完整ant-mobile22.984s PASS、samples/mobile2.232s PASS、docs覆盖5.919s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增CollapseArrowIcon；golden1556/16不变、无r199探针。第一次最终全仓全绿（ant23.454s、ant-mobile38.948s、samples45.784s、samples/mobile4.104s、docs/tutorial65.060s、habit-mobile16.503s、gallery11.314s、gallery-mobile12.891s、tools/docsite19.567s等），第二次最终全仓全绿（ant32.009s、ant-mobile46.046s、samples50.932s、samples/mobile6.835s、docs/tutorial66.560s、habit-mobile15.993s、gallery7.950s、gallery-mobile2.715s、tools/docsite28.857s等）。只加全局CollapseArrowIcon(svg string)，不收函数/任意Element/每项箭头，不改颜色/尺寸/淡化/旋转时长；无新截图/golden，仅Light普通一项与Up/Right两图标；未测暗色/紧凑/高对比/自定义主题/RTL/RM/DPR、disabled+自定义淡化、长标题/多面板、畸形SVG、收起及中间帧自定义方向（默认已有§181）、重建换Option、键盘读屏。旧backlog保留，goal active，审计§207。

### Round 198：ant-mobile ProgressBar 补齐 rounded 圆角开关（新 Option ProgressBarRounded(bool)，默认 true；false 时轨道与填充均直角；不改高度/颜色/文字/动画）（2026-12-27，goal round 198）

- **对照/发现**：上游`progress-bar/progress-bar.d.ts` rounded?:boolean；`progress-bar.js:9`默认true、`:27`仅true加adm-progress-bar-rounded类；`progress-bar.css:26-28`类内trail/fill均border-radius var(--track-width)=8px，false无圆角；不改高度/颜色/文字/动画。本地固定s.Radius(barH)且p.Fill半径barH无入口，无法直角；ProgressCircle上游无rounded。
- **实现**：`ant-mobile/progress.go:78` progressBarConfig.rounded bool；构造`:121`初始`progressBarConfig{rounded:true}`；`:109`新Option `ProgressBarRounded(b bool)`只写rounded；`:149-152` radius:=barH，!rounded时radius=0；`:157` track s.Radius(radius)、`:177` p.Fill(...,radius)同radius，故false轨道/填充都直角。8px高度/颜色/0.3s动画/信号钳制/文字TextFormat/56px盒均不改。示例demos.go:293 ProgressDemo显式ProgressBarRounded(true)覆盖、默认视觉不变。
- **验证**：`uiux_progress_rounded_test.go:10 TestUIUXMobileProgressBarRounded` Light390×60 p100/p50：不传vs Rounded(true)整图bytes.Equal；Rounded(false)图不同。p100直角角(0,0)/(0,7)/(389,0)/(389,7)=主色(22,119,255)，默认圆角对应角≠主色、中心(4,4)=主色；p50直角填充左上=主色、轨道右端(389,0)/(389,7)=轨道色(238,238,238)，默认圆角对应端点≠轨道色/左上≠主色；Rounded(false)+Text(true)仍Find100%。新+既有ProgressBar/ProgressCircle/TextFormat测试PASS1.241s `.audit/r198-progress-rounded-formal.log`。完整ant-mobile25.552s PASS、samples/mobile2.308s PASS、docs覆盖4.902s；gofmt/diff-check/vet/internal check/lint0过；apidiff完整日志无Incompatible，仅新增Compatible ProgressBarRounded；golden1556/16不变、无r198探针。
- **门禁/边界**：第一次最终全仓全绿（ant24.855s、ant-mobile37.294s、samples48.576s、samples/mobile3.979s、docs/tutorial60.257s、habit-mobile16.193s、gallery14.335s、gallery-mobile6.995s等），第二次最终全仓全绿（ant30.618s、ant-mobile40.541s、samples49.224s、samples/mobile4.224s、docs/tutorial71.881s、habit-mobile13.346s、gallery10.570s、gallery-mobile2.597s等）。只加ProgressBarRounded(bool)默认true；仅二值圆角8px饱和/直角，不收任意radius，不改track-width/高度/颜色/文字/动画/信号；ProgressCircle无rounded。无新截图/golden；仅Light390×60默认字体默认色p100/p50的角/端像素与整图；未测p0/极小值、动画中间帧圆角、非有限percent、暗色/紧凑/高对比/自定义主题/ProgressBarColor/RTL/RM/DPR、窄屏/长文/TextFormat交互、动态重建切换、Option覆盖、disabled/键盘/读屏/焦点按压。纯bool开关需重建响应运行时。旧backlog保留，goal active，审计§206。

### Round 197：ant-mobile ProgressBar 补齐自定义文字格式化（新 Option ProgressBarTextFormat(func(percent float32) string)；与 ProgressBarText(bool) 后传者生效；随信号更新；接收钳制后的显示值 0–100）（2026-12-27，goal round 197）

- **对照/发现**：上游`progress-bar/progress-bar.d.ts` text?:boolean|ReactNode|((percent)=>ReactNode)；`progress-bar.js:7-10`默认percent0/text false，`:17-25` true→`${percent}%`、函数→props.text(props.percent)、其它原样；`:33-35`仅在textElement有内容时渲染adm-progress-bar-text。本地ProgressBar只有ProgressBarText(bool)，写死`Textf("%.0f%%", shown)`，不能自定义百分比文案；ProgressCircle无text。
- **实现**：`ant-mobile/progress.go:74-77` progressBarConfig.textFormat *func(float32) string（指针保comparable）；`:85-87` ProgressBarText(b)设text/清空textFormat；`:95`新Option `ProgressBarTextFormat(fn func(percent float32) string)`，nil清formatter+textfalse，非nil存局部f指针且texttrue。`:181-184` 有formatter时ui.Dynamic读shown.Get()调用fn并用ui.Text，默认仍Textf原路径。文本盒56px/PaddingStart8/Weak/FontSizeMain/LineHeight1.5不变；进度/颜色/圆角/动画不改；fn收到本地钳制0–100的shown值。关键：初版直接把func加进原comparable配置，apidiff报progressBarConfig old comparable/new not（不兼容），改指针后最终apidiff仅Compatible新增无Incompatible。示例demos.go:293先ProgressBarTextFormat(nil)再ProgressBarText(true)覆盖且默认像素不变。
- **验证**：`uiux_progress_text_format_test.go:11 TestUIUXMobileProgressBarTextFormat` Light390×60 p=72：无文本vs format(nil)整图bytes.Equal；format(nil)+Text(true) vs 默认Text(true)整图Equal且Find72%；format-only显示“72 分”/无“72%”；Text(true)+format同自定义图；format+Text(true)恢复默认72%整图；format+Text(false)恢复无文本整图。动态p2 72→40→150→-25时fmt“%.0f”显示72/40/100/0，回调收到的got对应72/40/100/0。与既有TestProgressBar/TestProgressCircle PASS final formal0.481s `.audit/r197-progress-text-formal.log`（修正后重跑）。最终完整ant-mobile22.107s PASS、samples/mobile2.203s PASS、docs覆盖6.119s；gofmt/diff-check/vet/internal check/lint0过；apidiff只有Compatible新增ProgressBarTextFormat无Incompatible；golden1556/16不变、无r197探针。
- **门禁/边界**：第一次最终全仓全绿（ant21.876s、ant-mobile37.953s、samples47.483s、samples/mobile5.510s、docs/tutorial69.526s、habit-mobile15.790s、gallery8.861s、gallery-mobile4.123s等），第二次最终全仓全绿（ant26.022s、ant-mobile40.106s、samples48.451s、samples/mobile6.948s、docs/tutorial65.777s、habit-mobile11.648s、gallery10.846s、gallery-mobile4.277s等）。只加ProgressBarTextFormat(func(float32) string)，不收ReactNode/Element/样式；空串仍占56px槽，无文字颜色/宽度/字号选项，Dynamic可重多跑需纯格式化；nil关闭，Text(bool)恢复默认/后传生效；fn收本地钳制shown非上游原始percent；ProgressCircle不受影响。未测Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR、ProgressBarColor/无圆角组合、空串/超长/字号/窄屏、动画中间帧同步（读shown非anim）、NaN/±Inf细节、调用次数/恰好一次/nil/panic、动态改nil/恢复以外交错、键盘/读屏。无新截图/golden；仅Light390×60默认字体p=72及40/100/0文本定位。旧backlog保留，goal active，审计§205。

### Round 196：ant-mobile Button 补齐 loadingIcon（新 Option ButtonLoadingIcon(func() ui.Element)；nil 回落 DotLoading；builder 仅 loading 时调用、在 loadingText 前、不自动加0.6/颜色尺寸；保留40%与点击拦截）（2026-12-27，goal round 196）

- **对照/发现**：上游`button/button.d.ts` loadingIcon?:ReactNode；`button.js:13-15`默认DotLoading，`:67-69` wrapper中先加载图后loadingText；`button.css:120-128`仅wrapper>.adm-loading有0.6，custom不套默认颜色/尺寸；loading仍并入disabled40%。本地ButtonLoadingText已有但写死dotLoading(textCol,font)+Opacity0.6，无自定义加载图入口；上游loading:'auto'仍未移植。
- **实现**：`ant-mobile/control.go:70-71` controlConfig.loadingIcon func() ui.Element（延迟builder避免ui.Element参数非loading时游离挂载/显示）；`button.go:67`新Option `ButtonLoadingIcon(fn func() ui.Element)`；`:226-227` loading分支cfg.loadingIcon!=nil直接调用builder并送入Row（loadingText前），否则原loader Opacity0.6+dotLoading。不自动加0.6/颜色/尺寸/额外Box，Button根Opacity0.4/Disabled/OnClick guard/Label/loadingText/Row高度保留；非loading不调用builder。示例samples/mobile/demos.go:131 BtnLoadDisable显式ButtonLoadingIcon(nil)供覆盖、逐像素不变。
- **验证**：`uiux_button_loading_icon_test.go:11 TestUIUXMobileButtonLoadingIcon` Light320×100 primary：加载中不传vs ButtonLoadingIcon(nil)整图bytes.Equal；非loading不传vs带builder整图bytes.Equal且builder调用0无内容；加载中+loadingText处理中+自定义18×18红Box Label自定义加载图+OnClick：builder>0，图与默认不同，Find自定义图Rect18×18，Find处理中存在，icon右缘≤text左缘+0.05，Access RoleButton加载按钮存在且Disabled，ClickAt中心clicks0。新+既有Button/loading/A11y测试PASS1.422s `.audit/r196-button-loading-icon-formal.log`。完整ant-mobile26.729s PASS、samples/mobile2.965s PASS、docs覆盖9.671s；gofmt/diff-check/vet/internal check/lint0过；apidiff仅新增Compatible ButtonLoadingIcon无Incompatible；golden1556/16不变、无r196探针。
- **门禁/边界**：第一次最终全仓全绿（ant30.768s、ant-mobile44.166s、samples52.879s、samples/mobile6.809s、docs/tutorial77.127s、habit-mobile22.408s、gallery13.255s、gallery-mobile6.163s等），第二次最终全仓全绿（ant28.729s、ant-mobile46.253s、samples49.352s、samples/mobile5.330s、docs/tutorial80.765s、habit-mobile25.494s、gallery6.992s、gallery-mobile4.660s等）。只加ButtonLoadingIcon(func() ui.Element)延迟builder；不收字符串/ReactNode/URL，不改默认loading图/loadingText/颜色尺寸/Row高度/40%/拦截/aria或ButtonContent；不自动加0.6/颜色/尺寸/居中，不强制单元素/非nil/非panic；未移植loading:'auto'，ButtonLoading只收静态bool；无可见示例只传nil。无新截图/golden；仅Light320×100 primary默认字体红18×18Box+loadingText，未验Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR、SpinLoading动画/定时器/循环帧、SVG Icon/多元素/零值/panic、非loading→loading动态切换、disabled+loading、各size/color/fill/shape/block/无loadingText、窄屏/长文、键盘/读屏自定义label、builder恰好调用一次、hover/pressed/异步。旧backlog保留，goal active，审计§204。

### Round 195：ant-mobile NoticeBar 补齐 shape/bordered（新 Option NoticeBarShape(ShapeKind)/NoticeBarBordered(bool) + ShapeNeutral；neutral 4px/rounded 1000px；默认 block、true 四边、false 无边框；Bordered(true)内容右移1px）（2026-12-27，goal round 195）

- **对照/发现**：上游`notice-bar.d.ts` shape?:rectangular|neutral|rounded、bordered?:'block'|boolean；`notice-bar.js:11-18`默认shape rectangular/bordered block，`:74-77`按枚举加class；`notice-bar.css:10-21`基础上下1px左右0，`:89-93`neutral radius4/rounded1000，`:95-101`bordered左右1/without-border上下0。本地固定BorderWidth(1,0,1,0)且无shape/border入口，ShapeKind无neutral。
- **实现**：`ant-mobile/control.go:39`新增`ShapeNeutral ShapeKind = "neutral"`并更新类型注释；normalizeShapeKind不识别neutral→其它控件归Default，仅NoticeBar使用。`noticebar.go:51-53` config.shape ShapeKind/bordered bool/borderedSet bool；`:110`新Option `NoticeBarShape(k ShapeKind)`；`:115`新Option `NoticeBarBordered(b bool)`写borderedSet。`:163-170`默认block BorderWidth(1,0,1,0)，true BorderWidth(1)四边，false BorderWidth(0)；`:182-185`neutral Radius(dip4)，rounded Radius(1000)，rectangular/default/未知不设圆角。背景/边框色/高度/内容/滚动/关闭/extra不改；示例demos_more.go:290 NoticeDemo仅传NoticeBarShape(ShapeRectangular)覆盖默认视觉，Bordered不加可见示例以保护golden。
- **验证**：`uiux_noticebar_shape_border_test.go:14 TestUIUXMobileNoticeBarShapeBordered` Light360×120 scroll=false+NoticeBarColor(s.Hex("#1677ff"))：plain vs ShapeRectangular vs ShapeDefault整图bytes.Equal；角6×6非白36/neutral35/rounded0，neutral(0,0)白/(3,3)着色，rounded全白，neutral/rounded文字Rect X/Y不变；plain/true/false三态图两两不同，plain左=bg/top=border，true左右/上下=border，false左/上下=bg，内部bg，文字Y不变，true内容X38→39+1（边框占位）。新+既有NoticeBar/关闭/extra/跑马灯测试PASS1.947s `.audit/r195-noticebar-shape-formal.log`。完整ant-mobile27.807s PASS、samples/mobile4.521s PASS、docs覆盖7.933s；gofmt/diff-check/vet/internal check/lint0过；apidiff仅新增Compatible NoticeBarShape/NoticeBarBordered/ShapeNeutral无Incompatible；golden1556/16不变、无r195探针。
- **门禁/边界**：第一次最终全仓全绿（ant28.604s、ant-mobile48.303s、samples66.486s、samples/mobile3.881s、docs/tutorial84.896s、habit-mobile23.422s、gallery15.090s、gallery-mobile9.187s等），第二次最终全仓全绿（ant46.911s、ant-mobile68.343s、samples85.454s、samples/mobile10.823s、docs/tutorial109.293s、habit-mobile41.820s、gallery10.377s、gallery-mobile5.707s等）。只给NoticeBar加shape/bordered并共享ShapeNeutral；其它控件neutral归Default；无法自定颜色/尺寸/未知圆角，未知ShapeKind落直角；默认block，true/false不表达显式block字符串，false后不能靠另一个bool恢复block（省略或重建）；true使内容右移1px，默认color背景/边框同Weak时左右边框可能同色不可见（测试用自定义蓝底）。无新截图/golden；未测Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR、wrap多行/大圆角、窄屏/长文/滚动/宽度变化、shape+border组合、extra/closable/自定义icon与三态组合、未知/动态切换、默认色下四边可见性、disabled/键盘/读屏/按压、与extra/closable同时整图。旧backlog保留，goal active，审计§203。

### Round 194：ant-mobile NoticeBar 补齐 extra（新 Option NoticeBarExtra(text string)；关闭按钮左侧附加文案；无 closable 也可显示；空串不显示；点击仍归整条 OnClick）（2026-12-27，goal round 194）

- **对照/发现**：上游`notice-bar.d.ts:21-22` extra?:ReactNode；`notice-bar.js:92-94`右区span出现条件closeable||extra，内容顺序extra后close；`notice-bar.css:67-72`右区flex align center shrink0 margin-left12，根继承font-size FontSize7（15px）与前景色；无额外extra样式/间隔。本地只有closable时创建右Row并放关闭按钮，无extra入口，未开关闭时也不能单独显示右区文案。
- **实现**：`ant-mobile/noticebar.go:46` noticeBarConfig.extra string；`:76`新Option `NoticeBarExtra(text string)`；`:268`右区条件改cfg.extra!=""||cfg.closable，`:271-278`在close前渲染ui.Text(cfg.extra).Style(TextColor(fg),FontSize(tok.FontSize7),Shrink(0),SingleLine(true))，再复用关闭按钮。右区Shrink0/PaddingStart12/AlignCenter与关闭按钮盒/自定义closeIcon/OnClose/隐藏/停跑马灯均不改；空串隐藏，仅extra无close仍显示，extra不是独立按钮，点击归整条OnClick且不OnClose。示例demos_more.go:289 NoticeDemo显式NoticeBarExtra("")供docs覆盖、视觉不变。
- **验证**：`uiux_noticebar_extra_test.go:11 TestUIUXMobileNoticeBarExtra` Light360×120 scroll=false：不传vs空串整图bytes.Equal；仅Extra详情无Closable图不同、Find详情存在且X在公告内容Rect右、loc.Close不存在；与Closable合并时close Rect X/Y/W/H差≤0.05、details X+W≤close.X+0.05；带回调点详情后OnClick1/OnClose0且详情仍可定位。新+既有NoticeBar/关闭/跑马灯测试PASS1.253s `.audit/r194-noticebar-extra-formal.log`。完整ant-mobile PASS15.958s、samples/mobile PASS1.831s；docs覆盖PASS5.181s；gofmt/diff-check/vet/internal check/lint0过；apidiff仅新增Compatible NoticeBarExtra无Incompatible；golden1556/16不变、无r194探针。
- **门禁/边界**：第一次最终全仓全绿（ant28.741s、ant-mobile40.781s、samples53.730s、samples/mobile5.341s、docs/tutorial68.313s、habit-mobile21.201s、gallery10.940s、gallery-mobile3.822s等），第二次最终全仓全绿（ant29.517s、ant-mobile42.193s、samples50.045s、samples/mobile10.691s、docs/tutorial67.197s、habit-mobile10.366s、gallery10.583s、gallery-mobile4.377s等）。只加NoticeBarExtra(text string)右区字符串附加文案；不收ReactNode/Element/DOM Link/自定义交互，无独立OnClick/OnClose/键盘/角色/样式/尺寸/颜色/间距选项，不能自阻整条OnClick；单行15px/Shrink0/fg是本地简化；empty隐藏、无closable仍显示extra；不改左侧icon/颜色/closable/OnClose/OnClick/scroll/wrap/delay/speed，shape/bordered/ReactNode仍未移植。未测Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR、NoticeBarColor组合、wrap/窄屏/长extra、隐藏重开/动态切换、滚动+extra尺寸重算、disabled/键盘/读屏、整图像素diff范围、与自定义NoticeBarIcon共用的所有组合。无新截图/golden；像素仅Light360×120默认字体scroll=false详情/空串。旧backlog保留，goal active，审计§202。

### Round 193：ant-mobile NoticeBar 补齐 closeIcon（新 Option NoticeBarCloseIcon(svg string)；空串回落 CloseOutline；自定义 SVG 继承关闭按钮前景色/字号；像素差异仅按钮盒内）（2026-12-27，goal round 193）

- **对照/发现**：上游`notice-bar/notice-bar.d.ts:15-16` closeIcon?:ReactNode；`notice-bar.js:25-27`默认CloseOutline并合并component/props的closeIcon，`:94-102`关闭div阻止冒泡、隐藏整条并onClose；`notice-bar.css:73-81`关闭容器24×24、margin-right -3、居中、font-size var(--adm-font-size-10)。本地NoticeBar已有closable/OnClose/左侧NoticeBarIcon(svg)，但关闭按钮写死IconCloseOutline，无自定义入口。
- **实现**：`ant-mobile/noticebar.go:45` noticeBarConfig.closeIcon string；`:61`新Option `NoticeBarCloseIcon(svg string)`只收SVG源码；`:272-274`取cfg.closeIcon、空串回落IconCloseOutline，仍Icon(icon,IconColor(fg),IconSizeDIP(tok.FontSize10))。关闭按钮24×24/MarginEnd-3/PaddingStart12/透明底/居中/KeepFocus/Label/点击隐藏整条/停跑马灯/OnClose（无OnClose回退OnClick）与左侧NoticeBarIcon/颜色字号/其它选项均不改。示例demos_more.go:288 NoticeDemo显式NoticeBarCloseIcon("")供docs覆盖、视觉不变。
- **验证**：`uiux_noticebar_close_icon_test.go:11 TestUIUXMobileNoticeBarCloseIcon` Light360×120 closable=true+OnClose/OnClick计数：不传vs空串整图bytes.Equal且loc.Close可定位；IconCheckOutline图不同，关闭按钮Rect X/Y/W/H差≤0.05，全图diff changed>0/outside=0只按钮内；点击自定义关闭后OnClose=1、整条OnClick=0，loc.Close与文字均不可定位（整条隐藏）。新+既有NoticeBar/跑马灯/关闭按钮测试PASS1.208s `.audit/r193-noticebar-close-icon-formal.log`。完整ant-mobile PASS18.849s、samples/mobile PASS1.754s；docs覆盖PASS3.811s；gofmt/diff-check/vet/internal check/lint0过；apidiff仅新增Compatible NoticeBarCloseIcon无Incompatible；golden1556/16不变、无r193探针。
- **门禁/边界**：第一次最终全仓全绿（ant30.168s、ant-mobile42.818s、samples49.317s、samples/mobile4.899s、docs/tutorial64.874s、habit-mobile24.131s、gallery11.983s、gallery-mobile6.034s等），第二次最终全仓全绿（ant27.039s、ant-mobile40.473s、samples40.475s、samples/mobile5.422s、docs/tutorial60.652s、habit-mobile16.345s、gallery11.643s、gallery-mobile6.122s等）。只加NoticeBarCloseIcon(svg string)关闭图标替换；不收ReactNode/Element/Bitmap；不改关闭按钮尺寸/背景/按压/边距/颜色字号/位置，不加颜色尺寸覆盖/独立按钮builder；左侧NoticeBarIcon/颜色/closable/OnClose/OnClick/scroll/wrap/delay/speed及其它未移植extra/shape/bordered不改。空串回落；无效SVG沿用Icon fallback（未测）；currentColor才继承fg。无新截图/golden；像素仅Light360×120默认字体IconCheckOutline/空串，未验Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR、NoticeBarColor组合、无closable传closeIcon、wrap/scroll/长文本/窄屏、按住/键盘/读屏/连续点击/隐藏后重开/无效SVG/非24px溢出。旧backlog保留，goal active，审计§201。

### Round 192：ant-mobile Card 补齐标题前 icon（新 Option CardIcon(svg string)；默认18 DIP、主题文本色、沿用 header 8px gap；空串/无标题行不显示）（2026-12-27，goal round 192）

- **对照/发现**：antd-mobile `card/card.d.ts`有icon?:ReactNode；`card.js:7-20` header只在title||extra时存在，`:14-16` icon在header-title前渲染adm-card-header-icon；`card.css:6-13` header flex gap8无icon固定尺寸，`card.patch.css`无引用且其margin-right8不可叠加。本地Card只有标题/副标题列+extra，没有标题前icon入口。
- **实现**：`ant-mobile/card.go:23` cardConfig.icon string；`:50`新Option `CardIcon(svg string)`（只收SVG常量）；`:133` header.Children最前、标题列之前按cfg.icon!=""调既有Icon(cfg.icon, IconSizeDIP(18))。空串不显示；仅icon不创建header（仍须title/subtitle/extra任一非空）；header Row AlignCenter/Gap8、标题布局/extra/边框/页脚/Flush/背景/圆角/整卡OnClick/按压全不变。示例demos_more.go:307 CardDemo显式传CardIcon("")供docs覆盖、视觉不变。
- **验证**：`uiux_card_icon_test.go:11 TestUIUXMobileCardIcon` Light360×220：不传vs CardIcon("")整图bytes.Equal；IconHeartOutline图不同；标题X12→38(+26=18图标+8gap)/W302→276(-26)/Y12/H21不变，副标题X同+26/Y不变，extra Rect与正文X/Y不变；带OnClick另卡点击标题clicks1。仅extra header中，extra左侧图标y带内新增像素bbox≤19×19（不以被图标抬高下移的extra/正文/边框误当槽内差异）。仅icon无title/subtitle/extra整图等于无icon（不建header）。新+既有5个Card测试PASS1.277s `.audit/r192-card-icon-formal.log`。完整ant-mobile PASS22.971s、samples/mobile PASS2.375s；docs覆盖PASS5.354s；gofmt/diff-check/vet/internal check/lint0过；apidiff仅新增Compatible CardIcon无Incompatible；golden1556/16不变、无r192探针。
- **门禁/边界**：第一次最终全仓全绿（ant30.703s、ant-mobile41.013s、samples49.909s、samples/mobile10.801s、docs/tutorial80.737s、habit-mobile15.311s、gallery14.125s、gallery-mobile7.371s等），第二次最终全仓全绿（ant23.853s、ant-mobile39.111s、samples50.127s、samples/mobile6.618s、docs/tutorial76.312s、habit-mobile18.223s、gallery10.763s、gallery-mobile5.116s等）。只加CardIcon(svg string)标题前图标槽，不改Card构造/标题/副标题/extra/footer/Flush/背景/圆角/描边/整卡点击按压/键盘/AriaLabel，不加颜色/尺寸/独立builder；固定18DIP、currentColor；上游ReactNode/无固定尺寸是有意简化。空串/仅icon不创建header；仅extra时图标18>extra文本约17.16，header增高约0.84、extra/正文下移约0.42/0.84（探针观察、探针已删），title+subtitle对照高度不变。无新截图/golden；像素只Light360×220默认字体IconHeartOutline/空串/无header，未验Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR、extra-only旧版整图、长标题/超长extra/窄屏/换行/多图标/颜色/CardFlush与CardIcon组合/点击图标本体/键盘读屏/动态改。旧backlog保留，goal active，审计§200。

### Round 191：ant-mobile Radio/Checkbox 补齐自定义图标（新 Option RadioIcon(func(bool) ui.Element) / CheckboxIcon(func(bool,bool) ui.Element)；nil 回落默认；随 checked/indeterminate 动态更新；仅替换图标槽）（2026-12-27，goal round 191）

- **对照/发现**：上游`radio/radio.d.ts`的RadioProps.icon(checked)=>ReactNode，`radio.js:49-52`有icon时渲染adm-radio-custom-icon并调props.icon(checked)；`radio.css:46-48`自定义容器只设font-size var(--icon-size)=22px，checked/disabled规则只匹配.adm-radio-icon。`checkbox/checkbox.d.ts` icon(checked,indeterminate)=>ReactNode；`checkbox.js:61-65`用props.icon(checked,props.indeterminate)，`checkbox.css:46-48`同样只设22px font-size。本地两者checkRow虽接iconFn却始终直接checkIconBox，无公开入口。
- **实现**：`ant-mobile/checkbox.go:77`新增内部checkIcon（custom nil原样走checkIconBox；非nil为FontSize(checkboxSize)的Box，Children内ui.Dynamic读state调用builder）；`:149` checkConfig.icon func(checked,indeterminate bool) ui.Element；`:171`新Option `CheckboxIcon(fn func(bool,bool) ui.Element)`；`:199` Checkbox走checkIcon。`radio.go:38`新Option `RadioIcon(fn func(bool) ui.Element)`把单参数适配为共享两参数，nil清回nil；`:70` Radio走checkIcon。nil回落默认；自定义只换图标槽，不自动套默认主色/描边/禁用底色，label/间距/文字禁用40%/Role/Checked/AccessMixed/按键/回调/组布局不变。示例demos_more.go:524-525现有Checkbox/RadioGroup显式传CheckboxIcon(nil)/RadioIcon(nil)供导出覆盖、视觉不变。
- **验证**：`uiux_check_icon_test.go:11 TestUIUXMobileRadioIcon` Light320×80：nil vs不传整图bytes.Equal；自定义IconCheckCircleFill/IconCloseOutline图不等；初始sel1 builder checked=false/Access甲false，点甲中心→sel0/OnChange1/builder再收到true/Access甲true；RadioGroup初始见true+false，点乙→sel1/Access乙true/builder重跑见true。`:110 TestUIUXMobileCheckboxIcon` Light320×80：nil整图bytes.Equal；自定义图不等、初始builder(false,false)→点后(true,false)/OnChange1/Access Checked true；indeterminate=true初始(false,true)/Access Mixed true+Checked false，点后(true,true)。新+既有Radio/Checkbox/A11y/上两轮回归PASS1.209s `.audit/r191-check-icon-formal.log`。完整ant-mobile PASS20.759s、samples/mobile PASS2.094s；docs覆盖PASS6.000s；gofmt/diff-check/vet/internal check/lint0过；apidiff仅新增Compatible CheckboxIcon/RadioIcon无Incompatible；golden1556/16不变、无r191探针。
- **门禁/边界**：第一次最终全仓全绿（ant23.052s、ant-mobile37.121s、samples48.577s、samples/mobile7.169s、docs/tutorial66.025s、habit-mobile22.479s、gallery12.952s、gallery-mobile3.402s等），第二次最终全仓全绿（ant24.494s、ant-mobile39.230s、samples50.524s、samples/mobile8.984s、docs/tutorial68.076s、habit-mobile13.087s、gallery7.566s、gallery-mobile3.960s等）。只加RadioIcon/CheckboxIcon builder Option，不改默认/构造/组布局/禁用/OnChange/AriaLabel/键盘；未加组级Icon选项或Selector/CheckMark icon；只收func返回ui.Element，不收ReactNode/字符串；builder随ui.Dynamic可多次重跑。无新截图/golden；像素仅Light320×80默认字体两项Icon与默认对比及nil回落；未验nil返回/panic/文本字形font-size继承/自身颜色disabled/Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/禁用+自定义图/长文案/窄屏/键盘读屏/组内每项不同图。旧backlog保留，goal active，审计§199。

### Round 190：ant-mobile Radio 补齐 block 块级显示（新 Option RadioBlock(bool)；默认 false；纵向 RadioGroup 根 Stretch 让组内块级行撑满；仅布局/可点区变化）（2026-12-27，goal round 190）

- **对照/发现**：上游`radio/radio.d.ts`有block?:boolean，`radio.js:60-63`只加adm-radio-block类，`radio.css:5-8,28-30`由inline-flex改为flex块级行，无背景/padding/图标文字样式变化；`group.js:20-32` Group不包div。本地Radio没有RadioBlock、Radio()调既有checkRow却写死block=false（Checkbox已有CheckboxBlock且checkRow有block），且纵向RadioGroup根AlignSelf(Start)内容宽会限制组内block撑满。
- **实现**：`ant-mobile/radio.go:31`新Option `RadioBlock(b bool)`复用checkConfig.block（默认false）；`:53` Radio传cfg.block给既有checkRow（AlignSelf Stretch，不改行高/图标文字/Checked/Disabled/回调）；`:99`纵向RadioGroup根改AlignSelf(Stretch)，非block行仍Start自然宽，`:95`横向组不动。示例demos_more.go:525 SwitchCheck RadioGroup显式传RadioBlock(true)供docs覆盖。
- **验证**：新`uiux_radio_block_test.go:12 TestUIUXMobileRadioBlock` Light300×100：默认vs显式false整图bytes.Equal，默认行W<280；block standalone行X≈0根W≈300、行高与默认相同（差≤0.05），第二行X/W/Y差≤0.05；初始sel1点击甲行右侧X+W-6后sel0/OnChange1且仅甲Checked；纵向组默认三项W<280，block后三项X≈0/W≈300，点乙右侧后sel1/OnChange1/乙Checked。临时命中探针已删。新+既有Radio/A11y/CheckboxGroup测试PASS1.446s `.audit/r190-radio-block-formal.log`。完整ant-mobile PASS25.653s、samples/mobile PASS2.519s；docs覆盖PASS6.180s；gofmt/diff-check/vet/internal check/lint0过；apidiff仅新增Compatible RadioBlock无Incompatible；golden1556/16不变、无r190探针。
- **门禁/边界**：第一次最终全仓全绿（ant25.116s、ant-mobile38.978s、samples51.079s、samples/mobile5.389s、docs/tutorial82.095s、habit-mobile19.752s、gallery12.068s、gallery-mobile5.739s等），第二次最终全仓全绿（ant28.796s、ant-mobile48.195s、samples60.548s、samples/mobile14.772s、docs/tutorial81.481s、habit-mobile17.894s、gallery12.019s、gallery-mobile4.717s等）。只加RadioBlock并调整纵向RadioGroup根宽度（横向组不改），不改构造/禁用/OnChange/AriaLabel/图标文字/绘制；不新增组级API。无新截图/golden；仅Light300×100默认字体默认vs false像素与宽度/点击断言；未验Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR、禁用+block、长文案/窄屏/横向组block/Row父容器/嵌套滚动/动态切换、块级行键盘/焦点/读屏外观。未新增纵向组根旧版整图对比，由默认行宽度和全仓回归保护。旧backlog保留，goal active，审计§198。

### Round 189：ant-mobile CheckboxGroup 补齐 disabled 整组禁用（新 Option CheckboxGroupDisabledAll(bool)；默认 false；与逐项 []bool 取或；已选保留但点击不切换/不回调）（2026-12-27，goal round 189）

- **对照/发现**：上游`checkbox/group.d.ts`有disabled?:boolean，`group.js:5-18`默认false放GroupContext，`checkbox.js:25,48`有效disabled=props.disabled||context.disabled；本地CheckboxGroup只有CheckboxGroupDisabled([]bool)逐项切片，缺一个整组禁用开关，动态items需自己补全true切片。RadioGroup可用RadioDisabled(true)不受影响。
- **实现**：`ant-mobile/checkbox.go:193` config加disabledAll bool默认false；`:211`新Option `CheckboxGroupDisabledAll(b bool)`；`:256` disabled=cfg.disabledAll || (idx<len(cfg.disabled)&&cfg.disabled[idx])。true走原checkRow禁用（40%淡化、Disabled、不挂钩点击/键盘），已选Checked保留、点击不改set/不回调；false仍逐项切片生效。示例demos_official.go:433原“通知方式”CheckboxGroup显式传false供docs覆盖、视觉不变。
- **验证**：新`uiux_checkbox_group_disabled_test.go:10 TestUIUXMobileCheckboxGroupDisabledAll` Light420×120，items甲乙丙初始set{0}：默认与显式false整图bytes.Equal、所有Disabled false，ClickAt乙后set.Has1/changes1；true且逐项全false时三项Disabled、仅甲Checked true，点乙/甲后set仍{0}/changes0；false+逐项{false,true,false}时仅乙Disabled，点乙无变化，点甲取消、点丙选中→set{2}/changes2。新+既有Checkbox/Radio测试PASS1.117s `.audit/r199-checkbox-group-disabled-formal.log`。完整ant-mobile PASS23.578s、samples/mobile PASS1.996s；docs覆盖PASS5.888s；gofmt/diff-check/vet/internal check/lint0过；apidiff仅新增Compatible CheckboxGroupDisabledAll无Incompatible；golden1556/16不变、无r199探针。
- **门禁/边界**：第一次最终全仓全绿（ant43.867s、ant-mobile72.241s、samples77.322s、samples/mobile5.998s、docs/tutorial88.077s、habit-mobile19.260s、gallery9.684s、gallery-mobile3.263s等），第二次最终全仓全绿（ant24.989s、ant-mobile39.468s、samples61.516s、samples/mobile9.451s、docs/tutorial81.744s、habit-mobile23.667s、gallery6.982s、gallery-mobile6.951s等）。只加CheckboxGroup整组bool禁用，不改构造签名/逐项切片/垂直布局/OnChange/AriaLabel，不传播到组外Checkbox，RadioGroup不改；未加maxCheckbox/allCheckbox等。无新截图/golden；未逐像素验证禁用40%淡化/图标、键盘禁用（代码未挂钩但未另按键）、聚焦/读屏遍历、Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR、动态items/切片长度/混合禁用外观。旧backlog保留，goal active，审计§197。

### Round 188：ant-mobile Input 补齐 clearIcon（新 Option InputClearIcon(svg string)；空串回落 CloseCircleFill；自定义 SVG 同 Token 颜色/尺寸；像素差异仅图标盒内）（2026-12-27，goal round 188）

- **对照/发现**：上游input.d.ts公开clearIcon:ReactNode，input.js:14默认CloseCircleFill，`:127-143`清除按钮渲染mergedProps.clearIcon。本地Input清除图标写死`IconCloseCircleFill`，无自定义入口，无法换Outline等SVG，是可见配置缺项。
- **实现**：`ant-mobile/input.go:29` config增clearIcon string；`:68`新Option `InputClearIcon(svg string)`（只收SVG源码，对应上游clearIcon）；`:186-190`空串回落IconCloseCircleFill，否则用既有Icon(icon, IconSizeDIP(tok.FontSize(7)))，沿用清除盒tok.Light/Pressed Weak/Margin8/Padding4/KeepFocus/角色/文案，不改清除条件/onClear。示例demos_more.go:81显式传默认IconCloseCircleFill供docs覆盖、视觉不变。
- **验证**：新`uiux_input_clear_icon_test.go:11 TestUIUXMobileInputClearIcon` Light300×100，value abc/AllowClear/onlyShowClearWhenFocus=false：plain与InputClearIcon("")整图bytes.Equal；plain与InputClearIcon(IconCheckOutline)图不等；Find(loc().Clear)的X/Y/W/H差≤0.05；全图diff changed>0且outside=0（仅清除盒内变化）；自定义清除holdClick后value=""且按钮消失。与既有Input清除/输入测试合计7顶层PASS0.930s `.audit/r198-input-clear-icon-formal.log`。完整ant-mobile PASS13.009s、samples/mobile PASS1.444s；docs覆盖PASS4.921s；gofmt/diff-check/vet/internal check/lint0过；apidiff仅新增Compatible InputClearIcon无Incompatible；golden1556/16不变、无r198探针。
- **门禁/边界**：第一次最终全仓全绿（ant20.468s、ant-mobile38.265s、samples45.498s、samples/mobile4.734s、docs/tutorial61.981s、habit-mobile18.761s、gallery6.914s、gallery-mobile3.092s等），第二次最终全仓全绿（ant24.883s、ant-mobile37.937s、samples45.762s、samples/mobile4.982s、docs/tutorial58.535s、habit-mobile12.304s、gallery8.640s、gallery-mobile2.591s等）。只支持SVG源码字符串替换图标，不收ReactNode/Bitmap/自定义颜色尺寸/独立按压；SVG需currentColor才继承Token颜色，自带fill不随主题；无效SVG未验。图标空串回落默认，不改清除/焦点/onChange/onClear。像素实证仅Light300×100默认字体、一个IconCheckOutline与默认对比；Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/复杂有色SVG/密码禁用只读/长文本/窄屏/拖动键盘未测；无截图/golden；旧backlog保留，goal active，审计§196。

### Round 187：ant-mobile Input 补齐 onlyShowClearWhenFocus 与 onClear（默认true不变；false未聚焦也显示清除且不抢焦点；新 InputOnClear 在清空/onChange后触发）（2026-12-27，goal round 187）

- **对照/发现**：上游input.js`:12-16`默认onlyShowClearWhenFocus:true；`:60-67` shouldShowClear=clearable&&value&&!readOnly，仅focus模式下再要求hasFocus；clear click：setValue→onClear（`:127-143`），无未聚焦时补focus。本地Input旧conditions写死focus-only、无onClear、且无条件field.Focus，SearchBar则已有同族焦点选项。
- **实现**：`ant-mobile/input.go:27-28,84` config加onlyShowClearWhenFocus/onClear，默认onlyShowClearWhenFocus true；`:54 InputOnlyShowClearWhenFocus(b bool)`、`:60 InputOnClear(fn func())`；`:163`条件`value=="" || readonly || (onlyShowClearWhenFocus && !focus.Get())`；`:181-190`点击Clear记wasFocused，依次value.Set("")→onChange→onClear→wasFocused时field.Focus。保留InputAllowClear、默认无按钮、KeepFocus/清空后继续输入/程序Set不触发onClear。示例demos_more.go:78-83显式true+onClear回显已清除，无新示例。
- **验证**：新`uiux_input_clear_options_test.go:9` Light300×100默认/显式true未聚焦隐藏聚焦显示；false未聚焦即显、未聚焦holdClick清空后按钮消失且Focused false、Set("xy")无需聚焦再显、已聚焦清除后仍Focused true并可输入"ok"、只读隐藏。`:105` onClear：初始0，未聚焦清除后value="" changes1 clears1且回调见空值；程序Set清空clears仍1；Focus/Type("d") changes2 clears1；再聚焦清除changes3 clears2。新旧Input/SearchBar/TextArea/A11y共12测PASS1.005s `.audit/r197-input-clear-formal.log`。完整ant-mobile PASS31.744s、samples/mobile PASS3.379s；docs覆盖PASS8.116s；gofmt/diff-check/vet/internal check/lint0过；apidiff新增InputOnClear/InputOnlyShowClearWhenFocus兼容项、无Incompatible；golden1556/16不变、无r197探针。
- **门禁/边界**：第一次最终全仓全绿（ant23.428s、ant-mobile37.481s、samples45.997s、samples/mobile5.109s、docs/tutorial61.860s、habit-mobile14.552s、gallery8.376s、gallery-mobile6.915s等），第二次最终全仓全绿（ant25.532s、ant-mobile38.578s、samples44.255s、samples/mobile4.904s、docs/tutorial56.180s、habit-mobile10.765s、gallery7.325s、gallery-mobile2.371s等）。只加两Option；clearIcon/enterKeyHint/onEnterPress/min-max/clearable别名/命令式InputRef未做，TextArea/SearchBar未改；disabled可见性未核验；焦点用holdClick实证不声称覆盖真实所有路径。实证仅Light300×100默认字体，Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/密码/禁用/只读聚焦组合/长文本/回调改值/无AllowClear显式组合未另测；无截图/golden；旧backlog保留，goal active，审计§195。

### Round 186：ant-mobile Selector 补齐 description 副文案（新 Option SelectorDescriptions([]string)；空/越界不显示；有描述卡片37→55.2px；FontSizeMain/Weak 居中第二行）（2026-12-27，goal round 186）

- **对照/发现**：上游`selector.js:61-63`每个option可在标签下渲染`.adm-selector-item-description`，CSS `:40-43`用FontSizeMain/Weak；本地Round183只补showCheckMark，items仍纯[]string，固定37px且无副文案入口，无法展示主副两层信息。
- **实现**：`ant-mobile/selector.go:194` config增descriptions；`:226`新Option `SelectorDescriptions(descriptions []string)`按items索引对齐、空/越界不显示。`:320-337`无描述保持H37/Padding(0,16)，有描述Padding(8,16)自然撑高；`:367-380`有描述用Column居中标签+Weak/FontSizeMain/LineHeight1.4/SingleLine描述，其余选中Wathet/主色标签/三角/禁用/点击/多选/可访问语义不变。示例demos_official.go:472原三列杯型加“约240/360/480ml”副文案供docs覆盖、无新增示例。
- **验证**：`uiux_selector_descriptions_test.go:13 TestUIUXMobileSelectorDescriptions` Light390×120：无描述H37±0.05，有描述RoleListItem名“小杯 约 240ml”等、高55.2±0.15、等宽124.667三列；描述y29 h18.2紧接标签y8 h21，标签/描述/首项中心差≤0.1；点中杯selected迁移；空串/越界不显示且只有中杯55.2、其余37；SelectorMulti带描述显示/高≥55/点击set.Has(1)/Selected。新测与既有Selector/showCheckMark/a11y共9测PASS1.216s `.audit/r196-selector-desc-formal.log`。离屏图`.audit/r196-selector-descriptions.png`目检通过、r196探针已删。完整ant-mobile PASS21.956s、samples/mobile PASS1.604s；docs覆盖PASS5.566s；gofmt/diff-check/vet/internal check/lint0过；apidiff仅新增Compatible SelectorDescriptions无Incompatible；golden1556/16不变、无r196探针。
- **门禁/边界**：第一次最终全仓全绿（ant36.484s、ant-mobile43.507s、samples53.671s、samples/mobile4.365s、docs/tutorial67.727s、habit-mobile18.252s、gallery8.403s、gallery-mobile3.525s等），第二次最终全仓全绿（ant30.588s、ant-mobile49.443s、samples62.328s、samples/mobile6.481s、docs/tutorial80.577s、habit-mobile17.926s、gallery8.070s、gallery-mobile3.447s等）。只新增索引对齐字符串副文案；默认37px/API签名不变；只支持string，不收ReactNode label/description/富文本、fieldNames、泛型值、自定义CheckMark；空串不占位、越界不显示、描述单行不支持多行/未验证超长截断；未新增动效。像素/Rect仅Light390×120默认字体中文三列与少量描述，多选只基本显示/高度/点击；Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/窄屏/极长文案/无列数换行/禁用选中+描述/动态更新等未另测；无独立golden；旧backlog保留，goal active，审计§194。

### Round 185：ant-mobile Tabs 补齐 stretch（上游默认true；页签按文字基数等分剩余宽度，TabsStretch(false)还原紧凑；墨条随拉伸居中/铺满；Resize重算）（2026-12-27，goal round 185）

- **对照/发现**：上游`tabs.js:20,267`+`tabs.css:27-32`默认stretch=true，wrapper `flex:auto`等分剩余宽度（含左右12px）；本地旧Tabs仅内容宽（58/92/58总208@390），默认不拉伸。`ScrollView`横向无界无法靠Grow（探针测直接Grow/改Row+Overflow/嵌套Fill Row均失败），最终保留原ScrollView、测容器宽后显式等分。
- **实现**：`ant-mobile/tabs.go:58 TabsStretch(b bool) TabsOption`；`:79`默认stretch true（有意校正默认外观，false恢复旧紧凑可横滑）；`:109,140,153-163` stretchExtra信号+labelWidths+Dynamic宽度`labelW+24+extra`；`:298-325`读win/row Size(0时Bounds)并夹取窗口宽，`extra=max(0,(viewW−Σ(labelW+24))/N)`，变化时Set并下一轮重排；溢出extra0原横滑保留。`:334-339` auto墨条改按文字宽居中（full/fixed随拉伸后页签）；上轮模式回归显式TabsStretch(false)隔离。示例TabsDemo主例传true、动态墨条演示传false并更新说明，覆盖Option两值。
- **验证**：新`ant-mobile/uiux_tabs_stretch_test.go:15 TestUIUXMobileTabsStretch` Light390×140：默认与显式true逐字节同、false图不同；bounds紧凑58/92/58=208，默认118.667/152.667/118.667=390、每项增量60.667且连续；auto内芯32居中、full实心117铺满、fixed实心28居中；Resize(200)回紧凑58、(390)恢复118.667。PASS0.05s `.audit/r195-tabs-stretch-test.log`；Tabs相关回归PASS0.448s `.audit/r195-tabs-stretch-formal.log`。完整ant-mobile PASS20.989s、samples/mobile PASS2.063s；gofmt/vet/internal check/lint0/diff-check过；apidiff本轮新增仅Compatible `TabsStretch: added`、无Incompatible；docs覆盖PASS5.416s；golden1556/16不变、无r195探针。
- **门禁/边界**：第一次最终全仓全绿（ant24.115s、ant-mobile38.415s、samples50.337s、samples/mobile4.212s、docs/tutorial59.041s、habit-mobile12.930s、gallery9.359s、gallery-mobile8.419s等），第二次最终全仓全绿（ant22.949s、ant-mobile39.882s、samples45.672s、samples/mobile4.394s、docs/tutorial56.837s、habit-mobile13.848s、gallery9.581s、gallery-mobile3.793s等）。只补Tabs stretch并有意将默认外观改为上游默认拉伸；TabsStretch(false)可还原紧凑；不改颜色/字号/padding/点击/键盘/禁用/内容/滚动算法；direction RTL/autoScroll/自定义线宽CSS变量、Capsule/Jumbo/ant.Tabs未做。手动等分按文字宽+24为基准，不声称等同浏览器flex亚像素；实测仅Light390×140默认字体2/4/2字中文标签和390→200→390 Resize，未测Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/窄屏横滑像素/英文超长单字/禁用选中/动态items/嵌套容器动态resize/连续亚帧/false下full/fixed其它组合；无截图/golden；旧backlog保留，goal active，审计§193。

### Round 184：ant-mobile Tabs 补齐 activeLineMode 墨条宽度模式（TabsActiveLineMode / Kind / Auto·Full·Fixed；默认auto不变；fixed固定30px居中）（2026-12-27，goal round 184）

- **对照/发现**：上游`tabs.js:19,107-118,261` activeLineMode默认auto：auto=内部tab文字宽/left，full=外层wrapper宽/left（含左右各12px），fixed=30px居中；本地旧tabs.go总按start+12、宽-24算，等同auto却无配置入口，无法铺满整页签或固定30px，是可见指示器几何缺项。
- **实现**：`ant-mobile/tabs.go:20,23-25,36,59` 新类型TabsActiveLineModeKind、常量TabsActiveLineAuto/Full/Fixed、tabsConfig.activeLineMode、Option `TabsActiveLineMode(mode TabsActiveLineModeKind)`；`:282-286` 墨条Effect按模式算tx/tw（auto原公式、Full start/整宽、Fixed dip30居中、未知回落auto），保留初帧Jump/后续clamped inkSpring与滚动；其它页签几何/颜色/点击/键盘/禁用/内容/滚动不变，默认与显式Auto逐像素相同。`samples/mobile/demos_extra.go:567 TabsDemo` 保留原面板示例并追加可交互auto/full/fixed模式选择（实际使用类型/三常量/Option，未改注册数）。
- **验证**：新`ant-mobile/uiux_tabs_active_line_mode_test.go:15 TestUIUXMobileTabsActiveLineModes` Light390×140：默认与Auto整图bytes.Equal；四子测auto/full/fixed/unknown，按RoleTab Bounds算几何、uiuxMobileTabsInk纯主色内芯扫描（圆角抗锯齿使实心宽=几何−2，±1容差）：首页实心32/56/28，点更长标题并停稳后auto/full变宽66/90、fixed保持28且居中迁移、selected==1。既有InkClamped/ScrollClamped(Tabs/Capsule/Jumbo)及全部Tabs族测试PASS，目标最终1.119s `.audit/r194-tabs-line-mode-formal.log`。完整ant-mobile PASS44.816s、samples/mobile PASS3.295s；docs覆盖7.314s、unknown追加后最终5.481s；gofmt/diff-check/vet/internal check/lint0过；apidiff仅5项Compatible added（Kind/Option/三常量）无Incompatible；golden1556/16不变、无r194探针。
- **门禁/边界**：第一次最终全仓全绿（ant35.254s、ant-mobile52.868s、samples78.121s、samples/mobile6.870s、docs/tutorial109.151s、habit-mobile24.803s、gallery13.011s、gallery-mobile6.599s等），第二次最终全仓全绿（ant33.708s、ant-mobile49.649s、samples56.012s、samples/mobile5.984s、docs/tutorial79.977s、habit-mobile23.468s、gallery8.992s、gallery-mobile4.069s等）。只补Tabs activeLineMode构建期Option，默认auto/既有API/页签布局/点击/动画框架/滚动不变；stretch/direction RTL/autoScroll、自定义fixed宽/CSS变量、Capsule/Jumbo/ant.Tabs未做；未知Kind回落auto是本地容错。像素实证只Light390×140默认字体中文2/4字标签四路径，Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/窄屏溢出/短英单字/禁用选中/连续切换亚帧未另测；无截图/golden；旧backlog保留，goal active，审计§192。

### Round 183：ant-mobile Selector 补齐 showCheckMark（新 Option 控制选中项右下角勾选三角；默认true；false仅隐藏勾仍保留选中态/点击）（2026-12-27，goal round 183）

- **对照/发现**：上游`selector.js:12-16`默认`showCheckMark:true`，`:63-65`仅`active && props.showCheckMark`时渲染右下20×16主色三角+白勾；本地`selector.go:341-359`只要选中就无条件Draw，没有隐藏开关，调用方无法保留Wathet底/主色字而隐藏勾选标记。
- **实现**：`ant-mobile/selector.go:193,248` selectorConfig增`showCheckMark`并在selectorOf默认true；`:218`新增公开Option `SelectorShowCheckMark(b bool)`（nil仍跳过）；`:351` Draw条件`!isActive(idx) || !cfg.showCheckMark`。false仅隐藏三角/白勾，Wathet底、主色字、Selected/Role、禁用、点击/键盘、单选取消/多选切换、OnChange及网格/换行全不变。Selector与SelectorMulti共用。示例`demos_official.go:470-471`显式传true（默认同视觉，供docs覆盖）。
- **验证**：新`ant-mobile/uiux_selector_check_mark_test.go:10 TestUIUXMobileSelectorShowCheckMark` Light300×120：默认与显式true整图逐字节相同；右下最后15×16区精确主色像素默认/true≥20、false为0；三者Wathet选中底仍在；false甲Selected+Focusable、文案在，点乙后信号1且乙Selected/甲false、乙主色像素仍0。既有7个Selector/可访问测试PASS，目标包1.205s `.audit/r193-selector-checkmark-formal.log`。完整ant-mobile PASS35.044s、samples/mobile PASS2.108s；docs覆盖PASS5.868s；gofmt/diff-check/vet/internal check过、lint0；apidiff仅兼容新增SelectorShowCheckMark无Incompatible；golden桌面1556/移动16不变、无r193探针。
- **门禁/边界**：第一次最终全仓全绿（ant33.878s、ant-mobile54.516s、samples92.078s、samples/mobile5.368s、docs/tutorial101.416s、habit-mobile15.727s、gallery9.644s、gallery-mobile3.772s等），第二次最终全仓全绿（ant39.025s、ant-mobile51.110s、samples62.738s、samples/mobile10.447s、docs/tutorial73.037s、habit-mobile18.364s、gallery12.904s、gallery-mobile8.334s等）。只补showCheckMark布尔开关，不改既有签名/默认true/37px几何/选中颜色/点击逻辑/可访问语义；仅隐藏图形，无动画；不支持上游description/ReactNode label、fieldNames、自定义CheckMark/icon回调或泛型值，仅字符串项。像素实证只Light300×120默认字体单选，多选像素/Dark/Compact/HighContrast/自定义主题/RTL/ReduceMotion/禁用选中+隐藏/长文案/窄屏/DPR未另测；无独立golden；旧backlog保留，goal active，审计§191。

### Round 182：ant-mobile ResultPage 新增完整形态 ResultPageWith（头部状态图标/标题/描述/详情折叠/主次按钮；保留旧简版）（2026-12-27，goal round 182）

- **对照/发现**：上游`result-page.js/css/d.ts`是完整整页结果（主色大圆背景、状态图标、标题/描述、details超过3条折叠、底部主/次按钮），d.ts公开primaryButtonText/secondaryButtonText与on*Click、--background-color。本地旧`ResultPage(content)`仅SafeArea+居中包装，示例手工用Result/Button仿造局部，缺头部/详情折叠/内置按钮区。
- **实现**：新 `ant-mobile/resultpage.go:100 ResultPageWith(content func(), opts ...ResultPageOption)`，旧ResultPage不动。导出ResultPageDetail/Option/Status/Title/Description/Icon/Details/PrimaryButton/SecondaryButton/BackgroundColor（:9-69）；状态映射图标(:73-86)，默认info/默认主色。根Draw按header实宽比例画440vw大圆下弧（:129-141）、32px白图标、FontSize10白标题、60%白FontSize6描述、details前3条可展开/收起(:176-215)、正文上移100(:221-229)、底部次前主后等高Large solid Block按钮(:231-255)。全走MobileToken/既有Button，无新依赖未改MyGo。samples/mobile ResultPageDemo改620px完整With（等待支付/成功两态覆盖所有新导出），末尾保留200px旧ResultPage兼容示例以过inventory；不在16张移动golden内。
- **验证**：`ant-mobile/uiux_result_page_test.go:9 TestUIUXMobileResultPageFull` Light390×620等待态、标题/描述/正文/前3条details、第4条初始隐藏、点展开/折回、主次按钮各回调1、默认蓝色顶部像素；`:71 TestUIUXMobileResultPageStatusIcon` 5状态映射。目标两测PASS `.audit/r192-resultpage-formal.log`（包0.597s），既有Result/ResultPage/ResultStatusSemanticsAndDocs同轮PASS；离屏图`.audit/r192-resultpage-light.png`目检并通过，探针已删。完整ant-mobile PASS27.233s、samples/mobile PASS3.013s（先因旧ResultPage无直接调用失败，补旧版示例后过）；docs覆盖PASS6.250s；gofmt/diff-check/vet/internal check过；lint首报测试QF1001已修并复跑0 issues；apidiff仅11个Compatible added、无Incompatible；golden桌面1556/移动16不变。
- **门禁/边界**：第一次最终全仓全绿（ant30.812s、ant-mobile52.659s、samples75.036s、samples/mobile8.561s、docs/tutorial106.009s、habit-mobile36.474s、gallery12.214s、gallery-mobile6.687s等），第二次最终全仓全绿（ant33.474s、ant-mobile56.628s、samples79.186s、samples/mobile5.353s、docs/tutorial103.336s、habit-mobile22.901s、gallery10.574s、gallery-mobile5.287s等）。只新增With完整形态，旧ResultPage(content)签名/样式/居中不动、需调用方迁移；只收字符串和同步func()回调（无ReactNode/details任意节点/Promise错误流/事件对象），title空不校验、没有默认正文或强制按钮；背景只收s.Color，弧线是按头部实宽440vw比例的Painter.Fill近似、不是DOM原生层，极端宽度/缩放/折行未验；仅Light390×620默认字体/一次静态目检，Dark/Compact/HighContrast/RTL/ReduceMotion/长文案/窄屏/DPR/焦点顺序未逐项测，未加独立golden；旧backlog保留，goal active，审计§190。

### Round 181：ant-mobile PullToRefresh 补齐 refreshingText / completeText 文本props（新 Option：默认回落 Locale；自定义加载中与刷新成功文案）（2026-12-27，goal round 181）

- **对照/发现**：上游`pull-to-refresh.d.ts:5-8`公开pulling/canRelease/refreshing/completeText，js:13-31,145-153按status渲染；上轮本地完成态/延时已有但只能靠全局Locale改文案，无按实例覆盖refreshing/complete文案入口。
- **实现**：`ant-mobile/swipe.go:480-481,502-508,607-613` ptrConfig加refreshingText/completeText；新Option `PullToRefreshRefreshingText(text string)`、`PullToRefreshCompleteText(text string)`；空串回落 `Locale.PullLoading`/`Locale.PullDone`。沿用shown/completed/completeDelay状态机/几何/原生手势/默认文案不改；ReactNode/renderText/pullingText/canReleaseText仍未做。示例demos_extra.go:1119-1120传默认文案值供docs覆盖、基线不变。
- **验证**：`uiux_pull_refresh_complete_test.go:122 Test...TextOptions`自定义「正在同步」「同步完成」只在各自阶段出现、默认文案/内容不受影响；既有completeDelay三子测与PTR两测PASS `.audit/r191-pull-refresh-text-formal.log`。完整ant-mobile PASS37.752s、samples/mobile PASS2.701s；apidiff新增Compatible两export；go gates/lint0/docs覆盖7.884s过，golden不变。
- **门禁/边界**：第一次最终全仓全绿（ant28.082s、ant-mobile38.370s、samples48.208s、docs/tutorial69.715s、habit-mobile11.966s、gallery11.026s等），第二次最终全仓全绿（ant30.485s、ant-mobile50.738s、samples71.573s、docs/tutorial91.568s、habit-mobile13.752s等）。只新增两字符串文案覆盖，不改其他文案/几何/API既有签名；pulling/canRelease阶段/ReactNode/renderText/headHeight/threshold/Promise错误流未做；r191探针直接信号complete 100ms diffPixels0/animfalse，但Tester无公开overscroll、真实手势fired0，原生spinner完成态未验证；仅Light390×300直接信号测试，Dark/Compact/RM等未测；旧backlog保留，goal active，审计§189。

### Round 180：ant-mobile PullToRefresh 补齐完成态与 completeDelay（默认500ms「刷新成功」→收起；新增 PullToRefreshCompleteDelay；旧false立即回弹无完成态）（2026-12-27，goal round 180）

- **对照/发现**：上游`pull-to-refresh.js:13-18,54-84`默认completeDelay500，onRefresh resolve后status complete显示completeText，sleep500后才reset收起。本地旧直接把external refreshing交给MyGo，false立即回弹且从不显示Locale.PullDone(已预留)。
- **实现**：`ant-mobile/swipe.go:478-604` ptrConfig加completeDelay默认500；新公开Option `PullToRefreshCompleteDelay(d time.Duration)`默认500、<=0立即。内部shown/completed信号桥接：external true→false时completed true并排timer，到期清completed并shown=false让MyGo收起；再刷新取消旧timer恢复loading；MyGo手势回调先确保external true再OnRefresh，同步false立刻beginComplete。overlay按completed显示Locale.PullDone「刷新成功」否则PullLoading。locale注释PullDone已接入；示例demos_extra.go:1118用默认500ms新Option供docs覆盖、基线不变。
- **验证**：新增`uiux_pull_refresh_complete_test.go:34` default500 loading→done→timer后消失；自定义1200ms/800仍done、重新true取消timer且1500后仍loading/timers0；delay0立即无done。既有PullToRefresh两测PASS `.audit/r190-pull-refresh-formal.log`。完整ant-mobile PASS36.898s、samples/mobile PASS2.648s；apidiff0新增Compatible PullToRefreshCompleteDelay；go gates/lint0/docs覆盖6.860s过，golden不变。
- **门禁/边界**：一次示例gofmt门禁失败已gofmt修复并重跑通过；第一次最终全仓全绿（ant23.863s、ant-mobile37.829s、samples46.134s、docs/tutorial81.342s、habit-mobile9.175s、gallery8.888s等），第二次最终全仓全绿（ant27.553s、ant-mobile48.852s、samples57.066s、docs/tutorial66.185s、habit-mobile12.970s等）。只补完成态时长/文案与延时收起，不改手势/几何/颜色/API既有签名；PullDown/PullRelease仍预留；Promise错误流/自定义pullingText等未做；原生spinner是否仍转未改；仅Light390×300直接驱动信号测试，真实触摸桥接未正式测，Dark/Compact/RM等未测；旧backlog保留，goal active，审计§188。

### Round 179：ant-mobile Swiper 自动播放补齐 autoplayInterval 并修复非loop末页永久停表（对齐 swiper.js runTimeSwiper；reverse评估后未发布）（2026-12-27，goal round 179）

- **对照/发现**：上游`swiper.js:22-26,188-215,231-239`公开autoplayInterval默认3000ms；每timeout后无条件续排，非loop swipeTo边界夹住仅页不变、timer不死。旧本地swiper.go间隔写死3s；非loop越界直接return停表。旧探针page1→2→末页2后next0/okfalse/timers0，手动Set0后仍无timer，再等3s不前进。
- **实现**：`ant-mobile/swipe.go:102,115,149,155,204,210-221`：配置新增autoplayInterval(time.Duration)；新公开Option `SwiperAutoplayInterval(d time.Duration)`默认3s、非正回退3s；timer用cfg间隔；loop按mod回绕，非loop越界停当前页但续排schedule，next!=cur才Set。默认行为/现有API/RM不自动/loop语义不变。示例demos_extra.go:639加默认间隔选项供docs覆盖、基线不变。reverse试做后撤回（PageView有限track 0→2会正向滑两页，不能向后回绕，未发布半成品API）。
- **验证**：新`uiux_swiper_autoplay_test.go:23`正向1.2s循环page/OnChange序列1→2→0→1且每tick续timer、interval0回退3s；`:89`非loop500ms 1→2→2后timer仍存，手动Set0后下一tick自动到1；既有Swiper三测PASS `.audit/r189-swiper-autoplay-formal.log`。完整ant-mobile PASS28.062s、samples/mobile PASS2.343s；apidiff0仅新增Compatible `SwiperAutoplayInterval`，docs覆盖4.450s。
- **门禁/边界**：gofmt/vet/internal check/lint0全过；golden1556+16不变；第一次最终全仓全绿（ant25.820s、ant-mobile41.479s、samples53.442s、docs/tutorial61.694s、habit-mobile16.131s、gallery12.288s等），第二次最终全仓全绿（ant31.686s、ant-mobile46.529s、samples67.995s、docs/tutorial83.604s、habit-mobile14.464s等）。只加interval+非loop续排；reverse未发布、拖动暂停/重置timer未接；实证仅Light390×200默认字体3页、page/OnChange/timer未逐帧位移；Dark/Compact/RM/RTL/拖动等未测，旧backlog保留，goal active，审计§187。

### Round 178：ant-mobile NoticeBar 补齐 delay/speed 上游 props（NoticeBarDelay / NoticeBarSpeedDIP；默认2s/50不变；0延迟与非法速度回退回归）（2026-12-27，goal round 178）

- **对照/发现**：上游`notice-bar.js:13-14,24-31,53-55`公开delay(ms,默认2000)、speed(px/s,默认50)，用于首个timeout与Math.round(distance/speed)s。本地Round176/177已对齐默认值/整秒/Resize状态机，但delay写死2s、speed写死50，缺自定义配置面。
- **实现**：`noticebar.go:20-30`默认const marqueeDefaultDelay2s/marqueeDefaultSpeedDIP50；`marqueeDuration(distancePx,speedDIP)`用传入speed并保1s下限防0时长timer。`:74 NoticeBarDelay(time.Duration)`（<=0立即）、`:81 NoticeBarSpeedDIP(float32)`（默认50；非正/NaN/Inf回退50）；配置新增delay/speedDIP，`:218`用cfg speed，`:227`用cfg delay；Round177状态机不变，无既有API破坏。示例`demos_more.go:276-277`用默认参数两选项保证docs覆盖且基线不变。
- **验证**：新增`uiux_noticebar_motion_test.go:216 Test...DelaySpeedOptions`：Delay500ms/Speed100→首轮约7s、1s文本X左移>60px、次轮约10s；Speed0回退默认→repeat12首轮32s；Delay0→首帧即Animating约7s。既有整秒/Resize/NoticeBar三测PASS `.audit/r188-noticebar-options-formal.log`。完整ant-mobile PASS33.167s、samples/mobile PASS2.008s；apidiff0（新导出仅Compatible added）、docsite覆盖5.747s。
- **门禁/边界**：gofmt/vet/internal check/lint0全过；golden1556+16不变；第一次最终全仓全绿（ant29.031s、ant-mobile46.838s、samples53.897s、docs/tutorial69.688s、habit-mobile18.278s、gallery11.247s等），第二次最终全仓全绿（ant32.970s、ant-mobile57.990s、samples66.594s、docs/tutorial82.042s、habit-mobile18.928s等）。只新增delay/speed选项，默认2s/50不变；time.Duration/裸DIP float32，负delay/非法speed回退；极端高speed 1s下限为本地安全偏差；实证仅Light390×120默认字体长公告，Dark/Compact/RM/DPR等未测；MutationObserver仍未做，旧backlog保留，goal active，审计§186。

### Round 177：ant-mobile NoticeBar 跑马灯 Resize 跟随对齐 notice-bar.js ResizeEffect（宽窗停滚复位、恢复窄窗立即重播、动画中变宽即停）（2026-12-27，goal round 177）

- **对照/发现**：上游`notice-bar.js:39-45,58-64`：delay锁2s后才start；start先判`container>=text`命中即停并清transform/duration（在running早退之前）；否则running早退/用当前尺寸重算；transitionend再start；ResizeEffect尺寸变化调start。本地旧`started`+捕获旧tw/bw只启动一次。探针宽窗Resize800后旧仍next13.968s/timers1/animtrue；动画中变宽旧仍next13.404/timers1/animtrue。
- **实现**：`ant-mobile/noticebar.go:149-203`状态机 timer/delayDone/running/hasTransform；`stopMarquee`取消timer+Jump0；`start()`读当前`txt/box.Size().Get()`，tw<=bw立即停滚复位，running/RM早退，初始/后续取当前tw/bw并沿用整秒marqueeDuration，timer回调模拟transitionend再start；2s timeout只解锁delayDone；`ui.Effect`随尺寸信号重跑。API/2s默认/50px基准/首轮后续距离/linear/关闭/RM/颜色布局不变。
- **验证**：`uiux_noticebar_motion_test.go:106 Test...ResizeFollow`（窄→delay前宽→无timer/原位/2s静止→回窄立即timer+1s真实左移>10px）；`:162 Test...DuringAnimationStops`（滚1s已左移→Resize800立即停表/Animatingfalse/X回静态基线±1→2s无残留）；既有Round176时长:21与NoticeBar三测全PASS `.audit/r187-noticebar-formal.log`。旧/新probe `.audit/r187-noticebar-resize-{before,after}.log`，r187 probe已删。
- **门禁/边界**：完整ant-mobile PASS24.924s；gofmt/vet/internal check/lint0/apidiff/docsite覆盖过；golden1556+16预期不变；第一次最终全仓全绿（ant30.083s、ant-mobile43.273s、samples48.501s、docs/tutorial56.412s、habit-mobile12.458s、gallery10.694s等），第二次最终全仓全绿（ant21.735s、ant-mobile33.797s、samples37.644s、docs/tutorial44.222s、habit-mobile12.635s等）。仅Light390×120↔800×120默认字体长公告Resize；不改文本测量/MutationObserver/delay-speed选项/外观API；Dark/Compact/RM等Resize未测，旧backlog保留，goal active，审计§185。

### Round 176：ant-mobile NoticeBar 每段跑马灯时长取整到整秒对齐 notice-bar.js（旧精确线速小数秒；定时器回归）（2026-12-27，goal round 176）

- **对照/发现**：antd `notice-bar.js:13-14`默认delay2000ms/speed50px/s；`:46-53`首轮distance=text.offsetWidth、后续container.offsetWidth+text.offsetWidth；`:55` `transitionDuration=${Math.round(distance/speed)}s`→每段整秒，`:56`滚到-textWidth，CSS linear。本地默认/距离/方向/linear已对但用精确线速小数秒。NextTimer探针：repeat12首轮32.368s→应32s、后续39.168→39s；plain首轮13.768→14s、后续20.584→21s，偏差-0.368～+0.416s。
- **实现**：`ant-mobile/noticebar.go:24-31`新增内部`marqueeDuration(distancePx)`：`time.Duration(math.Round(distancePx/(marqueeSpeedPxPerMs*1000)))*time.Second`，加`math`导入；`:173-177`用同一distance算`dur:=marqueeDuration(dist)`。不改2s延迟、50px/s基准、首轮/后续瞬移起点终点、linear、循环、RM、关闭清理/外观/API。
- **验证**：新增`uiux_noticebar_motion_test.go:21 TestUIUXMobileNoticeBarScrollDurations`表驱动repeat12/plain，读NextTimer首轮约32/14s、后两轮各约39/21s；Tester剩余量给±100ms帧步余量（旧偏368/232ms仍红）。红灯`.audit/r186-noticebar-formal-before.log`；修复后新测+既有TestNoticeBar/CloseStopsMarqueeTimer/CloseButton全PASS（`.audit/r186-noticebar-formal.log`）。r185/r186临时probe已删。
- **门禁/边界**：完整ant-mobile PASS26.649s；gofmt/vet/internal check/lint0/apidiff/docsite覆盖过；golden1556+16预期不变；第一次最终全仓全绿（ant27.835s、ant-mobile50.902s、samples64.969s、docs/tutorial83.762s、habit-mobile21.331s、gallery9.240s等），第二次最终全仓全绿（ant31.910s、ant-mobile49.526s、samples64.343s、docs/tutorial88.135s、habit-mobile14.481s等）。仅Light390×120默认字体两条长中文公告定时器；不改文本测量/运行时resize-mutation/新增delay-speed选项/API；Dark/Compact/RM等未逐帧。另复核未改Passcode caret(MyGo原生)、Mask clamp(过冲0.000081不可见/像素384ms量化)、Notification共享容器600+200ms；旧backlog保留，goal active，审计§184。

### Round 175：ant-mobile Skeleton 扫光逐周期对齐 CSS ease（1.4s infinite；旧为线性相位；像素重心回归）（2026-12-27，goal round 175）

- **对照/发现**：antd `skeleton.css:11-14` animated背景`background-size:400% 100%`、`animation:adm-skeleton-loading 1.4s ease infinite`；`:32-39` background-position100%→0%，CSS ease(.25,.1,.25,1)每周期作用。本地`skeleton.go:54`旧`phase=UnixMilli()%1400/1400`线性推进高光带；1.4s周期/颜色/几何/ReduceMotion对，曲线错。Tester虚拟时钟Light300×100单块实测重心：raw.1886旧42.49px→新59.42px；raw.2464旧53.52→106.00；raw.3043旧69.90→162.32；raw.3621旧89.85→197.85；raw.4200旧115.00→216.18。
- **实现**：`ant-mobile/skeleton.go:54-57`改`phase := easeCSS(float32(p.Now().UnixMilli()%1400)/1400)`并标skeleton.css:14；复用既有`easeCSS=cubicBezier(.25,.1,.25,1)`（motion.go:55）。不改1400ms、渐变/颜色/bandW=.8W、16ms重绘、ReduceMotion、间距/API。
- **验证**：新增`uiux_skeleton_motion_test.go`:16/40像素重心与几何模型，`:83 TestUIUXMobileSkeletonMotionEasing`采25帧，正式log`.audit/r184-skeleton-motion-formal.log`: `samples ease=12 linear=12 maxErrEase=0.30px oldLinearErr=107.98px`（阈值≤.6px、旧linear≥50px）；`:117 Test...Period`整1.4s逐字节回初态+ReduceMotion350ms静止。既有`uiux_picker_family_loading_test.go:249-260`固定+200ms在新曲线落到块外静态段而失败，改为跨周期最多18次65ms采样遇像素变化即通过（仍证明CascadeView loading动画）。旧/新probe `.audit/r184-skeleton-motion-{before,after}.log`，r184 probe已删。
- **门禁/边界**：既有TestSkeleton/CascadeViewLoadingSkeleton/CascaderLoadingSkeleton+新2测PASS；完整ant-mobile PASS17.129s；gofmt/vet/internal check/lint0/apidiff/docsite覆盖过；golden1556+16预期不变；第一次最终全仓全绿（ant29.790s、ant-mobile46.425s、samples61.523s、docs/tutorial91.610s、habit-mobile13.903s、gallery13.395s等），第二次最终全仓全绿（ant28.139s、ant-mobile43.178s、samples45.514s、docs/tutorial63.769s、habit-mobile20.109s等）。仅Light300×100单titleless块离散25帧；Dark/Compact/RM等未逐帧（RM此块静止已测）；不改其它动画/API；旧backlog、ImageViewer/PageView保留，goal active，审计§183。

### Round 174：ant-mobile PasscodeInput 错误抖动逐段对齐 CSS ease-in-out（旧MyGo关键帧默认Linear；3×100ms不变）（2026-12-27，goal round 174）

- **对照/发现**：antd `passcode-input.css:44`（`:73`同）`animation:100ms ease-in-out 0s 3 ... adm-shake-horizontal`，关键帧0,-4,5,-1,8,0,-8,1,-5,4,0每10ms；本地misc.go shake.Play关键帧只有At/Value无Ease→MyGo文档`Ease nil=Linear`，每10ms段直线折线而非CSS每段ease-in-out(.42,0,.58,1)。Repeat:2=首发+2=3次100ms正确，值/时长没改。Tester虚拟时钟+outer.Bounds.X实物：旧Linear偏差1.065px。
- **实现**：`motion.go:56`新增内部`easeInOutCSS=cubicBezier(.42,0,.58,1)`；`misc.go:85-103` frames保留At/Value，i从1起设`frames[i].Ease=easeInOutCSS`，`Repeat:2`不变。只改错误抖动段曲线；无API/布局/外观/时长/回调变化。
- **验证**：新增`uiux_passcode_shake_motion_test.go:38 TestUIUXMobilePasscodeShakeEasing`，用`c.Now`虚拟时钟+outer实际Pose X对每采样点比对CSS期望；正式`.audit/r183-passcode-shake-formal.log`: stop304ms samples18 baseX24 maxErrEase0.000px oldLinearErr1.065px；断言ease≤.12px且旧线性≥.5px。旧/新probe `.audit/r183-passcode-shake-{before,after}.log`（r183 probe已删）；Dropdown开合已真动（`.audit/r183-dropdown-motion-before.log`，probe删、未改Dropdown）。
- **门禁/边界**：既有Passcode test全PASS；完整ant-mobile PASS16.062s；gofmt/vet/internal check/lint0/apidiff无变化/docsite覆盖过；golden预期1556+16不变；第一次最终全仓全绿（ant23.751s、ant-mobile38.516s、samples45.459s、docs/tutorial50.759s、habit-mobile13.956s等），第二次最终全仓全绿（ant27.918s、ant-mobile45.160s、samples53.355s、docs/tutorial62.988s、habit-mobile14.455s等）。仅Light300×120默认字体初始error抖动；caret blink/其它动画未改；Dark/Compact/RM/DPI未逐帧；旧backlog、ImageViewer/PageView等未做项保留，goal active，审计§182。

### Round 173：ant-mobile Collapse 箭头旋转方向对齐 antd rotate(-180deg)（由+180改逆时针；中点方向像素回归）（2026-12-27，goal round 173）

- **对照/发现**：antd `collapse.css:2-10`箭头 `transform:rotate(0)`→active `rotate(-180deg)`，`transition:all ease .3s`；MyGo Rotate正角顺时针。本地`collapse.go`旧`Rotate:180`导致展开/收起中间帧与antd镜像，终态±180重合静态截屏看不出。探针Light390×200箭头Light像素、排除#eee底线：旧+180近90°帧tipDelta=-3.27/-3.56（左尖）；高度spring另核实：MyGo transition.go:590把propCollapse夹[0,1]，红盒探针展开0→22→60→90→109→120、收起120→96→58→28→9→0无越界，故不改高度spring。ImageViewer slides.js tension250 clamp vs PageView ui.Snappy无侵入替换，登记未做。
- **实现**：`collapse.go:122` `Rotate:180`改为`Rotate:-180`；`:113-114`注释标antd rotate(-180deg)与MyGo正角顺时针。不改300ms easeCSS、尺寸/颜色/布局/终态/交互/API。
- **验证**：新增`uiux_collapse_arrow_motion_test.go:22 uiuxCollapseArrowScan`（仅右端箭头，tipDelta=中行AvgX-上下行AvgX）；`:77 TestUIUXMobileCollapseArrowDirection`展开/收起各逐帧取近90°（高>宽且差最大）帧，tipDelta>1（右尖逆时针），中间active0/-1、收起终态回对称tipDelta≈0。改后中点+3.03/+3.56、收起+4.02/+3.11/+2.90；旧/新log`.audit/r182-collapse-arrow-{before,after}.log`，高度log`.audit/r182-collapse-motion-probe.log`，r182探针已删。正式新测0.02s+既有CollapseToggle/StateMotionActivation PASS；完整ant-mobile PASS20.314s。
- **门禁/边界**：gofmt/diff-check/vet/internal check/lint0/apidiff无变化/docsite覆盖均过；golden预期1556+16不变；第一次最终全仓全绿（ant24.818s、ant-mobile38.977s、samples48.892s、docs/tutorial50.977s、habit-mobile13.240s等），第二次最终全仓全绿（ant29.375s、ant-mobile51.866s、samples55.739s、docs/tutorial66.573s、habit-mobile16.836s等）。仅Light390默认字体/300ms中点方向；不改高度/终态/曲线细节；Dark/Compact/RM等未逐帧；ImageViewer PageView、Mask未做，旧backlog保留，goal active，审计§181。

### Round 172：ant-mobile JumboTabs 自动横向滚动补齐 use-tab-list-scroll 的 clamp（无过冲）（2026-12-27，goal round 172）

- **对照/发现**：antd `jumbo-tabs.js:41-47`调用`utils/use-tab-list-scroll.js:7-15`（scrollLeft useSpring `{tension:300,clamp:true}`，默认mass1/friction26），与Capsule共用；Jumbo无墨条，仅ScrollMask+自动滚动。Round171留下Jumbo未改；Round172探针Light390×180十项Title+Desc“说明”，切第7项：初始选项九X548，终态307.5；旧raw spring最低300.882（多滚约6.618px）→302.935→307.676回弹→307.5（frame21）。
- **实现**：`misc.go:220-223`仅将Jumbo `scrollSpring`（`:222`）改为复用`clampedSpringAnimation(SpringOptions{Mass1,Stiffness300,Damping26})`（popup.go:78-101）；`:420 ScrollTo`自动无过冲。Mask仍原spring（`:223`），不改布局/外观/键盘/API，无新符号。
- **验证**：扩展正式`uiux_tabs_motion_test.go:125 TestUIUXMobileTabScrollClamped`表驱动新增`:137 jumbo`（十项Title+Desc，390×180；沿用逐帧X单调、>=final-.02、有中间帧、稳定后再帧不动断言）。clamp后探针548→493.821→408.737→346.532→314.109→307.5后恒307.5至停稳；旧/新log`.audit/r181-jumbo-scroll-{before,after}.log`；r181探针已删。三入口表/new+Jumbo既有测试PASS，完整ant-mobile PASS21.283s。
- **门禁/边界**：gofmt/diff-check/vet/internal check/lint0/apidiff无变化/docsite覆盖均过；golden预期1556+16不变；第一次最终全仓全绿（ant30.845s、ant-mobile49.409s、samples71.550s、docs/tutorial87.406s、habit-mobile11.566s等），第二次最终全仓全绿（ant28.580s、ant-mobile46.339s、samples51.729s、docs/tutorial60.795s、habit-mobile16.839s等）。只Light390×180默认字体Jumbo（Tabs/Capsule同表）；Mask未改、Dark/Compact/RM/RTL等未测；Duration+Easing采样中断时不保留原spring速度；旧backlog保留，goal active，审计§180。

### Round 171：ant-mobile Tabs/CapsuleTabs 墨条与自动滚动补齐 react-spring clamp（无过冲）（2026-12-27，goal round 171）

- **对照/发现**：antd-mobile `tabs.js:57-64`墨条x/width、`:67-73`scrollLeft均`{tension300,clamp:true}`（默认mass1/friction26）；`:77-83`mask也clamp。本地`tabs.go:77`墨条与`:287`滚动用`{Mass1,Stiffness300,Damping26}`ζ≈.75无clamp，Capsule`:361`同参。Tabs探针：终态墨条x129..160,w32，旧spring中途maxX163/w35回弹；自动滚动选第7项终态x9=307.5，旧spring先到299.451（多滚约8px）→307.714回摆→307.5。末项目标在MaxX会遮内部过冲，故必须测中部目标。
- **实现**：`tabs.go:77`inkSpring、`:361`scrollSpring改为复用Round170的`clampedSpringAnimation(SpringOptions{Mass1,Stiffness300,Damping26})`（popup.go:78-101）以原Progress首次到1前轨迹Duration+Easing钳[0,1]；Tabs`lineX/W`与`:287`ScrollTo、Capsule`:539`ScrollTo均无过冲。Mask原spring未改；不改布局/选项/API，JumboTabs/TabBar不在范围。
- **验证**：新增`uiux_tabs_motion_test.go:42 TestUIUXMobileTabsInkClamped`（仅扫头部底8行避开主色文字）：clamp后墨条13→26→67→102→122→129、宽恒32、最大右缘160，单调逼近且至少一中间帧、停稳129..160；旧spring曾max163/w35。`:124 TestUIUXMobileTabScrollClamped`表驱动Tabs/Capsule：选第7项逐帧选项九X单调降、始终≥终态-0.02、有中间帧、再推进一帧无回弹；Capsule/Tabs均PASS。探针log`.audit/r180-tabs-*`（r180探针已删）；完整ant-mobile PASS27.334s。
- **门禁/边界**：gofmt/diff-check/vet/internal check/lint0/apidiff无变化/docsite覆盖均过；golden预期1556+16不变；第一次最终全仓全绿（ant23.025s、ant-mobile39.176s、samples47.761s、docs/tutorial57.486s、habit-mobile17.549s等），第二次最终全仓全绿（ant24.989s、ant-mobile46.886s、samples55.409s、docs/tutorial68.348s、habit-mobile17.252s等）。只Light390默认字体Tabs/Capsule逐帧；Mask未改、Dark/Compact/RM/RTL未另测；中途再切选中/滚动按Duration过渡不保留原spring速度；旧backlog保留，goal active，审计§179。

### Round 170：ant-mobile Popup/CenterPopup 恢复 react-spring 入退场动画（两拍生命周期+ghost、无回弹、Modal/Dialog焦点）（2026-12-27，goal round 170）

- **真实发现/对照**：antd-mobile `popup.js:37-57,93-112`（mass.4/tension300/friction30/precision.1 四向平移）、`mask.js:46-56`（mass1/tension250/friction30/precision.01/clamp）、`center-popup.js:25-33`（mass1.2/tension200/friction25/clamp 的scale.8→1+opacity）。旧代码虽写三组spring与Enter/Exit，但用`ui.Show`一帧建/销毁分支，实测真实点击后首帧Both anim=false/frame=false直接终态、关闭一帧清空无ghost。原因：MyGo只有父已laid才Enter，新Overlay子父同帧新建；Show关闭直接dispose。仅改For仍不Enter。
- **实现**：`ant-mobile/popup.go:124-170`三信号alive/shown/rows+Watch：开→alive true，Show/Overlay先只建Modal layer；AfterFrame在已布局帧后shown true，内层For才建顶层带Enter/Exit的mask/body，使Enter执行；关→shown false让For ghost完成spring，OnCleanup rows--归零且open false才alive false关层解除Modal；rows==0立即关层处理内容未建就取消。`:171-248`保留旧mask无Enter（立即可点）仅Exit opacity；Bottom/Top/Left/Right body在For顶层执行popupSlideSpring四向Pose。Center把opacity+scale动画上移到顶层全屏透明card(≈`:330`)，绕屏心缩放surface不缩mask。
- **焦点**：内容初建成时才`.Modal()`一次（空层时设会找不到子）并`layer.Focus()`使其内焦点Tab到首控件；`dialog.go:122`/`modal.go:129`给RoleDialog根`.AutoFocus()`，Dialog/Modal动画首帧仍聚焦标题容器，ghost结束层关闭后归还触发元素。普通Popup即时焦点由旧首按钮改为层容器（可Tab进入首控件）。
- **无回弹**：原center spring实测峰值W160.432>终态160；MyGo无Clamp，新增`popup.go:78-101 clampedSpringAnimation`用同`SpringOptions.Progress`采样首次到1的Duration+Easing并钳[0,1]；仅Center用，重测峰值=160.000单调不越过。Mask/Popup滑动仍原spring；不声称mask逐帧数值等同react-spring。
- **验证**：新增`uiux_popup_motion_test.go:37` PopupSpringMotion（Bottom白body top终态180、退场约settled180→首帧203→50ms262，mask shade 0<50<base单调淡出，停稳文案/背景清零+焦点归还；Center首帧~128.6×64.3、峰值160.000终态160×80、opacity shade单调、退场ghost/清理/焦点）。`:291`退场50ms重开恢复→再关干净+归还焦点；`:353`Modal RoleDialog标题聚焦/Esc归还。`popup_modal_test.go:86`焦点陷阱测试改为等真实退场ghost结束才验焦点归还，不放松开内焦点/Tab环路。完整ant-mobile PASS30.853s；探针r179已删。
- **全仓回归修正（测试）**：首次全仓暴露 `habit-mobile TestHabitOrphanLastFiredPrunedAndNewReminderFires` 只等2帧即点“保存提醒”，此时Bottom正从屏下滑入、按钮物理在窗口外；该测试点击前复用既有`settleHabit(tt)`，业务保存/触发断言不变；habit-mobile全包3.625s通过，无业务生产改动。
- **门禁/边界**：gofmt clean、git diff --check、vet、internal check、golangci-lint 0 issues（3条QF1001已修）、ant/ant-mobile apidiff无变化、docsite覆盖、无示例/API改动，桌面1556+移动16 golden预期不变；第一次最终全仓全绿（ant24.423s、ant-mobile40.909s、samples48.101s、docs/tutorial56.062s、habit-mobile12.169s等），第二次最终全仓全绿（ant27.619s、ant-mobile47.749s、samples53.068s、docs/tutorial57.886s、habit-mobile10.839s等）。两拍多约一帧入场启动延迟；mask不播进入opacity；Center中断重开用Duration非原spring速度；通用Popup初焦点为layer；Dark/Compact/RM等未另逐帧。Toast已有Round26逐帧；Tabs等其它动画及旧backlog保留，goal active。

### Round 169：ant-mobile PopoverMenu 按压项 ::after 底部1px整宽补线（GroupPressed 绝对overlay；末项按CSS裁剪）（2026-12-27，goal round 169）

- **真源/边界**：antd-mobile `popover-menu.css:50-57` 可用项`:active:not(disabled)`背景border色且`::after{position:absolute;width:100%;bottom:-1px;left:0;border-bottom:1px solid border-color}`；list overflow hidden裁掉末项outside1px；disabled不画。本地Round165只有Pressed背景，缺向下补宽线（只影响非末项边界左20px padding，以及最后项下面被裁处）。无新API。
- **实现**：`ant-mobile/popovermenu.go:84`行attrs加Position Relative、`:94`Row链`.Group()`；`:115-125`仅!Disabled在Row.Children末尾加绝对Box `Left/Right0, Bottom(-tok.Space(.25)), Height1, Background(Transparent), GroupPressed(Background(border))`。abs不占布局；父list Overflow Clip裁末项outside；Disabled不加overlay；Dark沿用已派生border。首版Bottom(-1)被internal/check判裸间距，改`-tok.Space(.25)`=1px后通过，像素同。
- **验证**：探针`.audit/r178-pressedline-probe.log`（r178 probe已删）：idle边界y124左padding白，Press编辑后x4..123纯#eee238，CancelPress后恢复白255且events空/open真；Press最后分享row内y220=238但底外y222 x+8=244非238（被Clip）。正式`uiux_popovermenu_test.go:118-164`新增idle白、Press offsets 0/4/19/20/60/100/119全部238、Cancel恢复/无事件、末项belowLast≠238断言，整个菜单3子测PASS；完整ant-mobile PASS37.470s。静态gates见收尾；不触发静态画面，黄金预期不变。
- **边界**：仅可用项的按压outside1px线及Clip；Light实测新增像素，Dark同border路径未另逐像素；disabled无overlay按CSS；其它PopoverMenu未移植API/滚动条常显边界及旧backlog（Notification、Menu、ghost、ReduceMotion、Tooltip离开、TextInput滚动等）保留，goal active。静态gates全过（gofmt clean/diff-check/vet/internal check/lint0 issues/ant&ant-mobile apidiff无变化/docsite覆盖），最终全仓`go test ./... -count=1 -timeout 300s`全绿（ant28.985s、ant-mobile40.045s、samples54.491s）；仅按压体感补线，桌面1556+移动16 golden不变。

### Round 168：ant-mobile PopoverMenu 限高滚动条对齐 antd 4px圆角 #ddd 拇指（MyGo悬停时绘制）（2026-12-27，goal round 168）

- **真源/范围**：antd-mobile `popover-menu.css` `.list-scroll{padding-right:2;overflow-y:scroll}`；`::-webkit-scrollbar{width:4px}`、`::-webkit-scrollbar-thumb{border-radius:4px;background:#ddd}`，无轨道/hover变色。本地Round165滚动用MyGo默认6px主题色，§173/§174登记未仿写。本轮仅改菜单maxCount超限ScrollView的滚动条样式，不改布局/其它滚动区/全局主题。
- **实现**：`ant-mobile/popovermenu.go:133-156`在超限ScrollView链`.ScrollbarStyle(ui.ScrollbarStyle{TrackWidth:dip4,ThumbWidth:dip4,Radius:dip4,Flush:true,Thumb/Hover/Active:thumb})`，Track留空透明；颜色token派生Light `darken(tok.Border,.07)` #eee→#ddd、Dark `darken(tok.Text,.039)` #e6→#ddd（不写裸Hex）；保留Height/Overflow Scroll/PaddingRight2/Children及行宽118/高度。
- **验证**：临时探针`.audit/r177-scrollbar-probe.log`+PNG before-hover/hover-content/hover-right目检（r177 probe已删）：空闲右缘无#ddd；hover后x120..123恰4列纯RGB221含圆角端，列纯像素数59,61,61,59对称、外侧无221，行bounds仍W118，菜单高96。正式`uiux_popovermenu_test.go:222-257`在max-count-scroll补断言：hover前x118..125无221→hover后4列各≥45/边外0/外列<内列且对称/行W118 →原Scroll仍令第三项可见；TestUIUXMobilePopoverMenu PASS；完整ant-mobile PASS28.301s。无API变化/静态golden不变预期。
- **边界**：仅PopoverMenu maxCount超限区，Light像素实测；Dark派生色/自定义/HighContrast未独立像素；MyGo仅hover或拖thumb时显示而WebKit常显、MinLength沿用24、未做惯性；按压::after整宽底线同旧其它滚动区/其它未移植API与旧backlog保留，goal active。静态gates全过（gofmt clean/diff-check/vet/internal check/lint0 issues/ant&ant-mobile apidiff无变化/docsite覆盖），最终全仓`go test ./... -count=1 -timeout 300s`全绿（ant31.444s、ant-mobile42.394s、samples59.381s）；PopoverMenu滚动样式仅hover绘制，桌面1556+移动16 golden不变。

### Round 167：ant-mobile FloatingBubble 拖动透明度补正式逐帧回归（0.8 CSS ease→松手回1；3px阈值/点击保持）（2026-12-27，goal round 167）

- **真源/范围**：antd-mobile `floating-bubble.css:41` transition opacity ease .15s；`floating-bubble.js:35-39`初值1，`:81-84` active?0.8:1，`:90-92` filterTaps纯点击不进入拖动。本地`float.go:298`已用`ui.NewAnimated(1, Animation{Duration:150ms,Ease:easeCSS})`，`:348-356` dx/dy<3 return、越3px `opacity.Set(.8)`，`:383-389` release/cancel `Set(1)`且保留dragged抑制点击；§130.4此前明确未测 FloatingBubble 拖动opacity，本轮无生产源码/API修改。
- **新回归**：`ant-mobile/uiux_floating_bubble_opacity_test.go:34::TestUIUXMobileFloatingBubbleDragOpacity`（helpers :11-24）Light220×140默认48×48主色bubble，在左内侧避开图标采样。断言按下/移动2px阈值内仍#1677ff且无动画/回调；移到+6px越阈值后Animating/FrameRequested=true、offset回调1、首帧非终态非硬切、多中间帧→停稳精确#4592ff（Primary×.8叠白）；松手首帧非终态→多中间色→精确回#1677ff，clicked=0、停稳无帧。诊断中初版手算elapsed漏算Tester.Frame自动推进误报48ms，复核文档后删错误时钟断言，不改生产。
- **验证/边界**：完整ant-mobile PASS11.478s；静态gates全过（gofmt clean/diff-check/vet/internal check/lint0 issues/ant&ant-mobile apidiff无变化/docsite覆盖），最终全仓`go test ./... -count=1 -timeout 300s`全绿；仅新增测试，桌面1556+移动16 golden不变。仅Light默认主色48px白底单点像素，不覆盖Dark/Compact/自定义色/高对比、其他采样点、offset/spring/磁吸与精确150ms墙钟或逐点easing曲线；§130列出的Toast/Popup/Tabs等动画、Dropdown简化、Notification等旧backlog保留，goal active。静态gates全过（gofmt clean/diff-check/vet/internal check/lint0 issues/ant&ant-mobile apidiff无变化/docsite覆盖），最终全仓`go test ./... -count=1 -timeout 300s`全绿（ant33.383s、ant-mobile36.178s、samples110.479s）；仅新增测试，桌面1556+移动16 golden不变。

### Round 166：ant-mobile Popover 12方位对齐 + antd 15×8圆角楔形箭头随锚点定位（默认Top居中）（2026-12-27，goal round 166）

- **真源/缺口**：antd-mobile `popover/index.d.ts` Placement12项+Deprecated8别名；`normalize-placement.js`旧8→现代-start/-end；`popover.js:19`默认Top，`:78-87`offset12/shift padding4/flip/arrow padding12；`arrow.js` SVG viewBox30×16圆角楔形 path，`popover.js:54-63,93-118`+css wrapper8 icon15×8四向旋转外伸8。旧本地仅4方位、默认Bottom且Start左对齐，箭头固定left/top16的8×8旋转方块。
- **API/实现**：`ant-mobile/popover.go:22-35`新增8个现代常量Bottom/Top/Left/Right Start/End（共12）；`:180 normalizePopoverPlacement`接受旧topLeft等8别名；`:204 popoverSideAlign`映射Side+style.Alignment（无后缀Center/start Start/end End）；`:81`默认Top；`:147 AttachTo`带Align+Offset12，由MyGo flip/EdgeMargin4；`:156 DrawOver`取实际AttachedPlacement，`:252 drawMobilePopoverArrow`沿锚点中心并夹12px、`:236 mobilePopoverArrowShape`为antd path0.5倍15×8圆角楔形。旧方块箭头代码删除。PopoverMenu共用生效。
- **验证**：临时探针`.audit/r175-popover-alignment-probe{,2}.log`+6张PNG目检（r175 probe已删）：20值几何匹配（bottom center x120/start150/end90；top y80.20264；left x18/rightx222；left center y136.00131/start140/end132.00264），start/end箭头中心仍锚点x180。正式`ant-mobile/uiux_popover_placement_test.go:58::TestUIUXMobilePopoverPlacements`25子测（12现代+8别名+default Top）PASS；`:188::TestUIUXMobilePopoverArrow`7子测PASS：bottom白宽1,4,4,6,8,10,12居中; top12,12,10,8,6,4,2; left12,10,9,7,6,4,2; right2,4,6,7,9,10,12; 翻面用actual side。Round165菜单测试唯一有意变化：默认Top居中→顶部锚点翻下、宽窗口水平夹x4（原x24）全PASS；完整ant-mobile PASS13.601s。
- **示例/边界**：`samples/mobile/demos_more.go:673,757,776`描述并显式演示原Popover `PopoverBottomStart`、PopoverMenu `PopoverBottomEnd`。默认由旧Bottom改Top；无后缀沿锚点居中（旧Start）；-start/-end/旧别名兼容新增。依赖MyGo flip/EdgeMargin4，无DOM传感/局部滚动测量/floating-ui回退链；未知值fallback Bottom居中；箭头15×8按SVG path未做视口裁切尖端最高8.119亚像素；Round165菜单::after底线/原生滚动条等边界及旧backlog保留，goal active。静态gates全过（gofmt clean/diff-check/vet/internal check/lint0 issues/ant apidiff无本轮变化/ant-mobile apidiff新增8方位常量兼容+既有4项/docsite覆盖），最终全仓`go test ./... -count=1 -timeout 300s`全绿；桌面1556+移动16 golden不变。

### Round 165：ant-mobile 补齐 Popover.Menu 菜单气泡（PopoverMenu / PopoverMenuItem / 全局 OnAction / maxCount 滚动）（2026-12-27，goal round 165）

- **真源/缺口**：antd-mobile v5.43.0 `popover/index.d.ts`的静态子导出`Menu`及`popover-menu.d.ts`（Action含text/icon/disabled/key/onClick；props继承Popover另actions/maxCount/onAction）；`popover-menu.js:9-18,20-24,31-56`全局onAction→隐藏→item.onClick、disabled不响应、maxCount固定n×48且超限才scroll；`popover-menu.css`/`patch.css` padding0、list min120 overflow hidden、item padding-left20、icon20/pad-right8、text padding14/20/14/0+top1分隔线、disabled .4、:active背景border色(light#eee/dark#333)，dark .9黑底+patch #333。本地Popover旧仅content，无菜单入口。
- **实现/API**：新`ant-mobile/popovermenu.go:12` `PopoverMenuItem{Text,Icon,Disabled,Key,OnClick}`；`:22 PopoverMenuOnAction(func(item PopoverMenuItem)) PopoverOption`；`:28 PopoverMenuMaxCount(n int) PopoverOption`；`:48 PopoverMenu(anchor,open,actions,opts ...PopoverOption)`复用Popover方向/箭头/深浅/关闭。`popover.go:36,122-136,166-171`菜单分支Padding0/MinWidth120、浅色阴影/原圆角，dark bg90%黑、border/active由darken(tok.Text,.78)默认得#333。`:66 renderPopoverMenu`绘制列表/图标/分隔/禁用40%/Pressed背景；选择顺序OnAction→closePop(onClose)→OnClick，disabled guard；maxCount超限用ScrollView+右padding2。
- **验证**：正式`ant-mobile/uiux_popovermenu_test.go:37::TestUIUXMobilePopoverMenu`三子测PASS（Light390×320/Dark390×240）：浅色行x24 W120、首Y=锚点下12、项相接，图标墨迹；分隔RGB238仅文字起、hover白/按压238、禁用无事件不关闭、Release后关闭且events=`[action:share,close,click:share]`；dark blank(3,3,3)、seam/按压(51,51,51)；maxCount2高96、第三项初始bounds0、Scroll(0,120)后可见且不越界。探针`.audit/r174-popovermenu-probe{,2}.log`+PNG light/dark/maxcount目检，r174 probe已删。完整ant-mobile PASS6.221s、samples/mobile PASS2.039s（16移动golden不变）、docsite覆盖PASS。
- **示例/边界**：`samples/mobile/demos_more.go:673,766-782`在PopoverDemo保留原气泡并新增操作菜单按钮（编辑/分享/禁用删除、MaxCount2、OnAction），更新描述。仅Text string/内置SVG icon string，Key string；不任意ReactNode/ui.Element/命令式ref；按压行未另绘::after整宽底线，滚动用MyGo原生条非WebKit4px；颜色走theme token；HighContrast/自定义主题未逐字节，暗色仅静态像素；旧backlog（其它ant-mobile未移植API等）保留，goal active。静态gates全过（gofmt clean/diff-check/vet/internal check/lint0 issues/ant apidiff无本轮变化/ant-mobile apidiff兼容新增4项/docsite覆盖），最终全仓`go test ./... -count=1 -timeout 300s`全绿；桌面1556+移动16 golden不变。

### Round 164：NumberInput 补齐 antd 组件 token handleVisible=true（NumberInputHandleVisible() 动作列常显）（2026-12-27，goal round 164）

- **真源/缺口**：antd 6.7.2 `input-number/style/token.js:4,17-18` `handleVisible ?? 'auto'`；仅true时handleOpacity1、handleVisibleWidth=handleWidth=controlHeightSM-lineWidth×2=22；`style/token.d.ts:24`类型只有`'auto'|true`。`style/index.js:171-200`初始宽/透明度取token，hover/focus到22/1；`:210-213`disabled/readonly隐藏。本地默认auto已实现但无true入口，§167/§170保留组件token handleVisible配置面。
- **实现**：`ant/control.go:68-70`私有`numHandleVisible`；`:131-138`兼容新增无参`NumberInputHandleVisible() ControlOption`（默认关→无参；antd无false值）置true。`ant/input.go:1089`条件改为`cfg.numHandleVisible || actionsHover.Get()`，复用同宽槽/Opacity1，故初始即最终态无展开动画帧；GroupFocusWithin/200ms/颜色高度按压/Disabled/ReadOnly/controls=false排除全不变。不新增Theme组件token API，以ControlOption等效提供。
- **验证**：正式`ant/uiux_numberinput_handle_visible_test.go:21::TestUIUXNumberInputHandleVisibleOption`五子测（Light standard360×180，初值3）：默认auto保持72→51→72/动作0；常显初始51/按钮bounds宽21右锚x92/非全白图标/静态无帧，悬停移出聚焦均保持，键盘↑3→4、点击4→5；controls=false及disabled/readonly+常显仍恒66且无按钮。完整`go test ./ant`PASS；docsite覆盖PASS。
- **示例/截图**：`samples/input/demo.go:91`描述更新、:955第一只NumberInput同时传HandleVisible与Plus/Minus图标，第二只仍controls(false)。`TestControlScreenshots`仅input-11四套变化，核对后删重生成PASS：light-std4058→4237B、dark-std4039→4281B、light-compact3973→4084B、dark-compact3807→3867B；其余1552不变、总数1556；目检四张常显图标/数字/边框/间距正常。
- **边界**：只提供auto(默认)与true(常显)语义，无`handleVisible=false`；无组件级Theme token API；默认auto与既有动效/布局不变，其他控件无改；逐帧像素仅Light standard，Dark/Compact只静态基线四张；旧backlog保留（NumberInput handleVisible配置面关闭），goal active。静态gates全过（gofmt clean/diff-check/vet/internal check/lint0 issues/apidiff兼容新增NumberInputHandleVisible: added+既有3项/docsite覆盖），最终全仓`go test ./... -count=1 -timeout 300s`全绿。

### Round 163：Popover / Popconfirm 补齐 antd 默认圆角16px楔形箭头（共享 drawPanelArrow；面板同色1px外轮廓适配）（2026-12-27，goal round 163）

- **真源/缺口**：antd 6.7.2 `es/popover/index.js:11,32,41,51,82-84` 经 Tooltip 渲染、`useMergedArrow(popoverArrow, contextArrow)`默认 true；`es/popover/style/index.js:44`根`filter: dropShadowPopover`、`:51`箭头背景colorBgElevated、`:84-85`getArrowStyle arrowShadow:false；`es/popconfirm/index.js:11,28,41,47,96`同样默认arrow true。本地`internal.PopupPanel`只有矩形shadow/1px t.Border，Popover/Popconfirm原先未挂箭头。
- **实现**：`ant/overlay.go:104`抽出共享私有`drawPanelArrow(p,panel,anchor,r,bg,border)`，Tooltip改调传Transparent（:90-91，行为不变）；Popconfirm(:331-333)与Popover(:429-431)在`panel=internal.PopupPanel`后DrawOver，填`internal.BgElevated(t)`并以`t.Border`1px描开放外轮廓。`:146 tooltipRoundedArrowOutline`为三段圆弧开放路径（每弧12段），`:173 tooltipRoundedArrowPath`Close为填充；四向按AttachedPlacement+rotation0/180/90/-90、offset12/top1、中心clampF，不占布局。因本地无路径模糊filter，纯白箭头在白底难辨，1px开放轮廓近似antd根drop-shadow轮廓光且不画基线穿面板。
- **验证**：正式`ant/uiux_popover_panel_arrows_test.go:23::TestUIUXPopoverPanelArrows`两子测（480×260 Light standard；anchor `{24,24,88,32}`、title.Y69、panelTop57）；panelTop-6..-3四行cx±12严格`####/######/##....##/##......##`，中心为白填充；旧无箭头全白必败。探针`.audit/r172-popover-arrow-probe{,2,3}.log`+PNG crop目检（r172 probe已删）：无轮廓只切蓝边难辨，加轮廓后清晰圆角楔形。旧Popover/Popconfirm/Tooltip/Motion回归PASS，完整`go test ./ant`PASS。
- **截图/边界**：`TestControlScreenshots`20张更新（theme-05/feedback-13/15/16/33各Light/Dark×standard/compact），精确核对后删重拍PASS；其余1536不变、总数1556。只补默认Popover/Popconfirm本体箭头：无自定义箭头/关闭API、无DOM传感器/自适应偏移/new tipFormatter，不实现antd多层dropShadowPopover filter（同色1px描边近似）；Tooltip/Slider动效位置内容不变，旧backlog保留，goal active。静态gates全过（gofmt clean/diff-check/vet/internal check/lint0 issues/apidiff既有兼容3项无新导出/docsite覆盖），最终全仓`go test ./... -count=1 -timeout 300s`全绿。

### Round 162：NumberInput controls 自定义步进图标（NumberInputUpIcon / NumberInputDownIcon；默认 Up/Down，空串回落）（2026-12-27，goal round 162）

- **真源/缺口**：antd 6.7.2 `input-number/index.js:82-87`：input模式默认upIcon=UpOutlined/downIcon=DownOutlined；controls对象可按`upIcon||upIcon`/`downIcon||downIcon`独立覆盖，空侧回落；`!controls||disabled||readonly`仍不显示。Round159只bool，§167.4留下对象图标边界。
- **API/实现**：`ant/control.go:70` `numUpIcon,numDownIcon` 私有字段；`:128-140` 兼容新增 `NumberInputUpIcon(svg string) ControlOption` / `NumberInputDownIcon(svg string) ControlOption`（svg用ant图标常量，如Plus/Minus；空串默认）。`ant/input.go:1181-1186` 仅按方向/非空替换 `glyph`，仍走既有 `Icon(...)`与朗读名/尺寸/颜色/步进；controls=false自然忽略。
- **验证/示例**：探针`.audit/r171-icon-probe.log`确认默认与Plus/Minus最小R皆102、<230非白像素18/35 vs28/37（<200阈值曾把细线Minus误判0，调阈值）。新正式`ant/uiux_numberinput_control_icons_test.go:14,64::TestUIUXNumberInputControlIcons` 四子测custom-plus-minus/only-up-plus/only-down-minus/empty-falls-back：两侧独立变/不变、空串与默认逐字节等、墨迹>0。全部NumberInput回归与docsite覆盖PASS。`samples/input/demo.go:91,953-954`第一只演示Plus/Minus；1556截图0变化（idle按钮隐藏），无golden更新。
- **边界**：仅SVG字符串两Option，任意ReactNode/字面controls对象/组件token handleVisible:true仍缺；Light standard实测，暗/紧凑由既有基线；旧backlog保留，goal active。静态gates全过（gofmt clean/diff-check/vet/internal check/lint0 issues；ant apidiff仅新增DownIcon/UpIcon兼容项与既有Controls，无破坏；docsite覆盖PASS）；最终全仓`go test ./... -count=1 -timeout 300s`全绿。

### Round 161：Slider/RangeSlider 值气泡箭头同步改用 antd 圆角16px楔形（与 Tooltip 共用圆弧几何；旧12×5三角关闭）（2026-12-27，goal round 161）

- **真源/缺口**：antd 6.7.2 `slider/SliderTooltip.js:32-37`直接渲染Tooltip，`useMergedArrow`默认show=true，故Slider/RangeSlider气泡箭头应是Round160同一`roundedArrow`（size16、外弧r4、尖弧r2、arrowOffset12）；Round160只改Tooltip本体，§152.4留下Slider自有drawTri旧12×5三角边界。
- **实现**：`ant/slider.go:159-177` arrowOffset/top=12/1、`ax=clampF(cx,b.X+12,b.X+bw-12)`；normal baseY=b.Y+bh-1/rotation180（向下），flipped baseY=b.Y+1/rot0（向上），复用同一 `tooltipRoundedArrowPath`；`p.Transform(ui.Scaling(scale,scale).Around(ox,oy), …Rotation(rotation).Around(ax,baseY)…)`后FillPath(inverse)，zoom-big-fast/退场/ReduceMotion/位置/text/翻转/API不变。
- **验证/边界**：探针`.audit/r170-slider-arrow-probe5.log`+PNG目检（r170 probe已删）：single向下y36..39暗宽9,7,5,3；range低/高10,8,6,4；flipped向上3,5,7,9；均等差2/居中/留气泡bbox。升级`ant/uiux_slider_bubble_arrow_test.go:35,88`从3–6行单调改严格4行+相邻差2+端点范围，4子测全PASS，旧三角不满足；完整Slider相关与`go test ./ant -count=1`PASS；1556截图0变化。只改Slider值气泡箭头，不改其它；旧backlog保留，goal active。静态gates全过（gofmt clean/diff-check/vet/internal check/lint0 issues/apidiff无新变更/docsite覆盖）；最终全仓`go test ./... -count=1 -timeout 300s`全绿。

### Round 160：Tooltip 箭头由12×5尖三角改为 antd 圆角16px楔形（外弧4/尖弧2，三段圆弧）（2026-12-27，goal round 160）

- **真源/缺口**：antd 6.7.2 `tooltip/style/index.js:105-107` `getArrowStyle(..., arrowShadow:false)` + `style/roundedArrow.js:2-78 getArrowToken/genRoundedArrow`：sizePopupArrow16、外角radius4、尖端radius2，基线宽16/可见高约5.515、纯背景填充无独立shadow；arrowOffset12。本地 `ant/overlay.go` 旧 `drawTri` 是12×5尖三角；Slider值气泡独立三角不动。
- **实现**：`ant/overlay.go:105-118` Tooltip DrawOver四方向改 `drawArrow`（rotation0/180/90/−90，基线仍伸入气泡1）；`ant/overlay.go:134-158` 新增私有 `tooltipRoundedArrowPath(cx,baseY)`：左外弧center(cx-8,baseY-4) r4 90→45、尖弧center(cx,baseY-3.515) r2 225→315、右外弧center(cx+8,baseY-4) r4 135→90，Path无ArcTo以每弧12段线平滑；offset夹取12。不改位置/文本/命中/无障碍/API。
- **验证/截图**：探针`.audit/r169-tooltip-arrow-probe2.log`：向上箭头气泡上方逐行暗宽`1,4,6,8,10`居中（旧三角更窄更尖）；向下`9,7,5,3`、不碰按钮顶。新正式`ant/uiux_tooltip_rounded_arrow_test.go:21::TestUIUXTooltipRoundedArrow`两子测逐行宽/居中/方向/间隙全PASS；旧TooltipArrow/HoverDelay/SliderArrow全PASS；完整ant PASS。1556 screenshot仅theme-06、feedback-15/23/27各四主题共16张变化，核对路径删重生成目检通过、余1540不变、总数1556、重跑TestControlScreenshots PASS。临时r169 probe已删，日志`.audit/r169-*`。
- **边界**：仅Tooltip箭头；Slider/RangeSlider独立旧12×5三角保留；不改dropShadow/DOM传感器/边距/API；旧backlog保留，goal active。静态gates全过（gofmt clean/diff-check/vet/internal check/lint0 issues/apidiff无新变更/docsite覆盖）；最终全仓`go test ./... -count=1 -timeout 300s`全绿。

### Round 159：NumberInput 补齐 antd `controls` 布尔开关（controls=false 无步进列、输入恒宽，键盘↑↓仍步进）（2026-12-27，goal round 159）

- **真源/缺口**：antd 6.7.2 `es/input-number/index.js:43,71-76,120`：InputNumber 公开 `controls` 默认true，`mergedControls=false`（显式false/disabled/readonly）给root加`without-controls`；`style/index.js:289-297` only controls生效时 suffix 才预留 `handleVisibleWidth`。本地已有 `handleVisible=auto` 自动收展与disabled/readonly隐藏，但调用方无controls=false配置面。
- **实现/API**：`ant/control.go:66-67` 私有 `numControlsOff`；`:116-121` 兼容新增 `func NumberInputControls(b bool) ControlOption`（默认不传true、false=隐藏）。`ant/input.go:870,1074` 条件加入 `!numControlsOff`：false不构建动作列/两个RoleButton并恢复普通右内边距（标准11），无新宽度/高度/默认行为改动；范围/步长/输入/OnChange及 `OnTextKey` ↑/↓步进全保留。
- **验证/示例**：探针`.audit/r168-numberinput-controls-probe.log`：360×180 Light pad24值3，default/true输入宽72→hover51且inc/dec各1；false恒66、inc/dec0、hover/focus仅边框色过渡并停帧；↑3→4、↓↓→2。新正式`ant/uiux_numberinput_controls_test.go:20::TestUIUXNumberInputControlsOption`三子测覆盖宽/按钮/停帧/键盘。`samples/input/demo.go:91,943-956` 第二步进示例改用 controls(false)，1556 screenshot仅input-11×四主题变化，删重生成目检通过（3/7两框无裁切）、余1552不变；docsite覆盖守卫PASS；`go test ./ant -run NumberInput` PASS。
- **边界**：仅bool controls；antd `{upIcon,downIcon}`对象图标、组件token handleVisible:true配置面仍缺；正式测Light standard，暗/紧凑由四张golden；旧backlog保留，goal active。静态gates全过（gofmt clean/diff-check/vet/internal check/lint0 issues；ant apidiff仅`Compatible changes: NumberInputControls: added`；docsite覆盖PASS）；最终全仓`go test ./... -count=1 -timeout 300s`全绿。

### Round 158：Table 展开图标改用真实空按钮方框+两线独立旋转，关闭 Right chevron 近似与错误 hover 底色（2026-12-27，goal round 158）

- **真源/偏差**：antd 6.7.2 `es/table/ExpandIcon.js:6-33` 默认只渲染空 button，`style/expand.js:47-87` 用 border + ::before/::after 两条1px currentcolor线：折叠before−180°/after0°→+，展开before0°/after90°→−，各`transform 300ms ease-out`；`style/index.js:195-196,234` halfInner=7、iconSize=17、scale=16/17，lineOffset3；底色固定 colorBgContainer，描边idle colorBorderSecondary。`operationUnit` 300ms all 只让 hover/focus→colorLinkHover、active→colorLinkActive currentcolor，背景none。旧Round75用32×32 Right chevron0→90近似；Round114改的hover FillSecondary底色也不是antd行为。§83.4/§122.4加后续注记，新§166关闭。
- **实现**：`ant/table.go:47,322-334` 每分支行持久 `tableExpandLines{before,after *ui.Animated}`（−180/0、0/90，300ms EaseOutCSS）；`:513-587` 重写展开button：标准17逻辑框scale16/17→视觉16×16、紧凑12×12，背景Surface、边框1、圆角t.Radius、描边/两线由AnimateColorTo 300ms EaseCSS（idle Text/BorderSecondary，hover/focus HoverLightColor，press ActiveColor）；绝对定位Box对应伪元素 clone，style.Rotate(Animated.Get)驱动帧。Role/Label/焦点/点击/展开语义/API/列宽行高不变。
- **验证/截图**：新`ant/uiux_table_expand_plus_minus_test.go:60::TestUIUXTableExpandArrowRotation`（保留原名）：视觉16×16+上/下边框非白外角白；权重度量idle行1078/列1932（+）、展开逐9轮中间帧后1288/262（−）、收起回712/1274（+），两向≥6帧中间态、子行/读屏名/持久focus蓝均断言；`:199::TestUIUXTableExpandIconHoverColorTransition`：idle线17/边248/底白→首帧中间色→线终态{105,177,255}/边{179,215,254}蓝、多帧300ms、底保持白；移出按钮再退行hover后线/边精确回idle；Tester.Focus也经中间色到蓝。`go test ./ant -count=1` PASS；1556 screenshot仅extra-38×四主题变化，精确删重生成目检通过余1552不变；gallery基线PASS。临时r167探针删、日志`.audit/r167-*`。
- **边界**：像素形状/颜色正式测只Light standard；紧凑/暗由探针与四张golden覆盖。pressed ActiveColor实现但Tester无法held-down逐帧回归；不改自定义expandIcon/表头全展开/Table filter/fixed/其它transition、行高缩进；旧backlog保留，goal active。静态gates全过（gofmt/diff-check/vet/internal check/lint0 issues含S1021修复/apidiff/docsite覆盖；新两测count3稳定）；最终全仓`go test ./... -count=1 -timeout 300s`全绿。无API变化，桌面1556仅extra-38四张更新。

### Round 157：ant-mobile SpinLoading / DotLoading 动效逐帧回归（2400ms/2000ms整周期逐字节闭环、RM静止）（2026-12-27，goal round 157）

- **对账/缺口**：docs16 §12.6.1/12.7 早记 SpinLoading 0.8s旋转+1.2s呼吸、DotLoading 2s三点；本轮核上游 `.audit/antd-mobile-5.43.0/.../spin-loading.{css,js}` 与 `dot-loading.js`，参数仍一致（stroke r15/stroke2/SquareCap/percent80↔30；rect x20+26i y16 8×8 rx2，SMIL y16;6;26;16;16 keyTimes0;.1;.3;.4;1 dur2s begin i*.2）。但此前只有构造/静态尺寸颜色/别名等价测试，未验证真实周期像素。探针`.audit/r166-loading-motion-probe.log`：像素确实变但Animating/FrameRequested=false（既有RepaintAfter绘制驱动）；周期探针2400/2000ms diffBytes=0。
- **新增（无生产代码变更）**：`ant-mobile/uiux_loading_motion_test.go:24::TestUIUXMobileLoadingMotionCycles` 复现有renderLoading（Light 220×160/pad24/gap12）：SpinLoading首帧16ms→Advance784→elapsed800ms（0.8s旋转同相、1.2s呼吸offset79.33→46）变化375字节≥20；再Advance1584到2400ms整图逐字节回初态。DotLoading Advance484→elapsed500ms变化96字节；再Advance1484到2000ms整图逐字节回初态。两子PASS。`:64::TestUIUXMobileLoadingMotionReduceMotion`：SetReduceMotion(true)后Spin/Dot 500ms整图逐字节不变、anim/req false。`uiuxCopyLoadingImage`仅RGBA拷贝。临时r166探针删，日志`.audit/r166-*`。
- **验证/边界**：完整ant-mobile PASS；无API/生产行为/golden变化。只锁默认Light standard的整周期/中段变化/RM静止，不逐帧断言弧角度或y亚像素、不覆暗/紧凑/自定义尺寸颜色、不改RepaintAfter架构。docs16加回归注记，docs20 §165；旧backlog保留，goal active。静态gates全过；最终全仓`go test ./... -count=1 -timeout 300s`全绿。

### Round 156：ant-mobile 旧 Loading 别名纠正为 DotLoading（三点跳动），不再误返 SpinLoading（2026-12-27，goal round 156）

- **对照/缺口**：antd-mobile v5.43.0 `es/components/loading/index.js` 是 `// Deprecated` 旧入口，默认导出 `DotLoading`（d.ts `LoadingProps=DotLoadingProps`），即三点 SMIL跳动；本地 docs16早已写Loading=Dot别名，但 `ant-mobile/loading.go:74` 误 `return SpinLoading(opts...)`（顶部/godoc/LoadingSizeDIP注释也误称Spin别名）。旧探针`.audit/r165-loading-alias-before.log`：`Loading==DotLoading:false`、`Loading==SpinLoading:true`、anim/reqfalse；旧Loading有RoleProgress 32×32、旧图为环弧。
- **实现**：`ant-mobile/loading.go:74-79` 改 `Loading(opts...)` 返回 `DotLoading(opts...)` 并更新godoc/注释；按上游标`Deprecated`，要环弧直接用SpinLoading。签名、LoadingOption体系、Size/Color/Text/AriaLabel选项全部保留并作用于Dot；SpinLoading/DotLoading本体、绘制/动画/颜色/尺寸不改，未新增RoleProgress（Dot上游无role）。`inventory_test.go`/`coverage_test.go`误称校正（后者构建冒烟改名TestLoadingKindsRender），samples LoadingDemo仍用旧名以展示兼容旧入口。
- **验证**：改后探针`.audit/r165-loading-alias-after.log`：`Loading==DotLoading:true`、`Loading==SpinLoading:false`、无RoleProgress；`.audit/r165-loading-alias-after.png`目检旧Loading三点、Spin仍环弧。正式`ant-mobile/uiux_loading_alias_test.go:23::TestUIUXMobileLoadingAliasDot`：default/SizeDIP20/Color+SizeDIP28/Text+AriaLabel四组，220×160 Light同布局；Loading与Dot首帧逐字节相同、与Spin不同；Loading无RoleProgress而Spin有；Advance300(+16)后Loading↔Dot仍逐字节一致，四子PASS。完整`ant-mobile`（含mobile golden）、`samples/mobile`、`gallery-mobile` PASS，无基线需重拍；临时r165 probe删，日志`.audit/r165-*`。静态gates全过（gallery-mobile/states.go:255与LoadingDemo4个展示旧别名调用逐处带原因nolint:staticcheck、lint0 issues）；最终全仓`go test ./... -count=1 -timeout 300s`全绿。
- **边界**：只纠正旧别名及相关注释/文档；旧Loading调用者若依赖环弧需改显式SpinLoading（上游契约），未新增API/未给Dot补role；逐字节断言为Light standard同参数，暗/紧凑/其它尺寸由既有移动golden/目检；旧backlog保留，goal active。

### Round 155：QRCode loading 覆盖层对齐 antd 默认 Spin 四圆点（替换静态 LoadingOutlined）（2026-12-27，goal round 155）

- **对照/缺口**：antd 6.7.2 `es/qr-code/QrcodeStatus.js:6-7,27` 的 loading 默认节点是 `<Spin/>`，`qr-code/index.js:117-125` 放入100%覆盖层；本地 `ant/qrcode.go:197` 却用32px静态 `IconLoading` 单弧。旧探针 `.audit/r164-qrcode-before.log`：`Animating/FrameRequested=false`（多次Advance仍旧）、无RoleProgress；旧图是偏右上单弧而非四点。Round153 的 `Spinner()` 已实现antd四圆点。
- **实现**：`ant/qrcode.go:200` QRCodeLoading 分支改调 `Spinner()`（标准20px/紧凑15px holder、9/6.75px Accent四点、1.2s linear 45→405°旋转 + 各点1s alternate/.3→1/延迟0/.4/.8/1.2s）；既有96%Surface覆盖层、Align/Justify Center、圆角/内边距不变。expired/scanned/active、文案/刷新/颜色/边框/图标/纠错均不改，无API变化。RM继承Spinner：旋转定格、NonMotion脉冲继续（未另设QRCode专用断言）。
- **验证**：正式 `ant/uiux_qrcode_loading_spinner_test.go:82::TestUIUXQRCodeLoadingSpinLooper`：首帧RoleProgress bounds `{X:166.05591,Y:79.05591,W:27.888184,H:27.888184}` 中心(180,93)、四点蓝调圆点（覆盖层专用阈值RGB和<700且B>R+20排除淡QR灰）；360×300 Light 默认160码图：首帧最深约646→+216ms **591**、≥3质心随旋转移动；1216ms旋转同角但整图≠初始（脉冲相位不同）；1216↔7216整6s（旋转5圈+脉冲3周期）整图逐字节相同，全程Animating/FrameRequested真。既有QRCode tests/full ant PASS；临时r164_qrcode_spinner_probe_test.go删，日志`.audit/r164-*`。
- **截图/样本**：1556 screenshot仅extra-43（QRCodeOptionsDemo／二维码状态与配色）×light/dark×standard/compact=4张变化，验路径删重生成目检通过、余1552不变；gallery基线PASS。`samples/golden_test.go::animated`与`samples/animated_test.go::endlessAnimations`新增`缺口控件/二维码状态与配色`（Spin四点持续帧），smoke -v实际运行PASS；其它页仍收敛。边界：无statusRender/custom Spin tip-size API；逐帧仅Light standard，暗/紧凑靠4张golden+目检，RM继承Spinner测试；旧backlog保留，goal active。静态gates全过，最终全仓`go test ./... -count=1 -timeout 300s`全绿。

### Round 154：Button / Switch loading 图标对齐 antd LoadingOutlined（单弧 `.anticon-spin` 1s 旋转；Switch 9px/紧凑8.25px）（2026-12-27，goal round 154）

- **对照/缺口**：Round153 只换 `ant.Spinner`；Button `ant/button.go:299` 与 Switch `ant/switch.go:118` 仍直接调 MyGo `ui.Spinner()` 的17.5px十二辐条/`c.After`（旧探针 `Animating/FrameRequested=false`）。antd 6.7.2 Button `DefaultLoadingIcon.js` 与 Switch `index.js:66` 都渲染 `LoadingOutlined`；`.anticon-spin` 为 `loadingCircle 1s infinite linear`（0→360°）。本地 `IconLoading` 路径与 antd `M988 548…` 完全一致（单条粗弧，四段弧非目标）；TimelinePending 已用，Button/Switch 漏掉。
- **实现**：Button `:179` 按 loading 且非 RM 建 `ui.Loop(time.Second,ui.Linear)`，`:308` 以 `Icon(IconLoading,IconSizeDIP(font))` 继承按钮字色并旋转；大小仍为标准/小14/大16。Switch `:36/:125` 同法，尺寸 `internal.Rem(t,.86)*.75`=标准9、紧凑8.25px，开态主色/关态black .65保留。旧 `.Style(TextColor, Scale.62)` 删；无API变化。RM 不建循环（静态图标，TimelinePending同法；旧原生辐条仍转）。Button CSSMotion 入场/离场宽缩过渡因 `Loading(bool)`静态无触发面而未实现，登记边界。
- **验证**：正式 `ant/uiux_loading_outlined_test.go:95/160/217`：ButtonText loading 首帧 ink30、bbox8×10（旧同阈值110px/14×14）；+500ms icon diff72，+1000ms 三按钮整窗逐字节回初态；Switch off/on 半径6内各17（旧约75）、+266ms diff42、+1000ms整图逐字节回初态；全程 Animating/FrameRequested真。RM button ink21/switch9静态可见、帧状态false、+500ms整图不变。旧颜色/点击/开关/焦点测试过；`TestUIUXClickWaveButtonExcludedCases/loading` 改期望持续帧并保留环区0变化无Wave断言；samples/animated_test endlessAnimations、samples/button infiniteMotion、samples/typography infiniteMotion登记 Button/加载中状态与开关加载中两页（golden_test animated原已登记），三旧样本测试复跑PASS。完整ant PASS；1556 screenshot仅button-08与select-15×四主题=8张变化，验路径删重生成目检通过、其余1548不变；gallery基线PASS。
- **边界**：只 Button/Switch loading 图标；不改语义/布局/Wave/API、无自定义 loading icon/delay；逐帧仅Light standard，暗/紧凑靠8张golden+目检；旧backlog保留，goal active。静态gates全过；最终全仓 `go test ./... -count=1 -timeout 300s` 全绿。

### Round 153：Spinner 默认指示器对齐 antd 6.7.2 四圆点 Looper（20px/9px、1.2s 旋转 + 1s alternate 相位脉冲）（2026-12-27，goal round 153）

- **对照/缺口**：本地 `ant.Spinner` 原直接调 MyGo `ui.Spinner()`：17.5px 十二辐条、900ms/12格、`Draw+c.After` 重绘，不请求动画帧（探针 bounds `{91.25,24,17.5,17.5}`，Animating/FrameRequested=false，深色和396）。antd 6.7.2 Spin.Looper 默认是20px holder（紧凑15）、四角9px圆点（紧凑6.75）、scale(.75)、primary 色；整体45→405°以1.2s linear无限旋转，四点 opacity .3→1 以1s linear alternate、延迟0/.4/.8/1.2s，形态/尺寸/节奏均不同。
- **实现**：`ant/feedback.go:1832` 新增 `spinnerIndicator(t)`（仍由 `Spinner` 调用，无API变化）：`ControlHeight(SizeLarge)/2`=20 的 RoleProgress 根用 `LivePose Rotate` + 两个 `Keyframes`（45→405,1200ms Linear,RepeatForever）；四绝对定位圆点 `item=(holder-t.Space(1)/2)/2`、Accent、Scale(.75)，`LiveOpacity` 的 Keyframes `.3→1@1s Linear RepeatForever Alternate Delay 0/.4/.8/1.2s NonMotion:true`。Tip/Center/纵向 gap12/主色字保持不变；颜色/尺寸全走主题。
- **验证**：正式 `ant/uiux_spinner_dot_motion_test.go:128::TestUIUXSpinnerFourDotMotion`：四连通墨点面积初始40、角距约90°；最亮点质心`(1,-8)→(7,-3)→(5,5)→(-4,7)`顺时针60–75°/216ms，深色和646→591→534→478；880ms顺时针四点 darkest 423→526→629→654（延迟相位）；1216ms回到一圈位置，稳态1216↔7216逐字节相同，Animating/FrameRequested持续真。`:290::TestUIUXSpinnerFourDotReduceMotion`：旋转定格45°轴向、AABB28.284恒定，脉冲646→591→534且仍请求帧。旧 `TestFeedbackFollowsThemeAndDensity` 的 Spinner 无帧断言改为持续请求帧；`samples/animated_test.go::endlessAnimations` 与 `samples/typography/typography_test.go::infiniteMotion` 为“加载中/居中加载”两页补明确无限动效白名单（`samples/golden_test.go` 原已登记），两旧样本测试复跑PASS。完整ant/目标测试、1556 screenshot（仅feedback-14/24的8张变化，删重生成目检通过）、gallery基线、go vet/样式铁律/lint/apidiff/docsite通过；最终全仓 `go test ./... -count=1 -timeout 300s` 全绿。临时 `ant/r162_spinner_probe_test.go` 已删，日志`.audit/r162-*`。
- **边界**：仅默认指示器；无size/indicator/percent/spin-container新API；逐帧断言Light standard，暗/紧凑靠8张基线+目检；RM停转沿用本地NonMotion取舍。原生ui.Spinner与ant-mobile不变，旧backlog保留，goal active。

### Round 152：NumberInput 输入区随动作列收展 72↔51，Grow 测量传导替代固定槽 Pose（2026-12-27，goal round 152）

- **对照/缺口**：antd handleVisible auto 隐藏动作时输入区用满可用宽，展开时让位收缩；Round150/151 因 TextInput 不随父级 flex 收缩而固定51px。探针：TextInput 直接 Width(func) 被忽略；中间 Box.Width=numWrap.Size().Width、TextInput Fill 可把 flex 变化逐帧传入。
- **实现**：`ant/input.go:944` numWrap Grow1 内新增 fit Box（Width=numWrap 实测宽、Overflow Clip）包裹 TextInput；`:1073` 移除 Round151 固定槽/anchor/Pose/Delay16，handlers 直接参与 Row：Width0→22、Opacity0→1（200ms EaseCSS），Grow 自动从72→51收缩并天然右锚定（right113），离开恢复；前缀/后缀/AllowClear 动态可用宽仍由外层 Grow 处理。按钮原200ms linear高度颜色/Tab/点击/aria不变。
- **验证**：正式 reveal测试更新：初始 input72；悬停逐帧 input67.666→57.666→52.884→51.174→51、inc宽8.111→16.417→19.934→20.982→21、x104.889→96.583→93.066→92.018→92，right恒113，间隙1.222以上无重叠，墨色636→564→537→531；离开 input55.334→65.333→70.116→71.826→72、inc回到0、右侧全白；聚焦展开、点击12→13。四档几何增补隐藏宽→悬停收缩/不重叠；临时探针验小/中/大/紧凑与prefix/suffix/both/AllowClear均通过。完整ant+1556 golden PASS；仅input-45四张静态输入区变宽重生成，其它12张不变。无API变更；临时探针删，日志`.audit/r161-*`。
- **边界**：关闭隐藏时不扩宽边界；无handleVisible配置面，逐帧Light standard，变体/四档探针已删仅日志；TextInput长值横向滚动仍上游边界。旧backlog不变，goal active。

### Round 151：NumberInput 动作列右锚定展开，延迟16ms Pose 与 Width 对齐（2026-12-27，goal round 151）

- **对照/缺口**：antd `.actions` absolute right 锚定，width 0↔22展开/收回时右缘固定、左缘移动；Round150 §158 的固定槽列左对齐，右缘随宽度移动。直接同层加互补 Pose.X 会领先 Width 一帧，探针实测右缘112.539→109.976→111.589→112.470→…→113回弹，未采用。
- **实现**：`ant/input.go:825` 新增 `numberInputActionsAnchorMotion`（200ms EaseCSS + Delay16ms）；`:1074` 固定槽内新增外层 anchor Box，base Pose.X=22、hover/FocusWithin→0，由独立 Pose 过渡驱动；内层 handlers 只留 Width 0→22/Opacity0→1。16ms延迟使外层位移与内层宽度相位一致，右缘恒定槽右界，槽 Clip、按钮Tab/点击/linear高度颜色、输入区51px均不变。
- **验证/边界**：正式 `TestUIUXNumberInputActionRevealMotion` 更新为右缘恒113，左缘 hover 114→105.502→96.801→93.117→92.019→92；离开92→100.498→109.199→112.883→零宽且右侧x115–144全白；墨色/width渐显、聚焦展开、点击12→13仍PASS。完整ant+1556 golden通过且无静态变化/API变化。本轮关闭方向边界；隐藏时输入区不扩宽等其它边界仍在，goal active。临时探针删，日志`.audit/r160-*`。

### Round 150：NumberInput 动作列对齐 antd 默认 handleVisible="auto" 悬停/聚焦展开（2026-12-27，goal round 150）

- **对照/缺口**：antd6.7.2 `input-number/style/token.js:4-18` 默认 handleVisible=auto→动作列 width0/opacity0；`style/index.js:171-200` 根 hover 或 focused 后 width22/opacity1、200ms CSS ease，action 自身200ms linear颜色/高度另算。旧本地 enabled 时列常显22px、输入区约51px，只有颜色/高度过渡。
- **实现**：`ant/input.go:815-820` 新增 actions 200ms EaseCSS；`:914` actionsHover 与边框共用 OnHover（抽出 inputFocusRingWithHover/inputFocusBorderWithHover），Group只借FocusWithin。`:1060` 起固定22px slot（AlignStart+Overflow Clip）内嵌列，默认 Width0/Opacity0，s.When+GroupFocusWithin 展开 Width/Opacity；按钮 Tab/点击与原200ms linear高度颜色不动。输入区固定51px不参与重排，避免MyGo TextInput动态宽度导致长值/光标遮挡；隐藏时不扩宽、槽内由左向右展开（antd右锚定向左）登记边界。
- **验证**：新`ant/uiux_numberinput_actions_reveal_test.go:41::TestUIUXNumberInputActionRevealMotion` PASS：初始列w0白底无帧；悬停后0→8.111→16.417→19.934→20.982→21停稳，墨色和636→564→528（Opacity中间），输入区w51全程且与x92列不重叠；离开21→12.889→4.583→1.066→0、外框右x115–144全白无溢出；聚焦展开并点击12→13。旧常显/颜色/高度/点击测试先揭示再测并加无重叠/无溢出断言；完整ant+1556 golden（16张NumberInput基线重生成）PASS。探针删，日志`.audit/r159-*`。
- **边界**：未新增handleVisible配置面；隐藏时输入区不扩宽到antd动态宽、展开方向差；逐帧像素仅Light standard。旧backlog不变，goal active。

### Round 149：固化 Tooltip 悬停100ms入场延迟并登记离场边界（2026-12-27，goal round 149）

- **对照/结论**：antd6.7.2 `es/tooltip/index.js:76-77` mouseEnterDelay/mouseLeaveDelay 默认均0.1s。`ant/bridge.go:43-47` 已设 `Theme.TooltipDelay=100ms`；旧`ant/uiux_type_test.go:275` 只等700ms无法防600ms回归。探针（480×220 Light Columnpad40 Tooltip+Button）悬停前无提示，+96ms仍无，+112ms文本首现（100ms+16ms帧量化），+500ms仍在；离场首帧文本即消失。
- **新增回归（无生产行为改动）**：`ant/uiux_tooltip_hover_delay_test.go:19::TestUIUXTooltipHoverDelay100ms`，悬停前无提示、逐帧记录首现并要求在96–144ms窗口（实测112ms）、Advance500ms仍显示。新回归及Tooltip/Popover相关测试PASS；临时probe删，日志`.audit/r158-*`。
- **上游边界**：MyGo beta.14 无mouseLeaveDelay字段，`ui/tooltip.go:410-416` 在离开时立即hide；不改MyGo、本地TooltipBase包装无法覆写，离开保持100ms未对齐并登记。旧backlog不变，goal active。

### Round 148：ant-mobile Dropdown 标题按压缩放 .7 透明度（2026-12-27，goal round 148）

- **对照/缺口**：antd-mobile5.43 dropdown.css:41-43 `.adm-dropdown-item-title:active {opacity:.7}`（无transition）。本地Dropdown anchorHost无pressed反馈；独立Button按下第二帧(21,116,248)，旧锚点同样仅Button自身按压色，无父层.7。
- **实现/验证**：`ant-mobile/float.go:503-510` anchorHost.Group()外包内层`ui.Box().Style(s.GroupPressed(s.Opacity(0.7)))`，anchor放内层让任意后代pressed上借状态；未改弹层/选项/API。新`ant-mobile/uiux_dropdown_pressed_opacity_test.go:21::TestUIUXMobileDropdownAnchorPressedOpacity` PASS：主色Button初始(22,119,255)，锚点按第2帧(91,158,250)，独立Pressed(21,116,248)，逐通道=round(.7×独立+.3×255)±1；松开移开500ms恢复主色。full ant-mobile/ant/1556 golden PASS无变；探针删，日志`.audit/r157-*`。
- **边界**：仅active opacity，非交互Text anchor不形成pressed；上游Dropdown.Item导航条/箭头旋转/子菜单API仍未移植，沿用本地受控弹层+任意anchor签名。像素Light standard主色Button，Dark/Compact/HC/其它anchor未逐像素。旧backlog不变，goal active。

### Round 147：Typography 复制成功/3秒恢复补300ms颜色过渡（2026-12-27，goal round 147）

- **对照/缺口**：antd6.7.2 CopyBtn.js:37-45 同一operationUnit按钮按copied加copy-success类并换Check；copy-success及hover均colorSuccess，operationUnit transition all300ms ease。本地ui.Show直接换分支。旧probe480×120 Light Paragraph(TextCopyable)：初始蓝sum402，点击首帧即成功绿304、Animating=false且无中间色。
- **实现/验证**：`ant/typography.go:308` returning仅到期恢复置真；`:321-354 copyBtn` 增可选from，先以旧色挂载，s.When(arrived.Get)在`c.After(32ms)`后切目标，沿用300ms EaseCSS Colors；成功`:379-383` from=Accent，恢复`:385-392` from=Success。新`ant/uiux_typography_copy_success_motion_test.go:21::TestUIUXTypographyCopySuccessColorTransition` PASS：首屏402无帧；点击首帧396，随后393→386→377→366→355→345→337→329→停稳304；3秒恢复首帧绿区→中间值→悬停链接530..550；既有hover测试/所有Typography/ full ant/1556 golden PASS。探针删，日志`.audit/r156-*`。
- **边界**：ui.Show两阶段适配有32ms旧色起点驻留，起点固定色非实时悬停/pressed；未测成功期移指针/键盘触发/快速重入；图标节点仍随分支替换；Dark/Compact/HC未另测；展开/编辑未实现。旧backlog不变，goal active。

### Round 146：CardActionsEach 裸文本/图标动作补 hover 主色与200ms颜色过渡（2026-12-27，goal round 146）

- **对照/缺口**：antd6.7.2 card/style/index.js:81-123 的 actions li 默认colorTextDescription；裸文本/icon hover colorPrimary，transition color200ms缺省ease。旧探针480×240 Light Card360中纯文本动作hover前后/96ms/停稳RGB相同、Animating=false。
- **实现/验证**：`ant/display.go:641-650` 给CardActionsEach每格加 TextTertiary基础色、Hover Palette.Accent、`ui.Animate(cardHoverMotion Colors)`（既有200ms EaseCSS）；Text/Icon继承，显式色Button/Icon不受影响。新`ant/uiux_card_action_hover_motion_test.go:40::TestUIUXCardActionsEachHoverColorCSSEase` PASS：基础灰140→首帧132(+16ms)/32ms对CSS ease；settled主色(22,119,255)；96ms中蓝；移出首帧29对EaseCSS(.08)，settled回140；图标独立hover从灰145→中间(137,144,152) B曲线→(32,125,255)，文本保持灰；文本hover时图标不动。full ant、Card回归、1556 golden PASS无变；旧CardActions闭包仍边界；探针删，日志`.audit/r155-*`。
- **边界**：仅CardActionsEach裸文本/默认色图标；旧CardActions(fn)不整体变色；card-meta/CardGrid未迁；像素Light standard纯文本+Setting图标。旧backlog不变，goal active。

### Round 145：Slider/RangeSlider 值气泡补 Tooltip zoom-big-fast 显隐动效（2026-12-27，goal round 145）

- **对照/缺口**：antd6.7.2 Tooltip指定`zoom-big-fast`，zoomBigIn/Out scale .8↔1+opacity 0↔1，100ms、入场EaseOutCirc/退场EaseInOutCirc。旧探针480×190 Light顶留白40 Slider宽360值30：悬停首帧已有669暗像素（稳态701）、移出首帧立即0，无淡入淡出/缩放。
- **实现/验证**：`ant/slider.go:27-32`气泡入/退场100ms；`:111 sliderBubbleProgress` 用Animated+Watch独立驱动，退场期间继续绘制；`:133 sliderValueBubble`新增reveal，`:155 scale=.8+.2*reveal`绕底/顶中点缩放矩形、圆角、箭头、文字，填充/文字/箭头同步Alpha。单柄`:263/:330`，Range低/高柄`:629/:633/:713/:716`各独立进度，Effect订阅重绘。新`ant/uiux_slider_bubble_motion_test.go:50::TestUIUXSliderValueBubbleZoomFastMotion`3子测PASS：单柄+16/+32ms对齐EaseOutCirc(.16/.32)，首帧bbox30<稳态32；退场+16ms余量对齐1−EaseInOutCirc(.16)并逐帧灰41→63→149→222→243→253→255回背景；Range Tab入场及Right切高柄交叉退/入场；ReduceMotion首帧直达。全部Slider回归、full ant、1556 golden PASS；临时探针删，日志`.audit/r154-*`。
- **边界**：箭头无独立动效，随整体气泡缩放淡出；文字按缩放字号重排而非矢量层transform，原点取气泡底/顶边中点。像素仅Light standard单/Range低高柄，Dark/Compact/HC、快速反向/resize并发等未测。旧backlog（Notification600ms、Menu无适用几何、ghost、ReduceMotion其它属性）不变，goal active。

### Round 144：Slider/RangeSlider 值气泡补 Tooltip 箭头（2026-12-27，goal round 144）

- **对照/缺口**：antd6.7.2 Tooltip `useMergedArrow` 的 show 默认 true，SliderTooltip 直接渲染 Tooltip；本地值气泡此前无箭头，Round143明确列未做。旧探针480×140 Light顶留白40、Slider满宽480值54：气泡到y35、手柄从y44起，y36..43无暗像素。
- **实现/验证**：`ant/slider.go:127-135 sliderValueBubble` 沿用本地Tooltip 12×5三角，轴心 clamp 到最终气泡边缘内；正常朝下，顶部翻转后朝上，反色填充、不占布局/不改API。修后探针正常y36..39暗部宽8→6→3→1中心x237；翻转y19..23宽1→3→5→7→9。新`ant/uiux_slider_bubble_arrow_test.go:77::TestUIUXSliderValueBubbleArrow` 4叶测PASS（单柄居中/ Range低高柄夹边/ 顶部翻转）；既有气泡/翻转/夹取/焦点/halo全PASS；`ant/uiux_button_test.go:263-272` 更新为允许翻转到下方的反色箭头暗像素、仍拒绝原生浅蓝焦环。full ant PASS、1556 golden无变；临时探针删，日志`.audit/r153-*`。
- **边界**：仅值气泡的简化12×5三角，无antd16px圆角箭头细节/阴影/其它浮层箭头/独立动画；像素Light standard两位数聚焦场景。旧backlog（Notification600ms、Menu当前无适用状态的几何、ghost、ReduceMotion等）不变，goal active。

### Round 143：Slider/RangeSlider 值气泡左右边界的水平夹取（2026-12-27，goal round 143）

- **边界修复**：antd Tooltip 默认 `autoAdjustOverflow=true`，`_util/placements.js` 对 top 使用数值 `shiftX`/`adjustY`；rc-trigger3.10.1 `useAlign.js:414-428` 把弹层左右缘夹进可视区。本地 Round142 修了顶部翻转但 X 仍无约束；旧480×140 Light探针（顶留白40，Slider满宽480）值0/100气泡 bbox仅17/24px并触边，值50居中32px；修复后值0/100恢复24/39px完整、值50不变。
- **实现/验证**：`ant/slider.go:106-120 sliderValueBubble` 增 viewportWidth，`:115` 右缘超窗则 X=width-bw，再 X<0 贴左。单滑块 `:133/:275` 用 c.Size() 当前宽度；Range `:506/:651/:654` 用 ui.Current().Size() 当前宽度（`Peek` 每帧读取）。新 `ant/uiux_slider_bubble_horizontal_clamp_test.go:21::TestUIUXSliderValueBubbleClampsHorizontally` 4子测PASS：10/99与居中54暗部宽均31（±2）、Range低/高柄同宽、Resize480→420后完整夹入0..419。既有顶部翻转/气泡/焦点测试、full ant、1556 golden（无变）全PASS；临时探针删，日志`.audit/r152-*`。
- **边界**：仅窗口内容边界水平夹取；窗口比气泡更窄时贴左仍会右溢，未做父容器局部裁切/上下同时溢出/Tooltip箭头边距/自定义tipFormatter；像素Light standard两位数区间单/双slider，Dark/Compact/HighContrast/长数字/拖动跨界未另测；旧backlog不变，goal active。

### Round 142：Slider/RangeSlider 值气泡在窗口顶部自动翻转到手柄下方（2026-12-27，goal round 142）

- **边界修复**：antd Slider 值气泡通过 `SliderTooltip.js:32-37` 渲染 Tooltip；`tooltip/index.js:39-43` 默认 `placement='top'` 且 `autoAdjustOverflow=true`。本地 `sliderValueBubble` 原固定画手柄上方，窗口顶部时越过上缘被裁掉（480×140 Light无padding旧探针：单Slider聚焦上方/下方气泡暗像素均0、仅 halo80；RangeSlider聚焦低柄同样0）。修后上方空间不足 `b.Y<0` 时画到手柄下缘+8px gap，普通有空间仍居上。
- **实现/验证**：`ant/slider.go:104-114 sliderValueBubble` 增 `attachBottom` 窗口坐标，`:110` 条件翻转；单柄 `:266`、Range低/高柄 `:641,:644` 传完整上下缘。无新API/颜色/尺寸/间距，触发条件与其它滑轨/手柄/焦点行为不变。新 `ant/uiux_slider_bubble_flip_test.go:20::TestUIUXSliderValueBubbleFlipsAtWindowTop` 2子测PASS：顶部单Slider聚焦后下方877暗像素(bbox94..125/30..54)、Range低柄881(bbox67..98/30..54)，旧态均0；既有气泡/焦点/halo测试PASS。full ant PASS、1556 golden PASS无变；临时探针删，日志`.audit/r151-*`。
- **边界**：仅窗口顶部垂直翻转；不处理横向溢出、上下都溢出、父容器局部裁切、Tooltip箭头/全自适应等；像素仅Light standard两贴顶场景，Dark/Compact/HighContrast/高柄翻转/拖动中切换未逐测；旧台账贴顶边界已注记部分关闭。旧backlog不变，goal active。

### Round 141：Confirm 隐藏图标选项 `ConfirmShowIcon`（2026-12-27，goal round 141）

- **新增选项**：antd6.7.2 `ConfirmDialog.js:53-70` 支持 `icon:null/false` 隐藏默认图标（hasIcon=false→body `-no-icon`，`modal/style/confirm.js:56-58` paragraph maxWidth100%）。本地 Confirm 原无条件画22px badge；新增 `ConfirmShowIcon(b bool) ModalOption`，默认 true 保持原图，false 隐藏 badge 且去掉22px图标+12px gap→标题/正文左移34px（900宽实测x300→266），对齐仍成立；确定按钮/焦点/危险色/ConfirmType/布局其它项不变，普通 Modal 忽略。
- **实现/API/示例**：`ant/feedback.go:273` confirmShowIcon字段，`:316-322 ConfirmShowIcon`，`:1765` Confirm初始默认true，`:518-530` 条件绘制badge；`samples/feedback/demo.go:672` 删除Confirm显式传ConfirmShowIcon(true)。`api/ant.txt` 459481→459545，旧→新apidiff只新增ConfirmShowIcon无Incompatible；docsite覆盖pass。
- **验证/边界**：新 `ant/uiux_confirm_show_icon_test.go:19` 2子测：`:44`显式true与默认逐字节一致；`:52` false标题/正文x266 vs默认300、左移34，y/正文对齐/确定按钮rect/Focused不变，旧图标采样不再是Warning金。完整 ant PASS、1556 golden PASS无变；无临时探针，日志`.audit/r150-*`。只做隐藏默认图标，不做自定义icon节点/独立info等构造/普通Modal等；像素仅Light standard900×600，隐藏态Dark/Compact/HighContrast/无正文/无取消组合未逐测；旧backlog不变，goal active。

### Round 140：Confirm 类型图标 `ConfirmType`（info / success / error / warning）（2026-12-27，goal round 140）

- **新增选项/视觉**：`ant.Confirm` 原固定 Warning 色感叹号圆，新增 `ConfirmType(typ Status)` 支持 StatusInfo/Success/Warning/Error 的 antd Filled 语义图标与语义色（Info 主色、Success 绿、Error 红、Warning 金）；零值/未知值回退 Warning，默认外观不变，普通 Modal 忽略。复用 alertGlyph/alertColor，22px 图标/布局/间距/按钮/焦点/动效不变。
- **依据/实现**：antd6.7.2 `modal/ConfirmDialog.js:53-69` info→InfoCircleFilled、success→CheckCircleFilled、error→CloseCircleFilled、其余→ExclamationCircleFilled；`modal/confirm.js:129-153` 的封装类型；`modal/style/confirm.js:84-94` icon 按 error/warning/info/success 语义着色。`ant/feedback.go:272` config字段，`:310-314 ConfirmType`、`:317-325 confirmGlyphType` 归一，`:515-516` badge 改调用。`samples/feedback/demo.go:671-674` 删除Confirm加 ConfirmType(StatusError)；API baseline 459423→459481只新增ConfirmType，doc site覆盖pass。
- **验证/golden**：新 `ant/uiux_confirm_type_test.go:22::TestUIUXConfirmType` info/success/error/warning+zero/unknown全PASS（Light 900×600图标采样对应主题色、非warning与默认不同、warning/zero/unknown逐字节等于默认、标题位置不变）。首次golden仅4张 `feedback-19-*` 不同：Pillow确认标准档diff408px bbox(136,121,158,143)22×22图标、紧凑232px；旧Warning金→新Error红，其它像素不变；白名单更新4基线后1556全PASS。full ant PASS。边界：仅Confirm图标类型，不新增独立info/success wrappers/自定义icon/隐藏icon等；像素只有Light standard四类型、golden Error四主题；旧backlog不变，goal active。

### Round 139：Confirm 指定 Cancel 但取消按钮被隐藏时的初始焦点修正（2026-12-27，goal round 139）

- **边界修复**：antd `ConfirmDialog.js:72` 的 mergedOkCancel 为假时 `ConfirmCancelBtn.js:19,27,30` 整枚按钮返回 null；`ConfirmAutoFocusButton(ConfirmAutoFocusCancel)` + `ModalShowCancel(false)` 下 OkBtn autoFocus 也 false，因此两个按钮都无自动焦点，`rc-dialog1.10 es/Dialog/index.js:58-61,87-90 focusDialogContent` 让初始焦点回到 `.ant-modal` 面板。Round138 本地因取消按钮不存在、确定 autoFocus 未设置，最后由 DialogBase 默认聚焦“确定”，与 antd 不符；§146.4 当时的边界推断已更正。
- **修复/验证**：`ant/feedback.go:462-464` 将 panel AutoFocus 条件扩为 `!confirm || autoFocusButton==None || (autoFocusButton==Cancel && !showCancel)`，godoc 同步；无新导出/无需改 API 基线。`ant/uiux_confirm_autofocus_button_test.go:184::cancel-target-missing-falls-back-to-panel` 六组之一 PASS：修复前旧探针“确定”Focused、环375..447/178..217；修后面板 `{52,100,416,134.478}` 唯一焦点、环48..471/96..237、无取消按钮，Tab直接到确定环375..447/178..217，Enter onOk1/onCancel0/open=false。完整 ant PASS、1556 golden PASS无变；探针`ant/r148_confirm_nocancel_probe_test.go`删，日志`.audit/r148-*`。
- **边界**：仅修该 Cancel 目标缺失分支；取消可见/Ok/默认/None/普通Modal/API/布局/动效不变；像素仅Light standard 520×420默认Confirm内容，Dark/Compact/HighContrast/Danger/None+无取消/鼠标此组合未另写像素测。旧backlog不变，goal active。

### Round 138：Confirm `autoFocusButton` 三态配置（2026-12-27，goal round 138）

- **新增 API/行为**：新增 `ConfirmAutoFocusKind`（`ConfirmAutoFocusOk` / `ConfirmAutoFocusCancel` / `ConfirmAutoFocusNone`）与 `ConfirmAutoFocusButton(kind) ModalOption`，对应 antd Modal.confirm 的 `autoFocusButton: 'ok' | 'cancel' | null`。未传/Ok 仍默认聚焦确定；Cancel 聚焦取消按钮；None（对应 null）两按钮都不主动 focus，按 antd rc-dialog 的 focusDialogContent 语义把初始焦点给整块 role=dialog 面板。只对 `ant.Confirm` 生效，普通 `ant.Modal` 即使传 Cancel 也仍聚焦自身面板。布局/危险色/回调/Esc/默认外观不变。
- **依据**：antd6.7.2 `modal/ConfirmDialog.js:73-76` 缺省归一 'ok' 且保留 null；`ConfirmOkBtn.js:28`/`ConfirmCancelBtn.js:26-42` 只在对应值 autoFocus；`_util/ActionButton.js:31-45` 延后 focus；`rc-dialog1.10 es/Dialog/index.js:58-61,87-90` 若初始焦点仍在 wrapper 外则 focus `.ant-modal`（Panel.js:124 tabIndex -1）。
- **实现/示例/API**：`ant/feedback.go:308-332` 新枚举/选项；`:460` None 回退 panel AutoFocus；`:549-553` Cancel 聚焦取消；`:579-581` 默认/Ok 聚焦确定。`samples/feedback/demo.go:671-674` 的危险“删除项目”Confirm 演示改用 Cancel。`api/ant.txt` 用固定 apidiff 重生成（新增导出 only）；docsite 导出覆盖通过。
- **验证/边界**：新 `ant/uiux_confirm_autofocus_button_test.go:22` 5组（cancel+Enter取消、none面板环/Tab→取消→确定、explicit-ok、普通Modal忽略、鼠标打开cancel/none仍聚焦无可见环）PASS；完整 `go test ./ant`、1556 golden无变。像素仅Light standard 520×420；Dark/Compact/HighContrast/无取消按钮变体未另写像素测；未移植其它 Modal.confirm 配置。旧 backlog 不变，goal active。

### Round 137：Image preview 初始关闭焦点、键盘环与关闭归还缩略图焦点回归验证（2026-12-27，goal round 137）

- **对照/结论（无生产改动）**：antd `@rc-image@1.10.0 es/Preview/index.js:242-256` 用 `useLockFocus` 锁在 `wrapperRef`；`@rc-component/util@1.14.1 es/Dom/focus.js:105-124` 的 `syncFocus` 将容器外焦点拉到 `getFocusNodeList` 首项。wrapper `tabIndex:-1` 不入列，Preview DOM（:313-325）先渲染原生 `<button>` CloseBtn，所以初始焦点是关闭按钮，与本地 DialogBase 默认首焦点一致。antd `image/style/index.js:191-210` 的 singleBtn `:focus-visible genFocusOutline`（offset1、3px）与本地 ButtonBase 主题环一致；`Preview/index.js:224-233` 退场后归还触发元素焦点，与本地一致。
- **回归补强**：新 `ant/uiux_image_preview_focus_return_test.go:22::TestUIUXImagePreviewFocusAndReturn` 2子测 PASS（480×360 Light，默认两图组图）。`:81 keyboard...` Enter打开停稳后关闭按钮 Focused=`{436,12,32,32}`、dialog `{208,148,64,64}` 非焦点、#91caff bbox `433..470/9..46`；Escape 退场后 dialog消失、焦点归还“放大预览”缩略图。`:105 mouse...` 点击打开仍聚焦关闭按钮但全图无 #91caff，再点击关闭退场后同样归还缩略图。
- **验证/边界**：完整 `go test ./ant`、samples 1556 golden（无变化）及静态/API门禁通过；临时探针已删，日志 `.audit/r145-*`。本轮不改任何生产文件/API/视觉/动画，只固化既有对齐；Notification 关闭按钮 focus 规则同样核对一致，但其共享 content height 600ms+delay200ms 仍留 backlog（需重构每卡独立 overlay 架构）；旧 backlog 不变，goal active。

### Round 136：Drawer 键盘打开先聚焦外层容器，Tab 后才显示关闭按钮焦点环（2026-12-27，goal round 136）

- **初始焦点修正**：antd `@rc-component/drawer@1.4.3 es/Drawer.js:12` 默认 `autoFocus=true`，`es/hooks/useFocusable.js:9-16` 聚焦 `getContainer()`；`es/DrawerPopup.js:249-257` 的目标是 tabIndex=-1 的最外层 `.ant-drawer` fixed inset0 根，不是关闭按钮；antd drawer 样式只对 `.ant-drawer-close` 用 `genFocusStyle`，没有外层 focus-visible 环规则（真实浏览器 UA 轮廓未测）。本地旧 DialogBase 默认聚焦首个可聚焦控件，520×420 Light 探针键盘打开即聚焦/亮环关闭按钮 `{460,9.5,36,36}`（环 bbox `x456..499/y6..49`），面板 `{142,0,378,420}` 非焦点。
- **实现**：`ant/drawer.go:68-75` 在 backdrop.Style 后追加 `backdrop.TabStop(false).FocusRing(false).AutoFocus()`：本地全屏 backdrop 对应 rc-drawer 的 fixed 外层，作 tabindex=-1 的初始焦点站、不进 Tab 顺序、不显示自动环。关闭按钮原 ButtonBase 主题3px环和所有 Drawer 布局/动画/回调/API 不变。
- **验证**：新 `ant/uiux_drawer_focus_test.go:22::TestUIUXDrawerInitialContainerFocus` 2子测 PASS：键盘Enter打开后外层 Focused（空名、bounds `{0,0,520,420}`）、dialog及关闭按钮非焦点、全图无 `#91caff`；第一次Tab关闭按钮获焦，环 bbox `456..499/6..49`，再Tab仍留关闭按钮；Escape 关闭并归还“打开抽屉”焦点。鼠标打开同样外层聚焦且无初始环，Tab后才显示关闭环。`go test ./ant`、`./samples` 1556 golden（无变化）及全静态/API门禁通过；临时探针已删，日志 `.audit/r144-*`。
- **边界**：只改默认 Drawer 初始焦点/外层环；不改关闭按钮36×36项目目标/标题/悬停动效/遮罩滑入/可调宽度/Esc/API；`DrawerClosable(false)`、正文内首个可聚焦控件、Dark/Compact/HighContrast/多层未另写像素测；antd库内无外层focus-visible样式，但未测真实浏览器UA outline。旧backlog不变，goal active。

### Round 135：Confirm 键盘打开默认聚焦确定按钮（2026-12-27，goal round 135）

- **默认焦点修正**：antd ConfirmDialog.js:73-76 缺省 autoFocusButton='ok'，ConfirmOkBtn.js:28 autoFocus OK；普通Modal是panel（Round134）。旧本地 Confirm footer先建取消，DialogBase默认聚焦取消：520×420 Light旧探针 dialog{52,100,416,134.478}非焦点，取消{306.48,182.478,64.76,32} Focused=true环bboxx302..374/y178..217，确定{379.24,...}false。现 `ant/feedback.go:535-544` 保存okBtn并仅 `if cfg.confirm { okBtn.AutoFocus() }`；普通Modal panel逻辑保持。
- **验证**：新 `ant/uiux_confirm_focus_test.go:24::TestUIUXConfirmDefaultOkFocus` 2子测 PASS：键盘Enter打开后dialog/取消false、确定Focused=true，环bbox从取消侧移到 x375..447/y178..217；Enter触发onOk=1/cancel=0/open=false；鼠标打开确定仍Focused但focus-visible不可见，5采样点无bluish。完整ant PASS、1556 golden PASS无变化；探针删、日志`.audit/r143-*`、docs20§143。
- **边界**：仅Confirm默认OK焦点/环；未新增autoFocusButton(cancel/null)选项，不改Danger/自定义footer/无取消/普通Modal/Drawer/Preview/动画/回调/API。像素仅Light standard默认Confirm；其他主题/变体未另测；旧backlog不变，goal active。

### Round 134：普通 Modal 键盘打开聚焦面板并显示整面板焦点环（2026-12-27，goal round 134）

- **焦点目标/几何修正**：antd rc-dialog1.10 `es/Dialog/index.js:58-60,87-90` visible时focusDialogContent；`Dialog/Content/Panel.js:111-127` 内容节点 role=dialog/class ant-modal/tabIndex-1，键盘打开命中 `modal/style/index.js:107-110` 的 `.ant-modal:focus-visible` 3px #91caff offset1 圆角8整面板环。旧本地 DialogBase 自动聚焦32×32“关闭”按钮，面板非Focused、无整面板环；旧探针520×420 Light dialog bounds `{16,100,488,138.001}`，focused=关闭 `{460,112,32,32}`，环bbox `x456..495/y108..147`。现 `ant/feedback.go:431-441` 在普通 `!cfg.confirm` panel加 `TabStop(false).AutoFocus()`（tabindex=-1初始焦点站，不进Tab；主题默认环围整面板圆角8）。antd Confirm默认 autoFocusButton ok（ConfirmDialog.js:73-76），本地confirm分支不动。
- **验证**：新 `ant/uiux_modal_focus_ring_test.go:23::TestUIUXModalPanelFocusRing` 2子测 PASS：键盘Enter打开后dialog.Focused=true 且无按钮同时聚焦；面板环四边3px#91caff，bbox `x12..507/y96..241`；Tab依次→关闭→取消→确定，旧面板环消失；鼠标点击打开 panel仍Focused但focus-visible=false，四边6点不出现bluish。完整ant PASS、1556 golden PASS无变化；探针删、日志 `.audit/r142-*`、docs20 §142。
- **边界**：只改普通Modal panel初始焦点/整面板环；不改Confirm/Drawer/Image preview、Modal尺寸/关闭环/入场退场/Esc/业务按钮/API。像素仅Light standard；Dark/Compact/HighContrast/Confirm/多态未另测；旧backlog不变，goal active。

### Round 133：Image preview 缩放范围、工具禁用态与图片 transform 300ms Pose（2026-12-27，goal round 133）

- **缩放语义/动画**：rc-image1.10 `Preview/index.js:56-58,155-159` 默认scaleStep.5/min1/max50，`useImageTransform.js:55-73` 倍率×1.5/÷1.5并夹取，`Footer.js:105-116` zoomOut≤1/zoomIn===50原生禁用，禁用icon color25%白；`image/style/index.js:244-250` img transform300ms motionEaseOut。旧本地线性±.25范围.25..4、工具永不禁用、无Pose瞬跳。现 `ant/media.go:18-40` 加300ms EaseOutCSS transformMotion与imagePreviewNextZoom夹取[1,50]；`:399-403` img Scale/Rotate加Pose300ms；`:329-373` tool加disabled，`.Disabled(...).DimDisabled(false)`、icon禁用opacity.25/启用.65且GroupHover.85仅启用、到边界点击后焦点交接到close保持窗口键盘连续。
- **验证/golden**：新 `ant/uiux_image_zoom_motion_test.go:19::TestUIUXImagePreviewZoomControlsAndTransformMotion` 3子测PASS：初始zoomOut禁用峰值蓝151 vs zoomIn199、Tab跳过zoomOut；放大红色面积4096→4356→5476→…→9216（96×96）停帧，缩小回4096且焦点转close；第10次放大到max50禁用、Reset回64×64；旋转/重置Pose中段包围盒宽64→>66→64。现有工具栏/过渡/边界测试全PASS；完整ant PASS。8张 `display-13`（图片）/`display-25`（图片预览开关）四主题golden仅缩小减号变淡（标准24px/紧凑20px diff，Light#b4→#97/Dark#68→#2e），旧图`.audit/r141-golden-old`候选`.audit/r141-golden-new`；白名单更新后1556 golden PASS。探针删、日志`.audit/r141-*`、docs20 §141。
- **边界**：只改preview缩放/禁用焦点/Pose；不改布局/Reset/pan/flip/加载。像素主要Light standard两色块，Dark/Compact仅初始禁用golden；旧backlog不变，goal active。

### Round 132：Image preview 边界切换按钮禁用语义与焦点环（2026-12-27，goal round 132）

- **交互/焦点修正**：antd 预览 `@rc-component/image 1.10.0 PrevNext.js:19-32` 将首张“上一个”/末张“下一个”设为原生 disabled `<button>`；`image/style/index.js:269-274` 只把 icon color 降至25%白、background transparent，disabled按钮不进Tab且不对焦点环做整盒淡化；`rc-image Preview/index.js:194-212` 用 window keydown 保持方向键连续。本地旧只用整盒 `s.Opacity(.25)` 淡整按钮且仍 Focusable：旧探针首张 Tab1 焦点落在“上一个” `{12,160,40,40}`，环顶部y156–158混成 `#8d9ca9` 而非 `#91caff`。
- **实现**：`ant/media.go:251-285` 背景按 atEnd 透明/默认Mask.1、hover仅非边界、图标 `s.Opacity(.25/1)` 带300ms动画、`btn.Disabled(atEnd).DimDisabled(false)`；`:180,192-197` 切到首/末张时 `closeBtn.Focus()`，防刚聚焦切换按钮变禁用后丢焦点、使本地 backdrop.OnKey 下←/→仍可续接（rc-image挂window）。
- **验证**：新 `ant/uiux_image_preview_disabled_focus_test.go:22::TestUIUXImagePreviewBoundarySwitchDisabledFocus` 3子测 PASS：初始禁用上一个透明底内外#8c8c8c/图标峰值168、启用下一个底#858585/峰值254，首张Tab跳过上一个到下一个且环bluish；→末张反转禁用，Tab到启用上一个且环正常；聚焦箭头按→边界后焦点转关闭、←可回第一张。曾致既有`TestDisplay2ImageGroupSwitch`失败，焦点交接后PASS；全ant PASS，1556 golden PASS无变化；探针删、日志`.audit/r140-*`、docs20 §140。
- **边界**：仅切换按钮边界disabled/样式/焦点连续性；**未改**底部缩放/旋转工具条disabled（antd默认min1/max50指数步进、本地.25..4线性，尚存差异）。像素仅Light standard两图；Dark/Compact/HighContrast/中间态/缩放未另测；旧backlog不变，goal active。

### Round 131：Pagination 省略号键盘聚焦时切换双箭头（2026-12-27，goal round 131）

- **交互/焦点修正**：antd `pagination/style/index.js:555-564` 的 jump-prev/jump-next 在 `:focus-visible`（或子按钮聚焦）时显示双箭头、隐藏 •••，并 genFocusOutline（3px #91caff offset1）。本地 `ant/pagination.go:428-461` 原只以 `hover.Get()` 驱动两层 opacity/AccessHidden，Tab聚焦只有环；现 `showIcons = !disabled && (hover.Get() || btn.FocusVisible())` 同时驱动省略号/双箭头层及 AccessHidden，沿用 `paginationJumpMotion` 200ms EaseCSS 交叉淡出。未改布局/颜色/跳页/禁用/prev-next/API。
- **验证**：新 `ant/uiux_pagination_focus_icons_test.go:21::TestUIUXPaginationEllipsisFocusVisibleCrossfade`：第6次Tab聚焦 jump-next（32×32），墨量 base310→early1445→96ms3853→260ms4004停帧（旧探针焦点后恒1286、无帧）；环四边3px #91caff/offset1；Tab移走后逐帧回程 `[1123,537,308,308,310,310]`，终回310并停帧。Pagination相关15项PASS（hover淡出仍310→400→2874→3028）、完整ant PASS、1556 golden PASS无变化；探针删、日志 `.audit/r139-*`、docs20 §139。
- **边界**：仅默认Light standard 32px省略号的focus双箭头与环验证；不改其他分页构件，Dark/Compact/HighContrast/Small/Large聚焦及hover+focus叠加未另测；旧backlog不变，goal active。

### Round 130：Upload Dragger 焦点环贴合 `.ant-upload-btn` 边框（2026-12-27，goal round 130）

- **焦点几何修正**：antd `upload/style/dragger.js:22-31` 的 focus-visible 在 RcUpload 内层 `role=button.ant-upload-btn` 上，直接 `outline:3px solid colorPrimaryBorder` 且默认 outline-offset0（不是 genFocusOutline 的 offset1）；Upload.js:392-404 / rc-upload AjaxUploader.js:342-363 证明内层按钮 border box 在外层 `.ant-upload-drag` 1px 边框内。旧探针 800×420 Light 拖放区 bounds `{24,24,652,127.117}`，ButtonBase 默认外环顶部 y20–22/左 x20–22/右 x677–679/底 y152–154，留1px白缝；现 `ant/upload.go:315-347` `FocusRing(false).FocusRingOffset(0).DrawOver` 对内缩1px的按钮盒用 zoneRadius 自绘，环顶 y22–24/左 x22–24/右 x675–677/底 y150–152，bbox x22..677/y22..152，贴住并覆盖外框线。
- **测试**：新增 `ant/uiux_upload_dragger_focus_ring_test.go:22::TestUIUXUploadDraggerFocusRingFlushToBorder` 验证 Tab 聚焦、四边3px #91caff、旧外扩位白、环内 #fafafa、bbox；formal PASS，完整 ant PASS，1556 golden PASS 无变化；探针删、日志 `.audit/r138-*`、docs20 §138。
- **边界**：仅默认 Dragger 键盘焦点环；不改其它 Upload 模式/文件列表/disabled/拖放/悬停过渡与 API；像素仅 Light standard 空文件拖放区，其余主题尺寸/态未另测；旧 backlog 不变，整体 goal active。

### Round 129：Tree 状态底色收窄到标题胶囊，键盘焦点环改围 active 节点内容（2026-12-27，goal round 129）

- **焦点环几何**：antd `tree/style/index.js:79-85` 只给 `.ant-tree-treenode-active .ant-tree-node-content-wrapper` 画 `genFocusOutline`（3px #91caff，offset1）；rc-tree 1.5.3 `Tree.js:824-844` activeKey 为可见 selected 否则第一可见行。旧探针 440×260 Light Tree bounds `{24,24,332,112}`，Tab 后整树自动环 bbox x20..359/y20..139；现 `ant/tree.go:225-259,380-393` 关闭 List 整盒环并用 active 标题胶囊 Bounds 自绘，根胶囊 `{52,26,72,24}` 环 bbox x48..127/y22..53，子胶囊 `{76,54,58,24}` 随 ↓ 更新。
- **状态底色**：`ant/tree.go:263,342-367,379` 把 hover 从整行移到胶囊（原 200ms Colors 过渡保留），加 active `t.SurfaceHover` 胶囊底；`SelectionColor(s.Transparent)` 关闭 MyGo List 给选中整行的 Accent（聚焦 #1677ff）/SurfacePressed（失焦 #f0f0f0/#303030），只留本地选中胶囊 SelectionBg #e6f4ff。`TreeSelect` 复用 Tree 自动继承；无导出 API 变化。
- **测试/golden**：新增 `ant/uiux_tree_focus_ring_test.go:55::TestUIUXTreeFocusRingOnActiveCapsule`（3 子测：Tab+↓↓、初始可见选中、隐藏 selected 回退首行）PASS；更新 `ant/uiux_tree_motion_test.go:34::TestUIUXTreeHighlightColorTransitions` 采样胶囊并断言行外白。4 张 `extra-25` golden 因旧整行灰底移除而合理变化（Light #f0f0f0→白、Dark #303030→#141414；标准11208/紧凑8690 diff px），旧图 `.audit/r137-golden-old` 备份、候选 `.audit/r137-golden-new`，白名单更新后1556 golden PASS。探针删、日志 `.audit/r137-*`、docs20 §137。
- **边界**：仅 Tree 节点状态视觉与焦点区域；不改行高/缩进/展开/选择键语义/aria/API；active 灰底仅 FocusVisible 自绘，hover 走信号；Dark/Compact 的焦点环未另写独立像素测；旧 backlog 不变，整体 goal active。

### Round 128：竖向 Tabs 焦点环由整列收窄到居中 label 内容（2026-12-27，goal round 128）

- **焦点对齐**：antd `tabs/style/index.js:595` 同一 `.tab-btn:focus-visible` 规则也覆盖竖向 Tabs（rc-tabs TabNode `.tab-btn` 只包 icon/label）。旧探针 420×220 Light，Column padding24，TabsVertical：ButtonBase bounds `{24,24,371,34.478}`，默认环围整列（顶20-22/左20-22/右396-398）；label bounds `{195.5,32,28,18.478}` 才是 antd 目标。现 `ant/tabs.go:522-528` 竖向 tab 加 `FocusRing(false)`，`tabsLabel` 返回 Row 存到 `label`，`:547-556` DrawOver 在 FocusVisible 用已布局 `label.Bounds()` 调 `p.FocusRing(lr,0)`，同 offset1/3px 主题环；Card/横向不改。
- **测试/证据**：`ant/uiux_tabs_focus_ring_test.go:20::TestUIUXTabsFocusRingGeometry` 新增 `:118 vertical-content`：label四向5px窄带各恰3个 `91caff`（top28-30，left192-194，right225-227，bottom51-53），整列旧环边缘无ring。3子测PASS、full ant PASS、1556 golden PASS无变化；探针删，日志 `.audit/r136-*`，docs20 §136（§135追加更正注记）。
- **边界**：只收窄竖向Tabs键盘焦点环到label；不改列宽布局/墨条/文字色/点击/键盘/aria/API、Card/横向；其它尺寸/主题/态未另测；旧 backlog 不变，整体 goal active。

### Round 127：线型/换行 Tabs 焦点环改为围 `.tab-btn` 内容区（2026-12-27，goal round 127）

- **焦点几何修正**：antd `tabs/style/index.js:595` genFocusOutline 作用于 `.ant-tabs-tab-btn`；rc-tabs 2.0.0 TabNode 证明其只包 icon/label，不含外层 tab 上下12px horizontalItemPadding。Round124 把本地整枚 ButtonBase（含顶部 padY）外环当正确（`line-outside`）属误判；旧探针 560×180 Light「概览」bounds `{24,24,28,30.478}`，旧环顶部 y20-22；antd 对应内容区应 y32-34。现 `ant/tabs.go:363-370` 加 `FocusRing(false)`，`:394-398` DrawOver 在 FocusVisible 时用 `p.FocusRing(rect扣padY,0)` 画内容区环（3px #91caff, offset1）；Card 的 -3 内缩、竖向 Tabs 不改。
- **测试/证据**：更新 `ant/uiux_tabs_focus_ring_test.go:19::TestUIUXTabsFocusRingGeometry`：`:46 line-content` 旧顶 -5..-1 白、+8..+10 #91caff、+7/+11白，左侧 -4..-2 #91caff/-5,-1白；`:83 card-inside` 保持。底部环因本地无底部padding仍 y55-57。formal/full ant PASS、1556 golden PASS无变化；探针删，日志 `.audit/r135-*`，docs20 §135 + §124更正注记。
- **边界**：仅修横向线型/换行 Tabs 内容区环；不改竖向 Tabs 的整项环、Card/尺寸/墨条/文本/点击/键盘/aria/API；其它主题尺寸态未另测；旧 backlog 不变，整体 goal active。

### Round 126：已排序 Table 表头分隔线在未 hover 时也保持透明（2026-12-27，goal round 126）

- **缺口/修复**：antd `table/style/sorter.js:34-39` `th.column-sort` 把表头底切 `tableHeaderSortBg` 且其 `::before { transparent !important }`，与 `:17-21` hover 独立。Round125 本地只在 sortHover 时 Transparent，排序后移开指针线回 BorderSecondary。Dark 旧探针（760×260 padding24，表头y51 线x261）：已排序无 hover 底303030但线2e2e2e（Light 均量化 f0 看不出）。现 `ant/table.go:680-688` 同一 AnimateColorTo 目标扩为 `sortHover.Get() || sortOrder.Get().Column == id`，仍200ms EaseCSS；取消排序自动淡回，其它不动。
- **测试/证据**：新增 `ant/uiux_table_sorted_separator_motion_test.go:19::TestUIUXTableSortedSeparatorStaysTransparent`：Dark idle线2e2e2e/底1d1d1d→Click部门→移开停稳底=线303030（旧失败）→再点两次取消+移开停稳底1d1d1d/线2e2e2e。formal/full ant PASS、1556 golden PASS无变化；探针删，日志 `.audit/r133-*`。
- **边界**：只补 column-sort 非hover持久透明与取消回色，不改hover淡出/非排序/bordered/底色几何/排序/焦点/aria/API；未逐帧采样排序切换曲线或键盘排序；旧 backlog 不变，整体 goal active。

### Round 125：可排序 Table 表头分隔线补齐 hover 200ms 淡出（2026-12-27，goal round 125）

- **缺口/修复**：antd `table/style/index.js:95-104` th::before `background-color motionDurationMid` 200ms（默认 ease），`sorter.js:17-21` 可排序表头 hover 时 `::before` 目标 `transparent !important`；本地 DrawOver 旧静态画 `internal.BorderSecondary(t)`，父背景 300ms 到同色只造成“假消失”（暗色旧线 46,46,46 vs hover 底 39,39,39）。现 `ant/table.go:663-693` 的 sortable cell 增加 `sortHover`（NewSignal/OnHover），`AnimateColorTo` 200ms EaseCSS 在 hover 目标 Transparent/否则 BorderSecondary，DrawOver 用动画色；非排序格保持静态。
- **测试/证据**：新增 `ant/uiux_table_sorter_separator_motion_test.go:21::TestUIUXTableSortableSeparatorHoverFade`：hover 首帧线已离开 f0（且不等于底）、停稳线=底=f0、移出首帧线与底同色、移出停稳回 f0/fafafa；旧实现失败。Golden 审核：light 不变；仅暗色 `table-05` 2 张变化，Pillow 确认 standard 8px/compact6px `46,46,46→39,39,39` 等于 hover 底，备份 `.audit/r132-golden-old` 后白名单重生成并通过 1556 全量。探针删，日志 `.audit/r132-*`。
- **边界**：只补 sortable 表头既有分隔线 hover/移出 200ms 颜色；非排序、bordered、几何/位置、背景300、排序/焦点/点击/aria/API不改；暗色覆盖终态、未另测其它主题/尺寸中间帧；旧 backlog 不变，整体 goal active。

### Round 124：Card Tabs 键盘焦点环改为 antd genFocusOutline(-3) 内缩几何（2026-12-27，goal round 124）

- **焦点对齐**：antd 6.7.2 `tabs/style/index.js:6-32 genCardStyle` 的 `:29` 对卡片页签外层用 `genFocusOutline(token,-3)`（3px colorPrimaryBorder，offset -3），`:30-32` 关掉内层 btn outline；普通线型页签 `:595` 用默认 offset1 外扩。本地 `tabsCardTab` 原依赖主题 `FocusRingOffset=1`，旧探针 560×180 Light padding24：卡片「概览」62×40，Tab 后外环 y20-22/x20-22/底65-67，与卡片内缩不符。现 `ant/tabs.go:432-437` 仅给 card ButtonBase 链加 `FocusRingOffset(-3)`。
- **测试/证据**：新增 `ant/uiux_tabs_focus_ring_test.go:18::TestUIUXTabsFocusRingGeometry`：`:45 line-outside` 线型仍外环；`:71 card-inside` 卡片外侧 -4..-1 全白、top/left内沿0..2及底部-3..-1 为 #91caff、+3白。旧卡片实现失败。formal PASS、full ant PASS、1556 golden PASS无变化；探针删，日志 `.audit/r131-*`。
- **边界**：只改 Card Tabs 焦点环内缩，不改普通/换行/竖向 Tabs、颜色目标/尺寸/点击/aria/API；Light standard 未选中卡像素断言，其它尺寸/暗色/HighContrast/disabled/selected 未各测；旧 backlog 不变，整体 goal active。

### Round 123：复核并固化桌面 Button 的 antd 3px 焦点环几何（2026-12-27，goal round 123）

- **复核/结论**：antd 6.7.2 `button/style/index.js:63` genFocusStyle → `style/index.js:60-66` outline 3px solid colorPrimaryBorder（Light #91caff）、offset1、transition 0s；`alias.js:74` lineWidthFocus=3。本地 Button 依赖 ButtonBase 默认环，`bridge.go:75-79` 已映射 Focus=BorderColor(primary)、宽3、offset1。旧探针（420×180 Light，padding24，default+primary）Tab 后环 y20-22/左侧x20-22=`91caff`，外/内间隔均1px白，主色按钮环也为91caff；与 antd 一致，无生产源码缺口。
- **测试**：新增 `ant/uiux_button_focus_ring_test.go:19::TestUIUXButtonFocusVisibleRing`：默认/idle无环、Tab 后顶部+左侧3px #91caff +1px间隔、再Tab主色按钮同样3px colorPrimaryBorder；bounds88×32。
- **证据/边界**：formal PASS、full ant PASS、1556 golden PASS 无变化（无生产源码改动）；探针删，日志 `.audit/r130-*`。只固化 Light standard 默认/主色键盘焦点环，不覆盖 disabled/HighContrast/Dark/其它变体；旧 backlog 不变，整体 goal active。

### Round 122：复核 ant-mobile 状态过渡并固化真实激活回归测试（2026-12-27，goal round 122）

- **复核/结论**：Round121 的 Button 假覆盖提醒“有 Animate 不等于实际属性被补间”。逐项重读 ant-mobile 5.43 CSS 与本地变化属性：Collapse 箭头 Pose、Switch 轨道 Colors/内层把手 Pose/文字偏移、Segmented item Colors/thumb x,width、ProgressBar width/ProgressCircle dashoffset、Rate 星色均有同值 motion 且真实驱动；FloatingBubble opacity 由 NewAnimated 覆盖，Dropdown 简化形态无独立箭头。临时探针五项 Set 后 `anim/frame=true`，停稳 false，无第二个源码缺口；本轮不猜改生产源码，转为正式回归测试。
- **测试**：新增 `ant-mobile/uiux_motion_activation_test.go:16::runMobileMotionActivation` / `:52::TestUIUXMobileStateMotionActivation` 五个子测（`:53 Collapse`、`:66 Switch`、`:74 Segmented`、`:84 Progress`、`:99 Rate`）：初态→Set 后必须请求帧且 Animating→100ms 整图已变仍过渡→最终停帧且终态图不同。
- **证据/边界**：formal 5/5 PASS、full ant-mobile PASS、1556 golden PASS 无变化（无生产源码改动）；探针删，日志 `.audit/r129-*`。本轮只测激活/中间图/停稳，不固定这五项的完整 easing/时长像素曲线；旧 backlog 不变，整体 goal active。

### Round 121：ant-mobile Button 按压叠层补齐 150ms CSS ease Colors 过渡（2026-12-27，goal round 121）

- **动效对齐**：antd-mobile 5.43.0 `button.css:23` `.adm-button { transition: opacity ease 0.15s }`，`:40-45` 的 `::before` 从 `opacity:0` 到 `:active opacity:.08`。本地用 Pressed Background 模拟按压层（实底 darken 8% / 透明底黑 8%），但原 `ui.Animate` 只有 `Opacity:true`、没有 `Colors:true`，按下硬切。旧探针 390×160 Light，Column padding16：min bounds `{16,16,60,39.8}`、采样 `(22,35)` 初始 `1677ff`→Press 立即 `146deb` 无帧；CancelPress 立即回 `1677ff` 无帧。现 `ant-mobile/button.go:171-174` 同一 150ms CSS ease Transition 补 `Colors:true`。
- **测试/证据**：新增 `ant-mobile/uiux_button_press_motion_test.go:18::TestUIUXButtonPressColorTransitionCSSEase`：主色「确定」初始 1677ff 无帧→Press 中间帧→停稳 146deb；CancelPress 中间→停稳回 1677ff。全 `ant-mobile` PASS、1556 golden PASS无变化；探针删，日志 `.audit/r128-mobile-button-*`。
- **边界**：只补移动端 Button 既有按压叠层 Colors（透明/描边共用路径未另测）；不改目标色/几何/文字/回调/disabled/loading、桌面 Button、其它 mobile 控件/API；旧 backlog 不变，整体 goal active。

### Round 120：EditableText 展示态悬停底色补齐 Typography operationUnit 的 300ms Colors 过渡（2026-12-27，goal round 120）

- **动效对齐**：antd 6.7.2 `typography/style/index.js:51-63` 把 edit 操作归入 `operationUnit(token)`；`es/style/index.js:145-169` 声明 `transition: all motionDurationSlow`（300ms，缺省 CSS 默认 ease）。本地 `ant/native.go::EditableText` 把展示态文字 + 常驻铅笔做成整行 ButtonBase（既有可发现性适配），启用态 hover 背景 `FillTertiary` 原先无 Animate、立即硬切。旧探针（420×180 Light，padding24）：RoleButton bounds `{24,24,372,22.478}`、采样 `(210,26)`，初始 `ffffff`→MoveTo 立即 `f5f5f5` 且无帧/动画。现 `ant/native.go:305-313` 启用态追加 `ui.Animate(typographyActionMotion, Colors:true)`（`typography.go:297` 300ms EaseCSS，和 ant.Link 共用）。
- **测试/证据**：新增 `ant/uiux_editable_motion_test.go:22::TestUIUXEditableTextHoverColorTransition`：初始白→hover 启动帧→96ms 中间色仍 Animating→约 200ms 仍 Animating→300ms 停帧 `f5f5f5`；移出 300ms 中间色停帧回白。全 `ant` PASS、1556 golden PASS无变化；探针删，日志 `.audit/r128-*`。
- **边界**：只补启用态展示按钮既有 hover 背景的 300ms Colors；不改编辑态/焦点环/单击键盘编辑/Disabled/文字铅笔静态色/几何/aria/API；旧 backlog 不变，整体 goal active。

### Round 119：TimeInput 时钟后缀按钮补齐 200ms CSS ease 的悬停底色过渡（2026-12-26，goal round 119）

- **动效对齐**：antd 6.7.2 `date-picker/style/index.js:156-171` picker suffix `transition: opacity/color motionDurationMid`（200ms CSS ease）；本地 TimeInput 显式可点时钟 ButtonBase（28×28，hover FillSecondary）是既有交互适配但无 Animate。旧探针（420×180 Light，padding24）：RoleButton bounds `{216,26,28,28}`、采样 `(230,28)`，初始 `ffffff`→MoveTo 立即 `f0f0f0` 且无帧/动画。现 `ant/picker.go:84-85` 时钟 ButtonBase 详情追加 `ui.Animate(pickerCellColorMotion, Colors:true)`（`:18` 200ms EaseCSS；复用于时间 cell 与 suffix）。
- **测试/证据**：新增 `ant/uiux_timeinput_clock_motion_test.go:20::TestUIUXTimeInputClockHoverColorTransition`：初始白→首帧 fefefe→96ms f1f1f1→200ms停帧 f0f0f0；移出200ms回白。全 `ant` PASS、1556 golden PASS无变化；探针删，日志 `.audit/r127-*`。另复核 antd-mobile 5.43 CSS 全部 transition 组件与本地 Animate 对应，无新移动端缺口改动。
- **边界**：只补时钟按钮既有 hover 底色200ms；不改 28×28命中/Attach/Icon色/点击/面板/Disabled+ReadOnly步骤/aria/API、不迁 suffix pointerEvents none/clear 互斥显隐；旧 backlog 不变，整体 goal active。

### Round 118：ant.Link 补齐 Typography.Link / operationUnit 的 300ms 颜色过渡（2026-12-26，goal round 118）

- **动效对齐**：antd 6.7.2 `typography/style/mixins.js:40-66 getLinkStyles` 对 Link 展开 `operationUnit(token)`，后者在 `typography/style/index.js:145-165` 声明 `transition: all motionDurationSlow`（300ms CSS 默认 ease）及 hover colorLinkHover / active colorLinkActive。本地 Typography 复制按钮 Round70 §78 已有 `typographyActionMotion` 300ms，但 `native.go::Link`（Typography.Link）有 Hover/Pressed 色目标却无 Animate。旧探针（420×120 Light，Column padding24）：RoleLink bounds `{24,24,372,22.001}`，初始最深文字 RGB 和396→MoveTo 立即537且无帧。现 `ant/native.go:34-40` Link attrs 加 `ui.Animate(typographyActionMotion, Colors:true)`（`typography.go:297` 300ms EaseCSS）。
- **测试/证据**：新增 `ant/uiux_link_color_motion_test.go:21::TestUIUXLinkHoverColorTransitionCSSEase`：初始396→首帧401→96ms 498→约200ms仍 Animating→300ms停帧537（525–550）；移出300ms回程经中间色回396。全 `ant` PASS、1556 golden PASS无变化；探针删，日志 `.audit/r126-*`。
- **边界**：只补 ant.Link 既有 hover/pressed 文字色 Colors300ms（hover/移出有像素回归，pressed共用 Transition 未另测）；不改目标色/下划线/焦点/键盘/URL/Disabled/API、原生 ui.Link、Breadcrumb/Anchor 或 Typography 复制按钮既有路径；旧 backlog 不变，整体 goal active。

### Round 117：竖向 Tabs 页签本体补齐共享 `tab-btn` 的 300ms CSS ease Colors 过渡（2026-12-26，goal round 117）

- **动效对齐**：antd 6.7.2 `tabs/style/index.js:544-546` 的 `.ant-tabs-tab-btn transition:all motionDurationSlow`（300ms CSS 默认 ease）是横向/竖向共享基础，vertical 只覆写 padding 等布局；本地独立 `tabsVertical` 只给右侧指示条挂 Animate，页签本体 hover/selected/pressed 文字与浅底硬切。旧探针（420×180 Light，两个竖向页签，明细 bounds `{24,74.47754,371,34.47754}`，采样右下内8px/最深文字）：初始 `ffffff`/RGB和93→MoveTo 立即 `f5f5f5`/468且无帧。现 `ant/tabs.go:486` 的 tabsVertical attrs 加 `ui.Animate(tabsLineColorMotion, Colors:true)`（`:18` 300ms EaseCSS）。
- **测试/证据**：新增 `ant/uiux_tabs_vertical_motion_test.go:20::TestUIUXTabsVerticalHoverColorCSSEase`：MoveTo 启动→96ms 底`f8f8f8`/文字364→约200ms仍 Animating→300ms 停帧底`f5f5f5`/文字约468；移出300ms回白/正文约93。全 `ant` PASS、1556 golden PASS无变化；探针删，日志 `.audit/r125-*`。
- **边界**：只补竖向页签本体 Colors300ms；不改横向/卡片/换行、指示条交叉淡出/antd几何ink、几何/键盘/aria/API；本地悬停浅底目标沿用既有，仅加过渡；旧 backlog 不变，整体 goal active。

### Round 116：Transfer 中间移动按钮补齐 antd Button 的 200ms 颜色过渡（2026-12-26，goal round 116）

- **动效对齐**：antd 6.7.2 `transfer/style/index.js:267-277` 的 actions 使用 antd Button（small primary 24×24）；`button/style/index.js:34` 对 color/background/border/box-shadow/opacity 声明 `motionDurationMid motionEaseInOut`（200ms EaseAntdInOut）。本地 `ant/transfer.go` 自绘 ButtonBase 具备相同 hover/pressed 色目标但无 `ui.Animate`：旧探针（560×340 Light，勾选候选A并移走指针等行300ms settle）active 按钮 `{188,74,24,24}` hover 从 `1677ff` 立即硬切 `4096ff` 且无帧。现 `:397` 的共享 arrow Style 加 `ui.Animate(internal.MotionMid(), Colors:true)`（`:392-397`），左右移动共用。
- **测试/证据**：新增 `ant/uiux_transfer_action_motion_test.go:21::TestUIUXTransferActionHoverColorTransition`：初始 active `1677ff`→MoveTo 后启动、首帧未到终态→96ms `3890ff`→200ms停帧`4096ff`；移出200ms回程精确`1677ff`。现有 Transfer 行 300ms 测试也通过；全 `ant` PASS、1556 golden PASS 无变化；探针删，日志 `.audit/r124-*`。
- **边界**：只补左右移动 ButtonBase 的 Colors200ms EaseAntdInOut；不改尺寸/箭头/禁用判定/移动/选择/回调/API 或 Button 其它属性；hover 有像素回归、pressed 共用同 Transition 未另测；其它 Transfer/旧 backlog 不变，整体 goal active。

### Round 115：Table 内嵌 pager 的页码/箭头按钮补齐 hover 200ms Colors 过渡（2026-12-26，goal round 115）

- **动效对齐**：antd 6.7.2 `pagination/style/index.js:431-434` 非当前页 hover `transition: all motionDurationMid`（200ms CSS ease）+ `colorBgTextHover`，Table 复用该 Pagination；本地独立 Pagination 已有 200ms，但 `ant/table.go::tablePager` 的页码与箭头按钮没有 `ui.Animate`。旧探针（640×520 Light，TablePageSize2）：页码2/下一页按钮32×32，初始白 `ffffff`→hover 立即 `f0f0f0` 且无帧/动画。现 `ant/table.go:48` 新增 `tablePagerColorMotion`（200ms EaseCSS），`:1122` 的 item 与 `:1142` 的 itemIcon 各加 `Colors:true` 过渡；保留原 hover/pressed/current 色与点击/页数/API。
- **测试/证据**：新增 `ant/uiux_table_pager_motion_test.go:19::TestUIUXTablePagerHoverColorCSSEase`：页码2 白→首帧 fefefe→96ms f1f1f1→200ms 停帧 f0f0f0，下一页箭头路径同验，移出200ms 回白。全 `ant` PASS、1556 golden PASS 无变化；探针删，日志 `.audit/r123-*`。
- **边界**：只补 Table 内嵌 pager 页码/箭头的 hover/pressed/current-hover Colors200ms；不改独立 Pagination、ellipsis、几何/点击/disabled/aria/API；当前页切换由 Dynamic 重建、不变成跨项补间；当前页 hover 也走 200ms（沿用本地 Pagination 口径）；旧 backlog 不变，整体 goal active。

### Round 114：Table 展开图标补齐 operationUnit `all 300ms` 的悬停底色过渡（2026-12-26，goal round 114）

- **动效对齐**：antd 6.7.2 `table/style/expand.js:48` 的 row-expand-icon 复用 `operationUnit(token)`（`style/index.js:145-165`）的 `transition: all motionDurationSlow`（300ms CSS 默认 ease）；本地展开按钮的既有 `Hover(Background(FillSecondary))` 无 `ui.Animate`。旧探针（600×320 Light，TableExpandable，按钮32×32，采样左上内4px）：行 hover settle `fafafa` 后移入按钮立即 `f0f0f0` 且 `FrameRequested/Animating=false`。现 `ant/table.go:41` 新增 `tableExpandIconColorMotion`（300ms EaseCSS），`:497` 展开按钮追加 `Colors:true` 过渡；不改按钮几何/箭头/焦点/点击/API 或箭头 `tableExpandArrowMotion`。
- **测试/证据**：`ant/uiux_table_expand_arrow_motion_test.go:158::TestUIUXTableExpandIconHoverColorTransition`：行 hover settle 后移入按钮 `f9f9f9`→96ms `f3f3f3`→约200ms仍 Animating→300ms 停帧 `f0f0f0`；移出按钮但留行内经中间色 300ms 回 `fafafa`。全 `ant` PASS、1556 golden PASS 无变化；探针删，日志 `.audit/r122-*`。
- **边界**：只给既有 hover 底色加 300ms Colors；不改箭头 300ms EaseOutCSS 旋转、几何/命中区/焦点/点击/API 或 antd `operationUnit` 其它属性/inner border 目标；旧 backlog 不变，整体 goal active。

### Round 113：可排序 Table 表头补齐 focus-visible 文字主色与 300ms 过渡（2026-12-26，goal round 113）

- **交互/动效对齐**：antd 6.7.2 `table/style/sorter.js:23-25` 对可排序 `th.column-has-sorters:focus-visible` 声明 `color: colorPrimary`，并由该 th 的 `transition: all motionDurationSlow`（`:16`，300ms CSS ease）补间；鼠标点击后焦点不触发 `:focus-visible`。旧探针（760×260 Light，部门/人数/备注三列）：初始标题最暗 RGB 和90；Tab 后 `Focused("部门")=true` 但仍90且无 Animating/FrameRequested。现 `ant/table.go:667-681` 的可排序 `titleStyle` 以 `cell.FocusVisible()` 动态返回 `Palette.Accent`/`Palette.Text`，标题挂 `tableSorterColorMotion` 300ms `Colors:true`；非排序列不变。
- **测试/证据**：新增 `ant/uiux_table_hover_motion_test.go:292::TestUIUXTableSorterHeaderFocusVisibleColorTransition`：Tab 后首帧和102、96ms 311、约200ms 392 且仍 Animating、300ms 停帧终态395（primary≈396）；鼠标点击后仍 Focused 但颜色从 318 平滑回正文和约90。全 `ant` PASS、1556 golden PASS 无变化；临时探针已删，日志 `.audit/r121-*`。
- **边界**：只补可排序表头标题的键盘 focus-visible 文字色与 Colors 过渡；不改背景 hover/已排序300ms、caret、几何/排序/aria/原生焦点环/API；鼠标点击不启用 focus-visible 色；旧 backlog 不变，整体 goal active。

### Round 112：可排序 Table 表头背景过渡改为 antd sorter 覆盖的 300ms CSS ease（2026-12-26，goal round 112）

- **动效更正**：antd 6.7.2 `table/style/index.js:91` 通用 thead th 是 200ms，但 `table/style/sorter.js:11-16` 的 `.ant-table-thead th.ant-table-column-has-sorters` 更具体，声明 `transition: all motionDurationSlow, left 0s`（300ms CSS 默认 ease），覆盖可排序表头 hover/已排序背景。Round65 误用 `tableColorMotion` 200ms；旧探针 MoveTo `f8f8f8`→96ms `f1f1f1`→再104ms `f0f0f0` 且 `Animating=false`。现 `ant/table.go:634` 可排序表头改用已有 `tableSorterColorMotion`（`:27`，300ms EaseCSS，仅 Colors）；通用表体行/普通表头 200ms 不变，无 API 改变。
- **测试/证据**：更新 `ant/uiux_table_hover_motion_test.go:126` 口径；新增 `:213::TestUIUXTableSortableHeaderHoverCSSEase300`：96ms `f2f2f2` 中间色，Advance(96)+Advance(104) 到旧 200ms 窗口仍须 `Animating/FrameRequested`（旧实现已停），settle 到 `f0f0f0`；移出 300ms 回 `fafafa`。全 `ant` PASS、1556 golden PASS 无变化；探针已删，日志 `.audit/r120-*`。
- **边界**：只改可排序表头背景颜色时长（hover/已排序共用）；不改通用行/普通表头 200ms、sorter caret、排序/布局/aria/API 或 `transition: all` 其它属性；旧 backlog 不变，整体 goal active。

### Round 111：TextArea / TextAreaBuffer 对齐 antd 300ms 边框与焦点阴影过渡，并修复 buffer 悬停覆盖 focus（2026-12-26，goal round 111）

- **动效/状态修复**：antd 6.7.2 `input/style/textarea.js:16` 的 raw `textarea` 为 `transition: all motionDurationSlow`（300ms，CSS 默认 ease），覆盖 outlined 的 border 与 focus box-shadow（单行 Input 是 `input/style/index.js:56` 的 200ms）。旧探针：TextArea 与 TextAreaBuffer 的 hover/focus 边和光环全部硬切、`FrameRequested/Animating=false`；TextAreaBuffer 还残留 `s.Hover(BorderColor)` 使悬停中聚焦边停在 64,150,255（与 Round110 同源）。现 `ant/input.go:72::textAreaMotion`（300ms EaseCSS）挂到 `ant/input.go:544::TextArea` 自建外框（`:582`）与 `ant/native_skins.go:412::TextAreaBuffer` 外框（`:431`，Colors+Shadow）；删除 TextAreaBuffer 状态 hover 边色，由 `inputFocusRing`（`:514`）互斥 When 管 hover/focus。无 API 改变。
- **测试/证据**：新增 `ant/uiux_textarea_focus_motion_test.go:19::TestUIUXTextAreaHoverFocusMotion` 两子测试：初始边217/光环白；hover 96ms 89,161,249→终态64,150,255；悬停中聚焦 96ms 29,124,255 / 光环235,243,255 → 终态22,119,255 / 231,241,255；移出焦点保持、失焦 96ms 中间态→217/白。全 `ant` 通过，1556 golden 通过且无变化；临时探针已删，日志 `.audit/r119-*`。
- **边界**：只补 TextArea/TextAreaBuffer 外框的 Colors+Shadow 300ms 与 priority；不改文本输入/caret/IME、rows/尺寸/行高、校验目标、clear 图标/回调/API；TextAreaBuffer 仍无 antd 对应物。Round110 TimeInput/OnHover 边界与旧 backlog 不变；整体 goal active。

### Round 110：DateInput / TimeInput / DateRangeInput 对齐 outlined 焦点环与 200ms 过渡，并修复输入框 hover 覆盖 focus 边色（2026-12-26，goal round 110）

- **动效/状态对齐**：antd 6.7.2 `date-picker/style/index.js:94` picker root `transition: border / box-shadow / background-color 200ms`（CSS ease），并经 `variants.js` 套用 input outlined：hover 只换 border 并保持白底，`:focus-within` 为 1px primary 边 + 2px 10% 光环。本地 `wrapPickerWidth` 之前无 focus 样式/过渡；DateInput/DateRangeInput 还误继承 MyGo buttonStyle 的灰色 hover 底与偏深即时 focus ring，TimeInput 只有硬切主色边。现 `ant/picker.go:421` 起用 `inputFrameColors`、`FocusRing(false)` 与 200ms EaseCSS Colors+Shadow：DateInput/DateRangeInput 调 `inputFocusRing` 得 1px active 边 + 2px halo；TimeInput 的 `focusHalo=false` 只调 `inputFocusBorder` 过渡边框、不叠外框 halo（保留分段原生 pill/ring，防键盘双环）；picker 的 Hover 仅覆盖 `Background(bg)` 保持白底。无 API/面板行为变更。
- **额外修复（全局输入框）**：MyGo 状态顺序 FocusWithin 早于 Hover（`style/attr.go:190-199`），实测 **TextInput 悬停中聚焦** 边框停在 64,150,255 而非 primary 22,119,255（旧测试只无 hover 的 tt.Focus 未覆盖）。`ant/input.go:237::inputFocusBorder` 改 `OnHover` 信号 + 互斥 `When(focus)` / `When(hover && !focus)`；`inputFocusRing`（`:227`）保留 `FocusWithin` shadow；`inputFrame`/TextArea/NumberInput 移除状态 hover 边色，所有经 inputFrame/inputFocusRing 的输入路径统一 focus 覆盖 hover。
- **测试/证据**：新增 `ant/uiux_picker_focus_motion_test.go:23::TestUIUXPickerHoverFocusRingMotion` 四路径（TextInput/DateInput/DateRangeInput/TimeInput）：初始边217/光环白/背景白；hover 96ms 中间→终态边64,150,255、白底；hover 中聚焦 96ms→终态边22,119,255、白底，前三者光环→231,241,255，TimeInput 不叠外 halo（白）；指针移出但焦点保持时色/环不回落；再失焦回217/白。另 `:201::TestUIUXTimeInputKeyboardFocusRing` 验证键盘 Tab 后外框边22,119,255、外 halo 白，同时分段原生环145,202,255仍在。全 ant 通过；1556 golden 32 张变化（input-05/08/12/29/50、select-21/23/32 ×4），Pillow diff 确认仅边框/光环及 DateInput hover 背景245→255（dark39→20）修复，白名单重生成二次通过；探针已删，日志 `.audit/r118-*`。
- **边界**：只修 outlined 输入/选择器包装层 hover/focus 与全局 inputFocusRing 优先级；不改 picker 面板内部其它 transition、逻辑/API 或 Checkbox/Radio/Select trigger 等独立状态层。TimeInput 不叠外框 halo（保留 MyGo 分段原生 pill/ring；键盘时非 antd 完整外环）；MyGo `OnHover` 是单回调赋值，调用方若在返回的 ant 输入控件上再次 `.OnHover` 会覆盖内部悬停信号（与 Button/Checkbox/Select/Slider 等其它内部占用 OnHover 的控件一致，无叠加 API）。旧 backlog 不变；整体 goal active。

### Round 109：审查台账校准——关闭 ProgressSuccessColor 与移动端初始偏差的过期记录（2026-12-26，goal round 109）

- **台账/注释校准**：`ant/feedback.go::ProgressStrokeColor` 仍写“success.strokeColor 仍未移植”，但 `ProgressSuccessColor` 已由 Round16/17（§25/§26）实现；antd `progress.d.ts:40-42` 的 `SuccessProps.strokeColor?: string` 仅接受 string，无渐变形式。改正 godoc；docs/20 §40.1/§38 旧边界加历史注记（Round35/36 §43/§44 `ProgressStrokeGradient` 等）；docs/16 §12.2 的 2026-12-18 初始偏差清单加状态提示，并标注 §12.4 已关闭的 #4 NumberKeyboard、#5 ImageViewer、#8 Stepper、#9 WaterMark、#10 PickerView 等条目。
- **验证/边界**：仅注释/文档，无行为、API、golden 变化；`go test ./ant -run Progress` 与全 `ant-mobile` 通过。其余旧 backlog 不变；整体 goal active。

### Round 108：InputNumber 步进按钮补齐 hover 高度 50%→60% 的 flex 等效过渡（2026-12-26，goal round 108）

- **几何/动效对齐**：antd 6.7.2 `input-number/style/index.js:146-166,171-208` 的 action 自带 `transition: all 200ms linear`，input-mode 常态 height 50%、hover 非 disabled 60%；`.actions` 为 flex 列、两项 flex:auto、overflow hidden。Edge159 实测 100px 容器 hover 上项终态 **54.5469 / 45.4531**（60/110 与 50/110），不是 60/40。本库 `ant/input.go:1015` 加 overflow clip；`:1018,1035,1094` 两侧 hover 信号，`:1031-1034` `otherExhausted`；`:1044-1057` 动态 Height 以 50/60 basis 比例分配（双方 basis 起始 50，仅非耗尽 hover 升60，`contentH*self/(self+other)`）：无有效 hover 15/15、单侧 16.36/13.64 对称、双方 15/15；耗尽项仍以 50 参与 shrink（v=99 悬停下项→上13.636364/下16.363636，v=0 对称），`:1079-1083` 既有 200ms Linear transition 追加 `Height:true`。移出回 15/15；无新 API。
- **测试/证据**：新增 `uiux_numberinput_height_motion_test.go:20`（初始 15/15；96ms 15.872726/14.127274 progress .640；停稳 16.363636/13.636364；悬停耗尽 15/15、恢复 12 回 16.36/13.64；移出 15/15；下项反向对称）；新增 `uiux_numberinput_height_motion_test.go:175::TestUIUXNumberInputStepExhaustedSiblingHeightMotion`（v=99/v=0 的耗尽 sibling、值恢复、直接跨项；和恒30）。高度加入后旧颜色测试的固定 arrow 像素失效：`uiux_input_focus_motion_test.go:284` 改测 v=99 disabled 固定像素 177→196→211 progress .559/linear .560；`uiux_numberinput_pressed_motion_test.go:21` 的 hover/cancel 改当前 bounds `max(B−R)`（0→159，cancel>100），press/cancel 背景 fafafa↔ffffff、离开177、耗尽211 继续通过。全 ant、1556 golden（无静态变化）通过；探针 r114（含 exhaust_hover）已删，日志 `.audit/r114-*`。
- **边界**：只补 hover 高度几何；`.actions` 宽度/opacity 展开、常显、边框/分隔线、步进/键盘/点击/语义/API 不变；旧 backlog 不变；整体 goal active。

### Round 107：InputNumber 步进按钮对齐 antd 初始/hover/disabled 配色（2026-12-26，goal round 107）

- **状态目标对齐**：antd 6.7.2 `input-number/style/index.js:146-166` action `transition: all 200ms linear`，hover 只转 `handleHoverColor=colorPrimary`（无背景）、disabled `colorTextDisabled`，input-mode 初始 `colorIcon`=`colorTextTertiary`。本库 `ant/input.go:1038-1044` 旧初始 `Palette.TextMuted`（TextSecondary 0.65）、hover `SurfaceHover` 灰底 + `Palette.Text`、disabled 仍 TextMuted。现初始 → `internal.TextTertiary`，hover → `s.Palette.Accent` 且删除灰底，disabled → `internal.TextDisabled`；沿用 200ms Linear Colors 与 Pressed(FillAlter)。未改几何/语义/API；hover 高度 50%→60% 与 actions 展开当时仍未做（边界；hover 高度已由 Round108 §116 补齐，actions 展开仍保留）。
- **测试/证据**：旧探针初始 arrow 最暗 142、hover bg f5/fixed98、minSum294（press fafafa）；新初始177（白底）、hover 96,162,255（白底）、press fafafa、cancel 回白、移出回177、v=99 耗尽 disabled 211 灰。改写 `uiux_input_focus_motion_test.go:285` 线性测试（R progress .642 对 .640）及 `uiux_numberinput_pressed_motion_test.go:21` 按压测试。Golden 16 张 `input-03/11/27/45 ×4` 仅步进箭头像素（compact34/standard32；input-45 两组68/64）更新并重跑通过；全 ant、1556 golden 通过；探针 r113 已删。（Round108 加入高度后线性测试已改测 v=99 disabled；hover/cancel 改 max(B−R)，见 §116.3。）
- **边界**：只改初始/hover/disabled 配色目标；常显、hover 高度 50%→60%、actions 宽度/opacity、按键/语义/API 不变；其余旧 backlog 不变；整体 goal active。（Round108 已补齐 hover 高度 50%→60%；常显与 actions 展开仍保留。）

### Round 106：Table / Transfer 独立复选框补齐 checked hover 与 300ms Colors 过渡（2026-12-26，goal round 106）

- **状态/动效对齐**：Table `tableCheckboxFace`、Transfer `transferSelectAllBox`、`transferCheckbox` 是独立视觉复选框，但 antd 使用同一 Checkbox：checked hover bg `colorPrimaryHover` + border `transparent`，方块 `transition: all 300ms`（`checkbox/style/index.js:66,121-124,142-145`）。三处旧都缺目标/过渡。`table.go:978,998-999` 挂 300ms EaseCSS Colors，table checked Hover/GroupHover 改 HoverColor+Transparent；`transfer.go:544,554`（全选）挂 `transferItemColorMotion` 300ms，checked Hover border→Transparent；`transferCheckbox` `:626,639-640` 挂 300ms 并补 checked Hover/GroupHover。未选中/mixed/disabled/行背景/几何/API 不变。
- **测试/证据**：旧探针 Table 全选/行 checked hover fill仍22、border 44/37；Transfer 全选 fill64/border82（border错）、行框 fill22/border37。新四路径 fill64,150,255，border R 121/102/123/102（R≥90 且 border.R−fill.R≥25），96ms fill R=52 progress .714 对 EaseCSS(128/300)=.719，首帧/96ms 请求帧、300ms 停帧、移出回22,119,255。新增 `ant/uiux_table_transfer_checkbox_hover_test.go::TestUIUXTableTransferCheckboxCheckedHover`，四路径分别覆盖 GroupHover-only 与 Hover。全 `ant`、1556 golden（无静态变化）通过；探针 r112 已删；docs/20 §114。
- **边界**：只补这三个独立视觉复选框的 checked hover 目标及 300ms Colors；不改未选中/mixed/disabled、勾图标动画、行/cell 既有 motion、尺寸/语义/API；旧 backlog 不变；整体 goal active。

### Round 105：Checkbox 选中态 hover 边框对齐 antd transparent（2026-12-26，goal round 105）

- **状态目标对齐**：antd 6.7.2 `checkbox/style/index.js:121-124,142-145` 的选中项 hover（wrapper hover 与自身 hover）为 `backgroundColor: colorPrimaryHover`、`borderColor: transparent`。本库 `ant/checkbox.go::checkboxFace` 选中分支 `s.Hover` 与 `s.GroupHover` 旧都设 `s.BorderColor(hover)`。两处改为 `s.BorderColor(s.Transparent)`（背景仍 `HoverColor(t,t.Accent)`，1px 边框宽度不变），共享覆盖 Checkbox / CheckboxGroup 子项 / 全选主框；未选中/mixed、disabled、300ms Colors、Wave/焦点/几何/API 不变。
- **测试/证据**：旧探针（360×140，预勾选「同意协议」）hover 后填充 `(64,150,255)`、顶边 `(26,25)=(82,160,255)`；新顶边 `(123,182,255)`、填充不变。新旧 hover RGB 差异只在 `(24,25)-(40,41)` 的 28 个边框/圆角像素，初始图 0 差异。新增 `ant/uiux_checkbox_checked_hover_border_test.go::TestUIUXCheckboxCheckedHoverTransparentBorder`，覆盖 GroupHover（hover 标签）与 Hover（hover 方块）、初始/移出回原色，断言顶边 R≥100 且 border.R−fill.R≥40（旧 18 失败）。全 `ant`、1556 golden（无静态变化）通过；探针 r111 已删。
- **边界**：只改 checkboxFace 系列（Checkbox / CheckboxState / CheckboxGroup 子项与全选主框）的选中 hover border transparent；直边像素不变，视觉差仅 1px 外缘抗锯齿 28 像素；未选中/mixed/disabled/动画/几何/API 不变。Table 的 `tableCheckboxFace` 与 Transfer 的 `transferSelectAllBox` / `transferCheckbox` 是独立实现，已在 Round 106 §114 补齐 checked hover 与 300ms Colors；其余旧 backlog 不变；整体 goal active。

### Round 104：ant-mobile Button loading 态并入 disabled 的 40% 整体不透明度（2026-12-26，goal round 104）

- **状态对齐**：antd-mobile 5.43.0 `es/components/button/button.js:26` 的 `disabled = props.disabled || loading` 让 loading 也套用 `adm-button-disabled`；`button.css:85-87` 该 class `opacity:0.4`。本库 `ant-mobile/button.go:186` 旧 `if cfg.disabled` 只给 disabled 加 `s.Opacity(0.4)`，且 `DimDisabled(false)` 关闭 ButtonBase 自身淡化，所以 loading 主色按钮保持全不透明（仅内层 DotLoading 0.6）。改为 `if cfg.disabled || cfg.loading` 共用 40%（复用已有 150ms `EaseCSS` Opacity 过渡）；godoc 同步；点击 guard/Disabled、loader/loadingText、布局/配色/几何/API 不变。
- **测试**：新增 `ant-mobile/uiux_button_loading_opacity_test.go::TestUIUXButtonLoadingOpacity`（390×260）：旧探针 loading `22,119,255` == 普通（Access Disabled=true、点击不回调），disabled 为 `162,201,255`；新 loading 像素 == disabled，普通仍 `22,119,255`、差量 ≥50、点击不回调。全 `ant-mobile`（含 16 张移动 golden）通过，无 golden 变化；临时探针 r110 已删；docs/20 §112、docs/16 §12.21。
- **边界**：只改 ant-mobile Button loading 的整按钮 40% 不透明度（与 disabled 同 class）；不改点击语义、loading 内容替换、配色/几何/API、disabled 或其它 ant-mobile 控件；`samples/mobile` 的 `BtnLoadDisable` 会随上游在示例中变 40%；整体 goal active。

### Round 103：Select 家族 clear/arrow 补 200ms opacity 显隐淡化（v2 有值即显适配）（2026-12-26，goal round 103）

- **动效适配**：antd 6.7.2 `select/style/index.js:48-88` 的 `.ant-select-clear` 与 `select/style/select-input.js:159-165` 的 `.ant-select-suffix` 均有 color/opacity 200ms ease，但 antd 由 `:hover, :focus-within` 门控、值为空时卸载 clear，值切换本身不做淡出。本库 v2 沿用「有值即显 clear、否则 arrow」取舍，把同一 200ms ease 用于该值驱动的显隐：`ant/select.go` 新增 `selectClearVisibilityTransition()`（Colors+Opacity，`EaseCSS`）；Select/SelectMulti/SelectSearch/Combobox·Autocomplete/triggerBox（Cascader·TreeSelect）的 clear 与 arrow 挂 `Enter/Exit Opacity(0)`，依赖 MyGo `ui.Show` 的退场 ghost/Enter，无需常驻叠层。朗读名、点击/OnChange、几何、静态色目标不变；arrow 的 Colors 同步补 suffix color 200ms；并修正 triggerBox 过期 godoc。
- **测试**：新增 `ant/uiux_select_clear_visibility_motion_test.go::TestUIUXSelectFamilyClearVisibilityOpacityMotion`，七入口（Select/SelectMulti/SelectSearch/Combobox/Autocomplete/Cascader/TreeSelect）参数化：Select/SelectMulti/Cascader/TreeSelect exit 0/96/200=609/600/597、enter 600/612/609（clear settled 609、arrow 终态 597）；SelectSearch exit 615/609/597、enter 606/618/609；Combobox/Autocomplete 无 arrow 终态白 765，exit 618/750/765、enter 756/624/609，96ms opacity 进度 .904 对 `EaseCSS(.64)=.910`。旧探针 Select 清空首帧立即 arrow 597、`FrameRequested=false`，重选首帧 clear 609；新首帧/96ms 均请求帧、200ms 停帧。全 `ant` 与 1556 golden（无静态变化）通过；探针 r108 已删。
- **边界**：本实现是 v2「有值即显」取舍下对 antd 时长/ease 的适配扩展，不是 antd hover/focus 门控、`pointer-events:none` suffix 隐藏或 clear 值清即卸载时序的逐帧复刻。只改 Select 家族主 clear/arrow 的 opacity 显隐与 arrow color 200ms；不改静态色目标、几何、朗读名、点击/过滤/弹层、disabled guard 或输入类 clearControl；Notification 容器高度等旧 backlog 不变；整体 goal active。

### Round 102：SelectMulti 标签内小 × 移除图标对齐 antd remove（TextTertiary→hover Text，无灰底/无过渡）（2026-12-26，goal round 102）

- **状态目标对齐**：antd 6.7.2 `select/style/select-input-multiple.js:88-104` 的 `.ant-select-selection-item-remove`：`colorIcon`（TextTertiary）、hover `colorIconHover`（Palette.Text）、无背景、自身无 transition。本库旧实现子图标恒定 `TextQuaternary` + `Hover(Background(Text.Alpha(.08)))`。`select_multi.go` 的标签小 × 改为 Button `TextColor(TextTertiary)` + `Hover(TextColor(Palette.Text))`，删 hover 灰底，子 Close 图标去掉常量色改为继承；不加 Animate（antd remove 无 transition）。14×14 命中框/圆角/Label/点击/disabled guard 不变。
- **测试**：新增 `ant/uiux_select_multi_tag_remove_test.go::TestUIUXSelectMultiTagRemoveColorTargets`（`tt.Find("移除 北京")` rect `{73,33,14,14}`）：初始 bg f0f0f0/min594→新 min492；hover 旧立即 bg #dfdfdf/min552，新 bg 仍 f0f0f0、min276（Palette.Text）且 350ms 仍 276（hard switch）、父框停帧；移出回落。全 `ant` 通过。Golden 16 张（select-07/22/34/37 ×4 主题）仅标签 × 字形 diff（单 × 16/28px、双标签 32/56px、三档尺寸 96/168px=3×）；白名单验证后删除重生成、二次重跑通过。
- **边界**：只改标签 remove 的初始/hover 色与去灰底；不改 14×14 几何/圆角/Label/点击/disabled guard，不给 remove 加过渡；主 clear 200ms、`opacity` 与旧 backlog 不变；整体 goal active。

### Round 101：Notification 关闭按钮 color/background 200ms 过渡与 hover/active 色目标（2026-12-26，goal round 101）

- **状态/动效对齐**：antd 6.7.2 `notification/style/notification.js:178-200` 的 `.ant-notification-notice-close` 有 `color/background-color 200ms`（默认 ease），hover `colorIconHover + colorBgTextHover`（alias `FillSecondary #f0f0f0`），active `colorBgTextActive`（`Fill #d9d9d9`）。本库 Notification 关闭 ButtonBase 旧为 `Hover(Text, SurfaceHover)`、无 Animate、无 Pressed（`SurfaceHover #f5f5f5`）；新增 `notificationCloseColorMotion` 200ms `EaseCSS`，改 hover 背景为 `internal.FillSecondary`，加 `Pressed(Text, Background(internal.Fill))` 并挂 Colors；几何/label/点击/其它 Notification 行为不变。
- **测试**：新增 `ant/uiux_notification_close_motion_test.go::TestUIUXNotificationCloseColorMotion`（持久通知等入场稳定，关闭按钮 bounds `{830,44,22,22}`）：旧探针 hover 立即 `f5f5f5/min117`、`FrameRequested=false`、Press 仍 f5；新初始 ffffff/min435 → 96ms f1f1f1/min141 → 300ms f0f0f0/min117 停，progress `.933` 对 `EaseCSS(.64)=.910`；Press 经中间色到 d9d9d9、CancelPress 经中间色回 f0f0f0 停。全 `ant`、1556 golden（无静态变化）通过；探针 r106 已删。
- **边界**：只改 Notification 关闭按钮 hover 背景/active 背景与 200ms Colors；不改 22×22/初始 TextTertiary/hover Text/点击、Notification stack/hover 暂停/timer/progress/入场动画与列表容器 600ms+200ms 高度旧 backlog；整体 goal active。

### Round 100：Select 家族箭头恢复 antd 静态 colorTextQuaternary（去除 hover/focus 变深）（2026-12-26，goal round 100）

- **状态目标对齐**：antd 6.7.2 `select/style/select-input.js:159-164` 的 `.ant-select-suffix` 恒 `colorTextQuaternary`，源码没有 hover/focus 变深规则。本库旧探针（箭头区 `uploadMinRGBSum`）：Select `597→hover/focus 462`、SelectSearch `597→hover 462`、Cascader/TreeSelect 初始/hover/focus 全 327（TextTertiary）；SelectMulti 已正确恒 597。`select.go` focus/hover 的箭头 `TextColor` 改回 Quaternary（value/placeholder 不变），`select_search.go` frame 删除 `Hover(TextColor(Tertiary))`，`trigger.go` 启用箭头从 `t.TextMuted` 改 `internal.TextQuaternary(t)`；disabled 分支/SelectMulti/无箭头的 Combobox/Autocomplete 不动。
- **测试**：新增 `ant/uiux_select_arrow_target_test.go::TestUIUXSelectArrowColorNoHoverOrFocusChange`（7 控件表跳过无箭头两项，箭头区 `bx+bw-30,by+6,24,bh-12`）：初始约 597、hover/focus 仍 597±8 且停帧；旧 Select/SelectSearch 462 与 triggerBox 327 会失败。全 `ant` 通过。Golden 28 张（select-06/33/41、extra-02/04/46/47 ×4 主题）仅箭头字形 diff（如 select-06 standard bbox `(441,29)-(451,35)` 26px / compact 20px；三档尺寸 extra-46/47 87/60px）；验证白名单后删除重生成，二次重跑通过。
- **边界**：只改启用态箭头的静态颜色目标；不改箭头几何/间距、disabled/clear/text/popup、300ms 外框与 200ms clear 过渡；SelectMulti 标签小 ×、`opacity` 与旧 backlog 不变；整体 goal active。

### Round 99：Select 家族触发器对齐 300ms 边框/光环、修正 focus 目标并补 SelectMulti 焦点态（2026-12-26，goal round 99）

- **状态/动效对齐**：antd 6.7.2 `.ant-select` 基类 `transition: all 300ms`（`select-input.js:104`）；`select/style/token.js:59-60` 的 `activeBorderColor=colorPrimary`、`hoverBorderColor=colorPrimaryHover`。新增 `selectTriggerMotion` 300ms `EaseCSS`，Select / SelectMulti / SelectSearch / Combobox / Autocomplete / triggerBox（Cascader/TreeSelect）的外框 Colors+Shadow 共用；Select core 与 triggerBox 的 focus 由 primaryHover 改为 primary（hover 仍 primaryHover）；SelectMulti 增加 `focus` signal/OnFocus 与 focused/open 的 `colorPrimary` 描边 + 2px 10% 光环（原 hover/开态硬切且无 focused 边框）。
- **测试**：新增 `ant/uiux_select_trigger_motion_test.go` 的两个函数（7 控件 × hover/focus）：hover 新序列 `217→211→107→67→64,150,255`、304ms 停帧、progress `.719` 对 `EaseCSS(.4267)=.719`（旧为 200ms 或硬切）；focus 新序列 `217→210→77→26→22,119,255`、光环 `238→231`、progress `.718`，旧实现焦点目标/时长错误会失败。同步 5 个 clear motion 测试：200ms clear 本身已终态但同 hover 的父框 300ms 仍请求帧，补 Advance104 后停帧，移出等待 320ms。
- **Golden**：28 张聚焦/展开示例（`select-06/07/33/39/41`、`extra-02/04` ×4 主题）按预期更新；RGB diff 仅在触发器边框/光环（内缩 4px 仅四角 4 点变化，文字/背景/选项不变），验证后删除重生成、二次重跑通过。
- **边界**：仅改 7 个 Select 家族触发器的外框 300ms 与 focus/hover 目标、SelectMulti 焦点态；不改选项 300ms 背景、clear 200ms 颜色、几何/文案/点击/键盘/弹层/API；`inputFrame` 其它输入控件 200ms 不变；SelectMulti 标签小 ×、`opacity` 显隐与旧 backlog 不变；整体 goal active。

### Round 98：Combobox / Autocomplete 清除按钮对齐 Select 线形 × 与 200ms CSS ease（2026-12-26，goal round 98）

- **状态/动效对齐**：antd 6.7.2 `auto-complete/AutoComplete.js:9,101,152-159` 用 Select 渲染（`mode: Select.SECRET_COMBOBOX_MODE_DO_NOT_USE`），清除按钮走 `.ant-select-clear`（`colorTextQuaternary`→hover `colorIcon`、200ms ease、线形 ×），不是输入类实心圆叉+300ms。本库 `comboboxCore`（Combobox/Autocomplete 共用）此前用 `clearControl`。改为 16×16 线形 Close 按钮、`TextQuaternary` / hover `TextTertiary`、复用 §102 的 `selectClearColorMotion` 200ms `EaseCSS` Colors；图标继承父色。保留 `Clear` 朗读名与原清空/OnChange，输入/弹层/布局/API 不变。
- **测试**：新增 `ant/uiux_combobox_clear_motion_test.go::TestUIUXComboboxAutocompleteClearHoverColorCSSEase`（360×160，双子测，rect `{312,28,16,16}`）：旧 `dark=120`、`minSum 573→567→462→423→420`（300ms）；新 `dark=12`、`609→603→498→486` 停帧，progress `.902` 对 `.910`；移出淡回基线。Combobox/Autocomplete/AllowClear/全 `ant` 通过；探针 r103 已删。更新 4 张 `select-32-*` golden（`ComboboxCustomDemo`）：RGB diff 仅标准 bbox 12×12=124px / 紧凑 9×9=69px，确认旧灰圆白叉→新透明底线形 ×；删除验证后重生成并二次通过。
- **边界**：只改 comboboxCore clear 视觉/过渡；保留 `Clear` 朗读名；`opacity` 显隐仍硬切；SelectMulti 标签内小 × / 旧 backlog 不变；整体 goal active。

### Round 97：SelectSearch 清除按钮改为 Select 线形 × 并补 200ms CSS ease（2026-12-26，goal round 97）

- **状态/动效对齐**：antd 6.7.2 SelectSearch 仍是 Select `showSearch`，清除按钮走 `.ant-select-clear`（`select/style/index.js:48-82`：`colorTextQuaternary`→hover `colorIcon`，200ms ease），不是输入类的实心圆叉+300ms。本库 `select_search.go` 此前误用 `clearControl`。改为 16×16 线形 Close 按钮，`TextQuaternary` / hover `TextTertiary`，复用 §102 的 `selectClearColorMotion` 200ms `EaseCSS` Colors；图标继承父色。输入/弹层/箭头/点击/布局/API 不变，朗读名保留 `Clear`。
- **测试**：新增 `ant/uiux_select_search_clear_motion_test.go::TestUIUXSelectSearchClearHoverColorCSSEase`（360×160，rect `{317,28,16,16}`）：旧探针 `dark=120`（实心圆）、`minSum 573→Hover567→96ms462→200ms423`（仍动）→304ms420；新 `dark=12`、`minSum 609→603→498→486` 停帧，progress `.902` 对 `EaseCSS(.64)=.910`；移出淡回基线。SelectSearch/AllowClear/Select 全族、全 `ant`、1556 golden（无变化）通过；探针 r102 已删。
- **边界**：只改 SelectSearch 清除按钮视觉/过渡；保留 `Clear` 朗读名；`opacity` 显隐仍硬切；SelectMulti 标签内小 × / 旧 backlog 不变；整体 goal active。

### Round 96：Cascader / TreeSelect 清除按钮对齐 Select clear hover 目标与 200ms 过渡（2026-12-26，goal round 96）

- **状态/动效对齐**：antd 6.7.2 Cascader 与 TreeSelect 调用 `useSelectStyle`，共享 `.ant-select-clear`（初始 `colorTextQuaternary`、hover/focus-visible→`colorIcon`、200ms ease、无 hover 背景）。本库 `ant/trigger.go::triggerBox` 清除按钮此前子图标恒定 `TextMuted` 且 `Hover(SurfaceHover)` 灰底、无 `ui.Animate`。改为 `TextColor(TextQuaternary)`、`Hover(TextColor(TextTertiary))`、复用 §102 的 `selectClearColorMotion` 200ms `EaseCSS` Colors 过渡；Close 图标继承父色，移除灰底 Hover。几何/显隐/点击/API 不变。
- **测试**：新增 `ant/uiux_trigger_clear_motion_test.go::TestUIUXCascaderTreeSelectClearHoverColorCSSEase`（360×160，双子测，rect `{192,28,16,16}`）：旧探针 `minSum` 基线 360、hover 灰底 345、无帧请求；新 `609 → 603 → 498 → 486` 停帧，progress `.902` 对 `EaseCSS(.64)=.910`，移出淡回基线。全 `ant`、1556 golden（无变化）通过；探针 r101 已删。
- **边界**：只补 triggerBox（Cascader/TreeSelect）clear 的 hover Colors 200ms 并去除灰底；`opacity` 显隐仍硬切；SelectSearch 的输入类 `clearControl` 清除按钮已由 Round 97 §105 对齐 Select 线形 clear；标签内小 × / 旧 backlog 不变；整体 goal active。

### Round 95：SelectMulti 清除按钮 hover 颜色补 200ms CSS ease 过渡（2026-12-26，goal round 95）

- **动效对齐**：antd 6.7.2 的 `.ant-select-clear`（`select/style/index.js:48-82`）对 Select `mode="multiple"` 同样适用：初始 `colorTextQuaternary`、hover/focus-visible→`colorIcon`，`transition: color 200ms ease, opacity 200ms ease`。本库 SelectMulti 主清除按钮此前只有几何样式，子 Close 图标写死 `IconColor(TextQuaternary)`，无 hover 色、无 `ui.Animate`。`select_multi.go` 给父按钮加 `TextColor(TextQuaternary)`、`Hover(TextColor(TextTertiary))` 与复用 §102 的 `selectClearColorMotion`（200ms `EaseCSS`）的 Colors 过渡；Close 图标去掉常量色改为继承。标签内小 ×、显隐、点击清空、几何/API 不变。
- **测试**：新增 `ant/uiux_select_multi_clear_motion_test.go::TestUIUXSelectMultiClearHoverColorCSSEase`（360×140，SelectMulti 北京+AllowClear，rect `{335,8,16,16}`）：`minSum` `609 → Hover 后 603 → Advance96 后 498 → Advance104 后 486` 停帧，progress `.902` 对 `EaseCSS(.64)=.910`（旧实现恒 609、无帧请求）；移出后淡回基线。Select 全族 / 全 `ant`、1556 golden（无变化）通过；探针 r100 已删。
- **边界**：只补 SelectMulti 主清除按钮的 hover Colors 200ms；`opacity` 显隐仍 `ui.Show` 硬切；SelectSearch/Cascader/TreeSelect 的清除按钮未统一，标签内小 × 未改；旧 backlog 不变；整体 goal active。

### Round 94：Select 清除按钮 hover 颜色补 200ms CSS ease 过渡（2026-12-26，goal round 94）

- **动效对齐**：antd 6.7.2 `select/style/index.js:48-82` 的 `.ant-select-clear` 有 `transition: color 200ms ease, opacity 200ms ease`，hover/focus-visible 由 `colorTextQuaternary`→`colorIcon`。本库 Select 清除按钮自设 TextColor + Hover 但无 `ui.Animate`（触发器 Colors 不覆盖），hover 硬切。`select.go` 新增 `selectClearColorMotion`（200ms `EaseCSS`）并挂到清除按钮；只改颜色过渡，显隐/点击/几何/API 不变。
- **测试**：新增 `ant/uiux_select_clear_motion_test.go::TestUIUXSelectClearHoverColorCSSEase`（320×120，Select 值北京+AllowClear，rect `{292,8,16,16}`）：`minSum` `609 → Hover603 → Advance96 mid498 → final486` 停帧，progress `.902` vs `EaseCSS(.64)=.910`（旧 Hover 立即 486 硬切）；移出淡回基线。全 Select/ant、1556 golden（无变化）通过；探针 r99 已删。
- **边界**：只补 Select core clear 的 hover Colors 200ms；`opacity` 显隐仍 `ui.Show` 硬切；SelectMulti/Search/Cascader/TreeSelect 的清除按钮未统一；旧 backlog 不变；整体 goal active。

### Round 93：Radio 选中 hover 的 border 目标改 transparent（2026-12-26，goal round 93）

- **状态样式对齐**：antd 6.7.2 `radio/style/index.js:188-193` 选中项 hover 为 `backgroundColor: colorPrimaryHover` + `borderColor: transparent`；本库选中分支此前 hover/GroupHover 把 border 设为 HoverColor。`ant/checkbox.go` 改 `BorderColor(s.Transparent)`（背景仍 hover），补注释；未选中项/禁用/内点/过渡/Wave/几何不变，无新 API。
- **测试**：新增 `ant/uiux_radio_checked_hover_test.go::TestUIUXRadioCheckedHoverTransparentBorder`（360×140，val=b）：Hover「乙」稳定后填充 `(64,150,255)`、最外缘 `(67,152,255)`（旧与填充同为 64,150,255；差异仅 1px 抗锯齿 R 64→67），断言 edge.R>fill.R。既有 Radio 测试全过。全 Radio/ant、1556 golden（无变化）通过；探针 r97 已删。
- **边界**：只改选中 Radio hover border 目标，视觉差极微（抗锯齿 1px）；其它过渡/旧 backlog 不变；整体 goal active。

### Round 92：Dropdown 菜单项颜色过渡 300ms→200ms CSS ease（2026-12-26，goal round 92）

- **动效曲线/时长对齐**：antd 6.7.2 Dropdown 经 `OverrideProvider` 把 Menu 前缀换为 `ant-dropdown-menu`，生效的是 `dropdown/style/index.js:201-214` 的 `transition: all 200ms`（CSS 默认 ease），不是 Menu 的 300ms。`nav.go` 新增 `dropdownMenuMotion`（200ms `EaseCSS`），`dropdownMenu` 菜单项（Dropdown/BreadcrumbItem.Menu/Transfer 表头）从 `menuColorMotion` 换它；Sidebar 仍 300ms。颜色目标/几何/API 不变。
- **测试**：更新 `TestUIUXDropdownMenuColorMotion`：96ms want `EaseCSS(.48)=.782`，192ms 仍 Animating、208ms 停（普通/危险 hover/危险 pressed）。实测 96ms R `.800`、G `.781`、按下 G `.783`（旧 `.600/.551/.565`，对 .552）；Sidebar 300ms 测试仍过。全 Menu/Dropdown/ant、1556 golden（无变化）通过；日志 `.audit/r96-*`。
- **边界**：只改 Dropdown 共享菜单项的 200ms Colors；Sidebar 300ms 与其它过渡/旧 backlog 不变；整体 goal active。

### Round 91：Pagination 省略号 hover 双层 opacity 200ms 交叉过渡（2026-12-26，goal round 91）

- **动效对齐**：antd 6.7.2 `pagination/style/index.js:264-301` 的 jump-prev/jump-next 省略号按钮是常驻双层——`item-link-icon` 双箭头 opacity 0、`item-ellipsis` ••• opacity 1，均 `transition: all 200ms`（CSS 默认 ease），hover 时 1↔0 交叉淡入淡出。本库 `pagerEllipsis` 原用 `ui.Dynamic` 硬切。`pagination.go` 新增 `paginationJumpMotion`（200ms `EaseCSS`），改为两层 absolute inset0 常驻叠放+Opacity 过渡，AccessHidden 只暴露当前层；几何/点击/label 不变，无新 API。
- **测试**：新增 `ant/uiux_pagination_jump_motion_test.go::TestUIUXPaginationEllipsisHoverCrossfade`（800×120）：accent 蓝墨量 `base310 → MoveTo 仍310（旧硬切3028）→ Frame400 → Advance96 后2874 → 终态3028` 停帧，移出淡回 310；旧 `TestPaginationEllipsisHoverAndJump` 改用 200ms 后 accent 像素代替 `!HasText("•••")`。全 Pagination/ant、1556 golden（无变化）通过；探针 r95 已删。
- **边界**：只改省略号 hover 的交叉过渡；其它 Pagination 过渡/逻辑不变；另核实 Upload 图标 hover 无缺口、ant-mobile Calendar 上游也无月份过渡、本地无 Menu/TableFilter API；旧 backlog 不变；整体 goal active。

### Round 90：Carousel 切页 500ms CSS ease + autoplay 点进度 CSS ease-out（2026-12-26，goal round 90）

- **动效曲线/时长对齐**：antd 6.7.2 Carousel 所用 `@ant-design/react-slick@2.0.0` default-props 为 `speed:500`、`cssEase:"ease"`，getTrackAnimateCSS 生成 `transform 500ms ease`。本库 `carousel.go` slide 原用 `250ms ui.EaseOut`；新增 `carouselSlideMotion`（500ms `EaseCSS`）并替换。autoplay `dotProgress` 的 `ui.EaseOut` 改 `internal.EaseOutCSS`（antd dot :253 `animationTimingFunction:'ease-out'`）；方向/几何/API/其它 Carousel 过渡不变。
- **测试**：新增 `ant/uiux_carousel_motion_test.go::TestUIUXCarouselSlide500msCSSEase`（600×300）：t128 progress `.422` vs `EaseCSS(.256)=.4217`（旧 .884），t192 `.659` vs `.6591`，累计约 512ms 才停帧（旧 ~320），终态 X=264。`TestUIUXCarouselDotProgressCSSEaseOut`：t128/548ms 宽度 16.234/17.600（旧 cubic 16.406/18.521）。全 Carousel/ant、1556 golden（无变化）通过；探针 r94 已删。
- **边界**：只对齐 500ms 曲线与 dot 进度 ease-out；仍为当前页滑入近似（非整条 slick track 双页同移）、dot 宽度 16→24 近似；未新增 speed/cssEase API；旧 backlog 不变；整体 goal active。

### Round 89：Badge processing 脉冲圆环 keyframes 改 CSS ease-in-out（2026-12-26，goal round 89）

- **动效曲线对齐**：antd 6.7.2 `badge/style/index.js:188-191` 的 `.ant-badge-status-processing::after` 为 1.2s 无限循环、`animationTimingFunction: 'ease-in-out'`（CSS 关键字）；`antStatusProcessing` 从 scale(.8)/opacity .5 到 scale(2.4)/opacity 0。本库 `display.go::BadgeStatus` 的 scale/fade 两个 Keyframes 原用 MyGo 三次方 `ui.EaseInOut`；改用 `internal.EaseInOutCSS`，时长/端点/几何不变，无新 API。
- **测试与 golden**：新增 `ant/uiux_badge_ring_motion_test.go::TestUIUXBadgeProcessingRingCSSEaseInOut`：t0/288/384ms 的 `changed/sumDef` 为 `32/10090→44/10826→60/12336`（旧 cubic `32/10264→52/11568`）。含该 processing Badge 的 `display-03` 4 张 golden（亮/暗×标准/紧凑）重新生成并通过，light-standard 旧/新只差 12 个像素（x16–21,y50–54 圆环区域）；全 Badge/ant、1556 golden 通过；探针 r93 已删。
- **边界**：只改 processing 脉冲圆环的 keyframe 曲线；其它 Badge 状态/几何、其它动画与旧 backlog 不变；Carousel `ui.EaseOut` 等 MyGo 通用缓动未审计；整体 goal active。

### Round 88：Anchor 墨条 top 300ms 过渡改 CSS ease-in-out（2026-12-26，goal round 88）

- **动效曲线对齐**：antd 6.7.2 `anchor/style/index.js:59-64` 的 `.ant-anchor-ink` 为 `transition: top 300ms ease-in-out`（CSS ease-in-out 关键字，cubic-bezier(.42,0,.58,1)）；本库 `feedback_more.go::Anchor` 的 `inkY` 原用 MyGo 三次方 `ui.EaseInOut`。改用 `internal.EaseInOutCSS`，只改墨条 top 位置曲线；几何/标题色/点击语义不变，无新 API。
- **测试**：新增 `ant/uiux_anchor_ink_motion_test.go::TestUIUXAnchorInkCSSEaseInOut`（500×240，padding16）：点「设置」96ms 墨条 top `20→43→80`，progress .383 vs `EaseInOutCSS(128/300)=.375`（旧 .317 / 三次方 .311），300ms 停帧。全 Anchor/ant、1556 golden（无变化）通过；探针 r92 已删。
- **边界**：只改垂直 Anchor 墨条 top 曲线；标题色/条目几何/点击/aria 与旧 backlog 不变。本轮已核对 Sidebar 箭头、SidebarSection、Segmented thumb、Upload/Progress 的显式 easeInOut 曲线有 antd 依据，未改；整体 goal active。

### Round 87：Image 缩略图 hover 遮罩 300ms opacity 过渡改 CSS ease（2026-12-26，goal round 87）

- **动效曲线对齐**：antd 6.7.2 `image/style/index.js:18-33` 的 `.ant-image-cover` 为 `transition: opacity 300ms`（未写 timing-function → CSS 默认 ease）；本库 `imageThumb` cover 原用 `internal.MotionSlow()`（EaseAntdInOut）。`ant/media.go` 新增 `imageHoverCoverMotion = ui.Animation{300ms, internal.EaseCSS}` 并替换该 Opacity 动画；遮罩/图标/尺寸/点击语义不变，无新 API。
- **测试**：新增 `ant/uiux_image_cover_motion_test.go::TestUIUXImageCoverHoverCSSEase`（240×160，白 bitmap）：中心 `(16,32)` R `255→230→220`，progress .714 vs `EaseCSS(128/300)=.719`（旧 .343），300ms 停帧。全 Image/ant、1556 golden（无变化）通过；探针 r91 已删。
- **边界**：只改缩略图 cover opacity 曲线；preview 层/背板 blur/img transform、颜色/alpha/图标/布局与旧 backlog 不变；整体 goal active。

### Round 86：Tabs 线型页签 hover/激活 300ms 颜色过渡改 CSS ease（2026-12-26，goal round 86）

- **动效曲线对齐**：antd 6.7.2 `tabs/style/index.js:544-546` 的线型 `.ant-tabs-tab-btn` 声明 `transition: all 300ms`（未写 timing-function → CSS 默认 ease）；卡片 tabs line799 为显式 easeInOut。`ant/tabs.go` 新增 `tabsLineColorMotion = ui.Animation{300ms, internal.EaseCSS}`，替换 tabsLineTab 的 MotionSlow Colors；卡片两处 MotionSlow/竖向/墨条/几何/语义不变，无新 API。
- **测试**：新增 `ant/uiux_tabs_line_motion_test.go::TestUIUXTabsLineItemHoverCSSEase`（560×120，val=0）：未选「明细」最暗像素 `(92,40)`，Hover 96ms B `31→192→255`，progress .719 vs `EaseCSS(.4267)=.719`（旧 .330）。全 Tabs/ant、1556 golden（无变化）通过；探针 r90 已删。
- **边界**：只改线型 tab Colors 曲线；card easeInOut、vertical、墨条/其它 transition 与旧 backlog 不变；整体 goal active。

### Round 85：Table 排序表头 caret 300ms 颜色过渡改 CSS ease（2026-12-26，goal round 85）

- **动效曲线对齐**：antd 6.7.2 `table/style/sorter.js:67-88` 的 `.ant-table-column-sorter` 为 `transition: color 300ms`（未写 timing-function → CSS 默认 ease）；idle→hover→active colorPrimary。`ant/table.go` 新增 `tableSorterColorMotion = ui.Animation{300ms, internal.EaseCSS}`，替换两枚 CaretUp/CaretDown 的 `internal.MotionSlow()`（300ms antd easeInOut）；颜色目标/几何/排序/aria/背景 200ms 过渡不变，无新 API。
- **测试**：新增 `ant/uiux_table_sorter_motion_test.go::TestUIUXTableSorterColorCSSEase`（760×260）：header hover→96ms darkestGray `176→122→103`，progress .740 vs `EaseCSS(128/300)=.719`（旧 .384），300ms 停帧。全 Table/ant、1556 golden（无变化）通过；探针 r89 已删。
- **边界**：只改 sorter caret 颜色曲线；sorter 几何/排序语义/表头背景与其它 transition 不变；旧 backlog 不变；整体 goal active。

### Round 84：Slider rail/track/handle/dot 过渡改 CSS ease（2026-12-26，goal round 84）

- **动效曲线对齐**：antd 6.7.2 `slider/style/index.js:49-57,85-133,162-170` 的 rail/track background-color、handle 的 inset/size/box-shadow/outline 均 200ms，dot border-color 300ms，均未写 timing-function → CSS 默认 ease。`ant/slider.go` 新增 `sliderStateMotion`(200ms EaseCSS) 与 `sliderDotStateMotion`(300ms EaseCSS)，替换 7 处 AnimateTo（单值 Slider 3 + RangeSlider 4）；目标/几何/语义不变，无新 API。
- **测试**：新增 `ant/uiux_slider_state_motion_test.go` 三测：hover track `(201,30)` R progress .900（旧 .825）；handle halo `(213,34)` .886（旧 .818）；dot `(378,30)` `.739` vs `EaseCSS(128/300)=.719`（旧 .348）；300ms 停帧。全 Slider/RangeSlider、ant、1556 golden（无变化）通过；探针 r88 已删。
- **边界**：只改曲线，RangeSlider 仅既有测试覆盖（未加像素曲线断言）；旧 backlog 不变；整体 goal active。

### Round 83：Segmented 分段 hover/pressed 200ms 过渡改 CSS ease（2026-12-26，goal round 83）

- **动效曲线对齐**：antd 6.7.2 `segmented/style/index.js:76-107` 的 item color 与 `::after` opacity/background-color 都是 200ms、未写 timing-function → CSS 默认 ease；只有 thumb transform/width 为显式 300ms EaseInOut。`ant/segmented.go` 新增 `segmentedItemColorMotion = ui.Animation{200ms, internal.EaseCSS}`，替换 item 的 `ui.Animate{internal.MotionMid(), Colors:true}`；时长/状态色/几何/选中逻辑/Wave 不变，thumb EaseAntdInOut 未动，无新 API。
- **测试**：新增 `ant/uiux_segmented_item_motion_test.go::TestUIUXSegmentedItemPressedCSSEase`（420×180，val=1，一/二/三）：hover 停稳后 Press→96ms 背景 R `240→219→217`，progress .913 vs `EaseCSS(.64)=.910`（旧 .826），300ms 停帧/终态 #d9d9d9。全 Segmented/ant、1556 golden（无变化）通过；探针 r87 已删。
- **边界**：只改 item Colors 曲线；thumb 300ms EaseInOut、container all200ms 与其余旧 backlog 不变；整体 goal active。

### Round 82：Radio 外环 hover 200ms 过渡改 CSS ease（2026-12-26，goal round 82）

- **动效曲线对齐**：antd 6.7.2 `radio/style/index.js:143-158` 的 `.ant-radio` 外环为 `transition: all 200ms`（未写 timing-function → CSS 默认 ease），内点另走 300ms EaseInOutCirc。`ant/checkbox.go` 新增 `radioRingColorMotion = ui.Animation{200ms, internal.EaseCSS}`，把 Radio 外环的 `ui.Animate` 从 `internal.MotionMid()`（200ms antd easeInOut）换为它；同一 Colors+Shadow 200ms、hover 目标/圆环几何/焦点/点击/波形不变，无新 API。
- **测试**：新增 `ant/uiux_radio_ring_motion_test.go::TestUIUXRadioRingHoverCSSEase`（360×140，val="b"，RadioGroup 甲/乙/丙）：未选「甲」hover 96ms 后环顶 `(31,25)` R `218→43→26`，progress .911 vs EaseCSS(.64)=.910（旧 .821）。全 Radio/Checkbox、ant、1556 golden（无变化）通过；探针 r86 已删。
- **边界**：只改 Radio 外环曲线；antd 选中 hover border transparent 的静态目标仍留边界；旧 backlog 不变；整体 goal active。

### Round 81：CardHoverable 200ms 阴影/边框过渡改 CSS ease（2026-12-26，goal round 81）

- **动效曲线对齐**：antd 6.7.2 `card/style/index.js:253-259` 的 `.ant-card-hoverable` 为 `transition: box-shadow 200ms, border-color 200ms`（未写 timing-function → CSS 默认 ease）。`ant/display.go` 新增 `cardHoverMotion = ui.Animation{200ms, internal.EaseCSS}`，把 CardHoverable 上 `internal.MotionMid()`（200ms antd easeInOut）换为它；仍是同一 Shadow+Colors 200ms，不改 hover 目标/阴影/布局/任意 API。
- **测试**：新增 `ant/uiux_card_hover_motion_test.go::TestUIUXCardHoverBorderCSSEase`（300×200）：初始扫描底边框 `#f0f0f0` 横线中点，Hover 96ms 后 `240→254→255`，progress .933 vs `EaseCSS(.64)=.910`（旧值 .80）；300ms 停帧、终态白、结束不再请求帧。全 Card/ant 通过；1556 golden 无变化；探针 r85 已删。
- **边界**：只改 CardHoverable 曲线；CardGrid/actions 等其它 Card transition 与全部旧 backlog 不变；整体 goal active。

### Round 80：Tour 关闭按钮绝对定位 + header 宽度 calc(100%−closeBtnSize)（2026-12-26，goal round 80）

- **布局对齐**：antd 6.7.2 `tour/style/index.js:65-79,96-102` 的 `.ant-tour-close` 为 `position:absolute; top/right=padding`，header 宽 `calc(100%-closeBtnSize)`。本库 Round79 后仍把 close 放 header Row（Title Grow + Close + Gap8），标题宽 448（panel 内宽478−close22−gap8），antd 应为456。`ant/feedback_more.go::Tour` 改为 header `MinHeight/PaddingEnd=closeSize`（22.000977，无 Gap），close 成为 panel 直接子级并加 `Position(Absolute), Top(t.Space(5)), Right(t.Space(5))`；MyGo padding-box 语义使上/右仍距21（边框1+padding20）。保留 RoleButton/焦点/键盘/点击/Wave 与 Round79 颜色/过渡；无新 API。
- **测试**：新增 `ant/uiux_tour_close_motion_test.go::TestUIUXTourCloseAbsolutePositionAndHeaderWidth`（short「欢迎」/ long 31字）：标题宽 448→455.999（=panel.W−42−button.W）；close 距 panel 上/右均21；长标题高42.234换行后 close Y 仍等于标题 Y，不随 header 高度移动；panel H 保持156.00201/176.23538。全 Tour/ant 通过；1556 golden 无变化；探针 r84 已删。
- **边界**：只补 absolute 与 header width；未重写 Tour inner/header/body/footer padding 结构，未改定位/目标镂空及其它旧 backlog；整体 goal active。

### Round 79：Tour 关闭按钮对齐 antd（22×22 / colorIcon / #f0f0f0 hover / 200ms CSS ease）（2026-12-26，goal round 79）

- **静态与动效对齐**：antd 6.7.2 `tour/style/index.js:65-87,197-199` 的 `.ant-tour-close` 是 `closeBtnSize=fontSize×lineHeight≈22`、初始 `colorIcon`、hover `colorIconHover+colorBgTextHover`（#f0f0f0）、active `colorBgTextActive`（#d9d9d9）、`color/background-color 200ms`（默认 CSS ease）。本库此前复用 ButtonText/Small：24×24、初始正文深色、hover FillTertiary（#f5f5f5）、200ms easeInOut。`ant/feedback_more.go` 新增 `tourCloseColorMotion`（200ms EaseCSS）并在 Tour 关闭 Button 后置 `Style` 覆盖宽高（`t.FontSize*bodyLineHeight`）、TextTertiary、hover FillSecondary+Text、pressed Fill、Colors transition；保留 RoleButton/焦点/键盘/Wave/点击关闭，无新 API。
- **测试**：新增 `ant/uiux_tour_close_motion_test.go::TestUIUXTourCloseColorAndGeometry`：bounds 22.000977×22.001007；初始 minSum 435/bg #ffffff → hover 96ms 背景 R 255→241→240、minSum 435→141→117，progress .933 vs EaseCSS(.64)=.910（±.04），300ms 停帧；Press #ebebeb→…→#d9d9d9 停，CancelPress #e2e2e2→…→#f0f0f0 停。全 Tour/ant 通过；1556 golden 仅 4 张 feedback-12（Tour「引导文案」）因尺寸/初色预期变化并已重建；探针 r83 已删。
- **边界**：只对齐关闭按钮自身；仍在 header Row 流式布局（非 antd 绝对定位 top/right + header calc），页面/卡片高度收 2px；不改其它按钮/Tour 定位/目标镂空或旧 backlog（Upload picture.js hover、Menu 几何、Notification 容器高度、MyGo ghost、逐控件精致感等）；整体 goal active。

### Round 78：Tag 颜色过渡 200ms 改 CSS ease（含 Steps dot 几何边界更正）（2026-12-26，goal round 78）

- **动效曲线对齐**：antd 6.7.2 `tag/style/index.js:32,42-50` 的 `.ant-tag` 与 `.ant-tag-close-icon` 均为 `transition: all 200ms`（默认 CSS ease）。本库两处用 `internal.MotionMid()`（200ms antd motionEaseInOut），旧探针 96ms progress=.814（理论 .8205）。`ant/display.go` 新增 `tagColorMotion`（200ms EaseCSS）并替换两处 Animations；颜色/尺寸/GroupHover/Wave 等语义不变，无新 API。
- **测试/截图**：新增 `uiux_tag_close_motion_test.go::TestUIUXTagCloseHoverColorCSSEase`：360×120，关闭按钮 bounds `{71,26.5,16,16}`、最暗像素 (76,32)：R 156→78(mid)/70(final)，progress .907 vs `EaseCSS(.64)=.910`（旧 easeInOut .814）；300ms 停帧。全 Tag/Display1、全 ant、1556 golden（无变化）通过；docs/20 §86。
- **边界更正**：antd Steps dot active 只改未注册的 `--icon-size`，icon transition 列表不含 width/height；status.js 不改 transform/inset。dot 直径/几何瞬时在 antd 也如此，不是未迁项；§84.4/§85.4 已更正。

### Round 77：Steps titleBelow/dot 横向 overlay rail 300ms 过渡（Effect 重绘）（2026-12-26，goal round 77）

- **动效对齐**：antd 6.7.2 `steps/style/index.js:82-85` 的 `item-rail` 300ms transition（CSS ease）。本库 titleBelow/dot 横向 rail 用 `overlay.Draw` 画，颜色只取构建期 current，`cur.Set(1)` 时 `#bfbfbf` 一帧跳 `#1677ff`。`ant/steps.go` 让 Draw 读 `stepMotions[i].rail.Get()`，并加 `ui.Effect` 订阅 rail 的 AnimatedColor 后 `overlay.Repaint()`；dot 共用同一路径。几何/布局不变，无新 API。
- **测试/截图**：在 `uiux_steps_current_motion_test.go` 新增 `TestUIUXStepsTitleBelowRailColorTransition`：720×240，StepsTitleVertical，Process图标 `{120,24,32,32}`、rail 采样 `(247,40)`：`#bfbfbf→#b9bcc1→#88a8d4→#5290e8→#3283f5→#217bfb→#1878fe→#1677ff` 停帧，回程经中间色回 `#bfbfbf`。全 Steps/ant、1556 golden（无变化）通过；docs/20 §85。

### Round 76：Steps current 切换颜色 300ms 过渡（持久 stepMotion）（2026-12-26，goal round 76）

- **动效对齐**：antd 6.7.2 `steps/style/index.js:82-85` title/content/rail 与 `steps/style/icon.js:31-35` 图标 bg/border/color 均 300ms transition（CSS ease）。本库 current 变化会 `ui.Dynamic` 重建整段 Steps，状态色硬切。`ant/steps.go` 新增持久 `stepMotion`（每项 hovered 信号 + bg/border/fg/numFg/title/content/rail/dot AnimatedColor，hover 也并入 target），`stepsIconPalette` 提取共用配色；`stepsIcon`/`stepsTitle`/`stepsSection`/`stepsRail` 改读持久颜色，`stepsClickable` 用 `OnHover` 写持久 hovered 信号。无新公开 API，静态色/布局不变。
- **测试/截图**：新增 `uiux_steps_current_motion_test.go::TestUIUXStepsCurrentColorTransitions`（720×240，三步；current0→1→0）：title/content minSum 420→408→312→210→147→114→96→93；icon bg `#f5f5f5→…→#e6f4ff`；rail `#bfbfbf→…→#1677ff`；回程精确回初态。另有 `TestUIUXStepsOutlinedCurrentColorTransition`（icon minSum 573→396）。既有 hover 像素序列不变；全 Steps、全 ant、1556 golden（无变化）通过；docs/20 §84。

### Round 75：Table 展开箭头 300ms ease-out 旋转（持久 Animated angle）（2026-12-26，goal round 75）

- **动效对齐**：antd 6.7.2 `table/style/expand.js:62-87` 展开图标 `&::before, &::after` 为 `transition: transform 300ms ease-out`（CSS ease-out）。本库展开列此前在 `ui.Dynamic` 内按 expanded 切换 `Icon(Down)`/`Icon(Right)`，重建导致无法补间。`internal/motion.go` 新增 `EaseOutCSS`；`ant/table.go` 新增 `tableExpandArrowMotion`（300ms EaseOutCSS），在 Dynamic 外为每个分支行预建持久 `expandAngles[i] := ui.AnimateTo(expanded?90:0)`；箭头统一 Right + `style.Rotate(angle.Get())`（展开90°/折叠0°），label/toggle 语义不变。无新公开 API。
- **测试/截图**：新增 `uiux_table_expand_arrow_motion_test.go::TestUIUXTableExpandArrowRotation`：600×320，1父2子，RoleButton「展开行」bounds `{17,77.71631,32,32}`，扫内区 ink bbox：初始 `5×8` → 展开首帧 `6×8→6×7→7×7→8×7→8×6` 停（宽>高）；点「收起行」反向 `8×7→7×7→6×7→7×7→6×8` 回高>宽；子行出现/隐藏与 label 不变。全 Table 测试、全 ant、1556 golden（无变化）通过；docs/20 §83。

### Round 74：NumberInput 步进按钮 active 背景 200ms linear（handleActiveBg）（2026-12-26，goal round 74）

- **动效/状态色对齐**：antd 6.7.2 `input-number/style/index.js:146-166` 的 step action 为 `all 200ms linear`，`:active` 背景 `handleActiveBg`，`token.js:12` 定义其等于 `colorFillAlter`。本库步进按钮已有 200ms Linear Colors，但缺 `Pressed` 背景（按下后仍 hover 的 `#f5f5f5`）。`ant/input.go` battrs 补 `s.Pressed(s.Background(internal.FillAlter(t)))`；保留既有发现性简化（常显、hover SurfaceHover 背景+Text）与高度/步进语义，无新 API。
- **测试/截图**：新增 `uiux_numberinput_pressed_motion_test.go::TestUIUXNumberInputStepPressedBackgroundTransition`：360×180，step 按钮 bounds `{92,25,21,15}`，采点 `(b.X+4,b.Y+b.H/2)`。初始 `#ffffff`、hover 停稳 `#f5f5f5`；Press 首帧 `#f6f6f6→#f7f7f7→#f8f8f8→#f9f9f9→#fafafa` 停帧；CancelPress `#f9f9f9→#f8f8f8→#f6f6f6→#f5f5f5` 回 hover；value 保持 12。全 NumberInput、全 ant、1556 golden（无变化）通过；docs/20 §82。

### Round 73：Anchor 激活标题文字色 300ms 过渡（持久 AnimatedColor）（2026-12-26，goal round 73）

- **动效对齐**：antd 6.7.2 `anchor/style/index.js:29-42` 的 `.ant-anchor-link-title` 声明 `transition: all 300ms`（motionDurationSlow，缺省 CSS ease），normal colorText、active colorPrimary。本库 Anchor 条目在 `ui.Dynamic` 中随 active 重建，此前静态设置 fg 硬切；`ant/feedback_more.go` 新增 `anchorTitleMotion`（300ms EaseCSS），在条目循环持久作用域创建 `titleColor := ui.AnimateColorTo(active?Accent:Text)`，新建 Text 读取 `titleColor.Get()`。active 语义、墨水条、几何/点击不变，无新 API。
- **测试/截图**：新增 `uiux_anchor_title_motion_test.go::TestUIUXAnchorTitleColorTransitions`：500×240，Column padding16，三锚点。概览 rect `{32,21.76123,28,18.47754}`、设置 `{32,81.76123,28,18.47754}`；初始激活 396 / 未激活 93；点击设置后首帧 364/126 → 262/227 → 178/311 → 130/359 → 106/384 → 95/394 → 93/396 停帧，切回概览反向也有中间色并回 396/93。既有 Anchor 测试、全 ant、1556 golden（无变化）通过；docs/20 §81。

### Round 72：Drawer 关闭按钮图标 / 背景 200ms 过渡（hover + active）（2026-12-26，goal round 72）

- **动效/静态色对齐**：antd 6.7.2 `drawer/style/index.js:145-183` 的 `.ant-drawer-close` 声明 `transition: all 200ms`（motionDurationMid，缺省 CSS ease）；默认 colorIcon、hover colorIconHover / colorBgTextHover、active colorBgTextActive。本库 Drawer 关闭按钮此前图标固定 TextTertiary（hover 不变色）、背景硬切、无 active。`ant/drawer.go` 改为按钮 TextColor（TextTertiary）+ Hover TextColor（Palette.Text）/ Background（FillSecondary）+ Pressed Background（Fill(t)）并挂 200ms EaseCSS `Colors:true`；Close Icon 去掉固定 IconColor 继承按钮色。项目 36×36 触控尺寸/位置/Label/点击关闭不变，无新 API。
- **测试/截图**：新增 `uiux_drawer_close_motion_test.go::TestUIUXDrawerCloseHoverColorTransitions`：720×400、open=false→true 等入场停稳，RoleButton「关闭」bounds `{660,9.5,36,36}`；背景采样 `(b.X+3,cy)`、图标色 `uploadMinRGBSum`。初始 423 / `#ffffff`；hover 首帧 354/`#fcfcfc` → 192/`#f5f5f5` → 123/`#f1f1f1` → 96/`#f0f0f0` → 93/`#f0f0f0` 停帧；Pressed bg `#ebebeb→#e0e0e0→#dbdbdb→#d9d9d9` 停帧；CancelPress 后 `#e2e2e2→#ebebeb→#efefef→#f0f0f0`；移出 312/`#fafafa` → 390/`#fefefe` → 420/`#ffffff` → 423/`#ffffff` 回初始。全 Drawer 测试、全 ant、1556 golden（无变化）通过；docs/20 §80。

### Round 71：Modal 关闭按钮图标 / 背景 200ms 过渡（hover + active）（2026-12-26，goal round 71）

- **动效/静态色对齐**：antd 6.7.2 `modal/style/index.js:129-166` 的 `.ant-modal-close` 对 color 与 background-color 各声明 200ms（motionDurationMid，缺省 CSS ease）；默认 colorIcon、hover colorIconHover / colorBgTextHover、active colorBgTextActive。本库 Modal 关闭按钮此前图标固定 TextTertiary（hover 不变色）、背景硬切、无 active。`ant/feedback.go` 改为按钮 TextColor（TextTertiary）+ Hover TextColor（Palette.Text）/ Background（FillSecondary）+ Pressed Background（Fill(t)）并挂 200ms EaseCSS `Colors:true`；Close Icon 去掉固定 IconColor 继承按钮色。尺寸/位置/Label/点击关闭不变，无新 API。
- **测试/截图**：新增 `uiux_modal_close_motion_test.go::TestUIUXModalCloseHoverColorTransitions`：640×420、等入场停稳，RoleButton「关闭」bounds `{536,112,32,32}`；背景采样 `(b.X+3,cy)`、图标色 `uploadMinRGBSum`。初始 423 / `#ffffff`；hover 首帧 354/`#fcfcfc` → 192/`#f5f5f5` → 123/`#f1f1f1` → 96/`#f0f0f0` → 93/`#f0f0f0` 停帧；Pressed bg `#ebebeb→#e0e0e0→#dbdbdb→#d9d9d9` 停帧；CancelPress 后 `#e2e2e2→#ebebeb→#efefef→#f0f0f0`；移出 312/`#fafafa` → 390/`#fefefe` → 420/`#ffffff` → 423/`#ffffff` 回初始。全 Modal/Feedback 测试、全 ant、1556 golden（无变化）通过；docs/20 §79。

### Round 70：Typography 复制按钮 hover 颜色 300ms 过渡（2026-12-26，goal round 70）

- **动效对齐**：antd 6.7.2 `typography/style/index.js:51-76` 的复制/展开/编辑操作按钮共用 `style/index.js:145-165` 的 `operationUnit`，声明 `transition: all 300ms`（motionDurationSlow，缺省 CSS ease），hover `colorLink→colorLinkHover`。本库 `ant/typography.go` 的复制按钮此前 Hover/Pressed 颜色硬切；新增 `typographyActionMotion`（300ms EaseCSS），给 Copy / Check 的 ButtonBase 挂 `Colors:true`。三态色值、复制内容、3 秒成功计时、按钮尺寸/标签不变，无新 API。
- **测试/截图**：新增 `uiux_typography_action_motion_test.go::TestUIUXTypographyCopyHoverColorTransition`：480×120，RoleButton「复制」bounds `{168.66211,23.0005,16,16}`，用 `uploadMinRGBSum`：初始 `402`（colorLink）；hover 首帧 `417→464→502→524→535→540`（colorLinkHover）停帧；移出 `525→479→440→418→407→402` 回初始并停帧。全 Typography/Copy 测试、全 ant、1556 golden（无变化）通过；docs/20 §78。

### Round 69：Upload 列表操作图标 error 态颜色 300ms 过渡（2026-12-26，goal round 69）

- **动效/静态色对齐**：antd 6.7.2 `upload/style/list.js:49-51` 操作区 icon `transition: all 300ms`（缺省 CSS ease），`:85-89` error 态转 `colorError`。`ant/upload.go` 在 ForStore 行作用域创建持久 `actionColor := ui.AnimateColorTo(Error→Danger / 否则 TextMuted, 300ms EaseCSS)`；移除 Close Icon 改用 `s.TextColor(func(){ return actionColor.Get() })`，重建的 ui.Dynamic 子 Icon 仍承接同一补间。尺寸/Label/点击/disabled 语义不变，无新 API。
- **测试/截图**：新增 `uiux_upload_action_motion_test.go::TestUIUXUploadActionIconStatusColorTransition`：移除按钮 bounds `{552,159.12,20,20}`，初始 minSum 345；Error 350→387→428→453→464→471→472 停帧，Done 432→389→369→351→346→345 回初始。`extra-29`（缺口控件/上传状态）4 张 golden 更新为 error 移除图标 Danger（差异 21–40px 灰色→红），全 1556 通过；全 ant 通过；docs/20 §77。

### Round 68：Image preview 控制按钮 / 工具条 300ms 过渡（2026-12-26，goal round 68）

- **动效对齐**：antd 6.7.2 `image/style/index.js:191-224` 的 preview `singleBtn` `transition: all 300ms`（缺省 CSS ease）——关闭/上一个/下一个按钮 hover 背景 `colorBgMask@.1→.2`；`:306-323` 工具条 action hover 图标 opacity `.65→.85`。`ant/media.go` 新增 `imagePreviewMotion`；关闭按钮加 `Colors`，切换按钮加 `Colors+Opacity`（覆盖 atEnd opacity），底部工具图标与 1:1 Reset Text 加 `Opacity`。不改布局/切换/缩放/键盘/读屏，无新 API。
- **测试**：新增 `uiux_image_preview_motion_test.go::TestUIUXImagePreviewControlTransitions` 三段：关闭/下一个按钮背景 `#858585→#838383→#818181→#808080→#7f7f7f` 停帧、移出回 `#858585`；放大工具 `#c7c7c7→#c9c9c9→…→#dcdcdc` 停帧、移出回 `#c7c7c7`。全 ant、1556 golden（无变化）通过；docs/20 §76。

### Round 67：Upload 列表文件名状态色 300ms 过渡（2026-12-26，goal round 67）

- **动效对齐**：antd 6.7.2 `upload/style/list.js:37` 文件名 `transition: all 300ms`（缺省 CSS ease），error 态 `colorError`。本库文件名在 `ui.Dynamic` 中随 Status 重建，无法在子 Text 上保留过渡；改为在持久 ForStore 行上挂响应式 `s.TextColor(func())`（Error→Danger / disabled→TextDisabled / 否则 Text），删掉子 Text 的硬切 nameColor；新 Text 继承行上既有 300ms `Colors` 的补间文字色。无新 API、布局/Progress/删除语义不变。
- **测试**：新增 `uiux_upload_filename_motion_test.go::TestUIUXUploadFilenameStatusColorTransition`：文件名 rect `{52,159.88,492,18.48}`，初始 minSum 93；Done→Error 首帧 105→197→298→359→391→406→411 停帧；Error→Done 400→307→208→146→112→99→93 回初始。全 Upload 测试、全 ant、1556 golden（无变化）通过；docs/20 §75。

### Round 66：Breadcrumb 链接文字色 200ms 过渡（2026-12-26，goal round 66）

- **动效对齐**：antd 6.7.2 `breadcrumb/style/index.js:25-36` 的链接 `transition: color 200ms`（缺省 CSS ease）只过渡文字色，hover 背景 `colorBgTextHover` 是即时的。`ant/nav.go::Breadcrumbs` 把基础文字色移到 link 内的 content Row（`GroupHover(TextColor)` + 200ms `EaseCSS Colors`），link `.Group()` 且只保留 `Hover(Background)`；文字与图标颜色平滑，背景即时，布局/分隔符/菜单 hover/点击/读屏不变，无新 API。
- **测试**：新增 `uiux_breadcrumb_motion_test.go::TestUIUXBreadcrumbLinkColorTransition`：文字 rect `{24,24,28,18.48}`、link bounds `{20,24,36,18.48}`，纯背景点 (22,26) 首帧即 `#f0f0f0` 且不参与动画；文字 minSum `420→333→186→117→90→87` 停帧，移出 `159→315→390→417→420` 回初始；全 ant、1556 golden（无变化）通过；docs/20 §74。

### Round 65：Table 可排序表头背景 200ms 过渡（2026-12-26，goal round 65）

- **动效对齐**：antd 6.7.2 `table/style/index.js:91/142` 的表头格 `background-color 200ms ease`。给 `ant/table.go` 的 `col.Sortable` 表头 cellStyle（已有 `When(sorted→FillSecondary)` / `Hover(FillContent)`）追加 `ui.Animate{Animation: tableColorMotion(200ms EaseCSS), Colors:true}`；普通表头无状态色变化不额外挂动画，子级排序箭头 300ms sorter 颜色过渡保持不变。无新 API。
- **测试**：`uiux_table_hover_motion_test.go` 追加 `TestUIUXTableHeaderHoverColorTransition`：RoleColumnHeader「部门」bounds `{25,25,236.67,52.4}`，采样 (29,29) 初始 `#fafafa`；hover 首帧 `#f8f8f8→#f3f3f3→#f1f1f1→#f0f0f0` 停帧，移出 `#f2f2f2→#f7f7f7→#f9f9f9→#fafafa` 回初始；全 ant、1556 golden（无变化）通过；docs/20 §73。

### Round 64：PasswordInput 眼睛图标 hover 300ms 颜色过渡（2026-12-26，goal round 64）

- **动效对齐**：antd 6.7.2 `input/style/index.js:411-418` 的密码眼睛图标 `all 300ms`（缺省 CSS ease），hover `colorIcon → colorIconHover`（=colorText，本库 `Palette.Text`）。`ant/input.go::PasswordInput` 新增 eye hover 信号，Icon 的 TextColor 优先级改为 hover→Text / shown→Accent / 默认 TextTertiary，并追加 `ui.Animate{Animation: 300ms EaseCSS, Colors:true}`。保留「Eye+斜线+显示态主色」二态强化，不改点击/读屏名/几何，无新 API。
- **测试**：新增 `TestUIUXPasswordEyeHoverColorTransition`：眼睛按钮 bounds `{432,28,16,16}`，最深像素 RGB 和 `459→429→330→249→204→177→168` 停帧，移出 `195→294→375→420→447→456→459` 回初始；全 ant、1556 golden（无变化）通过；docs/20 §72。

### Round 63：AllowClear 清除图标 300ms 颜色过渡（2026-12-26，goal round 63）

- **动效对齐**：antd 6.7.2 `input/style/index.js:307-337 genAllowClearStyle` 的清除图标声明 `transition: color 300ms`（缺省 CSS ease），`colorTextQuaternary → hover colorIcon → active colorText`。本库共享 `ant/input.go::clearIcon()` 圆底 Box 的 Background 模拟 currentColor 圆叉，此前硬切；追加 `ui.Animate{Animation: 300ms EaseCSS, Colors:true}` 后 hover/pressed/移出平滑，覆盖共享的 TextInput / TextArea / NumberInput / Combobox / SelectSearch 等调用。布局/点击/清空语义不变，无新 API。
- **测试**：`uiux_input_focus_motion_test.go` 新增 `TestUIUXAllowClearIconHoverColorTransition`：清除按钮 bounds `{188,32,16,16}`，最深像素 RGB 和 `573→558→504→462→438→426→420` 停帧，移出 `435→489→531→555→567→573` 回初始；全 ant 与 1556 golden（无变化）通过；docs/20 §71。

### Round 62：Alert 关闭图标 hover 200ms 颜色过渡（2026-12-26，goal round 62）

- **动效对齐**：antd 6.7.2 `alert/style/index.js:170-175` 的关闭图标声明 `transition: color 200ms`（CSS 默认 ease），hover 从 `colorIcon` 转 `colorIconHover`。`ant/feedback.go::Alert` 的关闭 ButtonBase Style 追加 `ui.Animate{Animation: 200ms EaseCSS, Colors:true}`，子 Close Icon 继承色平滑；不改点击/退场 300ms alertMotion/布局，无新 API。
- **测试**：新增 `TestUIUXAlertCloseIconHoverColorTransition`：关闭按钮 bounds `{427,34.24,16,16}`，最深像素 RGB 和 `434→377→243→180→158→155` 停帧，移出 `212→343→409→431→434` 回初始；Alert 既有退场测试通过；1556 golden 无变化。`go test ./ant` 通过；docs/20 §70。

### Round 61：Select 选项 selected+active 底色对齐 controlItemBgActiveHover（2026-12-26，goal round 61）

- **静态色对齐**：关闭 §67.4。`ant/select.go` 新增 `selectOptionBackground`：Select/SelectGrouped/SelectOf 与 SelectMulti 的选项用 `s.Dynamic` 读取每项 `item.Focused()`，按 selected+active → `BgHoverColor(t,t.Accent)`（亮 `#bae0ff`/暗 `#15417e`）、selected → `#e6f4ff`、active → `#f5f5f5` 画底；SelectSearch 与 Combobox/Autocomplete 在已选分支把 `ComboboxBase` 的逐项 `s.Checked`（active 高亮）覆盖为 `BgHoverColor`。保留既有 300ms Colors，布局/键盘/选中语义不变，无新 API。
- **测试/截图**：新增 `TestUIUXSelectOptionSelectedActiveColor` 五段，实测打开即 selected+active、active 移开/移回与 300ms 中间色；20 张 Select golden（5 示例×4 主题）更新为 `controlItemBgActiveHover` 终态，全 1556 张通过。`go test ./ant` 通过；docs/20 §69。

### Round 60：FloatButton / BackTop hover 200ms 颜色过渡（2026-12-26，goal round 60）

- **动效对齐**：antd FloatButton 继承 Button 的 `color/background-color/border-color/box-shadow 200ms easeInOut` transition。`ant/feedback_more.go::FloatButton` attrs 追加与 Button 相同的 `ui.Animate{Animation: internal.MotionMid(), Colors:true, Shadow:true}`，修复漏挂；BackTop 包装自动继承。实底 primary 按钮 hover 背景 `#1677ff→…→#4096ff`，移出平滑回 `#1677ff`。尺寸/布局/交互/语义不变，无新 API。
- **测试**：新增 `ant/uiux_floatbutton_motion_test.go::TestUIUXFloatButtonHoverColorTransition` 两段（FloatButton、BackTop，均验证中间帧/终态/移出回程）。`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §68。

### Round 59：Select 家族下拉选项 300ms 背景过渡（2026-12-26，goal round 59）

- **动效对齐**：`ant/select.go` 新增 `selectOptionColorMotion`（300ms `EaseCSS`，对齐 antd `select/style/dropdown.js:87` 的 option `background-color 300ms ease`），给 Select、SelectMulti、SelectSearch、Combobox/Autocomplete 四处 option 行追加 `ui.Transition{Colors:true}`：hover active 底淡入 `#f5f5f5`、programmatic selected 切换旧选中淡出、新选中淡入 `#e6f4ff` 停帧。布局/选中/键盘语义不变，无新 API。
- **测试/截图**：新增 `ant/uiux_select_option_motion_test.go::TestUIUXSelectOptionColorTransitions` 六段（四族 hover + 单/多选选中切换，含中间值断言）。三个 Autocomplete 示例的截图步骤 `wait:200` 落在新 transition 中间帧，`samples/golden_test.go:142-144` 延长到 400ms 后重渲染与旧基线字节一致；全 1556 golden 通过。`go test ./ant` 通过；docs/20 §67。

### Round 58：Upload picture-card「移除」提示 hover opacity 300ms 淡入（2026-12-26，goal round 58）

- **动效对齐**：`ant/upload.go` 已选 picture-card 的 fixed-slot「移除」Text Style 追加 `ui.Animate{Animation: uploadHoverColorMotion, Opacity:true}`（300ms EaseCSS），对齐 antd `upload/style/picture.js:157-170` actions hover opacity 0→1 的 `transition: all 300ms`；不再硬切，行高/占位/文本不变，无新 API。列表行移除按钮 opacity 在 antd 无 transition，故意不加。
- **测试**：`TestUIUXUploadHoverColorTransitions` 新增第五段 `picture_file_remove_text_fade`：最深像素 RGB 和 765（透明白底）→727→608→511→455→425→413→411（全显 Danger #ff4d4f）停帧；移出经中间值回 765。`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §66。

### Round 57：Upload 已选 picture-card 文件格 hover 描边 300ms（2026-12-26，goal round 57）

- **动效对齐**：关闭 §63.4 边界。`ant/upload.go` 的已选 picture-card cell 保留 1px 透明边框占位与原 300ms EaseInOutCirc Enter/Exit Transition；描边改由绝对覆盖层 Box（Insets -1、`PassThrough`）独立挂 300ms EaseCSS `Colors`，状态描边（错误红实线/上传中虚线/灰实线）与 hover 主色 #1677ff 都随 300ms 补间。静态像素/布局不变，无新 API。
- **测试**：`TestUIUXUploadHoverColorTransitions` 新增第四段 `picture_file_border`（初始 `#d9d9d9→#c4cfdd→…→#1677ff` 停帧，移出回 `#d9d9d9`）；`TestUIUXMotionUploadPictureKeepsRow` 更新为等待合法描边色过渡后确认未重播 Enter。`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §65。

### Round 56：ColorPicker trigger hover / 展开 200ms 颜色与阴影过渡（2026-12-26，goal round 56）

- **动效对齐**：`ant/media.go` 的 ColorPicker trigger 追加 `ui.Animate{Animation: 200ms EaseCSS, Colors:true, Shadow:true}`，对齐 antd `color-picker/style/index.js:203-213` 的 trigger `transition: all 200ms`：hover 描边 `#d9d9d9→…→#4096ff`（colorPrimaryHover）；展开时 2px 10% 光环从白淡入 `#e7f1ff`；展开态指针移出 hover 后描边 `#4096ff→…→#1677ff`（colorPrimary）。trigger 尺寸/圆角/点击/面板不变，无新 API。
- **测试**：新增 `ant/uiux_colorpicker_motion_test.go::TestUIUXColorPickerTriggerColorTransitions`，实测 hover 边框中间色、展开 shadow 中间帧、展开态移出 hover 的边框中间色，`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §64。

### Round 55：Upload 悬停 300ms 颜色过渡与 Dragger hover 色更正（2026-12-26，goal round 55）

- **动效对齐**：`ant/upload.go` 新增 `uploadHoverColorMotion`（300ms `EaseCSS`）：Dragger 上传区与 picture-card「+ 上传」格挂 `ui.Transition{Colors:true}`，hover 描边 `#d9d9d9→…→#4096ff`/`#1677ff` 平滑；Upload 列表行把 `Colors:true` 合入既有 300ms EaseCSS Enter/Exit Transition，hover 行底 `#ffffff→#f5f5f5` 平滑。对齐 antd upload/style/dragger.js:18、picture.js:103、list.js:27。
- **静态色更正**：Dragger hover 描边由 `s.Palette.Accent`（主色 #1677ff）改为 antd `colorPrimaryHover`（`HoverColor(t,t.Accent)` #4096ff）；picture-card 上传格保持主色 #1677ff 不变。无布局/点击语义变化，无新 API。
- **测试**：新增 `ant/uiux_upload_hover_motion_test.go::TestUIUXUploadHoverColorTransitions` 三段，实测边框/行底逐帧中间色与精确终态，并验证移出回原色、停帧。`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §63。

### Round 54：TimeInput 时间格 200ms 背景过渡与 hover 静态色更正（2026-12-26，goal round 54）

- **动效对齐**：`ant/picker.go` 新增 `pickerCellColorMotion`（200ms `EaseCSS`），给 TimeInput HH/MM 选项 Box（`s.Dynamic` 选中/悬停背景）挂 `ui.Transition{Colors:true}`：按 ↓ 切换小时时旧选中淡出、新选中淡入，未选格 hover 平滑进入/离开。对齐 antd `date-picker/style/panel.js:478-497` 的 `background-color 200ms`。panel slide/滚动/选中语义不变，无新 API。
- **静态色更正**：核对 antd alias，`controlItemBgHover = colorFillTertiary #f5f5f5`（TimeInput 时间格 hover 与 Tree 节点行 hover），`colorBgTextHover = colorFillSecondary #f0f0f0`（Tree switcher hover）。TimeInput hover 由 `FillSecondary` 改 `SurfaceHover`；Tree 行/switcher 两个 hover 色（Round 51 写反）对调修正，两个 Tree 动画测试增加精确终态断言；§59 加更正注记。
- **测试**：新增 `ant/uiux_time_cell_motion_test.go::TestUIUXTimeInputCellColorTransitions`：按 ↓ 后 14 淡出 `e6f4ff→e8f5ff→f4faff→fbfdff→feffff→ffffff`，15 淡入 `ffffff→fdfeff→f1f9ff→eaf6ff→e7f4ff→e6f4ff`（滚动后重新取点）；未选 16 hover `ffffff→fdfdfd→f8f8f8→f6f6f6→f5f5f5`，移出回白。更正后的 Tree 行 `ffffff→f8f8f8→f6f6f6→f5f5f5`、switcher `ffffff→f4f4f4→f1f1f1→f0f0f0`。`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §62。

### Round 53：Tree switcher 箭头 300ms 旋转过渡（2026-12-26，goal round 53）

- **动效对齐**：`ant/tree.go` 对齐 antd `tree/style/index.js:18-24,252-254`（switcher-icon svg `transform 300ms`，折叠 rotate -90°）。删除 `ui.Dynamic` 在 `Right`/`Down` 图标间硬换，改为常驻同一枚 `Right` 图标：折叠 `s.Rotate(0)`、展开 `s.Rotate(90)`，新增 `treeSwitcherArrowMotion`（300ms `EaseCSS`）+ `Pose` 过渡；同一元素连续旋转可逆，switcher 命中区/行高/展开选择语义不变，无新导出 API。展开态静态字形变为 Right 旋转 90°，仅箭头抗锯齿像素与旧 Down 有差。
- **测试/基线**：新增 `ant/uiux_tree_arrow_motion_test.go::TestUIUXTreeSwitcherArrowRotation`（折叠/展开双向 100ms 中间帧、300ms 停帧、展开后逐像素回初始）。`TestControlScreenshots` 初次报 4 个 Tree 示例×4 主题共 16 张 golden 不一致，diff 32–105 px/张且仅在箭头槽；目检后更新 `extra-01/25/26/45` 的新基线，复跑全 1556 张通过。docs/20 §61。

### Round 52：Transfer 列表项状态色 300ms 过渡与已选 hover 底色修正（2026-12-26，goal round 52）

- **动效/视觉对齐**：`ant/transfer.go` 新增 `transferItemColorMotion`（300ms `EaseCSS`，对齐 antd `transfer/style/index.js:175` list-content-item `transition: all 300ms`），列表行挂 `ui.Transition{Colors:true}`：未选 hover 白→`#f5f5f5` SurfaceHover、勾选白→`#e6f4ff` SelectionBg、取消回白均平滑过渡。同时修正已选行 hover 底色：按 antd `:202-204` 由保持 `SelectionBg` 改为 `controlItemBgActiveHover`（`BgHoverColor(t,t.Accent)`，亮色 `#bae0ff`），与 Table 选中 hover 同源。布局/复选框/搜索/移动语义不变，无新导出 API。
- **测试**：新增 `ant/uiux_transfer_motion_test.go::TestUIUXTransferListItemColorTransitions`，量得 hover `ffffff→fefefe→fbfbfb→f8f8f8→f6f6f6→f5f5f5`、勾选 `fcfeff→f4faff→edf7ff→e9f5ff→e7f4ff→e6f4ff`、取消回白、已选 hover `e6f4ff→e1f2ff→d2ebff→c6e6ff→bfe2ff→bce1ff→bae0ff` 并移出回 `e6f4ff`，各段停帧。`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §60。

### Round 51：Tree 节点悬停/选中与 switcher 悬停颜色过渡（2026-12-26，goal round 51）

- **动效对齐**：`ant/tree.go` 对齐 antd `tree/style/index.js`：新增 `treeNodeColorMotion`（200ms `EaseCSS`）并给节点整行行悬停底色与标题选中胶囊背景挂 `ui.Transition{Colors:true}`，新增 `treeSwitcherColorMotion`（300ms `EaseCSS`）并给 switcher 的 `SurfaceHover` 悬停底挂同过渡。点击/程序切换 `TreeSelected` 时旧/新胶囊同步淡出淡入；布局、缩进、展开/选中语义不变，无新导出 API。箭头旋转与树根背景等其它 `transition: all` 属性未迁。
- **测试**：新增 `ant/uiux_tree_motion_test.go` 两组：行 hover `ffffff→fcfcfc→f5f5f5→f1f1f1→f0f0f0`（FillSecondary）并停帧；选中胶囊 `e6f4ff→e8f5ff→f4faff→fbfdff→feffff→ffffff` / `ffffff→eff0f1→eaf2f8→e8f4fd→e7f4ff→e6f4ff`；switcher 悬停经中间色到 `f5f5f5`（SurfaceHover），移出精确回白。`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §59。

### Round 50：Table 数据行悬停底色 200ms 过渡（2026-12-26，goal round 50）

- **动效对齐**：`ant/table.go` 新增包级 `tableColorMotion`（200ms `EaseCSS`）并给普通数据行与限高 `ui.List` 虚拟化行挂 `ui.Transition{Colors:true}`；行 hover 白底 `#ffffff`→FillAlter `#fafafa` 再移出平滑回白，选中行底色变化也随行过渡。布局/分隔线/选择/排序逻辑不变；无新导出 API。
- **测试**：新增 `ant/uiux_table_hover_motion_test.go::TestUIUXTableRowHoverColorTransition`（采样 `ffffff→fefefe→fcfcfc→fafafa` 与回程 `fbfbfb→fdfdfd→ffffff`，帧请求后停稳）；既有 `TestTableRowHoverMatchesHeaderFill` 改为等 200ms 后比终态。`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §58。

### Round 49：Steps 可点击悬停反馈 300ms 颜色过渡（2026-12-26，goal round 49）

- **动效对齐**：`ant/steps.go` 新增包级 `stepColorMotion`（300ms `EaseCSS`，对齐 antd `transition: all 300ms` 缺省 ease）；可点击非当前步骤 hover 时，图标背景/描边、编号文字、title/content 颜色由 `GroupHover` 硬切改为 `Transition.Colors` 300ms 插值并平滑恢复。Wave、布局、disabled/active 语义不变；仅 hover 路径，`current` 变化仍整段重建即时切换。无新导出 API。
- **测试**：新增 `ant/uiux_steps_motion_test.go::TestUIUXStepsHoverColorTransition`，采样标题 `8c8c8c→898d90→7c8ea4→6292cc→4495f8→4096ff`、图标底 `f5f5f5→e9f1f7→d4e9fb→bde1fe→bae0ff`，移出 16ms 中间态并最终回初始色停帧；`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §57。

### Round 48：Form 校验说明 Enter/Exit 100ms 动效（2026-12-26，goal round 48）

- **动效对齐**：`ant/form.go::FormItem` 的动态错误/帮助文案按 antd `form/style/explain.js` 的 100ms `EaseAntdInOut` 接入 `Transition{Opacity, Pose}` + Enter/Exit `Collapse+Opacity+translateY(-5px)`：错误出现撑开高度并落位、修正后收起，help 与错误互相让位/回位。`RoleAlert` live region、touched 门控、Description 关联与 Invalid 描边不变，无新导出 API；静态错误/帮助固定文案仍即时显示。
- **测试**：新增 `ant/uiux_form_explain_motion_test.go` 两组（无 help 的高度 90.48→91.19→106.76→110.32 与退出回 90.48；help 交换时 y 92.93→84.42→82.48，help 回位 82.48）并验证中间态、停帧。`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §56。

### Round 47：Cascader 同列 active 高亮路径也走 200ms 过渡（2026-12-26，goal round 47）

- **动效对齐**：消除上轮 active 边界。`ant/cascader.go` 的列由 `ui.Dynamic` 整列重建改为 `ui.For` 按「层级 + 父级下标前缀」keyed 保留（`cascadeColumn` / `cascadeColumns` / `renderCascadeColumn`）：同列 ↑/↓ 移动 active 只更新 `style.Dynamic` 的底色与 dynamic `FontWeight`，旧项选中底淡出、新项淡入各有 200ms `EaseCSS` 插值；列右 1px 分隔线也随有无下一列动态切换。下钻/换分支仍按前缀更换列；悬停、点击、disabled、键盘语义与布局不变。无新导出 API。
- **测试**：`ant/uiux_cascader_motion_test.go` 新增 `TestUIUXCascaderActivePathColorTransition`：Tab+↓ 打开高亮浙江→再↓到广东，断言旧项蓝底进入中间态并回白、新项白底进入中间态并到蓝底、逐帧请求、200ms 停稳；原 hover 测试提取 `cascaderOptionPoint` 复用。探针 `e6f4ff→ebf6ff→f7fcff→ffffff` / `ffffff→fafdff→eef7ff→e6f4ff`；`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §55（并更正 §54 边界）。

### Round 46：Cascader 选项悬停背景 200ms 过渡（2026-12-26，goal round 46）

- **动效对齐**：`ant/cascader.go::renderCascaderColumns` 候选项按 antd `cascader/style/columns.js:56-68` 的 `transition: all 200ms` 加 `ui.Transition{Animation: 200ms EaseCSS, Colors: true}`；悬停背景从硬切改为逐帧插值、200ms 后停稳，移出平滑回白。仅背景色动画，布局/圆角/文字/禁用逻辑不变，无新导出 API。active 路径切换仍随 `ui.Dynamic` 整列重建即时切换（未对齐边界）。
- **测试**：新增 `ant/uiux_cascader_motion_test.go::TestUIUXCascaderOptionHoverColorTransition`，像素断言初始白、悬停首帧/32ms 中间态、`#f5f5f5` 稳定、移出中间态与回白及停帧；`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §54。

### Round 45：Mentions 候选行背景色 300ms ease 过渡（2026-12-26，goal round 45）

- **动效对齐**：`ant/feedback_more.go::Mentions` 的候选行按 antd `mentions/style/index.js:54-68` 的 `transition: background-color 300ms ease` 加入 `ui.Animate(&ui.Transition{Animation: 300ms EaseCSS, Colors: true})`；键盘 ↑/↓ 高亮切换与鼠标悬停不再硬切，逐帧插值 300ms 后停稳。高亮语义仍即时更新，无新导出 API，初始候选外观与 golden 不变。
- **测试**：新增 `ant/uiux_mentions_motion_test.go::TestUIUXMentionsOptionColorTransition`，像素断言起/终/按键后/48ms 中间色不同且 `FrameRequested` 后停稳；探针记录选中蓝 `#e6f4ff → e9f5ff → f4faff → fefeff → ffffff`、hover `ffffff → fefefe → f4f4f4 → f0f0f0`。`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §53。

### Round 44：Alert 关闭退场同步收束上下内边距（2026-12-26，goal round 44）

- **动效对齐**：`ant/feedback.go::Alert` 的关闭不再只由 `style.Exit(Collapse, Opacity)` 裁盒/淡出。改为 `closing` 信号驱动的原地退场：300ms `EaseInOutCirc` 同时动画 MyGo Collapse 高度、透明度和 `ui.Animated` 的上下内边距（默认 8→0px、with-description 20→0px），退场结束才从 `ui.Show` 分支移除；`AccessHidden(closing)` 当帧脱离无障碍树，重复点击不重复回调；ReduceMotion 立即移除不请求帧。不新增导出 API，不改左右内边距；初始渲染与旧 golden 完全一致（无 golden 变化）。
- **测试/示例**：新增 `ant/uiux_alert_exit_motion_test.go`（默认/with-description 的退场中间帧、无障碍即时隐藏、单次 OnClose、ReduceMotion 静态），`TestAlertVariantsAndClose` 改为 300ms 后消失；`AlertDescDemo` 与 `AlertNoIconCloseDemo` 把 `hidden.Set(true)` 延后到 300ms，避免父级同步卸载截断示例退场；新增 `samples/feedback/alert_close_motion_test.go` 验证两示例退场到占位文案的完整过程。docs/20 §52。

### Round 43：Progress Circle 状态图标按 antd fontSize/fontSizeSM 比例（2026-12-26，goal round 43）

- **细节对齐**：`progressCircleIconSize` 由与中心文字同字号改为 antd `circleIconFontSize = fontSize/fontSizeSM em` 的倍率（`t.FontSize/internal.MinFont(12)`）：默认24中心字号→图标请求28 DIP（实测像素盒22×18，原20×16），Small15→17.5 DIP（14×12，原11×10），紧凑/自定义直径同比例。文字、线形徽标、布局不变；无新导出 API。
- **测试/基线**：`TestUIUXProgressSizeStatusIcons` Circle 子测改为固定像素外接框22×18 / 14×12；重拍目检 `feedback-05` 亮暗标准紧凑4张 golden（成功勾/失败叉不压圆、不裁切），总数1556；docs/20 §51，更新 §39.1/§47.4 旧图标边界。

### Round 42：BorderBeam 旋转流光描边（2026-12-26，goal round 42）

- **动效/精致感**：`ant/feedback_more.go::BorderBeam` 从静态 conic 渐变改为每3秒一圈的线性顺时针旋转（`ui.Loop` 相位 → `style.Dynamic` 的 `ConicGradient.Angle`），保留原三条主题色 stops、描边/圆角/布局；`ReduceMotion` 退回原静态渐变且不请求帧。无新导出 API、无 API 变化。
- **测试/示例/基线**：`TestBorderBeamRenders` 改为验证 750ms 像素变化、继续请求帧与 ReduceMotion 静态；在两个 BorderBeam 示例的 typography/golden/animated 无限动画白名单登记；示例 Description 与独立页正文写明旋转；重拍目检 `display-15`、`display-58` 亮暗标准紧凑8张 golden（正文换行无裁切），总数仍1556。docs/20 §50。

### Round 41：Sidebar SubMenu 标题箭头纵向翻转动效（2026-12-26，goal round 41）

- **动效对齐**：`ant/sidebar.go::SidebarSection` 的 inline SubMenu 箭头由瞬换 Up/Down 改为 300ms `MotionSlow` 纵向翻转（`ui.Animated` + `s.ScaleY`，视觉等价 antd 两笔画 ∨→横线→∧ 的 motion）。切换时先镜像当前 ScaleY 再回1，保留既有 Up/Down 终态像素；ReduceMotion 直接到终态。不新增导出 API，无 golden 变化。
- **测试**：`ant/uiux_menu_submenu_motion_test.go` 增 `TestUIUXSidebarSubmenuArrowFlipMotion`（96ms 中段不同于起终态、300ms 后停稳、收起终态逐像素还原）；更新展开/收起主测试等箭头额外100ms结束。离屏预览目检后已删临时测试；全量测试与门禁通过。docs/20 §49。

### Round 40：Sidebar inline SubMenu 展开/收起高度与透明度动效（2026-12-26，goal round 40）

- **动效对齐**：`ant/sidebar.go::SidebarSection` 的可折叠/受控子项区不再 `Hidden` 硬切；按 antd `motion-collapse` 以 200ms `motionEaseInOut` 同时过渡 Height 与 Opacity。高度用显式 `ui.Animated` + 动态 `s.Px`，Opacity 走 MyGo Transition；子项区持久挂载保留嵌套展开状态。收起完成后或 ReduceMotion 才 Hidden（延迟退出时取消/清理 timer）；首次受控展开首帧 Auto 直接全高，不做假入场；已停稳父级下嵌套展开即时跟随。无新导出 API，无 golden 变化。
- **测试/证据**：新增 `ant/uiux_menu_submenu_motion_test.go` 四组：底部条目展开44→124与收起124→44的多个中间帧/S形缓动/终态文本消失、嵌套分区展开状态保留、ReduceMotion 无中间几何即时隐藏、快速重开取消 hideTimer。`go test ./ant`、samples 截图回归通过；离屏预览目检中间帧。docs/20 §48。

### Round 39：Progress 数值/数组 size 与圆环几何校正（2026-12-26，goal round 39）

- **尺寸/视觉对齐**：新增 `ProgressSizeDIP(dip)` 与 `ProgressSizePairDIP(width,height)`。数值 size 对 Line 同时给总宽/轨道高、对 Steps 给每段宽高、对 Circle 给直径；Pair 对 Line 给总宽/轨道高、对 Steps 给每段宽/段高（width≤0 沿用默认/填充、height≤0 回退 ProgressHeight），Circle 按上游用法 warning 忽略。尺寸选项与 `ProgressSize` 共用槽、后调用者覆盖；显式数值高度优先于 ProgressHeight。同步校正 Circle 几何：线宽按 antd/rc-progress 的 `max(3,D×.06)` DIP（默认120=7.2、Small60=3.6，修正旧固定6 DIP），中心字号取整 `D×.15+6` 并随紧凑直径缩放，直径≤20 隐藏中心文字/图标（无上游 Tooltip）。`api/ant.txt` 重生。
- **测试/示例**：`ant/uiux_progress_size_dip_test.go` 三组覆盖 Line/Steps 宽高、覆盖顺序、Circle 默认/数值等价、D44/D200 线宽3/12、D20 隐藏文字与紧凑90等价。ProgressDemo 增加 96 圆环、220×12 线形与 12×6 Steps 的示例行，Description 更新；重拍并目检 feedback-04/05/28 的亮暗×标准紧凑共12张 golden（04 高度576→704，总数仍1556）。docs/20 §47，并纠正 §39.1 的旧线宽结论。

### Round 38：ant-mobile loadingContent 自定义加载内容（2026-12-26，goal round 38）

- **交互/内容对齐**：新增 `PickerLoadingContent`、`DatePickerLoadingContent`、`CascadeLoadingContent`（分别返回 Picker/DatePicker/Cascade Option），在 loading 容器中调用一次 `func() ui.Element` 内容闭包并取代默认 SpinLoading；nil 保持默认 32×32 SpinLoading，容器尺寸/240 高居中布局、头部确定禁用/取消与滚轮隐藏语义不变；loading=false 时不调用闭包。滚轮型 CascadePicker/CascadePickerViewWith 使用自定义内容；Cascader/CascaderViewWith 上游无 loadingContent，忽略闭包并保持 Skeleton。`api/ant-mobile.txt` 重生。
- **测试/示例**：`ant-mobile/uiux_picker_family_loading_test.go` 增四组（PickerView/Picker、DatePicker/DatePickerView、CascadePicker/CascadePickerViewWith 与 CascaderView 忽略、不 loading 时不调用）；PickerViewDemo/DatePickerViewDemo 的自定义内容示例与 Description 更新；无 golden 变化。docs/20 §46。

### Round 37：ant-mobile DatePicker / Cascade 系列 loading 状态（2026-12-26，goal round 37）

- **交互对齐**：新增 `DatePickerLoading(bool)` 与 `CascadeLoading(bool)`（各自 Option 类型，默认 false）。DatePicker/DatePickerView、CascadePicker/CascadePickerViewWith 继承 Picker/PickerView 的 loading：弹层确定 40% 透明度+禁用+点击不写回或关闭，取消仍可用，SpinLoading 居中替换滚轮；CascadePickerViewWith 早返回不改 selected。Cascader/CascaderViewWith 的 CascadeLoading 用 Tabs 保留 + 4 行动画 Skeleton（80/80/90/60%×18，padding16/12），Cascader 的确定不改上游的可点语义。Picker/PickerView 抽共用 loading view/body。`api/ant-mobile.txt` 重生。
- **测试/示例**：新增 `ant-mobile/uiux_picker_family_loading_test.go` 八组（DatePicker 标题/禁用确定/取消、false 回归、DatePickerView、CascadePicker 确认/取消及 bottom Popup 中心、CascadePickerView、false 回归、CascaderView Skeleton 像素扫光、Cascader loading 头部确定仍可点）；四个 demos 增加载示例并同步描述；无 golden 变化。仍未暴露 `loadingContent`，详见 docs/20 §45。

### Round 36：Progress Circle 的 conic 渐变 strokeColor（2026-12-26，goal round 36）

- **视觉对齐**：`ProgressStrokeGradient(ui.LinearGradient)` 现也作用于连续 Circle：Stops/From-To 按整圈 conic 从圆顶 0° 顺时针取色（Angle 对圆环无效、Oklab 跟随输入），并以 arc 包围盒换算整圈圆心比例，修复残缺弧的 MyGo 渐变中心偏移；渐变弧切换 antd 的 butt 线帽。ProgressValue 300ms 弧长扩展仍按整圈相位露色。Steps 忽略、ProgressSuccess 双弧与带 alpha 的 linear 底层未纳入，仍属边界。无新增导出 API。
- **测试/示例**：扩展 `ant/uiux_progress_gradient_test.go` 三组 Circle 用例（50% 弧红/绿/蓝采样、butt 左界 x=84、25→70 动态整圈相位、Success 边界）；ProgressDemo 末行改线形+圆环共用紫→青渐变并加说明，`feedback-04-*` 四张 golden 更新 480×576（1556 不变）；docs/20 §44。

### Round 35：Progress 连续线形渐变 strokeColor（2026-12-26，goal round 35）

- **视觉对齐**：新增 `ProgressStrokeGradient(ui.LinearGradient)`（`ProgressOption`）。连续 Line 的填充以 `ui.GradientFill` 画线性渐变（Angle 90 即 antd 默认 to right），Stops 优先于 From/To、缺省回退主题 Accent、复制 Stops；与单色/数组色共用槽并后调用者覆盖。渐变以填充块自身宽度铺色且随 ProgressValue 300ms 宽度重算；inner 取首个渐变色判 indicator-bright；Steps 按 antd strokeColorNotGradient 忽略渐变。默认外观不变，`api/ant.txt` 重生。
- **测试/示例**：新增 `ant/uiux_progress_gradient_test.go` 六组（40% 端点/插值像素、Stops 复制、25→75 动态相对宽度、覆盖/Steps 忽略/Circle 边界/缺省回退、浅绿 inner 深字）；ProgressDemo 末尾加紫→青 68% 渐变，`feedback-04-*` 四张 golden 更新为 480×472（1556 不变）。Circle 渐变与数值 size 仍未做，详见 docs/20 §43。

### Round 34：ant-mobile Popup closeOnSwipe 手势关闭（2026-12-26，goal round 34）

- **交互对齐**：新增 `PopupCloseOnSwipe(bool)`（`PopupOption`，默认 false）。按 antd-mobile 5.43.0 popup.js / @use-gesture 默认 swipe 阈值，bottom 向下、top 向上在 <250ms 内纵移 >50 DIP 且均速 >0.5 DIP/ms 的快速轻扫会调用 PopupOnClose 并关闭 open；反向、横向、过短/过慢/取消、左右与 CenterPopup 不关闭。不跟手拖动，点内容按钮仍正常。`api/ant-mobile.txt` 重生。
- **测试/示例**：新增 `ant-mobile/uiux_popup_swipe_test.go` 四组（10 方向用例、严格 50/250/0.5 阈值与 PointerCancel、鼠标拖动、内容按钮点击回归）。PopupDemo 底部弹层启用轻扫并加提示，Description 同步；无 golden 更新。仍保留滚动嵌套优先级与近似速度等边界，详见 docs/20 §42。

### Round 33：ant-mobile Picker / PickerView loading 状态（2026-12-26，goal round 33）

- **交互对齐**：新增 `PickerLoading(bool)`（`PickerOption`）。PickerView loading 用宽100%×240、主题背景居中的 32×32 `SpinLoading` 替换滚轮、选项与遮罩；Picker 保留取消/标题/确定，确定 40% 不透明度 + 禁用 + 点击早退（不写回、不触发 onSelect/onClose），取消仍可用；false 保持原滚轮与确定行为。不暴露 antd-mobile 的 `loadingContent` 自定义节点，`api/ant-mobile.txt` 重生。
- **测试/示例**：新增 `ant-mobile/uiux_picker_loading_test.go` 三组（PickerView 居中32×32、选项消失/selected不变；Picker 确定禁用与取消成功；false 原路径回归）；`PickerViewDemo` 加加载态示例并同步 Description。移动 golden 自有8张 shots 未变（该示例不入镜），桌面 golden 总数1556不变。仍保留 Popup closeOnSwipe 等旧 backlog，详见 docs/20 §41。

### Round 32：Progress Steps 的逐段 strokeColor 数组（2026-12-26，goal round 32）

- **颜色对齐**：新增 `ProgressStrokeColors([]style.Color)`，覆盖 antd `strokeColor: string[]` 的 Steps 用法：第 i 个点亮段用 colors[i]，短数组/零值项回退默认状态色，未点亮段仍用 rail；空数组恢复状态色。Line/Circle 按 antd strokeColorNotArray 只取首项；与 ProgressStrokeColor 共用槽、后调用者覆盖；复制切片；动态 300ms 颜色过渡继续沿用。未改默认外观。
- **测试/示例**：新增 `ant/uiux_progress_colors_array_test.go`（三组：Steps 五色顺序/回退/覆盖顺序/切片复制，Line+Circle 首色与单色逐像素一致）；ProgressDemo 加五色 Steps 行，`feedback-04-*`四张 golden 更新（高度440，基线1556不变），`api/ant.txt` 重生。渐变对象与数值/数组 size 仍未做；详见 docs/20 §40。

### Round 31：Progress 预设尺寸（2026-12-26，goal round 31）

- **尺寸对齐**：新增 `ProgressSize(SizeKind)` 的 antd `small` 预设。Line 高6px/百分比字号12；Steps 段宽2×高8（gap仍2）；Circle 直径60、中心字号15；线形成功/失败徽标14→12；Circle中心状态图标默认24→Small15（保留既有默认像素）。Middle/零值、Large/未知回退默认；显式 `ProgressHeight` 仍优先级更高。无默认档视觉变化，`api/ant.txt` 重生。
- **测试/示例**：新增 `ant/uiux_progress_size_test.go`（像素测6/8高、14/2段宽、120/60直径、字号比例、状态图标与默认逐像素一致）；ProgressDemo 末尾展示 Small 圆/线/Steps，`feedback-04-*` 四张 golden 更新（1556不变）。完整 size 的数值/数组形式与渐变/数组 strokeColor 仍未做；详见 docs/20 §39。

### Round 30：Notification 16px 悬停桥与 stack 列表级暂停（2026-12-26，goal round 30）

- **交互对齐**：按 antd 6.7.2 `notification.js:62-68` 给通知卡加透明 `::after` 等价悬停桥（卡片上方 `t.Space(4)`：标准16px、紧凑12px，随 clip/transform 裁切），指针滑过卡片上方空隙不再中断悬停。
- **计时语义**：按 rc-notification 2.1.1 `listHovering`/`forcedHovering`，默认 stack 下悬停任一通知暂停全部启用 `pauseOnHover` 的计时器；`pauseOnHover=false` 的卡照常计时，`NotificationStack(false)` 只暂停指针所在卡。`Context.Post` 延后一拍再续跑，避免卡间移动时瞬时恢复；新卡在已悬停列表中打开时从首帧暂停，并保持既有的 Action 重开整轮计时。无 API 变化。
- **测试**：新增 `ant/uiux_notification_hover_bridge_test.go` 四组用例（桥内暂停/桥上边界续跑、两卡列表级暂停、PauseOnHover 三组合、stack=false 局部暂停）；全部既有 Notification 测试与 `go test ./ant -count=1` 通过。列表内容容器的 600ms 高度过渡（200ms delay）尚未做；详见 docs/20 §38。

### Round 29：Pagination 三档尺寸与紧凑 Small 输入框描边（2026-12-26，goal round 29）

- **功能对齐**：新增 `PaginationSize(SizeKind)`。Small=页码/箭头/省略号24×24、项间距4、options MarginStart 2、快跳框44×24、每页条数 Select高24；Middle/零值=32/8/16/50×32/32；Large=40/12/16/50×40/40。数字均经 `t.Space` 随密度缩放；`pagerEllipsis` 接 itemSize，Table footer 仍固定中档。字号/圆角不变。`api/ant.txt` 重生。
- **修复**：紧凑密度 Small TextInput（18px外框、16px内容区）的 `Height(Fill)` 自然行高溢出会盖住上下描边；仅在 `ControlHeight−2 < FontSize×1.5` 时显式设为内容高（同 NumberInput 规则），标准档与紧凑中/大档不变。Paginator 快捷输入框因此在紧凑下四边完整。
- **测试/示例**：新增 `ant/uiux_pagination_size_test.go`（三档逐项几何/像素外框/间距/Select/键盘，归一化，紧凑 Small）与 `TestUIUXTextInputFrameAllDensities`；PaginationOptionsDemo 增加 Small/Large 两条，`nav-06-*` 四张 golden 更新；受 TextInput 修复影响另更新 `input-04/14/31/60` 的8张紧凑档（逐像素 diff 只在小号输入框上下描边带）。本轮累计12张 golden 更新（总数1556不变）。另纠正：Alert 高度+透明度退场已存在，剩 padding/margin 收束，见 docs/20 §37.1。

### Round 28：Menu / Sidebar / Dropdown 的 300ms 颜色过渡（2026-12-26，goal round 28）

- **动效对齐**：antd Menu 的 item/submenu-title 背景/边框/文字图标颜色为 300ms CSS ease（仅 padding 等几何用 EaseInOut）。新增包内 `menuColorMotion`（300ms EaseCSS），接入 `sidebarItem`、可折叠 `SidebarSection` 标题及复用同一 `dropdownMenu` 的 Dropdown/Breadcrumb/Transfer 菜单行（`ui.Animate Colors:true`）；选中切换、hover/pressed/危险项 hover 不再硬切。无 API/静态外观变化。
- **测试**：新增 `ant/uiux_menu_motion_test.go`：Sidebar 新旧项 96ms 进度 .560 vs EaseCSS(.32)=.552、文字 minG 119→70→31、288ms仍动/304ms停；折叠标题 hover 中间色；Dropdown 普通项 .600、危险项 .551、危险 pressed .565。既有 ant 相关测试全部通过。详见 docs/20 §36。

### Round 27：Input / NumberInput 焦点边框与步进按钮过渡（2026-12-25，goal round 27）

- **动效对齐**：antd Input 是 `transition: all .2s`（CSS ease，非 motionEaseInOut），InputNumber 继承该框过渡且 action 为 `.2s linear`。`inputFrame` 由 `MotionMid()`（EaseInOut）改为 200ms `internal.EaseCSS`；`NumberInput` 外框补 200ms EaseCSS 的 Colors+Shadow Transition（点击聚焦时 1px 状态色边+2px 光环不再硬切）；步进按钮加 200ms `ui.Linear`+Colors 过渡。无 API / 静态外观变化。
- **测试**：新增 `ant/uiux_input_focus_motion_test.go`：TextInput+NumberInput 聚焦 96ms 边框进度 .779 vs CSS ease .782、光环中间态、192ms仍动/208ms停；NumberInput hover 进/出同曲线；步进按钮 hover 96ms .500 vs linear .48。既有 Input/Select/Form 回归通过。详见 docs/20 §35。

### Round 26：Toast spring 淡入淡出与视口居中（2026-12-25，goal round 26）

- **移动端动效对齐**：`ant-mobile.Toast` 根节点接入与 antd-mobile 5.43.0 Mask 同参的 `maskSpring`（mass1/stiffness250/damping30/precision.01）及 `Enter/Exit Opacity(0)`，`ui.For` Exit 保留 ghost 至 spring rest 后卸载；此前显示/清空均一帧硬切。无公开 API 变化，`api/ant-mobile.txt` 不变。
- **修复定位与点击穿透**：Toast 视口补 `Width(Fill)/Height(Fill)`。此前只设 Align/Justify(Center) 而 Column 高度随内容，stable center Toast 实际贴在 Y=0；修复后 300px 高窗口 top/center/bottom 的 centerY 精确为 60/150/240。Toast 根加 `IgnoreInput(true)` 对齐 antd-mobile 默认 `maskClickable=true`：卡片覆盖处仍能点到背后按钮（修复居中后 habit-mobile「主题已更新」Toast 挡住「新建主题」），读屏 RoleStatus/Title 仍可见。
- **测试**：新增 `ant-mobile/toast_motion_test.go`：入场 765→714→360→228、退场 228→633→765、`Animating()`/ghost 保留与 rest 卸载、无残留像素；三档 position 20/50/80% 中心；Toast 矩形内按钮仍可点击且读屏仍在。整个 ant-mobile 包、habit-mobile 回归通过。详见 docs/16 §12.20。

### Round 25：TableExpandable 树形递归排序（2026-12-25，goal round 25）

- **行为对齐**：`TableExpandable` 与表头排序组合现在对齐 antd `getSortData`：每层兄弟独立稳定排序、递归 children 后按父→子树前序输出，父子不互相比较；同值保持原序；取消排序恢复原始行序。现有展开/收起、选择集、行渲染回调与 `TablePageSize` 树形分页沿用原行下标；排序后仍按顶层根分页、后代随根整页、排序不重置当前页。无新增/改动导出 API，`api/ant.txt` 不变。
- **实现**：抽出共用 `tableSortLess`（原 Comparator/数字优先/字符串/降序翻转）；新增私有 `sortTreeIndexes` 用现有 `expandParent` 建邻接表、每层 `SliceStable`、DFS 前序并 visited 防环；`order` memo 仍派生原行下标，平面 `sortIndexes` 完全保留。
- **示例与测试**：`TableTreeDemo` 名称列 `Sortable: true`，`extra-38-*` 四张基线更新（1556不变）。新增 `ant/uiux_table_tree_sort_test.go`：3层4根前序升/降/取消、同值稳定、nil/空 children 叶子、树形分页+排序及切排序保持当前页。详见 docs/20 §34。

### Round 24：ProgressCircle 分段圆环 steps 与 gap（2026-12-25，goal round 24）

- **功能对齐**：既有 `ProgressSteps(n)` 在 `ProgressCircle` 生效（不新增重载）：n 段等角弧、`ButtCap`、不画整圈连续底轨；前 `round(n×value/100)` 段点亮，其余用 rail。新增兼容导出 `ProgressStepsGapDIP(dip float32)`（DIP，负数→0；默认按 antd gap=2 随120px圆折算2.4 DIP；线形 Steps/连续 Circle 忽略；不传播 `{count,gap}` 对象，只加独立 gap 选项）。`ProgressValue` 下每段颜色走300ms ease 过渡、弧位固定。Circle + `ProgressSuccess` 对齐 antd：用 `value−successPercent`（钳0）分段，不画成功弧/成功色。`api/ant.txt` 重生。
- **默认轨道偏差**：antd 6.7.2 未传 `railColor` 时 `Circle.js:35,87` 向 rc 传 undefined，未亮段可能回退 `.circle-path` 默认同色；本库默认用可见的 `internal.FillSecondary(t)` 轨道；显式 `ProgressRailColor` 严格生效。不声称默认 rail 逐像素等价。
- **示例与测试**：`ProgressDemo` 新增动态 Circle steps（8段、GapDIP4），`feedback-04-*` 四张基线更新（1556不变）。新增 `ant/uiux_progress_circle_steps_test.go`：几何/gap/取整、DIP 默认与自定义/负值/忽略、300ms 双向过渡、ProgressSuccess 剩余语义。详见 docs/20 §33。

### Round 23：ProgressFormatWithSuccess 双参 format（2026-12-25，goal round 23）

- **新增兼容 API**：`ProgressFormatWithSuccess(func(percent, successPercent int) string)`，对齐 antd `format(percent, successPercent)`：第一参=当前进度0–100取整，第二参=ProgressSuccess值0–100取整（无 success 为0），线形/inner/Steps/Circle 与 success/error 强制文字分支均生效；与 ProgressFormat 共用槽，后调用覆盖，nil 恢复默认。`api/ant.txt` 重生。
- **示例与测试**：`ProgressDemo` 追加 `ProgressFormatWithSuccess` 行，`feedback-04-*` 四张基线更新（1556不变）。新增 `uiux_progress_format_success_test.go`（68.4/30.6→68/31、无success→0、Steps传20、ProgressValue→71/31、Circle100自动success文字、error文字、覆盖顺序与nil重置）。详见 docs/20 §32。

### Round 22：QRCode errorLevel 与中心 icon（2026-12-25，goal round 22）

- **新增兼容 API**：`QRCodeErrorLevelKind`（Medium零值默认/L/Q/H）与 `QRCodeErrorLevel(level)`，映射内部 L/M/Q/H 纠错编码器并把级别纳入位图缓存键；`QRCodeIcon(*ui.Bitmap)` 与 `QRCodeIconSizeDIP(dip)`（默认40、中心、正方形）按 rc-qrcode `getImageSettings` 模块几何挖空并叠图图标，未知级别回落M、nil/仅size不改变原图。`api/ant.txt` 重生。
- **修复**：`qrEncode` 先 `DisableBorder=true` 再计模块数（此前误把4模块 quiet zone 算进超采样倍率）；同例 Q级实际49模块、k=7，矩阵铺满160px、finder run与新几何一致。`qrBitmap` 返回实际模块数；既有 `extra-08/18` 默认码图更清晰。
- **示例与测试**：`QRCodeOptionsDemo` 加「纠错 H」「图标24·纠错Q」两卡；`extra-08/18/43` 3示例×4主题=12张基线更新（总数1556）。新增 `uiux_qrcode_options_test.go`：四级模块数37/41/49/53与finder run、默认/显式M/未知回落一致；图标40px居中/环带挖空逐像素、64px、nil不生效。详见 docs/20 §31。

### Round 21：TableExpandable 与 TablePageSize 组合（2026-12-25，goal round 21）

- **功能对齐**：`TableExpandable` 可与 `TablePageSize` 组合，按 antd 树形分页语义以顶层行计页数、每页保留其全部可见后代（不再先把所有孩子扁平切片）；收起只隐藏后代不改页数，越界页码只读钳到末页。分页条按顶层行数决定显隐；TableExpandable/TablePageSize godoc 同步。无新 API。
- **示例与测试**：`TableTreeDemo` 扩为4个顶层行、9行并加 `TablePageSize(2)`，`extra-38-*` 四张基线更新（总数1556不变）。新增 `TestTableExpandableWithPagination`（3根/2页、孙级与子行同页、第2页内容、收起不改页数、越界不写回）。详见 docs/20 §30。

### Round 20：Table 排序指示实心 Caret 与列右缘对齐（2026-12-25，goal round 20）

- **视觉/交互修复（P2-07）**：Table 可排序表头原为线形 Up/Down、紧贴标题且无悬停着色；对齐 antd 6.7.2 改用实心 `CaretUp/CaretDown`（新增两个 outlined 图标常量到 `icons_gen.go`，来源 @ant-design/icons-svg 4.4.2 与 @ant-design/icons 6.3.4 一致），12px、down 上叠 -0.3em；默认色 colorTextTertiary×.65，表头 GroupHover 变 colorText×.65 并走 300ms Colors 过渡，激活方向保持主色。可排序标题改 flex:1 弹性区，sorter 推到列右缘并保留 column.align。`api/ant.txt` 重生。
- **基线/测试**：新增 `TestUIUXTableSorterCaret`（位置、实心轮廓、idle #b0→100ms #7f→settled #67、移出恢复、升/降/取消三态蓝/灰）与 `TestUIUXTableSortableHeaderAlign`（左/中/右标题像素位置）；`table-01/02/03/05`、`extra-17` 五示例 × 四主题=20张基线更新，总数仍1556。详见 docs/20 §29。

### Round 19：Notification 列表 stack 配置（2026-12-25，goal round 19）

- **新增兼容 API**：`NotificationStack(b bool) NotificationOption`（antd `stack` 开关，默认开启；false 时始终线性全宽、无缩放/裁切/隐藏/指针限制）与 `NotificationStackThreshold(n int) NotificationOption`（antd `stack.threshold`，默认3，负数按0；折叠时最多露出最新3条）。两者是当前 Context 通知列表的共享设置，显式传值才会覆盖且保留到全部通知卸载，后构建者优先；恢复默认需显式再传 true/3。更正：antd 6.7.2 公开配置不含 offset，offset 固定内部默认8。`api/ant.txt` 已重生。
- **示例与测试**：`NotificationTypeDemo` 加 4 条常驻通知及“关闭堆叠/恢复阈值2”等操作，`feedback-18-*` 四张初始基线随按钮与说明更新（总数1556不变）。新增 `uiux_notification_stack_config_test.go` 四组：stack=false 全宽302/旧卡可点、threshold=1 折叠+悬停展开、threshold=4/6条可见3条上限、Dynamic 运行时 true→false→true。详见 docs/20 §28。

### Round 18：NotificationShowProgress 底部倒计时条（2026-12-25，goal round 18）

- **新增兼容 API**：`func NotificationShowProgress() NotificationOption`（默认关）。仅正 `NotificationDuration` 显示卡片底部 2px 圆角倒计时条；剩余条按 `notifTimer.fraction()` 从满宽向右收缩，底轨 FillQuaternary + HoverColor→Accent 的 90° 线性渐变；悬停暂停冻结、移出恢复续跑、pauseOnHover=false 持续、到期随卡片退场。修复 resume 后条不重绘（timer.wake→bar.Repaint）。`api/ant.txt` 已重生。
- **示例与测试**：`GuideDemo` 5s 通知加 `NotificationShowProgress()`（通知初始可见，`feedback-17-*` 四张基线随倒计时条预期更新，1556 总数不变）。新增两个测试：`TestUIUXNotificationShowProgressCountdown`（+400→+700宽度收缩、悬停冻结、移出续跑、到期清除）、`TestUIUXNotificationShowProgressDefaultsAndPauseOff`（默认/常驻无条、悬停不暂停时仍收缩到期）。详见 docs/20 §27。

### Round 17：Circle 的 ProgressSuccess 双段弧（2026-12-25，goal round 17）

- **补齐**：`ProgressCircle` 支持与 antd 6.7.2 / `@rc-component/progress@1.1.0` 一致的成功双段弧：`getPercentage` 的 `[success, percent-success]` 画成绝对弧（0→success 为成功色，success→percent 为剩余色，后者先绘制、成功色圆帽在上）；`ProgressValue` 动画中成功弧固定、剩余弧平滑延长；`ProgressSuccessColor` 同时作用于 Circle；`success>percent` 仅画成功弧。无新增公开 API，`ProgressSuccess` 的旧“Circle暂不支持”godoc/边界已更新。
- **示例与测试**：`ProgressDemo` 第一只动态 Circle 旁新增成功弧圆环；`feedback-04-*` 四张基线预期更新（1556不变）。新增 `TestUIUXProgressCircleSuccess`（0→30/30→60 区域采样、60→80 主色像素554→824→924且成功弧577固定、自定义色、success>percent）。详见 docs/20 §26。

### Round 16：ProgressSuccess 成功段（2026-12-25，goal round 16）

- **新增兼容 API**：`ProgressSuccess(percent float64)`、`ProgressSuccessColor(style.Color)`。对齐 antd 6.7.2 Line 的嵌套 success track：`Progress(60, ProgressSuccess(30))` 的绿色段占当前填充30%（整轨约18%），随 ProgressValue 的 300ms 宽度动画按比例伸缩；默认主题 Success，可自定义实色；Steps 不使用 success，Circle 暂不支持（godoc 写明）。`api/ant.txt` 已重生。
- **示例与测试**：`ProgressDemo` 加成功段示例并显式使用 `ProgressSuccessColor(#389e0d)`；`feedback-04-*` 四张基线预期更新（1556不变）。新增 `TestUIUXProgressSuccessSegment`（18%整轨比例、60→80动态69→77→93、自定义色、Steps不叠加）。详见 docs/20 §25。

### Round 15：ProgressStrokeColor / ProgressRailColor 自定义色（2026-12-25，goal round 15）

- **新增兼容 API**：`ProgressStrokeColor(style.Color)`、`ProgressRailColor(style.Color)`。自定义实色覆盖 default/success/error 填充；线形、Steps 点亮段、Circle 弧线，以及线形 rail、Steps 未点亮段、Circle 底轨均生效。零值恢复主题色；`ProgressActive` 与颜色/宽度动画保持。线形 inner 配显式浅色 strokeColor 时按 antd `indicator-bright` 改用黑色45%文字；其余保持白字（亮度为 YIQ 加权阈值近似）。`api/ant.txt` 已重生。
- **示例与测试**：`ProgressDemo` 的 start+inner 改用 `#B7EB8F` / `#E6F4FF`；`feedback-04-*` 四张基线更新（1556 不变）。新增 `TestUIUXProgressCustomColors`（40%自定义填充/轨道与占比、自动success覆盖、Steps/Circle、浅色inner深字与深色白字）。详见 docs/20 §24。

### Round 14：Message / Notify Toast 入退场 Motion（2026-12-25，goal round 14）

- **动效**：`antToastViewport` 的 Toast root 增加 200ms `internal.EaseAntdInOut` 的 Pose + Opacity 过渡，Enter/Exit 使用 antd 6.7.2 Message（rc-notification top）的 `translateY(-64px)+opacity 0`；Message 与 Notify 共用 root，退场由 MyGo `For` 保留 ghost 至 200ms 后卸载。无公开 API 变化。
- **测试**：新增 `ant/uiux_message_motion_test.go` 的 `TestUIUXMessageMotion` / `TestUIUXNotifyMotion`（首/中/终帧、Animating、默认3s仍显示、Close 后退场、200ms ghost 卸载且区域像素恢复）；既有 Message/Notify 测试 PASS；静态1556基线无变。详见 docs/20 §23。

### Round 13：ProgressFormat 自定义进度文字（2026-12-25，goal round 13）

- **新增兼容 API**：`func ProgressFormat(fn func(int) string) ProgressOption`，对应 antd `format` 的 Go 简化版（仅传入取整钳制后的百分比）。默认 `%d%%`；有模板时 success/error 也显示文字，线形外置文字用主题 success/danger/text 色，inner 白字，Steps inner 强制文字，Circle 使用模板文字。inner 最小宽度按模板实际输出实测，避免长文案被裁。`ProgressValue` 变更时即时调用模板。`api/ant.txt` 已重生。
- **示例与测试**：`ProgressDemo` 增 `68 / 100` 自定义文案；`feedback-04-*` 四张基线更新（1556 不变）。新增 `TestUIUXProgressFormat`（取整文案、success/danger 状态色像素、inner 长文案 0%、Circle success、ProgressValue 20→70 即时更新）。详见 docs/20 §22。

### Round 12：ProgressPercentPosition 数值位置与 ProgressHeight（2026-12-25，goal round 12）

- **新增兼容 API**：`ProgressAlignKind`（Start/Center/End）、`ProgressPositionKind`（Outer/Inner）、`ProgressPercentPosition(align, placement)` 与 `ProgressHeight(units)`。对齐 antd line 的 percentPosition：默认 end+outer；start 在轨道左、center 在轨道下居中（4px gap）、inner 在填充轨道内白字沿 start/center/end 对齐（padding 4px，min-width 取实测文字宽）；inner 即使 success/error 也显示百分比；Circle/Circle success 沿用共享 Text 分支；Steps 的 inner 只强制文字不分段布局。`ProgressHeight` 默认 2（8px），可加高连续/分段轨道（Circle 忽略）。antd 6.7.2 没有 Progress `loading` 属性，旧台账条目删除。`api/ant.txt` 已重生。
- **示例与测试**：`ProgressDemo` 增 center outer、start inner+Height(5)；`feedback-04-*` 四张基线预期更新（1556 不变）。新增 `TestUIUXProgressPercentPosition`（start/center 外层、inner 三向、白色文字、20px 高、0% 仍可读、success/Circle inner）与 `TestUIUXProgressPercentPositionDynamic`（20→70% 时文字即时、填充中心 67→101.5→175）。详见 docs/20 §21。

### Round 11：Notification 默认 stack 折叠与悬停展开（2026-12-25，goal round 11）

- **对齐默认行为**：antd 6.7.2 的 Notification 默认开启 stack（offset 8、threshold 3）。改为最新通知在顶部；超过 3 条未悬停时按 rc-notification 的 `1-min(index,2)*0.06` 缩放（.94/.88），旧卡只露下半部，超过 threshold 的最旧卡 opacity 0 且不接受指针；悬停任一可见卡后 300ms 展开，移出再收拢。隐藏卡同时归零 MyGo 单独绘制的阴影并整盒裁切，退场使用最后布局缓存；未新增公开 API。
- **测试**：新增 `TestUIUXNotificationDefaultStackCollapse`（5 条→折叠、隐藏卡关闭像素一致、hover 100ms 中间帧、500ms 全展开、移出恢复）；旧堆叠/回流/动态重建/上移测试改为 antd 最新在顶顺序。`go test ./ant` PASS，1556 张静态基线无变；docs/20 §20。仍未暴露 stack 配置面及列表容器 600ms 高度过渡。

### Round 10：ProgressSteps 分段进度（2026-12-25，goal round 10）

- **新增兼容 API**：`func ProgressSteps(n int) ProgressOption`，对应 antd 线形 steps：每段 14×8、间隔 2、无圆角，按 `round(n×percent/100)` 点亮；与 ProgressValue 联用时点亮/熄灭 300ms EaseCSS 过渡；状态色/文字沿用既有语义，分段模式不加 continuous active 扫光。示例 `ProgressStatusDemo` 增加 7 段 60%（点亮 4 段）；`feedback-05-*` 四张基线预期更新，总数仍 1556；`api/ant.txt` 已重生。
- **测试**：新增 `TestUIUXProgressSteps`（单段宽14、60→80% 第4段 80ms 中间色 `#5399fb`→终态主色、文字即时、300ms 后停）。详见 docs/20 §19。

### Round 9：ProgressActive 扫光状态（2026-12-25，goal round 9）

- **新增兼容 API**：`func ProgressActive() ProgressOption`，对应 antd 线形 `status="active"`：在已填充轨道上每 `2.4s` 以 EaseOutQuint 从左侧展开容器色高光并淡出（infinite），显式 active 在 value≥100 也保持；`ProgressCircle` 不带条纹。ReduceMotion 下不绘制/不请求帧。示例 ProgressDemo 已使用；`api/ant.txt` 已重生。
- **测试**：`TestUIUXProgressActiveStripe`（初始主色 `#1677ff` → 600ms `#5ea1ff` → 2.4s 周期回起点；ReduceMotion 静止）。`go test ./ant` 与 1556 张静态基线 PASS；`TestDemoViewsRenderAllThemes` 的 infiniteMotion 白名单登记 `Feedback/可交互进度条`（2.4s 无限扫光）。详见 docs/20 §18。

### Round 8：TagOnClick 与点击 Wave（2026-12-25，goal round 8）

- **新增兼容 API**：`func TagOnClick(fn func()) TagOption`（antd Tag onClick）。只有传了回调的 Tag 才启用 Wave（antd `isNeedWave` 规则）；关闭 × 点击只走 `TagOnClose`，不冒泡触发本体点击。
- **测试**：新增 `ant/uiux_wave_tag_test.go`（Tag 96ms 内外扩 5px、400ms 6px、2.2s 清除；关闭不冒泡）。`samples/display/demo.go::Tags` 默认标签可点击并显示已点选；`api/ant.txt` 已重生；`go test ./ant` 与 1556 张静态基线 PASS（无变更）。详见 docs/20 §17。
- **未采用**：Popover ghost 内容包装试验可保留退场内容但破坏弹出内容的父节点归属/内边距（40 张基线变化），已回退，记录在 §17.3；ghost 子树边界仍在。

### Round 7：NotificationPauseOnHover 开关（2026-12-25，goal round 7）

- **新增兼容 API**：`func NotificationPauseOnHover(b bool) NotificationOption`（默认 true）。`false` 时悬停不冻结自动关闭计时，到 `NotificationDuration` 仍关闭；`true`/默认保持悬停暂停与剩余时长续跑。即使 false 卡片仍参与悬停命中、不漏指针给背后按钮。`api/ant.txt` 已重生；示例显式使用该选项。
- **测试**：新增 `TestUIUXNotificationPauseOnHoverOption`（1.2s 通知悬停 1.5s，disabled 关闭 / enabled 保持）；既有 hover/resume、actions、stack、motion 全过，`TestControlScreenshots` 1556 张无变。详见 docs/20 §16；另记录刚发现的 MyGo ghost 退场子树边界（未修）。

### Round 6：placement 感知 slide 复核与参数清理（2026-12-25，goal round 6）

- **更正**：探针证明原 `PopupPanelSlide(..., originBottom bool)` 在 Transition Pose 中不生效；MyGo 已按 `AttachedPlacement` 实际侧别自动取锚点边。`internal.PopupPanelSlide` 删除该参数与显式 OriginX/Y，11 处调用去除固定 `false`；`api/internal.txt` 已重生（内部签名清理，公开 API 无变）。新增 `TestUIUXMotionSlideFollowsAttachedPlacement`：下方顶边固定、翻上方底边固定、宽度不变、80ms 中间帧、380ms 静止。详见 docs/20 §15。

### Round 5：Progress 动态值、宽度与状态色过渡（2026-12-25，goal round 5）

- **新增兼容 API**：`func ProgressValue(v *ui.Signal[float64]) ProgressOption`（`Progress` 与 `ProgressCircle` 共用；绑定后信号为值来源并忽略位置参数 `value`，未绑定仍静态）。`api/ant.txt` 已重生。
- **线形 Progress**：按 antd 6.7.2 的 track `transition: all 300ms motionEaseInOutCirc`，宽度用持久 `ui.Animated`、轨道色用 `ui.AnimateColorTo`；目标百分比与自动 success/error 徽标即时更新。**环形**：弧长与颜色 300ms EaseCSS，由 `ui.Effect` + `Repaint` 驱动。`samples/feedback/demo.go::ProgressDemo` 改用 `ProgressValue` 后拖动滑块不再整块重建，过渡连续。
- **测试**：新增 `ant/uiux_progress_motion_test.go` 3 组（线宽 85→154→303px、颜色中途非两端、success 徽标；环弧主色像素 389→1066→1323、100% 自动成功图标）。`go test ./ant` 与 1556 张 `TestControlScreenshots` 静态基线 PASS（无基线变更）。详见 docs/20 §14。

### Round 4：Notification 悬停暂停计时（2026-12-25，goal round 4）

- **Notification**：对照 antd 6.7.2 的默认 `pauseOnHover=true` 与 `@rc-component/notification@2.1.1` 的 `useNoticeTimer`，新增未导出 `notifTimer`：打开/重开每轮计满 `NotificationDuration`，指针进入卡片冻结计时并保留已用时长，移到卡片内部其它元素不恢复，移出后按剩余时长继续；显式 `0` 仍常驻。`NotificationDuration` godoc 同步。
- **测试 / 基线**：新增 `TestUIUXNotificationHoverPausesAndResumesTimer`（800ms 后悬停 3s 仍显示、卡片内移动 2s 仍暂停、移出 700ms 未关 / 再 450ms 关闭）；既有 actions/reopen/默认 4.5s/堆叠/motion 回归通过。`feedback-17` 亮暗标准密度 2 张基线因卡片现在参与悬停命中（截获与背后按钮重叠的指针、背后按钮失去蓝色 hover 边框）预期更新，其余 1554 张不变；`TestControlScreenshots` 重跑 PASS。详见 docs/20 §13。

### Round 4 后续（goal round 3）：Upload 行身份与 Notification Motion（2026-12-25）

- **Upload**：列表/图片卡片 `ui.For` → `ui.ForStore`，`Percent`/`Status`/`Error` 原地更新不再重播整行 Enter；进度条采用行内持久 `ui.Animated`，300ms EaseInOutCirc 宽度推进（45%=219px → 80ms258px → 70%=342px）；错误红实线/上传虚线/完成灰线随 Store 动态更新。移除按钮 bounds 与可访问名在 Percent 更新前后稳定。
- **Notification**：对照 `@rc-component/notification@2.1.1` CSS：300ms `translateX(64px)+opacity` 入场/退场，`cubic-bezier(.22,1,.36,1)`（新增 `internal.EaseOutQuintCSS`）；`ui.Show` 换为单行 `ui.For` + Enter/Exit ghost，卡片 stack 增减用 300ms Position 过渡。
- **测试**：新增 `TestUIUXMotionUploadProgress`、`TestUIUXMotionUploadPictureKeepsRow`、`TestUIUXMotionNotificationEnterExit`、`TestUIUXMotionNotificationStackGlide`（motion_r4 文件共 11 个顶层测试）；ant 与 samples 1556 基线 PASS。剩余见 docs/20 §12.3。

### Round 4 后续：Rating / Tabs / Carousel / Tour 动效收口（2026-12-25）

- **Rating**：星芯填色由硬切改为 `ui.AnimateColorTo` 200ms EaseCSS（选中/悬停预览/清零共用）；缩放 easing 同步为 antd 的 CSS 默认 ease。
- **Tabs**：换行页签下划线、竖向指示条由硬切改为 300ms EaseCSS 交叉淡出；卡片选中项 1px 遮线改为常驻 300ms opacity 过渡。水平非换行线型 Tabs 的既有几何墨条保持。
- **Carousel**：指示点宽度 300ms Size + 轨道色 300ms Colors 过渡；箭头 hover opacity 200ms → 300ms。现有自动播放 dot 进度语义保持。
- **Tour**：面板加 zoom-big 200ms 入场 EaseOutCirc / 退场 EaseInOutCirc + ghost 清理；遮罩按 antd Tour Mask 直接显示，不额外淡变。
- **验证**：新增 `ant/uiux_motion_r4_test.go` 7 组回归（逐帧像素/中间宽度/退场清理），`go test ./ant` 与 1556 张 samples 逐示例截图基线均 PASS（静态终态未变）。剩余见 docs/20 §11.3：Progress 静态 API、placement slide、Upload 进度（`ui.For` 换行重建问题，需 ForStore）、Notification/Message 与 ReduceMotion 引擎边界。

### Round 4：点击 Wave 与交互环动画对齐（2026-12-25，进行中）

- **点击波纹**：新增 `ant/wave.go`，按 antd 6.7.2 `_util/wave/style.js` 用 DrawOver 逐帧画 0→6px 外扩环（400ms EaseOutCirc）与 2s opacity 淡出；Checkbox / Radio 图标本体走 300ms EaseInOutCSS quick 版。颜色按点击后的 border → background，无效退回 colorPrimary；ReduceMotion 不启动。
- **接入**：Button（排除 text/link、disabled、loading）、FloatButton、Checkbox / CheckboxState / CheckboxGroup、Radio、Switch、Toggle / ToggleGroup、Steps 可点击图标。Steps 的 current 变化会重建 Dynamic，Wave 状态移至稳定 host，并取新状态的环色；已选 Radio / Radio.Button 重复点击也播，鼠标拖出取消不播。纯文字 / 链接按钮与 Tag（无 onClick API）按 antd 规则不加 Wave。
- **测试 / 基线**：新增 `ant/uiux_wave_test.go`（7 个顶层测试、覆盖时长/6px 几何/颜色/Quick/排除项/键盘/ReduceMotion/Steps 三布局跨重建）；`tools/statecapture` 点击后等 Wave 结束；94 张点击交互的逐示例基线随 Wave 重拍（1556 总数不变），Gallery 基线无变化。
- **范围**：本轮只关闭点击波纹缺口；§9.8 保留的 Progress、placement slide、Upload 进度条、Carousel、Tour/Notification/Message、Tabs 换行、Rating 颜色项仍待下一轮，不能把整体目标当作完成。

### Round 3：NumberInput 截图修复与 v2 审核 P2 清零（2026-12-25）

- **NumberInput（用户截图）**：步进按钮列在 enabled 时常显（disabled/readonly 隐藏），可按 Tab 聚焦并用 Enter 步进，朗读名走 Locale（增加数值 / 减少数值）；外层 frame 与内层 MyGo `TextInput` 的 `MinWidth(80)/MinHeight(28)` 冲突已解决（输入区 `MinWidth(0)/MinHeight(0)` 并扣除 2px 描边），Small/Middle/Large 与紧凑密度的外框四边完整、箭头回到框内。
- **P2 清零**：14 个域并行修复 Round 1/2 遗留（示例覆盖、a11y/键盘、响应式、动效、Visual/Token），并关闭原高优先接受边界：Slider/RangeSlider 值气泡、**TimeInput 时钟按钮 + HH/MM 面板**、Transfer 全选/反选下拉、**ShortcutRecorder 改为 ant 自绘**（AriaLabel/Clear 不再受 MyGo 上游限制）、HighContrast 浅主色焦点回退。True 上游边界保留（Splitter 1px/读屏名、DecimalInput −/+、RangeSlider Tab 单柄焦点、Tour 目标镂空等，见 docs/20 §9.4）。
- **新增导出（兼容新增）**：`SpaceCompactGrowFirst`（`SpaceCompactBlock` 为 Deprecated alias）、`CardActionsEach`、`ImageGroup`、`MeterLabel`、`SearchEnterButton`、`InputShowCount`、`ToggleGroupSolid`、`TableOnSortClear`、`TableExpandable`、`UploadStatus` 及 `UploadDone/UploadUploading/UploadError`、`UploadFile.Status/Percent/Error`、`UploadDisabled`、`UploadOnReject`、`QRCodeStatusKind` 及四个状态常量、`QRCodeColor/QRCodeBgColor/QRCodeBordered/QRCodeStatus/QRCodeOnRefresh`、`TransferItem.Disabled`；`Locale` 新增 `QRCodeExpired/QRCodeScanned/QRCodeRefresh/UploadError`、`NumberIncrease/NumberDecrease`、`TableExpand/TableCollapse`、`TransferSelectAll/DeselectAll/Invert/SelectMenu`。SEL-13 SelectSearch 弹层以 ant 层布局 workaround 锚到外框（3px 重叠消除）。
- **计数 / 基线 / API**：构造 145 → **147**，控件页保持 **105**（Round 3 新示例均并入既有页），示例 365 → **389**（Web 86/341 → **86/356**），逐示例基线 1460 → **1556** 张；`api/ant.txt`/`api/internal.txt`/`api/ant-mobile.txt` 用固定 apidiff 重新生成。
- **测试**：16 域新增/更新回归（`ant/uiux_*_test.go`、`gallery/uiux_*.go`、`samples/pages_test.go`、`tools/docsite/coverage_test.go` 等）；全量重拍 4 张 Gallery 基线 + 1556 张逐示例基线；最终门禁以提交前日志为准。
- **动效**：按用户要求对照 antd 6.7.2 做动效审计并修高优先级项：补齐 EaseOutCirc/EaseInQuint/EaseInBack 缓动；Popup/Tooltip/Modal/Confirm/Drawer 区分进入/退场曲线；TimeInput 面板 slide；Checkbox/Radio 时长与延迟；Collapse/Collapsible 箭头 90° 旋转；Upload 列表/图片卡片增删过渡；`ant/uiux_motion_test.go` 覆盖中间帧与退场（详见 `docs/design/20-ui-ux-audit-v2.md` §9.7–§9.8）。Progress 轨道（静态 value 无信号）、placement 感知 slide、Carousel/Tour/Notification 等留后续；ReduceMotion 下 colors/opacity 仍平滑属 MyGo 引擎边界。

### v2 全控件与 Gallery 深度 UI/UX 审核（2026-12-24 ~ 12-25）

- **审核**：16 个子智能体按域逐项复核 105 个控件页 / 365 个示例与 Gallery 壳层、工具条、示例卡；Round 1 发现 **P0 1 / P1 63 / P2 177**（另有 P3 4、Polish 8），Round 2 同域只读复审又发现 4 项新 P1，均在签收前闭环。完整方法、逐项状态、接受边界与 P2 backlog 见 [docs/design/20-ui-ux-audit-v2.md](docs/design/20-ui-ux-audit-v2.md)；旧 v1.0 台账 `11-antd-audit.md` 增加更正说明。
- **P0/P1 修复（节选）**：CollapseGhost 展开空白；RangeSlider 紧凑残影与 Slider/RangeSlider 焦点/值读数；Title H1–H5 行高、HighContrast 焦点与派生文字；SpaceCompact 自然宽 + 新增 `SpaceCompactBlock`、Anchor 当前项语义；TextArea clear 框内定位、TextInputBuffer 单行裁切、EditableText 重写、`tools/statecapture` 过渡推进；Form 校验时序 / label 关联 / Autocomplete OnChange / Mentions 键盘 / Inline Date 宽度 / ColorPicker / RangeCalendar；ToggleGroup 按 Radio.Button 默认 outline 修正、Checkbox/Radio 焦点、Segmented/ToggleGroup hover、Switch 紧凑文字、RadioGroup 横向；Select/TreeSelect/Cascader 弹出层、多选 Wrap、焦点、暗色浮层；Card/Result/Badge/Avatar；Collapse/Collapsible/Accordion 200ms 高度动效与 aria-expanded；Table 尺寸映射、分页独立信号、Upload 键冲突；Modal/Confirm/Notification 堆叠/Tour 模态/Message/Tooltip/Drawer；Tabs/Steps/Transfer/Sidebar；FindBar/ShortcutRecorder/EditableText；Gallery 搜索空态、选中对比度、工具条换行、密度对比专用 token、skip link、代码区展开、FloatButton 避让、4 个独立示例；Locale 切页泄漏（Dynamic 先建后清）与 Notification Dynamic 重建丢 Watch 等 Round 2 回归。
- **API / 计数**：新增 `SpaceCompactBlock`、`Locale.FindPrevious` / `Locale.FindNext`（均为兼容新增）；控件构造函数 **144 → 145**，README、设计文档、文章与 `api/ant.txt`、`api/internal.txt`、`api/ant-mobile.txt` 基线同步。
- **测试 / 基线**：新增各域 `ant/uiux_*_test.go`、`gallery/uiux_*.go`、`tools/statecapture/main_test.go` 等回归；逐示例基线 1444 → **1460** 张（新增 4 示例 × 4 组合，全量重拍），Gallery 级 4 张重拍；`TestDemoViewsRenderAllThemes` 登记 `BadgeStatusProcessing` 无限呼吸环为有意动效。
- **未清项（Round 1/2 当时）**：P2 177 项未全量清零（panel/Tour/Slider Tooltip、Tree aria-selected、部分示例覆盖、触控尺寸、部分 a11y 细节等），已在 docs/20 §6 分域记录；明确的 P1 接受/后续项（Slider 控件级值气泡、TimeInput 无 antd 面板、Transfer 全选/反选下拉、ShortcutRecorder 上游限制）见 §5。**这些已在后续 Round 3 处理，现状见 docs/20 §9。**

### CI 测试跨平台字体兼容修复（2026-12-23）

- **ant FormItem 同行断言修复**：`review_round2_fix_test.go` 与 `review_round3_fix_test.go`
  中原先要求标签与输入框顶边 `y` 差在 `±0.5px` 内的断言，在 Linux（Noto Sans CJK 行高较大）
  下把横向行内的文字居中偏移（约 2.5px）误判为「退回纵向布局」，导致 `CI / Test` 在
  ubuntu-latest 失败。改为按相对高度判断（输入框顶边不低于标签底边 `dy < lbl.H` 即同一行），
  纵向退回（`dy >= lbl.H`）与 `X` 列宽对齐校验仍会被严格拦截。

### Go 版本下限回退固定（2026-12-23）

- **Go 最低版本回退并固定为 1.27.3**：`go.mod` 的 `go` 指令与 `.github/workflows/ci.yml`
  最低版本矩阵（含 `matrix.go` 条件）由 `1.27.5` 回退到 `1.27.3`，与 MyGo `v1.0.0-beta.14`
  的 `go.mod` 下限保持一致（`x/net v0.64.0` 等依赖仅要求 Go 1.26.0，不受回退影响）。
  明确规则：**禁止**因 `govulncheck` 告警或标准库漏洞修复把 `go.mod` / CI 下限升到
  `1.27.3` 以上（写入 `AGENTS.md` §3 与 §6，`README` / `CONTRIBUTING.md` / FAQ / 设计文档同步）。
- **门禁加固**：`go run ./internal/check` 新增 `checkGoVersionPin`，校验 `go.mod` 的 `go`
  指令等于 `1.27.3`、`ci.yml` 最低版本矩阵与 `matrix.go` 条件不高于 `1.27.3`；`samples/ide`
  示例状态栏文案与对应截图基线同步更新为 `Go 1.27.3`。

### 审查复核修复（2026-12-22）

- **ant**：CheckboxGroup 的子项登记改为独立实体、按实体注销——`ui.Dynamic` 重建分支时旧分支的
  注销不再把新分支（同一信号）的登记一并删掉；此前重建后动态子项掉出组，主框全选 / 取消不再
  作用于它。新增 `TestCheckboxGroupSurvivesDynamicRebuild`（重建 1 / 3 次后全选与取消均生效）。
- **internal/check**：间距门禁收紧——`s.Offset` 与 `internal.CircleRadius` 移出度量白名单（参数
  数字是裸 DIP；`Offset` 仅保留 0 / ±0.5 / ±1 视觉基准），加减表达式里与变量 / 乘法派生并列的
  裸操作数（`font17*6.8+12`、`h/2+4`）同样拦截，乘法缩放（`2*width`）与 ±1 / ±0.5 微调放行；
  违规提示打印实参源码而非指针地址。全仓扫描只多拦 `ant-mobile/form.go` 的
  `Width(font17*6.8+12)`，已改为 `dip12`（像素不变）。
- **tools/geniconsmobile**：严格解析补上两条会静默产出坏 SVG 的路径——字符串子节点必须是单个
  完整消费的字面量（`"a" + "b"` 报错）；非字符串属性值只有数字 / 布尔字面量原样输出，
  `null` / `undefined` / 标识符（`props.fill`）跳过，纯数组字面量与算术表达式报错。用
  antd-mobile-icons 0.3.0 重新生成与 `ant-mobile/icons_gen.go` 逐行一致。
- **ant-mobile**：`Apply` / `Sub` 与 `DialogAlert` / `ModalShow` 的 godoc 写明命令式宿主的安装
  副作用与主题捕获范围（仅输入事件内的同步调用；`c.After` / goroutine 等异步回调取窗口主题）；
  ImageUploader 文案在自定义 Locale 漏填时回退默认（`locOr`）；LineChart godoc 与 Locale 注释修正；
  测试里读 MyGo 私有 `engine.dims` 的两处 helper 标注与 beta.14 的结构耦合及升级提示。
- **文档 / 工具链**：`api/ant-mobile.txt` 同步 4 个兼容新增（`Result*`）；`make api-check` 在
  apidiff 运行失败时不再假绿，`make baselines` 纳入 ant-mobile 的 16 张基线；CHANGELOG 修正
  「Gallery 4 张刷新」为目录迁移（blob 字节未变）；docs/design/15 登记 `Col(12)` 半行语义、
  06 修正 Go 1.27.5 的原因（标准库漏洞）、16 的 mobile 基线张数改为 16；`.gitignore` 注释指向
  实际 skill 路径。
- **复核后维持原设计（已登记）**：habit-mobile 的 LoadState 语义损坏 → 备份并回退演示数据
  （docs/design/17 Round 7、18 §8）与系统提醒 single-flight 超时只提示、不释放在途标记
  （18 §2），均属有意取舍，本次未改动。
- **habit-mobile（测试）**：`TestHabitSystemReminderProbeTimeoutRecovers` 的等待条件补上
  `probeStuck` 信号发布——该信号由 tick 在读取 `probeTimedOut` 后发布，比定时器回调晚一轮，
  只等字段会在发布前返回（全量测试负载下偶发失败）；修复后 20 次重复与整包 3 轮均通过。

### 全库审查修复（Round 7，2026-12-21）

- **ant-mobile**：Tabs / CapsuleTabs / Segmented 方向键改为从焦点项出发并仅在选中值变化时回调；
  TreeSelect 弹层支持遮罩点击 + 右上关闭按钮；WaterMark 对负 / 非有限间距防止平铺死循环，
  极小的有限正步距同样钳到至少半个 tile；
  ImageViewer 改为模态层，支持 Esc 与可聚焦关闭按钮，页码改为只读状态（示例与测试同步）；
  Button / Tag 归一零值及未知 Color/Fill/Shape/Size 枚举；DatePickerView 构建期不再写回零值信号；
  Rate(int)+AllowHalf 不再虚报 OnChange；ResultWaiting / ErrorBlockBusy 改用 Warning 色并新增
  `ResultSuccess/ResultError/ResultInfo/ResultWaiting` 兼容常量；Progress / FloatingBubble /
  FloatingPanel 清洗非有限值避免动画 panic（无效锚点原位占位，anchor / OnAnchor 下标仍对应原
  数组，越界夹到末档）；SetLocale / CurrentLocale 深拷贝隔离调用方；
  Calendar 相邻月格 Enter/Space 切月后保留键盘焦点；Locale 预留字段标注或接线；
  移动端截图基线按 manifest 平台逐字节 / 容差比对并接入 CI。
- **ant**：GridView 单维选项保留另一维 MyGo 默认值（不再塌成 1 DIP）；CollapseGhost 内容区透明；
  Upload 列表移除按钮可由键盘聚焦并删除；Accordion 经 buildScope 支持延迟构建的 AccordionItem
  并统一项间分隔线，同时叠层描边保留圆角外框弧线；Combobox / Autocomplete 键入完整候选后选中
  仍触发 OnChange，外部写值也会同步落定状态（重置后再选同一候选仍回调）；NumberInput
  AllowClear 在已被区间夹到「零」时不虚报 OnChange；TextInputBuffer 只读拦截 OnSubmit；
  TextArea 字数统计按 UTF-16 码元匹配 MaxLength；TextAreaRows(1) 生效且默认 3 行（固定可见行数）；
  Row/Col 按 24 栅格封顶占比，部分 span 留空、sum=24（含 wrap + gutter）保持原几何与同行。
- **habit-mobile / reminderplugin**：LoadState 校验 LastFired（坏值按语义损坏、远未来值拒绝、孤儿键
  清理），AddReminder 清理同 ID 旧键，maxIDSeq 扫描 LastFired，DueReminders 忽略不可信键；
  AddCheckin 拒绝重复 ID；夏令时春跳不存在的墙上时间在 Go / Kotlin 两端一致跳过，打卡面板明确
  报错；systemRunSync 对原生同步 panic 做 recover 并进入可重试失败态；Android 闹钟 Intent data
  URI 与通知 tag 改用完整规则 ID，避免 String.hashCode 碰撞，并在 sync / 排程时一并取消升级前
  无 data URI 的旧 identity 闹钟；日历明细独立重建以保留 Calendar
  键盘焦点；README 与 docs/design/17–19 更新（含秋回重复小时仍未设备实测的已知边界）。
- **gallery / samples / 工具链**：Gallery 预览页与 v1 归档页的站内链接 / favicon 改用相对路径
  （同时适配 GitHub Pages 项目子路径与本地 http.server 预览，不写死生产绝对地址；canonical / OG 保持绝对），
  dev / preview 版本号不再显示成 vdev-/vpreview-；Gallery 概览栅格使用夹取后的侧栏宽，
  同页重复示例标题按索引独立展开，基线统一到 `samples/testdata/golden`（移除过期
  `samples/golden` 副本并更新 docs/02/04/06/07/15）；pkgmeta 按 `-version` 过滤并校验
  SHA256SUMS；visualcheck 清理文件名非法分隔符、未知分组 / 自动检查失败返回非零；
  internal/check 覆盖包级声明、函数字面量与转换 / 调用参数，并拒绝在模块外或目标缺失时假绿；
  geniconsmobile 严格解析跳过属性 / 带引号属性名并对未消费 token 报错；samples.Extract
  使用整行标记边界避免前缀误配；tools/package 使用临时暂存并传播关闭错误；
  `.gitignore` 仅忽略仓库根 `images/`，不再误忽略 `docs/images/`。
- **回归与基线**：新增 ant / ant-mobile / habit-mobile / gallery / tools / internal/check 回归测试；
  全量 `go test ./...`、`go vet ./...`、`golangci-lint run`（0 issues）、`go run ./internal/check`、
  `apidiff`（ant-mobile 仅 4 个 Compatible additions）、`go test ./gallery -run TestGalleryBaselines`
  均通过；`samples/golden/` 的 Gallery 4 张基线**迁移**到 `samples/testdata/golden/`（覆盖该目录
  下的陈旧副本，blob 字节未变，`gallery/app_test.go` 与 manifest 已同步）；刷新受
  Collapse/Accordion 边框、TextArea rows 影响的逐示例截图基线（`display-14`、`input-17`、
  `native-06` 各 4 组合，共 12 张）。概览栅格（`home.go`）的改动不在像素基线覆盖内，
  仅由 `TestGalleryOverviewGridCompactFitsColumns` 结构性守卫。

### 最近一周全量审查修复（2026-12-21）

- ant-mobile：修复 DatePicker 越界年份改写、级联父列索引/取消回滚/OnChange、Input/SearchBar
  清空回调、Stepper NaN/Inf、Picker 越界索引、FormItem 标签关联与 `FormItemConfig.InvalidSignal`、
  CalendarToday/时区日边界、Button loading/表格/树选择/Checkbox 半选等无障碍语义、
  Dialog/Modal 窗口级命令式宿主与关闭回收、Popup 关闭图标、NoticeBar 定时器、Modal 长文滚动、
  InfiniteScroll 重试、Toast OnClose 等。
- ant：修复 Form/CheckboxGroup/Sidebar 在 `ui.Show`/`ui.Dynamic` 延迟构建的作用域、Button
  hover/pressed 前景、Table 选择列无障碍、Cascader/TreeSelect 重复 OnChange、Notification
  重开计时、v1 封装 locale、Popconfirm 辅助技术点击、`BadgeOverflow(0)` 等。
- habit-mobile：损坏状态备份、写盘失败回滚并提示、跨时区日历日期键（stateVersion 2）及 v1
  迁移、原生同步实际排入数、原生调用 single-flight、清空打卡保留 LastFired、LoadState 校验。
- gallery/samples/工具：Gallery 搜索滚动与移动端返回、状态矩阵 83/83 覆盖、示例加载/联动修复、
  Go 1.27.5 与 govulncheck、nightly 固定工具版本、静态文档页数、检查器测试等。

### 全仓审查修复（CI / 检查工具 / 多窗口 Toast / 文档基线）

- 依赖安全：`golang.org/x/net` 升至 **v0.64.0**（修复 GO-2026-7051/7052/6860，连带
  x/crypto v0.60.0、x/text v0.44.0）。Go 最低版本提高到 **1.27.5**（`go.mod` 与 CI matrix
  同步），修复 Go 1.27.3 标准库的 GO-2026-7038/7049/7051/7052/6859；`govulncheck` 在
  1.27.5 下 0 漏洞。
- `ant-mobile` 的 Toast 视口与 MobileToken 主题注册表改用弱引用键并顺带清理死条目，
  消除多窗口/反复建主题时的注册表只增不减。

- 修复 `db99e4b` 编码损坏导致失效的三个 GitHub Actions 工作流
  （`.github/workflows/{ci,preview,release}.yml`）：恢复合法 UTF-8 与原换行，
  MyGo CLI 版本统一到 `v1.0.0-beta.14`，`actionlint` 校验通过。
- CI：竞态检测纳入 `./ant-mobile/...`；覆盖率口径加入 `ant-mobile` 单测
  （实测约 88.2%），门槛由 90 调整为 86 并同步注释。
- 取消跟踪内部代理记忆目录 `.workbuddy/`（保留本地文件）并加入 `.gitignore`。
- `ant-mobile`：Toast 视口安装由进程级布尔改为按窗口（`ui.Context`）幂等记录，
  修复多窗口 / 多 Tester 下仅第一个窗口安装 antd-mobile 视口的问题。
- `internal/check`：裸颜色检查改为按方法名匹配，不再漏检 `s.RGB` / `s.Hex`
  等别名调用；`ant-mobile` 组件中的 36 处固定视觉基准色（遮罩 / 阴影 / 骨架 /
  上传遮罩等）集中到 `cssbase.go`（`overlayBlack` / `darken` 等），豁免清单登记
  `cssbase.go`。
- 文档：`AGENTS.md`、`README*.md`、`CONTRIBUTING.md`、`docs/guides/faq.md`、
  `docs/design/*` 等当前基线由 `v1.0.0-beta.13` 同步为 `v1.0.0-beta.14`
  （历史 tag / 迁移器说明保留原版本）；移除 `ant-mobile/tabs.go` 冗余 `_ = sp`。

### 桌面端 antd 6 / 移动端 antd-mobile 5 交互状态与动效对齐

- **桌面端（antd 6.7.2）**：新增 `internal/motion.go`（精确 CSS/antd 缓动与
  100/200/300ms 动画）；Popover/Popconfirm/ContextMenu 等浮层 `zoom-big` 200ms、
  Select/Dropdown/Cascader/TreeSelect/组合框 `slide-up` 200ms、Tooltip
  `zoom-big-fast` 100ms；Button/Input/Select 200ms 颜色/阴影过渡；
  Checkbox/Radio 勾选图标 200ms `EaseOutBack` 弹出与颜色过渡、Switch 200ms
  ease-in-out、Tabs 页签 300ms 颜色过渡 + 线型页签全局墨条 300ms 滑动、Alert
  关闭 300ms 收起淡出、Modal/Drawer 遮罩淡入 + 面板 300ms 入退场、
  Pagination/Tag/Pagination 箭头 200ms 交互过渡。
- **移动端（antd-mobile 5.43.0）**：PullToRefresh 接入真实下拉手势与刷新文案；
  FloatingBubble 改为默认纵向拖动 / 窗口边界 / 可选磁吸 + spring 与 opacity 过渡
  （新增 `FloatingBubbleAxis/Magnetic/Offset/OnOffsetChange`）；FloatingPanel
  spring 高度动画 + 速度惯性 + `FloatingPanelInertiaFactor`；Collapse 高度 spring
  展开收起；Tabs 墨条 spring 滑动 + 自动滚动居中 + 30px 渐变遮罩 + ←/→ 键切换；
  CapsuleTabs/JumboTabs 自动滚动与遮罩；Segmented thumb 0.3s 品牌曲线平移；
  Input/SearchBar 清除按钮不可聚焦保持输入焦点 + 按压 Weak 色，SearchBar 清除
  按 onlyShowClearWhenFocus；Dropdown 遮罩淡入 + 面板弹簧滑入；PasscodeInput
  聚焦描边光晕 / 光标闪烁 / `PasscodeError` 抖动；VirtualInput 聚焦光标与清除
  显隐；ImageViewer 轻点关闭 + 遮罩淡入；InfiniteScroll threshold 250；
  ToastDuration(0) 常驻；Button opacity 150ms；各进度 / 评分 / 骨架动效曲线按 CSS。
- 同步更新 `docs/design/11-antd-audit.md` §7 与 `docs/design/16-mobile.md` §12.7
  的逐控件交互/动效复核记录及 API 基线。
- 复核修正：`SearchBar` 清除按钮恢复 antd-mobile 默认（有内容即显示，新增
  `SearchBarClearable` / `SearchBarOnlyShowClearWhenFocus`）；`Dropdown` 面板经
  `ui.AttachTo` 定位到锚点下方并自动翻面；`SwipeAction` 展开时点击内容只收起并
  拦截内容点击；`NoticeBar` 默认开启超宽跑马灯（`NoticeBarScroll(false)` 可关）；
  `FloatingBubble` 松手拖动不误触发点击且拖动中持续回调偏移；`IndexBar` 拖动
  松手不被点击覆盖；`ImageViewer` 单击延迟区分双击缩放；`CenterPopup` 裁切圆角；
  `Switch` 加载弧主题色与文字位移改用 `LivePose` 动画。

### 像素级 / 交互级对齐 antd-mobile v5.43.0

- 以 antd-mobile v5.43.0 CSS / JS 真源逐控件校准几何、颜色、状态与过渡：
  Form/List/Collapse（List 行结构与 1px 边、label 6.8em、必填星号、footer 20/12）、
  Checkbox/Radio（主色圆底 + 原生 Check/Indeterminate SVG、禁用样式）、
  Switch（51×31、把手阴影/位移与 200ms 过渡、轨道文字、loading 旋转弧）、
  Rate（原生星形 SVG 31.2×30、半星裁切与拖动、默认可清除、新增 `RateFloat`）、
  Slider（自绘 3px 轨道 + 28px 白圆 thumb + 三竖条图标、默认 step 1）、
  Stepper（100×28 无边框、FillContent 格、2px 中隔、焦点/失焦格式化）、
  Input/TextArea/SearchBar（清除显隐、取消按钮 17px、聚焦描边/占位色）、
  Selector（重写为 antd 小卡片 + 右下勾选三角，新增 `SelectorMulti`，默认流式 / 网格）、
  Segmented（圆角 2、28px 行高、三层阴影 0.3s 过渡）、Tabs/CapsuleTabs/JumboTabs/SideBar/
  IndexBar/PageIndicator（antd 几何与选中态）、Mask/Popup/CenterPopup（55% 遮罩、
  四向弹簧滑入、缩放/淡入动画、默认不点遮罩关闭）、Dialog/Modal（内容并入 CenterPopup
  卡片，标题/正文/按钮 45px 与 49px 规格）、ActionSheet（Popup 弹簧上滑 + 8px 顶部圆角 +
  SafeArea）、Toast（黑 70% 圆角 8、36px 图标 / 48px 加载圈、20%/80% 定位）、NoticeBar
  （默认 Weak 底白字 40px）、Empty/ErrorBlock（嵌入 antd 原形 SVG 插图）、Result、
  Skeleton（45%/18/65% 与 1.4s 扫光）、Steps（8px 状态圆点）、Card/Badge/Tag/Divider/
  Image/ProgressBar/ProgressCircle/Popover（默认浅色，新增 `PopoverDark`）/FloatingPanel/
  ImageUploader/NumberKeyboard/PasscodeInput/VirtualInput/SwipeAction 等。
- 新增 `FormVertical`、`SwitchCheckedText` / `SwitchUncheckedText`、`NoticeBarWrap`、
  `CascaderViewWith`（保留原 `CascaderView` 签名）等兼容 API；样式铁律把组件级 CSS
  像素基准集中登记到 `ant-mobile/cssbase.go`。
- 同步更新 `docs/design/16-mobile.md` §12.6 与 `api/ant-mobile.txt`。
- 全控件复核补漏：Footer/WaterMark（-22°、24×48 gap、120×64 tile、黑 15%）/
  Ellipsis/Avatar/Button/Image（默认 `fit=fill`，新增 `ImageFitFill`）按 antd 默认值
  修正；DialogAlert 单按钮、Modal 正文下边距、ActionSheet 默认无取消区且
  `closeOnAction=false`（新增选项）、NoticeBar 跑马灯（2s/50px/s）与 `NoticeBarOnClose`、
  NumberKeyboard 键区（0 占 2/3 + extra，退格/确认列 48/144）、ImageUploader 上传
  遮罩文案、PasscodeInput 默认密码点/分隔线、SwipeAction 默认 Light 底色、Popover
  默认浅色+阴影、ProgressCircle 0.35s 过渡、SpinLoading 0.8s 旋转 + 1.2s 呼吸、
  Skeleton margin 折叠等效、List/CheckList/Form 文本与箭头细节；Cascader 弹层高度
  裁切修复。
- 复核修正：`DialogAlert` 现在真正只渲染确认按钮（`hideCancel` 生效）；`CenterPopup`
  右上关闭图标可关闭弹层；`CheckList` 对勾作为行尾 extra 右对齐且始终预留 12px
  左间距，禁用仅淡化内容子项；`Selector` 网格末行用占位补齐（列宽与固定列数一致）；
  `Avatar` 修复默认圆角被零值覆盖成直角的问题（默认 4px）；`Button` 无边框样式高度
  按 `border-width=0` 计算；示例 Popup/CenterPopup 补关闭图标与点遮罩关闭。

### 新增 / 修复（移动端 ant-mobile 控件补全）

- **按 `docs/design/16-mobile.md` §6 清单补全移动端控件与真实交互**：
  - 新增 `Card`、`Ellipsis`（可展开收起）、`ScrollMask`、`SpinLoading` / `Loading`、
    `DotLoading`、`Popover`、`Image`、`CheckboxGroup`、`Calendar`、`CascaderView`、
    `CascadePicker`、`CenterPopup` 导出；`inventory_test.go` 新增导出符号存在性校验。
  - `Picker` / `PickerView` 支持多列；`CascadePickerView` 支持任意深度联动；
    `Cascader` / `CascadePicker` 确定回调返回完整路径；`TreeSelect` 支持多选。
  - `Stepper` 换肤为 antd-mobile「− 数值 +」并可输入；`NumberKeyboard` 补右侧竖排
    退格 / 确认列与自定义键；`Swiper` 接 `mobile.PageView` 手势与自动播放 / 循环；
    `SwipeAction` 接 `mobile.SwipeRow` 真实横滑；`WaterMark` 支持旋转；`IndexBar`
    支持按下滑动定位与索引气泡；`FloatingPanel` / `FloatingBubble` 支持拖拽吸附；
    `InfiniteScroll` 经 `InView` 触底并支持加载中 / 失败重试 / 没有更多三态；
    `ImageViewer` 接 `PageView` 与 `Zoomable` 捏合缩放；`CenterPopup` 居中卡片布局修正。
  - 补齐单元测试（含触摸手势）与 `samples/mobile` 示例；更新 `api/ant-mobile.txt`。
  - 复盘修正：IndexBar 单击 onSelect 只触发一次；SwipeAction 默认底色取主题主色；
    Popover 四向箭头贴边；Card 页脚仅顶部分隔线；CalendarPicker 标题生效。
  - 二次复查修正：PasscodeInput 改用 `ui.OneTimeCodeInput` 支持聚焦与键盘输入；
    FormOnSubmit 底部按钮点击生效；List/Form/Selector/Collapse/ActionSheet/Tabs/TabBar
    分隔线改为单边 1px；Popover 支持 Esc 关闭；TreeSelect 子级缩进。
  - 三轮补全：Calendar 改为自建月视图并新增 `CalendarRange` 区间选择、
    `CalendarMinDate` / `CalendarMaxDate` 与月份切换（`Locale` 新增日历文案字段）；
    InfiniteScroll 新增 `InfiniteScrollHasMoreSignal` 信号驱动三态；
    TreeSelect 新增 `TreeSelectOnCheck` 区分勾选 / 取消回调。

## [2.0.0-rc.2] - 2026-12-18

### 修复（模块可下载性）

- **修复 `v2.0.0-rc.1` 无法经 Go 模块代理下载**：`v2.0.0-rc.1` tag 指向的提交仍含 1412 张
  中文 / 全角标点文件名的逐示例截图基线，Go 模块 zip 规则拒绝非 ASCII 路径
  （`malformed file path ... invalid char`），`proxy.golang.org` 与 `goproxy.cn` 打包均
  返回 404。当前 `main` 已将基线文件名改为 ASCII（`internal/golden.ControlFile`），并
  在 `.gitattributes` 将 `samples/testdata` 标为 `export-ignore`；以当前 `main` 重新发布
  **`v2.0.0-rc.2`** 预发布标签，`go get github.com/lishuangquan1987/mygo-antdesign/v2/ant@v2.0.0-rc.2`
  可正常经模块代理下载。`v2.0.0-rc.1` 保留为历史标签，不再修复。
- 其他收录自 `v2.0.0-rc.1` 之后的控件、Gallery 与文档修复（见下方各节）。

### 变更（仓库与发布）

- **`next/v2` 合并入 `main`**（2026-12-17），`main` 成为 v2 主线，`release/v1` 为冻结的
  v1 legacy 维护分支；远端 `next/v2` 删除，CI push 触发分支收敛为 `main` 与 `release/v1`。
- **v2 首个发布标签改为 `v2.0.0-rc.1`（预发布）**：当前 `go.mod` 仍依赖
  `github.com/egoist/mygo v1.0.0-beta.13`，正式版 `v2.0.0` 待 MyGo v1.0.0 发布后升级依赖并
  重跑全量视觉回归再打；预发布 tag 也不会被 `go get .../v2@latest` 误选为稳定版。
- **发布 workflow 双线隔离**：`release.yml` 所有任务限定 `v2.*` tag，误为 v1 tag 建
  GitHub Release 不会构建/发布任何产物，也就不会覆盖 v2 的 Pages、Homebrew、Scoop。
- **在线预览区分 v1 / v2**：根路径 `/` 恒为 v2 主线，v1 旧版预览归档到 `/v1/`——
  每次 v2 发布时从最新 `v1.x.y` tag 用 v1 源码与 mygo v0.11.1 构建只读快照（含
  `/v1/controls/` 静态文档，脚本见 `tools/pages/v1_archive.py`）；两个加载页分别标注
  `v2 · v…` / `v1 旧版 · v…` 并提供互跳链接。
- README、ADR 0004 与 `docs/design/01/06/15` 同步合并后的分支 / 标签 / 预览状态。

### 新增（MyGo 1.x 全面对齐）

- **补齐 MyGo v1.0 新增控件的封装与示例**（对照 `mygo v1.0.0-beta.13` 导出面）：
  - `ant.DateRangeInput`：原生单框 + 双月范围日历，复用 `ControlOption`（Size / Disabled /
    OnChange / AriaLabel / Invalid / Warning）。
  - `ant.RangeCalendar`：常驻范围日历，`RangeCalendarMonths`、`RangeCalendarOnChoose`。
  - `ant.OneTimeCodeInput`：验证码方格，`OneTimeCodeLength` / `Groups` / `Masked` /
    `Alphanumeric` / `Accept` / `OnComplete` / `OnSubmit` / `AriaLabel` / `Disabled`。
  - `ant.ShortcutRecorder`：快捷键录制，`Placeholder` / `AriaLabel` / `Validate` /
    `OnRecording`。
  - `ant.PreviewCard`：悬停 / 聚焦延迟弹出的预览卡片，`Open` / `Delay` / `CloseDelay` /
    `Placement`，面板采用 antd 浮层外观。
  - 每个控件均有 godoc、单元测试、Gallery 独立页与 4 组合截图基线（控件页 100 → 105、
    示例 354 → 361、基线 1416 → 1444、构造函数 139 → 144）；`docs/design/02` / `10` /
    `15` 与 README 同步更新。
- **生产健壮性加固**：`Locale` 改原子指针替换；`QRCode` 位图缓存加 64 条 FIFO 上限；
  `SpaceCompact` 构建期状态改原子读写。

### 工程化与 CI（2026-12-17 审查优化）

- **发布站点模板化**：`release.yml` 内联的加载页 HTML（曾硬编码「100 个控件页」）与
  base64 python 补丁抽取为 `tools/pages`（`index.html.tmpl` + Go 命令）：控件页数 /
  示例数从注册表注入（Web/WASM 口径 86 页 / 337 示例，桌面口径 105 页 / 361 示例），
  wasm gzip 与体积预算（7 MiB）一并校验；示例分组注册统一收拢到 `samples/alldemos`，
  native 分组由 `alldemos_desktop.go` / `alldemos_web.go`（`js && wasm`）按平台自动排除。
- **文档口径修正**：README 的「100 documented control pages」「planned v2.0 will target
  MyGo v1.0」、AGENTS.md 与 `docs/design/06` 中残留的 MyGo v0.11.1 口径均改为 v2 现状；
  `tools/docsite` 守卫新增发布页计数不得硬编码的检查（覆盖 workflow 与模板）。
- **CI 稳定性**：macOS 视觉回归移入新增的 `nightly.yml`（定时 + 手动），主 CI 只跑
  ubuntu 视觉回归，避免 macOS runner 排队把 main 标红；Windows / macOS 任务从
  build + vet 升级为额外跑 `go test ./ant ./internal`；覆盖率步骤加 90% 下限门禁；
  `nightly.yml` 附带 benchstat 趋势对比（与上次产物）与 govulncheck 漏洞扫描。
- **预览通道**：新增 `preview.yml`，`main` push / PR 构建 Web/WASM 站点（含静态文档）
  作为 Actions artifact（`gallery-preview-web`，保留 14 天），并新增 `make web` 本地复现。
- **MyGo 版本一致性检查**：`internal/check` 新增 `checkMygoVersion`，校验 Makefile
  的 `MYGO_VERSION` 与各 workflow 的 `cmd/mygo@v...` 和 `go.mod` 一致（v1 归档固定
  v0.11.1 的行豁免）；`docs/design/15` 补升级 MyGo 依赖的检查清单。
- **主题切换评估**：`docs/design/04` 记录 v2 保留模式下整树重建的原因与「全面动态主题」
  列入 2.x 的结论。
- **v1 回流**：`release/v1` 同步 CI 稳定性修复（`69b7426`：macOS 视觉回归移入 nightly）。
- **测试补强**：`tablePageWindow` 各形态、`inputStatusColor`/构建期校验态分支、Steps
  点击与副标题/详情及竖向/点状/小号布局、Cascader Esc 关闭与 AllowClear、TreeSelect
  清空/禁用/未知 key、构建期全局状态的并行契约（`ui.TakeTurn`）、`tools/pages` 工具、
  `internal/check` 版本漂移检测。
- **Notification 能力补齐**：新增 `NotificationDuration`（到点自动关闭，默认常驻）与
  `NotificationAction`（底部操作按钮，点击先关闭再回调），示例与测试同步；仅剩 key
  就地更新仍由 `Notify` 承担。

### 修复（v2 收尾）

- **Gallery 示例覆盖补齐**：`Tree` 页新增「受控展开集合」示例（`TreeExpanded` 绑定
  `ui.Set[string]`，按钮增删分支并显示已展开数量），覆盖守卫唯一待补白名单清零；
  示例片段 353 → 354、逐示例基线 1412 → 1416（4 张新基线）。
- **`FormItem` 校验错误描边实时跟随**：配合 `FormItemValue` / `FormItemRules` /
  `FormItemDepends` 时，子控件（TextInput / TextArea / NumberInput / Select /
  SelectMulti / Cascader / TreeSelect / DatePicker / ColorPicker / 大文本缓冲输入）
  的校验错误描边随信号即时出现与消失（此前错误文案实时刷新、描边停留在创建时快照）；
  新增 `TestFormItemInvalidBorderReactive` 回归测试。
- **v1.0.2 维护标签**：`release/v1` 反向移植 ASCII 截图基线命名与跨平台视觉容差并打
  `v1.0.2`（tag-only，不建 GitHub Release）；修复 v1.0.1 无法经 Go 模块代理下载的问题。
- **修复 `go get .../v2` 无法通过模块代理下载**：`samples/testdata/golden/controls/`
  下 1412 张逐示例截图基线原文件名含中文与全角标点（`、（）`），Go 模块 zip 规则拒绝
  非 ASCII 路径（`malformed file path ... invalid char`），v1.0.1 与 v2.0.0-rc.1 都因此
  无法被 `proxy.golang.org` 打包。现改为 ASCII 文件名
  `<分组 ASCII 标识>-<示例序号>-<组合>.png`（`internal/golden.ControlFile`，测试与
  `tools/docsite` 共用）；`internal/check` 新增模块路径守卫，禁止再引入非 ASCII 文件名。
- **修复 CI 视觉回归跨平台误报**：逐示例画布按内容自适应高度，Linux / macOS 字体度量
  会让部分示例高度差 8–72px，原比对直接判「尺寸不同」。`internal/golden` 新增
  `CrossPlatformAutoHeight`（固定宽度、允许高度差 ≤128px，超出区域按画布底色补齐后
  计入像素占比），逐示例测试启用；`Exact` 与固定尺寸的 Gallery 比对语义不变。
- **修复 `samples/typography` 的「固定底部」持续请求帧失败**：吸底元素在滚动容器内
  首帧后可能需要一次布局收敛（非持续动画），测试改为允许一帧收敛后再判定。
- **`ModalOnCancel` 不再被程序化 `open.Set(false)` 触发**：Modal 用内部代理信号驱动
  `DialogBase`，区分用户取消（取消 / 关闭按钮、遮罩、Esc）与受控关闭；新增回归测试。
- **MyGo 1.x 合规**：`mygo vet .` 由 351 项降至 **0 项**——
  - 示例与控件里一次性读取 `c.Theme()` / `c.Preferences()` 的视图主体统一标记为
    `ui.Untrack(...)`（视图只运行一次，主题切换由 `ant.Apply` + `DynamicOn` 重建）；
  - `samples/table` 不再在视图主体 `chosen.Add(0)`，改用 `ui.NewSet(0)`；
  - `samples/native` 的返回 / 前进示例改为信号绑定读取 `rt.Location()`，点击后位置
    文本实时更新（此前只读一次）。
  - CI 与 `make mygo-vet` 增加 `mygo vet .` 门禁。
- **CI 单元测试任务安装中文字体**：`gallery` 的窄屏工具条 / 输入框文字墨迹断言依赖
  中文字体度量，Ubuntu runner 默认缺少 `fonts-noto-cjk`，导致 `TestNarrowToolsCompact`
  与 `TestPageSwitchKeepsInputTextInFrame` 失败；与视觉回归任务统一安装。

## [2.0.0-rc.1] - 2026-12-17

> 首个预发布：基于 `github.com/egoist/mygo v1.0.0-beta.13`；MyGo v1.0.0 正式版发布后升级
> 依赖、重跑全量视觉回归并发布正式版 `v2.0.0`。

### 迁移（MyGo 1.0 保留模式 + 信号）

- **`next/v2` 成为独立主版本，模块路径切换为
  `github.com/lishuangquan1987/mygo-antdesign/v2`**；v1.x 继续留在 `release/v1`
  （模块路径 `github.com/lishuangquan1987/mygo-antdesign`，依赖 MyGo **v0.11.1**），
  两条线不能混进同一个二进制。Go 只允许 v2+ 带 `/vN` 主版本后缀，v1 没有 `/v1` 路径
  （`/v1` 会被 Go 判为非法模块 / 版本组合），所以两条线的标准路径就是无后缀的 v1 与
  `/v2` 的 v2。选择依据见
  [ADR 0004](docs/decisions/0004-v2-dual-track-mygo-1.md) 与 README 顶部的
  「Two release lines」/「v1.x / v2.x 双线」。
- 依赖升级为 **`github.com/egoist/mygo v1.0.0-beta.13`**（MyGo 1.x 预发布；正式
  v1.0.0 发布后可升级并重跑视觉回归）。使用官方 `mygo migrate-ui` 完成机械改写
  （上游 `Theme.Space(n)` 与 `ant.Space` 同名的工具 bug 以修补后的临时工具副本
  绕过，不改 MyGo 依赖源码；过程见 [docs/design/15](docs/design/15-v2-migration.md)）。
- **`ant` 全量 API 改写为保留模式**：构造函数不再接收 `c *ui.Context`；
  有状态绑定由 `*T` 改为 `*ui.Signal[T]`（切片用 `ui.NewSignalFunc`，多选用
  `ui.NewSet`）；`open` 等布尔状态为 `*ui.Signal[bool]`；事件走 `OnClick` /
  `OnChange` / `OnSubmit` 回调；样式改 `el.Style(s.X(...))` 与状态属性
  （`s.Hover` / `s.Pressed` / `s.Disabled` / `s.FocusWithin`）；内部状态用
  `ui.NewSignal` 替代 `ui.Local` 与每帧轮询。
- **数据驱动控件**：`List` 改为泛型 `List[T,K,V](items, key, row, opts...)
  *ui.ListElement[T,K]`（`ListSelected(*ui.Signal[K])` / `ListSelection(*ui.Set[K])`）；
  `Table` 保留数据参数与 `TableCurrent(*ui.Signal[int])`、`TableSelection(*ui.Set[int])`、
  `TableSelectionOf(*ui.Set[string])`；`Tree` 新增 `TreeExpanded(*ui.Set[string])`，
  `TreeSelected`/`TreeAllExpanded` 改收信号；`GridView` 改泛型数据驱动；
  `Upload` 收 `*ui.Signal[[]UploadFile]`；`Transfer` 右列收 `*ui.Signal[[]string]`。
  `Modal`/`Drawer`/`Popover`/`Notification`/`Tour`/`Confirm`/`FindBar` 的 `open` 改收信号。
- **v2 行为调整**（逐项见 [docs/design/15](docs/design/15-v2-migration.md) §3.1）：
  选择/输入类 `AllowClear` 有值即显示清除按钮（不再悬停/聚焦门控，触屏可用）；
  `OnChange` 只在值真正变化时触发；`FormItem` 错误/帮助文案实时更新（子控件描边
  在后续修复中已改为实时跟随）；`Breadcrumbs` 的 `Href` 走 `c.OpenURL`
  （`c.Router()` 已移除），站内跳转由调用方 router 在 `OnClick` 处理；
  `ModalOnCancel` 只在用户取消（按钮 / 遮罩 / Esc）时触发；`Carousel` 箭头贴齐内缘、
  自动播放用 `c.After`；`SkeletonActive` 在 v2 Tester 下真正持续呼吸。
- **主题**：`ant.Apply(token)` / `ant.Sub(token)` 不再收 `c`；视图只运行一次，
  启动时在视图内 `ant.Apply(ant.Light())`；运行时切换亮暗/密度/品牌色/字号需在
  事件回调再次 `ant.Apply` 并重建依赖样式的子树（Gallery 用主题修订信号 +
  `ui.DynamicOn` 重建，详见 README 的 v2 使用节与迁移台账）。控件颜色/间距仍走
  主题与 `internal` helper，不新增裸色/裸间距。
- **`ant` 测试全量迁移**：33 个测试文件改用信号与 MyGo 1.0 `ui.Tester` API
  （`ClickAt(ui.Point)` / `MoveTo` / `Press` / `Advance` / `FrameRequested` 等）；
  AllowClear 恒显、Segmented 仅变化回调、骨架持续动画等按 v2 语义更新断言；
  `go test ./ant` 全绿。
- **samples / Gallery / 文档**：14 个示例分组的 `demo.go` 全部迁移（`View` 为 `func()`，
  `TODO(mygo 1.0)` 为 0，示例内容与 tag 保留）；Gallery 状态信号化、主题切换重建根视图、
  窄屏/代码展开/搜索/复制等交互保持；`quickStart`、教程 01、README Quick start /
  Install / Theming 改为 v2 用法并明确 v1.x 对照。`samples/button`、`samples/typography`、
  `tools/docsite`、`docs/tutorial`、`internal` 测试与 Gallery 非基线测试通过。
- **视觉基线 v2 重生成**：`samples/testdata/golden/controls` 1412 张（353 示例×4 组合，
  两次独立渲染逐字节一致后替换；RemoteImage 基线改由本地 httptest 固定图，消除外网
  时序漂移）；`samples/golden` 4 张 Gallery 基线与 `docs/images` 截图同步更新。
  相比 v1：修复 Alert/Tour/Notification/FindBar 的 `ui.Show` 父级挂载、Pagination
  快跳最小宽度、小档输入描边、SelectMulti 禁用观感、Drawer 4px 外距、List 行
  `RowStyle` 被 `SelectionColor` 重置等回归，其余差异为 MyGo 1.0 原生控件/渲染
  变化与有意行为调整（归类见 [docs/design/15](docs/design/15-v2-migration.md) §3.2）。
- **API 基线**：`api/ant.txt`、`api/internal.txt` 已按 v2 导出面重新生成（`apidiff`
  固定版本同 Makefile）；v1.x 的 API 兼容基线保留在 `release/v1`。
- **README**：新增「Two release lines」/「v1.x / v2.x 双线」对照表，详细说明
  v1.x（MyGo v0.11.1，立即模式）与 v2.x（MyGo v1.x，保留模式+信号）的导入路径、
  依赖版本、状态/事件/样式写法与已知行为差异；Quick start/Install/Theming 更新为 v2；
  `docs/tutorial/01-getting-started.md` 全文改 v2 并保留 v1.x 对照小节。
- **发布模型（方案 A）**：合并后 `main` / v2.x 是唯一正常发布主线（GitHub Release、
  Pages、Homebrew/Scoop、预构建安装包只发 v2.x）；`release/v1` 冻结为 legacy 维护线，
  v1 关键 bug 修复通过**仅打 git tag `v1.x.y`、不创建 GitHub Release** 交付。Go module
  按 tag 解析，`go get .../ant@latest` 仍能拿到最新 v1 tag；只有分支提交没有 tag 不会被
  `@latest` 拉取，已固定旧版本需显式升级。详见 [docs/design/15 §3.4](docs/design/15-v2-migration.md)
  与 [ADR 0004](docs/decisions/0004-v2-dual-track-mygo-1.md) 决策 3/5。

### 已知限制（v2.0.0-rc.1）

- 依赖 MyGo v1.0 预发布版 `v1.0.0-beta.13`；MyGo 正式版发布后需升级并重跑视觉回归。
- 控件 `options / groups / nodes / suggestions` 等切片参数为创建时静态数据（需刷新用
  `ui.Dynamic`）；动态选项（信号）列为后续增强。
- `FormItem` 子控件 `Invalid` 描边在 v2.0.0-rc.1 时未随校验结果响应式更新（已修复）；`FindBar` 为自绘 ant 外观；
  `GridView` 收缩旧 `GridState` 选择/滚动能力（用原生
  `ui.GridView().Select/SelectMany/ScrollTo`）。
- 主题/密度/字号/品牌色运行时切换需要重建（Gallery 已封装；应用可直接 `ant.Apply` +
  `ui.DynamicOn`，或事件里重新构建视图）。

## [1.0.1] - 2026-12-16

### 修复（v1.0.1）

- **Markdown 示例的 emoji 基线跨机器不稳定**：「Markdown 语法扩展」示例用系统 emoji
  字体渲染 `✅`，不同 Windows 机器的 Segoe UI Emoji 字体会产出不同字形（白边绿底方框 vs
  彩色勾选），导致 4 张逐示例基线在基线平台也会失配。示例表格状态改用稳定文字「完成」，
  并重生成 4 张基线（此前 v1.0.0 的基线提交在本地也复现不一致）。
- **清理 148 个孤儿截图基线**：`samples/testdata/golden/controls/` 里残留着
  「输入框」分组序号整体后移前的 37 个旧标题 × 4 组合文件（如 `输入框-20-时间禁用`、
  `输入框-44-数字带单位` 等）；它们不被任何示例引用。已按当前注册表实际渲染出的
  文件名集合删除，基线目录从 1560 张回到 **1412 张（353 示例 × 4 组合）**。
  文档中误写的 1560 / 352 同步改为 1412 / 353。
- **发版文档口径对齐**：`docs/design/06`、`07` 的 Go 版本 1.27.4 → 1.27.3、版本状态
  改为 v1.0.0 已发布（2026-12-16）、过期「尚未实现」说明修正。

## [1.0.0] - 2026-12-16

### 新增（wasm 窄屏适配）

- Gallery 编译为 wasm 后在窄于 768px（antd `md` 断点）的浏览器窗口自动切换
  到手机布局：隐藏固定侧栏，顶栏汉堡按钮唤出 `ant.Drawer` 承载导航（点项自动
  关闭）；工具条在窄屏改为每组独占一行；总览卡片不再预留侧栏宽度。桌面因
  `MinWidth=960` 永远走原布局，视觉零变化。详见 `docs/design/07-samples-gallery.md` §12。
- 窄屏下超宽示例（Transfer 双栏、宽表格等固有宽度超出屏宽的内容）不再被卡片
  右缘裁切：示例预览套双向滚动容器（antd 文档 demo 预览区同为 overflow: auto），
  手指左右拖动可见全部内容；竖向拖动仍由页面滚动接管；滚动位置按页保存。
- 总览卡片点击进入控件页时同步 wasm 深链的 URL hash（此前分享链接落在总览）。

### 优化（Gallery 手机端体验）

- **触控目标全部达标**（Apple HIG / Material 44px 标准）：汉堡按钮 44×44；
  抽屉导航项 44px、分类头 36px（仅触屏抽屉，桌面侧栏不变）；工具条分段
  控件 Large 档（36px）；品牌色色板 20→36px 且间距拉开；卡片操作按钮
  24→32px。此前 20–28px 的目标在手机上几乎点不中。
- **总览页两列卡片**：窄屏列宽下限 210→160px 走两列、卡片高度 120→72px
  （宽屏不变）。此前单列 120px 高，7 张「通用」卡片就占满一整屏。
- **亮暗切换收进顶栏**：手机上最常用的操作一键直达，同时工具条纵向占用从
  每组一行（约 265px）压缩到两行（约 100px），首屏多出约 150px 展示内容。
- **安全区**：窄屏根容器读取 `c.SafeArea()` 做内边距，内容不再被刘海 /
  状态栏（顶）与手势条（底）遮挡。
- **卡片内边距收紧**：窄屏把标题区 / 预览区 / 操作条 / 代码区 / 总览页的
  水平内边距从 32px 收紧到 16px，预览视口宽度多出 32px。
- **浏览器返回键 / 返回手势可用**：新增 `hashchange` 监听（`watchHashPage`
  + `applyHashPage`），手机上返回手势、桌面返回键切换控件页立即生效。此前
  返回只改 URL hash、界面不动，看起来「没反应」；深链 `#/页名` 首帧直达不受影响。
- 新增 5 个回归测试：触控目标尺寸阈值（44/36/32px）、顶栏亮暗切换、
  工具条两行紧凑排布、卡片内边距收紧、hash 页名解析（合法 / 未知 / 未变化）。
- 已在真实浏览器以 390×844 视口核对：总览两列卡片、内容页两行工具条、
  Transfer 横向滚动、`#/Table` 深链与 hash 切换均正确，右内缘无裁切。

### 修复（触屏与键盘可达性）

- `AllowClear` 的清除按钮不再依赖悬停：输入类（TextInput / TextArea /
  NumberInput / 大文本缓冲输入）有值即显示（对齐 antd 6.7.2 genAllowClearStyle，
  本就没有悬停门控）；选择类（Select / SelectMulti / SelectSearch / Combobox /
  Autocomplete / Cascader / TreeSelect）改为「悬停或持有焦点或设备不能悬停」
  三条件之一（对齐 antd Select 样式的 `&:hover, &:focus-within` +
  `@media(hover:none)`）。此前手机（触屏无悬停态）上清除按钮永远无法出现，
  键盘 Tab 聚焦时也不显示。新增 `ant/allowclear_test.go` 三个回归测试。

### 新增（第九轮 API 终检，打 tag 前）

- `PresetMagenta` / `ColorMagenta`：官方洋红色板（`generate("#EB2F96")` 亮暗
  两套，先用官方算法逐值验证既有色板后同法生成）；`TagMagenta` 从「紫 + 红」
  混色近似改为官方色板。`ButtonColorKind` 补齐 antd 6.7.2 Button color 枚举
  中的 magenta（其余 9 个取值因本库色板未收录暂不导出，godoc 已注明）。
- godoc 示例守卫 `TestGodocExamplesRun`：解析 example_test.go，断言每个
  Example 的函数体内带 `// Output:` 注释（go/doc 识别的正是这个位置）。

### 变更（破坏性）

- **`SplitSize(*float32)` → `SplitSizeDIP(*float32)`**：分隔面板首栏尺寸是裸
  DIP，按 R5 补 `DIP` 后缀（同 `AffixTopDIP` / `IconSizeDIP`）；初始值改用
  主题单位（50 / 25 单位），紧凑密度下自动缩小。台账见
  `docs/design/14-api-review-1.0.md` §5.15。

### 修复

- Gallery 两个独立的步骤条示例（当前步状态 / 条目状态）此前共用同一个
  `ui.Local` 状态键，点击其中一个会同步改动另一个的当前步；已改用各自的键。
  同时新增 `TestUncontrolledStateIsolation`，固化「库内自管状态在多实例间隔离」这一契约。

### 变更（破坏性，API 易用性第七轮）

- **`PaginationPageSize(*int)` → `PaginationPageSize(n int)`**：每页条数改为调用方
  只给初值、之后由控件自己保存（与 `TablePageSize` 同一约定），常规用法不再需要
  为页码大小声明一个状态变量。台账见 `docs/design/14-api-review-1.0.md` §5.13。

### 新增（API 易用性第七轮）

- `Title(c, s, level, opts ...TypographyOption)`：标题与 `Paragraph` 共用文本属性
  （`TextCopyable` / `TextEllipsis` / 语义色等，antd 的 Title 同样继承 Text 的属性）。
- `PopoverTitle(s)`：气泡标题（600 字重 + 1px 分隔线），不必在内容里手写加粗标题。
- `TagPreset(ant.PresetPurple)`：一行取色板预设色标签（`TagColor` 继续用于任意色值）。
- `BadgeDot(c, fn, opts ...BadgeOption)`：红点颜色可用 `BadgeColor` 覆盖（如「在线」
  用成功色）。
- `SidebarItem` 的 `id` 留空时回退 `label`（与 `AnchorItem.ID` / `TransferItem.Key` /
  `TreeNode.Key` 同一约定）。

### 变更（破坏性，冗余选项移除）

- **移除 `StepsError(i)`**：它只在「第 i 步恰好是当前步」时生效，等于
  `StepsStatus(ant.StepError)` 的一个更弱、更容易踩空的重复写法。步骤状态统一为
  两种表达——当前步用 `StepsStatus(...)`，任意一步用 `StepItem{Status: ...}`。
  台账见 `docs/design/14-api-review-1.0.md` §5.12。

### 补齐（共享选项不再被静默忽略）

以下选项此前传给对应控件会被静默忽略，现已生效（`ControlOption` 的「同一语义、
处处同名」承诺又少了 19 个例外）：

- `AriaLabel`：Link / Checkbox / CheckboxState / CheckboxGroup / Radio / Segmented /
  Toggle / ToggleGroup；并修复 ColorPanel（godoc 一直声明可用，实现漏接）。
- `AllowClear`：SelectSearch / Combobox / Autocomplete（悬停时出现清除按钮，
  SelectSearch 按 antd 以清除按钮替代下拉箭头）、TextInputBuffer / TextAreaBuffer。
- `Placeholder`：TokenField（显示在标签后的输入位）。
- `Invalid` / `Warning`：DateInput / TimeInput / DateRangePicker 显示语义色描边。
- `TablePageSize(n)` 单独传入即分页：页码默认由控件自己保存，不再要求与
  `TableCurrent` 成对使用（此前只传它会被静默忽略）。

### 新增

- `TagColor(ui.Color)`：自定义实底标签（antd `color` 传任意色值），预设色仍用
  `TagSuccess` / `TagPrimary` 等。

### 修复（Gallery）

- 两个写了却从未注册的示例片段（`timelinepending`、`stepperrange`）已清理；
  「指定出错步骤」示例改用 `StepItem.Status`；新增「日期校验态」示例；
  标签 / 标签输入 / 缓冲输入 / 表格分页 / 自定义候选示例展示上述新行为。
  适用矩阵与各控件 godoc 的生效范围声明已逐格对账。

### 变更（破坏性，打 tag 前可选参数降为 Option）

- **可选参数不再要求调用方提供，未指定即用默认值**（用户反馈：API 要对调用者
  简洁，特殊需求用 Option 定制；台账见 `docs/design/14-api-review-1.0.md` §5.11）：
  - `Slider(c, value, lo, hi, opts...)` → `Slider(c, value, opts...)`：取值区间默认
    0–100，用共享选项 `NumberRange(lo, hi)` 调整。
  - `Rating(c, value, max, opts...)` → `Rating(c, value, opts...)`：满分默认 5，
    用 `RatingMax(n)` 调整。
  - `Collapsible(c, label, open, fn)` → `Collapsible(c, label, fn, opts...)`；
    `AccordionItem(c, title, open, fn)` → `AccordionItem(c, title, fn, opts...)`：
    展开状态默认由控件自己保存，调用方不必再声明状态字段；初始展开用
    `CollapsibleDefaultOpen()`，需要程序控制时用 `CollapsibleOpen(*bool)`。
  - `SidebarSection(c, title, open, fn)` → `SidebarSection(c, title, fn, opts...)`：
    默认是不可折叠的分组（原 `open` 传 `nil` 的含义）；可折叠用
    `SidebarSectionCollapsible()`（状态由控件保存）或 `SidebarSectionOpen(*bool)`
    （受控）。
  - `Split` / `SplitVertical` / `SplitPercent` / `SplitVerticalPercent` 的位置指针
    从第二个位置参数移除：分隔条位置默认由控件自己保存；需要程序控制时用
    `SplitSizeDIP(*float32)`（尺寸，裸 DIP）或 `SplitRatio(*float32)`（百分比）绑定。
- **修复 `NumberStep` 对 Slider 不生效**：此前该选项被静默忽略（Gallery 的
  「固定步长」示例声称吸附但实际连续），现在取值按步长吸附。

### 变更（全量 API 终检：简洁性与可定制性）

- **数据条目 Key/ID 留空回退 Label**：`TransferItem.Key` 与 `AnchorItem.ID` 不再
  必填——`Transfer` / `Anchor` 入口把留空的 Key/ID 回退为 Label（不改调用方切片），
  与 `TreeNode.Key` / `CollapseItem.Key` / `ContextMenuItem.ID` / `TableColumn.ID`
  的既有约定对齐；最简用法 `ant.Anchor(c, active, []ant.AnchorItem{{Label: "介绍"}})`。
- **Modal 补齐 antd 可定制项**：新增 `ModalWidth(units)`（面板宽度，默认 130 单位
  = antd 520px，传大宽度不会被默认上限钳回）；新增 `ConfirmDanger()`（确认框的
  确定按钮转危险色，删除类操作用；与 `PopconfirmDanger()` 命名一致）。
  台账见 `docs/design/14-api-review-1.0.md` §5.10。
- 受视觉变化影响的 8 张逐示例基线（反馈-02 / 反馈-19）需在基线平台（Windows）
  `make baselines` 重新生成；非基线平台按 manifest 跳过比对。

### 变更（破坏性，打 tag 前提示类 API 一行化）

- **提示类构造函数的可选文案从位置参数降为 Option**（用户反馈：弹提示应一行
  调用，不应把细节暴露给调用者拼凑；台账见 `docs/design/14-api-review-1.0.md` §5.9）：
  - `Notify(c, title, description string, opts...)` → `Notify(c, title string, opts...)`，
    新增 `NotifyDescription(s)`；一行错误提示即 `ant.Notify(c, "这是一个错误", ant.NotifyType(ant.StatusError))`。
  - `Notification(c, open, title, description string, opts...)` → `Notification(c, open, title string, opts...)`，
    新增 `NotificationDescription(s)`。
  - `Confirm(c, open, title, message string, opts...)` → `Confirm(c, open, title string, opts...)`，
    新增 `ConfirmContent(s)`；只给标题即可弹出确认框。
  - 形态与 `Alert(c, title, opts...) + AlertDescription` 统一，符合 AGENTS.md 2.3
    「可选数据一律走 Option」公约。迁移：第二个文案参数包一层对应 `XxxDescription` /
    `ConfirmContent` 即可；samples、godoc 示例与迁移文档已同步，API 基线已重生成。

### 修复

- **Gallery 101 页逐页 1:1 视觉全检后的修正**（亮 / 暗 / 紧凑 / 窄窗口全覆盖截图，
  对照 antd 6.7.2 源码；台账见 `docs/design/14-api-review-1.0.md` §5.8）：
  - **Badge / BadgeDot** 改画在锚点的 DrawOver 里：此前走窗口级 Overlay，不随
    滚动容器裁剪，滚出视口的徽标会浮在粘性页头上、被边缘避让钳到视口底边叠在一起。
  - **行内表单**的各字段回到同一行（`FormItem` 的字段容器此前建在 inline 分支
    之前，空的 FillWidth 列把每个字段挤成独占一行并多出空行）。
  - **`SidebarItem`** 的选中 / 悬停底色不再越过右侧分割线。
  - 对照 antd 6.7.2 源码对齐：Table 表头内边距随尺寸档、空数据占位居中、带边框线
    色、表头分隔线、排序箭头；QRCode 白底黑码 + 面板样式 + 默认 160 + 整数模块位图；
    Anchor 连续轨道与标题色；Tree 选中文字色与胶囊；Steps 自定义图标、连接线取色
    （按下一步状态）与紧凑档 1px 连接线；Slider 刻度圆点与刻度文字；Rating 星距；
    NumberInput 步进按钮悬停 / 聚焦才显示；禁用态配色（Combobox / Autocomplete /
    SelectSearch / SearchInput / Toggle / Radio）；SelectMulti 标签尺寸与图标色；
    Card 头部高度与小号内边距；Collapse 族内容区顶边线与圆角 8；Descriptions 冒号 /
    标签色 / 线色 / 内边距；Tag 预设色；Pagination 选项间距与快跳宽度；Statistic
    前后缀字号；Spinner 纵向排布；Alert 带描述内边距；Upload 悬停显示移除、圆角与
    缩略图图标；Transfer 操作按钮状态、面板尺寸、头部与空态；Skeleton 度量与
    宽度规则；Tabs 竖向分隔线；Segmented 圆角与选中块；Timeline 待办尾线；
    FloatButton 方形带文字纵排；Switch 禁用把手阴影；Avatar 对齐；Paragraph
    复制图标紧跟文本；ContextMenu 触发行撑满。
  - Gallery：代码区长行自动换行、去掉双层底色；侧栏选中项居中滚入、分类头间距、
    紧凑档最小宽度；底部安全区避免悬浮按钮压住操作条。新增
    `gallery/audit_full_test.go` 全覆盖截图执行器（逐屏滚动扣掉粘性页头）。
  - 示例修正：ColorPicker 硬编码亮色主色、Sidebar 高度与对齐、Tabs / RichText /
    Empty / Accordion / CodeEditor / Collapse 示例内容与描述。
  - 受影响的 549 张逐示例基线与 4 张 Gallery 级基线重生成。

### 变更（破坏性，1.0 冻结前第六轮 API 全检收口）

- **死导出取消导出（apidiff 确认仅此 2 处不兼容）**：`SelectionBgHover`（全仓库
  零调用，色阶映射体系里唯一「只写不读」的导出，选中项悬停底色可由
  `BgHoverColor(t, t.Accent)` 等价取得）；`CodeEditorBuffer`（不出现在任何
  ant 函数签名、无调用场景的别名导出）。api/ant.txt 基线已重生成。
- 其余本轮修复均为行为与文档修正，不触碰导出面；逐条台账见
  `docs/design/14-api-review-1.0.md` §5.7。

### 修复

- **第六轮全检的行为缺陷修复**（8 组并行复核，逐条经主审源码验证）：
  - `Cascader` / `TreeSelect` 触发器再点击可收起浮层（此前只开不关，
    与 SelectMulti / Popconfirm / ColorPicker 的 toggle 不一致）。
  - `ModalOnCancel` 在点遮罩与按 Esc 时也会触发（此前 godoc 声称四条路径、
    实际只有按钮两条生效——原生 Dismissed 边沿此前未被读取）。
  - `TextCopyable` 的复制按钮回到文本同行末尾（此前因 MyGo 元素创建即挂
    父节点，按钮掉到下一行行首；`withCopyAction` 改收构建闭包）。
  - `CarouselAutoplay` 悬停是真暂停（此前截止期挂起，移出立即补翻一页；
    现在移出后重新起算满间隔）。
  - `AllowClear` 的清除按钮统一为「有值且悬停时出现」（godoc 契约；此前
    TextInput / TextArea / Select 家族有值即常显，与 SelectMulti / NumberInput /
    Cascader 的门控分裂）。
  - 禁用态视觉：Checkbox 族 / Slider / RangeSlider / Segmented / ToggleGroup /
    Rating 星级补关 MyGo 的 50% 自动淡出（显式 antd 禁用色不再被再洗一层；
    Rating 此前与自身「不整体淡出」的注释相反）。
  - `TableBordered` 表头单元格间补竖线（此前仅表体画，表头表体列分隔断裂）；
    虚拟滚动路径的行分隔线统一 colorSplit（此前与全量路径不同色）；
    `TableSelectionOf` 误配 `Table` 的校验改为空表也能当场报错（此前
    `len(keys)==len(rows)` 在空表漏网）。
  - `Progress` / `ProgressCircle` 百分比文字钳制到 0–100（此前 150 显示
    「150%」，与 godoc 的截断声称不符）；线形 success / error 徽标的勾叉
    色改固定白（暗色下 t.Surface 是深色，与 alertGlyph 画法不一致）。
  - `SpaceCompact` 单子项保持完整圆角（此前被裁成只有左侧圆角）。
  - `Combobox` / `Autocomplete` / `SelectSearch` 接通 `OnSubmit`（Enter 未
    命中候选时触发；此前静默忽略且无标注）。`TextInputBuffer` 补接
    `Placeholder`（godoc 与矩阵此前已声称生效）。
  - godoc 失实修正约 30 处（StepsPercent 环形进度、SidebarSection 标题色、
    DateInput / TimeInput 的 InputReadOnly / OnSubmit 实为不生效、AlertBanner
    内边距、List 内边距、cellPad 注释、TableColumn.ID 用途、Avatar 字号、
    OnClick 的 v0.10.0 陈述、ButtonAutoInsertSpace 变体清单、MarkdownSyntax
    的默认值与常量名、GridViewHeightDIP 的 0 高语义、cssColor 位数、
    VerticalDivider 生效范围、FormItem 三处前置条件 / 优先级等）。
  - 示例修正：DropdownDelay 示例的标题 / 文案把「关闭延迟」错写成「弹出延迟」
    且标错 antd prop 名；StepsError 示例漏「仅当前步生效」约束。
- 76 张受影响截图基线重生成（禁用态、带边框表格表头、可清除输入悬停门控、
  可复制文本布局、线形进度徽标、下拉延迟示例改名）。

### 变更（破坏性，1.0 冻结前第五轮 API 复核定稿）

- **共享选项适用矩阵补全**（`ant/option_matrix_test.go`）：此前只登记 20 个控件，补齐
  其余 17 个收 `ControlOption` 的构造函数（Checkbox / CheckboxState / CheckboxGroup /
  Radio / Toggle / ToggleGroup / Link / DecimalInput / TextInputBuffer / TextAreaBuffer /
  DateRangePicker / Calendar / ColorPanel / EditableText / TokenField / RangeSlider /
  SwitchWithLabel），新增 `OnClick` 列，并修正 6 个与实现相反的格子（Switch 的
  Loading、SearchInput 的 AllowClear、ColorPicker 的 OnChange 实为生效；Slider 的
  AriaLabel、Rating 的 Size 实为不生效，Rating 的 AriaLabel 实为生效）。新增守卫：
  解析 `ant/` 源码，收 `...ControlOption` 的导出构造函数漏登记即测试失败；每个收
  `ControlOption` 的构造函数 godoc 现在都写明生效 / 不生效的共享选项。
- **改名（R1 / R3 对齐，apidiff 确认仅此 5 处不兼容）**：
  `InputWarning()` → `Warning()`（对 Select / Cascader / TreeSelect 触发器同样生效，
  `Input` 前缀误导，与 `Invalid(true)` 配对）；`SelectMaxCount` → `SelectMultiMaxCount`
  （只对 SelectMulti 生效）；`TourOkText` → `TourFinishText`（antd Tour 最后一步是
  finish 按钮）；`ModalHideCancel()` → `ModalShowCancel(b bool)`、
  `ProgressHideText()` → `ProgressShowText(b bool)`（默认开的属性统一为 bool 形态，
  不再使用倒置的 Hide 形态）。
- 新增导出 `TextKindDisabled`（此前 `TextType` 无法表达禁用态）。

### 修复

- **发版前第五轮 API 全检的行为缺陷修复**（逐控件通读 + Tester 探针复现）：
  - **内存泄漏**：`palette.go` 的 `scaleCache` 以 `*ui.Theme` 指针为键，而 `Apply` /
    `Sub` 每帧经 `toTheme` 生成新的主题指针，缓存每帧新增条目且永不回收。改为按
    亮 / 暗预建的两张静态索引表（同时去掉热路径上的互斥锁）；上一条日志里
    「`scaleCache` 有界」的说法有误，以本条为准。
  - `DecimalInput` 不传 `DecimalBounds` 必然 panic（原生要求步长为正小数）：缺省
    步长改为 1，`lo` / `hi` 空串仍表示不限制。
  - `Select` 的清除按钮在同一帧触发两次 `OnChange`；`SelectOf` 清除后泛型值不归零、
    下一帧触发器回弹旧选项。
  - `TreeSelect` 点击分支节点会「选中分支 + 关闭浮层」，二级节点很难点到：现在点击
    分支只展开 / 折叠，叶子才选中。
  - `SelectSearch` 的 `*selected` 只在首帧读取，程序化改值不生效：现在它是唯一真源；
    `Transfer` 的 `*right` 同样只在首帧读取，调用方的「清空 / 重置」被忽略——现在每帧
    以调用方的值为准。
  - `Dropdown` 在点击触发模式下用内部 `OnClick` 开合菜单，调用方经 `DropdownButtonStyle`
    传入的 `OnClick` 会覆盖它，菜单永远打不开：开合改为直接读取触发器的点击边沿。
  - `Link` 收 `ControlOption` 却忽略 `OnClick`；`SwitchWithLabel` 在 Loading 态点击文字
    仍会切换；`Slider` / `RangeSlider` 忽略 `AriaLabel`；`DecimalInput` / `Calendar` /
    `TokenField` / `EditableText` 忽略 `AriaLabel`；`TextInputBuffer` / `TextAreaBuffer`
    忽略 `Placeholder`。
  - `NumberInput`：清除按钮把值置为 0，`NumberRange` 不含 0 时清出越界值（现在清到
    区间内最近边界）；`Invalid` / `Warning` 只在悬停或聚焦时可见（现在静态可见，与
    TextInput 一致）；补 `OnSubmit`。Buffer 两个输入框同样补齐静态校验描边。
  - `Markdown` 不跳过 nil 选项（违反包级 nil 契约）。
  - `StepsStatus` 的 `StepWait` / `StepProcess` / `StepFinish` 曾是静默空操作，现在都
    作用于当前步；`StepsError(i)` 的 godoc 写明只在该步为当前步时生效。
  - `PasswordInput` 的 godoc 承诺「后传的 InputSuffix 生效」，实际内置眼睛按钮永远
    覆盖调用方的后缀：现在调用方的 `InputSuffix` 可以替换眼睛按钮。
  - `TableBordered` 与 `TableRender` 同用时单元格竖线丢失。
  - 图标 `More` 的子元素带硬编码 `fill="#333"`，暗色主题下几乎不可见：修正常量，
    `tools/genicons` 改为剥离子元素填充色，并修正其写错的 `package icon` 包名；
    新增守卫测试断言所有图标常量不含硬编码填充色。
- **发版前全仓逐文件复核（1.0 冻结前的最后一轮代码质量修复）**：对 `ant/` 全部
  51 个非测试源文件及 `internal/` 逐个通读复核，修复项：
  - 构建期全局状态残留：`ant.Form` 的 `formItemInvalid`、`Accordion` 弹栈、
    `CheckboxGroup` 组栈、`compactJoin` 复位共 4 处改为 `defer` 恢复（用户内容
    闭包 panic 时不再把构建栈/标志泄漏到后续帧）；`checkboxGroupDisabled` 由裸
    `int` 改 `atomic.Int32`，与其他构建期全局态的并发防护公约对齐。
  - 重复实现收敛：TextInput / TextArea / NumberInput 三处清除按钮收敛为共享
    `clearControl`；`Table` 表头全选与行点击两套选择谓词统一为内部 `tableSel`
    （6 个方法）；`Steps` 标题色三处 switch 提取为 `stepsTitleColor`。
  - 冗余代码清理：全仓 26 处 Go 1.22+ 已无必要的循环变量拷贝（`x := x`）
    移除；`Table` 死条件与三重判空收敛；`nav.go` Pagination 冗余嵌套
    `row.Children` 包装移除；`input.go` 一次性 helper `tOf` / `tSpace` 内联、
    数字输入框宽度魔法数提取为命名常量（22.5 / 32 units）；`data.go` 一处
    `wastedassign`。
  - 文档笔误：`divider.go` godoc 示例 `ant.TextLeft()` 更正为
    `ant.DividerTextLeft()`；`stepsSection` 补文档注释；`ant/doc.go` 约定段补记
    `SizeKind` 等类型别名经 internal 转发的已知瑕疵（v1.0 不动，v2 收敛）。
  - `internal/golden`：空图（0×0）比对时 `0/0` 产生 NaN 导致容差比对误判
    失败的边界修复。
  - `.golangci.yml`：在 `standard` 之上启用 `copyloopvar` / `wastedassign` /
    `usestdlibvars` / `misspell` / `nolintlint`；以上修复后全仓 `gcl run`
    0 issues。
  - **视觉变化提示**：NumberInput 的清除图标由裸 `Close` 轮廓统一为实心
    `CloseCircleFilled`（与其余输入类控件一致），对应截图基线需 `make baselines`
    重拍后方可通过像素回归。
  - 记录但未修（避免行为/基线变化，v2 处理）：`qrcode.go` 的 `qrCache` 按
    内容字符串无上限增长，动态内容场景存在内存增长风险（`svgCache` 以进程内
    不可变的图标常量为键，有界）。

### 文档

- **第五轮 API 复核的 godoc 修正**（约 40 处，均为注释与实现不符）：`Card` 示例
  实参顺序错误、`TableRender` / `TableOf` 示例调用了不存在的 `ant.Text`、
  `Popover` / `Drawer` / `Tour` 示例用 view 函数内的局部变量保存 open（即时模式下
  每帧重置）、`ModalOnOk` 的关闭顺序、`TextCopyable` 的出现时机、`BorderBeam` /
  `Masonry` 冒称 antd 组件、`ColorPicker` / `Row` / `Spinner` / `DecimalInput` 补与
  原生同名控件的差异声明、`Combobox` / `Autocomplete` / `SelectSearch` 的分工与
  `OnChange` 触发时机、`Tabs` 不渲染内容面板与互斥选项、`FlexWrap` 纵向无效、
  `Pagination` 的 `total` 随 `PageSize` 改变含义、`TablePageSize` 须与 `TableCurrent`
  成对、`TreeNode.Key` 唯一性、`TreeAllExpanded` 的简化语义、`NumberRange` /
  `NumberStep` 对 Slider 不适用、`Icon` 接收的是常量值而非名字符串、
  `FormItem` 不存在的「三档尺寸」、`SpaceVertical` 重复注释、`FormItemRequired`
  同时是校验规则、`TimelineColor` / `StepStatus` 为何不复用 `ant.Status`、
  `PresetName` 与 `Preset` 无关、`Apply` 的根背景与 toast 视口说明等。
  `ant/doc.go` 约定段补记：事件选项名跟随 antd prop、条目字段跟随 antd、返回值
  可能是包裹容器、枚举常量前缀的例外。
- **逐示例截图补全（1408 张）**：此前固定 480×360 画布，12 个示例被裁掉一部分（「四种结果页」只看得到第一张、「按钮颜色与变体」缺最后几行、「日期范围」「总数与页长」右侧被切），54 个弹出类示例的截图里只有触发按钮（对话框 / 抽屉 / 轻提示 / 通知 / 气泡 / 引导 / 下拉 / 日期 / 取色 / 自动补全 / 提及 / 图片预览 / 折叠展开），5 个含加载动画的示例没有截图。`TestControlScreenshots` 改为：画布按内容自适应（宽 480 起、高 360 起，放不下时加宽 / 加高，铺满与固定定位的示例除外）；弹出类示例按 `controlInteractions` 表先点开触发器（找不到目标直接失败）；用 `ui.TesterOptions{Now}` 固定时钟，动画示例进基线。顺带修正 `animated` 表里 RemoteImage 的分组名笔误（「原生补全」→「原生补充」，此前从未生效，其占位态截图一直在基线里）。`tools/docsite` 改为从 PNG 读实际尺寸写 `<img width height>`；各文档的基线计数同步为 1408。
- **README 截图重拍（2 倍像素密度）**：`docs/images/` 四张图全部按当前 Gallery 重新生成——`home.png`（组件总览）、`gallery.png`（Button 页，亮色，展开第一张卡片的代码）、`gallery-dark.png`（Alert 页，暗色）、`quickstart.png`（最小示例）。此前的截图是旧版 Gallery（99 个控件 / 无工具条），且暗色图出现「内容是 Alert、侧栏高亮 Button」的错位。`TestWriteDocsScreenshots` 改为：每张图独立 `Gallery`（状态不串图）、注册清单复用 `registerAllDemos`（与 `main.go` 一致，含 Theme 分组）、`Tester.SetScale(2)` 以 2 倍像素密度渲染（1280×800 DIP → 2560×1600 PNG，`WRITE_DOCS_SCALE` 可覆盖）、`png.BestCompression` 压缩。英文 README 新增 Screenshots 一节，中英文图注按实际内容改写。

> 本节汇总自 v0.6.0 之后的全部变更：其中 v0.6.1 / v0.7.0 / v0.7.1 三个已发布版本此前未在
> 本文件单独建档，要点见下方对应小节；**1.0 起 `ant` 的公开 API 冻结**（只增不删，破坏性
> 变更只在主版本），0.x → 1.0 的完整改名对照见 `docs/design/08-migration.md` §6，
> 版本基线决策（基于 MyGo v0.11.1）见 `docs/decisions/0003`。

### 变更（破坏性）

- **发版前第四轮复核（导出面逐条重跑 R1 / R3 后的收尾）**：上一轮漏检的 3 个
  默认关的 `bool` 开关改为无参——`InputReadOnly(true)` → `InputReadOnly()`、
  `DropdownDisabled(true)` → `DropdownDisabled()`、`PaginationDisabled(true)` →
  `PaginationDisabled()`（与 `FloatDisabled()` 同形）；输入框前置 / 后置标签选项
  补上控件前缀：`AddonBefore` / `AddonAfter` → `InputAddonBefore` / `InputAddonAfter`
  （与 `InputPrefix` / `InputSuffix` 同族）；取消导出两个 godoc 自述「包内使用」的
  helper `Loc()` / `Sprintf()`（调用方用 `CurrentLocale()` / `DefaultLocale()`）。
  对照表见 `docs/design/08-migration.md` §6 末尾，台账见 `docs/design/14` §5.5。
- **1.0 定稿收尾审核（第三轮，冻结前最后一轮改名）**：按 AGENTS.md 2.3 的 R1–R9
  对导出面做自动化复核（选项命名、位置参数 ≤3、开关选项形态、godoc 完整性与
  同名异义声明），修正 4 处开关型选项形态（R3：默认关的开关应为无参）：
  `FormItemRequired(true)` / `TableBordered(true)` / `PaginationQuickJumper(true)` /
  `TransferSearchable(true)` 改为无参 `FormItemRequired()` / `TableBordered()` /
  `PaginationQuickJumper()` / `TransferSearchable()`（调用方此前全部传 `true`，去掉
  参数即可）；`FloatContent` → `FloatDescription`（对齐 antd 6 的 FloatButton `description`）。
  审核台账见 `docs/design/14-api-review-1.0.md` §5.4。
- **1.0 逐控件审核后的选项定稿（第二轮改名）**：通读 `ant/` 全部控件代码后按
  AGENTS.md 2.3 新增的九条选项规则（控件专属选项必须带控件前缀、禁止
  `With*` / `Opt` 后缀、选项不得像构造函数、语义状态一律 `ant.Status`、默认关
  的开关无参、尺寸统一 `XxxSize(SizeKind)`、内容闭包 `func()`、共享
  `ControlOption` 同名可用、状态指针前置；审核台账见
  `docs/design/14-api-review-1.0.md`）做了一轮改名与收敛，完整迁移表见
  `docs/design/08-migration.md` §6.2。要点：
  - 按钮专属选项加 `Button` 前缀：`Text()` → `ButtonText()`、`Color` / `Variant` /
    `Shape` → `ButtonColor` / `ButtonVariant` / `ButtonShape`（枚举类型改为
    `…Kind`）、`WithIcon` → `ButtonIcon`、`IconPlacement` → `ButtonIconPlacement`；
    `Block(b)` → `Block()`。
  - Modal 专属选项加前缀：`OkText` / `CancelText` / `OnOk` / `OnCancel` / `HideCancel`
    → `ModalOkText` / `ModalCancelText` / `ModalOnOk` / `ModalOnCancel` / `ModalHideCancel`。
  - 排版选项加 `Text` 前缀（`ant.Type` / `ant.Delete` 等裸名不再占用包命名空间）：
    `Secondary` / `Type` / `Delete` / `Strong` / `Underline` / `Italic` / `Marked` /
    `Copyable` / `CopyText` / `Ellipsis` → `TextSecondary` / `TextType` / `TextDelete` /
    `TextStrong` / `TextUnderline` / `TextItalic` / `TextMarked` / `TextCopyable` /
    `TextCopyContent` / `TextEllipsis`；`TextOption` → `TypographyOption`。
    分割线 `Plain` / `TextLeft` / `TextCenter` / `TextRight` → `DividerPlain` /
    `DividerTextLeft` / `DividerTextCenter` / `DividerTextRight`，删除 `DividerVariantOf`。
  - 语义状态枚举统一为 `ant.Status`：删除 `AlertType` 别名与 `AlertInfo…AlertError`、
    `ResultStatus` / `ResultSuccess…`、`ProgressStatus` / `ProgressNormal…`；
    `AlertTypeOpt` → `AlertType(Status)`、`ProgressStatusOpt` → `ProgressStatus(Status)`、
    `Result` / `NotificationType` 改收 `Status`。
  - 名字如实 / 带前缀：`PasswordInput()` 由选项升格为构造函数
    `PasswordInput(c, &v)`；`Rows` / `ShowCount` / `MaxLengthText` → `TextAreaRows` /
    `TextAreaShowCount` / `InputMaxLength`；`MaxCount` → `SelectMaxCount`；
    `OnPageChange` → `PaginationOnChange`；`StepsSizeSmall()` → `StepsSize(SizeKind)`；
    `StepsStatusError()` → `StepsStatus(StepStatus)`；`DropdownButton` → `DropdownButtonStyle`；
    `MenuItemData` → `MenuItem`；`OnTreeNodeSelect` → `TreeOnSelect`；
    `GridMinWidth` / `GridHeight` → `GridViewMinWidth` / `GridViewHeight`；
    `EditorDiffState` → `DiffViewState`；`MarkdownExtensions(e)` → `MarkdownSyntax(e)`；
    `UploadAccept` → `UploadAcceptHint`、`UploadPicker` → `UploadOpenDialog`、
    `UploadExtensions` 改收切片、`FloatButtonOffset` → `FloatOffset`、
    `FloatCircle` / `FloatSquare` → `FloatShapeCircle` / `FloatShapeSquare`。
  - 签名收敛：`Popconfirm(c, message, trigger, opts...)`（必填正文回到位置参数）；
    `ContextMenu` / `Anchor` 的回调与状态指针按公约归位；`Grid(c, GridColumns(n))`；
    `FormLayout(FormLayoutKind)` + `FormLabelWidth` 取代两个 `FormLayoutXxx` 函数；
    `SpaceSize(SizeKind)` / `SpaceGap` 取代 `SpaceSize` 类型与 `Gap` / `GapUnits`；
    `Link` 改收 `ControlOption`（`LinkOption` / `LinkDisabled` 删除）；
    `SidebarIcon` 收图标常量名（`SidebarSVGIcon` 收 `*ui.SVG`）；
    `CollapseDefaultOpen` 改收切片；`AlertClosable` / `TagClosable` 拆成开关 + 回调
    （`AlertOnClose` / `TagOnClose`）；`Confirm` 返回 `ui.Element`；
    `InputError()`、`ProgressShowText()`、`FormRule.PatternHint` 删除。
  - 取消导出：`TagColor` 类型、`BlueHover…GoldActive` / `PurpleColor` / `CyanColor` /
    `YellowColor` 仅亮色常量、`ErrorBgFilledHover`、`CSSVarName` / `CSSColor` / `CSSNumber`。
  - **示例与 Gallery 作为参考**：新增「主题与本地化」示例分组（`Sub` 局部主题、`HighContrast`、
    `WithFollowSystem`、`PresetColor`、`SetLocale`、`WithoutFocusRing` / `WithTextInverse`），其余分组补齐
    1.0 新 API 示例（`MessageKey` / `Dismiss` / `DismissAll`、`NotifyKey`、`FloatType` / `FloatDisabled` /
    `FloatOffset`、`AvatarImage`、`BadgeColor` / `BadgeOverflow`、`SkeletonActive`、`CollapseActiveKeys` /
    `CollapseOnChange`、`SidebarSVGIcon`、`DropdownDelay`、`StepsError`、`CarouselCurrent` /
    `CarouselOnChange`、`TableOf` + `TableSelectionOf`、`TableOnSort`、`RowJustify` / `RowAlign` / `RowWrap`、
    `FlexGrow` / `GridGap`、`DividerTextCenter`、`TextType`、`BackButton` / `ForwardButton`、`DiffView`、
    `ScrollBoth`、`MarkdownSyntax`、`MeterRange`、`SelectOf` 等），控件页 102 → 100、示例 317 → 351。新增示例覆盖守卫
    `tools/docsite/coverage_test.go`：每个导出构造函数与 Option 型导出都必须在示例或 Gallery 中有用法，
    白名单仅平台资源控件（`Video` / `WebView` / `NativeView`）与 `MarkdownLinkMenu`。
  - **删除重复控件（一个概念只留一个入口）**：`SearchField`（原生搜索框薄封装，与 `SearchInput`
    重复）与 `Stepper`（上下箭头步进器，与 `NumberInput` + `NumberStep` 重复）删除，示例改用
    `SearchInput` / `NumberInput`；`Locale` 的 `Increase` / `Decrease` 字段随之删除。
  - **Gallery 逐页视觉审查后的修正（对齐 antd 6.7.2）**：
    - 输入类：禁用态内层此前是白底，现为浅灰底（colorBgContainerDisabled）且占位文字用
      colorTextDisabled；校验态静态 / 聚焦描边改用本色（colorError / colorWarning），仅悬停用
      hover 色阶；`AllowClear` 改为实心圆叉（CloseCircleFilled）；`TextAreaRows(2)` 此前与
      rows=3 同高（内层最小高度 80px），现按行数取高；`NumberInput` 默认宽 90px（antd）且
      带 / 后缀时按内容加宽，禁用 / 只读时隐藏步进按钮；`PasswordInput` 默认带「显示 / 隐藏
      明文」眼睛按钮（`Locale.PasswordShow / PasswordHide`）；`SearchInput` 撑满宽度
      （antd Input.Search `width:100%`），`SpaceCompact` 首个子项占满剩余宽度，前置 / 后置标签组
      的输入框同样撑满；水平表单标签行高 = 控件高度并垂直居中，表单项间距 36 → 24px；
      `Autocomplete` 等选择类在 Column 中不再被拉伸。
    - 按钮与选择类：`Button` 在 Column 中默认按内容宽（antd 行内元素），`Block()` 才撑满；
      禁用实底按钮补 colorBorderDisabled 描边；`ToggleGroup` 连体按钮组去掉按钮间间隙、接缝统一
      1px（选中项四边等宽）；`Switch` / `Tag` / `Segmented` / `Rating` / `Avatar` 在 Column 中不再被
      拉伸；禁用的 `Rating` 保留 yellow-6 实星，禁用的 `Segmented` / `Toggle` 选中项用
      controlItemBgActiveDisabled 保持可辨识。
    - 数据展示：`Badge` 计数 / 红点不再被 MyGo 的窗口边缘避让翻到右下角（`AttachEdgeMargin(0)`）；
      `TagMagenta` 改为红 + 蓝混色；`Timeline` 未指定颜色的节点为灰色、最后一项为主色；
      `Result` 的警告 / 信息图标改为实心圆内的感叹号 / 「i」；ghost 折叠面板不再画分隔线与头部底色；
      `Tree` 选中高亮只包住标题胶囊（antd 非 blockNode）；`Transfer` 两列等高。
    - 导航与反馈：`Steps` 横向连接线移到标题行内并占满剩余宽度、项等宽，竖向连接线贯穿到下一
      图标，自定义图标不再加圆底，`StepsPercent` 改为图标外圈环形进度，当前步 / 错误步描述色按
      antd；线型页签墨条贴导航底线，卡片页签同高（去掉选中项加高 2px 的锯齿），竖向页签分隔线
      改 colorBorder；`Dropdown` 禁用态走按钮禁用样式；分页总数文案不被省略，页码窗口改为
      antd 的 7 项；可折叠侧栏分区标题用 colorText；`Alert` 带描述时图标 / 关闭按钮顶对齐、标题
      16px，横幅无描边且内边距与常规一致；`Progress` 环形描边 6px、轨道 colorFillSecondary、
      文字 24px 常规，`percent ≥ 100` 自动进入 success 态，success / error 以实心圆图标代替百分比；
      水印交错网格；`Carousel` 当前指示点加宽到 24px；`ColorPanel` 套白底面板；`Sub` 局部主题
      容器透明；`SpaceVertical` 子项默认交叉轴拉伸。
    - 表格与上传：行多选（`TableSelection` / `TableSelectionOf`）补表头全选框与行首复选框列
      （`Locale.SelectAll`），`TableSelectionOf` 的行此前不可点击；排序指示改为上下双箭头、激活
      方向高亮；上传图片卡片 104px 虚线上传格，文件列表的删除按钮靠右；
      `CheckboxGroup` 的 `Disabled(true)` 此前只禁用主框，现对组内子项一并生效。
    - 栅格：`ColOffset` 此前被 `FillWidth` 子项挤成 0（偏移不生效），现以最小宽度锁定；示例加
      `RowGutter` 消除相邻列之间的 1px 白缝。
    - 示例与基线：逐示例截图画布改为容器白底 + 16px 内边距（页面灰与 colorFillTertiary /
      colorBgContainerDisabled 同色会让禁用 / 填充态在基线里「隐形」，贴边会裁掉首字）；
      「主题与本地化」分组补齐基线；修正 30 余处示例文案与演示不符、重复的 `sample:` 标记、
      备注复用姓名状态、文件树两条同名同时高亮等问题；分栏示例窗格改为白底面板。
    - **Gallery 真实渲染路径逐页审查后的修正**：紧凑组合（`SpaceCompact` / `SearchInput` /
      前置后置标签 / 选择类触发器）内子项按位置收口接缝侧圆角，不再在接缝处露出两个圆角
      形成的缺口；`Alert` 图标改为 antd 默认的实心圆 + 白色字形；`Anchor` 改为左侧 2px 墨线 +
      主色文字、无整行底色；`Timeline` 未指定颜色的节点此前因零值比较落空仍为主色，现为
      灰色、末项主色；`Steps` 当前步之后的连接线为灰色（已完成步之后才为主色）；`Rating`
      未选中星改为 colorFillContent 实心；环形 `Progress` 的 success / error 态用状态色勾 /
      叉图标；`DateInput` / `TimeInput` / `TokenField` 禁用态补浅灰底与 colorTextDisabled；
      `SplitPercent` / `SplitVerticalPercent` / `SplitVertical` 三个示例页并入「Split 分割面板」；
      Gallery 预览区统一左对齐（对齐 antd demo），切页后侧栏自动滚动到当前项，示例页内专属
      示例排在多控件组合片段之前；修复「经由文本域页再切回输入框页后，输入框文字被画到框外
      一行」——MyGo 按树位置复用节点状态，单行输入与上一页同位置的 TextArea 节点匹配后继承了
      多行编辑器的纵向滚动偏移，现把 `TextInput` / `NumberInput` / 穿梭框搜索框的内层原语包进
      一层 Box 避免匹配，并新增回归测试；`TextAreaBuffer` 内层最小高度清零，不再在限高外框里
      溢出并露出自身的圆角描边（看起来像双边框）；`ContextMenu` 菜单项补悬停浅底；`Modal`
      阴影改为开场缩放动画结束后再绘制（动画期间阴影比面板大一圈，像多出一层边框）；
      含悬浮按钮示例的页面，卡片操作条右侧让出按钮宽度，不再被窗口右下角的悬浮按钮盖住；
      示例排在多控件组合片段之前；Gallery 与截图基线设置 MyGo Locale 为 zh-Hans（原生控件的
      日期 / 时间 / 查找栏文案与格式随之为中文）；修正 30 余处示例文案与编排（基础示例排首位、
      组合示例拆分、重复示例改为演示差异点、过期符号名等）。
  - **文档与契约**：godoc 修正幽灵名（`RadioGroupItem` / `RangeSliderDouble` / `ImageEl`）与
    失实描述（Table「antd v5」、Masonry 分配算法、BackTop 重复段、`Combobox` 误写「输入过滤」、
    `Autocomplete` 重复示例）；`Table` / `Badge` / `Combobox` / `Tree` / `Breadcrumbs` / `RangeSlider` /
    `Tabs` / `Image` 的 godoc 首段声明与原生 `ui.*` 的差异（R9）；`doc.go` 声明 nil 契约
    （nil 选项跳过、状态指针不可为 nil）；`ControlOption` godoc 列全 8 个共享选项；新增
    `ant/option_matrix_test.go` 登记共享选项 × 控件的适用矩阵并逐格构建验证（AriaLabel ✓ 的
    控件按朗读名定位），`Button` 补齐 `AriaLabel` 生效。
  - **行为缺陷修复**：Select / SelectMulti / SelectSearch / Combobox / ColorPicker /
    Mentions 此前忽略 `AriaLabel`，现生效；`InputWarning` 的警告态此前对选择类触发器无效
    （`controlBorder` 只读 `invalid`），现按 `status` 取色；`SelectMulti` 悬停丢错误描边已修；
    `NumberInput` 未传 `NumberRange` 时不再按 0–100 截断（antd InputNumber 无默认上下限）
    并支持 `AllowClear`；`SelectMulti` / Cascader / TreeSelect 支持 `AllowClear`；
    `TablePagination` 删除（统一三个拆分选项，且它会整体覆盖已设的回调）；
    `TableSelectionOf` 误配到 `Table` 时构建期 panic 并提示；只传 `TablePageSize` 不传
    `TableCurrent` 时不再静默只显示首页；`TableOnSort` 只在排序态真正变化时触发（首帧与
    行数变化不触发）；`Mentions` 转发全部共享选项且插入候选后触发 `OnChange`；
    `Upload` 列表模式移除按钮的朗读名带上文件名；全部构造函数统一跳过 nil 选项（R8）。
  - **选择类控件并入 `ControlOption`**：`Cascader` / `TreeSelect` / `Transfer` 改收
    `...ControlOption`，删除复制同义项的 `CascaderDisabled` / `CascaderPlaceholder` /
    `CascaderOnChange`、`TreeSelectDisabled` / `TreeSelectPlaceholder` / `TreeSelectOnSelect`、
    `TransferOnChange`（统一用 `Disabled` / `Placeholder` / `OnChange`，回调里读状态指针）；
    `TransferTitles` / `TransferSearchable` 成为 `ControlOption`；`Transfer(c, &right, items, …)`
    状态指针前置；`CascaderNode` 增加 `Value`（路径存值、显示用 Label）；`TreeSelect` 预设值
    现在在浮层中高亮；三者触发器支持 `Size` / `AriaLabel` / `Invalid` / `AllowClear`。
  - **状态绑定与闭包统一**：`Upload(c, &files, opts...)` 文件列表由调用方持有
    （`UploadInitial` 删除，预置切片初值即回填）；`Collapse` 新增 `CollapseActiveKeys(*[]string)`
    与 `CollapseOnChange(fn)`；`Carousel` 新增 `CarouselCurrent(*int)` / `CarouselOnChange(fn)`，
    `CarouselArrows()` 改无参、`CarouselHeight` 改主题单位。无返回值的子项闭包统一为
    `func()`：`Tooltip` / `Popover` 的 anchor、`ContextMenu` 的 target、`InputPrefix` /
    `InputSuffix`、`CardExtra` / `CardActions`、`EmptyImage` / `EmptyFooter`、`ResultExtra`、
    `TableSummary`、`Masonry` / `Carousel` 的子项（直接使用外层 `c`）。
  - **图标与主题基础 API**：`Icon(c, svg, size, WithColor(col))` →
    `Icon(c, svg, IconSize(size), IconColor(col))`（默认 16 DIP，修正"默认 16 却必填"的
    文档矛盾）；AntToken 的选项类型 `Option` → `ThemeOption`。
  - **`Locale` 迁入 `ant` 包**：`internal.Locale` 别名透传改为 `ant/locale.go` 内定义的
    一等公共类型（`DefaultLocale` / `SetLocale` / `CurrentLocale` 不变），`internal/` 不再
    承载任何公开类型，`api/internal.txt` 基线只剩 `SizeKind` 别名；`SetLocale` godoc 补
    「UI 线程调用、整体替换」契约。`SelectSearchLabel` 的默认朗读名由示例文案「城市选择」
    改为通用的「搜索选择」。
  - Gallery / 示例同步改用新 API，并修正非推荐用法（仅亮色常量、裸字符串状态、
    空回调、合并式分页、示例中的 `internal.*` 引用与裸像素间距）。
  - **第三轮命名收敛（Gallery 审查后）**：按 R1（控件专属选项带控件前缀）、R5（裸 DIP
    的选项带 `DIP` 后缀、参数名 `dip`）、死导出与「状态 / 回调类型一致」再做一轮改名
    （旧名 → 新名；迁移表见 `docs/design/08-migration.md` §6.2 末尾，台账见
    `docs/design/14-api-review-1.0.md` §5.1）：
    - R5 裸 DIP 加后缀：`IconSize(dip)` → `IconSizeDIP(dip)`、`AffixTop` / `AffixBottom` →
      `AffixTopDIP` / `AffixBottomDIP`、`TooltipMaxWidth` → `TooltipMaxWidthDIP`、
      `GridViewMinWidth` / `GridViewHeight` → `GridViewMinWidthDIP` / `GridViewHeightDIP`、
      `TableVirtual(h)` → `TableVirtualHeightDIP(dip)`、`QRCodeSize(px)` → `QRCodeSizeDIP(dip)`。
    - R1 控件前缀：`AutoInsertSpace(b)` → `ButtonAutoInsertSpace(b)`；分割线变体
      `DashedDivider()` / `DottedDivider()` → `DividerDashed()` / `DividerDotted()`。
    - 取消导出：`ButtonType` 类型与 `TypeDefault` / `TypePrimary` / `TypeDashed` / `TypeText` /
      `TypeLink`、`DividerVariant` 类型与 `DividerSolid` / `DividerDashed` / `DividerDotted`
      没有任何公开选项接收（type / variant 只经 `Primary` / `ButtonText` / `DividerDashed` 等
      语法糖设置），改为未导出。
    - 改名：`Dismiss(c, key)` / `DismissAll(c)` → `MessageDismiss(c, key)` / `MessageDismissAll(c)`
      （动词带上作用对象，与 `MessageKey` 同族）；`BreadcrumbCrumb(title)` → `Breadcrumb(title)`
      （与 `Tab(label)` / `Step(title)` 的条目便捷构造一致）；`Export(t)` → `ExportTokens(t)`
      （与 `ExportCSS` / `ThemeName` / `PresetName` 同族，动词带上对象）。
    - Anchor 状态类型与回调一致：`Anchor(c, active *int, …)` → `Anchor(c, active *string, …)`，
      `active` 为当前锚点的 `AnchorItem.ID`（此前是下标，而 `AnchorOnSelect(fn func(id string))`
      回调是 ID）；点击时先写回 `*active` 再回调。
- **控件命名与签名全面对齐 MyGo 原生 `package ui`**（决策与逐控件依据见
  `docs/design/13-api-audit-mygo-alignment.md`，完整迁移表见
  `docs/design/08-migration.md` §6）：
  - 改名对齐原生：`Splitter*` → `Split` / `SplitPercent` / `SplitVertical` /
    `SplitVerticalPercent`；`Input` → `TextInput`（Option 类型见下条「Option
    体系统一」）；`DatePicker` / `TimePicker` → `DateInput` / `TimeInput`；
    `Rate` → `Rating`；`Spin*` → `Spinner*`；`Hyperlink` → `Link`（链接按钮
    变体 `ant.Link()` 同步改 `ant.ButtonLink()`）；`AutoComplete` →
    `Autocomplete`；`CheckboxIndeterminate` → `CheckboxState`；`FormGroup` →
    `Fieldset`；`Breadcrumb*` → `Breadcrumbs*`（`BreadcrumbItem` 不变）。
  - 事件回调进 Option：`Anchor` 的 `onSelect` → `AnchorOnSelect`；`BackTop`
    的 `onClick` → 复用 `FloatOnClick`；`Tour` 的 `current` → `TourCurrent`
    （位置参数 ≤3 公约）。
  - 变体构造函数收敛：删 `SidebarItemWithIcon`（→ `SidebarItem` +
    `SidebarIcon`）、`DashedVerticalDivider` / `DottedVerticalDivider`
    （→ `VerticalDivider(c, ant.DashedDivider())`）、`AffixBottom`
    （→ `Affix` + `AffixBottom` Option，`Affix` 偏移量改 `AffixTop`）、
    `MessageTypeTyped`（→ `Message` + `MessageType(Status)`）。
  - `Markdown` 改 Option 风格：`*MarkdownOptions` 参数 → `opts ...MarkdownOption`
    （`MarkdownOnLink` / `MarkdownLinkMenu` / `MarkdownExtensions`）。
- **`SizeKind` 零值改为 `SizeMiddle`（默认档）**：`internal.SizeOf` 归一化、
  `controlConfig.sizeSet` 标记与构造函数里的 `SizeMiddle` 兜底全部删除。
  修复两个由旧零值（=Small）引发的行为 bug：`TableSize(ant.Small)` 此前被
  归一成中档（单元格内边距 16px 而非 8px）、`AvatarSize(ant.Small)` 同样
  失效；ColorPicker 触发器此前渲染为小号 24px（与其文档「32px」和 antd
  controlHeight 不符），现回归规格。
- **`DropdownTrigger` 收枚举**：`DropdownTrigger("click")` →
  `DropdownTrigger(ant.TriggerClick)`（新增 `ant.Trigger` 类型与
  `TriggerHover` / `TriggerClick` 常量）；悬停关闭延迟经 `DropdownDelay`
  可配（antd mouseLeaveDelay，默认仍 150ms）。
- **`Popconfirm` 签名合规与默认色对齐 antd**：
  `Popconfirm(c, trigger, message, onConfirm, opts...)`（4 个位置参数，违反
  AGENTS.md ≤3 规则）→ `Popconfirm(c, trigger, opts...)`，正文与回调改为
  `PopconfirmMessage` / `PopconfirmOnConfirm`；确认按钮默认改为主色
  （antd okType 默认 primary 非 danger），红色经 `PopconfirmDanger()` 显式开启。
- **语义状态统一为 `ant.Status`**：`MessageType` / `NotifyType` 改收
  `ant.Status`（StatusSuccess / StatusWarning / StatusError / StatusInfo），
  `AlertType` 成为 `Status` 的类型别名（原常量同值保留）；输入校验态
  （`InputError` / `InputWarning`）内部同步收敛到 Status。
- **`TableOnSort` 回调带信息**：`func()` → `func(col string, descending bool)`
  （列标识为 `TableColumn.ID`，留空时为 Title），不再要求调用方读库内私有状态。
- **`WithText` 改名 `DividerText`**：裸名 `With*` 与 AntToken 主题选项
  （WithPrimary / WithDensity）重名易混淆，控件专属选项统一带控件前缀。
- **控件可见文案 / 朗读名全部接入 `internal.Locale`**（新增 Close / Copy /
  CopySuccess / Clear / ClearSelect / SelectPlaceholder / Search / Upload 系 /
  Tour / Steps / Transfer / Steps 状态等约 30 个字段）；`internal/check`
  新增「非 ASCII 字符串字面量」静态检查（排版符号 `•••` / `…` / `→` 豁免），
  CI 门禁防止文案回潮。
- **`SizeOf` / `sizeSet` 删除**：依赖其行为的仓库内代码已同步；外部若有
  引用请改用 `SizeKind` 零值即中档的新语义。

### 新增

- **`FloatInline()`**：`FloatButton` 的新选项，让悬浮按钮在父容器内就地渲染（不固定到
  窗口右下角），供文档站 / Gallery 把按钮放进演示区域（antd 文档站的 demo 同样覆盖了
  固定定位）；实际应用保持默认的固定定位。
- **泛型数据入口 `SelectOf[T]` / `TableOf[T]`**：值与显示文案解耦
  （`SelectItem[T]{Label, Value}`，antd 的 {label, value}）；表格行
  `TableRow[T]{Key, Cells, Value}` 携带稳定行标识与原始数据，
  `TableSelectionOf` 的选中集按 Key（antd rowKey）标识——数据行数变化时
  选中集不再按下标错位，`TableRender` 闭包可直接取回整行。
- **Option 体系统一（`ButtonOption` / `ControlOption` / `TextInputOption` → 一个
  `ControlOption`）**：按钮、选择类、输入类共 50 个构造函数现在接受同一选项类型，
  同一语义的选项在所有控件上同名可用。合并的是配置结构（每个控件只读自己关心的字段），
  不改变任何渲染行为。删除的重复入口与替代：
  - `ControlSize` / `InputSize` → `Size`；`ControlDisabled` / `InputDisabled` → `Disabled`；
    `ControlLoading` → `Loading`；`OnChanged` → `OnChange`
  - `ControlPlaceholder` / `PlaceholderText` → `Placeholder`；
    `ControlAllowClear` / `InputAllowClear` → `AllowClear`
  - `InputNumberRange` / `InputNumberStep` → `NumberRange` / `NumberStep`
  - `ControlLabel` / `InputLabel` → `AriaLabel`（本就是无障碍标签，名字如实）
  - `ControlInvalid` → `Invalid`（在输入框上与 `InputError()` 等价）；`ControlMaxCount` → `MaxCount`
- **`Message` / `Notify` 支持 key 与手动关闭**：新增 `MessageKey` /
  `NotifyKey`（相同 key 就地更新，antd message key）与
  `Dismiss(c, key)`；未指定 key 时改用单调递增序号，修复「两条相同文案
  互相覆盖」。**`Message` / `Notify` 现返回 key**（发送后即可
  `Dismiss(c, key)` 精确关闭）；新增 `DismissAll(c)` 关闭全部提示。
- **Token 导出扩展到派生层**：`Export` 在 13 个基础 token 之外增加交互
  色阶（colorXxxHover/Active/Bg/Border，与控件运行时同一套 palette 派生）、
  度量派生（controlHeight 系 / borderRadius 系 / fontSizeSM/LG）与
  colorFill / colorTextTertiary 等辅助色，`tokens/` 产物已重新生成。
- **Table 分页 Option 拆分**：`TablePageSize` / `TableCurrent` /
  `TableOnPageChange`；`TablePagination` 保留为三者的合并便捷形式。
- **`ant.Default()` 工厂**：`Light` 的别名，替代不可用的零值 `AntToken`；
  **`WithDensity` 不再受选项顺序影响**——只覆盖用户未经 `WithSpacing` /
  `WithRadius` / `WithFontSize` 显式设置的字段。
- **构建期栈并发契约统一**：`formLayouts` / `formItemInvalid` 与
  `sidebarSel` / `sidebarDepth` 一致加锁。
- **感知亮度实现统一**：`internal.Luma`（Rec.709）为唯一实现，IsDark 与
  Tooltip 反差文字共用；`scaleOf` 色板查表改为按主题缓存的 map。
- **等宽字族按平台**：macOS 上 `codeFont` 优先 Menlo / SF Mono。
- **导出 API 兼容守卫（apidiff）**：仓库新增基线 `api/ant.txt`（ant 包）与
  `api/internal.txt`（经 `Locale = internal.Locale` 等别名泄漏进公共面的
  internal 导出符号；实测 ./ant 比对不覆盖 internal 类型字段，须单独建基线）；
  CI 新增 `API compatibility (apidiff)` job（`make api-check`），检出导出 API
  的不兼容变更（删除导出 / 改签名 / 改类型 / 改结构字段）。新增导出不受影响；
  1.0 冻结前有意的破坏性变更经 `make api-baseline` 更新基线并在 PR 说明。

### 修复

- **Gallery 第二轮逐页 1:1 截图审查（100 页 × 亮 / 暗 / 底部 / 窄窗）后的修正**：
  - `Watermark` 的字块越过卡片铺到下一张卡片：`DrawOver` 的画笔在首个绘制调用前没有同步到
    宿主位置，且行末字块会探出宿主右缘；现显式按宿主矩形 `Clip`。
  - 半选复选框（`CheckboxState` / `CheckboxGroup` 主框 / `Table` 行选择表头）描边此前为主色，
    antd 6 为 colorBorder（悬停才变主色）；方块去掉 antd 没有的圆角。
  - `Timeline` 未指定颜色的节点此前「非末项灰色、末项主色」，antd 6 一律主色（灰色需显式
    `TimelineGray`）；「待办节点」示例里已完成的「创建订单」不再显示为灰色。
  - `TagMagenta` 此前混出的是灰紫，改为真正的洋红。
  - 示例：「额外操作与操作栏」把两个按钮包进一个 Row，抵消了 `CardActions` 的均分与分隔线；
    「金色与青色标签」的描述补上实际展示的 `TagMagenta`。
  - 审查工具链：`TestGalleryAuditScreenshots` 漏注册 `theme` 分组（Theme 页从未被截图）、
    截图未设 zh-Hans（日历 / 日期为英文）、只渲染一帧；均已修正。
- **`Notify` 的描述与操作按钮此前不会渲染**：`ant.Apply` 安装的 toast viewport 覆盖了
  MyGo 默认外观，但只画标题，`Notify(c, title, description, NotifyAction(...))` 的
  描述与按钮被静默丢弃（截图基线只含触发按钮，未暴露）。现补画描述（标题加粗、
  描述次要文字色）与文字按钮（点击执行回调并关闭该条），并新增渲染契约测试。
- **Gallery 100 页逐页截图审查（亮 / 暗）后的修正**：
  - `Switch` 暗色主题下滑块把手与深色轨道同为 Surface 色、看起来像「镂空」；antd
    `switch.handleBg` 默认是固定的 `#fff`，现改为白色。
  - `Slider` / `RangeSlider` 的刻度（`SliderMarks`）此前按「首尾贴边、中间均分」排布，
    刻度位置与取值无关（`30` 落在轨道中点）；现按 `(k-lo)/(hi-lo)` 的取值比例定位，
    对齐 antd marks；`RangeSlider` 此前直接忽略 `SliderMarks`，现同样渲染刻度行。
  - `SelectSearch` 触发器没有下拉箭头（被当作纯输入框）；antd `showSearch` 的 Select
    仍是 Select，现改为与 `TextInput` 同款的外框 + 右端箭头，并补齐聚焦光环与校验态描边。
  - `Collapsible` / `Accordion` / `AccordionItem` 此前是 MyGo 原生外观，原生手风琴的
    箭头约定（收起「∨」/ 展开「∧」）与 Collapsible（收起「>」/ 展开「∨」）相反；现基于
    `CollapsibleBase` / `AccordionBase` 自绘 antd Collapse 风格头部（左侧箭头随动画
    旋转、colorFillAlter 底色、项间分隔线），保留原生展开动画与键盘导航。
  - `Descriptions` 非边框模式此前把标签与值上下堆叠（antd 需显式开启的 vertical）；
    现为默认的水平布局（同一行，标签 colorTextTertiary）。
  - `Card` 底部操作栏补上相邻项之间的分隔线（antd actions `li` 的 border-inline-start）。
  - `QRCode` 的位图按内容与配色缓存（`ui.Bitmap` 要求只创建一次），不再每帧重新编码。
  - 示例：悬浮按钮示例改用 `FloatInline()` 在卡片内展示（此前固定在窗口右缘、遮住
    操作条且预览区空白）；「基础水印」的宿主由固定高度改为最小高度，水印不再越出卡片；
    `FindBar` 示例预置查询词以展示「当前 / 匹配数」；「单选禁用」「Notify 通知样式」
    改为如实标题（原「禁用状态」「通知类型」与内容不符 / 重名）；取色器禁用、圆点徽标的
    说明改为与实现一致；上传示例的提示文案不再重复「支持」。
  - 审查中核实为**有意设计**、未改动的项：Slider / RangeSlider 的浅蓝轨道（`colorPrimaryBorder`）
    与 10px 手柄（antd 6 规格）、禁用态 `Rating` 保留黄色实星（antd Rate）、QRCode 暗色
    「白码深底」、`ColorPicker` 禁用态的极浅灰底（antd `colorBgContainerDisabled`）。
- **`Transfer` 的共享选项 `Disabled` / `AriaLabel` 此前声明可用但不生效**（R6）：
  `Disabled(true)` 现禁用整个穿梭框（行、搜索框与移动按钮一并禁用并变灰），
  `AriaLabel` 作用于容器朗读名；适用矩阵同步登记，新增「禁用穿梭框」示例。
- **godoc 缺陷**：`Select` 的注释错挂在 `SelectGroup` 类型上、`SpaceCompact` 无注释、
  `TextInput` 注释首词写成 `Input`；`Icon` / `Modal` / `Segmented` / `Avatar` / `List`
  补写与原生 `ui.*` 的参数映射（R9）；`doc.go` 包注释的稳定性承诺（1.0 起 API 冻结、
  废弃走 `Deprecated:` 并保留两个次版本）与共享选项一览。
- **`TableSize(ant.Small)` / `AvatarSize(ant.Small)` 失效**（SizeKind 零值
  缺陷外溢），见上方破坏性变更条目。
- **Pagination「每页条数」选择器重构**：删除「格式化成 `"10 条/页"` 再用
  `Sscanf` 解析回来」的往返实现，改为整数预设按下标映射——换 Locale /
  改语序不再使选择器失效；当前值不在 10/20/50/100 预设内时（如 25）会
  作为选项列出，显示与实际一致。
- **文档站旧 URL 兼容**：1.0 控件改名后，`controls/rate.html`、
  `breadcrumb.html`、`splitter.html`、`hyperlink.html`、`datepicker.html`、
  `timepicker.html`、`spin.html`、`input.html` 8 个已被收录的旧页面改为
  重定向桩页（meta refresh + canonical 指向新页，不进 sitemap），不再 404；
  画廊里残留的旧名（`Rating` / `Breadcrumbs` godoc、示例描述、页面 ID）同步修正。
- **ColorPicker 触发器高度回归 antd 规格**（24px → 32px，见 SizeKind 条目）。
- **三处注释与实现不符**：`trimName`（「保留末 3 个字符扩展名」→ 实际是
  前缀截断加省略号）、`NumberInput` 文档残留旧名 `NumberInputV`、
  `InputSuffix` / `AllowClear` 文档错位。

### 说明

- **文档跟随 API（发版前复核）**：`docs/design/08-migration.md` §1–5 仍是 v0.1 时代的
  用法（`Text()` / `Block(true)` / `Gap` / `AlertTypeOpt` / `OkText` / `Upload(c, opts...)` /
  `MenuItemData` / `OnPageChange` / 「Confirm 无返回值」等 60 余处），已按 1.0 API 重写；
  `01` / `02` / `06` / `07` / `10` / 文章页 / `antd-demo-*` 的过期计数与旧名
  （`NumberMarks` → `SliderMarks`、`DropdownButton` → `DropdownButtonStyle`、
  「11 个示例分组」「108 页」「324 张基线」等）同步；`docs/README.md` 与两份 README
  的文档索引补齐 11–14。
- **文档跟随 API（第二轮补漏，2026-12-08）**：当面文档仍残留的旧 API 名修正——
  `02` §九覆盖矩阵（`FormGroup` → `Fieldset`、`EditorDiffState` → `DiffViewState`、
  `Icon` 行重复写为 `ant.Icon` / `ant.SVGIcon`）；`03` §一已交付清单
  （`OnPageChange` → `PaginationOnChange` 且页长可配 `PaginationPageSize`、删除
  `MessageTypeTyped` / `DashedVerticalDivider` / `SidebarItemWithIcon` 旧入口、
  `SkeletonActive()` 无参、`Splitter*` → `Split*`、`TreeOnSelect`、二维码内化）；`06`
  §1.3 与 WBS 行（`StepsSizeSmall` / `CardSmall` / `Spin` / 旧包路径 `extra/`+`widgets/`
  / `DatePicker` / `CheckboxIndeterminate` 等）与 §12 已知限制（`UploadPicker` →
  `UploadOpenDialog`）；`10` 清单三行（Divider 变体 / Icon /
  Fieldset）；`09` §4 的 Dropdown 行改为已自绘（早期「原生 `ui.MenuButton` 样式无法
  覆盖」的限制已消除）。历史台账（`11` §4、`antd-demo-plan` / `antd-demo-gap` 头部）
  补「行内控件名为审核 / 编制当时的旧名」声明，现行名对照指向 `08` §6。
- **截图基线**：Popconfirm 默认确认色、Avatar 小档、ColorPicker 触发器
  高度的像素变化需要在基线平台（Windows）重新生成基线；重生成前 CI 的
  跨平台容差比对（GOLDEN_TOLERANCE=1，阈值 32 / 25%）已验证通过。
- **1.0 冻结公约并入 AGENTS.md 2.3**：原生同名同义控件用原生名与参数顺序、
  antd 独有控件用 antd 命名、位置参数 ≤3、事件回调一律 Option（内容闭包除外）、
  列表统一切片、同名不同义须 godoc 声明——新增控件同样遵守。决策记录与实施状态见
  `docs/design/13` §四/§七。
- **契约测试补充**：`Message` / `Notify` 返回 key（指定 / 自动分配）、`Dismiss` /
  `DismissAll`、`Tour` 不设 `TourCurrent` 时的内部状态路径此前无测试覆盖，已补
  （`ant/feedback_key_test.go`）。
- **文档残留修正**：README 控件覆盖表（Rating / Spinner / Breadcrumbs / 补列 Link）、
  `docs/articles/ant-design-for-go.md` 示例（`ant.Input` → `ant.TextInput`）。

### 变更（此前迭代）

- **API 只保留 antd 命名的单一入口，移除全部兼容别名**（项目未到 1.0，兼容不是目标）：
  - `Breadcrumbs(c, []string, chosen)` → `Breadcrumb(c, []BreadcrumbItem, opts...)`（纯文字项 `ant.BreadcrumbCrumb("…")`）；
  - `Tabs(c, &sel, []string)` / `TabsItems` → `Tabs(c, &sel, []TabItem, opts...)`（`ant.Tab("…")`）；
  - `Steps(c, &cur, []string)` / `StepsItems` → `Steps(c, &cur, []StepItem, opts...)`（`ant.Step("…")`）；
  - `AvatarEl` / `AvatarStyled` → `Avatar(c, name, opts...)`（新增 `AvatarImage(img)`）；
  - `CheckboxAll` / `CheckboxState` → `CheckboxIndeterminate`；
  - `NumberInputV` → `NumberInput`，`ProgressLine` → `Progress`，`RangeSliderDouble` → `RangeSlider`，`ImageEl` → `Image`，`Autocomplete` → `AutoComplete`，`Rating` → `Rate`，`Spinner` → `Spin`，`DateInput` / `TimeInput` → `DatePicker` / `TimePicker`，`Split*` → `Splitter*`；
  - 删除无独立必要的入口：`PrimaryButton`（用 `Button(c, label, Primary())`）、`ColorWell`（用 `ColorPicker`）、`MenuButton` / `PopoverMenuButton`（用 `Dropdown` / `DropdownButton`）、`AlertDialog`（用 `Modal` / `Confirm`）、`ToggleBase`、`SplitButton` / `PrimarySplitButton`（用 `Dropdown(c, label, items, DropdownButton(Primary()))`）、`StepSlider`（用 `Slider(c, &v, lo, hi, NumberStep(n))` / `NumberMarks`）。
  - 文档：02-widget-mapping §9.1 命名约定改为「以 antd 命名为准、只保留一个入口」；08-migration / 10-checklist 同步。
- **「原生补充」控件归档**：MyGo 有、antd 没有的控件集中在 `ant/native_skins.go`（原 `mygo_aliases.go`，头注释含分类表与保留理由）与 `ant/subpackages.go`，每个控件注释标明「无 antd 对应物」及原因；示例分组改名「原生补充」，每个示例说明归类理由，并补齐 Scroll / RichText / SVGIcon / TextInputBuffer / FindBar 示例（BackButton / ForwardButton 需 ui.Router，Video / WebView / NativeView 需平台资源，仅在注释中说明用法）。控件页名同步为 antd 命名（DatePicker / TimePicker / AutoComplete / Rate）。

### 新增

- **统一入口包 `ant`（使用者只需一个 import）**：门面现在同时导出 `widgets` / `theme` / `extra` / `icon` 的全部符号（588 个），`go get …/ant@latest` + `import "…/ant"` 即可用控件、主题、缺口控件与图标，不再需要同时 import 四个包。
  - `tools/genfacade` 支持多源包：签名里的自有类型自动加包前缀、泛型函数保留类型参数（`ant.Radio[T]`）、跨包重名显式改名——图标常量与控件同名时加 `Icon` 前缀（`ant.IconCalendar` / `ant.IconUpload` …），`widgets.Icon`（收 `*ui.SVG`）改名 `ant.SVGIcon`。
  - 示例、Gallery、教程、README（中英）全部改为单包引入；`samples` 的 `Package` 标注统一为 `ant`，文档站的 pkg.go.dev 链接指向门面。
  - 门面只做别名 / 转发（该版本四个源包仍可直接导入；v0.7 起已下沉到 `internal/`，见上方“实现包下沉”一条）。
  - 3 个示例的展示代码从 `theme.Apply(...)` 变为 `ant.Apply(...)`，对应 12 张基线已重新生成（纯文案差异）。
- **文档统计守卫**：新增 `tools/docsite/stats_test.go`，用真实注册表对比 README / docs 里手写的「控件页数 / 片段数 / 截图基线张数」，漂移即失败；顺带把过期的 288 片段 / 1132 基线修正为 291 / 1144。
- **覆盖率与选项冒烟测试**：新增 `widgets/options_test.go`、`extra/options_test.go`、`theme/options_test.go`，逐一启用此前未被执行的 Option（按钮色/变体、卡片、折叠、空状态/骨架、表单布局、Tour/Anchor/FloatButton、Transfer/TreeSelect/Upload 等），包覆盖率 79.4% → **85.6%**（达到 awesome-go 的 80% 门槛）。
- **对外推广材料**：新增 `docs/articles/ant-design-for-go.md`（可直接发布的技术文章：架构、三条硬约束、Gallery、Token 导出、与 Fyne/Gio 选型对比）与 `docs/meta/awesome-go.md`（收录门槛逐条对照、当前差距、条目文本与 PR 模板、渠道清单）。
- **包管理器分发**：新增 `packaging/`（Homebrew formula 与 Scoop manifest 模板 + 一次性配置说明）与 `tools/pkgmeta`——读取 Release 的 `SHA256SUMS` 渲染出 `mygo-ant-design-gallery.rb` / `.json`，Release 工作流的 `packaging` 任务自动上传附件；配置 `PACKAGING_PUSH_TOKEN` 后还会把清单推到 `homebrew-tap` / `scoop-bucket`。README「本地运行 Gallery」补 `brew install` 与 `scoop install` 两条命令。
- **在线预览首屏**：加载页改为进度条 + 「已下载 x / y MB」（按 gzip 字节与 `Content-Length` 计算），并跟随系统亮暗；Release 构建默认 `WEB_EXCLUDE_NATIVE=true`，web 产物 gzip 7.0 MB → 5.3 MB（-24%），native 示例的截图与代码仍在静态文档页可查。附实测结论：`-ldflags "-s -w"` 无变化（29.98 MB → 29.98 MB），TinyGo 暂不可行（原因见 FAQ）。
- **截图基线跨平台容差比对**：新增 `internal/golden`（单通道差 > 32 才算不同像素、占比 ≤ 25% 通过，`GOLDEN_DIFF_DELTA` / `GOLDEN_DIFF_RATIO` 可覆盖），并把差异包围盒写进报告；`GOLDEN_TOLERANCE=1` 时 `TestGalleryBaselines` / `TestControlScreenshots` 在非基线平台改走容差比对，CI 新增 `visual` 任务在 Ubuntu（预装 `fonts-noto-cjk`）与 macOS 上运行，macOS / Linux 贡献者也能本地发现布局坍塌类回归。
- **设计 Token 导出（CSS Variables / JSON）**：`theme.Export` / `theme.ExportCSS` / `theme.CSSVarName` 把 `AntToken` 转成 antd v5 命名的键值对与 CSS 自定义属性；新增 `tools/tokens`（`make tokens`）生成 `tokens/light-standard.json`、`dark-standard.json`、`light-compact.json`、`dark-compact.json` 与 `tokens.css`（`:root` + 4 个 `.ant-<预设>` 类）。CI / `make check` 用 `-check` 守卫过期，Release 附带 `mygo-ant-design-tokens-<版本>.zip`，静态文档站 `/tokens/` 与页脚「设计 Token（CSS）」可直接下载。
- **Godoc Example 扩充到 14 个**：新增 `ExampleSelect` / `ExampleSelectMulti` / `ExampleTabs` / `ExampleModal` / `ExampleDrawer` / `ExampleNotification` / `ExampleSteps` / `ExamplePagination`（`widgets`）与 `ExampleTree` / `ExampleUpload` / `ExampleCarousel`（`extra`），全部用 `ui.NewTester` 渲染并带真实 `// Output:`，pkg.go.dev 上可直接运行。

### 变更

- **实现全部并入 `ant/`，不再有生成门面（破坏性：仅影响直接导入 `internal/*` 的仓库内代码，`ant` 的公开 API 不变）**：
  `internal/{widgets,theme,extra,icon}` 四个包的源码与 `internal/variant.go` 直接移入 `ant/`，统一为 `package ant`；删除 `tools/genfacade`、`ant/generate.go` 与 CI 的门面过期检查，**改导出符号后不再需要 `go generate`**。
  - 对外符号与原门面完全一致（含 `SVGIcon`、`IconCalendar` 等改名）；`internal/` 只保留共享 helper（度量、填充色、`SelectionBg`、静态检查、内化二维码、golden）。
  - `internal/check` 改为扫描 `ant/`（豁免 `preset.go`、`icons_gen.go`、`icon.go`、`variant.go`）；CI 的竞态 / 覆盖率口径改为 `./ant` + `./internal`。
  - samples / gallery / tools 中对四个包的直接导入改为 `ant`；README（中英）、AGENTS、CONTRIBUTING、FAQ、设计文档同步。

- **README 改为英文主文档**：`README.md` 重写为英文（定位、架构、安装、快速开始、主题、Token、控件覆盖、目录结构、开发与发版），中文作为补充放在 `README.zh-CN.md` 并在两处互相链接；删除 `README.en.md`。`gallery/quickstart_test.go` 现在同时校验中英两份 README 的「快速开始」代码块。
- **实现包下沉 `internal/`（破坏性）**：`widgets` / `theme` / `extra` / `icon` 移到 `internal/` 下，`ant` 成为**唯一可导入**的包（Go 的 internal 规则在编译期保证）。目录/包名不一致随之消失（`internal/widgets` 的包名就是 `widgets`）。
  - `tools/genfacade` 源目录改为 `internal/*`；`//go:generate` 移到 `ant/generate.go`，命令变为 `go generate ./ant`。
  - 样式铁律检查、CI、Makefile、CONTRIBUTING/AGENTS、中英 README、FAQ、文章与设计文档同步；`internal/check` 扫描目录改为 `internal/widgets` + `internal/extra`。
  - 若你曾直接 import `…/widgets`（包名 ant），请改为 `…/ant`，符号名不变（`widgets.Icon` → `ant.SVGIcon`、图标常量重名项加 `Icon` 前缀的规则不变）。
- **目录结构按开源惯例整理**：
  - `docs/` 分目录：`design/`（01–10 与 antd 差距分析）、`guides/`（FAQ）、`tutorial/`、`articles/`、`decisions/`（ADR）、`meta/`（改进分析、投递材料）；新增 [docs/README.md](docs/README.md) 导航页。
  - 截图基线从 `samples/golden/` 移到 `samples/testdata/golden/`（Go 约定的 `testdata`，不被工具链与 `go list ./...` 当作包）。
  - 开发命令目录 `scripts/` 更名为 `tools/`（genfacade / genicons / tokens / pkgmeta / docsite / package / releasenotes / visualcheck / statecapture），Makefile、CI、`go:generate` 与文档中的路径同步更新。

- **API 统一（破坏性，迁移见 [docs/08](docs/design/08-migration.md)）**：把 12 个「位置参数 ≥ 4」的构造函数改为「必要状态 + Option」，规则写入 `AGENTS.md`（位置参数最多 3 个，取值范围/步长/外观/行为一律走 Option）：

  | 旧签名 | 新签名 |
  | --- | --- |
  | `NumberInputV(c, &v, lo, hi, step, opts...)` | `NumberInputV(c, &v, NumberRange(lo, hi), NumberStep(step), opts...)` |
  | `NumberInput(c, &v, lo, hi, step, opts...)` | `NumberInput(c, &v, NumberRange(lo, hi), NumberStep(step), opts...)` |
  | `Stepper(c, &v, lo, hi, step, opts...)` | `Stepper(c, &v, NumberRange(lo, hi), NumberStep(step), opts...)` |
  | `StepSlider(c, &v, lo, hi, step, opts...)` | `StepSlider(c, &v, NumberRange(lo, hi), NumberStep(step), opts...)` |
  | `RangeSlider(c, &lo, &hi, lo, hi, step, opts...)` | `RangeSlider(c, &lo, &hi, NumberRange(lo, hi), NumberStep(step), opts...)` |
  | `RangeSliderDouble(c, &lo, &hi, lo, hi, step, opts...)` | `RangeSliderDouble(c, &lo, &hi, NumberRange(lo, hi), NumberStep(step), opts...)` |
  | `DecimalInput(c, &s, lo, hi, step, opts...)` | `DecimalInput(c, &s, DecimalBounds(lo, hi, step), opts...)`（字符串，空串表示不限制） |
  | `Meter(c, v, lo, hi, levels)` | `Meter(c, v, MeterRange(lo, hi), MeterLevels(levels))` |
  | `Notify(c, title, desc, action, onAction, opts...)` | `Notify(c, title, desc, NotifyAction(action, onAction), opts...)` |
  | `Confirm(c, &open, title, msg, onOk)` | `Confirm(c, &open, title, msg, OnOk(onOk))` |
  | `FindBar(c, &open, &query, matches, &current)` | `FindBar(c, &open, &query, FindBarMatches(n), FindBarCurrent(&current))` |
  | `GridView(c, &st, n, minWidth, height, item)` | `GridView(c, &st, n, item, GridMinWidth(w), GridHeight(h))` |

  不传区间/步长时的默认值与旧行为一致（`0–100`、步长 `1`；金额输入不限制），截图基线与示例像素无变化。`samples/`、`gallery/`、教程与 `docs/08` 均已同步。

### 重构

- **拆分 `widgets/select.go`（1058 行）**：按控件拆为 `control.go`（通用选项与配置）、`checkbox.go`（Checkbox / CheckboxAll / Radio）、`switch.go`、`slider.go`（Slider / RangeSliderDouble / Rate）、`segmented.go`（Segmented / Toggle / ToggleGroup）、`select.go`（单选 + core）、`select_multi.go`、`select_search.go`、`combobox.go`（Combobox / AutoComplete）。纯文件移动，不改任何导出 API 与行为。
- **`tools/genfacade` 按符号名排序输出**：门面内容与「符号写在哪个文件」解耦，拆文件/改名不再产生无意义 diff（`go generate ./ant` 幂等）。

### 修复

- **目录重构后的全面一致性检查**：补齐 `internal/` 迁移遗漏的引用——`.github` 的 Issue/PR 模板、`.gitignore` 注释、视觉审计技能文档、设计文档 01–10/ADR 里的包限定调用（`theme.Apply`→`ant.Apply`、`extra.Tree`→`ant.Tree` 等）、`mygo.json` 版本（0.5.4→0.6.0）、Homebrew 模板注释（`scripts/pkgmeta`→`tools/pkgmeta`，tap 仓库已同步）；`docs/meta` 的分析/总结补了「路径为当时状态」的阅读提示。设计文档中已删的旧文件（`mygo_names.go` 等）保留为历史记录。
- **日历示例的截图随日期漂移**：`ui.Calendar` 会给「今天」描边，示例原先展示 2026 年 11 月且当天正好落在网格的 12 月溢出区，跨过午夜后 8 张基线全部失效。两个日历示例改为固定在过去月份（2026-06），基线重拍并补了说明（docs/design/07 §8）。

- **Scoop 清单缺 `extract_dir`**：Windows 归档内含单层目录（`mygo-ant-design-gallery-<版本>-windows-amd64/`），Scoop 默认在原位解压，`bin` 会找不到 exe。manifest 补 `extract_dir`（含 `autoupdate` 的版本变量），`pkgmeta` 测试同步断言。
- **重跑旧 tag 时新任务报错**：`tokens` / `packaging` 任务改用 `tools/` 下的新脚本，早于 v0.7.0 的 tag 没有它们。现在检测到目录不存在时打印说明并跳过，历史版本重跑不会变红。
- **`release.yml` 被 GitHub 判定为 Invalid workflow file**：`secrets` 上下文不能出现在 `if` 表达式里（`if: ${{ secrets.PACKAGING_PUSH_TOKEN != '' }}`），改为在 shell 内判断变量是否为空；CI 新增 `actionlint` 步骤，工作流语法错误在 PR 阶段即可发现。
- **`theme.WithoutFocusRing()` 无效**：桥接层先置空 `Focus` 再调用 `WithAccent`，后者重算焦点色把它覆盖掉，导致静态截图场景仍画焦点环。改为 `WithAccent` 之后再置空，并由 `theme/options_test.go` 断言 `Focus == ui.Transparent`。

- **tag 触发的 Pages 部署仍被环境策略拒绝**：GitHub 的「部署分支与标签」规则要求分支与 tag **分别配置**（`type: branch|tag`），此前加的 `v*` 是 branch 类型规则，v0.6.0 发布时 Pages 任务依旧 0 步失败。已改为 tag 类型规则 `v*`（保留 branch `main`），v0.6.0 的 Release 工作流重跑后部署成功。
- `tools/genfacade` 输出直接 gofmt 格式化；`go:generate` 在包目录内运行需显式 `-src .`，修复 CI 中「gofmt 检查」步骤门面 diff 误报。
- wasm 首页 canonical / og:url 补末尾斜杠，与 Pages 实际地址一致。

## [0.7.1] - 2026-12-03

### 变更（破坏性）

- `SizeKind` 零值重构：零值即中档（`TableSize(ant.Small)` / `AvatarSize(ant.Small)` 此前失效）；
  控件可见文案全量接入 `Locale`；语义枚举统一与一批 API 易用性改进（完整清单已并入上方 1.0.0 小节）。
- CI：`deploy-pages` 查找 artifact 的已知竞态改为带退避重试；清理 golangci-lint 告警。

## [0.7.0] - 2026-12-03

### 变更（破坏性）

- **API 只保留 antd 命名的单一入口**：移除全部兼容别名（`Breadcrumbs` / `TabsItems` / `StepsItems` /
  `AvatarEl` / `NumberInputV` / `Rate` / `Spin` / `DatePicker` …）与 `SplitButton` / `PrimarySplitButton` /
  `StepSlider` 入口，统一走 `DropdownButtonStyle` 与 `Slider` + `NumberStep` / `NumberMarks`。
- MyGo 有、antd 没有的控件归档为「原生补充」分组（`ant/native_skins.go`），每个控件注明无 antd 对应物。
- 视觉按 antd 6.7.2 逐控件对齐（第 5–14 轮审核，99 页全部通过）：Alert / Timeline / Collapse / List /
  Tag / Badge / Card / Descriptions / Statistic / Avatar / Empty / Result / Progress / Modal / Drawer /
  Tooltip / Popover / Table / Tree / Upload / Transfer / Notification / Skeleton 等；`RangeSlider` /
  `ColorPicker` 触发器 / `CheckboxGroup` 主框 / `Rating` 改为自绘 antd 样式。

## [0.6.1] - 2026-12-03

### 变更（破坏性）

- **统一入口包 `ant`**：一次 `import "…/ant"` 即可用控件、主题、缺口控件与图标；随后实现全部并入
  `ant/`（不再有生成门面与 `go generate` 步骤），旧的四包入口下沉到 `internal/`。
- 位置参数 ≥4 的 12 个构造函数改为 Option（如 `NumberInput(c, &v, ant.NumberRange(…), ant.NumberStep(…))`）。
- 新增 Homebrew / Scoop 清单生成与自动发布、截图基线跨平台像素容差比对、文档统计守卫；
  README 改为英文主文档、中文作为补充；在线预览首屏减重 24% 并显示下载进度。

## [0.6.0] - 2026-12-02

### 新增

- **静态控件文档站**（`tools/docsite`）：复用 `samples` 注册表与截图基线，为 99 个控件页生成可被搜索引擎索引的 HTML（中英文名 / 简介 / 示例代码 / 截图 / 在线体验深链），附控件目录、`sitemap.xml`、`robots.txt`、`llms.txt`、favicon 与 OG 图片；随 Release 的 `pages` 任务一起部署到 <https://lishuangquan1987.github.io/mygo-antdesign/controls/>。wasm 首页补 `lang="zh-CN"`、description / canonical / OG 标签与 `<noscript>` 文档入口。
- **`ant` 门面包**：`import "github.com/lishuangquan1987/mygo-antdesign/ant"` 无需再起别名；由 `tools/genfacade` 从 `widgets` 导出符号生成（`go generate ./ant`），`ant/facade_test.go` 与 CI 守卫保证不过期。
- **文档**：英文 `README.en.md`；`docs/guides/faq.md`（平台依赖 / 字体 / Wayland / Gatekeeper / wasm 浏览器要求 / 状态管理 / 基线平台）；`docs/tutorial/01-getting-started.md` 入门教程（3 个完整程序，`docs/tutorial/tutorial_test.go` 在 CI 中逐块编译）；`widgets/doc.go`、`extra/doc.go` 独立包注释。
- **Godoc Example**：`ExampleButton` / `ExampleInput` / `ExampleForm` / `ExampleTable` / `theme.Example`，pkg.go.dev 可直接运行。
- **发布**：Release 附件附 `SHA256SUMS`（新 `checksums` 任务按实际附件生成）与 SLSA 构建来源证明（`actions/attest-build-provenance`）；`tools/releasenotes` 从 CHANGELOG 生成 Release notes；README 补 `go install`、校验与证明验证说明。
- **社区**：新增 `CODE_OF_CONDUCT.md`（Contributor Covenant 2.1）与 `NOTICE.md`（第三方许可汇总：go-qrcode、@ant-design/icons、依赖许可）；README 增加商标免责声明、「稳定性」小节（0.x API 承诺）、FAQ / 教程入口、Discussions 与 `good first issue` 引导；开启 GitHub Discussions、补齐 16 个 topics、homepage 指向在线预览站、关闭空 Wiki、合并 3 个 Dependabot PR、新建 8 个贡献者 Issue。
- **工程**：`Makefile` 新增 `lint` / `style` / `docsite` 目标，`check` 拆为 fmt-check / vet / lint / test / style；CI 改为 PR + push main 触发，Go 矩阵覆盖最低版本与最新稳定版，gofmt 步骤内校验门面是否过期；`go.mod` 下限由依赖决定为 1.27.3。
- **文档口径**：README 构造函数数 141+7 → 150+7（按 `func X(c *ui.Context…)` 统计），截图基线 manifest 路径修正为 `samples/testdata/golden/controls/manifest.json`，快速开始与 `gallery/quickstart.go` 统一为 `ant` 别名。

- **文件按功能重命名**：`widgets/gaps2.go` → `feedback_more.go`、`mygo_names.go` → `mygo_aliases.go`、`native_packages.go` → `subpackages.go`、`new_features_test.go` → `antd_parity_test.go`、`gallery/audit2_test.go` → `audit_screenshots_test.go`；`mygo.json` 版本 0.1.0 → 与 Release 同步。

### 修复

- **发布后网站仍是旧的**：根因有二——`github-pages` 环境的「部署分支策略」只允许 `main`，tag（v0.5.2 / v0.5.3）触发的 Pages 部署在执行任何步骤前即被拒绝（0 步运行、2 秒失败）；且其后 `175b82c` 直接删除了 Pages 工作流，Release 只上传安装包，预览站彻底不再更新（线上停留在 v0.5.3）。现已修复：环境的部署分支策略放行 `v*` tag；`release.yml` 恢复 Pages 部署为 `pages` 任务，发布 Release 与手动触发（填 tag）两个入口都会「重传安装包 + 重新部署在线预览」，README 恢复在线预览链接与徽章。

### 变更

- **发布入口**：发布 Release 与 Actions 页面手动触发（填 tag）两个入口都会同时「重传安装包 + 重新部署在线预览」，预览站与安装包始终同版本。

## [0.5.4] - 2026-12-02

### 变更

- **MyGo 升级 v0.10.0 → v0.11.1**：`go build/vet/test` 全绿，仅 2 张基线（「表单内日期」紧凑档）有 6×6 像素的文字光标杂色差异、无布局位移，已重生成。
- **发布流程只保留 Release 一个 workflow**：删除 Pages 工作流（当时因 tag 触发的部署被环境策略拒绝而移除；已在 Unreleased 中恢复并修复根因）。

## [0.5.3] - 2026-12-02

### 修复

- **发布收敛为 release 单一入口**：push 不再触发 Actions，Actions 页面只保留 Release 一个按钮；修复 Pages 工作流 heredoc 缩进导致的构建失败（tag 触发的部署被环境策略拒绝这一根因当时未解决，见 Unreleased）。

## [0.5.2] - 2026-12-02

### 新增

- **i18n**：`internal.Locale` + `ant.SetLocale`（antd ConfigProvider locale 的轻量等价物），「确定 / 取消 / 暂无数据 / 共 N 条 / 移到右侧 / 跳转到页…」等全部默认文案可替换，默认仍为简体中文。
- **控件能力**：`DateRangePicker`（起止倒挂自动交换）；`TableColumn.Comparator` 自定义排序比较器；`PaginationQuickJumper` 页码快跳；`FormItemDepends` 跨字段校验；`SkeletonActive` 呼吸动画；`UploadPicker` 可注入文件选择器（绕开阻塞式系统对话框，Tester 可回归）。
- **自绘统一**：`AutoComplete` 不再透传原生，改走自绘触发器 + 候选面板（与 Select 同款观感），按输入过滤候选（antd 默认 filterOption）。
- **动效**：Carousel 切页滑入（250ms，ReduceMotion 直接就位）；Descriptions bordered 真实网格线 + 浅灰标签列；ImageEl 预览工具条（缩小 / 放大 / 旋转 / 重置）。
- **无障碍**：Switch（RoleSwitch + 朗读名）、分页箭头（上一页 / 下一页）、Image 预览按钮补 `Label`；新增 `AriaLabel` 选项与 `TestAccessibilityRoles` 回归。
- **工程**：CI 新增 golangci-lint（`.golangci.yml`，当前 0 告警）、`-race` 竞态检测与覆盖率统计；`skip2/go-qrcode` 内化到 `internal/qrcode`（MIT，保留 LICENSE），本库实现零第三方依赖；新增 `BenchmarkSelect1k` / `BenchmarkInput` / `BenchmarkSkeleton` 渲染基准；动画示例冒烟回归（推进时间多帧渲染 + 帧收敛断言）；Select / Combobox 键盘导航测试；Gallery 基线新增「暗色 × 紧凑 × 大字号」组合（基线平台首跑生成）；wasm 在线预览支持 `#/页名` 深链直达控件页；补 `CONTRIBUTING.md` / `SECURITY.md` 与 API 弃用策略。
- **控件能力补全（对齐 antd）**：`Loading`（Switch 加载态，轨道内旋转指示、期间不可切换）、`SliderMarks`（滑轨刻度标注）、`TreeAllExpanded`（受控展开，外部布尔值统一控制全部分支）。
- **示例补全**：按钮式单选（ToggleGroup 等价 Radio.Button 组）、开关加载中、滑块刻度、受控展开树；示例总数达 291 片段 / 99 控件页。
- **能力补全（对齐 antd v5）**：Table 自定义单元格 `TableRender` + 分页 `TablePagination` + 虚拟滚动 `TableVirtual`；Form 即时校验 `FormItemValue`/`FormItemRules`（必填/长度/正则/自定义）；`SelectMulti` 多选、`SelectSearch` 可搜索下拉；Tabs `TabsOnChange`/`TabsCard`；Pagination `Disabled`/`ShowTotal`/`PageSize`；Carousel `Autoplay`/`Arrows`/`Dots`；Upload `Extensions`/`MaxCount`；Transfer `Searchable`；`BadgeStatus` 状态点；Statistic `Formatter` 与千分位；Timeline `Pending` 待办节点；Message/Notify 类型与时长；Notification 类型图标；选择类控件统一占位 `Placeholder`。
- **Gallery 示例**：为新能力补齐 14 个示例（Tabs 卡片式页签、Pagination 选项、Select 多选与可搜索、Badge 状态徽标、Timeline 待办节点、Statistic 格式化、Form 即时校验、Notification 类型、Table 行多选与自定义单元格、Upload 类型与数量限制、Transfer 搜索、Carousel 箭头与自动播放），全部随页入库、代码即源码。

### 修复

- **列表选中行**：`ListState.Selected` 由 MyGo 用主色实底画整行，行内文字仍是正文色（黑字压主色蓝，几乎不可读）。选中行改为 antd 的浅主色底（`colorPrimaryBg`），正文色保持可读；多选与单选共用同一底色。
- **开关**：关闭态滑块被 `ButtonBase` 的默认主轴居中浮在轨道中间（开启态靠 Margin 侥幸贴边）。轨道改 `Justify(Start)`，滑块贴左 2px；关闭态轨道色从 `Border`(#d9d9d9) 改为 antd 的 25% 正文色(#bfbfbf)，白滑块不再「消失」在轨道里。
- **滑动条**：MyGo 原生手柄是 20×16 白色胶囊、只有一层 8% 阴影勾边，白卡片上几乎看不见。改为自绘 antd 手柄（14px 白圆 + 2px 主色环）与 4px `fillSecondary` 轨道，`OnChange`/禁用语义不变。
- **Tooltip 悬停无提示**：`Theme.Inverse` 留零时由引擎回退到 Text，控件里读到的却是零值（全透明），气泡成了「透明底 + 透明字」。改用 `internal.InverseFill/InverseText` 做同样的回退。
- **Tour 没有遮罩**：引导卡片只是一张浮卡，看不出「在引导」。补 antd 的全屏遮罩（黑 45%）并给卡片加浮层阴影；Drawer 遮罩同步改用 `internal.Mask`（原先暗色下会派生出一层浅灰遮罩）。
- **固定表头示例被裁**：`TableVirtual(40)` 比一行还矮，首行文字被表体视口裁掉半行；改为 `Space(30)`（约 3 行）。
- **菜单类选项居中**：Mentions 候选、SelectMulti 选项用 `ButtonBase` 但没定主轴对齐，复选框 + 文字整块居中在面板里；改 `Justify(Start)` 与菜单项一致。
- **浮层灰底**：MyGo 用 `Theme.Background` 画浮层面板（`stylePanel`）、窗口底与未选中复选框，而桥接层把 `Background` 映射成了页面底色 `colorBgLayout`（亮 `#f5f5f5` / 暗 `#000`），于是 Select 多选、Popconfirm、Popover、Cascader、TreeSelect、Mentions、日期/时间面板、取色板、TokenField 候选、Tour 卡片全部带一层页面灰。现在 `Background` 映射为容器色 `colorBgContainer`，页面底色改由 `internal.LayoutBg` 显式提供（Gallery 内容区、Segmented 承托底、表头/斑马纹、滑轨槽等 20 处派生同步迁移）。
- **浮层尺寸**：`ui.Popover` 默认给面板 `MinWidth(锚点宽)` + 页面灰底；自绘浮层改走 `ui.PopoverBase` + `internal.PopupPanel`，面板按内容宽度、容器色、1px 描边与轻阴影（Select 多选面板从整行宽收回到 224px 内容宽）。
- **字号下限（可读性）**：控件/示例/Gallery 里原本用 `internal.Rem(t, 0.86/0.9/0.95)` 直接设文本字号，紧凑档（基准 12）会算成 10–11px，DirectWrite 下笔画发虚。全部文本字号改走 `internal.FontText`（自带 12px 下限，antd `fontSizeSM`），紧凑档实测小字号节点 173 → 0。
- **静态检查**：`internal/check` 新增「文本字号低于 12px」规则（`FontSize(10)` 与 `FontSize(Rem(…, <1))`），防止再退化。
- **Gallery 工具条**：并排对比入口（docs/06 F2）此前只有 `g.compare` 状态、没有 UI 入口，文档承诺的亮暗/密度并排对比无法触达；工具条补回「对比：单栏 / 亮暗 / 密度」，并让总览页也具备主题 / 尺寸 / 品牌色工具条（原先总览页无法切主题）。
- `samples/divider` 垂直分割线示例改用 `internal.ControlHeight` + `t.Space`：裸 `Height(32)` 在大尺寸（按钮 40）下比控件矮一截。
- README 构造函数数 144→148（与 docs/06 对齐）；CHANGELOG 0.6.0 未打 tag 移入 Unreleased；docs/06 三处过期表述（逐控件示例 / IDE 示例 / 逐控件基线）清理。
- `docs/design/antd-demo-gap.md` 按 `samples.Pages()` 重算：99 页 / 291 片段 / 聚合 308 处，汇总表逐行更新。
- README 截图基线平台声明修正：基线由 Windows 生成（`samples/testdata/golden/controls/manifest.json` 为准），Linux / CI 只渲染不比对。
- Pagination 快跳输入框嵌套在行容器内时 `Submitted()` 不传播的坑：改用 `OnSubmit` 回调（排坑记录见 docs/06 §11.4）。
- **按钮交互态色阶**：outlined/dashed/text/link 变体的 hover 原先用派生色（#1369E0，偏暗）或直接用 active 色，与 antd v5「hover 提亮一档（5 号色 #4096FF）、active 加深一档（7 号色 #0958D9）」不符。`internal.ButtonPalette2` 中四类变体统一改为 `lighten`/`darken` 派生，实底/描边/文字/链接 hover 一致提亮、pressed 一致加深。
- **控件页示例收敛**：删去「更多录入控件」大杂烩片段（同时演示 Hyperlink/DecimalInput/SearchField/Stepper/TokenField/EditableText/Calendar 7 个控件，被复制到 7 个控件页，页面内容与标题不符）。SearchField、Stepper 各自新增专属示例，Calendar 恢复为「基础日历」，`pageOverrides` 同步清理该映射。
- **逐示例截图基线孤儿清理**：示例索引位移后 280 个旧基线文件不再被引用，按合法文件名集合删除；新增 148 个。
- `Watermark` 把水印铺满整个窗口（含侧栏与工具条）：覆盖层改用宿主矩形，只在包裹内容内平铺。
- `FormItemRequired` 只画必填星号、不参与校验（标了必填却放行空值）：星号同时作为「必填」规则，空值即报错。
- `Pagination` 禁用态看不出禁用（选中页码仍是主色实底）：文字与选中底色一并置灰。
- `Select` 触发器右侧下拉箭头被单行文本挤出可视区：文本改 `Grow(1)`，箭头稳定贴右端。
- `UploadExtensions` 需要写「.png」才匹配：改为带点/不带点等价，均不区分大小写。
- Gallery 的 Form 示例用函数内局部变量存值，每帧重建导致输入被清空：改用 `ui.Local` 跨帧保存。
- `TableVirtual` 的 30 行门槛去掉：现在等价于 antd 的 `scroll.y`（任何行数都可限高滚动）。

### 变更

- **性能**：`icon.Icon` 增加解析缓存（mygo 的图片缓存以 `*SVG` 指针为键，此前每帧重复解析且栅格化缓存全程 miss）。
- **视觉统一**：Button loading 走 `ant.Spin`；Alert/Notification 图标改为 SVG + 矢量字形；Stepper/Statistic 趋势/搜索框/表格排序/级联箭头改用 icon 包 SVG。
- **一致性与可维护性**：`Confirm` 改用自绘 Modal（与 Modal 同一观感）；`sample.Register` 重名 panic、`All()` 返回副本、新增 `Sample.Page` 声明式页归属；Gallery 拆分为 app/sidebar/home/codepanel/compare，对比模式补 Scroll 兜底；快速开始与 README 逐字同源（测试守卫）。

## [0.5.1] - 2026-11-27

### 新增

- **Gallery 每控件一页**：`samples/pages.go` 把 13 组 / 84 片段聚合为 **99 个控件示例页**（页名对齐 antd 官网、MyGo 命名优先，同控件多片段合并、一片段多控件展开共享代码）；侧栏「开始」首页入口 + 每控件条目（含示例数）；新增首页（主视觉 / 特性卡片 / 统计 / 快速开始）；新增 `docs/images/home.png`。
- **控件改造清单** `docs/design/10-checklist.md`：MyGo 原生控件（111 个构造函数，含 Base 底座结论）与 antd 缺口控件（35 个）的双清单打勾总览，全部完成；后续新增控件先加 `[ ]` 再打勾。

## [0.5.0] - 2026-11-27

### 变更

- **UI 细节对齐 antd v5**：自绘 Table（表头底色/16px 内边距/行分隔线/悬停选中/排序 caret）、自绘 Tabs（32px 间距/主色下划线）、Input 双边框与焦点环修复、Progress 线形换算与环形 120px、Alert 语义图标、Card/Modal 间距与阴影、Gallery 整体重构（品牌区/搜索/分类目录/工具条/卡片/暗色截图）。详见 [docs/09](docs/design/09-antd-parity.md)。
- **第二批控件校准**：Pagination（32×32 页码 + 翻页箭头 + 悬停主色描边）、Steps（32px 图标/2px 连线）、Empty/Result（64/72px 插画、14/24px 文字）、FormItem（纵向标签 + 红色必填星号 + 24px 项距）、Collapse（44px 头 + `#fafafa` 底）、Checkbox（8px 间距 + 标签可点击）。
- **第三批校准**：Drawer（378px 宽/56px 头/24px 体）、List（12/16 内边距 + 悬停选中）、Descriptions（14px 标签 + 16px 内边距）、Timeline（10px 圆点/2px 连线）、Gallery 默认窗口 1280×800。
- **第四批校准**：Switch 自绘 44×22 轨道 + 18px 滑块（补鼠标悬停单测）；Tooltip 补充悬停交互测试（箭头受原生 tooltip 层限制，记录在 docs/09）。
- **第五批校准**：Tag（22 高/7 内边距/关闭按钮悬停反馈）、Badge（20×20 角标/12px 字号）、Gallery 新增「字号 小/中/大」全局切换与工具条换行；`theme.WithFontSize` 补充单测。
- **第六批校准**：Select 改为 `ui.SelectBase` 自绘（32px 高/11px 内边距/右侧箭头/32px 选项/选中浅底），保留键盘导航与原有点击交互测试。
- **第七批校准**：Drawer 打开时 220ms 从右侧滑入、Modal 打开时 200ms 缩放淡入（`AnimateTo`，尊重 ReduceMotion）；Drawer 测试补充动画帧断言与等待。
- **第八批校准（extra 缺口控件）**：Transfer（方形复选框/32px 行/40px 浅灰表头/箭头按钮）、Upload（96px 拖放区/40px 图标/16px 文案/文件行悬停）、Cascader/TreeSelect 触发器（chevron 图标 + 悬停主色描边）。
- **第九批校准**：Combobox 改为 `ui.ComboboxBase` 自绘（32px 输入框/11px 内边距/32px 候选面板），修复选中项未写回输入框的问题；AutoComplete 维持原生。
- **MyGo 全量覆盖审计**：docs/02 新增 §九 完整覆盖矩阵（111 个 `package ui` 构造函数逐项状态）与「同类型以 MyGo 命名」规则；新增 `widgets/mygo_names.go` 24+ 个 MyGo 命名入口（Breadcrumbs/Avatar/NumberInput/Progress/Rating/Spinner/RangeSlider/StepSlider/CheckboxGroup/Toolbar/GridView/SplitButton 等）；新增 `samples/native` 分组 5 个示例，示例总数 79、逐示例基线 308 张。
- **第十批：子包与 Buffer 输入适配**：`TextInputBuffer` / `TextAreaBuffer` 复用 Input/TextArea 外框；新增 `widgets/native_packages.go` 适配 `ui/markdown`（Markdown）、`ui/editor`（CodeEditor/DiffView）、`ui/chart`（ChartPlot）、`ui/richtext`（RichTextEditor）、`ui/netimage`（RemoteImage）、`ui/video`（OpenVideo）；`samples/native` 增加 Markdown 示例（共 6 个），示例总数 80、基线 312 张。
- **第十一批：子包示例补齐**：`samples/native` 增加 CodeEditor、ChartPlot、RichTextEditor、RemoteImage 示例（共 10 个）；RemoteImage 因网络依赖加入基线排除表；示例总数 84、基线 324 张。
- **第十二批：按文档计划收尾**：Gallery 新增「尺寸 小/中/大」全局切换，代码区改为 `ui/editor` 只读代码视图（语法高亮 + 行号）；主题新增 `theme.HighContrast()` 高对比预设与 `WithTextInverse`（桥接 `InverseText`）；docs/01、03、04、06、07 的状态与 TODO 同步更新。
- **README 截图更新**：`docs/images/gallery.png`（1280×800 亮色）、`gallery-dark.png`、`quickstart.png` 由 `WRITE_DOCS_SCREENSHOTS=1 go test ./gallery -run TestWriteDocsScreenshots` 重新生成。
- **Release 工作流说明**：`release` 事件使用 tag 内 workflow 版本；旧 tag 失败时可在 Actions 手动触发（main 最新 workflow）并填入该 tag 重传。（后续已取消手动入口，改为只认 `release` 事件，见 Unreleased「发布流程收敛为单一入口」。）

- **README 重写**为标准开源项目结构：徽章、特性、Gallery 本地构建/运行、安装、快速开始、控件覆盖表、主题与密度、开发测试、项目结构、文档索引、发布与贡献。
- **CI/Release 工作流重写**：Release 发布自动构建 5 平台 Gallery 安装包并上传附件；`workflow_dispatch` 支持填入已发布 tag 手动构建并上传到对应 Release；补充并发控制、Release 存在性校验与构建摘要。
- 新增 `Makefile`（`run`/`build`/`test`/`check`/`baselines`）与 `.gitattributes`（统一 LF、二进制标记）。
- Gallery 注册缺失的 IDE 示例分组；截图基线按 LF 源码重新生成。

### 计划中

- 系统亮暗自动跟随（MyGo `ui` 暂未暴露系统外观 API，见 ADR 0002）。
- Gallery 全局尺寸切换（各控件尺寸选项无统一注入点）与 `ui/editor` 代码视图。

## [0.4.0] - 2026-11-27

### 变更

- README 与 CI/Release 工作流重写；Release 打包改为纯 Go 工具（`tools/package`），修复跨平台归档；新增 `Makefile` 与 `.gitattributes`。
- 逐示例截图基线扩展为 4 组合（亮/暗 × 标准/紧凑，288 张）；Drawer/Modal 开场动效；Select 自绘对齐 antd；第二至五批 antd 细节校准。

## [0.3.1] - 2026-11-27

### 变更

- antd v5 细节对齐与 Gallery 重构，重拍 README 截图。

## [0.3.0] - 2026-11-27

### 新增

- **antd 缺口控件（P1）**：`Empty`、`Result`、`Skeleton`、`Statistic`、`Descriptions`、`Timeline`、`Spin`。
- **antd 缺口控件（P2）**：`Tooltip`、`Popconfirm`、`Collapse`、`Form` / `FormItem` / `FormGroup`、`List`、`Sidebar` 系列、`Splitter` 系列、`AutoComplete`、`Drawer`、`ImageEl`、`ColorPicker` / `ColorPanel`、`ProgressCircle`、`Toggle` / `ToggleGroup`、`Affix`。
- **antd 缺口控件（P3）**：`Watermark`、`Mentions`、`Tour`、`Notification`、`FloatButton`、`Anchor`、`BorderBeam`、`Masonry`。
- **原生控件补全包装**：`Hyperlink`、`DecimalInput`、`SearchField`、`Stepper`、`Calendar`、`TokenField`、`EditableText`、`Meter`、`Collapsible`、`Accordion` / `AccordionItem`、`Popover`、`ContextMenu`。
- **主题**：`theme.WithFollowSystem()`（跟随系统强调色/高对比/文字缩放，默认关闭，见 ADR 0002）。
- **Gallery**：侧栏分类分组 + 搜索 + 每组示例数、代码复制按钮、亮暗对比与密度对比、按平台生效的截图基线。
- **示例**：新增 `samples/ide`（紧凑型 IDE 布局）；`tools/visualcheck` 可把任意示例分组渲染为 PNG 供人工核对；每个控件均有示例（12 组 / 74 片段）。
- **逐示例截图基线**：`samples/golden_test.go` 按亮/暗 × 标准/紧凑 4 组合渲染 288 张逐示例 PNG（含平台 manifest），含动画的 2 个示例不纳入逐字节比对。

### 变更

- `samples/testdata/golden/` 改为 3 张稳定基线（亮标准、暗标准、亮紧凑）；并排对比含加载动画，逐帧像素不稳定，改由交互测试覆盖。
- 文档全面校对：版本、计数（106 个控件构造函数 / 12 个分组 / 66 个片段）、API 签名与已知限制。

### 修复

- 截图基线在 Linux CI 上因字体栈差异永久失败：改为带平台清单（`manifest.json`），跨平台只渲染不比对。
- `ant.Toggle` / `ant.ColorPicker` 在拉伸容器中被撑满宽度：改为内部 `Row` 包裹，恢复内容宽度。

## [0.2.0] - 2026-11-27

### 新增

- 缺口控件首批：`Tree`、`Upload`、`Transfer`、`Carousel`、`QRCode`、`Cascader`、`TreeSelect`（`extra/` 包）。
- Release 工作流：5 平台交叉编译安装包，release 后自动附加。
- 截图基线按平台生效（`samples/testdata/golden/manifest.json`）。

- README 快速开始与安装说明重写；文档补充 API 勘误表与状态列。

## [0.1.0] - 2026-11-26

### 新增

- 主题层：`AntToken` → `ui.Theme` 桥接，亮/暗、品牌色、标准/紧凑密度。
- 9 组原生控件换肤：Button、Typography、Divider、布局、输入、选择、数据展示、表格、反馈、导航。
- 44 个 antd 图标常量（`icon/`）。
- Gallery 示例应用骨架 + 全部设计文档（`docs/01`–`docs/08`、ADR）。

[Unreleased]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v2.0.0-rc.2...HEAD
[2.0.0-rc.2]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v2.0.0-rc.1...v2.0.0-rc.2
[2.0.0-rc.1]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v1.0.1...v2.0.0-rc.1
[1.0.1]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.6.0...v1.0.0
[0.7.1]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.7.0...v0.7.1
[0.7.0]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.6.1...v0.7.0
[0.6.1]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.5.4...v0.6.0
[0.5.4]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.5.3...v0.5.4
[0.5.3]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.5.2...v0.5.3
[0.5.2]: https://github.com/lishuangquan1987/mygo-antdesign/compare/0.5.1...v0.5.2
[0.5.1]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.5.0...0.5.1
[0.5.0]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/lishuangquan1987/mygo-antdesign/releases/tag/v0.1.0
