# 安全策略

## 支持版本

| 版本 | 支持 |
| --- | --- |
| 最新 release | ✅ |
| 旧版本 | ❌（请升级到最新 release） |

## 报告漏洞

请**不要**用公开 issue 报告安全问题。使用 GitHub 的
[Private vulnerability reporting](https://github.com/lishuangquan1987/mygo-antdesign/security/advisories/new)
私密上报，或联系仓库所有者。

请在报告中包含：受影响版本、复现步骤、影响评估、可能的修复建议。
通常在 7 天内给予首次回复，确认后按严重程度安排修复并发布补丁版本。

## 范围说明

本仓库是**桌面 / wasm UI 控件库**，不运行网络服务；关注点包括：

- 依赖供应链（`go.sum` 锁定；本库目前零第三方依赖，二维码生成已内化到
  `internal/qrcode`，来源与许可见该目录）
- Gallery 在线预览（wasm）的 XSS / 供应链风险
- 图标 SVG 解析（`icon/`，仅解析仓库内置常量）
