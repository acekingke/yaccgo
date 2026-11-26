package builder

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPriorSemanticReferencesGenerateTypeScript(t *testing.T) {
	grammar := `%{
%}
%union { val: number; }
%token <val> NUM
%type <val> start marker
%%
start: NUM NUM marker NUM { $$ = $3 };
marker: { $<val>$ = $<val>0 + $<val>-1 };
%%
function GetToken(input: string, model: {ValType: ValType, pos: number}): number {
 if (model.pos >= input.length) return 0;
 const value = new ValType();
 value.val = Number(input[model.pos++]);
 model.ValType = value;
 return NUM;
}
console.log(Parser("248").val);
`
	outputDir := t.TempDir()
	output := filepath.Join(outputDir, "parser.ts")
	if err := TsGenFromString(grammar, output); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("tsc", "--target", "es2020", "--module", "commonjs", "--skipLibCheck", "--outDir", outputDir, output)
	if result, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated TypeScript did not compile: %v\n%s", err, result)
	}
	result, err := exec.Command("node", filepath.Join(outputDir, "parser.js")).CombinedOutput()
	if err != nil {
		t.Fatalf("generated parser failed: %v\n%s", err, result)
	}
	if strings.TrimSpace(string(result)) != "6" {
		t.Fatalf("result = %q, want 6", result)
	}
}
