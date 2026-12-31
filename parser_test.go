package gorgs

import "testing"

func TestNewParser(t *testing.T) {
	p := NewParser()
	if p == nil {
		t.Fatal("NewParser() returned nil")
	}
	if p.Flags == nil {
		t.Fatal("NewParser() left Flags nil")
	}
	if len(p.Flags) != 0 {
		t.Fatalf("NewParser() Flags length = %d, want 0", len(p.Flags))
	}
}
