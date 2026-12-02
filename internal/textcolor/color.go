package textcolor

import "strings"

const Brand = "#d97706"

// ValuePattern matches a CSS color name or a three- or six-digit hex code.
const ValuePattern = `[a-zA-Z]+|#[0-9a-fA-F]{3}(?:[0-9a-fA-F]{3})?`

// Resolve expands the brand alias in a value matched by ValuePattern.
func Resolve(value string) string {
	if strings.EqualFold(value, "brand") {
		return Brand
	}
	return value
}
