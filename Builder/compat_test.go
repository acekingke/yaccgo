package builder

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/acekingke/yaccgo/Utils"
)

func TestGeneratedParserRecoversAndKeepsSemanticValues(t *testing.T) {
	grammar := `%{
package main
import "fmt"
%}
%union { val int }
%token <val> NUM
%token BAD NL
%type <val> input line
%%
input: line { $$ = $1 } | input line { $$ = $1 + $2 } ;
line: NUM NL { $$ = $1 } | error NL { $$ = 0 } ;
%%
func GetToken(input string, v *ValType, pos *int) int {
 if *pos >= len(input) { return -1 }
 c := input[*pos]; *pos++
 switch c { case '1': v.val=1; return NUM; case 'x': return BAD; case '\n': return NL }
 return BAD
}

func main() { fmt.Println(Parser("x\n1\n").val) }
`
	output := filepath.Join(t.TempDir(), "parser.go")
	if err := TemplateGenFromString(grammar, output); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "run", output)
	result, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("generated parser failed: %v\n%s", err, result)
	}
	if strings.TrimSpace(string(result)) != "1" {
		t.Fatalf("result = %q, want 1", result)
	}
	if _, err := os.Stat(output); err != nil {
		t.Fatal(err)
	}
}

func TestMidruleActionRunsBeforeFollowingToken(t *testing.T) {
	grammar := `%{
package main
import "fmt"
var seen int
%}
%union { val int }
%token <val> A B
%type <val> input
%%
input: A { seen = $1 } B { $$ = seen + $3 } ;
%%
func GetToken(input string, v *ValType, pos *int) int {
 if *pos >= len(input) { return -1 }
 c := input[*pos]; *pos++
 if c == 'a' { v.val=2; return A }
 v.val=3; return B
}

func main() { fmt.Println(Parser("ab").val) }
`
	output := filepath.Join(t.TempDir(), "parser.go")
	if err := TemplateGenFromString(grammar, output); err != nil {
		t.Fatal(err)
	}
	result, err := exec.Command("go", "run", output).CombinedOutput()
	if err != nil {
		t.Fatalf("generated parser failed: %v\n%s", err, result)
	}
	if strings.TrimSpace(string(result)) != "5" {
		t.Fatalf("result = %q, want 5", result)
	}
}

func TestDefaultActionAndRepeatedParse(t *testing.T) {
	grammar := `%{
package main
import "fmt"
%}
%union { val int }
%token <val> NUM
%type <val> input
%%
input: NUM;
%%
func GetToken(input string, v *ValType, pos *int) int {
 if *pos >= len(input) { return 0 }
 v.val = int(input[*pos]-'0'); *pos++; return NUM
}

func main() { fmt.Println(Parser("2").val, Parser("3").val) }
`
	output := filepath.Join(t.TempDir(), "parser.go")
	if err := TemplateGenFromString(grammar, output); err != nil {
		t.Fatal(err)
	}
	result, err := exec.Command("go", "run", output).CombinedOutput()
	if err != nil {
		t.Fatalf("generated parser failed: %v\n%s", err, result)
	}
	if strings.TrimSpace(string(result)) != "2 3" {
		t.Fatalf("result = %q, want 2 3", result)
	}
}

func TestObjectParserCanBeReused(t *testing.T) {
	grammar := `%{
package main
import "fmt"
%}
%union { val int }
%token <val> NUM
%type <val> input
%%
input: NUM;
%%
func GetToken(input string, v *ValType, pos *int) int {
 if *pos >= len(input) { return -1 }
 v.val = int(input[*pos]-'0'); *pos++; return NUM
}

func main() { c := MakeParserContext(); fmt.Println(c.Parser("2").val, c.Parser("3").val) }
`
	utils.ObjectMode = true
	defer func() { utils.ObjectMode = false }()
	output := filepath.Join(t.TempDir(), "parser.go")
	if err := TemplateGenFromString(grammar, output); err != nil {
		t.Fatal(err)
	}
	result, err := exec.Command("go", "run", output).CombinedOutput()
	if err != nil {
		t.Fatalf("generated parser failed: %v\n%s", err, result)
	}
	if strings.TrimSpace(string(result)) != "2 3" {
		t.Fatalf("result = %q, want 2 3", result)
	}
}

func TestActionCommentDoesNotBreakGeneratedCode(t *testing.T) {
	grammar := `%{
package main
import "fmt"
%}
%union { val int }
%token <val> NUM
%type <val> input
%%
input: NUM { /* a comment with a closing marker */ text := "}"; _ = text; $$ = $1 };
%%
func GetToken(input string, v *ValType, pos *int) int {
 if *pos >= len(input) { return -1 }
 v.val = 7; *pos++; return NUM
}
func main() { fmt.Println(Parser("7").val) }
`
	output := filepath.Join(t.TempDir(), "parser.go")
	if err := TemplateGenFromString(grammar, output); err != nil {
		t.Fatal(err)
	}
	result, err := exec.Command("go", "run", output).CombinedOutput()
	if err != nil {
		t.Fatalf("generated parser failed: %v\n%s", err, result)
	}
	if strings.TrimSpace(string(result)) != "7" {
		t.Fatalf("result = %q, want 7", result)
	}
}

