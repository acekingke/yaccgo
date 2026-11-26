package lalr

import (
	"fmt"
	"strings"
)

// StateReport describes the LR items and selected action for each state.
func (lalr *LALR1) StateReport() string {
	var out strings.Builder
	for state, closure := range lalr.G.LR0.LR0Closure {
		fmt.Fprintf(&out, "state %d\n", state)
		for _, item := range closure.Items {
			rule := lalr.G.ProductoinRules[item.RuleIndex]
			fmt.Fprintf(&out, "  [%d] %s ->", item.RuleIndex, rule.LeftPart.Name)
			for i, sym := range rule.RighPart {
				if i == item.Dot {
					out.WriteString(" .")
				}
				fmt.Fprintf(&out, " %s", sym.Name)
			}
			if item.Dot == len(rule.RighPart) {
				out.WriteString(" .")
			}
			out.WriteByte('\n')
		}
		for _, sym := range lalr.G.Symbols {
			action := lalr.GTable[state][sym.ID]
			if action == lalr.GenErrorCode() {
				continue
			}
			label := "shift"
			switch {
			case action == lalr.GenAcceptCode():
				label = "accept"
			case action < 0:
				label = "reduce"
			case sym.IsNonTerminator:
				label = "goto"
			}
			if label == "accept" {
				fmt.Fprintf(&out, "  %s: accept\n", sym.Name)
			} else {
				if action < 0 {
					action = -action
				}
				fmt.Fprintf(&out, "  %s: %s %d\n", sym.Name, label, action)
			}
		}
		out.WriteByte('\n')
	}
	fmt.Fprintf(&out, "%d states, %d rules\n", len(lalr.G.LR0.LR0Closure), len(lalr.G.ProductoinRules)-1)
	out.WriteString(lalr.ConflictReport())
	out.WriteByte('\n')
	return out.String()
}
