package goleak

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGoleak002SourceContract(t *testing.T) {
    source, err := os.ReadFile("testmain.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if err := Find(opts); err != nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if err := Find(opts); err == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
