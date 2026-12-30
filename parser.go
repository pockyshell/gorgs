package gorgs

type Parser struct {
    Flags []Flag
}

func NewParser() *Parser {
    return &Parser{
        Flags: []Flag{},
    }
}
