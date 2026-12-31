package gorgs

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

// ErrHelp is returned by Parse when the --help flag is passed. Callers should
// check for it with errors.Is and exit successfully because help output has
// already been printed.
var ErrHelp = errors.New("help requested")

// Help returns a formatted help message listing all registered flags with
// their short and long names, value types, descriptions, and required markers.
func (p *Parser) Help() string {
	var b strings.Builder

	b.WriteString("Usage: [options]\n")

	if len(p.Flags) == 0 {
		return b.String()
	}

	b.WriteString("\nFlags:\n")

	lefts := make([]string, len(p.Flags))
	descriptions := make([]string, len(p.Flags))
	maxLen := 0

	for i, flag := range p.Flags {
		var left strings.Builder
		if flag.ShortName != "" {
			fmt.Fprintf(&left, "  -%s, --%s", flag.ShortName, flag.Name)
		} else {
			fmt.Fprintf(&left, "      --%s", flag.Name)
		}

		switch flag.Type {
		case IntFlag:
			left.WriteString(" <int>")
		case StringFlag:
			left.WriteString(" <string>")
		}

		desc := flag.Description
		if flag.Required {
			if desc != "" {
				desc += " "
			}
			desc += "(required)"
		}

		lefts[i] = left.String()
		descriptions[i] = desc
		if len(lefts[i]) > maxLen {
			maxLen = len(lefts[i])
		}
	}

	for i := range p.Flags {
		if descriptions[i] != "" {
			fmt.Fprintf(&b, "%-*s  %s\n", maxLen, lefts[i], descriptions[i])
		} else {
			fmt.Fprintf(&b, "%s\n", lefts[i])
		}
	}

	return b.String()
}

// PrintHelp writes the formatted help message to w.
func (p *Parser) PrintHelp(w io.Writer) error {
	_, err := io.WriteString(w, p.Help())
	return err
}
