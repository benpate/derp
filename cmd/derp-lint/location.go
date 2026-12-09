package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// locationAnalyzer reports a `const location` that names a function other than the one that contains it.
var locationAnalyzer = &analysis.Analyzer{
	Name: "derplocation",
	Doc:  "reports a `const location` that names a different function or receiver than the one that contains it",
	Run:  runLocation,
}

// locationStrict requires the whole string to be `package.Receiver.Function`, with no other prefix.
var locationStrict bool

func init() {
	locationAnalyzer.Flags.BoolVar(&locationStrict, "strict", false, "require the form package.Receiver.Function, with no other prefix")
}

// runLocation checks every `const location` declared in the body of a named function.
func runLocation(pass *analysis.Pass) (any, error) {

	for _, file := range pass.Files {

		// A test may copy another function's location on purpose, and its errors are never reported.
		if strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go") {
			continue
		}

		for _, declaration := range file.Decls {

			function, isFunction := declaration.(*ast.FuncDecl)

			if !isFunction || function.Body == nil {
				continue
			}

			checkLocations(pass, function)
		}
	}

	return nil, nil
}

// checkLocations walks one function body, skipping function literals, which have no name to check against.
func checkLocations(pass *analysis.Pass, function *ast.FuncDecl) {

	ast.Inspect(function.Body, func(node ast.Node) bool {

		switch typed := node.(type) {

		case *ast.FuncLit:
			return false

		case *ast.GenDecl:
			if typed.Tok == token.CONST {
				checkLocationSpecs(pass, function, typed.Specs)
			}
		}

		return true
	})
}

// checkLocationSpecs reports each constant named `location` whose string does not match the function.
func checkLocationSpecs(pass *analysis.Pass, function *ast.FuncDecl, specs []ast.Spec) {

	for _, spec := range specs {

		valueSpec, isValueSpec := spec.(*ast.ValueSpec)

		if !isValueSpec {
			continue
		}

		for index, name := range valueSpec.Names {

			if name.Name != "location" || index >= len(valueSpec.Values) {
				continue
			}

			literal, isLiteral := valueSpec.Values[index].(*ast.BasicLit)

			if !isLiteral || literal.Kind != token.STRING {
				continue
			}

			actual, err := strconv.Unquote(literal.Value)

			if err != nil {
				continue
			}

			expected := expectedLocation(actual, pass.Pkg, receiverName(function), function.Name.Name, locationStrict)

			if expected == actual {
				continue
			}

			pass.Report(analysis.Diagnostic{
				Pos:     literal.Pos(),
				End:     literal.End(),
				Message: "location " + strconv.Quote(actual) + " does not name its function; want " + strconv.Quote(expected),
				SuggestedFixes: []analysis.SuggestedFix{{
					Message:   "Rename the location to " + strconv.Quote(expected),
					TextEdits: []analysis.TextEdit{{Pos: literal.Pos(), End: literal.End(), NewText: []byte(strconv.Quote(expected))}},
				}},
			})
		}
	}
}

// expectedLocation returns the location that a function should declare, keeping as much of `actual` as is correct.
// It returns `actual` unchanged when there is nothing to correct.
func expectedLocation(actual string, pkg *types.Package, receiver string, function string, strict bool) string {

	if strict {
		return joinLocation(pkg.Name(), receiver, function)
	}

	segments := strings.Split(actual, ".")
	prefix := segments[:len(segments)-1]
	final := segments[len(segments)-1]

	// A package written with an underscore in place of the dot, as in `handler.mastodon_GetStatus`, is correct.
	if strings.HasSuffix(final, "_"+function) {
		return actual
	}

	// A location that stops at the receiver is missing only its function name.
	if receiver != "" && final != function && strings.EqualFold(final, receiver) {
		return joinLocation(strings.Join(prefix, "."), receiver, function)
	}

	// With no segment before the function name, only the function name can be checked.
	if len(prefix) == 0 {
		return function
	}

	last := prefix[len(prefix)-1]

	// RULE: The segment before the function name is the receiver, unless the receiver was left out.
	// It counts as a receiver when it names a type in this package, or differs from the receiver only by case.
	isReceiver := namesType(pkg, last) || (receiver != "" && strings.EqualFold(last, receiver))

	// A package named for its main type, such as `sender.Sender`, is the package when it is spelled that way.
	if last == pkg.Name() && last != receiver {
		isReceiver = false
	}

	if isReceiver {
		prefix = prefix[:len(prefix)-1]
		return joinLocation(strings.Join(prefix, "."), receiver, function)
	}

	return joinLocation(strings.Join(prefix, "."), "", function)
}

// joinLocation joins the parts of a location with dots, leaving out the empty ones.
func joinLocation(parts ...string) string {

	result := make([]string, 0, len(parts))

	for _, part := range parts {
		if part != "" {
			result = append(result, part)
		}
	}

	return strings.Join(result, ".")
}

// namesType returns TRUE if the name is a type declared at the top of the package.
func namesType(pkg *types.Package, name string) bool {
	_, isType := pkg.Scope().Lookup(name).(*types.TypeName)
	return isType
}

// receiverName returns the name of the method's receiver type, or an empty string for a plain function.
func receiverName(function *ast.FuncDecl) string {

	if function.Recv == nil || len(function.Recv.List) == 0 {
		return ""
	}

	expression := function.Recv.List[0].Type

	for {
		switch typed := expression.(type) {

		case *ast.StarExpr:
			expression = typed.X

		case *ast.ParenExpr:
			expression = typed.X

		case *ast.IndexExpr:
			expression = typed.X

		case *ast.IndexListExpr:
			expression = typed.X

		case *ast.Ident:
			return typed.Name

		default:
			return ""
		}
	}
}
