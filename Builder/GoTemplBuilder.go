/*
Copyright (c) 2021 Ke Yuchang(aceking.ke@gmail.com). All rights reserved.
Use of this source code is governed by MIT license that can be found in the LICENSE file.
*/
package builder

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"text/template"

	parser "github.com/acekingke/yaccgo/Parser"
	rules "github.com/acekingke/yaccgo/Rules"
	utils "github.com/acekingke/yaccgo/Utils"
)

// TODO: add the class model, not use global variables.
type TemplateBuilder struct {
	vnode            *parser.RootVistor
	NeedPacked       bool
	HttpParser       bool
	LexerOnly        bool
	NTerminals       int
	ErrorSymbolIndex int
	ErrorMessages    string
	HeaderPart       string
	CodeHeader       string
	ConstPart        string
	UnionPart        string
	AnalyTable       string
	PackAnalyTable   string
	CodeLast         string
	StateFunc        string
	ReduceFunc       string
	Translate        string
	TranslateTrace   string
	ReduceTrace      string
}

func TemplateGenFromString(input string, file string) error {
	if utils.LexerOnly && utils.HttpDebug {
		return fmt.Errorf("--lexer and --httpdebug cannot be combined")
	}
	if utils.GeneratedPrefix != "" && !validPrefix.MatchString(utils.GeneratedPrefix) {
		return fmt.Errorf("invalid Go identifier prefix %q", utils.GeneratedPrefix)
	}
	w, err := parser.ParseAndBuild(input)
	if err != nil {
		return fmt.Errorf("parse error: %s", err)
	}
	b := NewTemplateBuilder(w)
	b.buildConstPart()
	b.buildUionAndCode()
	b.buildAnalyTable()
	b.buildStateFunc()
	if err := b.buildReduceFunc(); err != nil {
		return err
	}
	b.buildTranslate()
	// Create file and write to it
	f, err := os.Create(file)
	if err != nil {
		return fmt.Errorf("create file error: %s", err)
	}

	b.WriteFile(f)
	if utils.GeneratedPrefix != "" {
		source, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		prefixed, err := prefixGeneratedGo(source, utils.GeneratedPrefix)
		if err != nil {
			return err
		}
		if err := os.WriteFile(file, prefixed, 0644); err != nil {
			return err
		}
	}
	return nil
}

func NewTemplateBuilder(w *parser.Walker) *TemplateBuilder {
	return &TemplateBuilder{
		HeaderPart: `/*Generator Code , do not modify*/\n`,
		vnode:      w.VistorNode.(*parser.RootVistor),
	}
}

func (b *TemplateBuilder) buildConstPart() {
	b.NeedPacked = b.vnode.NeedPacked && utils.PackFlags
	b.HttpParser = utils.HttpDebug
	b.LexerOnly = utils.LexerOnly
	b.NTerminals = len(b.vnode.G.VtSet)
	b.ErrorSymbolIndex = int(b.vnode.G.FindSymbolByName("error").ID)
	b.CodeHeader = addGeneratedFmtImport(b.vnode.GetCode())
	b.CodeLast = b.vnode.GetCodeCopy()
	for _, identifier := range b.vnode.GetIdsymtabl() {
		if identifier.IDTyp == parser.TERMID && identifier.Name != "error" &&
			!parser.TestPrefix(identifier.Name) {
			b.ConstPart += fmt.Sprintf("const %s = %d\n", identifier.Name, identifier.Value)
		}
	}
	b.ConstPart += fmt.Sprintf("const ERROR_ACTION = %d\nconst ACCEPT_ACTION = %d\n", b.vnode.GenErrorCode(), b.vnode.GenAcceptCode())
	b.ErrorMessages = "var parserErrorMessages = map[[2]int]string{\n"
	for _, message := range b.vnode.ResolvedErrors {
		b.ErrorMessages += fmt.Sprintf("[2]int{%d, %d}: %q,\n", message.State, message.Token, message.Message)
	}
	b.ErrorMessages += "}\n"
}

