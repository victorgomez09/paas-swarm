package utils

import (
	"regexp"
	"strings"
)

func SanitizeName(name string) string {
	name = strings.ToLower(name)
	name = strings.ReplaceAll(name, " ", "-")
	reg := regexp.MustCompile(`[^a-z0-9-.]`)

	return reg.ReplaceAllString(name, "")
}

func SanitizeForDNS(name string) string {
	name = strings.ToLower(name)
	reg := regexp.MustCompile(`[^a-z0-9]+`)
	name = reg.ReplaceAllString(name, "-")
	name = strings.Trim(name, "-")

	return name
}
