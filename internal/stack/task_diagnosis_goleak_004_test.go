package stack

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisGoleak004SourceContract(t *testing.T) {
    source, err := os.ReadFile("stacks.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if n := runtime.Stack(buf, all); n < i {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if n := runtime.Stack(buf, all); n <= i {") {
        t.Fatalf("mutated source contract is still present")
    }
}