var packageDeclaration = regexp.MustCompile(`(?m)^[ \t]*package[ \t]+[A-Za-z_][A-Za-z_0-9]*[ \t]*$`)

func addGeneratedFmtImport(header string) string {
	location := packageDeclaration.FindStringIndex(header)
	if location == nil {
		return "package main\nimport __yaccgo_fmt \"fmt\"\n" + header
	}
	return header[:location[1]] + "\nimport __yaccgo_fmt \"fmt\"" + header[location[1]:]
}

func (b *TemplateBuilder) buildUionAndCode() {
	b.UnionPart = b.vnode.GetUion()
}

func (b *TemplateBuilder) buildAnalyTable() {
	if !b.NeedPacked {
		s := "/*     "
		for _, sy := range b.vnode.G.Symbols {
			s += fmt.Sprintf("%s\t", sy.Name)
		}
		s += "*/\n"
		for index, row := range b.vnode.GTable {
			s += fmt.Sprintf("/* %d */ {", index)
			for _, val := range row {
				s += fmt.Sprintf("%d,\t", val)
			}
			s += "},\n"
		}
		b.AnalyTable = s
	} else {
		AnalyTable := `
var StatePackAction = []int {
	%s 
}
var StatePackOffset = []int {
	%s
}
var StackPackCheck = []int {
	%s
}
var StackPackActDef = []int {
	%s
}
var StackPackGotoDef = []int {
	%s
}
`
		saction := ""
		soffset := ""
		scheck := ""
		sactdef := ""
		sgotodef := ""
		for _, val := range b.vnode.ActionTable {
			saction += fmt.Sprintf("%d,\t", val)
		}
		for _, val := range b.vnode.OffsetTable {
			soffset += fmt.Sprintf("%d,\t", val)
		}
		for _, val := range b.vnode.CheckTable {
			scheck += fmt.Sprintf("%d,\t", val)
		}
		for _, val := range b.vnode.ActionDef {
			sactdef += fmt.Sprintf("%d,\t", val)
		}
		for _, val := range b.vnode.GoToDef {
			sgotodef += fmt.Sprintf("%d,\t", val)
		}
		b.PackAnalyTable = fmt.Sprintf(AnalyTable, saction, soffset, scheck, sactdef, sgotodef)
	}
}

func (b *TemplateBuilder) buildStateFunc() {
}

func (b *TemplateBuilder) buildReduceFunc() error {
	chooseStack := "StateSymStack"
	chooseStackPos := "StackPointer"
	pre := ""
	if utils.ObjectMode {
		chooseStack = "c.StackSym"
		chooseStackPos = "c.Stackpos"
		pre = "c."
	}
	caseCode := ""
	for i := 1; i < len(b.vnode.G.ProductoinRules); i++ {
		productionRule := b.vnode.G.ProductoinRules[i]
		caseCode += fmt.Sprintf("case %d: \n", i)
		rightPartlen := len(productionRule.RighPart)
		refLen := len(b.vnode.GetActionTags(i - 1))
		caseCode += fmt.Sprintf("\tdollarDolar.YySymIndex = %d\n", productionRule.LeftPart.ID)
		caseCode += fmt.Sprintf("\tDollar := "+chooseStack+"[topIndex+1-%d : "+chooseStackPos+"]\n\t_ = Dollar\n", refLen)
		//fetch the action code here
		code, err := actionCodeReplace(b.vnode, i, productionRule)
		if err != nil {
			return err
		}
		if b.vnode.GetRules(i-1).ActionCode == "" && rightPartlen > 0 {
			caseCode += "\tdollarDolar.ValType = Dollar[0].ValType\n"
		} else {
			caseCode += code
		}
		caseCode += fmt.Sprintf("\t"+pre+"PopStateSym(%d)\n", rightPartlen)
	}
	b.ReduceFunc = caseCode
	return nil
}

