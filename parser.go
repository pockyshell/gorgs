package gorgs

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Parser stores registered flags and parses command-line arguments into them.
type Parser struct {
	Flags []Flag
}

// NewParser creates an empty Parser ready for flag registration.
func NewParser() *Parser {
	return &Parser{
		Flags: []Flag{},
	}
}

// findLong returns the index of the flag with the given long name,
// or -1 if no such flag is registered.
func (p *Parser) findLong(name string) int {
	for i, flag := range p.Flags {
		if flag.Name == name {
			return i
		}
	}
	return -1
}

// findShort returns the index of the flag with the given short name,
// or -1 if no such flag is registered.
func (p *Parser) findShort(name string) int {
	for i, flag := range p.Flags {
		if flag.ShortName == name {
			return i
		}
	}
	return -1
}

// Parse parses command-line arguments and stores their values in registered
// flags. It supports long options (--name value) and short options (-n value).
// Boolean flags do not take a value and become true when present. The "--"
// argument stops option parsing, and positional arguments are ignored.
//
// Parse returns ErrHelp when --help is passed, and calls Validate after parsing
// so missing required flags are reported as an error.
func (p *Parser) Parse(args []string) error {
	for i := 0; i < len(args); i++ {
		arg := args[i]

		if arg == "--" {
			break
		}

		if arg == "--help" {
			if err := p.PrintHelp(os.Stdout); err != nil {
				return err
			}
			return ErrHelp
		}

		if !strings.HasPrefix(arg, "-") || arg == "-" {
			continue
		}

		var idx int
		if strings.HasPrefix(arg, "--") {
			name := strings.TrimPrefix(arg, "--")
			if name == "" {
				return fmt.Errorf("invalid flag %q", arg)
			}
			idx = p.findLong(name)
		} else {
			name := strings.TrimPrefix(arg, "-")
			idx = p.findShort(name)
		}

		if idx == -1 {
			return fmt.Errorf("unknown flag %q", arg)
		}

		flag := &p.Flags[idx]

		switch flag.Type {
		case BoolFlag:
			flag.Value = true

		case IntFlag:
			rawValue, err := p.flagValue(args, &i, arg)
			if err != nil {
				return err
			}
			value, err := strconv.Atoi(rawValue)
			if err != nil {
				return fmt.Errorf("invalid value %q for int flag %q: %w", rawValue, arg, err)
			}
			flag.Value = value

		case StringFlag:
			rawValue, err := p.flagValue(args, &i, arg)
			if err != nil {
				return err
			}
			flag.Value = rawValue

		default:
			return fmt.Errorf("unsupported type %q for flag %q", flag.Type, arg)
		}

		flag.Changed = true
	}

	return p.Validate()
}

// flagValue returns the next argument as the value for the flag and advances i.
// It returns an error if the argument list ends before a value is found.
func (p *Parser) flagValue(args []string, i *int, name string) (string, error) {
	if *i+1 >= len(args) {
		return "", fmt.Errorf("flag %q requires a value", name)
	}
	*i = *i + 1
	return args[*i], nil
}
