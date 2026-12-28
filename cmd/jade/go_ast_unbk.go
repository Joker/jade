package main

import (
	"go/ast"
	"go/token"
)

func (a *goAST) checkUnresolvedBlock() {
	// Nested mixins shadow the outer block. Match each use to the
	// declaration resolved by the parser.
	used := make(map[*ast.Object]bool)
	ast.Inspect(a.node, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && len(call.Args) == 1 {
			if id, ok := call.Args[0].(*ast.Ident); ok && id.Name == "block" {
				used[id.Obj] = true
			}
		}
		return true
	})

	ast.Inspect(a.node, func(n ast.Node) bool {
		body, ok := n.(*ast.BlockStmt)
		if !ok {
			return true
		}
		stmts := body.List[:0]
		for _, stmt := range body.List {
			if id := blockVariable(stmt); id != nil && id.Obj != nil && !used[id.Obj] {
				continue
			}
			stmts = append(stmts, stmt)
		}
		body.List = stmts
		return true
	})
}

// blockVariable recognizes the uninitialized variable emitted for a mixin.
func blockVariable(stmt ast.Stmt) *ast.Ident {
	decl, ok := stmt.(*ast.DeclStmt)
	if !ok {
		return nil
	}
	gen, ok := decl.Decl.(*ast.GenDecl)
	if !ok || gen.Tok != token.VAR || len(gen.Specs) != 1 {
		return nil
	}
	spec, ok := gen.Specs[0].(*ast.ValueSpec)
	if !ok || len(spec.Names) != 1 || spec.Names[0].Name != "block" || len(spec.Values) != 0 {
		return nil
	}
	return spec.Names[0]
}
