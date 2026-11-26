package builder

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	utils "github.com/acekingke/yaccgo/Utils"
)

func TestPrefixGeneratedParserWithExternalLexer(t *testing.T) {
	grammar := `%{
package main
import "fmt"
var parserContext *Context
%}
%union { val int }
%token <val> NUM
%type <val> start
%%
start: NUM;
%%
type lexer struct { done bool }
func (l *lexer) Lex(v *ValType) int {
 if l.done { return 0 }
 l.done = true; v.val = 42; return NUM
}

func (l *lexer) Error(message string) { panic(message) }
func main() {
 parserContext = NewParser()
 fmt.Println(parserContext.Parse(&lexer{}), parserContext.Lookahead())
}


`
	utils.ObjectMode = true
	utils.LexerOnly = true
	utils.GeneratedPrefix = "calc"
	defer func() {
		utils.ObjectMode = false
		utils.LexerOnly = false
		utils.GeneratedPrefix = ""
	}()
	output := filepath.Join(t.TempDir(), "parser.go")
	if err := TemplateGenFromString(grammar, output); err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(source), "type calcValType struct") ||
		!strings.Contains(string(source), "func calcNewParser()") ||
		!strings.Contains(string(source), "var calcYaccGoErrorVerbose bool") ||
		!strings.Contains(string(source), "var parserContext *calcContext") {
		t.Fatalf("generated identifiers were not consistently prefixed")
	}
	result, err := exec.Command("go", "run", output).CombinedOutput()
	if err != nil {
		t.Fatalf("generated parser failed: %v\n%s", err, result)
	}
	if strings.TrimSpace(string(result)) != "0 -1" {
		t.Fatalf("result = %q, want 0 -1", result)
	}
}

func TestGoyaccNamesWithPrefix(t *testing.T) {
	grammar := `%{
package main
import "fmt"
%}
%union {
 val int
}
%token <val> NUM
%type <val> start
%%
start: NUM;
%%
type exprLex struct { token int; errors int }
func (l *exprLex) Lex(v *exprSymType) int {
 if l.token == 0 { return 0 }
 token := l.token; l.token = 0
 v.val = 7
 return token
}
func (l *exprLex) Error(string) { l.errors++ }
func main() {
 good := &exprLex{token:NUM}
 bad := &exprLex{token:NUM+1}
 var lexer exprLexer = good
 fmt.Println(exprParse(lexer), exprParse(bad), bad.errors)
}
`
	utils.GeneratedPrefix = "expr"
	utils.LexerOnly = true
	defer func() { utils.GeneratedPrefix = ""; utils.LexerOnly = false; utils.ObjectMode = false }()
	for _, objectMode := range []bool{false, true} {
		utils.ObjectMode = objectMode
		output := filepath.Join(t.TempDir(), "parser.go")
		if err := TemplateGenFromString(grammar, output); err != nil {
			t.Fatal(err)
		}
		result, err := exec.Command("go", "run", output).CombinedOutput()
		if err != nil {
			t.Fatalf("object mode %v: generated parser failed: %v\n%s", objectMode, err, result)
		}
		if strings.TrimSpace(string(result)) != "0 1 1" {
			t.Fatalf("object mode %v: result = %q, want 0 1 1", objectMode, result)
		}
	}
}

func TestPrefixGeneratedGoPreservesUnrelatedNames(t *testing.T) {
	source := []byte(`package main
// Parser in a comment
var Parser = "Parser in a string"
func main() { Parser := 1; _ = Parser }
`)
	got, err := prefixGeneratedGo(source, "calc")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), `var calcParser = "Parser in a string"`) ||
		!strings.Contains(string(got), "Parser := 1") ||
		!strings.Contains(string(got), "// Parser in a comment") {
		t.Fatalf("unexpected rename:\n%s", got)
	}
	if _, err := prefixGeneratedGo(source, "123"); err == nil {
		t.Fatal("expected invalid prefix error")
	}
}

func TestInvalidPrefixDoesNotCreateOutput(t *testing.T) {
	utils.GeneratedPrefix = "123"
	defer func() { utils.GeneratedPrefix = "" }()
	output := filepath.Join(t.TempDir(), "parser.go")
	if err := TemplateGenFromString("", output); err == nil {
		t.Fatal("expected invalid prefix error")
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatalf("unexpected generated output: %v", err)
	}
}
