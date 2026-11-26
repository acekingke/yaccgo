/*
Copyright (c) 2021 Ke Yuchang(aceking.ke@gmail.com). All rights reserved.
Use of this source code is governed by MIT license that can be found in the LICENSE file.
*/
package main

import (
	"fmt"
	"io/ioutil"
	"os"

	builder "github.com/acekingke/yaccgo/Builder"
	parser "github.com/acekingke/yaccgo/Parser"
	utils "github.com/acekingke/yaccgo/Utils"
	"github.com/spf13/cobra"
)

var unpack, httpDebug, useObject, lexerOnly, disableLines bool
var dotgraph string
var reportPath string
var generatedPrefix string
var rootCmd = &cobra.Command{
	Use:   "yaccgo",
	Short: "yaccgo is a yacc generator",
	Long:  "Understandable yacc generator , it can generate go/js/rust code",
	Run:   nil,
}

func init() {
	c := &cobra.Command{
		Use:   "generate [flags] filetype input.y output.go",
		Short: "generate [flags] filetype",
		Long: `generate filetype option input.y output.go
filetype can be go/js/rust:
	go : generate go code,
	typescript : generate typescript code,
	rust : generate rust code,
		`,

		Run: func(cmd *cobra.Command, args []string) {
			if len(args) < 3 {
				_ = cmd.Help()
				return
			}
			utils.PackFlags = !unpack
			utils.HttpDebug = httpDebug
			utils.ObjectMode = useObject
			utils.LexerOnly = lexerOnly
			utils.DisableLineDirectives = disableLines
			utils.GeneratedPrefix = generatedPrefix
			if len(dotgraph) != 0 {
				utils.GenDotGraph = true
				utils.GenDotPath = dotgraph
			}
			cmdGenerate(args)
		},
	}
	c.Flags().BoolVarP(&unpack, "unpack", "u", false, "useage package")
	c.Flags().BoolVarP(&httpDebug, "httpdebug", "d", false, "debug use http server")
	c.Flags().BoolVarP(&useObject, "object", "o", false, "generate oop code")
	c.Flags().BoolVar(&lexerOnly, "lexer", false, "use an external Lex/Error lexer instead of GetToken")
	c.Flags().BoolVarP(&disableLines, "no-lines", "l", false, "disable source line directives")
	c.Flags().StringVarP(&generatedPrefix, "prefix", "p", "", "prefix generated Go identifiers")
	c.Flags().StringVarP(&dotgraph, "dotg", "g", "", "generate the dot graph")
	c.Flags().StringVarP(&reportPath, "report", "v", "", "write parser states and actions")
	rootCmd.AddCommand(c)
	debugCmd := &cobra.Command{
		Use:   "debug input.y",
		Short: "open debug mode",
		Long:  `	`,
		Run: func(cmd *cobra.Command, args []string) {
			if len(args) != 1 {
				_ = cmd.Help()
				return
			}
			RunDebugCmd(args)
		},
	}
	rootCmd.AddCommand(debugCmd)

}

type genfun func(input string, file string) error

func cmdGenerate(args []string) {
	switch args[0] {
	case "go":
		genCommonFunc(args[1], args[2], builder.TemplateGenFromString)
	case "typescript":
		genCommonFunc(args[1], args[2], builder.TsGenFromString)
	case "rust":
		fmt.Println("not support rust yet")
	}
	if reportPath != "" && (args[0] == "go" || args[0] == "typescript") {
		input, err := os.ReadFile(args[1])
		if err != nil {
			panic(err)
		}
		walker, err := parser.ParseAndBuild(string(input))
		if err != nil {
			panic(err)
		}
		if err := os.WriteFile(reportPath, []byte(walker.VistorNode.(*parser.RootVistor).StateReport()), 0644); err != nil {
			panic(err)
		}
	}
}

func genCommonFunc(in string, out string, gen genfun) {
	utils.SourcePath = in
	defer func() { utils.SourcePath = "" }()
	// read all input file to string
	if f, err := os.Open(in); err != nil {
		panic(err)
	} else {
		defer f.Close()
		if inputbytes, err := ioutil.ReadAll(f); err != nil {
			panic(err)
		} else {
			if err = gen(string(inputbytes), out); err != nil {
				panic(err)
			}
		}

	}
}

func RunDebugCmd(args []string) {
	utils.DebugFlags = true
	genCommonFunc(args[0], "", func(in string, n string) error {
		_ = n
		_, err := parser.ParseAndBuild(in)
		return err
	})
}
