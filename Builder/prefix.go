package builder

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"regexp"
)

var validPrefix = regexp.MustCompile(`^[A-Za-z_][A-Za-z_0-9]*$`)

var generatedNames = map[string]bool{
	"Context": true, "ValType": true, "YaccGoLexer": true, "StateSym": true,
	"SymType": true, "Lexer": true, "Parse": true,
	"IsTrace": true, "YaccGoErrorVerbose": true, "StateSymStack": true, "StackPointer": true, "globalContext": true,
	"StatePackAction": true, "StatePackOffset": true, "StackPackCheck": true,
	"StackPackActDef": true, "StackPackGotoDef": true, "StateActionArray": true,
	"parserErrorMessage": true, "parserErrorMessages": true, "ERROR_ACTION": true,
	"ACCEPT_ACTION": true, "NTERMINALS": true, "TraceShift": true,
	"ReduceFunc": true, "PushStateSym": true, "PopStateSym": true,
	"ParserInit": true, "PushContex": true, "PopContex": true,
	"Parser": true, "ParserWithLexer": true, "parseWithSource": true,
	"fetchLookAhead": true, "translate": true, "TraceTranslate": true,
	"TraceReduce": true, "TracePingFun": true, "PingType": true,
	"schan": true, "ochan": true, "finished": true, "handlerPing": true,
	"ParserFun": true, "MakeParserContext": true, "NewParser": true,
}

func prefixGeneratedGo(source []byte, prefix string) ([]byte, error) {
	if !validPrefix.MatchString(prefix) {
		return nil, fmt.Errorf("invalid Go identifier prefix %q", prefix)
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "generated.go", source, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("cannot prefix generated Go code: %w", err)
	}
	targets := make(map[*ast.Object]string)
	add := func(id *ast.Ident) {
		if generatedNames[id.Name] && id.Obj != nil {
			targets[id.Obj] = prefix + id.Name
		}
	}
	for _, declaration := range file.Decls {
		switch d := declaration.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil {
				add(d.Name)
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					add(s.Name)
				case *ast.ValueSpec:
					for _, name := range s.Names {
						add(name)
					}
				}
			}
		}
	}
	fieldKeys := make(map[*ast.Ident]bool)
	semanticFields := make(map[*ast.Ident]bool)
	ast.Inspect(file, func(node ast.Node) bool {
		if pair, ok := node.(*ast.KeyValueExpr); ok {
			if key, ok := pair.Key.(*ast.Ident); ok {
				fieldKeys[key] = true
				if key.Name == "ValType" {
					semanticFields[key] = true
				}
			}
		}
		if selector, ok := node.(*ast.SelectorExpr); ok && selector.Sel.Name == "ValType" {
			semanticFields[selector.Sel] = true
		}
		return true
	})
	ast.Inspect(file, func(node ast.Node) bool {
		if id, ok := node.(*ast.Ident); ok {
			if semanticFields[id] {
				id.Name = prefix + "ValType"
				return true
			}
			if replacement, found := targets[id.Obj]; found && !fieldKeys[id] {
				id.Name = replacement
			}
		}
		return true
	})
	var output bytes.Buffer
	if err := format.Node(&output, fset, file); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}
