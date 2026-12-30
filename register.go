package gorgs

import "errors"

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
        }
        p.Flags = append(p.Flags, flag)
        return nil
}
