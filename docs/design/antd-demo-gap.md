# Gallery 示例 vs antd 官网 demo：逐组件对照表

> 数据来源：`ant-design/ant-design` 仓库 `master` 分支 `components/<组件>/demo/*.tsx`（2026-11-29 拉取，共 2255 个 demo 条目）；
> 我方数据：`samples.Pages()` 的 99 个控件页、313 个示例片段（跨页复用后按页聚合为 330 处；2026-12-03 重算）。
> 对照方式：按组件目录逐页映射，`_semantic`/`*-debug`/`style-class` 等非演示性文件已剔除。
> **本文为编制时的快照**：表中「我方页」用当时的页名（`Splitter*` / `Hyperlink` / `Input` 等），
> 1.0 定稿改名（Split* / Link / TextInput…）后的现行名见 `docs/design/08-migration.md` §6（v1 归档；改名在 v2 同样适用，v2 迁移见 `docs/design/15-v2-migration.md`）。

## 汇总（缺口降序）

| 我方页 | antd 组件 | 官方 demo | 我方示例 | 缺口 |
|---|---|---:|---:|---:|
| Table | `table` | 55 | 14 | 41 |
| Form | `form` | 45 | 10 | 35 |
| DateInput | `date-picker` | 33 | 4 | 29 |
| SearchInput | `input` | 31 | 2 | 29 |
| TextArea | `input` | 31 | 5 | 26 |
| Confirm | `modal` | 24 | 1 | 23 |
| Select | `select` | 36 | 13 | 23 |
| Cascader | `cascader` | 24 | 2 | 22 |
| Input | `input` | 31 | 10 | 21 |
| Modal | `modal` | 24 | 4 | 20 |
| NumberInput | `input-number` | 24 | 4 | 20 |
| Upload | `upload` | 25 | 5 | 20 |
| Dropdown | `dropdown` | 22 | 3 | 19 |
| Button | `button` | 23 | 5 | 18 |
| Tree | `tree` | 20 | 3 | 17 |
| Drawer | `drawer` | 19 | 3 | 16 |
| FloatButton | `float-button` | 18 | 2 | 16 |
| Image | `image` | 18 | 2 | 16 |
| Tabs | `tabs` | 21 | 5 | 16 |
| Autocomplete | `auto-complete` | 18 | 3 | 15 |
| ColorPicker | `color-picker` | 17 | 2 | 15 |
| Hyperlink | `typography` | 16 | 1 | 15 |
| Mentions | `mentions` | 17 | 2 | 15 |
| Radio | `radio` | 18 | 3 | 15 |
| TimeInput | `time-picker` | 18 | 3 | 15 |
| Badge | `badge` | 19 | 5 | 14 |
| Code | `typography` | 16 | 2 | 14 |
| List | `list` | 17 | 3 | 14 |
| Paragraph | `typography` | 16 | 2 | 14 |
| Progress | `progress` | 18 | 4 | 14 |
| RangeSlider | `slider` | 16 | 2 | 14 |
| Sidebar | `menu` | 19 | 5 | 14 |
| SplitterPercent | `splitter` | 15 | 1 | 14 |
| SplitterVertical | `splitter` | 15 | 1 | 14 |
| SplitterVerticalPercent | `splitter` | 15 | 1 | 14 |
| Steps | `steps` | 22 | 8 | 14 |
| Title | `typography` | 16 | 2 | 14 |
| Tooltip | `tooltip` | 17 | 3 | 14 |
| TreeSelect | `tree-select` | 16 | 2 | 14 |
| Segmented | `segmented` | 17 | 4 | 13 |
| Splitter | `splitter` | 15 | 2 | 13 |
| Slider | `slider` | 16 | 4 | 12 |
| Timeline | `timeline` | 16 | 4 | 12 |
| Anchor | `anchor` | 13 | 2 | 11 |
| Notification | `notification` | 15 | 4 | 11 |
| Pagination | `pagination` | 17 | 6 | 11 |
| Popover | `popover` | 13 | 2 | 11 |
| Space | `space` | 16 | 5 | 11 |
| Alert | `alert` | 16 | 6 | 10 |
| Card | `card` | 16 | 6 | 10 |
| Collapse | `collapse` | 14 | 4 | 10 |
| Message | `message` | 12 | 2 | 10 |
| Popconfirm | `popconfirm` | 12 | 2 | 10 |
| QRCode | `qr-code` | 12 | 2 | 10 |
| Transfer | `transfer` | 14 | 4 | 10 |
| Avatar | `avatar` | 10 | 1 | 9 |
| Calendar | `calendar` | 11 | 2 | 9 |
| Checkbox | `checkbox` | 13 | 4 | 9 |
| Grid | `grid` | 13 | 4 | 9 |
| Result | `result` | 11 | 2 | 9 |
| Spin | `spin` | 11 | 2 | 9 |
| Tag | `tag` | 14 | 5 | 9 |
| Tour | `tour` | 10 | 2 | 8 |
| Descriptions | `descriptions` | 14 | 7 | 7 |
| Breadcrumb | `breadcrumb` | 10 | 4 | 6 |
| Rating | `rate` | 9 | 3 | 6 |
| Skeleton | `skeleton` | 10 | 4 | 6 |
| Carousel | `carousel` | 7 | 2 | 5 |
| Watermark | `watermark` | 6 | 1 | 5 |
| Divider | `divider` | 10 | 6 | 4 |
| Empty | `empty` | 7 | 3 | 4 |
| Switch | `switch` | 8 | 4 | 4 |
| Statistic | `statistic` | 8 | 5 | 3 |
| Affix | `affix` | 4 | 2 | 2 |
| Flex | `flex` | 6 | 5 | 1 |

