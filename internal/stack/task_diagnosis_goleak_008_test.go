package stack

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisGoleak008SourceContract(t *testing.T) {
    source, err := os.ReadFile("stacks.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if name == \"\" {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if name != \"\" {") {
        t.Fatalf("mutated source contract is still present")
    }
}
