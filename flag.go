package gorgs

type FlagType string

const (
    BoolFlag FlagType = "bool"
    IntFlag FlagType = "int"
    StringFlag FlagType = "string"
)

type Flag struct {
    Name string
    ShortName string
    Type FlagType
    DefaultValue any
    Value any
    Description string
    Required bool
    Changed bool
}
