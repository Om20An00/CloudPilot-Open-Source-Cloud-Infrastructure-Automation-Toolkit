package output

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseFormat(t *testing.T) {
	for in, want := range map[string]Format{"": Table, "table": Table, "JSON": JSON, " json ": JSON} {
		got, err := ParseFormat(in)
		if err != nil || got != want {
			t.Errorf("ParseFormat(%q) = %v, %v", in, got, err)
		}
	}
	if _, err := ParseFormat("yaml"); err == nil {
		t.Error("expected error for yaml")
	}
}

func TestWriteTableAligns(t *testing.T) {
	var b bytes.Buffer
	_ = WriteTable(&b, []string{"ID", "LABEL"}, [][]string{{"1", "short"}, {"22222", "x"}})
	lines := strings.Split(strings.TrimSpace(b.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("lines = %q", lines)
	}
	if strings.Index(lines[0], "LABEL") != strings.Index(lines[2], "x") {
		t.Fatalf("columns not aligned:\n%s", b.String())
	}
}

func TestWriteJSONAndDash(t *testing.T) {
	var b bytes.Buffer
	_ = WriteJSON(&b, map[string]int{"a": 1})
	if !strings.Contains(b.String(), "\n  \"a\": 1") {
		t.Fatalf("json = %q", b.String())
	}
	if Dash("") != "-" || Dash("x") != "x" {
		t.Fatal("Dash")
	}
}
