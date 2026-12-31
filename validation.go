package gorgs

import (
	"fmt"
	"strings"
)

// Validate checks that every flag marked as Required was provided by the user.
// It returns an error listing all missing required flag names in registration
// order, or nil when validation succeeds.
func (p *Parser) Validate() error {
	var missing []string
	for _, flag := range p.Flags {
		if !flag.Changed && flag.Required {
			missing = append(missing, flag.Name)
		}
	}

	if len(missing) > 0 {
		return fmt.Errorf("required flags not set: %s", strings.Join(missing, ", "))
	}
	return nil
}
