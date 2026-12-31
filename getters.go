package gorgs

import "fmt"

// getFlag returns a pointer to the registered flag matching name by its long
// name or short name. It returns an error if no matching flag exists.
func (p *Parser) getFlag(name string) (*Flag, error) {
	idx := p.findLong(name)
	if idx == -1 {
		idx = p.findShort(name)
	}
	if idx == -1 {
		return nil, fmt.Errorf("flag %q not found", name)
	}
	return &p.Flags[idx], nil
}

// IsSet reports whether the user passed the named flag during parsing.
// The flag can be looked up by either its long or short name.
func (p *Parser) IsSet(name string) (bool, error) {
	flag, err := p.getFlag(name)
	if err != nil {
		return false, err
	}
	return flag.Changed, nil
}

// GetBool returns the value of a registered boolean flag. It returns an error
// if the flag does not exist or is not a boolean flag.
func (p *Parser) GetBool(name string) (bool, error) {
	flag, err := p.getFlag(name)
	if err != nil {
		return false, err
	}
	if flag.Type != BoolFlag {
		return false, fmt.Errorf("flag %q is not a bool flag", name)
	}
	value, ok := flag.Value.(bool)
	if !ok {
		return false, fmt.Errorf("flag %q has invalid bool value", name)
	}
	return value, nil
}

// GetInt returns the value of a registered integer flag. It returns an error
// if the flag does not exist or is not an integer flag.
func (p *Parser) GetInt(name string) (int, error) {
	flag, err := p.getFlag(name)
	if err != nil {
		return 0, err
	}
	if flag.Type != IntFlag {
		return 0, fmt.Errorf("flag %q is not an int flag", name)
	}
	value, ok := flag.Value.(int)
	if !ok {
		return 0, fmt.Errorf("flag %q has invalid int value", name)
	}
	return value, nil
}

// GetString returns the value of a registered string flag. It returns an error
// if the flag does not exist or is not a string flag.
func (p *Parser) GetString(name string) (string, error) {
	flag, err := p.getFlag(name)
	if err != nil {
		return "", err
	}
	if flag.Type != StringFlag {
		return "", fmt.Errorf("flag %q is not a string flag", name)
	}
	value, ok := flag.Value.(string)
	if !ok {
		return "", fmt.Errorf("flag %q has invalid string value", name)
	}
	return value, nil
}
