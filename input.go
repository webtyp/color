package color

import (
	"webtyp.com/fmt"
	"webtyp.com/input"
)

type colorInput struct {
	input.Base
	standard Color
}

// Input returns a colour field (<input type="color">): one opaque colour written #RRGGBB, or none.
func Input() input.Input {
	c := &colorInput{}
	c.Letters = true
	c.Numbers = true
	c.Extra = []rune{'#'}
	c.Minimum = 7
	c.Maximum = 7
	c.InitBase("", "", "color")
	return c
}

// InputWithDefault is Input for a value that stands for standard while it is empty (a site's brand colour, which has the
// framework's until the person chooses one): the field shows standard then, and stores nothing.
//
//	{Name: "primary_color", Type: color.InputWithDefault("#654FF0"), Label: "Brand color", OmitEmpty: true}
func InputWithDefault(standard Color) input.Input {
	c := Input().(*colorInput)
	c.standard = standard
	return c
}

// DefaultColor is the colour an empty value stands for, "" when it stands for none.
func (c *colorInput) DefaultColor() string { return string(c.standard) }

// Validate accepts #RRGGBB and nothing else Color reads (short forms, alpha, "transparent"): it is what a browser's
// palette gives and shows, and a value that lands in a stylesheet is a colour, never CSS of its own.
func (c *colorInput) Validate(value string) error {
	if value == "" {
		return nil
	}
	if len(value) != 7 || value[0] != '#' {
		return fmt.Err("color", value, "invalid")
	}
	for i := 1; i < len(value); i++ {
		if c := value[i]; (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
			return fmt.Err("color", value, "invalid")
		}
	}
	return nil
}

// Clone satisfies input.Input.
func (c *colorInput) Clone(parentID, name string) input.Input {
	cp := *c
	cp.InitBase(parentID, name, "color")
	return &cp
}