合计：官方 1291 我方 279（官方 demo 数沿用 2026-11-29 拉取快照）。

## 逐页明细（官方 demo 名单 vs 我方示例）

### Table（`table`）

- 我方：基础表格、行多选与自定义单元格
- 官方（45）：ajax、auto-height、basic、bordered、colspan-rowspan、column-defaults、custom-empty、custom-filter-panel、drag-column-sorting、drag-sorting、drag-sorting-handler、dynamic-settings、edit-cell、edit-row、ellipsis、ellipsis-custom-tooltip、expand、expand-all、expand-sticky、filter-in-tree、filter-search、fixed-columns、fixed-columns-header、fixed-gapped-columns、fixed-header、grouping-columns、head、hidden-columns、multiple-sorter、narrow、nested-table、order-column、pagination、reset-filter、responsive、row-selection、row-selection-and-operation、row-selection-custom、size、sticky、summary、tree-data、tree-table-ellipsis、tree-table-preserveSelectedRowKeys、virtual-list

### Form（`form`）

- 我方：表单、表单即时校验
- 官方（39）：advanced-search、basic、complex-form-control、control-hooks、custom-feedback-icons、customized-form-controls、disabled、dynamic-form-item、dynamic-form-items、dynamic-form-items-complex、dynamic-form-items-drag-sorting、dynamic-form-items-no-style、dynamic-rule、form-context、form-dependencies、form-in-modal、form-item-path、getValueProps-normalize、global-state、inline-login、layout、layout-can-wrap、layout-multiple、login、nest-messages、ref-item、register、required-mark、size、time-related-controls、useWatch、validate-only、validate-other、validate-scroll-to-field、validate-static、validate-trigger、variant、warning-only、without-form-create

### Select（`select`）

- 我方：下拉选择、多选与可搜索、下拉禁用
- 官方（28）：automatic-tokenization、basic、big-data、coordinate、custom-dropdown-menu、custom-label-render、custom-tag-render、custom-tokenization、hide-selected、label-in-value、maxCount、multiple、optgroup、option-label-center、option-render、placement、placement-debug、responsive、search、search-filter-option、search-multi-field、search-sort、select-users、size、status、suffix、tags、variant

### DateInput（`date-picker`）

- 我方：日期与时间、日期禁用
- 官方（27）：allow-empty、basic、buddhist-era、cell-render、components、date-range、disabled、disabled-date、external-panel、extra-footer、format、mask、mode、multiple、multiple-debug、needConfirm、placement、preset-ranges、range-picker、select-in-range、size、start-end、status、suffix、switchable、time、variant

