# goyacc compatibility coverage (2026-11-26)

Reference: `golang.org/x/tools/cmd/goyacc` v0.52.0. Run the repeatable generation and compilation matrix with:

```sh
python3 scripts/compare_goyacc.py /path/to/goyacc /path/to/yaccgo /path/to/go
```

The script tests 21 small grammars in temporary directories. After the fixes in this round, 18 compile with both generators; one invalid grammar is rejected by both; two have different outcomes. It tests grammar acceptance and generated Go compilation. A separate grammar runs five token streams through both parsers; semantic output, parse status, and error count match for valid input, recovered errors, and unrecoverable errors. Exact diagnostics and broad runtime equivalence remain untested.

| Case | goyacc | yaccgo | Priority |
| --- | --- | --- | --- |
| Duplicate numeric token IDs | Compiles | Rejects | Low; decide whether to match permissive reference behavior |
| Quoted multi-character token alias | Rejects | Compiles | Low; existing yaccgo extension |

The complete upstream `testdata/expr/expr.y` now compiles unchanged with yaccgo using `--lexer -p expr`. It also produces the same value, 7, as goyacc for `1+2*3`. The generated `exprSymType`, `exprLexer`, and `exprParse` compatibility names are available in normal and object modes. `%term`, `%binary`, and `%struct` now follow the same parser paths as `%token`, `%nonassoc`, and `%union` respectively.

Remaining API work: goyacc's default generated parser exposes `NewParser` and a parser object; yaccgo currently requires `-o` for that interface. The parser implementations and their debugging/error variable names still differ. The 21-case matrix does not prove full runtime equivalence.

`go test -cover ./...` passes. Statement coverage is Builder 90.6%, Parser 82.2%, LALR 68.8%, Grammar 73.8%, Graph 33.3%, Rules 0.0%, Symbol 6.7%, Utils 89.8%; Items, LR, and the CLI have no tests. These percentages measure repository code execution, not goyacc feature coverage.

Next coverage work: expand the runtime corpus to precedence, midrule actions, custom errors, and parser reuse. Inspect each proposed change's downstream effects and pass a narrow regression test before widening it.
