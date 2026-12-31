package gorgs

import (
	"errors"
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

func (p *Parser) Parse(args []string) error {
    for a, arg := range args {
        if strings.HasPrefix(arg, "--") {
            for i, flag := range p.Flags {
                if flag.Name == arg[2:] {
                    switch flag.Type {
                        case BoolFlag:
                            p.Flags[i].Value = true
                            p.Flags[i].Changed = true
                        case IntFlag:
                            value, err := strconv.Atoi(args[a+1])
                            if err != nil {
                                return err
                            } else {
                                p.Flags[i].Value = value
                            }
                        case StringFlag:
                            p.Flags[i].Value = args[a+1]
                        default:
                            return errors.New("unknown error")
                    }
                }
            }
        } else if strings.HasPrefix(arg, "-") {
            for i, flag := range p.Flags {
                if flag.ShortName == arg[1:] {
                    switch flag.Type {
                        case BoolFlag:
                            p.Flags[i].Value = true
                            p.Flags[i].Changed = true
                        case IntFlag:
                            value, err := strconv.Atoi(args[a+1])
                            if err != nil {
                                return err
                            } else {
                                p.Flags[i].Value = value
                            }
                        case StringFlag:
                            p.Flags[i].Value = args[a+1]
                        default:
                            return errors.New("unknown error")
                    }
                }
            }
        }
    }
    return nil
}
