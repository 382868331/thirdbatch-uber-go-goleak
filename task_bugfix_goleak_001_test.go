package goleak

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGoleak001SourceContract(t *testing.T) {
    source, err := os.ReadFile("options.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return true") {
        t.Fatalf("expected source contract is missing")
    }
}
