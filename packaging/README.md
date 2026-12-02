# 包管理器分发（Homebrew / Scoop）

Gallery 的安装包除了从 [Releases](https://github.com/lishuangquan1987/mygo-antdesign/releases) 下载，还可以用包管理器安装：

```bash
# macOS / Linux
brew install lishuangquan1987/tap/mygo-ant-design-gallery

# Windows（Scoop）
scoop bucket add mygo https://github.com/lishuangquan1987/scoop-bucket
scoop install mygo-ant-design-gallery
```

## 文件从哪来

| 文件 | 生成方式 |
| --- | --- |
| `homebrew/mygo-ant-design-gallery.rb.tmpl` | formula 模板（版本号、四个平台的 URL 与 SHA256 由脚本填入） |
| `scoop/mygo-ant-design-gallery.json.tmpl` | Scoop manifest 模板（版本号、Windows 归档 URL 与 hash、`extract_dir`） |

[`scripts/pkgmeta`](../scripts/pkgmeta/main.go) 读取 Release 上的 `SHA256SUMS` 渲染出最终清单：

```bash
gh release download v0.6.1 --pattern SHA256SUMS
go run ./scripts/pkgmeta -version 0.6.1 -sums SHA256SUMS -out dist/packaging
```

Release 工作流的 `packaging` 任务会自动做这一步，并把 `mygo-ant-design-gallery.rb` 与
`mygo-ant-design-gallery.json` 作为附件上传到该 Release。**不需要手工填 sha256**。

## 当前状态

两个仓库已就绪，清单已随 v0.6.0 发布（`sha256` 已下载归档逐一核对）：

- <https://github.com/lishuangquan1987/homebrew-tap> → `Formula/mygo-ant-design-gallery.rb`
- <https://github.com/lishuangquan1987/scoop-bucket> → `bucket/mygo-ant-design-gallery.json`
- 本仓库 Secrets 已有 `PACKAGING_PUSH_TOKEN`；Release 工作流重跑 9/9 绿（`packaging` 任务在旧 tag 上会跳过并在日志说明）。

## 一次性配置（维护者）

1. 新建两个公开仓库：
   - `lishuangquan1987/homebrew-tap`，目录 `Formula/`；
   - `lishuangquan1987/scoop-bucket`，目录 `bucket/`。
2. 在本仓库 **Settings → Secrets and variables → Actions** 添加 `PACKAGING_PUSH_TOKEN`：
   一个可写上述两个仓库的 fine-grained PAT（Contents: Read and write）。
3. 下一次发布 Release 时，`packaging` 任务会把清单推到这两个仓库；没有配置该
   Secret 时只上传 Release 附件，工作流不会失败。
4. 验证：

   ```bash
   brew update && brew install lishuangquan1987/tap/mygo-ant-design-gallery
   scoop bucket add mygo https://github.com/lishuangquan1987/scoop-bucket
   scoop install mygo-ant-design-gallery
   ```

## 校验

- Homebrew 依据 formula 里的 `sha256` 校验下载的归档；Scoop 依据 manifest 的 `hash`。
- 两者与 Release 的 `SHA256SUMS` 同源（都由 `checksums` 任务按实际附件生成），
  可用 `sha256sum -c SHA256SUMS --ignore-missing` 交叉核对。
- 归档同时带 SLSA 构建来源证明：`gh attestation verify <归档> --repo lishuangquan1987/mygo-antdesign`。
