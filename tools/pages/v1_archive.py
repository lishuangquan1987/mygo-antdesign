#!/usr/bin/env python3
"""把 legacy v1 Gallery 的 wasm 构建整理为可挂在子路径（默认 /v1/）下的静态预览。

由 .github/workflows/release.yml 的 Pages 任务调用：v1 源码由 release/v1 的最新
v1.x.y tag 检出并用 v1 的 mygo CLI 构建，本脚本负责把 wasm 做 gzip 压缩、写出
带路径前缀与 v1 标识的加载页（v2 根路径的加载页仍由 release.yml 内联生成）。

用法：
    python3 tools/pages/v1_archive.py --web-dir <dir> --version 1.0.1 \\
        --prefix /v1 --site-url https://lishuangquan1987.github.io/mygo-antdesign/v1
"""

import argparse
import gzip
import shutil
import sys
from pathlib import Path

TEMPLATE = """<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8" />
<meta name="viewport" content="width=device-width, initial-scale=1" />
<title>mygo-antdesign v1 Gallery · 旧版在线预览（MyGo v0.11.1）</title>
<meta name="description" content="__DESC__" />
<link rel="canonical" href="__SITE__/" />
<link rel="icon" href="__PREFIX__/favicon.svg" type="image/svg+xml" />
<meta property="og:type" content="website" />
<meta property="og:site_name" content="mygo-antdesign" />
<meta property="og:title" content="mygo-antdesign v1 Gallery · 旧版在线预览" />
<meta property="og:description" content="__DESC__" />
<meta property="og:url" content="__SITE__/" />
<meta property="og:image" content="__SITE__/og-image.png" />
<meta property="og:locale" content="zh_CN" />
<meta name="twitter:card" content="summary_large_image" />
<style>
html, body { margin: 0; height: 100%; }
body { display: flex; align-items: center; justify-content: center;
  color: #8e8e93; font: 13px system-ui, sans-serif; background: #fff; }
@media (prefers-color-scheme: dark) { body { background: #141414; color: #a6a6a6; } }
.boot { width: 240px; display: flex; flex-direction: column; gap: 10px; align-items: center; }
.brand { font-size: 14px; font-weight: 600; color: #1677ff; }
.brand small { font-weight: 400; opacity: .75; margin-left: 4px; }
.bar { width: 100%; height: 3px; border-radius: 2px; background: rgba(140,140,140,.22); overflow: hidden; }
.bar i { display: block; width: 0; height: 100%; border-radius: 2px; background: #1677ff;
  transition: width .12s linear; }
.stat { font-variant-numeric: tabular-nums; }
.error { max-width: 80%; white-space: pre-wrap; }
.ver { position: fixed; left: 8px; bottom: 6px; font-size: 11px; opacity: .55; }
.links { position: fixed; right: 10px; bottom: 8px; font-size: 12px; }
.links a { color: inherit; margin-left: 10px; }
.noscript { max-width: 560px; margin: 0 auto; padding: 24px; line-height: 1.7; color: #1f1f1f; }
@media (prefers-color-scheme: dark) { .noscript { color: #e6e6e6; } }
noscript { display: block; }
</style>
</head>
<body>
<noscript><div class="noscript"><h1>mygo-antdesign v1（旧版预览）</h1>
<p>Ant Design 风格的 Go 原生 UI 控件库（基于 MyGo v0.11.1，立即模式）。在线预览需要启用 JavaScript 与 WebAssembly。</p>
<p>无需浏览器也能浏览控件：<a href="__PREFIX__/controls/">v1 静态控件文档（含示例代码与截图）</a> ·
<a href="/">v2 新版预览</a> ·
<a href="https://github.com/lishuangquan1987/mygo-antdesign">GitHub 仓库</a></p></div></noscript>
<div class="boot">
  <div class="brand">mygo-antdesign<small>v1 旧版预览</small></div>
  <div class="bar"><i></i></div>
  <div class="stat">正在加载 WebAssembly…</div>
</div>
<div class="ver">v1 旧版 · v__VERSION__</div>
<div class="links"><a href="/">v2 新版预览</a><a href="__PREFIX__/controls/">v1 控件文档</a><a href="https://github.com/lishuangquan1987/mygo-antdesign">GitHub</a></div>
<script src="wasm_exec.js"></script>
<script>
async function boot() {
  const bar = document.querySelector(".bar i");
  const stat = document.querySelector(".stat");
  const mb = n => (n / 1048576).toFixed(1);
  // 进度按「已下载的 gzip 字节 / Content-Length」计算：解压后的 wasm
  // 约 21 MB，用它做分母对用户没有意义。
  const tick = (got, total) => {
    if (total > 0) {
      bar.style.width = Math.min(100, got / total * 100) + "%";
      stat.textContent = "正在下载 " + mb(got) + " / " + mb(total) + " MB";
    } else {
      stat.textContent = "已下载 " + mb(got) + " MB";
    }
  };
  const resp = await fetch("__WASM_GZ__");
  if (!resp.ok) throw new Error("fetch " + resp.status);
  const total = Number(resp.headers.get("content-length")) || 0;
  let got = 0;
  tick(0, total);
  const counter = new TransformStream({
    transform(chunk, ctrl) {
      got += chunk.byteLength;
      tick(got, total);
      ctrl.enqueue(chunk);
    }
  });
  // 浏览器端流式解压：不依赖服务器 Content-Encoding 头
  const ds = resp.body.pipeThrough(counter).pipeThrough(new DecompressionStream("gzip"));
  const bytes = await new Response(ds).arrayBuffer();
  stat.textContent = "正在启动…";
  const go = new Go();
  const { instance } = await WebAssembly.instantiate(bytes, go.importObject);
  go.run(instance);
  document.querySelector(".boot").remove();
}
boot().catch(e => {
  const p = document.createElement("p");
  p.className = "error";
  p.textContent = "The app did not load: " + e;
  document.body.replaceChildren(p);
});
</script>
</body></html>
"""

