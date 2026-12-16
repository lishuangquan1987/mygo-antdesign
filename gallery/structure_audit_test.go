package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	samples "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
)

// TestGalleryStructureDump 在 GALLERY_STRUCTURE=1 时把每一页的可访问元素树
// （角色/名字/包围盒）导出为 JSON，供结构层审查：文字是否溢出、控件尺寸是否
// 为 0、元素是否越出窗口、同行元素是否重叠。
//
// 用法：
//
//	GALLERY_STRUCTURE=1 GALLERY_STRUCTURE_OUT=.audit/structure.json \
//	  go test ./gallery -run TestGalleryStructureDump
func TestGalleryStructureDump(t *testing.T) {
	if os.Getenv("GALLERY_STRUCTURE") == "" {
		t.Skip("设置 GALLERY_STRUCTURE=1 以导出结构")
	}
	registerAllDemos()

	out := os.Getenv("GALLERY_STRUCTURE_OUT")
	if out == "" {
		out = filepath.Join("..", ".audit", "structure.json")
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		t.Fatal(err)
	}

	type node struct {
		Role  string  `json:"role"`
		Name  string  `json:"name"`
		X     float32 `json:"x"`
		Y     float32 `json:"y"`
		W     float32 `json:"w"`
		H     float32 `json:"h"`
		Value string  `json:"value,omitempty"`
	}
	type page struct {
		Name  string `json:"name"`
		Nodes []node `json:"nodes"`
	}

	var pages []page
	dump := func(name string, g *Gallery) {
		tt := ui.NewTester(g.View, 1280, 800)
		tt.Frame()
		var nodes []node
		for _, a := range tt.AccessAll() {
			nodes = append(nodes, node{
				Role:  fmt.Sprintf("%d", a.Role),
				Name:  a.Name,
				X:     a.Bounds.X,
				Y:     a.Bounds.Y,
				W:     a.Bounds.W,
				H:     a.Bounds.H,
				Value: a.Value,
			})
		}
		pages = append(pages, page{Name: name, Nodes: nodes})
	}

	dump(homeName, NewGallery())
	for _, d := range samples.Pages() {
		g := NewGallery()
		g.selected.Set(d.Name)
		dump(d.Name, g)
	}

	data, err := json.MarshalIndent(pages, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, data, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("导出 %d 页结构到 %s", len(pages), out)
}
