// Package cli обрабатывает аргументы и записывает результат перевода в stdout.
package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"mirea/config-homework/src/configlang"
)

const (
	success    = 0
	failure    = 1
	badUsage   = 2
	jsonIndent = "  "
)

// Run выполняет команду и возвращает код завершения процесса.
func Run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("config17", flag.ContinueOnError)
	flags.SetOutput(stderr)
	path := flags.String("input", "", "путь к файлу учебной конфигурации")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return success
		}
		return badUsage
	}
	if *path == "" || flags.NArg() != 0 {
		fmt.Fprintln(stderr, "Использование: config17 --input <файл>")
		return badUsage
	}

	if err := convertFile(*path, stdout); err != nil {
		fmt.Fprintln(stderr, err)
		return failure
	}
	return success
}

// convertFile читает исходный файл и выводит JSON после успешного перевода.
func convertFile(path string, stdout io.Writer) error {
	input, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("открытие файла: %w", err)
	}
	defer input.Close()

	result, err := configlang.Translate(path, input)
	if err != nil {
		return err
	}

	encoder := json.NewEncoder(stdout)
	encoder.SetIndent("", jsonIndent)
	if err := encoder.Encode(result); err != nil {
		return fmt.Errorf("вывод JSON: %w", err)
	}
	return nil
}
