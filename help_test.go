package gorgs

import (
	"strings"
	"testing"
)

func TestHelp(t *testing.T) {
	t.Run("no flags", func(t *testing.T) {
		p := NewParser()
		want := "Usage: [options]\n"
		if got := p.Help(); got != want {
			t.Fatalf("Help() = %q, want %q", got, want)
		}
	})

	t.Run("with flags", func(t *testing.T) {
		p := NewParser()
		if err := p.Register(Flag{
			Name:        "verbose",
			ShortName:   "v",
			Type:        BoolFlag,
			Description: "be verbose",
		}); err != nil {
			t.Fatal(err)
		}
		if err := p.Register(Flag{
			Name:        "count",
			ShortName:   "c",
			Type:        IntFlag,
			Description: "how many",
			Required:    true,
		}); err != nil {
			t.Fatal(err)
		}
		if err := p.Register(Flag{
			Name: "name",
			Type: StringFlag,
		}); err != nil {
			t.Fatal(err)
		}
		if err := p.Register(Flag{
			Name:     "token",
			Type:     StringFlag,
			Required: true,
		}); err != nil {
			t.Fatal(err)
		}

		help := p.Help()
		wants := []string{
			"Usage: [options]\n",
			"Flags:\n",
			"  -v, --verbose",
			"be verbose",
			"  -c, --count <int>",
			"how many (required)",
			"      --name <string>",
			"      --token <string>",
		}
		for _, want := range wants {
			if !strings.Contains(help, want) {
				t.Fatalf("Help() missing %q:\n%s", want, help)
			}
		}
		if strings.Count(help, "(required)") != 2 {
			t.Fatalf("Help() required markers count = %d, want 2:\n%s", strings.Count(help, "(required)"), help)
		}
	})
}
