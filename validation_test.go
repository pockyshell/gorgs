package gorgs

import "testing"

// TestValidate verifies required flag checks and missing flag error formatting.
func TestValidate(t *testing.T) {
	t.Run("empty parser", func(t *testing.T) {
		p := NewParser()
		if err := p.Validate(); err != nil {
			t.Fatalf("Validate() error = %v, want nil", err)
		}
	})

	t.Run("optional flags only", func(t *testing.T) {
		p := &Parser{
			Flags: []Flag{
				{Name: "verbose", Type: BoolFlag},
				{Name: "count", Type: IntFlag},
			},
		}
		if err := p.Validate(); err != nil {
			t.Fatalf("Validate() error = %v, want nil", err)
		}
	})

	t.Run("required flag changed", func(t *testing.T) {
		p := &Parser{
			Flags: []Flag{
				{Name: "name", Type: StringFlag, Required: true, Changed: true},
			},
		}
		if err := p.Validate(); err != nil {
			t.Fatalf("Validate() error = %v, want nil", err)
		}
	})

	t.Run("missing required flags", func(t *testing.T) {
		p := &Parser{
			Flags: []Flag{
				{Name: "optional", Type: BoolFlag},
				{Name: "first", Type: StringFlag, Required: true},
				{Name: "second", Type: IntFlag, Required: true, Changed: true},
				{Name: "third", Type: BoolFlag, Required: true},
			},
		}

		err := p.Validate()
		if err == nil {
			t.Fatal("Validate() error = nil, want error")
		}
		want := "required flags not set: first, third"
		if err.Error() != want {
			t.Fatalf("Validate() error = %q, want %q", err.Error(), want)
		}
	})
}
