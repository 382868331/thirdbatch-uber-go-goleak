package stack

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGoleak013SourceContract(t *testing.T) {
    source, err := os.ReadFile("stacks.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return getStacks(false)[0]") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return getStacks(false)[1]") {
        t.Fatalf("mutated source contract is still present")
    }
}
