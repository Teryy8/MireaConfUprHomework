package configlang

import (
	"fmt"
	"io"
	"math/big"
)

const (
	octalPrefixLength = 2
	octalBase         = 8
)

type constants map[string]any

// Translate разбирает файл, вычисляет константы и возвращает значение для JSON.
func Translate(filename string, input io.Reader) (any, error) {
	tree, err := parse(filename, input)
	if err != nil {
		return nil, err
	}

	scope := make(constants, len(tree.Constants))
	for _, decl := range tree.Constants {
		if err := scope.declare(decl); err != nil {
			return nil, err
		}
	}
	return scope.evaluate(tree.Root)
}

// declare вычисляет константу перед добавлением в таблицу имён.
func (scope constants) declare(decl *declaration) error {
	if _, exists := scope[decl.Name]; exists {
		return fmt.Errorf("%s: константа %s уже объявлена", decl.Pos, decl.Name)
	}
	result, err := scope.evaluate(decl.Value)
	if err != nil {
		return err
	}
	scope[decl.Name] = result
	return nil
}

// evaluate преобразует один узел разбора в число, массив или объект.
func (scope constants) evaluate(node *value) (any, error) {
	switch {
	case node.Octal != "":
		number, ok := new(big.Int).SetString(node.Octal[octalPrefixLength:], octalBase)
		if !ok {
			return nil, fmt.Errorf("%s: неверное восьмеричное число %q", node.Pos, node.Octal)
		}
		return number, nil
	case node.Array != nil:
		return scope.evaluateArray(node.Array.Items)
	case node.Object != nil:
		return scope.evaluateObject(node.Object.Entries)
	default:
		result, found := scope[node.Ref]
		if !found {
			return nil, fmt.Errorf("%s: константа %s не объявлена", node.Pos, node.Ref)
		}
		return result, nil
	}
}

// evaluateArray вычисляет элементы массива слева направо.
func (scope constants) evaluateArray(items []*value) ([]any, error) {
	result := make([]any, 0, len(items))
	for _, item := range items {
		element, err := scope.evaluate(item)
		if err != nil {
			return nil, err
		}
		result = append(result, element)
	}
	return result, nil
}

// evaluateObject вычисляет значения ключей и обнаруживает повторяющиеся имена.
func (scope constants) evaluateObject(entries []*entry) (map[string]any, error) {
	result := make(map[string]any, len(entries))
	for _, item := range entries {
		if _, exists := result[item.Name]; exists {
			return nil, fmt.Errorf("%s: повторяющийся ключ %s", item.Pos, item.Name)
		}
		field, err := scope.evaluate(item.Value)
		if err != nil {
			return nil, err
		}
		result[item.Name] = field
	}
	return result, nil
}