func (b *TemplateBuilder) buildTranslate() {
	caseCodes := ""
	for _, sy := range b.vnode.G.Symbols {
		if !sy.IsNonTerminator {
			caseCodes += fmt.Sprintf("\tcase %d:\n \tconv = %d\n", sy.Value, sy.ID)
		}
	}
	b.Translate = caseCodes
	caseCodes = ""
	for _, sy := range b.vnode.G.Symbols {
		caseCodes += fmt.Sprintf("\tcase %d:\n \tconv = %s\n", sy.ID, strconv.Quote(parser.RemoveTempName(sy.Name)))
	}
	b.TranslateTrace = caseCodes
	caseCode := ""
	for i := 1; i < len(b.vnode.G.ProductoinRules); i++ {
		caseCode += fmt.Sprintf("\t\tcase %d: \n", i)
		oneRule := b.vnode.GetRules(i - 1)
		leftPartString := "use Reduce:" + parser.RemoveTempName(oneRule.LeftPart.Name)
		var rightPartString string = ""
		for _, rightPart := range oneRule.RighPart {
			rightPartString += parser.RemoveTempName(rightPart.Name) + " "
		}
		strTrace := fmt.Sprintf("%s -> %s",
			leftPartString, rightPartString)
		traceFormat := fmt.Sprintf("look ahead %%s, %s, go to state %%d\n", strTrace)
		caseCode += fmt.Sprintf("\n\t\t__yaccgo_fmt.Printf(%s, look, s)\n", strconv.Quote(traceFormat))
	}
	b.ReduceTrace = caseCode
}

func (b *TemplateBuilder) WriteFile(f *os.File) {
	chooseTemplate := goCodeTemplateStr
	if utils.ObjectMode {
		chooseTemplate = goObjectTemplateStr
	}
	templ, err := template.New("gotemplate").Parse(chooseTemplate)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := templ.Execute(f, b); err != nil {
		panic(err)
	}
}

func actionCodeReplace(vnode *parser.RootVistor,
	index int, pr *rules.ProductoinRule) (string, error) {
	oneRule := vnode.GetRules(index - 1)
	//  generate the comments.
	strComment := "\n/*\n%s*/\n"
	leftPartString := fmt.Sprint("\nLineNo:", oneRule.LineNo, "\n") + parser.RemoveTempName(oneRule.LeftPart.Name)
	var rightPartString string = ""
	for _, rightPart := range oneRule.RighPart {
		rightPartString += parser.RemoveTempName(rightPart.Name) + " "
	}
	strComment = fmt.Sprintf(strComment, fmt.Sprintf("%s -> %s\n", leftPartString, rightPartString))

	tags := vnode.GetActionTags(index - 1)
	values := make([]string, len(tags))
	for i, tag := range tags {
		if tag == "" {
			values[i] = fmt.Sprintf("Dollar[%d].ValType", i)
		} else {
			values[i] = fmt.Sprintf("Dollar[%d].%s", i, tag)
		}
	}
	self := "dollarDolar.ValType"
	if pr.LeftPart.Tag != "" {
		self = fmt.Sprintf("dollarDolar.%s", pr.LeftPart.Tag)
	}
	stack := "StateSymStack"
	if utils.ObjectMode {
		stack = "c.StackSym"
	}
	prior := func(n int, tag string) (string, error) {
		if tag == "" && strings.TrimSpace(vnode.GetUion()) != "" {
			return "", fmt.Errorf("must specify type of $%d", n)
		}
		value := fmt.Sprintf("%s[topIndex-%d%+d].ValType", stack, len(tags), n)
		if tag != "" {
			value += "." + tag
		}
		return value, nil
	}
	str, err := rewriteAction(oneRule.ActionCode, self, values, vnode.GetActionNames(index-1), "dollarDolar.", "Dollar[%d].%s", prior)
	if err != nil {
		return "", fmt.Errorf("rule %d: %w", index, err)
	}
	if utils.SourcePath != "" && !utils.DisableLineDirectives && oneRule.ActionLineNo > 0 && str != "" {
		strComment += fmt.Sprintf("//line %s:%d\n", utils.SourcePath, oneRule.ActionLineNo)
		str += "\n//line yaccgo_generated:1\n"
	}
	return strComment + str + "\n", nil
}
