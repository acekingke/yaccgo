package parser

import (
	"strings"
	"testing"

	"github.com/acekingke/yaccgo/Symbol"
)

func TestDefaultStartUsesFirstRule(t *testing.T) {
	w, err := ParseAndBuild("%token NUM\n%%\nexpr: NUM;\nother: NUM;\n")
	if err != nil {
		t.Fatal(err)
	}
	v := w.VistorNode.(*RootVistor)
	if v.startSym.Name != "expr" {
		t.Fatalf("start symbol = %q, want expr", v.startSym.Name)
	}
}

func TestExpectedShiftReduceConflicts(t *testing.T) {
	grammar := "%%\nexpr: expr '+' expr | 'n';\n"
	w, err := ParseAndBuild("%expect 1\n" + grammar)
	if err != nil {
		t.Fatal(err)
	}
	report := w.VistorNode.(*RootVistor).ConflictReport()
	if !strings.Contains(report, "state ") || !strings.Contains(report, "shift/reduce") {
		t.Fatalf("missing conflict detail: %s", report)
	}
	_, err = ParseAndBuild("%expect 0\n" + grammar)
	if err == nil || !strings.Contains(err.Error(), "%expect 0, but found 1") {
		t.Fatalf("expected mismatch error, got %v", err)
	}
	_, err = ParseAndBuild("%expect -1\n" + grammar)
	if err == nil {
		t.Fatal("negative expect declaration accepted")
	}
}

func TestReduceReduceConflictReport(t *testing.T) {
	w, err := ParseAndBuild("%expect 0\n%%\ns: a | b;\na: 'x';\nb: 'x';\n")
	if err != nil {
		t.Fatal(err)
	}
	report := w.VistorNode.(*RootVistor).ConflictReport()
	if !strings.Contains(report, "reduce/reduce") || !strings.Contains(report, "token $") {
		t.Fatalf("missing reduce/reduce detail: %s", report)
	}
}

func TestRightAssociativity(t *testing.T) {
	w, err := ParseAndBuild("%token NUM\n%right '^'\n%%\nexpr: expr '^' expr | NUM;\n")
	if err != nil {
		t.Fatal(err)
	}
	v := w.VistorNode.(*RootVistor)
	for _, sym := range v.G.Symbols {
		if sym.Name == "noname^" || sym.Value == int('^') {
			if sym.PrecType != symbol.RIGHT {
				t.Fatalf("precedence type = %v, want RIGHT", sym.PrecType)
			}
			return
		}
	}
	t.Fatal("^ token not found")
}

func TestPrecedenceWithoutAssociativityKeepsConflict(t *testing.T) {
	grammar := "%%\nexpr: expr '^' expr | 'n';\n"
	w, err := ParseAndBuild("%expect 1\n%precedence '^'\n" + grammar)
	if err != nil {
		t.Fatal(err)
	}
	if got := w.VistorNode.(*RootVistor).ShiftReduceConflicts(); got != 1 {
		t.Fatalf("unresolved conflicts = %d, want 1", got)
	}
	w, err = ParseAndBuild("%expect 0\n%nonassoc '^'\n" + grammar)
	if err != nil {
		t.Fatal(err)
	}
	if got := w.VistorNode.(*RootVistor).ShiftReduceConflicts(); got != 0 {
		t.Fatalf("unresolved conflicts = %d, want 0", got)
	}
}

func TestActionBracesInsideStringsAndComments(t *testing.T) {
	grammar := "%%\nstart: 'a' { text := \"}\"; // {\n/* } */ _ = text };\n"
	root, err := Parse(grammar)
	if err != nil {
		t.Fatal(err)
	}
	rules := root.Rules.(*RuleDefNode).RuleDefList
	if len(rules) != 1 || len(rules[0].RightPart) != 2 || rules[0].RightPart[1].ElemType != RightActionType {
		t.Fatalf("action parsed incorrectly: %+v", rules)
	}
}

func TestInvalidGrammarReturnsError(t *testing.T) {
	for _, tc := range []struct{ name, grammar string }{
		{"unterminated comment", "/* missing"},
		{"unknown directive", "%unknown thing\n%%\nstart: 'a';"},
		{"no rules", "%%"},
		{"missing start rule", "%start missing\n%%\nstart: 'a';"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParseAndBuild(tc.grammar); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestDuplicateAndReservedTokenNumbers(t *testing.T) {
	for _, grammar := range []string{
		"%token A 300 B 300\n%%\nstart: A;",
		"%token A 0\n%%\nstart: A;",
		"%token A 97 'a'\n%%\nstart: A;",
	} {
		if _, err := ParseAndBuild(grammar); err == nil {
			t.Fatalf("accepted invalid token numbers: %s", grammar)
		}
	}
	if _, err := ParseAndBuild("%token A\n%token A 300\n%%\nstart: A;"); err != nil {
		t.Fatalf("repeated declaration of one token should be allowed: %v", err)
	}
}

func TestEscapedCharacterTokens(t *testing.T) {
	w, err := ParseAndBuild("%token '\\n' '\\t' '\\\\' '\\''\n%%\nstart: '\\n';")
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []int{int('\n'), int('\t'), int('\\'), int('\'')} {
		found := false
		for _, sym := range w.VistorNode.(*RootVistor).G.Symbols {
			if sym.Value == value {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing character token %d", value)
		}
	}
}

func TestErrorMessageTokenSequence(t *testing.T) {
	w, err := ParseAndBuild("%token NUM BAD\n%error NUM BAD : \"after number\"\n%%\nstart: NUM NUM;")
	if err != nil {
		t.Fatal(err)
	}
	messages := w.VistorNode.(*RootVistor).ResolvedErrors
	if len(messages) != 1 || messages[0].State == 0 || messages[0].Message != "after number" {
		t.Fatalf("resolved error messages = %+v", messages)
	}
	if _, err := ParseAndBuild("%token NUM BAD\n%error NUM NUM : \"not an error\"\n%%\nstart: NUM NUM;"); err == nil {
		t.Fatal("accepted an error message for a valid token sequence")
	}
}

func TestErrorMessageNonterminalContext(t *testing.T) {
	w, err := ParseAndBuild("%token NUM BAD\n%error item BAD : \"after item\"\n%%\nstart: item NUM;\nitem: NUM;")
	if err != nil {
		t.Fatal(err)
	}
	messages := w.VistorNode.(*RootVistor).ResolvedErrors
	if len(messages) != 1 || messages[0].State == 0 || messages[0].Message != "after item" {
		t.Fatalf("resolved error messages = %+v", messages)
	}
}

func TestTermDirectiveAlias(t *testing.T) {
	if _, err := ParseAndBuild("%term NUM\n%%\nstart: NUM;\n"); err != nil {
		t.Fatal(err)
	}
}

func TestBinaryDirectiveAlias(t *testing.T) {
	grammar := "%token NUM\n%binary '<'\n%%\nstart: start '<' start | NUM;\n"
	w, err := ParseAndBuild(grammar)
	if err != nil {
		t.Fatal(err)
	}
	if got := w.VistorNode.(*RootVistor).ShiftReduceConflicts(); got != 0 {
		t.Fatalf("unresolved conflicts = %d, want 0", got)
	}
}

func TestStructDirectiveAlias(t *testing.T) {
	w, err := ParseAndBuild("%struct {\n val int\n}\n%token <val> NUM\n%%\nstart: NUM;\n")
	if err != nil {
		t.Fatal(err)
	}
	if got := w.VistorNode.(*RootVistor).GetUion(); !strings.Contains(got, "val int") {
		t.Fatalf("union fields = %q", got)
	}
}
