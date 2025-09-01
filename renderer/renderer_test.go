package renderer

import (
	"testing"
)

func TestRenderer_LookupValAsIterable_FalsyMap(t *testing.T) {
	r := &Renderer{}
	r.pushVal(map[string]any{
		"m": map[string]any{}, // empty object
	})

	items := r.lookupValAsIterable([]string{"m"})
	if len(items) != 0 {
		t.Errorf("LookupIterable(m) = %v, want empty slice", items)
	}
}

func TestRenderer_LookupValAsIterable_FalsyScalar(t *testing.T) {
	r := &Renderer{}
	r.pushVal(map[string]any{
		"emptyStr": "",
		"falseVal": false,
		"nilVal":   nil,
		"zeroVal":  0, // Mustache treats 0 as falsy
	})

	for key, want := range map[string]int{
		"emptyStr": 0,
		"falseVal": 0,
		"nilVal":   0,
		"zeroVal":  0,
	} {
		items := r.lookupValAsIterable([]string{key})
		if len(items) != want {
			t.Errorf("LookupIterable(%s) len=%d, want %d", key, len(items), want)
		}
	}
}

func TestRenderer_LookupValAsIterable_FalsySlice(t *testing.T) {
	r := &Renderer{}
	r.pushVal(map[string]any{"s": []any{}})

	items := r.lookupValAsIterable([]string{"s"})
	if len(items) != 0 {
		t.Errorf("LookupIterable(s) len=%d, want 0", len(items))
	}
}

func TestRenderer_LookupValAsIterable_Numbers(t *testing.T) {
	r := &Renderer{}
	r.pushVal(map[string]any{
		"zero":   0,
		"posInt": 42,
		"negInt": -7,
		"posFlt": 3.14,
		"negFlt": -2.5,
	})

	tests := map[string]int{
		"zero":   0,
		"posInt": 1,
		"negInt": 1,
		"posFlt": 1,
		"negFlt": 1,
	}

	for key, want := range tests {
		items := r.lookupValAsIterable([]string{key})
		if len(items) != want {
			t.Errorf("LookupIterable(%s) len=%d, want %d", key, len(items), want)
		}
	}
}

func TestRenderer_LookupValAsIterable_Slice(t *testing.T) {
	r := &Renderer{}
	r.pushVal(map[string]any{
		"nums": []any{1, 2, 3},
	})

	items := r.lookupValAsIterable([]string{"nums"})
	if len(items) != 3 {
		t.Fatalf("LookupIterable(nums) len=%d, want 3", len(items))
	}
}

func TestRenderer_LookupValAsIterable_TruthyMap(t *testing.T) {
	r := &Renderer{}
	r.pushVal(map[string]any{
		"m": map[string]any{
			"key": "val",
		},
	})

	items := r.lookupValAsIterable([]string{"m"})
	if len(items) != 1 {
		t.Fatalf("LookupIterable(m) len=%d, want 1", len(items))
	}

	m, ok := items[0].(map[string]any)
	if !ok {
		t.Fatalf("LookupIterable(m)[0] type = %T, want map[string]any", items[0])
	}
	if m["key"] != "val" {
		t.Errorf("LookupIterable(m)[0][\"key\"] = %v, want val", m["key"])
	}
}

func TestRenderer_LookupValAsIterable_TruthyScalar(t *testing.T) {
	r := &Renderer{}
	r.pushVal(map[string]any{
		"x": "value",
	})

	items := r.lookupValAsIterable([]string{"x"})
	if len(items) != 1 || items[0] != "value" {
		t.Errorf("LookupIterable(x) = %v, want [value]", items)
	}
}

func TestRenderer_LookupValAsIterable_TruthySlice(t *testing.T) {
	r := &Renderer{}
	r.pushVal(map[string]any{"s": []any{"one"}})

	items := r.lookupValAsIterable([]string{"s"})
	if len(items) != 1 || items[0] != "one" {
		t.Errorf("LookupIterable(s) = %v, want [one]", items)
	}
}

