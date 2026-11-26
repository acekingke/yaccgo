"""Compare yaccgo and goyacc acceptance and generated Go compilation.

Usage: python3 scripts/compare_goyacc.py GOYACC_BINARY YACCGO_BINARY [GO_BINARY]
"""

import pathlib
import subprocess
import sys
import tempfile

if len(sys.argv) not in (3, 4):
    raise SystemExit(__doc__)

goyacc = pathlib.Path(sys.argv[1]).resolve()
yaccgo = pathlib.Path(sys.argv[2]).resolve()
go = sys.argv[3] if len(sys.argv) == 4 else "go"
base = '%{\npackage main\n%}\n%union {\n val int\n}\n'
cases = {
 'default_start': ('%token <val> NUM\n%%\nstart: NUM;\n', True),
 'explicit_start': ('%start second\n%token <val> NUM\n%%\nfirst: NUM;\nsecond: NUM;\n', True),
 'token_number': ('%token <val> NUM 500\n%%\nstart: NUM;\n', True),
 'token_alias': ('%token <val> NUM "number"\n%%\nstart: "number";\n', True),
 'char_escape': ("%token '\\n'\n%%\nstart: '\\n';\n", True),
 'type_default_action': ('%token <val> NUM\n%type <val> start\n%%\nstart: NUM;\n', True),
 'typed_action': ('%token <val> NUM\n%type <val> start\n%%\nstart: NUM { $$ = $1 + 1 };\n', True),
 'typed_explicit_refs': ('%token NUM\n%%\nstart: NUM { $<val>$ = $<val>1 + 1 };\n', True),
 'midrule_action': ('%token <val> NUM\n%type <val> start\n%%\nstart: NUM { $<val>$ = $1 } NUM { $$ = $<val>2 + $3 };\n', True),
 'empty_rule': ('%token NUM\n%%\nstart: maybe NUM;\nmaybe: ;\n', True),
 'error_recovery': ('%token NUM NL\n%%\nstart: NUM NL | error NL;\n', True),
 'left_prec': ("%token NUM\n%left '+'\n%%\nstart: start '+' start | NUM;\n", True),
 'right_prec': ("%token NUM\n%right '^'\n%%\nstart: start '^' start | NUM;\n", True),
 'nonassoc_prec': ("%token NUM\n%nonassoc '<'\n%%\nstart: start '<' start | NUM;\n", True),
 'prec_override': ("%token NUM\n%left '+'\n%right UMINUS\n%%\nstart: start '+' start | '-' start %prec UMINUS | NUM;\n", True),
 'custom_error': ('%token NUM BAD\n%error NUM BAD : "bad after num"\n%%\nstart: NUM NUM;\n', True),
 'term_synonym': ('%term NUM\n%%\nstart: NUM;\n', True),
 'binary_synonym': ("%token NUM\n%binary '+'\n%%\nstart: start '+' start | NUM;\n", True),
 'struct_synonym': ('%struct {\n val int\n}\n%token <val> NUM\n%%\nstart: NUM;\n', False),
 'invalid_duplicate_id': ('%token A 500 B 500\n%%\nstart: A;\n', True),
 'invalid_undefined_symbol': ('%%\nstart: missing;\n', True),
}

runtime_grammar = r'''%{
package main
import (
 "fmt"
 "os"
)
%}
%union {
 val int
}
%token <val> NUM
%token BAD NL
%type <val> start line
%%
start: line { fmt.Println("value", $1) };
line: NUM NL { $$ = $1 } | error NL { $$ = 0 };
%%
type compatLex struct { input string; pos int; errors int }
func (l *compatLex) Lex(v *compatSymType) int {
 if l.pos >= len(l.input) { return 0 }
 c := l.input[l.pos]; l.pos++
 if c == '\n' { return NL }
 if c >= '0' && c <= '9' { v.val = int(c-'0'); return NUM }
 return BAD
}
func (l *compatLex) Error(string) { l.errors++ }
func main() {
 l := &compatLex{input: os.Args[1]}
 status := compatParse(l)
 fmt.Println("status", status, "errors", l.errors)
}
'''
with tempfile.TemporaryDirectory(prefix="compare_goyacc_") as temporary:
    root = pathlib.Path(temporary)
    differences = 0
    for name, (body, include_base) in cases.items():
        directory = root / name
        directory.mkdir()
        grammar = directory / "case.y"
        grammar.write_text((base if include_base else "%{\npackage main\n%}\n") + body + "%%\n")
        ref, ours = directory / "ref.go", directory / "ours.go"
        commands = [
            [str(goyacc), "-o", str(ref), "-v", str(directory / "ref.output"), str(grammar)],
            [str(yaccgo), "generate", "go", "--lexer", str(grammar), str(ours)],
        ]
        outcomes, details = [], []
        for command, generated in zip(commands, [ref, ours]):
            try:
                result = subprocess.run(command, capture_output=True, text=True, timeout=20)
                if result.returncode or not generated.exists():
                    outcomes.append("REJECT")
                    details.append((result.stderr + result.stdout).strip()[:180])
                    continue
                result = subprocess.run([go, "test", str(generated)], capture_output=True, text=True, timeout=20)
                outcomes.append("COMPILE" if result.returncode == 0 else "BAD_GO")
                details.append((result.stderr + result.stdout).strip()[:180])
            except subprocess.TimeoutExpired:
                outcomes.append("TIMEOUT")
                details.append("command timed out after 20 seconds")
        if outcomes[0] != outcomes[1]:
            differences += 1
        detail = " | ".join(details) if outcomes[0] != outcomes[1] else ""
        print(f"{name:25} {outcomes[0]:8} {outcomes[1]:8} {detail}", flush=True)
    print(f"{len(cases)} cases, {differences} different outcomes")

    grammar = root / "runtime.y"
    grammar.write_text(runtime_grammar)
    ref, ours = root / "runtime_ref.go", root / "runtime_ours.go"
    generators = [
        [str(goyacc), "-p", "compat", "-o", str(ref), "-v", str(root / "runtime.output"), str(grammar)],
        [str(yaccgo), "generate", "go", "--lexer", "-p", "compat", str(grammar), str(ours)],
    ]
    for command in generators:
        result = subprocess.run(command, capture_output=True, text=True, timeout=20)
        if result.returncode:
            raise SystemExit((result.stderr + result.stdout).strip())
    runtime_differences = 0
    for value in ("3\n", "x\n", "x", "3x\n", ""):
        results = []
        for generated in (ref, ours):
            result = subprocess.run([go, "run", str(generated), value], capture_output=True, text=True, timeout=20)
            results.append((result.returncode, result.stdout, result.stderr))
        match = results[0] == results[1]
        runtime_differences += not match
        print(f"runtime {value!r:8} {'MATCH' if match else 'MISMATCH'}")
        if not match:
            print(f"  goyacc: {results[0]!r}\n  yaccgo: {results[1]!r}")
    if runtime_differences:
        raise SystemExit(f"{runtime_differences} runtime differences")
