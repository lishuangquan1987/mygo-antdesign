package main

import "go/ast"

// messageConstructors 是 v2 中返回 string 句柄、而不是 ui.Element 的反馈 API。
// v1 的「首参 *ui.Context」口径把它们计入 139 个控件入口；v2 保留同一口径，
// 其余构造函数则以「返回 ui.Element / *ui.ListElement」识别——v2 的构造函数
// 已不再接收 c *ui.Context。
var messageConstructors = map[string]bool{
	"Message": true, "MessageDismiss": true, "MessageDismissAll": true, "Notify": true,
}

// isElementResult 报告结果类型是否为 ui.Element 或 *ui.ListElement（含泛型
// 实例化，如 *ui.ListElement[T, K]）。星号、索引与多索引包装都剥掉再看。
func isElementResult(expr ast.Expr) bool {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return isElementResult(t.X)
	case *ast.IndexExpr:
		return isElementResult(t.X)
	case *ast.IndexListExpr:
		return isElementResult(t.X)
	case *ast.SelectorExpr:
		pkg, ok := t.X.(*ast.Ident)
		if !ok || pkg.Name != "ui" {
			return false
		}
		return t.Sel.Name == "Element" || t.Sel.Name == "ListElement"
	}
	return false
}

// isConstructor 报告导出函数是否计入 v2 的「控件构造函数」口径：返回值是
// ui.Element / *ui.ListElement 的导出函数，另加 Message / Notify 消息系列。
// 主题 Sub 由调用方的文件排除规则处理；OpenVideo 返回 (*ui.VideoPlayer, error)，
// 是打开播放器的工具函数，不计入。
func isConstructor(fn *ast.FuncDecl) bool {
	if fn.Recv != nil || !fn.Name.IsExported() {
		return false
	}
	if messageConstructors[fn.Name.Name] {
		return true
	}
	if fn.Type.Results == nil || len(fn.Type.Results.List) == 0 {
		return false
	}
	return isElementResult(fn.Type.Results.List[0].Type)
}
