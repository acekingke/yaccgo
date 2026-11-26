package builder

import "testing"

func TestRewriteActionSkipsLiteralsAndComments(t *testing.T) {
	got, err := rewriteAction(`{ x := "$1"; // $2
/* $$ */ $$ = $1 }`, "self", []string{"first"}, nil, "self.", "value[%d].%s")
	if err != nil {
		t.Fatal(err)
	}
	want := `{ x := "$1"; // $2
/* $$ */ self = first }`
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if _, err := rewriteAction("$0", "self", []string{"first"}, nil, "self.", "value[%d].%s"); err == nil {
		t.Fatal("expected invalid reference error")
	}
	if _, err := rewriteAction("$2", "self", []string{"first"}, nil, "self.", "value[%d].%s"); err == nil {
		t.Fatal("expected out-of-range reference error")
	}
}

func TestRewriteTypedSemanticReferences(t *testing.T) {
	got, err := rewriteAction(`{ $<val>$ = $<val>1; text := "$<val>2"; _ = text }`, "self", []string{"first"}, nil, "result.", "value[%d].%s")
	if err != nil {
		t.Fatal(err)
	}
	want := `{ result.val = value[0].val; text := "$<val>2"; _ = text }`
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	for _, code := range []string{"$<val>2", "$<>1", "$<bad-tag>1", "$<val>"} {
		if _, err := rewriteAction(code, "self", []string{"first"}, nil, "result.", "value[%d].%s"); err == nil {
			t.Fatalf("accepted invalid reference %q", code)
		}
	}
}

func TestRewriteNamedSemanticReferences(t *testing.T) {
	got, err := rewriteAction("$$ = $NUM + $NUM@2 + $<val>NUM@2", "self", []string{"first", "second"}, []string{"NUM", "NUM"}, "self.", "value[%d].%s")
	if err != nil {
		t.Fatal(err)
	}
	if got != "self = first + second + value[1].val" {
		t.Fatalf("got %q", got)
	}
	for _, code := range []string{"$missing", "$NUM@3", "$NUM@0", "$NUM@"} {
		if _, err := rewriteAction(code, "self", []string{"first", "second"}, []string{"NUM", "NUM"}, "self.", "value[%d].%s"); err == nil {
			t.Fatalf("accepted %q", code)
		}
	}
}

func TestRewritePriorSemanticReferences(t *testing.T) {
	prior := func(n int, tag string) (string, error) {
		if tag == "" {
			return "stack[base+" + string(rune('0'-n)) + "].ValType", nil
		}
		return "stack[base+" + string(rune('0'-n)) + "]." + tag, nil
	}
	got, err := rewriteAction("$$ = $<val>0 + $<val>-1", "self", nil, nil, "self.", "value[%d].%s", prior)
	if err != nil {
		t.Fatal(err)
	}
	if got != "self = stack[base+0].val + stack[base+1].val" {
		t.Fatalf("got %q", got)
	}
}
