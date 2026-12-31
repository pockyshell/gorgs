package gorgs

import (
	"errors"
	"strings"
	"testing"
)

// TestNewParser verifies that NewParser returns an initialized empty parser.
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

// TestFindLong verifies long-name lookup for existing and missing flags.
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

// TestFindShort verifies short-name lookup for existing and missing flags.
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

// TestParse covers supported flag forms, parsing errors, help, and validation.
func TestParse(t *testing.T) {
	register := func(t *testing.T, p *Parser, flag Flag) {
		t.Helper()
		if err := p.Register(flag); err != nil {
			t.Fatalf("Register(%q) error = %v", flag.Name, err)
		}
	}

	t.Run("long flags", func(t *testing.T) {
		p := NewParser()
		register(t, p, Flag{Name: "verbose", ShortName: "v", Type: BoolFlag})
		register(t, p, Flag{Name: "count", ShortName: "c", Type: IntFlag})
		register(t, p, Flag{Name: "name", ShortName: "n", Type: StringFlag})

		if err := p.Parse([]string{"--verbose", "--count", "42", "--name", "gorgs"}); err != nil {
			t.Fatalf("Parse() error = %v", err)
		}
		if got, _ := p.GetBool("verbose"); !got {
			t.Fatal("verbose = false, want true")
		}
		if got, _ := p.GetInt("count"); got != 42 {
			t.Fatalf("count = %d, want 42", got)
		}
		if got, _ := p.GetString("name"); got != "gorgs" {
			t.Fatalf("name = %q, want gorgs", got)
		}
	})

	t.Run("short flags", func(t *testing.T) {
		p := NewParser()
		register(t, p, Flag{Name: "verbose", ShortName: "v", Type: BoolFlag})
		register(t, p, Flag{Name: "count", ShortName: "c", Type: IntFlag})
		register(t, p, Flag{Name: "name", ShortName: "n", Type: StringFlag})

		if err := p.Parse([]string{"-v", "-c", "-5", "-n", "hello"}); err != nil {
			t.Fatalf("Parse() error = %v", err)
		}
		if got, _ := p.GetBool("v"); !got {
			t.Fatal("v = false, want true")
		}
		if got, _ := p.GetInt("c"); got != -5 {
			t.Fatalf("c = %d, want -5", got)
		}
		if got, _ := p.GetString("n"); got != "hello" {
			t.Fatalf("n = %q, want hello", got)
		}
	})

	t.Run("repeated flag uses last value", func(t *testing.T) {
		p := NewParser()
		register(t, p, Flag{Name: "count", Type: IntFlag})

		if err := p.Parse([]string{"--count", "1", "--count", "2"}); err != nil {
			t.Fatalf("Parse() error = %v", err)
		}
		if got, _ := p.GetInt("count"); got != 2 {
			t.Fatalf("count = %d, want 2", got)
		}
	})

	t.Run("positional arguments and dash are ignored", func(t *testing.T) {
		p := NewParser()
		register(t, p, Flag{Name: "verbose", Type: BoolFlag})

		if err := p.Parse([]string{"positional", "-", "--verbose", "more"}); err != nil {
			t.Fatalf("Parse() error = %v", err)
		}
		if got, _ := p.GetBool("verbose"); !got {
			t.Fatal("verbose = false, want true")
		}
	})

	t.Run("double dash stops parsing", func(t *testing.T) {
		p := NewParser()
		register(t, p, Flag{Name: "verbose", Type: BoolFlag})

		if err := p.Parse([]string{"--", "--unknown", "--verbose"}); err != nil {
			t.Fatalf("Parse() error = %v", err)
		}
		if got, _ := p.GetBool("verbose"); got {
			t.Fatal("verbose = true, want false")
		}
	})

	t.Run("bool flag does not consume next argument", func(t *testing.T) {
		p := NewParser()
		register(t, p, Flag{Name: "verbose", Type: BoolFlag})

		if err := p.Parse([]string{"--verbose", "true"}); err != nil {
			t.Fatalf("Parse() error = %v", err)
		}
		if got, _ := p.GetBool("verbose"); !got {
			t.Fatal("verbose = false, want true")
		}
	})

	t.Run("empty arguments", func(t *testing.T) {
		p := NewParser()
		if err := p.Parse(nil); err != nil {
			t.Fatalf("Parse(nil) error = %v", err)
		}
	})

	t.Run("help flag", func(t *testing.T) {
		p := NewParser()
		register(t, p, Flag{Name: "verbose", Type: BoolFlag})

		err := p.Parse([]string{"--help"})
		if !errors.Is(err, ErrHelp) {
			t.Fatalf("Parse(--help) error = %v, want ErrHelp", err)
		}
	})

	t.Run("unknown long flag", func(t *testing.T) {
		p := NewParser()
		err := p.Parse([]string{"--missing"})
		if err == nil || !strings.Contains(err.Error(), "unknown flag") {
			t.Fatalf("Parse(--missing) error = %v, want unknown flag", err)
		}
	})

	t.Run("unknown short flag", func(t *testing.T) {
		p := NewParser()
		err := p.Parse([]string{"-x"})
		if err == nil || !strings.Contains(err.Error(), "unknown flag") {
			t.Fatalf("Parse(-x) error = %v, want unknown flag", err)
		}
	})

	t.Run("missing int value", func(t *testing.T) {
		p := NewParser()
		register(t, p, Flag{Name: "count", Type: IntFlag})

		err := p.Parse([]string{"--count"})
		if err == nil || !strings.Contains(err.Error(), "requires a value") {
			t.Fatalf("Parse(--count) error = %v, want requires a value", err)
		}
	})

	t.Run("missing string value", func(t *testing.T) {
		p := NewParser()
		register(t, p, Flag{Name: "name", Type: StringFlag})

		err := p.Parse([]string{"--name"})
		if err == nil || !strings.Contains(err.Error(), "requires a value") {
			t.Fatalf("Parse(--name) error = %v, want requires a value", err)
		}
	})

	t.Run("invalid int value", func(t *testing.T) {
		p := NewParser()
		register(t, p, Flag{Name: "count", Type: IntFlag})

		err := p.Parse([]string{"--count", "abc"})
		if err == nil || !strings.Contains(err.Error(), "invalid value") {
			t.Fatalf("Parse(--count abc) error = %v, want invalid value", err)
		}
	})

	t.Run("unsupported flag type", func(t *testing.T) {
		p := &Parser{
			Flags: []Flag{{Name: "bad", Type: FlagType("bad")}},
		}

		err := p.Parse([]string{"--bad"})
		if err == nil || !strings.Contains(err.Error(), "unsupported type") {
			t.Fatalf("Parse(--bad) error = %v, want unsupported type", err)
		}
	})

	t.Run("validation error", func(t *testing.T) {
		p := NewParser()
		register(t, p, Flag{Name: "name", Type: StringFlag, Required: true})

		err := p.Parse(nil)
		if err == nil || !strings.Contains(err.Error(), "required flags not set") {
			t.Fatalf("Parse() error = %v, want required flags error", err)
		}
	})
}

// TestFlagValue verifies reading the next argument and reporting missing values.
func TestFlagValue(t *testing.T) {
	p := &Parser{}

	args := []string{"--name", "value", "extra"}
	i := 0
	got, err := p.flagValue(args, &i, "--name")
	if err != nil {
		t.Fatalf("flagValue() error = %v", err)
	}
	if got != "value" {
		t.Fatalf("flagValue() = %q, want value", got)
	}
	if i != 1 {
		t.Fatalf("flagValue() index = %d, want 1", i)
	}

	missing := []string{"--name"}
	i = 0
	_, err = p.flagValue(missing, &i, "--name")
	if err == nil || !strings.Contains(err.Error(), "requires a value") {
		t.Fatalf("flagValue() error = %v, want requires a value", err)
	}
	if i != 0 {
		t.Fatalf("flagValue() changed index to %d, want 0", i)
	}
}
