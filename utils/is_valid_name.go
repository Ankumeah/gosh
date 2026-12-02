package utils

import (
	"regexp"
)

var isValidNameRegex = regexp.MustCompile("^[a-zA-Z]+[a-zA-Z0-9]*$")

func IsValidName(s string) bool {
	return isValidNameRegex.FindStringIndex(s) != nil
}
