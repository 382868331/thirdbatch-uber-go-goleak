package stack

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGoleak009SourceContract(t *testing.T) {
    source, err := os.ReadFile("scan.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return true") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return false") {
        t.Fatalf("mutated source contract is still present")
    }
}