func TestTypedMidruleValueReferences(t *testing.T) {
	grammar := `%{
package main
import "fmt"
%}
%union { val int }
%token A B
%%
input: A { $<val>$ = $<val>1 + 1 } B { $<val>$ = $<val>2 + $<val>3 };
%%
func GetToken(input string, v *ValType, pos *int) int {
 if *pos >= len(input) { return 0 }
 c := input[*pos]; *pos++
 if c == 'a' { v.val = 2; return A }
 v.val = 3; return B
}
func main() { fmt.Println(Parser("ab").val) }
`
	output := filepath.Join(t.TempDir(), "parser.go")
	if err := TemplateGenFromString(grammar, output); err != nil {
		t.Fatal(err)
	}
	result, err := exec.Command("go", "run", output).CombinedOutput()
	if err != nil {
		t.Fatalf("generated parser failed: %v\n%s", err, result)
	}
	if strings.TrimSpace(string(result)) != "6" {
		t.Fatalf("result = %q, want 6", result)
	}
}

func TestEscapedCharacterGeneratesGo(t *testing.T) {
	grammar := `%{
package main
import "fmt"
%}
%token '\n'
%%
start: '\n';
%%
func GetToken(input string, v *ValType, pos *int) int {
 if *pos >= len(input) { return 0 }
 c := input[*pos]; *pos++; return int(c)
}
func main() { fmt.Println(Parser("\n") != nil) }
`
	output := filepath.Join(t.TempDir(), "parser.go")
	if err := TemplateGenFromString(grammar, output); err != nil {
		t.Fatal(err)
	}
	result, err := exec.Command("go", "run", output).CombinedOutput()
	if err != nil {
		t.Fatalf("generated parser failed: %v\n%s", err, result)
	}
	if strings.TrimSpace(string(result)) != "true" {
		t.Fatalf("result = %q, want true", result)
	}
}

func TestStringTokenAliasGeneratesGo(t *testing.T) {
	grammar := `%{
package main
import "fmt"
%}
%token WORD "word"
%%
start: "word";
%%
func GetToken(input string, v *ValType, pos *int) int {
 if *pos >= len(input) { return 0 }
 *pos++; return WORD
}
func main() { fmt.Println(Parser("w") != nil) }
`
	output := filepath.Join(t.TempDir(), "parser.go")
	if err := TemplateGenFromString(grammar, output); err != nil {
		t.Fatal(err)
	}
	result, err := exec.Command("go", "run", output).CombinedOutput()
	if err != nil {
		t.Fatalf("generated parser failed: %v\n%s", err, result)
	}
	if strings.TrimSpace(string(result)) != "true" {
		t.Fatalf("result = %q, want true", result)
	}
}

