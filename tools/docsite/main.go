// Command docsite 为 Gallery 的每个控件页生成可被搜索引擎索引的静态 HTML
// 文档（controls/<页名>.html），以及控件目录、sitemap.xml、robots.txt 与
// llms.txt，随在线预览站一起发布到 GitHub Pages。
//
//	go run ./tools/docsite -out gallery/dist/web
//
// 动机：在线预览是纯 wasm 应用，index.html 里只有一个加载动画，搜索引擎
// 抓不到任何内容。本命令复用 samples 的注册表（页面名 / 中文名 / 分类 /
// 简介 / 真实示例代码）与 samples/testdata/golden/controls 的截图基线，把同一份
// 真源渲染成静态页；wasm 深链（/#/页名）作为「在线体验」入口保留。
//
// 必须在仓库根目录运行（截图路径相对 samples/testdata/golden/controls）。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	sample "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/button"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/display"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/divider"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/extrademo"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/feedback"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/ide"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/input"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/layout"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/native"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/nav"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/selectdemo"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/table"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/theme"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/typography"
)

// 与 gallery/main.go 保持一致的注册顺序；新增示例分组时两处同步。
func allDemos() []sample.WidgetDemo {
	return []sample.WidgetDemo{
		button.Demo(), theme.Demo(), typography.Demo(), divider.Demo(), layout.Demo(),
		input.Demo(), selectdemo.Demo(), display.Demo(), table.Demo(),
		feedback.Demo(), nav.Demo(), extrademo.Demo(), ide.Demo(), native.Demo(),
	}
}

var (
	flagOut     = flag.String("out", "gallery/dist/web", "输出目录（在线预览站点根）")
	flagSite    = flag.String("site", "https://lishuangquan1987.github.io/mygo-antdesign", "站点公开地址（用于 canonical / sitemap / OG）")
	flagGolden  = flag.String("golden", "samples/testdata/golden/controls", "逐示例截图基线目录")
	flagVersion = flag.String("version", "dev", "构建版本（写入页脚与 sitemap）")
	flagOGImage = flag.String("og-image", "docs/images/gallery.png", "复制为 og-image.png 的分享预览图（不存在则跳过）")
	flagTokens  = flag.String("tokens", "tokens", "设计 Token 目录（由 tools/tokens 生成），整体复制到站点的 /tokens/")
	flagRepo    = flag.String("repo", "https://github.com/lishuangquan1987/mygo-antdesign/v2", "仓库地址")
)

// pkgDoc 返回页面所属包在 pkg.go.dev 上的地址。示例都通过唯一公开包 ant
// 使用控件；历史数据里若还是 widgets / extra，也指到 ant。
func pkgDoc(pkg string) string {
	if pkg == "widgets" || pkg == "extra" {
		pkg = "ant"
	}
	return "https://pkg.go.dev/github.com/lishuangquan1987/mygo-antdesign/v2/" + pkg
}

