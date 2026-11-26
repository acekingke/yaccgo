package builder

var goCodeTemplateStr string = `
/*Generator Code , do not modify*/
// Code header part 
{{.CodeHeader}}

{{if .HttpParser}}
import(
	"io/ioutil"
	"net/http"
	"time"
	"encoding/json"
)
{{end}}
// const part
{{.ConstPart}}
{{.ErrorMessages}}
var YaccGoErrorVerbose bool
func parserErrorMessage(state, token, pos int) string {
	if message, ok := parserErrorMessages[[2]int{state, token}]; ok { return "syntax error: " + message }
	message := "syntax error: unexpected " + TraceTranslate(token)
	if pos >= 0 { message = __yaccgo_fmt.Sprintf("Grammar error near pos %d: %s", pos, TraceTranslate(token)) }
	if !YaccGoErrorVerbose { return message }
	expected := make([]string, 0, 4)
	for candidate := 2; candidate <= {{.NTerminals}}; candidate++ {
		if candidate == token || candidate == {{.ErrorSymbolIndex}} { continue }
		action := (&StateSym{Yystate: state}).Action(candidate)
		if action == ERROR_ACTION || action == ACCEPT_ACTION { continue }
		if len(expected) == cap(expected) { return message }
		expected = append(expected, TraceTranslate(candidate))
	}
	for i, name := range expected {
		if i == 0 { message += ", expecting " } else { message += " or " }
		message += name
	}
	return message
}
{{ if .NeedPacked }}
// Terminal Size
const NTERMINALS = {{.NTerminals}}
{{end}}

var IsTrace bool = false
var StateSymStack = []StateSym{}
var StackPointer = 0
type Context struct {
	StackSym []StateSym
	Stackpos int
}

var globalContext = []Context{}

type ValType struct {
	// Union part
	{{.UnionPart}}
}
type YaccGoLexer interface {
	Lex(*ValType) int
	Error(string)
}
{{if .LexerOnly}}
type SymType = ValType
type Lexer = YaccGoLexer
{{end}}
type StateSym struct {
	Yystate int // state
	
 	//sym val
	YySymIndex int
	//other
	ValType
}

{{ if .NeedPacked }}
 // It is NeedPacked  
 {{.PackAnalyTable}}
 func (s *StateSym) Action(a int) int {
	if StatePackOffset[s.Yystate]+a  < 0 {
		 return ERROR_ACTION
	}
	if StatePackOffset[s.Yystate]+a >= len(StackPackCheck) || 
		StackPackCheck[StatePackOffset[s.Yystate]+a] != s.Yystate {
		 if a > NTERMINALS {
			 return StackPackGotoDef[a - NTERMINALS - 1]
		 }else {
			 return StackPackActDef[s.Yystate]
		 }
	}else{
		return StatePackAction[StatePackOffset[s.Yystate]+a]
	}
}
 {{else}} 
 // It is not packed
 var StateActionArray = [][]int{
	{{.AnalyTable}}
}
func (s *StateSym) Action(a int) int {
	return StateActionArray[s.Yystate][a]
}

 {{ end }}

 func TraceShift(s *StateSym) {
	if IsTrace {
	__yaccgo_fmt.Printf("Shift %s, push state %d\n", TraceTranslate(s.YySymIndex), s.Yystate)
	}
}

// Reduce function
func ReduceFunc(reduceIndex int) *StateSym {
	dollarDolar := &StateSym{}
	topIndex := StackPointer - 1
	switch reduceIndex {
		{{.ReduceFunc}}
	}
	return dollarDolar
}

// Push StateSym
func PushStateSym(state *StateSym) {
	TraceShift(state)
	if StackPointer >= len(StateSymStack) {
		StateSymStack = append(StateSymStack, *state)
	} else {
		StateSymStack[StackPointer] = *state
	}
	StackPointer++
}

// Pop num StateSym
func PopStateSym(num int) {
	StackPointer -= num
}


func init() {
	ParserInit()
}
func PushContex() {
	globalContext = append(globalContext, Context{
		StackSym: StateSymStack,
		Stackpos: StackPointer,
	})
}
func PopContex() {
	StackPointer = globalContext[len(globalContext)-1].Stackpos
	StateSymStack = globalContext[len(globalContext)-1].StackSym
	globalContext = globalContext[:len(globalContext)-1]
}
func ParserInit() {
	StateSymStack = []StateSym{
		{
			Yystate:    0,
			YySymIndex: 1, //$
		},
	}
	StackPointer = 1
}

{{if not .LexerOnly}}
func Parser(input string) *ValType {
	currentPos := 0
	result := parseWithSource(input, &currentPos, func(v *ValType) int { return GetToken(input, v, &currentPos) }, func(string) {})
	if result == nil { panic(__yaccgo_fmt.Sprintf("Grammar error near pos %d", currentPos)) }
	return result
}
{{end}}
func ParserWithLexer(lexer YaccGoLexer) *ValType {
	currentPos := -1
	return parseWithSource("", &currentPos, lexer.Lex, lexer.Error)
}
{{if .LexerOnly}}
func Parse(lexer Lexer) int {
	if ParserWithLexer(lexer) == nil { return 1 }
	return 0
}
{{end}}
func parseWithSource(input string, currentPos *int, nextToken func(*ValType) int, reportError func(string)) *ValType {
	ParserInit()
	var val ValType 
	lookAhead := translate(nextToken(&val))
		recoveryShifts := 0
	for {

		if StackPointer == 0 {
			break
		}
		if StackPointer > len(StateSymStack) {
			break
		}
		s := &StateSymStack[StackPointer-1]
		a := s.Action(lookAhead)
		{{ if .HttpParser }}
		TracePingFun(input[*currentPos:])
		{{ end }}
		if a == ERROR_ACTION {
				if recoveryShifts == 0 {
					reportError(parserErrorMessage(s.Yystate, lookAhead, *currentPos))
					for StackPointer > 0 && (StateSymStack[StackPointer-1].Action({{.ErrorSymbolIndex}}) == ERROR_ACTION || StateSymStack[StackPointer-1].Action({{.ErrorSymbolIndex}}) <= 0) {
						PopStateSym(1)
					}
					if StackPointer == 0 {
						return nil
					}
					PushStateSym(&StateSym{Yystate: StateSymStack[StackPointer-1].Action({{.ErrorSymbolIndex}}), YySymIndex: {{.ErrorSymbolIndex}}})
					recoveryShifts = 3
				} else {
					if lookAhead == 1 { return nil }
					lookAhead = translate(nextToken(&val))
				}
				continue
		} else if a == ACCEPT_ACTION {
			return &s.ValType
		} else {
			if a > 0 {
				// shift
				PushStateSym(&StateSym{
					Yystate:    a,
					YySymIndex: lookAhead,
					ValType:      val,
				})
				lookAhead = translate(nextToken(&val))
				if recoveryShifts > 0 { recoveryShifts-- }
			} else {
				reduceIndex := -a
				SymTy := ReduceFunc(reduceIndex)
				s := &StateSymStack[StackPointer-1]
				gotoState := s.Action(SymTy.YySymIndex)
				SymTy.Yystate = gotoState
				TraceReduce(reduceIndex, gotoState, TraceTranslate(lookAhead))
				PushStateSym(SymTy)
			}
		}
	}
	return nil
}
{{if not .LexerOnly}}
func fetchLookAhead(input string, val *ValType, pos *int) int {
	token := GetToken(input, val, pos)
	return translate(token)
}
{{end}}
func translate(c int) int {
	if c == 0 { return 1 } // yacc EOF
	var conv int = 0
	switch c {
		{{.Translate}}
	}
	return conv
}

// Trace function for translate
func TraceTranslate(c int) string {
	var conv string = ""
	switch c {
{{.TranslateTrace}}
	}
	return conv
}
// Trace function for reduce
func TraceReduce(reduceIndex, s int, look string) {
	if IsTrace {
		switch reduceIndex {
{{.ReduceTrace}}
		}
	}
}
{{if .HttpParser}}
// Trace function for Ping
func TracePingFun(rest string) {
	var result map[string]interface{} = make(map[string]interface{})
	var stateStack []string
	var symStack []string
	var valueStack []string
	for i := 0; i < StackPointer; i++ {
		v := StateSymStack[i]
		stateStack = append(stateStack, __yaccgo_fmt.Sprintf("%d", v.Yystate))
		symStack = append(symStack, TraceTranslate(v.YySymIndex))
		valueStack = append(valueStack, __yaccgo_fmt.Sprintf("%v", v.ValType.val))
	}
	result["states"] = stateStack
	result["symbols"] = symStack
	result["values"] = valueStack
	result["rest"] = rest

	js, _ := json.Marshal(result)
	ochan <- string(js)
	<-schan
}

type PingType struct {
	Input string` + "`" + `json:"input"` + "`" + `
}

var schan chan string = make(chan string)
var ochan chan string = make(chan string)
var finished bool = true

// Ping Function
func handlerPing(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", r.Header.Get("Origin"))
	w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
	if finished {
		go ParserFun()
	}
	reqBody, err := ioutil.ReadAll(r.Body)
	if err != nil {
		__yaccgo_fmt.Fprintf(w, "Kindly enter data with the event title and description only in order to update")
	}
	var ping PingType

	json.Unmarshal(reqBody, &ping)
	__yaccgo_fmt.Println(ping.Input)
	schan <- ping.Input
	w.Write([]byte(<-ochan))
	__yaccgo_fmt.Println(time.Now(), r.Method, r.RequestURI, r.UserAgent())
}

func ParserFun() {
	finished = false
	ParserInit()
	input := <-schan
	_ = Parser(input)
	finished = true
}

func main() {
	http.HandleFunc("/ping", handlerPing)

	__yaccgo_fmt.Println("ping listening on 0.0.0.0, port 8080")
	err := http.ListenAndServe(":8080", nil)

	if err != nil {
		__yaccgo_fmt.Println("Error starting ping server: ", err)
	}
}

{{end}}
// Code Last part
{{.CodeLast}}
`
