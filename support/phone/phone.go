package phone

import "strings"

const countryCode = "237"

// Normalize turns the ways people write a Cameroonian mobile number
// (6 77 12 34 56, 677-123-456, 237677123456, +237 677 12 34 56) into one
// stored form, +237677123456, so sign-in matches however it was typed.
// Input that isn't a phone number comes back as "".
func Normalize(input string) string {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, input)

	if strings.TrimSpace(input) == "" || strings.ContainsAny(input, "@") {
		return ""
	}

	switch {
	case strings.HasPrefix(strings.TrimSpace(input), "+") && len(digits) >= 8:
		return "+" + digits
	case strings.HasPrefix(digits, "00") && len(digits) >= 10:
		return "+" + digits[2:]
	case strings.HasPrefix(digits, countryCode) && len(digits) == len(countryCode)+9:
		return "+" + digits
	case len(digits) == 9:
		return "+" + countryCode + digits
	}

	return ""
}
