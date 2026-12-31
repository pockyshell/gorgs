package gorgs

import (
	"strings"
	"testing"
)

// TestRegister covers flag defaults, type checks, and duplicate validation.
func TestRegister(t *testing.T) {
	t.Run("missing name", func(t *testing.T) {
		p := NewParser()
		err := p.Register(Flag{Type: BoolFlag})
		if err == nil || !strings.Contains(err.Error(), "name") {
			t.Fatalf("Register() error = %v, want missing name error", err)
		}
	})

	t.Run("default values", func(t *testing.T) {
		p := NewParser()

		flags := []Flag{
			{Name: "verbose", Type: BoolFlag},
			{Name: "count", Type: IntFlag},
			{Name: "name", Type: StringFlag},
		}
		for _, flag := range flags {
			flag.Changed = true
			if err := p.Register(flag); err != nil {
				t.Fatalf("Register(%q) error = %v", flag.Name, err)
			}
		}

		if p.Flags[0].Value != false {
			t.Fatalf("bool default = %v, want false", p.Flags[0].Value)
		}
		if p.Flags[1].Value != 0 {
			t.Fatalf("int default = %v, want 0", p.Flags[1].Value)
		}
		if p.Flags[2].Value != "" {
			t.Fatalf("string default = %v, want empty string", p.Flags[2].Value)
		}
		for _, flag := range p.Flags {
			if flag.Changed {
				t.Fatalf("flag %q Changed = true, want false", flag.Name)
			}
		}
	})

	t.Run("explicit values are preserved", func(t *testing.T) {
		p := NewParser()
		if err := p.Register(Flag{Name: "verbose", Type: BoolFlag, Value: true}); err != nil {
			t.Fatal(err)
		}
		if err := p.Register(Flag{Name: "count", Type: IntFlag, Value: 7}); err != nil {
			t.Fatal(err)
		}
		if err := p.Register(Flag{Name: "name", Type: StringFlag, Value: "gorgs"}); err != nil {
			t.Fatal(err)
		}

		if p.Flags[0].Value != true || p.Flags[1].Value != 7 || p.Flags[2].Value != "gorgs" {
			t.Fatalf("registered values = %v, %v, %v", p.Flags[0].Value, p.Flags[1].Value, p.Flags[2].Value)
		}
	})

	t.Run("wrong value types", func(t *testing.T) {
		cases := []struct {
			name    string
			flag    Flag
			wantErr string
		}{
			{
				name:    "bool",
				flag:    Flag{Name: "verbose", Type: BoolFlag, Value: "yes"},
				wantErr: "expected bool value",
			},
			{
				name:    "int",
				flag:    Flag{Name: "count", Type: IntFlag, Value: "1"},
				wantErr: "expected int value",
			},
			{
				name:    "string",
				flag:    Flag{Name: "name", Type: StringFlag, Value: 1},
				wantErr: "expected string value",
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				p := NewParser()
				err := p.Register(tc.flag)
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("Register() error = %v, want %q", err, tc.wantErr)
				}
			})
		}
	})

	t.Run("unsupported type", func(t *testing.T) {
		p := NewParser()
		err := p.Register(Flag{Name: "bad", Type: FlagType("bad")})
		if err == nil || !strings.Contains(err.Error(), "unsupported flag type") {
			t.Fatalf("Register() error = %v, want unsupported flag type", err)
		}
	})

	t.Run("duplicate long name", func(t *testing.T) {
		p := NewParser()
		if err := p.Register(Flag{Name: "verbose", ShortName: "v", Type: BoolFlag}); err != nil {
			t.Fatal(err)
		}
		err := p.Register(Flag{Name: "verbose", ShortName: "q", Type: BoolFlag})
		if err == nil || !strings.Contains(err.Error(), "duplicate detected") {
			t.Fatalf("Register() error = %v, want duplicate error", err)
		}
	})

	t.Run("duplicate short name", func(t *testing.T) {
		p := NewParser()
		if err := p.Register(Flag{Name: "verbose", ShortName: "v", Type: BoolFlag}); err != nil {
			t.Fatal(err)
		}
		err := p.Register(Flag{Name: "version", ShortName: "v", Type: BoolFlag})
		if err == nil || !strings.Contains(err.Error(), "duplicate short name") {
			t.Fatalf("Register() error = %v, want duplicate short name error", err)
		}
	})

	t.Run("empty short names are allowed", func(t *testing.T) {
		p := NewParser()
		if err := p.Register(Flag{Name: "first", Type: BoolFlag}); err != nil {
			t.Fatal(err)
		}
		if err := p.Register(Flag{Name: "second", Type: BoolFlag}); err != nil {
			t.Fatalf("Register() second flag error = %v", err)
		}
		if len(p.Flags) != 2 {
			t.Fatalf("len(Flags) = %d, want 2", len(p.Flags))
		}
	})
}
