package tests

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mirea/config-homework/src/cli"
)

func TestExampleFiles(t *testing.T) {
	cases := []struct{ name, jsonPart string }{
		{"network", `"TIMEOUT":30`},
		{"greenhouse", `"MAX":25`},
		{"game", `"LEVELS":[[1,100],[2,200]]`},
	}
	for _, item := range cases {
		var out, diagnostics bytes.Buffer
		path := filepath.Join("..", "examples", item.name+".cfg")
		if status := cli.Run([]string{"--input", path}, &out, &diagnostics); status != 0 {
			t.Fatalf("%s: код %d, %s", item.name, status, &diagnostics)
		}
		var compact bytes.Buffer
		if err := json.Compact(&compact, out.Bytes()); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(compact.String(), item.jsonPart) || diagnostics.Len() != 0 {
			t.Errorf("%s: stdout %q, stderr %q", item.name, &out, &diagnostics)
		}
	}
}

func TestCLIErrors(t *testing.T) {
	dir := t.TempDir()
	invalid := filepath.Join(dir, "bad.cfg")
	if err := os.WriteFile(invalid, []byte("{ A -> 0o8. }"), 0600); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		args []string
		code int
	}{
		{nil, 2},
		{[]string{"--other"}, 2},
		{[]string{"--input"}, 2},
		{[]string{"--input", invalid, "extra"}, 2},
		{[]string{"--input", filepath.Join(dir, "missing.cfg")}, 1},
		{[]string{"--input", invalid}, 1},
		{[]string{"--help"}, 0},
	}
	for _, item := range cases {
		var out, diagnostics bytes.Buffer
		got := cli.Run(item.args, &out, &diagnostics)
		if got != item.code || out.Len() != 0 || diagnostics.Len() == 0 {
			t.Errorf("аргументы %v: код %d, stdout %q, stderr %q", item.args, got, &out, &diagnostics)
		}
	}
}
