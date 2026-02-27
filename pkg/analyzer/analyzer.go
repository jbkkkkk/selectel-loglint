package analyzer

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

const (
	Name = "loglint"
	Doc  = "Checks log messages for compliance with style and security rules"
)

var currentConfig Config

func init() {
	currentConfig = GetDefaultConfig()
}

func SetConfig(config Config) {
	currentConfig = config
}

func New() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:     Name,
		Doc:      Doc,
		Requires: []*analysis.Analyzer{inspect.Analyzer},
		Run:      run,
	}
}

type logCallInfo struct {
	Pos    token.Pos
	MsgArg ast.Expr
	Args   []ast.Expr
	Call   *ast.CallExpr
	Logger string
}

func isLogCall(pass *analysis.Pass, call *ast.CallExpr) *logCallInfo {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil
	}

	ident, ok := sel.X.(*ast.Ident)
	if !ok {
		return nil
	}

	obj := pass.TypesInfo.Uses[ident]
	if obj == nil {
		return nil
	}

	method := sel.Sel.Name

	if pkgName, ok := obj.(*types.PkgName); ok {
		pkgPath := pkgName.Imported().Path()

		if pkgPath == "log/slog" && isSlogMethod(method) {
			msgArg := extractSlogMessageArg(call, method)
			if msgArg == nil {
				return nil
			}
			return &logCallInfo{
				Pos:    call.Pos(),
				MsgArg: msgArg,
				Args:   call.Args,
				Call:   call,
				Logger: "slog",
			}
		}

		if pkgPath == "go.uber.org/zap" && isZapMethod(method) {
			msgArg := extractZapMessageArg(call, method)
			if msgArg == nil {
				return nil
			}
			return &logCallInfo{
				Pos:    call.Pos(),
				MsgArg: msgArg,
				Args:   call.Args,
				Call:   call,
				Logger: "zap",
			}
		}

		return nil
	}

	typ := pass.TypesInfo.TypeOf(ident)
	if typ == nil {
		return nil
	}
	if ptr, ok := typ.(*types.Pointer); ok {
		typ = ptr.Elem()
	}
	named, ok := typ.(*types.Named)
	if !ok {
		return nil
	}
	pkg := named.Obj().Pkg()
	if pkg == nil {
		return nil
	}

	pkgPath := pkg.Path()

	if pkgPath == "log/slog" && isSlogMethod(method) {
		msgArg := extractSlogMessageArg(call, method)
		if msgArg == nil {
			return nil
		}
		return &logCallInfo{
			Pos:    call.Pos(),
			MsgArg: msgArg,
			Args:   call.Args,
			Call:   call,
			Logger: "slog",
		}
	}

	if pkgPath == "go.uber.org/zap" && isZapMethod(method) {
		msgArg := extractZapMessageArg(call, method)
		if msgArg == nil {
			return nil
		}
		return &logCallInfo{
			Pos:    call.Pos(),
			MsgArg: msgArg,
			Args:   call.Args,
			Call:   call,
			Logger: "zap",
		}
	}

	return nil
}

func isSlogMethod(method string) bool {
	switch method {
	case "Info", "Error", "Warn", "Debug", "Log":
		return true
	default:
		return false
	}
}

func extractSlogMessageArg(call *ast.CallExpr, method string) ast.Expr {
	if method == "Log" && len(call.Args) >= 3 {
		return call.Args[2]
	}
	if len(call.Args) >= 1 {
		return call.Args[0]
	}
	return nil
}

func isZapMethod(method string) bool {
	if method[len(method)-1:] == "f" {
		base := method[:len(method)-1]
		switch base {
		case "Info", "Error", "Warn", "Debug":
			return true
		}
	} else {
		switch method {
		case "Info", "Error", "Warn", "Debug":
			return true
		}
	}
	return false
}

func extractZapMessageArg(call *ast.CallExpr, method string) ast.Expr {
	if len(call.Args) == 0 {
		return nil
	}
	return call.Args[0]
}

func run(pass *analysis.Pass) (interface{}, error) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	nodeFilter := []ast.Node{
		(*ast.CallExpr)(nil),
	}

	insp.Preorder(nodeFilter, func(n ast.Node) {
		call := n.(*ast.CallExpr)

		logCall := isLogCall(pass, call)
		if logCall != nil {
			applyRules(pass, logCall)
		}
	})

	return nil, nil
}
