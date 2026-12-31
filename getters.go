package gorgs

import "fmt"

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

func (p *Parser) IsSet(name string) (bool, error) {
	flag, err := p.getFlag(name)
	if err != nil {
		return false, err
	}
	return flag.Changed, nil
}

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
