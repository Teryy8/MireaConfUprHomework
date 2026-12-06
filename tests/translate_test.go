package tests

import (
	"encoding/json"
	"strings"
	"testing"

	"mirea/config-homework/src/configlang"
)

func TestValuesAndNesting(t *testing.T) {
	cases := []struct{ input, want string }{
		{"0o17", "15"},
		{"0O10", "8"},
		{"0o000", "0"},
		{"0o2000000000000000000000", "18446744073709551616"},
		{"'()", "[]"},
		{"{}", "{}"},
		{"'( 0o1 '( 0o2 ) { A -> 0o3. } )", `[1,[2],{"A":3}]`},
		{"{ A -> '( { B -> { C -> 0o10. }. } ). }", `{"A":[{"B":{"C":8}}]}`},
		{"#= Первая строка\nвторая =# { A -> #= примечание =# 0o7. }", `{"A":7}`},
		{"A = 0o7; B = '( $[A] ); C = { D -> $[B]. }; $[C]", `{"D":[7]}`},
		{"A = 0o4; B = $[A]; '( $[A] { A -> $[B]. } $[B] )", `[4,{"A":4},4]`},
	}
	for _, item := range cases {
		t.Run(item.input, func(t *testing.T) {
			if got := translateJSON(t, item.input); got != item.want {
				t.Fatalf("получено %s, ожидалось %s", got, item.want)
			}
		})
	}
}

func translateJSON(t *testing.T, input string) string {
	t.Helper()
	value, err := configlang.Translate("test.cfg", strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestSyntaxErrors(t *testing.T) {
	cases := []string{
		"", "42", "0o", "0o18", "0O9", "0o1 0o2",
		"#= незакрытый комментарий\n",
		"'( 0o1", "'( 0o1, 0o2 )",
		"{ A 0o1. }", "{ A -> 0o1 }", "{ A -> 0o1.",
		"{ a -> 0o1. }", "{ A1 -> 0o1. }", "{ А -> 0o1. }",
		"A = 0o1 { A -> 0o1. }", "A = 0o1;", "$[A",
		"{ A -> A. }", "{ A -> \"строка\". }",
	}
	for _, input := range cases {
		_, err := configlang.Translate("test.cfg", strings.NewReader(input))
		if err == nil || !strings.Contains(err.Error(), "test.cfg:") {
			t.Errorf("%q: ожидалась ошибка с позицией, получено %v", input, err)
		}
	}
}

func TestSemanticErrors(t *testing.T) {
	cases := []struct{ input, message string }{
		{"{ A -> $[B]. }", "константа B не объявлена"},
		{"A = $[B]; B = 0o1; $[A]", "константа B не объявлена"},
		{"A = $[A]; $[A]", "константа A не объявлена"},
		{"A = 0o1; A = 0o2; $[A]", "константа A уже объявлена"},
		{"{ A -> 0o1. A -> 0o2. }", "повторяющийся ключ A"},
		{"'( { A -> $[Z]. } )", "константа Z не объявлена"},
	}
	for _, item := range cases {
		_, err := configlang.Translate("test.cfg", strings.NewReader(item.input))
		if err == nil || !strings.Contains(err.Error(), item.message) {
			t.Errorf("%q: ожидалось %q, получено %v", item.input, item.message, err)
		}
	}
}

func TestCommentPosition(t *testing.T) {
	input := "#= комментарий\nещё строка =#\n{ A -> $[MISSING]. }"
	_, err := configlang.Translate("position.cfg", strings.NewReader(input))
	if err == nil || !strings.Contains(err.Error(), "position.cfg:3:8") {
		t.Fatalf("ожидалась позиция position.cfg:3:8, получено %v", err)
	}
}