### SearchInput（`input`）

- 我方：搜索框与数字输入
- 官方（20）：addon、advance-count、align、allowClear、autosize-textarea、basic、compact-style、focus、otp、password-input、presuffix、search-input、search-input-loading、show-count、size、status、textarea、textarea-resize、tooltip、variant

### TextArea（`input`）

- 我方：多行文本、多行禁用
- 官方（20）：addon、advance-count、align、allowClear、autosize-textarea、basic、compact-style、focus、otp、password-input、presuffix、search-input、search-input-loading、show-count、size、status、textarea、textarea-resize、tooltip、variant

### Input（`input`）

- 我方：基础输入框、尺寸与状态
- 官方（20）：addon、advance-count、align、allowClear、autosize-textarea、basic、compact-style、focus、otp、password-input、presuffix、search-input、search-input-loading、show-count、size、status、textarea、textarea-resize、tooltip、variant

### Upload（`upload`）

- 我方：上传
- 官方（22）：avatar、basic、crop-image、customize-progress-bar、debug-disabled、defaultFileList、directory、drag、drag-sorting、file-type、fileList、max-count、paste、picture-card、picture-circle、picture-style、preview-file、transform-file、upload-custom-action-icon、upload-manually、upload-png-only、upload-with-aliyun-oss

### Modal（`modal`）

- 我方：模态对话框
- 官方（18）：async、basic、button-props、confirm、confirm-router、custom-mouse-position、footer、footer-render、hooks、loading、manual、mask、modal-render、nested、position、static-info、width、wireframe

### Confirm（`modal`）

- 我方：确认对话
- 官方（18）：async、basic、button-props、confirm、confirm-router、custom-mouse-position、footer、footer-render、hooks、loading、manual、mask、modal-render、nested、position、static-info、width、wireframe

### NumberInput（`input-number`）

- 我方：搜索框与数字输入、数字禁用
- 官方（18）：addon、allow-clear、basic、borderless-height-debug、change-on-wheel、controls、debug-token、digit、disabled、focus、formatter、keyboard、out-of-range、presuffix、size、spinner、status、variant

### Cascader（`cascader`）

- 我方：级联选择、级联禁用
- 官方（20）：basic、change-on-select、custom-dropdown、custom-render、custom-trigger、default-value、disabled-option、ellipsis-debug、fields-name、hover、lazy、multiple、panel、placement、search、showCheckedStrategy、size、status、suffix、variant

### Steps（`steps`）

- 我方：步骤条
- 官方（18）：clickable、customized-progress-dot、error、icon、inline、inline-variant、max-count、nav、panel、progress、progress-debug、progress-dot、simple、step-next、steps-in-steps、title-placement、variant-debug、vertical

### Dropdown（`dropdown`）

- 我方：下拉禁用、下拉菜单
- 官方（15）：arrow、basic、context-menu、custom-dropdown、dropdown-button、event、extra、icon-debug、loading、overlay-open、placement、selectable、selection、sub-menu、trigger

### Tree（`tree`）

- 我方：树形控件
- 官方（17）：basic、basic-controlled、big-data、block-node、customized-icon、directory、directory-debug、drag-debug、draggable、dynamic、line、line-debug、multiple-line、scroll-to、search、switcher-icon、virtual-scroll

### Tabs（`tabs`）

- 我方：面包屑与页签、卡片式页签
- 官方（18）：animated、basic、card、card-top、centered、custom-add-trigger、custom-indicator、custom-tab-bar、custom-tab-bar-node、disabled、editable-card、extra、icon、nest、placement、popupRender-Search、size、slide

### Drawer（`drawer`）

- 我方：抽屉
- 官方（15）：basic-right、closable-placement、config-provider、extra、form-in-drawer、loading、mask、multi-level-drawer、no-mask、placement、render-in-current、resizable、scroll-debug、size、user-profile

### Button（`button`）

