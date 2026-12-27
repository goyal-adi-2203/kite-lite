package utils

import "strings"

func EscapeLikePrefix(element string) string {
	escaper := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_")
	return "%" + escaper.Replace(element) + "%"
}