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

func TestFindLong(t *testing.T) {
	p := &Parser{
		Flags: []Flag{
			{Name: "verbose", ShortName: "v"},
			{Name: "count", ShortName: "c"},
		},
	}

	if got := p.findLong("verbose"); got != 0 {
		t.Fatalf("findLong(verbose) = %d, want 0", got)
	}
	if got := p.findLong("count"); got != 1 {
		t.Fatalf("findLong(count) = %d, want 1", got)
	}
	if got := p.findLong("missing"); got != -1 {
		t.Fatalf("findLong(missing) = %d, want -1", got)
	}
	if got := p.findLong("v"); got != -1 {
		t.Fatalf("findLong(v) = %d, want -1", got)
	}
}

func TestFindShort(t *testing.T) {
	p := &Parser{
		Flags: []Flag{
			{Name: "verbose", ShortName: "v"},
			{Name: "count", ShortName: "c"},
			{Name: "name"},
		},
	}

	if got := p.findShort("v"); got != 0 {
		t.Fatalf("findShort(v) = %d, want 0", got)
	}
	if got := p.findShort("c"); got != 1 {
		t.Fatalf("findShort(c) = %d, want 1", got)
	}
	if got := p.findShort("missing"); got != -1 {
		t.Fatalf("findShort(missing) = %d, want -1", got)
	}
	if got := p.findShort("verbose"); got != -1 {
		t.Fatalf("findShort(verbose) = %d, want -1", got)
	}
}