- 我方：基础用法、按钮类型、尺寸、状态、色彩与变体
- 官方（20）：basic、block、chinese-chars-loading、chinese-space、color-variant、custom-disabled-bg、danger、debug-block、debug-color-variant、debug-icon、disabled、ghost、icon、icon-placement、legacy-group、linear-gradient、loading、multiple、size、wave

### Sidebar（`menu`）

- 我方：侧栏导航、带图标的侧栏
- 官方（16）：collapsed-icon-debug、custom-popup-render、extra-collapsed-debug、extra-style、horizontal、horizontal-dark、inline、inline-collapsed、menu-v4、sider-current、style-debug、submenu-theme、switch-mode、theme、tooltip、vertical

### Progress（`progress`）

- 我方：进度条
- 官方（15）：circle、circle-micro、circle-mini、circle-steps、dashboard、dynamic、format、gradient-line、info-position、line、line-mini、linecap、segment、size、steps

### Image（`image`）

- 我方：图片
- 官方（15）：basic、controlled-preview、coverPlacement、fallback、imageRender、mask、nested、placeholder、preview-group、preview-group-top-progress、preview-group-visible、preview-imgInfo、preview-mask、previewSrc、toolbarRender

### FloatButton（`float-button`）

- 我方：悬浮按钮
- 官方（15）：_semantic_group、back-top、badge、badge-debug、basic、content、controlled、draggable、group、group-menu、placement、progress-ring、shape、tooltip、type

### Badge（`badge`）

- 我方：徽标、状态徽标
- 官方（16）：_semantic_ribbon、basic、change、colorful、colorful-with-count-debug、dot、link、mix、no-wrapper、offset、overflow、ribbon、ribbon-debug、size、status、title

### Tooltip（`tooltip`）

- 我方：文字提示与气泡确认
- 官方（13）：arrow、arrow-point-at-center、auto-adjust-overflow、basic、colorful、destroy-on-close、disabled、disabled-children、force-align、placement、shift、smooth-transition、wrap-custom-component

### TimeInput（`time-picker`）

- 我方：日期与时间、时间禁用
- 官方（15）：12hours、addon、basic、change-on-scroll、colored-popup、disabled、hide-column、interval-options、need-confirm、range-picker、size、status、suffix、value、variant

### Radio（`radio`）

- 我方：单选组、禁用状态
- 官方（15）：_semantic_group、badge、basic、debug-group-width、debug-upload、disabled、radiobutton、radiobutton-solid、radiogroup、radiogroup-block、radiogroup-more、radiogroup-options、radiogroup-with-name、size、wireframe

### Mentions（`mentions`）

- 我方：提及
- 官方（13）：allowClear、async、autoSize、autosize-textarea-debug、basic、form、placement、popupRender、prefix、readonly、size、status、variant

### List（`list`）

- 我方：列表
- 官方（15）：basic、drag-sorting、drag-sorting-handler、grid、grid-drag-sorting、grid-drag-sorting-handler、grid-test、infinite-load、loadmore、pagination、responsive、simple、spin-debug、vertical、virtual-list

### ColorPicker（`color-picker`）

- 我方：颜色选择
- 官方（15）：allowClear、base、controlled、disabled、disabled-alpha、format、line-gradient、panel-render、presets、presets-line-gradient、pure-panel、size、text-render、trigger、trigger-event

### Autocomplete（`auto-complete`）

- 我方：自动补全、自动补全禁用
- 官方（15）：AutoComplete-and-Select、allowClear、basic、certain-category、custom、customize-clear-debug、disabled-custom-debug、disabled-in-form-debug、filled-custom-debug、form-debug、non-case-sensitive、options、status、uncertain-category、variant

### Title（`typography`）

- 我方：标题
- 官方（15）：basic、componentToken-debug、copyable、editable、ellipsis、ellipsis-controlled、ellipsis-debug、ellipsis-middle、link-danger-debug、paragraph-debug、shimmer、suffix、table、text、title

### Space（`space`）

- 我方：Space 间距容器
- 官方（12）：align、base、compact、compact-button-vertical、compact-buttons、compact-debug、compact-nested、gap-in-line、separator、size、vertical、wrap

### Segmented（`segmented`）

