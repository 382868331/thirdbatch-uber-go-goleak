package goleak

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisGoleak012SourceContract(t *testing.T) {
    source, err := os.ReadFile("leaks.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if cleanup != nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if cleanup == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
