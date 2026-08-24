package goleak

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGoleak007SourceContract(t *testing.T) {
    source, err := os.ReadFile("leaks.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if len(stacks) == 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if len(stacks) != 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