// slug 把页名转成 URL 友好的文件名（小写、ASCII）。
func slug(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

// controlFile 与 samples/golden_test.go 的 controlFile 保持一致，
// 用于查找某个片段的截图基线。
func controlFile(group string, index int, title, combo string) string {
	name := fmt.Sprintf("%s-%02d-%s-%s", group, index+1, title, combo)
	repl := strings.NewReplacer("/", "_", `\`, "_", ":", "_", "*", "_", "?", "_", " ", "_")
	return repl.Replace(name) + ".png"
}

type sampleView struct {
	Title string
	Code  string
	Shot  string // 相对 controls/<page>.html 的截图路径；无截图时为空
	W, H  int    // 截图像素尺寸（画布按示例内容自适应，不再固定 480×360）
}

type navItem struct {
	Slug    string
	Name    string
	Zh      string
	Summary string
}

type pageView struct {
	Site       string
	Repo       string
	Version    string
	Slug       string
	Name       string
	Zh         string
	Category   string
	Package    string
	PkgDoc     string
	Summary    string
	SampleN    int
	Samples    []sampleView
	Prev, Next *navItem
	Siblings   []navItem // 同分类的其他控件
	Categories []categoryGroup
	BuildDate  string

	Head, Header, Footer template.HTML
}

type categoryGroup struct {
	Name  string
	Items []navItem
}

type indexView struct {
	Site       string
	Repo       string
	Version    string
	Categories []categoryGroup
	Total      int
	BuildDate  string

	Head, Header, Footer template.HTML
}

const css = `
:root{--fg:#1f1f1f;--muted:#595959;--border:#d9d9d9;--bg:#fff;--soft:#fafafa;--pri:#1677ff;--code-bg:#f6f8fa}
@media (prefers-color-scheme:dark){:root{--fg:#e6e6e6;--muted:#a6a6a6;--border:#424242;--bg:#141414;--soft:#1f1f1f;--pri:#4096ff;--code-bg:#1b1b1b}}
*{box-sizing:border-box}body{margin:0;font:15px/1.7 -apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC","Hiragino Sans GB","Microsoft YaHei",sans-serif;color:var(--fg);background:var(--bg)}
a{color:var(--pri);text-decoration:none}a:hover{text-decoration:underline}
header{border-bottom:1px solid var(--border);padding:10px 20px;display:flex;gap:16px;align-items:center;font-size:14px}
header strong{font-size:16px}header span{color:var(--muted)}
main{max-width:1040px;margin:0 auto;padding:20px;display:grid;grid-template-columns:minmax(0,1fr) 240px;gap:32px}
@media (max-width:800px){main{grid-template-columns:1fr}aside{display:none}}
.breadcrumb{font-size:13px;color:var(--muted);margin-bottom:8px}
h1{font-size:28px;margin:0 0 6px}h1 small{font-size:16px;color:var(--muted);font-weight:400;margin-left:8px}
.meta{color:var(--muted);font-size:13px;display:flex;gap:12px;flex-wrap:wrap;margin-bottom:14px}
.badge{display:inline-block;border:1px solid var(--border);border-radius:4px;padding:0 6px;font-size:12px}
.cta{display:flex;gap:12px;flex-wrap:wrap;margin:12px 0 24px}
.btn{display:inline-block;border:1px solid var(--pri);color:var(--pri);border-radius:6px;padding:5px 12px;font-size:14px}
.btn.primary{background:var(--pri);color:#fff}
section.sample{margin:0 0 32px;border-top:1px solid var(--border);padding-top:18px}
section.sample h2{font-size:18px;margin:0 0 10px}
pre{background:var(--code-bg);border:1px solid var(--border);border-radius:6px;padding:12px 14px;overflow:auto;font:12.5px/1.6 ui-monospace,SFMono-Regular,Menlo,Consolas,monospace}
pre .c{color:#6a737d}img.shot{max-width:100%;height:auto;border:1px solid var(--border);border-radius:6px;margin:12px 0 0;display:block}
.pager{display:flex;justify-content:space-between;font-size:14px;margin-top:32px}
aside{font-size:14px}aside h3{font-size:13px;text-transform:uppercase;letter-spacing:.04em;color:var(--muted);margin:0 0 8px}
aside ul{list-style:none;margin:0 0 20px;padding:0}aside li{padding:2px 0}
footer{border-top:1px solid var(--border);padding:14px 20px;font-size:12px;color:var(--muted);display:flex;justify-content:space-between;flex-wrap:wrap;gap:8px}
.catalog h2{font-size:18px;margin:26px 0 8px}.catalog ul{list-style:none;padding:0;margin:0;display:grid;grid-template-columns:repeat(auto-fill,minmax(220px,1fr));gap:6px 16px}
.catalog li{border-bottom:1px dashed var(--border);padding:4px 0}.catalog .zh{color:var(--muted);margin-left:6px;font-size:13px}
.catalog .sum{display:block;color:var(--muted);font-size:12px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.intro{padding:0 0 8px}
`

const headTmpl = `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}}</title>
<meta name="description" content="{{.Desc}}">
{{- if .Canonical}}<link rel="canonical" href="{{.Canonical}}">
{{- end}}<meta property="og:type" content="{{.OGType}}">
<meta property="og:site_name" content="mygo-antdesign">
<meta property="og:title" content="{{.Title}}">
<meta property="og:description" content="{{.Desc}}">
<meta property="og:url" content="{{.Canonical}}">
<meta property="og:image" content="{{.Site}}/og-image.png">
<meta property="og:locale" content="zh_CN">
<meta name="twitter:card" content="summary_large_image">
<link rel="icon" href="{{.Icon}}" type="image/svg+xml">
<style>{{.CSS}}</style>
{{.JSONLD}}
</head>`

type headData struct {
	Title, Desc, Canonical, Site, Icon, OGType string
	CSS                                        template.CSS
	JSONLD                                     template.HTML
}

func renderHead(title, desc, canonical, icon, ogType string, jsonld template.HTML) template.HTML {
	var sb strings.Builder
	t := template.Must(template.New("head").Parse(headTmpl))
	_ = t.Execute(&sb, headData{Title: title, Desc: desc, Canonical: canonical, Site: *flagSite, Icon: icon, CSS: template.CSS(css), JSONLD: jsonld, OGType: ogType})
	return template.HTML(sb.String())
}

func headerNav() template.HTML {
	return template.HTML(`<header><strong><a href="` + *flagSite + `/">mygo-antdesign</a></strong><span>Ant Design 风格的 Go 原生 UI 控件库</span><a href="` + *flagSite + `/controls/">控件文档</a><a href="` + *flagSite + `/#/">在线体验</a><a href="` + *flagRepo + `" rel="noopener">GitHub</a></header>`)
}

func footerNav(buildDate string) template.HTML {
	return template.HTML(`<footer><span>mygo-antdesign · 版本 ` + template.HTMLEscapeString(*flagVersion) + ` · 构建于 ` + buildDate + ` · <a href="` + *flagRepo + `/blob/main/tools/docsite/main.go">本页由 tools/docsite 自动生成</a></span><span><a href="` + *flagSite + `/tokens/tokens.css">设计 Token（CSS）</a> · <a href="` + *flagRepo + `/blob/main/LICENSE">MIT License</a> · <a href="` + *flagRepo + `/blob/main/NOTICE.md">NOTICE</a></span></footer>`)
}

const pageTmpl = `{{.Head}}
<body>
{{.Header}}
<main>
<article>
<div class="breadcrumb"><a href="{{.Site}}/controls/">控件文档</a> / {{.Category}} / {{.Name}}</div>
<h1>{{.Zh}} {{.Name}}<small>{{.Name}}</small></h1>
<div class="meta"><span class="badge">{{.Category}}</span><span class="badge">包 {{.Package}}</span><span>{{.SampleN}} 个示例</span></div>
<p class="intro">{{.Summary}}</p>
<div class="cta">
<a class="btn primary" href="{{.Site}}/#/{{.Name}}">在浏览器中交互体验 →</a>
<a class="btn" href="{{.PkgDoc}}">API 文档（pkg.go.dev）</a>
</div>
{{- range $i, $s := .Samples}}
<section class="sample" id="{{$.Slug}}-{{inc $i}}">
<h2>{{$s.Title}}</h2>
<pre><code>{{$s.Code}}</code></pre>
{{- if $s.Shot}}
<img class="shot" loading="lazy" src="{{$s.Shot}}" alt="{{$.Zh}} {{$.Name}} · {{$s.Title}} 示例截图" width="{{$s.W}}" height="{{$s.H}}">
{{- end}}
</section>
{{- end}}
<p class="meta">代码片段需放在 <code>ui.View</code> 回调内运行；导入方式见 <a href="{{.Repo}}#install">README 安装一节</a>。</p>
<nav class="pager">{{if .Prev}}<a href="{{.Prev.Slug}}.html">← {{.Prev.Zh}} {{.Prev.Name}}</a>{{else}}<span></span>{{end}}{{if .Next}}<a href="{{.Next.Slug}}.html">{{.Next.Zh}} {{.Next.Name}} →</a>{{end}}</nav>
</article>
<aside>
<h3>{{.Category}}</h3>
<ul>{{range .Siblings}}{{if ne .Slug $.Slug}}<li><a href="{{.Slug}}.html">{{.Zh}} {{.Name}}</a></li>{{end}}{{end}}</ul>
<h3>全部控件</h3>
<ul>{{range .Categories}}<li><a href="./index.html#{{.Name}}">{{.Name}}</a></li>{{end}}<li><a href="./index.html">控件目录</a></li></ul>
</aside>
</main>
{{.Footer}}
</body></html>`

const indexTmpl = `{{.Head}}
<body>
{{.Header}}
<main style="grid-template-columns:1fr">
<div class="catalog">
<div class="breadcrumb"><a href="{{.Site}}/">首页</a> / 控件文档</div>
<h1>控件文档 <small>{{.Total}} 个控件页</small></h1>
<p class="intro">Ant Design 风格的 Go 原生 UI 控件库（基于 <a href="https://github.com/egoist/mygo" rel="noopener">MyGo</a>）。每页包含该控件的全部可运行示例代码与截图；点击页内「在浏览器中交互体验」可直接打开 wasm 在线预览。安装：<code>go get github.com/lishuangquan1987/mygo-antdesign/v2/ant@latest</code>。设计 Token（与 Gallery 逐字段一致的 4 套预设）：<a href="{{.Site}}/tokens/tokens.css">CSS Variables</a> · <a href="{{.Site}}/tokens/light-standard.json">JSON</a></p>
{{range .Categories}}
<h2 id="{{.Name}}">{{.Name}}（{{len .Items}}）</h2>
<ul>{{range .Items}}<li><a href="{{.Slug}}.html">{{.Name}}</a><span class="zh">{{.Zh}}</span><span class="sum">{{.Summary}}</span></li>{{end}}</ul>
{{end}}
</div>
</main>
{{.Footer}}
</body></html>`

func main() {
	flag.Parse()
	generate()
}

// generate 执行全部生成逻辑（main 与测试共用）；flag 默认值需在调用前设置好。
func generate() {
	for _, d := range allDemos() {
		sample.Register(d)
	}
	pages := sample.Pages()
	if len(pages) == 0 {
		fmt.Fprintln(os.Stderr, "docsite: 没有注册任何示例页")
		os.Exit(1)
	}
	buildDate := time.Now().UTC().Format("2006-01-02")

	// 截图索引：按「标题 + 代码」匹配片段，复刻 golden_test 的文件名规则。
	shots := map[string]string{}
	for _, d := range sample.All() {
		for i, s := range d.Samples {
			f := controlFile(d.Name, i, s.Title, "light-standard")
			if _, err := os.Stat(filepath.Join(*flagGolden, f)); err == nil {
				shots[s.Title+"\x00"+s.Code] = f
			}
		}
	}

	ctrlDir := filepath.Join(*flagOut, "controls")
	shotDir := filepath.Join(ctrlDir, "shots")
	if err := os.MkdirAll(shotDir, 0o755); err != nil {
		log.Fatal(err)
	}

	// 按分类分组的目录（顺序与 Gallery 侧栏一致）。
	cats := map[sample.Category][]navItem{}
	slugs := map[string]string{}
	for _, p := range pages {
		slugs[p.Name] = slug(p.Name)
	}
	for _, c := range sample.CategoryOrder {
		for _, p := range pages {
			if p.Category == c {
				cats[c] = append(cats[c], navItem{Slug: slug(p.Name), Name: p.Name, Zh: sample.PageZh(p.Name), Summary: p.Summary})
			}
		}
	}
	var groups []categoryGroup
	for _, c := range sample.CategoryOrder {
		if len(cats[c]) > 0 {
			groups = append(groups, categoryGroup{Name: string(c), Items: cats[c]})
		}
	}

	// 静态资源。
	_ = os.WriteFile(filepath.Join(*flagOut, "favicon.svg"), []byte(faviconSVG), 0o644)
	if data, err := os.ReadFile(*flagOGImage); err == nil {
		_ = os.WriteFile(filepath.Join(*flagOut, "og-image.png"), data, 0o644)
	}
	robots := "User-agent: *\nAllow: /\n\nSitemap: " + *flagSite + "/sitemap.xml\n"
	_ = os.WriteFile(filepath.Join(*flagOut, "robots.txt"), []byte(robots), 0o644)

	// 设计 Token：把 tools/tokens 生成的文件原样发布到 /tokens/，供设计师与
	// 前端直接下载（docs/design/04-theme-system.md）。
	if err := copyDir(*flagTokens, filepath.Join(*flagOut, "tokens")); err != nil {
		fmt.Fprintf(os.Stderr, "docsite: 复制设计 Token 失败: %v\n", err)
		os.Exit(1)
	}

	// 旧 URL 重定向：1.0 控件改名（对齐 MyGo 原生命名）后，已被搜索引擎收录的
	// controls/<旧名>.html 不能 404。生成 meta refresh + canonical 的桩页
	//（静态站点无服务端重定向）。
	// AutoComplete → Autocomplete 的 slug 相同（均为 autocomplete），无需重定向。
	slugExists := func(s string) bool {
		for _, v := range slugs {
			if v == s {
				return true
			}
		}
		return false
	}
	redirects := map[string]string{
		"rate":       "rating",
		"breadcrumb": "breadcrumbs",
		"splitter":   "split",
		"hyperlink":  "link",
		"datepicker": "dateinput",
		"timepicker": "timeinput",
		"spin":       "spinner",
		"input":      "textinput",
	}
	for old, cur := range redirects {
		if !slugExists(cur) {
			continue // 新页面不存在则不生成（避免指向 404）
		}
		href := cur + ".html"
		html := "<!doctype html><html lang=\"zh-CN\"><head><meta charset=\"utf-8\">" +
			"<meta http-equiv=\"refresh\" content=\"0; url=" + href + "\">" +
			"<link rel=\"canonical\" href=\"" + *flagSite + "/controls/" + href + "\">" +
			"<title>已迁移 → " + cur + "</title></head>" +
			"<body><p>页面已迁移至 <a href=\"" + href + "\">" + cur + ".html</a>。</p></body></html>"
		_ = os.WriteFile(filepath.Join(ctrlDir, old+".html"), []byte(html), 0o644)
	}

	var sitemap strings.Builder
	sitemap.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	sitemap.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	addURL := func(loc string) {
		fmt.Fprintf(&sitemap, "  <url><loc>%s</loc><lastmod>%s</lastmod></url>\n", loc, buildDate)
	}
	addURL(*flagSite + "/")
	addURL(*flagSite + "/controls/")
	var llms strings.Builder
	fmt.Fprintf(&llms, "# mygo-antdesign 控件索引\n\n> Ant Design 风格的 Go 原生 UI 控件库（MyGo）。每页含示例代码与截图。\n\n")
	for _, c := range sample.CategoryOrder {
		if len(cats[c]) == 0 {
			continue
		}
		fmt.Fprintf(&llms, "## %s\n\n", c)
		for _, it := range cats[c] {
			fmt.Fprintf(&llms, "- [%s %s](%s/controls/%s.html)\n", it.Zh, it.Name, *flagSite, it.Slug)
		}
		llms.WriteString("\n")
	}

	copied := map[string]bool{}
	for i, p := range pages {
		s := slugs[p.Name]
		pv := pageView{
			Site: *flagSite, Repo: *flagRepo, Version: *flagVersion, Slug: s,
			Name: p.Name, Zh: sample.PageZh(p.Name), Category: string(p.Category),
			Package: p.Package, PkgDoc: pkgDoc(p.Package), Summary: p.Summary,
			SampleN: len(p.Samples), Categories: groups, BuildDate: buildDate,
			Siblings: cats[p.Category],
		}
		for j, sm := range p.Samples {
			sv := sampleView{Title: sm.Title, Code: sm.Code}
			if f, ok := shots[sm.Title+"\x00"+sm.Code]; ok {
				dst := fmt.Sprintf("%s-%02d.png", s, j+1)
				path := filepath.Join(shotDir, dst)
				if !copied[dst] {
					if data, err := os.ReadFile(filepath.Join(*flagGolden, f)); err == nil {
						_ = os.WriteFile(path, data, 0o644)
						copied[dst] = true
					}
				}
				if fp, err := os.Open(path); err == nil {
					if cfg, err := png.DecodeConfig(fp); err == nil {
						sv.W, sv.H = cfg.Width, cfg.Height
					}
					_ = fp.Close()
				}
				sv.Shot = "shots/" + dst
			}
			pv.Samples = append(pv.Samples, sv)
		}
		if i > 0 {
			q := pages[i-1]
			pv.Prev = &navItem{Slug: slugs[q.Name], Name: q.Name, Zh: sample.PageZh(q.Name)}
		}
		if i < len(pages)-1 {
			q := pages[i+1]
			pv.Next = &navItem{Slug: slugs[q.Name], Name: q.Name, Zh: sample.PageZh(q.Name)}
		}
		title := fmt.Sprintf("%s %s · mygo-antdesign 控件文档", pv.Zh, p.Name)
		desc := fmt.Sprintf("%s 控件（%s）：Go 语言 %s 包提供，%d 个可运行示例与截图。Ant Design 风格，支持亮/暗主题与紧凑密度。", pv.Zh, p.Name, p.Package, pv.SampleN)
		if p.Summary != "" {
			desc = p.Summary + " " + desc
		}
		if len([]rune(desc)) > 160 {
			desc = string([]rune(desc)[:157]) + "…"
		}
		ld := jsonLD(map[string]any{
			"@context": "https://schema.org", "@type": "TechArticle",
			"headline": title, "description": desc, "inLanguage": "zh-CN", "dateModified": buildDate,
			"author":           map[string]any{"@type": "Organization", "name": "mygo-antdesign contributors"},
			"mainEntityOfPage": *flagSite + "/controls/" + s + ".html",
			"keywords":         "Go,golang,UI,Ant Design,antd,MyGo," + p.Name,
		})
		pv.Head = renderHead(title, desc, *flagSite+"/controls/"+s+".html", *flagSite+"/favicon.svg", "article", ld)
		pv.Header, pv.Footer = headerNav(), footerNav(buildDate)
		writeTemplate(filepath.Join(ctrlDir, s+".html"), pageTmpl, pv)
		addURL(*flagSite + "/controls/" + s + ".html")
	}
	sitemap.WriteString("</urlset>\n")
	_ = os.WriteFile(filepath.Join(*flagOut, "sitemap.xml"), []byte(sitemap.String()), 0o644)
	_ = os.WriteFile(filepath.Join(*flagOut, "llms.txt"), []byte(llms.String()), 0o644)

	// 目录页。
	total := len(pages)
	idesc := fmt.Sprintf("mygo-antdesign 全部 %d 个控件的文档：每页含可运行的 Go 示例代码与截图，Ant Design 风格，Go 语言，基于 MyGo，支持亮暗主题与紧凑密度。", total)
	ild := jsonLD(map[string]any{
		"@context": "https://schema.org", "@type": "CollectionPage",
		"name": "mygo-antdesign 控件文档", "url": *flagSite + "/controls/",
		"author": map[string]any{"@type": "Organization", "name": "mygo-antdesign contributors"},
	})
	iv := indexView{Site: *flagSite, Repo: *flagRepo, Version: *flagVersion, Categories: groups, Total: total, BuildDate: buildDate}
	iv.Head = renderHead("控件文档 · mygo-antdesign", idesc, *flagSite+"/controls/", *flagSite+"/favicon.svg", "website", ild)
	iv.Header, iv.Footer = headerNav(), footerNav(buildDate)
	writeTemplate(filepath.Join(ctrlDir, "index.html"), indexTmpl, iv)

	fmt.Printf("docsite: 生成 %d 个控件页、%d 张截图、目录页与 sitemap → %s\n", len(pages), len(copied), ctrlDir)
}

// copyDir 把 src 下的普通文件复制到 dst（不递归；tokens/ 是平铺目录）。
func copyDir(src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(src, e.Name()))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dst, e.Name()), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// writeTemplate 以 data 渲染模板（页面模板直接取结构体字段）并写入文件。
func writeTemplate(path, text string, data any) {
	t := template.Must(template.New("page").Funcs(template.FuncMap{"inc": func(i int) int { return i + 1 }}).Parse(text))
	var sb strings.Builder
	if err := t.Execute(&sb, data); err != nil {
		fmt.Fprintf(os.Stderr, "docsite: 渲染 %s 失败: %v\n", path, err)
		os.Exit(1)
	}
	if err := os.WriteFile(path, []byte(sb.String()), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "docsite: 写入 %s 失败: %v\n", path, err)
		os.Exit(1)
	}
}

// jsonLD 把结构化数据序列化成 <script type="application/ld+json"> 片段。
func jsonLD(v any) template.HTML {
	b, err := json.Marshal(v)
	if err != nil {
		log.Fatal(err)
	}
	return template.HTML(`<script type="application/ld+json">` + string(b) + `</script>`)
}

const faviconSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><rect width="64" height="64" rx="14" fill="#1677ff"/><path d="M18 46 32 16l14 30h-8l-6-14-6 14z" fill="#fff"/></svg>`