func TestRenderer_LookupValAsString_Dot(t *testing.T) {
	r := &Renderer{}
	r.pushVal("Hello")
	if got := r.lookupValAsString([]string{}); got != "Hello" {
		t.Errorf("LookupString({{.}}) = %q, want %q", got, "Hello")
	}

	r.popVal()
	r.pushVal(map[string]any{"x": 1})
	if got := r.lookupValAsString([]string{}); got != "{\"x\":1}" {
		t.Errorf("LookupString({{.}}) = %q, want %q", got, "map[x:1]")
	}
}

func TestRenderer_LookupValAsString_DotInSlice(t *testing.T) {
	r := &Renderer{}
	r.pushVal([]any{"a", "b"})
	items := r.lookupValAsIterable([]string{})
	if len(items) != 2 {
		t.Fatalf("LookupIterable({{.}}) len=%d, want 2", len(items))
	}
	if got := (&Renderer{valStack: []any{items[0]}}).lookupValAsString([]string{}); got != "a" {
		t.Errorf("LookupString({{.}}) = %q, want %q", got, "a")
	}
}

func TestRenderer_LookupValAsString_DotOnSlice(t *testing.T) {
	r := &Renderer{}
	r.pushVal([]any{1, "x"})

	if got := r.lookupValAsString([]string{}); got != "[1,\"x\"]" {
		t.Errorf("LookupString({{.}}) = %q, want JSON array", got)
	}
}

func TestRenderer_LookupValAsString_DottedNames(t *testing.T) {
	r := &Renderer{}
	r.pushVal(map[string]any{
		"person": map[string]any{
			"name": "Bob",
		},
	})
	if got := r.lookupValAsString([]string{"person", "name"}); got != "Bob" {
		t.Errorf("LookupString(person.name) = %q, want %q", got, "Bob")
	}
	if got := r.lookupValAsString([]string{"person", "age"}); got != "" {
		t.Errorf("LookupString(person.age) = %q, want empty", got)
	}
}

func TestRenderer_LookupValAsString_EmptyStack(t *testing.T) {
	r := &Renderer{}
	if got := r.lookupValAsString([]string{"foo"}); got != "" {
		t.Errorf("LookupString(foo) on empty stack = %q, want empty string", got)
	}
}

func TestRenderer_LookupValAsString_FallbackToOuterContext(t *testing.T) {
	r := &Renderer{}
	r.pushVal(map[string]any{"outer": "val"})
	r.pushVal(map[string]any{}) // inner has no "outer"

	if got := r.lookupValAsString([]string{"outer"}); got != "val" {
		t.Errorf("LookupString(outer) = %q, want val", got)
	}
}

func TestRenderer_LookupValAsString_Scalars(t *testing.T) {
	r := &Renderer{}
	r.pushVal(map[string]any{
		"age":  30,
		"flag": true,
		"name": "Alice",
		"nilv": nil,
	})

	tests := []struct {
		names []string
		want  string
	}{
		{[]string{"age"}, "30"},
		{[]string{"flag"}, "true"},
		{[]string{"name"}, "Alice"},
		{[]string{"nilv"}, ""},
		{[]string{"missing"}, ""},
	}

	for _, tc := range tests {
		if got := r.lookupValAsString(tc.names); got != tc.want {
			t.Errorf("LookupString(%v) = %q, want %q", tc.names, got, tc.want)
		}
	}
}

func TestRenderer_LookupValAsString_StackShadowing(t *testing.T) {
	r := &Renderer{}
	r.pushVal(map[string]any{"name": "Outer"})
	r.pushVal(map[string]any{"name": "Inner"})

	if got := r.lookupValAsString([]string{"name"}); got != "Inner" {
		t.Errorf("LookupString(name) = %q, want Inner", got)
	}

	r.popVal()
	if got := r.lookupValAsString([]string{"name"}); got != "Outer" {
		t.Errorf("LookupString(name) = %q, want Outer", got)
	}
}

type testStringer string

func (s testStringer) String() string { return "stringified:" + string(s) }

func TestRenderer_LookupValAsString_Stringer(t *testing.T) {
	r := &Renderer{}
	r.pushVal(map[string]any{"x": testStringer("abc")})

	if got := r.lookupValAsString([]string{"x"}); got != "stringified:abc" {
		t.Errorf("LookupString(x) = %q, want stringified:abc", got)
	}
}

func TestRenderer_PopVal_EmptyStackPanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Pop() on empty stack did not panic")
		}
	}()
	r := &Renderer{}
	r.popVal()
}
