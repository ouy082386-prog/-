package util

import "strings"

func HasAt(text string) bool {
	return strings.Contains(text, "@")
}