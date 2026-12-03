// Package matricule builds student numbers from the institution's pattern,
// such as {prefix}{yy}{campus}{seq:4} for UB26A0142.
package matricule

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type Parts struct {
	Prefix   string
	Campus   string
	Faculty  string
	Year     int
	Sequence int
}

var token = regexp.MustCompile(`\{(prefix|campus|faculty|yy|yyyy|seq(?::(\d))?)\}`)

var ErrNoSequence = errors.New("the format needs a {seq} token, so every number is different")

// Check reports what's wrong with a pattern, or nil when it can be used.
func Check(pattern string) error {
	rest := token.ReplaceAllString(pattern, "")
	if strings.ContainsAny(rest, "{}") {
		return fmt.Errorf("unknown token in %q: use {prefix}, {campus}, {faculty}, {yy}, {yyyy} or {seq:N}", pattern)
	}

	if !strings.Contains(pattern, "{seq") {
		return ErrNoSequence
	}

	return nil
}

func Format(pattern string, parts Parts) string {
	return token.ReplaceAllStringFunc(pattern, func(match string) string {
		groups := token.FindStringSubmatch(match)

		switch name := groups[1]; {
		case name == "prefix":
			return strings.ToUpper(parts.Prefix)
		case name == "campus":
			return strings.ToUpper(parts.Campus)
		case name == "faculty":
			return strings.ToUpper(parts.Faculty)
		case name == "yy":
			return fmt.Sprintf("%02d", parts.Year%100)
		case name == "yyyy":
			return strconv.Itoa(parts.Year)
		default:
			width := 4
			if groups[2] != "" {
				width, _ = strconv.Atoi(groups[2])
			}
			return fmt.Sprintf("%0*d", width, parts.Sequence)
		}
	})
}
