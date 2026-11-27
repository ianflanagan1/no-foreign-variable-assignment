// Package noforeignvariableassignment reports code that gives another
// package's package-level variable a new value, or takes the address of
// its storage, through which code could.
//
// A variable's storage is the variable itself, and the fields and elements
// held in it: a field of a struct and an element of an array that the
// variable holds as a value, not through a pointer, slice or map. Code can
// change that storage only through an expression that names the variable,
// so reading the syntax finds every way, and a write through a pointer the
// variable holds changes another value, not the variable.
//
// It reports them in every package it is run on except the standard
// library's, whose code is the language's own implementation. Run on the
// pattern all, it reads every package the program builds, its dependencies
// among them.
package noforeignvariableassignment

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// New returns the analyzer.
func New() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:     "noforeignvariableassignment",
		Doc:      "reports code that assigns another package's variable, or takes the address of its storage, outside the standard library",
		Requires: []*analysis.Analyzer{inspect.Analyzer},
		Run: func(pass *analysis.Pass) (any, error) {
			if isStandard(pass) {
				return nil, nil
			}
			in, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
			if !ok {
				return nil, nil
			}
			in.Preorder(nodeTypes(), func(n ast.Node) { report(pass, n) })
			return nil, nil
		},
	}
}

// isStandard reports whether the package being analyzed is the standard
// library's, or one of its tests: one in no module with a path, whose
// import path's first element has no dot, once the .test that names a
// generated test main is set aside. A driver gives a standard-library
// package no module, or one with no path.
func isStandard(pass *analysis.Pass) bool {
	first, _, _ := strings.Cut(strings.TrimSuffix(pass.Pkg.Path(), ".test"), "/")
	inModule := pass.Module != nil && pass.Module.Path != ""
	return !inModule && !strings.Contains(first, ".")
}

func nodeTypes() []ast.Node {
	return []ast.Node{
		(*ast.AssignStmt)(nil),
		(*ast.IncDecStmt)(nil),
		(*ast.RangeStmt)(nil),
		(*ast.UnaryExpr)(nil),
		(*ast.SliceExpr)(nil),
		(*ast.SelectorExpr)(nil),
	}
}

func report(pass *analysis.Pass, n ast.Node) {
	switch node := n.(type) {
	case *ast.AssignStmt:
		reportAssignment(pass, node)
	case *ast.IncDecStmt:
		reportAssigned(pass, node.X)
	case *ast.RangeStmt:
		if node.Tok == token.ASSIGN {
			reportAssigned(pass, node.Key)
			reportAssigned(pass, node.Value)
		}
	case *ast.UnaryExpr:
		if node.Op == token.AND {
			reportAddressed(pass, node.X)
		}
	case *ast.SliceExpr:
		reportSliced(pass, node)
	case *ast.SelectorExpr:
		reportMethodSelected(pass, node)
	}
}

func reportAssignment(pass *analysis.Pass, a *ast.AssignStmt) {
	if a.Tok == token.DEFINE {
		return
	}
	for _, lhs := range a.Lhs {
		reportAssigned(pass, lhs)
	}
}

// reportSliced reports slicing an array a variable holds, which takes the
// array's address.
func reportSliced(pass *analysis.Pass, s *ast.SliceExpr) {
	if _, ok := underlying(pass, s.X).(*types.Array); ok {
		reportAddressed(pass, s.X)
	}
}

// reportMethodSelected reports selecting a method with a pointer receiver
// on a value that isn't a pointer, which takes the value's address.
func reportMethodSelected(pass *analysis.Pass, sel *ast.SelectorExpr) {
	if !hasPointerReceiver(pass, sel) {
		return
	}
	if _, ok := underlying(pass, sel.X).(*types.Pointer); !ok {
		reportAddressed(pass, sel.X)
	}
}

func reportAssigned(pass *analysis.Pass, e ast.Expr) {
	if v := storageOf(pass, e); v != nil {
		pass.Reportf(e.Pos(), "assigns %s, a variable another package declares; pass the value as an argument, or call a function of %s that sets it",
			name(v), v.Pkg().Name())
	}
}

func reportAddressed(pass *analysis.Pass, e ast.Expr) {
	if v := storageOf(pass, e); v != nil {
		pass.Reportf(e.Pos(), "takes the address of %s, a variable another package declares, through which code could assign it; copy its value instead",
			name(v))
	}
}

func name(v *types.Var) string {
	return v.Pkg().Name() + "." + v.Name()
}

// storageOf returns the package-level variable of another package whose
// storage e is: the variable, or a field or element held in it as a value.
// It returns nil for any other expression, such as one that reaches a value
// through a pointer, a slice or a map.
func storageOf(pass *analysis.Pass, e ast.Expr) *types.Var {
	switch x := e.(type) {
	case nil:
		return nil
	case *ast.ParenExpr:
		return storageOf(pass, x.X)
	case *ast.Ident:
		return foreignVariable(pass, pass.TypesInfo.Uses[x])
	case *ast.SelectorExpr:
		if sel, ok := pass.TypesInfo.Selections[x]; ok {
			if sel.Kind() != types.FieldVal || sel.Indirect() {
				return nil
			}
			return storageOf(pass, x.X)
		}
		return foreignVariable(pass, pass.TypesInfo.Uses[x.Sel])
	case *ast.IndexExpr:
		if _, ok := underlying(pass, x.X).(*types.Array); !ok {
			return nil
		}
		return storageOf(pass, x.X)
	default:
		return nil
	}
}

// foreignVariable returns obj if it is a package-level variable that
// another package declares.
func foreignVariable(pass *analysis.Pass, obj types.Object) *types.Var {
	v, ok := obj.(*types.Var)
	if !ok || v.Pkg() == nil || v.Pkg() == pass.Pkg || v.Parent() != v.Pkg().Scope() {
		return nil
	}
	return v
}

// hasPointerReceiver reports whether sel selects a method, to call or as a
// method value, whose receiver is a pointer, so that Go takes the address
// of the value it is selected on when that value isn't a pointer.
func hasPointerReceiver(pass *analysis.Pass, sel *ast.SelectorExpr) bool {
	s, ok := pass.TypesInfo.Selections[sel]
	if !ok || s.Kind() != types.MethodVal {
		return false
	}
	fn, ok := s.Obj().(*types.Func)
	if !ok {
		return false
	}
	recv := fn.Signature().Recv()
	if recv == nil {
		return false
	}
	_, isPointer := recv.Type().Underlying().(*types.Pointer)
	return isPointer
}

func underlying(pass *analysis.Pass, e ast.Expr) types.Type {
	t := pass.TypesInfo.TypeOf(e)
	if t == nil {
		return nil
	}
	return t.Underlying()
}