- 我方：分段控制器、分段禁用
- 官方（15）：basic、block、componentToken、controlled、controlled-two、custom、disabled、dynamic、icon-only、shape、size、size-consistent、vertical、with-icon、with-name

### RangeSlider（`slider`）

- 我方：双滑块范围
- 官方（13）：basic、disabled-handle、draggableTrack、editable、event、icon-slider、input-number、mark、multiple、reverse、show-tooltip、tip-formatter、vertical

### Paragraph（`typography`）

- 我方：文本与文本组件
- 官方（15）：basic、componentToken-debug、copyable、editable、ellipsis、ellipsis-controlled、ellipsis-debug、ellipsis-middle、link-danger-debug、paragraph-debug、shimmer、suffix、table、text、title

### Pagination（`pagination`）

- 我方：分页器、分页器选项
- 官方（14）：align、all、basic、changer、components、controlled、itemRender、jump、mini、more、simple、total、variant-debug、wireframe

### Hyperlink（`typography`）

- 我方：更多录入控件
- 官方（15）：basic、componentToken-debug、copyable、editable、ellipsis、ellipsis-controlled、ellipsis-debug、ellipsis-middle、link-danger-debug、paragraph-debug、shimmer、suffix、table、text、title

### Code（`typography`）

- 我方：行内代码
- 官方（15）：basic、componentToken-debug、copyable、editable、ellipsis、ellipsis-controlled、ellipsis-debug、ellipsis-middle、link-danger-debug、paragraph-debug、shimmer、suffix、table、text、title

### Card（`card`）

- 我方：卡片
- 官方（13）：_semantic_meta、basic、border-less、button-alignment-debug、flexible-content、grid-card、in-column、inner、loading、meta、no-body-debug、simple、tabs

### Alert（`alert`）

- 我方：提示条
- 官方（13）：action、banner、basic、closable、custom-icon、custom-title-alignment、description、error-boundary、filled、icon、loop-banner、smooth-closed、style

### TreeSelect（`tree-select`）

- 我方：树选择禁用、树形下拉选择
- 官方（12）：async、basic、checkable、maxCount、maxCountNoEffect、multiple、placement、status、suffix、treeData、treeLine、variant

### Timeline（`timeline`）

- 我方：描述列表与时间轴、时间轴待办节点
- 官方（12）：alternate、basic、custom、end、horizontal、horizontal-debug、pending、pending-legacy、semantic、title、title-span、variant

### SplitterVerticalPercent（`splitter`）

- 我方：百分比与垂直分隔
- 官方（12）：collapsible、collapsibleIcon、control、customize、group、lazy、multiple、nested-in-tabs、reset、size、size-mix、vertical

### SplitterVertical（`splitter`）

- 我方：垂直分隔
- 官方（12）：collapsible、collapsibleIcon、control、customize、group、lazy、multiple、nested-in-tabs、reset、size、size-mix、vertical

### SplitterPercent（`splitter`）

- 我方：百分比与垂直分隔
- 官方（12）：collapsible、collapsibleIcon、control、customize、group、lazy、multiple、nested-in-tabs、reset、size、size-mix、vertical

### Splitter（`splitter`）

- 我方：分隔面板
- 官方（12）：collapsible、collapsibleIcon、control、customize、group、lazy、multiple、nested-in-tabs、reset、size、size-mix、vertical

### Slider（`slider`）

- 我方：滑动条与评分、滑轨禁用
- 官方（13）：basic、disabled-handle、draggableTrack、editable、event、icon-slider、input-number、mark、multiple、reverse、show-tooltip、tip-formatter、vertical

### Transfer（`transfer`）

- 我方：穿梭框
- 官方（11）：actions、advanced、basic、custom-item、custom-select-all-labels、large-data、oneWay、search、status、table-transfer、tree-transfer

### Tag（`tag`）

- 我方：标签
- 官方（11）：_semantic_group、animation、basic、checkable、colorful、control、customize、disabled、draggable、icon、status

### Notification（`notification`）

- 我方：水印、引导与通知、通知类型
- 官方（11）：basic、custom-icon、duration、hooks、placement、progress-color、show-with-progress、stack、update、with-btn、with-icon

