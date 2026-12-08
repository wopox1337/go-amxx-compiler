package pawnlint

import "github.com/wopox1337/go-amxx-compiler/internal/syntax"

// A successful call yields the only handle the caller can use to release
// the resource. Check only a standalone call, not ownership across scopes,
// and require the exact verified stock native rather than a matching spelling.
func checkDiscardedHandle(c *Context) {
	a, bindings := stockHandleEvidence(c)
	if a == nil {
		return
	}
	type resource struct{ header, release string }
	resources := map[string]resource{
		"ArrayCreate":    {"cellarray.inc", "ArrayDestroy"},
		"TrieCreate":     {"celltrie.inc", "TrieDestroy"},
		"CreateDataPack": {"datapack.inc", "DestroyDataPack"},
		"menu_create":    {"newmenus.inc", "menu_destroy"},
		"fopen":          {"file.inc", "fclose"},
	}
	var visit func(*syntax.Node)
	visit = func(n *syntax.Node) {
		if n.Kind == syntax.StatementNode {
			call := stockHandleStatementCall(c, n)
			native, span, args, ok := stockBoundNativeCall(a, bindings, call)
			if res, known := resources[native.Name]; ok && known && a.Files[native.Location.File-1].Source.Name == res.header &&
				(native.Name != "ArrayCreate" || !invalidArrayCellSize(c, args)) {
				c.Emit(span, "The handle returned by "+native.Name+" is discarded; save it and release it with "+res.release)
			}
		}
		for _, child := range n.Children {
			if child.Kind != syntax.TokenNode {
				visit(child)
			}
		}
	}
	visit(c.Tree.Root)
}
