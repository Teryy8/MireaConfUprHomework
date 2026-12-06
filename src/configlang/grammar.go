// Package configlang переводит учебный конфигурационный язык варианта 17 в значения Go.
package configlang

import (
	"io"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

var syntax = participle.MustBuild[document](
	participle.Lexer(lexer.MustSimple([]lexer.SimpleRule{
		{Name: "Comment", Pattern: `(?s)#=.*?=#`},
		{Name: "Space", Pattern: `\s+`},
		{Name: "Octal", Pattern: `0[oO][0-7]+`},
		{Name: "Name", Pattern: `[A-Z]+`},
		{Name: "ArrayStart", Pattern: `'\(`},
		{Name: "RefStart", Pattern: `\$\[`},
		{Name: "Arrow", Pattern: `->`},
		{Name: "Punct", Pattern: `[{}).=;\]]`},
	})),
	participle.Elide("Space", "Comment"),
)

// document содержит объявления констант и одно выходное значение.
type document struct {
	Constants []*declaration `parser:"@@*"`
	Root      *value         `parser:"@@"`
}

// declaration связывает имя с вычисляемым значением.
type declaration struct {
	Pos   lexer.Position
	Name  string `parser:"@Name '='"`
	Value *value `parser:"@@ ';'"`
}

// value задаёт четыре варианта значения, включая подстановку константы.
type value struct {
	Pos    lexer.Position
	Octal  string  `parser:"  @Octal"`
	Array  *array  `parser:"| @@"`
	Object *object `parser:"| @@"`
	Ref    string  `parser:"| RefStart @Name ']'"`
}

// array хранит последовательность вложенных значений.
type array struct {
	Items []*value `parser:"ArrayStart @@* ')'"`
}

// object хранит записи словаря в порядке их объявления.
type object struct {
	Entries []*entry `parser:"'{' @@* '}'"`
}

// entry задаёт отдельную пару имени и значения словаря.
type entry struct {
	Pos   lexer.Position
	Name  string `parser:"@Name Arrow"`
	Value *value `parser:"@@ '.'"`
}

// parse строит дерево разбора и сообщает позицию синтаксической ошибки.
func parse(filename string, input io.Reader) (*document, error) {
	return syntax.Parse(filename, input)
}
