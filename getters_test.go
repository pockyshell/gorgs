package gorgs

import (
	"strings"
	"testing"
)

func TestGetFlag(t *testing.T) {
	p := &Parser{
		Flags: []Flag{
			{Name: "verbose", ShortName: "v", Type: BoolFlag, Value: true},
			{Name: "count", Type: IntFlag, Value: 0},
		},
	}

	flag, err := p.getFlag("verbose")
	if err != nil {
		t.Fatalf("getFlag(verbose) error = %v", err)
	}
	if flag != &p.Flags[0] {
		t.Fatal("getFlag(verbose) did not return first flag pointer")
	}

	flag, err = p.getFlag("v")
	if err != nil {
		t.Fatalf("getFlag(v) error = %v", err)
	}
	if flag != &p.Flags[0] {
		t.Fatal("getFlag(v) did not return first flag pointer")
	}

	flag, err = p.getFlag("count")
	if err != nil {
		t.Fatalf("getFlag(count) error = %v", err)
	}
	if flag != &p.Flags[1] {
		t.Fatal("getFlag(count) did not return second flag pointer")
	}

	_, err = p.getFlag("missing")
	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("getFlag(missing) error = %v, want not found", err)
	}
}
