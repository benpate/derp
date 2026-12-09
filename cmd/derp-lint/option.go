package main

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// derpPath is the import path of the package whose options this analyzer checks.
const derpPath = "github.com/benpate/derp"

// optionAnalyzer reports a derp option function that is used as a value and never called.
var optionAnalyzer = &analysis.Analyzer{
	Name:     "derpoption",
	Doc:      "reports a derp option, such as derp.WithNotFound, that is written without its parentheses",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      runOption,
}

// runOption checks every use of a derp option function outside derp.
func runOption(pass *analysis.Pass) (any, error) {

	// derp's own tests pass an uncalled option on purpose.
	if pass.Pkg.Path() == derpPath || pass.Pkg.Path() == derpPath+"_test" {
		return nil, nil
	}

	walker, isInspector := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	if !isInspector {
		return nil, nil
	}

	walker.WithStack([]ast.Node{(*ast.Ident)(nil)}, func(node ast.Node, push bool, stack []ast.Node) bool {

		identifier, isIdentifier := node.(*ast.Ident)

		if !push || !isIdentifier {
			return true
		}

		function, isFunction := pass.TypesInfo.Uses[identifier].(*types.Func)

		if !isFunction || !returnsOption(function) {
			return true
		}

		if isCalled(stack) {
			return true
		}

		expression := optionExpression(stack)

		diagnostic := analysis.Diagnostic{
			Pos:     expression.Pos(),
			End:     expression.End(),
			Message: "derp." + function.Name() + " is not called, so it sets nothing; write derp." + function.Name() + "(...)",
		}

		// Only an option that takes no argument can be corrected without a guess.
		if signature, isSignature := function.Type().(*types.Signature); isSignature && signature.Params().Len() == 0 {
			diagnostic.Message = "derp." + function.Name() + " is not called; write derp." + function.Name() + "()"
			diagnostic.SuggestedFixes = []analysis.SuggestedFix{{
				Message:   "Call the option",
				TextEdits: []analysis.TextEdit{{Pos: expression.End(), End: expression.End(), NewText: []byte("()")}},
			}}
		}

		pass.Report(diagnostic)
		return true
	})

	return nil, nil
}

// returnsOption returns TRUE if the function is declared in derp and returns a derp.Option.
func returnsOption(function *types.Func) bool {

	if function.Pkg() == nil || function.Pkg().Path() != derpPath {
		return false
	}

	signature, isSignature := function.Type().(*types.Signature)

	if !isSignature || signature.Results().Len() != 1 {
		return false
	}

	named, isNamed := signature.Results().At(0).Type().(*types.Named)

	if !isNamed {
		return false
	}

	return named.Obj().Name() == "Option" && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == derpPath
}

// optionExpression returns the whole expression that names the option: `derp.WithNotFound`, or the bare identifier.
func optionExpression(stack []ast.Node) ast.Expr {

	identifier, _ := stack[len(stack)-1].(*ast.Ident)

	if len(stack) < 2 {
		return identifier
	}

	if selector, isSelector := stack[len(stack)-2].(*ast.SelectorExpr); isSelector && selector.Sel == identifier {
		return selector
	}

	return identifier
}

// isCalled returns TRUE if the identifier at the top of the stack is the function of a call expression.
func isCalled(stack []ast.Node) bool {

	expression := optionExpression(stack)
	index := len(stack) - 2

	if _, isSelector := expression.(*ast.SelectorExpr); isSelector {
		index--
	}

	// Step out of any parentheses around the name.
	for index >= 0 {

		parenthesized, isParenthesized := stack[index].(*ast.ParenExpr)

		if !isParenthesized {
			break
		}

		expression = parenthesized
		index--
	}

	if index < 0 {
		return false
	}

	call, isCall := stack[index].(*ast.CallExpr)
	return isCall && call.Fun == expression
}
