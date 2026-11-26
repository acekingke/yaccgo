package builder

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	utils "github.com/acekingke/yaccgo/Utils"
)

func TestVerboseErrorListsExpectedToken(t *testing.T) {
	grammar := `%{
package main
import "fmt"
%}
%token NUM BAD
%%
start: NUM;
%%
type lexer struct { message string; done bool }
func (l *lexer) Lex(*ValType) int {
 if l.done { return 0 }
 l.done = true; return BAD
}
func (l *lexer) Error(message string) { l.message = message }
func main() {
 YaccGoErrorVerbose = true
 l := &lexer{}
 ParserWithLexer(l)
 fmt.Println(l.message)
}
`
	utils.LexerOnly = true
	defer func() { utils.LexerOnly = false }()
	output := filepath.Join(t.TempDir(), "parser.go")
	if err := TemplateGenFromString(grammar, output); err != nil {
		t.Fatal(err)
	}
	result, err := exec.Command("go", "run", output).CombinedOutput()
	if err != nil {
		t.Fatalf("generated parser failed: %v\n%s", err, result)
	}
	if strings.TrimSpace(string(result)) != "syntax error: unexpected BAD, expecting NUM" {
		t.Fatalf("result = %q", result)
	}
	utils.ObjectMode = true
	defer func() { utils.ObjectMode = false }()
	objectGrammar := strings.ReplaceAll(grammar, "ParserWithLexer(l)", "MakeParserContext().ParserWithLexer(l)")
	objectOutput := filepath.Join(t.TempDir(), "parser.go")
	if err := TemplateGenFromString(objectGrammar, objectOutput); err != nil {
		t.Fatal(err)
	}
	objectResult, err := exec.Command("go", "run", objectOutput).CombinedOutput()
	if err != nil {
		t.Fatalf("generated object parser failed: %v\n%s", err, objectResult)
	}
	if strings.TrimSpace(string(objectResult)) != "syntax error: unexpected BAD, expecting NUM" {
		t.Fatalf("object result = %q", objectResult)
	}
}