func TestExternalLexerReportsErrors(t *testing.T) {
	grammar := `%{
package main
import "fmt"
%}
%union { val int }
%token <val> NUM
%token BAD
%error BAD : "bad token"
%type <val> start
%%
start: NUM;
%%
type testLexer struct { input string; pos int; errors int; last string }
func (l *testLexer) Lex(v *ValType) int {
 if l.pos >= len(l.input) { return 0 }
 c := l.input[l.pos]; l.pos++
 if c == 'n' { v.val = 8; return NUM }
 return BAD
}

func (l *testLexer) Error(message string) { l.errors++; l.last = message }
func main() {
 good := &testLexer{input:"n"}; bad := &testLexer{input:"x"}
 value := ParserWithLexer(good); failed := ParserWithLexer(bad)
 fmt.Println(value.val, failed == nil, bad.errors, bad.last)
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
	if strings.TrimSpace(string(result)) != "8 true 1 syntax error: bad token" {
		t.Fatalf("result = %q, want custom error message", result)
	}
	utils.ObjectMode = true
	defer func() { utils.ObjectMode = false }()
	objectGrammar := strings.ReplaceAll(grammar, "ParserWithLexer(", "MakeParserContext().ParserWithLexer(")
	objectOutput := filepath.Join(t.TempDir(), "parser.go")
	if err := TemplateGenFromString(objectGrammar, objectOutput); err != nil {
		t.Fatal(err)
	}
	objectResult, err := exec.Command("go", "run", objectOutput).CombinedOutput()
	if err != nil {
		t.Fatalf("generated object parser failed: %v\n%s", err, objectResult)
	}
	if strings.TrimSpace(string(objectResult)) != "8 true 1 syntax error: bad token" {
		t.Fatalf("object result = %q", objectResult)
	}
}

func TestErrorMessageAfterNonterminal(t *testing.T) {
	grammar := `%{
package main
import "fmt"
%}
%token NUM BAD X
%error item BAD : "after item"
%%
start: item NUM | X item BAD NUM;
item: NUM;
%%
type lexer struct { step int; message string }
func (l *lexer) Lex(*ValType) int {
 l.step++
 if l.step == 1 { return NUM }
 if l.step == 2 { return BAD }
 return 0
}
func (l *lexer) Error(message string) { l.message = message }
func main() {
 l := &lexer{}
 fmt.Println(ParserWithLexer(l) == nil, l.message)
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
	if strings.TrimSpace(string(result)) != "true syntax error: after item" {
		t.Fatalf("result = %q", result)
	}
}

func TestNamedSemanticReferencesGenerateGo(t *testing.T) {
	grammar := `%{
package main
import "fmt"
%}
%union { val int }
%token <val> NUM
%type <val> start
%%
start: NUM '+' NUM { $$ = $NUM + $NUM@2 };
%%
func GetToken(input string, v *ValType, pos *int) int {
 if *pos >= len(input) { return 0 }
 c := input[*pos]; *pos++
 if c == '+' { return int(c) }
 v.val = int(c-'0'); return NUM
}
func main() { fmt.Println(Parser("2+3").val) }
`
	output := filepath.Join(t.TempDir(), "parser.go")
	if err := TemplateGenFromString(grammar, output); err != nil {
		t.Fatal(err)
	}
	result, err := exec.Command("go", "run", output).CombinedOutput()
	if err != nil {
		t.Fatalf("generated parser failed: %v\n%s", err, result)
	}
	if strings.TrimSpace(string(result)) != "5" {
		t.Fatalf("result = %q, want 5", result)
	}
}

func TestObjectParserStatusAndLookahead(t *testing.T) {
	grammar := `%{
package main
import "fmt"
var parserContext *Context
var seen int
%}
%token NUM BAD
%%
start: NUM { seen = parserContext.Lookahead() };
%%
type lexer struct { token int; step int; errors int }
func (l *lexer) Lex(*ValType) int { l.step++; if l.step == 1 { return l.token }; return 0 }
func (l *lexer) Error(string) { l.errors++ }
func main() {
 parserContext = NewParser()
 good := &lexer{token:NUM}; success := parserContext.Parse(good)
 after := parserContext.Lookahead()
 bad := &lexer{token:BAD}; failure := parserContext.Parse(bad)
 fmt.Println(success, seen, after, failure, bad.errors)
}

`
	utils.ObjectMode = true
	utils.LexerOnly = true
	defer func() { utils.ObjectMode = false; utils.LexerOnly = false }()
	output := filepath.Join(t.TempDir(), "parser.go")
	if err := TemplateGenFromString(grammar, output); err != nil {
		t.Fatal(err)
	}
	result, err := exec.Command("go", "run", output).CombinedOutput()
	if err != nil {
		t.Fatalf("generated parser failed: %v\n%s", err, result)
	}
	if strings.TrimSpace(string(result)) != "0 0 -1 1 1" {
		t.Fatalf("result = %q", result)
	}
}

func TestPriorSemanticReferencesGenerateGo(t *testing.T) {
	grammar := `%{
package main
import "fmt"
%}
%union { val int }
%token <val> NUM
%type <val> start marker
%%
start: NUM NUM marker NUM { $$ = $3 };
marker: { $<val>$ = $<val>0 + $<val>-1 };
%%
func GetToken(input string, v *ValType, pos *int) int {
 if *pos >= len(input) { return 0 }
 v.val = int(input[*pos]-'0'); *pos++; return NUM
}
func main() { fmt.Println(Parser("248").val) }
`
	output := filepath.Join(t.TempDir(), "parser.go")
	if err := TemplateGenFromString(grammar, output); err != nil {
		t.Fatal(err)
	}
	result, err := exec.Command("go", "run", output).CombinedOutput()
	if err != nil {
		t.Fatalf("generated parser failed: %v\n%s", err, result)
	}
	if strings.TrimSpace(string(result)) != "6" {
		t.Fatalf("result = %q, want 6", result)
	}
	utils.ObjectMode = true
	defer func() { utils.ObjectMode = false }()
	objectGrammar := strings.ReplaceAll(grammar, `Parser("248")`, `MakeParserContext().Parser("248")`)
	objectOutput := filepath.Join(t.TempDir(), "parser.go")
	if err := TemplateGenFromString(objectGrammar, objectOutput); err != nil {
		t.Fatal(err)
	}
	objectResult, err := exec.Command("go", "run", objectOutput).CombinedOutput()
	if err != nil {
		t.Fatalf("generated object parser failed: %v\n%s", err, objectResult)
	}
	if strings.TrimSpace(string(objectResult)) != "6" {
		t.Fatalf("object result = %q, want 6", objectResult)
	}
	if err := TemplateGenFromString(strings.Replace(grammar, "$<val>0", "$0", 1), filepath.Join(t.TempDir(), "invalid.go")); err == nil {
		t.Fatal("accepted untyped $0 with %union")
	}
}
