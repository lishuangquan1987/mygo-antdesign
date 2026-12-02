# 第三方许可汇总（NOTICE）

本仓库自身代码以 [MIT](LICENSE) 发布。以下目录包含或派生自第三方代码，**保留原始许可与版权声明**；随 Release 分发的安装包同样适用。

| 位置 | 来源 | 许可 | 说明 |
| --- | --- | --- | --- |
| `internal/qrcode/`（含 `bitset/`、`reedsolomon/`） | [skip2/go-qrcode](https://github.com/skip2/go-qrcode)，Copyright (c) 2014 Tom Harwood | MIT（原文见 [`internal/qrcode/LICENSE`](internal/qrcode/LICENSE)） | 内化后做了包路径与 API 适配，核心编码逻辑未改 |
| `icon/icons_gen.go` | [@ant-design/icons](https://github.com/ant-design/ant-design-icons)，Ant Design Team | MIT | 仅取 outlined 子集 44 个图标的 SVG 路径数据，由 `scripts/genicons` 生成 |

## 运行时依赖（`go.mod`）

| 模块 | 许可 |
| --- | --- |
| `github.com/egoist/mygo` | MIT |
| `github.com/ebitengine/purego` | Apache-2.0 |
| `golang.org/x/image`、`golang.org/x/net`、`golang.org/x/text`、`github.com/go-text/typesetting` | BSD-3-Clause / MIT（以各模块 LICENSE 为准） |

这些依赖通过 `go.sum` 锁定，不被复制进本仓库。完整传递依赖清单可执行 `go list -m all` 查看。

## 商标说明

"Ant Design" 是蚂蚁集团的设计体系名称。本项目是独立的社区项目，与 Ant Design 团队、蚂蚁集团无隶属或背书关系；仓库名与文档中使用该名称仅为说明视觉规范来源。
