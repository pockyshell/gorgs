package gorgs

// FlagType identifies the value type stored by a Flag.
type FlagType string

const (
	// BoolFlag represents a boolean flag that is enabled when present.
	BoolFlag FlagType = "bool"
	// IntFlag represents a signed integer flag.
	IntFlag FlagType = "int"
	// StringFlag represents a string flag.
	StringFlag FlagType = "string"
)

// Flag describes a command-line option that can be registered on a Parser.
type Flag struct {
	// Name is the long option name, used as --name. It is required.
	Name string
	// ShortName is the optional short alias, used as -n.
	ShortName string
	// Type defines how the flag value is parsed. Supported values are
	// BoolFlag, IntFlag, and StringFlag.
	Type FlagType
	// Value holds the current or default flag value. If nil during
	// registration, a type-appropriate zero value is assigned automatically.
	Value any
	// Description is shown in the help output.
	Description string
	// Required marks the flag as mandatory; Parse fails if it was not set.
	Required bool
	// Changed reports whether the user provided the flag during parsing.
	Changed bool
}
