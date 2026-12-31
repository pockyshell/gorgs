package gorgs

import (
	"strings"
	"testing"
)

// TestGetFlag verifies lookup by long and short names and missing flag errors.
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

// TestIsSet verifies whether a flag was provided during parsing.
func TestIsSet(t *testing.T) {
	p := &Parser{
		Flags: []Flag{
			{Name: "verbose", ShortName: "v", Type: BoolFlag, Changed: false},
			{Name: "count", ShortName: "c", Type: IntFlag, Changed: true},
		},
	}

	got, err := p.IsSet("verbose")
	if err != nil {
		t.Fatalf("IsSet(verbose) error = %v", err)
	}
	if got {
		t.Fatal("IsSet(verbose) = true, want false")
	}

	got, err = p.IsSet("v")
	if err != nil {
		t.Fatalf("IsSet(v) error = %v", err)
	}
	if got {
		t.Fatal("IsSet(v) = true, want false")
	}

	got, err = p.IsSet("c")
	if err != nil {
		t.Fatalf("IsSet(c) error = %v", err)
	}
	if !got {
		t.Fatal("IsSet(c) = false, want true")
	}

	got, err = p.IsSet("missing")
	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("IsSet(missing) error = %v, want not found", err)
	}
	if got {
		t.Fatal("IsSet(missing) = true, want false")
	}
}

// TestGetBool verifies boolean getter values and error cases.
func TestGetBool(t *testing.T) {
	p := NewParser()
	if err := p.Register(Flag{Name: "verbose", ShortName: "v", Type: BoolFlag}); err != nil {
		t.Fatal(err)
	}

	got, err := p.GetBool("verbose")
	if err != nil {
		t.Fatalf("GetBool(verbose) error = %v", err)
	}
	if got {
		t.Fatal("GetBool(verbose) = true, want false")
	}

	if err := p.Parse([]string{"-v"}); err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	got, err = p.GetBool("v")
	if err != nil {
		t.Fatalf("GetBool(v) error = %v", err)
	}
	if !got {
		t.Fatal("GetBool(v) = false, want true")
	}

	if _, err := p.GetBool("missing"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("GetBool(missing) error = %v, want not found", err)
	}

	if err := p.Register(Flag{Name: "name", Type: StringFlag}); err != nil {
		t.Fatal(err)
	}
	if _, err := p.GetBool("name"); err == nil || !strings.Contains(err.Error(), "not a bool flag") {
		t.Fatalf("GetBool(name) error = %v, want not a bool flag", err)
	}

	broken := &Parser{
		Flags: []Flag{{Name: "broken", Type: BoolFlag, Value: "nope"}},
	}
	if _, err := broken.GetBool("broken"); err == nil || !strings.Contains(err.Error(), "invalid bool value") {
		t.Fatalf("GetBool(broken) error = %v, want invalid bool value", err)
	}
}

// TestGetInt verifies integer getter values and error cases.
func TestGetInt(t *testing.T) {
	p := NewParser()
	if err := p.Register(Flag{Name: "count", ShortName: "c", Type: IntFlag}); err != nil {
		t.Fatal(err)
	}

	got, err := p.GetInt("count")
	if err != nil {
		t.Fatalf("GetInt(count) error = %v", err)
	}
	if got != 0 {
		t.Fatalf("GetInt(count) = %d, want 0", got)
	}

	if err := p.Parse([]string{"-c", "-5"}); err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	got, err = p.GetInt("c")
	if err != nil {
		t.Fatalf("GetInt(c) error = %v", err)
	}
	if got != -5 {
		t.Fatalf("GetInt(c) = %d, want -5", got)
	}

	if _, err := p.GetInt("missing"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("GetInt(missing) error = %v, want not found", err)
	}

	if err := p.Register(Flag{Name: "name", Type: StringFlag}); err != nil {
		t.Fatal(err)
	}
	if _, err := p.GetInt("name"); err == nil || !strings.Contains(err.Error(), "not an int flag") {
		t.Fatalf("GetInt(name) error = %v, want not an int flag", err)
	}

	broken := &Parser{
		Flags: []Flag{{Name: "broken", Type: IntFlag, Value: "nope"}},
	}
	if _, err := broken.GetInt("broken"); err == nil || !strings.Contains(err.Error(), "invalid int value") {
		t.Fatalf("GetInt(broken) error = %v, want invalid int value", err)
	}
}

// TestGetString verifies string getter values and error cases.
func TestGetString(t *testing.T) {
	p := NewParser()
	if err := p.Register(Flag{Name: "name", ShortName: "n", Type: StringFlag}); err != nil {
		t.Fatal(err)
	}

	got, err := p.GetString("name")
	if err != nil {
		t.Fatalf("GetString(name) error = %v", err)
	}
	if got != "" {
		t.Fatalf("GetString(name) = %q, want empty string", got)
	}

	if err := p.Parse([]string{"-n", "gorgs"}); err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	got, err = p.GetString("n")
	if err != nil {
		t.Fatalf("GetString(n) error = %v", err)
	}
	if got != "gorgs" {
		t.Fatalf("GetString(n) = %q, want gorgs", got)
	}

	if _, err := p.GetString("missing"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("GetString(missing) error = %v, want not found", err)
	}

	if err := p.Register(Flag{Name: "verbose", Type: BoolFlag}); err != nil {
		t.Fatal(err)
	}
	if _, err := p.GetString("verbose"); err == nil || !strings.Contains(err.Error(), "not a string flag") {
		t.Fatalf("GetString(verbose) error = %v, want not a string flag", err)
	}

	broken := &Parser{
		Flags: []Flag{{Name: "broken", Type: StringFlag, Value: 123}},
	}
	if _, err := broken.GetString("broken"); err == nil || !strings.Contains(err.Error(), "invalid string value") {
		t.Fatalf("GetString(broken) error = %v, want invalid string value", err)
	}
}
