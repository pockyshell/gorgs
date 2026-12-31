package gorgs

import "errors"

// Register adds a flag to the parser. It validates that the flag has a name,
// a supported type, a value matching that type, and unique long and short
// names. Missing values are replaced with type-appropriate zero values, and
// Changed is always reset to false for newly registered flags.
func (p *Parser) Register(flag Flag) error {
	if flag.Name == "" {
		return errors.New("flag's option 'name' not specified")
	}

	flag.Changed = false

	if flag.Value == nil {
		switch flag.Type {
		case BoolFlag:
			flag.Value = false
		case IntFlag:
			flag.Value = 0
		case StringFlag:
			flag.Value = ""
		}
	}

	switch flag.Type {
	case BoolFlag:
		_, ok := flag.Value.(bool)
		if !ok {
			return errors.New("expected bool value")
		}

	case IntFlag:
		_, ok := flag.Value.(int)
		if !ok {
			return errors.New("expected int value")
		}

	case StringFlag:
		_, ok := flag.Value.(string)
		if !ok {
			return errors.New("expected string value")
		}

	default:
		return errors.New("unsupported flag type")
	}

	for _, item := range p.Flags {
		if item.Name == flag.Name {
			return errors.New("duplicate detected")
		}
		if flag.ShortName != "" && item.ShortName == flag.ShortName {
			return errors.New("duplicate short name detected")
		}
	}
	p.Flags = append(p.Flags, flag)
	return nil
}
