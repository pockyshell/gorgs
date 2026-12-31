package gorgs

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Parser struct {
	Flags []Flag
}

func NewParser() *Parser {
	return &Parser{
		Flags: []Flag{},
	}
}

func (p *Parser) findLong(name string) int {
	for i, flag := range p.Flags {
		if flag.Name == name {
			return i
		}
	}
	return -1
}

func (p *Parser) findShort(name string) int {
	for i, flag := range p.Flags {
		if flag.ShortName == name {
			return i
		}
	}
	return -1
}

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
	
	p.Validate()
	return nil
}

func (p *Parser) flagValue(args []string, i *int, name string) (string, error) {
	if *i+1 >= len(args) {
		return "", fmt.Errorf("flag %q requires a value", name)
	}
	*i = *i + 1
	return args[*i], nil
}
