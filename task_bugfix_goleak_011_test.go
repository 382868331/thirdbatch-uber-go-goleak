package goleak

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGoleak011SourceContract(t *testing.T) {
    source, err := os.ReadFile("options.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return s.FirstFunction() == f") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return s.FirstFunction() != f") {
        t.Fatalf("mutated source contract is still present")
    }
}
