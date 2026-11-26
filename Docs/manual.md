# Command
If you run yaccgo , it will show as follow:
```
Understandable yacc generator , it can generate go/js/rust code

Usage:
  yaccgo [command]

Available Commands:
  completion  generate the autocompletion script for the specified shell
  debug       open debug mode
  generate    generate filetype input.y output.go
  help        Help about any command

Flags:
  -h, --help   help for yaccgo

Use "yaccgo [command] --help" for more information about a command.
```
It has sub command like `generate, debug, help`
## sub command
### generate
The command use as follow:
```
yaccgo generate {filetype} {inputfile} {outputfile} 
```
filetype it has `go` `typescript`, and `rust` will support in feature.

**example:**
```
yaccgo generate go examples/expr.y examples/e.go
```
it will generate golang file in `examples/e.go` , and the input file is `examples/expr.y`, file type is `go`

**example**
```
yaccgo generate typescript examples/exprts.y examples/e.ts
```
It will create a typescript file in `examples/e.ts`, input file is `examples/exprts.y`

For Go grammars with an external lexer, use `yaccgo generate go --lexer input.y output.go`. The generated parser exposes `ParserWithLexer(lexer) *ValType`. The lexer implements `Lex(*ValType) int` and `Error(string)`; `Lex` returns `0` at EOF. Add `-o` to use `NewParser().Parse(lexer)`, which returns `0` on success and `1` on failure. The object parser also exposes `Lookahead()`; it returns `-1` outside a parse. Add `-p calc` to prefix generated Go identifiers (for example, `calcValType` and `calcNewParser`).
In `--lexer` mode, the generator also exposes goyacc style names: `SymType` aliases `ValType`, `Lexer` aliases the lexer interface, and `Parse(lexer)` returns `0` on success or `1` on failure. With `-p calc`, these become `calcSymType`, `calcLexer`, and `calcParse`.
Set the generated `YaccGoErrorVerbose` variable to `true` to include up to four expected tokens in syntax error messages. With `-p calc`, the variable is named `calcYaccGoErrorVerbose`.

Use `-v states.txt` (or `--report states.txt`) with `generate` to write a state report containing LR items, parser actions, and conflicts.

### Debug
command format as follow:
```
yaccgo debug {inputfile}
```
it will generate yacc debug information.

# grammar file specification
grammar file is '.y' as postfix files, use as input file for yaccgo.
 `examples/expr.y` and  `examples/exprts.y` above is grammar files
## Sections
grammar file consists of the following sections:

- Declarations
- Rules
- Programs

and sections are seperated by `%%` each other, so a complete grammar file is like this:
```
Declarations
%%
Rules
%%
Programs
```

### Declarations
they are consist of like that:
```
%{
Import codes
const variables define
global variables define
other header codes
%}
start define
sematics value type define
terminal symbol define
precedence define
```
all parts will persent as follow:

* header codes

 header codes are wrap by `%{ %}`,Usually they contain import codes, const defines , global variables define and so on.

  **example**
  ```
  %{
	
	package main
	
	import (

		"fmt"

	)
	
	%}
  ```
* start define 

 start define specify nonterminal symbol start in grammar. 
  ```
  %start nonterminal
  ```

 **example**
```
%start E
```
indicate E is the start symbol in grammar.

* sematics value type define

Every terminal symbol or nonterminal symbol has a sematics value type,  use `%union ` to define the value type,  
use `%token` to specify a value type to terminal symbol, 
or use `%type` to specify a value type to nonterminal symbol.

`%token`'s form is:

```

%token <tag> name

```
`%type`'s form is:

```
%type <tag> name
```
`%union` form is:

```
%union {
		XXX
	}
```
**examples**

```
%union {
    //it is go code form
		val int
	}
	
%type	<val>	E
%token	<val>	NUM
```

* terminal symbol define

`%term` is an alias for `%token`. `%struct` is an alias for `%union`, and `%binary` is an alias for `%nonassoc`.

define symbol is terminal symbol, the forms are:

```

%token name
%token name interger-value
%token name "alias"
```

if `%token` is not following with interger-value, the system specify identification number automatically, or following with interger-value, specify identification number by user.
The lexer may return `0` at end of input (`-1` remains supported for older YaccGo grammars). A quoted token alias can be used in a grammar rule, such as `expr: "number";` after `%token NUM "number"`.

Go semantic actions accept `$name` and `$name@N` to refer to the first or Nth occurrence of a named symbol on the right-hand side. They also accept `$<tag>name` and `$<tag>name@N`.
Go and TypeScript actions also accept `$0` and negative references for values already on the parser stack before the current rule. With `%union`, these references require an explicit type, for example `$<val>0` or `$<val>-1`.

Go grammars may specify a custom error message for a symbol sequence with `%error`, for example `%error item BAD : "invalid token after item"`. Earlier symbols may be terminals or nonterminals; the final symbol must be a terminal that causes an error. In `--lexer` mode the generated parser passes the message to the lexer's `Error` method.

* precedence define

  Precedence is a method to resolve shift/reduce conflict. for example, if the rule is

  ```
  ...
  %%
  expr	   : expr '=' expr    
         	| expr '+' expr 
         	| expr '-' expr 
         	| expr '*' expr 
           | expr '/' expr 
         	| NAME 
         	
  ```

  When `expr + expr  ` ,and next symbol is '\*', Parser do not know should shift symbol  '*' , or reduce `expr + expr  ` to expr . this grammar is ambiguous, but you do not need to rewrite the grammar, just use precedence can resolve the confict.precedence has keywords:` %left`, `%right`,  `%nonassoc` or `%precedence` , followed by  tokens. 
  
  Thus:
  
  ```
  %left '+' '-' 
  %left '*' '/'
  ```
  
  In the example above, `+` and `-` are left associative and have lower precedence than `*` and `/`. Use `%nonassoc` to reject repeated operators at the same precedence. `%precedence` assigns precedence without associativity; an equal-precedence shift/reduce conflict remains unresolved and is reported.

* expected conflicts

  Use `%expect N` in the declarations to require exactly `N` unresolved shift/reduce conflicts. The generator returns an error if the count differs. Without `%expect`, it prints a report containing each unresolved conflict's state, lookahead token, competing actions, and selected action. Reduce/reduce conflicts are always reported and use the earlier rule.

  ```
  %expect 1
  ```

### Rules

rules form is :

```
A : Body {Actions}
```

`A` represents a nonterminal symbol, `Body `represents a list of zero or more symbol,(containing terminal symbols or nonterminal symbols) .

 rules (or production rules ) has three parts. 

* Left part : At the beginning of the rule, such as `A` above, followed by`:`
* Body or Right part: after `:` , a list of symbols.
* Actions: after the Body，one or more statements enclosed in { and }.  `$` specify  pseudo-variable for action operate the symbol sematics value. `$$` represents the left part sematics value, `$n`( n is number starting from 1) specify the nth symbol's  sematic value .

**for examples**

```
expr		   : expr '+' expr 
        	{ 
           		$$ = node( '+', $1, $3 ); 
         }
```



### Programs
Other subroutines.
