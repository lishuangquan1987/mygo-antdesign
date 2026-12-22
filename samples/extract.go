package sample

import "strings"

// Extract 从嵌入的源码里提取 // sample:<name> … // /sample 标记段，
// 返回展示给用户的真实代码（示例即源码，永不漂移）。
// 缺少标记段时返回注释提示，而不是空串，便于发现遗漏。
//
// 标记必须独占一行（可带前导空白）：开始标记按整行匹配并消费到行尾，
// 名称后要求是空白或行尾，因此 sample:foo 不会命中 sample:fooBar；结束
// 标记同样按整行边界查找，避免代码里的 // /sampleFoo 提前截断。
func Extract(src, name string) string {
	begin := "// sample:" + name
	end := "// /sample"
	_, bodyStart, ok := findMarkerLine(src, begin, 0)
	if !ok {
		return "// 未找到标记段 " + begin
	}
	endStart, _, ok := findMarkerLine(src, end, bodyStart)
	if !ok {
		return "// 标记段 " + begin + " 缺少结束标记"
	}
	seg := src[bodyStart:endStart]
	seg = strings.Trim(seg, "\r\n")
	if strings.TrimSpace(seg) == "" {
		return "// 标记段 " + begin + " 为空"
	}
	return seg
}

// findMarkerLine 从 from 起逐行查找独占一行的标记：行首可有空白，标记后
// 必须是空白或行尾。begin 返回标记所在行行首下标，after 返回下一行行首
// 下标（标记行整体被消费，行尾空格或附注不会进入代码片段）。
func findMarkerLine(src, marker string, from int) (begin, after int, ok bool) {
	for pos := from; pos <= len(src); {
		lineEnd := strings.IndexByte(src[pos:], '\n')
		next := len(src)
		if lineEnd >= 0 {
			lineEnd += pos
			next = lineEnd + 1
		} else {
			lineEnd = len(src)
		}
		line := strings.TrimSuffix(src[pos:lineEnd], "\r")
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, marker) {
			rest := trimmed[len(marker):]
			if rest == "" || rest[0] == ' ' || rest[0] == '\t' {
				return pos, next, true
			}
		}
		if next == len(src) && lineEnd == len(src) {
			break
		}
		pos = next
	}
	return 0, 0, false
}