### Descriptions（`descriptions`）

- 我方：描述列表与时间轴
- 官方（10）：basic、block、border、padding、responsive、size、style、text、vertical、vertical-border

### Collapse（`collapse`）

- 我方：折叠面板
- 官方（11）：accordion、basic、borderless、collapsible、custom、extra、ghost、icon、mix、noarrow、size

### Popover（`popover`）

- 我方：气泡与右键菜单
- 官方（9）：arrow、arrow-point-at-center、basic、control、hover-with-click、placement、shift、triggerType、wireframe

### Grid（`grid`）

- 我方：Grid 网格
- 官方（13）：basic、flex、flex-align、flex-order、flex-stretch、gutter、offset、playground、responsive、responsive-flex、responsive-more、sort、useBreakpoint

### Checkbox（`checkbox`）

- 我方：复选框
- 官方（11）：_semantic_group、basic、check-all、controller、custom-line-width、debug-disable-popover、debug-group-width、debug-line、disabled、group、layout

### Anchor（`anchor`）

- 我方：锚点、瀑布流与边框流光
- 官方（10）：basic、customizeHighlight、horizontal、legacy-anchor、onChange、onClick、replace、static、targetOffset、targetOffset-per-link

### QRCode（`qr-code`）

- 我方：走马灯与二维码
- 官方（10）：Popover、base、customColor、customSize、customStatusRender、download、errorlevel、icon、status、type

### Popconfirm（`popconfirm`）

- 我方：文字提示与气泡确认
- 官方（8）：async、basic、dynamic-trigger、icon、placement、promise、shift、wireframe

### Message（`message`）

- 我方：轻提示与通知
- 官方（8）：duration、hooks、info、loading、other、stack、thenable、update

### Spin（`spin`）

- 我方：加载中
- 官方（9）：basic、custom-indicator、delayAndDebounce、fullscreen、list-debug、nested、percent、size、tip

### Result（`result`）

- 我方：空状态与结果页
- 官方（8）：403、404、500、customIcon、error、info、success、warning

### Calendar（`calendar`）

- 我方：更多录入控件
- 官方（8）：basic、card、customize-header、event-range、lunar、notice-calendar、select、week

### Tour（`tour`）

- 我方：水印、引导与通知
- 官方（7）：actions-render、basic、gap、indicator、mask、non-modal、placement

### Skeleton（`skeleton`）

- 我方：骨架屏与统计数值
- 官方（8）：_semantic_element、active、basic、children、complex、componentToken、element、list

### Breadcrumb（`breadcrumb`）

- 我方：面包屑与页签
- 官方（7）：basic、debug-routes、overlay、separator、separator-component、withIcon、withParams

### Avatar（`avatar`）

- 我方：头像
- 官方（9）：badge、basic、dynamic、fallback、group、max-count、responsive、toggle-debug、type

### Rating（`rate`）

- 我方：滑动条与评分
- 官方（8）：basic、character、character-function、clear、disabled、half、size、text

### Switch（`switch`）

- 我方：开关、开关禁用
- 官方（5）：basic、disabled、loading、size、text

### Statistic（`statistic`）

- 我方：骨架屏与统计数值、数值格式化
- 官方（5）：animated、basic、card、timer、unit

### Empty（`empty`）

- 我方：空状态与结果页
- 官方（5）：basic、config-provider、customize、description、simple

### Divider（`divider`）

- 我方：水平分割线、带文字的分割线、垂直分割线、虚线分隔
- 官方（7）：customize-style、horizontal、plain、size、variant、vertical、with-text

### Carousel（`carousel`）

- 我方：走马灯与二维码
- 官方（6）：arrows、autoplay、basic、dot-duration、fade、placement

### Watermark（`watermark`）

- 我方：水印、引导与通知
- 官方（5）：basic、custom、image、multi-line、portal

### Flex（`flex`）

- 我方：Flex 弹性布局
- 官方（5）：align、basic、combination、gap、wrap

### Affix（`affix`）

- 我方：固钉
- 官方（3）：basic、on-change、target
