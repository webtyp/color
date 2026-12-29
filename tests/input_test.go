package tests

import (
	"testing"

	"webtyp.com/color"
)

// The value of a colour field lands in stylesheets and in the browser's palette, which take one opaque colour.
func TestInput_TakesOneOpaqueColorOrNone(t *testing.T) {
	in := color.Input()
	for value, ok := range map[string]bool{
		"": true, "#16a34a": true, "#C88A2E": true,
		"#fff": false, "#16a34aff": false, "16a34a": false, "transparent": false, "#16a3zz": false, "#+1-2 3": false, "red;}*{": false,
	} {
		if err := in.Validate(value); (err == nil) != ok {
			t.Errorf("Validate(%q) = %v, want accepted=%v", value, err, ok)
		}
	}
}