DESC = (
    "mygo-antdesign v1 旧版在线预览（legacy 维护线，基于 MyGo v0.11.1 立即模式）；"
    "新版 v2 预览见站点根路径。"
)


def gzip_wasm(wasm: Path) -> Path:
    """与 `gzip -9 -n` 等价：mtime=0 不写时间戳，产物内容可复现。"""
    gz = wasm.with_name(wasm.name + ".gz")
    with wasm.open("rb") as src, gz.open("wb") as raw:
        with gzip.GzipFile(filename="", mode="wb", fileobj=raw, compresslevel=9, mtime=0) as dst:
            shutil.copyfileobj(src, dst)
    return gz


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--web-dir", required=True, help="v1 wasm 构建输出目录（就地整理）")
    ap.add_argument("--version", required=True, help="v1 版本号（不带 v 前缀，如 1.0.1）")
    ap.add_argument("--prefix", default="/v1", help="站点子路径前缀（默认 /v1）")
    ap.add_argument(
        "--site-url",
        default="https://lishuangquan1987.github.io/mygo-antdesign/v1",
        help="该归档的公开地址（canonical / og:url）",
    )
    args = ap.parse_args()

    root = Path(args.web_dir)
    if not root.is_dir():
        print(f"web-dir 不存在: {root}", file=sys.stderr)
        return 1

    wasms = sorted(root.glob("*.wasm"))
    if len(wasms) != 1:
        print(f"期望 web-dir 下恰好 1 个 .wasm，实际 {len(wasms)} 个: {wasms}", file=sys.stderr)
        return 1
    wasm = wasms[0]

    prefix = "/" + args.prefix.strip("/") if args.prefix.strip("/") else ""
    site = args.site_url.rstrip("/")
    gz = gzip_wasm(wasm)

    version = args.version.lstrip("v")
    html = (
        TEMPLATE.replace("__SITE__", site)
        .replace("__PREFIX__", prefix)
        .replace("__DESC__", DESC)
        .replace("__VERSION__", version)
        .replace("__WASM_GZ__", gz.name)
    )
    (root / "index.html").write_text(html, encoding="utf-8")
    (root / "BUILD_VERSION.txt").write_text(version + "\n", encoding="utf-8")
    print(f"v1 旧版预览已整理: {root} (version={version}, prefix={prefix or '/'}, wasm={gz.name})")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
